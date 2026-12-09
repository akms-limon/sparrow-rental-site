package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sparrow-rental-site/config"
	"sparrow-rental-site/internal/preprocess"
	"sparrow-rental-site/utils"
	"time"
)

func main() {
	input := flag.String("input", "", "optional original local JSON instead of CDN")
	output := flag.String("output", "data/home.json", "processed JSON path")
	flag.Parse()
	if err := run(*input, *output); err != nil {
		log.Fatal(err)
	}
}
func run(input, output string) error {
	var raw []byte
	var err error
	if input != "" {
		raw, err = os.ReadFile(input)
	} else {
		cfg, e := config.Load()
		if e != nil {
			return e
		}
		url, e := utils.BuildJSONURL(cfg.BaseURL, "home")
		if e != nil {
			return e
		}
		client := &http.Client{Timeout: 15 * time.Second}
		resp, e := client.Get(url)
		if e != nil {
			return e
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("CDN status %d", resp.StatusCode)
		}
		raw, err = io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024+1))
	}
	if err != nil {
		return err
	}
	if len(raw) > 10*1024*1024 {
		return fmt.Errorf("JSON exceeds 10 MiB")
	}
	processed, err := preprocess.Home(raw)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(output), 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(output), ".home-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(processed)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Chmod(f.Name(), 0644); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), output); err != nil {
		return err
	}
	log.Printf("Prepared %s", output)
	return nil
}

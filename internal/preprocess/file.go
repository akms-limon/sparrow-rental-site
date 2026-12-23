package preprocess

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// PrepareFile fetches or reads original JSON and atomically publishes the prepared file.
func PrepareFile(client *http.Client, sourceURL, input, output string) error {
	var raw []byte
	var err error
	if input != "" {
		raw, err = os.ReadFile(input)
	} else {
		resp, e := client.Get(sourceURL)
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
	processed, err := Home(raw)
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
	return nil
}

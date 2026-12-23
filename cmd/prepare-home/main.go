package main

import (
	"flag"
	"log"
	"net/http"
	"sparrow-rental-site/config"
	"sparrow-rental-site/internal/preprocess"
	"sparrow-rental-site/utils"
	"time"
)

func main() {
	input := flag.String("input", "", "optional original local JSON instead of CDN")
	output := flag.String("output", "data/home.json", "processed JSON path")
	flag.Parse()
	var url string
	if *input == "" {
		cfg, err := config.Load()
		if err != nil {
			log.Fatal(err)
		}
		url, err = utils.BuildJSONURL(cfg.BaseURL, "home")
		if err != nil {
			log.Fatal(err)
		}
	}
	if err := preprocess.PrepareFile(&http.Client{Timeout: 15 * time.Second}, url, *input, *output); err != nil {
		log.Fatal(err)
	}
	log.Printf("Prepared %s", *output)
}

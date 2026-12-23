package server

import (
	"log"
	"net/http"
	"time"

	"sparrow-rental-site/cache"
	"sparrow-rental-site/config"
	"sparrow-rental-site/internal/preprocess"
	"sparrow-rental-site/routers"
	"sparrow-rental-site/services"
	"sparrow-rental-site/utils"

	beego "github.com/beego/beego/v2/server/web"
)

func Run() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	// Always refresh home before accepting requests, independently of offline_mode.
	homeURL, err := utils.BuildJSONURL(cfg.BaseURL, "home")
	if err != nil {
		log.Fatalf("build home CDN URL: %v", err)
	}
	if err := preprocess.PrepareFile(client, homeURL, "", "data/home.json"); err != nil {
		log.Fatalf("prepare home at startup: %v", err)
	}
	log.Print("Prepared data/home.json from CDN")

	jsonCache := cache.New()

	jsonService := services.NewJSONService(
		client,
		jsonCache,
	)

	locationService := services.NewLocationService(
		cfg.TravelAPIBaseURL,
		cfg.TravelAPIOrigin,
		jsonService,
	)

	imageService := services.NewPropertyImageService(
		client,
	)

	propertyService := services.NewPropertyService(
		cfg.TravelAPIBaseURL,
		cfg.TravelAPIOrigin,
		cfg.ImageBaseURL,
		jsonService,
		locationService,
		imageService,
	)

	tilesService, err := services.NewTilesService(
		propertyService,
		cfg.ImageBaseURL,
	)
	if err != nil {
		log.Fatal(err)
	}

	pageService := services.NewPageService(
		cfg.BaseURL,
		jsonService,
		tilesService,
		cfg.OfflineMode,
	)

	routers.Register(pageService)

	beego.SetStaticPath("/static", "static")

	beego.Run()
}

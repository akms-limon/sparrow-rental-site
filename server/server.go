package server

import (
	"log"
	"net/http"
	"time"

	"sparrow-rental-site/cache"
	"sparrow-rental-site/config"
	"sparrow-rental-site/routers"
	"sparrow-rental-site/services"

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

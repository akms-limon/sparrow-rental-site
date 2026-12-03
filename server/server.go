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

	cacheStore := cache.New()

	jsonService := services.NewJSONService(
		client,
		cacheStore,
	)

	pageService := services.NewPageService(
		cfg.BaseURL,
		jsonService,
	)

	routers.Register(pageService)
	
	beego.SetStaticPath("/static", "static")
	
	beego.Run()
}

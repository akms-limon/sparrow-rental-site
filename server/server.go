package server

import (
	"log"

	"sparrow-rental-site/services"

	beego "github.com/beego/beego/v2/server/web"
)

func Run() {
	baseURL, err := services.LoadBaseURL()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Base URL:", baseURL)

	beego.Run()
}
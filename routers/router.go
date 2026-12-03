package routers

import (
	"sparrow-rental-site/controllers"
	"sparrow-rental-site/services"

	beego "github.com/beego/beego/v2/server/web"
)

func Register(pageService *services.PageService) {
	beego.Router("/*", &controllers.PageController{
		PageService: pageService,
	}, "get:Get")
}

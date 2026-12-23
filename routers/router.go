package routers

import (
	"sparrow-rental-site/controllers"
	"sparrow-rental-site/services"

	beego "github.com/beego/beego/v2/server/web"
)

func Register(pageService *services.PageService, properties *services.PropertyService, images []string) {
	beego.Router("/refine", &controllers.BrowseController{PageService: pageService, Properties: properties, Images: images}, "get:Refine")
	beego.Router("/property/:name/:id", &controllers.BrowseController{PageService: pageService, Properties: properties, Images: images}, "get:Details")
	beego.Router("/*", &controllers.PageController{
		PageService: pageService,
	}, "get:Get")
}

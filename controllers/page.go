package controllers

import (
	"errors"
	"log"
	"net"
	"net/http"
	"strings"

	"sparrow-rental-site/services"

	beego "github.com/beego/beego/v2/server/web"
)

type PageController struct {
	beego.Controller
	PageService *services.PageService
}

func (c *PageController) Get() {
	requestPath := c.Ctx.Request.URL.Path

	if requestPath == "/static" ||
		strings.HasPrefix(requestPath, "/static/") {
		c.Ctx.Output.SetStatus(http.StatusNotFound)
		c.TplName = "404.tpl"
		return
	}

	data, err := c.PageService.Load(requestPath)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) ||
			errors.Is(err, services.ErrInvalidPath) {
			c.Ctx.Output.SetStatus(http.StatusNotFound)
			c.TplName = "404.tpl"
			return
		}

		log.Println("Page load failed:", err)

		status := http.StatusBadGateway

		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			status = http.StatusGatewayTimeout
		}

		c.Ctx.Output.SetStatus(status)
		c.Ctx.Output.Body([]byte("Unable to load page"))
		return
	}

	c.Data["Header"] = data.Header
	c.Data["Page"] = data.Page
	c.Data["Footer"] = data.Footer

	c.TplName = "index.tpl"
}
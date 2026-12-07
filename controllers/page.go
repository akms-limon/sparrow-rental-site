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
	pagePath := strings.Trim(requestPath, "/")

	if pagePath == "header" || pagePath == "footer" {
		c.renderNotFound()
		return
	}

	if requestPath == "/static" ||
		strings.HasPrefix(requestPath, "/static/") {
		c.renderNotFound()
		return
	}

	data, err := c.PageService.Load(requestPath)

	if err != nil {
		if errors.Is(err, services.ErrNotFound) ||
			errors.Is(err, services.ErrInvalidPath) {
			c.renderNotFound()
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

func (c *PageController) renderNotFound() {
	c.Data["RequestPath"] = c.Ctx.Request.URL.Path
	c.TplName = "404.tpl"

	body, err := c.RenderBytes()
	if err != nil {
		log.Println("404 template render failed:", err)
		c.Abort("500")
		return
	}

	c.Ctx.Output.Header("Content-Type", "text/html; charset=utf-8")
	c.Ctx.Output.SetStatus(http.StatusNotFound)
	c.Ctx.Output.Body(body)
}

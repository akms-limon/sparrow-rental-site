package controllers

import (
	"errors"
	beego "github.com/beego/beego/v2/server/web"
	"net/http"
	"sparrow-rental-site/models"
	"sparrow-rental-site/services"
	"sparrow-rental-site/utils"
	"strings"
)

type BrowseController struct {
	beego.Controller
	PageService *services.PageService
	Properties  *services.PropertyService
	Images      []string
}

func (c *BrowseController) shell(title string) bool {
	d, e := c.PageService.LoadShell()
	if e != nil {
		c.CustomAbort(502, "Unable to load page")
		return false
	}
	d.Page.Head.Title = title
	d.Page.Head.CanonicalURL = ""
	d.Page.Head.MetaInfo.MetaDescription = ""
	c.Data["Header"] = d.Header
	c.Data["Footer"] = d.Footer
	c.Data["Page"] = d.Page
	return true
}
func (c *BrowseController) Refine() {
	q := c.Ctx.Request.URL.Query()
	const slug = "usa:california:san-francisco"
	raw := q.Get("search")
	if !c.shell("Vacation Rentals") {
		return
	}
	c.TplName = "refine.tpl"
	c.Data["Locations"] = services.Locations()
	c.Data["Slug"] = slug
	c.Data["Search"] = raw
	c.Data["Guests"] = q.Get("guests")
	c.Data["MinPrice"] = q.Get("min_price")
	c.Data["MaxPrice"] = q.Get("max_price")
	c.Data["Pet"] = q.Get("pet_friendly") == "true"
	c.Data["Eco"] = q.Get("eco_friendly") == "true"
	c.Data["Amenities"] = q.Get("amenities")
	c.Data["Types"] = q.Get("property_type")
	c.Data["Heading"] = "San Francisco"
	r, e := c.Properties.Browse(slug, q)
	if e != nil {
		c.Ctx.Output.SetStatus(http.StatusBadGateway)
		c.Data["Message"] = "Unable to load properties. Please try again."
		return
	}

	c.Data["Cards"] = utils.BuildPropertyCards(r.Items, c.Images)
	c.Data["Count"] = r.Count
	c.Data["Next"] = services.NextURL(q, r.NextCursor)
}
func (c *BrowseController) Details() {
	id := c.Ctx.Input.Param(":id")
	if strings.TrimSpace(id) == "" {
		c.CustomAbort(404, "Property not found")
		return
	}
	p, e := c.Properties.FindProperty(id)
	if e != nil {
		if errors.Is(e, services.ErrNotFound) {
			c.CustomAbort(404, "Property not found")
		} else {
			c.CustomAbort(502, "Unable to load property")
		}
		return
	}
	if !c.shell(p.Property.PropertyName) {
		return
	}
	c.TplName = "property-details.tpl"
	c.Data["Item"] = p
	c.Data["Card"] = utils.BuildPropertyCards([]models.PropertyItem{p}, c.Images)[0]
	gallery := append([]string(nil), c.Images...)
	if len(gallery) > 0 {
		for len(gallery) < 5 {
			gallery = append(gallery, c.Images[len(gallery)%len(c.Images)])
		}
		gallery = gallery[:5]
	}
	c.Data["Gallery"] = gallery
	c.Data["PartnerURL"] = utils.PropertyURL(p.Partner)
}

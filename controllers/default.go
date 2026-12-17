package controllers

import (
	"strings"

	"github.com/beego/beego/v2/server/web"
	"rbo-feature-slider/config"
	"rbo-feature-slider/middleware"
	"rbo-feature-slider/models"
	"rbo-feature-slider/services"
)

type MainController struct {
	web.Controller
}

var pageTravelClient = services.NewTravelClientFromConfig()

func (c *MainController) Get() {
	apiKey, _ := web.AppConfig.String("api_key")

	imageServiceURL := strings.TrimRight(web.AppConfig.DefaultString("API::image_service_url", config.DefaultImageServiceURL), "/")
	if fromCtx, ok := c.Ctx.Input.GetData(middleware.ContextKeyImageServiceURL).(string); ok && fromCtx != "" {
		imageServiceURL = strings.TrimRight(fromCtx, "/")
	}

	destinations, err := pageTravelClient.FetchCatalogAsync(c.Ctx.Request.Context(), services.DefaultDestinationKeywords)
	if err != nil {
		destinations = []models.Destination{}
	}

	c.Data["PageTitle"] = "Featured Vacation Destinations | Rent By Owner"
	c.Data["Destinations"] = destinations
	if len(destinations) > 0 {
		c.Data["InitialDest"] = destinations[0]
	}
	c.Data["APIKey"] = apiKey
	c.Data["ImageServiceUrl"] = imageServiceURL
	c.TplName = "index.tpl"
}
package controllers

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/beego/beego/v2/server/web"
	"rbo-feature-slider/config"
	"rbo-feature-slider/middleware"
	"rbo-feature-slider/models"
	"rbo-feature-slider/services"
)

type APIController struct {
	web.Controller
}

var travelClient = services.NewTravelClientFromConfig()

func (c *APIController) GetActivities() {
	expectedKey, _ := web.AppConfig.String("api_key")
	providedKey := c.Ctx.Input.Header("X-Api-Key")

	if expectedKey == "" || subtle.ConstantTimeCompare([]byte(providedKey), []byte(expectedKey)) != 1 {
		c.writeJSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	location := strings.TrimSpace(c.Ctx.Input.Param(":location"))
	if location == "" {
		c.writeJSON(http.StatusBadRequest, models.ErrorResponse{Error: "location is required"})
		return
	}

	result, err := travelClient.FetchActivitiesAsync(c.Ctx.Request.Context(), location)
	if err != nil {
		c.writeJSON(http.StatusBadGateway, models.ErrorResponse{Error: err.Error()})
		return
	}

	imageServiceURL := strings.TrimRight(web.AppConfig.DefaultString("API::image_service_url", config.DefaultImageServiceURL), "/")
	if fromCtx, ok := c.Ctx.Input.GetData(middleware.ContextKeyImageServiceURL).(string); ok && fromCtx != "" {
		imageServiceURL = strings.TrimRight(fromCtx, "/")
	}

	c.Data["ImageServiceUrl"] = imageServiceURL
	middleware.ApplyImageServiceToActivities(imageServiceURL, "400x260", &result)

	c.writeJSON(http.StatusOK, result)
}

func (c *APIController) writeJSON(status int, payload any) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = payload
	_ = c.ServeJSON()
}
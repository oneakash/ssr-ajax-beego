package controllers

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"rbo-feature-slider/config"
	"rbo-feature-slider/middleware"
	"rbo-feature-slider/models"
	"rbo-feature-slider/services"

	"github.com/beego/beego/v2/server/web"
)

type APIController struct {
	web.Controller
}

var travelClient = services.NewTravelClientFromConfig()

func (c *APIController) GetDestinationProperties() {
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

	type fetchOutcome struct {
		resp models.ActivitiesAPIResponse
		err  error
	}

	outCh := make(chan fetchOutcome, 1)
	go func(reqCtx context.Context, loc string) {
		res, err := travelClient.FetchActivitiesAsync(reqCtx, loc)
		outCh <- fetchOutcome{resp: res, err: err}
	}(c.Ctx.Request.Context(), location)

	var outcome fetchOutcome
	select {
	case <-c.Ctx.Request.Context().Done():
		status := http.StatusGatewayTimeout
		if errors.Is(c.Ctx.Request.Context().Err(), context.Canceled) {
			status = http.StatusBadGateway
		}
		c.writeJSON(status, models.ErrorResponse{Error: c.Ctx.Request.Context().Err().Error()})
		return
	case outcome = <-outCh:
	}

	if outcome.err != nil {
		status := http.StatusBadGateway
		if errors.Is(outcome.err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		c.writeJSON(status, models.ErrorResponse{Error: outcome.err.Error()})
		return
	}

	imageServiceURL := strings.TrimRight(
		web.AppConfig.DefaultString("API::image_service_url", config.DefaultImageServiceURL),
		"/",
	)
	if fromCtx, ok := c.Ctx.Input.GetData(middleware.ContextKeyImageServiceURL).(string); ok && fromCtx != "" {
		imageServiceURL = strings.TrimRight(fromCtx, "/")
	}

	c.Data["ImageServiceUrl"] = imageServiceURL
	middleware.ApplyImageServiceToActivities(imageServiceURL, "400x260", &outcome.resp)

	c.writeJSON(http.StatusOK, outcome.resp)
}

func (c *APIController) writeJSON(status int, payload any) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = payload
	_ = c.ServeJSON()
}
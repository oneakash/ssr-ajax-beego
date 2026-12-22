package config

import (
	"errors"
	"strings"
	"time"

	"github.com/beego/beego/v2/server/web"
)

const (
	DefaultTravelAPIBaseURL = "https://example-travel-api.invalid"
	DefaultTravelAPIOrigin  = "example.invalid"
	DefaultImageServiceURL  = "https://example-image-service.invalid"
	DefaultTimeoutSeconds   = 8
)

type AppConfig struct {
	RunMode         string
	APIKey          string
	TravelAPIBase   string
	TravelAPIOrigin string
	ImageServiceURL string
	Timeout         time.Duration
}

func Load() (AppConfig, error) {
	runMode := strings.TrimSpace(web.AppConfig.DefaultString("runmode", "dev"))
	apiKey := strings.TrimSpace(web.AppConfig.DefaultString("api_key", ""))

	if apiKey == "" && !strings.EqualFold(runMode, "dev") {
		return AppConfig{}, errors.New("api_key must not be empty when runmode is not dev")
	}

	baseURL := strings.TrimRight(
		strings.TrimSpace(web.AppConfig.DefaultString("TravelAPI::base_url", DefaultTravelAPIBaseURL)),
		"/",
	)
	origin := strings.TrimSpace(web.AppConfig.DefaultString("TravelAPI::origin", DefaultTravelAPIOrigin))
	imgServiceURL := strings.TrimRight(
		strings.TrimSpace(web.AppConfig.DefaultString("API::image_service_url", DefaultImageServiceURL)),
		"/",
	)
	timeoutSec := web.AppConfig.DefaultInt("TravelAPI::timeout_seconds", DefaultTimeoutSeconds)
	if timeoutSec <= 0 {
		timeoutSec = DefaultTimeoutSeconds
	}

	return AppConfig{
		RunMode:         runMode,
		APIKey:          apiKey,
		TravelAPIBase:   baseURL,
		TravelAPIOrigin: origin,
		ImageServiceURL: imgServiceURL,
		Timeout:         time.Duration(timeoutSec) * time.Second,
	}, nil
}
package config

import (
	"strings"

	"github.com/beego/beego/v2/server/web"
)

const DefaultImageServiceURL = "https://imgservice.varoom.com"

type AppConfig struct {
	ImageServiceURL string
}

var Current AppConfig

func Load() AppConfig {
	raw := web.AppConfig.DefaultString("API::image_service_url", "")
	if strings.TrimSpace(raw) == "" {
		raw = web.AppConfig.DefaultString("image_service_url", DefaultImageServiceURL)
	}

	cleaned := strings.TrimRight(strings.TrimSpace(raw), "/")
	if cleaned == "" {
		cleaned = DefaultImageServiceURL
	}

	Current = AppConfig{
		ImageServiceURL: cleaned,
	}
	return Current
}
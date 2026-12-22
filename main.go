package main

import (
	"log"
	"strings"

	"rbo-feature-slider/config"
	"rbo-feature-slider/middleware"
	_ "rbo-feature-slider/routers"

	"github.com/beego/beego/v2/server/web"
)

func main() {
	if _, err := config.Load(); err != nil {
		log.Fatalf("startup configuration error: %v", err)
	}

	web.AddFuncMap("lower", strings.ToLower)
	web.AddFuncMap("hasSuffix", func(s, suffix string) bool {
		return strings.HasSuffix(strings.ToLower(s), strings.ToLower(suffix))
	})
	web.InsertFilter("/*", web.BeforeRouter, middleware.ImageServiceMiddleware)
	web.Run()
}
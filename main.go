package main

import (
	"strings"

	"github.com/beego/beego/v2/server/web"
	"rbo-feature-slider/config"
	"rbo-feature-slider/middleware"
	_ "rbo-feature-slider/routers"
)

func main() {
	config.Load()
	web.AddFuncMap("lower", strings.ToLower)
	web.AddFuncMap("hasSuffix", func(s, suffix string) bool {
		return strings.HasSuffix(strings.ToLower(s), strings.ToLower(suffix))
	})
	web.InsertFilter("/*", web.BeforeRouter, middleware.ImageServiceMiddleware)
	web.Run()
}
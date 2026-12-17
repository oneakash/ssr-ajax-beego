package routers

import (
	"github.com/beego/beego/v2/server/web"
	"rbo-feature-slider/controllers"
)

func init() {
	web.Router("/", &controllers.MainController{})
	web.Router("/api/v1/get-activities/:location", &controllers.APIController{}, "get:GetActivities")
}
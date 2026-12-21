package routers

import (
	"rbo-feature-slider/controllers"

	"github.com/beego/beego/v2/server/web"
)

func init() {
	web.Router("/", &controllers.MainController{})
	web.Router("/api/v1/destination-properties/:location", &controllers.APIController{}, "get:GetDestinationProperties")
}
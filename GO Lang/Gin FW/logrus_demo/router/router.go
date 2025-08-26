package router

import (
	"logrus_demo/config"
	"logrus_demo/middleware"
	"logrus_demo/api/controller"


	"github.com/gin-gonic/gin"
)

func Init(){
	router := NewRouter()
	router.Run(config.Appconfig.GetString("server.port"))
}

func NewRouter() *gin.Engine{
	router := gin.New()
	resource := router.Group("/api")
	resource.Use(middleware.LogRequestInfo())
	{
		resource.GET("/getData",controller.GetData)
	}
	return router
}
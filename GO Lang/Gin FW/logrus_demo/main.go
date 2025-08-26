package main

import (
	"logrus_demo/config"
	"logrus_demo/logger"
	"logrus_demo/router"
)


func main(){
	config.Init()
	config.Appconfig = config.GetConfig()
	logger.Init()
	logger.InfoLn("Logger Initialised Succesfully")

	logger.InfoLn("Started Router Initialising")
	router.Init()
	logger.InfoLn("Router Initialising Successfully")
}
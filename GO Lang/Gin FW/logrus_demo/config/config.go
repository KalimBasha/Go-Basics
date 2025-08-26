package config

import (
	"github.com/spf13/viper" //viper is used to read the different formats of file 
	"log"
)

var config *viper.Viper

var Appconfig *viper.Viper

func Init() {
	var err error
	config = viper.New()
	config.SetConfigType("yaml")
	config.SetConfigName("config")
	config.AddConfigPath("config/")

	err = config.ReadInConfig()
	if err != nil {
		log.Fatal("error on parsing configuration file",err.Error())
	}
}

func GetConfig() *viper.Viper{
	return config
}
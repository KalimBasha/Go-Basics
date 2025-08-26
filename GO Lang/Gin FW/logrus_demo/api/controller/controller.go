package controller

import (
	"encoding/json"
	"logrus_demo/logger"
	"net/http"
	"logrus_demo/api/model"

	"github.com/gin-gonic/gin"
)

func GetData(c *gin.Context){
	model := model.GetData{
		Name : "kalim",
		Age : 23,
		City : "Tvm",
		Pincode : 709,
	}
	j, _ := json.Marshal(model)
	logger.LogInfo("In GetData",c)
	c.JSON(http.StatusOK,gin.H{
		"Data":string(j),
	})
}
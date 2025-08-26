package handlers

import (
	"API_USING_ECHO/cmd/api/service"
	"net/http"
	"strconv"
	"github.com/labstack/echo/v4"
)

func PostIndexHandler(c echo.Context) error {
	data,err := service.GetAll()
	if err != nil{
		c.String(http.StatusBadGateway,"Unable to process Data")
	}
	res := make(map[string]any)
	res["status"] = "ok"
	res["data"] = data
	return c.JSON(http.StatusOK,res)
}

func PostSingleHandler(e echo.Context) error {
	id := e.Param("id")
	idx,err := strconv.Atoi(id)
	if err != nil {
		e.String(http.StatusOK,"Unable to process data")
	}
	data,err := service.GetById(idx)
	if err != nil {
		e.String(http.StatusOK,"Unable to process Data")
	}
	res := make(map[string]any)
	res["status"] = "ok"
	res["data"] = data
	return e.JSON(http.StatusOK,res)
}
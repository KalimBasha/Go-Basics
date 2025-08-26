package main

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main(){
	e := echo.New()

	// Echo does not have a echo.Default like Gin.This does not automatically include logger or recovery. You must add them manually.
	// e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	//Routing
	e.POST("/",createData)
	e.GET("/",getData)
	e.GET("/:id",UrlData)

	e.Logger.Fatal(e.Start(":8000"))
}

var Datas = []map[string]string{{"id":"1","name":"Kalim","Gender":"Male"},{"id":"2","name":"Susmiii","Gender":"Female"}}

// Creating data and appending it to that slice
func createData(e echo.Context) error{
	data := new(map[string]string)
	if err := e.Bind(data);err!=nil{
		return err
	}
	Datas = append(Datas, *data)
	fmt.Println(Datas)
	return e.JSON(http.StatusOK,map[string]string{
		"data":"Created Successfully....",
	})
}


// Getting data from a slice
func getData(e echo.Context) error{
	return e.JSON(http.StatusOK,Datas)
}


//Getting url data 
func UrlData(e echo.Context) error{
	id := e.Param("id")
	for _,i:=range Datas{
		data := id
	}
	return e.JSON(http.StatusOK,data)
}
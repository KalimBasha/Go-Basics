package main

import (
	"net/http"
	"github.com/labstack/echo/v4"
)

func main(){
	e := echo.New() //creating a server

	e.GET("/hello",hello) //creating a api endpoint(Route)

	e.Logger.Fatal(e.Start(":8000")) //running the server along with logging (Fatal will stop the server if any error occurs. Start is to run the server)
}

func hello(c echo.Context) error{
	return c.String(http.StatusOK,"Hello World")
}
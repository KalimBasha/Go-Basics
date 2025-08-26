package main

import (
	"crud/initializers"
	"crud/routes"

	"github.com/gin-gonic/gin"
)

func init(){
	initializers.LoadEnvVariables()
	initializers.ConnectDB()
}

func main(){
	r := gin.Default()

	// calling the routes function from here 
	routes.TodoGroup(r)

	r.Run()
}
package main

import (
	"budgeting_app/cmd/api/handlers"
	"budgeting_app/cmd/api/middlewares"
	"budgeting_app/common"
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Application struct {
	logger  echo.Logger
	server  *echo.Echo
	handler handlers.Handler
}

func main() {
	e := echo.New()

	err := godotenv.Load() // to load the environment variables at the time of program execution
	if err != nil {
		e.Logger.Fatal("Error loading .env file")
	}

	db, err := common.MyDB() // this function will return the db instance
	if err != nil {
		e.Logger.Fatal(err.Error())
	}

	h := handlers.Handler{
		DB: db,
	} // initializing the handler with db instance

	app := &Application{
		logger:  e.Logger,
		server:  e,
		handler: h,
	} // initializing our application

	e.Use(middleware.Logger(), middlewares.CustomMiddleware) //using middleware for logger function and a custom middleware

	app.routes() //we're calling the routes function here by passing handler to it as we're using pointer receiver as application

	fmt.Println(app)

	port := os.Getenv("PORT_NUMBER")
	add := fmt.Sprintf("localhost:%v", port)
	e.Logger.Fatal(e.Start(add))
}

func (app *Application) routes() {
	app.server.GET("/health", app.handler.HealthCheck)
	app.server.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Welcome to muy budgeting App!!!...")
	})
	app.server.POST("/register",app.handler.RegisterHandler)
}

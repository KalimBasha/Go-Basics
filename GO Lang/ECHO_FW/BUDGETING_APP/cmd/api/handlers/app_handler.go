package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func(h *Handler)/*pointer receiver and from here we can access all its methods*/ HealthCheck(e echo.Context) error {
	HealthcheckStruct := struct{
		Health bool `json:"health"`
	}{
		Health: true,
	}
	return e.JSON(http.StatusOK,HealthcheckStruct)
}
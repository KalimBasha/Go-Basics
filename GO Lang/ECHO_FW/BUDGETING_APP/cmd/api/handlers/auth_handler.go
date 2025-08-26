package handlers

import (
	"budgeting_app/cmd/api/requests"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *Handler) RegisterHandler(e echo.Context) error {
	//Bind Request body
	payload := new(requests.RegisterUserRequest) //new method is also like pointer to refer the address
	if err := (&echo.DefaultBinder{}).BindBody(e, payload); err != nil {
		e.Logger().Error(err)
		return e.String(http.StatusBadRequest, "bad rqeuest")
	}
	e.Logger().Info(payload)

	//validation
	return e.String(http.StatusOK, "good request")

}

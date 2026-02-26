package router

import (
	"github.com/labstack/echo/v4"

	"task-1/internal/user/handler"
)

func RegisterRoutes(e *echo.Echo, h *handler.Handler) {

	e.POST("/api/createuser", h.CreateUser)
	e.GET("/api/user", h.GetUser)
	e.PUT("/api/updateuser", h.UpdateUser)
	e.DELETE("/api/deleteuser", h.DeleteUser)
}

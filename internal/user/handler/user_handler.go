package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"
	"net/http"
	"task-1/internal/user/model"
	"task-1/internal/user/repository"
)

type (
	Handler struct {
		Repo repository.Repository
	}
)

func NewUserHandler(rp repository.Repository) *Handler {

	return &Handler{
		Repo: rp,
	}

}

func (h *Handler) CreateUser(c echo.Context) error {

	var user model.User

	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	id, err := h.Repo.InsertUser(c.Request().Context(), &user)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"id": id,
	})
}

func (h *Handler) GetUser(c echo.Context) error {
	idnum := c.QueryParam("idnum")

	if len(idnum) > 50 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid idnum parameter",
		})
	}

	users, err := h.Repo.GetUserWithParam(c.Request().Context(), idnum)
	if err != nil {

		log.Printf("GetUser error: %v", err)

		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}

	return c.JSON(http.StatusOK, users)
}

func (h *Handler) UpdateUser(c echo.Context) error {

	var user model.User

	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	id, err := h.Repo.UpdateUser(c.Request().Context(), &user)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"updated_id": id,
	})
}

func (h *Handler) DeleteUser(c echo.Context) error {

	var user model.User

	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	id, err := h.Repo.DeleteUser(c.Request().Context(), user.IDNum)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"deleted_id": id,
	})
}

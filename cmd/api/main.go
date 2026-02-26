package main

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"os"
	"task-1/internal/database"
	"task-1/internal/router"
	"task-1/internal/user/handler"
	"task-1/internal/user/repository"
)

func main() {

	db, err := database.GetDB()

	if err != nil {
		log.Fatal().Msg(err.Error())
	}

	repo := repository.NewUserRepository(db)
	h := handler.NewUserHandler(repo)

	app := echo.New()

	app.Use(middleware.Secure())

	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	log.Logger = log.Output(zerolog.ConsoleWriter{
		Out: os.Stderr,
	})

	app.Use(func(next echo.HandlerFunc) echo.HandlerFunc {

		return func(c echo.Context) error {

			log.Info().
				Str("Method", c.Request().Method).
				Str("Path", c.Request().URL.Path).
				Str("Ip", c.RealIP()).
				Msg("Request received")

			return next(c)
		}

	})

	router.RegisterRoutes(app, h)

	err = app.Start(":8024")

	if err != nil {

		log.Fatal().Msg(err.Error())
	}
}

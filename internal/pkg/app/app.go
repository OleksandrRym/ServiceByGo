package app

import (
	"awesomeProject3/internal/app/endpoint"
	"awesomeProject3/internal/app/mw"
	"awesomeProject3/internal/app/service"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

const (
	GET_TIME_PORT = 8080
	GET_TIME_PATH = "/time"
	GET_ASK_PATH  = "/ask"
)

type App struct {
	e    *endpoint.Endpoint
	s    *service.Service
	d    *service.Database
	echo *echo.Echo
}

func New() (*App, error) {
	a := &App{}
	a.s = service.New()
	a.e = endpoint.New(a.s)
	a.echo = echo.New()

	a.echo.Use(mw.RoleChecker)
	a.echo.GET(GET_TIME_PATH, a.e.Status)
	a.echo.GET(GET_ASK_PATH, a.e.Ask)

	return a, nil
}

func (a *App) Run() error {
	fmt.Println("server running")
	err := a.echo.Start(":" + strconv.Itoa(GET_TIME_PORT))

	if err != nil {
		log.Fatal("GG")
	}
	return nil
}

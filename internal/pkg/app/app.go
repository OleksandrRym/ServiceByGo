package app

import (
	"awesomeProject3/internal/app/endpoint"
	"awesomeProject3/internal/app/mw"
	"awesomeProject3/internal/app/service/computed"
	"awesomeProject3/internal/app/service/dao"
	"awesomeProject3/internal/app/service/llm"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

const (
	GET_TIME_PORT = 8080
	GET_TIME_PATH = "/time"
	GET_ASK_PATH  = "/ask"
	GET_DB_PATH   = "/db"
)

type App struct {
	e    *endpoint.Endpoint
	echo *echo.Echo
}

func New() (*App, error) {
	cp := &computed.ComputedServiceImpl{}
	db := &dao.DatabaseServiceImpl{}
	lm := &llm.OllamaServiceImpl{}
	a := &App{
		e: &endpoint.Endpoint{
			Llm: lm,
			Db:  db,
			Cp:  cp,
		},
		echo: echo.New(),
	}
	a.echo.Use(mw.RoleChecker)
	a.registerRoutes()

	return a, nil
}

func (a *App) registerRoutes() {
	a.echo.GET(GET_TIME_PATH, a.e.Status)
	a.echo.GET(GET_ASK_PATH, a.e.Ask)
	a.echo.GET(GET_DB_PATH, a.e.GoToDb)
}

func (a *App) Run() error {
	fmt.Println("server running")
	err := a.echo.Start(":" + strconv.Itoa(GET_TIME_PORT))

	if err != nil {
		log.Fatal("GG")
	}
	return nil
}

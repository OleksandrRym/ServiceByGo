package endpoint

import (
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

type DatabaseService interface {
	GetTime() (error, time.Time)
}
type OllamaService interface {
	AskQuestions() (string, error)
}
type ComputedService interface {
	DaysBefore() int64
}
type Endpoint struct {
	Llm OllamaService
	Db  DatabaseService
	Cp  ComputedService
}

func (e *Endpoint) Status(ctx echo.Context) error {
	d := e.Cp.DaysBefore()

	s := fmt.Sprintf("count of days: %s", d)

	err := ctx.String(http.StatusOK, s)
	if err != nil {
		log.Fatal("GG")
	}
	return err
}

func (e *Endpoint) Ask(ctx echo.Context) error {
	s, err := e.Llm.AskQuestions()
	if err != nil {
		log.Fatal("GG")
	}
	ctx.String(http.StatusOK, s)
	return err
}

func (e *Endpoint) GoToDb(ctx echo.Context) error {
	err, res := e.Db.GetTime()
	if err != nil {
		log.Fatal("GG")
	}
	fmt.Println("Connected! Time:", res)

	ctx.String(http.StatusOK, res.Format("02.01.2006"))

	return err
}

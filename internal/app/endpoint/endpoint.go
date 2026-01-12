package endpoint

import (
	"awesomeProject3/internal/app/service"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

type Service interface {
	GetDaysBefore() int64
	AskQuestions() (string, error)
}
type Endpoint struct {
	s Service
}

func New(s *service.Service) *Endpoint {
	return &Endpoint{
		s: s,
	}
}

func (e *Endpoint) Status(ctx echo.Context) error {
	d := e.s.GetDaysBefore()

	s := fmt.Sprintf("count of days: %s", d)

	err := ctx.String(http.StatusOK, s)
	if err != nil {
		log.Fatal("GG")
	}
	return err
}

func (e *Endpoint) Ask(ctx echo.Context) error {
	s, err := e.s.AskQuestions()
	if err != nil {
		log.Fatal("GG")
	}
	ctx.String(http.StatusOK, s)
	return err
}

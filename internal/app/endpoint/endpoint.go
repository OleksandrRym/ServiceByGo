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

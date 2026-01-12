package mw

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

const (
	ADMIN_ROLE = "admin"
)

func RoleChecker(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		val := ctx.Request().Header.Get("Role")
		if val == ADMIN_ROLE {
			log.Info("make details about llm")
		}

		err := next(ctx)

		if err != nil {
			return err
		}
		return nil
	}
}

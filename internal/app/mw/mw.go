package mw

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

func RoleChecker(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		val := ctx.Request().Header.Get("Role")
		if val == "admin" {
			log.Info("red button user detected")
		}

		err := next(ctx)

		if err != nil {
			return err
		}
		return nil
	}
}

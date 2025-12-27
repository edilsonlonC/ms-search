package controller

import "github.com/labstack/echo/v4"

type HealthController struct {
}

func (hc *HealthController) Health(c echo.Context) error {
	return c.JSON(200, map[string]string{"status": "ok"})
}

func NewHealthController() *HealthController {
	return &HealthController{}
}

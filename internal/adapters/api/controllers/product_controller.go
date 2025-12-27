package controller

import (
	"ms-search-products/internal/adapters/errors"
	"ms-search-products/internal/core/services"

	"github.com/labstack/echo/v4"
)

type ProductController struct {
	productService *services.ProductService
}

func (pc *ProductController) Search(c echo.Context) error {
	query := c.QueryParam("q")
	result, err := pc.productService.Search(c.Request().Context(), query)
	if err != nil {
		httpErr := handler_errors.Handler(err)
		return c.JSON(httpErr.Code, httpErr)
	}
	return c.JSON(200, result)

}

func NewProductController(
	ps *services.ProductService,
) *ProductController {
	return &ProductController{
		productService: ps,
	}
}

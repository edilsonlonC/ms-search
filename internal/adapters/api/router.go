package api

import (
	"ms-search-products/internal/adapters/api/controllers"
	"ms-search-products/internal/adapters/logger"
	repositories_impl "ms-search-products/internal/adapters/repositories"
	"ms-search-products/internal/core/services"

	"github.com/labstack/echo/v4"
)

type Router struct {
	echo *echo.Echo
}

func (r *Router) InitRoutes() {
	logger := logger.NewLogger()
	productGroup := r.echo.Group("/products")
	healthGroup := r.echo.Group("/health")
	productRepository := repositories_impl.NewElasticRepository(logger)
	healthController := controller.NewHealthController()
	productService := services.NewProductService(productRepository, logger)
	productController := controller.NewProductController(productService)
	productGroup.GET("/search", productController.Search)
	healthGroup.GET("/ping", healthController.Health)
}

func NewRouter(echo *echo.Echo) *Router {
	return &Router{
		echo: echo,
	}
}

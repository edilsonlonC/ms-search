package repositories

import (
	"context"
	"ms-search-products/internal/core/domain/models"
)

type ProductRepository interface {
	GetProducts(ctx context.Context, query string) ([]models.Product, error)
	CreateProduct(ctx context.Context, product models.Product) error
}

package services

import (
	"context"
	model_errors "ms-search-products/internal/core/domain/errors"
	domain_logger "ms-search-products/internal/core/domain/logger"
	"ms-search-products/internal/core/domain/models"
	"ms-search-products/internal/core/ports/repositories"
)

type ProductService struct {
	pr     repositories.ProductRepository
	logger domain_logger.Logger
}

func (ps *ProductService) Create(product models.Product) error {
	return nil
}

func (ps *ProductService) Search(ctx context.Context, search string) ([]string, error) {
	product, err := ps.pr.GetProducts(ctx, search)
	if err != nil {
		return nil, model_errors.UnexpectedError
	}
	var products []string
	for _, p := range product {
		products = append(products, p.Id)
	}
	ps.logger.Info(products)
	return products, nil
}

func NewProductService(pr repositories.ProductRepository, logger domain_logger.Logger) *ProductService {
	return &ProductService{
		pr:     pr,
		logger: logger,
	}
}

package repositories_impl

import (
	"context"
	"encoding/json"
	"log"
	domain_logger "ms-search-products/internal/core/domain/logger"
	"ms-search-products/internal/core/domain/models"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/typedapi/core/search"
	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
)

type ElasticRepository struct {
	client *elasticsearch.TypedClient
	logger domain_logger.Logger
}

func (e *ElasticRepository) GetProducts(ctx context.Context, query string) ([]models.Product, error) {
	var products []models.Product
	e.logger.Info("Stargint to search products with query: ", query)
	result, err := e.client.Search().Index("products").Request(&search.Request{
		Query: &types.Query{Match: map[string]types.MatchQuery{
			"description": {
				Query: query,
			},
		}},
	}).Do(ctx)
	if err != nil {
		return nil, err
	}
	for _, hit := range result.Hits.Hits {
		var product models.Product
		json.Unmarshal(hit.Source_, &product)
		products = append(products, product)
	}
	return products, nil
}

func (e *ElasticRepository) CreateProduct(ctx context.Context, product models.Product) error {
	_, err := e.client.Index("products").Id(product.Id).Request(product).Do(ctx)
	if err != nil {
		return err
	}
	return nil
}
func (e *ElasticRepository) CreateIndex(ctx context.Context) error {
	_, err := e.client.Indices.Create("products").Do(ctx)
	if err != nil {
		return err
	}
	return nil
}

func NewElasticRepository(logger domain_logger.Logger) *ElasticRepository {
	client, err := elasticsearch.NewTypedClient(elasticsearch.Config{
		Addresses: []string{"http://localhost:9200"},
	})
	if err != nil {
		log.Fatal(err)
	}

	elasticRepository := ElasticRepository{
		client: client,
		logger: logger,
	}

	return &elasticRepository
}

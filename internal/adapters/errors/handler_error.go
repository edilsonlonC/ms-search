package handler_errors

import (
	"errors"
	"ms-search-products/internal/adapters/errors/http_errors"
	model_errors "ms-search-products/internal/core/domain/errors"
)

func Handler(err error) *http_errors.HttpError {
	switch {
	case errors.Is(err, model_errors.UnexpectedError):
		return http_errors.NewHttpError(500, err.Error())
	default:
		return http_errors.NewHttpError(500, "Internal Server Error")
	}
}

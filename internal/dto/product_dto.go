package dto

import "github.com/riyaskmeethal/product-aggregater-api/internal/domain"

type ProductRequest struct {
	Query   string `form:"query"`
	Page    int    `form:"page"`
	PerPage int    `form:"perPage"`
}

type ProductsResponse struct {
	SearchID        string           `json:"search_id,omitempty"`
	Status          string           `json:"status,omitempty"`
	Message         string           `json:"message"`
	Query           string           `json:"query,omitempty"`
	Products        []domain.Product `json:"products,omitempty"`
	FailedProviders []string         `json:"failed_providers,omitempty"`
}

type SearchHistory struct {
	SearchID        string           `json:"search_id,omitempty"`
	Status          string           `json:"status,omitempty"`
	Query           string           `json:"query,omitempty"`
	Count           int              `json:"count,omitempty"`
	TimeStamp       int64            `json:"timestamp,omitempty"`
	Products        []domain.Product `json:"products,omitempty"`
	FailedProviders []string         `json:"failed_providers,omitempty"`
}

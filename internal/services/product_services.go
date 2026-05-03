package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/riyaskmeethal/product-aggregater-api/internal/domain"
	"github.com/riyaskmeethal/product-aggregater-api/internal/dto"
)

type httpClientInterface interface {
	Search(ctx context.Context, provider, url, search string, page, perPage int) (p []domain.Product, err error)
}

type repositoryInterface interface {
	GetHistory(ctx context.Context) ([]dto.SearchHistory, error)
	GetHistoryById(ctx context.Context, id string) (*dto.SearchHistory, error)
	InsertHistory(ctx context.Context, history dto.SearchHistory)
}

type ProductServices struct {
	httpClient httpClientInterface
	providers  map[string]string
	repo       repositoryInterface
}

func NewProductServices(client httpClientInterface, repo repositoryInterface, providers map[string]string) *ProductServices {
	log.Println(providers)
	return &ProductServices{
		httpClient: client,
		providers:  providers,
		repo:       repo,
	}
}

func (s *ProductServices) GetProducts(ctx context.Context, search string, page, perPage int) ([]domain.Product, []string, error) {
	wg := sync.WaitGroup{}
	mu := sync.Mutex{}

	var products []domain.Product
	var failedProviders []string

	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	sem := make(chan struct{}, 3)

	log.Println(s.providers)

	for provider, url := range s.providers {

		wg.Add(1)
		go func(provider, url string) {

			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			p, err := s.httpClient.Search(ctx, provider, url, search, page, perPage)
			if err != nil {
				mu.Lock()
				failedProviders = append(failedProviders, provider)
				mu.Unlock()
				log.Println(err.Error(), failedProviders)
				return
			}
			mu.Lock()
			products = append(products, p...)
			mu.Unlock()

		}(provider, url)

	}
	wg.Wait()

	if len(products) == 0 {
		log.Println("all providers failed")
		return nil, failedProviders, fmt.Errorf("all providers failed")
	}

	if page < 1 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 10
	}

	start := (page - 1) * perPage
	end := start + perPage

	if start >= len(products) {
		return []domain.Product{}, []string{}, errors.New("no data in this page")
	}
	if end > len(products) {
		end = len(products)
	}

	return products, failedProviders, nil

}

func (s *ProductServices) GetHistory(ctx context.Context) ([]dto.SearchHistory, error) {

	return s.repo.GetHistory(ctx)

}

func (s *ProductServices) GetHistoryById(ctx context.Context, id string) (*dto.SearchHistory, error) {
	return s.repo.GetHistoryById(ctx, id)

}

func (s *ProductServices) InsertHistory(ctx context.Context, p *dto.ProductsResponse) {

	history := dto.SearchHistory{
		SearchID:        p.SearchID,
		Query:           p.Query,
		Count:           len(p.Products),
		TimeStamp:       time.Now().UnixMilli(),
		Products:        p.Products,
		FailedProviders: p.FailedProviders,
	}

	s.repo.InsertHistory(ctx, history)

}

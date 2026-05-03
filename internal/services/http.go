package services

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/riyaskmeethal/product-aggregater-api/internal/domain"
)

type HttpClient struct {
	client *http.Client
}

func NewHTTPClient() *HttpClient {

	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &HttpClient{
		client: &http.Client{
			Timeout:   10 * time.Second,
			Transport: transport,
		},
	}
}

func (t HttpClient) Search(ctx context.Context, provider, url, search string, page, perPage int) (p []domain.Product, err error) {
	log.Println("provider failed")
	return nil, errors.New("provider failed")
}

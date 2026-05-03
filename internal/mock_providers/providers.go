package mockproviders

import (
	"context"
	"log"
	"math/rand"
	"time"

	"github.com/riyaskmeethal/product-aggregater-api/internal/domain"
)

var delay []time.Duration = []time.Duration{800 * time.Microsecond, 1000 * time.Microsecond, 800 * time.Microsecond, 600 * time.Microsecond}
var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func randomDelay() time.Duration {
	return delay[rng.Intn(len(delay))]
}

type mockClientInterface interface {
	Search(ctx context.Context, search string, limit, perPage int) (p []domain.Product, err error)
}

type HttpMoclClient struct {
	provider map[string]mockClientInterface
}

func NewHttpMockClient() *HttpMoclClient {
	providers := make(map[string]mockClientInterface)
	providers["amazone"] = NewAmazone()
	providers["temu"] = NewTemu()
	providers["trendyol"] = NewTrendyol()

	return &HttpMoclClient{
		provider: providers,
	}
}

func (mc *HttpMoclClient) Search(ctx context.Context, provider, url, search string, page, perPage int) (p []domain.Product, err error) {

	resultChan := make(chan []domain.Product, 1)
	errCh := make(chan error, 1)
	go func() {
		products, err := mc.provider[provider].Search(ctx, search, page, perPage)
		if err != nil {
			errCh <- err
			return
		}
		resultChan <- products
	}()

	select {
	case err := <-errCh:
		log.Println(err)
		return nil, err
	case result := <-resultChan:
		log.Println(resultChan)
		return result, nil
	case <-ctx.Done():
		log.Println("context done")
		return nil, ctx.Err()

	}
}

type Amazone struct {
	products []domain.Product
}

type Trendyol struct {
	products []domain.Product
}

type Temu struct {
	products []domain.Product
}

func (t Trendyol) Search(ctx context.Context, search string, page, perPage int) (p []domain.Product, err error) {

	delay := randomDelay()
	time.Sleep(delay)

	for _, product := range t.products {
		if product.Name == search {
			p = append(p, product)
		}
	}
	return
}

func (a Amazone) Search(ctx context.Context, search string, limit, perPage int) (p []domain.Product, err error) {
	delay := randomDelay()
	time.Sleep(delay)

	for _, product := range a.products {
		if product.Name == search {

			p = append(p, product)
		}
	}
	return
}

func (t Temu) Search(ctx context.Context, search string, limit, perPage int) (p []domain.Product, err error) {
	delay := randomDelay()
	time.Sleep(delay)

	for _, product := range t.products {
		if product.Name == search {

			p = append(p, product)
		}
	}
	return
}

func NewAmazone() Amazone {
	return Amazone{
		products: []domain.Product{
			{ProductID: "1", Sku: "AMZ-1", Name: "Laptop", Price: 1000, Currency: "USD", Provider: "Amazone"},
			{ProductID: "2", Sku: "AMZ-2", Name: "Phone", Price: 500, Currency: "USD", Provider: "Amazone"},
			{ProductID: "3", Sku: "TRY-1", Name: "T-Shirt", Price: 20, Currency: "USD", Provider: "Amazone"},
			{ProductID: "4", Sku: "TRY-2", Name: "Shoes", Price: 80, Currency: "USD", Provider: "Amazone"},
			{ProductID: "5", Sku: "TEM-1", Name: "Watch", Price: 50, Currency: "USD", Provider: "Amazone"},
			{ProductID: "6", Sku: "TEM-2", Name: "Headphones", Price: 30, Currency: "USD", Provider: "Amazone"},
		},
	}
}

func NewTrendyol() Trendyol {
	return Trendyol{
		products: []domain.Product{
			{ProductID: "3", Sku: "TRY-1", Name: "T-Shirt", Price: 20, Currency: "USD", Provider: "Trendyol"},
			{ProductID: "4", Sku: "TRY-2", Name: "Shoes", Price: 80, Currency: "USD", Provider: "Trendyol"},
			{ProductID: "1", Sku: "AMZ-1", Name: "Laptop", Price: 1000, Currency: "USD", Provider: "Trendyol"},
			{ProductID: "2", Sku: "AMZ-2", Name: "Phone", Price: 500, Currency: "USD", Provider: "Trendyol"},
			{ProductID: "5", Sku: "TEM-1", Name: "Watch", Price: 50, Currency: "USD", Provider: "Trendyol"},
			{ProductID: "6", Sku: "TEM-2", Name: "Headphones", Price: 30, Currency: "USD", Provider: "Trendyol"},
		},
	}
}

func NewTemu() Temu {
	return Temu{
		products: []domain.Product{
			{ProductID: "5", Sku: "TEM-1", Name: "Watch", Price: 50, Currency: "USD", Provider: "Temu"},
			{ProductID: "6", Sku: "TEM-2", Name: "Headphones", Price: 30, Currency: "USD", Provider: "Temu"},
			{ProductID: "1", Sku: "AMZ-1", Name: "Laptop", Price: 1000, Currency: "USD", Provider: "Temu"},
			{ProductID: "2", Sku: "AMZ-2", Name: "Phone", Price: 500, Currency: "USD", Provider: "Temu"},
			{ProductID: "3", Sku: "TRY-1", Name: "T-Shirt", Price: 20, Currency: "USD", Provider: "Temu"},
			{ProductID: "4", Sku: "TRY-2", Name: "Shoes", Price: 80, Currency: "USD", Provider: "Temu"},
		},
	}
}

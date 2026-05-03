package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	mockproviders "github.com/riyaskmeethal/product-aggregater-api/internal/mock_providers"
	"github.com/riyaskmeethal/product-aggregater-api/internal/repository"
	"github.com/riyaskmeethal/product-aggregater-api/internal/services"
)

func TestSaerchHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := repository.NewRepository()

	httpClient := mockproviders.NewHttpMockClient()

	providers := make(map[string]string)
	providers["amazone"] = "amazone.com"
	providers["temu"] = "temu.com"
	providers["trendyol"] = "trendyol.com"

	service := services.NewProductServices(httpClient, repo, providers)

	handler := NewProductHandler(service)

	router := NewRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/search?query=Laptop&page=1&perPage=2", nil)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

}

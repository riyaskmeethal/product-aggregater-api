package handlers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/riyaskmeethal/product-aggregater-api/internal/domain"
	"github.com/riyaskmeethal/product-aggregater-api/internal/dto"
)

type ProductServiceInterface interface {
	GetProducts(ctx context.Context, search string, limit, perPage int) ([]domain.Product, []string, error)
	GetHistory(ctx context.Context) ([]dto.SearchHistory, error)
	GetHistoryById(ctx context.Context, id string) (*dto.SearchHistory, error)
	InsertHistory(ctx context.Context, p *dto.ProductsResponse)
}

type ProductHandler struct {
	productService ProductServiceInterface
}

func NewProductHandler(productService ProductServiceInterface) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (ph *ProductHandler) SearchProduct(c *gin.Context) {

	var (
		req  dto.ProductRequest
		resp dto.ProductsResponse
	)
	resp.Query = req.Query

	if err := c.BindQuery(&req); err != nil || req.Query == "" {
		resp.Status = "failed"
		resp.Message = "invalid search parameters"
		c.JSON(http.StatusBadRequest, resp)
		return
	}

	fmt.Println(req)

	products, failedProviders, err := ph.productService.GetProducts(c.Request.Context(), req.Query, req.Page, req.PerPage)
	if err != nil {
		resp.Status = "failed"
		resp.Message = "search failed : " + err.Error()
		resp.FailedProviders = failedProviders
		c.JSON(http.StatusBadRequest, resp)
		return
	}

	resp.SearchID = uuid.New().String()
	resp.Status = "success"
	resp.Products = products
	resp.FailedProviders = failedProviders

	ph.productService.InsertHistory(c.Request.Context(), &resp)
	c.JSON(http.StatusOK, resp)

}

func (ph *ProductHandler) GetHistory(c *gin.Context) {

	id := c.Param("id")

	if id == "" {
		history, err := ph.productService.GetHistory(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"status": "failed", "message": "no history found"})
			return
		}
		c.JSON(http.StatusOK, history)
		return
	}

	history, err := ph.productService.GetHistoryById(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "failed", "message": "no history found"})
		return
	}
	c.JSON(http.StatusOK, history)

}

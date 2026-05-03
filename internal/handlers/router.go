package handlers

import "github.com/gin-gonic/gin"

func NewRouter(h *ProductHandler) *gin.Engine {

	router := gin.Default()

	router.GET("/search", h.SearchProduct)

	router.GET("/history", h.GetHistory)

	router.GET("/history/:id", h.GetHistory)

	return router
}

package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/ajaykakodia/oolio-backend-challenge/internal/domain"
	"github.com/ajaykakodia/oolio-backend-challenge/internal/store"
	"github.com/gin-gonic/gin"
)

// ProductStore defines the interface for product storage operations
type ProductStore interface {
	// GetAllProducts returns all products
	GetAllProducts(ctx context.Context) ([]domain.Product, error)
	// GetProductByID returns a product by its ID
	GetProductByID(ctx context.Context, id string) (*domain.Product, error)
}

// ProductHandler contains all HTTP handlers related to products
type ProductHandler struct {
	productStore ProductStore
}

// NewProductHandler creates a new ProductHandler instance with dependencies
func NewProductHandler(productStore ProductStore) *ProductHandler {
	return &ProductHandler{
		productStore: productStore,
	}
}

// GetProducts returns all products
func (h *ProductHandler) GetProducts(c *gin.Context) {
	products, err := h.productStore.GetAllProducts(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ApiResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to retrieve products",
			Type:    "error",
		})
		return
	}

	c.JSON(http.StatusOK, products)
}

// GetProductByID returns a single product by ID
func (h *ProductHandler) GetProductByID(c *gin.Context) {
	productID := c.Param("productId")

	// Validate product ID
	if productID == "" {
		c.JSON(http.StatusBadRequest, domain.ApiResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid ID supplied",
			Type:    "error",
		})
		return
	}

	product, err := h.productStore.GetProductByID(c.Request.Context(), productID)
	if err != nil {
		if errors.Is(err, store.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, domain.ApiResponse{
				Code:    http.StatusNotFound,
				Message: "Product not found",
				Type:    "error",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, domain.ApiResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to retrieve product",
			Type:    "error",
		})
		return
	}

	c.JSON(http.StatusOK, product)
}

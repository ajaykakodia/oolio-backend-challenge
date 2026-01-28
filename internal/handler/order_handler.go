package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/ajaykakodia/oolio-backend-challenge/internal/domain"
	"github.com/ajaykakodia/oolio-backend-challenge/internal/store"
	"github.com/gin-gonic/gin"
)

// OrderStore defines the interface for order storage operations
type OrderStore interface {
	// CreateOrder creates a new order and returns the created order
	CreateOrder(ctx context.Context, order domain.Order) (*domain.Order, error)
}

// CouponStore defines the interface for coupon storage and validation operations
type CouponStore interface {
	// ValidateCoupon checks if a coupon code is valid
	ValidateCoupon(ctx context.Context, code string) (bool, error)
	// ConsumeCoupon validates and consumes a coupon, returning error if invalid
	ConsumeCoupon(ctx context.Context, code string) error
}

// OrderHandler contains all HTTP handlers related to orders
type OrderHandler struct {
	orderStore   OrderStore
	couponStore  CouponStore
	productStore ProductStore
}

// NewOrderHandler creates a new OrderHandler instance with dependencies
func NewOrderHandler(orderStore OrderStore, couponStore CouponStore, productStore ProductStore) *OrderHandler {
	return &OrderHandler{
		orderStore:   orderStore,
		couponStore:  couponStore,
		productStore: productStore,
	}
}

// PlaceOrder handles POST /order - creates a new order
func (h *OrderHandler) PlaceOrder(c *gin.Context) {
	var orderReq domain.OrderReq

	// Bind and validate JSON request body
	if err := c.ShouldBindJSON(&orderReq); err != nil {
		c.JSON(http.StatusBadRequest, domain.ApiResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid input",
			Type:    "error",
		})
		return
	}

	// Validate items
	if len(orderReq.Items) == 0 {
		c.JSON(http.StatusUnprocessableEntity, domain.ApiResponse{
			Code:    http.StatusUnprocessableEntity,
			Message: "Validation exception: items cannot be empty",
			Type:    "error",
		})
		return
	}

	// Validate coupon code if provided
	if orderReq.CouponCode != "" {
		if err := h.couponStore.ConsumeCoupon(c.Request.Context(), orderReq.CouponCode); err != nil {
			if errors.Is(err, store.ErrCouponInvalid) {
				c.JSON(http.StatusUnprocessableEntity, domain.ApiResponse{
					Code:    http.StatusUnprocessableEntity,
					Message: "Coupon is not valid",
					Type:    "error",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, domain.ApiResponse{
				Code:    http.StatusInternalServerError,
				Message: "Failed to validate coupon",
				Type:    "error",
			})
			return
		}
	}

	// Validate each item and collect products
	var products []domain.Product
	for _, item := range orderReq.Items {
		if item.ProductID == "" {
			c.JSON(http.StatusUnprocessableEntity, domain.ApiResponse{
				Code:    http.StatusUnprocessableEntity,
				Message: "Validation exception: productId is required",
				Type:    "error",
			})
			return
		}
		if item.Quantity <= 0 {
			c.JSON(http.StatusUnprocessableEntity, domain.ApiResponse{
				Code:    http.StatusUnprocessableEntity,
				Message: "Validation exception: quantity must be greater than 0",
				Type:    "error",
			})
			return
		}

		// Fetch product details
		product, err := h.productStore.GetProductByID(c.Request.Context(), item.ProductID)
		if err != nil {
			if errors.Is(err, store.ErrProductNotFound) {
				c.JSON(http.StatusUnprocessableEntity, domain.ApiResponse{
					Code:    http.StatusUnprocessableEntity,
					Message: "Validation exception: product not found - " + item.ProductID,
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
		products = append(products, *product)
	}

	// Create order
	order := domain.Order{
		Items:    orderReq.Items,
		Products: products,
	}

	createdOrder, err := h.orderStore.CreateOrder(c.Request.Context(), order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ApiResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to create order",
			Type:    "error",
		})
		return
	}

	c.JSON(http.StatusOK, createdOrder)
}

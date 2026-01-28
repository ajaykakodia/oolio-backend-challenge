package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ajaykakodia/oolio-backend-challenge/internal/domain"
	"github.com/ajaykakodia/oolio-backend-challenge/internal/store"
	"github.com/gin-gonic/gin"
)

// Mock OrderStore for testing
type MockOrderStore struct {
	shouldError bool
}

func (m *MockOrderStore) CreateOrder(ctx context.Context, order domain.Order) (*domain.Order, error) {
	if m.shouldError {
		return nil, errors.New("mock error")
	}
	order.ID = "test-order-123"
	return &order, nil
}

// Mock CouponStore for testing
type MockCouponStore struct {
	validCoupons map[string]bool
	shouldError  bool
}

func NewMockCouponStore() *MockCouponStore {
	return &MockCouponStore{
		validCoupons: map[string]bool{
			"HAPPYHRS": true,
			"FIFTYOFF": true,
		},
	}
}

func (m *MockCouponStore) ValidateCoupon(ctx context.Context, code string) (bool, error) {
	if m.shouldError {
		return false, errors.New("mock error")
	}
	return m.validCoupons[code], nil
}

func (m *MockCouponStore) ConsumeCoupon(ctx context.Context, code string) error {
	if m.shouldError {
		return errors.New("mock error")
	}
	if !m.validCoupons[code] {
		return store.ErrCouponInvalid
	}
	delete(m.validCoupons, code)
	return nil
}

func TestOrderHandler_PlaceOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		requestBody    domain.OrderReq
		expectedStatus int
		setupMocks     func(*MockOrderStore, *MockCouponStore, *MockProductStore)
	}{
		{
			name: "Place order successfully without coupon",
			requestBody: domain.OrderReq{
				Items: []domain.OrderItem{
					{ProductID: "1", Quantity: 2},
				},
			},
			expectedStatus: http.StatusOK,
			setupMocks: func(os *MockOrderStore, cs *MockCouponStore, ps *MockProductStore) {
				// Default setup is fine
			},
		},
		{
			name: "Place order with valid coupon",
			requestBody: domain.OrderReq{
				Items: []domain.OrderItem{
					{ProductID: "1", Quantity: 1},
				},
				CouponCode: "HAPPYHRS",
			},
			expectedStatus: http.StatusOK,
			setupMocks: func(os *MockOrderStore, cs *MockCouponStore, ps *MockProductStore) {
				// Default setup is fine
			},
		},
		{
			name: "Place order with invalid coupon",
			requestBody: domain.OrderReq{
				Items: []domain.OrderItem{
					{ProductID: "1", Quantity: 1},
				},
				CouponCode: "INVALID",
			},
			expectedStatus: http.StatusUnprocessableEntity,
			setupMocks: func(os *MockOrderStore, cs *MockCouponStore, ps *MockProductStore) {
				// Default setup is fine - INVALID not in valid coupons
			},
		},
		{
			name: "Empty items",
			requestBody: domain.OrderReq{
				Items: []domain.OrderItem{},
			},
			expectedStatus: http.StatusUnprocessableEntity,
			setupMocks: func(os *MockOrderStore, cs *MockCouponStore, ps *MockProductStore) {
				// Default setup is fine
			},
		},
		{
			name: "Invalid product ID",
			requestBody: domain.OrderReq{
				Items: []domain.OrderItem{
					{ProductID: "", Quantity: 1},
				},
			},
			expectedStatus: http.StatusUnprocessableEntity,
			setupMocks: func(os *MockOrderStore, cs *MockCouponStore, ps *MockProductStore) {
				// Default setup is fine
			},
		},
		{
			name: "Invalid quantity",
			requestBody: domain.OrderReq{
				Items: []domain.OrderItem{
					{ProductID: "1", Quantity: 0},
				},
			},
			expectedStatus: http.StatusUnprocessableEntity,
			setupMocks: func(os *MockOrderStore, cs *MockCouponStore, ps *MockProductStore) {
				// Default setup is fine
			},
		},
		{
			name: "Product not found",
			requestBody: domain.OrderReq{
				Items: []domain.OrderItem{
					{ProductID: "999", Quantity: 1},
				},
			},
			expectedStatus: http.StatusUnprocessableEntity,
			setupMocks: func(os *MockOrderStore, cs *MockCouponStore, ps *MockProductStore) {
				// Default setup is fine - product 999 doesn't exist
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockOrderStore := &MockOrderStore{}
			mockCouponStore := NewMockCouponStore()
			mockProductStore := NewMockProductStore()

			if tt.setupMocks != nil {
				tt.setupMocks(mockOrderStore, mockCouponStore, mockProductStore)
			}

			handler := NewOrderHandler(mockOrderStore, mockCouponStore, mockProductStore)

			router := gin.New()
			router.POST("/order", handler.PlaceOrder)

			// Create request
			body, _ := json.Marshal(tt.requestBody)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/order", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			// Assert
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d. Response: %s", tt.expectedStatus, w.Code, w.Body.String())
			}

			if tt.expectedStatus == http.StatusOK {
				var order domain.Order
				if err := json.Unmarshal(w.Body.Bytes(), &order); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
				}
				if order.ID == "" {
					t.Error("Expected order ID to be set")
				}
				if len(order.Items) != len(tt.requestBody.Items) {
					t.Errorf("Expected %d items, got %d", len(tt.requestBody.Items), len(order.Items))
				}
			}
		})
	}
}

func TestOrderHandler_PlaceOrder_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockOrderStore := &MockOrderStore{}
	mockCouponStore := NewMockCouponStore()
	mockProductStore := NewMockProductStore()
	handler := NewOrderHandler(mockOrderStore, mockCouponStore, mockProductStore)

	router := gin.New()
	router.POST("/order", handler.PlaceOrder)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/order", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d for invalid JSON, got %d", http.StatusBadRequest, w.Code)
	}
}

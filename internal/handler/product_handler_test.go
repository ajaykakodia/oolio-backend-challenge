package handler

import (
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

// Mock ProductStore for testing
type MockProductStore struct {
	products    map[string]domain.Product
	shouldError bool
}

func NewMockProductStore() *MockProductStore {
	return &MockProductStore{
		products: map[string]domain.Product{
			"1": {ID: "1", Name: "Test Product", Price: 10.0, Category: "Test"},
			"2": {ID: "2", Name: "Another Product", Price: 20.0, Category: "Test"},
		},
	}
}

func (m *MockProductStore) GetAllProducts(ctx context.Context) ([]domain.Product, error) {
	if m.shouldError {
		return nil, errors.New("mock error")
	}
	products := make([]domain.Product, 0, len(m.products))
	for _, p := range m.products {
		products = append(products, p)
	}
	return products, nil
}

func (m *MockProductStore) GetProductByID(ctx context.Context, id string) (*domain.Product, error) {
	if m.shouldError {
		return nil, errors.New("mock error")
	}
	if product, ok := m.products[id]; ok {
		return &product, nil
	}
	return nil, store.ErrProductNotFound
}

func TestProductHandler_GetProducts(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		shouldError    bool
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "Get all products successfully",
			shouldError:    false,
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "Internal server error",
			shouldError:    true,
			expectedStatus: http.StatusInternalServerError,
			expectedCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockStore := NewMockProductStore()
			mockStore.shouldError = tt.shouldError
			handler := NewProductHandler(mockStore)

			router := gin.New()
			router.GET("/products", handler.GetProducts)

			// Execute request
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", "/products", nil)
			router.ServeHTTP(w, req)

			// Assert
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var products []domain.Product
				if err := json.Unmarshal(w.Body.Bytes(), &products); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
				}
				if len(products) != tt.expectedCount {
					t.Errorf("Expected %d products, got %d", tt.expectedCount, len(products))
				}
			}
		})
	}
}

func TestProductHandler_GetProductByID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		productID      string
		expectedStatus int
		shouldError    bool
	}{
		{
			name:           "Get existing product",
			productID:      "1",
			expectedStatus: http.StatusOK,
			shouldError:    false,
		},
		{
			name:           "Product not found",
			productID:      "999",
			expectedStatus: http.StatusNotFound,
			shouldError:    false,
		},
		{
			name:           "Empty product ID",
			productID:      "",
			expectedStatus: http.StatusNotFound, // Gin will return 404 for empty param
			shouldError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockStore := NewMockProductStore()
			mockStore.shouldError = tt.shouldError
			handler := NewProductHandler(mockStore)

			router := gin.New()
			router.GET("/products/:productId", handler.GetProductByID)

			// Execute request
			w := httptest.NewRecorder()
			url := "/products/" + tt.productID
			req, _ := http.NewRequest("GET", url, nil)
			router.ServeHTTP(w, req)

			// Assert
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var product domain.Product
				if err := json.Unmarshal(w.Body.Bytes(), &product); err != nil {
					t.Errorf("Failed to unmarshal response: %v", err)
				}
				if product.ID != tt.productID {
					t.Errorf("Expected product ID %s, got %s", tt.productID, product.ID)
				}
			}
		})
	}
}

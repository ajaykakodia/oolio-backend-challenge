package store

import (
	"context"
	"testing"
)

func TestProductStore_GetAllProducts(t *testing.T) {
	store := NewProductStore()
	ctx := context.Background()

	products, err := store.GetAllProducts(ctx)
	if err != nil {
		t.Errorf("GetAllProducts() error = %v", err)
		return
	}

	if len(products) == 0 {
		t.Error("Expected default products to be loaded, got 0")
	}

	// Check that we have exactly 5 default products
	expectedCount := 5
	if len(products) != expectedCount {
		t.Errorf("Expected %d products, got %d", expectedCount, len(products))
	}
}

func TestProductStore_GetProductByID(t *testing.T) {
	store := NewProductStore()
	ctx := context.Background()

	tests := []struct {
		name      string
		productID string
		wantErr   bool
		errType   error
	}{
		{
			name:      "Valid product ID",
			productID: "1",
			wantErr:   false,
		},
		{
			name:      "Non-existent product ID",
			productID: "999",
			wantErr:   true,
			errType:   ErrProductNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			product, err := store.GetProductByID(ctx, tt.productID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetProductByID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != tt.errType {
				t.Errorf("GetProductByID() error = %v, want %v", err, tt.errType)
			}
			if !tt.wantErr && product == nil {
				t.Error("Expected product, got nil")
			}
			if !tt.wantErr && product.ID != tt.productID {
				t.Errorf("Expected product ID %s, got %s", tt.productID, product.ID)
			}
		})
	}
}

func TestProductStore_Concurrent(t *testing.T) {
	store := NewProductStore()
	ctx := context.Background()

	// Test concurrent reads
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			_, err := store.GetAllProducts(ctx)
			if err != nil {
				t.Errorf("Concurrent GetAllProducts() error = %v", err)
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
}

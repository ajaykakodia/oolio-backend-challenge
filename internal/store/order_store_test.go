package store

import (
	"context"
	"testing"

	"github.com/ajaykakodia/oolio-backend-challenge/internal/domain"
)

func TestOrderStore_CreateOrder(t *testing.T) {
	store := NewOrderStore()
	ctx := context.Background()

	tests := []struct {
		name  string
		order domain.Order
	}{
		{
			name: "Create order with ID",
			order: domain.Order{
				ID: "test-order-1",
				Items: []domain.OrderItem{
					{ProductID: "1", Quantity: 2},
				},
				Products: []domain.Product{
					{ID: "1", Name: "Test Product", Price: 10.0, Category: "Test"},
				},
			},
		},
		{
			name: "Create order without ID (auto-generate)",
			order: domain.Order{
				Items: []domain.OrderItem{
					{ProductID: "2", Quantity: 1},
				},
				Products: []domain.Product{
					{ID: "2", Name: "Product 2", Price: 5.0, Category: "Test"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			created, err := store.CreateOrder(ctx, tt.order)
			if err != nil {
				t.Errorf("CreateOrder() error = %v", err)
				return
			}
			if created == nil {
				t.Error("Expected created order, got nil")
				return
			}
			if created.ID == "" {
				t.Error("Expected order ID to be set")
			}
			if len(created.Items) != len(tt.order.Items) {
				t.Errorf("Expected %d items, got %d", len(tt.order.Items), len(created.Items))
			}
		})
	}
}

func TestOrderStore_Concurrent(t *testing.T) {
	store := NewOrderStore()
	ctx := context.Background()

	// Test concurrent writes
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			order := domain.Order{
				Items: []domain.OrderItem{
					{ProductID: "1", Quantity: 1},
				},
				Products: []domain.Product{
					{ID: "1", Name: "Test", Price: 10.0, Category: "Test"},
				},
			}
			_, err := store.CreateOrder(ctx, order)
			if err != nil {
				t.Errorf("Concurrent CreateOrder() error = %v", err)
			}
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

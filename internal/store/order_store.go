package store

import (
	"context"
	"crypto/rand"
	"fmt"
	"sync"

	"github.com/ajaykakodia/oolio-backend-challenge/internal/domain"
)

// OrderStore implements OrderStore using an in-memory map
type OrderStore struct {
	mu     sync.RWMutex
	orders map[string]domain.Order
}

// NewOrderStore creates a new OrderStore
func NewOrderStore() *OrderStore {
	return &OrderStore{
		orders: make(map[string]domain.Order),
	}
}

// generateOrderID generates a unique order ID in UUID-like format
func (m *OrderStore) generateOrderID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%04x-%04x-%04x-%04x",
		b[0:2], b[2:4], b[4:6], b[6:8])
}

// CreateOrder creates a new order and returns the created order
func (m *OrderStore) CreateOrder(ctx context.Context, order domain.Order) (*domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Generate ID if not provided
	if order.ID == "" {
		order.ID = m.generateOrderID()
	}

	m.orders[order.ID] = order
	return &order, nil
}

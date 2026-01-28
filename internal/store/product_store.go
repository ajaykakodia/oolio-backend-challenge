package store

import (
	"context"
	"errors"
	"sync"

	"github.com/ajaykakodia/oolio-backend-challenge/internal/domain"
)

var (
	ErrProductNotFound      = errors.New("product not found")
	ErrProductAlreadyExists = errors.New("product already exists")
)

// ProductStore implements ProductStore using an in-memory map
type ProductStore struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

// NewProductStore creates a new ProductStore with default products loaded
func NewProductStore() *ProductStore {
	store := &ProductStore{
		products: make(map[string]domain.Product),
	}
	store.loadDefaultProducts()
	return store
}

// loadDefaultProducts initializes the store with some default products
func (m *ProductStore) loadDefaultProducts() {
	defaultProducts := []domain.Product{
		{
			ID:       "1",
			Name:     "Chicken Waffle",
			Price:    11,
			Category: "Waffle",
		},
		{
			ID:       "2",
			Name:     "Chocolate Waffle",
			Price:    9,
			Category: "Waffle",
		},
		{
			ID:       "3",
			Name:     "Espresso",
			Price:    4,
			Category: "Coffee",
		},
		{
			ID:       "4",
			Name:     "Cappuccino",
			Price:    5,
			Category: "Coffee",
		},
		{
			ID:       "5",
			Name:     "Orange Juice",
			Price:    3,
			Category: "Beverage",
		},
	}

	for _, p := range defaultProducts {
		m.products[p.ID] = p
	}
}

// GetAllProducts returns all products from the store
func (m *ProductStore) GetAllProducts(ctx context.Context) ([]domain.Product, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	products := make([]domain.Product, 0, len(m.products))
	for _, p := range m.products {
		products = append(products, p)
	}
	return products, nil
}

// GetProductByID returns a product by its ID
func (m *ProductStore) GetProductByID(ctx context.Context, id string) (*domain.Product, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	product, exists := m.products[id]
	if !exists {
		return nil, ErrProductNotFound
	}
	return &product, nil
}

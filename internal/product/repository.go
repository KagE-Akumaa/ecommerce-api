package product

import (
	"errors"
	"sync"
)

var ErrProductNotFound = errors.New("product not found")

type Repository struct {
	mu       sync.RWMutex
	products map[int]Product
	nextID   int
}

func NewRepository() *Repository {
	return &Repository{
		products: make(map[int]Product),
		nextID:   1}
}

func (r *Repository) GetAll() []Product {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]Product, 0, len(r.products))

	for _, product := range r.products {
		products = append(products, product)
	}

	return products
}

func (r *Repository) GetByID(id int) (Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]

	if !exists {
		return Product{}, ErrProductNotFound

	}

	return product, nil
}

func (r *Repository) Create(product Product) Product {
	r.mu.Lock()
	defer r.mu.Unlock()

	product.ID = r.nextID
	r.nextID++

	r.products[product.ID] = product

	return product
}

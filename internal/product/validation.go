package product

import (
	"errors"
	"strings"
)

func validateProducts(p Product) error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("name is required")

	}

	if p.Price <= 0 {
		return errors.New("price must be positive")
	}

	if p.Stock < 0 {
		return errors.New("stock cannot be negative")
	}

	return nil
}

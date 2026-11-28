package domain

import "uuid"

type Product struct {
	ID         uuid.UUID
	Name       string
	PriceMinor int
	Active     bool
}

func NewProduct(name string, priceMinor int) *Product {
	id := uuid.New()
	return &Product{
		ID:         id,
		Name:       name,
		PriceMinor: priceMinor,
		Active:     true,
	}
}

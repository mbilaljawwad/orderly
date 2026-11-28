package repository

import (
	"errors"

	"github.com/mbilaljawwad/orderly/internal/domain"
)

type OrderRepo struct {
	orders []Order
}

type Order struct {
	domain.Order
	OrderLines []domain.OrderLine
}

func NewOrderRepo() *OrderRepo {
	return &OrderRepo{
		orders: []Order{},
	}
}

func (r *OrderRepo) CreateOrder(order *domain.Order, orderLines []domain.OrderLine) error {
	if order == nil {
		return errors.New("Order cannot be nil")
	}

	if len(orderLines) == 0 {
		return errors.New("Order lines cannot be empty")
	}
	// calculate total price
	for _, line := range orderLines {
		order.TotalMinor += line.UnitPriceMinor * line.Quantity
	}

	orderWithLines := Order{
		Order:      *order,
		OrderLines: orderLines,
	}

	r.orders = append(r.orders, orderWithLines)

	return nil
}

func (r *OrderRepo) GetOrders() ([]Order, error) {
	if len(r.orders) == 0 {
		return nil, errors.New("No orders found")
	}
	return r.orders, nil
}

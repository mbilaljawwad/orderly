package order

import (
	"errors"
	"uuid"

	"github.com/mbilaljawwad/orderly/internal/domain"
	"github.com/mbilaljawwad/orderly/internal/repository"
)

func CreateOrders(userID uuid.UUID, orderLines []domain.OrderLine, repo *repository.OrderRepo) error {
	if len(orderLines) == 0 {
		return errors.New("Order lines cannot be empty")
	}

	// create a new order
	order := domain.NewOrder(userID, "pending", 0)

	return repo.CreateOrder(order, orderLines)
}

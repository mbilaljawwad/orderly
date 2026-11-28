package domain

import (
	"errors"
	"uuid"
)

const CodeInvalidQuantity ErrorCode = "INVALID_QUANTITY"
const CodeInvalidUnitPrice ErrorCode = "INVALID_UNIT_PRICE"

type OrderLine struct {
	ID             uuid.UUID
	ProductID      uuid.UUID
	Quantity       int
	UnitPriceMinor int
}

func NewOrderLine(productID uuid.UUID, quantity int, unitPriceMinor int) (*OrderLine, error) {
	id := uuid.New()
	orderLine := &OrderLine{
		ID:             id,
		ProductID:      productID,
		Quantity:       quantity,
		UnitPriceMinor: unitPriceMinor,
	}

	if err := orderLine.Validate(); err != nil {
		return nil, err
	}

	return orderLine, nil
}

func (ol *OrderLine) Validate() error {
	var errs []error

	// check quantity
	if ol.Quantity <= 0 {
		errs = append(errs, &DomainError{
			Code:    CodeInvalidQuantity,
			Message: "Quantity must be greater than zero",
		})
	}

	// check unit price
	if ol.UnitPriceMinor <= 0 {
		errs = append(errs, &DomainError{
			Code:    CodeInvalidUnitPrice,
			Message: "Unit price must be greater than zero",
		})
	}

	return errors.Join(errs...)
}

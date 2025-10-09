package domain

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/jmoiron/sqlx"
)

type RegionId int
type ProductId int

type ProductPrice struct {
	ProductId
	RegionId
	PurchasePrice   int
	SellPrice       int
	DiscountedPrice int
}

func (p ProductId) Validate() error {
	return validation.Validate(int(p),
		validation.Required,
		validation.Min(1),
	)
}

func (r RegionId) Validate() error {
	return validation.Validate(int(r),
		validation.Required,
		validation.Min(1),
	)
}

func (price ProductPrice) Validate() error {
	err := price.ProductId.Validate()
	if err != nil {
		return fmt.Errorf("product id: %w", err)
	}

	err = price.RegionId.Validate()
	if err != nil {
		return fmt.Errorf("region id: %w", err)
	}

	return validation.ValidateStruct(
		&price,
		validation.Field(&price.PurchasePrice, validation.Required, validation.Min(0)),
		validation.Field(&price.SellPrice, validation.Required, validation.Min(0)),
		validation.Field(
			&price.DiscountedPrice,
			validation.Min(0),
			validation.Max(price.SellPrice),
		),
	)
}

type ProductPriceUpdater interface {
	UpdateProductPrice(*sqlx.Tx, ProductPrice) error
}

type InvalidIdFinder[T any] interface {
	FindInvalidIds([]T) ([]T, error)
}

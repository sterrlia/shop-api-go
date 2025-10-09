package application

import (
	"fmt"
	"slices"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/jmoiron/sqlx"
	"github.com/sterrlia/shop-api-go/internal/product/domain"
	"github.com/sterrlia/shop-api-go/pkg/dbutil"
	"go.uber.org/zap"
)

type ProductPrice = domain.ProductPrice

type ProductPriceService struct {
	DB               *sqlx.DB
	PriceUpdater     domain.ProductPriceUpdater
	ProductValidator domain.InvalidIdFinder[domain.ProductId]
	RegionValidator  domain.InvalidIdFinder[domain.RegionId]
	Logger           *zap.SugaredLogger
}

type ValidationError struct {
	domain.ProductId
	domain.RegionId
	Messages []string
}

func (ths *ProductPriceService) UpdatePrices(prices []ProductPrice) ([]ValidationError, error) {
	return dbutil.WrapInTransaction(ths.DB, func(tx *sqlx.Tx) ([]ValidationError, error) {
		return ths.updatePrices(tx, prices)
	})
}

func (ths *ProductPriceService) updatePrices(
	tx *sqlx.Tx,
	prices []ProductPrice,
) ([]ValidationError, error) {
	var errors = []ValidationError{}

	var productIds = []domain.ProductId{}
	var regionIds = []domain.RegionId{}

	for _, price := range prices {
		productIds = append(productIds, price.ProductId)
		regionIds = append(regionIds, price.RegionId)
	}

	invalidProductIds, err := ths.ProductValidator.FindInvalidIds(productIds)
	if err != nil {
		ths.Logger.Errorw("Find invalid product ids error", "error", err)
	}

	invalidRegionIds, err := ths.RegionValidator.FindInvalidIds(regionIds)
	if err != nil {
		ths.Logger.Errorw("Find invalid region ids error", "error", err)
	}

	filteredPrices := []ProductPrice{}
	for _, price := range prices {
		errorMessages := []string{}

		ths.Logger = ths.Logger.With(
			"ProductId", price.ProductId,
			"RegionId", price.RegionId,
		)

		if slices.Contains(invalidProductIds, price.ProductId) {
			errorMessages = append(
				errorMessages,
				fmt.Sprintf("Product does not exist: %d", price.ProductId),
			)
		}

		if slices.Contains(invalidRegionIds, price.RegionId) {
			errorMessages = append(
				errorMessages,
				fmt.Sprintf("Region does not exist: %d", price.RegionId),
			)
		}

		if len(errorMessages) == 0 {
			filteredPrices = append(filteredPrices, price)
		} else {
			errors = append(errors, ValidationError{
				ProductId: price.ProductId,
				RegionId:  price.RegionId,
				Messages:  errorMessages,
			})
		}
	}

	for _, price := range filteredPrices {
		errorMessages := []string{}
		validationErr := price.Validate()

		if validationErr != nil {
			errs, ok := validationErr.(validation.Errors)
			if ok {
				for field, e := range errs {
					errorMessage := fmt.Sprintf(
						"Validation error %s: %s\n",
						field,
						e.Error(),
					)

					errorMessages = append(
						errorMessages,
						errorMessage,
					)
				}
			} else {
				errorMessage := fmt.Sprintf("Validation error: %s", validationErr.Error())
				errorMessages = append(
					errorMessages,
					errorMessage,
				)
			}
		}

		if len(errorMessages) == 0 {
			err := ths.PriceUpdater.UpdateProductPrice(tx, price)
			if err != nil {
				ths.Logger.Errorw("Error updating product price", "error", err)

				return errors, err
			}
		} else {
			errors = append(errors, ValidationError{
				ProductId: price.ProductId,
				RegionId:  price.RegionId,
				Messages:  errorMessages,
			})
		}
	}

	return errors, nil
}

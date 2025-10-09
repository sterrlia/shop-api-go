package presentation

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/sterrlia/shop-api-go/internal/product/application"
	"github.com/sterrlia/shop-api-go/internal/product/domain"
	"github.com/sterrlia/shop-api-go/internal/product/infrastructure/repository"
	"github.com/sterrlia/shop-api-go/pkg/loggers"
)

type ProductId = domain.ProductId
type RegionId = domain.RegionId

type ProductPrice struct {
	ProductId
	RegionId
	PurchasePrice   int
	SellPrice       int
	DiscountedPrice int
}

type ValidationError struct {
	ProductId ProductId
	RegionId  RegionId
	Messages  []string
}

type UpdatePricesRequest struct {
	Data []ProductPrice
}

type UpdatePricesErrorResponse struct {
	Errors []ValidationError
}

func RegisterRoutes(router *gin.RouterGroup, db *sqlx.DB) {
	router.POST("/product/price/update-prices", func(c *gin.Context) {
		var updatePricesRequest UpdatePricesRequest
		logger := loggers.Zap().Named("update-prices")

		err := c.ShouldBindJSON(&updatePricesRequest)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		productRepository := repository.ProductRepository{
			DB: db,
		}
		productPriceRepository := repository.ProductPriceRepository{}
		regionRepository := repository.RegionRepository{}
		productPriceService := application.ProductPriceService{
			DB:               db,
			PriceUpdater:     &productPriceRepository,
			ProductValidator: &productRepository,
			RegionValidator:  &regionRepository,
			Logger:           logger,
		}

		prices := []domain.ProductPrice{}
		for _, price := range updatePricesRequest.Data {
			prices = append(prices, domain.ProductPrice{
				ProductId:       price.ProductId,
				RegionId:        price.RegionId,
				PurchasePrice:   price.PurchasePrice,
				SellPrice:       price.SellPrice,
				DiscountedPrice: price.DiscountedPrice,
			})
		}

		validationErrors, err := productPriceService.UpdatePrices(prices)

		status := 207
		if err != nil {
			status = http.StatusInternalServerError
		}

		if len(validationErrors) == 0 {
			status = http.StatusOK
		} else {
			response := validationErrorsToResponse(validationErrors)

			c.JSON(status, response)
			return
		}

		c.Status(status)
	})
}

func validationErrorsToResponse(
	validationErrors []application.ValidationError,
) UpdatePricesErrorResponse {
	responseValidationErrors := []ValidationError{}
	for _, error := range validationErrors {
		responseValidationErrors = append(
			responseValidationErrors,
			ValidationError{
				ProductId: error.ProductId,
				RegionId:  error.RegionId,
				Messages:  error.Messages,
			},
		)
	}

	return UpdatePricesErrorResponse{
		Errors: responseValidationErrors,
	}
}

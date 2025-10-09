package presentation

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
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


func RegisterRoutes(router *gin.RouterGroup, db *sql.DB) {
	router.POST("/product/price/update-prices", func(c *gin.Context) {
		var updatePricesRequest UpdatePricesRequest

		err := c.ShouldBindJSON(&updatePricesRequest)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		logger := loggers.Zap().Named("update-prices")

		productRepository := repository.ProductRepository{}
		productPriceRepository := repository.ProductPriceRepository{}
		regionRepository := repository.RegionRepository{}
		productPriceService := application.ProductPriceService{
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

		validationErrors := productPriceService.UpdatePrices(prices)
		if len(validationErrors) == 0 {
			c.Status(http.StatusBadRequest)
			return
		}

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

		response := UpdatePricesErrorResponse{
			Errors: responseValidationErrors,
		}

		c.JSON(207, response)
	})
}

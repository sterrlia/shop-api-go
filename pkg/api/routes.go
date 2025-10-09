package api

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	productRoutes "github.com/sterrlia/shop-api-go/internal/product/presentation"
)

func RegisterRoutes(router *gin.RouterGroup, db *sqlx.DB) {
	productGroup := router.Group("/product")

	productRoutes.RegisterRoutes(productGroup, db)
}

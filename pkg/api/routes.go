package api

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	productRoutes "github.com/sterrlia/go-shop-api/internal/product/presentation"
)

func RegisterRoutes(router *gin.RouterGroup, db *sql.DB) {
	productGroup := router.Group("/product")

	productRoutes.RegisterRoutes(productGroup, db)
}

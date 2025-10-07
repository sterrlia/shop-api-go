package main

import (
	"github.com/gin-gonic/gin"
	"github.com/sterrlia/go-shop-api/api"
	"github.com/sterrlia/go-shop-api/pkg/config"
	"github.com/sterrlia/go-shop-api/pkg/logger"
)

func main() {
	cfg := config.Get()
	isProduction := cfg.AppEnv == config.EnvProduction
	logger.InitZap(
		isProduction,
		cfg.LogLevel,
	)

	engine := gin.Default()

	api.RegisterRoutes(engine)
	api.AddMiddleware(engine)

	err := engine.Run(cfg.Host + cfg.Port)
	if err != nil {
		logger.Zap().Fatalw("Failed to start server",
			"host", cfg.Host,
			"port", cfg.Port,
			"error", err,
		)
	}
}

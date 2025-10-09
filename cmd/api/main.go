package main

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/sterrlia/shop-api-go/pkg/api"
	"github.com/sterrlia/shop-api-go/pkg/config"
	"github.com/sterrlia/shop-api-go/pkg/loggers"
	"go.uber.org/zap"
)

func main() {
	config.LoadConfig()
	cfg := config.Get()

	isProduction := cfg.AppEnv == config.EnvProduction
	loggers.InitZap(
		isProduction,
		cfg.LogLevel,
	)
	logger := loggers.Zap().Named("startup").With(
		"host", cfg.Host,
		"port", cfg.Port,
	)

	db, err := sqlx.Open("postgres", cfg.DatabaseUrl)
	if err != nil {
		logger.Fatalw("Failed to connect to database", "error", err)
	}
	defer closeDbConnection(db, logger)

	engine := gin.Default()

	if isProduction {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	apiRouterGroup := engine.Group("/api")
	api.RegisterRoutes(apiRouterGroup, db)
	api.AddMiddleware(engine)

	err = engine.Run(cfg.Host + ":" + cfg.Port)
	if err != nil {
		logger.Fatalw("Failed to start server", "error", err)
	}
}

func closeDbConnection(db *sqlx.DB, logger *zap.SugaredLogger) {
	err := db.Close()
	if err != nil {
		logger.Errorw("failed to close database connection", "error", err)
	}
}

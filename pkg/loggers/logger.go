package loggers

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var sugaredLogger *zap.SugaredLogger

func InitZap(isProduction bool, level string) {
	var lvl zapcore.Level
	var err error

	err = lvl.UnmarshalText([]byte(level))
	if err != nil {
		panic("Invalid LOG_LEVEL: " + level)
	}

	var cfg zap.Config
	if isProduction {
		cfg = zap.NewProductionConfig()
	} else {
		cfg = zap.NewDevelopmentConfig()
	}

	cfg.Level = zap.NewAtomicLevelAt(lvl)

	l, err := cfg.Build()
	if err != nil {
		panic(err)
	}

	sugaredLogger = l.Sugar()
}

// TODO: write ZapNonSugared() function when it would be needed
func Zap() *zap.SugaredLogger {
	if sugaredLogger == nil {
		panic("Logger is not initialized")
	}

	return sugaredLogger
}

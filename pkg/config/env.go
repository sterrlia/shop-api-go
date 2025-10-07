package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

const EnvDev = "dev"
const EnvProduction = "production"

type Config struct {
	AppEnv      string
	Port        string
	Host        string
	DatabaseURL string
	LogLevel    string
}

func getEnvString(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

var config *Config

func LoadConfig() {
	err := godotenv.Load()

	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	config = &Config{
		Port:        getEnvString("PORT", "8080"),
		Host:        getEnvString("HOST", "0.0.0.0"),
		DatabaseURL: getEnvString("DATABASE_URL", "postgres://user:pass@localhost:5432/db"),
		LogLevel:    getEnvString("LOG_LEVEL", "INFO"),
	}
}

func Get() Config {
	if config == nil {
		log.Fatal("config not loaded - call LoadConfig() first")
	}

	return *config
}

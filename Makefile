APP_NAME=api
MIGRATION_APP_NAME=migration

.PHONY: all build run clean test

all: build

run:
	@echo "Running $(APP_NAME)..."
	@go run ./cmd/$(APP_NAME)

build:
	@echo "Building $(APP_NAME)..."
	go build -o bin/$(APP_NAME) ./cmd/$(APP_NAME)

build-migration:
	@echo "Building $(APP_NAME)..."
	go build -o bin/$(APP_NAME) ./cmd/$(APP_NAME)

env:
	@echo "Creating .env file..."
	@cp ./.env.example .env
	@echo "PROJECT_ROOT=$(CURDIR)" >> .env

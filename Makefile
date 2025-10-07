APP_NAME=api
BIN=bin/$(APP_NAME)

.PHONY: all build run clean test

all: build

build:
	@echo "Building $(APP_NAME)..."
	go build -o $(BIN) ./cmd/app

run: build
	@echo "Running $(APP_NAME)..."
	./$(BIN)

test:
	@echo "Running tests..."
	go test ./... -v

tidy:
	@echo "Tidying modules..."
	go mod tidy

clean:
	@echo "Cleaning..."
	rm -rf bin

env:
	@echo "Creating .env file..."
	@cp ./.env.example .env

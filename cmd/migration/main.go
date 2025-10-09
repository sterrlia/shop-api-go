package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"path/filepath"

	_ "github.com/lib/pq"
	"github.com/pressly/goose"
	"github.com/sterrlia/go-shop-api/pkg/config"
)

const dbType = "postgres"

func executeCommand(command string, db *sql.DB, dir string) error {
	switch command {
	case "up":
		return goose.Up(db, dir)
	case "down":
		return goose.Down(db, dir)
	case "redo":
		return goose.Redo(db, dir)
	case "status":
		return goose.Status(db, dir)
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}

func main() {
	config.LoadConfig()
	cfg := config.Get()

	dir := filepath.Join(cfg.ProjectDir, "migrations")
	command := flag.String("cmd", "up", "migration command: up, down, redo, status")
	flag.Parse()

	db, err := sql.Open(dbType, cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer closeDbConnection(db)

	err = goose.SetDialect(dbType)
	if err != nil {
		log.Fatalf("failed to set goose dialect: %v", err)
	}

	err = executeCommand(*command, db, dir)
	if err != nil {
		log.Fatalf("failed to run command: %v", err)
	}

	log.Println("Migration completed successfully")
}

func closeDbConnection(db *sql.DB) {
	err := db.Close()
	if err != nil {
		log.Printf("failed to close database connection: %v", err)
	}
}

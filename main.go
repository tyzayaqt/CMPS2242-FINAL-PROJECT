package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"
)

type application struct {
	db *sql.DB
}

func main() {
	const dsn = "postgres://tyzaya:password@localhost:5432/holidaysdb?sslmode=disable"
	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("cannot open database: %v", err)
	}
	defer db.Close()

	app := &application{db: db}

	log.Println("Starting server on :8080")
	log.Println()
	log.Println("  GET  /health")
	log.Println("  GET  /holidays/today")
	log.Println("  GET  /holidays/next")
	log.Println("  GET  /holidays/this-month")
	log.Println("  GET  /holidays/next-month")
	log.Println("  GET  /holidays/year?year=2026")
	log.Println("  GET  /holidays/occasions")
	log.Println("  GET  /holidays/dates")
	log.Println("  GET  /holidays/days")

	log.Fatal(http.ListenAndServe(":8080", app.routes()))
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxIdleTime(15 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	log.Println("Database connection pool established")
	return db, nil
}

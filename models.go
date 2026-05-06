package main

import "database/sql"

type envelope map[string]any

type Holiday struct {
	ID       int64  `json:"id"`
	Day      string `json:"day"`
	Date     string `json:"date"`
	Occasion string `json:"occasion"`
	Year     int    `json:"year"`
}

type application struct {
	db *sql.DB
}

package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

func (app *application) writeJSON(w http.ResponseWriter, status int, data envelope, headers http.Header) error {
	js, err := json.Marshal(data)
	if err != nil {
		return err
	}
	js = append(js, '\n')
	for key, values := range headers {
		for _, v := range values {
			w.Header().Add(key, v)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(js)
	return err
}

// scanHolidays reads all rows from a *sql.Rows into a Holiday slice.
// Each row must be: id, day, date, occasion, year.
func scanHolidays(rows *sql.Rows) ([]Holiday, error) {
	var holidays []Holiday
	for rows.Next() {
		var h Holiday
		var rawDate time.Time
		err := rows.Scan(&h.ID, &h.Day, &rawDate, &h.Occasion, &h.Year)
		if err != nil {
			return nil, err
		}
		h.Date = rawDate.Format("2006-01-02")
		holidays = append(holidays, h)
	}
	return holidays, rows.Err()
}

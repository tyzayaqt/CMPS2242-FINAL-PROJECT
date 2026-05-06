package main

import (
	"net/http"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", app.health)

	mux.HandleFunc("/holidays/today", app.isHolidayToday)
	mux.HandleFunc("/holidays/next", app.getNextHoliday)
	mux.HandleFunc("/holidays/this-month", app.getThisMonthHolidays)
	mux.HandleFunc("/holidays/next-month", app.getNextMonthHolidays)
	mux.HandleFunc("/holidays/year", app.getHolidaysByYear)
	mux.HandleFunc("/holidays/occasions", app.listOccasions)
	mux.HandleFunc("/holidays/dates", app.listDates)
	mux.HandleFunc("/holidays/days", app.listDays)

	return app.corsMiddleware(mux)
}

func (app *application) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

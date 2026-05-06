package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// GET /health
func (app *application) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := app.db.PingContext(ctx)
	dbStatus := "reachable"
	if err != nil {
		dbStatus = "unreachable: " + err.Error()
	}

	extra := http.Header{"Cache-Control": []string{"public, max-age=30"}}
	err = app.writeJSON(w, http.StatusOK, envelope{
		"status":    "available",
		"database":  dbStatus,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}, extra)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /holidays/today
// Returns whether today is a public holiday, plus a contextual message.
func (app *application) isHolidayToday(w http.ResponseWriter, r *http.Request) {
	today := time.Now().Format("2006-01-02")

	query := `
		SELECT id, day, date, occasion, year
		FROM holidays
		WHERE date = $1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var h Holiday
	var rawDate time.Time
	err := app.db.QueryRowContext(ctx, query, today).Scan(
		&h.ID, &h.Day, &rawDate, &h.Occasion, &h.Year,
	)
	if err == sql.ErrNoRows {
		err = app.writeJSON(w, http.StatusOK, envelope{
			"date":       today,
			"is_holiday": false,
			"holiday":    nil,
			"message":    "I know you need a break, but hold on a bit longer.",
		}, nil)
		if err != nil {
			app.serverError(w, err)
		}
		return
	}
	if err != nil {
		app.serverError(w, err)
		return
	}

	h.Date = rawDate.Format("2006-01-02")
	err = app.writeJSON(w, http.StatusOK, envelope{
		"date":       today,
		"is_holiday": true,
		"holiday":    h,
		"message":    fmt.Sprintf("Congratulations! Today is %s. You deserve a break.", h.Occasion),
	}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /holidays/next
// Returns the next upcoming holiday after today, plus a days-until countdown.
func (app *application) getNextHoliday(w http.ResponseWriter, r *http.Request) {
	today := time.Now().Format("2006-01-02")

	query := `
		SELECT id, day, date, occasion, year
		FROM holidays
		WHERE date > $1
		ORDER BY date
		LIMIT 1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var h Holiday
	var rawDate time.Time
	err := app.db.QueryRowContext(ctx, query, today).Scan(
		&h.ID, &h.Day, &rawDate, &h.Occasion, &h.Year,
	)
	if err == sql.ErrNoRows {
		err = app.writeJSON(w, http.StatusOK, envelope{
			"message": "No more holidays found after today for the available years.",
			"holiday": nil,
		}, nil)
		if err != nil {
			app.serverError(w, err)
		}
		return
	}
	if err != nil {
		app.serverError(w, err)
		return
	}

	h.Date = rawDate.Format("2006-01-02")

	target, _ := time.Parse("2006-01-02", h.Date)
	now, _ := time.Parse("2006-01-02", today)
	daysUntil := int(target.Sub(now).Hours() / 24)

	err = app.writeJSON(w, http.StatusOK, envelope{
		"today":        today,
		"days_until":   daysUntil,
		"next_holiday": h,
	}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /holidays/this-month
// Returns all holidays in the current calendar month.
func (app *application) getThisMonthHolidays(w http.ResponseWriter, r *http.Request) {
	now := time.Now()

	query := `
		SELECT id, day, date, occasion, year
		FROM holidays
		WHERE EXTRACT(MONTH FROM date) = $1
		  AND EXTRACT(YEAR  FROM date) = $2
		ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, int(now.Month()), now.Year())
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	holidays, err := scanHolidays(rows)
	if err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{
		"month":    now.Format("January"),
		"year":     now.Year(),
		"count":    len(holidays),
		"holidays": holidays,
	}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /holidays/next-month
// Returns all holidays in the month following the current one.
func (app *application) getNextMonthHolidays(w http.ResponseWriter, r *http.Request) {
	next := time.Date(time.Now().Year(), time.Now().Month()+1, 1, 0, 0, 0, 0, time.UTC)

	query := `
		SELECT id, day, date, occasion, year
		FROM holidays
		WHERE EXTRACT(MONTH FROM date) = $1
		  AND EXTRACT(YEAR  FROM date) = $2
		ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, int(next.Month()), next.Year())
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	holidays, err := scanHolidays(rows)
	if err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{
		"month":    next.Format("January"),
		"year":     next.Year(),
		"count":    len(holidays),
		"holidays": holidays,
	}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /holidays/year?year=2026
// Returns all holidays for the requested year.
// Only years with data in the database are supported (currently 2026 only).
func (app *application) getHolidaysByYear(w http.ResponseWriter, r *http.Request) {
	yearParam := r.URL.Query().Get("year")
	if yearParam == "" {
		app.badRequest(w, "missing required query parameter: year (e.g. ?year=2026)")
		return
	}

	year, err := strconv.Atoi(yearParam)
	if err != nil {
		app.badRequest(w, "invalid year — must be a number (e.g. ?year=2026)")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var count int
	err = app.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM holidays WHERE year = $1`, year).Scan(&count)
	if err != nil {
		app.serverError(w, err)
		return
	}
	if count == 0 {
		app.notFound(w)
		return
	}

	query := `
		SELECT id, day, date, occasion, year
		FROM holidays
		WHERE year = $1
		ORDER BY date`

	rows, err := app.db.QueryContext(ctx, query, year)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	holidays, err := scanHolidays(rows)
	if err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{
		"year":     year,
		"count":    len(holidays),
		"holidays": holidays,
	}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /holidays/occasions
// Returns a list of all occasion names for the current year.
func (app *application) listOccasions(w http.ResponseWriter, r *http.Request) {
	query := `SELECT occasion FROM holidays WHERE year = $1 ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, time.Now().Year())
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var occasions []string
	for rows.Next() {
		var o string
		if err := rows.Scan(&o); err != nil {
			app.serverError(w, err)
			return
		}
		occasions = append(occasions, o)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{
		"year":      time.Now().Year(),
		"count":     len(occasions),
		"occasions": occasions,
	}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /holidays/dates
// Returns a list of all holiday dates (YYYY-MM-DD) for the current year.
func (app *application) listDates(w http.ResponseWriter, r *http.Request) {
	query := `SELECT date FROM holidays WHERE year = $1 ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, time.Now().Year())
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var dates []string
	for rows.Next() {
		var d time.Time
		if err := rows.Scan(&d); err != nil {
			app.serverError(w, err)
			return
		}
		dates = append(dates, d.Format("2006-01-02"))
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{
		"year":  time.Now().Year(),
		"count": len(dates),
		"dates": dates,
	}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /holidays/days
// Returns a list of all day-of-week names for holidays in the current year.
func (app *application) listDays(w http.ResponseWriter, r *http.Request) {
	query := `SELECT day FROM holidays WHERE year = $1 ORDER BY date`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, time.Now().Year())
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var days []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			app.serverError(w, err)
			return
		}
		days = append(days, d)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{
		"year":  time.Now().Year(),
		"count": len(days),
		"days":  days,
	}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

# Belize Holidays API

Read-only Go REST API serving Belize public and bank holidays (2026).

## Structure

```
holidays-api/
├── api/
│   ├── main.go       ← openDB, routes, CORS middleware
│   ├── handlers.go   ← one handler per endpoint
│   ├── models.go     ← Holiday struct, envelope, application
│   ├── helpers.go    ← writeJSON, scanHolidays
│   └── errors.go     ← serverError, notFound, badRequest
├── migrations/
│   ├── 000001_create_holidays_table.up.sql
│   └── 000001_create_holidays_table.down.sql
├── FE/
│   └── index.html
└── go.mod
```

## Database Setup

```bash
psql -U postgres -c "CREATE DATABASE holidaysdb;"
psql -U postgres -d holidaysdb -f migrations/000001_create_holidays_table.up.sql
```

## Running

Update the `dsn` constant in `api/main.go` with your Postgres password, then:

```bash
cd api
go mod tidy
go run .
```

Server starts on `:8080`.

## Endpoints

| Method | Path                      | Description                              |
|--------|---------------------------|------------------------------------------|
| GET    | `/health`                 | Health check                             |
| GET    | `/holidays/today`         | Is today a holiday? + message            |
| GET    | `/holidays/next`          | Next holiday after today + days until    |
| GET    | `/holidays/this-month`    | Holidays in the current calendar month   |
| GET    | `/holidays/next-month`    | Holidays in the next calendar month      |
| GET    | `/holidays/year?year=2026`| All holidays for a given year            |
| GET    | `/holidays/occasions`     | All occasion names for the current year  |
| GET    | `/holidays/dates`         | All dates (YYYY-MM-DD) for current year  |
| GET    | `/holidays/days`          | All day-of-week names for current year   |

## Rollback

```bash
psql -U postgres -d holidaysdb -f migrations/000001_create_holidays_table.down.sql
```

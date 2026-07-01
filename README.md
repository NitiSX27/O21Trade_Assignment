# Stocky Backend Assignment

Small Go backend for the Stocky assignment. It uses Gin for routing, Logrus for logging, and PostgreSQL for storing users, stocks, rewards, and ledger entries.

## Folder Structure

```text
cmd/server/main.go          app entry point
internal/config             reads env values
internal/database           postgres connection
internal/handler            gin handlers
internal/logger             logrus setup
internal/models             request and response structs
internal/repository         SQL queries
internal/routes             route setup
internal/service            main business logic
migrations                  SQL files for tables and seed data
postman                     Postman collection
```

## Setup

1. Create a PostgreSQL database named `assignment`.
2. Create a `.env` file using `.env.example` as reference.
3. Run `migrations/001_create_tables.sql`.
4. Run `migrations/002_seed_data.sql`.
5. Start the server:

```bash
go run ./cmd/server
```

The server runs on `http://localhost:8080`.

## APIs

- `GET /health`
- `POST /reward`
- `GET /today-stocks/{userId}`
- `GET /historical-inr/{userId}`
- `GET /stats/{userId}`
- `GET /portfolio/{userId}`

The Postman collection is available at `postman/Stocky_Assignment.postman_collection.json`.

## Notes

- Stock quantities and INR values are stored with PostgreSQL `NUMERIC`.
- `POST /reward` uses a database transaction, so reward and ledger rows are created together.
- Stock prices are mocked in code for this assignment.
- Seed user for testing: `550e8400-e29b-41d4-a716-446655440000`.

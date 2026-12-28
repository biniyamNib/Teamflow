# TeamFlow Backend — Milestone 1

Go + Gin + PostgreSQL foundation for the TeamFlow application.

## Requirements

- Go 1.25+
- Docker Desktop with Docker Compose
- (Optional) golang-migrate CLI for running migrations

## 1. Prepare environment

PowerShell:

```powershell
Copy-Item .env.example .env
```

Review `.env` and keep the local development values unless you have a port conflict.

## 2. Start PostgreSQL

```powershell
docker compose up -d postgres
docker compose ps
```

Wait until the PostgreSQL container reports `healthy`.

## 3. Download Go dependencies

```powershell
go mod tidy
```

## 4. Run database migrations

Install golang-migrate if it is not already installed. Then run:

```powershell
migrate -path migrations -database "postgres://teamflow:teamflow_dev_password@localhost:5432/teamflow?sslmode=disable" up
```

To roll back the initial migration:

```powershell
migrate -path migrations -database "postgres://teamflow:teamflow_dev_password@localhost:5432/teamflow?sslmode=disable" down 1
```

## 5. Start the API

```powershell
go run ./cmd/api
```

Expected startup log:

```text
TeamFlow API listening on :8080 (development)
```

## 6. Verify the API

Open this URL in a browser or use PowerShell:

```powershell
Invoke-RestMethod http://localhost:8080/api/v1/health
```

Expected response:

```json
{
  "success": true,
  "message": "TeamFlow API is healthy",
  "data": {
    "api": "up",
    "database": "connected"
  }
}
```

## API base URL

`http://localhost:8080/api/v1`

## Current milestone

This milestone provides the server, database connection, initial relational schema, CORS, and health check.
Authentication, workspace authorization, business endpoints, seed data, and Swagger documentation will be added in subsequent milestones.

## Security note

The credentials in `.env.example` are for local development only. Replace them with strong secrets before deploying anywhere. Never commit `.env`.

# Exam Manager

A full-stack app for managing exam questions: list them, add new ones, and serve them through a documented REST API.

**Backend:** Go 1.26, Fiber v3, GORM, PostgreSQL 18, Swagger · **Frontend:** Angular 21, PrimeNG · **Run:** Docker Compose

## Quick start

```bash
git clone https://github.com/NonPkrub/exam-system.git
cd exam-system
cp backend/.env.example backend/.env
docker-compose up --build
```

| Service | URL |
|---|---|
| Frontend | http://localhost:4200 |
| Backend API | http://localhost:8080 |
| Swagger UI | http://localhost:8080/swagger/ |
| Health check | http://localhost:8080/health |

Stop and clean up with `docker-compose down -v`.

## Architecture

The backend follows hexagonal architecture, so business rules don't depend on Fiber or the database:

```
adapter/http  ──►  usecase  ──►  domain/port  ◄──  adapter/postgres
 (Fiber)          (logic)       (interfaces)        (GORM)
```

- `domain/entity`: entities and their validation
- `domain/port`: interfaces the use cases depend on
- `usecase`: application logic
- `adapter/http`: Fiber handlers and routes (driving side)
- `adapter/postgres`: GORM repository (driven side)
- `infrastructure`: DB connection and seed data

Swapping PostgreSQL for another store means writing a new adapter. The use cases don't change.

The frontend uses Angular feature modules: `exam-list` (question list page) and `exam-form` (add-question page), with HTTP calls kept in `core/services`.

## Tests

Unit tests cover the domain, use cases and HTTP handlers: entities and use cases at 100% statement coverage, handlers at 84.6%. The Postgres adapter is not covered yet.

```bash
cd backend
go test ./domain/... ./usecase/... ./adapter/... -v -cover
```

Coverage report:

```bash
go test ./domain/... ./usecase/... ./adapter/... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

Frontend: `cd frontend && npm test`

## Run without Docker

Needs Go 1.26+, Node.js 24+ and PostgreSQL 18.

```bash
# backend
cd backend && cp .env.example .env && go mod tidy && go run ./cmd/api/main.go

# frontend
cd frontend && npm install && npm start
```

## Project layout

```
backend/
  adapter/http/      handlers + router
  adapter/postgres/  GORM repository
  cmd/api/           entry point
  domain/            entities, DTOs, ports
  infrastructure/    DB + seeder
  usecase/           business logic
frontend/
  src/app/core/      models, services
  src/app/modules/   exam-list, exam-form
docker-compose.yml
```

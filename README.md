# Go Backend Assessment

This is a RESTful API for managing users, built with Go, Fiber, and PostgreSQL.

## Features
- **CRUD Operations**: Create, Read, Update, Delete users.
- **Dynamic Age Calculation**: Age is calculated from DOB.
- **Pagination**: List users with `page` and `limit`.
- **Validation**: Input validation for all requests.
- **Logging**: Structured logging with Uber Zap.
- **Docker**: Full Docker support.

## Tech Stack
- **Language**: Go 1.21
- **Framework**: Fiber v2
- **Database**: PostgreSQL
- **DB Access**: SQLC (pgx driver)
- **Logging**: Zap

## Setup & Run

### Prerequisites
- Docker & Docker Compose
- Or: Go 1.21+ and a running Postgres instance.

### Using Docker (Recommended)
1. **Start the application**:
   ```bash
   docker-compose up --build
   ```
   This will start both the database and the API server. The API will be available at `http://localhost:8080`.

2. **Clean up**:
   ```bash
   docker-compose down
   ```

### Running Locally
1. **Install dependencies**:
   ```bash
   go mod download
   ```
2. **Setup Database**:
   Ensure Postgres is running and creating a database named `userdb`.
   Run migrations:
   ```bash
   # You can use migrate tool or manually execute sql in db/migrations
   ```
3. **Run Server**:
   ```bash
   go run cmd/server/main.go
   ```

## Verification

### Run Unit Tests
```bash
go test ./internal/service/...
```

### API Endpoints
- `POST /users`: Create user `{ "name": "Alice", "dob": "1990-01-01" }`
- `GET /users/:id`: Get user details
- `GET /users?page=1&limit=10`: List users
- `DELETE /users/:id`: Delete user

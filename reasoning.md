# Reasoning and Design Decisions

## Approach
The goal was to build a robust, maintainable, and type-safe Go backend. I chose **Go Fiber** for the HTTP framework due to its performance and ease of use, and **PostgreSQL** with **pgx** for the database driver as it is the standard for high-performance Go apps.

## Key Decisions

### 1. Database Access Layer: SQLC
I used **SQLC** to generate type-safe Go code from SQL queries. 
- **Why?** It prevents SQL injection and runtime errors by validating queries at compile time (or generate time). It avoids the runtime overhead of reflection used by ORMs like GORM.
- **Implementation**: Queries are defined in `db/sqlc/query.sql` and the generated code resides in `internal/repository`.

### 2. Project Structure: Standard Go Layout
I followed the standard Go project layout (`cmd`, `internal`, `pkg`) to ensure separation of concerns.
- `cmd/server`: Entry point.
- `internal/core`: Business logic is separated into `service`, `handler`, and `repository` layers.
    - **Handler**: Parses HTTP requests, validates input, sends responses.
    - **Service**: Contains business logic (Age Calculation, Pagination). Decoupled from HTTP transport.
    - **Repository**: Handles DB interactions.

### 3. Dynamic Age Calculation
Age is not stored in the database but calculated on the fly in the `UserService`.
- **Reasoning**: Age changes every year. Storing "DOB" is immutable, whereas "Age" is derived data. Calculating it dynamically ensures data consistency.

### 4. Middleware
- **Uber Zap**: Used for structured, high-performance logging.
- **Request ID**: Injected into headers to trace requests across the system.

### 5. Dockerization
A multi-stage `Dockerfile` is used to create a lightweight Alpine-based image. `docker-compose` orchestrates the app and the Postgres DB, making it easy to sping up the entire environment with `docker-compose up`.

### 6. Validation
`go-playground/validator` is used to validate incoming request bodies (e.g., ensuring `dob` is a valid date) before processing them, providing immediate feedback to the client.

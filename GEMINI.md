# Project Overview

This project is the backend API for MercadoSur, an e-commerce platform. It is built with Go and follows the principles of Clean Architecture. The database is PostgreSQL, managed via Supabase, and it uses JWT for authentication.

The main technologies used are:
- **Go:** The programming language for the backend.
- **PostgreSQL (Supabase):** The database for storing data.
- **Chi:** A lightweight, idiomatic and composable router for building Go HTTP services.
- **JWT:** JSON Web Tokens for secure authentication.
- **Zerolog:** For structured logging.
- **Swagger:** For API documentation.

The project is structured in the following layers:
- **cmd:** Entry points of the application.
- **internal:**
  - **domain:** Core business logic and entities.
  - **repository:** Data access layer.
  - **service:** Business logic layer.
  - **handler:** HTTP handlers.
  - **middleware:** Application middleware.
  - **config:** Configuration management.
  - **server:** Server setup and routing.

# Building and Running

## Prerequisites
- Go 1.21 or higher
- A Supabase account and project

## Configuration
1. Clone the repository.
2. Create a `.env` file from the `.env.example` file.
3. Fill in the required environment variables in the `.env` file:
   - `SUPABASE_URL`: Your Supabase project URL.
   - `SUPABASE_ANON_KEY`: Your Supabase anonymous key.
   - `SUPABASE_SERVICE_KEY`: Your Supabase service key.
   - `JWT_SECRET`: A secret key for signing JWTs.

## Running the application
To run the application in a development environment, use the following command:
```bash
go run cmd/api-server/main.go
```

## Running tests
To run the test suite, use the following command:
```bash
go test ./...
```

# Development Conventions

## Coding Style
The project follows standard Go coding conventions. It uses `.golangci.yml` for linting, so it's recommended to use a linter that supports this file to ensure code quality and consistency.

## Testing
The project uses the `testify` library for assertions in tests. Tests are located in the same package as the code they are testing, with the `_test.go` suffix.

## API Documentation
The API is documented using Swagger. Once the server is running, you can access the Swagger UI at `http://localhost:8080/swagger/`.
The Swagger definition is generated from the comments in the code.

## Contribution Guidelines
Contributions are welcome. To contribute:
1. Fork the project.
2. Create a feature branch.
3. Commit your changes.
4. Push to the branch.
5. Open a Pull Request.

## Senior Backend Engineer Take-Home Exercise

### Objective
Build a set of backend APIs for an account management system involving users and crypto
exchanges.

---

### Business Rules
- An exchange can have multiple users.
- A user can have accounts in multiple exchanges.
- Users must meet the minimum age requirement defined at the exchange level to
open an account with an exchange.
- Users can deposit funds into their accounts.
  - Deposits must not exceed the exchange’s maximum transfer limit.
- Users can withdraw funds from their accounts.
  - Withdrawals must not exceed the exchange’s maximum transfer limit.
  - Withdrawals must not exceed users’ current account balance.

---

## Project Structure

The project follows a clean and modular architecture to keep each responsibility isolated and easy to maintain.

```
cmd/
docs/
internal/
 ├── api/
 │    └── http/
 │         ├── handlers/
 │               ├── exchange/
 │               └── user/
 ├── config/
 ├── domain/
 │    ├── exchange/
 │    └── user/
 ├── infrastructure/
 │    └── db/
 └── service/
      ├── exchange/
      └── user/
```

### **cmd/**

Contains the application entry point.
It configures all components — API, database, and services — before starting the server.

### **internal/api/**

Holds the HTTP layer (handlers).
Each handler maps endpoints, validates requests, and delegates logic to the service layer.

### **internal/config/**

Centralized project configuration.
It loads environment variables (via **Viper**) and defines configuration types (e.g., database connection, server port, etc.).

### **internal/domain/**

Defines all **business entities** and their **repositories**.
Each entity (like `Exchange`, `Account`, or `User`) includes validation rules and mapping to the database model.

###  **internal/infrastructure/**

Contains low-level infrastructure components, such as database connection setup (via **GORM**) and shared data access logic.

###  **internal/service/**

Implements the **business logic layer**.
It coordinates between repositories, validation rules, and transactions, providing clean operations to the handlers.

---

## Makefile Commands

The project uses a **Makefile** to simplify development and automation.
Here are the main available commands:

| Command      | Description                                                    |
|--------------|----------------------------------------------------------------|
| `make docs`  | Generate Swagger documentation under `./docs`.                 |
| `make run`   | Run the application locally using `go run ./cmd/server`.       |
| `make dev`   | Generate Swagger docs and start the server (development mode). |
| `make mocks` | Generate mocks based on Go interfaces (`go:generate`).         |
| `make tests` | Run all unit tests with the race detector enabled.             |
| `make up`    | Start the full environment (MySQL + App) using Docker Compose. |
| `make down`  | Stop and remove all Docker containers.                         |

### Example usage

```bash
# Generate documentation
make docs

# Run locally
make run

# Build and run with Docker
make up

# Stop containers
make down
```

## Main Libraries Used

Below are the key Go libraries included in the project and their purposes:

| Library                                                         | Purpose                                                                               |
|-----------------------------------------------------------------|---------------------------------------------------------------------------------------|
| **github.com/go-chi/chi/v5**                                    | Lightweight HTTP router for building REST APIs. Used for routes and URL params.       |
| **github.com/golang/mock**                                      | Provides mocking capabilities for unit testing using generated interfaces.            |
| **github.com/google/uuid**                                      | Used to generate and parse UUIDs for entity IDs.                                      |
| **github.com/spf13/viper**                                      | Handles environment configuration and `.env` files.                                   |
| **github.com/stretchr/testify**                                 | Provides easy-to-read assertions for tests (e.g., `require`, `assert`).               |
| **github.com/swaggo/swag** & **github.com/swaggo/http-swagger** | Generate and serve Swagger/OpenAPI documentation automatically from code annotations. |
| **gorm.io/gorm**                                                | ORM (Object-Relational Mapper) used for database interactions.                        |
| **gorm.io/driver/mysql**                                        | MySQL driver for GORM, used in production.                                            |
| **gorm.io/driver/sqlite**                                       | SQLite driver for GORM, used in tests for fast, isolated runs.                        |

---

## Running with Docker

To run the entire project (API + MySQL):

```bash
make up
```

Access the API on [http://localhost:8080](http://localhost:8080).

To stop everything:

```bash
make down
```

---

## Testing

To execute all unit tests with race detection:

```bash
make tests
```


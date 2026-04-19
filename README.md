# AquaGaurd Backend

AquaGaurd is a robust Go-based backend service designed to monitor and report water quality issues. It provides a modular API for user management, water quality reports, and community hotspots, with built-in JWT authentication and SQLite support for local development.

## 🚀 Quick Start

### Prerequisites
- Go 1.26.2 or higher
- SQLite3 (optional, defaults to `aquagaurd.db`)

### Installation
1. Clone the repository
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Run the server:
   ```bash
   go run cmd/server/main.go
   ```
   The server will start on `http://localhost:8000`.

## 🛠 Technology Stack
- **Framework**: [Gofiber v3](https://docs.gofiber.io/)
- **ORM**: [GORM](https://gorm.io/)
- **Database**: SQLite (default), PostgreSQL compatible
- **Authentication**: JWT (JSON Web Tokens)
- **JSON Handling**: `gorm.io/datatypes` for database-agnostic JSON columns

## 📂 Project Structure
```text
├── cmd/server/         # Main entry point
├── internal/
│   ├── config/         # Database and app configuration
│   ├── middleware/     # JWT Authentication middleware
│   ├── modules/        # Modular business logic
│   │   ├── user/       # User profile and auth
│   │   ├── report/     # Water quality reports and comments
│   │   └── hotspot/    # Community hotspots and map data
│   └── routes/         # API Route definitions
├── utils/              # JWT and other utility functions
└── aquagaurd.db        # Local SQLite database (auto-generated)
```

## 🔐 Authentication
Most endpoints require a **Bearer Token**.
1. Call `POST /auth/signin` with your credentials.
2. Include the returned token in the header of subsequent requests:
   `Authorization: Bearer <your_token>`

---

## 📖 API Documentation

### 1. Authentication & User
| Method | Endpoint | Description | Auth |
| :--- | :--- | :--- | :--- |
| `POST` | `/rest/api/v1/auth/signup` | Register a new user | Public |
| `POST` | `/rest/api/v1/auth/signin` | Login and receive JWT | Public |
| `GET` | `/rest/api/v1/users/profile` | Get current user profile | Required |

### 2. Water Reports
| Method | Endpoint | Description | Auth |
| :--- | :--- | :--- | :--- |
| `GET` | `/rest/api/v1/reports` | List all water reports | Public |
| `POST` | `/rest/api/v1/reports` | Create a new water report | Required |
| `GET` | `/rest/api/v1/reports/:id` | Get details of a specific report | Public |
| `GET` | `/rest/api/v1/reports/:id/comments` | List all comments for a report | Public |
| `POST` | `/rest/api/v1/reports/:id/comments` | Add a comment to a report | Required |

### 3. Community Hotspots
| Method | Endpoint | Description | Auth |
| :--- | :--- | :--- | :--- |
| `GET` | `/rest/api/v1/hotspots` | List all community hotspots | Public |
| `POST` | `/rest/api/v1/hotspots` | Create a new hotspot | Required |

### 4. System
| Method | Endpoint | Description | Auth |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Server health check | Public |

---

## 🧪 Testing
The project follows a **Test-Driven Development (TDD)** approach. We use an in-memory SQLite database for fast and isolated unit/integration tests.

Run all tests:
```bash
go test -v ./...
```

Run specific module tests:
```bash
go test -v ./internal/modules/user/handler/...
go test -v ./internal/modules/report/handler/...
```

## 📜 License
MIT
# AquaGaurdBackend

# AquaGaurd Backend

AquaGaurd is a community-driven water quality monitoring and reporting system. This backend service provides a RESTful API for managing user profiles, water quality reports, comments, and community hotspots.

## 🚀 Features

- **User Authentication**: Secure signup and login using bcrypt hashing and JWT.
- **Access & Refresh Token System**: Enhanced security with short-lived access tokens (15m) and long-lived, database-backed refresh tokens (7d).
- **Water Quality Reporting**: Create and view detailed water reports with location (lat/long), metrics (pH, turbidity, TDS), and media attachments.
- **Community Interaction**: Add comments to reports with automatic comment count tracking.
- **Hotspot Management**: Track community water quality hotspots with status color-coding and map coordinates.
- **SQLite Integration**: Simple and efficient local data storage using GORM.

## 🛠 Technology Stack

- **Language**: Go (Golang) 1.26+
- **Framework**: [Fiber v3](https://docs.gofiber.io/)
- **ORM**: [GORM](https://gorm.io/)
- **Database**: SQLite
- **Authentication**: JWT (JSON Web Tokens) with `golang-jwt/jwt/v5` and `bcrypt`.

## 📂 Project Structure

```text
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/          # Database and app configuration
│   ├── middleware/      # JWT authentication middleware
│   ├── modules/         # Domain-driven modules
│   │   ├── user/        # User, Auth, and Refresh Token logic
│   │   ├── report/      # Water reports and comments
│   │   └── hotspot/     # Community hotspots
│   └── routes/          # API route definitions
├── pkg/                 # Shared packages
└── utils/               # JWT and environment utilities
```

## 🔑 Authentication Flow

1.  **Signup**: `POST /auth/signup` creates a new user with a hashed password.
2.  **Signin**: `POST /auth/signin` returns an `access_token` and a `refresh_token`.
3.  **Authorized Requests**: Include `Authorization: Bearer <access_token>` in headers.
4.  **Token Refresh**: When the access token expires (15m), call `POST /auth/refresh` with your `refresh_token` to get a new access token.

## 🚦 API Endpoints

### Authentication
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| POST | `/rest/api/v1/auth/signup` | Register a new user |
| POST | `/rest/api/v1/auth/signin` | Login and get tokens |
| POST | `/rest/api/v1/auth/refresh` | Get new access token |

### Users
| Method | Endpoint | Description | Auth |
| :--- | :--- | :--- | :--- |
| GET | `/rest/api/v1/users/profile` | Get current user profile | Yes |

### Reports
| Method | Endpoint | Description | Auth |
| :--- | :--- | :--- | :--- |
| GET | `/rest/api/v1/reports/` | List all reports | No |
| POST | `/rest/api/v1/reports/` | Create a new report | Yes |
| GET | `/rest/api/v1/reports/:id` | Get report details | No |
| GET | `/rest/api/v1/reports/:id/comments` | List comments for a report | No |
| POST | `/rest/api/v1/reports/:id/comments` | Add a comment | Yes |

### Hotspots
| Method | Endpoint | Description | Auth |
| :--- | :--- | :--- | :--- |
| GET | `/rest/api/v1/hotspots/` | List all hotspots | No |
| POST | `/rest/api/v1/hotspots/` | Create a new hotspot | Yes |

## 🛠 Getting Started

1.  **Clone the repository**
2.  **Install dependencies**:
    ```bash
    go mod tidy
    ```
3.  **Set Environment Variables** (Optional, defaults provided):
    - `JWT_SECRET`: Secret key for signing tokens.
    - `DATABASE_PATH`: Path to SQLite file (default: `aquagaurd.db`).
4.  **Run the server**:
    ```bash
    go run cmd/server/main.go
    ```

## 🧪 Testing

The project includes unit tests for handlers, middleware, and utilities.
```bash
go test ./...
```

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

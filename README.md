## 🏦 Stocky Assignment — Go + Gin + GORM + PostgreSQL

This project is a backend service built using Golang, Gin, GORM, and PostgreSQL, implementing a stock reward tracking and portfolio management system.
It includes user registration/login, stock rewards, hourly cron jobs for price updates, and analytics APIs to view holdings, today’s rewards, and historical INR data.

## 🚀 Features
## 👤 User Management

POST /api/register → Register a new user.

POST /api/login → Login and receive a JWT token.

GET /api/user → Get user details by id, email, or mobile.

GET /api/users → Get list of all users (for admin).

## 💰 Stock Rewards & Portfolio

POST /api/reward → Assign stock rewards to a user.

GET /api/today-stocks/{userId} → Get all stock rewards received today.

GET /api/historical-inr/{userId} → Get daily INR value history (up to yesterday).

GET /api/stats/{userId} → Get today’s total shares rewarded and current INR portfolio value.

GET /api/portfolio/{userId} → Show all holdings per stock with current INR value.

## ⚙️ Cron Job

A background job (job/stock_updater.go) runs automatically at an interval defined in .env (CRON_INTERVAL, default: 1h).

Fetches live stock prices from the Financial Modeling Prep (FMP) API.

Updates all user portfolios efficiently using concurrency and stock-level caching (avoiding duplicate API calls for the same symbol).

## 📚 Documentation

- [Database Schema & Relationships](docs/database_schema.md) → Detailed ERD, table structures, and relationships.

## ⚠️ Edge Case Handling

The Stocky backend system has been designed to handle various edge cases and ensure data consistency, security, and fault tolerance:

1. User Registration & Login

Duplicate emails or mobile numbers are rejected with a clear error message.

Passwords are securely hashed using bcrypt; plain text passwords are never stored.

Login fails gracefully with invalid credentials errors.

2. Stock Rewards

Rewards for the same stock on the same day are allowed but tracked separately using timestamps.

Fractional shares are supported in portfolio calculations.

Invalid stock symbols from the FMP API are logged, and the reward process stops safely without affecting other users.

3. Portfolio Updates

Cron job updates current stock prices hourly for all portfolios.

Optimized to avoid duplicate API calls if multiple users own the same stock.

Failed API calls are logged, and portfolios retain the previous price until the next successful update.

Concurrent updates are handled using database transactions to ensure consistency.

4. Ledger Entries

All financial entries are recorded in a transactional manner to ensure atomicity.

If any ledger entry creation fails, the entire reward transaction is rolled back.

5. API Requests

Validation on input fields (e.g., email format, required fields, min password length).

Query parameters are validated; at least one identifier (id, email, or mobile) must be provided when fetching user data.

Error responses include HTTP status codes and descriptive messages to help the client handle failures.

6. Database Constraints

Unique constraints prevent duplicate users, portfolio entries, or rewards for the same stock at the same timestamp.

Foreign key constraints maintain referential integrity between users, rewards, user_portfolios, and ledger_entries.

## 🧩 Project Structure
stocky-assignment/
│
├── db/                     # Database connection (PostgreSQL + GORM)
├── docs/                   # database schema and API specifications 
├── helper/                 # Helper utilities (JWT, password hashing, FMP API client)
├── handler/                # HTTP route handlers
│   ├── auth_handler.go     # Register & Login
│   ├── reward_handler.go   # Reward & stock analytics endpoints
│   ├── user_handler.go     # User CRUD endpoints
│
├── service/                # Business logic (application layer)
│   ├── auth_service.go
│   ├── reward_service.go
│   ├── user_service.go
│
├── data/                   # Data access layer (DB queries)
│   └── user_queries.go
│
├── job/                    # Background cron jobs
│   └── stock_updater.go
│
├── model/                  # Database models (User, Portfolio, Reward, etc.)
│
├── main.go                 # Entry point (server, routes, cron startup)
├── go.mod / go.sum
└── README.md

## ⚙️ Environment Setup
🧾 Create .env file in the project root:
DB_HOST=your DB host
DB_PORT=5432
DB_USER=your DB user
DB_PASSWORD=your DB password
DB_NAME=your DB name
DB_SSLMODE=require
FMP_API_KEY=your API key
CRON_INTERVAL=1h
JWT_SECRET=your_super_secret_jwt_key
JWT_EXP_HOURS=1
SNOWFLAKE_NODE=1
PORT=8080


## 🏗️ Run Locally
🧩 1️⃣ Clone the repository
git clone https://github.com/Sibunnayak/stocky-assignment.git
cd stocky-assignment

⚙️ 2️⃣ Install dependencies
go mod tidy

▶️ 3️⃣ Run the application
go run main.go


You should see:

✅ Database connected
✅ Server running on port 8080


Server URL:
👉 http://localhost:8080
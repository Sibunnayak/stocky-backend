## 📄 Stocky API Specification

This document provides API endpoints, request/response payloads, and sample cURL commands for the Stocky backend service.

1. User Registration

Endpoint: POST /api/register
Description: Register a new user.

Request:

curl --location 'http://localhost:8080/api/register' \
--header 'Content-Type: application/json' \
--data-raw '{
    "name":"Admin User",
    "email":"admin@example.com",
    "mobile":"9999999999",
    "password":"AdminPassword123"
}'


Response:

{
    "email": "admin@example.com",
    "name": "Admin User",
    "user_id": 1988141606011670528
}

2. User Login

Endpoint: POST /api/login
Description: Login and get JWT token.

Request:

curl --location 'http://localhost:8080/api/login' \
--header 'Content-Type: application/json' \
--data-raw '{
    "email":"admin@example.com",
    "password":"AdminPassword123"
}'


Response:

{
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}

3. Get User by ID / Email / Mobile

Endpoint: GET /api/user
Query Params: id, email, or mobile (at least one required)

Request:

curl --location 'http://localhost:8080/api/user?email=admin%40example.com' \
--header 'Authorization: Bearer <JWT_TOKEN>'


Response:

{
    "ID": 1988141606011670528,
    "Name": "Admin User",
    "Email": "admin@example.com",
    "MobileNumber": "9999999999",
    "PasswordHash": "$2a$10$x9nwRiLELtzDoCFV0aQ2XODpSvEx0MTsnPmwu41PAHC66yht9sTl2",
    "Role": "admin",
    "CreatedAt": "2025-11-11T12:37:51.461591+05:30",
    "UpdatedAt": "2025-11-11T12:37:51.461591+05:30"
}

4. List All Users

Endpoint: GET /api/users
Description: Get all users (admin only)

Request:

curl --location 'http://localhost:8080/api/users' \
--header 'Authorization: Bearer <JWT_TOKEN>'


Response:

[
    {
        "ID": 1988141606011670528,
        "Name": "Admin User",
        "Email": "admin@example.com",
        "MobileNumber": "9999999999",
        "PasswordHash": "...",
        "Role": "admin",
        "CreatedAt": "2025-11-11T12:37:51.461591+05:30",
        "UpdatedAt": "2025-11-11T12:37:51.461591+05:30"
    }
]

5. Search Stocks

Endpoint: GET /api/stocks/indian
Query Params: exchange (NSE/BSE), query (symbol/company name)

Request:

curl --location 'http://localhost:8080/api/stocks/indian?exchange=NSE&query=TCS'


Response:

{
    "count": 2,
    "stocks": [
        {
            "symbol": "TCS.NS",
            "name": "Tata Consultancy Services Limited",
            "currency": "INR",
            "exchange": "NSE",
            "exchangeFullName": "National Stock Exchange of India"
        },
        {
            "symbol": "WSTCSTPAPR.NS",
            "name": "West Coast Paper Mills Limited",
            "currency": "INR",
            "exchange": "NSE",
            "exchangeFullName": "National Stock Exchange of India"
        }
    ]
}

6. Get Stock Price by Symbol

Endpoint: External FMP API call
Request:

curl --location 'https://financialmodelingprep.com/stable/profile?symbol=TCS&apikey=<API_KEY>'


Response:
Partial JSON:

[
    {
        "symbol": "TCS",
        "price": 2.65,
        "marketCap": 9145813,
        "ceo": "Satish Malhotra",
        "currency": "USD",
        "website": "https://www.containerstore.com"
    }
]

7. Give Reward to User

Endpoint: POST /api/reward

Request:

curl --location 'http://localhost:8080/api/reward' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <JWT_TOKEN>' \
--data '{
  "user_id": 1988141606011670528,
  "stock_symbol": "TCS",
  "quantity": 5,
  "reward_type": "onboarding"
}'


Response:

{
    "message": "Reward successfully given",
    "quantity": 5,
    "stock_symbol": "TCS",
    "user_id": 1988141606011670528
}

8. Today’s Rewards

Endpoint: GET /api/today-stocks/{userId}

Request:

curl --location 'http://localhost:8080/api/today-stocks/1988141606011670528' \
--header 'Authorization: Bearer <JWT_TOKEN>'


Response:

[
    {
        "ID": 1,
        "UserID": 1988141606011670528,
        "StockSymbol": "TCS",
        "Quantity": 5,
        "PricePerShare": 2.65,
        "TotalValueINR": 13.25,
        "RewardType": "onboarding",
        "RewardedAt": "2025-11-11T13:08:06.807006Z"
    }
]

9. Historical INR Value

Endpoint: GET /api/historical-inr/{userId}

Request:

curl --location 'http://localhost:8080/api/historical-inr/1988141606011670528' \
--header 'Authorization: Bearer <JWT_TOKEN>'


Response:

null

10. Stats

Endpoint: GET /api/stats/{userId}

Request:

curl --location 'http://localhost:8080/api/stats/1988141606011670528' \
--header 'Authorization: Bearer <JWT_TOKEN>'


Response:

{
    "current_portfolio_inr": 13.25,
    "total_shares_today": {
        "TCS": 5
    }
}

11. User Portfolio

Endpoint: GET /api/portfolio/{userId}

Request:

curl --location 'http://localhost:8080/api/portfolio/1988141606011670528' \
--header 'Authorization: Bearer <JWT_TOKEN>'


Response:

[
    {
        "ID": 1,
        "UserID": 1988141606011670528,
        "StockSymbol": "TCS",
        "TotalQuantity": 5,
        "CurrentPrice": 2.65,
        "TotalValueINR": 13.25,
        "UpdatedAt": "2025-11-11T13:08:07.393021Z"
    }
]

✅ Notes

All endpoints that require authentication must include a valid JWT in the Authorization header.

user_id, stock_symbol, and quantity are mandatory for reward endpoints.

Current portfolio values are updated via cron jobs every hour.
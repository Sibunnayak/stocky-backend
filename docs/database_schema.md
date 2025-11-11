# 📊 Stocky Database Schema & Relationships

This document describes the database schema for **Stocky**, including tables, relationships, and indexes used for tracking users, stock rewards, portfolios, and ledger entries.

---

## 1️⃣ Schema Overview

All tables are under the `public` schema.

```sql
CREATE SCHEMA IF NOT EXISTS public;
SET search_path TO public;
```
## 2️⃣ Tables
1. Users

Stores all registered users.

Column	Type	Constraints	Description
id	BIGINT	PRIMARY KEY	Snowflake ID generated in Go
name	VARCHAR(100)	NOT NULL	User full name
email	VARCHAR(100)	UNIQUE, NOT NULL	User email
mobilenumber	VARCHAR(15)	UNIQUE, NOT NULL	User mobile number
password_hash	VARCHAR(255)	NOT NULL	bcrypt password hash
role	VARCHAR(10)	NOT NULL, DEFAULT 'user', CHECK (user/admin)	User role
created_at	TIMESTAMP	DEFAULT NOW()	Record creation time
updated_at	TIMESTAMP	DEFAULT NOW()	Last update time
2. Rewards

Tracks stock rewards given to users.

Column	Type	Constraints	Description
id	BIGSERIAL	PRIMARY KEY	Reward ID
user_id	BIGINT	NOT NULL, FK → users(id), ON DELETE CASCADE	User who received reward
stock_symbol	VARCHAR(20)	NOT NULL	Stock symbol (e.g., RELIANCE)
quantity	NUMERIC(18,6)	NOT NULL	Fractional shares allowed
price_per_share	NUMERIC(18,4)	NOT NULL	Stock price at reward time
total_value_inr	NUMERIC(18,4)	GENERATED ALWAYS AS (quantity * price_per_share) STORED	Total value in INR
reward_type	VARCHAR(20)	NOT NULL, CHECK ('onboarding','referral','trading')	Type of reward
rewarded_at	TIMESTAMP	DEFAULT NOW()	Reward timestamp

Unique constraint: (user_id, stock_symbol, rewarded_at)

3. User Portfolios

Tracks current holdings and valuation for each user per stock.

Column	Type	Constraints	Description
id	BIGSERIAL	PRIMARY KEY	Portfolio ID
user_id	BIGINT	NOT NULL, FK → users(id), ON DELETE CASCADE	User ID
stock_symbol	VARCHAR(20)	NOT NULL	Stock symbol
total_quantity	NUMERIC(18,6)	NOT NULL	Total shares held
current_price	NUMERIC(18,4)	NOT NULL, DEFAULT 0	Latest stock price
total_value_inr	NUMERIC(18,4)	GENERATED ALWAYS AS (total_quantity * current_price) STORED	Total INR value
updated_at	TIMESTAMP	DEFAULT NOW()	Last portfolio update

Unique constraint: (user_id, stock_symbol)

4. Ledger Entries

Records all stock and cash movements for auditing purposes.

Column	Type	Constraints	Description
id	BIGSERIAL	PRIMARY KEY	Ledger entry ID
reward_id	BIGINT	FK → rewards(id), ON DELETE CASCADE	Related reward, if applicable
user_id	BIGINT	FK → users(id), ON DELETE CASCADE	User related to this ledger entry
entry_type	VARCHAR(30)	NOT NULL, CHECK (various types)	Type of ledger entry (stocky_purchase, reward_to_user, fees, etc.)
account_type	VARCHAR(10)	NOT NULL, CHECK ('debit','credit')	Ledger account type
amount_inr	NUMERIC(18,4)	NOT NULL	Amount in INR
stock_symbol	VARCHAR(20)	NULLABLE	Stock symbol for stock-related entries
quantity	NUMERIC(18,6)	NULLABLE	Quantity of stock
created_at	TIMESTAMP	DEFAULT NOW()	Entry creation timestamp
## 3️⃣ Indexes
Index Name	Table	Columns
idx_rewards_user	rewards	user_id
idx_ledger_reward	ledger_entries	reward_id
idx_portfolio_user_symbol	user_portfolios	user_id, stock_symbol
idx_rewards_stock_symbol	rewards	stock_symbol
## 4️⃣ Relationships
users 1 ──< rewards
users 1 ──< user_portfolios
rewards 1 ──< ledger_entries
users 1 ──< ledger_entries


1-to-many: A user can have multiple rewards, portfolios, and ledger entries.

1-to-many: A reward can generate multiple ledger entries (purchase, fees, reward given).

## 5️⃣ Notes

All monetary and stock quantities use high-precision numeric types (NUMERIC(18,4) and NUMERIC(18,6)) to prevent rounding issues.

Ledger entries implement double-entry accounting for internal auditing.

Total values in portfolios and rewards are generated columns to avoid inconsistencies.

This schema supports transactional integrity: any reward creation, ledger entry, or portfolio update should be executed within a single database transaction.
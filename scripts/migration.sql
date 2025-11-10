-- =============================
-- Stocky Database Migration
-- =============================

-- Ensure public schema exists
CREATE SCHEMA IF NOT EXISTS public;
SET search_path TO public;

-- ========== USERS ==========
CREATE TABLE IF NOT EXISTS public.users (
    id BIGINT PRIMARY KEY, -- Snowflake ID generated in Go
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    mobilenumber VARCHAR(15) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL, -- bcrypt hash
    role VARCHAR(10) NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- ========== REWARDS ==========
CREATE TABLE IF NOT EXISTS public.rewards (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    stock_symbol VARCHAR(20) NOT NULL, -- Stock name/symbol
    quantity NUMERIC(18,6) NOT NULL,  -- Fractional shares allowed
    price_per_share NUMERIC(18,4) NOT NULL, -- Price at reward time
    total_value_inr NUMERIC(18,4) GENERATED ALWAYS AS (quantity * price_per_share) STORED,
    reward_type VARCHAR(20) NOT NULL CHECK (reward_type IN ('onboarding','referral','trading')),
    rewarded_at TIMESTAMP DEFAULT NOW(),
    UNIQUE (user_id, stock_symbol, rewarded_at)
);

-- ========== USER PORTFOLIOS ==========
CREATE TABLE IF NOT EXISTS public.user_portfolios (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    stock_symbol VARCHAR(20) NOT NULL,
    total_quantity NUMERIC(18,6) NOT NULL,
    current_price NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_value_inr NUMERIC(18,4) GENERATED ALWAYS AS (total_quantity * current_price) STORED,
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE (user_id, stock_symbol)
);

-- ========== LEDGER ENTRIES ==========
CREATE TABLE IF NOT EXISTS public.ledger_entries (
    id BIGSERIAL PRIMARY KEY,
    reward_id BIGINT REFERENCES public.rewards(id) ON DELETE CASCADE,
    user_id BIGINT REFERENCES public.users(id) ON DELETE CASCADE,
    entry_type VARCHAR(30) NOT NULL CHECK (
        entry_type IN (
            'stocky_purchase',      -- Stocky buys stock from NSE/BSE
            'brokerage_fee',
            'stt',
            'gst',
            'sebi_charge',
            'reward_to_user',       -- Giving stock to user
            'adjustment_refund'
        )
    ),
    account_type VARCHAR(10) NOT NULL CHECK (account_type IN ('debit','credit')), -- debit or credit
    amount_inr NUMERIC(18,4) NOT NULL,
    stock_symbol VARCHAR(20),
    quantity NUMERIC(18,6),
    created_at TIMESTAMP DEFAULT NOW()
);

-- ========== INDEXES ==========
CREATE INDEX IF NOT EXISTS idx_rewards_user ON public.rewards(user_id);
CREATE INDEX IF NOT EXISTS idx_ledger_reward ON public.ledger_entries(reward_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_user_symbol ON public.user_portfolios(user_id, stock_symbol);
CREATE INDEX IF NOT EXISTS idx_rewards_stock_symbol ON public.rewards(stock_symbol);

CREATE TABLE IF NOT EXISTS users (
    id serial PRIMARY KEY,
    session_id integer NOT NULL CHECK (session_id > 0),
    email varchar(255) NOT NULL CHECK (email != ''),
    password bytea NOT NULL,
    refresh_token bytea NOT NULL,
    created_at timestamp DEFAULT now(),
    updated_at timestamp DEFAULT now(),
    UNIQUE (email),
    CONSTRAINT password_not_empty CHECK (octet_length(password) > 0)
);

CREATE TABLE IF NOT EXISTS exchanges (
    id serial PRIMARY KEY,
    name varchar(255) NOT NULL CHECK (name != ''),
    UNIQUE (name)
);

CREATE TABLE IF NOT EXISTS pairs (
    id serial PRIMARY KEY,
    name varchar(255) NOT NULL CHECK (name != ''),
    UNIQUE (name)
);

CREATE TABLE IF NOT EXISTS exchange_pairs (
    exchange_id integer NOT NULL REFERENCES exchanges(id) ON DELETE CASCADE,
    pair_id integer NOT NULL REFERENCES pairs(id) ON DELETE RESTRICT,
    PRIMARY KEY (exchange_id, pair_id)
);

CREATE TABLE IF NOT EXISTS user_settings (
    id serial PRIMARY KEY,
    user_id integer NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    exchange_id integer NOT NULL REFERENCES exchanges(id) ON DELETE CASCADE,
    pair_id integer NOT NULL REFERENCES pairs(id) ON DELETE RESTRICT,
    exact_value integer NOT NULL CHECK (exact_value > 0),
    created_at timestamp DEFAULT now(),
    updated_at timestamp DEFAULT now(),
    UNIQUE (user_id, exchange_id, pair_id)
);

-- ============================================================================
-- INDEXES
-- ============================================================================

-- exchange_pairs: index on pair_id for ExchangesByPairID and ON DELETE RESTRICT
CREATE INDEX idx_exchange_pairs_pair_id ON exchange_pairs(pair_id);

-- user_settings: composite index for ByExchangeAndPair and SubscribedPairsByExchange
CREATE INDEX idx_user_settings_exchange_id_pair_id ON user_settings(exchange_id, pair_id);

-- user_settings: index on pair_id for DeletePair FK restriction checks
CREATE INDEX idx_user_settings_pair_id ON user_settings(pair_id);

-- user_settings: index on user_id for AllByUserID and DeleteSetting
CREATE INDEX idx_user_settings_user_id ON user_settings(user_id);

-- ============================================================================
-- SEED DATA: Initial exchanges
-- ============================================================================

INSERT INTO exchanges (name) VALUES
    ('bybit_spot'),
    ('bybit_futures'),
    ('binance_spot'),
    ('binance_futures'),
    ('binance_us')
ON CONFLICT (name) DO NOTHING;
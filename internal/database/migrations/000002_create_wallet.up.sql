CREATE TABLE wallets (
    id                       TEXT PRIMARY KEY,
    user_id                  TEXT NOT NULL,
    name                     TEXT NOT NULL,
    type                     TEXT NOT NULL DEFAULT 'personal',
    currency                 CHAR(3) NOT NULL DEFAULT 'NGN',
    status                   TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'frozen', 'closed')),

    -- amounts in minor units (kobo)
    available_balance        BIGINT NOT NULL DEFAULT 0 CHECK (available_balance >= 0),
    pending_balance          BIGINT NOT NULL DEFAULT 0 CHECK (pending_balance >= 0),
    ledger_balance           BIGINT GENERATED ALWAYS AS (available_balance + pending_balance) STORED,

    single_transaction_limit BIGINT NOT NULL CHECK (single_transaction_limit > 0),
    daily_limit              BIGINT NOT NULL CHECK (daily_limit > 0),

    account_number           VARCHAR(20) UNIQUE,
    account_name             TEXT,
    bank_name                TEXT,

    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now()
);

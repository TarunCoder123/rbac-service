CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS policies (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    scope        VARCHAR(20)  NOT NULL,
    account_type VARCHAR(50)  NOT NULL DEFAULT '*',
    project_role VARCHAR(50)  NOT NULL DEFAULT '*',
    method       VARCHAR(10)  NOT NULL,
    path_prefix  VARCHAR(255) NOT NULL,
    effect       VARCHAR(10)  NOT NULL CHECK (effect IN ('ALLOW', 'DENY')),
    is_active    BOOLEAN      NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ  DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  DEFAULT NOW()
);

-- Partial index: only index active rows — 90% of queries filter by is_active=true
CREATE INDEX idx_policies_active ON policies(is_active) WHERE is_active = true;

-- Text pattern index for LIKE prefix matching on path_prefix
CREATE INDEX idx_policies_path ON policies(path_prefix text_pattern_ops);

CREATE TABLE IF NOT EXISTS restrictions (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    category   VARCHAR(20)  NOT NULL,
    scope      VARCHAR(20)  NOT NULL,
    value      VARCHAR(64)  NOT NULL,
    code       INT,
    state      VARCHAR(20)  NOT NULL DEFAULT 'enabled',
    created_at TIMESTAMPTZ  DEFAULT NOW(),
    updated_at TIMESTAMPTZ  DEFAULT NOW()
);

CREATE INDEX idx_restrictions_state ON restrictions(state) WHERE state = 'enabled';
-- =====================================================================
-- Compliance Copilot — initial schema
-- Normalized relational design. Each concern owns its own table so we
-- can filter, aggregate, and evolve without touching JSON blobs.
-- =====================================================================

CREATE TABLE IF NOT EXISTS regulations (
    id              BIGSERIAL PRIMARY KEY,
    source          TEXT        NOT NULL CHECK (source IN ('RBI','SEBI')),
    title           TEXT        NOT NULL,
    url             TEXT        NOT NULL,
    -- sha256(source || '|' || url || '|' || title). Idempotency key for
    -- the ingestion pipeline. UNIQUE so re-runs are safe.
    source_hash     TEXT        NOT NULL UNIQUE,
    published_date  DATE,
    summary         TEXT,
    raw_excerpt     TEXT,
    ai_processed    BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_regulations_source        ON regulations (source);
CREATE INDEX IF NOT EXISTS idx_regulations_published     ON regulations (published_date DESC);
CREATE INDEX IF NOT EXISTS idx_regulations_created       ON regulations (created_at DESC);

-- Affected business areas. One row per (regulation, area) pair.
-- This lets us aggregate "how many HIGH risk items touch KYC this quarter?"
CREATE TABLE IF NOT EXISTS impacts (
    id             BIGSERIAL PRIMARY KEY,
    regulation_id  BIGINT NOT NULL REFERENCES regulations(id) ON DELETE CASCADE,
    area           TEXT   NOT NULL,
    UNIQUE (regulation_id, area)
);

CREATE INDEX IF NOT EXISTS idx_impacts_area ON impacts (area);

CREATE TABLE IF NOT EXISTS risks (
    id             BIGSERIAL PRIMARY KEY,
    regulation_id  BIGINT NOT NULL REFERENCES regulations(id) ON DELETE CASCADE,
    risk_level     TEXT   NOT NULL CHECK (risk_level IN ('LOW','MEDIUM','HIGH')),
    risk_score     INT    NOT NULL CHECK (risk_score BETWEEN 0 AND 100),
    impact_factor  INT    NOT NULL DEFAULT 0,
    urgency_factor INT    NOT NULL DEFAULT 0,
    penalty_factor INT    NOT NULL DEFAULT 0,
    rationale      TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (regulation_id)
);

CREATE INDEX IF NOT EXISTS idx_risks_level ON risks (risk_level);
CREATE INDEX IF NOT EXISTS idx_risks_score ON risks (risk_score DESC);

CREATE TABLE IF NOT EXISTS tasks (
    id             BIGSERIAL PRIMARY KEY,
    regulation_id  BIGINT NOT NULL REFERENCES regulations(id) ON DELETE CASCADE,
    title          TEXT   NOT NULL,
    description    TEXT,
    owner          TEXT,
    deadline       DATE,
    status         TEXT   NOT NULL DEFAULT 'PENDING'
                          CHECK (status IN ('PENDING','IN_PROGRESS','COMPLETED')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tasks_status      ON tasks (status);
CREATE INDEX IF NOT EXISTS idx_tasks_regulation  ON tasks (regulation_id);
CREATE INDEX IF NOT EXISTS idx_tasks_deadline    ON tasks (deadline);

-- Audit trail of outbound emails so we don't re-alert on the same item.
CREATE TABLE IF NOT EXISTS notifications (
    id             BIGSERIAL PRIMARY KEY,
    regulation_id  BIGINT NOT NULL REFERENCES regulations(id) ON DELETE CASCADE,
    channel        TEXT   NOT NULL DEFAULT 'EMAIL',
    recipients     TEXT   NOT NULL,
    subject        TEXT   NOT NULL,
    sent_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status         TEXT   NOT NULL,
    error          TEXT
);

CREATE INDEX IF NOT EXISTS idx_notifications_reg ON notifications (regulation_id);

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Create schedules table
CREATE TABLE IF NOT EXISTS scheduler.schedules (
    id BIGSERIAL PRIMARY KEY,
    uuid UUID NOT NULL DEFAULT gen_random_uuid(),
    tenant TEXT NOT NULL,
    name TEXT NOT NULL,
    cron TEXT NOT NULL,
    tz TEXT NOT NULL DEFAULT 'UTC',
    target_type TEXT NOT NULL DEFAULT 'HTTP',
    http_method TEXT,
    http_url TEXT,
    http_headers JSONB,
    http_body BYTEA,
    queue TEXT NOT NULL DEFAULT 'default',
    max_retry INTEGER NOT NULL DEFAULT 5,
    attempt_timeout INTERVAL NOT NULL DEFAULT '60 seconds',
    backoff TEXT NOT NULL DEFAULT 'exponential',
    unique_window INTERVAL,
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    tags TEXT[],
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_schedules_tenant_name UNIQUE (tenant, name),
    CONSTRAINT chk_http_fields CHECK (target_type <> 'HTTP' OR (http_method IS NOT NULL AND http_url IS NOT NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_schedules_uuid ON scheduler.schedules (uuid);

CREATE INDEX IF NOT EXISTS idx_schedules_tenant_status_queue
    ON scheduler.schedules (tenant, status, queue);

CREATE INDEX IF NOT EXISTS idx_schedules_tenant_created_desc
    ON scheduler.schedules (tenant, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_schedules_tenant_updated_desc
    ON scheduler.schedules (tenant, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_schedules_status ON scheduler.schedules (status);

CREATE INDEX IF NOT EXISTS idx_schedules_tags_gin
    ON scheduler.schedules USING GIN (tags);

CREATE INDEX IF NOT EXISTS idx_schedules_headers_gin
    ON scheduler.schedules USING GIN (http_headers);

CREATE UNIQUE INDEX IF NOT EXISTS uq_schedules_http_target_active
    ON scheduler.schedules (tenant, target_type, http_method, http_url, cron, tz)
    WHERE (status = 'ACTIVE' AND target_type = 'HTTP');

-- trigger updated_at
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at := NOW();
RETURN NEW;
END; $$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_schedules_updated_at ON scheduler.schedules;
CREATE TRIGGER trg_schedules_updated_at
    BEFORE UPDATE ON scheduler.schedules
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
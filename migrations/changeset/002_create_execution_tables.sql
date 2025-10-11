CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE IF NOT EXISTS scheduler.executions (
    id BIGSERIAL PRIMARY KEY,
    uuid UUID NOT NULL DEFAULT gen_random_uuid(),
    schedule_id BIGINT NOT NULL REFERENCES scheduler.schedules(id) ON DELETE CASCADE,
    enqueued_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at   TIMESTAMPTZ,
    finished_at  TIMESTAMPTZ,
    status TEXT NOT NULL DEFAULT 'ENQUEUED', -- ENQUEUED|RUNNING|SUCCEEDED|FAILED|CANCELED
    attempt INTEGER NOT NULL DEFAULT 1,
    http_code INTEGER,
    http_duration_ms INTEGER,
    response_body BYTEA,
    error_msg TEXT,
    worker_id TEXT,
    trace_id TEXT,
    source_type TEXT NOT NULL DEFAULT 'cron', -- cron|manual|retry|api|hook

    CONSTRAINT uq_executions_uuid UNIQUE (uuid),
    CONSTRAINT chk_attempt_pos    CHECK (attempt >= 1),
    CONSTRAINT chk_http_code      CHECK (http_code IS NULL OR (http_code BETWEEN 100 AND 599)),
    CONSTRAINT chk_dur_nonneg     CHECK (http_duration_ms IS NULL OR http_duration_ms >= 0),
    CONSTRAINT chk_time_order CHECK (
        (started_at  IS NULL OR started_at  >= enqueued_at) AND
        (finished_at IS NULL OR (started_at IS NOT NULL AND finished_at >= started_at))
    )
);

-- FK index (wajib)
CREATE INDEX IF NOT EXISTS idx_exec_schedule ON scheduler.executions (schedule_id);

CREATE INDEX IF NOT EXISTS idx_exec_enqueued_at_enq
    ON scheduler.executions (enqueued_at)
    WHERE (status = 'ENQUEUED');

CREATE INDEX IF NOT EXISTS idx_exec_status_started ON scheduler.executions (status, started_at);
CREATE INDEX IF NOT EXISTS idx_exec_status_finished ON scheduler.executions (status, finished_at);

CREATE INDEX IF NOT EXISTS idx_exec_schedule_enqueued_desc
    ON scheduler.executions (schedule_id, enqueued_at DESC);

CREATE INDEX IF NOT EXISTS brin_exec_enqueued_at
    ON scheduler.executions USING BRIN (enqueued_at);

CREATE UNIQUE INDEX IF NOT EXISTS uq_exec_sched_enqueued_attempt
    ON scheduler.executions (schedule_id, enqueued_at, attempt);

-- Observability/debug
CREATE INDEX IF NOT EXISTS idx_exec_trace_id ON scheduler.executions (trace_id);
CREATE INDEX IF NOT EXISTS idx_exec_error_trgm ON scheduler.executions USING GIN (error_msg gin_trgm_ops);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_status_enum'
          AND conrelid = 'scheduler.executions'::regclass
    ) THEN
        ALTER TABLE scheduler.executions
            ADD CONSTRAINT chk_status_enum
            CHECK (status IN ('ENQUEUED','RUNNING','SUCCEEDED','FAILED','CANCELED'));
    END IF;
END
$$;
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_source_enum'
          AND conrelid = 'scheduler.executions'::regclass
    ) THEN
        ALTER TABLE scheduler.executions
            ADD CONSTRAINT chk_source_enum
            CHECK (source_type IN ('cron','manual','retry','api','hook'));
    END IF;
END
$$;
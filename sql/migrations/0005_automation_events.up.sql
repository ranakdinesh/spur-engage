CREATE TABLE IF NOT EXISTS engage.automation_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    event_type TEXT NOT NULL,
    aggregate_type TEXT NOT NULL,
    aggregate_id UUID NOT NULL,
    source TEXT NOT NULL,
    idempotency_key TEXT,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'cancelled')),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at TIMESTAMPTZ,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS engage_automation_events_idempotency_idx
    ON engage.automation_events (tenant_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS engage_automation_events_pending_idx
    ON engage.automation_events (status, available_at, created_at)
    WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS engage_automation_events_tenant_idx
    ON engage.automation_events (tenant_id, event_type, created_at DESC);
CREATE INDEX IF NOT EXISTS engage_automation_events_aggregate_idx
    ON engage.automation_events (tenant_id, aggregate_type, aggregate_id, created_at DESC);

ALTER TABLE engage.automation_events ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS engage_automation_events_tenant_isolation ON engage.automation_events;
CREATE POLICY engage_automation_events_tenant_isolation ON engage.automation_events
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR current_setting('app.is_super_admin', true) = 'true');

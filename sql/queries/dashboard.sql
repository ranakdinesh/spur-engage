-- name: GetDashboardSummary :one
SELECT
    now() AS generated_at,
    (SELECT count(*)::int FROM engage.companies c WHERE c.tenant_id = sqlc.arg(input_tenant_id) AND c.status = 'active') AS total_companies,
    (SELECT count(*)::int FROM engage.contacts c WHERE c.tenant_id = sqlc.arg(input_tenant_id) AND c.status = 'active') AS total_contacts,
    (SELECT count(*)::int FROM engage.contacts c WHERE c.tenant_id = sqlc.arg(input_tenant_id) AND c.status = 'active' AND c.created_at >= now() - interval '7 days') AS new_contacts_7_days,
    (SELECT count(*)::int FROM engage.deals d WHERE d.tenant_id = sqlc.arg(input_tenant_id) AND d.status = 'open') AS open_deals,
    (SELECT coalesce(sum(d.value), 0)::float8 FROM engage.deals d WHERE d.tenant_id = sqlc.arg(input_tenant_id) AND d.status = 'open') AS open_deal_value,
    (
        SELECT count(*)::int
        FROM engage.deals d
        WHERE d.tenant_id = sqlc.arg(input_tenant_id)
            AND d.status = 'open'
            AND coalesce(d.last_activity_at, d.updated_at, d.created_at) < now() - interval '14 days'
    ) AS stale_deals,
    (
        SELECT count(*)::int
        FROM engage.tasks t
        WHERE t.tenant_id = sqlc.arg(input_tenant_id)
            AND t.status IN ('pending', 'in_progress')
            AND t.due_at IS NOT NULL
            AND t.due_at < now()
    ) AS overdue_tasks,
    (
        SELECT count(*)::int
        FROM engage.tasks t
        WHERE t.tenant_id = sqlc.arg(input_tenant_id)
            AND t.status IN ('pending', 'in_progress')
            AND t.due_at >= date_trunc('day', now())
            AND t.due_at < date_trunc('day', now()) + interval '1 day'
    ) AS due_today_tasks,
    (
        SELECT coalesce(sum(i.unread_count), 0)::int
        FROM engage.inbox_threads i
        WHERE i.tenant_id = sqlc.arg(input_tenant_id)
            AND i.status IN ('open', 'pending')
    ) AS unread_inbox;

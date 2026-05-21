# spur-engage

`spur-engage` is the customer engagement module for Spur and Citual applications.

It owns CRM and business engagement data: companies, contacts, deals, pipelines, tasks, inbox threads, leads, lead capture forms, tenant-facing brand context, automation events, and the roadmap for social planning, ads reporting, and compliant lead discovery.

## Module Boundary

- Identity owns tenants, users, roles, permissions, sessions, and shared tenant profile metadata.
- Template owns cross-module message and file orchestration.
- Messaging owns WhatsApp, SMS, email delivery, provider callbacks, and delivery tracking.
- Storage owns object storage, tenant quotas, authenticated object access, and provider-specific storage adapters.
- Engage owns customer-facing business records, lead capture, brand context usage, campaign intent, social/ad/discovery planning, and automation intent.

Engage must communicate across modules through ports and composition wiring. Do not make Engage core code import provider SDKs, HTTP frameworks, SQLC types, or other Spur modules directly.

## Spur CLI Contract

This repository is intended to be installable with:

```bash
spur add module engage
```

The CLI contract is described by `spur.json`:

- module metadata and Go package
- environment variables
- permission catalog
- role templates
- routes
- migration ownership
- exported capabilities
- composition wiring snippets

## Database Contract

Postgres access is SQLC-first with pgx v5:

- SQL migrations live in `sql/migrations`.
- SQL queries live in focused files under `sql/queries`.
- Generated SQLC code lives in `adapters/postgres/sqlc`.
- Repository adapters stay split by concern.
- `adapters/postgres/store.go` is only for shared store construction and query wiring.

## Current Status

The module is alpha. The CRM, lead capture, brand context, inbox, tasks, deals, and automation event foundations are usable. Social, ads, reports, and discovery are being added as manual-first workflows before provider APIs and workers are connected.

# spur-engage

`spur-engage` is the customer engagement CRM module for Citual and future Spur applications.

It owns business engagement records and workflows: contacts, companies, deals, pipelines, tasks, quotes, meetings, inbox views, automations, and AI-assisted business updates.

It must not own channel delivery, authentication, or object storage. Those responsibilities stay in other modules:

- `spur-identity`: tenants, users, roles, permissions, sessions, API keys.
- `spur-template`: message/template/file orchestration between modules.
- `spur-messaging`: WhatsApp, SMS, email providers, delivery, inbound webhooks, tracking.
- `spur-storage`: tenant-scoped object storage, quotas, authenticated file access.

## First Usable Goal

Within the first implementation slice, a tenant admin should be able to:

1. Open an Engage dashboard in Citual.
2. See useful business updates: new leads, open deals, overdue tasks, unread messages, stale opportunities.
3. Create companies, contacts, deals, and tasks.
4. Move deals through a simple pipeline.
5. Receive reminders through the existing template/messaging path.

AI and automation should be designed from day one, but manual fallback must always work.

## Important Design Notes

- [Module Contract](../MODULE.md): installability, module boundary, SQLC contract, and Spur CLI expectations.
- [Engage Brand Kit](./BRAND_KIT.md): tenant branding and campaign creative context used by lead capture now, and by WhatsApp, email, Meta ads, LinkedIn ads, and social posting later.
- [Social And Discovery Task List](./SOCIAL_AND_DISCOVERY_TASKS.md): phased tracker for social media management, ad operations, and compliant internet lead discovery.

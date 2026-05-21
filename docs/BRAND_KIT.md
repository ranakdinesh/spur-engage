# Tenant Brand Kit

The tenant brand kit is the tenant-level source of truth for public lead capture forms and future outbound creative.

It should be reused by WhatsApp templates, email templates, Meta ads, LinkedIn ads, social posts, landing pages, and AI-generated campaign drafts. Do not create separate brand fields inside those features unless the feature needs a channel-specific override.

Identity owns the tenant brand profile because it is shared across modules. Engage reads the frontend-safe profile for lead capture and campaign context.

## Current Scope

- Brand identity: brand name, legal name, tagline, description, website, logo URL, favicon URL.
- Visual system: primary, secondary, accent, background, and text colors, plus font family.
- Messaging strategy: tone of voice, audience summary, value proposition, and CTA style.
- Public trust links: privacy policy URL, terms URL, contact email, contact phone.
- Social and ad channels: LinkedIn, Facebook, Instagram, X, YouTube, WhatsApp number.
- Tracking defaults: UTM source, UTM medium, UTM campaign.
- Compliance guardrails: compliance footer, disallowed claims, required disclosures, metadata.

## Brand Assets

Tenant logo and favicon uploads go through:

`citual-web -> spur-identity -> spur-template -> spur-storage -> MinIO/S3-compatible provider`

Identity owns the profile metadata and exposes the upload API. Template owns the module-facing file orchestration contract. Storage owns object persistence, tenant quota, object keys, and authenticated object access.

Current upload limits:

- Logo: PNG, JPG, or WebP up to 5 MB.
- Favicon: ICO, PNG, or WebP up to 1 MB.

SVG is intentionally not accepted yet because it needs sanitization before it is safe to reuse across public pages, email templates, ads, and generated creative.

## Public Lead Capture

Public lead capture reads the tenant brand kit through:

- `GET /engage/public/lead-capture/{formKey}/config`

The response returns the active form definition and frontend-safe brand fields. It must never expose tenant secrets, provider credentials, or internal-only compliance notes that are not intended for public rendering.

Lead submission uses:

- `POST /engage/public/lead-capture/{formKey}`

The backend currently enforces:

- active form status
- consent when required
- allowed origin checks when configured
- daily form submission limit
- per-IP and per-fingerprint rate limiting through the composed application guard
- honeypot checks
- suspicious script/link content checks
- CAPTCHA/Turnstile verification when `captcha_enabled` is true

Turnstile is wired through a core verifier port. `spur-engage` does not call Cloudflare directly; the composed application provides the verifier adapter and public site key.

## Future Hardening

Before using public forms at scale, add:

- disposable email checks
- phone normalization
- webhook/event notification to Engage automation

## Design Rule

Brand profile ownership belongs to Identity because it is tenant-wide shared context. Engage owns customer-facing business data and public lead capture behavior. Storage owns files. Messaging owns delivery. Template owns orchestration contracts.

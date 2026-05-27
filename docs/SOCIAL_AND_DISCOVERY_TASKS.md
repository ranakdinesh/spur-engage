# Spur Engage Social And Discovery Task List

This tracker covers the next Engage expansion after web lead capture: social media management, ad operations, and compliant lead discovery.

The implementation must stay SQLC-first, pgx v5, hexagonal, and module-safe. Engage owns business engagement records and orchestration intent. Messaging owns delivery. Storage owns files. Identity owns tenant/user/brand identity. Template remains the cross-module orchestration layer where reusable content or file/message requests are needed.

## Current Baseline

- [x] Tenant lead capture form exists.
- [x] Public lead capture can create leads.
- [x] Tenant brand kit exists for forms and future campaign assets.
- [x] Lead scoring and lead quality checks exist.
- [x] Abuse protection groundwork exists for public forms.
- [x] Social manual account records exist.
- [x] Basic post draft/review/schedule APIs exist.
- [ ] Social account verification, OAuth approval, and token health are not complete.
- [x] Content-brief and package composer foundation exists for manual creative, AI-assisted brief, and brand-card intent.
- [ ] Real AI generation, provider publishing, and media upload through storage orchestration are not complete.
- [ ] Comment inbox/reply workflow does not exist.
- [ ] Meta/Google ads management does not exist.
- [ ] Internet lead discovery criteria/runs/candidates do not exist.

## Phase 1 - Product And Module Contract

- [x] Update `spur.json` with social, ads, and discovery permissions.
- [x] Add permission constants and role templates for:
  - `engage.social.read`
  - `engage.social.write`
  - `engage.social.publish`
  - `engage.calendar.read`
  - `engage.calendar.write`
  - `engage.comments.read`
  - `engage.comments.write`
  - `engage.ads.read`
  - `engage.ads.write`
  - `engage.ads.optimize`
  - `engage.reports.read`
  - `engage.discovery.read`
  - `engage.discovery.write`
  - `engage.discovery.run`
- [x] Define first public DTOs for social accounts, post drafts, channels, and calendar listing.
- [x] Define content-brief/package DTOs for brand context, creation mode, media, platform variants, approvals, and publish-job readiness.
- [ ] Define ad recommendation and discovery candidate DTOs.
- [ ] Document provider boundaries:
  - Meta/Facebook/Instagram posting and comments through official APIs.
  - Google Ads through Google Ads API.
  - LinkedIn through official LinkedIn Marketing APIs where approved.
  - Discovery through compliant APIs, approved data providers, tenant-provided keys, and rate-limited crawling where allowed.
- [ ] Add an Engage capability map for Citual UI menu discovery.

## Manual-First User Journey

The first build must work for a normal user even before provider integrations are live.

- [ ] User opens Engage and sees a clear Social/Ads/Discovery navigation path.
- [ ] User completes tenant brand profile before creating public posts or ads.
- [x] User adds social accounts in manual mode.
- [ ] User requests/approves real social account connection before provider publishing.
- [ ] User defines content pillars, target audience, offers, keywords, and restricted claims.
- [x] User creates a content brief and content package manually.
- [x] User creates an asset-first post draft with media URL, platform variants, previews, and validation.
- [x] User can capture AI-ready brand context and prompts without pretending Citual is a full design studio.
- [ ] User selects target channels and campaign objective.
- [ ] User adds media assets, landing page, UTM values, alt text, captions, thumbnails, subtitles, and compliance notes.
- [ ] User reviews and approves the draft.
- [ ] User schedules the post on a calendar.
- [ ] User can manually record published links and metrics until provider APIs are connected.
- [ ] User can manually record ad campaign metrics until Meta/Google adapters are connected.
- [ ] Reports turn manual/imported metrics into useful recommendations.

## Advanced Reports And Analytics

Engage reporting is for advanced business users, not only simple counters. Reports must support drilldowns by account, channel, campaign, ad set/ad group, ad/creative/post, keyword/search term, audience segment, geography, device, placement, hour/day/week/month, funnel stage, lead, deal, and revenue.

- [ ] Executive growth dashboard:
  - spend, pipeline, leads, qualified leads, meetings, deals, revenue, CAC, ROAS, CPL, CPA, conversion rate, and budget pacing.
- [ ] Organic social performance report:
  - followers, reach, impressions, engagement rate, saves, shares, comments, clicks, profile visits, best post time, and best format.
- [ ] Content strategy report:
  - pillar performance, topic clusters, hook/CTA performance, content gaps, audience response, and recommended next posts.
- [ ] Paid ads performance report:
  - campaign objective, spend, impressions, reach, CTR, CPC, CPM, leads, CPL, conversions, CPA, ROAS, frequency, quality ranking, and fatigue.
- [ ] Audience and targeting report:
  - demographics, geography, interests, device, placement, warm/cold audience split, exclusions, overlap, and saturation.
- [ ] Keyword and search intelligence report:
  - keyword themes, search terms, CPC, CTR, conversion rate, negative keyword candidates, SEO/AEO/GEO opportunities, and competitor terms.
- [ ] Creative performance report:
  - winning creative, weak creative, format performance, copy angle, visual style, CTA, offer, landing page fit, and refresh recommendations.
- [ ] Funnel and attribution report:
  - impressions to clicks, clicks to leads, leads to qualified, qualified to meetings, meetings to deals, deals to revenue, and assisted conversions.
- [ ] Lead quality report:
  - source quality, duplicate rate, spam/reject rate, accepted leads, qualification reasons, rejection reasons, and sales follow-up lag.
- [ ] Competitor and market intelligence report:
  - competitor campaigns, offer patterns, content themes, ad library notes, keyword movements, and market opportunities.
- [ ] Campaign calendar and execution report:
  - planned vs published, approvals pending, missed slots, channel balance, campaign workload, and production bottlenecks.
- [ ] Comments and inbox report:
  - sentiment, response time, unresolved comments, complaints, frequently asked questions, lead signals, and escalation themes.
- [ ] Ad budget and forecast report:
  - burn rate, projected month-end spend, budget risk, lead forecast, revenue forecast, and suggested reallocations.
- [ ] Recommendation report:
  - prioritized actions with expected impact, effort, risk, confidence, and evidence behind every suggestion.

## Phase 2 - Social Account Connections And Approval

- [ ] Create domain models:
  - `SocialAccount`
  - `SocialProviderConnection`
  - `SocialAccountStatus`
  - `SocialCapability`
- [ ] Add account identity controls:
  - account type: company page, personal profile, creator account, ad account, group, other
  - external provider account ID
  - OAuth auth status: manual, pending, connected, expired, revoked, failed
  - approval status: requested, approved, rejected
  - connected by user, approved by user, permissions granted, token expiry
- [ ] Add migration and RLS-protected tables:
  - `engage.social_provider_connections`
  - `engage.social_accounts`
  - `engage.social_account_capabilities`
- [ ] Add focused SQLC query file: `sql/queries/social_accounts.sql`.
- [ ] Add repository: `adapters/postgres/social_account_repository.go`.
- [ ] Add core ports for social provider adapters.
- [ ] Add service for listing, connecting, disconnecting, and syncing social accounts.
- [ ] Add HTTP APIs for social account management.
- [x] Add first UI page under Engage for manual social accounts.
- [ ] Add verified account connection modal with request/approval states.

## Phase 3 - Asset-First Post Composer And Calendar

Posts must be treated as multimedia campaign objects, not plain text. The UI composer should be a reusable modal component used from Social Hub, Calendar, Campaigns, and later Ads. The modal must support drafts, assets, per-platform variants, approval comments, scheduling, and preview.

- [x] Create domain models:
  - `SocialContentBrief`
  - `SocialCreationMode`
  - `SocialContentBriefStatus`
- [ ] Complete remaining domain models:
  - `SocialPost`
  - `SocialPostChannel`
  - `SocialPostVariant`
  - `SocialAsset`
  - `SocialPostAsset`
  - `SocialPostApproval`
  - `SocialPublishJob`
  - `SocialCalendarItem`
  - `SocialApprovalStatus`
  - `SocialPublishStatus`
- [x] Add migrations:
  - `engage.social_content_briefs`
  - `content_brief_id` on `engage.social_posts`
- [ ] Complete remaining migrations:
  - `engage.social_posts`
  - `engage.social_post_channels`
  - `engage.social_post_variants`
  - `engage.social_assets`
  - `engage.social_post_assets`
  - `engage.social_post_approvals`
  - `engage.social_publish_jobs`
  - `engage.social_calendar_items`
- [x] Add SQLC query files:
  - `sql/queries/social.sql`
  - `sql/queries/social_composer.sql`
  - `sql/queries/social_content_briefs.sql`
- [ ] Split social SQLC query files further as the module grows:
  - `sql/queries/social_accounts.sql`
  - `sql/queries/social_posts.sql`
  - `sql/queries/social_assets.sql`
  - `sql/queries/social_approvals.sql`
  - `sql/queries/social_calendar.sql`
- [ ] Store post images/videos through storage/template file orchestration, not direct MinIO calls.
- [ ] Support asset types:
  - image
  - video
  - audio
  - document
  - thumbnail
  - subtitle/caption file
  - external URL reference
- [ ] Support post formats:
  - text with link
  - single image
  - multi-image carousel
  - video/reel/short
  - story
  - document post
  - audio clip where supported
- [ ] Add post lifecycle:
  - draft
  - review
  - approved
  - scheduled
  - publishing
  - published
  - failed
  - cancelled
- [ ] Add content validation:
  - channel text limits
  - per-platform format support
  - media requirements
  - media aspect ratio/duration/size metadata
  - alt text requirement where useful
  - thumbnail/caption requirement for video where useful
  - link validation
  - UTM tagging
  - brand voice checks
- [ ] Add calendar APIs:
  - list by month/week
  - create draft
  - schedule
  - reschedule
  - cancel
  - publish now
- [x] Add Citual UI:
  - reusable content package modal
  - content brief fields
  - manual creative mode
  - AI-assisted brief mode
  - brand-card intent mode
  - account selector with verification state
  - media URL asset reference
  - per-platform copy variants
  - preview area
  - approval state
- [ ] Complete remaining Citual UI:
  - media asset picker/uploader through storage
  - calendar view
  - failed post retry action

## Phase 4 - Social Publishing Adapters

- [ ] Add provider-neutral publishing port.
- [ ] Add Meta adapter skeleton for Facebook Page and Instagram business publishing.
- [ ] Add provider credential handling without exposing tokens.
- [ ] Add dry-run publishing mode.
- [ ] Add publish result normalization:
  - provider post ID
  - permalink
  - status
  - error code
  - safe error message
- [ ] Add tests with fake provider servers.
- [ ] Keep all provider operations idempotent where possible.

## Phase 5 - Comment Inbox And Replies

- [ ] Create domain models:
  - `SocialComment`
  - `SocialConversationThread`
  - `SocialReplySuggestion`
  - `SocialModerationAction`
- [ ] Add migrations and SQLC queries:
  - `engage.social_comments`
  - `engage.social_reply_suggestions`
  - `engage.social_moderation_actions`
- [ ] Sync comments from providers.
- [ ] Normalize comment events into Engage inbox where useful.
- [ ] Add sentiment/intent classification port.
- [ ] Add suggested reply workflow:
  - AI suggestion
  - human edit
  - human approval
  - provider reply
- [ ] Add moderation actions:
  - hide
  - unhide
  - mark spam
  - assign to user
  - create lead/contact/task from comment
- [ ] Add UI for comments and reply queue.

## Phase 6 - Ads Account And Reporting

- [ ] Create domain models:
  - `AdAccount`
  - `AdCampaign`
  - `AdGroupOrAdSet`
  - `AdCreative`
  - `AdInsightSnapshot`
  - `AdRecommendation`
- [ ] Add migrations and SQLC queries:
  - `engage.ad_accounts`
  - `engage.ad_campaigns`
  - `engage.ad_groups`
  - `engage.ad_creatives`
  - `engage.ad_insight_snapshots`
  - `engage.ad_recommendations`
- [ ] Add Meta Ads read adapter for account, campaigns, ad sets, ads, and insights.
- [ ] Add Google Ads read adapter for campaigns, assets, recommendations, and performance metrics.
- [ ] Add normalized metrics:
  - spend
  - impressions
  - reach
  - clicks
  - CTR
  - CPC
  - leads
  - CPL
  - conversions
  - CPA
  - ROAS where available
- [ ] Add dashboard widgets for campaign health.
- [ ] Add daily ad sync job hook.

## Phase 7 - Ads Optimization Workflow

- [ ] Add recommendation engine rules:
  - high spend/no leads
  - low CTR
  - high CPL
  - creative fatigue
  - broken landing page
  - weak conversion tracking
  - budget pacing risk
- [ ] Add AI recommendation explanation port.
- [ ] Add human approval workflow before any live ad change.
- [ ] Add guarded actions:
  - pause campaign
  - resume campaign
  - adjust budget
  - suggest creative refresh
  - generate new copy
- [ ] Add audit logs for all ad actions.
- [ ] Add spend guardrails and tenant-level limits.

## Phase 8 - Lead Discovery Criteria

- [ ] Create domain models:
  - `LeadDiscoveryCriteria`
  - `LeadDiscoverySource`
  - `LeadDiscoveryRun`
  - `LeadDiscoveryCandidate`
  - `LeadDiscoveryDecision`
- [ ] Add migrations and SQLC queries:
  - `engage.lead_discovery_criteria`
  - `engage.lead_discovery_sources`
  - `engage.lead_discovery_runs`
  - `engage.lead_discovery_candidates`
  - `engage.lead_discovery_decisions`
- [ ] Tenant criteria fields:
  - industry
  - geography
  - company size
  - keywords
  - exclusions
  - buyer role
  - pain points
  - daily candidate limit
  - source preference
- [ ] Add APIs and UI to create/update criteria.
- [ ] Add preview count/quality estimate where provider supports it.

## Phase 9 - Lead Discovery Providers

- [ ] Add discovery provider port with broker-safe DTOs.
- [ ] Add first safe provider adapter:
  - tenant CSV/import source, or
  - approved search API, or
  - tenant-provided Apollo-like provider key.
- [ ] Add compliant crawler rules:
  - robots/rate-limit aware
  - tenant daily cap
  - no login bypass
  - no CAPTCHA bypass
  - no prohibited personal data collection
  - source URL stored for every candidate
- [ ] Add duplicate detection against leads, contacts, and companies.
- [ ] Add candidate scoring and "why this lead" explanation.
- [ ] Add reject reasons to improve future matching.
- [ ] Add accept flow:
  - create lead
  - optionally create company/contact
  - optionally create task

## Phase 10 - Automation And Temporal Readiness

- [ ] Define workflow-safe commands/events:
  - `social.post.schedule_requested`
  - `social.post.publish_requested`
  - `social.comment.received`
  - `ads.insights.sync_requested`
  - `ads.recommendation.created`
  - `lead_discovery.run_requested`
  - `lead_discovery.candidate.accepted`
- [ ] Keep synchronous Go service usable first.
- [ ] Add ports so Temporal/Kafka/NATS can later execute the same commands.
- [ ] Add idempotency keys for scheduled posts, discovery runs, and provider mutations.
- [ ] Add execution logs visible to tenant admins.

## Phase 11 - Frontend Integration

- [x] Add Engage navigation sections:
  - Leads
  - Contacts
  - Companies
  - Deals
  - Tasks
  - Social
  - Calendar
  - Comments
  - Ads
  - Discovery
  - Brand
  - Automations
- [x] Add Social dashboard.
- [x] Add Calendar view.
- [ ] Add Composer modal.
- [x] Add Comment inbox.
- [x] Add Ads health dashboard.
- [x] Add Reports dashboard.
- [x] Add Discovery criteria page.
- [ ] Add Discovery candidate review queue.
- [ ] Keep UI module-aware and permission-aware.

## Phase 12 - Acceptance Checklist

- [ ] Tenant can connect at least one social account in sandbox/dry-run mode.
- [ ] Tenant can create and schedule a draft post.
- [ ] Tenant can see a calendar of planned posts.
- [ ] System prevents publishing without required permissions.
- [ ] System stores assets through storage, not direct local files.
- [ ] Tenant can view imported ad campaign health.
- [ ] System creates safe ad recommendations without changing live campaigns automatically.
- [ ] Tenant can define discovery criteria.
- [ ] System can produce a small candidate queue.
- [ ] Tenant can accept/reject candidates.
- [ ] Accepted candidates become Engage leads.
- [ ] All new database access uses SQLC and focused repositories.
- [ ] `spur.json` accurately describes permissions, migrations, and module capabilities.

## Deferred Until Core Flow Works

- [ ] Fully autonomous ad optimization.
- [ ] Auto-reply to public comments without human approval.
- [ ] LinkedIn publishing if API access is not approved.
- [ ] High-volume scraping.
- [ ] Paid data provider integrations beyond tenant-provided credentials.
- [ ] Multi-agent Python/Temporal workflows beyond command contracts.

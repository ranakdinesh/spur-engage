package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
)

type ListOptions struct {
	Search string
	Limit  int
	Offset int
}

type ListResult[T any] struct {
	Data   []*T `json:"data"`
	Total  int  `json:"total"`
	Limit  int  `json:"limit"`
	Offset int  `json:"offset"`
}

type LeadListOptions struct {
	ListOptions
	Status string
	Source string
}

type AutomationEventListOptions struct {
	ListOptions
	Status    string
	EventType string
}

type SocialAccountListOptions struct {
	ListOptions
	Provider string
}

type SocialPostListOptions struct {
	ListOptions
	Status string
}

type SocialContentBriefListOptions struct {
	ListOptions
	Status string
}

type SocialAssetListOptions struct {
	ListOptions
	AssetType string
}

type SocialCalendarOptions struct {
	ListOptions
	StartAt time.Time
	EndAt   time.Time
}

type SocialAccountInput struct {
	Provider          domain.SocialProvider    `json:"provider"`
	AccountType       domain.SocialAccountType `json:"account_type"`
	ExternalAccountID *string                  `json:"external_account_id"`
	Handle            string                   `json:"handle"`
	DisplayName       string                   `json:"display_name"`
	ProfileURL        *string                  `json:"profile_url"`
	ConnectionMode    string                   `json:"connection_mode"`
	Capabilities      []string                 `json:"capabilities"`
	Permissions       []string                 `json:"permissions"`
	ConnectedByUserID *uuid.UUID               `json:"connected_by_user_id"`
	Metadata          map[string]any           `json:"metadata"`
}

type SocialContentPillarInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Color       *string `json:"color"`
}

type SocialContentBriefInput struct {
	PillarID          *uuid.UUID                `json:"pillar_id"`
	CreatedByUserID   *uuid.UUID                `json:"created_by_user_id"`
	Title             string                    `json:"title"`
	CampaignName      *string                   `json:"campaign_name"`
	Objective         string                    `json:"objective"`
	CreationMode      domain.SocialCreationMode `json:"creation_mode"`
	ContentFormat     domain.SocialPostFormat   `json:"content_format"`
	Audience          *string                   `json:"audience"`
	Offer             *string                   `json:"offer"`
	Topic             string                    `json:"topic"`
	KeyMessage        *string                   `json:"key_message"`
	CTA               *string                   `json:"cta"`
	CreativeDirection *string                   `json:"creative_direction"`
	VisualPrompt      *string                   `json:"visual_prompt"`
	CopyPrompt        *string                   `json:"copy_prompt"`
	BrandSnapshot     map[string]any            `json:"brand_snapshot"`
	AIMasterPrompt    *string                   `json:"ai_master_prompt"`
	AITaskPrompt      *string                   `json:"ai_task_prompt"`
	Metadata          map[string]any            `json:"metadata"`
}

type SocialContentPackageInput struct {
	BriefID        *uuid.UUID                `json:"brief_id"`
	Post           SocialPostInput           `json:"post"`
	AutoSubmit     bool                      `json:"auto_submit"`
	BrandSnapshot  map[string]any            `json:"brand_snapshot"`
	GenerationMode domain.SocialCreationMode `json:"generation_mode"`
}

type SocialPostChannelInput struct {
	SocialAccountID uuid.UUID `json:"social_account_id"`
}

type SocialPostAssetInput struct {
	AssetID   uuid.UUID      `json:"asset_id"`
	VariantID *uuid.UUID     `json:"variant_id"`
	Usage     string         `json:"usage"`
	SortOrder int            `json:"sort_order"`
	Metadata  map[string]any `json:"metadata"`
}

type SocialPostVariantInput struct {
	Provider      domain.SocialProvider   `json:"provider"`
	PostFormat    domain.SocialPostFormat `json:"post_format"`
	CopyText      string                  `json:"copy_text"`
	Headline      *string                 `json:"headline"`
	LinkURL       *string                 `json:"link_url"`
	CTALabel      *string                 `json:"cta_label"`
	Hashtags      []string                `json:"hashtags"`
	PlatformNotes *string                 `json:"platform_notes"`
	Metadata      map[string]any          `json:"metadata"`
}

type SocialPostInput struct {
	PillarID        *uuid.UUID               `json:"pillar_id"`
	ContentBriefID  *uuid.UUID               `json:"content_brief_id"`
	Title           string                   `json:"title"`
	Body            string                   `json:"body"`
	Objective       string                   `json:"objective"`
	ScheduledAt     *time.Time               `json:"scheduled_at"`
	OwnerUserID     *uuid.UUID               `json:"owner_user_id"`
	ComplianceNotes *string                  `json:"compliance_notes"`
	UTMSource       *string                  `json:"utm_source"`
	UTMMedium       *string                  `json:"utm_medium"`
	UTMCampaign     *string                  `json:"utm_campaign"`
	Metadata        map[string]any           `json:"metadata"`
	Channels        []SocialPostChannelInput `json:"channels"`
	Assets          []SocialPostAssetInput   `json:"assets"`
	Variants        []SocialPostVariantInput `json:"variants"`
}

type SocialAssetInput struct {
	AssetType       domain.SocialAssetType `json:"asset_type"`
	Source          string                 `json:"source"`
	ObjectID        *uuid.UUID             `json:"object_id"`
	ObjectKey       *string                `json:"object_key"`
	ExternalURL     *string                `json:"external_url"`
	Filename        *string                `json:"filename"`
	ContentType     *string                `json:"content_type"`
	SizeBytes       int64                  `json:"size_bytes"`
	Width           *int                   `json:"width"`
	Height          *int                   `json:"height"`
	DurationMS      *int                   `json:"duration_ms"`
	AltText         *string                `json:"alt_text"`
	Caption         *string                `json:"caption"`
	Checksum        *string                `json:"checksum"`
	CreatedByUserID *uuid.UUID             `json:"created_by_user_id"`
	Metadata        map[string]any         `json:"metadata"`
}

type SocialPostApprovalInput struct {
	RequestedByUserID *uuid.UUID `json:"requested_by_user_id"`
	ReviewerUserID    *uuid.UUID `json:"reviewer_user_id"`
	ApprovedByUserID  *uuid.UUID `json:"approved_by_user_id"`
	Comment           *string    `json:"comment"`
}

type SocialPostPublishResultInput struct {
	PublishedURL   *string        `json:"published_url"`
	ProviderPostID *string        `json:"provider_post_id"`
	PublishedAt    *time.Time     `json:"published_at"`
	Metrics        map[string]any `json:"metrics"`
	ErrorMessage   *string        `json:"error_message"`
}

type AutomationEventCreateInput struct {
	EventType      string
	AggregateType  string
	AggregateID    uuid.UUID
	Source         string
	IdempotencyKey *string
	Payload        map[string]any
	AvailableAt    *time.Time
}

type PublicLeadAbuseGuard interface {
	AllowPublicLeadCapture(ctx context.Context, formKey, ipAddress, fingerprint string) (bool, error)
	RegisterBadPublicLeadCapture(ctx context.Context, formKey, ipAddress string) error
}

type PublicLeadCaptchaVerifier interface {
	VerifyPublicLeadCaptcha(ctx context.Context, token, ipAddress string) (bool, error)
}

type LeadCreateInput struct {
	Source           domain.LeadSource       `json:"source"`
	SourceDetail     *string                 `json:"source_detail"`
	Channel          domain.InboxChannel     `json:"channel"`
	Status           domain.LeadStatus       `json:"status"`
	Stage            string                  `json:"stage"`
	Name             string                  `json:"name"`
	Email            *string                 `json:"email"`
	Phone            *string                 `json:"phone"`
	CompanyName      *string                 `json:"company_name"`
	Website          *string                 `json:"website"`
	Country          *string                 `json:"country"`
	City             *string                 `json:"city"`
	InterestArea     domain.LeadInterestArea `json:"interest_area"`
	Message          *string                 `json:"message"`
	BudgetRange      *string                 `json:"budget_range"`
	Timeline         *string                 `json:"timeline"`
	UTMSource        *string                 `json:"utm_source"`
	UTMMedium        *string                 `json:"utm_medium"`
	UTMCampaign      *string                 `json:"utm_campaign"`
	UTMTerm          *string                 `json:"utm_term"`
	UTMContent       *string                 `json:"utm_content"`
	ReferrerURL      *string                 `json:"referrer_url"`
	LandingPageURL   *string                 `json:"landing_page_url"`
	IPAddress        *string                 `json:"ip_address"`
	UserAgent        *string                 `json:"user_agent"`
	ConsentStatus    string                  `json:"consent_status"`
	Score            *int                    `json:"score"`
	Priority         domain.LeadPriority     `json:"priority"`
	AssignedToUserID *uuid.UUID              `json:"assigned_to_user_id"`
	ExternalID       *string                 `json:"external_id"`
	Evidence         map[string]any          `json:"evidence"`
	AIInsights       map[string]any          `json:"ai_insights"`
	Metadata         map[string]any          `json:"metadata"`
}

type LeadCaptureFormCreateInput struct {
	Name             string              `json:"name"`
	DefaultSource    domain.LeadSource   `json:"default_source"`
	DefaultChannel   domain.InboxChannel `json:"default_channel"`
	AllowedOrigins   []string            `json:"allowed_origins"`
	RequireConsent   *bool               `json:"require_consent"`
	CaptchaEnabled   bool                `json:"captcha_enabled"`
	DailyLimit       int                 `json:"daily_limit"`
	NotifyUserID     *uuid.UUID          `json:"notify_user_id"`
	AutoAssignUserID *uuid.UUID          `json:"auto_assign_user_id"`
	Metadata         map[string]any      `json:"metadata"`
}

type LeadCaptureFormUpdateInput struct {
	Name                  *string              `json:"name"`
	DefaultSource         *domain.LeadSource   `json:"default_source"`
	DefaultChannel        *domain.InboxChannel `json:"default_channel"`
	AllowedOrigins        *[]string            `json:"allowed_origins"`
	RequireConsent        *bool                `json:"require_consent"`
	CaptchaEnabled        *bool                `json:"captcha_enabled"`
	DailyLimit            *int                 `json:"daily_limit"`
	NotifyUserID          *uuid.UUID           `json:"notify_user_id"`
	ClearNotifyUserID     bool                 `json:"clear_notify_user_id"`
	AutoAssignUserID      *uuid.UUID           `json:"auto_assign_user_id"`
	ClearAutoAssignUserID bool                 `json:"clear_auto_assign_user_id"`
	Metadata              map[string]any       `json:"metadata"`
}

type BrandProfileInput struct {
	BrandName           string         `json:"brand_name"`
	LegalName           *string        `json:"legal_name"`
	Tagline             *string        `json:"tagline"`
	Description         *string        `json:"description"`
	WebsiteURL          *string        `json:"website_url"`
	LogoURL             *string        `json:"logo_url"`
	FaviconURL          *string        `json:"favicon_url"`
	PrimaryColor        string         `json:"primary_color"`
	SecondaryColor      string         `json:"secondary_color"`
	AccentColor         string         `json:"accent_color"`
	BackgroundColor     string         `json:"background_color"`
	TextColor           string         `json:"text_color"`
	FontFamily          *string        `json:"font_family"`
	ToneOfVoice         *string        `json:"tone_of_voice"`
	AudienceSummary     *string        `json:"audience_summary"`
	ValueProposition    *string        `json:"value_proposition"`
	CTAStyle            *string        `json:"cta_style"`
	PrivacyPolicyURL    *string        `json:"privacy_policy_url"`
	TermsURL            *string        `json:"terms_url"`
	ContactEmail        *string        `json:"contact_email"`
	ContactPhone        *string        `json:"contact_phone"`
	LinkedInURL         *string        `json:"linkedin_url"`
	FacebookURL         *string        `json:"facebook_url"`
	InstagramURL        *string        `json:"instagram_url"`
	XURL                *string        `json:"x_url"`
	YouTubeURL          *string        `json:"youtube_url"`
	WhatsAppNumber      *string        `json:"whatsapp_number"`
	DefaultUTMSource    *string        `json:"default_utm_source"`
	DefaultUTMMedium    *string        `json:"default_utm_medium"`
	DefaultUTMCampaign  *string        `json:"default_utm_campaign"`
	ComplianceFooter    *string        `json:"compliance_footer"`
	DisallowedClaims    []string       `json:"disallowed_claims"`
	RequiredDisclosures []string       `json:"required_disclosures"`
	Metadata            map[string]any `json:"metadata"`
}

type PublicLeadCaptureConfig struct {
	Form            *domain.LeadCaptureForm `json:"form"`
	Brand           *domain.BrandProfile    `json:"brand"`
	CaptchaRequired bool                    `json:"captcha_required"`
}

type PublicLeadCaptureInput struct {
	Name           string                  `json:"name"`
	Email          *string                 `json:"email"`
	Phone          *string                 `json:"phone"`
	CompanyName    *string                 `json:"company_name"`
	Website        *string                 `json:"website"`
	Country        *string                 `json:"country"`
	City           *string                 `json:"city"`
	InterestArea   domain.LeadInterestArea `json:"interest_area"`
	Message        *string                 `json:"message"`
	BudgetRange    *string                 `json:"budget_range"`
	Timeline       *string                 `json:"timeline"`
	ConsentGranted bool                    `json:"consent_granted"`
	UTMSource      *string                 `json:"utm_source"`
	UTMMedium      *string                 `json:"utm_medium"`
	UTMCampaign    *string                 `json:"utm_campaign"`
	UTMTerm        *string                 `json:"utm_term"`
	UTMContent     *string                 `json:"utm_content"`
	ReferrerURL    *string                 `json:"referrer_url"`
	LandingPageURL *string                 `json:"landing_page_url"`
	Honeypot       *string                 `json:"website_url"`
	CaptchaToken   *string                 `json:"captcha_token"`
	StartedAtMS    int64                   `json:"started_at_ms"`
	Fingerprint    *string                 `json:"fingerprint"`
}

type LeadUpdateInput struct {
	SourceDetail     *string                  `json:"source_detail"`
	Channel          *domain.InboxChannel     `json:"channel"`
	Status           *domain.LeadStatus       `json:"status"`
	Stage            *string                  `json:"stage"`
	Name             *string                  `json:"name"`
	Email            *string                  `json:"email"`
	Phone            *string                  `json:"phone"`
	CompanyName      *string                  `json:"company_name"`
	Website          *string                  `json:"website"`
	Country          *string                  `json:"country"`
	City             *string                  `json:"city"`
	InterestArea     *domain.LeadInterestArea `json:"interest_area"`
	Message          *string                  `json:"message"`
	BudgetRange      *string                  `json:"budget_range"`
	Timeline         *string                  `json:"timeline"`
	ConsentStatus    *string                  `json:"consent_status"`
	Score            *int                     `json:"score"`
	Priority         *domain.LeadPriority     `json:"priority"`
	AssignedToUserID *uuid.UUID               `json:"assigned_to_user_id"`
	Evidence         map[string]any           `json:"evidence"`
	AIInsights       map[string]any           `json:"ai_insights"`
	Metadata         map[string]any           `json:"metadata"`
	RejectedReason   *string                  `json:"rejected_reason"`
	LostReason       *string                  `json:"lost_reason"`
}

type LeadConvertInput struct {
	CreateDeal        bool       `json:"create_deal"`
	DealName          string     `json:"deal_name"`
	DealValue         float64    `json:"deal_value"`
	Currency          string     `json:"currency"`
	ExpectedCloseDate *time.Time `json:"expected_close_date"`
}

type CompanyCreateInput struct {
	Name        string              `json:"name"`
	Domain      *string             `json:"domain"`
	Website     *string             `json:"website"`
	Industry    *string             `json:"industry"`
	Size        *domain.CompanySize `json:"size"`
	Phone       *string             `json:"phone"`
	Description *string             `json:"description"`
	OwnerUserID *uuid.UUID          `json:"owner_user_id"`
	Tags        []string            `json:"tags"`
}

type CompanyUpdateInput struct {
	Name        *string               `json:"name"`
	Domain      *string               `json:"domain"`
	Website     *string               `json:"website"`
	Industry    *string               `json:"industry"`
	Size        *domain.CompanySize   `json:"size"`
	Health      *domain.CompanyHealth `json:"health"`
	Phone       *string               `json:"phone"`
	Description *string               `json:"description"`
	OwnerUserID *uuid.UUID            `json:"owner_user_id"`
	Tags        []string              `json:"tags"`
}

type ContactCreateInput struct {
	CompanyID      *uuid.UUID            `json:"company_id"`
	FirstName      *string               `json:"first_name"`
	LastName       *string               `json:"last_name"`
	DisplayName    string                `json:"display_name"`
	Email          *string               `json:"email"`
	Phone          *string               `json:"phone"`
	Title          *string               `json:"title"`
	LifecycleStage domain.LifecycleStage `json:"lifecycle_stage"`
	Source         string                `json:"source"`
	OwnerUserID    *uuid.UUID            `json:"owner_user_id"`
	Language       *string               `json:"language"`
	Timezone       *string               `json:"timezone"`
	Tags           []string              `json:"tags"`
	CustomFields   map[string]any        `json:"custom_fields"`
}

type ContactUpdateInput struct {
	CompanyID      *uuid.UUID             `json:"company_id"`
	FirstName      *string                `json:"first_name"`
	LastName       *string                `json:"last_name"`
	DisplayName    *string                `json:"display_name"`
	Email          *string                `json:"email"`
	Phone          *string                `json:"phone"`
	Title          *string                `json:"title"`
	LifecycleStage *domain.LifecycleStage `json:"lifecycle_stage"`
	Source         *string                `json:"source"`
	OwnerUserID    *uuid.UUID             `json:"owner_user_id"`
	Language       *string                `json:"language"`
	Timezone       *string                `json:"timezone"`
	Tags           []string               `json:"tags"`
	CustomFields   map[string]any         `json:"custom_fields"`
}

type DealCreateInput struct {
	CompanyID         *uuid.UUID     `json:"company_id"`
	PrimaryContactID  *uuid.UUID     `json:"primary_contact_id"`
	PipelineID        *uuid.UUID     `json:"pipeline_id"`
	StageID           *uuid.UUID     `json:"stage_id"`
	OwnerUserID       *uuid.UUID     `json:"owner_user_id"`
	Name              string         `json:"name"`
	Description       *string        `json:"description"`
	Value             float64        `json:"value"`
	Currency          string         `json:"currency"`
	Probability       *int           `json:"probability"`
	ExpectedCloseDate *time.Time     `json:"expected_close_date"`
	Source            string         `json:"source"`
	Tags              []string       `json:"tags"`
	CustomFields      map[string]any `json:"custom_fields"`
}

type DealUpdateInput struct {
	CompanyID         *uuid.UUID     `json:"company_id"`
	PrimaryContactID  *uuid.UUID     `json:"primary_contact_id"`
	OwnerUserID       *uuid.UUID     `json:"owner_user_id"`
	Name              *string        `json:"name"`
	Description       *string        `json:"description"`
	Value             *float64       `json:"value"`
	Currency          *string        `json:"currency"`
	Probability       *int           `json:"probability"`
	ExpectedCloseDate *time.Time     `json:"expected_close_date"`
	Source            *string        `json:"source"`
	Tags              []string       `json:"tags"`
	CustomFields      map[string]any `json:"custom_fields"`
}

type DealMoveInput struct {
	StageID         uuid.UUID  `json:"stage_id"`
	ChangedByUserID *uuid.UUID `json:"changed_by_user_id"`
	Reason          string     `json:"reason"`
}

type DealLostInput struct {
	LossReason      string     `json:"loss_reason"`
	ChangedByUserID *uuid.UUID `json:"changed_by_user_id"`
}

type TaskListOptions struct {
	ListOptions
	Status string
	Due    string
}

type TaskCreateInput struct {
	Title            string              `json:"title"`
	Description      *string             `json:"description"`
	Type             domain.TaskType     `json:"task_type"`
	Priority         domain.TaskPriority `json:"priority"`
	AssignedToUserID *uuid.UUID          `json:"assigned_to_user_id"`
	CreatedByUserID  *uuid.UUID          `json:"created_by_user_id"`
	CompanyID        *uuid.UUID          `json:"company_id"`
	ContactID        *uuid.UUID          `json:"contact_id"`
	DealID           *uuid.UUID          `json:"deal_id"`
	ParentTaskID     *uuid.UUID          `json:"parent_task_id"`
	DueAt            *time.Time          `json:"due_at"`
	ReminderAt       *time.Time          `json:"reminder_at"`
	Source           domain.TaskSource   `json:"source"`
	AIContext        map[string]any      `json:"ai_context"`
	Metadata         map[string]any      `json:"metadata"`
}

type TaskUpdateInput struct {
	Title            *string              `json:"title"`
	Description      *string              `json:"description"`
	Type             *domain.TaskType     `json:"task_type"`
	Priority         *domain.TaskPriority `json:"priority"`
	Status           *domain.TaskStatus   `json:"status"`
	AssignedToUserID *uuid.UUID           `json:"assigned_to_user_id"`
	CompanyID        *uuid.UUID           `json:"company_id"`
	ContactID        *uuid.UUID           `json:"contact_id"`
	DealID           *uuid.UUID           `json:"deal_id"`
	ParentTaskID     *uuid.UUID           `json:"parent_task_id"`
	DueAt            *time.Time           `json:"due_at"`
	ReminderAt       *time.Time           `json:"reminder_at"`
	OutcomeNotes     *string              `json:"outcome_notes"`
	Metadata         map[string]any       `json:"metadata"`
}

type TaskCompleteInput struct {
	OutcomeNotes *string `json:"outcome_notes"`
}

type InboxThreadListOptions struct {
	ListOptions
	Status  string
	Channel string
}

type InboxThreadUpdateInput struct {
	Status           *domain.InboxThreadStatus `json:"status"`
	Priority         *domain.TaskPriority      `json:"priority"`
	AssignedToUserID *uuid.UUID                `json:"assigned_to_user_id"`
	ContactID        *uuid.UUID                `json:"contact_id"`
	CompanyID        *uuid.UUID                `json:"company_id"`
	DealID           *uuid.UUID                `json:"deal_id"`
}

type InboxMessageEventInput struct {
	Channel                domain.InboxChannel   `json:"channel"`
	ExternalConversationID *string               `json:"external_conversation_id"`
	ExternalMessageID      *string               `json:"external_message_id"`
	Direction              domain.InboxDirection `json:"direction"`
	Sender                 *string               `json:"sender"`
	Recipient              *string               `json:"recipient"`
	ParticipantName        *string               `json:"participant_name"`
	ParticipantAddress     string                `json:"participant_address"`
	Subject                *string               `json:"subject"`
	MessageType            string                `json:"message_type"`
	TextBody               *string               `json:"text_body"`
	MediaURL               *string               `json:"media_url"`
	Provider               *string               `json:"provider"`
	ProviderStatus         *string               `json:"provider_status"`
	OccurredAt             *time.Time            `json:"occurred_at"`
	ContactID              *uuid.UUID            `json:"contact_id"`
	CompanyID              *uuid.UUID            `json:"company_id"`
	DealID                 *uuid.UUID            `json:"deal_id"`
	Metadata               map[string]any        `json:"metadata"`
}

type InboxReplyInput struct {
	TextBody       string            `json:"text_body"`
	IdempotencyKey string            `json:"idempotency_key"`
	Metadata       map[string]string `json:"metadata"`
}

type DispatchInboxReplyInput struct {
	ThreadID       uuid.UUID
	Channel        domain.InboxChannel
	Recipient      string
	TextBody       string
	Subject        string
	IdempotencyKey string
	CorrelationID  string
	Metadata       map[string]string
}

type DispatchReceipt struct {
	MessageID         uuid.UUID
	Accepted          bool
	Status            string
	IdempotencyKey    string
	CorrelationID     string
	ProviderMessageID string
	CreatedAt         time.Time
}

type LeadRepository interface {
	CreateLead(ctx context.Context, lead *domain.Lead) (*domain.Lead, error)
	GetLead(ctx context.Context, tenantID, leadID uuid.UUID) (*domain.Lead, error)
	ListLeads(ctx context.Context, tenantID uuid.UUID, opt LeadListOptions) (*ListResult[domain.Lead], error)
	UpdateLead(ctx context.Context, lead *domain.Lead) (*domain.Lead, error)
	ArchiveLead(ctx context.Context, tenantID, leadID uuid.UUID) error
	CreateLeadCaptureForm(ctx context.Context, form *domain.LeadCaptureForm) (*domain.LeadCaptureForm, error)
	GetLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID) (*domain.LeadCaptureForm, error)
	GetLeadCaptureFormByKey(ctx context.Context, formKey string) (*domain.LeadCaptureForm, error)
	ListLeadCaptureForms(ctx context.Context, tenantID uuid.UUID, opt ListOptions) (*ListResult[domain.LeadCaptureForm], error)
	CountLeadsByCaptureFormSince(ctx context.Context, tenantID uuid.UUID, formKey string, since time.Time) (int, error)
	UpdateLeadCaptureForm(ctx context.Context, form *domain.LeadCaptureForm) (*domain.LeadCaptureForm, error)
	ArchiveLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID) error
}

type BrandRepository interface {
	UpsertBrandProfile(ctx context.Context, brand *domain.BrandProfile) (*domain.BrandProfile, error)
	GetBrandProfile(ctx context.Context, tenantID uuid.UUID) (*domain.BrandProfile, error)
}

type AutomationEventRepository interface {
	CreateAutomationEvent(ctx context.Context, tenantID uuid.UUID, input AutomationEventCreateInput) (*domain.AutomationEvent, error)
	ListAutomationEvents(ctx context.Context, tenantID uuid.UUID, opt AutomationEventListOptions) (*ListResult[domain.AutomationEvent], error)
}

type CompanyRepository interface {
	CreateCompany(ctx context.Context, company *domain.Company) (*domain.Company, error)
	GetCompany(ctx context.Context, tenantID, companyID uuid.UUID) (*domain.Company, error)
	GetCompanyByDomain(ctx context.Context, tenantID uuid.UUID, domainName string) (*domain.Company, error)
	ListCompanies(ctx context.Context, tenantID uuid.UUID, opt ListOptions) (*ListResult[domain.Company], error)
	UpdateCompany(ctx context.Context, company *domain.Company) (*domain.Company, error)
	ArchiveCompany(ctx context.Context, tenantID, companyID uuid.UUID) error
}

type ContactRepository interface {
	CreateContact(ctx context.Context, contact *domain.Contact) (*domain.Contact, error)
	GetContact(ctx context.Context, tenantID, contactID uuid.UUID) (*domain.Contact, error)
	FindContactByIdentity(ctx context.Context, tenantID uuid.UUID, email, phone *string) (*domain.Contact, error)
	ListContacts(ctx context.Context, tenantID uuid.UUID, opt ListOptions) (*ListResult[domain.Contact], error)
	UpdateContact(ctx context.Context, contact *domain.Contact) (*domain.Contact, error)
	ArchiveContact(ctx context.Context, tenantID, contactID uuid.UUID) error
}

type DashboardRepository interface {
	GetDashboardSummary(ctx context.Context, tenantID uuid.UUID) (*domain.DashboardSummary, error)
}

type PipelineRepository interface {
	EnsureDefaultPipeline(ctx context.Context, tenantID uuid.UUID) (*domain.Pipeline, error)
	GetDefaultPipeline(ctx context.Context, tenantID uuid.UUID) (*domain.Pipeline, error)
	ListPipelines(ctx context.Context, tenantID uuid.UUID) ([]*domain.Pipeline, error)
	GetPipelineStage(ctx context.Context, tenantID, stageID uuid.UUID) (*domain.PipelineStage, error)
	GetFirstOpenStage(ctx context.Context, tenantID, pipelineID uuid.UUID) (*domain.PipelineStage, error)
}

type DealRepository interface {
	CreateDeal(ctx context.Context, deal *domain.Deal, changedByUserID *uuid.UUID, reason string) (*domain.Deal, error)
	GetDeal(ctx context.Context, tenantID, dealID uuid.UUID) (*domain.Deal, error)
	ListDeals(ctx context.Context, tenantID uuid.UUID, opt ListOptions) (*ListResult[domain.Deal], error)
	UpdateDeal(ctx context.Context, deal *domain.Deal) (*domain.Deal, error)
	MoveDealStage(ctx context.Context, tenantID, dealID, stageID uuid.UUID, changedByUserID *uuid.UUID, reason string) (*domain.Deal, error)
	ArchiveDeal(ctx context.Context, tenantID, dealID uuid.UUID) error
	ListDealStageHistory(ctx context.Context, tenantID, dealID uuid.UUID) ([]*domain.DealStageHistory, error)
}

type TaskRepository interface {
	CreateTask(ctx context.Context, task *domain.Task) (*domain.Task, error)
	GetTask(ctx context.Context, tenantID, taskID uuid.UUID) (*domain.Task, error)
	GetOpenFollowUpTaskByLeadID(ctx context.Context, tenantID, leadID uuid.UUID) (*domain.Task, error)
	GetOpenAutomationTaskByLeadStage(ctx context.Context, tenantID, leadID uuid.UUID, automationStage string) (*domain.Task, error)
	ListTasks(ctx context.Context, tenantID uuid.UUID, opt TaskListOptions) (*ListResult[domain.Task], error)
	UpdateTask(ctx context.Context, task *domain.Task) (*domain.Task, error)
	ArchiveTask(ctx context.Context, tenantID, taskID uuid.UUID) error
}

type InboxRepository interface {
	UpsertInboxMessage(ctx context.Context, tenantID uuid.UUID, input InboxMessageEventInput) (*domain.InboxThread, *domain.InboxMessage, error)
	AddInboxMessage(ctx context.Context, tenantID, threadID uuid.UUID, input InboxMessageEventInput) (*domain.InboxThread, *domain.InboxMessage, error)
	GetInboxThread(ctx context.Context, tenantID, threadID uuid.UUID) (*domain.InboxThread, error)
	ListInboxThreads(ctx context.Context, tenantID uuid.UUID, opt InboxThreadListOptions) (*ListResult[domain.InboxThread], error)
	ListInboxMessages(ctx context.Context, tenantID, threadID uuid.UUID, opt ListOptions) (*ListResult[domain.InboxMessage], error)
	UpdateInboxThread(ctx context.Context, thread *domain.InboxThread) (*domain.InboxThread, error)
	ArchiveInboxThread(ctx context.Context, tenantID, threadID uuid.UUID) error
}

type SocialRepository interface {
	CreateSocialAccount(ctx context.Context, account *domain.SocialAccount) (*domain.SocialAccount, error)
	GetSocialAccount(ctx context.Context, tenantID, accountID uuid.UUID) (*domain.SocialAccount, error)
	ListSocialAccounts(ctx context.Context, tenantID uuid.UUID, opt SocialAccountListOptions) (*ListResult[domain.SocialAccount], error)
	UpdateSocialAccount(ctx context.Context, account *domain.SocialAccount) (*domain.SocialAccount, error)
	ArchiveSocialAccount(ctx context.Context, tenantID, accountID uuid.UUID) error
	CreateSocialContentPillar(ctx context.Context, pillar *domain.SocialContentPillar) (*domain.SocialContentPillar, error)
	GetSocialContentPillar(ctx context.Context, tenantID, pillarID uuid.UUID) (*domain.SocialContentPillar, error)
	ListSocialContentPillars(ctx context.Context, tenantID uuid.UUID, opt ListOptions) (*ListResult[domain.SocialContentPillar], error)
	UpdateSocialContentPillar(ctx context.Context, pillar *domain.SocialContentPillar) (*domain.SocialContentPillar, error)
	ArchiveSocialContentPillar(ctx context.Context, tenantID, pillarID uuid.UUID) error
	CreateSocialContentBrief(ctx context.Context, brief *domain.SocialContentBrief) (*domain.SocialContentBrief, error)
	GetSocialContentBrief(ctx context.Context, tenantID, briefID uuid.UUID) (*domain.SocialContentBrief, error)
	ListSocialContentBriefs(ctx context.Context, tenantID uuid.UUID, opt SocialContentBriefListOptions) (*ListResult[domain.SocialContentBrief], error)
	UpdateSocialContentBrief(ctx context.Context, brief *domain.SocialContentBrief) (*domain.SocialContentBrief, error)
	MarkSocialContentBriefConverted(ctx context.Context, tenantID, briefID, postID uuid.UUID) (*domain.SocialContentBrief, error)
	ArchiveSocialContentBrief(ctx context.Context, tenantID, briefID uuid.UUID) error
	CreateSocialPost(ctx context.Context, post *domain.SocialPost) (*domain.SocialPost, error)
	GetSocialPost(ctx context.Context, tenantID, postID uuid.UUID) (*domain.SocialPost, error)
	ListSocialPosts(ctx context.Context, tenantID uuid.UUID, opt SocialPostListOptions) (*ListResult[domain.SocialPost], error)
	ListSocialPostsForCalendar(ctx context.Context, tenantID uuid.UUID, opt SocialCalendarOptions) (*ListResult[domain.SocialPost], error)
	UpdateSocialPost(ctx context.Context, post *domain.SocialPost) (*domain.SocialPost, error)
	ArchiveSocialPost(ctx context.Context, tenantID, postID uuid.UUID) error
	ReplaceSocialPostChannels(ctx context.Context, tenantID uuid.UUID, post *domain.SocialPost) error
	ListSocialPostChannels(ctx context.Context, tenantID, postID uuid.UUID) ([]*domain.SocialPostChannel, error)
	UpdateSocialPostChannelResult(ctx context.Context, tenantID, channelID uuid.UUID, input SocialPostPublishResultInput) (*domain.SocialPostChannel, error)
	CreateSocialAsset(ctx context.Context, asset *domain.SocialAsset) (*domain.SocialAsset, error)
	ListSocialAssets(ctx context.Context, tenantID uuid.UUID, opt SocialAssetListOptions) (*ListResult[domain.SocialAsset], error)
	UpsertSocialPostVariant(ctx context.Context, tenantID uuid.UUID, postID uuid.UUID, input SocialPostVariantInput) (*domain.SocialPostVariant, error)
	ListSocialPostVariants(ctx context.Context, tenantID, postID uuid.UUID) ([]*domain.SocialPostVariant, error)
	AttachSocialPostAsset(ctx context.Context, tenantID uuid.UUID, postID uuid.UUID, input SocialPostAssetInput) (*domain.SocialPostAsset, error)
	ListSocialPostAssets(ctx context.Context, tenantID, postID uuid.UUID) ([]*domain.SocialPostAsset, error)
	CreateSocialPostApproval(ctx context.Context, tenantID, postID uuid.UUID, input SocialPostApprovalInput, decision string) (*domain.SocialPostApproval, error)
	ListSocialPostApprovals(ctx context.Context, tenantID, postID uuid.UUID) ([]*domain.SocialPostApproval, error)
}

type CompanyService interface {
	CreateCompany(ctx context.Context, tenantID uuid.UUID, input CompanyCreateInput) (*domain.Company, error)
	GetCompany(ctx context.Context, tenantID, companyID uuid.UUID) (*domain.Company, error)
	ListCompanies(ctx context.Context, tenantID uuid.UUID, opt ListOptions) (*ListResult[domain.Company], error)
	UpdateCompany(ctx context.Context, tenantID, companyID uuid.UUID, input CompanyUpdateInput) (*domain.Company, error)
	ArchiveCompany(ctx context.Context, tenantID, companyID uuid.UUID) error
}

type LeadService interface {
	CreateLead(ctx context.Context, tenantID uuid.UUID, input LeadCreateInput) (*domain.Lead, error)
	CreateLeadCaptureForm(ctx context.Context, tenantID uuid.UUID, input LeadCaptureFormCreateInput) (*domain.LeadCaptureForm, error)
	GetLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID) (*domain.LeadCaptureForm, error)
	ListLeadCaptureForms(ctx context.Context, tenantID uuid.UUID, opt ListOptions) (*ListResult[domain.LeadCaptureForm], error)
	UpdateLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID, input LeadCaptureFormUpdateInput) (*domain.LeadCaptureForm, error)
	ArchiveLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID) error
	CapturePublicLead(ctx context.Context, formKey string, input PublicLeadCaptureInput, ipAddress, userAgent, origin string) (*domain.Lead, error)
	GetLead(ctx context.Context, tenantID, leadID uuid.UUID) (*domain.Lead, error)
	ListLeads(ctx context.Context, tenantID uuid.UUID, opt LeadListOptions) (*ListResult[domain.Lead], error)
	UpdateLead(ctx context.Context, tenantID, leadID uuid.UUID, input LeadUpdateInput) (*domain.Lead, error)
	AssignLead(ctx context.Context, tenantID, leadID uuid.UUID, assignedToUserID *uuid.UUID) (*domain.Lead, error)
	ArchiveLead(ctx context.Context, tenantID, leadID uuid.UUID) error
	QualifyLead(ctx context.Context, tenantID, leadID uuid.UUID) (*domain.Lead, error)
	RejectLead(ctx context.Context, tenantID, leadID uuid.UUID, reason string) (*domain.Lead, error)
	MarkLeadSpam(ctx context.Context, tenantID, leadID uuid.UUID, reason string) (*domain.Lead, error)
	ConvertLead(ctx context.Context, tenantID, leadID uuid.UUID, input LeadConvertInput) (*domain.Lead, error)
}

type BrandService interface {
	GetBrandProfile(ctx context.Context, tenantID uuid.UUID) (*domain.BrandProfile, error)
	UpsertBrandProfile(ctx context.Context, tenantID uuid.UUID, input BrandProfileInput) (*domain.BrandProfile, error)
	GetPublicLeadCaptureConfig(ctx context.Context, formKey string) (*PublicLeadCaptureConfig, error)
}

type AutomationEventService interface {
	ListAutomationEvents(ctx context.Context, tenantID uuid.UUID, opt AutomationEventListOptions) (*ListResult[domain.AutomationEvent], error)
}

type ContactService interface {
	CreateContact(ctx context.Context, tenantID uuid.UUID, input ContactCreateInput) (*domain.Contact, error)
	GetContact(ctx context.Context, tenantID, contactID uuid.UUID) (*domain.Contact, error)
	FindContactByIdentity(ctx context.Context, tenantID uuid.UUID, email, phone *string) (*domain.Contact, error)
	ListContacts(ctx context.Context, tenantID uuid.UUID, opt ListOptions) (*ListResult[domain.Contact], error)
	UpdateContact(ctx context.Context, tenantID, contactID uuid.UUID, input ContactUpdateInput) (*domain.Contact, error)
	ArchiveContact(ctx context.Context, tenantID, contactID uuid.UUID) error
}

type DashboardService interface {
	GetDashboardSummary(ctx context.Context, tenantID uuid.UUID) (*domain.DashboardSummary, error)
}

type PipelineService interface {
	EnsureDefaultPipeline(ctx context.Context, tenantID uuid.UUID) (*domain.Pipeline, error)
	GetDefaultPipeline(ctx context.Context, tenantID uuid.UUID) (*domain.Pipeline, error)
	ListPipelines(ctx context.Context, tenantID uuid.UUID) ([]*domain.Pipeline, error)
}

type DealService interface {
	CreateDeal(ctx context.Context, tenantID uuid.UUID, input DealCreateInput) (*domain.Deal, error)
	GetDeal(ctx context.Context, tenantID, dealID uuid.UUID) (*domain.Deal, error)
	ListDeals(ctx context.Context, tenantID uuid.UUID, opt ListOptions) (*ListResult[domain.Deal], error)
	UpdateDeal(ctx context.Context, tenantID, dealID uuid.UUID, input DealUpdateInput) (*domain.Deal, error)
	MoveDealStage(ctx context.Context, tenantID, dealID uuid.UUID, input DealMoveInput) (*domain.Deal, error)
	MarkDealWon(ctx context.Context, tenantID, dealID uuid.UUID, changedByUserID *uuid.UUID) (*domain.Deal, error)
	MarkDealLost(ctx context.Context, tenantID, dealID uuid.UUID, input DealLostInput) (*domain.Deal, error)
	ArchiveDeal(ctx context.Context, tenantID, dealID uuid.UUID) error
	ListDealStageHistory(ctx context.Context, tenantID, dealID uuid.UUID) ([]*domain.DealStageHistory, error)
}

type TaskService interface {
	CreateTask(ctx context.Context, tenantID uuid.UUID, input TaskCreateInput) (*domain.Task, error)
	GetTask(ctx context.Context, tenantID, taskID uuid.UUID) (*domain.Task, error)
	ListTasks(ctx context.Context, tenantID uuid.UUID, opt TaskListOptions) (*ListResult[domain.Task], error)
	UpdateTask(ctx context.Context, tenantID, taskID uuid.UUID, input TaskUpdateInput) (*domain.Task, error)
	CompleteTask(ctx context.Context, tenantID, taskID uuid.UUID, input TaskCompleteInput) (*domain.Task, error)
	CancelTask(ctx context.Context, tenantID, taskID uuid.UUID) (*domain.Task, error)
	ArchiveTask(ctx context.Context, tenantID, taskID uuid.UUID) error
}

type InboxService interface {
	IngestMessageEvent(ctx context.Context, tenantID uuid.UUID, input InboxMessageEventInput) (*domain.InboxThread, *domain.InboxMessage, error)
	GetInboxThread(ctx context.Context, tenantID, threadID uuid.UUID) (*domain.InboxThread, error)
	ListInboxThreads(ctx context.Context, tenantID uuid.UUID, opt InboxThreadListOptions) (*ListResult[domain.InboxThread], error)
	ListInboxMessages(ctx context.Context, tenantID, threadID uuid.UUID, opt ListOptions) (*ListResult[domain.InboxMessage], error)
	SendInboxReply(ctx context.Context, tenantID, threadID uuid.UUID, input InboxReplyInput) (*domain.InboxThread, *domain.InboxMessage, error)
	UpdateInboxThread(ctx context.Context, tenantID, threadID uuid.UUID, input InboxThreadUpdateInput) (*domain.InboxThread, error)
	MarkInboxThreadRead(ctx context.Context, tenantID, threadID uuid.UUID) (*domain.InboxThread, error)
	ArchiveInboxThread(ctx context.Context, tenantID, threadID uuid.UUID) error
}

type SocialService interface {
	CreateSocialAccount(ctx context.Context, tenantID uuid.UUID, input SocialAccountInput) (*domain.SocialAccount, error)
	GetSocialAccount(ctx context.Context, tenantID, accountID uuid.UUID) (*domain.SocialAccount, error)
	ListSocialAccounts(ctx context.Context, tenantID uuid.UUID, opt SocialAccountListOptions) (*ListResult[domain.SocialAccount], error)
	UpdateSocialAccount(ctx context.Context, tenantID, accountID uuid.UUID, input SocialAccountInput) (*domain.SocialAccount, error)
	ArchiveSocialAccount(ctx context.Context, tenantID, accountID uuid.UUID) error
	CreateSocialContentPillar(ctx context.Context, tenantID uuid.UUID, input SocialContentPillarInput) (*domain.SocialContentPillar, error)
	ListSocialContentPillars(ctx context.Context, tenantID uuid.UUID, opt ListOptions) (*ListResult[domain.SocialContentPillar], error)
	UpdateSocialContentPillar(ctx context.Context, tenantID, pillarID uuid.UUID, input SocialContentPillarInput) (*domain.SocialContentPillar, error)
	ArchiveSocialContentPillar(ctx context.Context, tenantID, pillarID uuid.UUID) error
	CreateSocialContentBrief(ctx context.Context, tenantID uuid.UUID, input SocialContentBriefInput) (*domain.SocialContentBrief, error)
	GetSocialContentBrief(ctx context.Context, tenantID, briefID uuid.UUID) (*domain.SocialContentBrief, error)
	ListSocialContentBriefs(ctx context.Context, tenantID uuid.UUID, opt SocialContentBriefListOptions) (*ListResult[domain.SocialContentBrief], error)
	UpdateSocialContentBrief(ctx context.Context, tenantID, briefID uuid.UUID, input SocialContentBriefInput) (*domain.SocialContentBrief, error)
	ArchiveSocialContentBrief(ctx context.Context, tenantID, briefID uuid.UUID) error
	CreateSocialContentPackage(ctx context.Context, tenantID uuid.UUID, input SocialContentPackageInput) (*domain.SocialPost, error)
	CreateSocialPost(ctx context.Context, tenantID uuid.UUID, input SocialPostInput) (*domain.SocialPost, error)
	GetSocialPost(ctx context.Context, tenantID, postID uuid.UUID) (*domain.SocialPost, error)
	ListSocialPosts(ctx context.Context, tenantID uuid.UUID, opt SocialPostListOptions) (*ListResult[domain.SocialPost], error)
	ListSocialPostsForCalendar(ctx context.Context, tenantID uuid.UUID, opt SocialCalendarOptions) (*ListResult[domain.SocialPost], error)
	UpdateSocialPost(ctx context.Context, tenantID, postID uuid.UUID, input SocialPostInput) (*domain.SocialPost, error)
	SubmitSocialPostForReview(ctx context.Context, tenantID, postID uuid.UUID) (*domain.SocialPost, error)
	ApproveSocialPost(ctx context.Context, tenantID, postID uuid.UUID, input SocialPostApprovalInput) (*domain.SocialPost, error)
	ScheduleSocialPost(ctx context.Context, tenantID, postID uuid.UUID, scheduledAt time.Time) (*domain.SocialPost, error)
	RecordSocialPostChannelResult(ctx context.Context, tenantID, channelID uuid.UUID, input SocialPostPublishResultInput) (*domain.SocialPostChannel, error)
	ArchiveSocialPost(ctx context.Context, tenantID, postID uuid.UUID) error
	CreateSocialAsset(ctx context.Context, tenantID uuid.UUID, input SocialAssetInput) (*domain.SocialAsset, error)
	ListSocialAssets(ctx context.Context, tenantID uuid.UUID, opt SocialAssetListOptions) (*ListResult[domain.SocialAsset], error)
}

type MessageDispatcher interface {
	SendInboxReply(ctx context.Context, tenantID uuid.UUID, input DispatchInboxReplyInput) (*DispatchReceipt, error)
}

package domain

import (
	"time"

	"github.com/google/uuid"
)

type SocialProvider string

const (
	SocialProviderFacebook  SocialProvider = "facebook"
	SocialProviderInstagram SocialProvider = "instagram"
	SocialProviderLinkedIn  SocialProvider = "linkedin"
	SocialProviderX         SocialProvider = "x"
	SocialProviderYouTube   SocialProvider = "youtube"
	SocialProviderOther     SocialProvider = "other"
)

type SocialAccountStatus string

const (
	SocialAccountStatusManual       SocialAccountStatus = "manual"
	SocialAccountStatusConnected    SocialAccountStatus = "connected"
	SocialAccountStatusDisconnected SocialAccountStatus = "disconnected"
	SocialAccountStatusArchived     SocialAccountStatus = "archived"
)

type SocialAccountType string

const (
	SocialAccountTypeCompanyPage     SocialAccountType = "company_page"
	SocialAccountTypePersonalProfile SocialAccountType = "personal_profile"
	SocialAccountTypeCreatorAccount  SocialAccountType = "creator_account"
	SocialAccountTypeAdAccount       SocialAccountType = "ad_account"
	SocialAccountTypeGroup           SocialAccountType = "group"
	SocialAccountTypeOther           SocialAccountType = "other"
)

type SocialAuthStatus string

const (
	SocialAuthManual    SocialAuthStatus = "manual"
	SocialAuthPending   SocialAuthStatus = "pending"
	SocialAuthConnected SocialAuthStatus = "connected"
	SocialAuthExpired   SocialAuthStatus = "expired"
	SocialAuthRevoked   SocialAuthStatus = "revoked"
	SocialAuthFailed    SocialAuthStatus = "failed"
)

type SocialAccountApprovalStatus string

const (
	SocialAccountApprovalRequested SocialAccountApprovalStatus = "requested"
	SocialAccountApprovalApproved  SocialAccountApprovalStatus = "approved"
	SocialAccountApprovalRejected  SocialAccountApprovalStatus = "rejected"
)

type SocialPostStatus string

const (
	SocialPostStatusDraft     SocialPostStatus = "draft"
	SocialPostStatusReview    SocialPostStatus = "review"
	SocialPostStatusApproved  SocialPostStatus = "approved"
	SocialPostStatusScheduled SocialPostStatus = "scheduled"
	SocialPostStatusPublished SocialPostStatus = "published"
	SocialPostStatusFailed    SocialPostStatus = "failed"
	SocialPostStatusCancelled SocialPostStatus = "cancelled"
	SocialPostStatusArchived  SocialPostStatus = "archived"
)

type SocialApprovalStatus string

const (
	SocialApprovalDraft    SocialApprovalStatus = "draft"
	SocialApprovalPending  SocialApprovalStatus = "pending"
	SocialApprovalApproved SocialApprovalStatus = "approved"
	SocialApprovalRejected SocialApprovalStatus = "rejected"
)

type SocialPublishStatus string

const (
	SocialPublishNotReady  SocialPublishStatus = "not_ready"
	SocialPublishReady     SocialPublishStatus = "ready"
	SocialPublishScheduled SocialPublishStatus = "scheduled"
	SocialPublishPublished SocialPublishStatus = "published"
	SocialPublishFailed    SocialPublishStatus = "failed"
	SocialPublishCancelled SocialPublishStatus = "cancelled"
)

type SocialChannelStatus string

const (
	SocialChannelDraft     SocialChannelStatus = "draft"
	SocialChannelScheduled SocialChannelStatus = "scheduled"
	SocialChannelPublished SocialChannelStatus = "published"
	SocialChannelFailed    SocialChannelStatus = "failed"
	SocialChannelCancelled SocialChannelStatus = "cancelled"
)

type SocialAssetType string

const (
	SocialAssetImage       SocialAssetType = "image"
	SocialAssetVideo       SocialAssetType = "video"
	SocialAssetAudio       SocialAssetType = "audio"
	SocialAssetDocument    SocialAssetType = "document"
	SocialAssetThumbnail   SocialAssetType = "thumbnail"
	SocialAssetSubtitle    SocialAssetType = "subtitle"
	SocialAssetExternalURL SocialAssetType = "external_url"
)

type SocialPostFormat string

const (
	SocialPostFormatTextLink    SocialPostFormat = "text_link"
	SocialPostFormatSingleImage SocialPostFormat = "single_image"
	SocialPostFormatCarousel    SocialPostFormat = "carousel"
	SocialPostFormatVideo       SocialPostFormat = "video"
	SocialPostFormatReel        SocialPostFormat = "reel"
	SocialPostFormatStory       SocialPostFormat = "story"
	SocialPostFormatDocument    SocialPostFormat = "document"
	SocialPostFormatAudio       SocialPostFormat = "audio"
)

type SocialValidationStatus string

const (
	SocialValidationNotChecked SocialValidationStatus = "not_checked"
	SocialValidationValid      SocialValidationStatus = "valid"
	SocialValidationWarning    SocialValidationStatus = "warning"
	SocialValidationBlocked    SocialValidationStatus = "blocked"
)

type SocialPublishJobStatus string

const (
	SocialPublishJobQueued    SocialPublishJobStatus = "queued"
	SocialPublishJobRunning   SocialPublishJobStatus = "running"
	SocialPublishJobSucceeded SocialPublishJobStatus = "succeeded"
	SocialPublishJobFailed    SocialPublishJobStatus = "failed"
	SocialPublishJobCancelled SocialPublishJobStatus = "cancelled"
)

type SocialCreationMode string

const (
	SocialCreationManualUpload SocialCreationMode = "manual_upload"
	SocialCreationAIAssisted   SocialCreationMode = "ai_assisted"
	SocialCreationCardTemplate SocialCreationMode = "card_template"
)

type SocialContentBriefStatus string

const (
	SocialContentBriefDraft     SocialContentBriefStatus = "draft"
	SocialContentBriefReady     SocialContentBriefStatus = "ready"
	SocialContentBriefConverted SocialContentBriefStatus = "converted"
	SocialContentBriefArchived  SocialContentBriefStatus = "archived"
)

type SocialAccount struct {
	ID                uuid.UUID                   `json:"id"`
	TenantID          uuid.UUID                   `json:"tenant_id"`
	Provider          SocialProvider              `json:"provider"`
	AccountType       SocialAccountType           `json:"account_type"`
	ExternalAccountID *string                     `json:"external_account_id,omitempty"`
	Handle            string                      `json:"handle"`
	DisplayName       string                      `json:"display_name"`
	ProfileURL        *string                     `json:"profile_url,omitempty"`
	Status            SocialAccountStatus         `json:"status"`
	AuthStatus        SocialAuthStatus            `json:"auth_status"`
	ApprovalStatus    SocialAccountApprovalStatus `json:"approval_status"`
	ConnectionMode    string                      `json:"connection_mode"`
	Capabilities      []string                    `json:"capabilities"`
	Permissions       []string                    `json:"permissions"`
	ConnectedByUserID *uuid.UUID                  `json:"connected_by_user_id,omitempty"`
	ApprovedByUserID  *uuid.UUID                  `json:"approved_by_user_id,omitempty"`
	AuthExpiresAt     *time.Time                  `json:"auth_expires_at,omitempty"`
	Metadata          map[string]any              `json:"metadata"`
	LastSyncedAt      *time.Time                  `json:"last_synced_at,omitempty"`
	ArchivedAt        *time.Time                  `json:"archived_at,omitempty"`
	CreatedAt         time.Time                   `json:"created_at"`
	UpdatedAt         time.Time                   `json:"updated_at"`
}

type SocialContentPillar struct {
	ID          uuid.UUID    `json:"id"`
	TenantID    uuid.UUID    `json:"tenant_id"`
	Name        string       `json:"name"`
	Description *string      `json:"description,omitempty"`
	Color       *string      `json:"color,omitempty"`
	Status      RecordStatus `json:"status"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type SocialContentBrief struct {
	ID                uuid.UUID                `json:"id"`
	TenantID          uuid.UUID                `json:"tenant_id"`
	PillarID          *uuid.UUID               `json:"pillar_id,omitempty"`
	CreatedByUserID   *uuid.UUID               `json:"created_by_user_id,omitempty"`
	ConvertedPostID   *uuid.UUID               `json:"converted_post_id,omitempty"`
	Title             string                   `json:"title"`
	CampaignName      *string                  `json:"campaign_name,omitempty"`
	Objective         string                   `json:"objective"`
	CreationMode      SocialCreationMode       `json:"creation_mode"`
	ContentFormat     SocialPostFormat         `json:"content_format"`
	Audience          *string                  `json:"audience,omitempty"`
	Offer             *string                  `json:"offer,omitempty"`
	Topic             string                   `json:"topic"`
	KeyMessage        *string                  `json:"key_message,omitempty"`
	CTA               *string                  `json:"cta,omitempty"`
	CreativeDirection *string                  `json:"creative_direction,omitempty"`
	VisualPrompt      *string                  `json:"visual_prompt,omitempty"`
	CopyPrompt        *string                  `json:"copy_prompt,omitempty"`
	BrandSnapshot     map[string]any           `json:"brand_snapshot"`
	AIMasterPrompt    *string                  `json:"ai_master_prompt,omitempty"`
	AITaskPrompt      *string                  `json:"ai_task_prompt,omitempty"`
	Status            SocialContentBriefStatus `json:"status"`
	Metadata          map[string]any           `json:"metadata"`
	ArchivedAt        *time.Time               `json:"archived_at,omitempty"`
	CreatedAt         time.Time                `json:"created_at"`
	UpdatedAt         time.Time                `json:"updated_at"`
}

type SocialPost struct {
	ID               uuid.UUID             `json:"id"`
	TenantID         uuid.UUID             `json:"tenant_id"`
	PillarID         *uuid.UUID            `json:"pillar_id,omitempty"`
	ContentBriefID   *uuid.UUID            `json:"content_brief_id,omitempty"`
	Title            string                `json:"title"`
	Body             string                `json:"body"`
	Objective        string                `json:"objective"`
	Status           SocialPostStatus      `json:"status"`
	ApprovalStatus   SocialApprovalStatus  `json:"approval_status"`
	PublishStatus    SocialPublishStatus   `json:"publish_status"`
	ScheduledAt      *time.Time            `json:"scheduled_at,omitempty"`
	PublishedAt      *time.Time            `json:"published_at,omitempty"`
	PublishedURL     *string               `json:"published_url,omitempty"`
	OwnerUserID      *uuid.UUID            `json:"owner_user_id,omitempty"`
	ApprovedByUserID *uuid.UUID            `json:"approved_by_user_id,omitempty"`
	ApprovedAt       *time.Time            `json:"approved_at,omitempty"`
	ComplianceNotes  *string               `json:"compliance_notes,omitempty"`
	UTMSource        *string               `json:"utm_source,omitempty"`
	UTMMedium        *string               `json:"utm_medium,omitempty"`
	UTMCampaign      *string               `json:"utm_campaign,omitempty"`
	Metadata         map[string]any        `json:"metadata"`
	ArchivedAt       *time.Time            `json:"archived_at,omitempty"`
	CreatedAt        time.Time             `json:"created_at"`
	UpdatedAt        time.Time             `json:"updated_at"`
	Channels         []*SocialPostChannel  `json:"channels,omitempty"`
	Assets           []*SocialPostAsset    `json:"assets,omitempty"`
	Variants         []*SocialPostVariant  `json:"variants,omitempty"`
	Approvals        []*SocialPostApproval `json:"approvals,omitempty"`
}

type SocialPostChannel struct {
	ID              uuid.UUID           `json:"id"`
	TenantID        uuid.UUID           `json:"tenant_id"`
	PostID          uuid.UUID           `json:"post_id"`
	SocialAccountID uuid.UUID           `json:"social_account_id"`
	Provider        SocialProvider      `json:"provider"`
	Status          SocialChannelStatus `json:"status"`
	ProviderPostID  *string             `json:"provider_post_id,omitempty"`
	PublishedURL    *string             `json:"published_url,omitempty"`
	ScheduledAt     *time.Time          `json:"scheduled_at,omitempty"`
	PublishedAt     *time.Time          `json:"published_at,omitempty"`
	Metrics         map[string]any      `json:"metrics"`
	LastMetricsAt   *time.Time          `json:"last_metrics_at,omitempty"`
	ErrorMessage    *string             `json:"error_message,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

type SocialAsset struct {
	ID              uuid.UUID       `json:"id"`
	TenantID        uuid.UUID       `json:"tenant_id"`
	AssetType       SocialAssetType `json:"asset_type"`
	Source          string          `json:"source"`
	ObjectID        *uuid.UUID      `json:"object_id,omitempty"`
	ObjectKey       *string         `json:"object_key,omitempty"`
	ExternalURL     *string         `json:"external_url,omitempty"`
	Filename        *string         `json:"filename,omitempty"`
	ContentType     *string         `json:"content_type,omitempty"`
	SizeBytes       int64           `json:"size_bytes"`
	Width           *int            `json:"width,omitempty"`
	Height          *int            `json:"height,omitempty"`
	DurationMS      *int            `json:"duration_ms,omitempty"`
	AltText         *string         `json:"alt_text,omitempty"`
	Caption         *string         `json:"caption,omitempty"`
	Checksum        *string         `json:"checksum,omitempty"`
	Metadata        map[string]any  `json:"metadata"`
	Status          string          `json:"status"`
	CreatedByUserID *uuid.UUID      `json:"created_by_user_id,omitempty"`
	ArchivedAt      *time.Time      `json:"archived_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type SocialPostVariant struct {
	ID               uuid.UUID              `json:"id"`
	TenantID         uuid.UUID              `json:"tenant_id"`
	PostID           uuid.UUID              `json:"post_id"`
	Provider         SocialProvider         `json:"provider"`
	PostFormat       SocialPostFormat       `json:"post_format"`
	CopyText         string                 `json:"copy_text"`
	Headline         *string                `json:"headline,omitempty"`
	LinkURL          *string                `json:"link_url,omitempty"`
	CTALabel         *string                `json:"cta_label,omitempty"`
	Hashtags         []string               `json:"hashtags"`
	PlatformNotes    *string                `json:"platform_notes,omitempty"`
	ValidationStatus SocialValidationStatus `json:"validation_status"`
	ValidationErrors []map[string]any       `json:"validation_errors"`
	Metadata         map[string]any         `json:"metadata"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
}

type SocialPostAsset struct {
	ID        uuid.UUID      `json:"id"`
	TenantID  uuid.UUID      `json:"tenant_id"`
	PostID    uuid.UUID      `json:"post_id"`
	VariantID *uuid.UUID     `json:"variant_id,omitempty"`
	AssetID   uuid.UUID      `json:"asset_id"`
	Usage     string         `json:"usage"`
	SortOrder int            `json:"sort_order"`
	Metadata  map[string]any `json:"metadata"`
	Asset     *SocialAsset   `json:"asset,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

type SocialPostApproval struct {
	ID                uuid.UUID  `json:"id"`
	TenantID          uuid.UUID  `json:"tenant_id"`
	PostID            uuid.UUID  `json:"post_id"`
	RequestedByUserID *uuid.UUID `json:"requested_by_user_id,omitempty"`
	ReviewerUserID    *uuid.UUID `json:"reviewer_user_id,omitempty"`
	Decision          string     `json:"decision"`
	Comment           *string    `json:"comment,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

type SocialPublishJob struct {
	ID             uuid.UUID              `json:"id"`
	TenantID       uuid.UUID              `json:"tenant_id"`
	PostID         uuid.UUID              `json:"post_id"`
	ChannelID      uuid.UUID              `json:"channel_id"`
	Provider       SocialProvider         `json:"provider"`
	Mode           string                 `json:"mode"`
	Status         SocialPublishJobStatus `json:"status"`
	IdempotencyKey *string                `json:"idempotency_key,omitempty"`
	ScheduledAt    *time.Time             `json:"scheduled_at,omitempty"`
	AttemptedAt    *time.Time             `json:"attempted_at,omitempty"`
	CompletedAt    *time.Time             `json:"completed_at,omitempty"`
	ProviderPostID *string                `json:"provider_post_id,omitempty"`
	PublishedURL   *string                `json:"published_url,omitempty"`
	ErrorCode      *string                `json:"error_code,omitempty"`
	ErrorMessage   *string                `json:"error_message,omitempty"`
	Metadata       map[string]any         `json:"metadata"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

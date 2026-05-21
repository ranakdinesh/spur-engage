package domain

import (
	"time"

	"github.com/google/uuid"
)

type LeadStatus string

const (
	LeadStatusNew              LeadStatus = "new"
	LeadStatusCaptured         LeadStatus = "captured"
	LeadStatusQualified        LeadStatus = "qualified"
	LeadStatusUnqualified      LeadStatus = "unqualified"
	LeadStatusContacted        LeadStatus = "contacted"
	LeadStatusMeetingScheduled LeadStatus = "meeting_scheduled"
	LeadStatusConverted        LeadStatus = "converted"
	LeadStatusLost             LeadStatus = "lost"
	LeadStatusRejected         LeadStatus = "rejected"
	LeadStatusSpam             LeadStatus = "spam"
	LeadStatusArchived         LeadStatus = "archived"
)

type LeadSource string

const (
	LeadSourceWebsite      LeadSource = "website"
	LeadSourceLandingPage  LeadSource = "landing_page"
	LeadSourceWhatsApp     LeadSource = "whatsapp"
	LeadSourceEmail        LeadSource = "email"
	LeadSourceSMS          LeadSource = "sms"
	LeadSourceManual       LeadSource = "manual"
	LeadSourceCSV          LeadSource = "csv"
	LeadSourceLinkedIn     LeadSource = "linkedin"
	LeadSourceAds          LeadSource = "ads"
	LeadSourceReferral     LeadSource = "referral"
	LeadSourceEvent        LeadSource = "event"
	LeadSourceAPI          LeadSource = "api"
	LeadSourceChatbot      LeadSource = "chatbot"
	LeadSourceMarketplace  LeadSource = "marketplace"
	LeadSourceDiscoveryBot LeadSource = "discovery_bot"
	LeadSourceOther        LeadSource = "other"
)

type LeadInterestArea string

const (
	LeadInterestSecurity   LeadInterestArea = "security"
	LeadInterestAutomation LeadInterestArea = "automation"
	LeadInterestMarketing  LeadInterestArea = "marketing"
	LeadInterestMixed      LeadInterestArea = "mixed"
	LeadInterestUnknown    LeadInterestArea = "unknown"
)

type LeadPriority string

const (
	LeadPriorityLow    LeadPriority = "low"
	LeadPriorityMedium LeadPriority = "medium"
	LeadPriorityHigh   LeadPriority = "high"
	LeadPriorityUrgent LeadPriority = "urgent"
)

type Lead struct {
	ID                 uuid.UUID        `json:"id"`
	TenantID           uuid.UUID        `json:"tenant_id"`
	Source             LeadSource       `json:"source"`
	SourceDetail       *string          `json:"source_detail,omitempty"`
	Channel            InboxChannel     `json:"channel"`
	Status             LeadStatus       `json:"status"`
	Stage              string           `json:"stage"`
	Name               string           `json:"name"`
	Email              *string          `json:"email,omitempty"`
	Phone              *string          `json:"phone,omitempty"`
	CompanyName        *string          `json:"company_name,omitempty"`
	Website            *string          `json:"website,omitempty"`
	Country            *string          `json:"country,omitempty"`
	City               *string          `json:"city,omitempty"`
	InterestArea       LeadInterestArea `json:"interest_area"`
	Message            *string          `json:"message,omitempty"`
	BudgetRange        *string          `json:"budget_range,omitempty"`
	Timeline           *string          `json:"timeline,omitempty"`
	UTMSource          *string          `json:"utm_source,omitempty"`
	UTMMedium          *string          `json:"utm_medium,omitempty"`
	UTMCampaign        *string          `json:"utm_campaign,omitempty"`
	UTMTerm            *string          `json:"utm_term,omitempty"`
	UTMContent         *string          `json:"utm_content,omitempty"`
	ReferrerURL        *string          `json:"referrer_url,omitempty"`
	LandingPageURL     *string          `json:"landing_page_url,omitempty"`
	IPAddress          *string          `json:"ip_address,omitempty"`
	UserAgent          *string          `json:"user_agent,omitempty"`
	ConsentStatus      string           `json:"consent_status"`
	Score              int              `json:"score"`
	Priority           LeadPriority     `json:"priority"`
	AssignedToUserID   *uuid.UUID       `json:"assigned_to_user_id,omitempty"`
	ConvertedContactID *uuid.UUID       `json:"converted_contact_id,omitempty"`
	ConvertedCompanyID *uuid.UUID       `json:"converted_company_id,omitempty"`
	ConvertedDealID    *uuid.UUID       `json:"converted_deal_id,omitempty"`
	ExternalID         *string          `json:"external_id,omitempty"`
	Evidence           map[string]any   `json:"evidence"`
	AIInsights         map[string]any   `json:"ai_insights"`
	Metadata           map[string]any   `json:"metadata"`
	RejectedReason     *string          `json:"rejected_reason,omitempty"`
	LostReason         *string          `json:"lost_reason,omitempty"`
	ArchivedAt         *time.Time       `json:"archived_at,omitempty"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

type LeadCaptureForm struct {
	ID               uuid.UUID      `json:"id"`
	TenantID         uuid.UUID      `json:"tenant_id"`
	Name             string         `json:"name"`
	FormKey          string         `json:"form_key"`
	DefaultSource    LeadSource     `json:"default_source"`
	DefaultChannel   InboxChannel   `json:"default_channel"`
	AllowedOrigins   []string       `json:"allowed_origins"`
	RequireConsent   bool           `json:"require_consent"`
	CaptchaEnabled   bool           `json:"captcha_enabled"`
	DailyLimit       int            `json:"daily_limit"`
	NotifyUserID     *uuid.UUID     `json:"notify_user_id,omitempty"`
	AutoAssignUserID *uuid.UUID     `json:"auto_assign_user_id,omitempty"`
	Metadata         map[string]any `json:"metadata"`
	Status           RecordStatus   `json:"status"`
	ArchivedAt       *time.Time     `json:"archived_at,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

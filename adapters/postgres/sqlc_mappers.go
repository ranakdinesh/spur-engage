package postgres

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
)

func uuidToPg(value *uuid.UUID) pgtype.UUID {
	if value == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *value, Valid: true}
}

func pgToUUID(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	id := uuid.UUID(value.Bytes)
	return &id
}

func pgToTime(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	t := value.Time
	return &t
}

func pgDateToTime(value pgtype.Date) *time.Time {
	if !value.Valid {
		return nil
	}
	t := value.Time
	return &t
}

func timeToPgDate(value *time.Time) pgtype.Date {
	if value == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *value, Valid: true}
}

func timeToPgTimestamptz(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *value, Valid: true}
}

func numericFromFloat(value float64) pgtype.Numeric {
	var numeric pgtype.Numeric
	_ = numeric.Scan(strconv.FormatFloat(value, 'f', -1, 64))
	return numeric
}

func intToInt32Ptr(value *int) *int32 {
	if value == nil {
		return nil
	}
	v := int32(*value)
	return &v
}

func int32ToIntPtr(value *int32) *int {
	if value == nil {
		return nil
	}
	v := int(*value)
	return &v
}

func companySizeToString(value *domain.CompanySize) *string {
	if value == nil {
		return nil
	}
	size := string(*value)
	return &size
}

func rawJSON(value map[string]any) json.RawMessage {
	data, err := jsonObject(value)
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(data)
}

func mapAutomationEvent(row sqlc.EngageAutomationEvents) *domain.AutomationEvent {
	event := &domain.AutomationEvent{
		ID:             row.ID,
		TenantID:       row.TenantID,
		EventType:      row.EventType,
		AggregateType:  row.AggregateType,
		AggregateID:    row.AggregateID,
		Source:         row.Source,
		IdempotencyKey: row.IdempotencyKey,
		Status:         domain.AutomationEventStatus(row.Status),
		Attempts:       int(row.Attempts),
		AvailableAt:    row.AvailableAt,
		ProcessedAt:    pgToTime(row.ProcessedAt),
		LastError:      row.LastError,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}
	_ = json.Unmarshal(row.Payload, &event.Payload)
	return event
}

func mapAutomationEventListRow(row sqlc.ListAutomationEventsRow) (*domain.AutomationEvent, int) {
	event := mapAutomationEvent(sqlc.EngageAutomationEvents{
		ID:             row.ID,
		TenantID:       row.TenantID,
		EventType:      row.EventType,
		AggregateType:  row.AggregateType,
		AggregateID:    row.AggregateID,
		Source:         row.Source,
		IdempotencyKey: row.IdempotencyKey,
		Payload:        row.Payload,
		Status:         row.Status,
		Attempts:       row.Attempts,
		AvailableAt:    row.AvailableAt,
		ProcessedAt:    row.ProcessedAt,
		LastError:      row.LastError,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	})
	return event, int(row.TotalCount)
}

func mapBrandProfile(row sqlc.EngageBrandProfiles) *domain.BrandProfile {
	brand := &domain.BrandProfile{
		ID:                  row.ID,
		TenantID:            row.TenantID,
		BrandName:           row.BrandName,
		LegalName:           row.LegalName,
		Tagline:             row.Tagline,
		Description:         row.Description,
		WebsiteURL:          row.WebsiteUrl,
		LogoURL:             row.LogoUrl,
		FaviconURL:          row.FaviconUrl,
		PrimaryColor:        row.PrimaryColor,
		SecondaryColor:      row.SecondaryColor,
		AccentColor:         row.AccentColor,
		BackgroundColor:     row.BackgroundColor,
		TextColor:           row.TextColor,
		FontFamily:          row.FontFamily,
		ToneOfVoice:         row.ToneOfVoice,
		AudienceSummary:     row.AudienceSummary,
		ValueProposition:    row.ValueProposition,
		CTAStyle:            row.CtaStyle,
		PrivacyPolicyURL:    row.PrivacyPolicyUrl,
		TermsURL:            row.TermsUrl,
		ContactEmail:        row.ContactEmail,
		ContactPhone:        row.ContactPhone,
		LinkedInURL:         row.LinkedinUrl,
		FacebookURL:         row.FacebookUrl,
		InstagramURL:        row.InstagramUrl,
		XURL:                row.XUrl,
		YouTubeURL:          row.YoutubeUrl,
		WhatsAppNumber:      row.WhatsappNumber,
		DefaultUTMSource:    row.DefaultUtmSource,
		DefaultUTMMedium:    row.DefaultUtmMedium,
		DefaultUTMCampaign:  row.DefaultUtmCampaign,
		ComplianceFooter:    row.ComplianceFooter,
		DisallowedClaims:    row.DisallowedClaims,
		RequiredDisclosures: row.RequiredDisclosures,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
	}
	_ = json.Unmarshal(row.Metadata, &brand.Metadata)
	return brand
}

func mapLead(row sqlc.EngageLeads) *domain.Lead {
	lead := &domain.Lead{
		ID:                 row.ID,
		TenantID:           row.TenantID,
		Source:             domain.LeadSource(row.Source),
		SourceDetail:       row.SourceDetail,
		Channel:            domain.InboxChannel(row.Channel),
		Status:             domain.LeadStatus(row.Status),
		Stage:              row.Stage,
		Name:               row.Name,
		Email:              row.Email,
		Phone:              row.Phone,
		CompanyName:        row.CompanyName,
		Website:            row.Website,
		Country:            row.Country,
		City:               row.City,
		InterestArea:       domain.LeadInterestArea(row.InterestArea),
		Message:            row.Message,
		BudgetRange:        row.BudgetRange,
		Timeline:           row.Timeline,
		UTMSource:          row.UtmSource,
		UTMMedium:          row.UtmMedium,
		UTMCampaign:        row.UtmCampaign,
		UTMTerm:            row.UtmTerm,
		UTMContent:         row.UtmContent,
		ReferrerURL:        row.ReferrerUrl,
		LandingPageURL:     row.LandingPageUrl,
		IPAddress:          row.IpAddress,
		UserAgent:          row.UserAgent,
		ConsentStatus:      row.ConsentStatus,
		Score:              int(row.Score),
		Priority:           domain.LeadPriority(row.Priority),
		AssignedToUserID:   pgToUUID(row.AssignedToUserID),
		ConvertedContactID: pgToUUID(row.ConvertedContactID),
		ConvertedCompanyID: pgToUUID(row.ConvertedCompanyID),
		ConvertedDealID:    pgToUUID(row.ConvertedDealID),
		ExternalID:         row.ExternalID,
		RejectedReason:     row.RejectedReason,
		LostReason:         row.LostReason,
		ArchivedAt:         pgToTime(row.ArchivedAt),
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
	_ = json.Unmarshal(row.Evidence, &lead.Evidence)
	_ = json.Unmarshal(row.AiInsights, &lead.AIInsights)
	_ = json.Unmarshal(row.Metadata, &lead.Metadata)
	return lead
}

func mapLeadListRow(row sqlc.ListLeadsRow) (*domain.Lead, int) {
	lead := mapLead(sqlc.EngageLeads{
		ID:                 row.ID,
		TenantID:           row.TenantID,
		Source:             row.Source,
		SourceDetail:       row.SourceDetail,
		Channel:            row.Channel,
		Status:             row.Status,
		Stage:              row.Stage,
		Name:               row.Name,
		Email:              row.Email,
		Phone:              row.Phone,
		CompanyName:        row.CompanyName,
		Website:            row.Website,
		Country:            row.Country,
		City:               row.City,
		InterestArea:       row.InterestArea,
		Message:            row.Message,
		BudgetRange:        row.BudgetRange,
		Timeline:           row.Timeline,
		UtmSource:          row.UtmSource,
		UtmMedium:          row.UtmMedium,
		UtmCampaign:        row.UtmCampaign,
		UtmTerm:            row.UtmTerm,
		UtmContent:         row.UtmContent,
		ReferrerUrl:        row.ReferrerUrl,
		LandingPageUrl:     row.LandingPageUrl,
		IpAddress:          row.IpAddress,
		UserAgent:          row.UserAgent,
		ConsentStatus:      row.ConsentStatus,
		Score:              row.Score,
		Priority:           row.Priority,
		AssignedToUserID:   row.AssignedToUserID,
		ConvertedContactID: row.ConvertedContactID,
		ConvertedCompanyID: row.ConvertedCompanyID,
		ConvertedDealID:    row.ConvertedDealID,
		ExternalID:         row.ExternalID,
		Evidence:           row.Evidence,
		AiInsights:         row.AiInsights,
		Metadata:           row.Metadata,
		RejectedReason:     row.RejectedReason,
		LostReason:         row.LostReason,
		ArchivedAt:         row.ArchivedAt,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	})
	return lead, int(row.TotalCount)
}

func mapLeadCaptureForm(row sqlc.EngageLeadCaptureForms) *domain.LeadCaptureForm {
	form := &domain.LeadCaptureForm{
		ID:               row.ID,
		TenantID:         row.TenantID,
		Name:             row.Name,
		FormKey:          row.FormKey,
		DefaultSource:    domain.LeadSource(row.DefaultSource),
		DefaultChannel:   domain.InboxChannel(row.DefaultChannel),
		AllowedOrigins:   row.AllowedOrigins,
		RequireConsent:   row.RequireConsent,
		CaptchaEnabled:   row.CaptchaEnabled,
		DailyLimit:       int(row.DailyLimit),
		NotifyUserID:     pgToUUID(row.NotifyUserID),
		AutoAssignUserID: pgToUUID(row.AutoAssignUserID),
		Status:           domain.RecordStatus(row.Status),
		ArchivedAt:       pgToTime(row.ArchivedAt),
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
	_ = json.Unmarshal(row.Metadata, &form.Metadata)
	return form
}

func mapLeadCaptureFormListRow(row sqlc.ListLeadCaptureFormsRow) (*domain.LeadCaptureForm, int) {
	form := mapLeadCaptureForm(sqlc.EngageLeadCaptureForms{
		ID:               row.ID,
		TenantID:         row.TenantID,
		Name:             row.Name,
		FormKey:          row.FormKey,
		DefaultSource:    row.DefaultSource,
		DefaultChannel:   row.DefaultChannel,
		AllowedOrigins:   row.AllowedOrigins,
		RequireConsent:   row.RequireConsent,
		CaptchaEnabled:   row.CaptchaEnabled,
		DailyLimit:       row.DailyLimit,
		NotifyUserID:     row.NotifyUserID,
		AutoAssignUserID: row.AutoAssignUserID,
		Metadata:         row.Metadata,
		Status:           row.Status,
		ArchivedAt:       row.ArchivedAt,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	})
	return form, int(row.TotalCount)
}

func mapCompany(row sqlc.EngageCompanies) *domain.Company {
	company := &domain.Company{
		ID:          row.ID,
		TenantID:    row.TenantID,
		Name:        row.Name,
		Domain:      row.Domain,
		Website:     row.Website,
		Industry:    row.Industry,
		Health:      domain.CompanyHealth(row.Health),
		Phone:       row.Phone,
		Description: row.Description,
		OwnerUserID: pgToUUID(row.OwnerUserID),
		Tags:        row.Tags,
		Status:      domain.RecordStatus(row.Status),
		ArchivedAt:  pgToTime(row.ArchivedAt),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
	if row.Size != nil {
		size := domain.CompanySize(*row.Size)
		company.Size = &size
	}
	_ = json.Unmarshal(row.Enrichment, &company.Enrichment)
	_ = json.Unmarshal(row.Metadata, &company.Metadata)
	return company
}

func mapCompanyListRow(row sqlc.ListCompaniesRow) (*domain.Company, int) {
	company := mapCompany(sqlc.EngageCompanies{
		ID:          row.ID,
		TenantID:    row.TenantID,
		Name:        row.Name,
		Domain:      row.Domain,
		Website:     row.Website,
		Industry:    row.Industry,
		Size:        row.Size,
		Health:      row.Health,
		Phone:       row.Phone,
		Description: row.Description,
		OwnerUserID: row.OwnerUserID,
		Enrichment:  row.Enrichment,
		Tags:        row.Tags,
		Metadata:    row.Metadata,
		Status:      row.Status,
		ArchivedAt:  row.ArchivedAt,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	})
	return company, int(row.TotalCount)
}

func mapContact(row sqlc.EngageContacts) *domain.Contact {
	contact := &domain.Contact{
		ID:              row.ID,
		TenantID:        row.TenantID,
		CompanyID:       pgToUUID(row.CompanyID),
		FirstName:       row.FirstName,
		LastName:        row.LastName,
		DisplayName:     row.DisplayName,
		Email:           row.Email,
		Phone:           row.Phone,
		Title:           row.Title,
		LifecycleStage:  domain.LifecycleStage(row.LifecycleStage),
		Source:          row.Source,
		OwnerUserID:     pgToUUID(row.OwnerUserID),
		Language:        row.Language,
		Timezone:        row.Timezone,
		Tags:            row.Tags,
		LastContactedAt: pgToTime(row.LastContactedAt),
		LastRepliedAt:   pgToTime(row.LastRepliedAt),
		Status:          domain.RecordStatus(row.Status),
		ArchivedAt:      pgToTime(row.ArchivedAt),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
	_ = json.Unmarshal(row.CustomFields, &contact.CustomFields)
	return contact
}

func mapContactListRow(row sqlc.ListContactsRow) (*domain.Contact, int) {
	contact := mapContact(sqlc.EngageContacts{
		ID:              row.ID,
		TenantID:        row.TenantID,
		CompanyID:       row.CompanyID,
		FirstName:       row.FirstName,
		LastName:        row.LastName,
		DisplayName:     row.DisplayName,
		Email:           row.Email,
		Phone:           row.Phone,
		Title:           row.Title,
		LifecycleStage:  row.LifecycleStage,
		Source:          row.Source,
		OwnerUserID:     row.OwnerUserID,
		Language:        row.Language,
		Timezone:        row.Timezone,
		Tags:            row.Tags,
		CustomFields:    row.CustomFields,
		LastContactedAt: row.LastContactedAt,
		LastRepliedAt:   row.LastRepliedAt,
		Status:          row.Status,
		ArchivedAt:      row.ArchivedAt,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	})
	return contact, int(row.TotalCount)
}

func mapTask(row sqlc.EngageTasks) *domain.Task {
	task := &domain.Task{
		ID:               row.ID,
		TenantID:         row.TenantID,
		Title:            row.Title,
		Description:      row.Description,
		Type:             domain.TaskType(row.TaskType),
		Priority:         domain.TaskPriority(row.Priority),
		Status:           domain.TaskStatus(row.Status),
		AssignedToUserID: pgToUUID(row.AssignedToUserID),
		CreatedByUserID:  pgToUUID(row.CreatedByUserID),
		CompanyID:        pgToUUID(row.CompanyID),
		ContactID:        pgToUUID(row.ContactID),
		DealID:           pgToUUID(row.DealID),
		ParentTaskID:     pgToUUID(row.ParentTaskID),
		DueAt:            pgToTime(row.DueAt),
		ReminderAt:       pgToTime(row.ReminderAt),
		CompletedAt:      pgToTime(row.CompletedAt),
		OutcomeNotes:     row.OutcomeNotes,
		Source:           domain.TaskSource(row.Source),
		ArchivedAt:       pgToTime(row.ArchivedAt),
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
	_ = json.Unmarshal(row.AiContext, &task.AIContext)
	_ = json.Unmarshal(row.Metadata, &task.Metadata)
	return task
}

func mapTaskListRow(row sqlc.ListTasksRow) (*domain.Task, int) {
	task := mapTask(sqlc.EngageTasks{
		ID:               row.ID,
		TenantID:         row.TenantID,
		Title:            row.Title,
		Description:      row.Description,
		TaskType:         row.TaskType,
		Priority:         row.Priority,
		Status:           row.Status,
		AssignedToUserID: row.AssignedToUserID,
		CreatedByUserID:  row.CreatedByUserID,
		CompanyID:        row.CompanyID,
		ContactID:        row.ContactID,
		DealID:           row.DealID,
		ParentTaskID:     row.ParentTaskID,
		DueAt:            row.DueAt,
		ReminderAt:       row.ReminderAt,
		CompletedAt:      row.CompletedAt,
		OutcomeNotes:     row.OutcomeNotes,
		Source:           row.Source,
		AiContext:        row.AiContext,
		Metadata:         row.Metadata,
		ArchivedAt:       row.ArchivedAt,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	})
	return task, int(row.TotalCount)
}

func mapInboxThread(row sqlc.EngageInboxThreads) *domain.InboxThread {
	thread := &domain.InboxThread{
		ID:                     row.ID,
		TenantID:               row.TenantID,
		Channel:                domain.InboxChannel(row.Channel),
		ExternalConversationID: row.ExternalConversationID,
		ContactID:              pgToUUID(row.ContactID),
		CompanyID:              pgToUUID(row.CompanyID),
		DealID:                 pgToUUID(row.DealID),
		Subject:                row.Subject,
		ParticipantName:        row.ParticipantName,
		ParticipantAddress:     row.ParticipantAddress,
		Status:                 domain.InboxThreadStatus(row.Status),
		Priority:               domain.TaskPriority(row.Priority),
		AssignedToUserID:       pgToUUID(row.AssignedToUserID),
		LastMessagePreview:     row.LastMessagePreview,
		LastMessageAt:          pgToTime(row.LastMessageAt),
		UnreadCount:            int(row.UnreadCount),
		ArchivedAt:             pgToTime(row.ArchivedAt),
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
	}
	_ = json.Unmarshal(row.Metadata, &thread.Metadata)
	return thread
}

func mapInboxThreadListRow(row sqlc.ListInboxThreadsRow) (*domain.InboxThread, int) {
	thread := mapInboxThread(sqlc.EngageInboxThreads{
		ID:                     row.ID,
		TenantID:               row.TenantID,
		Channel:                row.Channel,
		ExternalConversationID: row.ExternalConversationID,
		ContactID:              row.ContactID,
		CompanyID:              row.CompanyID,
		DealID:                 row.DealID,
		Subject:                row.Subject,
		ParticipantName:        row.ParticipantName,
		ParticipantAddress:     row.ParticipantAddress,
		Status:                 row.Status,
		Priority:               row.Priority,
		AssignedToUserID:       row.AssignedToUserID,
		LastMessagePreview:     row.LastMessagePreview,
		LastMessageAt:          row.LastMessageAt,
		UnreadCount:            row.UnreadCount,
		Metadata:               row.Metadata,
		ArchivedAt:             row.ArchivedAt,
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
	})
	return thread, int(row.TotalCount)
}

func mapInboxMessage(row sqlc.EngageInboxMessages) *domain.InboxMessage {
	message := &domain.InboxMessage{
		ID:                row.ID,
		TenantID:          row.TenantID,
		ThreadID:          row.ThreadID,
		ExternalMessageID: row.ExternalMessageID,
		Direction:         domain.InboxDirection(row.Direction),
		Channel:           domain.InboxChannel(row.Channel),
		Sender:            row.Sender,
		Recipient:         row.Recipient,
		MessageType:       row.MessageType,
		TextBody:          row.TextBody,
		MediaURL:          row.MediaUrl,
		Provider:          row.Provider,
		ProviderStatus:    row.ProviderStatus,
		OccurredAt:        row.OccurredAt,
		CreatedAt:         row.CreatedAt,
	}
	_ = json.Unmarshal(row.Metadata, &message.Metadata)
	return message
}

func mapInboxMessageListRow(row sqlc.ListInboxMessagesRow) (*domain.InboxMessage, int) {
	message := mapInboxMessage(sqlc.EngageInboxMessages{
		ID:                row.ID,
		TenantID:          row.TenantID,
		ThreadID:          row.ThreadID,
		ExternalMessageID: row.ExternalMessageID,
		Direction:         row.Direction,
		Channel:           row.Channel,
		Sender:            row.Sender,
		Recipient:         row.Recipient,
		MessageType:       row.MessageType,
		TextBody:          row.TextBody,
		MediaUrl:          row.MediaUrl,
		Provider:          row.Provider,
		ProviderStatus:    row.ProviderStatus,
		OccurredAt:        row.OccurredAt,
		Metadata:          row.Metadata,
		CreatedAt:         row.CreatedAt,
	})
	return message, int(row.TotalCount)
}

func mapPipeline(row sqlc.EngagePipelines) *domain.Pipeline {
	return &domain.Pipeline{
		ID:          row.ID,
		TenantID:    row.TenantID,
		Name:        row.Name,
		Description: row.Description,
		IsDefault:   row.IsDefault,
		Status:      domain.RecordStatus(row.Status),
		ArchivedAt:  pgToTime(row.ArchivedAt),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func mapPipelineStage(row sqlc.EngagePipelineStages) *domain.PipelineStage {
	return &domain.PipelineStage{
		ID:            row.ID,
		TenantID:      row.TenantID,
		PipelineID:    row.PipelineID,
		Name:          row.Name,
		Order:         int(row.StageOrder),
		Probability:   int(row.Probability),
		Color:         row.Color,
		ExpectedDays:  int(row.ExpectedDays),
		Type:          domain.StageType(row.StageType),
		AutomationIDs: row.AutomationIds,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
}

type sqlcDealRow struct {
	ID                uuid.UUID
	TenantID          uuid.UUID
	CompanyID         pgtype.UUID
	PrimaryContactID  pgtype.UUID
	PipelineID        uuid.UUID
	StageID           uuid.UUID
	OwnerUserID       pgtype.UUID
	Name              string
	Description       *string
	Value             float64
	Currency          string
	Status            string
	Probability       *int32
	ExpectedCloseDate pgtype.Date
	ActualCloseDate   pgtype.Date
	LossReason        *string
	Source            string
	Tags              []string
	CustomFields      json.RawMessage
	LastActivityAt    pgtype.Timestamptz
	ArchivedAt        pgtype.Timestamptz
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func mapDealRow(row sqlcDealRow) *domain.Deal {
	deal := &domain.Deal{
		ID:                row.ID,
		TenantID:          row.TenantID,
		CompanyID:         pgToUUID(row.CompanyID),
		PrimaryContactID:  pgToUUID(row.PrimaryContactID),
		PipelineID:        row.PipelineID,
		StageID:           row.StageID,
		OwnerUserID:       pgToUUID(row.OwnerUserID),
		Name:              row.Name,
		Description:       row.Description,
		Value:             row.Value,
		Currency:          row.Currency,
		Status:            domain.DealStatus(row.Status),
		Probability:       int32ToIntPtr(row.Probability),
		ExpectedCloseDate: pgDateToTime(row.ExpectedCloseDate),
		ActualCloseDate:   pgDateToTime(row.ActualCloseDate),
		LossReason:        row.LossReason,
		Source:            row.Source,
		Tags:              row.Tags,
		LastActivityAt:    pgToTime(row.LastActivityAt),
		ArchivedAt:        pgToTime(row.ArchivedAt),
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
	_ = json.Unmarshal(row.CustomFields, &deal.CustomFields)
	return deal
}

func mapCreateDealRow(row sqlc.CreateDealRow) *domain.Deal {
	return mapDealRow(sqlcDealRow{
		ID: row.ID, TenantID: row.TenantID, CompanyID: row.CompanyID, PrimaryContactID: row.PrimaryContactID,
		PipelineID: row.PipelineID, StageID: row.StageID, OwnerUserID: row.OwnerUserID, Name: row.Name,
		Description: row.Description, Value: row.Value, Currency: row.Currency, Status: row.Status,
		Probability: row.Probability, ExpectedCloseDate: row.ExpectedCloseDate, ActualCloseDate: row.ActualCloseDate,
		LossReason: row.LossReason, Source: row.Source, Tags: row.Tags, CustomFields: row.CustomFields,
		LastActivityAt: row.LastActivityAt, ArchivedAt: row.ArchivedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
}

func mapGetDealRow(row sqlc.GetDealRow) *domain.Deal {
	return mapDealRow(sqlcDealRow{
		ID: row.ID, TenantID: row.TenantID, CompanyID: row.CompanyID, PrimaryContactID: row.PrimaryContactID,
		PipelineID: row.PipelineID, StageID: row.StageID, OwnerUserID: row.OwnerUserID, Name: row.Name,
		Description: row.Description, Value: row.Value, Currency: row.Currency, Status: row.Status,
		Probability: row.Probability, ExpectedCloseDate: row.ExpectedCloseDate, ActualCloseDate: row.ActualCloseDate,
		LossReason: row.LossReason, Source: row.Source, Tags: row.Tags, CustomFields: row.CustomFields,
		LastActivityAt: row.LastActivityAt, ArchivedAt: row.ArchivedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
}

func mapUpdateDealRow(row sqlc.UpdateDealRow) *domain.Deal {
	return mapDealRow(sqlcDealRow{
		ID: row.ID, TenantID: row.TenantID, CompanyID: row.CompanyID, PrimaryContactID: row.PrimaryContactID,
		PipelineID: row.PipelineID, StageID: row.StageID, OwnerUserID: row.OwnerUserID, Name: row.Name,
		Description: row.Description, Value: row.Value, Currency: row.Currency, Status: row.Status,
		Probability: row.Probability, ExpectedCloseDate: row.ExpectedCloseDate, ActualCloseDate: row.ActualCloseDate,
		LossReason: row.LossReason, Source: row.Source, Tags: row.Tags, CustomFields: row.CustomFields,
		LastActivityAt: row.LastActivityAt, ArchivedAt: row.ArchivedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
}

func mapUpdateDealStageRow(row sqlc.UpdateDealStageRow) *domain.Deal {
	return mapDealRow(sqlcDealRow{
		ID: row.ID, TenantID: row.TenantID, CompanyID: row.CompanyID, PrimaryContactID: row.PrimaryContactID,
		PipelineID: row.PipelineID, StageID: row.StageID, OwnerUserID: row.OwnerUserID, Name: row.Name,
		Description: row.Description, Value: row.Value, Currency: row.Currency, Status: row.Status,
		Probability: row.Probability, ExpectedCloseDate: row.ExpectedCloseDate, ActualCloseDate: row.ActualCloseDate,
		LossReason: row.LossReason, Source: row.Source, Tags: row.Tags, CustomFields: row.CustomFields,
		LastActivityAt: row.LastActivityAt, ArchivedAt: row.ArchivedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
}

func mapListDealsRow(row sqlc.ListDealsRow) (*domain.Deal, int) {
	deal := mapDealRow(sqlcDealRow{
		ID: row.ID, TenantID: row.TenantID, CompanyID: row.CompanyID, PrimaryContactID: row.PrimaryContactID,
		PipelineID: row.PipelineID, StageID: row.StageID, OwnerUserID: row.OwnerUserID, Name: row.Name,
		Description: row.Description, Value: row.Value, Currency: row.Currency, Status: row.Status,
		Probability: row.Probability, ExpectedCloseDate: row.ExpectedCloseDate, ActualCloseDate: row.ActualCloseDate,
		LossReason: row.LossReason, Source: row.Source, Tags: row.Tags, CustomFields: row.CustomFields,
		LastActivityAt: row.LastActivityAt, ArchivedAt: row.ArchivedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
	return deal, int(row.TotalCount)
}

func mapDealStageHistory(row sqlc.EngageDealStageHistory) *domain.DealStageHistory {
	return &domain.DealStageHistory{
		ID:              row.ID,
		TenantID:        row.TenantID,
		DealID:          row.DealID,
		FromStageID:     pgToUUID(row.FromStageID),
		ToStageID:       row.ToStageID,
		ChangedByUserID: pgToUUID(row.ChangedByUserID),
		Reason:          row.Reason,
		CreatedAt:       row.CreatedAt,
	}
}

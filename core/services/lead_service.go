package services

import (
	"context"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

type LeadService struct {
	leads     ports.LeadRepository
	events    ports.AutomationEventRepository
	tasks     ports.TaskRepository
	companies ports.CompanyService
	contacts  ports.ContactService
	deals     ports.DealService
	guard     ports.PublicLeadAbuseGuard
	captcha   ports.PublicLeadCaptchaVerifier
}

func NewLeadService(leads ports.LeadRepository, events ports.AutomationEventRepository, companies ports.CompanyService, contacts ports.ContactService, deals ports.DealService) *LeadService {
	return NewLeadServiceWithAutomation(leads, events, nil, companies, contacts, deals, nil)
}

func NewLeadServiceWithAbuseGuard(leads ports.LeadRepository, events ports.AutomationEventRepository, companies ports.CompanyService, contacts ports.ContactService, deals ports.DealService, guard ports.PublicLeadAbuseGuard) *LeadService {
	return NewLeadServiceWithAutomation(leads, events, nil, companies, contacts, deals, guard)
}

func NewLeadServiceWithAutomation(leads ports.LeadRepository, events ports.AutomationEventRepository, tasks ports.TaskRepository, companies ports.CompanyService, contacts ports.ContactService, deals ports.DealService, guard ports.PublicLeadAbuseGuard) *LeadService {
	return NewLeadServiceWithAutomationAndCaptcha(leads, events, tasks, companies, contacts, deals, guard, nil)
}

func NewLeadServiceWithAutomationAndCaptcha(leads ports.LeadRepository, events ports.AutomationEventRepository, tasks ports.TaskRepository, companies ports.CompanyService, contacts ports.ContactService, deals ports.DealService, guard ports.PublicLeadAbuseGuard, captcha ports.PublicLeadCaptchaVerifier) *LeadService {
	if guard == nil {
		guard = NewMemoryPublicLeadAbuseGuard()
	}
	return &LeadService{leads: leads, events: events, tasks: tasks, companies: companies, contacts: contacts, deals: deals, guard: guard, captcha: captcha}
}

func (s *LeadService) CreateLead(ctx context.Context, tenantID uuid.UUID, input ports.LeadCreateInput) (*domain.Lead, error) {
	name := strings.TrimSpace(input.Name)
	if tenantID == uuid.Nil || name == "" {
		return nil, ErrInvalidInput
	}
	source := input.Source
	if source == "" {
		source = domain.LeadSourceManual
	}
	channel := input.Channel
	if channel == "" {
		channel = domain.InboxChannelOther
	}
	status := input.Status
	if status == "" {
		status = domain.LeadStatusNew
	}
	stage := strings.TrimSpace(input.Stage)
	if stage == "" {
		stage = string(status)
	}
	interestArea := input.InterestArea
	if interestArea == "" {
		interestArea = domain.LeadInterestUnknown
	}
	priority := input.Priority
	consentStatus := strings.TrimSpace(input.ConsentStatus)
	if consentStatus == "" {
		consentStatus = "unknown"
	}
	score := 0
	if input.Score != nil {
		score = clampScore(*input.Score)
	}
	email, err := normalizeLeadEmail(input.Email)
	if err != nil {
		return nil, err
	}
	phone, err := normalizeLeadPhone(input.Phone, input.Country)
	if err != nil {
		return nil, err
	}
	qualityScore, qualitySignals := scoreLeadInput(input, email, phone, consentStatus, interestArea, source)
	if input.Score == nil {
		score = qualityScore
	}
	if priority == "" {
		priority = priorityForLeadScore(score)
	}
	aiInsights := mapOrEmpty(input.AIInsights)
	if _, exists := aiInsights["lead_quality"]; !exists {
		aiInsights["lead_quality"] = qualitySignals
	}
	now := time.Now().UTC()
	lead := &domain.Lead{
		ID:               uuid.New(),
		TenantID:         tenantID,
		Source:           source,
		SourceDetail:     trimPtr(input.SourceDetail),
		Channel:          channel,
		Status:           status,
		Stage:            stage,
		Name:             name,
		Email:            email,
		Phone:            phone,
		CompanyName:      trimPtr(input.CompanyName),
		Website:          trimPtr(input.Website),
		Country:          trimPtr(input.Country),
		City:             trimPtr(input.City),
		InterestArea:     interestArea,
		Message:          trimPtr(input.Message),
		BudgetRange:      trimPtr(input.BudgetRange),
		Timeline:         trimPtr(input.Timeline),
		UTMSource:        trimPtr(input.UTMSource),
		UTMMedium:        trimPtr(input.UTMMedium),
		UTMCampaign:      trimPtr(input.UTMCampaign),
		UTMTerm:          trimPtr(input.UTMTerm),
		UTMContent:       trimPtr(input.UTMContent),
		ReferrerURL:      trimPtr(input.ReferrerURL),
		LandingPageURL:   trimPtr(input.LandingPageURL),
		IPAddress:        trimPtr(input.IPAddress),
		UserAgent:        trimPtr(input.UserAgent),
		ConsentStatus:    consentStatus,
		Score:            score,
		Priority:         priority,
		AssignedToUserID: input.AssignedToUserID,
		ExternalID:       trimPtr(input.ExternalID),
		Evidence:         mapOrEmpty(input.Evidence),
		AIInsights:       aiInsights,
		Metadata:         mapOrEmpty(input.Metadata),
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	created, err := s.leads.CreateLead(ctx, lead)
	if err != nil {
		return nil, err
	}
	if err := s.emitLeadCaptured(ctx, created); err != nil {
		return nil, err
	}
	if err := s.createLeadFollowUpTask(ctx, created); err != nil {
		return nil, err
	}
	return created, nil
}

func (s *LeadService) CreateLeadCaptureForm(ctx context.Context, tenantID uuid.UUID, input ports.LeadCaptureFormCreateInput) (*domain.LeadCaptureForm, error) {
	name := strings.TrimSpace(input.Name)
	if tenantID == uuid.Nil || name == "" {
		return nil, ErrInvalidInput
	}
	source := input.DefaultSource
	if source == "" {
		source = domain.LeadSourceWebsite
	}
	channel := input.DefaultChannel
	if channel == "" {
		channel = domain.InboxChannelWeb
	}
	requireConsent := true
	if input.RequireConsent != nil {
		requireConsent = *input.RequireConsent
	}
	dailyLimit := input.DailyLimit
	if dailyLimit <= 0 {
		dailyLimit = 100
	}
	allowedOrigins := input.AllowedOrigins
	if allowedOrigins == nil {
		allowedOrigins = []string{}
	}
	now := time.Now().UTC()
	form := &domain.LeadCaptureForm{
		ID:               uuid.New(),
		TenantID:         tenantID,
		Name:             name,
		FormKey:          "lcf_" + uuid.NewString(),
		DefaultSource:    source,
		DefaultChannel:   channel,
		AllowedOrigins:   allowedOrigins,
		RequireConsent:   requireConsent,
		CaptchaEnabled:   input.CaptchaEnabled,
		DailyLimit:       dailyLimit,
		NotifyUserID:     input.NotifyUserID,
		AutoAssignUserID: input.AutoAssignUserID,
		Metadata:         mapOrEmpty(input.Metadata),
		Status:           domain.RecordStatusActive,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	return s.leads.CreateLeadCaptureForm(ctx, form)
}

func (s *LeadService) GetLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID) (*domain.LeadCaptureForm, error) {
	return s.leads.GetLeadCaptureForm(ctx, tenantID, formID)
}

func (s *LeadService) ListLeadCaptureForms(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.LeadCaptureForm], error) {
	normalizeListOptions(&opt)
	return s.leads.ListLeadCaptureForms(ctx, tenantID, opt)
}

func (s *LeadService) UpdateLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID, input ports.LeadCaptureFormUpdateInput) (*domain.LeadCaptureForm, error) {
	if tenantID == uuid.Nil || formID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	form, err := s.leads.GetLeadCaptureForm(ctx, tenantID, formID)
	if err != nil {
		return nil, err
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrInvalidInput
		}
		form.Name = name
	}
	if input.DefaultSource != nil && *input.DefaultSource != "" {
		form.DefaultSource = *input.DefaultSource
	}
	if input.DefaultChannel != nil && *input.DefaultChannel != "" {
		form.DefaultChannel = *input.DefaultChannel
	}
	if input.AllowedOrigins != nil {
		form.AllowedOrigins = normalizeAllowedOrigins(*input.AllowedOrigins)
	}
	if input.RequireConsent != nil {
		form.RequireConsent = *input.RequireConsent
	}
	if input.CaptchaEnabled != nil {
		form.CaptchaEnabled = *input.CaptchaEnabled
	}
	if input.DailyLimit != nil {
		if *input.DailyLimit <= 0 || *input.DailyLimit > 100000 {
			return nil, ErrInvalidInput
		}
		form.DailyLimit = *input.DailyLimit
	}
	if input.ClearNotifyUserID {
		form.NotifyUserID = nil
	} else if input.NotifyUserID != nil {
		form.NotifyUserID = input.NotifyUserID
	}
	if input.ClearAutoAssignUserID {
		form.AutoAssignUserID = nil
	} else if input.AutoAssignUserID != nil {
		form.AutoAssignUserID = input.AutoAssignUserID
	}
	if input.Metadata != nil {
		form.Metadata = mapOrEmpty(input.Metadata)
	}
	form.UpdatedAt = time.Now().UTC()
	return s.leads.UpdateLeadCaptureForm(ctx, form)
}

func (s *LeadService) ArchiveLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID) error {
	return s.leads.ArchiveLeadCaptureForm(ctx, tenantID, formID)
}

func (s *LeadService) CapturePublicLead(ctx context.Context, formKey string, input ports.PublicLeadCaptureInput, ipAddress, userAgent, origin string) (*domain.Lead, error) {
	form, err := s.leads.GetLeadCaptureFormByKey(ctx, strings.TrimSpace(formKey))
	if err != nil {
		return nil, err
	}
	if !originAllowed(form.AllowedOrigins, origin) {
		return nil, ErrInvalidInput
	}
	if err := s.checkPublicLeadAbuse(ctx, form, input, ipAddress, userAgent); err != nil {
		return nil, err
	}
	if err := s.verifyPublicLeadCaptcha(ctx, form, input, ipAddress); err != nil {
		return nil, err
	}
	if form.DailyLimit > 0 {
		count, err := s.leads.CountLeadsByCaptureFormSince(ctx, form.TenantID, form.FormKey, time.Now().UTC().Add(-24*time.Hour))
		if err != nil {
			return nil, err
		}
		if count >= form.DailyLimit {
			return nil, ErrInvalidInput
		}
	}
	if form.RequireConsent && !input.ConsentGranted {
		return nil, ErrInvalidInput
	}
	if trimStringPtr(input.Email) == "" && trimStringPtr(input.Phone) == "" {
		return nil, ErrInvalidInput
	}
	consent := "denied"
	if input.ConsentGranted {
		consent = "granted"
	}
	status := domain.LeadStatusCaptured
	priority := domain.LeadPriorityMedium
	interestArea := input.InterestArea
	if interestArea == "" || interestArea == domain.LeadInterestUnknown {
		interestArea = classifyLeadInterest(input.Message)
	}
	return s.CreateLead(ctx, form.TenantID, ports.LeadCreateInput{
		Source:           form.DefaultSource,
		SourceDetail:     &form.Name,
		Channel:          form.DefaultChannel,
		Status:           status,
		Stage:            "captured",
		Name:             input.Name,
		Email:            input.Email,
		Phone:            input.Phone,
		CompanyName:      input.CompanyName,
		Website:          input.Website,
		Country:          input.Country,
		City:             input.City,
		InterestArea:     interestArea,
		Message:          input.Message,
		BudgetRange:      input.BudgetRange,
		Timeline:         input.Timeline,
		UTMSource:        input.UTMSource,
		UTMMedium:        input.UTMMedium,
		UTMCampaign:      input.UTMCampaign,
		UTMTerm:          input.UTMTerm,
		UTMContent:       input.UTMContent,
		ReferrerURL:      input.ReferrerURL,
		LandingPageURL:   input.LandingPageURL,
		IPAddress:        stringPtr(ipAddress),
		UserAgent:        stringPtr(userAgent),
		ConsentStatus:    consent,
		Priority:         priority,
		AssignedToUserID: form.AutoAssignUserID,
		Metadata: map[string]any{
			"capture_form_id":  form.ID.String(),
			"capture_form_key": form.FormKey,
			"public_capture":   true,
		},
	})
}

func (s *LeadService) verifyPublicLeadCaptcha(ctx context.Context, form *domain.LeadCaptureForm, input ports.PublicLeadCaptureInput, ipAddress string) error {
	if form == nil || !form.CaptchaEnabled {
		return nil
	}
	token := trimStringPtr(input.CaptchaToken)
	if token == "" || s.captcha == nil {
		_ = s.guard.RegisterBadPublicLeadCapture(ctx, form.FormKey, ipAddress)
		return ErrPublicLeadAbuse
	}
	ok, err := s.captcha.VerifyPublicLeadCaptcha(ctx, token, ipAddress)
	if err != nil || !ok {
		_ = s.guard.RegisterBadPublicLeadCapture(ctx, form.FormKey, ipAddress)
		return ErrPublicLeadAbuse
	}
	return nil
}

func (s *LeadService) checkPublicLeadAbuse(ctx context.Context, form *domain.LeadCaptureForm, input ports.PublicLeadCaptureInput, ipAddress, userAgent string) error {
	if form == nil {
		return ErrInvalidInput
	}
	if trimStringPtr(input.Honeypot) != "" {
		_ = s.guard.RegisterBadPublicLeadCapture(ctx, form.FormKey, ipAddress)
		return ErrPublicLeadDrop
	}
	if input.StartedAtMS > 0 {
		started := time.UnixMilli(input.StartedAtMS)
		if time.Since(started) < 2*time.Second {
			_ = s.guard.RegisterBadPublicLeadCapture(ctx, form.FormKey, ipAddress)
			return ErrPublicLeadAbuse
		}
		if time.Since(started) > 24*time.Hour {
			return ErrInvalidInput
		}
	}
	if userAgent == "" || len(userAgent) > 512 {
		_ = s.guard.RegisterBadPublicLeadCapture(ctx, form.FormKey, ipAddress)
		return ErrPublicLeadAbuse
	}
	if exceedsPublicLeadSize(input) {
		_ = s.guard.RegisterBadPublicLeadCapture(ctx, form.FormKey, ipAddress)
		return ErrPublicLeadAbuse
	}
	if containsMaliciousPublicLeadContent(input) {
		_ = s.guard.RegisterBadPublicLeadCapture(ctx, form.FormKey, ipAddress)
		return ErrPublicLeadDrop
	}
	allowed, err := s.guard.AllowPublicLeadCapture(ctx, form.FormKey, ipAddress, trimStringPtr(input.Fingerprint))
	if err != nil {
		return ErrPublicLeadAbuse
	}
	if !allowed {
		return ErrPublicLeadAbuse
	}
	return nil
}

func exceedsPublicLeadSize(input ports.PublicLeadCaptureInput) bool {
	if len(strings.TrimSpace(input.Name)) > 160 {
		return true
	}
	limits := map[*string]int{
		input.Email:          254,
		input.Phone:          40,
		input.CompanyName:    180,
		input.Website:        300,
		input.Country:        80,
		input.City:           80,
		input.Message:        4000,
		input.BudgetRange:    80,
		input.Timeline:       80,
		input.UTMSource:      160,
		input.UTMMedium:      160,
		input.UTMCampaign:    180,
		input.UTMTerm:        180,
		input.UTMContent:     180,
		input.ReferrerURL:    800,
		input.LandingPageURL: 800,
	}
	for value, limit := range limits {
		if value != nil && len(*value) > limit {
			return true
		}
	}
	return false
}

func containsMaliciousPublicLeadContent(input ports.PublicLeadCaptureInput) bool {
	text := strings.ToLower(strings.Join([]string{
		input.Name,
		trimStringPtr(input.Email),
		trimStringPtr(input.Phone),
		trimStringPtr(input.CompanyName),
		trimStringPtr(input.Website),
		trimStringPtr(input.Message),
		trimStringPtr(input.ReferrerURL),
		trimStringPtr(input.LandingPageURL),
	}, " "))
	blocked := []string{
		"<script", "</script", "javascript:", "data:text/html", "vbscript:", "onerror=", "onload=",
		"document.cookie", "window.location", "eval(", "base64,", "union select", "drop table",
	}
	for _, marker := range blocked {
		if strings.Contains(text, marker) {
			return true
		}
	}
	if countURLs(text) > 3 {
		return true
	}
	return false
}

func countURLs(text string) int {
	count := strings.Count(text, "http://") + strings.Count(text, "https://")
	count += strings.Count(text, "www.")
	return count
}

func trimStringPtr(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

type MemoryPublicLeadAbuseGuard struct {
	mu       sync.Mutex
	attempts map[string]*publicLeadWindow
	blocked  map[string]time.Time
}

type publicLeadWindow struct {
	minuteStart time.Time
	minuteCount int
	hourStart   time.Time
	hourCount   int
	badCount    int
}

func NewMemoryPublicLeadAbuseGuard() *MemoryPublicLeadAbuseGuard {
	return &MemoryPublicLeadAbuseGuard{
		attempts: make(map[string]*publicLeadWindow),
		blocked:  make(map[string]time.Time),
	}
}

func (g *MemoryPublicLeadAbuseGuard) AllowPublicLeadCapture(ctx context.Context, formKey, ipAddress, fingerprint string) (bool, error) {
	now := time.Now().UTC()
	key := publicLeadGuardKey(formKey, ipAddress, fingerprint)
	g.mu.Lock()
	defer g.mu.Unlock()
	if until, ok := g.blocked[key]; ok {
		if now.Before(until) {
			return false, nil
		}
		delete(g.blocked, key)
	}
	window := g.window(key, now)
	window.minuteCount++
	window.hourCount++
	if window.minuteCount > 5 || window.hourCount > 30 {
		window.badCount++
		if window.badCount >= 3 {
			g.blocked[key] = now.Add(30 * time.Minute)
		}
		return false, nil
	}
	return true, nil
}

func (g *MemoryPublicLeadAbuseGuard) RegisterBadPublicLeadCapture(ctx context.Context, formKey, ipAddress string) error {
	now := time.Now().UTC()
	key := publicLeadGuardKey(formKey, ipAddress, "")
	g.mu.Lock()
	defer g.mu.Unlock()
	window := g.window(key, now)
	window.badCount++
	if window.badCount >= 2 {
		g.blocked[key] = now.Add(30 * time.Minute)
	}
	return nil
}

func (g *MemoryPublicLeadAbuseGuard) window(key string, now time.Time) *publicLeadWindow {
	window := g.attempts[key]
	if window == nil {
		window = &publicLeadWindow{minuteStart: now, hourStart: now}
		g.attempts[key] = window
	}
	if now.Sub(window.minuteStart) >= time.Minute {
		window.minuteStart = now
		window.minuteCount = 0
	}
	if now.Sub(window.hourStart) >= time.Hour {
		window.hourStart = now
		window.hourCount = 0
		window.badCount = 0
	}
	return window
}

func publicLeadGuardKey(formKey, ipAddress, fingerprint string) string {
	ipAddress = strings.TrimSpace(ipAddress)
	if comma := strings.Index(ipAddress, ","); comma >= 0 {
		ipAddress = strings.TrimSpace(ipAddress[:comma])
	}
	key := formKey + "|ip:" + ipAddress
	if fingerprint != "" {
		key += "|fp:" + fingerprint
	}
	return key
}

func classifyLeadInterest(message *string) domain.LeadInterestArea {
	if message == nil {
		return domain.LeadInterestUnknown
	}
	text := strings.ToLower(*message)
	securitySignals := countKeywordMatches(text, []string{
		"security", "secure", "vapt", "pentest", "penetration", "vulnerability", "risk", "compliance",
		"audit", "iam", "access", "cloud", "incident", "phishing", "breach", "soc", "iso", "gdpr",
	})
	automationSignals := countKeywordMatches(text, []string{
		"automation", "automate", "workflow", "manual", "bot", "agent", "ai", "approval", "process",
		"repetitive", "integration", "crm", "pipeline", "operation", "task",
	})
	marketingSignals := countKeywordMatches(text, []string{
		"marketing", "lead", "leads", "seo", "aeo", "geo", "campaign", "ads", "linkedin", "meta",
		"conversion", "traffic", "growth", "landing", "content", "brand", "sales",
	})

	matches := 0
	var selected domain.LeadInterestArea
	if securitySignals > 0 {
		matches++
		selected = domain.LeadInterestSecurity
	}
	if automationSignals > 0 {
		matches++
		if automationSignals > securitySignals {
			selected = domain.LeadInterestAutomation
		}
	}
	if marketingSignals > 0 {
		matches++
		if marketingSignals > securitySignals && marketingSignals > automationSignals {
			selected = domain.LeadInterestMarketing
		}
	}
	if matches == 0 {
		return domain.LeadInterestUnknown
	}
	if matches > 1 {
		return domain.LeadInterestMixed
	}
	return selected
}

func countKeywordMatches(text string, keywords []string) int {
	count := 0
	for _, keyword := range keywords {
		if strings.Contains(text, keyword) {
			count++
		}
	}
	return count
}

func originAllowed(allowedOrigins []string, incoming string) bool {
	if len(allowedOrigins) == 0 {
		return true
	}
	origin := normalizeOrigin(incoming)
	if origin == "" {
		return false
	}
	for _, allowed := range allowedOrigins {
		if normalizeOrigin(allowed) == origin {
			return true
		}
	}
	return false
}

func normalizeAllowedOrigins(values []string) []string {
	if len(values) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		origin := normalizeOrigin(value)
		if origin == "" {
			continue
		}
		if _, ok := seen[origin]; ok {
			continue
		}
		seen[origin] = struct{}{}
		result = append(result, origin)
	}
	return result
}

func normalizeOrigin(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return ""
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" {
		return strings.TrimRight(value, "/")
	}
	return parsed.Scheme + "://" + parsed.Host
}

func (s *LeadService) GetLead(ctx context.Context, tenantID, leadID uuid.UUID) (*domain.Lead, error) {
	return s.leads.GetLead(ctx, tenantID, leadID)
}

func (s *LeadService) ListLeads(ctx context.Context, tenantID uuid.UUID, opt ports.LeadListOptions) (*ports.ListResult[domain.Lead], error) {
	normalizeListOptions(&opt.ListOptions)
	opt.Status = strings.TrimSpace(opt.Status)
	opt.Source = strings.TrimSpace(opt.Source)
	return s.leads.ListLeads(ctx, tenantID, opt)
}

func (s *LeadService) UpdateLead(ctx context.Context, tenantID, leadID uuid.UUID, input ports.LeadUpdateInput) (*domain.Lead, error) {
	lead, err := s.leads.GetLead(ctx, tenantID, leadID)
	if err != nil {
		return nil, err
	}
	if input.SourceDetail != nil {
		lead.SourceDetail = trimPtr(input.SourceDetail)
	}
	if input.Channel != nil {
		lead.Channel = *input.Channel
	}
	if input.Status != nil {
		lead.Status = *input.Status
	}
	if input.Stage != nil {
		stage := strings.TrimSpace(*input.Stage)
		if stage != "" {
			lead.Stage = stage
		}
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrInvalidInput
		}
		lead.Name = name
	}
	if input.Email != nil {
		email, err := normalizeLeadEmail(input.Email)
		if err != nil {
			return nil, err
		}
		lead.Email = email
	}
	if input.Phone != nil {
		phone, err := normalizeLeadPhone(input.Phone, lead.Country)
		if err != nil {
			return nil, err
		}
		lead.Phone = phone
	}
	if input.CompanyName != nil {
		lead.CompanyName = trimPtr(input.CompanyName)
	}
	if input.Website != nil {
		lead.Website = trimPtr(input.Website)
	}
	if input.Country != nil {
		lead.Country = trimPtr(input.Country)
	}
	if input.City != nil {
		lead.City = trimPtr(input.City)
	}
	if input.InterestArea != nil {
		lead.InterestArea = *input.InterestArea
	}
	if input.Message != nil {
		lead.Message = trimPtr(input.Message)
	}
	if input.BudgetRange != nil {
		lead.BudgetRange = trimPtr(input.BudgetRange)
	}
	if input.Timeline != nil {
		lead.Timeline = trimPtr(input.Timeline)
	}
	if input.ConsentStatus != nil {
		lead.ConsentStatus = strings.TrimSpace(*input.ConsentStatus)
	}
	if input.Score != nil {
		lead.Score = clampScore(*input.Score)
	}
	if input.Priority != nil {
		lead.Priority = *input.Priority
	}
	if input.AssignedToUserID != nil {
		lead.AssignedToUserID = input.AssignedToUserID
	}
	if input.Evidence != nil {
		lead.Evidence = input.Evidence
	}
	if input.AIInsights != nil {
		lead.AIInsights = input.AIInsights
	}
	if input.Metadata != nil {
		lead.Metadata = input.Metadata
	}
	if input.RejectedReason != nil {
		lead.RejectedReason = trimPtr(input.RejectedReason)
	}
	if input.LostReason != nil {
		lead.LostReason = trimPtr(input.LostReason)
	}
	lead.UpdatedAt = time.Now().UTC()
	updated, err := s.leads.UpdateLead(ctx, lead)
	if err != nil {
		return nil, err
	}
	if input.AssignedToUserID != nil || input.Priority != nil {
		if err := s.syncOpenLeadFollowUpTask(ctx, updated); err != nil {
			return nil, err
		}
	}
	return updated, nil
}

func (s *LeadService) AssignLead(ctx context.Context, tenantID, leadID uuid.UUID, assignedToUserID *uuid.UUID) (*domain.Lead, error) {
	lead, err := s.leads.GetLead(ctx, tenantID, leadID)
	if err != nil {
		return nil, err
	}
	lead.AssignedToUserID = assignedToUserID
	lead.UpdatedAt = time.Now().UTC()
	updated, err := s.leads.UpdateLead(ctx, lead)
	if err != nil {
		return nil, err
	}
	if err := s.syncOpenLeadFollowUpTask(ctx, updated); err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *LeadService) ArchiveLead(ctx context.Context, tenantID, leadID uuid.UUID) error {
	lead, err := s.leads.GetLead(ctx, tenantID, leadID)
	if err != nil {
		return err
	}
	if err := s.closeOpenLeadFollowUpTask(ctx, lead, domain.TaskStatusCancelled, "Lead archived from review queue."); err != nil {
		return err
	}
	return s.leads.ArchiveLead(ctx, tenantID, leadID)
}

func (s *LeadService) QualifyLead(ctx context.Context, tenantID, leadID uuid.UUID) (*domain.Lead, error) {
	status := domain.LeadStatusQualified
	stage := "qualified"
	lead, err := s.UpdateLead(ctx, tenantID, leadID, ports.LeadUpdateInput{Status: &status, Stage: &stage})
	if err != nil {
		return nil, err
	}
	if err := s.createLeadStageTask(ctx, lead, leadStageTaskInput{
		AutomationStage: "qualified_discovery_call",
		Title:           "Schedule discovery call: " + lead.Name,
		Description:     "Lead is qualified. Schedule a discovery call and confirm business need, budget, timeline, and next decision maker.",
		Type:            domain.TaskTypeMeeting,
		Priority:        mapLeadPriorityToTaskPriority(lead.Priority),
		DueAfter:        24 * time.Hour,
	}); err != nil {
		return nil, err
	}
	return lead, nil
}

func (s *LeadService) RejectLead(ctx context.Context, tenantID, leadID uuid.UUID, reason string) (*domain.Lead, error) {
	status := domain.LeadStatusRejected
	stage := "rejected"
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "Rejected during lead review."
	}
	lead, err := s.UpdateLead(ctx, tenantID, leadID, ports.LeadUpdateInput{Status: &status, Stage: &stage, RejectedReason: &reason})
	if err != nil {
		return nil, err
	}
	if err := s.closeOpenLeadFollowUpTask(ctx, lead, domain.TaskStatusCancelled, "Lead rejected: "+reason); err != nil {
		return nil, err
	}
	return lead, nil
}

func (s *LeadService) MarkLeadSpam(ctx context.Context, tenantID, leadID uuid.UUID, reason string) (*domain.Lead, error) {
	status := domain.LeadStatusSpam
	stage := "spam"
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "Marked as spam from lead review."
	}
	lead, err := s.UpdateLead(ctx, tenantID, leadID, ports.LeadUpdateInput{Status: &status, Stage: &stage, RejectedReason: &reason})
	if err != nil {
		return nil, err
	}
	if err := s.closeOpenLeadFollowUpTask(ctx, lead, domain.TaskStatusCancelled, "Lead marked as spam: "+reason); err != nil {
		return nil, err
	}
	return lead, nil
}

func (s *LeadService) ConvertLead(ctx context.Context, tenantID, leadID uuid.UUID, input ports.LeadConvertInput) (*domain.Lead, error) {
	lead, err := s.leads.GetLead(ctx, tenantID, leadID)
	if err != nil {
		return nil, err
	}
	companyID := lead.ConvertedCompanyID
	if companyID == nil && lead.CompanyName != nil && s.companies != nil {
		company, err := s.companies.CreateCompany(ctx, tenantID, ports.CompanyCreateInput{
			Name:    *lead.CompanyName,
			Website: lead.Website,
		})
		if err == nil {
			companyID = &company.ID
		}
	}
	contactID := lead.ConvertedContactID
	if contactID == nil && s.contacts != nil {
		contact, err := s.contacts.CreateContact(ctx, tenantID, ports.ContactCreateInput{
			CompanyID:      companyID,
			DisplayName:    lead.Name,
			Email:          lead.Email,
			Phone:          lead.Phone,
			LifecycleStage: domain.LifecycleStageLead,
			Source:         string(lead.Source),
			CustomFields: map[string]any{
				"converted_from_lead_id": lead.ID.String(),
				"lead_interest_area":     lead.InterestArea,
			},
		})
		if err == nil {
			contactID = &contact.ID
		}
	}
	dealID := lead.ConvertedDealID
	if input.CreateDeal && dealID == nil && s.deals != nil {
		dealName := strings.TrimSpace(input.DealName)
		if dealName == "" {
			dealName = "New opportunity: " + lead.Name
		}
		currency := strings.TrimSpace(input.Currency)
		if currency == "" {
			currency = "INR"
		}
		deal, err := s.deals.CreateDeal(ctx, tenantID, ports.DealCreateInput{
			CompanyID:         companyID,
			PrimaryContactID:  contactID,
			Name:              dealName,
			Value:             input.DealValue,
			Currency:          currency,
			ExpectedCloseDate: input.ExpectedCloseDate,
			Source:            string(lead.Source),
			CustomFields:      map[string]any{"converted_from_lead_id": lead.ID.String()},
		})
		if err == nil {
			dealID = &deal.ID
		}
	}
	lead.ConvertedCompanyID = companyID
	lead.ConvertedContactID = contactID
	lead.ConvertedDealID = dealID
	lead.Status = domain.LeadStatusConverted
	lead.Stage = "converted"
	lead.UpdatedAt = time.Now().UTC()
	updated, err := s.leads.UpdateLead(ctx, lead)
	if err != nil {
		return nil, err
	}
	if err := s.closeOpenLeadFollowUpTask(ctx, updated, domain.TaskStatusCompleted, "Lead converted to CRM records."); err != nil {
		return nil, err
	}
	if updated.ConvertedDealID != nil {
		if err := s.createLeadStageTask(ctx, updated, leadStageTaskInput{
			AutomationStage: "converted_deal_follow_up",
			Title:           "Prepare next step for opportunity: " + updated.Name,
			Description:     "Lead was converted. Review the opportunity, confirm next action, and keep the deal moving.",
			Type:            domain.TaskTypeFollowUp,
			Priority:        mapLeadPriorityToTaskPriority(updated.Priority),
			DueAfter:        24 * time.Hour,
			DealID:          updated.ConvertedDealID,
			CompanyID:       updated.ConvertedCompanyID,
			ContactID:       updated.ConvertedContactID,
		}); err != nil {
			return nil, err
		}
	}
	return updated, nil
}

func clampScore(score int) int {
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}

func mapOrEmpty(value map[string]any) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	return value
}

func (s *LeadService) emitLeadCaptured(ctx context.Context, lead *domain.Lead) error {
	if s.events == nil || lead == nil || lead.ID == uuid.Nil {
		return nil
	}
	idempotencyKey := domain.AutomationEventLeadCaptured + ":" + lead.ID.String()
	_, err := s.events.CreateAutomationEvent(ctx, lead.TenantID, ports.AutomationEventCreateInput{
		EventType:      domain.AutomationEventLeadCaptured,
		AggregateType:  "lead",
		AggregateID:    lead.ID,
		Source:         string(lead.Source),
		IdempotencyKey: &idempotencyKey,
		Payload: map[string]any{
			"lead_id":         lead.ID.String(),
			"source":          lead.Source,
			"channel":         lead.Channel,
			"status":          lead.Status,
			"interest_area":   lead.InterestArea,
			"score":           lead.Score,
			"priority":        lead.Priority,
			"public_capture":  lead.Metadata["public_capture"],
			"capture_form_id": lead.Metadata["capture_form_id"],
		},
	})
	return err
}

func (s *LeadService) createLeadFollowUpTask(ctx context.Context, lead *domain.Lead) error {
	if s.tasks == nil || lead == nil || lead.ID == uuid.Nil {
		return nil
	}
	existing, err := s.tasks.GetOpenFollowUpTaskByLeadID(ctx, lead.TenantID, lead.ID)
	if err != nil {
		return err
	}
	if existing != nil {
		return nil
	}

	now := time.Now().UTC()
	dueAt := followUpDueAt(now, lead.Priority)
	reminderAt := dueAt.Add(-1 * time.Hour)
	title := "Review captured lead: " + lead.Name
	description := leadFollowUpDescription(lead)
	_, err = s.tasks.CreateTask(ctx, &domain.Task{
		ID:               uuid.New(),
		TenantID:         lead.TenantID,
		Title:            title,
		Description:      &description,
		Type:             domain.TaskTypeFollowUp,
		Priority:         mapLeadPriorityToTaskPriority(lead.Priority),
		Status:           domain.TaskStatusPending,
		AssignedToUserID: lead.AssignedToUserID,
		DueAt:            &dueAt,
		ReminderAt:       &reminderAt,
		Source:           domain.TaskSourceAutomation,
		AIContext: map[string]any{
			"lead_name":     lead.Name,
			"interest_area": lead.InterestArea,
			"lead_score":    lead.Score,
			"next_action":   "review_lead_and_start_follow_up",
		},
		Metadata: map[string]any{
			"lead_id":          lead.ID.String(),
			"automation_event": domain.AutomationEventLeadCaptured,
			"source":           string(lead.Source),
			"channel":          string(lead.Channel),
			"interest_area":    string(lead.InterestArea),
			"capture_form_id":  lead.Metadata["capture_form_id"],
			"capture_form_key": lead.Metadata["capture_form_key"],
			"public_capture":   lead.Metadata["public_capture"],
		},
		CreatedAt: now,
		UpdatedAt: now,
	})
	return err
}

func followUpDueAt(now time.Time, priority domain.LeadPriority) time.Time {
	switch priority {
	case domain.LeadPriorityUrgent:
		return now.Add(1 * time.Hour)
	case domain.LeadPriorityHigh:
		return now.Add(4 * time.Hour)
	case domain.LeadPriorityLow:
		return now.Add(48 * time.Hour)
	default:
		return now.Add(24 * time.Hour)
	}
}

func mapLeadPriorityToTaskPriority(priority domain.LeadPriority) domain.TaskPriority {
	switch priority {
	case domain.LeadPriorityUrgent:
		return domain.TaskPriorityUrgent
	case domain.LeadPriorityHigh:
		return domain.TaskPriorityHigh
	case domain.LeadPriorityLow:
		return domain.TaskPriorityLow
	default:
		return domain.TaskPriorityMedium
	}
}

func leadFollowUpDescription(lead *domain.Lead) string {
	parts := []string{"A new lead was captured and needs review before qualification."}
	if lead.CompanyName != nil && strings.TrimSpace(*lead.CompanyName) != "" {
		parts = append(parts, "Company: "+strings.TrimSpace(*lead.CompanyName)+".")
	}
	if lead.Email != nil && strings.TrimSpace(*lead.Email) != "" {
		parts = append(parts, "Email: "+strings.TrimSpace(*lead.Email)+".")
	}
	if lead.Phone != nil && strings.TrimSpace(*lead.Phone) != "" {
		parts = append(parts, "Phone: "+strings.TrimSpace(*lead.Phone)+".")
	}
	if lead.Message != nil && strings.TrimSpace(*lead.Message) != "" {
		parts = append(parts, "Message: "+strings.TrimSpace(*lead.Message))
	}
	return strings.Join(parts, "\n")
}

type leadStageTaskInput struct {
	AutomationStage string
	Title           string
	Description     string
	Type            domain.TaskType
	Priority        domain.TaskPriority
	DueAfter        time.Duration
	CompanyID       *uuid.UUID
	ContactID       *uuid.UUID
	DealID          *uuid.UUID
}

func (s *LeadService) createLeadStageTask(ctx context.Context, lead *domain.Lead, input leadStageTaskInput) error {
	if s.tasks == nil || lead == nil || lead.ID == uuid.Nil || strings.TrimSpace(input.AutomationStage) == "" {
		return nil
	}
	existing, err := s.tasks.GetOpenAutomationTaskByLeadStage(ctx, lead.TenantID, lead.ID, input.AutomationStage)
	if err != nil {
		return err
	}
	if existing != nil {
		return nil
	}
	now := time.Now().UTC()
	dueAt := now.Add(input.DueAfter)
	if input.DueAfter <= 0 {
		dueAt = followUpDueAt(now, lead.Priority)
	}
	reminderAt := dueAt.Add(-1 * time.Hour)
	taskType := input.Type
	if taskType == "" {
		taskType = domain.TaskTypeFollowUp
	}
	priority := input.Priority
	if priority == "" {
		priority = mapLeadPriorityToTaskPriority(lead.Priority)
	}
	description := strings.TrimSpace(input.Description)
	_, err = s.tasks.CreateTask(ctx, &domain.Task{
		ID:               uuid.New(),
		TenantID:         lead.TenantID,
		Title:            strings.TrimSpace(input.Title),
		Description:      &description,
		Type:             taskType,
		Priority:         priority,
		Status:           domain.TaskStatusPending,
		AssignedToUserID: lead.AssignedToUserID,
		CompanyID:        input.CompanyID,
		ContactID:        input.ContactID,
		DealID:           input.DealID,
		DueAt:            &dueAt,
		ReminderAt:       &reminderAt,
		Source:           domain.TaskSourceAutomation,
		AIContext: map[string]any{
			"lead_name":        lead.Name,
			"lead_status":      lead.Status,
			"interest_area":    lead.InterestArea,
			"automation_stage": input.AutomationStage,
			"next_action":      strings.TrimSpace(input.Title),
		},
		Metadata: map[string]any{
			"lead_id":          lead.ID.String(),
			"automation_stage": input.AutomationStage,
			"source":           string(lead.Source),
			"channel":          string(lead.Channel),
			"interest_area":    string(lead.InterestArea),
			"capture_form_id":  lead.Metadata["capture_form_id"],
			"capture_form_key": lead.Metadata["capture_form_key"],
			"public_capture":   lead.Metadata["public_capture"],
		},
		CreatedAt: now,
		UpdatedAt: now,
	})
	return err
}

func (s *LeadService) closeOpenLeadFollowUpTask(ctx context.Context, lead *domain.Lead, status domain.TaskStatus, outcome string) error {
	if s.tasks == nil || lead == nil || lead.ID == uuid.Nil {
		return nil
	}
	task, err := s.tasks.GetOpenFollowUpTaskByLeadID(ctx, lead.TenantID, lead.ID)
	if err != nil {
		return err
	}
	if task == nil || task.Status == domain.TaskStatusCompleted || task.Status == domain.TaskStatusCancelled {
		return nil
	}
	now := time.Now().UTC()
	task.Status = status
	task.OutcomeNotes = stringPtr(outcome)
	task.UpdatedAt = now
	if status == domain.TaskStatusCompleted {
		task.CompletedAt = &now
	}
	_, err = s.tasks.UpdateTask(ctx, task)
	return err
}

func (s *LeadService) syncOpenLeadFollowUpTask(ctx context.Context, lead *domain.Lead) error {
	if s.tasks == nil || lead == nil || lead.ID == uuid.Nil {
		return nil
	}
	task, err := s.tasks.GetOpenFollowUpTaskByLeadID(ctx, lead.TenantID, lead.ID)
	if err != nil {
		return err
	}
	if task == nil || task.Status == domain.TaskStatusCompleted || task.Status == domain.TaskStatusCancelled {
		return nil
	}
	task.AssignedToUserID = lead.AssignedToUserID
	task.Priority = mapLeadPriorityToTaskPriority(lead.Priority)
	task.UpdatedAt = time.Now().UTC()
	_, err = s.tasks.UpdateTask(ctx, task)
	return err
}

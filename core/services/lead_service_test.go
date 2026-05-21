package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func TestCreateLeadCaptureFormDefaultsAllowedOriginsToEmptySlice(t *testing.T) {
	repo := &leadRepositoryStub{}
	service := NewLeadService(repo, nil, nil, nil, nil)

	created, err := service.CreateLeadCaptureForm(context.Background(), uuid.New(), ports.LeadCaptureFormCreateInput{
		Name: "Website assessment",
	})
	if err != nil {
		t.Fatalf("CreateLeadCaptureForm returned error: %v", err)
	}
	if created == nil {
		t.Fatal("CreateLeadCaptureForm returned nil form")
	}
	if repo.createdForm == nil {
		t.Fatal("repository was not called")
	}
	if repo.createdForm.AllowedOrigins == nil {
		t.Fatal("AllowedOrigins should be an empty slice, not nil")
	}
	if len(repo.createdForm.AllowedOrigins) != 0 {
		t.Fatalf("AllowedOrigins length = %d, want 0", len(repo.createdForm.AllowedOrigins))
	}
}

func TestUpdateLeadCaptureFormCanClearAssignees(t *testing.T) {
	tenantID := uuid.New()
	notifyID := uuid.New()
	assignID := uuid.New()
	repo := &leadRepositoryStub{
		form: &domain.LeadCaptureForm{
			ID:               uuid.New(),
			TenantID:         tenantID,
			Name:             "Website assessment",
			FormKey:          "lcf_test",
			DefaultSource:    domain.LeadSourceWebsite,
			DefaultChannel:   domain.InboxChannelWeb,
			RequireConsent:   true,
			DailyLimit:       100,
			NotifyUserID:     &notifyID,
			AutoAssignUserID: &assignID,
			Status:           domain.RecordStatusActive,
		},
	}
	service := NewLeadService(repo, nil, nil, nil, nil)

	updated, err := service.UpdateLeadCaptureForm(context.Background(), tenantID, repo.form.ID, ports.LeadCaptureFormUpdateInput{
		ClearNotifyUserID:     true,
		ClearAutoAssignUserID: true,
	})
	if err != nil {
		t.Fatalf("UpdateLeadCaptureForm returned error: %v", err)
	}
	if updated.NotifyUserID != nil {
		t.Fatalf("NotifyUserID = %v, want nil", updated.NotifyUserID)
	}
	if updated.AutoAssignUserID != nil {
		t.Fatalf("AutoAssignUserID = %v, want nil", updated.AutoAssignUserID)
	}
}

func TestCapturePublicLeadClassifiesInterestFromMessage(t *testing.T) {
	tenantID := uuid.New()
	repo := &leadRepositoryStub{
		formByKey: &domain.LeadCaptureForm{
			ID:             uuid.New(),
			TenantID:       tenantID,
			Name:           "Website assessment",
			FormKey:        "lcf_test",
			DefaultSource:  domain.LeadSourceWebsite,
			DefaultChannel: domain.InboxChannelWeb,
			RequireConsent: true,
			DailyLimit:     100,
			Status:         domain.RecordStatusActive,
		},
	}
	service := NewLeadService(repo, nil, nil, nil, nil)
	message := "We need help with cloud IAM review, VAPT, and access risk."

	created, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
		Name:           "Asha",
		Email:          stringPtr("asha@example.com"),
		Message:        &message,
		ConsentGranted: true,
	}, "127.0.0.1", "test-agent", "https://example.com")
	if err != nil {
		t.Fatalf("CapturePublicLead returned error: %v", err)
	}
	if created.InterestArea != domain.LeadInterestSecurity {
		t.Fatalf("InterestArea = %q, want %q", created.InterestArea, domain.LeadInterestSecurity)
	}
}

func TestCapturePublicLeadClassifiesMixedInterestFromMessage(t *testing.T) {
	tenantID := uuid.New()
	repo := &leadRepositoryStub{
		formByKey: &domain.LeadCaptureForm{
			ID:             uuid.New(),
			TenantID:       tenantID,
			Name:           "Website assessment",
			FormKey:        "lcf_test",
			DefaultSource:  domain.LeadSourceWebsite,
			DefaultChannel: domain.InboxChannelWeb,
			RequireConsent: true,
			DailyLimit:     100,
			Status:         domain.RecordStatusActive,
		},
	}
	service := NewLeadService(repo, nil, nil, nil, nil)
	message := "We want LinkedIn lead generation and automation for repetitive sales follow-ups."

	created, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
		Name:           "Asha",
		Email:          stringPtr("asha@example.com"),
		Message:        &message,
		ConsentGranted: true,
	}, "127.0.0.1", "test-agent", "https://example.com")
	if err != nil {
		t.Fatalf("CapturePublicLead returned error: %v", err)
	}
	if created.InterestArea != domain.LeadInterestMixed {
		t.Fatalf("InterestArea = %q, want %q", created.InterestArea, domain.LeadInterestMixed)
	}
}

func TestCapturePublicLeadRequiresCaptchaWhenEnabled(t *testing.T) {
	tenantID := uuid.New()
	repo := &leadRepositoryStub{
		formByKey: &domain.LeadCaptureForm{
			ID:             uuid.New(),
			TenantID:       tenantID,
			Name:           "Website assessment",
			FormKey:        "lcf_test",
			DefaultSource:  domain.LeadSourceWebsite,
			DefaultChannel: domain.InboxChannelWeb,
			RequireConsent: true,
			CaptchaEnabled: true,
			DailyLimit:     100,
			Status:         domain.RecordStatusActive,
		},
	}
	service := NewLeadService(repo, nil, nil, nil, nil)
	message := "We need help with automation and lead follow-up."

	_, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
		Name:           "Asha",
		Email:          stringPtr("asha@example.com"),
		Message:        &message,
		ConsentGranted: true,
	}, "127.0.0.1", "test-agent", "https://example.com")
	if !errors.Is(err, ErrPublicLeadAbuse) {
		t.Fatalf("CapturePublicLead error = %v, want %v", err, ErrPublicLeadAbuse)
	}
}

func TestCapturePublicLeadAcceptsValidCaptcha(t *testing.T) {
	tenantID := uuid.New()
	repo := &leadRepositoryStub{
		formByKey: &domain.LeadCaptureForm{
			ID:             uuid.New(),
			TenantID:       tenantID,
			Name:           "Website assessment",
			FormKey:        "lcf_test",
			DefaultSource:  domain.LeadSourceWebsite,
			DefaultChannel: domain.InboxChannelWeb,
			RequireConsent: true,
			CaptchaEnabled: true,
			DailyLimit:     100,
			Status:         domain.RecordStatusActive,
		},
	}
	service := NewLeadServiceWithAutomationAndCaptcha(repo, nil, nil, nil, nil, nil, nil, captchaVerifierStub(true))
	message := "We need help with automation and lead follow-up."
	token := "valid-token"

	created, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
		Name:           "Asha",
		Email:          stringPtr("asha@example.com"),
		Message:        &message,
		ConsentGranted: true,
		CaptchaToken:   &token,
	}, "127.0.0.1", "test-agent", "https://example.com")
	if err != nil {
		t.Fatalf("CapturePublicLead returned error: %v", err)
	}
	if created == nil {
		t.Fatal("CapturePublicLead returned nil lead")
	}
}

func TestCreateLeadCreatesIdempotentFollowUpTask(t *testing.T) {
	tenantID := uuid.New()
	leadRepo := &leadRepositoryStub{}
	taskRepo := &taskRepositoryStub{}
	service := NewLeadServiceWithAutomation(leadRepo, nil, taskRepo, nil, nil, nil, nil)
	message := "We need automation for lead follow-up."

	created, err := service.CreateLead(context.Background(), tenantID, ports.LeadCreateInput{
		Name:         "Asha",
		Email:        stringPtr("asha@example.com"),
		Message:      &message,
		InterestArea: domain.LeadInterestAutomation,
		Priority:     domain.LeadPriorityHigh,
	})
	if err != nil {
		t.Fatalf("CreateLead returned error: %v", err)
	}
	if taskRepo.createdTask == nil {
		t.Fatal("expected an automation follow-up task to be created")
	}
	if taskRepo.createdTask.Metadata["lead_id"] != created.ID.String() {
		t.Fatalf("task lead_id metadata = %v, want %s", taskRepo.createdTask.Metadata["lead_id"], created.ID)
	}
	if taskRepo.createdTask.Type != domain.TaskTypeFollowUp {
		t.Fatalf("task type = %q, want %q", taskRepo.createdTask.Type, domain.TaskTypeFollowUp)
	}
	if taskRepo.createdTask.Priority != domain.TaskPriorityHigh {
		t.Fatalf("task priority = %q, want %q", taskRepo.createdTask.Priority, domain.TaskPriorityHigh)
	}

	taskRepo.existingTask = taskRepo.createdTask
	taskRepo.createdTask = nil
	_, err = service.CreateLead(context.Background(), tenantID, ports.LeadCreateInput{
		Name:         "Asha",
		Email:        stringPtr("asha@example.com"),
		Message:      &message,
		InterestArea: domain.LeadInterestAutomation,
		Priority:     domain.LeadPriorityHigh,
	})
	if err != nil {
		t.Fatalf("second CreateLead returned error: %v", err)
	}
	if taskRepo.createdTask != nil {
		t.Fatal("existing follow-up task should prevent duplicate task creation")
	}
}

func TestQualifyLeadCreatesDiscoveryTask(t *testing.T) {
	tenantID := uuid.New()
	leadID := uuid.New()
	leadRepo := &leadRepositoryStub{lead: &domain.Lead{
		ID:           leadID,
		TenantID:     tenantID,
		Name:         "Asha",
		Status:       domain.LeadStatusCaptured,
		Stage:        "captured",
		Source:       domain.LeadSourceWebsite,
		Channel:      domain.InboxChannelWeb,
		InterestArea: domain.LeadInterestAutomation,
		Priority:     domain.LeadPriorityHigh,
		Metadata:     map[string]any{"public_capture": true},
	}}
	taskRepo := &taskRepositoryStub{}
	service := NewLeadServiceWithAutomation(leadRepo, nil, taskRepo, nil, nil, nil, nil)

	qualified, err := service.QualifyLead(context.Background(), tenantID, leadID)
	if err != nil {
		t.Fatalf("QualifyLead returned error: %v", err)
	}
	if qualified.Status != domain.LeadStatusQualified {
		t.Fatalf("lead status = %q, want %q", qualified.Status, domain.LeadStatusQualified)
	}
	if taskRepo.createdTask == nil {
		t.Fatal("expected discovery task to be created")
	}
	if taskRepo.createdTask.Type != domain.TaskTypeMeeting {
		t.Fatalf("task type = %q, want %q", taskRepo.createdTask.Type, domain.TaskTypeMeeting)
	}
	if taskRepo.createdTask.Metadata["automation_stage"] != "qualified_discovery_call" {
		t.Fatalf("automation_stage metadata = %v", taskRepo.createdTask.Metadata["automation_stage"])
	}
}

func TestRejectLeadCancelsOpenFollowUpTask(t *testing.T) {
	tenantID := uuid.New()
	leadID := uuid.New()
	leadRepo := &leadRepositoryStub{lead: &domain.Lead{
		ID:       leadID,
		TenantID: tenantID,
		Name:     "Asha",
		Status:   domain.LeadStatusCaptured,
		Stage:    "captured",
		Metadata: map[string]any{},
	}}
	taskRepo := &taskRepositoryStub{existingTask: &domain.Task{
		ID:       uuid.New(),
		TenantID: tenantID,
		Title:    "Review captured lead: Asha",
		Type:     domain.TaskTypeFollowUp,
		Status:   domain.TaskStatusPending,
		Source:   domain.TaskSourceAutomation,
		Metadata: map[string]any{"lead_id": leadID.String()},
	}}
	service := NewLeadServiceWithAutomation(leadRepo, nil, taskRepo, nil, nil, nil, nil)

	rejected, err := service.RejectLead(context.Background(), tenantID, leadID, "Not a fit")
	if err != nil {
		t.Fatalf("RejectLead returned error: %v", err)
	}
	if rejected.Status != domain.LeadStatusRejected {
		t.Fatalf("lead status = %q, want %q", rejected.Status, domain.LeadStatusRejected)
	}
	if taskRepo.updatedTask == nil {
		t.Fatal("expected follow-up task to be updated")
	}
	if taskRepo.updatedTask.Status != domain.TaskStatusCancelled {
		t.Fatalf("task status = %q, want %q", taskRepo.updatedTask.Status, domain.TaskStatusCancelled)
	}
}

func TestMarkLeadSpamCancelsOpenFollowUpTask(t *testing.T) {
	tenantID := uuid.New()
	leadID := uuid.New()
	leadRepo := &leadRepositoryStub{lead: &domain.Lead{
		ID:       leadID,
		TenantID: tenantID,
		Name:     "Spam Lead",
		Status:   domain.LeadStatusCaptured,
		Stage:    "captured",
		Metadata: map[string]any{},
	}}
	taskRepo := &taskRepositoryStub{existingTask: &domain.Task{
		ID:       uuid.New(),
		TenantID: tenantID,
		Title:    "Review captured lead: Spam Lead",
		Type:     domain.TaskTypeFollowUp,
		Status:   domain.TaskStatusPending,
		Source:   domain.TaskSourceAutomation,
		Metadata: map[string]any{"lead_id": leadID.String()},
	}}
	service := NewLeadServiceWithAutomation(leadRepo, nil, taskRepo, nil, nil, nil, nil)

	spam, err := service.MarkLeadSpam(context.Background(), tenantID, leadID, "Bad submission")
	if err != nil {
		t.Fatalf("MarkLeadSpam returned error: %v", err)
	}
	if spam.Status != domain.LeadStatusSpam {
		t.Fatalf("lead status = %q, want %q", spam.Status, domain.LeadStatusSpam)
	}
	if taskRepo.updatedTask == nil {
		t.Fatal("expected follow-up task to be updated")
	}
	if taskRepo.updatedTask.Status != domain.TaskStatusCancelled {
		t.Fatalf("task status = %q, want %q", taskRepo.updatedTask.Status, domain.TaskStatusCancelled)
	}
}

func TestArchiveLeadCancelsOpenFollowUpTask(t *testing.T) {
	tenantID := uuid.New()
	leadID := uuid.New()
	leadRepo := &leadRepositoryStub{lead: &domain.Lead{
		ID:       leadID,
		TenantID: tenantID,
		Name:     "Old Lead",
		Status:   domain.LeadStatusCaptured,
		Stage:    "captured",
		Metadata: map[string]any{},
	}}
	taskRepo := &taskRepositoryStub{existingTask: &domain.Task{
		ID:       uuid.New(),
		TenantID: tenantID,
		Title:    "Review captured lead: Old Lead",
		Type:     domain.TaskTypeFollowUp,
		Status:   domain.TaskStatusPending,
		Source:   domain.TaskSourceAutomation,
		Metadata: map[string]any{"lead_id": leadID.String()},
	}}
	service := NewLeadServiceWithAutomation(leadRepo, nil, taskRepo, nil, nil, nil, nil)

	if err := service.ArchiveLead(context.Background(), tenantID, leadID); err != nil {
		t.Fatalf("ArchiveLead returned error: %v", err)
	}
	if !leadRepo.archived {
		t.Fatal("expected lead repository archive to be called")
	}
	if taskRepo.updatedTask == nil {
		t.Fatal("expected follow-up task to be updated")
	}
	if taskRepo.updatedTask.Status != domain.TaskStatusCancelled {
		t.Fatalf("task status = %q, want %q", taskRepo.updatedTask.Status, domain.TaskStatusCancelled)
	}
}

func TestUpdateLeadSyncsOpenFollowUpTaskAssignmentAndPriority(t *testing.T) {
	tenantID := uuid.New()
	leadID := uuid.New()
	assigneeID := uuid.New()
	leadRepo := &leadRepositoryStub{lead: &domain.Lead{
		ID:       leadID,
		TenantID: tenantID,
		Name:     "Assigned Lead",
		Status:   domain.LeadStatusCaptured,
		Stage:    "captured",
		Priority: domain.LeadPriorityMedium,
		Metadata: map[string]any{},
	}}
	taskRepo := &taskRepositoryStub{existingTask: &domain.Task{
		ID:       uuid.New(),
		TenantID: tenantID,
		Title:    "Review captured lead: Assigned Lead",
		Type:     domain.TaskTypeFollowUp,
		Status:   domain.TaskStatusPending,
		Source:   domain.TaskSourceAutomation,
		Priority: domain.TaskPriorityMedium,
		Metadata: map[string]any{"lead_id": leadID.String()},
	}}
	service := NewLeadServiceWithAutomation(leadRepo, nil, taskRepo, nil, nil, nil, nil)
	priority := domain.LeadPriorityHigh

	updated, err := service.UpdateLead(context.Background(), tenantID, leadID, ports.LeadUpdateInput{
		AssignedToUserID: &assigneeID,
		Priority:         &priority,
	})
	if err != nil {
		t.Fatalf("UpdateLead returned error: %v", err)
	}
	if updated.AssignedToUserID == nil || *updated.AssignedToUserID != assigneeID {
		t.Fatalf("lead assignee was not updated")
	}
	if taskRepo.updatedTask == nil {
		t.Fatal("expected follow-up task to be synced")
	}
	if taskRepo.updatedTask.AssignedToUserID == nil || *taskRepo.updatedTask.AssignedToUserID != assigneeID {
		t.Fatalf("task assignee was not synced")
	}
	if taskRepo.updatedTask.Priority != domain.TaskPriorityHigh {
		t.Fatalf("task priority = %q, want %q", taskRepo.updatedTask.Priority, domain.TaskPriorityHigh)
	}
}

func TestAssignLeadCanClearAssigneeAndSyncsFollowUpTask(t *testing.T) {
	tenantID := uuid.New()
	leadID := uuid.New()
	assigneeID := uuid.New()
	leadRepo := &leadRepositoryStub{lead: &domain.Lead{
		ID:               leadID,
		TenantID:         tenantID,
		Name:             "Assigned Lead",
		Status:           domain.LeadStatusCaptured,
		Stage:            "captured",
		Priority:         domain.LeadPriorityMedium,
		AssignedToUserID: &assigneeID,
		Metadata:         map[string]any{},
	}}
	taskRepo := &taskRepositoryStub{existingTask: &domain.Task{
		ID:               uuid.New(),
		TenantID:         tenantID,
		Title:            "Review captured lead: Assigned Lead",
		Type:             domain.TaskTypeFollowUp,
		Status:           domain.TaskStatusPending,
		Source:           domain.TaskSourceAutomation,
		Priority:         domain.TaskPriorityMedium,
		AssignedToUserID: &assigneeID,
		Metadata:         map[string]any{"lead_id": leadID.String()},
	}}
	service := NewLeadServiceWithAutomation(leadRepo, nil, taskRepo, nil, nil, nil, nil)

	updated, err := service.AssignLead(context.Background(), tenantID, leadID, nil)
	if err != nil {
		t.Fatalf("AssignLead returned error: %v", err)
	}
	if updated.AssignedToUserID != nil {
		t.Fatal("expected lead assignee to be cleared")
	}
	if taskRepo.updatedTask == nil {
		t.Fatal("expected follow-up task to be synced")
	}
	if taskRepo.updatedTask.AssignedToUserID != nil {
		t.Fatal("expected task assignee to be cleared")
	}
}

func TestCreateLeadRejectsDisposableEmail(t *testing.T) {
	tenantID := uuid.New()
	service := NewLeadService(&leadRepositoryStub{}, nil, nil, nil, nil)

	_, err := service.CreateLead(context.Background(), tenantID, ports.LeadCreateInput{
		Name:  "Asha",
		Email: stringPtr("asha@mailinator.com"),
	})
	if !errors.Is(err, ErrDisposableEmail) {
		t.Fatalf("CreateLead error = %v, want %v", err, ErrDisposableEmail)
	}
}

func TestCreateLeadNormalizesPhoneForIndia(t *testing.T) {
	tenantID := uuid.New()
	repo := &leadRepositoryStub{}
	service := NewLeadService(repo, nil, nil, nil, nil)
	country := "IN"

	created, err := service.CreateLead(context.Background(), tenantID, ports.LeadCreateInput{
		Name:    "Asha",
		Phone:   stringPtr("98765 43210"),
		Country: &country,
	})
	if err != nil {
		t.Fatalf("CreateLead returned error: %v", err)
	}
	if created.Phone == nil || *created.Phone != "+919876543210" {
		t.Fatalf("Phone = %v, want +919876543210", created.Phone)
	}
}

func TestCreateLeadRejectsInvalidPhone(t *testing.T) {
	tenantID := uuid.New()
	service := NewLeadService(&leadRepositoryStub{}, nil, nil, nil, nil)

	_, err := service.CreateLead(context.Background(), tenantID, ports.LeadCreateInput{
		Name:  "Asha",
		Phone: stringPtr("+12abc"),
	})
	if !errors.Is(err, ErrInvalidPhone) {
		t.Fatalf("CreateLead error = %v, want %v", err, ErrInvalidPhone)
	}
}

func TestCreateLeadScoresQualitySignals(t *testing.T) {
	tenantID := uuid.New()
	service := NewLeadService(&leadRepositoryStub{}, nil, nil, nil, nil)
	message := "We need a cloud security review and automation for sales follow-ups before launching paid campaigns."
	country := "India"

	created, err := service.CreateLead(context.Background(), tenantID, ports.LeadCreateInput{
		Source:        domain.LeadSourceReferral,
		Name:          "Asha",
		Email:         stringPtr("asha@acme.example"),
		Phone:         stringPtr("98765 43210"),
		CompanyName:   stringPtr("Acme"),
		Website:       stringPtr("https://acme.example"),
		Country:       &country,
		Message:       &message,
		InterestArea:  domain.LeadInterestMixed,
		UTMSource:     stringPtr("linkedin"),
		ConsentStatus: "granted",
	})
	if err != nil {
		t.Fatalf("CreateLead returned error: %v", err)
	}
	if created.Score < 65 {
		t.Fatalf("Score = %d, want at least 65", created.Score)
	}
	if created.Priority != domain.LeadPriorityHigh && created.Priority != domain.LeadPriorityUrgent {
		t.Fatalf("Priority = %q, want high or urgent", created.Priority)
	}
	if created.AIInsights["lead_quality"] == nil {
		t.Fatal("expected lead_quality insight to be present")
	}
}

func TestCreateLeadRespectsExplicitScoreAndPriority(t *testing.T) {
	tenantID := uuid.New()
	service := NewLeadService(&leadRepositoryStub{}, nil, nil, nil, nil)
	score := 12

	created, err := service.CreateLead(context.Background(), tenantID, ports.LeadCreateInput{
		Name:     "Asha",
		Email:    stringPtr("asha@example.com"),
		Score:    &score,
		Priority: domain.LeadPriorityUrgent,
	})
	if err != nil {
		t.Fatalf("CreateLead returned error: %v", err)
	}
	if created.Score != 12 {
		t.Fatalf("Score = %d, want explicit score 12", created.Score)
	}
	if created.Priority != domain.LeadPriorityUrgent {
		t.Fatalf("Priority = %q, want explicit urgent", created.Priority)
	}
}

func TestCapturePublicLeadRejectsHoneypotWithDrop(t *testing.T) {
	repo := &leadRepositoryStub{formByKey: publicLeadTestForm()}
	service := NewLeadService(repo, nil, nil, nil, nil)
	honeypot := "https://spam.example"
	message := "Need help with automation."

	_, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
		Name:           "Bot",
		Email:          stringPtr("bot@example.com"),
		Message:        &message,
		ConsentGranted: true,
		Honeypot:       &honeypot,
		StartedAtMS:    time.Now().Add(-5 * time.Second).UnixMilli(),
	}, "127.0.0.1", "test-agent", "https://example.com")
	if !errors.Is(err, ErrPublicLeadDrop) {
		t.Fatalf("CapturePublicLead error = %v, want %v", err, ErrPublicLeadDrop)
	}
	if repo.createdLead != nil {
		t.Fatal("honeypot submission should not create a lead")
	}
}

func TestCapturePublicLeadRejectsMaliciousContentWithDrop(t *testing.T) {
	repo := &leadRepositoryStub{formByKey: publicLeadTestForm()}
	service := NewLeadService(repo, nil, nil, nil, nil)
	message := "<script>alert(document.cookie)</script>"

	_, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
		Name:           "Mallory",
		Email:          stringPtr("mallory@example.com"),
		Message:        &message,
		ConsentGranted: true,
		StartedAtMS:    time.Now().Add(-5 * time.Second).UnixMilli(),
	}, "127.0.0.2", "test-agent", "https://example.com")
	if !errors.Is(err, ErrPublicLeadDrop) {
		t.Fatalf("CapturePublicLead error = %v, want %v", err, ErrPublicLeadDrop)
	}
	if repo.createdLead != nil {
		t.Fatal("malicious submission should not create a lead")
	}
}

func TestCapturePublicLeadRateLimitsBurst(t *testing.T) {
	repo := &leadRepositoryStub{formByKey: publicLeadTestForm()}
	service := NewLeadService(repo, nil, nil, nil, nil)
	message := "Need help with marketing."

	for i := 0; i < 5; i++ {
		_, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
			Name:           "Asha",
			Email:          stringPtr("asha@example.com"),
			Message:        &message,
			ConsentGranted: true,
			StartedAtMS:    time.Now().Add(-5 * time.Second).UnixMilli(),
			Fingerprint:    stringPtr("browser-a"),
		}, "127.0.0.3", "test-agent", "https://example.com")
		if err != nil {
			t.Fatalf("CapturePublicLead attempt %d returned error: %v", i+1, err)
		}
	}
	_, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
		Name:           "Asha",
		Email:          stringPtr("asha@example.com"),
		Message:        &message,
		ConsentGranted: true,
		StartedAtMS:    time.Now().Add(-5 * time.Second).UnixMilli(),
		Fingerprint:    stringPtr("browser-a"),
	}, "127.0.0.3", "test-agent", "https://example.com")
	if !errors.Is(err, ErrPublicLeadAbuse) {
		t.Fatalf("CapturePublicLead error = %v, want %v", err, ErrPublicLeadAbuse)
	}
}

func TestCapturePublicLeadRejectsTooManyLinks(t *testing.T) {
	repo := &leadRepositoryStub{formByKey: publicLeadTestForm()}
	service := NewLeadService(repo, nil, nil, nil, nil)
	message := strings.Join([]string{
		"https://one.example",
		"https://two.example",
		"https://three.example",
		"https://four.example",
	}, " ")

	_, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
		Name:           "Link Dropper",
		Email:          stringPtr("links@example.com"),
		Message:        &message,
		ConsentGranted: true,
		StartedAtMS:    time.Now().Add(-5 * time.Second).UnixMilli(),
	}, "127.0.0.4", "test-agent", "https://example.com")
	if !errors.Is(err, ErrPublicLeadDrop) {
		t.Fatalf("CapturePublicLead error = %v, want %v", err, ErrPublicLeadDrop)
	}
}

func TestCapturePublicLeadRequiresContactIdentity(t *testing.T) {
	repo := &leadRepositoryStub{formByKey: publicLeadTestForm()}
	service := NewLeadService(repo, nil, nil, nil, nil)
	message := "We need help with automation and lead follow-up."

	_, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
		Name:           "Asha",
		Message:        &message,
		ConsentGranted: true,
		StartedAtMS:    time.Now().Add(-5 * time.Second).UnixMilli(),
	}, "127.0.0.5", "test-agent", "https://example.com")
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("CapturePublicLead error = %v, want %v", err, ErrInvalidInput)
	}
}

func TestCapturePublicLeadRejectsDisposableEmail(t *testing.T) {
	repo := &leadRepositoryStub{formByKey: publicLeadTestForm()}
	service := NewLeadService(repo, nil, nil, nil, nil)
	message := "We need help with automation and lead follow-up."

	_, err := service.CapturePublicLead(context.Background(), "lcf_test", ports.PublicLeadCaptureInput{
		Name:           "Asha",
		Email:          stringPtr("asha@yopmail.com"),
		Message:        &message,
		ConsentGranted: true,
		StartedAtMS:    time.Now().Add(-5 * time.Second).UnixMilli(),
	}, "127.0.0.6", "test-agent", "https://example.com")
	if !errors.Is(err, ErrDisposableEmail) {
		t.Fatalf("CapturePublicLead error = %v, want %v", err, ErrDisposableEmail)
	}
}

func publicLeadTestForm() *domain.LeadCaptureForm {
	return &domain.LeadCaptureForm{
		ID:             uuid.New(),
		TenantID:       uuid.New(),
		Name:           "Website assessment",
		FormKey:        "lcf_test",
		DefaultSource:  domain.LeadSourceWebsite,
		DefaultChannel: domain.InboxChannelWeb,
		RequireConsent: true,
		DailyLimit:     100,
		Status:         domain.RecordStatusActive,
	}
}

type leadRepositoryStub struct {
	createdForm *domain.LeadCaptureForm
	form        *domain.LeadCaptureForm
	formByKey   *domain.LeadCaptureForm
	createdLead *domain.Lead
	lead        *domain.Lead
	archived    bool
}

type captchaVerifierStub bool

func (s captchaVerifierStub) VerifyPublicLeadCaptcha(ctx context.Context, token, ipAddress string) (bool, error) {
	return bool(s), nil
}

func (s *leadRepositoryStub) CreateLead(ctx context.Context, lead *domain.Lead) (*domain.Lead, error) {
	s.createdLead = lead
	return lead, nil
}

func (s *leadRepositoryStub) GetLead(ctx context.Context, tenantID, leadID uuid.UUID) (*domain.Lead, error) {
	if s.lead != nil && s.lead.TenantID == tenantID && s.lead.ID == leadID {
		return s.lead, nil
	}
	return nil, errors.New("not found")
}

func (s *leadRepositoryStub) ListLeads(ctx context.Context, tenantID uuid.UUID, opt ports.LeadListOptions) (*ports.ListResult[domain.Lead], error) {
	return &ports.ListResult[domain.Lead]{}, nil
}

func (s *leadRepositoryStub) UpdateLead(ctx context.Context, lead *domain.Lead) (*domain.Lead, error) {
	s.lead = lead
	return lead, nil
}

func (s *leadRepositoryStub) ArchiveLead(ctx context.Context, tenantID, leadID uuid.UUID) error {
	s.archived = true
	return nil
}

func (s *leadRepositoryStub) CreateLeadCaptureForm(ctx context.Context, form *domain.LeadCaptureForm) (*domain.LeadCaptureForm, error) {
	s.createdForm = form
	return form, nil
}

func (s *leadRepositoryStub) GetLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID) (*domain.LeadCaptureForm, error) {
	if s.form != nil && s.form.TenantID == tenantID && s.form.ID == formID {
		return s.form, nil
	}
	return nil, errors.New("not found")
}

func (s *leadRepositoryStub) GetLeadCaptureFormByKey(ctx context.Context, formKey string) (*domain.LeadCaptureForm, error) {
	if s.formByKey != nil && s.formByKey.FormKey == formKey {
		return s.formByKey, nil
	}
	return nil, errors.New("not found")
}

func (s *leadRepositoryStub) ListLeadCaptureForms(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.LeadCaptureForm], error) {
	return &ports.ListResult[domain.LeadCaptureForm]{}, nil
}

func (s *leadRepositoryStub) CountLeadsByCaptureFormSince(ctx context.Context, tenantID uuid.UUID, formKey string, since time.Time) (int, error) {
	return 0, nil
}

func (s *leadRepositoryStub) UpdateLeadCaptureForm(ctx context.Context, form *domain.LeadCaptureForm) (*domain.LeadCaptureForm, error) {
	s.form = form
	return form, nil
}

func (s *leadRepositoryStub) ArchiveLeadCaptureForm(ctx context.Context, tenantID, formID uuid.UUID) error {
	return nil
}

type taskRepositoryStub struct {
	createdTask       *domain.Task
	updatedTask       *domain.Task
	existingTask      *domain.Task
	existingStageTask *domain.Task
}

func (s *taskRepositoryStub) CreateTask(ctx context.Context, task *domain.Task) (*domain.Task, error) {
	s.createdTask = task
	return task, nil
}

func (s *taskRepositoryStub) GetTask(ctx context.Context, tenantID, taskID uuid.UUID) (*domain.Task, error) {
	return nil, errors.New("not found")
}

func (s *taskRepositoryStub) GetOpenFollowUpTaskByLeadID(ctx context.Context, tenantID, leadID uuid.UUID) (*domain.Task, error) {
	return s.existingTask, nil
}

func (s *taskRepositoryStub) GetOpenAutomationTaskByLeadStage(ctx context.Context, tenantID, leadID uuid.UUID, automationStage string) (*domain.Task, error) {
	return s.existingStageTask, nil
}

func (s *taskRepositoryStub) ListTasks(ctx context.Context, tenantID uuid.UUID, opt ports.TaskListOptions) (*ports.ListResult[domain.Task], error) {
	return &ports.ListResult[domain.Task]{}, nil
}

func (s *taskRepositoryStub) UpdateTask(ctx context.Context, task *domain.Task) (*domain.Task, error) {
	s.updatedTask = task
	return task, nil
}

func (s *taskRepositoryStub) ArchiveTask(ctx context.Context, tenantID, taskID uuid.UUID) error {
	return nil
}

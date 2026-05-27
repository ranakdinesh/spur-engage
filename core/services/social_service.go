package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

type SocialService struct {
	repo ports.SocialRepository
}

func NewSocialService(repo ports.SocialRepository) *SocialService {
	return &SocialService{repo: repo}
}

func (s *SocialService) CreateSocialAccount(ctx context.Context, tenantID uuid.UUID, input ports.SocialAccountInput) (*domain.SocialAccount, error) {
	account, err := socialAccountFromInput(tenantID, uuid.New(), nil, input)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateSocialAccount(ctx, account)
}

func (s *SocialService) GetSocialAccount(ctx context.Context, tenantID, accountID uuid.UUID) (*domain.SocialAccount, error) {
	return s.repo.GetSocialAccount(ctx, tenantID, accountID)
}

func (s *SocialService) ListSocialAccounts(ctx context.Context, tenantID uuid.UUID, opt ports.SocialAccountListOptions) (*ports.ListResult[domain.SocialAccount], error) {
	normalizeListOptions(&opt.ListOptions)
	opt.Provider = strings.TrimSpace(strings.ToLower(opt.Provider))
	return s.repo.ListSocialAccounts(ctx, tenantID, opt)
}

func (s *SocialService) UpdateSocialAccount(ctx context.Context, tenantID, accountID uuid.UUID, input ports.SocialAccountInput) (*domain.SocialAccount, error) {
	existing, err := s.repo.GetSocialAccount(ctx, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	account, err := socialAccountFromInput(tenantID, accountID, existing, input)
	if err != nil {
		return nil, err
	}
	account.CreatedAt = existing.CreatedAt
	account.LastSyncedAt = existing.LastSyncedAt
	return s.repo.UpdateSocialAccount(ctx, account)
}

func (s *SocialService) ArchiveSocialAccount(ctx context.Context, tenantID, accountID uuid.UUID) error {
	return s.repo.ArchiveSocialAccount(ctx, tenantID, accountID)
}

func (s *SocialService) CreateSocialContentPillar(ctx context.Context, tenantID uuid.UUID, input ports.SocialContentPillarInput) (*domain.SocialContentPillar, error) {
	pillar, err := socialPillarFromInput(tenantID, uuid.New(), input)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateSocialContentPillar(ctx, pillar)
}

func (s *SocialService) ListSocialContentPillars(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.SocialContentPillar], error) {
	normalizeListOptions(&opt)
	return s.repo.ListSocialContentPillars(ctx, tenantID, opt)
}

func (s *SocialService) UpdateSocialContentPillar(ctx context.Context, tenantID, pillarID uuid.UUID, input ports.SocialContentPillarInput) (*domain.SocialContentPillar, error) {
	existing, err := s.repo.GetSocialContentPillar(ctx, tenantID, pillarID)
	if err != nil {
		return nil, err
	}
	pillar, err := socialPillarFromInput(tenantID, pillarID, input)
	if err != nil {
		return nil, err
	}
	pillar.CreatedAt = existing.CreatedAt
	return s.repo.UpdateSocialContentPillar(ctx, pillar)
}

func (s *SocialService) ArchiveSocialContentPillar(ctx context.Context, tenantID, pillarID uuid.UUID) error {
	return s.repo.ArchiveSocialContentPillar(ctx, tenantID, pillarID)
}

func (s *SocialService) CreateSocialContentBrief(ctx context.Context, tenantID uuid.UUID, input ports.SocialContentBriefInput) (*domain.SocialContentBrief, error) {
	brief, err := socialContentBriefFromInput(tenantID, uuid.New(), nil, input)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateSocialContentBrief(ctx, brief)
}

func (s *SocialService) GetSocialContentBrief(ctx context.Context, tenantID, briefID uuid.UUID) (*domain.SocialContentBrief, error) {
	return s.repo.GetSocialContentBrief(ctx, tenantID, briefID)
}

func (s *SocialService) ListSocialContentBriefs(ctx context.Context, tenantID uuid.UUID, opt ports.SocialContentBriefListOptions) (*ports.ListResult[domain.SocialContentBrief], error) {
	normalizeListOptions(&opt.ListOptions)
	opt.Status = strings.TrimSpace(strings.ToLower(opt.Status))
	return s.repo.ListSocialContentBriefs(ctx, tenantID, opt)
}

func (s *SocialService) UpdateSocialContentBrief(ctx context.Context, tenantID, briefID uuid.UUID, input ports.SocialContentBriefInput) (*domain.SocialContentBrief, error) {
	existing, err := s.repo.GetSocialContentBrief(ctx, tenantID, briefID)
	if err != nil {
		return nil, err
	}
	brief, err := socialContentBriefFromInput(tenantID, briefID, existing, input)
	if err != nil {
		return nil, err
	}
	brief.CreatedAt = existing.CreatedAt
	brief.ConvertedPostID = existing.ConvertedPostID
	return s.repo.UpdateSocialContentBrief(ctx, brief)
}

func (s *SocialService) ArchiveSocialContentBrief(ctx context.Context, tenantID, briefID uuid.UUID) error {
	return s.repo.ArchiveSocialContentBrief(ctx, tenantID, briefID)
}

func (s *SocialService) CreateSocialContentPackage(ctx context.Context, tenantID uuid.UUID, input ports.SocialContentPackageInput) (*domain.SocialPost, error) {
	postInput := input.Post
	if input.BriefID != nil && *input.BriefID != uuid.Nil {
		brief, err := s.repo.GetSocialContentBrief(ctx, tenantID, *input.BriefID)
		if err != nil {
			return nil, err
		}
		postInput = applyBriefToPostInput(brief, postInput)
	}
	if input.GenerationMode != "" {
		if postInput.Metadata == nil {
			postInput.Metadata = map[string]any{}
		}
		postInput.Metadata["generation_mode"] = string(input.GenerationMode)
	}
	if len(input.BrandSnapshot) > 0 {
		if postInput.Metadata == nil {
			postInput.Metadata = map[string]any{}
		}
		postInput.Metadata["brand_snapshot"] = input.BrandSnapshot
	}
	post, err := s.CreateSocialPost(ctx, tenantID, postInput)
	if err != nil {
		return nil, err
	}
	if input.BriefID != nil && *input.BriefID != uuid.Nil {
		if _, err := s.repo.MarkSocialContentBriefConverted(ctx, tenantID, *input.BriefID, post.ID); err != nil {
			return nil, err
		}
	}
	if input.AutoSubmit {
		return s.SubmitSocialPostForReview(ctx, tenantID, post.ID)
	}
	return s.GetSocialPost(ctx, tenantID, post.ID)
}

func (s *SocialService) CreateSocialPost(ctx context.Context, tenantID uuid.UUID, input ports.SocialPostInput) (*domain.SocialPost, error) {
	post, err := socialPostFromInput(tenantID, uuid.New(), nil, input)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreateSocialPost(ctx, post)
	if err != nil {
		return nil, err
	}
	created.Channels = post.Channels
	if err := s.repo.ReplaceSocialPostChannels(ctx, tenantID, created); err != nil {
		return nil, err
	}
	for _, variant := range input.Variants {
		if variant.Provider != "" && strings.TrimSpace(variant.CopyText) != "" {
			if _, err := s.repo.UpsertSocialPostVariant(ctx, tenantID, created.ID, normalizeSocialPostVariantInput(variant)); err != nil {
				return nil, err
			}
		}
	}
	for _, asset := range input.Assets {
		if asset.AssetID != uuid.Nil {
			if _, err := s.repo.AttachSocialPostAsset(ctx, tenantID, created.ID, asset); err != nil {
				return nil, err
			}
		}
	}
	created.Channels, _ = s.repo.ListSocialPostChannels(ctx, tenantID, created.ID)
	created.Assets, _ = s.repo.ListSocialPostAssets(ctx, tenantID, created.ID)
	created.Variants, _ = s.repo.ListSocialPostVariants(ctx, tenantID, created.ID)
	created.Approvals, _ = s.repo.ListSocialPostApprovals(ctx, tenantID, created.ID)
	return created, nil
}

func (s *SocialService) GetSocialPost(ctx context.Context, tenantID, postID uuid.UUID) (*domain.SocialPost, error) {
	post, err := s.repo.GetSocialPost(ctx, tenantID, postID)
	if err != nil {
		return nil, err
	}
	post.Channels, _ = s.repo.ListSocialPostChannels(ctx, tenantID, postID)
	post.Assets, _ = s.repo.ListSocialPostAssets(ctx, tenantID, postID)
	post.Variants, _ = s.repo.ListSocialPostVariants(ctx, tenantID, postID)
	post.Approvals, _ = s.repo.ListSocialPostApprovals(ctx, tenantID, postID)
	return post, nil
}

func (s *SocialService) ListSocialPosts(ctx context.Context, tenantID uuid.UUID, opt ports.SocialPostListOptions) (*ports.ListResult[domain.SocialPost], error) {
	normalizeListOptions(&opt.ListOptions)
	opt.Status = strings.TrimSpace(strings.ToLower(opt.Status))
	result, err := s.repo.ListSocialPosts(ctx, tenantID, opt)
	if err != nil {
		return nil, err
	}
	for _, post := range result.Data {
		post.Channels, _ = s.repo.ListSocialPostChannels(ctx, tenantID, post.ID)
		post.Assets, _ = s.repo.ListSocialPostAssets(ctx, tenantID, post.ID)
		post.Variants, _ = s.repo.ListSocialPostVariants(ctx, tenantID, post.ID)
		post.Approvals, _ = s.repo.ListSocialPostApprovals(ctx, tenantID, post.ID)
	}
	return result, nil
}

func (s *SocialService) ListSocialPostsForCalendar(ctx context.Context, tenantID uuid.UUID, opt ports.SocialCalendarOptions) (*ports.ListResult[domain.SocialPost], error) {
	normalizeListOptions(&opt.ListOptions)
	if opt.StartAt.IsZero() || opt.EndAt.IsZero() || !opt.EndAt.After(opt.StartAt) {
		return nil, ErrInvalidInput
	}
	result, err := s.repo.ListSocialPostsForCalendar(ctx, tenantID, opt)
	if err != nil {
		return nil, err
	}
	for _, post := range result.Data {
		post.Channels, _ = s.repo.ListSocialPostChannels(ctx, tenantID, post.ID)
		post.Assets, _ = s.repo.ListSocialPostAssets(ctx, tenantID, post.ID)
		post.Variants, _ = s.repo.ListSocialPostVariants(ctx, tenantID, post.ID)
		post.Approvals, _ = s.repo.ListSocialPostApprovals(ctx, tenantID, post.ID)
	}
	return result, nil
}

func (s *SocialService) UpdateSocialPost(ctx context.Context, tenantID, postID uuid.UUID, input ports.SocialPostInput) (*domain.SocialPost, error) {
	existing, err := s.repo.GetSocialPost(ctx, tenantID, postID)
	if err != nil {
		return nil, err
	}
	post, err := socialPostFromInput(tenantID, postID, existing, input)
	if err != nil {
		return nil, err
	}
	post.CreatedAt = existing.CreatedAt
	updated, err := s.repo.UpdateSocialPost(ctx, post)
	if err != nil {
		return nil, err
	}
	updated.Channels = post.Channels
	if err := s.repo.ReplaceSocialPostChannels(ctx, tenantID, updated); err != nil {
		return nil, err
	}
	for _, variant := range input.Variants {
		if variant.Provider != "" && strings.TrimSpace(variant.CopyText) != "" {
			if _, err := s.repo.UpsertSocialPostVariant(ctx, tenantID, updated.ID, normalizeSocialPostVariantInput(variant)); err != nil {
				return nil, err
			}
		}
	}
	for _, asset := range input.Assets {
		if asset.AssetID != uuid.Nil {
			if _, err := s.repo.AttachSocialPostAsset(ctx, tenantID, updated.ID, asset); err != nil {
				return nil, err
			}
		}
	}
	updated.Channels, _ = s.repo.ListSocialPostChannels(ctx, tenantID, updated.ID)
	updated.Assets, _ = s.repo.ListSocialPostAssets(ctx, tenantID, updated.ID)
	updated.Variants, _ = s.repo.ListSocialPostVariants(ctx, tenantID, updated.ID)
	updated.Approvals, _ = s.repo.ListSocialPostApprovals(ctx, tenantID, updated.ID)
	return updated, nil
}

func (s *SocialService) SubmitSocialPostForReview(ctx context.Context, tenantID, postID uuid.UUID) (*domain.SocialPost, error) {
	post, err := s.repo.GetSocialPost(ctx, tenantID, postID)
	if err != nil {
		return nil, err
	}
	post.Status = domain.SocialPostStatusReview
	post.ApprovalStatus = domain.SocialApprovalPending
	post.UpdatedAt = time.Now().UTC()
	if _, err := s.repo.CreateSocialPostApproval(ctx, tenantID, postID, ports.SocialPostApprovalInput{
		RequestedByUserID: post.OwnerUserID,
	}, "requested"); err != nil {
		return nil, err
	}
	if _, err := s.repo.UpdateSocialPost(ctx, post); err != nil {
		return nil, err
	}
	return s.GetSocialPost(ctx, tenantID, postID)
}

func (s *SocialService) ApproveSocialPost(ctx context.Context, tenantID, postID uuid.UUID, input ports.SocialPostApprovalInput) (*domain.SocialPost, error) {
	post, err := s.repo.GetSocialPost(ctx, tenantID, postID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	post.Status = domain.SocialPostStatusApproved
	post.ApprovalStatus = domain.SocialApprovalApproved
	post.PublishStatus = domain.SocialPublishReady
	reviewerID := input.ReviewerUserID
	if reviewerID == nil {
		reviewerID = input.ApprovedByUserID
	}
	post.ApprovedByUserID = reviewerID
	post.ApprovedAt = &now
	post.UpdatedAt = now
	if _, err := s.repo.CreateSocialPostApproval(ctx, tenantID, postID, ports.SocialPostApprovalInput{
		ReviewerUserID:   reviewerID,
		ApprovedByUserID: reviewerID,
		Comment:          input.Comment,
	}, "approved"); err != nil {
		return nil, err
	}
	if _, err := s.repo.UpdateSocialPost(ctx, post); err != nil {
		return nil, err
	}
	return s.GetSocialPost(ctx, tenantID, postID)
}

func (s *SocialService) ScheduleSocialPost(ctx context.Context, tenantID, postID uuid.UUID, scheduledAt time.Time) (*domain.SocialPost, error) {
	if scheduledAt.IsZero() {
		return nil, ErrInvalidInput
	}
	post, err := s.repo.GetSocialPost(ctx, tenantID, postID)
	if err != nil {
		return nil, err
	}
	post.ScheduledAt = &scheduledAt
	post.Status = domain.SocialPostStatusScheduled
	post.PublishStatus = domain.SocialPublishScheduled
	post.UpdatedAt = time.Now().UTC()
	updated, err := s.repo.UpdateSocialPost(ctx, post)
	if err != nil {
		return nil, err
	}
	updated.Channels, _ = s.repo.ListSocialPostChannels(ctx, tenantID, updated.ID)
	for _, channel := range updated.Channels {
		channel.ScheduledAt = &scheduledAt
		channel.Status = domain.SocialChannelScheduled
	}
	if err := s.repo.ReplaceSocialPostChannels(ctx, tenantID, updated); err != nil {
		return nil, err
	}
	return s.GetSocialPost(ctx, tenantID, updated.ID)
}

func (s *SocialService) RecordSocialPostChannelResult(ctx context.Context, tenantID, channelID uuid.UUID, input ports.SocialPostPublishResultInput) (*domain.SocialPostChannel, error) {
	return s.repo.UpdateSocialPostChannelResult(ctx, tenantID, channelID, input)
}

func (s *SocialService) ArchiveSocialPost(ctx context.Context, tenantID, postID uuid.UUID) error {
	return s.repo.ArchiveSocialPost(ctx, tenantID, postID)
}

func (s *SocialService) CreateSocialAsset(ctx context.Context, tenantID uuid.UUID, input ports.SocialAssetInput) (*domain.SocialAsset, error) {
	assetType := input.AssetType
	if assetType == "" {
		assetType = domain.SocialAssetExternalURL
	}
	source := strings.TrimSpace(input.Source)
	if source == "" {
		source = "external_url"
	}
	if tenantID == uuid.Nil || (input.ObjectID == nil && trimPtr(input.ObjectKey) == nil && trimPtr(input.ExternalURL) == nil) {
		return nil, ErrInvalidInput
	}
	now := time.Now().UTC()
	asset := &domain.SocialAsset{
		ID:              uuid.New(),
		TenantID:        tenantID,
		AssetType:       assetType,
		Source:          source,
		ObjectID:        input.ObjectID,
		ObjectKey:       trimPtr(input.ObjectKey),
		ExternalURL:     trimPtr(input.ExternalURL),
		Filename:        trimPtr(input.Filename),
		ContentType:     trimPtr(input.ContentType),
		SizeBytes:       input.SizeBytes,
		Width:           input.Width,
		Height:          input.Height,
		DurationMS:      input.DurationMS,
		AltText:         trimPtr(input.AltText),
		Caption:         trimPtr(input.Caption),
		Checksum:        trimPtr(input.Checksum),
		Metadata:        mapOrEmpty(input.Metadata),
		Status:          "ready",
		CreatedByUserID: input.CreatedByUserID,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	return s.repo.CreateSocialAsset(ctx, asset)
}

func (s *SocialService) ListSocialAssets(ctx context.Context, tenantID uuid.UUID, opt ports.SocialAssetListOptions) (*ports.ListResult[domain.SocialAsset], error) {
	normalizeListOptions(&opt.ListOptions)
	opt.AssetType = strings.TrimSpace(strings.ToLower(opt.AssetType))
	return s.repo.ListSocialAssets(ctx, tenantID, opt)
}

func socialAccountFromInput(tenantID, id uuid.UUID, existing *domain.SocialAccount, input ports.SocialAccountInput) (*domain.SocialAccount, error) {
	provider := input.Provider
	if provider == "" {
		provider = domain.SocialProviderOther
	}
	accountType := input.AccountType
	if accountType == "" {
		accountType = domain.SocialAccountTypeCompanyPage
	}
	handle := strings.TrimSpace(input.Handle)
	displayName := strings.TrimSpace(input.DisplayName)
	if tenantID == uuid.Nil || handle == "" || displayName == "" {
		return nil, ErrInvalidInput
	}
	connectionMode := strings.TrimSpace(input.ConnectionMode)
	if connectionMode == "" {
		connectionMode = "manual"
	}
	status := domain.SocialAccountStatusManual
	authStatus := domain.SocialAuthManual
	approvalStatus := domain.SocialAccountApprovalRequested
	if existing != nil && existing.Status != "" {
		status = existing.Status
		authStatus = existing.AuthStatus
		approvalStatus = existing.ApprovalStatus
	}
	now := time.Now().UTC()
	return &domain.SocialAccount{
		ID:                id,
		TenantID:          tenantID,
		Provider:          provider,
		AccountType:       accountType,
		ExternalAccountID: trimPtr(input.ExternalAccountID),
		Handle:            handle,
		DisplayName:       displayName,
		ProfileURL:        trimPtr(input.ProfileURL),
		Status:            status,
		AuthStatus:        authStatus,
		ApprovalStatus:    approvalStatus,
		ConnectionMode:    connectionMode,
		Capabilities:      input.Capabilities,
		Permissions:       input.Permissions,
		ConnectedByUserID: input.ConnectedByUserID,
		Metadata:          mapOrEmpty(input.Metadata),
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}

func socialPillarFromInput(tenantID, id uuid.UUID, input ports.SocialContentPillarInput) (*domain.SocialContentPillar, error) {
	name := strings.TrimSpace(input.Name)
	if tenantID == uuid.Nil || name == "" {
		return nil, ErrInvalidInput
	}
	now := time.Now().UTC()
	return &domain.SocialContentPillar{
		ID:          id,
		TenantID:    tenantID,
		Name:        name,
		Description: trimPtr(input.Description),
		Color:       trimPtr(input.Color),
		Status:      domain.RecordStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func socialPostFromInput(tenantID, id uuid.UUID, existing *domain.SocialPost, input ports.SocialPostInput) (*domain.SocialPost, error) {
	title := strings.TrimSpace(input.Title)
	body := strings.TrimSpace(input.Body)
	if tenantID == uuid.Nil || title == "" || body == "" {
		return nil, ErrInvalidInput
	}
	objective := strings.TrimSpace(input.Objective)
	if objective == "" {
		objective = "awareness"
	}
	status := domain.SocialPostStatusDraft
	approval := domain.SocialApprovalDraft
	publish := domain.SocialPublishNotReady
	if existing != nil {
		status = existing.Status
		approval = existing.ApprovalStatus
		publish = existing.PublishStatus
	}
	now := time.Now().UTC()
	post := &domain.SocialPost{
		ID:              id,
		TenantID:        tenantID,
		PillarID:        input.PillarID,
		ContentBriefID:  input.ContentBriefID,
		Title:           title,
		Body:            body,
		Objective:       objective,
		Status:          status,
		ApprovalStatus:  approval,
		PublishStatus:   publish,
		ScheduledAt:     input.ScheduledAt,
		OwnerUserID:     input.OwnerUserID,
		ComplianceNotes: trimPtr(input.ComplianceNotes),
		UTMSource:       trimPtr(input.UTMSource),
		UTMMedium:       trimPtr(input.UTMMedium),
		UTMCampaign:     trimPtr(input.UTMCampaign),
		Metadata:        mapOrEmpty(input.Metadata),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	for _, channel := range input.Channels {
		if channel.SocialAccountID == uuid.Nil {
			continue
		}
		post.Channels = append(post.Channels, &domain.SocialPostChannel{
			ID:              uuid.New(),
			TenantID:        tenantID,
			PostID:          id,
			SocialAccountID: channel.SocialAccountID,
			Status:          domain.SocialChannelDraft,
			ScheduledAt:     input.ScheduledAt,
			Metrics:         map[string]any{},
			CreatedAt:       now,
			UpdatedAt:       now,
		})
	}
	return post, nil
}

func socialContentBriefFromInput(tenantID, id uuid.UUID, existing *domain.SocialContentBrief, input ports.SocialContentBriefInput) (*domain.SocialContentBrief, error) {
	title := strings.TrimSpace(input.Title)
	topic := strings.TrimSpace(input.Topic)
	if tenantID == uuid.Nil || title == "" || topic == "" {
		return nil, ErrInvalidInput
	}
	objective := strings.TrimSpace(input.Objective)
	if objective == "" {
		objective = "awareness"
	}
	mode := input.CreationMode
	if mode == "" {
		mode = domain.SocialCreationManualUpload
	}
	format := input.ContentFormat
	if format == "" {
		format = domain.SocialPostFormatSingleImage
	}
	status := domain.SocialContentBriefReady
	if existing != nil {
		status = existing.Status
	}
	brandSnapshot := mapOrEmpty(input.BrandSnapshot)
	aiMasterPrompt := trimPtr(input.AIMasterPrompt)
	if aiMasterPrompt == nil && mode == domain.SocialCreationAIAssisted {
		aiMasterPrompt = stringPtr(buildSocialAIMasterPrompt(brandSnapshot))
	}
	aiTaskPrompt := trimPtr(input.AITaskPrompt)
	if aiTaskPrompt == nil && mode == domain.SocialCreationAIAssisted {
		aiTaskPrompt = stringPtr(buildSocialAITaskPrompt(input))
	}
	now := time.Now().UTC()
	return &domain.SocialContentBrief{
		ID:                id,
		TenantID:          tenantID,
		PillarID:          input.PillarID,
		CreatedByUserID:   input.CreatedByUserID,
		Title:             title,
		CampaignName:      trimPtr(input.CampaignName),
		Objective:         objective,
		CreationMode:      mode,
		ContentFormat:     format,
		Audience:          trimPtr(input.Audience),
		Offer:             trimPtr(input.Offer),
		Topic:             topic,
		KeyMessage:        trimPtr(input.KeyMessage),
		CTA:               trimPtr(input.CTA),
		CreativeDirection: trimPtr(input.CreativeDirection),
		VisualPrompt:      trimPtr(input.VisualPrompt),
		CopyPrompt:        trimPtr(input.CopyPrompt),
		BrandSnapshot:     brandSnapshot,
		AIMasterPrompt:    aiMasterPrompt,
		AITaskPrompt:      aiTaskPrompt,
		Status:            status,
		Metadata:          mapOrEmpty(input.Metadata),
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}

func applyBriefToPostInput(brief *domain.SocialContentBrief, input ports.SocialPostInput) ports.SocialPostInput {
	if input.ContentBriefID == nil {
		input.ContentBriefID = &brief.ID
	}
	if input.PillarID == nil {
		input.PillarID = brief.PillarID
	}
	if strings.TrimSpace(input.Title) == "" {
		input.Title = brief.Title
	}
	if strings.TrimSpace(input.Objective) == "" {
		input.Objective = brief.Objective
	}
	if strings.TrimSpace(input.Body) == "" {
		input.Body = fallbackBriefCopy(brief)
	}
	if input.Metadata == nil {
		input.Metadata = map[string]any{}
	}
	input.Metadata["content_brief_id"] = brief.ID.String()
	input.Metadata["creation_mode"] = string(brief.CreationMode)
	input.Metadata["content_format"] = string(brief.ContentFormat)
	if len(brief.BrandSnapshot) > 0 {
		input.Metadata["brand_snapshot"] = brief.BrandSnapshot
	}
	return input
}

func fallbackBriefCopy(brief *domain.SocialContentBrief) string {
	if brief.CopyPrompt != nil && strings.TrimSpace(*brief.CopyPrompt) != "" {
		return strings.TrimSpace(*brief.CopyPrompt)
	}
	if brief.KeyMessage != nil && strings.TrimSpace(*brief.KeyMessage) != "" {
		return strings.TrimSpace(*brief.KeyMessage)
	}
	if brief.CTA != nil && strings.TrimSpace(*brief.CTA) != "" {
		return strings.TrimSpace(brief.Topic + "\n\n" + *brief.CTA)
	}
	return brief.Topic
}

func buildSocialAIMasterPrompt(brand map[string]any) string {
	if len(brand) == 0 {
		return "Create social media content that follows the tenant brand profile, uses consistent tone, avoids unsupported claims, and produces platform-ready copy and visual direction."
	}
	return "Create social media content using the provided brand snapshot as non-negotiable context. Preserve brand colors, tone, audience, services, proof style, forbidden claims, and CTA preferences. Produce platform-ready copy and visual direction without inventing facts."
}

func buildSocialAITaskPrompt(input ports.SocialContentBriefInput) string {
	parts := []string{
		"Create a social content package.",
		"Topic: " + strings.TrimSpace(input.Topic),
		"Objective: " + strings.TrimSpace(input.Objective),
		"Format: " + string(input.ContentFormat),
	}
	if value := trimPtr(input.Audience); value != nil {
		parts = append(parts, "Audience: "+*value)
	}
	if value := trimPtr(input.Offer); value != nil {
		parts = append(parts, "Offer: "+*value)
	}
	if value := trimPtr(input.CreativeDirection); value != nil {
		parts = append(parts, "Creative direction: "+*value)
	}
	if value := trimPtr(input.CTA); value != nil {
		parts = append(parts, "CTA: "+*value)
	}
	return strings.Join(parts, "\n")
}

func normalizeSocialPostVariantInput(input ports.SocialPostVariantInput) ports.SocialPostVariantInput {
	input.CopyText = strings.TrimSpace(input.CopyText)
	if input.PostFormat == "" {
		input.PostFormat = domain.SocialPostFormatSingleImage
	}
	input.Headline = trimPtr(input.Headline)
	input.LinkURL = trimPtr(input.LinkURL)
	input.CTALabel = trimPtr(input.CTALabel)
	input.PlatformNotes = trimPtr(input.PlatformNotes)
	input.Metadata = mapOrEmpty(input.Metadata)
	return input
}

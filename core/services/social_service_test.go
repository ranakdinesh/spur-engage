package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func TestSocialServiceCreatesPostWithChannels(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := newSocialRepoStub()
	service := NewSocialService(repo)

	account, err := service.CreateSocialAccount(context.Background(), tenantID, ports.SocialAccountInput{
		Provider:    domain.SocialProviderLinkedIn,
		Handle:      "citual",
		DisplayName: "Citual",
	})
	if err != nil {
		t.Fatalf("create social account: %v", err)
	}
	account.ID = accountID
	repo.accounts[accountID] = account

	post, err := service.CreateSocialPost(context.Background(), tenantID, ports.SocialPostInput{
		Title: "Security automation launch",
		Body:  "Security, automation, and marketing should be planned together.",
		Channels: []ports.SocialPostChannelInput{
			{SocialAccountID: accountID},
		},
	})
	if err != nil {
		t.Fatalf("create social post: %v", err)
	}
	if post.Status != domain.SocialPostStatusDraft {
		t.Fatalf("expected draft status, got %s", post.Status)
	}
	if len(post.Channels) != 1 {
		t.Fatalf("expected 1 channel, got %d", len(post.Channels))
	}
	if post.Channels[0].Provider != domain.SocialProviderLinkedIn {
		t.Fatalf("expected provider from account, got %s", post.Channels[0].Provider)
	}
}

func TestSocialServiceCreatesPostWithPlatformVariants(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := newSocialRepoStub()
	repo.accounts[accountID] = &domain.SocialAccount{
		ID:          accountID,
		TenantID:    tenantID,
		Provider:    domain.SocialProviderLinkedIn,
		Handle:      "citual",
		DisplayName: "Citual",
		Status:      domain.SocialAccountStatusManual,
	}
	service := NewSocialService(repo)

	post, err := service.CreateSocialPost(context.Background(), tenantID, ports.SocialPostInput{
		Title: "Variant post",
		Body:  "Base copy",
		Channels: []ports.SocialPostChannelInput{
			{SocialAccountID: accountID},
		},
		Variants: []ports.SocialPostVariantInput{
			{
				Provider:   domain.SocialProviderLinkedIn,
				PostFormat: domain.SocialPostFormatDocument,
				CopyText:   "LinkedIn-specific copy",
			},
		},
	})
	if err != nil {
		t.Fatalf("create social post: %v", err)
	}
	if len(post.Variants) != 1 {
		t.Fatalf("expected 1 variant, got %d", len(post.Variants))
	}
	if post.Variants[0].CopyText != "LinkedIn-specific copy" {
		t.Fatalf("unexpected variant copy: %s", post.Variants[0].CopyText)
	}
}

func TestSocialServiceSchedulesPostAndChannels(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := newSocialRepoStub()
	repo.accounts[accountID] = &domain.SocialAccount{
		ID:          accountID,
		TenantID:    tenantID,
		Provider:    domain.SocialProviderInstagram,
		Handle:      "citual",
		DisplayName: "Citual",
		Status:      domain.SocialAccountStatusManual,
	}
	service := NewSocialService(repo)
	post, err := service.CreateSocialPost(context.Background(), tenantID, ports.SocialPostInput{
		Title: "Calendar post",
		Body:  "Planned content goes through approval and scheduling.",
		Channels: []ports.SocialPostChannelInput{
			{SocialAccountID: accountID},
		},
	})
	if err != nil {
		t.Fatalf("create social post: %v", err)
	}
	scheduledAt := time.Now().UTC().Add(2 * time.Hour).Truncate(time.Second)
	scheduled, err := service.ScheduleSocialPost(context.Background(), tenantID, post.ID, scheduledAt)
	if err != nil {
		t.Fatalf("schedule social post: %v", err)
	}
	if scheduled.Status != domain.SocialPostStatusScheduled {
		t.Fatalf("expected scheduled post, got %s", scheduled.Status)
	}
	if len(scheduled.Channels) != 1 || scheduled.Channels[0].Status != domain.SocialChannelScheduled {
		t.Fatalf("expected scheduled channel, got %#v", scheduled.Channels)
	}
}

func TestSocialServiceRecordsApprovalHistory(t *testing.T) {
	tenantID := uuid.New()
	ownerID := uuid.New()
	reviewerID := uuid.New()
	repo := newSocialRepoStub()
	service := NewSocialService(repo)

	post, err := service.CreateSocialPost(context.Background(), tenantID, ports.SocialPostInput{
		Title:       "Approval post",
		Body:        "Planned social work should leave a review trail.",
		OwnerUserID: &ownerID,
	})
	if err != nil {
		t.Fatalf("create social post: %v", err)
	}

	submitted, err := service.SubmitSocialPostForReview(context.Background(), tenantID, post.ID)
	if err != nil {
		t.Fatalf("submit social post: %v", err)
	}
	if submitted.Status != domain.SocialPostStatusReview || submitted.ApprovalStatus != domain.SocialApprovalPending {
		t.Fatalf("expected review/pending, got %s/%s", submitted.Status, submitted.ApprovalStatus)
	}
	if len(submitted.Approvals) != 1 || submitted.Approvals[0].Decision != "requested" {
		t.Fatalf("expected requested approval history, got %#v", submitted.Approvals)
	}
	if submitted.Approvals[0].RequestedByUserID == nil || *submitted.Approvals[0].RequestedByUserID != ownerID {
		t.Fatalf("expected owner as requester, got %#v", submitted.Approvals[0].RequestedByUserID)
	}

	approved, err := service.ApproveSocialPost(context.Background(), tenantID, post.ID, ports.SocialPostApprovalInput{
		ReviewerUserID: &reviewerID,
	})
	if err != nil {
		t.Fatalf("approve social post: %v", err)
	}
	if approved.Status != domain.SocialPostStatusApproved || approved.PublishStatus != domain.SocialPublishReady {
		t.Fatalf("expected approved/ready, got %s/%s", approved.Status, approved.PublishStatus)
	}
	if approved.ApprovedByUserID == nil || *approved.ApprovedByUserID != reviewerID {
		t.Fatalf("expected reviewer as approver, got %#v", approved.ApprovedByUserID)
	}
	if len(approved.Approvals) != 2 {
		t.Fatalf("expected 2 approval records, got %d", len(approved.Approvals))
	}
	if approved.Approvals[0].Decision != "approved" {
		t.Fatalf("expected latest approval first, got %#v", approved.Approvals)
	}
}

func TestSocialServiceCreatesContentPackageFromBrief(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := newSocialRepoStub()
	repo.accounts[accountID] = &domain.SocialAccount{
		ID:          accountID,
		TenantID:    tenantID,
		Provider:    domain.SocialProviderInstagram,
		Handle:      "citual",
		DisplayName: "Citual",
		Status:      domain.SocialAccountStatusManual,
	}
	service := NewSocialService(repo)

	brief, err := service.CreateSocialContentBrief(context.Background(), tenantID, ports.SocialContentBriefInput{
		Title:         "Veterinary monsoon skin campaign",
		Topic:         "Monsoon skin infections in pets",
		Objective:     "lead_generation",
		CreationMode:  domain.SocialCreationAIAssisted,
		ContentFormat: domain.SocialPostFormatSingleImage,
		BrandSnapshot: map[string]any{
			"brand_name": "Healthy Paws",
			"tone":       "warm and expert",
		},
	})
	if err != nil {
		t.Fatalf("create content brief: %v", err)
	}
	if brief.AIMasterPrompt == nil || brief.AITaskPrompt == nil {
		t.Fatalf("expected AI prompts to be prepared")
	}

	post, err := service.CreateSocialContentPackage(context.Background(), tenantID, ports.SocialContentPackageInput{
		BriefID: &brief.ID,
		Post: ports.SocialPostInput{
			Channels: []ports.SocialPostChannelInput{{SocialAccountID: accountID}},
		},
		GenerationMode: domain.SocialCreationAIAssisted,
	})
	if err != nil {
		t.Fatalf("create content package: %v", err)
	}
	if post.ContentBriefID == nil || *post.ContentBriefID != brief.ID {
		t.Fatalf("expected post linked to brief, got %#v", post.ContentBriefID)
	}
	if post.Title != brief.Title || post.Body == "" {
		t.Fatalf("expected brief to populate post, got title=%q body=%q", post.Title, post.Body)
	}
	if repo.briefs[brief.ID].ConvertedPostID == nil || *repo.briefs[brief.ID].ConvertedPostID != post.ID {
		t.Fatalf("expected brief converted to post, got %#v", repo.briefs[brief.ID].ConvertedPostID)
	}
}

type socialRepoStub struct {
	accounts   map[uuid.UUID]*domain.SocialAccount
	pillars    map[uuid.UUID]*domain.SocialContentPillar
	briefs     map[uuid.UUID]*domain.SocialContentBrief
	posts      map[uuid.UUID]*domain.SocialPost
	channels   map[uuid.UUID][]*domain.SocialPostChannel
	assets     map[uuid.UUID]*domain.SocialAsset
	postAssets map[uuid.UUID][]*domain.SocialPostAsset
	variants   map[uuid.UUID][]*domain.SocialPostVariant
	approvals  map[uuid.UUID][]*domain.SocialPostApproval
}

func newSocialRepoStub() *socialRepoStub {
	return &socialRepoStub{
		accounts:   map[uuid.UUID]*domain.SocialAccount{},
		pillars:    map[uuid.UUID]*domain.SocialContentPillar{},
		briefs:     map[uuid.UUID]*domain.SocialContentBrief{},
		posts:      map[uuid.UUID]*domain.SocialPost{},
		channels:   map[uuid.UUID][]*domain.SocialPostChannel{},
		assets:     map[uuid.UUID]*domain.SocialAsset{},
		postAssets: map[uuid.UUID][]*domain.SocialPostAsset{},
		variants:   map[uuid.UUID][]*domain.SocialPostVariant{},
		approvals:  map[uuid.UUID][]*domain.SocialPostApproval{},
	}
}

func (r *socialRepoStub) CreateSocialAccount(_ context.Context, account *domain.SocialAccount) (*domain.SocialAccount, error) {
	r.accounts[account.ID] = account
	return account, nil
}

func (r *socialRepoStub) GetSocialAccount(_ context.Context, _ uuid.UUID, accountID uuid.UUID) (*domain.SocialAccount, error) {
	account, ok := r.accounts[accountID]
	if !ok {
		return nil, errors.New("not found")
	}
	return account, nil
}

func (r *socialRepoStub) ListSocialAccounts(_ context.Context, _ uuid.UUID, opt ports.SocialAccountListOptions) (*ports.ListResult[domain.SocialAccount], error) {
	result := &ports.ListResult[domain.SocialAccount]{Limit: opt.Limit, Offset: opt.Offset}
	for _, account := range r.accounts {
		result.Data = append(result.Data, account)
	}
	result.Total = len(result.Data)
	return result, nil
}

func (r *socialRepoStub) UpdateSocialAccount(_ context.Context, account *domain.SocialAccount) (*domain.SocialAccount, error) {
	r.accounts[account.ID] = account
	return account, nil
}

func (r *socialRepoStub) ArchiveSocialAccount(_ context.Context, _ uuid.UUID, accountID uuid.UUID) error {
	delete(r.accounts, accountID)
	return nil
}

func (r *socialRepoStub) CreateSocialContentPillar(_ context.Context, pillar *domain.SocialContentPillar) (*domain.SocialContentPillar, error) {
	r.pillars[pillar.ID] = pillar
	return pillar, nil
}

func (r *socialRepoStub) GetSocialContentPillar(_ context.Context, _ uuid.UUID, pillarID uuid.UUID) (*domain.SocialContentPillar, error) {
	pillar, ok := r.pillars[pillarID]
	if !ok {
		return nil, errors.New("not found")
	}
	return pillar, nil
}

func (r *socialRepoStub) ListSocialContentPillars(_ context.Context, _ uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.SocialContentPillar], error) {
	result := &ports.ListResult[domain.SocialContentPillar]{Limit: opt.Limit, Offset: opt.Offset}
	for _, pillar := range r.pillars {
		result.Data = append(result.Data, pillar)
	}
	result.Total = len(result.Data)
	return result, nil
}

func (r *socialRepoStub) UpdateSocialContentPillar(_ context.Context, pillar *domain.SocialContentPillar) (*domain.SocialContentPillar, error) {
	r.pillars[pillar.ID] = pillar
	return pillar, nil
}

func (r *socialRepoStub) ArchiveSocialContentPillar(_ context.Context, _ uuid.UUID, pillarID uuid.UUID) error {
	delete(r.pillars, pillarID)
	return nil
}

func (r *socialRepoStub) CreateSocialContentBrief(_ context.Context, brief *domain.SocialContentBrief) (*domain.SocialContentBrief, error) {
	r.briefs[brief.ID] = brief
	return brief, nil
}

func (r *socialRepoStub) GetSocialContentBrief(_ context.Context, _ uuid.UUID, briefID uuid.UUID) (*domain.SocialContentBrief, error) {
	brief, ok := r.briefs[briefID]
	if !ok {
		return nil, errors.New("not found")
	}
	return brief, nil
}

func (r *socialRepoStub) ListSocialContentBriefs(_ context.Context, _ uuid.UUID, opt ports.SocialContentBriefListOptions) (*ports.ListResult[domain.SocialContentBrief], error) {
	result := &ports.ListResult[domain.SocialContentBrief]{Limit: opt.Limit, Offset: opt.Offset}
	for _, brief := range r.briefs {
		result.Data = append(result.Data, brief)
	}
	result.Total = len(result.Data)
	return result, nil
}

func (r *socialRepoStub) UpdateSocialContentBrief(_ context.Context, brief *domain.SocialContentBrief) (*domain.SocialContentBrief, error) {
	r.briefs[brief.ID] = brief
	return brief, nil
}

func (r *socialRepoStub) MarkSocialContentBriefConverted(_ context.Context, _ uuid.UUID, briefID, postID uuid.UUID) (*domain.SocialContentBrief, error) {
	brief, ok := r.briefs[briefID]
	if !ok {
		return nil, errors.New("not found")
	}
	brief.ConvertedPostID = &postID
	brief.Status = domain.SocialContentBriefConverted
	r.briefs[briefID] = brief
	return brief, nil
}

func (r *socialRepoStub) ArchiveSocialContentBrief(_ context.Context, _ uuid.UUID, briefID uuid.UUID) error {
	delete(r.briefs, briefID)
	return nil
}

func (r *socialRepoStub) CreateSocialPost(_ context.Context, post *domain.SocialPost) (*domain.SocialPost, error) {
	r.posts[post.ID] = post
	return post, nil
}

func (r *socialRepoStub) GetSocialPost(_ context.Context, _ uuid.UUID, postID uuid.UUID) (*domain.SocialPost, error) {
	post, ok := r.posts[postID]
	if !ok {
		return nil, errors.New("not found")
	}
	return post, nil
}

func (r *socialRepoStub) ListSocialPosts(_ context.Context, _ uuid.UUID, opt ports.SocialPostListOptions) (*ports.ListResult[domain.SocialPost], error) {
	result := &ports.ListResult[domain.SocialPost]{Limit: opt.Limit, Offset: opt.Offset}
	for _, post := range r.posts {
		result.Data = append(result.Data, post)
	}
	result.Total = len(result.Data)
	return result, nil
}

func (r *socialRepoStub) ListSocialPostsForCalendar(_ context.Context, _ uuid.UUID, opt ports.SocialCalendarOptions) (*ports.ListResult[domain.SocialPost], error) {
	result := &ports.ListResult[domain.SocialPost]{Limit: opt.Limit, Offset: opt.Offset}
	for _, post := range r.posts {
		result.Data = append(result.Data, post)
	}
	result.Total = len(result.Data)
	return result, nil
}

func (r *socialRepoStub) UpdateSocialPost(_ context.Context, post *domain.SocialPost) (*domain.SocialPost, error) {
	r.posts[post.ID] = post
	return post, nil
}

func (r *socialRepoStub) ArchiveSocialPost(_ context.Context, _ uuid.UUID, postID uuid.UUID) error {
	delete(r.posts, postID)
	return nil
}

func (r *socialRepoStub) ReplaceSocialPostChannels(_ context.Context, _ uuid.UUID, post *domain.SocialPost) error {
	channels := make([]*domain.SocialPostChannel, 0, len(post.Channels))
	for _, channel := range post.Channels {
		account, ok := r.accounts[channel.SocialAccountID]
		if !ok {
			return errors.New("account not found")
		}
		copy := *channel
		copy.Provider = account.Provider
		if copy.ID == uuid.Nil {
			copy.ID = uuid.New()
		}
		channels = append(channels, &copy)
	}
	r.channels[post.ID] = channels
	return nil
}

func (r *socialRepoStub) ListSocialPostChannels(_ context.Context, _ uuid.UUID, postID uuid.UUID) ([]*domain.SocialPostChannel, error) {
	return r.channels[postID], nil
}

func (r *socialRepoStub) UpdateSocialPostChannelResult(_ context.Context, _ uuid.UUID, channelID uuid.UUID, input ports.SocialPostPublishResultInput) (*domain.SocialPostChannel, error) {
	for _, channels := range r.channels {
		for _, channel := range channels {
			if channel.ID == channelID {
				channel.ProviderPostID = input.ProviderPostID
				channel.PublishedURL = input.PublishedURL
				channel.ErrorMessage = input.ErrorMessage
				if input.ErrorMessage != nil {
					channel.Status = domain.SocialChannelFailed
				} else {
					channel.Status = domain.SocialChannelPublished
				}
				return channel, nil
			}
		}
	}
	return nil, errors.New("not found")
}

func (r *socialRepoStub) CreateSocialAsset(_ context.Context, asset *domain.SocialAsset) (*domain.SocialAsset, error) {
	r.assets[asset.ID] = asset
	return asset, nil
}

func (r *socialRepoStub) ListSocialAssets(_ context.Context, _ uuid.UUID, opt ports.SocialAssetListOptions) (*ports.ListResult[domain.SocialAsset], error) {
	result := &ports.ListResult[domain.SocialAsset]{Limit: opt.Limit, Offset: opt.Offset}
	for _, asset := range r.assets {
		result.Data = append(result.Data, asset)
	}
	result.Total = len(result.Data)
	return result, nil
}

func (r *socialRepoStub) AttachSocialPostAsset(_ context.Context, _ uuid.UUID, postID uuid.UUID, input ports.SocialPostAssetInput) (*domain.SocialPostAsset, error) {
	item := &domain.SocialPostAsset{
		ID:        uuid.New(),
		PostID:    postID,
		AssetID:   input.AssetID,
		VariantID: input.VariantID,
		Usage:     input.Usage,
		SortOrder: input.SortOrder,
		Metadata:  input.Metadata,
	}
	r.postAssets[postID] = append(r.postAssets[postID], item)
	return item, nil
}

func (r *socialRepoStub) ListSocialPostAssets(_ context.Context, _ uuid.UUID, postID uuid.UUID) ([]*domain.SocialPostAsset, error) {
	return r.postAssets[postID], nil
}

func (r *socialRepoStub) UpsertSocialPostVariant(_ context.Context, tenantID uuid.UUID, postID uuid.UUID, input ports.SocialPostVariantInput) (*domain.SocialPostVariant, error) {
	variant := &domain.SocialPostVariant{
		ID:         uuid.New(),
		TenantID:   tenantID,
		PostID:     postID,
		Provider:   input.Provider,
		PostFormat: input.PostFormat,
		CopyText:   input.CopyText,
		Metadata:   input.Metadata,
	}
	r.variants[postID] = append(r.variants[postID], variant)
	return variant, nil
}

func (r *socialRepoStub) ListSocialPostVariants(_ context.Context, _ uuid.UUID, postID uuid.UUID) ([]*domain.SocialPostVariant, error) {
	return r.variants[postID], nil
}

func (r *socialRepoStub) CreateSocialPostApproval(_ context.Context, tenantID, postID uuid.UUID, input ports.SocialPostApprovalInput, decision string) (*domain.SocialPostApproval, error) {
	reviewerID := input.ReviewerUserID
	if reviewerID == nil {
		reviewerID = input.ApprovedByUserID
	}
	approval := &domain.SocialPostApproval{
		ID:                uuid.New(),
		TenantID:          tenantID,
		PostID:            postID,
		RequestedByUserID: input.RequestedByUserID,
		ReviewerUserID:    reviewerID,
		Decision:          decision,
		Comment:           input.Comment,
		CreatedAt:         time.Now().UTC(),
	}
	r.approvals[postID] = append([]*domain.SocialPostApproval{approval}, r.approvals[postID]...)
	return approval, nil
}

func (r *socialRepoStub) ListSocialPostApprovals(_ context.Context, _ uuid.UUID, postID uuid.UUID) ([]*domain.SocialPostApproval, error) {
	return r.approvals[postID], nil
}

package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func (s *Store) CreateSocialAccount(ctx context.Context, account *domain.SocialAccount) (*domain.SocialAccount, error) {
	row, err := s.queries.CreateSocialAccount(ctx, sqlc.CreateSocialAccountParams{
		ID:                account.ID,
		TenantID:          account.TenantID,
		Provider:          string(account.Provider),
		Handle:            account.Handle,
		DisplayName:       account.DisplayName,
		ProfileUrl:        account.ProfileURL,
		Status:            string(account.Status),
		ConnectionMode:    account.ConnectionMode,
		Capabilities:      account.Capabilities,
		Metadata:          rawJSON(account.Metadata),
		AccountType:       string(account.AccountType),
		ExternalAccountID: account.ExternalAccountID,
		AuthStatus:        string(account.AuthStatus),
		ApprovalStatus:    string(account.ApprovalStatus),
		ConnectedByUserID: uuidToPg(account.ConnectedByUserID),
		ApprovedByUserID:  uuidToPg(account.ApprovedByUserID),
		AuthExpiresAt:     timeToPgTimestamptz(account.AuthExpiresAt),
		Permissions:       account.Permissions,
	})
	if err != nil {
		return nil, err
	}
	return mapSocialAccount(row), nil
}

func (s *Store) GetSocialAccount(ctx context.Context, tenantID, accountID uuid.UUID) (*domain.SocialAccount, error) {
	row, err := s.queries.GetSocialAccount(ctx, sqlc.GetSocialAccountParams{TenantID: tenantID, ID: accountID})
	if err != nil {
		return nil, err
	}
	return mapSocialAccount(row), nil
}

func (s *Store) ListSocialAccounts(ctx context.Context, tenantID uuid.UUID, opt ports.SocialAccountListOptions) (*ports.ListResult[domain.SocialAccount], error) {
	rows, err := s.queries.ListSocialAccounts(ctx, sqlc.ListSocialAccountsParams{
		TenantID:    tenantID,
		Provider:    strings.ToLower(strings.TrimSpace(opt.Provider)),
		Search:      searchPattern(opt.Search),
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.SocialAccount]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		account, total := mapSocialAccountListRow(row)
		result.Data = append(result.Data, account)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateSocialAccount(ctx context.Context, account *domain.SocialAccount) (*domain.SocialAccount, error) {
	row, err := s.queries.UpdateSocialAccount(ctx, sqlc.UpdateSocialAccountParams{
		TenantID:       account.TenantID,
		ID:             account.ID,
		Provider:       string(account.Provider),
		Handle:         account.Handle,
		DisplayName:    account.DisplayName,
		ProfileUrl:     account.ProfileURL,
		Status:         string(account.Status),
		ConnectionMode: account.ConnectionMode,
		Capabilities:   account.Capabilities,
		Metadata:       rawJSON(account.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialAccount(row), nil
}

func (s *Store) ArchiveSocialAccount(ctx context.Context, tenantID, accountID uuid.UUID) error {
	rows, err := s.queries.ArchiveSocialAccount(ctx, sqlc.ArchiveSocialAccountParams{TenantID: tenantID, ID: accountID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Store) CreateSocialContentPillar(ctx context.Context, pillar *domain.SocialContentPillar) (*domain.SocialContentPillar, error) {
	row, err := s.queries.CreateSocialContentPillar(ctx, sqlc.CreateSocialContentPillarParams{
		ID:          pillar.ID,
		TenantID:    pillar.TenantID,
		Name:        pillar.Name,
		Description: pillar.Description,
		Color:       pillar.Color,
		Status:      string(pillar.Status),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialContentPillar(row), nil
}

func (s *Store) GetSocialContentPillar(ctx context.Context, tenantID, pillarID uuid.UUID) (*domain.SocialContentPillar, error) {
	row, err := s.queries.GetSocialContentPillar(ctx, sqlc.GetSocialContentPillarParams{TenantID: tenantID, ID: pillarID})
	if err != nil {
		return nil, err
	}
	return mapSocialContentPillar(row), nil
}

func (s *Store) ListSocialContentPillars(ctx context.Context, tenantID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.SocialContentPillar], error) {
	rows, err := s.queries.ListSocialContentPillars(ctx, sqlc.ListSocialContentPillarsParams{
		TenantID:    tenantID,
		Search:      searchPattern(opt.Search),
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.SocialContentPillar]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		pillar, total := mapSocialContentPillarListRow(row)
		result.Data = append(result.Data, pillar)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateSocialContentPillar(ctx context.Context, pillar *domain.SocialContentPillar) (*domain.SocialContentPillar, error) {
	row, err := s.queries.UpdateSocialContentPillar(ctx, sqlc.UpdateSocialContentPillarParams{
		TenantID:    pillar.TenantID,
		ID:          pillar.ID,
		Name:        pillar.Name,
		Description: pillar.Description,
		Color:       pillar.Color,
		Status:      string(pillar.Status),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialContentPillar(row), nil
}

func (s *Store) ArchiveSocialContentPillar(ctx context.Context, tenantID, pillarID uuid.UUID) error {
	rows, err := s.queries.ArchiveSocialContentPillar(ctx, sqlc.ArchiveSocialContentPillarParams{TenantID: tenantID, ID: pillarID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Store) CreateSocialPost(ctx context.Context, post *domain.SocialPost) (*domain.SocialPost, error) {
	row, err := s.queries.CreateSocialPost(ctx, sqlc.CreateSocialPostParams{
		ID:              post.ID,
		TenantID:        post.TenantID,
		PillarID:        uuidToPg(post.PillarID),
		ContentBriefID:  uuidToPg(post.ContentBriefID),
		Title:           post.Title,
		Body:            post.Body,
		Objective:       post.Objective,
		Status:          string(post.Status),
		ApprovalStatus:  string(post.ApprovalStatus),
		PublishStatus:   string(post.PublishStatus),
		ScheduledAt:     timeToPgTimestamptz(post.ScheduledAt),
		OwnerUserID:     uuidToPg(post.OwnerUserID),
		ComplianceNotes: post.ComplianceNotes,
		UtmSource:       post.UTMSource,
		UtmMedium:       post.UTMMedium,
		UtmCampaign:     post.UTMCampaign,
		Metadata:        rawJSON(post.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialPostCreateRow(row), nil
}

func (s *Store) GetSocialPost(ctx context.Context, tenantID, postID uuid.UUID) (*domain.SocialPost, error) {
	row, err := s.queries.GetSocialPost(ctx, sqlc.GetSocialPostParams{TenantID: tenantID, ID: postID})
	if err != nil {
		return nil, err
	}
	return mapSocialPostGetRow(row), nil
}

func (s *Store) ListSocialPosts(ctx context.Context, tenantID uuid.UUID, opt ports.SocialPostListOptions) (*ports.ListResult[domain.SocialPost], error) {
	rows, err := s.queries.ListSocialPosts(ctx, sqlc.ListSocialPostsParams{
		TenantID:    tenantID,
		Status:      strings.ToLower(strings.TrimSpace(opt.Status)),
		Search:      searchPattern(opt.Search),
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.SocialPost]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		post, total := mapSocialPostListRow(row)
		result.Data = append(result.Data, post)
		result.Total = total
	}
	return result, nil
}

func (s *Store) ListSocialPostsForCalendar(ctx context.Context, tenantID uuid.UUID, opt ports.SocialCalendarOptions) (*ports.ListResult[domain.SocialPost], error) {
	rows, err := s.queries.ListSocialPostsForCalendar(ctx, sqlc.ListSocialPostsForCalendarParams{
		TenantID:    tenantID,
		StartAt:     pgtype.Timestamptz{Time: opt.StartAt, Valid: true},
		EndAt:       pgtype.Timestamptz{Time: opt.EndAt, Valid: true},
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.SocialPost]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		post, total := mapSocialPostCalendarRow(row)
		result.Data = append(result.Data, post)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateSocialPost(ctx context.Context, post *domain.SocialPost) (*domain.SocialPost, error) {
	row, err := s.queries.UpdateSocialPost(ctx, sqlc.UpdateSocialPostParams{
		TenantID:         post.TenantID,
		ID:               post.ID,
		PillarID:         uuidToPg(post.PillarID),
		ContentBriefID:   uuidToPg(post.ContentBriefID),
		Title:            post.Title,
		Body:             post.Body,
		Objective:        post.Objective,
		Status:           string(post.Status),
		ApprovalStatus:   string(post.ApprovalStatus),
		PublishStatus:    string(post.PublishStatus),
		ScheduledAt:      timeToPgTimestamptz(post.ScheduledAt),
		PublishedAt:      timeToPgTimestamptz(post.PublishedAt),
		PublishedUrl:     post.PublishedURL,
		OwnerUserID:      uuidToPg(post.OwnerUserID),
		ApprovedByUserID: uuidToPg(post.ApprovedByUserID),
		ApprovedAt:       timeToPgTimestamptz(post.ApprovedAt),
		ComplianceNotes:  post.ComplianceNotes,
		UtmSource:        post.UTMSource,
		UtmMedium:        post.UTMMedium,
		UtmCampaign:      post.UTMCampaign,
		Metadata:         rawJSON(post.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialPostUpdateRow(row), nil
}

func (s *Store) ArchiveSocialPost(ctx context.Context, tenantID, postID uuid.UUID) error {
	rows, err := s.queries.ArchiveSocialPost(ctx, sqlc.ArchiveSocialPostParams{TenantID: tenantID, ID: postID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Store) ReplaceSocialPostChannels(ctx context.Context, tenantID uuid.UUID, post *domain.SocialPost) error {
	keepIDs := make([]uuid.UUID, 0, len(post.Channels))
	for _, channel := range post.Channels {
		account, err := s.queries.GetSocialAccount(ctx, sqlc.GetSocialAccountParams{TenantID: tenantID, ID: channel.SocialAccountID})
		if err != nil {
			return err
		}
		channel.TenantID = tenantID
		channel.PostID = post.ID
		channel.Provider = domain.SocialProvider(account.Provider)
		if channel.ID == uuid.Nil {
			channel.ID = uuid.New()
		}
		row, err := s.queries.UpsertSocialPostChannel(ctx, sqlc.UpsertSocialPostChannelParams{
			ID:              channel.ID,
			TenantID:        tenantID,
			PostID:          post.ID,
			SocialAccountID: channel.SocialAccountID,
			Provider:        account.Provider,
			Status:          string(channel.Status),
			ScheduledAt:     timeToPgTimestamptz(channel.ScheduledAt),
			Metrics:         rawJSON(channel.Metrics),
		})
		if err != nil {
			return err
		}
		keepIDs = append(keepIDs, row.ID)
	}
	return s.queries.DeleteSocialPostChannelsExcept(ctx, sqlc.DeleteSocialPostChannelsExceptParams{
		TenantID: tenantID,
		PostID:   post.ID,
		Column3:  keepIDs,
	})
}

func (s *Store) ListSocialPostChannels(ctx context.Context, tenantID, postID uuid.UUID) ([]*domain.SocialPostChannel, error) {
	rows, err := s.queries.ListSocialPostChannels(ctx, sqlc.ListSocialPostChannelsParams{TenantID: tenantID, PostID: postID})
	if err != nil {
		return nil, err
	}
	channels := make([]*domain.SocialPostChannel, 0, len(rows))
	for _, row := range rows {
		channels = append(channels, mapSocialPostChannel(row))
	}
	return channels, nil
}

func (s *Store) UpdateSocialPostChannelResult(ctx context.Context, tenantID, channelID uuid.UUID, input ports.SocialPostPublishResultInput) (*domain.SocialPostChannel, error) {
	status := domain.SocialChannelPublished
	var publishedAt *time.Time
	if input.PublishedAt != nil {
		publishedAt = input.PublishedAt
	}
	if input.ErrorMessage != nil && strings.TrimSpace(*input.ErrorMessage) != "" {
		status = domain.SocialChannelFailed
	} else if publishedAt == nil {
		now := time.Now().UTC()
		publishedAt = &now
	}
	var lastMetricsAt pgtype.Timestamptz
	if len(input.Metrics) > 0 {
		lastMetricsAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	}
	row, err := s.queries.UpdateSocialPostChannelResult(ctx, sqlc.UpdateSocialPostChannelResultParams{
		TenantID:       tenantID,
		ID:             channelID,
		Status:         string(status),
		ProviderPostID: trimStringPtr(input.ProviderPostID),
		PublishedUrl:   trimStringPtr(input.PublishedURL),
		PublishedAt:    timeToPgTimestamptz(publishedAt),
		Metrics:        rawJSON(input.Metrics),
		LastMetricsAt:  lastMetricsAt,
		ErrorMessage:   trimStringPtr(input.ErrorMessage),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialPostChannel(row), nil
}

func searchPattern(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return ""
	}
	return "%" + value + "%"
}

func trimStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

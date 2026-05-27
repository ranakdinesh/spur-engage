package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func (s *Store) CreateSocialContentBrief(ctx context.Context, brief *domain.SocialContentBrief) (*domain.SocialContentBrief, error) {
	row, err := s.queries.CreateSocialContentBrief(ctx, sqlc.CreateSocialContentBriefParams{
		ID:                brief.ID,
		TenantID:          brief.TenantID,
		PillarID:          uuidToPg(brief.PillarID),
		CreatedByUserID:   uuidToPg(brief.CreatedByUserID),
		Title:             brief.Title,
		CampaignName:      brief.CampaignName,
		Objective:         brief.Objective,
		CreationMode:      string(brief.CreationMode),
		ContentFormat:     string(brief.ContentFormat),
		Audience:          brief.Audience,
		Offer:             brief.Offer,
		Topic:             brief.Topic,
		KeyMessage:        brief.KeyMessage,
		Cta:               brief.CTA,
		CreativeDirection: brief.CreativeDirection,
		VisualPrompt:      brief.VisualPrompt,
		CopyPrompt:        brief.CopyPrompt,
		BrandSnapshot:     rawJSON(brief.BrandSnapshot),
		AiMasterPrompt:    brief.AIMasterPrompt,
		AiTaskPrompt:      brief.AITaskPrompt,
		Status:            string(brief.Status),
		Metadata:          rawJSON(brief.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialContentBrief(row), nil
}

func (s *Store) GetSocialContentBrief(ctx context.Context, tenantID, briefID uuid.UUID) (*domain.SocialContentBrief, error) {
	row, err := s.queries.GetSocialContentBrief(ctx, sqlc.GetSocialContentBriefParams{TenantID: tenantID, ID: briefID})
	if err != nil {
		return nil, err
	}
	return mapSocialContentBrief(row), nil
}

func (s *Store) ListSocialContentBriefs(ctx context.Context, tenantID uuid.UUID, opt ports.SocialContentBriefListOptions) (*ports.ListResult[domain.SocialContentBrief], error) {
	rows, err := s.queries.ListSocialContentBriefs(ctx, sqlc.ListSocialContentBriefsParams{
		TenantID:    tenantID,
		Status:      strings.ToLower(strings.TrimSpace(opt.Status)),
		Search:      searchPattern(opt.Search),
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.SocialContentBrief]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		brief, total := mapSocialContentBriefListRow(row)
		result.Data = append(result.Data, brief)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateSocialContentBrief(ctx context.Context, brief *domain.SocialContentBrief) (*domain.SocialContentBrief, error) {
	row, err := s.queries.UpdateSocialContentBrief(ctx, sqlc.UpdateSocialContentBriefParams{
		TenantID:          brief.TenantID,
		ID:                brief.ID,
		PillarID:          uuidToPg(brief.PillarID),
		CreatedByUserID:   uuidToPg(brief.CreatedByUserID),
		Title:             brief.Title,
		CampaignName:      brief.CampaignName,
		Objective:         brief.Objective,
		CreationMode:      string(brief.CreationMode),
		ContentFormat:     string(brief.ContentFormat),
		Audience:          brief.Audience,
		Offer:             brief.Offer,
		Topic:             brief.Topic,
		KeyMessage:        brief.KeyMessage,
		Cta:               brief.CTA,
		CreativeDirection: brief.CreativeDirection,
		VisualPrompt:      brief.VisualPrompt,
		CopyPrompt:        brief.CopyPrompt,
		BrandSnapshot:     rawJSON(brief.BrandSnapshot),
		AiMasterPrompt:    brief.AIMasterPrompt,
		AiTaskPrompt:      brief.AITaskPrompt,
		Status:            string(brief.Status),
		Metadata:          rawJSON(brief.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialContentBrief(row), nil
}

func (s *Store) MarkSocialContentBriefConverted(ctx context.Context, tenantID, briefID, postID uuid.UUID) (*domain.SocialContentBrief, error) {
	row, err := s.queries.MarkSocialContentBriefConverted(ctx, sqlc.MarkSocialContentBriefConvertedParams{
		TenantID:        tenantID,
		ID:              briefID,
		ConvertedPostID: uuidToPg(&postID),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialContentBrief(row), nil
}

func (s *Store) ArchiveSocialContentBrief(ctx context.Context, tenantID, briefID uuid.UUID) error {
	rows, err := s.queries.ArchiveSocialContentBrief(ctx, sqlc.ArchiveSocialContentBriefParams{TenantID: tenantID, ID: briefID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func (s *Store) CreateSocialAsset(ctx context.Context, asset *domain.SocialAsset) (*domain.SocialAsset, error) {
	row, err := s.queries.CreateSocialAsset(ctx, sqlc.CreateSocialAssetParams{
		ID:              asset.ID,
		TenantID:        asset.TenantID,
		AssetType:       string(asset.AssetType),
		Source:          asset.Source,
		ObjectID:        uuidToPg(asset.ObjectID),
		ObjectKey:       asset.ObjectKey,
		ExternalUrl:     asset.ExternalURL,
		Filename:        asset.Filename,
		ContentType:     asset.ContentType,
		SizeBytes:       asset.SizeBytes,
		Width:           intToInt32Ptr(asset.Width),
		Height:          intToInt32Ptr(asset.Height),
		DurationMs:      intToInt32Ptr(asset.DurationMS),
		AltText:         asset.AltText,
		Caption:         asset.Caption,
		Checksum:        asset.Checksum,
		Metadata:        rawJSON(asset.Metadata),
		Status:          asset.Status,
		CreatedByUserID: uuidToPg(asset.CreatedByUserID),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialAsset(row), nil
}

func (s *Store) ListSocialAssets(ctx context.Context, tenantID uuid.UUID, opt ports.SocialAssetListOptions) (*ports.ListResult[domain.SocialAsset], error) {
	rows, err := s.queries.ListSocialAssets(ctx, sqlc.ListSocialAssetsParams{
		TenantID:    tenantID,
		AssetType:   opt.AssetType,
		Search:      searchPattern(opt.Search),
		LimitCount:  int32(opt.Limit),
		OffsetCount: int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.SocialAsset]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		asset, total := mapSocialAssetListRow(row)
		result.Data = append(result.Data, asset)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpsertSocialPostVariant(ctx context.Context, tenantID uuid.UUID, postID uuid.UUID, input ports.SocialPostVariantInput) (*domain.SocialPostVariant, error) {
	postFormat := input.PostFormat
	if postFormat == "" {
		postFormat = domain.SocialPostFormatSingleImage
	}
	row, err := s.queries.CreateSocialPostVariant(ctx, sqlc.CreateSocialPostVariantParams{
		ID:               uuid.New(),
		TenantID:         tenantID,
		PostID:           postID,
		Provider:         string(input.Provider),
		PostFormat:       string(postFormat),
		CopyText:         input.CopyText,
		Headline:         trimStringPtr(input.Headline),
		LinkUrl:          trimStringPtr(input.LinkURL),
		CtaLabel:         trimStringPtr(input.CTALabel),
		Hashtags:         input.Hashtags,
		PlatformNotes:    trimStringPtr(input.PlatformNotes),
		ValidationStatus: string(domain.SocialValidationNotChecked),
		ValidationErrors: []byte(`[]`),
		Metadata:         rawJSON(input.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialPostVariant(row), nil
}

func (s *Store) ListSocialPostVariants(ctx context.Context, tenantID, postID uuid.UUID) ([]*domain.SocialPostVariant, error) {
	rows, err := s.queries.ListSocialPostVariants(ctx, sqlc.ListSocialPostVariantsParams{TenantID: tenantID, PostID: postID})
	if err != nil {
		return nil, err
	}
	variants := make([]*domain.SocialPostVariant, 0, len(rows))
	for _, row := range rows {
		variants = append(variants, mapSocialPostVariant(row))
	}
	return variants, nil
}

func (s *Store) AttachSocialPostAsset(ctx context.Context, tenantID uuid.UUID, postID uuid.UUID, input ports.SocialPostAssetInput) (*domain.SocialPostAsset, error) {
	usage := input.Usage
	if usage == "" {
		usage = "primary"
	}
	row, err := s.queries.AttachSocialPostAsset(ctx, sqlc.AttachSocialPostAssetParams{
		ID:        uuid.New(),
		TenantID:  tenantID,
		PostID:    postID,
		VariantID: uuidToPg(input.VariantID),
		AssetID:   input.AssetID,
		Usage:     usage,
		SortOrder: int32(input.SortOrder),
		Metadata:  rawJSON(input.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialPostAsset(row), nil
}

func (s *Store) ListSocialPostAssets(ctx context.Context, tenantID, postID uuid.UUID) ([]*domain.SocialPostAsset, error) {
	rows, err := s.queries.ListSocialPostAssets(ctx, sqlc.ListSocialPostAssetsParams{TenantID: tenantID, PostID: postID})
	if err != nil {
		return nil, err
	}
	items := make([]*domain.SocialPostAsset, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapSocialPostAssetListRow(row))
	}
	return items, nil
}

func (s *Store) CreateSocialPostApproval(ctx context.Context, tenantID, postID uuid.UUID, input ports.SocialPostApprovalInput, decision string) (*domain.SocialPostApproval, error) {
	reviewerID := input.ReviewerUserID
	if reviewerID == nil {
		reviewerID = input.ApprovedByUserID
	}
	row, err := s.queries.CreateSocialPostApproval(ctx, sqlc.CreateSocialPostApprovalParams{
		ID:                uuid.New(),
		TenantID:          tenantID,
		PostID:            postID,
		RequestedByUserID: uuidToPg(input.RequestedByUserID),
		ReviewerUserID:    uuidToPg(reviewerID),
		Decision:          decision,
		Comment:           trimStringPtr(input.Comment),
	})
	if err != nil {
		return nil, err
	}
	return mapSocialPostApproval(row), nil
}

func (s *Store) ListSocialPostApprovals(ctx context.Context, tenantID, postID uuid.UUID) ([]*domain.SocialPostApproval, error) {
	rows, err := s.queries.ListSocialPostApprovals(ctx, sqlc.ListSocialPostApprovalsParams{TenantID: tenantID, PostID: postID})
	if err != nil {
		return nil, err
	}
	approvals := make([]*domain.SocialPostApproval, 0, len(rows))
	for _, row := range rows {
		approvals = append(approvals, mapSocialPostApproval(row))
	}
	return approvals, nil
}

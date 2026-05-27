package postgres

import (
	"encoding/json"

	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
)

func mapSocialAccount(row sqlc.EngageSocialAccounts) *domain.SocialAccount {
	account := &domain.SocialAccount{
		ID:                row.ID,
		TenantID:          row.TenantID,
		Provider:          domain.SocialProvider(row.Provider),
		AccountType:       domain.SocialAccountType(row.AccountType),
		ExternalAccountID: row.ExternalAccountID,
		Handle:            row.Handle,
		DisplayName:       row.DisplayName,
		ProfileURL:        row.ProfileUrl,
		Status:            domain.SocialAccountStatus(row.Status),
		AuthStatus:        domain.SocialAuthStatus(row.AuthStatus),
		ApprovalStatus:    domain.SocialAccountApprovalStatus(row.ApprovalStatus),
		ConnectionMode:    row.ConnectionMode,
		Capabilities:      row.Capabilities,
		Permissions:       row.Permissions,
		ConnectedByUserID: pgToUUID(row.ConnectedByUserID),
		ApprovedByUserID:  pgToUUID(row.ApprovedByUserID),
		AuthExpiresAt:     pgToTime(row.AuthExpiresAt),
		LastSyncedAt:      pgToTime(row.LastSyncedAt),
		ArchivedAt:        pgToTime(row.ArchivedAt),
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
	_ = json.Unmarshal(row.Metadata, &account.Metadata)
	return account
}

func mapSocialAccountListRow(row sqlc.ListSocialAccountsRow) (*domain.SocialAccount, int) {
	account := mapSocialAccount(sqlc.EngageSocialAccounts{
		ID:                row.ID,
		TenantID:          row.TenantID,
		Provider:          row.Provider,
		Handle:            row.Handle,
		DisplayName:       row.DisplayName,
		ProfileUrl:        row.ProfileUrl,
		Status:            row.Status,
		ConnectionMode:    row.ConnectionMode,
		Capabilities:      row.Capabilities,
		Metadata:          row.Metadata,
		LastSyncedAt:      row.LastSyncedAt,
		ArchivedAt:        row.ArchivedAt,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
		AccountType:       row.AccountType,
		ExternalAccountID: row.ExternalAccountID,
		AuthStatus:        row.AuthStatus,
		ApprovalStatus:    row.ApprovalStatus,
		ConnectedByUserID: row.ConnectedByUserID,
		ApprovedByUserID:  row.ApprovedByUserID,
		AuthExpiresAt:     row.AuthExpiresAt,
		Permissions:       row.Permissions,
	})
	return account, int(row.TotalCount)
}

func mapSocialContentPillar(row sqlc.EngageSocialContentPillars) *domain.SocialContentPillar {
	return &domain.SocialContentPillar{
		ID:          row.ID,
		TenantID:    row.TenantID,
		Name:        row.Name,
		Description: row.Description,
		Color:       row.Color,
		Status:      domain.RecordStatus(row.Status),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func mapSocialContentPillarListRow(row sqlc.ListSocialContentPillarsRow) (*domain.SocialContentPillar, int) {
	pillar := mapSocialContentPillar(sqlc.EngageSocialContentPillars{
		ID:          row.ID,
		TenantID:    row.TenantID,
		Name:        row.Name,
		Description: row.Description,
		Color:       row.Color,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	})
	return pillar, int(row.TotalCount)
}

func mapSocialPost(row sqlc.EngageSocialPosts) *domain.SocialPost {
	post := &domain.SocialPost{
		ID:               row.ID,
		TenantID:         row.TenantID,
		PillarID:         pgToUUID(row.PillarID),
		ContentBriefID:   pgToUUID(row.ContentBriefID),
		Title:            row.Title,
		Body:             row.Body,
		Objective:        row.Objective,
		Status:           domain.SocialPostStatus(row.Status),
		ApprovalStatus:   domain.SocialApprovalStatus(row.ApprovalStatus),
		PublishStatus:    domain.SocialPublishStatus(row.PublishStatus),
		ScheduledAt:      pgToTime(row.ScheduledAt),
		PublishedAt:      pgToTime(row.PublishedAt),
		PublishedURL:     row.PublishedUrl,
		OwnerUserID:      pgToUUID(row.OwnerUserID),
		ApprovedByUserID: pgToUUID(row.ApprovedByUserID),
		ApprovedAt:       pgToTime(row.ApprovedAt),
		ComplianceNotes:  row.ComplianceNotes,
		UTMSource:        row.UtmSource,
		UTMMedium:        row.UtmMedium,
		UTMCampaign:      row.UtmCampaign,
		ArchivedAt:       pgToTime(row.ArchivedAt),
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
	_ = json.Unmarshal(row.Metadata, &post.Metadata)
	return post
}

func mapSocialPostCreateRow(row sqlc.CreateSocialPostRow) *domain.SocialPost {
	return mapSocialPost(sqlc.EngageSocialPosts{
		ID:               row.ID,
		TenantID:         row.TenantID,
		PillarID:         row.PillarID,
		ContentBriefID:   row.ContentBriefID,
		Title:            row.Title,
		Body:             row.Body,
		Objective:        row.Objective,
		Status:           row.Status,
		ApprovalStatus:   row.ApprovalStatus,
		PublishStatus:    row.PublishStatus,
		ScheduledAt:      row.ScheduledAt,
		PublishedAt:      row.PublishedAt,
		PublishedUrl:     row.PublishedUrl,
		OwnerUserID:      row.OwnerUserID,
		ApprovedByUserID: row.ApprovedByUserID,
		ApprovedAt:       row.ApprovedAt,
		ComplianceNotes:  row.ComplianceNotes,
		UtmSource:        row.UtmSource,
		UtmMedium:        row.UtmMedium,
		UtmCampaign:      row.UtmCampaign,
		Metadata:         row.Metadata,
		ArchivedAt:       row.ArchivedAt,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	})
}

func mapSocialPostGetRow(row sqlc.GetSocialPostRow) *domain.SocialPost {
	return mapSocialPost(sqlc.EngageSocialPosts{
		ID:               row.ID,
		TenantID:         row.TenantID,
		PillarID:         row.PillarID,
		ContentBriefID:   row.ContentBriefID,
		Title:            row.Title,
		Body:             row.Body,
		Objective:        row.Objective,
		Status:           row.Status,
		ApprovalStatus:   row.ApprovalStatus,
		PublishStatus:    row.PublishStatus,
		ScheduledAt:      row.ScheduledAt,
		PublishedAt:      row.PublishedAt,
		PublishedUrl:     row.PublishedUrl,
		OwnerUserID:      row.OwnerUserID,
		ApprovedByUserID: row.ApprovedByUserID,
		ApprovedAt:       row.ApprovedAt,
		ComplianceNotes:  row.ComplianceNotes,
		UtmSource:        row.UtmSource,
		UtmMedium:        row.UtmMedium,
		UtmCampaign:      row.UtmCampaign,
		Metadata:         row.Metadata,
		ArchivedAt:       row.ArchivedAt,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	})
}

func mapSocialPostUpdateRow(row sqlc.UpdateSocialPostRow) *domain.SocialPost {
	return mapSocialPost(sqlc.EngageSocialPosts{
		ID:               row.ID,
		TenantID:         row.TenantID,
		PillarID:         row.PillarID,
		ContentBriefID:   row.ContentBriefID,
		Title:            row.Title,
		Body:             row.Body,
		Objective:        row.Objective,
		Status:           row.Status,
		ApprovalStatus:   row.ApprovalStatus,
		PublishStatus:    row.PublishStatus,
		ScheduledAt:      row.ScheduledAt,
		PublishedAt:      row.PublishedAt,
		PublishedUrl:     row.PublishedUrl,
		OwnerUserID:      row.OwnerUserID,
		ApprovedByUserID: row.ApprovedByUserID,
		ApprovedAt:       row.ApprovedAt,
		ComplianceNotes:  row.ComplianceNotes,
		UtmSource:        row.UtmSource,
		UtmMedium:        row.UtmMedium,
		UtmCampaign:      row.UtmCampaign,
		Metadata:         row.Metadata,
		ArchivedAt:       row.ArchivedAt,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	})
}

func mapSocialPostListRow(row sqlc.ListSocialPostsRow) (*domain.SocialPost, int) {
	post := mapSocialPost(sqlc.EngageSocialPosts{
		ID:               row.ID,
		TenantID:         row.TenantID,
		PillarID:         row.PillarID,
		ContentBriefID:   row.ContentBriefID,
		Title:            row.Title,
		Body:             row.Body,
		Objective:        row.Objective,
		Status:           row.Status,
		ApprovalStatus:   row.ApprovalStatus,
		PublishStatus:    row.PublishStatus,
		ScheduledAt:      row.ScheduledAt,
		PublishedAt:      row.PublishedAt,
		PublishedUrl:     row.PublishedUrl,
		OwnerUserID:      row.OwnerUserID,
		ApprovedByUserID: row.ApprovedByUserID,
		ApprovedAt:       row.ApprovedAt,
		ComplianceNotes:  row.ComplianceNotes,
		UtmSource:        row.UtmSource,
		UtmMedium:        row.UtmMedium,
		UtmCampaign:      row.UtmCampaign,
		Metadata:         row.Metadata,
		ArchivedAt:       row.ArchivedAt,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	})
	return post, int(row.TotalCount)
}

func mapSocialPostCalendarRow(row sqlc.ListSocialPostsForCalendarRow) (*domain.SocialPost, int) {
	post := mapSocialPost(sqlc.EngageSocialPosts{
		ID:               row.ID,
		TenantID:         row.TenantID,
		PillarID:         row.PillarID,
		ContentBriefID:   row.ContentBriefID,
		Title:            row.Title,
		Body:             row.Body,
		Objective:        row.Objective,
		Status:           row.Status,
		ApprovalStatus:   row.ApprovalStatus,
		PublishStatus:    row.PublishStatus,
		ScheduledAt:      row.ScheduledAt,
		PublishedAt:      row.PublishedAt,
		PublishedUrl:     row.PublishedUrl,
		OwnerUserID:      row.OwnerUserID,
		ApprovedByUserID: row.ApprovedByUserID,
		ApprovedAt:       row.ApprovedAt,
		ComplianceNotes:  row.ComplianceNotes,
		UtmSource:        row.UtmSource,
		UtmMedium:        row.UtmMedium,
		UtmCampaign:      row.UtmCampaign,
		Metadata:         row.Metadata,
		ArchivedAt:       row.ArchivedAt,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	})
	return post, int(row.TotalCount)
}

func mapSocialContentBrief(row sqlc.EngageSocialContentBriefs) *domain.SocialContentBrief {
	brief := &domain.SocialContentBrief{
		ID:                row.ID,
		TenantID:          row.TenantID,
		PillarID:          pgToUUID(row.PillarID),
		CreatedByUserID:   pgToUUID(row.CreatedByUserID),
		ConvertedPostID:   pgToUUID(row.ConvertedPostID),
		Title:             row.Title,
		CampaignName:      row.CampaignName,
		Objective:         row.Objective,
		CreationMode:      domain.SocialCreationMode(row.CreationMode),
		ContentFormat:     domain.SocialPostFormat(row.ContentFormat),
		Audience:          row.Audience,
		Offer:             row.Offer,
		Topic:             row.Topic,
		KeyMessage:        row.KeyMessage,
		CTA:               row.Cta,
		CreativeDirection: row.CreativeDirection,
		VisualPrompt:      row.VisualPrompt,
		CopyPrompt:        row.CopyPrompt,
		AIMasterPrompt:    row.AiMasterPrompt,
		AITaskPrompt:      row.AiTaskPrompt,
		Status:            domain.SocialContentBriefStatus(row.Status),
		ArchivedAt:        pgToTime(row.ArchivedAt),
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
	_ = json.Unmarshal(row.BrandSnapshot, &brief.BrandSnapshot)
	_ = json.Unmarshal(row.Metadata, &brief.Metadata)
	return brief
}

func mapSocialContentBriefListRow(row sqlc.ListSocialContentBriefsRow) (*domain.SocialContentBrief, int) {
	brief := mapSocialContentBrief(sqlc.EngageSocialContentBriefs{
		ID:                row.ID,
		TenantID:          row.TenantID,
		PillarID:          row.PillarID,
		CreatedByUserID:   row.CreatedByUserID,
		ConvertedPostID:   row.ConvertedPostID,
		Title:             row.Title,
		CampaignName:      row.CampaignName,
		Objective:         row.Objective,
		CreationMode:      row.CreationMode,
		ContentFormat:     row.ContentFormat,
		Audience:          row.Audience,
		Offer:             row.Offer,
		Topic:             row.Topic,
		KeyMessage:        row.KeyMessage,
		Cta:               row.Cta,
		CreativeDirection: row.CreativeDirection,
		VisualPrompt:      row.VisualPrompt,
		CopyPrompt:        row.CopyPrompt,
		BrandSnapshot:     row.BrandSnapshot,
		AiMasterPrompt:    row.AiMasterPrompt,
		AiTaskPrompt:      row.AiTaskPrompt,
		Status:            row.Status,
		Metadata:          row.Metadata,
		ArchivedAt:        row.ArchivedAt,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	})
	return brief, int(row.TotalCount)
}

func mapSocialPostChannel(row sqlc.EngageSocialPostChannels) *domain.SocialPostChannel {
	channel := &domain.SocialPostChannel{
		ID:              row.ID,
		TenantID:        row.TenantID,
		PostID:          row.PostID,
		SocialAccountID: row.SocialAccountID,
		Provider:        domain.SocialProvider(row.Provider),
		Status:          domain.SocialChannelStatus(row.Status),
		ProviderPostID:  row.ProviderPostID,
		PublishedURL:    row.PublishedUrl,
		ScheduledAt:     pgToTime(row.ScheduledAt),
		PublishedAt:     pgToTime(row.PublishedAt),
		LastMetricsAt:   pgToTime(row.LastMetricsAt),
		ErrorMessage:    row.ErrorMessage,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
	_ = json.Unmarshal(row.Metrics, &channel.Metrics)
	return channel
}

func mapSocialAsset(row sqlc.EngageSocialAssets) *domain.SocialAsset {
	asset := &domain.SocialAsset{
		ID:              row.ID,
		TenantID:        row.TenantID,
		AssetType:       domain.SocialAssetType(row.AssetType),
		Source:          row.Source,
		ObjectID:        pgToUUID(row.ObjectID),
		ObjectKey:       row.ObjectKey,
		ExternalURL:     row.ExternalUrl,
		Filename:        row.Filename,
		ContentType:     row.ContentType,
		SizeBytes:       row.SizeBytes,
		Width:           int32ToIntPtr(row.Width),
		Height:          int32ToIntPtr(row.Height),
		DurationMS:      int32ToIntPtr(row.DurationMs),
		AltText:         row.AltText,
		Caption:         row.Caption,
		Checksum:        row.Checksum,
		Status:          row.Status,
		CreatedByUserID: pgToUUID(row.CreatedByUserID),
		ArchivedAt:      pgToTime(row.ArchivedAt),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
	_ = json.Unmarshal(row.Metadata, &asset.Metadata)
	return asset
}

func mapSocialAssetListRow(row sqlc.ListSocialAssetsRow) (*domain.SocialAsset, int) {
	asset := mapSocialAsset(sqlc.EngageSocialAssets{
		ID:              row.ID,
		TenantID:        row.TenantID,
		AssetType:       row.AssetType,
		Source:          row.Source,
		ObjectID:        row.ObjectID,
		ObjectKey:       row.ObjectKey,
		ExternalUrl:     row.ExternalUrl,
		Filename:        row.Filename,
		ContentType:     row.ContentType,
		SizeBytes:       row.SizeBytes,
		Width:           row.Width,
		Height:          row.Height,
		DurationMs:      row.DurationMs,
		AltText:         row.AltText,
		Caption:         row.Caption,
		Checksum:        row.Checksum,
		Metadata:        row.Metadata,
		Status:          row.Status,
		CreatedByUserID: row.CreatedByUserID,
		ArchivedAt:      row.ArchivedAt,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	})
	return asset, int(row.TotalCount)
}

func mapSocialPostAsset(row sqlc.EngageSocialPostAssets) *domain.SocialPostAsset {
	item := &domain.SocialPostAsset{
		ID:        row.ID,
		TenantID:  row.TenantID,
		PostID:    row.PostID,
		VariantID: pgToUUID(row.VariantID),
		AssetID:   row.AssetID,
		Usage:     row.Usage,
		SortOrder: int(row.SortOrder),
		CreatedAt: row.CreatedAt,
	}
	_ = json.Unmarshal(row.Metadata, &item.Metadata)
	return item
}

func mapSocialPostAssetListRow(row sqlc.ListSocialPostAssetsRow) *domain.SocialPostAsset {
	item := mapSocialPostAsset(sqlc.EngageSocialPostAssets{
		ID:        row.ID,
		TenantID:  row.TenantID,
		PostID:    row.PostID,
		VariantID: row.VariantID,
		AssetID:   row.AssetID,
		Usage:     row.Usage,
		SortOrder: row.SortOrder,
		Metadata:  row.Metadata,
		CreatedAt: row.CreatedAt,
	})
	item.Asset = &domain.SocialAsset{
		ID:          row.AssetID,
		TenantID:    row.TenantID,
		AssetType:   domain.SocialAssetType(row.AssetType),
		Source:      row.Source,
		ObjectID:    pgToUUID(row.ObjectID),
		ObjectKey:   row.ObjectKey,
		ExternalURL: row.ExternalUrl,
		Filename:    row.Filename,
		ContentType: row.ContentType,
		SizeBytes:   row.SizeBytes,
		Width:       int32ToIntPtr(row.Width),
		Height:      int32ToIntPtr(row.Height),
		DurationMS:  int32ToIntPtr(row.DurationMs),
		AltText:     row.AltText,
		Caption:     row.Caption,
		Status:      row.AssetStatus,
	}
	return item
}

func mapSocialPostVariant(row sqlc.EngageSocialPostVariants) *domain.SocialPostVariant {
	var validationErrors []map[string]any
	var metadata map[string]any
	_ = json.Unmarshal(row.ValidationErrors, &validationErrors)
	_ = json.Unmarshal(row.Metadata, &metadata)
	if validationErrors == nil {
		validationErrors = []map[string]any{}
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	return &domain.SocialPostVariant{
		ID:               row.ID,
		TenantID:         row.TenantID,
		PostID:           row.PostID,
		Provider:         domain.SocialProvider(row.Provider),
		PostFormat:       domain.SocialPostFormat(row.PostFormat),
		CopyText:         row.CopyText,
		Headline:         row.Headline,
		LinkURL:          row.LinkUrl,
		CTALabel:         row.CtaLabel,
		Hashtags:         row.Hashtags,
		PlatformNotes:    row.PlatformNotes,
		ValidationStatus: domain.SocialValidationStatus(row.ValidationStatus),
		ValidationErrors: validationErrors,
		Metadata:         metadata,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}

func mapSocialPostApproval(row sqlc.EngageSocialPostApprovals) *domain.SocialPostApproval {
	return &domain.SocialPostApproval{
		ID:                row.ID,
		TenantID:          row.TenantID,
		PostID:            row.PostID,
		RequestedByUserID: pgToUUID(row.RequestedByUserID),
		ReviewerUserID:    pgToUUID(row.ReviewerUserID),
		Decision:          row.Decision,
		Comment:           row.Comment,
		CreatedAt:         row.CreatedAt,
	}
}

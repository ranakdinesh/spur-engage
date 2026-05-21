package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func (s *Store) UpsertInboxMessage(ctx context.Context, tenantID uuid.UUID, input ports.InboxMessageEventInput) (*domain.InboxThread, *domain.InboxMessage, error) {
	metadata := rawJSON(input.Metadata)
	occurredAt := inboxOccurredAt(input.OccurredAt)
	preview := inboxPreview(input.TextBody)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := s.queries.WithTx(tx)
	threadRow, err := qtx.UpsertInboxThreadFromMessage(ctx, sqlc.UpsertInboxThreadFromMessageParams{
		ID:                     uuid.New(),
		TenantID:               tenantID,
		Channel:                string(input.Channel),
		ExternalConversationID: input.ExternalConversationID,
		ContactID:              uuidToPg(input.ContactID),
		CompanyID:              uuidToPg(input.CompanyID),
		DealID:                 uuidToPg(input.DealID),
		Subject:                input.Subject,
		ParticipantName:        input.ParticipantName,
		ParticipantAddress:     input.ParticipantAddress,
		LastMessagePreview:     preview,
		LastMessageAt:          timeToPgTimestamptz(&occurredAt),
		UnreadCount:            int32(unreadIncrement(input.Direction)),
		Metadata:               metadata,
	})
	if err != nil {
		return nil, nil, err
	}
	messageRow, err := qtx.InsertInboxMessage(ctx, insertInboxMessageParams(tenantID, threadRow.ID, input, occurredAt, metadata))
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return mapInboxThread(threadRow), mapInboxMessage(messageRow), nil
}

func (s *Store) AddInboxMessage(ctx context.Context, tenantID, threadID uuid.UUID, input ports.InboxMessageEventInput) (*domain.InboxThread, *domain.InboxMessage, error) {
	metadata := rawJSON(input.Metadata)
	occurredAt := inboxOccurredAt(input.OccurredAt)
	preview := inboxPreview(input.TextBody)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := s.queries.WithTx(tx)
	threadRow, err := qtx.TouchInboxThreadForMessage(ctx, sqlc.TouchInboxThreadForMessageParams{
		TenantID:           tenantID,
		ID:                 threadID,
		LastMessagePreview: preview,
		LastMessageAt:      timeToPgTimestamptz(&occurredAt),
	})
	if err != nil {
		return nil, nil, err
	}
	messageRow, err := qtx.InsertInboxMessage(ctx, insertInboxMessageParams(tenantID, threadRow.ID, input, occurredAt, metadata))
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return mapInboxThread(threadRow), mapInboxMessage(messageRow), nil
}

func (s *Store) GetInboxThread(ctx context.Context, tenantID, threadID uuid.UUID) (*domain.InboxThread, error) {
	row, err := s.queries.GetInboxThread(ctx, sqlc.GetInboxThreadParams{TenantID: tenantID, ID: threadID})
	if err != nil {
		return nil, err
	}
	return mapInboxThread(row), nil
}

func (s *Store) ListInboxThreads(ctx context.Context, tenantID uuid.UUID, opt ports.InboxThreadListOptions) (*ports.ListResult[domain.InboxThread], error) {
	rows, err := s.queries.ListInboxThreads(ctx, sqlc.ListInboxThreadsParams{
		TenantID: tenantID,
		Column2:  opt.Status,
		Column3:  opt.Channel,
		Column4:  "%" + strings.ToLower(opt.Search) + "%",
		Limit:    int32(opt.Limit),
		Offset:   int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.InboxThread]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		thread, total := mapInboxThreadListRow(row)
		result.Data = append(result.Data, thread)
		result.Total = total
	}
	return result, nil
}

func (s *Store) ListInboxMessages(ctx context.Context, tenantID, threadID uuid.UUID, opt ports.ListOptions) (*ports.ListResult[domain.InboxMessage], error) {
	rows, err := s.queries.ListInboxMessages(ctx, sqlc.ListInboxMessagesParams{
		TenantID: tenantID,
		ThreadID: threadID,
		Limit:    int32(opt.Limit),
		Offset:   int32(opt.Offset),
	})
	if err != nil {
		return nil, err
	}
	result := &ports.ListResult[domain.InboxMessage]{Limit: opt.Limit, Offset: opt.Offset}
	for _, row := range rows {
		message, total := mapInboxMessageListRow(row)
		result.Data = append(result.Data, message)
		result.Total = total
	}
	return result, nil
}

func (s *Store) UpdateInboxThread(ctx context.Context, thread *domain.InboxThread) (*domain.InboxThread, error) {
	row, err := s.queries.UpdateInboxThread(ctx, sqlc.UpdateInboxThreadParams{
		TenantID:         thread.TenantID,
		ID:               thread.ID,
		ContactID:        uuidToPg(thread.ContactID),
		CompanyID:        uuidToPg(thread.CompanyID),
		DealID:           uuidToPg(thread.DealID),
		Status:           string(thread.Status),
		Priority:         string(thread.Priority),
		AssignedToUserID: uuidToPg(thread.AssignedToUserID),
		UnreadCount:      int32(thread.UnreadCount),
		Metadata:         rawJSON(thread.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return mapInboxThread(row), nil
}

func (s *Store) ArchiveInboxThread(ctx context.Context, tenantID, threadID uuid.UUID) error {
	rows, err := s.queries.ArchiveInboxThread(ctx, sqlc.ArchiveInboxThreadParams{TenantID: tenantID, ID: threadID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func insertInboxMessageParams(tenantID, threadID uuid.UUID, input ports.InboxMessageEventInput, occurredAt time.Time, metadata []byte) sqlc.InsertInboxMessageParams {
	return sqlc.InsertInboxMessageParams{
		ID:                uuid.New(),
		TenantID:          tenantID,
		ThreadID:          threadID,
		ExternalMessageID: input.ExternalMessageID,
		Direction:         string(input.Direction),
		Channel:           string(input.Channel),
		Sender:            input.Sender,
		Recipient:         input.Recipient,
		MessageType:       input.MessageType,
		TextBody:          input.TextBody,
		MediaUrl:          input.MediaURL,
		Provider:          input.Provider,
		ProviderStatus:    input.ProviderStatus,
		OccurredAt:        occurredAt,
		Metadata:          metadata,
	}
}

func inboxOccurredAt(value *time.Time) time.Time {
	if value == nil {
		return time.Now().UTC()
	}
	return value.UTC()
}

func inboxPreview(value *string) *string {
	if value == nil || len(*value) <= 180 {
		return value
	}
	short := (*value)[:180]
	return &short
}

func unreadIncrement(direction domain.InboxDirection) int {
	if direction == domain.InboxDirectionInbound {
		return 1
	}
	return 0
}

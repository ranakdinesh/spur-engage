package postgres

import (
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ranakdinesh/spur-engage/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

type Store struct {
	db      *pgxpool.Pool
	queries *sqlc.Queries
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db, queries: sqlc.New(db)}
}

func jsonObject(value map[string]any) ([]byte, error) {
	if value == nil {
		return []byte(`{}`), nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || string(data) == "null" {
		return []byte(`{}`), nil
	}
	return data, nil
}

func IsNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

var _ ports.CompanyRepository = (*Store)(nil)
var _ ports.ContactRepository = (*Store)(nil)
var _ ports.DashboardRepository = (*Store)(nil)
var _ ports.PipelineRepository = (*Store)(nil)
var _ ports.DealRepository = (*Store)(nil)
var _ ports.TaskRepository = (*Store)(nil)
var _ ports.InboxRepository = (*Store)(nil)
var _ ports.SocialRepository = (*Store)(nil)

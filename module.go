package engage

import (
	"context"
	"fmt"
	"io/fs"
	"sort"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	engagehttp "github.com/ranakdinesh/spur-engage/adapters/http"
	"github.com/ranakdinesh/spur-engage/adapters/postgres"
	"github.com/ranakdinesh/spur-engage/core/ports"
	"github.com/ranakdinesh/spur-engage/core/services"
	sqlmigrations "github.com/ranakdinesh/spur-engage/sql/migrations"
	"github.com/rs/zerolog"
)

type Config struct {
	PublicBaseURL     string
	AIEnabled         bool
	AutomationEnabled bool
	CaptchaSiteKey    string
}

type Options struct {
	DB                *pgxpool.Pool
	Log               *zerolog.Logger
	Cfg               Config
	MessageDispatcher ports.MessageDispatcher
	PublicLeadGuard   ports.PublicLeadAbuseGuard
	CaptchaVerifier   ports.PublicLeadCaptchaVerifier
	BrandRepository   ports.BrandRepository
}

type Services struct {
	Status           ports.StatusService
	Dashboard        ports.DashboardService
	Brands           ports.BrandService
	Leads            ports.LeadService
	AutomationEvents ports.AutomationEventService
	Companies        ports.CompanyService
	Contacts         ports.ContactService
	Pipelines        ports.PipelineService
	Deals            ports.DealService
	Tasks            ports.TaskService
	Inbox            ports.InboxService
	Social           ports.SocialService
}

type Module struct {
	Services *Services
	handler  *engagehttp.Handler
}

func New(ctx context.Context, opt Options) (*Module, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("engage: database pool is required")
	}
	if err := runMigrations(ctx, opt.DB); err != nil {
		return nil, fmt.Errorf("engage migrations: %w", err)
	}
	status := services.NewStatusService(services.StatusConfig{
		PublicBaseURL:     opt.Cfg.PublicBaseURL,
		AIEnabled:         opt.Cfg.AIEnabled,
		AutomationEnabled: opt.Cfg.AutomationEnabled,
	})
	store := postgres.NewStore(opt.DB)
	dashboard := services.NewDashboardService(store)
	brandRepo := opt.BrandRepository
	if brandRepo == nil {
		brandRepo = store
	}
	brands := services.NewBrandService(brandRepo, store)
	companies := services.NewCompanyService(store)
	contacts := services.NewContactService(store, store)
	pipelines := services.NewPipelineService(store)
	deals := services.NewDealService(store, store)
	automationEvents := services.NewAutomationEventService(store)
	tasks := services.NewTaskService(store)
	leads := services.NewLeadServiceWithAutomationAndCaptcha(store, store, store, companies, contacts, deals, opt.PublicLeadGuard, opt.CaptchaVerifier)
	inbox := services.NewInboxService(store, contacts, leads, opt.MessageDispatcher)
	social := services.NewSocialService(store)
	return &Module{
		Services: &Services{Status: status, Dashboard: dashboard, Brands: brands, Leads: leads, AutomationEvents: automationEvents, Companies: companies, Contacts: contacts, Pipelines: pipelines, Deals: deals, Tasks: tasks, Inbox: inbox, Social: social},
		handler:  engagehttp.NewHandler(status, dashboard, brands, leads, automationEvents, companies, contacts, pipelines, deals, tasks, inbox, social),
	}, nil
}

func (m *Module) RegisterRoutes(r chi.Router) {
	engagehttp.RegisterRoutes(r, m.handler)
}

func (m *Module) RegisterPublicRoutes(r chi.Router) {
	engagehttp.RegisterPublicRoutes(r, m.handler)
}

func runMigrations(ctx context.Context, db *pgxpool.Pool) error {
	if _, err := db.Exec(ctx, `CREATE SCHEMA IF NOT EXISTS engage`); err != nil {
		return fmt.Errorf("create engage schema: %w", err)
	}
	if _, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS engage.schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`); err != nil {
		return fmt.Errorf("create schema migrations table: %w", err)
	}
	files, err := fs.Glob(sqlmigrations.FS, "*.up.sql")
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}
	sort.Strings(files)
	for _, file := range files {
		var applied bool
		if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM engage.schema_migrations WHERE version = $1)`, file).Scan(&applied); err != nil {
			return fmt.Errorf("check migration %s: %w", file, err)
		}
		if applied {
			continue
		}
		sqlBytes, err := sqlmigrations.FS.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", file, err)
		}
		tx, err := db.Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin migration %s: %w", file, err)
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply migration %s: %w", file, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO engage.schema_migrations (version) VALUES ($1)`, file); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("record migration %s: %w", file, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit migration %s: %w", file, err)
		}
	}
	return nil
}

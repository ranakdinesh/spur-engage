package permissions

const (
	ModuleCode = "engage"

	DashboardView    = "engage.dashboard.view"
	LeadsRead        = "engage.leads.read"
	LeadsWrite       = "engage.leads.write"
	BrandingRead     = "engage.branding.read"
	BrandingWrite    = "engage.branding.write"
	ContactsRead     = "engage.contacts.read"
	ContactsWrite    = "engage.contacts.write"
	CompaniesRead    = "engage.companies.read"
	CompaniesWrite   = "engage.companies.write"
	DealsRead        = "engage.deals.read"
	DealsWrite       = "engage.deals.write"
	TasksRead        = "engage.tasks.read"
	TasksWrite       = "engage.tasks.write"
	QuotesRead       = "engage.quotes.read"
	QuotesWrite      = "engage.quotes.write"
	InboxRead        = "engage.inbox.read"
	InboxWrite       = "engage.inbox.write"
	MeetingsRead     = "engage.meetings.read"
	MeetingsWrite    = "engage.meetings.write"
	AutomationsRead  = "engage.automations.read"
	AutomationsWrite = "engage.automations.write"
	SocialRead       = "engage.social.read"
	SocialWrite      = "engage.social.write"
	SocialPublish    = "engage.social.publish"
	CalendarRead     = "engage.calendar.read"
	CalendarWrite    = "engage.calendar.write"
	CommentsRead     = "engage.comments.read"
	CommentsWrite    = "engage.comments.write"
	AdsRead          = "engage.ads.read"
	AdsWrite         = "engage.ads.write"
	AdsOptimize      = "engage.ads.optimize"
	ReportsRead      = "engage.reports.read"
	DiscoveryRead    = "engage.discovery.read"
	DiscoveryWrite   = "engage.discovery.write"
	DiscoveryRun     = "engage.discovery.run"
	AIRead           = "engage.ai.read"
	AIWrite          = "engage.ai.write"
)

type Permission struct {
	Key         string
	Description string
}

type RoleTemplate struct {
	Code        string
	Name        string
	Description string
	Permissions []string
}

var All = []string{
	DashboardView,
	LeadsRead,
	LeadsWrite,
	BrandingRead,
	BrandingWrite,
	ContactsRead,
	ContactsWrite,
	CompaniesRead,
	CompaniesWrite,
	DealsRead,
	DealsWrite,
	TasksRead,
	TasksWrite,
	QuotesRead,
	QuotesWrite,
	InboxRead,
	InboxWrite,
	MeetingsRead,
	MeetingsWrite,
	AutomationsRead,
	AutomationsWrite,
	SocialRead,
	SocialWrite,
	SocialPublish,
	CalendarRead,
	CalendarWrite,
	CommentsRead,
	CommentsWrite,
	AdsRead,
	AdsWrite,
	AdsOptimize,
	ReportsRead,
	DiscoveryRead,
	DiscoveryWrite,
	DiscoveryRun,
	AIRead,
	AIWrite,
}

var Catalog = []Permission{
	{Key: DashboardView, Description: "View the engagement dashboard and business update summary."},
	{Key: LeadsRead, Description: "Read captured, discovered, qualified, and converted leads."},
	{Key: LeadsWrite, Description: "Create, update, qualify, reject, convert, and archive leads."},
	{Key: BrandingRead, Description: "Read tenant brand kit for forms, posts, ads, and campaign assets."},
	{Key: BrandingWrite, Description: "Manage tenant brand kit, campaign voice, channels, and compliance defaults."},
	{Key: ContactsRead, Description: "Read CRM contacts."},
	{Key: ContactsWrite, Description: "Create and update CRM contacts."},
	{Key: CompaniesRead, Description: "Read companies and account records."},
	{Key: CompaniesWrite, Description: "Create and update companies and account records."},
	{Key: DealsRead, Description: "Read pipelines, stages, deals, forecasts, and deal analytics."},
	{Key: DealsWrite, Description: "Create and update pipelines, stages, deals, products, and line items."},
	{Key: TasksRead, Description: "Read tasks, reminders, and daily briefs."},
	{Key: TasksWrite, Description: "Create, update, complete, and assign tasks."},
	{Key: QuotesRead, Description: "Read quotes, proposals, and quote activity."},
	{Key: QuotesWrite, Description: "Create, update, send, and accept quotes."},
	{Key: InboxRead, Description: "Read the unified engagement inbox and conversations."},
	{Key: InboxWrite, Description: "Reply, archive, classify, and assign inbox messages."},
	{Key: MeetingsRead, Description: "Read meetings, prep briefs, notes, and transcripts."},
	{Key: MeetingsWrite, Description: "Create, update, cancel, and process meetings."},
	{Key: AutomationsRead, Description: "Read engagement automation rules, templates, suggestions, and logs."},
	{Key: AutomationsWrite, Description: "Create, update, activate, pause, and delete engagement automations."},
	{Key: SocialRead, Description: "Read social accounts, post drafts, social publishing status, and organic performance."},
	{Key: SocialWrite, Description: "Create and update social accounts, post drafts, content pillars, and manual social metrics."},
	{Key: SocialPublish, Description: "Approve, schedule, publish, and retry social posts."},
	{Key: CalendarRead, Description: "Read social, campaign, and engagement calendar items."},
	{Key: CalendarWrite, Description: "Create, schedule, reschedule, approve, and cancel calendar items."},
	{Key: CommentsRead, Description: "Read social comments, moderation queues, reply status, and comment analytics."},
	{Key: CommentsWrite, Description: "Reply to, assign, classify, moderate, and convert social comments."},
	{Key: AdsRead, Description: "Read ad accounts, campaigns, creatives, insights, budget pacing, and recommendations."},
	{Key: AdsWrite, Description: "Create and update ad planning records, manual campaign metrics, and optimization notes."},
	{Key: AdsOptimize, Description: "Approve guarded ad optimization actions such as budget changes, pauses, and creative refreshes."},
	{Key: ReportsRead, Description: "Read advanced Engage reports for social, ads, discovery, leads, funnels, attribution, and recommendations."},
	{Key: DiscoveryRead, Description: "Read discovery criteria, runs, candidates, sources, and accept/reject decisions."},
	{Key: DiscoveryWrite, Description: "Create and update discovery criteria, source settings, candidate review notes, and reject reasons."},
	{Key: DiscoveryRun, Description: "Start, pause, resume, and replay lead discovery runs within tenant limits."},
	{Key: AIRead, Description: "Read AI insights, contact 360 summaries, forecasts, and recommendations."},
	{Key: AIWrite, Description: "Generate AI drafts, summaries, scoring, suggestions, and insight jobs."},
}

var RoleTemplates = []RoleTemplate{
	{
		Code:        "ENGAGE_ADMIN",
		Name:        "Engage Admin",
		Description: "Manage CRM records, pipelines, tasks, quotes, inbox workflows, automations, and AI assistance.",
		Permissions: append([]string(nil), All...),
	},
	{
		Code:        "ENGAGE_OPERATOR",
		Name:        "Engage Operator",
		Description: "Work daily with contacts, deals, tasks, quotes, inbox messages, meetings, and AI suggestions.",
		Permissions: []string{
			DashboardView,
			LeadsRead,
			LeadsWrite,
			BrandingRead,
			BrandingWrite,
			ContactsRead,
			ContactsWrite,
			CompaniesRead,
			CompaniesWrite,
			DealsRead,
			DealsWrite,
			TasksRead,
			TasksWrite,
			QuotesRead,
			QuotesWrite,
			InboxRead,
			InboxWrite,
			MeetingsRead,
			MeetingsWrite,
			SocialRead,
			SocialWrite,
			CalendarRead,
			CalendarWrite,
			CommentsRead,
			CommentsWrite,
			AdsRead,
			AdsWrite,
			ReportsRead,
			DiscoveryRead,
			DiscoveryWrite,
			AIRead,
		},
	},
	{
		Code:        "ENGAGE_READONLY",
		Name:        "Engage Read Only",
		Description: "View engagement records, inbox, tasks, quotes, analytics, and AI insight summaries.",
		Permissions: []string{
			DashboardView,
			LeadsRead,
			BrandingRead,
			ContactsRead,
			CompaniesRead,
			DealsRead,
			TasksRead,
			QuotesRead,
			InboxRead,
			MeetingsRead,
			AutomationsRead,
			SocialRead,
			CalendarRead,
			CommentsRead,
			AdsRead,
			ReportsRead,
			DiscoveryRead,
			AIRead,
		},
	},
}

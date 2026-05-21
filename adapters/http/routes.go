package http

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/engage", func(r chi.Router) {
		r.Get("/status", h.Status)
		r.Get("/summary", h.DashboardSummary)
		r.Get("/dashboard/summary", h.DashboardSummary)
		r.Get("/automation/events", h.ListAutomationEvents)
		r.Get("/branding", h.GetBrandProfile)
		r.Put("/branding", h.UpsertBrandProfile)
		r.Route("/leads", func(r chi.Router) {
			r.Get("/", h.ListLeads)
			r.Post("/", h.CreateLead)
			r.Get("/capture-forms", h.ListLeadCaptureForms)
			r.Post("/capture-forms", h.CreateLeadCaptureForm)
			r.Get("/capture-forms/{formID}", h.GetLeadCaptureForm)
			r.Patch("/capture-forms/{formID}", h.UpdateLeadCaptureForm)
			r.Delete("/capture-forms/{formID}", h.ArchiveLeadCaptureForm)
			r.Get("/{leadID}", h.GetLead)
			r.Patch("/{leadID}", h.UpdateLead)
			r.Delete("/{leadID}", h.ArchiveLead)
			r.Post("/{leadID}/assign", h.AssignLead)
			r.Post("/{leadID}/qualify", h.QualifyLead)
			r.Post("/{leadID}/reject", h.RejectLead)
			r.Post("/{leadID}/spam", h.MarkLeadSpam)
			r.Post("/{leadID}/convert", h.ConvertLead)
		})
		r.Route("/companies", func(r chi.Router) {
			r.Get("/", h.ListCompanies)
			r.Post("/", h.CreateCompany)
			r.Get("/{companyID}", h.GetCompany)
			r.Patch("/{companyID}", h.UpdateCompany)
			r.Delete("/{companyID}", h.ArchiveCompany)
		})
		r.Route("/contacts", func(r chi.Router) {
			r.Get("/", h.ListContacts)
			r.Post("/", h.CreateContact)
			r.Get("/{contactID}", h.GetContact)
			r.Patch("/{contactID}", h.UpdateContact)
			r.Delete("/{contactID}", h.ArchiveContact)
		})
		r.Route("/pipelines", func(r chi.Router) {
			r.Get("/", h.ListPipelines)
			r.Get("/default", h.GetDefaultPipeline)
			r.Post("/default", h.EnsureDefaultPipeline)
		})
		r.Route("/deals", func(r chi.Router) {
			r.Get("/", h.ListDeals)
			r.Post("/", h.CreateDeal)
			r.Get("/{dealID}", h.GetDeal)
			r.Patch("/{dealID}", h.UpdateDeal)
			r.Delete("/{dealID}", h.ArchiveDeal)
			r.Post("/{dealID}/move", h.MoveDeal)
			r.Post("/{dealID}/won", h.MarkDealWon)
			r.Post("/{dealID}/lost", h.MarkDealLost)
			r.Get("/{dealID}/stage-history", h.ListDealStageHistory)
		})
		r.Route("/tasks", func(r chi.Router) {
			r.Get("/", h.ListTasks)
			r.Post("/", h.CreateTask)
			r.Get("/{taskID}", h.GetTask)
			r.Patch("/{taskID}", h.UpdateTask)
			r.Delete("/{taskID}", h.ArchiveTask)
			r.Post("/{taskID}/complete", h.CompleteTask)
			r.Post("/{taskID}/cancel", h.CancelTask)
		})
		r.Route("/inbox", func(r chi.Router) {
			r.Get("/threads", h.ListInboxThreads)
			r.Post("/events", h.CreateInboxEvent)
			r.Get("/threads/{threadID}", h.GetInboxThread)
			r.Patch("/threads/{threadID}", h.UpdateInboxThread)
			r.Delete("/threads/{threadID}", h.ArchiveInboxThread)
			r.Post("/threads/{threadID}/read", h.MarkInboxThreadRead)
			r.Post("/threads/{threadID}/reply", h.SendInboxReply)
			r.Get("/threads/{threadID}/messages", h.ListInboxMessages)
		})
	})
}

func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Route("/engage/public", func(r chi.Router) {
		r.Get("/lead-capture/{formKey}/config", h.GetPublicLeadCaptureConfig)
		r.Post("/lead-capture/{formKey}", h.CapturePublicLead)
	})
}

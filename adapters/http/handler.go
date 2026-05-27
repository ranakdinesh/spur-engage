package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/ranakdinesh/spur-engage/core/ports"
	"github.com/ranakdinesh/spur-engage/core/services"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	identityhttp "github.com/ranakdinesh/spur-identity/adapters/http/httputil"
)

type Handler struct {
	status           ports.StatusService
	dashboard        ports.DashboardService
	brands           ports.BrandService
	leads            ports.LeadService
	automationEvents ports.AutomationEventService
	companies        ports.CompanyService
	contacts         ports.ContactService
	pipelines        ports.PipelineService
	deals            ports.DealService
	tasks            ports.TaskService
	inbox            ports.InboxService
	social           ports.SocialService
}

func NewHandler(status ports.StatusService, dashboard ports.DashboardService, brands ports.BrandService, leads ports.LeadService, automationEvents ports.AutomationEventService, companies ports.CompanyService, contacts ports.ContactService, pipelines ports.PipelineService, deals ports.DealService, tasks ports.TaskService, inbox ports.InboxService, social ports.SocialService) *Handler {
	return &Handler{status: status, dashboard: dashboard, brands: brands, leads: leads, automationEvents: automationEvents, companies: companies, contacts: contacts, pipelines: pipelines, deals: deals, tasks: tasks, inbox: inbox, social: social}
}

func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.status.GetStatus(r.Context()))
}

func (h *Handler) DashboardSummary(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	summary, err := h.dashboard.GetDashboardSummary(r.Context(), tenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "dashboard summary unavailable")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *Handler) ListAutomationEvents(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.automationEvents.ListAutomationEvents(r.Context(), tenantID, automationEventListOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "automation events unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) GetBrandProfile(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	brand, err := h.brands.GetBrandProfile(r.Context(), tenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "brand profile unavailable")
		return
	}
	writeJSON(w, http.StatusOK, brand)
}

func (h *Handler) UpsertBrandProfile(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.BrandProfileInput
	if !decodeJSON(w, r, &input) {
		return
	}
	brand, err := h.brands.UpsertBrandProfile(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, brand)
}

func (h *Handler) ListLeads(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.leads.ListLeads(r.Context(), tenantID, leadListOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "leads unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateLead(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.LeadCreateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	lead, err := h.leads.CreateLead(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, lead)
}

func (h *Handler) ListLeadCaptureForms(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.leads.ListLeadCaptureForms(r.Context(), tenantID, listOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "lead capture forms unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateLeadCaptureForm(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.LeadCaptureFormCreateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	form, err := h.leads.CreateLeadCaptureForm(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, form)
}

func (h *Handler) GetLeadCaptureForm(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "formID")
	if !ok {
		return
	}
	form, err := h.leads.GetLeadCaptureForm(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "lead capture form not found")
		return
	}
	writeJSON(w, http.StatusOK, form)
}

func (h *Handler) UpdateLeadCaptureForm(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "formID")
	if !ok {
		return
	}
	var input ports.LeadCaptureFormUpdateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	form, err := h.leads.UpdateLeadCaptureForm(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, form)
}

func (h *Handler) ArchiveLeadCaptureForm(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "formID")
	if !ok {
		return
	}
	if err := h.leads.ArchiveLeadCaptureForm(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "lead capture form not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CapturePublicLead(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var input ports.PublicLeadCaptureInput
	if !decodeJSON(w, r, &input) {
		return
	}
	lead, err := h.leads.CapturePublicLead(r.Context(), chi.URLParam(r, "formKey"), input, clientIP(r), r.UserAgent(), requestOrigin(r))
	if err != nil {
		if errors.Is(err, services.ErrPublicLeadDrop) {
			dropConnection(w)
			return
		}
		if errors.Is(err, services.ErrPublicLeadAbuse) {
			writeError(w, http.StatusTooManyRequests, "lead could not be captured")
			return
		}
		writeError(w, http.StatusBadRequest, "lead could not be captured")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": lead.ID, "status": lead.Status})
}

func (h *Handler) GetPublicLeadCaptureConfig(w http.ResponseWriter, r *http.Request) {
	config, err := h.brands.GetPublicLeadCaptureConfig(r.Context(), chi.URLParam(r, "formKey"))
	if err != nil {
		writeError(w, http.StatusNotFound, "lead capture form not found")
		return
	}
	writeJSON(w, http.StatusOK, config)
}

func (h *Handler) GetLead(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "leadID")
	if !ok {
		return
	}
	lead, err := h.leads.GetLead(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "lead not found")
		return
	}
	writeJSON(w, http.StatusOK, lead)
}

func (h *Handler) UpdateLead(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "leadID")
	if !ok {
		return
	}
	var input ports.LeadUpdateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	lead, err := h.leads.UpdateLead(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lead)
}

func (h *Handler) AssignLead(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "leadID")
	if !ok {
		return
	}
	var input struct {
		AssignedToUserID string `json:"assigned_to_user_id"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	var assignedToUserID *uuid.UUID
	if strings.TrimSpace(input.AssignedToUserID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(input.AssignedToUserID))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid assignee")
			return
		}
		assignedToUserID = &parsed
	}
	lead, err := h.leads.AssignLead(r.Context(), tenantID, id, assignedToUserID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lead)
}

func (h *Handler) QualifyLead(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "leadID")
	if !ok {
		return
	}
	lead, err := h.leads.QualifyLead(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lead)
}

func (h *Handler) RejectLead(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "leadID")
	if !ok {
		return
	}
	var input struct {
		Reason string `json:"reason"`
	}
	if r.Body != nil && r.ContentLength != 0 && !decodeJSON(w, r, &input) {
		return
	}
	lead, err := h.leads.RejectLead(r.Context(), tenantID, id, input.Reason)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lead)
}

func (h *Handler) MarkLeadSpam(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "leadID")
	if !ok {
		return
	}
	var input struct {
		Reason string `json:"reason"`
	}
	if r.Body != nil && r.ContentLength != 0 && !decodeJSON(w, r, &input) {
		return
	}
	lead, err := h.leads.MarkLeadSpam(r.Context(), tenantID, id, input.Reason)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lead)
}

func (h *Handler) ConvertLead(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "leadID")
	if !ok {
		return
	}
	var input ports.LeadConvertInput
	if r.Body != nil && r.ContentLength != 0 && !decodeJSON(w, r, &input) {
		return
	}
	lead, err := h.leads.ConvertLead(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lead)
}

func (h *Handler) ArchiveLead(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "leadID")
	if !ok {
		return
	}
	if err := h.leads.ArchiveLead(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "lead not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListCompanies(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.companies.ListCompanies(r.Context(), tenantID, listOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "companies unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateCompany(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.CompanyCreateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	company, err := h.companies.CreateCompany(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, company)
}

func (h *Handler) GetCompany(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "companyID")
	if !ok {
		return
	}
	company, err := h.companies.GetCompany(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "company not found")
		return
	}
	writeJSON(w, http.StatusOK, company)
}

func (h *Handler) UpdateCompany(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "companyID")
	if !ok {
		return
	}
	var input ports.CompanyUpdateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	company, err := h.companies.UpdateCompany(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, company)
}

func (h *Handler) ArchiveCompany(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "companyID")
	if !ok {
		return
	}
	if err := h.companies.ArchiveCompany(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "company not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListContacts(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.contacts.ListContacts(r.Context(), tenantID, listOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "contacts unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateContact(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.ContactCreateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	contact, err := h.contacts.CreateContact(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, contact)
}

func (h *Handler) GetContact(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "contactID")
	if !ok {
		return
	}
	contact, err := h.contacts.GetContact(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "contact not found")
		return
	}
	writeJSON(w, http.StatusOK, contact)
}

func (h *Handler) UpdateContact(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "contactID")
	if !ok {
		return
	}
	var input ports.ContactUpdateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	contact, err := h.contacts.UpdateContact(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, contact)
}

func (h *Handler) ArchiveContact(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "contactID")
	if !ok {
		return
	}
	if err := h.contacts.ArchiveContact(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "contact not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListPipelines(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	pipelines, err := h.pipelines.ListPipelines(r.Context(), tenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "pipelines unavailable")
		return
	}
	writeJSON(w, http.StatusOK, pipelines)
}

func (h *Handler) GetDefaultPipeline(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	pipeline, err := h.pipelines.GetDefaultPipeline(r.Context(), tenantID)
	if err != nil {
		writeError(w, http.StatusNotFound, "default pipeline not found")
		return
	}
	writeJSON(w, http.StatusOK, pipeline)
}

func (h *Handler) EnsureDefaultPipeline(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	pipeline, err := h.pipelines.EnsureDefaultPipeline(r.Context(), tenantID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "default pipeline unavailable")
		return
	}
	writeJSON(w, http.StatusOK, pipeline)
}

func (h *Handler) ListDeals(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.deals.ListDeals(r.Context(), tenantID, listOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "deals unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateDeal(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.DealCreateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	deal, err := h.deals.CreateDeal(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, deal)
}

func (h *Handler) GetDeal(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "dealID")
	if !ok {
		return
	}
	deal, err := h.deals.GetDeal(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "deal not found")
		return
	}
	writeJSON(w, http.StatusOK, deal)
}

func (h *Handler) UpdateDeal(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "dealID")
	if !ok {
		return
	}
	var input ports.DealUpdateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	deal, err := h.deals.UpdateDeal(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, deal)
}

func (h *Handler) MoveDeal(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "dealID")
	if !ok {
		return
	}
	var input ports.DealMoveInput
	if !decodeJSON(w, r, &input) {
		return
	}
	deal, err := h.deals.MoveDealStage(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, deal)
}

func (h *Handler) MarkDealWon(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "dealID")
	if !ok {
		return
	}
	deal, err := h.deals.MarkDealWon(r.Context(), tenantID, id, nil)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, deal)
}

func (h *Handler) MarkDealLost(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "dealID")
	if !ok {
		return
	}
	var input ports.DealLostInput
	if !decodeJSON(w, r, &input) {
		return
	}
	deal, err := h.deals.MarkDealLost(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, deal)
}

func (h *Handler) ArchiveDeal(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "dealID")
	if !ok {
		return
	}
	if err := h.deals.ArchiveDeal(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "deal not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListDealStageHistory(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "dealID")
	if !ok {
		return
	}
	history, err := h.deals.ListDealStageHistory(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "stage history unavailable")
		return
	}
	writeJSON(w, http.StatusOK, history)
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.tasks.ListTasks(r.Context(), tenantID, taskListOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "tasks unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.TaskCreateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	task, err := h.tasks.CreateTask(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "taskID")
	if !ok {
		return
	}
	task, err := h.tasks.GetTask(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "taskID")
	if !ok {
		return
	}
	var input ports.TaskUpdateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	task, err := h.tasks.UpdateTask(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) CompleteTask(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "taskID")
	if !ok {
		return
	}
	var input ports.TaskCompleteInput
	if r.Body != nil && r.ContentLength != 0 && !decodeJSON(w, r, &input) {
		return
	}
	task, err := h.tasks.CompleteTask(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) CancelTask(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "taskID")
	if !ok {
		return
	}
	task, err := h.tasks.CancelTask(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) ArchiveTask(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "taskID")
	if !ok {
		return
	}
	if err := h.tasks.ArchiveTask(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListInboxThreads(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.inbox.ListInboxThreads(r.Context(), tenantID, inboxThreadListOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "inbox unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateInboxEvent(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.InboxMessageEventInput
	if !decodeJSON(w, r, &input) {
		return
	}
	thread, message, err := h.inbox.IngestMessageEvent(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"thread": thread, "message": message})
}

func (h *Handler) GetInboxThread(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "threadID")
	if !ok {
		return
	}
	thread, err := h.inbox.GetInboxThread(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "inbox thread not found")
		return
	}
	writeJSON(w, http.StatusOK, thread)
}

func (h *Handler) UpdateInboxThread(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "threadID")
	if !ok {
		return
	}
	var input ports.InboxThreadUpdateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	thread, err := h.inbox.UpdateInboxThread(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, thread)
}

func (h *Handler) MarkInboxThreadRead(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "threadID")
	if !ok {
		return
	}
	thread, err := h.inbox.MarkInboxThreadRead(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, thread)
}

func (h *Handler) ArchiveInboxThread(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "threadID")
	if !ok {
		return
	}
	if err := h.inbox.ArchiveInboxThread(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "inbox thread not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListInboxMessages(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "threadID")
	if !ok {
		return
	}
	result, err := h.inbox.ListInboxMessages(r.Context(), tenantID, id, listOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "inbox messages unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) SendInboxReply(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "threadID")
	if !ok {
		return
	}
	var input ports.InboxReplyInput
	if !decodeJSON(w, r, &input) {
		return
	}
	thread, message, err := h.inbox.SendInboxReply(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"thread": thread, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dest any) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return false
	}
	return true
}

func currentTenant(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	tenantID, err := uuid.Parse(identityhttp.GetTenantID(r.Context()))
	if err != nil || tenantID == uuid.Nil {
		writeError(w, http.StatusUnauthorized, "tenant context required")
		return uuid.Nil, false
	}
	return tenantID, true
}

func currentTenantAndID(w http.ResponseWriter, r *http.Request, param string) (uuid.UUID, uuid.UUID, bool) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	id, err := uuid.Parse(chi.URLParam(r, param))
	if err != nil || id == uuid.Nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return uuid.Nil, uuid.Nil, false
	}
	return tenantID, id, true
}

func listOptions(r *http.Request) ports.ListOptions {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page > 0 && offset == 0 {
		if limit <= 0 {
			limit = 25
		}
		offset = (page - 1) * limit
	}
	return ports.ListOptions{
		Search: r.URL.Query().Get("search"),
		Limit:  limit,
		Offset: offset,
	}
}

func leadListOptions(r *http.Request) ports.LeadListOptions {
	return ports.LeadListOptions{
		ListOptions: listOptions(r),
		Status:      r.URL.Query().Get("status"),
		Source:      r.URL.Query().Get("source"),
	}
}

func automationEventListOptions(r *http.Request) ports.AutomationEventListOptions {
	return ports.AutomationEventListOptions{
		ListOptions: listOptions(r),
		Status:      r.URL.Query().Get("status"),
		EventType:   r.URL.Query().Get("event_type"),
	}
}

func taskListOptions(r *http.Request) ports.TaskListOptions {
	return ports.TaskListOptions{
		ListOptions: listOptions(r),
		Status:      r.URL.Query().Get("status"),
		Due:         r.URL.Query().Get("due"),
	}
}

func inboxThreadListOptions(r *http.Request) ports.InboxThreadListOptions {
	return ports.InboxThreadListOptions{
		ListOptions: listOptions(r),
		Status:      r.URL.Query().Get("status"),
		Channel:     r.URL.Query().Get("channel"),
	}
}

func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		if comma := strings.Index(forwarded, ","); comma >= 0 {
			return strings.TrimSpace(forwarded[:comma])
		}
		return strings.TrimSpace(forwarded)
	}
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return strings.TrimSpace(realIP)
	}
	return r.RemoteAddr
}

func requestOrigin(r *http.Request) string {
	if forwarded := r.Header.Get("X-Citual-Origin"); forwarded != "" {
		return forwarded
	}
	if forwarded := r.Header.Get("X-Forwarded-Origin"); forwarded != "" {
		return forwarded
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		return origin
	}
	return r.Header.Get("Referer")
}

func dropConnection(w http.ResponseWriter) {
	if hijacker, ok := w.(http.Hijacker); ok {
		conn, _, err := hijacker.Hijack()
		if err == nil {
			_ = conn.Close()
			return
		}
	}
	w.WriteHeader(http.StatusForbidden)
}

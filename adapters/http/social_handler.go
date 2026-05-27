package http

import (
	"net/http"
	"time"

	"github.com/ranakdinesh/spur-engage/core/ports"
)

func (h *Handler) ListSocialAccounts(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.social.ListSocialAccounts(r.Context(), tenantID, socialAccountListOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "social accounts unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateSocialAccount(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.SocialAccountInput
	if !decodeJSON(w, r, &input) {
		return
	}
	account, err := h.social.CreateSocialAccount(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, account)
}

func (h *Handler) GetSocialAccount(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "accountID")
	if !ok {
		return
	}
	account, err := h.social.GetSocialAccount(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "social account not found")
		return
	}
	writeJSON(w, http.StatusOK, account)
}

func (h *Handler) UpdateSocialAccount(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "accountID")
	if !ok {
		return
	}
	var input ports.SocialAccountInput
	if !decodeJSON(w, r, &input) {
		return
	}
	account, err := h.social.UpdateSocialAccount(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, account)
}

func (h *Handler) ArchiveSocialAccount(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "accountID")
	if !ok {
		return
	}
	if err := h.social.ArchiveSocialAccount(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "social account not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListSocialContentPillars(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.social.ListSocialContentPillars(r.Context(), tenantID, listOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "social pillars unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateSocialContentPillar(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.SocialContentPillarInput
	if !decodeJSON(w, r, &input) {
		return
	}
	pillar, err := h.social.CreateSocialContentPillar(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, pillar)
}

func (h *Handler) UpdateSocialContentPillar(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "pillarID")
	if !ok {
		return
	}
	var input ports.SocialContentPillarInput
	if !decodeJSON(w, r, &input) {
		return
	}
	pillar, err := h.social.UpdateSocialContentPillar(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, pillar)
}

func (h *Handler) ArchiveSocialContentPillar(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "pillarID")
	if !ok {
		return
	}
	if err := h.social.ArchiveSocialContentPillar(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "social pillar not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListSocialContentBriefs(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.social.ListSocialContentBriefs(r.Context(), tenantID, socialContentBriefListOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "social content briefs unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateSocialContentBrief(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.SocialContentBriefInput
	if !decodeJSON(w, r, &input) {
		return
	}
	brief, err := h.social.CreateSocialContentBrief(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, brief)
}

func (h *Handler) GetSocialContentBrief(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "briefID")
	if !ok {
		return
	}
	brief, err := h.social.GetSocialContentBrief(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "social content brief not found")
		return
	}
	writeJSON(w, http.StatusOK, brief)
}

func (h *Handler) UpdateSocialContentBrief(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "briefID")
	if !ok {
		return
	}
	var input ports.SocialContentBriefInput
	if !decodeJSON(w, r, &input) {
		return
	}
	brief, err := h.social.UpdateSocialContentBrief(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, brief)
}

func (h *Handler) ArchiveSocialContentBrief(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "briefID")
	if !ok {
		return
	}
	if err := h.social.ArchiveSocialContentBrief(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "social content brief not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CreateSocialContentPackage(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.SocialContentPackageInput
	if !decodeJSON(w, r, &input) {
		return
	}
	post, err := h.social.CreateSocialContentPackage(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, post)
}

func (h *Handler) CreateSocialContentPackageFromBrief(w http.ResponseWriter, r *http.Request) {
	tenantID, briefID, ok := currentTenantAndID(w, r, "briefID")
	if !ok {
		return
	}
	var input ports.SocialContentPackageInput
	if !decodeJSON(w, r, &input) {
		return
	}
	input.BriefID = &briefID
	post, err := h.social.CreateSocialContentPackage(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, post)
}

func (h *Handler) ListSocialPosts(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.social.ListSocialPosts(r.Context(), tenantID, socialPostListOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "social posts unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) ListSocialAssets(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.social.ListSocialAssets(r.Context(), tenantID, socialAssetListOptions(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "social assets unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateSocialAsset(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.SocialAssetInput
	if !decodeJSON(w, r, &input) {
		return
	}
	asset, err := h.social.CreateSocialAsset(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, asset)
}

func (h *Handler) ListSocialCalendar(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	result, err := h.social.ListSocialPostsForCalendar(r.Context(), tenantID, socialCalendarOptions(r))
	if err != nil {
		writeError(w, http.StatusBadRequest, "social calendar unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateSocialPost(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := currentTenant(w, r)
	if !ok {
		return
	}
	var input ports.SocialPostInput
	if !decodeJSON(w, r, &input) {
		return
	}
	post, err := h.social.CreateSocialPost(r.Context(), tenantID, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, post)
}

func (h *Handler) GetSocialPost(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "postID")
	if !ok {
		return
	}
	post, err := h.social.GetSocialPost(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "social post not found")
		return
	}
	writeJSON(w, http.StatusOK, post)
}

func (h *Handler) UpdateSocialPost(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "postID")
	if !ok {
		return
	}
	var input ports.SocialPostInput
	if !decodeJSON(w, r, &input) {
		return
	}
	post, err := h.social.UpdateSocialPost(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, post)
}

func (h *Handler) SubmitSocialPostForReview(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "postID")
	if !ok {
		return
	}
	post, err := h.social.SubmitSocialPostForReview(r.Context(), tenantID, id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, post)
}

func (h *Handler) ApproveSocialPost(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "postID")
	if !ok {
		return
	}
	var input ports.SocialPostApprovalInput
	if !decodeJSON(w, r, &input) {
		return
	}
	post, err := h.social.ApproveSocialPost(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, post)
}

func (h *Handler) ScheduleSocialPost(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "postID")
	if !ok {
		return
	}
	var input struct {
		ScheduledAt time.Time `json:"scheduled_at"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	post, err := h.social.ScheduleSocialPost(r.Context(), tenantID, id, input.ScheduledAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, post)
}

func (h *Handler) RecordSocialPostChannelResult(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "channelID")
	if !ok {
		return
	}
	var input ports.SocialPostPublishResultInput
	if !decodeJSON(w, r, &input) {
		return
	}
	channel, err := h.social.RecordSocialPostChannelResult(r.Context(), tenantID, id, input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, channel)
}

func (h *Handler) ArchiveSocialPost(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := currentTenantAndID(w, r, "postID")
	if !ok {
		return
	}
	if err := h.social.ArchiveSocialPost(r.Context(), tenantID, id); err != nil {
		writeError(w, http.StatusNotFound, "social post not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func socialAccountListOptions(r *http.Request) ports.SocialAccountListOptions {
	return ports.SocialAccountListOptions{
		ListOptions: listOptions(r),
		Provider:    r.URL.Query().Get("provider"),
	}
}

func socialPostListOptions(r *http.Request) ports.SocialPostListOptions {
	return ports.SocialPostListOptions{
		ListOptions: listOptions(r),
		Status:      r.URL.Query().Get("status"),
	}
}

func socialContentBriefListOptions(r *http.Request) ports.SocialContentBriefListOptions {
	return ports.SocialContentBriefListOptions{
		ListOptions: listOptions(r),
		Status:      r.URL.Query().Get("status"),
	}
}

func socialAssetListOptions(r *http.Request) ports.SocialAssetListOptions {
	return ports.SocialAssetListOptions{
		ListOptions: listOptions(r),
		AssetType:   r.URL.Query().Get("asset_type"),
	}
}

func socialCalendarOptions(r *http.Request) ports.SocialCalendarOptions {
	opt := listOptions(r)
	if opt.Limit <= 0 {
		opt.Limit = 100
	}
	now := time.Now().UTC()
	startAt := now.AddDate(0, 0, -30)
	endAt := now.AddDate(0, 0, 90)
	if raw := r.URL.Query().Get("start_at"); raw != "" {
		if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
			startAt = parsed
		}
	}
	if raw := r.URL.Query().Get("end_at"); raw != "" {
		if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
			endAt = parsed
		}
	}
	return ports.SocialCalendarOptions{ListOptions: opt, StartAt: startAt, EndAt: endAt}
}

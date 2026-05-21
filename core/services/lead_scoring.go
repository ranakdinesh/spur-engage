package services

import (
	"strings"

	"github.com/ranakdinesh/spur-engage/core/domain"
	"github.com/ranakdinesh/spur-engage/core/ports"
)

func scoreLeadInput(input ports.LeadCreateInput, email, phone *string, consentStatus string, interestArea domain.LeadInterestArea, source domain.LeadSource) (int, map[string]any) {
	score := 0
	signals := map[string]any{}

	if email != nil {
		score += 15
		signals["has_email"] = true
		if isFreeEmailDomain(*email) {
			score -= 5
			signals["free_email_domain"] = true
		} else {
			score += 5
			signals["business_email_domain"] = true
		}
	}
	if phone != nil {
		score += 15
		signals["has_phone"] = true
	}
	if trimStringPtr(input.CompanyName) != "" {
		score += 10
		signals["has_company"] = true
	}
	if trimStringPtr(input.Website) != "" {
		score += 8
		signals["has_website"] = true
	}
	if trimStringPtr(input.Country) != "" {
		score += 4
		signals["has_country"] = true
	}

	message := trimStringPtr(input.Message)
	switch {
	case len(message) >= 120:
		score += 20
		signals["message_depth"] = "strong"
	case len(message) >= 40:
		score += 12
		signals["message_depth"] = "usable"
	case len(message) >= 12:
		score += 5
		signals["message_depth"] = "thin"
	default:
		score -= 5
		signals["message_depth"] = "missing"
	}

	switch interestArea {
	case domain.LeadInterestSecurity, domain.LeadInterestAutomation, domain.LeadInterestMarketing:
		score += 10
		signals["interest_clarity"] = "clear"
	case domain.LeadInterestMixed:
		score += 8
		signals["interest_clarity"] = "mixed"
	default:
		signals["interest_clarity"] = "unknown"
	}

	if consentStatus == "granted" {
		score += 8
		signals["consent"] = "granted"
	}
	if trimStringPtr(input.BudgetRange) != "" {
		score += 8
		signals["has_budget"] = true
	}
	if trimStringPtr(input.Timeline) != "" {
		score += 6
		signals["has_timeline"] = true
	}
	if trimStringPtr(input.UTMSource) != "" || trimStringPtr(input.UTMCampaign) != "" {
		score += 4
		signals["has_campaign_attribution"] = true
	}
	if source == domain.LeadSourceReferral || source == domain.LeadSourceWhatsApp || source == domain.LeadSourceEmail {
		score += 5
		signals["trusted_source"] = string(source)
	}
	if countURLs(strings.ToLower(message)) > 2 {
		score -= 15
		signals["many_links"] = true
	}
	if email == nil && phone == nil {
		score -= 20
		signals["missing_contact_identity"] = true
	}

	score = clampScore(score)
	signals["score"] = score
	signals["priority"] = string(priorityForLeadScore(score))
	return score, signals
}

func priorityForLeadScore(score int) domain.LeadPriority {
	switch {
	case score >= 90:
		return domain.LeadPriorityUrgent
	case score >= 65:
		return domain.LeadPriorityHigh
	case score >= 30:
		return domain.LeadPriorityMedium
	default:
		return domain.LeadPriorityLow
	}
}

func isFreeEmailDomain(email string) bool {
	at := strings.LastIndex(email, "@")
	if at < 0 || at == len(email)-1 {
		return false
	}
	domainName := strings.ToLower(strings.TrimSpace(email[at+1:]))
	switch domainName {
	case "gmail.com", "googlemail.com", "yahoo.com", "yahoo.co.in", "outlook.com", "hotmail.com", "live.com", "icloud.com", "aol.com", "proton.me", "protonmail.com":
		return true
	default:
		return false
	}
}

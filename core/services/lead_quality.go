package services

import (
	"errors"
	"strings"
	"unicode"
)

var (
	ErrDisposableEmail = errors.New("engage: disposable email is not allowed")
	ErrInvalidPhone    = errors.New("engage: invalid phone number")
)

var disposableEmailDomains = map[string]struct{}{
	"10minutemail.com":  {},
	"20minutemail.com":  {},
	"33mail.com":        {},
	"anonaddy.com":      {},
	"burnermail.io":     {},
	"dispostable.com":   {},
	"emailondeck.com":   {},
	"fakeinbox.com":     {},
	"getnada.com":       {},
	"guerrillamail.com": {},
	"guerrillamail.net": {},
	"maildrop.cc":       {},
	"mailinator.com":    {},
	"moakt.com":         {},
	"sharklasers.com":   {},
	"temp-mail.org":     {},
	"tempmail.com":      {},
	"tempmail.net":      {},
	"throwawaymail.com": {},
	"trashmail.com":     {},
	"yopmail.com":       {},
	"yopmail.fr":        {},
	"yopmail.net":       {},
}

func normalizeLeadEmail(value *string) (*string, error) {
	email := lowerPtr(value)
	if email == nil {
		return nil, nil
	}
	at := strings.LastIndex(*email, "@")
	if at <= 0 || at == len(*email)-1 {
		return nil, ErrInvalidInput
	}
	domainName := strings.Trim(strings.ToLower((*email)[at+1:]), ".")
	if domainName == "" || !strings.Contains(domainName, ".") {
		return nil, ErrInvalidInput
	}
	if _, blocked := disposableEmailDomains[domainName]; blocked {
		return nil, ErrDisposableEmail
	}
	return email, nil
}

func normalizeLeadPhone(value *string, country *string) (*string, error) {
	phone := trimPtr(value)
	if phone == nil {
		return nil, nil
	}
	normalized, err := normalizePhoneString(*phone, country)
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}

func normalizePhoneString(value string, country *string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ErrInvalidPhone
	}
	hasLeadingPlus := strings.HasPrefix(value, "+")
	var digits strings.Builder
	for i, r := range value {
		switch {
		case unicode.IsDigit(r):
			digits.WriteRune(r)
		case r == '+' && i == 0:
		case r == ' ' || r == '-' || r == '(' || r == ')' || r == '.':
		default:
			return "", ErrInvalidPhone
		}
	}
	digitText := digits.String()
	if strings.HasPrefix(digitText, "00") && !hasLeadingPlus {
		hasLeadingPlus = true
		digitText = strings.TrimPrefix(digitText, "00")
	}
	if len(digitText) < 7 || len(digitText) > 15 {
		return "", ErrInvalidPhone
	}
	if hasLeadingPlus {
		return "+" + digitText, nil
	}
	if isIndiaCountry(country) && len(digitText) == 10 {
		return "+91" + digitText, nil
	}
	return digitText, nil
}

func isIndiaCountry(country *string) bool {
	if country == nil {
		return false
	}
	value := strings.TrimSpace(strings.ToLower(*country))
	return value == "in" || value == "ind" || value == "india"
}

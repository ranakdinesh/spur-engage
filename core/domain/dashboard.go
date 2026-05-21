package domain

import "time"

type DashboardSummary struct {
	GeneratedAt       time.Time `json:"generated_at"`
	TotalCompanies    int       `json:"total_companies"`
	TotalContacts     int       `json:"total_contacts"`
	NewContacts7Days  int       `json:"new_contacts_7_days"`
	OpenDeals         int       `json:"open_deals"`
	OpenDealValue     float64   `json:"open_deal_value"`
	StaleDeals        int       `json:"stale_deals"`
	OverdueTasks      int       `json:"overdue_tasks"`
	DueTodayTasks     int       `json:"due_today_tasks"`
	UnreadInbox       int       `json:"unread_inbox"`
	AttentionRequired int       `json:"attention_required"`
}

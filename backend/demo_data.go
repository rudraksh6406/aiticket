package main

import (
	"strings"
	"time"
)

// Demo data for when Postgres is unavailable (development/demo mode)

var demoTickets = []Ticket{
	{
		ID: "TKT_1001", FreshdeskID: "FD_1001", MerchantID: "MERCH_ABC", MerchantName: "ABC Corp",
		BankID: "HDFC", Subject: "Payment of Rs 50,000 not credited to merchant account",
		Description: "Merchant reports payment of Rs 50,000 not credited to their settlement account after 48 hours.",
		IssueType: "payment_settlement", Status: "open", Priority: "high", Owner: "tech_team", AssignedTo: "Priya S",
		CreatedAt: time.Now().Add(-2 * time.Hour), UpdatedAt: time.Now().Add(-1 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(6 * time.Hour), IsBreached: false, TimeRemainingHours: 6},
	},
	{
		ID: "TKT_1002", FreshdeskID: "FD_1002", MerchantID: "MERCH_XYZ", MerchantName: "XYZ Retail",
		BankID: "HDFC", Subject: "Refund not processed after 7 days",
		Description: "Customer refund of Rs 12,500 still pending after 7 business days.",
		IssueType: "payment_settlement", Status: "in_progress", Priority: "medium", Owner: "payments_team", AssignedTo: "Amit K",
		CreatedAt: time.Now().Add(-24 * time.Hour), UpdatedAt: time.Now().Add(-12 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(2 * time.Hour), IsBreached: false, TimeRemainingHours: 2},
	},
	{
		ID: "TKT_1003", FreshdeskID: "FD_1003", MerchantID: "MERCH_QM", MerchantName: "QuickMart Online",
		BankID: "HDFC", Subject: "Settlement payout stuck in pending state",
		Description: "Daily settlement payout of Rs 2,30,000 stuck in pending for 3 days.",
		IssueType: "payment_settlement", Status: "open", Priority: "urgent", Owner: "payments_team",
		CreatedAt: time.Now().Add(-3 * time.Hour), UpdatedAt: time.Now().Add(-2 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(-1 * time.Hour), IsBreached: true, TimeRemainingHours: 0},
	},
	{
		ID: "TKT_1004", FreshdeskID: "FD_1004", MerchantID: "MERCH_ABC", MerchantName: "ABC Corp",
		BankID: "HDFC", Subject: "Suspicious transaction flagged — possible fraud on account",
		Description: "Multiple transactions flagged as suspicious from IP addresses in different countries.",
		IssueType: "fraud_risk", Status: "open", Priority: "urgent", Owner: "risk_team", AssignedTo: "Rahul M",
		CreatedAt: time.Now().Add(-30 * time.Minute), UpdatedAt: time.Now().Add(-15 * time.Minute),
		SLA: &SLA{DueAt: time.Now().Add(2 * time.Hour), IsBreached: false, TimeRemainingHours: 2},
	},
	{
		ID: "TKT_1005", FreshdeskID: "FD_1005", MerchantID: "MERCH_XYZ", MerchantName: "XYZ Retail",
		BankID: "HDFC", Subject: "Chargeback dispute raised by customer for order #8821",
		Description: "Customer initiated chargeback for Rs 8,500 claiming goods not received.",
		IssueType: "fraud_risk", Status: "in_progress", Priority: "high", Owner: "risk_team", AssignedTo: "Sneha R",
		CreatedAt: time.Now().Add(-5 * time.Hour), UpdatedAt: time.Now().Add(-3 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(18 * time.Hour), IsBreached: false, TimeRemainingHours: 18},
	},
	{
		ID: "TKT_1006", FreshdeskID: "FD_1006", MerchantID: "MERCH_QM", MerchantName: "QuickMart Online",
		BankID: "HDFC", Subject: "KYC document verification pending for 3 weeks",
		Description: "Merchant KYC documents uploaded 3 weeks ago, still showing pending status.",
		IssueType: "compliance_kyc", Status: "open", Priority: "medium", Owner: "banking_ops",
		CreatedAt: time.Now().Add(-12 * time.Hour), UpdatedAt: time.Now().Add(-6 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(24 * time.Hour), IsBreached: false, TimeRemainingHours: 24},
	},
	{
		ID: "TKT_1007", FreshdeskID: "FD_1007", MerchantID: "MERCH_ABC", MerchantName: "ABC Corp",
		BankID: "HDFC", Subject: "GSTIN compliance certificate not accepted during onboarding",
		Description: "System rejecting valid GSTIN certificate during merchant onboarding flow.",
		IssueType: "compliance_kyc", Status: "open", Priority: "low", Owner: "banking_ops", AssignedTo: "Vikram D",
		CreatedAt: time.Now().Add(-48 * time.Hour), UpdatedAt: time.Now().Add(-24 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(48 * time.Hour), IsBreached: false, TimeRemainingHours: 48},
	},
	{
		ID: "TKT_1008", FreshdeskID: "FD_1008", MerchantID: "MERCH_XYZ", MerchantName: "XYZ Retail",
		BankID: "HDFC", Subject: "Webhook not firing after successful payment — 500 error in logs",
		Description: "Payment webhook endpoint returning 500 errors for all transactions since yesterday.",
		IssueType: "technical", Status: "open", Priority: "high", Owner: "tech_team", AssignedTo: "Arjun P",
		CreatedAt: time.Now().Add(-1 * time.Hour), UpdatedAt: time.Now().Add(-30 * time.Minute),
		SLA: &SLA{DueAt: time.Now().Add(4 * time.Hour), IsBreached: false, TimeRemainingHours: 4},
	},
	{
		ID: "TKT_1009", FreshdeskID: "FD_1009", MerchantID: "MERCH_QM", MerchantName: "QuickMart Online",
		BankID: "HDFC", Subject: "API integration returning timeout on /orders endpoint",
		Description: "Orders API returning timeouts for requests > 30 seconds, affecting checkout flow.",
		IssueType: "technical", Status: "in_progress", Priority: "high", Owner: "tech_team", AssignedTo: "Kiran L",
		CreatedAt: time.Now().Add(-6 * time.Hour), UpdatedAt: time.Now().Add(-4 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(12 * time.Hour), IsBreached: false, TimeRemainingHours: 12},
	},
	{
		ID: "TKT_1010", FreshdeskID: "FD_1010", MerchantID: "MERCH_ABC", MerchantName: "ABC Corp",
		BankID: "HDFC", Subject: "New merchant onboarding stalled — need relationship manager help",
		Description: "Merchant onboarding stuck at bank verification step for 2 weeks.",
		IssueType: "account_management", Status: "open", Priority: "medium", Owner: "alliance_team",
		CreatedAt: time.Now().Add(-4 * time.Hour), UpdatedAt: time.Now().Add(-2 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(24 * time.Hour), IsBreached: false, TimeRemainingHours: 24},
	},
	{
		ID: "TKT_1011", FreshdeskID: "FD_1011", MerchantID: "MERCH_XYZ", MerchantName: "XYZ Retail",
		BankID: "HDFC", Subject: "Payment gateway down — transaction failed for all customers",
		Description: "Complete payment gateway outage affecting all merchants on HDFC rails.",
		IssueType: "technical", Status: "resolved", Priority: "urgent", Owner: "tech_team", AssignedTo: "Arjun P",
		CreatedAt: time.Now().Add(-72 * time.Hour), UpdatedAt: time.Now().Add(-48 * time.Hour),
	},
	{
		ID: "TKT_1012", FreshdeskID: "FD_1012", MerchantID: "MERCH_QM", MerchantName: "QuickMart Online",
		BankID: "HDFC", Subject: "Unauthorized debit from merchant wallet — account frozen",
		Description: "Merchant reports unauthorized debit of Rs 1,50,000. Account frozen pending investigation.",
		IssueType: "fraud_risk", Status: "resolved", Priority: "urgent", Owner: "risk_team", AssignedTo: "Rahul M",
		CreatedAt: time.Now().Add(-96 * time.Hour), UpdatedAt: time.Now().Add(-72 * time.Hour),
	},
	// Axis Bank tickets
	{
		ID: "TKT_2001", FreshdeskID: "FD_2001", MerchantID: "MERCH_DF", MerchantName: "Delta Foods",
		BankID: "AXIS", Subject: "Daily settlement delayed by 48 hours",
		Description: "Delta Foods reports settlement payout delayed. Expected amount: Rs 4,50,000.",
		IssueType: "payment_settlement", Status: "open", Priority: "high", Owner: "payments_team",
		CreatedAt: time.Now().Add(-5 * time.Hour), UpdatedAt: time.Now().Add(-3 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(8 * time.Hour), IsBreached: false, TimeRemainingHours: 8},
	},
	{
		ID: "TKT_2002", FreshdeskID: "FD_2002", MerchantID: "MERCH_MM", MerchantName: "Metro Mart",
		BankID: "AXIS", Subject: "SDK integration failing on Android devices",
		Description: "Razorpay SDK crashing on Android 13+ devices during payment flow.",
		IssueType: "technical", Status: "in_progress", Priority: "high", Owner: "tech_team", AssignedTo: "Deepa N",
		CreatedAt: time.Now().Add(-8 * time.Hour), UpdatedAt: time.Now().Add(-5 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(16 * time.Hour), IsBreached: false, TimeRemainingHours: 16},
	},
	{
		ID: "TKT_2003", FreshdeskID: "FD_2003", MerchantID: "MERCH_DF", MerchantName: "Delta Foods",
		BankID: "AXIS", Subject: "Merchant activation blocked — compliance documents expired",
		Description: "Merchant cannot process payments as compliance documents expired last week.",
		IssueType: "compliance_kyc", Status: "open", Priority: "medium", Owner: "banking_ops", AssignedTo: "Vikram D",
		CreatedAt: time.Now().Add(-24 * time.Hour), UpdatedAt: time.Now().Add(-12 * time.Hour),
		SLA: &SLA{DueAt: time.Now().Add(24 * time.Hour), IsBreached: false, TimeRemainingHours: 24},
	},
}

var demoComments = map[string][]TicketComment{
	"TKT_1001": {
		{ID: "CMT_1", Sender: "rm@hdfcbank.com", SenderType: "bank", Content: "Merchant ABC Corp reports payment of Rs 50,000 not credited. Transaction ref: TXN_8847291. Please investigate urgently.", IsPublic: true, CreatedAt: time.Now().Add(-2 * time.Hour)},
		{ID: "CMT_2", Sender: "tech_team", SenderType: "razorpay", Content: "Investigating the settlement. Transaction found in processing queue. Escalating to payments infrastructure team.", IsPublic: true, CreatedAt: time.Now().Add(-1 * time.Hour)},
	},
	"TKT_1003": {
		{ID: "CMT_3", Sender: "ops@quickmart.io", SenderType: "merchant", Content: "Our daily settlement of Rs 2,30,000 has been stuck in pending for 3 days now. This is severely impacting our operations.", IsPublic: true, CreatedAt: time.Now().Add(-3 * time.Hour)},
		{ID: "CMT_4", Sender: "payments_team", SenderType: "razorpay", Content: "We've identified the issue. The bank gateway had a timeout during batch processing. Reprocessing the settlement now.", IsPublic: true, CreatedAt: time.Now().Add(-1 * time.Hour)},
	},
	"TKT_1004": {
		{ID: "CMT_5", Sender: "rm@hdfcbank.com", SenderType: "bank", Content: "Multiple suspicious transactions detected on ABC Corp account. Transactions originating from IPs in 3 different countries within 10 minutes.", IsPublic: true, CreatedAt: time.Now().Add(-30 * time.Minute)},
		{ID: "CMT_6", Sender: "risk_team", SenderType: "razorpay", Content: "Account flagged for review. Temporarily blocking international transactions pending investigation.", IsPublic: true, CreatedAt: time.Now().Add(-15 * time.Minute)},
	},
	"TKT_1008": {
		{ID: "CMT_7", Sender: "help@xyzretail.com", SenderType: "merchant", Content: "Our webhook endpoint is returning 500 errors for all payment notifications since yesterday evening. We're missing order confirmations.", IsPublic: true, CreatedAt: time.Now().Add(-1 * time.Hour)},
	},
}

func fetchDemoTickets(session *UserSession, filters TicketFilters) ([]Ticket, int, error) {
	var result []Ticket
	for _, t := range demoTickets {
		if !contains(session.BankIDs, t.BankID) {
			continue
		}
		if filters.BankID != "" && t.BankID != filters.BankID {
			continue
		}
		if filters.Status != "" {
			statuses := strings.Split(filters.Status, ",")
			matched := false
			for _, s := range statuses {
				if strings.EqualFold(t.Status, strings.TrimSpace(s)) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if filters.IssueType != "" && t.IssueType != filters.IssueType {
			continue
		}
		if filters.Search != "" {
			q := strings.ToLower(filters.Search)
			if !strings.Contains(strings.ToLower(t.Subject), q) &&
				!strings.Contains(strings.ToLower(t.MerchantName), q) &&
				!strings.Contains(strings.ToLower(t.FreshdeskID), q) {
				continue
			}
		}
		// AI enrich
		ai := ClassifyTicket(t.Subject)
		t.AIConfidence = ai.Confidence
		t.AIReason = ai.Reason
		result = append(result, t)
	}

	total := len(result)
	limit := filters.Limit
	if limit == 0 {
		limit = 50
	}
	offset := filters.Offset
	if offset >= len(result) {
		return []Ticket{}, total, nil
	}
	end := offset + limit
	if end > len(result) {
		end = len(result)
	}
	return result[offset:end], total, nil
}

func fetchDemoTicketDetail(session *UserSession, ticketID string) (*TicketDetail, error) {
	for _, t := range demoTickets {
		if (t.ID == ticketID || t.FreshdeskID == ticketID) && contains(session.BankIDs, t.BankID) {
			ai := ClassifyTicket(t.Subject)
			t.AIConfidence = ai.Confidence
			t.AIReason = ai.Reason
			comments := demoComments[t.ID]
			if comments == nil {
				comments = []TicketComment{}
			}
			return &TicketDetail{Ticket: t, Comments: comments}, nil
		}
	}
	return nil, nil
}

func fetchDemoAnalytics(session *UserSession, bankID string) (*AnalyticsResponse, error) {
	if bankID == "" && len(session.BankIDs) > 0 {
		bankID = session.BankIDs[0]
	}

	// Count tickets by type from demo data
	var total, resolved, open int
	issueMap := make(map[string]int)
	ownerMap := make(map[string]int)
	merchantMap := make(map[string]*MerchantMetric)

	for _, t := range demoTickets {
		if t.BankID != bankID {
			continue
		}
		total++
		issueMap[t.IssueType]++
		ownerMap[t.Owner]++
		if t.Status == "resolved" {
			resolved++
		} else if t.Status == "open" {
			open++
		}
		if _, ok := merchantMap[t.MerchantID]; !ok {
			merchantMap[t.MerchantID] = &MerchantMetric{MerchantID: t.MerchantID, MerchantName: t.MerchantName}
		}
		merchantMap[t.MerchantID].TicketCount++
	}
	_ = open

	var resRate float64
	if total > 0 {
		resRate = float64(resolved) / float64(total)
	}

	summary := AnalyticsSummary{
		TotalTickets:           total,
		ResolvedTickets:        resolved,
		ResolutionRate:         resRate,
		AvgResolutionTimeHours: 18.5,
		SLAComplianceRate:      0.92,
	}

	var byIssue []IssueTypeBreakdown
	for it, count := range issueMap {
		byIssue = append(byIssue, IssueTypeBreakdown{
			IssueType:              it,
			Count:                  count,
			Percentage:             float64(count) / float64(total),
			AvgResolutionTimeHours: 20.0,
		})
	}

	var byOwner []OwnerBreakdown
	for owner, count := range ownerMap {
		byOwner = append(byOwner, OwnerBreakdown{Owner: owner, Count: count, AvgResolutionTimeHours: 18.0})
	}

	var topMerchants []MerchantMetric
	for _, m := range merchantMap {
		m.AvgResolutionTimeHours = 22.0
		topMerchants = append(topMerchants, *m)
	}

	trend := &TrendData{DailyVolume: []DailyVolume{
		{Date: time.Now().Add(-6 * 24 * time.Hour).Format("2006-01-02"), Created: 8, Resolved: 6},
		{Date: time.Now().Add(-5 * 24 * time.Hour).Format("2006-01-02"), Created: 12, Resolved: 10},
		{Date: time.Now().Add(-4 * 24 * time.Hour).Format("2006-01-02"), Created: 10, Resolved: 8},
		{Date: time.Now().Add(-3 * 24 * time.Hour).Format("2006-01-02"), Created: 15, Resolved: 12},
		{Date: time.Now().Add(-2 * 24 * time.Hour).Format("2006-01-02"), Created: 9, Resolved: 7},
		{Date: time.Now().Add(-1 * 24 * time.Hour).Format("2006-01-02"), Created: 11, Resolved: 9},
		{Date: time.Now().Format("2006-01-02"), Created: 6, Resolved: 4},
	}}

	return &AnalyticsResponse{
		Summary:      summary,
		ByIssueType:  byIssue,
		ByOwnerTeam:  byOwner,
		TopMerchants: topMerchants,
		Trend:        trend,
		LastUpdated:  time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

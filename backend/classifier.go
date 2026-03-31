package main

import (
	"strings"
)

// ClassificationResult holds the AI team routing decision
type ClassificationResult struct {
	Team       string  `json:"team"`
	IssueType  string  `json:"issue_type"`
	Confidence float64 `json:"confidence"`
	Reason     string  `json:"reason"`
}

// TeamInfo holds display metadata about each team
type TeamInfo struct {
	DisplayName string `json:"display_name"`
	Emoji       string `json:"emoji"`
	Color       string `json:"color"`
}

// TeamRegistry maps team IDs to display info
var TeamRegistry = map[string]TeamInfo{
	"tech_team":   {DisplayName: "Tech Team", Emoji: "⚙️", Color: "#3b82f6"},
	"risk_team":   {DisplayName: "Risk Team", Emoji: "🛡️", Color: "#ef4444"},
	"banking_ops": {DisplayName: "Banking Ops", Emoji: "🏦", Color: "#8b5cf6"},
	"alliance_team": {DisplayName: "Alliance Team", Emoji: "🤝", Color: "#10b981"},
	"payments_team": {DisplayName: "Payments Team", Emoji: "💳", Color: "#f59e0b"},
}

type classificationRule struct {
	keywords  []string
	team      string
	issueType string
	reason    string
}

// Classification rules — ordered by specificity (most specific first)
var classificationRules = []classificationRule{
	{
		keywords: []string{
			"fraud", "suspicious", "unauthorized", "chargeback",
			"dispute", "stolen card", "hacked", "account compromised",
			"freeze account", "block", "scam",
		},
		team:      "risk_team",
		issueType: "fraud_risk",
		reason:    "Risk/fraud indicators found in ticket subject",
	},
	{
		keywords: []string{
			"kyc", "document", "compliance", "verification", "identity",
			"pan card", "aadhaar", "gstin", "certificate", "audit",
			"regulatory", "license",
		},
		team:      "banking_ops",
		issueType: "compliance_kyc",
		reason:    "KYC / compliance keywords detected",
	},
	{
		keywords: []string{
			"api", "webhook", "sdk", "integration", "timeout",
			"500 error", "404 error", "technical error", "bug",
			"http error", "connection refused", "null response",
		},
		team:      "tech_team",
		issueType: "technical",
		reason:    "Technical / API issue keywords detected",
	},
	{
		keywords: []string{
			"payment", "settlement", "payout", "refund", "not credited",
			"amount not received", "transaction failed", "debit failed",
			"credit pending", "money not transferred", "payment stuck",
		},
		team:      "payments_team",
		issueType: "payment_settlement",
		reason:    "Payment / settlement issue keywords detected",
	},
	{
		keywords: []string{
			"onboarding", "activation", "new merchant", "setup",
			"configure", "partnership", "relationship manager",
			"bank partner", "alliance", "go live",
		},
		team:      "alliance_team",
		issueType: "account_management",
		reason:    "Merchant onboarding / relationship keywords detected",
	},
}

// ClassifyTicket uses rule-based AI classification to route a ticket to the right team.
// It scores every rule by keyword match count so multi-keyword matches win.
func ClassifyTicket(subject string) ClassificationResult {
	lower := strings.ToLower(subject)

	best := ClassificationResult{
		Team:       "banking_ops",
		IssueType:  "general",
		Confidence: 0.40,
		Reason:     "No specific keywords matched — routed to Banking Ops as default",
	}

	for _, rule := range classificationRules {
		matchCount := 0
		for _, kw := range rule.keywords {
			if strings.Contains(lower, kw) {
				matchCount++
			}
		}
		if matchCount == 0 {
			continue
		}

		// Confidence: base 0.70, +0.07 per extra keyword match, capped at 0.97
		confidence := 0.70 + float64(matchCount-1)*0.07
		if confidence > 0.97 {
			confidence = 0.97
		}

		if confidence > best.Confidence {
			best = ClassificationResult{
				Team:       rule.team,
				IssueType:  rule.issueType,
				Confidence: confidence,
				Reason:     rule.reason,
			}
		}
	}

	return best
}

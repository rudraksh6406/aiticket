package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// TicketFilters holds query parameters for ticket listing
type TicketFilters struct {
	BankID    string
	Status    string
	IssueType string
	Search    string
	DateRange string
	Limit     int
	Offset    int
}

// FetchTickets returns tickets filtered by access scope and query params.
func FetchTickets(conn *pgx.Conn, session *UserSession, filters TicketFilters) ([]Ticket, int, error) {
	if conn == nil {
		return fetchDemoTickets(session, filters)
	}

	ctx := context.Background()

	// Build WHERE clause with access control
	query := `SELECT
		id::text, freshdesk_id, COALESCE(merchant_id::text,''), COALESCE(merchant_name,''),
		bank_id, subject, COALESCE(description,''), COALESCE(issue_type,''),
		status, priority, COALESCE(owner,''), COALESCE(assigned_to,''),
		created_at, updated_at, resolved_at, sla_due_at, sla_is_breached
	FROM tickets
	WHERE bank_id = ANY($1)
	ORDER BY created_at DESC
	LIMIT $2 OFFSET $3`

	limit := filters.Limit
	if limit == 0 {
		limit = 50
	}

	rows, err := conn.Query(ctx, query, session.BankIDs, limit, filters.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tickets []Ticket
	for rows.Next() {
		var t Ticket
		var resolvedAt *time.Time
		var slaDueAt *time.Time
		var slaBreached bool

		err := rows.Scan(
			&t.ID, &t.FreshdeskID, &t.MerchantID, &t.MerchantName,
			&t.BankID, &t.Subject, &t.Description, &t.IssueType,
			&t.Status, &t.Priority, &t.Owner, &t.AssignedTo,
			&t.CreatedAt, &t.UpdatedAt, &resolvedAt, &slaDueAt, &slaBreached,
		)
		if err != nil {
			return nil, 0, err
		}
		t.ResolvedAt = resolvedAt
		if slaDueAt != nil {
			t.SLA = CalculateSLA(*slaDueAt)
		}
		tickets = append(tickets, t)
	}

	// Count query
	var total int
	err = conn.QueryRow(ctx, `SELECT COUNT(*) FROM tickets WHERE bank_id = ANY($1)`, session.BankIDs).Scan(&total)
	if err != nil {
		total = len(tickets)
	}

	return tickets, total, nil
}

// FetchTicketByID returns a single ticket by ID with access control.
func FetchTicketByID(conn *pgx.Conn, session *UserSession, ticketID string) (*TicketDetail, error) {
	if conn == nil {
		return fetchDemoTicketDetail(session, ticketID)
	}

	ctx := context.Background()

	var t Ticket
	var resolvedAt *time.Time
	var slaDueAt *time.Time
	var slaBreached bool

	err := conn.QueryRow(ctx, `SELECT
		id::text, freshdesk_id, COALESCE(merchant_id::text,''), COALESCE(merchant_name,''),
		bank_id, subject, COALESCE(description,''), COALESCE(issue_type,''),
		status, priority, COALESCE(owner,''), COALESCE(assigned_to,''),
		created_at, updated_at, resolved_at, sla_due_at, sla_is_breached
	FROM tickets
	WHERE (id::text = $1 OR freshdesk_id = $1) AND bank_id = ANY($2)`,
		ticketID, session.BankIDs,
	).Scan(
		&t.ID, &t.FreshdeskID, &t.MerchantID, &t.MerchantName,
		&t.BankID, &t.Subject, &t.Description, &t.IssueType,
		&t.Status, &t.Priority, &t.Owner, &t.AssignedTo,
		&t.CreatedAt, &t.UpdatedAt, &resolvedAt, &slaDueAt, &slaBreached,
	)
	if err != nil {
		return nil, err
	}
	t.ResolvedAt = resolvedAt
	if slaDueAt != nil {
		t.SLA = CalculateSLA(*slaDueAt)
	}

	// Fetch comments (only public for bank users)
	commentQuery := `SELECT
		id::text, sender, COALESCE(sender_type,''), content, is_public, created_at
	FROM ticket_comments
	WHERE ticket_id = $1 AND is_public = TRUE
	ORDER BY created_at ASC`

	rows, err := conn.Query(ctx, commentQuery, t.ID)
	if err != nil {
		return &TicketDetail{Ticket: t}, nil
	}
	defer rows.Close()

	var comments []TicketComment
	for rows.Next() {
		var c TicketComment
		if err := rows.Scan(&c.ID, &c.Sender, &c.SenderType, &c.Content, &c.IsPublic, &c.CreatedAt); err != nil {
			continue
		}
		comments = append(comments, c)
	}

	return &TicketDetail{Ticket: t, Comments: comments}, nil
}

// FetchAnalytics returns aggregated ticket metrics for a bank.
func FetchAnalytics(conn *pgx.Conn, session *UserSession, bankID string, dateRange string) (*AnalyticsResponse, error) {
	if conn == nil {
		return fetchDemoAnalytics(session, bankID)
	}

	ctx := context.Background()

	// Summary
	var summary AnalyticsSummary
	err := conn.QueryRow(ctx, `SELECT
		COALESCE(SUM(total_tickets),0),
		COALESCE(SUM(resolved_tickets),0),
		COALESCE(AVG(avg_resolution_time_hours),0),
		COALESCE(AVG(sla_compliance_rate),0)
	FROM ticket_metrics WHERE bank_id = $1`, bankID).Scan(
		&summary.TotalTickets, &summary.ResolvedTickets,
		&summary.AvgResolutionTimeHours, &summary.SLAComplianceRate,
	)
	if err != nil {
		return fetchDemoAnalytics(session, bankID)
	}
	if summary.TotalTickets > 0 {
		summary.ResolutionRate = float64(summary.ResolvedTickets) / float64(summary.TotalTickets)
	}

	// By issue type
	rows, err := conn.Query(ctx, `SELECT
		issue_type, SUM(total_tickets), AVG(avg_resolution_time_hours)
	FROM ticket_metrics WHERE bank_id = $1
	GROUP BY issue_type ORDER BY SUM(total_tickets) DESC`, bankID)
	if err != nil {
		return fetchDemoAnalytics(session, bankID)
	}
	defer rows.Close()

	var byIssue []IssueTypeBreakdown
	for rows.Next() {
		var b IssueTypeBreakdown
		rows.Scan(&b.IssueType, &b.Count, &b.AvgResolutionTimeHours)
		if summary.TotalTickets > 0 {
			b.Percentage = float64(b.Count) / float64(summary.TotalTickets)
		}
		byIssue = append(byIssue, b)
	}

	// Trend (daily volume)
	trendRows, err := conn.Query(ctx, `SELECT
		date::text, total_tickets, resolved_tickets
	FROM ticket_metrics WHERE bank_id = $1
	ORDER BY date DESC LIMIT 30`, bankID)
	var dailyVol []DailyVolume
	if err == nil {
		defer trendRows.Close()
		for trendRows.Next() {
			var d DailyVolume
			trendRows.Scan(&d.Date, &d.Created, &d.Resolved)
			dailyVol = append(dailyVol, d)
		}
	}

	return &AnalyticsResponse{
		Summary:     summary,
		ByIssueType: byIssue,
		Trend:       &TrendData{DailyVolume: dailyVol},
		LastUpdated: time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// CalculateSLA computes SLA status from a deadline
func CalculateSLA(dueAt time.Time) *SLA {
	now := time.Now()
	if now.After(dueAt) {
		return &SLA{
			DueAt:              dueAt,
			IsBreached:         true,
			TimeRemainingHours: 0,
		}
	}
	remaining := dueAt.Sub(now).Hours()
	return &SLA{
		DueAt:              dueAt,
		IsBreached:         false,
		TimeRemainingHours: float64(int(remaining*10)) / 10,
	}
}

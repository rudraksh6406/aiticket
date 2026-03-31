package main

import "time"

// --- User Roles (RBAC) ---

type UserRole string

const (
	RoleBankRM              UserRole = "bank_rm"
	RoleBankRMManager       UserRole = "bank_rm_manager"
	RoleBankProductManager  UserRole = "bank_product_manager"
	RoleBankOperationsHead  UserRole = "bank_operations_head"
	RoleAllianceManager     UserRole = "razorpay_alliance_manager"
	RoleBankingOps          UserRole = "razorpay_banking_ops"
)

// --- Ticket Domain ---

type Ticket struct {
	ID           string     `json:"id"`
	FreshdeskID  string     `json:"freshdesk_id"`
	MerchantID   string     `json:"merchant_id"`
	MerchantName string     `json:"merchant_name"`
	BankID       string     `json:"bank_id"`
	Subject      string     `json:"subject"`
	Description  string     `json:"description,omitempty"`
	IssueType    string     `json:"issue_type"`
	Status       string     `json:"status"`
	Priority     string     `json:"priority"`
	Owner        string     `json:"owner"`
	AssignedTo   string     `json:"assigned_to,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	ResolvedAt   *time.Time `json:"resolved_at,omitempty"`
	SLA          *SLA       `json:"sla,omitempty"`
	// AI classification (enriched at runtime)
	AIConfidence float64 `json:"ai_confidence,omitempty"`
	AIReason     string  `json:"ai_reason,omitempty"`
}

type SLA struct {
	DueAt              time.Time `json:"due_at"`
	IsBreached         bool      `json:"is_breached"`
	TimeRemainingHours float64   `json:"time_remaining_hours"`
}

type TicketComment struct {
	ID         string              `json:"id"`
	TicketID   string              `json:"ticket_id,omitempty"`
	Sender     string              `json:"sender"`
	SenderType string              `json:"sender_type"` // bank, razorpay, merchant
	Content    string              `json:"content"`
	IsPublic   bool                `json:"is_public"`
	CreatedAt  time.Time           `json:"created_at"`
	Attachments []TicketAttachment `json:"attachments,omitempty"`
}

type TicketAttachment struct {
	Filename  string `json:"filename"`
	SizeBytes int    `json:"size_bytes"`
	URL       string `json:"url"`
}

// TicketDetail is the full ticket + comments for the detail view
type TicketDetail struct {
	Ticket
	Comments []TicketComment `json:"comments"`
}

// --- Analytics Domain ---

type TicketMetrics struct {
	ID                     string  `json:"id"`
	BankID                 string  `json:"bank_id"`
	IssueType              string  `json:"issue_type"`
	Date                   string  `json:"date"`
	TotalTickets           int     `json:"total_tickets"`
	ResolvedTickets        int     `json:"resolved_tickets"`
	AvgResolutionTimeHours float64 `json:"avg_resolution_time_hours"`
	SLAComplianceRate      float64 `json:"sla_compliance_rate"`
	BreachedTickets        int     `json:"breached_tickets"`
}

type AnalyticsSummary struct {
	TotalTickets           int     `json:"total_tickets"`
	ResolvedTickets        int     `json:"resolved_tickets"`
	ResolutionRate         float64 `json:"resolution_rate"`
	AvgResolutionTimeHours float64 `json:"avg_resolution_time_hours"`
	SLAComplianceRate      float64 `json:"sla_compliance_rate"`
}

type IssueTypeBreakdown struct {
	IssueType              string  `json:"issue_type"`
	Count                  int     `json:"count"`
	Percentage             float64 `json:"percentage"`
	AvgResolutionTimeHours float64 `json:"avg_resolution_time_hours"`
}

type OwnerBreakdown struct {
	Owner                  string  `json:"owner"`
	Count                  int     `json:"count"`
	AvgResolutionTimeHours float64 `json:"avg_resolution_time_hours"`
}

type MerchantMetric struct {
	MerchantID             string  `json:"merchant_id"`
	MerchantName           string  `json:"merchant_name"`
	TicketCount            int     `json:"ticket_count"`
	AvgResolutionTimeHours float64 `json:"avg_resolution_time_hours"`
}

type DailyVolume struct {
	Date     string `json:"date"`
	Created  int    `json:"created"`
	Resolved int    `json:"resolved"`
}

type AnalyticsResponse struct {
	Summary     AnalyticsSummary     `json:"summary"`
	ByIssueType []IssueTypeBreakdown `json:"by_issue_type"`
	ByOwnerTeam []OwnerBreakdown     `json:"by_owner_team"`
	TopMerchants []MerchantMetric    `json:"top_merchants"`
	Trend       *TrendData           `json:"trend,omitempty"`
	LastUpdated string               `json:"last_updated"`
}

type TrendData struct {
	DailyVolume []DailyVolume `json:"daily_volume"`
}

// --- Access Control ---

type UserSession struct {
	UserID      string   `json:"id"`
	Email       string   `json:"email"`
	Name        string   `json:"name"`
	Role        UserRole `json:"role"`
	BankIDs     []string `json:"bank_ids"`
	MerchantIDs []string `json:"merchant_ids,omitempty"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// --- Export ---

type ExportJob struct {
	ID          string     `json:"export_id"`
	UserID      string     `json:"user_id,omitempty"`
	Status      string     `json:"status"`
	DownloadURL string     `json:"download_url,omitempty"`
	TotalRows   int        `json:"total_rows"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

type ExportRequest struct {
	Filters ExportFilters `json:"filters"`
	Format  string        `json:"format"`
}

type ExportFilters struct {
	BankID    string   `json:"bank_id"`
	Status    []string `json:"status"`
	DateRange string   `json:"date_range"`
}

// --- API Responses ---

type TicketListResponse struct {
	Tickets     []Ticket `json:"tickets"`
	TotalCount  int      `json:"total_count"`
	Page        int      `json:"page"`
	Limit       int      `json:"limit"`
	LastUpdated string   `json:"last_updated"`
}

type AuthResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int         `json:"expires_in"`
	User         UserSession `json:"user"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

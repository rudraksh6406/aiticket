package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	// --- Database (optional — falls back to demo data) ---
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://localhost:5432/ticket_db"
	}
	var db *pgx.Conn
	conn, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		fmt.Println("⚠️  Database unavailable — running in demo mode with sample data")
		fmt.Printf("   (%v)\n", err)
	} else {
		db = conn
		defer db.Close(context.Background())
		fmt.Println("✅ Database connected")
	}

	// --- Redis cache (optional — graceful degradation) ---
	redisURL := os.Getenv("REDIS_URL")
	cache := NewCacheClient(redisURL)
	_ = cache // used in handlers below

	// --- Freshdesk client ---
	freshdeskKey := os.Getenv("FRESHDESK_API_KEY")
	freshdeskURL := os.Getenv("FRESHDESK_URL")
	if freshdeskURL == "" {
		freshdeskURL = "https://razorpay.freshdesk.com"
	}
	fdClient := NewFreshdeskClient(freshdeskKey, freshdeskURL)
	_ = fdClient

	// --- Export manager ---
	exportMgr := NewExportManager()

	// --- CORS ---
	setCORS := func(w http.ResponseWriter) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	}

	corsMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			setCORS(w)
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next(w, r)
		}
	}

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// HEALTH CHECKS
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "ticket-management-service"})
	})

	http.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		status := map[string]interface{}{
			"status":   "ok",
			"database": db != nil,
			"cache":    cache.Available(),
		}
		writeJSON(w, http.StatusOK, status)
	})

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// AUTH APIs
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

	http.HandleFunc("/api/v1/auth/sso/callback", corsMiddleware(HandleSSOCallback))
	http.HandleFunc("/api/v1/auth/demo-login", corsMiddleware(HandleDemoLogin))

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// API 1: GET /api/v1/tickets — Dashboard Tickets
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

	http.HandleFunc("/api/v1/tickets", corsMiddleware(AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "GET only"})
			return
		}

		session := GetSessionFromRequest(r)
		q := r.URL.Query()

		bankID := q.Get("bank_id")
		if bankID != "" && !ValidateBankAccess(session, bankID) {
			writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Unauthorized access to bank data"})
			return
		}

		limit, _ := strconv.Atoi(q.Get("limit"))
		offset, _ := strconv.Atoi(q.Get("offset"))

		filters := TicketFilters{
			BankID:    bankID,
			Status:    q.Get("status"),
			IssueType: q.Get("issue_type"),
			Search:    q.Get("search"),
			DateRange: q.Get("date_range"),
			Limit:     limit,
			Offset:    offset,
		}

		tickets, total, err := FetchTickets(db, session, filters)
		if err != nil {
			log.Printf("Error fetching tickets: %v", err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Failed to fetch tickets"})
			return
		}

		if tickets == nil {
			tickets = []Ticket{}
		}

		// AI enrichment
		for i, t := range tickets {
			if tickets[i].AIConfidence == 0 {
				result := ClassifyTicket(t.Subject)
				tickets[i].AIConfidence = result.Confidence
				tickets[i].AIReason = result.Reason
				if tickets[i].IssueType == "" {
					tickets[i].IssueType = result.IssueType
				}
			}
		}

		page := 1
		if offset > 0 && limit > 0 {
			page = (offset / limit) + 1
		}
		if limit == 0 {
			limit = 50
		}

		log.Printf("%s", formatLogMessage(session, "list_tickets", fmt.Sprintf("bank=%s count=%d", bankID, len(tickets))))

		writeJSON(w, http.StatusOK, TicketListResponse{
			Tickets:     tickets,
			TotalCount:  total,
			Page:        page,
			Limit:       limit,
			LastUpdated: time.Now().UTC().Format(time.RFC3339),
		})
	})))

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// API 2: GET /api/v1/tickets/{id} — Ticket Detail (real-time)
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

	http.HandleFunc("/api/v1/tickets/", corsMiddleware(AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// Route: /api/v1/tickets/export (POST) vs /api/v1/tickets/{id} (GET)
		path := strings.TrimPrefix(r.URL.Path, "/api/v1/tickets/")

		if path == "export" && r.Method == "POST" {
			handleExport(w, r, db, exportMgr)
			return
		}

		if r.Method != "GET" {
			writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "GET only"})
			return
		}

		ticketID := path
		if ticketID == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "ticket_id is required"})
			return
		}

		session := GetSessionFromRequest(r)

		detail, err := FetchTicketByID(db, session, ticketID)
		if err != nil {
			log.Printf("Error fetching ticket %s: %v", ticketID, err)
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Ticket not found"})
			return
		}
		if detail == nil {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Ticket not found or access denied"})
			return
		}

		// AI enrichment
		if detail.AIConfidence == 0 {
			result := ClassifyTicket(detail.Subject)
			detail.AIConfidence = result.Confidence
			detail.AIReason = result.Reason
		}

		log.Printf("%s", formatLogMessage(session, "view_ticket", fmt.Sprintf("ticket=%s", ticketID)))

		writeJSON(w, http.StatusOK, detail)
	})))

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// API 3: GET /api/v1/analytics — Analytics Dashboard
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

	http.HandleFunc("/api/v1/analytics", corsMiddleware(AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "GET only"})
			return
		}

		session := GetSessionFromRequest(r)
		q := r.URL.Query()

		bankID := q.Get("bank_id")
		if bankID != "" && !ValidateBankAccess(session, bankID) {
			writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Unauthorized access to bank data"})
			return
		}
		if bankID == "" && len(session.BankIDs) > 0 {
			bankID = session.BankIDs[0]
		}

		dateRange := q.Get("date_range")
		if dateRange == "" {
			dateRange = "last_30_days"
		}

		analytics, err := FetchAnalytics(db, session, bankID, dateRange)
		if err != nil {
			log.Printf("Error fetching analytics: %v", err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Failed to fetch analytics"})
			return
		}

		log.Printf("%s", formatLogMessage(session, "view_analytics", fmt.Sprintf("bank=%s range=%s", bankID, dateRange)))

		writeJSON(w, http.StatusOK, analytics)
	})))

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// LEGACY APIs (backward compat with existing frontend)
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

	http.HandleFunc("/tickets", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		session := getDefaultSession()
		tickets, _, _ := FetchTickets(db, session, TicketFilters{})
		for i, t := range tickets {
			result := ClassifyTicket(t.Subject)
			if tickets[i].Owner == "" {
				tickets[i].Owner = result.Team
			}
			tickets[i].IssueType = result.IssueType
			tickets[i].AIConfidence = result.Confidence
			tickets[i].AIReason = result.Reason
		}
		writeJSON(w, http.StatusOK, tickets)
	}))

	http.HandleFunc("/classify", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "POST only"})
			return
		}
		var req struct {
			Subject string `json:"subject"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Subject == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "subject is required"})
			return
		}
		result := ClassifyTicket(req.Subject)
		info := TeamRegistry[result.Team]
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"team": result.Team, "display_name": info.DisplayName,
			"emoji": info.Emoji, "color": info.Color,
			"issue_type": result.IssueType, "confidence": result.Confidence,
			"reason": result.Reason,
		})
	}))

	http.HandleFunc("/teams", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, TeamRegistry)
	}))

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// STATIC FILE SERVER (serves frontend)
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

	// Serve exports directory
	http.Handle("/exports/", http.StripPrefix("/exports/", http.FileServer(http.Dir("exports"))))

	// Serve frontend from ../frontend/
	fs := http.FileServer(http.Dir("../frontend"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		// For SPA routing: serve index.html for non-file paths
		if r.URL.Path != "/" && !strings.Contains(r.URL.Path, ".") {
			http.ServeFile(w, r, "../frontend/index.html")
			return
		}
		fs.ServeHTTP(w, r)
	})

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// START SERVER
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("  AI-Driven Ticket Management Platform")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("  Frontend:  http://localhost:%s\n", port)
	fmt.Printf("  API Base:  http://localhost:%s/api/v1\n", port)
	fmt.Println("")
	fmt.Println("  Endpoints:")
	fmt.Println("    GET  /api/v1/tickets          Dashboard tickets")
	fmt.Println("    GET  /api/v1/tickets/{id}     Ticket detail")
	fmt.Println("    GET  /api/v1/analytics         Analytics dashboard")
	fmt.Println("    POST /api/v1/tickets/export   CSV export")
	fmt.Println("    POST /api/v1/auth/sso/callback  SSO login")
	fmt.Println("    POST /api/v1/auth/demo-login    Demo login")
	fmt.Println("    GET  /health                   Health check")
	fmt.Println("    GET  /ready                    Readiness check")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("")

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// handleExport processes POST /api/v1/tickets/export
func handleExport(w http.ResponseWriter, r *http.Request, db *pgx.Conn, exportMgr *ExportManager) {
	session := GetSessionFromRequest(r)

	var req ExportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	bankID := req.Filters.BankID
	if bankID != "" && !ValidateBankAccess(session, bankID) {
		writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Unauthorized access to bank data"})
		return
	}

	// Fetch tickets for export
	filters := TicketFilters{BankID: bankID, DateRange: req.Filters.DateRange, Limit: 50000}
	if len(req.Filters.Status) > 0 {
		filters.Status = strings.Join(req.Filters.Status, ",")
	}

	tickets, _, err := FetchTickets(db, session, filters)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Failed to fetch tickets for export"})
		return
	}

	job := exportMgr.CreateExportJob(session.UserID, tickets)

	// Wait briefly for quick exports to complete
	time.Sleep(100 * time.Millisecond)
	latest := exportMgr.GetJob(job.ID)
	if latest != nil {
		job = latest
	}

	log.Printf("%s", formatLogMessage(session, "export_tickets", fmt.Sprintf("job=%s rows=%d", job.ID, job.TotalRows)))

	writeJSON(w, http.StatusOK, job)
}

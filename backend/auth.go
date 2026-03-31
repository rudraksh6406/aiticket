package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// JWT secret (in production: use env var / AWS Secrets Manager)
var jwtSecret = []byte("fd-analytics-dev-secret-change-in-production")

// HandleSSOCallback handles the SSO callback from bank admin dashboard.
// POST /api/v1/auth/sso/callback
func HandleSSOCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "POST only"})
		return
	}

	var req struct {
		Token      string `json:"token"`
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Token == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "token is required"})
		return
	}

	// In production: validate JWT against auth-service public key
	// For MVP/demo: create session from token content or use demo user
	session := createDemoSession(req.Token)
	if session == nil {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Invalid SSO token"})
		return
	}

	accessToken := generateToken(session)
	refreshToken := generateToken(session) // simplified; real impl uses separate signing

	writeJSON(w, http.StatusOK, AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    3600,
		User:         *session,
	})
}

// HandleDemoLogin provides a quick login for development/demo without SSO.
// POST /api/v1/auth/demo-login
func HandleDemoLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "POST only"})
		return
	}

	var req struct {
		Role   string `json:"role"`
		BankID string `json:"bank_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request"})
		return
	}

	session := getDemoUser(req.Role, req.BankID)
	accessToken := generateToken(session)

	writeJSON(w, http.StatusOK, AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: accessToken,
		ExpiresIn:    3600,
		User:         *session,
	})
}

// AuthMiddleware validates JWT and attaches UserSession to request context.
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			next(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")

		// If no auth header, use default demo session for backward compatibility
		if authHeader == "" {
			r.Header.Set("X-User-Session", mustMarshal(getDefaultSession()))
			next(w, r)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		session := validateToken(token)
		if session == nil {
			writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Invalid or expired token"})
			return
		}

		r.Header.Set("X-User-Session", mustMarshal(session))
		next(w, r)
	}
}

// AccessControlMiddleware ensures user can only access their authorized banks.
func ValidateBankAccess(session *UserSession, bankID string) bool {
	if bankID == "" {
		return true
	}
	return contains(session.BankIDs, bankID)
}

// GetSessionFromRequest extracts user session from request.
func GetSessionFromRequest(r *http.Request) *UserSession {
	sessionJSON := r.Header.Get("X-User-Session")
	if sessionJSON == "" {
		return getDefaultSession()
	}
	var session UserSession
	if err := json.Unmarshal([]byte(sessionJSON), &session); err != nil {
		return getDefaultSession()
	}
	return &session
}

// --- Token helpers ---

func generateToken(session *UserSession) string {
	payload, _ := json.Marshal(session)
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write(payload)
	sig := hex.EncodeToString(mac.Sum(nil))
	return hex.EncodeToString(payload) + "." + sig
}

func validateToken(token string) *UserSession {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return nil
	}
	payload, err := hex.DecodeString(parts[0])
	if err != nil {
		return nil
	}
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write(payload)
	expectedSig := hex.EncodeToString(mac.Sum(nil))
	if parts[1] != expectedSig {
		return nil
	}
	var session UserSession
	if err := json.Unmarshal(payload, &session); err != nil {
		return nil
	}
	if time.Now().After(session.ExpiresAt) {
		return nil
	}
	return &session
}

func createDemoSession(token string) *UserSession {
	// In production: validate against auth-service
	// For demo: any non-empty token creates an Alliance Manager session
	return getDemoUser("razorpay_alliance_manager", "")
}

func getDemoUser(role string, bankID string) *UserSession {
	switch role {
	case "bank_rm":
		banks := []string{"HDFC"}
		if bankID != "" {
			banks = []string{bankID}
		}
		return &UserSession{
			UserID: "USER_RM_001", Email: "rm@hdfcbank.com", Name: "Rajesh Kumar",
			Role: RoleBankRM, BankIDs: banks,
			MerchantIDs: []string{"MERCH_ABC", "MERCH_XYZ"},
			ExpiresAt:   time.Now().Add(1 * time.Hour),
		}
	case "bank_rm_manager":
		banks := []string{"HDFC"}
		if bankID != "" {
			banks = []string{bankID}
		}
		return &UserSession{
			UserID: "USER_RMM_001", Email: "manager@hdfcbank.com", Name: "Anita Sharma",
			Role: RoleBankRMManager, BankIDs: banks,
			ExpiresAt: time.Now().Add(1 * time.Hour),
		}
	case "razorpay_banking_ops":
		return &UserSession{
			UserID: "USER_OPS_001", Email: "ops@razorpay.com", Name: "Vikram Desai",
			Role: RoleBankingOps, BankIDs: []string{"HDFC", "AXIS", "ICICI"},
			ExpiresAt: time.Now().Add(1 * time.Hour),
		}
	default: // razorpay_alliance_manager
		return &UserSession{
			UserID: "USER_AM_001", Email: "alliance@razorpay.com", Name: "Neha Singhal",
			Role: RoleAllianceManager, BankIDs: []string{"HDFC", "AXIS", "ICICI"},
			ExpiresAt: time.Now().Add(1 * time.Hour),
		}
	}
}

func getDefaultSession() *UserSession {
	return getDemoUser("razorpay_alliance_manager", "")
}

func mustMarshal(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func formatLogMessage(session *UserSession, action string, details string) string {
	return fmt.Sprintf("[AUDIT] user=%s role=%s action=%s %s", session.UserID, session.Role, action, details)
}

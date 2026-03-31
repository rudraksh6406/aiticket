package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// FreshdeskClient handles all Freshdesk API interactions with rate limiting and retry.
type FreshdeskClient struct {
	APIKey      string
	BaseURL     string
	HTTPClient  *http.Client
	rateLimiter *RateLimiter
}

// FreshdeskComment represents a comment from the Freshdesk API
type FreshdeskComment struct {
	ID      int64  `json:"id"`
	Body    string `json:"body_text"`
	Private bool   `json:"private"`
	UserID  int64  `json:"user_id"`
}

// FreshdeskTicket represents a ticket from the Freshdesk API
type FreshdeskTicket struct {
	ID          int64  `json:"id"`
	Subject     string `json:"subject"`
	Description string `json:"description_text"`
	Status      int    `json:"status"`
	Priority    int    `json:"priority"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// RateLimiter enforces Freshdesk API rate limits (1000 req/hour)
type RateLimiter struct {
	mu              sync.Mutex
	requestsPerHour int
	requests        []time.Time
}

func NewFreshdeskClient(apiKey string, baseURL string) *FreshdeskClient {
	return &FreshdeskClient{
		APIKey:  apiKey,
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		rateLimiter: &RateLimiter{
			requestsPerHour: 1000,
			requests:        make([]time.Time, 0),
		},
	}
}

// Allow checks if a request can be made within rate limits
func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-1 * time.Hour)

	// Remove old requests outside the window
	var active []time.Time
	for _, t := range rl.requests {
		if t.After(cutoff) {
			active = append(active, t)
		}
	}
	rl.requests = active

	if len(rl.requests) >= rl.requestsPerHour {
		return false
	}

	rl.requests = append(rl.requests, now)
	return true
}

// GetTicket fetches a single ticket from Freshdesk with retry logic
func (c *FreshdeskClient) GetTicket(ticketID string) (*FreshdeskTicket, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("freshdesk API key not configured")
	}

	if !c.rateLimiter.Allow() {
		return nil, fmt.Errorf("freshdesk rate limit exceeded (1000 req/hour)")
	}

	url := fmt.Sprintf("%s/api/v2/tickets/%s", c.BaseURL, ticketID)
	var ticket FreshdeskTicket
	err := c.doRequestWithRetry(url, &ticket)
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

// GetTicketComments fetches comments for a ticket, filtering out private notes
func (c *FreshdeskClient) GetTicketComments(ticketID string, includePrivate bool) ([]FreshdeskComment, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("freshdesk API key not configured")
	}

	if !c.rateLimiter.Allow() {
		return nil, fmt.Errorf("freshdesk rate limit exceeded")
	}

	url := fmt.Sprintf("%s/api/v2/tickets/%s/conversations", c.BaseURL, ticketID)
	var allComments []FreshdeskComment
	err := c.doRequestWithRetry(url, &allComments)
	if err != nil {
		return nil, err
	}

	if includePrivate {
		return allComments, nil
	}

	// Filter out private notes for bank users (security rule)
	var visible []FreshdeskComment
	for _, comment := range allComments {
		if !comment.Private {
			visible = append(visible, comment)
		}
	}
	return visible, nil
}

// doRequestWithRetry executes an HTTP request with exponential backoff retry
func (c *FreshdeskClient) doRequestWithRetry(url string, result interface{}) error {
	maxRetries := 3
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 1s, 2s, 4s
			time.Sleep(time.Duration(1<<uint(attempt)) * time.Second)
		}

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}
		req.SetBasicAuth(c.APIKey, "X")

		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed: %w", err)
			continue
		}

		if resp.StatusCode == 429 {
			// Rate limited by Freshdesk
			resp.Body.Close()
			lastErr = fmt.Errorf("freshdesk rate limited (429)")
			continue
		}

		if resp.StatusCode >= 500 {
			resp.Body.Close()
			lastErr = fmt.Errorf("freshdesk server error: %d", resp.StatusCode)
			continue
		}

		if resp.StatusCode != 200 {
			resp.Body.Close()
			return fmt.Errorf("freshdesk API error: %d", resp.StatusCode)
		}

		err = json.NewDecoder(resp.Body).Decode(result)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
		return nil
	}

	return fmt.Errorf("freshdesk API failed after %d retries: %v", maxRetries, lastErr)
}

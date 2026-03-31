package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// CacheClient wraps Redis operations with proper key patterns and TTL strategies.
// If Redis is unavailable, all operations gracefully return cache misses.
type CacheClient struct {
	rdb *redis.Client
}

// Key patterns per tech spec:
//   ticket:{ticket_id}                    TTL: 5 minutes
//   dashboard:{user_id}:{filter_hash}     TTL: 1 hour
//   analytics:{bank_id}:{date_range}      TTL: 1 hour
//   user_session:{session_id}             TTL: 1 hour

func NewCacheClient(redisURL string) *CacheClient {
	if redisURL == "" {
		return &CacheClient{rdb: nil}
	}
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		fmt.Printf("⚠️  Redis URL invalid, caching disabled: %v\n", err)
		return &CacheClient{rdb: nil}
	}
	rdb := redis.NewClient(opt)
	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		fmt.Printf("⚠️  Redis unavailable, caching disabled: %v\n", err)
		return &CacheClient{rdb: nil}
	}
	fmt.Println("✅ Redis connected")
	return &CacheClient{rdb: rdb}
}

func (c *CacheClient) Available() bool {
	return c.rdb != nil
}

// --- Ticket cache (TTL: 5 min) ---

func (c *CacheClient) GetTicket(ticketID string) (string, error) {
	if c.rdb == nil {
		return "", nil
	}
	key := fmt.Sprintf("ticket:%s", ticketID)
	val, err := c.rdb.Get(context.Background(), key).Result()
	if err == redis.Nil {
		return "", nil
	}
	return val, err
}

func (c *CacheClient) SetTicket(ticketID string, data string) error {
	if c.rdb == nil {
		return nil
	}
	key := fmt.Sprintf("ticket:%s", ticketID)
	return c.rdb.Set(context.Background(), key, data, 5*time.Minute).Err()
}

// --- Dashboard cache (TTL: 1 hour) ---

func (c *CacheClient) GetDashboard(userID string, filterHash string) (string, error) {
	if c.rdb == nil {
		return "", nil
	}
	key := fmt.Sprintf("dashboard:%s:%s", userID, filterHash)
	val, err := c.rdb.Get(context.Background(), key).Result()
	if err == redis.Nil {
		return "", nil
	}
	return val, err
}

func (c *CacheClient) SetDashboard(userID string, filterHash string, data string) error {
	if c.rdb == nil {
		return nil
	}
	key := fmt.Sprintf("dashboard:%s:%s", userID, filterHash)
	return c.rdb.Set(context.Background(), key, data, 1*time.Hour).Err()
}

// --- Analytics cache (TTL: 1 hour) ---

func (c *CacheClient) GetAnalytics(bankID string, dateRange string) (string, error) {
	if c.rdb == nil {
		return "", nil
	}
	key := fmt.Sprintf("analytics:%s:%s", bankID, dateRange)
	val, err := c.rdb.Get(context.Background(), key).Result()
	if err == redis.Nil {
		return "", nil
	}
	return val, err
}

func (c *CacheClient) SetAnalytics(bankID string, dateRange string, data string) error {
	if c.rdb == nil {
		return nil
	}
	key := fmt.Sprintf("analytics:%s:%s", bankID, dateRange)
	return c.rdb.Set(context.Background(), key, data, 1*time.Hour).Err()
}

// --- Session cache (TTL: 1 hour) ---

func (c *CacheClient) GetSession(sessionID string) (string, error) {
	if c.rdb == nil {
		return "", nil
	}
	key := fmt.Sprintf("user_session:%s", sessionID)
	val, err := c.rdb.Get(context.Background(), key).Result()
	if err == redis.Nil {
		return "", nil
	}
	return val, err
}

func (c *CacheClient) SetSession(sessionID string, data string) error {
	if c.rdb == nil {
		return nil
	}
	key := fmt.Sprintf("user_session:%s", sessionID)
	return c.rdb.Set(context.Background(), key, data, 1*time.Hour).Err()
}

// --- Cache invalidation ---

func (c *CacheClient) InvalidateTicket(ticketID string) error {
	if c.rdb == nil {
		return nil
	}
	key := fmt.Sprintf("ticket:%s", ticketID)
	return c.rdb.Del(context.Background(), key).Err()
}

func (c *CacheClient) InvalidateAnalytics(bankID string) error {
	if c.rdb == nil {
		return nil
	}
	// Delete all analytics keys for this bank
	pattern := fmt.Sprintf("analytics:%s:*", bankID)
	ctx := context.Background()
	iter := c.rdb.Scan(ctx, 0, pattern, 100).Iterator()
	for iter.Next(ctx) {
		c.rdb.Del(ctx, iter.Val())
	}
	return iter.Err()
}

// HashFilters creates a deterministic hash for caching filtered queries
func HashFilters(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:12]
}

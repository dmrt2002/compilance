package utils

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/ent/generated/tokensession"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
)

// TokenPayload contains the session token payload
type TokenPayload struct {
	SessionID  string `json:"session_id"`
	EmployeeID string `json:"employee_id,omitempty"`
	Iat        int64  `json:"iat"`
	Exp        int64  `json:"exp"`
}

// TokenSessionManager handles token-based session management
type TokenSessionManager struct {
	secretKey   []byte
	dbClient    *generated.Client
	redisClient *redis.Client
	sessionTTL  time.Duration
}

// NewTokenSessionManager creates a new token session manager with the specified config
func NewTokenSessionManager(cfg *config.Config, dbClient *generated.Client, redisClient *redis.Client) *TokenSessionManager {
	if cfg.Auth.SecretKey == "" {
		panic("Secret key cannot be empty")
	}

	return &TokenSessionManager{
		secretKey:   []byte(cfg.Auth.SecretKey),
		dbClient:    dbClient,
		redisClient: redisClient,
		sessionTTL:  24 * time.Hour, // Default session duration
	}
}

// SessionDetails contains all the necessary information for creating a session
type SessionDetails struct {
	EmployeeID string // Employee ID (username/employee number)
	UserAgent  string
	IPAddress  string
	DeviceType string
	Platform   string
}

// cacheSession stores the TokenSession in Redis
func (tm *TokenSessionManager) cacheSession(ctx context.Context, sessionID uuid.UUID, session *generated.TokenSession, ttl time.Duration) {
	if tm.redisClient != nil {
		cacheKey := fmt.Sprintf("session:%s", sessionID.String())
		cacheValue, err := json.Marshal(session)
		if err != nil {
			fmt.Printf("Redis cache marshaling error: %v\n", err)
			return
		}

		if err := tm.redisClient.Set(ctx, cacheKey, cacheValue, ttl).Err(); err != nil {
			fmt.Printf("Redis cache setting error: %v\n", err)
		}
	}
}

// GenerateSessionToken generates a new session token
func (tm *TokenSessionManager) GenerateSessionToken(ctx context.Context, sessionID uuid.UUID, details SessionDetails) (string, error) {
	now := time.Now()
	sessionExpire := now.Add(tm.sessionTTL)

	// Step 1: Create DB session with details
	if err := tm.createDBSession(ctx, sessionID, sessionExpire, details); err != nil {
		fmt.Printf("Session creation error: %v\n", err)
		return "", fmt.Errorf("failed to create session in DB: %w", err)
	}

	// Step 2: Generate payload
	encodedPayload, err := tm.generatePayload(sessionID, details.EmployeeID, now, sessionExpire)
	if err != nil {
		fmt.Printf("Payload generation error: %v\n", err)
		return "", fmt.Errorf("failed to generate payload: %w", err)
	}

	// Step 3: Sign the token
	signature := tm.signToken(encodedPayload)
	token := encodedPayload + "." + signature

	// Step 4: Cache in Redis
	if tm.redisClient == nil {
		fmt.Println("Warning: Redis connection not available")
	} else {
		// Get the session we just created from DB to cache it
		session, err := tm.dbClient.TokenSession.Query().
			Where(tokensession.SessionID(sessionID.String())).
			Only(ctx)
		if err != nil {
			fmt.Printf("Warning: Could not retrieve session for caching: %v\n", err)
		} else {
			tm.cacheSession(ctx, sessionID, session, tm.sessionTTL)
		}
	}

	return token, nil
}

// createDBSession creates a new session in the database
func (tm *TokenSessionManager) createDBSession(ctx context.Context, sessionID uuid.UUID, expireAt time.Time, details SessionDetails) error {
	if tm.dbClient == nil {
		return fmt.Errorf("database connection not established")
	}

	// Create the token session
	ts := tm.dbClient.TokenSession.Create().
		SetSessionID(sessionID.String()).
		SetExpiresAt(expireAt).
		SetUserAgent(details.UserAgent).
		SetIPAddress(details.IPAddress).
		SetDeviceType(details.DeviceType).
		SetPlatform(details.Platform).
		SetCreatedAt(time.Now()).
		SetLastAccessedAt(time.Now()).
		SetIsActive(true).
		SetEmployeeID(details.EmployeeID)

	_, err := ts.Save(ctx)

	if err != nil {
		return fmt.Errorf("database error: %w", err)
	}
	return nil
}

func (tm *TokenSessionManager) generatePayload(sessionID uuid.UUID, employeeID string, now, expireAt time.Time) (string, error) {
	payload := TokenPayload{
		SessionID:  sessionID.String(),
		EmployeeID: employeeID,
		Iat:        now.Unix(),
		Exp:        expireAt.Unix(),
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(jsonPayload), nil
}

func (tm *TokenSessionManager) signToken(encodedPayload string) string {
	sig := hmac.New(sha256.New, tm.secretKey)
	sig.Write([]byte(encodedPayload))
	return fmt.Sprintf("%x", sig.Sum(nil))
}

func (tm *TokenSessionManager) verifySignature(payloadStr, sigStr string) bool {
	sig := hmac.New(sha256.New, tm.secretKey)
	sig.Write([]byte(payloadStr))
	expectedSig := fmt.Sprintf("%x", sig.Sum(nil))
	// Compare hex-encoded signatures directly as strings
	return sigStr == expectedSig
}

func (tm *TokenSessionManager) decodePayload(payloadStr string) (*TokenPayload, error) {
	payloadBytes, err := base64.RawURLEncoding.DecodeString(payloadStr)
	if err != nil {
		return nil, errors.New("invalid base64 payload")
	}

	var payload TokenPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return nil, errors.New("invalid JSON payload")
	}

	if time.Now().Unix() > payload.Exp {
		return nil, errors.New("token expired")
	}

	return &payload, nil
}

func (tm *TokenSessionManager) getSessionFromRedis(ctx context.Context, redisKey string) (*generated.TokenSession, error) {
	if tm.redisClient == nil {
		return nil, redis.Nil
	}

	val, err := tm.redisClient.Get(ctx, redisKey).Result()
	if err != nil {
		return nil, err
	}

	var session generated.TokenSession
	if err := json.Unmarshal([]byte(val), &session); err != nil {
		return nil, err
	}

	if !session.ExpiresAt.After(time.Now()) {
		tm.redisClient.Del(ctx, redisKey) // Clean up expired session
		return nil, errors.New("session expired")
	}

	if !session.IsActive {
		return nil, errors.New("session is inactive")
	}

	return &session, nil
}

func (tm *TokenSessionManager) getSessionFromDB(ctx context.Context, sessionUUID uuid.UUID) (*generated.TokenSession, error) {
	return tm.dbClient.TokenSession.
		Query().
		Where(tokensession.SessionIDEQ(sessionUUID.String())).
		Where(tokensession.ExpiresAtGT(time.Now())).
		Only(ctx)
}

// VerifySessionToken verifies the session token and returns the associated TokenSession
func (tm *TokenSessionManager) VerifySessionToken(ctx context.Context, token string, userAgent string, ipAddress string) (*generated.TokenSession, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, errors.New("invalid token format")
	}

	payloadStr, sigStr := parts[0], parts[1]

	// Verify signature
	if !tm.verifySignature(payloadStr, sigStr) {
		return nil, errors.New("invalid token signature")
	}

	// Decode and verify payload
	payload, err := tm.decodePayload(payloadStr)
	if err != nil {
		return nil, err
	}

	sessionUUID, err := uuid.Parse(payload.SessionID)
	if err != nil {
		return nil, errors.New("invalid session ID")
	}

	redisKey := fmt.Sprintf("session:%s", sessionUUID.String())

	// Try Redis first
	session, err := tm.getSessionFromRedis(ctx, redisKey)
	if err == redis.Nil {
		// Not in Redis, get from DB
		session, err = tm.getSessionFromDB(ctx, sessionUUID)
		if err != nil {
			return nil, errors.New("session not found or expired")
		}

		// Cache in Redis if session is active
		if session.IsActive && tm.redisClient != nil {
			jsonSession, err := json.Marshal(session)
			if err == nil {
				ttl := time.Until(session.ExpiresAt)
				if ttl > 0 {
					tm.redisClient.Set(ctx, redisKey, jsonSession, ttl)
				}
			}
		}
	} else if err != nil {
		// Redis error, fallback to DB
		session, err = tm.getSessionFromDB(ctx, sessionUUID)
		if err != nil {
			return nil, errors.New("session not found or expired")
		}
	}

	// Check if session is active
	if !session.IsActive {
		return nil, errors.New("session is inactive")
	}

	// Validate user agent
	if session.UserAgent != "" && session.UserAgent != userAgent {
		if err := tm.InvalidateSession(ctx, session.SessionID); err != nil {
			fmt.Printf("Failed to invalidate session: %v\n", err)
		}
		return nil, errors.New("session invalidated due to user agent mismatch")
	}

	// Validate IP address if available
	if session.IPAddress != "" && ipAddress != "" && session.IPAddress != ipAddress {
		if err := tm.InvalidateSession(ctx, session.SessionID); err != nil {
			fmt.Printf("Failed to invalidate session: %v\n", err)
		}
		return nil, errors.New("session invalidated due to IP address mismatch")
	}

	// Update last accessed time
	if tm.redisClient != nil {
		session.LastAccessedAt = time.Now()
		jsonSession, err := json.Marshal(session)
		if err == nil {
			ttl := time.Until(session.ExpiresAt)
			if ttl > 0 {
				tm.redisClient.Set(ctx, redisKey, jsonSession, ttl)
			}
		}
	}

	return session, nil
}

// InvalidateSession marks a session as inactive in the database and Redis
func (tm *TokenSessionManager) InvalidateSession(ctx context.Context, sessionID string) error {

	if tm.dbClient == nil {
		return fmt.Errorf("database connection not available")
	}

	session, err := tm.dbClient.TokenSession.Query().
		Where(tokensession.SessionID(sessionID)).
		Only(ctx)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	_, err = session.Update().
		SetIsActive(false).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("failed to invalidate session in database: %w", err)
	}

	if tm.redisClient != nil {
		redisKey := fmt.Sprintf("session:%s", sessionID)
		session.IsActive = false
		jsonSession, err := json.Marshal(session)
		if err == nil {
			tm.redisClient.Set(ctx, redisKey, jsonSession, time.Minute*5)
		}
	}

	return nil
}

// Logout invalidates the session using session ID stored in context
func (tm *TokenSessionManager) Logout(ctx context.Context) error {
	sessionIDVal := ctx.Value("session_id")
	sessionID, ok := sessionIDVal.(string)
	if !ok || sessionID == "" {
		return errors.New("session ID not found in context")
	}
	// Invalidate the session by sessionID
	err := tm.InvalidateSession(ctx, sessionID)
	if err != nil {
		return err
	}
	return nil
}

// GetEmployeeIDFromSession retrieves the employee ID associated with a session
func (tm *TokenSessionManager) GetEmployeeIDFromSession(ctx context.Context, sessionID string) (string, error) {
	redisKey := fmt.Sprintf("session:%s", sessionID)

	// Try to get the session from Redis first
	if tm.redisClient != nil {
		session, err := tm.getSessionFromRedis(ctx, redisKey)
		if err == nil && session != nil {
			return session.EmployeeID, nil
		}
	}

	// If Redis fails or session isn't available, try the database
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return "", fmt.Errorf("invalid session ID")
	}

	session, err := tm.getSessionFromDB(ctx, sessionUUID)
	if err != nil {
		return "", fmt.Errorf("session not found: %w", err)
	}

	return session.EmployeeID, nil
}

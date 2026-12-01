package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	pbkdf2Iterations = 120000
	saltBytes        = 16
	derivedKeyBytes  = 32
	minPasswordLen   = 10
	defaultSessionTTL = 12 * time.Hour
)

// HashPassword derives a salted PBKDF2-HMAC-SHA256 hash using Go's standard library only.
// Format: pbkdf2-sha256$<iterations>$<saltHex>$<hashHex>
func HashPassword(password string) (string, error) {
	if len(password) < minPasswordLen {
		return "", fmt.Errorf("password must be at least %d characters", minPasswordLen)
	}
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}
	dk := pbkdf2SHA256([]byte(password), salt, pbkdf2Iterations, derivedKeyBytes)
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", pbkdf2Iterations, hex.EncodeToString(salt), hex.EncodeToString(dk)), nil
}

// VerifyPassword checks a plaintext password against a stored PBKDF2-HMAC-SHA256 hash
// using constant-time comparison.
func VerifyPassword(password, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations < 10000 || iterations > 2000000 {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil || len(salt) < 8 {
		return false
	}
	expected, err := hex.DecodeString(parts[3])
	if err != nil || len(expected) == 0 {
		return false
	}
	actual := pbkdf2SHA256([]byte(password), salt, iterations, len(expected))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

// pbkdf2SHA256 implements RFC 2898 PBKDF2 with HMAC-SHA256 using Go stdlib primitives.
func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	out := make([]byte, 0, numBlocks*hashLen)

	var buf [4]byte
	for block := 1; block <= numBlocks; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		binary.BigEndian.PutUint32(buf[:], uint32(block))
		mac.Write(buf[:])
		u := mac.Sum(nil)

		t := make([]byte, len(u))
		copy(t, u)

		for i := 1; i < iter; i++ {
			mac.Reset()
			mac.Write(u)
			u = mac.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

// SessionClaims represents a verified RADAR superuser session.
type SessionClaims struct {
	Username  string    `json:"username"`
	IssuedAt  time.Time `json:"issuedAt"`
	ExpiresAt time.Time `json:"expiresAt"`
	TokenID   string    `json:"tokenId"`
}

// SessionManager issues, verifies, and revokes HMAC-SHA256 signed Bearer tokens.
type SessionManager struct {
	secret  []byte
	ttl     time.Duration
	mu      sync.RWMutex
	revoked map[string]time.Time
}

// NewSessionManager creates a session manager using provided secret bytes or a random 32-byte boot key.
func NewSessionManager(secret string, ttl time.Duration) (*SessionManager, error) {
	if ttl <= 0 {
		ttl = defaultSessionTTL
	}
	var key []byte
	if strings.TrimSpace(secret) != "" {
		sum := sha256.Sum256([]byte(secret))
		key = sum[:]
	} else {
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, fmt.Errorf("failed to initialize session secret: %w", err)
		}
	}
	return &SessionManager{
		secret:  key,
		ttl:     ttl,
		revoked: make(map[string]time.Time),
	}, nil
}

// Issue generates a signed session token for username.
func (m *SessionManager) Issue(username string, now time.Time) (string, SessionClaims, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return "", SessionClaims{}, errors.New("username is required")
	}
	idBytes := make([]byte, 12)
	if _, err := rand.Read(idBytes); err != nil {
		return "", SessionClaims{}, err
	}
	claims := SessionClaims{
		Username:  username,
		IssuedAt:  now.UTC(),
		ExpiresAt: now.UTC().Add(m.ttl),
		TokenID:   hex.EncodeToString(idBytes),
	}
	payload := fmt.Sprintf("%s|%d|%d|%s", claims.Username, claims.IssuedAt.Unix(), claims.ExpiresAt.Unix(), claims.TokenID)
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	sig := m.sign(encoded)
	return encoded + "." + sig, claims, nil
}

// Verify checks signature, expiration, and revocation list for a Bearer token.
func (m *SessionManager) Verify(token string, now time.Time) (SessionClaims, bool) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 2 {
		return SessionClaims{}, false
	}
	expectedSig := m.sign(parts[0])
	if subtle.ConstantTimeCompare([]byte(parts[1]), []byte(expectedSig)) != 1 {
		return SessionClaims{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return SessionClaims{}, false
	}
	fields := strings.Split(string(raw), "|")
	if len(fields) != 4 {
		return SessionClaims{}, false
	}
	iatUnix, err1 := strconv.ParseInt(fields[1], 10, 64)
	expUnix, err2 := strconv.ParseInt(fields[2], 10, 64)
	if err1 != nil || err2 != nil {
		return SessionClaims{}, false
	}
	exp := time.Unix(expUnix, 0).UTC()
	if now.UTC().After(exp) {
		return SessionClaims{}, false
	}
	tokenID := fields[3]
	m.mu.RLock()
	_, isRevoked := m.revoked[tokenID]
	m.mu.RUnlock()
	if isRevoked {
		return SessionClaims{}, false
	}
	return SessionClaims{
		Username:  fields[0],
		IssuedAt:  time.Unix(iatUnix, 0).UTC(),
		ExpiresAt: exp,
		TokenID:   tokenID,
	}, true
}

// Revoke invalidates a token until it expires.
func (m *SessionManager) Revoke(token string, now time.Time) {
	claims, ok := m.Verify(token, now)
	if !ok {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.revoked[claims.TokenID] = claims.ExpiresAt
	for id, exp := range m.revoked {
		if now.UTC().After(exp) {
			delete(m.revoked, id)
		}
	}
}

func (m *SessionManager) sign(encodedPayload string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(encodedPayload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

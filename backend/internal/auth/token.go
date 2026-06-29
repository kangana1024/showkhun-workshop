package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"

	"github.com/golang-jwt/jwt/v5"
)

// TokenType distinguishes access tokens (sent on every API call) from refresh
// tokens (exchanged for a new access token). Encoding the type as a claim and
// checking it on verification stops a refresh token being replayed as an access
// token, and vice versa.
type TokenType string

const (
	// AccessToken authorises API requests; short-lived.
	AccessToken TokenType = "access"
	// RefreshToken is exchanged for a new access token; longer-lived.
	RefreshToken TokenType = "refresh"
)

// Claims is the JWT payload. Role is carried on the access token so the RBAC
// middleware can authorise without a database round-trip on the hot path.
type Claims struct {
	Role model.UserRole `json:"role,omitempty"`
	Type TokenType      `json:"typ"`
	jwt.RegisteredClaims
}

// Errors surfaced by token verification.
var (
	ErrInvalidToken = errors.New("auth: invalid token")
	ErrExpiredToken = errors.New("auth: token expired")
	ErrWrongType    = errors.New("auth: unexpected token type")
)

// TokenManager issues and verifies HS256 JWTs. The signing secret never leaves
// this type.
type TokenManager struct {
	secret     []byte
	issuer     string
	accessTTL  time.Duration
	refreshTTL time.Duration
	skew       time.Duration
}

// NewTokenManager constructs a TokenManager. The secret must be non-empty; the
// caller (config) is responsible for enforcing a minimum length.
func NewTokenManager(secret, issuer string, accessTTL, refreshTTL, skew time.Duration) (*TokenManager, error) {
	if secret == "" {
		return nil, errors.New("auth: jwt secret must not be empty")
	}
	return &TokenManager{
		secret:     []byte(secret),
		issuer:     issuer,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		skew:       skew,
	}, nil
}

// IssuedTokens bundles a freshly minted access/refresh pair plus the access
// token's expiry so the client can schedule a refresh.
type IssuedTokens struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

// Issue mints an access+refresh pair for the given user.
func (m *TokenManager) Issue(user *model.User) (IssuedTokens, error) {
	now := time.Now()
	sub := user.ID.Hex()

	access, accessExp, err := m.sign(sub, user.Role, AccessToken, m.accessTTL, now)
	if err != nil {
		return IssuedTokens{}, err
	}
	// The refresh token carries no role: it only proves identity for re-issuing
	// an access token, and the role is re-read from the user record at that time.
	refresh, refreshExp, err := m.sign(sub, "", RefreshToken, m.refreshTTL, now)
	if err != nil {
		return IssuedTokens{}, err
	}
	return IssuedTokens{
		AccessToken:      access,
		RefreshToken:     refresh,
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
	}, nil
}

func (m *TokenManager) sign(subject string, role model.UserRole, typ TokenType, ttl time.Duration, now time.Time) (string, time.Time, error) {
	exp := now.Add(ttl)
	claims := Claims{
		Role: role,
		Type: typ,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   subject,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign token: %w", err)
	}
	return signed, exp, nil
}

// Verify parses and validates a token string, requiring the given type. It pins
// the signing method to HMAC (rejecting "none" and RSA/EC algorithm-confusion
// attempts), enforces the issuer and expiry with the configured clock skew, and
// returns the typed claims on success.
func (m *TokenManager) Verify(tokenString string, expected TokenType) (*Claims, error) {
	parser := jwt.NewParser(
		// Pin the accepted algorithm — this is the primary defence against the
		// "alg":"none" and HMAC/RSA confusion attacks.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithLeeway(m.skew),
		jwt.WithExpirationRequired(),
	)

	claims := &Claims{}
	token, err := parser.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		// Defence in depth: re-check the method inside the keyfunc too.
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("%w: unexpected signing method %q", ErrInvalidToken, t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if !token.Valid {
		return nil, ErrInvalidToken
	}
	if claims.Type != expected {
		return nil, ErrWrongType
	}
	return claims, nil
}

// AccessTTL exposes the configured access-token lifetime.
func (m *TokenManager) AccessTTL() time.Duration { return m.accessTTL }

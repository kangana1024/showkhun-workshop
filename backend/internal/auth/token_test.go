package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const testSecret = "test-secret-at-least-32-bytes-long-xx"

func newTestManager(t *testing.T) *TokenManager {
	t.Helper()
	tm, err := NewTokenManager(testSecret, "test-issuer", 15*time.Minute, time.Hour, 30*time.Second)
	if err != nil {
		t.Fatalf("NewTokenManager() error = %v", err)
	}
	return tm
}

func testUser() *model.User {
	return &model.User{ID: bson.NewObjectID(), Role: model.UserRoleOperator}
}

func TestNewTokenManager_EmptySecret(t *testing.T) {
	if _, err := NewTokenManager("", "iss", time.Minute, time.Hour, 0); err == nil {
		t.Fatal("expected error for empty secret, got nil")
	}
}

func TestTokenManager_IssueAndVerify(t *testing.T) {
	tm := newTestManager(t)
	user := testUser()

	tokens, err := tm.Issue(user)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	// Access token verifies as access and carries the role + subject.
	claims, err := tm.Verify(tokens.AccessToken, AccessToken)
	if err != nil {
		t.Fatalf("Verify(access) error = %v", err)
	}
	if claims.Subject != user.ID.Hex() {
		t.Errorf("subject = %q, want %q", claims.Subject, user.ID.Hex())
	}
	if claims.Role != model.UserRoleOperator {
		t.Errorf("role = %q, want operator", claims.Role)
	}

	// Refresh token verifies as refresh and carries no role.
	rclaims, err := tm.Verify(tokens.RefreshToken, RefreshToken)
	if err != nil {
		t.Fatalf("Verify(refresh) error = %v", err)
	}
	if rclaims.Role != "" {
		t.Errorf("refresh token role = %q, want empty", rclaims.Role)
	}
}

// TestTokenManager_EmbedsVersionAndRefreshJTI verifies the hardening additions:
// the user's TokenVersion is stamped on both tokens, and the refresh token gets a
// unique jti (surfaced on IssuedTokens) so it can be rotated/tracked.
func TestTokenManager_EmbedsVersionAndRefreshJTI(t *testing.T) {
	tm := newTestManager(t)
	user := testUser()
	user.TokenVersion = 7

	tokens, err := tm.Issue(user)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if tokens.RefreshJTI == "" {
		t.Fatal("expected a non-empty refresh jti on IssuedTokens")
	}

	access, err := tm.Verify(tokens.AccessToken, AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if access.Ver != 7 {
		t.Errorf("access token ver = %d, want 7", access.Ver)
	}

	refresh, err := tm.Verify(tokens.RefreshToken, RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if refresh.Ver != 7 {
		t.Errorf("refresh token ver = %d, want 7", refresh.Ver)
	}
	if refresh.ID != tokens.RefreshJTI {
		t.Errorf("refresh token jti = %q, want %q (matches IssuedTokens.RefreshJTI)", refresh.ID, tokens.RefreshJTI)
	}

	// Two issuances must produce distinct refresh jtis.
	tokens2, err := tm.Issue(user)
	if err != nil {
		t.Fatal(err)
	}
	if tokens2.RefreshJTI == tokens.RefreshJTI {
		t.Fatal("refresh jti was not unique across issuances")
	}
}

func TestTokenManager_VerifyRejects(t *testing.T) {
	tm := newTestManager(t)
	user := testUser()
	tokens, err := tm.Issue(user)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("wrong type: refresh used as access", func(t *testing.T) {
		if _, err := tm.Verify(tokens.RefreshToken, AccessToken); !errors.Is(err, ErrWrongType) {
			t.Fatalf("err = %v, want ErrWrongType", err)
		}
	})

	t.Run("wrong type: access used as refresh", func(t *testing.T) {
		if _, err := tm.Verify(tokens.AccessToken, RefreshToken); !errors.Is(err, ErrWrongType) {
			t.Fatalf("err = %v, want ErrWrongType", err)
		}
	})

	t.Run("tampered signature", func(t *testing.T) {
		parts := strings.Split(tokens.AccessToken, ".")
		tampered := parts[0] + "." + parts[1] + "." + parts[2] + "x"
		if _, err := tm.Verify(tampered, AccessToken); err == nil {
			t.Fatal("expected error for tampered token, got nil")
		}
	})

	t.Run("tampered payload", func(t *testing.T) {
		parts := strings.Split(tokens.AccessToken, ".")
		// Flip a character in the payload; the signature no longer matches.
		payload := []byte(parts[1])
		payload[0] ^= 0x01
		tampered := parts[0] + "." + string(payload) + "." + parts[2]
		if _, err := tm.Verify(tampered, AccessToken); err == nil {
			t.Fatal("expected error for tampered payload, got nil")
		}
	})

	t.Run("wrong secret", func(t *testing.T) {
		other, _ := NewTokenManager("another-secret-at-least-32-bytes-xxx", "test-issuer", time.Minute, time.Hour, 0)
		if _, err := other.Verify(tokens.AccessToken, AccessToken); err == nil {
			t.Fatal("expected error verifying with a different secret, got nil")
		}
	})

	t.Run("wrong issuer", func(t *testing.T) {
		other, _ := NewTokenManager(testSecret, "different-issuer", time.Minute, time.Hour, 0)
		if _, err := other.Verify(tokens.AccessToken, AccessToken); err == nil {
			t.Fatal("expected error for wrong issuer, got nil")
		}
	})

	t.Run("garbage", func(t *testing.T) {
		if _, err := tm.Verify("not.a.jwt", AccessToken); err == nil {
			t.Fatal("expected error for garbage token, got nil")
		}
	})
}

func TestTokenManager_RejectsExpired(t *testing.T) {
	// Negative TTL plus a tiny skew yields an already-expired token.
	tm, err := NewTokenManager(testSecret, "test-issuer", -2*time.Minute, time.Hour, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := tm.Issue(testUser())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tm.Verify(tokens.AccessToken, AccessToken); !errors.Is(err, ErrExpiredToken) {
		t.Fatalf("err = %v, want ErrExpiredToken", err)
	}
}

func TestTokenManager_ClockSkewTolerated(t *testing.T) {
	// Token expired 20s ago but the manager tolerates 60s of skew, so it verifies.
	tm, err := NewTokenManager(testSecret, "test-issuer", -20*time.Second, time.Hour, 60*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := tm.Issue(testUser())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tm.Verify(tokens.AccessToken, AccessToken); err != nil {
		t.Fatalf("Verify within skew window error = %v, want nil", err)
	}
}

// TestTokenManager_RejectsNoneAlg forges a token with "alg":"none" and asserts
// the verifier refuses it — the classic JWT downgrade attack.
func TestTokenManager_RejectsNoneAlg(t *testing.T) {
	tm := newTestManager(t)

	claims := Claims{
		Type: AccessToken,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "test-issuer",
			Subject:   "attacker",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	signed, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("sign none-alg token error = %v", err)
	}
	if _, err := tm.Verify(signed, AccessToken); err == nil {
		t.Fatal("verifier accepted an alg:none token, want rejection")
	}
}

// TestTokenManager_RejectsAlgConfusion forges an RS256 token and asserts the
// HMAC verifier refuses it rather than mistreating the RSA public key as an HMAC
// secret (the RS/HS algorithm-confusion attack).
func TestTokenManager_RejectsAlgConfusion(t *testing.T) {
	tm := newTestManager(t)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	claims := Claims{
		Type: AccessToken,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "test-issuer",
			Subject:   "attacker",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := tok.SignedString(key)
	if err != nil {
		t.Fatalf("sign RS256 token error = %v", err)
	}
	if _, err := tm.Verify(signed, AccessToken); err == nil {
		t.Fatal("verifier accepted an RS256 token, want rejection (alg confusion)")
	}
}

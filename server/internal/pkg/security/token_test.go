package security

import (
	"crypto/rand"
	"encoding/hex"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"server/internal/pkg/identity"
	"testing"
	"time"
)

func secretForTest(t *testing.T) string {
	t.Helper()
	var b [32]byte
	_, e := rand.Read(b[:])
	require.NoError(t, e)
	return hex.EncodeToString(b[:])
}
func TestJWTIsolation(t *testing.T) {
	t.Setenv("APP_JWT_SECRET", secretForTest(t))
	t.Setenv("ADMIN_JWT_SECRET", secretForTest(t))
	app, _, e := Issue(identity.Principal{ID: 1, Audience: "app", TokenVersion: 1, DeviceID: "test"})
	require.NoError(t, e)
	admin, _, e := Issue(identity.Principal{ID: 2, Audience: "admin", TokenVersion: 1})
	require.NoError(t, e)
	_, e = Parse(app, "app")
	require.NoError(t, e)
	_, e = Parse(app, "admin")
	require.Error(t, e)
	_, e = Parse(admin, "app")
	require.Error(t, e)
	_, e = Parse(app+"tamper", "app")
	require.Error(t, e)
	key, e := secret("app")
	require.NoError(t, e)
	expired := Claims{RegisteredClaims: jwt.RegisteredClaims{Issuer: "miliao", Subject: "1", Audience: jwt.ClaimStrings{"app"}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))}, TokenVersion: 1}
	raw, e := jwt.NewWithClaims(jwt.SigningMethodHS256, expired).SignedString(key)
	require.NoError(t, e)
	_, e = Parse(raw, "app")
	require.Error(t, e)
	t.Setenv("ADMIN_JWT_SECRET", string(key))
	_, _, e = Issue(identity.Principal{ID: 1, Audience: "app"})
	require.Error(t, e)
}

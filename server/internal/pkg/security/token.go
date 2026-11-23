package security

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/golang-jwt/jwt/v5"
	"os"
	"server/internal/consts"
	"server/internal/pkg/identity"
	"strconv"
	"time"
)

type Claims struct {
	jwt.RegisteredClaims
	TokenVersion int    `json:"tokenVersion"`
	DeviceID     string `json:"deviceId,omitempty"`
}

func secret(aud string) ([]byte, error) {
	a, b := os.Getenv("APP_JWT_SECRET"), os.Getenv("ADMIN_JWT_SECRET")
	if len(a) < 32 || len(b) < 32 || a == b {
		return nil, gerror.NewCode(consts.ErrProviderUnavailable)
	}
	switch aud {
	case "app":
		return []byte(a), nil
	case "admin":
		return []byte(b), nil
	default:
		return nil, gerror.NewCode(consts.ErrUnauthorized)
	}
}
func Issue(p identity.Principal) (string, int64, error) {
	key, err := secret(p.Audience)
	if err != nil {
		return "", 0, err
	}
	now := time.Now()
	expiry := now.Add(2 * time.Hour)
	c := Claims{RegisteredClaims: jwt.RegisteredClaims{Issuer: "miliao", Subject: strconv.FormatInt(p.ID, 10), Audience: jwt.ClaimStrings{p.Audience}, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(expiry)}, TokenVersion: p.TokenVersion, DeviceID: p.DeviceID}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(key)
	return token, expiry.Unix(), err
}
func Parse(raw, aud string) (identity.Principal, error) {
	key, err := secret(aud)
	if err != nil {
		return identity.Principal{}, err
	}
	c := new(Claims)
	_, err = jwt.ParseWithClaims(raw, c, func(_ *jwt.Token) (any, error) { return key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithAudience(aud), jwt.WithIssuer("miliao"), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil {
		return identity.Principal{}, gerror.NewCode(consts.ErrUnauthorized)
	}
	id, err := strconv.ParseInt(c.Subject, 10, 64)
	if err != nil || id <= 0 || c.TokenVersion < 1 {
		return identity.Principal{}, gerror.NewCode(consts.ErrUnauthorized)
	}
	return identity.Principal{ID: id, Audience: aud, TokenVersion: c.TokenVersion, DeviceID: c.DeviceID}, nil
}

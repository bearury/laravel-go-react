package tokens

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.laravel.com/config"
	"go.laravel.com/cookie"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	AccessCookie  = "access_token"
	RefreshCookie = "refresh_token"

	accessToken  = "access"
	refreshToken = "refresh"

	defaultAccessTTL  = 15 * time.Minute
	defaultRefreshTTL = 30 * 24 * time.Hour
)

// Pair holds the tokens issued for a signed-in user.
type Pair struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
}

// Manager signs and verifies JWTs, and stores refresh tokens so they can be
// revoked when a user signs out.
type Manager struct {
	secret     []byte
	issuer     string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewManager reads the JWT settings from the environment.
func NewManager(env *config.Env) *Manager {
	secret := env.String("JWT_SECRET", "")
	if secret == "" {
		secret = env.String("APP_KEY", "")
	}

	return &Manager{
		secret:     []byte(secret),
		issuer:     env.String("JWT_ISSUER", "laravel-go"),
		accessTTL:  positive(env.Value("JWT_ACCESS_TTL", defaultAccessTTL, time.ParseDuration), defaultAccessTTL),
		refreshTTL: positive(env.Value("JWT_REFRESH_TTL", defaultRefreshTTL, time.ParseDuration), defaultRefreshTTL),
	}
}

// Issue signs an access and a refresh token for user and records the refresh
// token's hash so it can be revoked later.
func (m *Manager) Issue(ctx context.Context, user *models.User) (Pair, error) {
	if len(m.secret) == 0 {
		return Pair{}, errors.New("tokens: JWT_SECRET or APP_KEY must be set")
	}

	now := date.Now(ctx)
	access, err := m.sign(user.ID, accessToken, now, m.accessTTL, "")
	if err != nil {
		return Pair{}, err
	}
	id, err := randomID()
	if err != nil {
		return Pair{}, err
	}
	refresh, err := m.sign(user.ID, refreshToken, now, m.refreshTTL, id)
	if err != nil {
		return Pair{}, err
	}

	record := models.RefreshToken{
		UserID:    user.ID,
		TokenHash: hashToken(refresh),
		ExpiresAt: now.Add(m.refreshTTL),
	}
	if err := model.Create(ctx, &record); err != nil {
		return Pair{}, fmt.Errorf("tokens: storing refresh token: %w", err)
	}

	return Pair{
		AccessToken:      access,
		AccessExpiresAt:  now.Add(m.accessTTL),
		RefreshToken:     refresh,
		RefreshExpiresAt: record.ExpiresAt,
	}, nil
}

// UserFromAccess returns the user named by a valid access token, or nil when
// the token is missing, malformed, or expired.
func (m *Manager) UserFromAccess(ctx context.Context, raw string) (*models.User, error) {
	claims, err := m.parse(ctx, raw, accessToken)
	if err != nil {
		return nil, nil
	}

	return m.user(ctx, claims.Subject)
}

// Refresh validates a refresh token, returns its user, and signs a new access
// token. The refresh token itself stays valid until it expires or is revoked.
func (m *Manager) Refresh(ctx context.Context, raw string) (*models.User, Pair, error) {
	claims, err := m.parse(ctx, raw, refreshToken)
	if err != nil {
		return nil, Pair{}, nil
	}

	record, err := model.Query[models.RefreshToken]().
		Where("token_hash", "=", hashToken(raw)).
		WhereNull("revoked_at").
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, Pair{}, nil
	}
	if err != nil {
		return nil, Pair{}, fmt.Errorf("tokens: finding refresh token: %w", err)
	}

	user, err := m.user(ctx, claims.Subject)
	if err != nil || user == nil {
		return nil, Pair{}, err
	}
	if !record.ExpiresAt.After(date.Now(ctx)) {
		return nil, Pair{}, nil
	}

	now := date.Now(ctx)
	access, err := m.sign(user.ID, accessToken, now, m.accessTTL, "")
	if err != nil {
		return nil, Pair{}, err
	}

	return user, Pair{
		AccessToken:      access,
		AccessExpiresAt:  now.Add(m.accessTTL),
		RefreshToken:     raw,
		RefreshExpiresAt: record.ExpiresAt,
	}, nil
}

// Revoke marks the refresh token as no longer usable. An invalid or unknown
// token is ignored so signing out stays idempotent.
func (m *Manager) Revoke(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}

	record, err := model.Query[models.RefreshToken]().
		Where("token_hash", "=", hashToken(raw)).
		WhereNull("revoked_at").
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("tokens: finding refresh token: %w", err)
	}

	now := date.Now(ctx)
	record.RevokedAt = &now
	if err := model.Save(ctx, &record); err != nil {
		return fmt.Errorf("tokens: revoking refresh token: %w", err)
	}

	return nil
}

// SetPairCookies stores a newly issued token pair in the browser.
func (m *Manager) SetPairCookies(res *web.Response, pair Pair) {
	res.WithCookie(cookie.New(AccessCookie, pair.AccessToken, m.accessTTL))
	res.WithCookie(cookie.New(RefreshCookie, pair.RefreshToken, m.refreshTTL))
}

// SetAccessCookie replaces the browser's access token after a refresh.
func (m *Manager) SetAccessCookie(res *web.Response, pair Pair) {
	res.WithCookie(cookie.New(AccessCookie, pair.AccessToken, m.accessTTL))
}

// ClearCookies removes both authentication cookies from the browser.
func (m *Manager) ClearCookies(res *web.Response) {
	res.WithCookie(cookie.Forget(AccessCookie))
	res.WithCookie(cookie.Forget(RefreshCookie))
}

func (m *Manager) sign(userID int64, kind string, now time.Time, ttl time.Duration, id string) (string, error) {
	claims := Claims{
		TokenType: kind,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			ID:        id,
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *Manager) parse(ctx context.Context, raw, kind string) (*Claims, error) {
	claims := &Claims{}
	opts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(func() time.Time { return date.Now(ctx) }),
	}

	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		return m.secret, nil
	}, opts...)
	if err != nil || !token.Valid || claims.TokenType != kind {
		return nil, errors.New("tokens: invalid token")
	}

	return claims, nil
}

func (m *Manager) user(ctx context.Context, id string) (*models.User, error) {
	user, err := model.Find[models.User](ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("tokens: loading user: %w", err)
	}

	return &user, nil
}

// Claims is the payload of both token kinds. TokenType keeps an access token
// from being accepted where a refresh token is expected, and vice versa.
type Claims struct {
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))

	return hex.EncodeToString(sum[:])
}

func randomID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("tokens: generating token id: %w", err)
	}

	return hex.EncodeToString(b), nil
}

func positive(value, fallback time.Duration) time.Duration {
	if value <= 0 {
		return fallback
	}

	return value
}

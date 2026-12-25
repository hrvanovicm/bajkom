package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/labstack/echo/v4"

	"github.com/hrvanovicm/bajkom/infra/config"
	"github.com/hrvanovicm/bajkom/infra/platform"
	"github.com/hrvanovicm/bajkom/shared"
)

const clientIDClaimKey = "bajkom-api"

type Verifier struct {
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
	clientID string
	mu       sync.RWMutex
}

type tokenClaims struct {
	Subject           string                `json:"sub"`
	PreferredUsername string                `json:"preferred_username"`
	Email             string                `json:"email"`
	AuthorizedParty   string                `json:"azp"`
	RealmAccess       roleAccess            `json:"realm_access"`
	ResourceAccess    map[string]roleAccess `json:"resource_access"`
}

type roleAccess struct {
	Roles []string `json:"roles"`
}

func NewVerifier(cfg config.Keycloak, httpClient *http.Client) (*Verifier, error) {
	issuer := strings.TrimSpace(cfg.Issuer)
	if issuer == "" {
		return nil, errors.New("keycloak issuer is required")
	}

	ctx := context.Background()
	if httpClient != nil {
		ctx = oidc.ClientContext(ctx, httpClient)
	}
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, err
	}

	verifier := provider.Verifier(&oidc.Config{
		SkipClientIDCheck: true,
	})
	return &Verifier{provider: provider, verifier: verifier, clientID: cfg.ClientID}, nil
}

func (v *Verifier) Provider() *oidc.Provider {
	if v == nil {
		return nil
	}
	return v.provider
}

func (v *Verifier) Verify(ctx context.Context, rawToken string) (*shared.Claims, error) {
	if v == nil || v.verifier == nil {
		return nil, errors.New("token verifier is not configured")
	}
	idToken, err := v.verifier.Verify(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	var tc tokenClaims
	if err := idToken.Claims(&tc); err != nil {
		return nil, err
	}
	if v.clientID != "" && tc.AuthorizedParty != "" && tc.AuthorizedParty != v.clientID && tc.AuthorizedParty != "account" {
		return nil, errors.New("token authorized party is not allowed")
	}

	claims := &shared.Claims{
		Subject:  tc.Subject,
		Username: tc.PreferredUsername,
		Email:    tc.Email,
	}
	for _, r := range tc.RealmAccess.Roles {
		claims.RealmRoles = append(claims.RealmRoles, shared.Role(r))
	}
	for _, role := range tc.ResourceAccess[clientIDClaimKey].Roles {
		claims.Permissions = append(claims.Permissions, shared.Permission(role))
	}
	return claims, nil
}

func (v *Verifier) Middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims, err := authenticate(c, v)
			if err != nil {
				return err
			}
			platform.SetClaims(c, claims)
			return next(c)
		}
	}
}

func (v *Verifier) RequirePermission(perm shared.Permission) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims, err := authenticate(c, v)
			if err != nil {
				return err
			}
			platform.SetClaims(c, claims)
			if !claims.HasPermission(perm) {
				return shared.Forbidden("missing permission " + string(perm))
			}
			return next(c)
		}
	}
}

func (v *Verifier) RequireAdmin() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims, err := authenticate(c, v)
			if err != nil {
				return err
			}
			platform.SetClaims(c, claims)
			if !claims.HasRole(shared.RoleAdmin) {
				return shared.Forbidden("admin role required")
			}
			return next(c)
		}
	}
}

var (
	defaultVerifierMu sync.RWMutex
	defaultVerifier   *Verifier
)

func SetDefaultVerifier(v *Verifier) {
	defaultVerifierMu.Lock()
	defaultVerifier = v
	defaultVerifierMu.Unlock()
}

func DefaultVerifier() *Verifier {
	defaultVerifierMu.RLock()
	v := defaultVerifier
	defaultVerifierMu.RUnlock()
	return v
}

func RequirePermission(perm shared.Permission) echo.MiddlewareFunc {
	v := DefaultVerifier()
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if v == nil {
				return shared.Unauthorized("authentication is not configured")
			}
			return v.RequirePermission(perm)(next)(c)
		}
	}
}

func RequireAdmin() echo.MiddlewareFunc {
	v := DefaultVerifier()
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if v == nil {
				return shared.Unauthorized("authentication is not configured")
			}
			return v.RequireAdmin()(next)(c)
		}
	}
}

func authenticate(c echo.Context, v *Verifier) (*shared.Claims, error) {
	if existing := platform.Claims(c); existing != nil {
		return existing, nil
	}
	raw, err := bearerToken(c)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, shared.Unauthorized("authentication is not configured")
	}
	claims, err := v.Verify(c.Request().Context(), raw)
	if err != nil {
		return nil, shared.Unauthorized("invalid or expired token")
	}
	return claims, nil
}

func bearerToken(c echo.Context) (string, error) {
	header := strings.TrimSpace(c.Request().Header.Get(echo.HeaderAuthorization))
	if header == "" {
		return "", shared.Unauthorized("missing authorization header")
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", shared.Unauthorized("invalid authorization header")
	}
	return strings.TrimSpace(parts[1]), nil
}

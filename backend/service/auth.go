package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

const (
	// RefreshTokenTTL is the long-lived lifetime of a persisted refresh token.
	// Exported so consumers (e.g. the HTTP cookie layer) can derive the cookie
	// Max-Age from a single source of truth instead of a second hardcoded value.
	RefreshTokenTTL = 30 * 24 * time.Hour
	// accessTokenExpiresIn is the access token lifetime in seconds (15 minutes),
	// matching utils.AccessTokenTTL in the token helpers.
	accessTokenExpiresIn = 15 * 60
)

// TokenPair is an access JWT plus the opaque refresh token that rotates it.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int // seconds until the access token expires
}

// AuthService is the application-layer auth surface: login, refresh, logout,
// and access-token authentication.
// Viewer is the authenticated user's own profile.
type Viewer struct {
	ID          int64
	Email       string
	DisplayName string
	Roles       []string
}

type AuthService interface {
	Login(ctx context.Context, email, password string) (TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
	Authenticate(ctx context.Context, accessToken string) (utils.Principal, error)
	Viewer(ctx context.Context) (Viewer, error)
	Register(ctx context.Context, input RegisterInput) (db.User, error)
	CreateStaffUser(ctx context.Context, input CreateStaffInput) (db.User, error)
}

// RegisterInput is the self-registration payload. It always creates a
// customer account.
type RegisterInput struct {
	Email       string
	Password    string
	DisplayName string
}

// CreateStaffInput is the admin payload for creating a staff account.
type CreateStaffInput struct {
	RegisterInput
	Role string
}

type authService struct {
	repository repository.AuthRepository
	secret     string
	issuer     string
	audience   string
}

// NewAuthService constructs an AuthService backed by the given db.
// The secret, issuer and audience are the values used to sign and verify
// access JWTs (typically from JWT_SECRET/JWT_ISSUER/JWT_AUDIENCE env vars).
func NewAuthService(repository repository.AuthRepository, secret, issuer, audience string) AuthService {
	return &authService{repository: repository, secret: secret, issuer: issuer, audience: audience}
}

// Register creates a customer account (BR-ACC-08: self-registration never
// creates staff).
func (s *authService) Register(ctx context.Context, input RegisterInput) (db.User, error) {
	return s.createUser(ctx, input, "customer")
}

// CreateStaffUser creates a staff account with the given role. Only an admin
// (user.manage) may call it.
func (s *authService) CreateStaffUser(ctx context.Context, input CreateStaffInput) (db.User, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.User{}, err
	}
	if err := requirePermission(principal, "user.manage"); err != nil {
		return db.User{}, err
	}
	if strings.TrimSpace(input.Role) == "" || input.Role == "customer" {
		return db.User{}, fmt.Errorf("%w: staff role is required", ErrInvalidInput)
	}
	return s.createUser(ctx, input.RegisterInput, input.Role)
}

// createUser validates the account payload, hashes the password, and assigns
// the role.
func (s *authService) createUser(ctx context.Context, input RegisterInput, roleName string) (db.User, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	displayName := strings.TrimSpace(input.DisplayName)
	if !strings.Contains(email, "@") {
		return db.User{}, fmt.Errorf("%w: a valid email is required", ErrInvalidInput)
	}
	if len(input.Password) < 8 {
		return db.User{}, fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}
	if displayName == "" {
		displayName = email
	}

	if _, err := s.repository.GetUserByEmail(ctx, email); err == nil {
		return db.User{}, fmt.Errorf("%w: email is already registered", ErrConflict)
	} else if !errors.Is(err, repository.ErrNotFound) {
		return db.User{}, fmt.Errorf("check user: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return db.User{}, fmt.Errorf("hash password: %w", err)
	}
	user, err := s.repository.CreateUser(ctx, db.CreateUserParams{
		Email: email, PasswordHash: string(hash), DisplayName: displayName,
	})
	if err != nil {
		return db.User{}, fmt.Errorf("create user: %w", err)
	}
	role, err := s.repository.GetRoleByName(ctx, roleName)
	if err != nil {
		return db.User{}, fmt.Errorf("resolve role %q: %w", roleName, err)
	}
	if err := s.repository.AssignRoleToUser(ctx, db.AssignRoleToUserParams{UserID: user.ID, RoleID: role.ID}); err != nil {
		return db.User{}, fmt.Errorf("assign role %q: %w", roleName, err)
	}
	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (TokenPair, error) {
	user, err := s.repository.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return TokenPair{}, ErrUnauthenticated
		}
		return TokenPair{}, fmt.Errorf("get user: %w", err)
	}
	if !user.IsActive {
		return TokenPair{}, ErrUnauthenticated
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return TokenPair{}, ErrUnauthenticated
	}
	return s.issueTokenPair(ctx, user)
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	token, err := s.findRefreshToken(ctx, refreshToken)
	if err != nil {
		return TokenPair{}, err
	}
	user, err := s.loadActiveUser(ctx, token.UserID)
	if err != nil {
		return TokenPair{}, err
	}
	roleNames, permissionCodes, err := s.loadRoleNamesAndPermissionCodes(ctx, user.ID)
	if err != nil {
		return TokenPair{}, err
	}
	accessToken, err := utils.SignAccessToken(s.secret, s.issuer, s.audience, user.ID, roleNames, permissionCodes)
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign access token: %w", err)
	}
	rawToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return TokenPair{}, fmt.Errorf("generate refresh token: %w", err)
	}
	tokenHash := utils.HashRefreshToken(rawToken)
	expiresAt := time.Now().Add(RefreshTokenTTL)
	// Revoke the presented token and insert the rotated token atomically. If
	// either operation fails the transaction rolls back, so the user is never
	// left with a revoked token and no replacement. A compare-and-swap conflict
	// means the presented token was already rotated (a replay/race loser), so
	// it is rejected as an invalid refresh token, never as an internal error.
	if _, err := s.repository.RotateRefreshToken(ctx, token.ID, tokenHash, user.ID, expiresAt); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return TokenPair{}, ErrInvalidRefreshToken
		}
		return TokenPair{}, fmt.Errorf("rotate refresh token: %w", err)
	}
	return TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawToken,
		ExpiresIn:    accessTokenExpiresIn,
	}, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	token, err := s.findRefreshToken(ctx, refreshToken)
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			return nil // unknown/revoked/expired token: logout is idempotent
		}
		return err // surface infrastructure failures (e.g. GetRefreshTokenByHash)
	}
	return s.repository.RevokeRefreshToken(ctx, token.ID)
}

func (s *authService) Authenticate(ctx context.Context, accessToken string) (utils.Principal, error) {
	userID, err := utils.VerifyAccessToken(s.secret, s.issuer, s.audience, accessToken)
	if err != nil {
		if errors.Is(err, utils.ErrExpired) {
			return utils.Principal{}, ErrTokenExpired
		}
		return utils.Principal{}, ErrUnauthenticated
	}
	user, err := s.loadActiveUser(ctx, userID)
	if err != nil {
		return utils.Principal{}, err
	}
	roleNames, permissionCodes, err := s.loadRoleNamesAndPermissionCodes(ctx, user.ID)
	if err != nil {
		return utils.Principal{}, err
	}
	return utils.NewPrincipal(user.ID, roleNames, permissionCodes), nil
}

// Viewer returns the authenticated principal's profile. Anonymous callers
// fail closed with ErrUnauthenticated.
func (s *authService) Viewer(ctx context.Context) (Viewer, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return Viewer{}, err
	}
	user, err := s.loadActiveUser(ctx, principal.UserID)
	if err != nil {
		return Viewer{}, err
	}
	roles := make([]string, 0, len(principal.Roles))
	for role := range principal.Roles {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	return Viewer{ID: user.ID, Email: user.Email, DisplayName: user.DisplayName, Roles: roles}, nil
}

// issueTokenPair issues a fresh access token and a rotated refresh token for
// the user, persists the hashed refresh token, and returns the pair. It is
// the single place where token-issuance logic lives (sign, generate, hash,
// insert, build TokenPair) so a change to issuance is made in one place.
func (s *authService) issueTokenPair(ctx context.Context, user db.User) (TokenPair, error) {
	roleNames, permissionCodes, err := s.loadRoleNamesAndPermissionCodes(ctx, user.ID)
	if err != nil {
		return TokenPair{}, err
	}
	accessToken, err := utils.SignAccessToken(s.secret, s.issuer, s.audience, user.ID, roleNames, permissionCodes)
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign access token: %w", err)
	}
	rawToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return TokenPair{}, fmt.Errorf("generate refresh token: %w", err)
	}
	tokenHash := utils.HashRefreshToken(rawToken)
	expiresAt := time.Now().Add(RefreshTokenTTL)
	if _, err := s.repository.InsertRefreshToken(ctx, tokenHash, user.ID, expiresAt); err != nil {
		return TokenPair{}, fmt.Errorf("insert refresh token: %w", err)
	}
	return TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawToken,
		ExpiresIn:    accessTokenExpiresIn,
	}, nil
}

// loadActiveUser loads the user by ID and fails closed with
// ErrUnauthenticated when the user is missing or inactive.
func (s *authService) loadActiveUser(ctx context.Context, userID int64) (db.User, error) {
	user, err := s.repository.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return db.User{}, ErrUnauthenticated
		}
		return db.User{}, fmt.Errorf("get user: %w", err)
	}
	if !user.IsActive {
		return db.User{}, ErrUnauthenticated
	}
	return user, nil
}

// findRefreshToken looks up a raw refresh token by its hash and rejects
// missing, revoked and expired tokens with ErrInvalidRefreshToken.
func (s *authService) findRefreshToken(ctx context.Context, refreshToken string) (db.RefreshToken, error) {
	tokenHash := utils.HashRefreshToken(refreshToken)
	token, err := s.repository.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return db.RefreshToken{}, ErrInvalidRefreshToken
		}
		return db.RefreshToken{}, fmt.Errorf("get refresh token: %w", err)
	}
	if token.RevokedAt.Valid {
		return db.RefreshToken{}, ErrInvalidRefreshToken
	}
	if time.Now().After(token.ExpiresAt) {
		return db.RefreshToken{}, ErrInvalidRefreshToken
	}
	return token, nil
}

// loadRoleNamesAndPermissionCodes returns the role names and permission codes
// granted to the user, flattened across all of the user's roles.
func (s *authService) loadRoleNamesAndPermissionCodes(ctx context.Context, userID int64) ([]string, []string, error) {
	roles, err := s.repository.ListUserRoles(ctx, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("list user roles: %w", err)
	}
	roleNames := make([]string, 0, len(roles))
	permissionCodes := make([]string, 0)
	for _, role := range roles {
		roleNames = append(roleNames, role.Name)
		permissions, err := s.repository.ListRolePermissions(ctx, role.ID)
		if err != nil {
			return nil, nil, fmt.Errorf("list role permissions: %w", err)
		}
		for _, permission := range permissions {
			permissionCodes = append(permissionCodes, permission.Code)
		}
	}
	return roleNames, permissionCodes, nil
}

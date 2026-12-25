package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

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
	Phone       string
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
	UpdateProfile(ctx context.Context, input UpdateProfileInput) (Viewer, error)
	UpdatePassword(ctx context.Context, currentPassword, newPassword string) error
	// User administration (FR-USR-01, FR-ROLE-02).
	ListUsers(ctx context.Context, q string, pageSize, pageOffset int32) ([]UserView, error)
	Roles(ctx context.Context) ([]RoleView, error)
	SetUserRole(ctx context.Context, userID int64, role string) (UserView, error)
	SetUserActive(ctx context.Context, userID int64, isActive bool) (UserView, error)
	UpdateUser(ctx context.Context, userID int64, input UpdateProfileInput) (UserView, error)
}

// RoleView is a role with the permissions granted to it (FR-ROLE-02).
type RoleView struct {
	Name        string
	Description string
	Permissions []string
}

// UserView is a user account with its single assigned role.
type UserView struct {
	ID          int64
	Email       string
	DisplayName string
	Phone       string
	Position    string
	HireDate    string
	IsActive    bool
	Role        string
	CreatedAt   time.Time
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

// UpdateProfileInput updates the caller's own profile.
type UpdateProfileInput struct {
	DisplayName *string
	Phone       *string
}

type authService struct {
	repository repository.AuthRepository
	secret     string
	issuer     string
	audience   string
	limiter    *loginLimiter
}

// NewAuthService constructs an AuthService backed by the given db.
// The secret, issuer and audience are the values used to sign and verify
// access JWTs (typically from JWT_SECRET/JWT_ISSUER/JWT_AUDIENCE env vars).
func NewAuthService(repository repository.AuthRepository, secret, issuer, audience string) AuthService {
	return &authService{
		repository: repository, secret: secret, issuer: issuer, audience: audience,
		limiter: newLoginLimiter(),
	}
}

// Register creates a customer account (BR-ACC-08: self-registration never
// creates staff).
func (s *authService) Register(ctx context.Context, input RegisterInput) (db.User, error) {
	return s.createUser(ctx, input, "customer", nil)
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
	// The account, its role and the audit entry are written atomically.
	user, err := s.createUser(ctx, input.RegisterInput, input.Role, &db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "create", Entity: "user",
		AfterSummary: fmt.Sprintf("role=%s", input.Role),
	})
	if err != nil {
		return db.User{}, err
	}
	return user, nil
}

// createUser validates the account payload, hashes the password, and assigns
// the role.
func (s *authService) createUser(ctx context.Context, input RegisterInput, roleName string, audit *db.CreateAuditLogParams) (db.User, error) {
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

	hash, err := utils.HashPassword(input.Password)
	if err != nil {
		return db.User{}, fmt.Errorf("hash password: %w", err)
	}
	role, err := s.repository.GetRoleByName(ctx, roleName)
	if err != nil {
		return db.User{}, fmt.Errorf("resolve role %q: %w", roleName, err)
	}
	params := db.CreateUserParams{
		Email: email, PasswordHash: hash, DisplayName: displayName,
	}
	if audit != nil {
		return s.repository.CreateUserWithRoleAndAudit(ctx, params, role.ID, *audit)
	}
	user, err := s.repository.CreateUser(ctx, params)
	if err != nil {
		return db.User{}, fmt.Errorf("create user: %w", err)
	}
	if err := s.repository.AssignRoleToUser(ctx, db.AssignRoleToUserParams{UserID: user.ID, RoleID: role.ID}); err != nil {
		return db.User{}, fmt.Errorf("assign role %q: %w", roleName, err)
	}
	return user, nil
}

// UpdateProfile updates the authenticated user's display name and phone.
func (s *authService) UpdateProfile(ctx context.Context, input UpdateProfileInput) (Viewer, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return Viewer{}, err
	}
	if input.DisplayName == nil && input.Phone == nil {
		return Viewer{}, fmt.Errorf("%w: nothing to update", ErrInvalidInput)
	}
	current, err := s.repository.GetUserByID(ctx, principal.UserID)
	if err != nil {
		return Viewer{}, fmt.Errorf("get user: %w", err)
	}
	displayName := current.DisplayName
	if input.DisplayName != nil {
		displayName = strings.TrimSpace(*input.DisplayName)
		if displayName == "" {
			return Viewer{}, fmt.Errorf("%w: display name is required", ErrInvalidInput)
		}
	}
	phone := current.Phone
	if input.Phone != nil {
		phone = sql.NullString{String: strings.TrimSpace(*input.Phone), Valid: strings.TrimSpace(*input.Phone) != ""}
	}
	user, err := s.repository.UpdateUserProfile(ctx, db.UpdateUserProfileParams{
		ID: principal.UserID, DisplayName: displayName, Phone: phone,
	})
	if err != nil {
		return Viewer{}, fmt.Errorf("update profile: %w", err)
	}
	// Keep the customer record in sync with the account profile (FR-CUST-02).
	if customer, err := s.repository.GetCustomerByUserID(ctx, principal.UserID); err == nil {
		if _, err := s.repository.UpdateCustomerProfile(ctx, db.UpdateCustomerProfileParams{
			ID: customer.ID, DisplayName: displayName, Phone: phone,
		}); err != nil {
			return Viewer{}, fmt.Errorf("update customer profile: %w", err)
		}
	} else if !errors.Is(err, repository.ErrNotFound) {
		return Viewer{}, fmt.Errorf("get customer: %w", err)
	}
	roles := make([]string, 0, len(principal.Roles))
	for role := range principal.Roles {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	return Viewer{ID: user.ID, Email: user.Email, DisplayName: user.DisplayName, Phone: nullStringValue(user.Phone), Roles: roles}, nil
}

// UpdatePassword changes the authenticated user's password after verifying the
// current one.
func (s *authService) UpdatePassword(ctx context.Context, currentPassword, newPassword string) error {
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	if len(newPassword) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}
	user, err := s.repository.GetUserByID(ctx, principal.UserID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if err := utils.VerifyPassword(user.PasswordHash, currentPassword); err != nil {
		return ErrUnauthenticated
	}
	hash, err := utils.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	if _, err := s.repository.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID: principal.UserID, PasswordHash: hash,
	}); err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	return nil
}

func (s *authService) Login(ctx context.Context, email, password string) (TokenPair, error) {
	account := strings.ToLower(strings.TrimSpace(email))
	source := utils.SourceIPFromContext(ctx)
	// Reserve the attempt atomically with the limit check, before the user
	// lookup or password verification, so concurrent bursts cannot exceed the cap.
	var reservedAt time.Time
	if s.limiter != nil {
		var ok bool
		reservedAt, ok = s.limiter.Reserve(account, source)
		if !ok {
			return TokenPair{}, ErrLoginThrottled
		}
	}
	release := func() {
		if s.limiter != nil {
			s.limiter.Release(account, source, reservedAt)
		}
	}

	user, err := s.repository.GetUserByEmail(ctx, account)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return TokenPair{}, ErrUnauthenticated // reserved failure stands
		}
		release() // infrastructure failure does not consume quota
		return TokenPair{}, fmt.Errorf("get user: %w", err)
	}
	if !user.IsActive {
		return TokenPair{}, ErrUnauthenticated // reserved failure stands
	}
	if err := utils.VerifyPassword(user.PasswordHash, password); err != nil {
		return TokenPair{}, ErrUnauthenticated // reserved failure stands
	}
	// Upgrade legacy hashes (e.g. bcrypt) to memory-hard Argon2id on login.
	if utils.NeedsRehash(user.PasswordHash) {
		if hash, err := utils.HashPassword(password); err == nil {
			if updated, err := s.repository.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
				ID: user.ID, PasswordHash: hash,
			}); err == nil {
				user = updated
			}
		}
	}
	if s.limiter != nil {
		s.limiter.RecordSuccess(account, source, reservedAt)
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
	return Viewer{ID: user.ID, Email: user.Email, DisplayName: user.DisplayName, Phone: nullStringValue(user.Phone), Roles: roles}, nil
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

// validRoleNames is the fixed set of roles (BR-GEN-01).
var validRoleNames = map[string]bool{
	"admin": true, "cashier": true, "barista": true, "customer": true,
}

// ListUsers returns user accounts. Admin only (FR-USR-01).
func (s *authService) ListUsers(ctx context.Context, q string, pageSize, pageOffset int32) ([]UserView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	if err := requirePermission(principal, "user.manage"); err != nil {
		return nil, err
	}
	pageSize, pageOffset = clampPage(pageSize, pageOffset)
	rows, err := s.repository.ListUsers(ctx, strings.TrimSpace(q), pageSize, pageOffset)
	if err != nil {
		return nil, err
	}
	users := make([]UserView, 0, len(rows))
	for _, row := range rows {
		users = append(users, userView(row.ID, row.Email, row.DisplayName, row.Phone, row.Position, row.HireDate, row.IsActive, row.RoleName, row.CreatedAt))
	}
	return users, nil
}

// SetUserRole replaces the user's role (BR-GEN-02) while protecting the last
// active admin (BR-ACC-09).
func (s *authService) SetUserRole(ctx context.Context, userID int64, role string) (UserView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return UserView{}, err
	}
	if err := requirePermission(principal, "user.manage"); err != nil {
		return UserView{}, err
	}
	role = strings.TrimSpace(role)
	if !validRoleNames[role] {
		return UserView{}, fmt.Errorf("%w: unknown role", ErrInvalidInput)
	}
	user, err := s.repository.GetUserByID(ctx, userID)
	if err != nil {
		return UserView{}, serviceRepositoryError(err)
	}
	currentRoles, err := s.repository.ListUserRoles(ctx, userID)
	if err != nil {
		return UserView{}, err
	}
	isCurrentlyAdmin := false
	for _, current := range currentRoles {
		if current.Name == "admin" {
			isCurrentlyAdmin = true
		}
	}
	if isCurrentlyAdmin && role != "admin" {
		admins, err := s.repository.CountActiveAdmins(ctx)
		if err != nil {
			return UserView{}, fmt.Errorf("count active admins: %w", err)
		}
		if admins <= 1 {
			return UserView{}, fmt.Errorf("%w: cannot demote the last active admin", ErrForbidden)
		}
	}
	newRole, err := s.repository.GetRoleByName(ctx, role)
	if err != nil {
		return UserView{}, fmt.Errorf("resolve role %q: %w", role, err)
	}
	if err := s.repository.ReplaceUserRoleWithAudit(ctx, userID, newRole.ID, db.CreateAuditLogParams{
		ActorID:       auditActorID(principal.UserID),
		Action:        "update_role",
		Entity:        "user",
		BeforeSummary: roleNames(currentRoles),
		AfterSummary:  role,
	}); err != nil {
		return UserView{}, fmt.Errorf("replace role: %w", err)
	}
	return userView(user.ID, user.Email, user.DisplayName, user.Phone, user.Position, user.HireDate, user.IsActive, role, user.CreatedAt), nil
}

// SetUserActive activates or deactivates an account. Deactivation revokes the
// user's refresh tokens immediately (BR-ACC-07, BR-EMP-03) and the last active
// admin cannot be deactivated (BR-ACC-09).
func (s *authService) SetUserActive(ctx context.Context, userID int64, isActive bool) (UserView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return UserView{}, err
	}
	if err := requirePermission(principal, "user.manage"); err != nil {
		return UserView{}, err
	}
	user, err := s.repository.GetUserByID(ctx, userID)
	if err != nil {
		return UserView{}, serviceRepositoryError(err)
	}
	roles, err := s.repository.ListUserRoles(ctx, userID)
	if err != nil {
		return UserView{}, err
	}
	roleName := ""
	for _, role := range roles {
		if roleName == "" {
			roleName = role.Name
		}
		if role.Name == "admin" {
			roleName = "admin"
		}
	}
	if !isActive {
		if roleName == "admin" && user.IsActive {
			admins, err := s.repository.CountActiveAdmins(ctx)
			if err != nil {
				return UserView{}, fmt.Errorf("count active admins: %w", err)
			}
			if admins <= 1 {
				return UserView{}, fmt.Errorf("%w: cannot deactivate the last active admin", ErrForbidden)
			}
		}
		if err := s.repository.RevokeAllRefreshTokensForUser(ctx, userID); err != nil {
			return UserView{}, fmt.Errorf("revoke sessions: %w", err)
		}
	}
	if err := s.repository.SetUserActiveWithAudit(ctx, userID, isActive, db.CreateAuditLogParams{
		ActorID:       auditActorID(principal.UserID),
		Action:        "set_active",
		Entity:        "user",
		BeforeSummary: fmt.Sprintf("is_active=%v", user.IsActive),
		AfterSummary:  fmt.Sprintf("is_active=%v", isActive),
	}); err != nil {
		return UserView{}, serviceRepositoryError(err)
	}
	return userView(user.ID, user.Email, user.DisplayName, user.Phone, user.Position, user.HireDate, isActive, roleName, user.CreatedAt), nil
}

func userView(id int64, email, displayName string, phone sql.NullString, position string, hireDate sql.NullTime, isActive bool, role string, createdAt time.Time) UserView {
	return UserView{
		ID: id, Email: email, DisplayName: displayName, Phone: nullStringValue(phone),
		Position: position, HireDate: nullTimeValue(hireDate), IsActive: isActive,
		Role: role, CreatedAt: createdAt,
	}
}

func roleNames(roles []db.Role) string {
	names := make([]string, 0, len(roles))
	for _, role := range roles {
		names = append(names, role.Name)
	}
	return strings.Join(names, ",")
}

// Roles returns the fixed roles and their permissions. Admin only.
func (s *authService) Roles(ctx context.Context) ([]RoleView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	if err := requirePermission(principal, "user.manage"); err != nil {
		return nil, err
	}
	roles, err := s.repository.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]RoleView, 0, len(roles))
	for _, role := range roles {
		permissions, err := s.repository.ListRolePermissions(ctx, role.ID)
		if err != nil {
			return nil, err
		}
		codes := make([]string, 0, len(permissions))
		for _, permission := range permissions {
			codes = append(codes, permission.Code)
		}
		views = append(views, RoleView{Name: role.Name, Description: role.Description, Permissions: codes})
	}
	return views, nil
}

// UpdateUser updates another account's profile fields. Admin only (FR-USR-01).
func (s *authService) UpdateUser(ctx context.Context, userID int64, input UpdateProfileInput) (UserView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return UserView{}, err
	}
	if err := requirePermission(principal, "user.manage"); err != nil {
		return UserView{}, err
	}
	if input.DisplayName == nil && input.Phone == nil {
		return UserView{}, fmt.Errorf("%w: nothing to update", ErrInvalidInput)
	}
	user, err := s.repository.GetUserByID(ctx, userID)
	if err != nil {
		return UserView{}, serviceRepositoryError(err)
	}
	displayName := user.DisplayName
	if input.DisplayName != nil {
		displayName = strings.TrimSpace(*input.DisplayName)
		if displayName == "" {
			return UserView{}, fmt.Errorf("%w: display name is required", ErrInvalidInput)
		}
	}
	phone := user.Phone
	if input.Phone != nil {
		trimmed := strings.TrimSpace(*input.Phone)
		phone = sql.NullString{String: trimmed, Valid: trimmed != ""}
	}
	updated, err := s.repository.UpdateUserProfileWithAudit(ctx, db.UpdateUserProfileParams{
		ID: userID, DisplayName: displayName, Phone: phone,
	}, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "update", Entity: "user",
		BeforeSummary: fmt.Sprintf("display_name=%s phone=%s", user.DisplayName, nullStringValue(user.Phone)),
		AfterSummary:  fmt.Sprintf("display_name=%s phone=%s", displayName, nullStringValue(phone)),
	})
	if err != nil {
		return UserView{}, fmt.Errorf("update user: %w", err)
	}
	if customer, err := s.repository.GetCustomerByUserID(ctx, userID); err == nil {
		if _, err := s.repository.UpdateCustomerProfile(ctx, db.UpdateCustomerProfileParams{
			ID: customer.ID, DisplayName: displayName, Phone: phone,
		}); err != nil {
			return UserView{}, fmt.Errorf("update customer profile: %w", err)
		}
	} else if !errors.Is(err, repository.ErrNotFound) {
		return UserView{}, fmt.Errorf("get customer: %w", err)
	}
	roles, err := s.repository.ListUserRoles(ctx, userID)
	if err != nil {
		return UserView{}, err
	}
	roleName := ""
	for _, role := range roles {
		if roleName == "" || role.Name == "admin" {
			roleName = role.Name
		}
	}
	return userView(updated.ID, updated.Email, updated.DisplayName, updated.Phone, updated.Position, updated.HireDate, updated.IsActive, roleName, updated.CreatedAt), nil
}

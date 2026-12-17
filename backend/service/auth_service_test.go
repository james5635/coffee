package service

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

const testPassword = "secret-password"

type fakeAuthRepository struct {
	mu      sync.Mutex
	users   map[int64]db.User
	byEmail map[string]int64
	roles   map[int64][]db.Role
	perms   map[int64][]db.Permission
	tokens  map[string]db.RefreshToken // tokenHash -> token
	nextID  int64
}

func newFakeAuthRepository() *fakeAuthRepository {
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	user := db.User{
		ID:           1,
		Email:        "alice@example.com",
		PasswordHash: string(hash),
		DisplayName:  "Alice",
		IsActive:     true,
	}
	repo := &fakeAuthRepository{
		users:   map[int64]db.User{1: user},
		byEmail: map[string]int64{"alice@example.com": 1},
		roles: map[int64][]db.Role{
			1: {{ID: 1, Name: "owner_admin", Description: "full access"}},
		},
		perms: map[int64][]db.Permission{
			1: {{ID: 1, Code: "menu.read", Description: "read menu"}, {ID: 2, Code: "order.create", Description: "create orders"}},
		},
		tokens: map[string]db.RefreshToken{},
	}
	return repo
}

func (f *fakeAuthRepository) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byEmail[email]
	if !ok {
		return db.User{}, repository.ErrNotFound
	}
	return f.users[id], nil
}

func (f *fakeAuthRepository) GetUserByID(ctx context.Context, userID int64) (db.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	user, ok := f.users[userID]
	if !ok {
		return db.User{}, repository.ErrNotFound
	}
	return user, nil
}

func (f *fakeAuthRepository) ListUserRoles(ctx context.Context, userID int64) ([]db.Role, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	roles, ok := f.roles[userID]
	if !ok {
		return nil, nil
	}
	out := make([]db.Role, len(roles))
	copy(out, roles)
	return out, nil
}

func (f *fakeAuthRepository) ListRolePermissions(ctx context.Context, roleID int64) ([]db.Permission, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	perms, ok := f.perms[roleID]
	if !ok {
		return nil, nil
	}
	out := make([]db.Permission, len(perms))
	copy(out, perms)
	return out, nil
}

func (f *fakeAuthRepository) InsertRefreshToken(ctx context.Context, tokenHash string, userID int64, expiresAt time.Time) (db.RefreshToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	token := db.RefreshToken{
		ID:        f.nextID,
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}
	f.tokens[tokenHash] = token
	return token, nil
}

func (f *fakeAuthRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (db.RefreshToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	token, ok := f.tokens[tokenHash]
	if !ok {
		return db.RefreshToken{}, repository.ErrNotFound
	}
	return token, nil
}

func (f *fakeAuthRepository) RevokeRefreshToken(ctx context.Context, tokenID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, token := range f.tokens {
		if token.ID == tokenID {
			now := time.Now()
			token.RevokedAt = sql.NullTime{Time: now, Valid: true}
			f.tokens[token.TokenHash] = token
			break
		}
	}
	return nil
}

func (f *fakeAuthRepository) RotateRefreshToken(ctx context.Context, tokenID int64, tokenHash string, userID int64, expiresAt time.Time) (db.RefreshToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	// Compare-and-swap mirroring the real repository: the presented token must
	// still be active, otherwise the rotation is a replay and fails.
	var presented *db.RefreshToken
	for hash, token := range f.tokens {
		if token.ID == tokenID {
			copy := token
			presented = &copy
			_ = hash
			break
		}
	}
	if presented == nil || presented.RevokedAt.Valid {
		return db.RefreshToken{}, repository.ErrConflict
	}
	now := time.Now()
	presented.RevokedAt = sql.NullTime{Time: now, Valid: true}
	for hash, token := range f.tokens {
		if token.ID == tokenID {
			f.tokens[hash] = *presented
			break
		}
	}
	// Insert the rotated token.
	f.nextID++
	token := db.RefreshToken{
		ID:        f.nextID,
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}
	f.tokens[tokenHash] = token
	return token, nil
}

func newAuthService(t *testing.T, repo repository.AuthRepository) *authService {
	t.Helper()
	return &authService{repository: repo, secret: "test-secret", issuer: "coffee-test", audience: "coffee-test"}
}

func TestLoginIssuesPairAndPersistsHashedRefreshToken(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)

	pair, err := svc.Login(context.Background(), "alice@example.com", testPassword)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatalf("Login returned empty tokens: %+v", pair)
	}
	if pair.ExpiresIn != 15*60 {
		t.Fatalf("Login ExpiresIn = %d, want %d", pair.ExpiresIn, 15*60)
	}

	userID, err := utils.VerifyAccessToken("test-secret", "coffee-test", "coffee-test", pair.AccessToken)
	if err != nil {
		t.Fatalf("access token does not verify: %v", err)
	}
	if userID != 1 {
		t.Fatalf("access token subject = %d, want 1", userID)
	}

	repo.mu.Lock()
	var stored *db.RefreshToken
	for _, token := range repo.tokens {
		if token.UserID == 1 && token.TokenHash == utils.HashRefreshToken(pair.RefreshToken) && !token.RevokedAt.Valid {
			stored = &token
		}
	}
	repo.mu.Unlock()
	if stored == nil {
		t.Fatalf("Login did not persist a hashed refresh token for user 1")
	}
	if stored.ExpiresAt.Before(time.Now().Add(29*24*time.Hour)) || stored.ExpiresAt.After(time.Now().Add(31*24*time.Hour)) {
		t.Fatalf("persisted refresh token expires at %v, expected ~30 days from now", stored.ExpiresAt)
	}
}

func TestLoginRejectsUnknownUserAndWrongPassword(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)

	if _, err := svc.Login(context.Background(), "nobody@example.com", testPassword); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("Login unknown user: expected %v, got %v", ErrUnauthenticated, err)
	}
	if _, err := svc.Login(context.Background(), "alice@example.com", "wrong-password"); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("Login wrong password: expected %v, got %v", ErrUnauthenticated, err)
	}
}

func TestLoginRejectsInactiveUser(t *testing.T) {
	repo := newFakeAuthRepository()
	repo.mu.Lock()
	user := repo.users[1]
	user.IsActive = false
	repo.users[1] = user
	repo.mu.Unlock()
	svc := newAuthService(t, repo)

	if _, err := svc.Login(context.Background(), "alice@example.com", testPassword); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("Login inactive user: expected %v, got %v", ErrUnauthenticated, err)
	}
}

func TestRefreshRejectsUnknownToken(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)

	if _, err := svc.Refresh(context.Background(), "never-issued-token"); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("Refresh unknown token: expected %v, got %v", ErrInvalidRefreshToken, err)
	}
}

func TestRefreshRotatesToken(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)

	first, err := svc.Login(context.Background(), "alice@example.com", testPassword)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	second, err := svc.Refresh(context.Background(), first.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if second.RefreshToken == first.RefreshToken {
		t.Fatal("Refresh did not rotate the refresh token")
	}

	repo.mu.Lock()
	var oldToken, newToken *db.RefreshToken
	for _, token := range repo.tokens {
		if token.UserID == 1 {
			if token.TokenHash == utils.HashRefreshToken(first.RefreshToken) {
				oldToken = &token
			}
			if token.TokenHash == utils.HashRefreshToken(second.RefreshToken) {
				newToken = &token
			}
		}
	}
	repo.mu.Unlock()
	if oldToken == nil || !oldToken.RevokedAt.Valid {
		t.Fatal("Refresh did not revoke the presented refresh token")
	}
	if newToken == nil || newToken.RevokedAt.Valid {
		t.Fatal("Refresh did not insert the new refresh token")
	}
	if newToken.ExpiresAt.Before(time.Now().Add(29*24*time.Hour)) || newToken.ExpiresAt.After(time.Now().Add(31*24*time.Hour)) {
		t.Fatalf("rotated refresh token expires at %v, expected ~30 days from now", newToken.ExpiresAt)
	}

	// The rotated-away token must no longer be usable.
	if _, err := svc.Refresh(context.Background(), first.RefreshToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("Refresh revoked token: expected %v, got %v", ErrInvalidRefreshToken, err)
	}

	userID, err := utils.VerifyAccessToken("test-secret", "coffee-test", "coffee-test", second.AccessToken)
	if err != nil || userID != 1 {
		t.Fatalf("rotated access token subject = %d (%v), want 1", userID, err)
	}
}

// TestRefreshRejectsReplayedToken is the regression test for refresh-token
// replay: a token that was already rotated once must be rejected with
// ErrInvalidRefreshToken (never surfaced as an internal error), because the
// repository's compare-and-swap rotation refuses it with ErrConflict.
func TestRefreshRejectsReplayedToken(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)

	first, err := svc.Login(context.Background(), "alice@example.com", testPassword)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if _, err := svc.Refresh(context.Background(), first.RefreshToken); err != nil {
		t.Fatalf("first Refresh: %v", err)
	}

	// Replay the original token: the rotation must fail closed.
	if _, err := svc.Refresh(context.Background(), first.RefreshToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("replayed Refresh: expected %v, got %v", ErrInvalidRefreshToken, err)
	}
}

// conflictOnRotateRepository simulates the concurrent-replay race: reads of
// the token still see it as active (both racers read before either writes),
// but the compare-and-swap revoke loses and returns ErrConflict.
type conflictOnRotateRepository struct {
	*fakeAuthRepository
	conflicted bool
}

func (f *conflictOnRotateRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (db.RefreshToken, error) {
	token, err := f.fakeAuthRepository.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return db.RefreshToken{}, err
	}
	// Simulate the race window: the row was read before the winning rotation
	// revoked it, so the loser still sees an active token.
	token.RevokedAt = sql.NullTime{}
	return token, nil
}

func (f *conflictOnRotateRepository) RotateRefreshToken(ctx context.Context, tokenID int64, tokenHash string, userID int64, expiresAt time.Time) (db.RefreshToken, error) {
	if f.conflicted {
		return db.RefreshToken{}, repository.ErrConflict
	}
	f.conflicted = true
	return f.fakeAuthRepository.RotateRefreshToken(ctx, tokenID, tokenHash, userID, expiresAt)
}

// TestRefreshMapsRotationConflictToInvalidRefreshToken covers the race window:
// when the repository's compare-and-swap loses (ErrConflict), the service must
// surface ErrInvalidRefreshToken — the client then clears the session — and
// never wrap it as an opaque internal error.
func TestRefreshMapsRotationConflictToInvalidRefreshToken(t *testing.T) {
	inner := newFakeAuthRepository()
	repo := &conflictOnRotateRepository{fakeAuthRepository: inner}
	svc := newAuthService(t, repo)

	pair, err := svc.Login(context.Background(), "alice@example.com", testPassword)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	// First rotation succeeds and marks the repo as "already rotated".
	if _, err := svc.Refresh(context.Background(), pair.RefreshToken); err != nil {
		t.Fatalf("first Refresh: %v", err)
	}
	// Second attempt: the fake repo returns ErrConflict, simulating losing the
	// compare-and-swap race even though the token row read as active.
	if _, err := svc.Refresh(context.Background(), pair.RefreshToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("raced Refresh: expected %v, got %v", ErrInvalidRefreshToken, err)
	}
}

func TestAuthenticateVerifiesAccessTokenAndLoadsPrincipal(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)

	pair, err := svc.Login(context.Background(), "alice@example.com", testPassword)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	principal, err := svc.Authenticate(context.Background(), pair.AccessToken)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if principal.UserID != 1 {
		t.Fatalf("principal user ID = %d, want 1", principal.UserID)
	}
	if !principal.HasRole("owner_admin") {
		t.Fatal("principal missing role owner_admin")
	}
	if !principal.HasPermission("menu.read") || !principal.HasPermission("order.create") {
		t.Fatalf("principal missing permissions: %+v", principal.Permissions)
	}
}

func TestAuthenticateRejectsInvalidTokens(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)

	if _, err := svc.Authenticate(context.Background(), "not.a.jwt"); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("Authenticate malformed token: expected %v, got %v", ErrUnauthenticated, err)
	}
	if _, err := svc.Authenticate(context.Background(), "wrong.wrong.wrong"); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("Authenticate bad signature: expected %v, got %v", ErrUnauthenticated, err)
	}
}

func TestAuthenticateRejectsExpiredToken(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)

	expiredToken, err := utils.SignAccessTokenWithTTL("test-secret", "coffee-test", "coffee-test", 1, nil, nil, -time.Second)
	if err != nil {
		t.Fatalf("SignAccessTokenWithTTL: %v", err)
	}

	if _, err := svc.Authenticate(context.Background(), expiredToken); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("Authenticate expired token: expected %v, got %v", ErrTokenExpired, err)
	}
}

func TestViewerReturnsCurrentUserProfile(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	ctx := utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"owner_admin"}, []string{"menu.read"}))

	viewer, err := svc.Viewer(ctx)
	if err != nil {
		t.Fatalf("Viewer: %v", err)
	}
	if viewer.ID != 1 || viewer.Email != "alice@example.com" || viewer.DisplayName != "Alice" {
		t.Fatalf("Viewer mismatch: %+v", viewer)
	}
	if len(viewer.Roles) != 1 || viewer.Roles[0] != "owner_admin" {
		t.Fatalf("Viewer roles mismatch: %v", viewer.Roles)
	}
}

func TestViewerAnonymousFailsClosed(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())

	if _, err := svc.Viewer(context.Background()); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("Viewer: expected %v, got %v", ErrUnauthenticated, err)
	}
}

func (f *fakeAuthRepository) CreateUser(ctx context.Context, params db.CreateUserParams) (db.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	user := db.User{
		ID: f.nextID, Email: params.Email, PasswordHash: params.PasswordHash,
		DisplayName: params.DisplayName, Phone: params.Phone,
		IsActive: true, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	f.users[user.ID] = user
	f.byEmail[user.Email] = user.ID
	return user, nil
}

func (f *fakeAuthRepository) GetRoleByName(ctx context.Context, name string) (db.GetRoleByNameRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, roles := range f.roles {
		for _, role := range roles {
			if role.Name == name {
				return db.GetRoleByNameRow{ID: role.ID, Name: role.Name, Description: role.Description}, nil
			}
		}
	}
	return db.GetRoleByNameRow{}, repository.ErrNotFound
}

func (f *fakeAuthRepository) AssignRoleToUser(ctx context.Context, params db.AssignRoleToUserParams) error {
	return nil
}

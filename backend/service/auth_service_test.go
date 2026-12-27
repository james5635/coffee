package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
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
	mu        sync.Mutex
	catalog   map[string]db.Role
	users     map[int64]db.User
	byEmail   map[string]int64
	roles     map[int64][]db.Role
	perms     map[int64][]db.Permission
	customers map[int64]db.Customer // by user ID
	// customerUpdateErr, when set, makes customer profile writes fail
	// without persisting anything.
	customerUpdateErr       error
	tokens                  map[string]db.RefreshToken // tokenHash -> token
	nextID                  int64
	createUserWithRoleCalls int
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
		catalog: map[string]db.Role{
			"admin": {ID: 1, Name: "admin"}, "cashier": {ID: 2, Name: "cashier"},
			"barista": {ID: 3, Name: "barista"}, "customer": {ID: 4, Name: "customer"},
		},
		users:   map[int64]db.User{1: user},
		byEmail: map[string]int64{"alice@example.com": 1},
		roles: map[int64][]db.Role{
			1: {{ID: 1, Name: "admin", Description: "full access"}},
		},
		perms: map[int64][]db.Permission{
			1: {{ID: 1, Code: "menu.read", Description: "read menu"}, {ID: 2, Code: "order.create", Description: "create orders"}},
		},
		customers: map[int64]db.Customer{},
		tokens:    map[string]db.RefreshToken{},
		nextID:    1,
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
	return &authService{repository: repo, secret: "test-secret", issuer: "coffee-test", audience: "coffee-test", limiter: newLoginLimiter(), registerLimiter: newRegisterLimiter()}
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

func TestLoginThrottlesRepeatedFailuresByAccountAndSource(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	ctx := utils.WithSourceIP(context.Background(), "203.0.113.10")

	for i := 0; i < 5; i++ {
		if _, err := svc.Login(ctx, "Alice@example.com ", "wrong-password"); !errors.Is(err, ErrUnauthenticated) {
			t.Fatalf("attempt %d: got %v, want ErrUnauthenticated", i+1, err)
		}
	}
	// Even the correct password must be rejected before verification once blocked.
	if _, err := svc.Login(ctx, "alice@example.com", testPassword); !errors.Is(err, ErrLoginThrottled) {
		t.Fatalf("throttled login: got %v, want ErrLoginThrottled", err)
	}
	// Another source can still try the same account.
	otherCtx := utils.WithSourceIP(context.Background(), "198.51.100.20")
	if _, err := svc.Login(otherCtx, "alice@example.com", testPassword); err != nil {
		t.Fatalf("login from other source: %v", err)
	}
}

func TestLoginThrottlesUnknownAccounts(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	ctx := utils.WithSourceIP(context.Background(), "203.0.113.10")
	for i := 0; i < 5; i++ {
		if _, err := svc.Login(ctx, "unknown@example.com", "wrong-password"); !errors.Is(err, ErrUnauthenticated) {
			t.Fatalf("attempt %d: got %v, want ErrUnauthenticated", i+1, err)
		}
	}
	if _, err := svc.Login(ctx, "unknown@example.com", "wrong-password"); !errors.Is(err, ErrLoginThrottled) {
		t.Fatalf("throttled unknown account: got %v, want ErrLoginThrottled", err)
	}
}

func TestSuccessfulLoginClearsThrottleForAccountSource(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	ctx := utils.WithSourceIP(context.Background(), "203.0.113.10")
	for i := 0; i < 4; i++ {
		_, _ = svc.Login(ctx, "alice@example.com", "wrong-password")
	}
	if _, err := svc.Login(ctx, "alice@example.com", testPassword); err != nil {
		t.Fatalf("login after 4 failures: %v", err)
	}
	for i := 0; i < 4; i++ {
		_, _ = svc.Login(ctx, "alice@example.com", "wrong-password")
	}
	if _, err := svc.Login(ctx, "alice@example.com", testPassword); err != nil {
		t.Fatalf("login after reset: %v", err)
	}
}

func TestLoginReservesAttemptsBeforePasswordVerification(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	ctx := utils.WithSourceIP(context.Background(), "203.0.113.10")

	var wg sync.WaitGroup
	var mu sync.Mutex
	counts := map[error]int{}
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.Login(ctx, "alice@example.com", "wrong-password")
			mu.Lock()
			counts[err]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	if counts[ErrUnauthenticated] != maxAccountSourceFailures {
		t.Errorf("verified %d guesses, want %d", counts[ErrUnauthenticated], maxAccountSourceFailures)
	}
	if counts[ErrLoginThrottled] != 12-maxAccountSourceFailures {
		t.Errorf("throttled %d guesses, want %d", counts[ErrLoginThrottled], 12-maxAccountSourceFailures)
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
	if !principal.HasRole("admin") {
		t.Fatal("principal missing role admin")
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
	ctx := utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"admin"}, []string{"menu.read"}))

	viewer, err := svc.Viewer(ctx)
	if err != nil {
		t.Fatalf("Viewer: %v", err)
	}
	if viewer.ID != 1 || viewer.Email != "alice@example.com" || viewer.DisplayName != "Alice" {
		t.Fatalf("Viewer mismatch: %+v", viewer)
	}
	if len(viewer.Roles) != 1 || viewer.Roles[0] != "admin" {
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
	if role, ok := f.catalog[name]; ok {
		return db.GetRoleByNameRow{ID: role.ID, Name: role.Name, Description: role.Description}, nil
	}
	return db.GetRoleByNameRow{}, repository.ErrNotFound
}

func (f *fakeAuthRepository) AssignRoleToUser(ctx context.Context, params db.AssignRoleToUserParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, roles := range f.roles {
		for _, role := range roles {
			if role.ID == params.RoleID {
				f.roles[params.UserID] = append(f.roles[params.UserID], role)
				return nil
			}
		}
	}
	for _, role := range f.catalog {
		if role.ID == params.RoleID {
			f.roles[params.UserID] = append(f.roles[params.UserID], role)
			return nil
		}
	}
	return repository.ErrNotFound
}

func (f *fakeAuthRepository) UpdateUserProfile(ctx context.Context, params db.UpdateUserProfileParams) (db.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	user, ok := f.users[params.ID]
	if !ok {
		return db.User{}, repository.ErrNotFound
	}
	user.DisplayName = params.DisplayName
	user.Phone = params.Phone
	f.users[params.ID] = user
	return user, nil
}

func (f *fakeAuthRepository) UpdateUserPassword(ctx context.Context, params db.UpdateUserPasswordParams) (db.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	user, ok := f.users[params.ID]
	if !ok {
		return db.User{}, repository.ErrNotFound
	}
	user.PasswordHash = params.PasswordHash
	f.users[params.ID] = user
	return user, nil
}

func TestUpdateProfileUpdatesOwnFields(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)
	ctx := utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"admin"}, nil))

	displayName := "Alice Updated"
	phone := "555-0100"
	profile, err := svc.UpdateProfile(ctx, UpdateProfileInput{DisplayName: &displayName, Phone: &phone})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if profile.DisplayName != displayName {
		t.Errorf("DisplayName = %q, want %q", profile.DisplayName, displayName)
	}
	user, _ := repo.GetUserByID(ctx, 1)
	if user.Phone.String != phone || !user.Phone.Valid {
		t.Errorf("Phone = %+v, want %q", user.Phone, phone)
	}
}

// TestUpdateProfileRollsBackAccountWhenCustomerUpdateFails is the regression
// test for the split profile write: when the linked customer record cannot be
// updated, the account change must not remain committed, or the two profiles
// disagree while the API reports an error.
func TestUpdateProfileRollsBackAccountWhenCustomerUpdateFails(t *testing.T) {
	repo := newFakeAuthRepository()
	repo.customers[1] = db.Customer{ID: 10, UserID: sql.NullInt64{Int64: 1, Valid: true}, DisplayName: "Alice", Email: sql.NullString{String: "alice@example.com", Valid: true}}
	repo.customerUpdateErr = errors.New("customer write failed")
	svc := newAuthService(t, repo)
	ctx := utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"customer"}, nil))

	displayName := "Alice Updated"
	phone := "555-0100"
	if _, err := svc.UpdateProfile(ctx, UpdateProfileInput{DisplayName: &displayName, Phone: &phone}); err == nil {
		t.Fatal("expected error when the customer profile write fails")
	}
	user, err := repo.GetUserByID(ctx, 1)
	if err != nil {
		t.Fatalf("GetUserByID: %v", err)
	}
	if user.DisplayName != "Alice" || user.Phone.Valid {
		t.Fatalf("account change leaked despite customer failure: %+v, want original Alice with no phone", user)
	}
	customer, err := repo.GetCustomerByUserID(ctx, 1)
	if err != nil {
		t.Fatalf("GetCustomerByUserID: %v", err)
	}
	if customer.DisplayName != "Alice" || customer.Phone.Valid {
		t.Fatalf("customer record changed despite failure: %+v", customer)
	}
}

func TestUpdateProfileSyncsLinkedCustomerRecord(t *testing.T) {
	repo := newFakeAuthRepository()
	repo.customers[1] = db.Customer{ID: 10, UserID: sql.NullInt64{Int64: 1, Valid: true}, DisplayName: "Alice", Email: sql.NullString{String: "alice@example.com", Valid: true}}
	svc := newAuthService(t, repo)
	ctx := utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"customer"}, nil))

	displayName := "Alice Updated"
	phone := "555-0100"
	if _, err := svc.UpdateProfile(ctx, UpdateProfileInput{DisplayName: &displayName, Phone: &phone}); err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	customer, err := repo.GetCustomerByUserID(ctx, 1)
	if err != nil {
		t.Fatalf("GetCustomerByUserID: %v", err)
	}
	if customer.DisplayName != displayName || customer.Phone.String != phone || !customer.Phone.Valid {
		t.Fatalf("customer record = %+v, want %q / %q", customer, displayName, phone)
	}
}

func TestUpdateUserRequiresPrincipal(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	displayName := "X"
	if _, err := svc.UpdateUser(context.Background(), 1, UpdateProfileInput{DisplayName: &displayName}); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("expected ErrUnauthenticated, got %v", err)
	}
}

// TestUpdateUserRollsBackAccountWhenCustomerUpdateFails covers the admin
// update path: the audited account change and the linked customer record
// must succeed or fail together.
func TestUpdateUserRollsBackAccountWhenCustomerUpdateFails(t *testing.T) {
	repo := newFakeAuthRepository()
	repo.customers[1] = db.Customer{ID: 10, UserID: sql.NullInt64{Int64: 1, Valid: true}, DisplayName: "Alice", Email: sql.NullString{String: "alice@example.com", Valid: true}}
	repo.customerUpdateErr = errors.New("customer write failed")
	svc := newAuthService(t, repo)

	displayName := "Alice Updated"
	phone := "555-0100"
	if _, err := svc.UpdateUser(adminManagerContext(), 1, UpdateProfileInput{DisplayName: &displayName, Phone: &phone}); err == nil {
		t.Fatal("expected error when the customer profile write fails")
	}
	user, err := repo.GetUserByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetUserByID: %v", err)
	}
	if user.DisplayName != "Alice" || user.Phone.Valid {
		t.Fatalf("account change leaked despite customer failure: %+v, want original Alice with no phone", user)
	}
	customer, err := repo.GetCustomerByUserID(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetCustomerByUserID: %v", err)
	}
	if customer.DisplayName != "Alice" || customer.Phone.Valid {
		t.Fatalf("customer record changed despite failure: %+v", customer)
	}
}

func TestUpdateUserSyncsLinkedCustomerRecord(t *testing.T) {
	repo := newFakeAuthRepository()
	repo.customers[1] = db.Customer{ID: 10, UserID: sql.NullInt64{Int64: 1, Valid: true}, DisplayName: "Alice", Email: sql.NullString{String: "alice@example.com", Valid: true}}
	svc := newAuthService(t, repo)

	displayName := "Alice Updated"
	phone := "555-0100"
	if _, err := svc.UpdateUser(adminManagerContext(), 1, UpdateProfileInput{DisplayName: &displayName, Phone: &phone}); err != nil {
		t.Fatalf("UpdateUser: %v", err)
	}
	customer, err := repo.GetCustomerByUserID(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetCustomerByUserID: %v", err)
	}
	if customer.DisplayName != displayName || customer.Phone.String != phone || !customer.Phone.Valid {
		t.Fatalf("customer record = %+v, want %q / %q", customer, displayName, phone)
	}
}

func TestUpdateProfileRequiresPrincipal(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	displayName := "X"
	if _, err := svc.UpdateProfile(context.Background(), UpdateProfileInput{DisplayName: &displayName}); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("expected ErrUnauthenticated, got %v", err)
	}
}

func TestUpdatePasswordRehashes(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)
	ctx := utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"customer"}, nil))

	const newPassword = "new-password-123"
	if err := svc.UpdatePassword(ctx, testPassword, newPassword); err != nil {
		t.Fatalf("UpdatePassword: %v", err)
	}
	user, _ := repo.GetUserByID(ctx, 1)
	if utils.VerifyPassword(user.PasswordHash, newPassword) != nil {
		t.Errorf("password hash was not updated")
	}
	if !strings.HasPrefix(user.PasswordHash, "$argon2id$") {
		t.Errorf("password hash = %q, want an Argon2id hash", user.PasswordHash)
	}
}

func TestUpdatePasswordRejectsWrongCurrentPassword(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	ctx := utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"customer"}, nil))
	if err := svc.UpdatePassword(ctx, "wrong-password", "new-password-123"); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("expected ErrUnauthenticated, got %v", err)
	}
}

func TestUpdatePasswordRejectsShortPassword(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	ctx := utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"customer"}, nil))
	if err := svc.UpdatePassword(ctx, testPassword, "short"); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

// Covers the session-revocation rule: changing a password revokes all of the
// user's existing refresh tokens so a stolen token cannot be rotated back into
// an active session after the password change.
func TestUpdatePasswordRevokesRefreshTokens(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)
	ctx := utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"customer"}, nil))

	// Insert two live refresh tokens for user 1.
	const tokenHash1 = "hash-one"
	const tokenHash2 = "hash-two"
	now := time.Now()
	if _, err := repo.InsertRefreshToken(ctx, tokenHash1, 1, now.Add(30*24*time.Hour)); err != nil {
		t.Fatalf("InsertRefreshToken 1: %v", err)
	}
	if _, err := repo.InsertRefreshToken(ctx, tokenHash2, 1, now.Add(30*24*time.Hour)); err != nil {
		t.Fatalf("InsertRefreshToken 2: %v", err)
	}
	// Insert a token for a different user; it must not be revoked.
	if _, err := repo.InsertRefreshToken(ctx, "hash-other", 2, now.Add(30*24*time.Hour)); err != nil {
		t.Fatalf("InsertRefreshToken other: %v", err)
	}

	const newPassword = "new-password-123"
	if err := svc.UpdatePassword(ctx, testPassword, newPassword); err != nil {
		t.Fatalf("UpdatePassword: %v", err)
	}

	// Both of user 1's tokens are now revoked.
	for _, h := range []string{tokenHash1, tokenHash2} {
		token, err := repo.GetRefreshTokenByHash(ctx, h)
		if err != nil {
			t.Fatalf("GetRefreshTokenByHash %q: %v", h, err)
		}
		if !token.RevokedAt.Valid {
			t.Errorf("token %q: expected revoked, got active", h)
		}
	}
	// The other user's token is untouched.
	token, err := repo.GetRefreshTokenByHash(ctx, "hash-other")
	if err != nil {
		t.Fatalf("GetRefreshTokenByHash other: %v", err)
	}
	if token.RevokedAt.Valid {
		t.Errorf("token other: expected active, got revoked")
	}
}

// --- AuthRepository methods added for user administration ---

func (f *fakeAuthRepository) CountActiveAdmins(ctx context.Context) (int32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var count int32
	for _, user := range f.users {
		if !user.IsActive {
			continue
		}
		for _, role := range f.roles[user.ID] {
			if role.Name == "admin" {
				count++
			}
		}
	}
	return count, nil
}

func (f *fakeAuthRepository) RevokeAllRefreshTokensForUser(ctx context.Context, userID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for hash, token := range f.tokens {
		if token.UserID == userID && !token.RevokedAt.Valid {
			token.RevokedAt = sql.NullTime{Time: time.Now(), Valid: true}
			f.tokens[hash] = token
		}
	}
	return nil
}

func (f *fakeAuthRepository) ListUsers(ctx context.Context, q string, pageSize, pageOffset int32) ([]db.ListUsersRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rows := make([]db.ListUsersRow, 0, len(f.users))
	for _, user := range f.users {
		role := ""
		for _, assigned := range f.roles[user.ID] {
			role = assigned.Name
		}
		rows = append(rows, db.ListUsersRow{
			ID: user.ID, Email: user.Email, DisplayName: user.DisplayName,
			Phone: user.Phone, Position: user.Position, HireDate: user.HireDate,
			IsActive: user.IsActive, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt,
			RoleName: role,
		})
	}
	return rows, nil
}

func (f *fakeAuthRepository) SetUserActive(ctx context.Context, id int64, isActive bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	user, ok := f.users[id]
	if !ok {
		return repository.ErrNotFound
	}
	user.IsActive = isActive
	f.users[id] = user
	return nil
}

func (f *fakeAuthRepository) RemoveRoleFromUser(ctx context.Context, params db.RemoveRoleFromUserParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	roles := f.roles[params.UserID]
	filtered := roles[:0]
	for _, role := range roles {
		if role.ID != params.RoleID {
			filtered = append(filtered, role)
		}
	}
	f.roles[params.UserID] = filtered
	return nil
}

func (f *fakeAuthRepository) CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error) {
	return db.AuditLog{ID: 1, Action: params.Action, Entity: params.Entity}, nil
}

func (f *fakeAuthRepository) ListRoles(ctx context.Context) ([]db.Role, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	roles := make([]db.Role, 0)
	seen := map[int64]bool{}
	for _, assigned := range f.roles {
		for _, role := range assigned {
			if !seen[role.ID] {
				seen[role.ID] = true
				roles = append(roles, role)
			}
		}
	}
	return roles, nil
}

// --- User administration rules (BR-ACC-09, BR-GEN-02, BR-ACC-07) ---

func adminManagerContext() context.Context {
	return utils.WithPrincipal(context.Background(), utils.NewPrincipal(1, []string{"admin"}, []string{"user.manage"}))
}

func TestSetUserRoleReplacesRoleAndProtectsLastAdmin(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)
	ctx := adminManagerContext()

	// Demoting the only admin is rejected.
	if _, err := svc.SetUserRole(ctx, 1, "cashier"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("demote last admin: expected ErrForbidden, got %v", err)
	}

	// A second user gets exactly one role, replacing any previous one.
	repo.users[2] = db.User{ID: 2, Email: "bob@example.com", DisplayName: "Bob", IsActive: true}
	repo.roles[2] = []db.Role{{ID: 4, Name: "customer"}}
	repo.roles[3] = []db.Role{{ID: 3, Name: "barista"}}
	view, err := svc.SetUserRole(ctx, 2, "barista")
	if err != nil {
		t.Fatalf("SetUserRole: %v", err)
	}
	if view.Role != "barista" {
		t.Errorf("role = %q, want barista", view.Role)
	}
	if len(repo.roles[2]) != 1 || repo.roles[2][0].Name != "barista" {
		t.Errorf("roles = %+v, want exactly barista", repo.roles[2])
	}
}

func TestSetUserActiveProtectsLastAdminAndRevokesTokens(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)
	ctx := adminManagerContext()

	if _, err := svc.SetUserActive(ctx, 1, false); !errors.Is(err, ErrForbidden) {
		t.Fatalf("deactivate last admin: expected ErrForbidden, got %v", err)
	}

	repo.users[2] = db.User{ID: 2, Email: "bob@example.com", DisplayName: "Bob", IsActive: true}
	repo.roles[2] = []db.Role{{ID: 3, Name: "cashier"}}
	repo.tokens["hash"] = db.RefreshToken{ID: 1, UserID: 2, TokenHash: "hash"}
	if _, err := svc.SetUserActive(ctx, 2, false); err != nil {
		t.Fatalf("SetUserActive: %v", err)
	}
	if repo.users[2].IsActive {
		t.Errorf("user 2 is still active")
	}
	if !repo.tokens["hash"].RevokedAt.Valid {
		t.Errorf("refresh tokens were not revoked")
	}
}

func (f *fakeAuthRepository) GetCustomerByUserID(ctx context.Context, userID int64) (db.Customer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	customer, ok := f.customers[userID]
	if !ok {
		return db.Customer{}, repository.ErrNotFound
	}
	return customer, nil
}

func (f *fakeAuthRepository) UpdateCustomerProfile(ctx context.Context, params db.UpdateCustomerProfileParams) (db.Customer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.customerUpdateErr != nil {
		return db.Customer{}, f.customerUpdateErr
	}
	for userID, customer := range f.customers {
		if customer.ID == params.ID {
			customer.DisplayName = params.DisplayName
			customer.Phone = params.Phone
			f.customers[userID] = customer
			return customer, nil
		}
	}
	return db.Customer{}, repository.ErrNotFound
}

// checkLastAdminLocked mirrors the repository's transactional last-admin guard.
func (f *fakeAuthRepository) checkLastAdminLocked(userID int64, removingAdmin bool) error {
	if !removingAdmin {
		return nil
	}
	user, ok := f.users[userID]
	if !ok || !user.IsActive {
		return nil
	}
	hasAdmin := false
	for _, role := range f.roles[userID] {
		if role.Name == "admin" {
			hasAdmin = true
		}
	}
	if !hasAdmin {
		return nil
	}
	activeAdmins := 0
	for uid, roles := range f.roles {
		if !f.users[uid].IsActive {
			continue
		}
		for _, role := range roles {
			if role.Name == "admin" {
				activeAdmins++
				break
			}
		}
	}
	if activeAdmins <= 1 {
		return repository.ErrLastActiveAdmin
	}
	return nil
}

func (f *fakeAuthRepository) ReplaceUserRoleWithAudit(ctx context.Context, userID, roleID int64, audit db.CreateAuditLogParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	var targetName string
	for _, role := range f.catalog {
		if role.ID == roleID {
			targetName = role.Name
		}
	}
	if err := f.checkLastAdminLocked(userID, targetName != "admin"); err != nil {
		return err
	}
	f.roles[userID] = nil
	for _, roles := range f.roles {
		for _, role := range roles {
			if role.ID == roleID {
				f.roles[userID] = append(f.roles[userID], role)
				return nil
			}
		}
	}
	return repository.ErrNotFound
}

func (f *fakeAuthRepository) SetUserActiveWithAudit(ctx context.Context, userID int64, isActive bool, audit db.CreateAuditLogParams) error {
	f.mu.Lock()
	if err := f.checkLastAdminLocked(userID, !isActive); err != nil {
		f.mu.Unlock()
		return err
	}
	f.mu.Unlock()
	if err := f.SetUserActive(ctx, userID, isActive); err != nil {
		return err
	}
	if !isActive {
		return f.RevokeAllRefreshTokensForUser(ctx, userID)
	}
	return nil
}

func (f *fakeAuthRepository) UpdateUserProfileWithAudit(ctx context.Context, params db.UpdateUserProfileParams, audit db.CreateAuditLogParams) (db.User, error) {
	return f.UpdateUserProfile(ctx, params)
}

// UpdateUserProfileAndCustomer mirrors the real repository's transaction:
// when a linked customer record exists and its write fails, neither the
// account nor the customer record is changed.
func (f *fakeAuthRepository) UpdateUserProfileAndCustomer(ctx context.Context, params db.UpdateUserProfileParams) (db.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	user, ok := f.users[params.ID]
	if !ok {
		return db.User{}, repository.ErrNotFound
	}
	if _, exists := f.customers[params.ID]; exists && f.customerUpdateErr != nil {
		return db.User{}, f.customerUpdateErr
	}
	user.DisplayName = params.DisplayName
	user.Phone = params.Phone
	f.users[params.ID] = user
	if customer, exists := f.customers[params.ID]; exists {
		customer.DisplayName = params.DisplayName
		customer.Phone = params.Phone
		f.customers[params.ID] = customer
	}
	return user, nil
}

func (f *fakeAuthRepository) UpdateUserProfileAndCustomerWithAudit(ctx context.Context, params db.UpdateUserProfileParams, audit db.CreateAuditLogParams) (db.User, error) {
	return f.UpdateUserProfileAndCustomer(ctx, params)
}

func (f *fakeAuthRepository) CreateUserWithRole(ctx context.Context, params db.CreateUserParams, roleID int64) (db.User, error) {
	f.mu.Lock()
	f.createUserWithRoleCalls++
	f.mu.Unlock()
	user, err := f.CreateUser(ctx, params)
	if err != nil {
		return db.User{}, err
	}
	if err := f.AssignRoleToUser(ctx, db.AssignRoleToUserParams{UserID: user.ID, RoleID: roleID}); err != nil {
		return db.User{}, err
	}
	return user, nil
}

func (f *fakeAuthRepository) CreateUserWithRoleAndAudit(ctx context.Context, params db.CreateUserParams, roleID int64, audit db.CreateAuditLogParams) (db.User, error) {
	return f.CreateUserWithRole(ctx, params, roleID)
}

func TestRegisterCreatesUserAndRoleAtomically(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)
	user, err := svc.Register(context.Background(), RegisterInput{
		Email: "new@example.com", Password: testPassword, DisplayName: "New Customer",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	repo.mu.Lock()
	calls := repo.createUserWithRoleCalls
	repo.mu.Unlock()
	if calls != 1 {
		t.Fatalf("CreateUserWithRole calls = %d, want 1", calls)
	}
	roles, err := repo.ListUserRoles(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("ListUserRoles: %v", err)
	}
	if len(roles) != 1 || roles[0].Name != "customer" {
		t.Fatalf("roles = %+v, want customer", roles)
	}
}

// Covers BR-ACC-04: anonymous visitors may read the catalog only.
func TestAnonymousAccessIsLimitedToTheCatalog(t *testing.T) {
	menu := NewMenuService(newFakeMenuRepository())
	if _, err := menu.Categories(context.Background(), false, 0, 0); err != nil {
		t.Errorf("anonymous catalog: %v", err)
	}
	promotions := NewPromotionService(&fakePromotionRepository{})
	if _, err := promotions.ListActivePublicPromotions(context.Background()); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("anonymous promotions: expected ErrUnauthenticated, got %v", err)
	}
}

// Covers BR-ACC-08: staff accounts are created by an admin; self-registration
// always creates a customer.
func TestStaffAccountsRequireAnAdminWhileRegistrationCreatesCustomers(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)
	customer := ctxWithPrincipal(principal(1, []string{"customer"}, nil))
	if _, err := svc.CreateStaffUser(customer, CreateStaffInput{
		RegisterInput: RegisterInput{Email: "new@coffee.local", Password: "password123", DisplayName: "New"},
		Role:          "admin",
	}); !errors.Is(err, ErrForbidden) {
		t.Errorf("customer creating staff: expected ErrForbidden, got %v", err)
	}
	user, err := svc.Register(context.Background(), RegisterInput{
		Email: "self@coffee.local", Password: "password123", DisplayName: "Self",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	roles := repo.roles[user.ID]
	if len(roles) != 1 || roles[0].Name != "customer" {
		t.Errorf("self-registration roles = %+v, want customer", roles)
	}
}

// Covers BR-ACC-10: a user reads and modifies only their own profile.
func TestOwnProfileOnlyWithoutAdminRights(t *testing.T) {
	auth := newAuthService(t, newFakeAuthRepository())
	customer := ctxWithPrincipal(principal(1, []string{"customer"}, nil))
	name := "Alice"
	if _, err := auth.UpdateProfile(customer, UpdateProfileInput{DisplayName: &name}); err != nil {
		t.Errorf("own profile: %v", err)
	}
	if _, err := auth.UpdateProfile(context.Background(), UpdateProfileInput{DisplayName: &name}); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("anonymous profile: expected ErrUnauthenticated, got %v", err)
	}
	customers := NewCustomerService(&fakeCustomerRepository{})
	if _, err := customers.GetCustomer(customer, 1); !errors.Is(err, ErrForbidden) {
		t.Errorf("customer reading customers: expected ErrForbidden, got %v", err)
	}
}

// Covers BR-EMP-02: email uniqueness is case-insensitive.
func TestEmailUniquenessIsCaseInsensitive(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)
	if _, err := svc.Register(context.Background(), RegisterInput{Email: "Mixed@Example.com", Password: "password123", DisplayName: "A"}); err != nil {
		t.Fatalf("first register: %v", err)
	}
	if _, err := svc.Register(context.Background(), RegisterInput{Email: "mixed@example.com", Password: "password123", DisplayName: "B"}); !errors.Is(err, ErrConflict) {
		t.Errorf("case variant: expected ErrConflict, got %v", err)
	}
}

// Covers the registration throttle: repeated failed signups from the same
// email and source IP are blocked before any password hashing or user write.
func TestRegisterThrottlesRepeatedFailuresByEmailAndSource(t *testing.T) {
	repo := newFakeAuthRepository()
	svc := newAuthService(t, repo)
	ctx := utils.WithSourceIP(context.Background(), "203.0.113.10")
	// alice@example.com already exists in the fake repository, so every
	// attempt fails with ErrConflict but still consumes throttle quota.
	for i := 0; i < maxRegAccountSourceFailures; i++ {
		if _, err := svc.Register(ctx, RegisterInput{Email: "alice@example.com", Password: "password123", DisplayName: "A"}); !errors.Is(err, ErrConflict) {
			t.Fatalf("attempt %d: got %v, want ErrConflict", i+1, err)
		}
	}
	// The next attempt is throttled before hashing or a DB write.
	if _, err := svc.Register(ctx, RegisterInput{Email: "alice@example.com", Password: "password123", DisplayName: "A"}); !errors.Is(err, ErrRegisterThrottled) {
		t.Fatalf("throttled register: got %v, want ErrRegisterThrottled", err)
	}
	// A different source is not throttled (pair bucket differs; account-wide
	// count is below the account limit).
	otherCtx := utils.WithSourceIP(context.Background(), "198.51.100.20")
	if _, err := svc.Register(otherCtx, RegisterInput{Email: "alice@example.com", Password: "password123", DisplayName: "A"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("different source: got %v, want ErrConflict", err)
	}
}

// Covers the registration throttle: invalid payloads consume quota, so a flood
// of malformed signup requests cannot bypass the limit.
func TestRegisterThrottlesInvalidPayloads(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	ctx := utils.WithSourceIP(context.Background(), "203.0.113.10")
	for i := 0; i < maxRegAccountSourceFailures; i++ {
		if _, err := svc.Register(ctx, RegisterInput{Email: "new@example.com", Password: "short", DisplayName: "U"}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("attempt %d: got %v, want ErrInvalidInput", i+1, err)
		}
	}
	if _, err := svc.Register(ctx, RegisterInput{Email: "new@example.com", Password: "password123", DisplayName: "U"}); !errors.Is(err, ErrRegisterThrottled) {
		t.Fatalf("throttled register after invalid payloads: got %v, want ErrRegisterThrottled", err)
	}
}

// Covers the registration throttle: legitimate signups are not throttled under
// normal load.
func TestRegisterAllowsLegitimateSignups(t *testing.T) {
	svc := newAuthService(t, newFakeAuthRepository())
	ctx := utils.WithSourceIP(context.Background(), "203.0.113.10")
	for i := 0; i < 3; i++ {
		email := fmt.Sprintf("user%d@example.com", i)
		if _, err := svc.Register(ctx, RegisterInput{Email: email, Password: "password123", DisplayName: "User"}); err != nil {
			t.Fatalf("register %d: %v", i, err)
		}
	}
}

// Covers BR-EMP-05: a role change applies from the next request/token use.
func TestRoleChangesApplyToLaterRequests(t *testing.T) {
	repo := newFakeAuthRepository()
	repo.users[2] = db.User{ID: 2, Email: "bob@example.com", DisplayName: "Bob", IsActive: true}
	repo.roles[2] = []db.Role{{ID: 2, Name: "cashier"}}
	svc := newAuthService(t, repo)
	token, err := utils.SignAccessToken("test-secret", "coffee-test", "coffee-test", 2, nil, nil)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	before, err := svc.Authenticate(context.Background(), token)
	if err != nil || !before.HasRole("cashier") {
		t.Fatalf("before: principal=%+v err=%v", before, err)
	}
	repo.roles[2] = []db.Role{{ID: 3, Name: "barista"}}
	after, err := svc.Authenticate(context.Background(), token)
	if err != nil || !after.HasRole("barista") {
		t.Errorf("after: principal=%+v err=%v", after, err)
	}
}

// Covers BR-GEN-01: exactly four roles exist.
func TestValidRoleNamesAreExactlyTheFourProductRoles(t *testing.T) {
	want := map[string]bool{"admin": true, "cashier": true, "barista": true, "customer": true}
	if len(validRoleNames) != len(want) {
		t.Fatalf("roles = %v, want exactly %d", validRoleNames, len(want))
	}
	for role := range want {
		if !validRoleNames[role] {
			t.Errorf("missing role %q", role)
		}
	}
}

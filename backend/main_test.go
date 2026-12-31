package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/resolver"
	"github.com/james5635/coffee/backend/service"
	"github.com/james5635/coffee/backend/utils"
	"log/slog"
)

// stubAuthService is a test double for service.AuthService.
type stubAuthService struct {
	authenticatePrincipal utils.Principal
	authenticateErr       error
	loginPair             service.TokenPair
	loginErr              error
	refreshPair           service.TokenPair
	refreshErr            error
	logoutErr             error
}

func (s *stubAuthService) Login(ctx context.Context, email, password string) (service.TokenPair, error) {
	return s.loginPair, s.loginErr
}

func (s *stubAuthService) Refresh(ctx context.Context, refreshToken string) (service.TokenPair, error) {
	return s.refreshPair, s.refreshErr
}

func (s *stubAuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.logoutErr
}

func (s *stubAuthService) Authenticate(ctx context.Context, token string) (utils.Principal, error) {
	return s.authenticatePrincipal, s.authenticateErr
}

func (s *stubAuthService) Viewer(ctx context.Context) (service.Viewer, error) {
	return service.Viewer{}, nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newTestContext(req *http.Request) *gin.Context {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	return c
}

func TestSourceIPMiddlewareTrustsOnlyConfiguredProxies(t *testing.T) {
	router := gin.New()
	router.SetTrustedProxies([]string{"127.0.0.1", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"})
	router.POST("/query", sourceIPMiddleware(), func(c *gin.Context) {
		c.String(http.StatusOK, utils.SourceIPFromContext(c.Request.Context()))
	})

	cases := []struct {
		name       string
		remoteAddr string
		forwarded  string
		want       string
	}{
		{"direct client cannot spoof XFF", "203.0.113.5:4444", "1.2.3.4", "203.0.113.5"},
		{"trusted proxy XFF is respected", "172.18.0.2:4444", "1.2.3.4", "1.2.3.4"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/query", nil)
			req.RemoteAddr = tc.remoteAddr
			req.Header.Set("X-Forwarded-For", tc.forwarded)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || rec.Body.String() != tc.want {
				t.Fatalf("status=%d body=%q, want 200 %q", rec.Code, rec.Body.String(), tc.want)
			}
		})
	}
}

func TestBearerMiddlewareNoTokenProceedsAnonymously(t *testing.T) {
	svc := &stubAuthService{}
	mw := bearerMiddleware(svc, testLogger())
	req := httptest.NewRequest("POST", "/query", nil)
	c := newTestContext(req)

	mw(c)

	if c.IsAborted() {
		t.Errorf("middleware aborted without a bearer token")
	}
	if _, ok := utils.PrincipalFromContext(c.Request.Context()); ok {
		t.Errorf("expected anonymous principal without a bearer token")
	}
}

func TestBearerMiddlewareValidTokenSetsPrincipal(t *testing.T) {
	principal := utils.NewPrincipal(1, []string{"owner"}, []string{"order.manage"})
	svc := &stubAuthService{authenticatePrincipal: principal}
	mw := bearerMiddleware(svc, testLogger())
	req := httptest.NewRequest("POST", "/query", nil)
	req.Header.Set("Authorization", "Bearer valid.access.token")
	c := newTestContext(req)

	mw(c)

	if c.IsAborted() {
		t.Errorf("middleware aborted for a valid bearer token")
	}
	got, ok := utils.PrincipalFromContext(c.Request.Context())
	if !ok {
		t.Fatalf("expected principal in context")
	}
	if got.UserID != 1 {
		t.Errorf("UserID = %d, want 1", got.UserID)
	}
	if !got.HasRole("owner") {
		t.Errorf("expected role owner")
	}
	if !got.HasPermission("order.manage") {
		t.Errorf("expected permission order.manage")
	}
}

func TestBearerMiddlewareExpiredTokenAborts401(t *testing.T) {
	svc := &stubAuthService{authenticateErr: service.ErrTokenExpired}
	mw := bearerMiddleware(svc, testLogger())
	req := httptest.NewRequest("POST", "/query", nil)
	req.Header.Set("Authorization", "Bearer expired.token")
	c := newTestContext(req)

	mw(c)

	if !c.IsAborted() {
		t.Errorf("expected middleware to abort for an expired token")
	}
	if c.Writer.Status() != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", c.Writer.Status(), http.StatusUnauthorized)
	}
}

func TestBearerMiddlewareInvalidTokenAborts401(t *testing.T) {
	svc := &stubAuthService{authenticateErr: service.ErrUnauthenticated}
	mw := bearerMiddleware(svc, testLogger())
	req := httptest.NewRequest("POST", "/query", nil)
	req.Header.Set("Authorization", "Bearer invalid.token")
	c := newTestContext(req)

	mw(c)

	if !c.IsAborted() {
		t.Errorf("expected middleware to abort for an invalid token")
	}
	if c.Writer.Status() != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", c.Writer.Status(), http.StatusUnauthorized)
	}
}

func TestBearerMiddlewareNonBearerHeaderProceedsAnonymously(t *testing.T) {
	svc := &stubAuthService{}
	mw := bearerMiddleware(svc, testLogger())
	req := httptest.NewRequest("POST", "/query", nil)
	req.Header.Set("Authorization", "Basic base64stuff")
	c := newTestContext(req)

	mw(c)

	if c.IsAborted() {
		t.Errorf("middleware aborted for a non-bearer authorization header")
	}
	if _, ok := utils.PrincipalFromContext(c.Request.Context()); ok {
		t.Errorf("expected anonymous principal for a non-bearer header")
	}
}

func TestBearerMiddlewareRefreshCookieStoredInContext(t *testing.T) {
	svc := &stubAuthService{}
	mw := bearerMiddleware(svc, testLogger())
	req := httptest.NewRequest("POST", "/query", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "rt-123"})
	c := newTestContext(req)

	mw(c)

	got, ok := utils.RefreshTokenFromContext(c.Request.Context())
	if !ok {
		t.Fatalf("expected refresh token in context from cookie")
	}
	if got != "rt-123" {
		t.Errorf("refresh token = %q, want %q", got, "rt-123")
	}
}

func TestSetRefreshTokenCookieAttributes(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/query", nil)

	setRefreshTokenCookie(c, "rt-token")

	resp := w.Result()
	var found *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "refresh_token" {
			found = cookie
			break
		}
	}
	if found == nil {
		t.Fatalf("refresh_token cookie was not set")
	}
	if found.Value != "rt-token" {
		t.Errorf("value = %q, want %q", found.Value, "rt-token")
	}
	if found.Path != "/" {
		t.Errorf("path = %q, want %q", found.Path, "/")
	}
	if !found.HttpOnly {
		t.Errorf("expected HttpOnly")
	}
	if found.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %d, want %d (Lax)", found.SameSite, http.SameSiteLaxMode)
	}
	wantMaxAge := int(service.RefreshTokenTTL.Seconds())
	if found.MaxAge != wantMaxAge {
		t.Errorf("MaxAge = %d, want %d", found.MaxAge, wantMaxAge)
	}
	if strings.Contains(w.Header().Get("Set-Cookie"), "Secure") {
		t.Errorf("expected Secure=false in non-release mode")
	}
}

func TestClearRefreshTokenCookie(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/query", nil)

	clearRefreshTokenCookie(c)

	resp := w.Result()
	var found *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "refresh_token" {
			found = cookie
			break
		}
	}
	if found == nil {
		t.Fatalf("refresh_token cookie was not cleared")
	}
	if found.Value != "" {
		t.Errorf("value = %q, want empty", found.Value)
	}
	if found.MaxAge != -1 {
		t.Errorf("MaxAge = %d, want -1", found.MaxAge)
	}
}

func TestRefreshCookieActionLogin(t *testing.T) {
	body := `{"data":{"login":{"accessToken":"at","refreshToken":"rt-1","tokenType":"Bearer","expiresIn":900}}}`
	token, action := refreshCookieAction([]byte(body))
	if action != "set" || token != "rt-1" {
		t.Errorf("got %q, %q; want %q, %q", token, action, "rt-1", "set")
	}
}

func TestRefreshCookieActionRefresh(t *testing.T) {
	body := `{"data":{"refreshToken":{"accessToken":"at","refreshToken":"rt-2","tokenType":"Bearer","expiresIn":900}}}`
	token, action := refreshCookieAction([]byte(body))
	if action != "set" || token != "rt-2" {
		t.Errorf("got %q, %q; want %q, %q", token, action, "rt-2", "set")
	}
}

func TestRefreshCookieActionLogout(t *testing.T) {
	body := `{"data":{"logout":true}}`
	token, action := refreshCookieAction([]byte(body))
	if action != "clear" {
		t.Errorf("got %q, %q; want %q, %q", token, action, "", "clear")
	}
}

func TestRefreshCookieActionErrorsNone(t *testing.T) {
	body := `{"data":{"login":null},"errors":[{"message":"bad credentials","extensions":{"code":"UNAUTHENTICATED"}}]}`
	token, action := refreshCookieAction([]byte(body))
	if action != "none" || token != "" {
		t.Errorf("got %q, %q; want %q, %q", token, action, "", "none")
	}
}

func TestRefreshCookieActionNullPayloadNone(t *testing.T) {
	body := `{"data":{"login":null,"refreshToken":null,"logout":null}}`
	_, action := refreshCookieAction([]byte(body))
	if action != "none" {
		t.Errorf("got %q, want %q", action, "none")
	}
}

func graphqlHandlerBody(t *testing.T, w *httptest.ResponseRecorder) []byte {
	t.Helper()
	resp := w.Result()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read graphql response body: %v", err)
	}
	return body
}

func TestGraphQLHandlerLoginSetsRefreshCookie(t *testing.T) {
	svc := &stubAuthService{
		loginPair: service.TokenPair{
			AccessToken:  "access-token",
			RefreshToken: "rt-123",
			ExpiresIn:    900,
		},
	}
	resolvers := &resolver.Resolver{Auth: svc}
	h := graphqlHandler(resolvers, testLogger())

	body := `{"query":"mutation { login(email: \"alice@example.com\", password: \"password\") { accessToken refreshToken tokenType expiresIn } }"}`
	req := httptest.NewRequest("POST", "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	h(c)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
	respBody := graphqlHandlerBody(t, w)
	if !strings.Contains(string(respBody), `"refreshToken":"rt-123"`) {
		t.Errorf("body = %s, want refreshToken rt-123", respBody)
	}
	setCookie := w.Header().Get("Set-Cookie")
	if !strings.Contains(setCookie, "refresh_token=rt-123") {
		t.Errorf("Set-Cookie = %q, want refresh_token=rt-123", setCookie)
	}
	if !strings.Contains(setCookie, "HttpOnly") {
		t.Errorf("expected HttpOnly in Set-Cookie: %q", setCookie)
	}
	if !strings.Contains(setCookie, "Path=/") {
		t.Errorf("expected Path=/ in Set-Cookie: %q", setCookie)
	}
	if !strings.Contains(setCookie, "SameSite=Lax") {
		t.Errorf("expected SameSite=Lax in Set-Cookie: %q", setCookie)
	}
	wantMaxAge := strconv.Itoa(int(service.RefreshTokenTTL.Seconds()))
	if !strings.Contains(setCookie, "Max-Age="+wantMaxAge) {
		t.Errorf("expected Max-Age=%s in Set-Cookie: %q", wantMaxAge, setCookie)
	}
	if strings.Contains(setCookie, "Secure") {
		t.Errorf("expected Secure=false in non-release mode: %q", setCookie)
	}
}

func TestGraphQLHandlerLogoutClearsRefreshCookie(t *testing.T) {
	svc := &stubAuthService{}
	resolvers := &resolver.Resolver{Auth: svc}
	h := graphqlHandler(resolvers, testLogger())

	body := `{"query":"mutation { logout }"}`
	req := httptest.NewRequest("POST", "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	h(c)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
	respBody := graphqlHandlerBody(t, w)
	if !strings.Contains(string(respBody), `"logout":true`) {
		t.Errorf("body = %s, want logout true", respBody)
	}
	setCookie := w.Header().Get("Set-Cookie")
	if !strings.Contains(setCookie, "refresh_token=") {
		t.Errorf("Set-Cookie = %q, want refresh_token cleared", setCookie)
	}
}

// testAuthRouter builds a gin engine wiring bearerMiddleware ahead of the
// graphqlHandler, mirroring the production route in main.go.
func testAuthRouter(authSvc service.AuthService, resolvers *resolver.Resolver) *gin.Engine {
	router := gin.New()
	router.POST("/query", bearerMiddleware(authSvc, testLogger()), graphqlHandler(resolvers, testLogger()))
	return router
}

// TestBearerMiddlewareExpiredWithRefreshCookieProceedsAnonymously verifies C1:
// an expired bearer token with a refresh_token cookie present must NOT short
// circuit to 401. The request proceeds anonymously so the refreshToken/logout
// resolvers can run, and the refresh token stays in context.
func TestBearerMiddlewareExpiredWithRefreshCookieProceedsAnonymously(t *testing.T) {
	svc := &stubAuthService{authenticateErr: service.ErrTokenExpired}
	mw := bearerMiddleware(svc, testLogger())
	req := httptest.NewRequest("POST", "/query", nil)
	req.Header.Set("Authorization", "Bearer expired.access.token")
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "rt-123"})
	c := newTestContext(req)

	mw(c)

	if c.IsAborted() {
		t.Errorf("middleware aborted for an expired token with a refresh cookie")
	}
	if c.Writer.Status() == http.StatusUnauthorized {
		t.Errorf("status = %d, expected not 401 (request proceeded anonymously)", c.Writer.Status())
	}
	if _, ok := utils.PrincipalFromContext(c.Request.Context()); ok {
		t.Errorf("expected anonymous principal (no user) for expired token")
	}
	got, ok := utils.RefreshTokenFromContext(c.Request.Context())
	if !ok {
		t.Fatalf("expected refresh token in context from cookie")
	}
	if got != "rt-123" {
		t.Errorf("refresh token = %q, want %q", got, "rt-123")
	}
}

// TestBearerMiddlewareExpiredNoRefreshCookieAborts401 verifies C1: an expired
// bearer token without a refresh cookie still short-circuits with 401.
func TestBearerMiddlewareExpiredNoRefreshCookieAborts401(t *testing.T) {
	svc := &stubAuthService{authenticateErr: service.ErrTokenExpired}
	mw := bearerMiddleware(svc, testLogger())
	req := httptest.NewRequest("POST", "/query", nil)
	req.Header.Set("Authorization", "Bearer expired.access.token")
	c := newTestContext(req)

	mw(c)

	if !c.IsAborted() {
		t.Errorf("expected middleware to abort for an expired token without a refresh cookie")
	}
	if c.Writer.Status() != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", c.Writer.Status(), http.StatusUnauthorized)
	}
}

// TestGraphQLHandlerExpiredBearerWithRefreshCookieRefreshProceeds verifies C1
// end to end: an expired bearer token with a refresh cookie lets the refresh
// resolver run and rotate the token instead of returning 401.
func TestGraphQLHandlerExpiredBearerWithRefreshCookieRefreshProceeds(t *testing.T) {
	svc := &stubAuthService{
		authenticateErr: service.ErrTokenExpired,
		refreshPair: service.TokenPair{
			AccessToken:  "new-access",
			RefreshToken: "new-rt",
			ExpiresIn:    900,
		},
	}
	resolvers := &resolver.Resolver{Auth: svc}
	router := testAuthRouter(svc, resolvers)

	body := `{"query":"mutation { refreshToken { accessToken refreshToken tokenType expiresIn } }"}`
	req := httptest.NewRequest("POST", "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer expired.access.token")
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "rt-123"})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	respBody := graphqlHandlerBody(t, w)
	if !strings.Contains(string(respBody), `"refreshToken":"new-rt"`) {
		t.Errorf("body = %s, want rotated refresh token", respBody)
	}
	setCookie := w.Header().Get("Set-Cookie")
	if !strings.Contains(setCookie, "refresh_token=new-rt") {
		t.Errorf("Set-Cookie = %q, want refresh_token=new-rt", setCookie)
	}
}

// TestGraphQLHandlerExpiredBearerWithRefreshCookieLogoutClearsCookie verifies
// C1 end to end: logout is reachable with an expired bearer token when a
// refresh cookie is present, and the refresh cookie is cleared.
func TestGraphQLHandlerExpiredBearerWithRefreshCookieLogoutClearsCookie(t *testing.T) {
	svc := &stubAuthService{
		authenticateErr: service.ErrTokenExpired,
	}
	resolvers := &resolver.Resolver{Auth: svc}
	router := testAuthRouter(svc, resolvers)

	body := `{"query":"mutation { logout }"}`
	req := httptest.NewRequest("POST", "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer expired.access.token")
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "rt-123"})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	respBody := graphqlHandlerBody(t, w)
	if !strings.Contains(string(respBody), `"logout":true`) {
		t.Errorf("body = %s, want logout true", respBody)
	}
	setCookie := w.Header().Get("Set-Cookie")
	if !strings.Contains(setCookie, "refresh_token=") {
		t.Errorf("Set-Cookie = %q, want refresh_token cleared", setCookie)
	}
	if !strings.Contains(setCookie, "Max-Age=-1") && !strings.Contains(setCookie, "Max-Age=0") {
		t.Errorf("expected cookie cleared (Max-Age=-1) in Set-Cookie: %q", setCookie)
	}
}

func (s *stubAuthService) Register(ctx context.Context, input service.RegisterInput) (db.User, error) {
	return db.User{}, nil
}

func (s *stubAuthService) CreateStaffUser(ctx context.Context, input service.CreateStaffInput) (db.User, error) {
	return db.User{}, nil
}

func (s *stubAuthService) UpdateProfile(ctx context.Context, input service.UpdateProfileInput) (service.Viewer, error) {
	return service.Viewer{}, nil
}

func (s *stubAuthService) UpdatePassword(ctx context.Context, currentPassword, newPassword string) error {
	return nil
}

func (s *stubAuthService) ListUsers(ctx context.Context, q string, pageSize, pageOffset int32) ([]service.UserView, error) {
	return nil, nil
}

func (s *stubAuthService) SetUserRole(ctx context.Context, userID int64, role string) (service.UserView, error) {
	return service.UserView{}, nil
}

func (s *stubAuthService) SetUserActive(ctx context.Context, userID int64, isActive bool) (service.UserView, error) {
	return service.UserView{}, nil
}

func (s *stubAuthService) Roles(ctx context.Context) ([]service.RoleView, error) {
	return nil, nil
}

func (s *stubAuthService) UpdateUser(ctx context.Context, userID int64, input service.UpdateProfileInput) (service.UserView, error) {
	return service.UserView{}, nil
}

// businessRuleTests maps every BR-* rule in docs/business-rules.md to the
// automated tests that cover it (BR-GEN-05). Test names are resolved across the
// whole backend module, so unit, integration and resolver tests all count.
var businessRuleTests = map[string][]string{
	// General and data integrity.
	"BR-GEN-01": {"TestValidRoleNamesAreExactlyTheFourProductRoles"},
	"BR-GEN-02": {"TestSetUserRoleReplacesRoleAndProtectsLastAdmin"},
	"BR-GEN-03": {"TestMoneyRoundTrip", "TestParseMoney"},
	"BR-GEN-04": {"TestPlaceOrderComputesTaxAndSnapshotsRate"},
	"BR-GEN-05": {"TestEveryBusinessRuleHasATest"},
	"BR-GEN-06": {"TestReceivePurchaseOrderRejectsDuplicateLineReceipt"},
	"BR-GEN-07": {"TestLocalDateUsesShopTimezone"},
	"BR-GEN-08": {"TestPlaceOrderComputesTaxAndSnapshotsRate"},
	"BR-GEN-09": {"TestFinancialRecordsAreNotHardDeleted"},
	"BR-GEN-10": {"TestEncodeIDIsDeterministicAndOpaque", "TestEncodeDecodeIDRoundTrip"},

	// Identity, roles and access.
	"BR-ACC-01": {"TestCreateCategoryRejectsUnauthenticated"},
	"BR-ACC-02": {"TestCreateCategoryRejectsNonAdmin"},
	"BR-ACC-03": {"TestRecordPaymentCustomerPaysOwnOnly"},
	"BR-ACC-04": {"TestAnonymousAccessIsLimitedToTheCatalog"},
	"BR-ACC-05": {"TestHashPasswordUsesArgon2id"},
	"BR-ACC-06": {"TestRefreshRotatesToken", "TestRefreshRejectsReplayedToken"},
	"BR-ACC-07": {"TestLoginRejectsInactiveUser", "TestSetUserActiveProtectsLastAdminAndRevokesTokens"},
	"BR-ACC-08": {"TestStaffAccountsRequireAnAdminWhileRegistrationCreatesCustomers"},
	"BR-ACC-09": {"TestSetUserRoleReplacesRoleAndProtectsLastAdmin"},
	"BR-ACC-10": {"TestOwnProfileOnlyWithoutAdminRights"},

	// Catalog.
	"BR-CAT-01": {"TestProductAndModifierPricesAreValidated"},
	"BR-CAT-02": {"TestUnsellableProductsCannotBeOrdered"},
	"BR-CAT-03": {"TestArchiveAndRestoreProduct"},
	"BR-CAT-04": {"TestArchiveAndRestoreCategory"},
	"BR-CAT-05": {"TestCreateModifierGroupBounds", "TestUpdateModifierGroupBounds"},
	"BR-CAT-06": {"TestModifierSelectionsMustMatchAttachedGroups"},
	"BR-CAT-07": {"TestMediaUploadValidatesContent"},
	"BR-CAT-08": {"TestCatalogPriceChangesDoNotRewriteOrders"},

	// Pricing, tax and promotions.
	"BR-PRICE-01": {"TestLineTotalMultipliesUnitPriceAndQuantity"},
	"BR-PRICE-02": {"TestTaxRoundsHalfUp"},
	"BR-PRICE-03": {"TestPricePromotionFixedIsCappedAtSubtotal", "TestPricePromotionMaxDiscountCaps"},
	"BR-PRICE-04": {"TestManualDiscountIsAdminOnly"},
	"BR-PRICE-05": {"TestPlaceOrderComputesTaxAndSnapshotsRate"},
	"BR-PROMO-01": {"TestPricePromotionRejections"},
	"BR-PROMO-02": {"TestPricePromotionUsageLimits"},
	"BR-PROMO-03": {"TestAnOrderAcceptsAtMostOnePromotion"},
	"BR-PROMO-04": {"TestValidatePromotionValues"},
	"BR-PROMO-05": {"TestPricePromotionRejections"},
	"BR-PROMO-06": {"TestOnlyAdminsManagePromotions"},

	// Order lifecycle.
	"BR-ORD-01": {"TestAdvanceStatusFollowsBRORD02TransitionTable"},
	"BR-ORD-02": {"TestAdvanceStatusFollowsBRORD02TransitionTable"},
	"BR-ORD-03": {"TestAdvanceStatusFollowsBRORD02TransitionTable"},
	"BR-ORD-04": {"TestCompleteOrderRequiresZeroBalance", "TestForcedCompletionRequiresAdminAndReason"},
	"BR-ORD-05": {"TestCancelledOrderRequiresZeroNetPaid"},
	"BR-ORD-06": {"TestOrderNumbersAreServerAssignedAndUnique"},
	"BR-ORD-07": {"TestOrderItemsSnapshotCatalogValues"},
	"BR-ORD-08": {"TestOrdersRejectEmptyOrZeroQuantityItems"},
	"BR-ORD-09": {"TestAdvanceStatusRecordsHistory"},
	"BR-ORD-10": {"TestAdvanceStatusRejectsStaleState"},

	// Payments and refunds.
	"BR-PAY-01": {"TestRecordPaymentRejectsInvalidInput"},
	"BR-PAY-02": {"TestRecordPaymentBalanceAndState"},
	"BR-PAY-03": {"TestRecordPaymentBalanceAndState"},
	"BR-PAY-04": {"TestRecordPaymentRequiresUniqueQRReference"},
	"BR-PAY-05": {"TestIssueRefundRules"},
	"BR-PAY-06": {"TestIssueRefundRules"},
	"BR-PAY-07": {"TestRecordPaymentCustomerPaysOwnOnly"},
	"BR-PAY-08": {"TestPaymentsAndRefundsAreImmutable"},
	"BR-PAY-09": {"TestRecordPaymentBalanceAndState", "TestIssueRefundRules"},
	"BR-PAY-10": {"TestReceiptAssemblesShopIdentityAndCashier", "TestGraphPaymentWithReceiptFields"},
	"BR-PAY-11": {"TestAcceptRequiresFullPaymentBeforePreparation"},

	// Preparation.
	"BR-PREP-01": {"TestPreparationQueueIsFIFOAndHidesContactData"},
	"BR-PREP-02": {"TestPreparationQueueIsFIFOAndHidesContactData"},
	"BR-PREP-03": {"TestAdvanceStatusFollowsBRORD02TransitionTable"},
	"BR-PREP-04": {"TestAdvanceStatusFollowsBRORD02TransitionTable"},
	"BR-PREP-05": {"TestCustomersCanOnlyTrackTheirOwnOrders"},
	"BR-PREP-06": {"TestRecipeVisibility"},

	// Recipes and inventory.
	"BR-RCP-01": {"TestRecipeLinesRequireAPositiveQuantity"},
	"BR-RCP-02": {"TestConsumeRecipeStock"},
	"BR-RCP-03": {"TestProductWithoutRecipeConsumesNoStock"},
	"BR-INV-01": {"TestAddStockNeverGoesNegative"},
	"BR-INV-02": {"TestIngredientCRUDAndAdjustment"},
	"BR-INV-03": {"TestConsumeRecipeStock"},
	"BR-INV-04": {"TestAdjustStockRequiresAdminAndReason"},
	"BR-INV-05": {"TestReceivePurchaseOrderPartial"},
	"BR-INV-06": {"TestLowStockList"},
	"BR-INV-07": {"TestIngredientCRUDAndAdjustment"},

	// Suppliers and purchasing.
	"BR-PUR-01": {"TestCreatePurchaseOrderRejectsInactiveSupplier"},
	"BR-PUR-02": {"TestPurchaseOrderLifecycle"},
	"BR-PUR-03": {"TestPurchaseOrderLifecycle"},
	"BR-PUR-04": {"TestReceivePurchaseOrderPartial"},
	"BR-PUR-05": {"TestOnlyAdminsManagePurchasing"},

	// Expenses.
	"BR-EXP-01": {"TestExpenseFieldsAreValidated"},
	"BR-EXP-02": {"TestExpensesAreAdminOnlyAndAudited"},
	"BR-EXP-03": {"TestExpenseTotalsUseShopLocalDates"},

	// Employees and users.
	"BR-EMP-01": {"TestCustomersCannotBeEmployees"},
	"BR-EMP-02": {"TestEmailUniquenessIsCaseInsensitive"},
	"BR-EMP-03": {"TestSetUserActiveProtectsLastAdminAndRevokesTokens"},
	"BR-EMP-04": {"TestEmployeesWithHistoryAreDeactivatedNotDeleted"},
	"BR-EMP-05": {"TestRoleChangesApplyToLaterRequests"},
	"BR-EMP-06": {"TestSetUserRoleReplacesRoleAndProtectsLastAdmin"},

	// Customers and privacy.
	"BR-CUST-01": {"TestStaffAccountsRequireAnAdminWhileRegistrationCreatesCustomers"},
	"BR-CUST-02": {"TestCustomersSeeOnlyTheirOwnData", "TestCustomersCanOnlyTrackTheirOwnOrders"},
	"BR-CUST-03": {"TestAnonymizedCustomerKeepsFinancialHistory"},
	"BR-CUST-04": {"TestPreparationQueueIsFIFOAndHidesContactData"},

	// Reports.
	"BR-RPT-01": {"TestLocalDateUsesShopTimezone", "TestTimezoneBucketingRespected"},
	"BR-RPT-02": {"TestPeriodTotalsExcludesCancelledOrders"},
	"BR-RPT-03": {"TestNetSalesSubtractsRefunds", "TestProfitIsNetSalesMinusExpensesAndPurchases"},
	"BR-RPT-04": {"TestTopItemsPopulated"},
	"BR-RPT-05": {"TestPaymentMethodSplitSumsToGross"},
	"BR-RPT-06": {"TestCashiersAreLimitedToTodaysReports"},
	"BR-RPT-07": {"TestInventoryReportReadsStockMovements"},

	// Audit and settings.
	"BR-AUD-01": {"TestPrivilegedMutationsAreAudited"},
	"BR-AUD-02": {"TestAuditLogsAreAdminOnly"},
	"BR-SET-01": {"TestSettingsUpdateRejectsInvalidValues"},
	"BR-SET-02": {"TestSettingsUpdateValidatesConfiguration", "TestPlaceOrderComputesTaxAndSnapshotsRate"},
	"BR-SET-03": {"TestDisablingAPaymentMethodKeepsRecordedPayments"},

	// Media.
	"BR-MEDIA-01": {"TestMediaUploadRequiresProductManage", "TestMediaHandlerNestedKey"},
	"BR-MEDIA-02": {"TestMediaUploadValidatesContent", "TestMediaUploadDerivesTypeFromContentAndGeneratesKey"},
	"BR-MEDIA-03": {"TestMediaUploadDerivesTypeFromContentAndGeneratesKey"},
	"BR-MEDIA-04": {"TestImageReplacementDeletesTheOldObjectAfterTheUpdate", "TestFailedImageUpdateKeepsTheOldObject"},
	"BR-MEDIA-05": {"TestLoginScreenActiveImageIsPublicButManagementRequiresPermission", "TestLoginScreenFirstUploadBecomesActiveAndMutationsAreAudited", "TestLoginScreenDeleteRemovesObjectAndLeavesNoActiveImage", "TestLoginScreenUploadDeletesObjectWhenInsertFails", "TestMediaUploadLoginScreenImage", "TestMediaHandlerServesLoginScreenImage"},

	// Chat storage.
	"BR-CHAT-01": {"TestChatOperationsRequireAuthentication"},
	"BR-CHAT-02": {"TestChatsArePrivateToTheirOwner"},
	"BR-CHAT-03": {"TestChatTitleValidation"},
	"BR-CHAT-04": {"TestChatMessageValidation", "TestChatPersistenceAndCascadeDelete"},
	"BR-CHAT-05": {"TestAppendChatMessagesStoreOrderAndTouchUpdatedAt", "TestChatPersistenceAndCascadeDelete"},
	"BR-CHAT-06": {"TestDeleteChatRemovesMessagesAndIsOwnerOnly", "TestChatPersistenceAndCascadeDelete"},
}

var ruleIDPattern = regexp.MustCompile(`BR-[A-Z]+-\d+`)

// TestBusinessRulesHaveTests enforces BR-GEN-05: every rule in
// docs/business-rules.md maps to at least one existing automated test.
func TestEveryBusinessRuleHasATest(t *testing.T) {
	doc, err := os.ReadFile("../docs/business-rules.md")
	if err != nil {
		t.Skipf("business rules document unavailable: %v", err)
	}
	documented := map[string]bool{}
	for _, id := range ruleIDPattern.FindAllString(string(doc), -1) {
		documented[id] = true
	}
	if len(documented) == 0 {
		t.Fatal("no business rules parsed from the document")
	}
	testNames := scanTestNames(t)

	for id := range documented {
		names, ok := businessRuleTests[id]
		if !ok || len(names) == 0 {
			t.Errorf("rule %s has no mapped automated test", id)
			continue
		}
		for _, name := range names {
			if !testNames[name] {
				t.Errorf("rule %s maps to missing test %q", id, name)
			}
		}
	}
	for id := range businessRuleTests {
		if !documented[id] {
			t.Errorf("mapping for unknown rule %s", id)
		}
	}
}

// scanTestNames collects every Test* function declared in the backend module.
func scanTestNames(t *testing.T) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	pattern := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]*)\(`)
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == "node_modules" || strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, match := range pattern.FindAllStringSubmatch(string(data), -1) {
			names[match[1]] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan tests: %v", err)
	}
	return names
}

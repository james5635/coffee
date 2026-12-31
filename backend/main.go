package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/james5635/coffee/backend/graphql/generated"
	"github.com/james5635/coffee/backend/graphql/resolver"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/service"
	"github.com/james5635/coffee/backend/storage"
	"github.com/james5635/coffee/backend/utils"
	"github.com/spf13/cobra"
	"github.com/vektah/gqlparser/v2/ast"
)

func main() {
	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}

// newRootCommand builds the CLI. --host and --port override BACKEND_HOST and
// BACKEND_PORT, which override the built-in defaults.
func newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "koffchak",
		Short:        "Coffee shop management API",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runServer(cmd)
		},
	}
	cmd.Flags().String("host", "", "HTTP listen host (overrides BACKEND_HOST)")
	cmd.Flags().String("port", "", "HTTP listen port (overrides BACKEND_PORT)")
	return cmd
}

func runServer(cmd *cobra.Command) error {
	flagHost, err := cmd.Flags().GetString("host")
	if err != nil {
		return err
	}
	flagPort, err := cmd.Flags().GetString("port")
	if err != nil {
		return err
	}
	config, err := resolveServerConfig(flagHost, flagPort, os.Getenv)
	if err != nil {
		return err
	}
	authCfg, err := resolveAuthConfig(os.Getenv)
	if err != nil {
		return err
	}
	databaseURL, err := requiredEnv(os.Getenv, "DATABASE_URL")
	if err != nil {
		return err
	}
	if _, err := utils.ResolveIDSecret(os.Getenv); err != nil {
		return err
	}
	storageCfg, err := storage.ConfigFromEnv(os.Getenv)
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	database, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := database.PingContext(ctx); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	store, err := repository.NewPostgres(database)
	if err != nil {
		return fmt.Errorf("initialize database repositories: %w", err)
	}

	authService := service.NewAuthService(store, authCfg.Secret, authCfg.Issuer, authCfg.Audience)
	inventoryService := service.NewInventoryService(store)

	resolvers := &resolver.Resolver{
		Menu:             service.NewMenuService(store),
		Ordering:         service.NewOrderService(store, inventoryService),
		Payments:         service.NewPaymentService(store),
		Auth:             authService,
		Reports:          service.NewReportService(store, store),
		Inventory:        inventoryService,
		PromotionService: service.NewPromotionService(store),
		ExpenseService:   service.NewExpenseService(store),
		EmployeeService:  service.NewEmployeeService(store),
		CustomerService:  service.NewCustomerService(store),
		Settings:         service.NewSettingsService(store),
		Audit:            service.NewAuditService(store),
		ChatService:      service.NewChatService(store),
	}

	// Public product media is served from object storage through this API so
	// clients never talk to SeaweedFS directly.
	objects := storage.New(storageCfg)
	resolvers.Media = service.NewMediaService(objects)
	resolvers.LoginScreen = service.NewLoginScreenService(store, resolvers.Media)

	router := gin.Default()
	// Only trust X-Forwarded-For from loopback and private networks (Caddy runs
	// on the Compose bridge), so external clients cannot spoof their source IP.
	router.SetTrustedProxies([]string{"127.0.0.1", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"})
	router.POST("/query", sourceIPMiddleware(), bearerMiddleware(authService, logger), graphqlHandler(resolvers, logger))
	router.GET("/products/*path", mediaHandler(objects, "products/"))
	router.GET("/login-screen/*path", mediaHandler(objects, "login-screen/"))
	router.GET("/", playgroundHandler())
	if err := router.Run(config.Addr()); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("run HTTP server: %w", err)
	}
	return nil
}

// sourceIPMiddleware puts the trusted client IP into the request context so
// services such as login throttling can key by source.
func sourceIPMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := utils.WithSourceIP(c.Request.Context(), c.ClientIP())
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// bearerMiddleware authenticates bearer access tokens and populates the request
// context. A valid bearer token resolves a principal (protected operations can
// then succeed); an expired or invalid bearer token short-circuits with 401 *unless*
// a refresh_token cookie is present, in which case the request proceeds
// anonymously so the refreshToken/logout resolvers can run the recovery path
// (expired access → 401 → client exchanges refresh token, or logout with an
// expired access token). No bearer token leaves the context anonymous, so public
// operations keep working while protected operations fail closed in the service
// layer. The refresh token (if present as a cookie) is stored in the context for
// the refreshToken/logout resolvers.
func bearerMiddleware(authService service.AuthService, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		// Refresh token travels in an HttpOnly cookie; expose it to resolvers
		// via context without taking it as a GraphQL argument.
		if refreshToken, err := c.Cookie("refresh_token"); err == nil && refreshToken != "" {
			ctx = utils.WithRefreshToken(ctx, refreshToken)
		}

		token := bearerToken(c.Request)
		if token == "" {
			// No bearer token: anonymous context, proceed.
			c.Request = c.Request.WithContext(ctx)
			c.Next()
			return
		}

		principal, err := authService.Authenticate(ctx, token)
		if err != nil {
			if errors.Is(err, service.ErrTokenExpired) || errors.Is(err, service.ErrUnauthenticated) {
				// If a refresh token cookie is present, proceed anonymously so the
				// refreshToken/logout resolvers can run (refresh-after-expiry and
				// logout recovery). The principal stays unset, so protected
				// operations still fail closed. Without a refresh cookie, keep the
				// existing 401 behavior.
				if _, cookieErr := c.Cookie("refresh_token"); cookieErr == nil {
					c.Request = c.Request.WithContext(ctx)
					c.Next()
					return
				}
				// Expired or invalid bearer token: 401, which clients treat as
				// "log out / discard tokens". This is the only case where a bad
				// token should clear client-side state.
				logger.WarnContext(ctx, "bearer authentication failed", "error", err)
				c.AbortWithStatus(http.StatusUnauthorized)
				return
			}
			// Infrastructure failures (e.g. a wrapped "get user: ..." error)
			// must not be surfaced as 401; log and return 500 instead.
			logger.ErrorContext(ctx, "bearer authentication failed", "error", err)
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		ctx = utils.WithPrincipal(ctx, principal)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// bearerToken extracts the token from an Authorization: Bearer <token> header.
func bearerToken(r *http.Request) string {
	const bearer = "Bearer "
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, bearer) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(auth, bearer))
}

// bufferWriter captures a handler's body and status without committing headers
// to the underlying response, so the GraphQL response can be inspected (for
// refresh-token cookie issuance) before being flushed.
type bufferWriter struct {
	http.ResponseWriter
	buf       bytes.Buffer
	status    int
	wroteHead bool
}

func (w *bufferWriter) Header() http.Header { return w.ResponseWriter.Header() }

func (w *bufferWriter) Write(p []byte) (int, error) {
	if !w.wroteHead {
		w.WriteHeader(http.StatusOK)
	}
	return w.buf.Write(p)
}

func (w *bufferWriter) WriteHeader(code int) {
	w.wroteHead = true
	w.status = code
}

// graphqlHandler builds the gqlgen handler and wraps it so the refresh-token
// cookie is issued or cleared based on the GraphQL response: a successful
// login or refresh sets the cookie from the returned refresh token; a
// successful logout clears it.
func graphqlHandler(resolvers *resolver.Resolver, logger *slog.Logger) gin.HandlerFunc {
	h := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: resolvers}))
	h.AddTransport(transport.Options{})
	h.AddTransport(transport.GET{})
	h.AddTransport(transport.POST{})
	h.AddTransport(transport.MultipartForm{})
	h.SetQueryCache(lru.New[*ast.QueryDocument](1000))
	h.SetErrorPresenter(resolver.ErrorPresenter(logger))
	h.Use(extension.Introspection{})
	h.Use(extension.AutomaticPersistedQuery{Cache: lru.New[string](100)})
	return func(c *gin.Context) {
		bw := &bufferWriter{ResponseWriter: c.Writer}
		h.ServeHTTP(bw, c.Request)

		token, action := refreshCookieAction(bw.buf.Bytes())
		switch action {
		case "set":
			setRefreshTokenCookie(c, token)
		case "clear":
			clearRefreshTokenCookie(c)
		}

		status := bw.status
		if status == 0 {
			status = http.StatusOK
		}
		c.Writer.WriteHeader(status)
		if _, err := c.Writer.Write(bw.buf.Bytes()); err != nil {
			logger.ErrorContext(c.Request.Context(), "write graphql response", "error", err)
		}
	}
}

// refreshCookieAction inspects a buffered GraphQL response body and returns the
// refresh token and the cookie action to take: "set" on a successful login or
// refresh, "clear" on a successful logout, "none" otherwise.
func refreshCookieAction(body []byte) (string, string) {
	var parsed struct {
		Data   map[string]json.RawMessage `json:"data"`
		Errors []json.RawMessage          `json:"errors"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || len(parsed.Errors) > 0 {
		return "", "none"
	}

	// Successful login or refresh: issue the cookie with the returned refresh
	// token. The data key is the GraphQL field name ("login" / "refreshToken");
	// the payload field is "refreshToken" (per model.AuthPayload).
	for _, key := range []string{"login", "refreshToken"} {
		raw, ok := parsed.Data[key]
		if !ok || len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var payload struct {
			RefreshToken string `json:"refreshToken"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil || payload.RefreshToken == "" {
			continue
		}
		return payload.RefreshToken, "set"
	}

	// Successful logout: clear the cookie.
	if raw, ok := parsed.Data["logout"]; ok && len(raw) > 0 && string(raw) != "null" {
		var loggedOut bool
		if err := json.Unmarshal(raw, &loggedOut); err == nil && loggedOut {
			return "", "clear"
		}
	}

	return "", "none"
}

func refreshTokenCookieSecure() bool {
	return gin.Mode() == gin.ReleaseMode
}

func setRefreshTokenCookie(c *gin.Context, token string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    token,
		Path:     "/",
		MaxAge:   int(service.RefreshTokenTTL.Seconds()),
		HttpOnly: true,
		Secure:   refreshTokenCookieSecure(),
		SameSite: http.SameSiteLaxMode,
	})
}

func clearRefreshTokenCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   refreshTokenCookieSecure(),
		SameSite: http.SameSiteLaxMode,
	})
}

func playgroundHandler() gin.HandlerFunc {
	h := playground.Handler("GraphQL", "/query")
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

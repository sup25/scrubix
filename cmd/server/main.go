package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sup25/scrubix/internal/api_key"
	"github.com/sup25/scrubix/internal/audit"
	"github.com/sup25/scrubix/internal/auth"
	"github.com/sup25/scrubix/internal/authhandler"
	"github.com/sup25/scrubix/internal/cache"
	"github.com/sup25/scrubix/internal/config"
	"github.com/sup25/scrubix/internal/db"
	"github.com/sup25/scrubix/internal/pii"
	"github.com/sup25/scrubix/internal/provider"
	"github.com/sup25/scrubix/internal/proxy"
	"github.com/sup25/scrubix/internal/ratelimit"
	"github.com/sup25/scrubix/internal/redaction_rules"
	"github.com/sup25/scrubix/internal/webhook"
)

func main() {

	cfg := config.Load()
	log.Printf("DATABASE_URL exists: %v", cfg.DatabaseURL != "")
	log.Printf("DATABASE_URL length: %d", len(cfg.DatabaseURL))

	pool, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()
	log.Println("connected to postgres")

	cacheClient, err := cache.NewClient(cfg.RedisURL)
	if err != nil {
		log.Printf("warning: failed to connect to redis, API key auth will bypass cache: %v", err)
		cacheClient = nil
	} else {
		defer func() { _ = cacheClient.Close() }()
		log.Println("connected to redis")
	}

	registry := provider.NewRegistry()
	registeredProviders := []string{}

	groqProvider := provider.NewGroqProvider(cfg.GroqAPIKey)
	registry.Register(groqProvider)
	registeredProviders = append(registeredProviders, "groq")

	if cfg.GeminiAPIKey != "" {
		registry.Register(provider.NewGeminiProvider(cfg.GeminiAPIKey))
		registeredProviders = append(registeredProviders, "gemini")
	}

	log.Printf("providers registered: %v", registeredProviders)

	providerRouter := provider.NewRouter(registry)

	scanner := pii.NewScanner()

	webhookHandler := webhook.NewHandler(pool)
	webhookDispatcher := webhook.NewDispatcher(pool)
	auditLogger := audit.NewLogger(pool, webhookDispatcher)
	auditRepo := audit.NewRepository(pool)

	authMW := auth.NewAuthMiddleware(pool, cacheClient)
	authHTTPHandler := authhandler.NewHandler(pool, cfg.JWTSecret, cfg.Env)
	apiKeyHandler := api_key.NewHandler(pool, cacheClient)
	redactionRulesHandler := redaction_rules.NewHandler(pool, groqProvider)
	handler := proxy.NewHandler(providerRouter, scanner, auditLogger, auditRepo, pool)

	var proxyLimiter, authLimiter *ratelimit.Limiter
	if cacheClient != nil {
		proxyLimiter = ratelimit.NewLimiter(cacheClient.Raw(), ratelimit.ProxyBucketCapacity, ratelimit.ProxyBucketRefillRate)
		authLimiter = ratelimit.NewLimiter(cacheClient.Raw(), ratelimit.AuthBucketCapacity, ratelimit.AuthBucketRefillRate)
	} else {
		log.Println("warning: redis unavailable, rate limiting is disabled")
	}

	r := gin.Default()
	if err := configureClientIP(r, cfg.OnFly, cfg.TrustedProxies); err != nil {
		log.Fatal(err)
	}
	r.Use(proxy.CORSMiddleware(cfg.AllowedOrigin))
	r.Use(proxy.RequestLoggerMiddleware())

	publicRoutes := r.Group("/v1")
	if authLimiter != nil {
		publicRoutes.Use(ratelimit.IPRateLimit(authLimiter))
	}
	publicRoutes.POST("/register", authHTTPHandler.Register)
	publicRoutes.POST("/login", authHTTPHandler.Login)

	proxyRoutes := r.Group("/v1")
	proxyRoutes.Use(authMW.RequireAPIKey())
	if proxyLimiter != nil {

		proxyRoutes.Use(ratelimit.TeamRateLimit(proxyLimiter))
	}
	{
		proxyRoutes.POST("/chat/completions", handler.ChatCompletions)

	}

	dashboardRoutes := r.Group("/v1")
	dashboardRoutes.Use(auth.JWTMiddleware(cfg.JWTSecret))
	{
		dashboardRoutes.GET("/me", authHTTPHandler.Me)
		dashboardRoutes.POST("/logout", authHTTPHandler.Logout)
		dashboardRoutes.PATCH("/team", authHTTPHandler.UpdateTeam)
		dashboardRoutes.PATCH("/me/password", authHTTPHandler.ChangePassword)
		dashboardRoutes.GET("/api-keys", apiKeyHandler.List)
		dashboardRoutes.POST("/api-keys", apiKeyHandler.Create)
		dashboardRoutes.DELETE("/api-keys/:id", apiKeyHandler.Revoke)
		dashboardRoutes.GET("/dashboard/stats", handler.GetDashboardData)
		dashboardRoutes.GET("/dashboard/logs", handler.GetAuditLogs)
		dashboardRoutes.GET("/dashboard/redactions", handler.GetRedactionHistory)
		dashboardRoutes.GET("/models", handler.GetModels)
		dashboardRoutes.GET("/redaction-rules", redactionRulesHandler.List)
		dashboardRoutes.POST("/redaction-rules", redactionRulesHandler.Create)
		dashboardRoutes.POST("/redaction-rules/generate", redactionRulesHandler.GenerateFromExamples)
		dashboardRoutes.PATCH("/redaction-rules/:id", redactionRulesHandler.Toggle)
		dashboardRoutes.DELETE("/redaction-rules/:id", redactionRulesHandler.Delete)
		dashboardRoutes.GET("/webhook-alerts", webhookHandler.List)
		dashboardRoutes.POST("/webhook-alerts", webhookHandler.Create)
		dashboardRoutes.PATCH("/webhook-alerts/:id", webhookHandler.Toggle)
		dashboardRoutes.DELETE("/webhook-alerts/:id", webhookHandler.Delete)

	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	addr := ":" + cfg.Port
	srv := &http.Server{Addr: addr, Handler: r}

	go func() {
		log.Printf("scrubix running on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
	log.Println("server stopped")
}

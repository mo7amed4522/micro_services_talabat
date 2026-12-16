package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	commonjwt "talabat/common/jwt"
	gatewayconfig "talabat/gateway/config"
	gatewaylogger "talabat/gateway/logger"
	"talabat/gateway/internal/proxy"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to the base config file")
	prodConfigPath := flag.String("config-prod", "", "optional path to the production config file")
	flag.Parse()

	if err := run(*configPath, *prodConfigPath); err != nil {
		fmt.Fprintf(os.Stderr, "gateway: %v\n", err)
		os.Exit(1)
	}
}

func run(configPath, prodConfigPath string) error {
	_, cfg, err := gatewayconfig.Load(configPath, prodConfigPath)
	if err != nil {
		return err
	}
	log, err := gatewaylogger.New(cfg.Logger.Level, cfg.Logger.Path)
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	defer func() { _ = log.Sync() }()

	if err := validateJWTConfig(cfg.JWT.Secret, cfg.JWT.Issuer); err != nil {
		return err
	}

	tokens := commonjwt.New(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)

	// Initialize gRPC proxies to services
	productProxy, err := proxy.NewProductProxy("127.0.0.1:9001")
	if err != nil {
		return fmt.Errorf("init product proxy: %w", err)
	}
	defer productProxy.Close()

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// JWT validation middleware for protected routes
	protected := router.Group("/api/v1")
	protected.Use(jwtMiddleware(tokens, log))
	{
		protected.GET("/me", func(c *gin.Context) {
			subject, _ := c.Get("subject")
			role, _ := c.Get("role")
			c.JSON(http.StatusOK, gin.H{"subject": subject, "role": role})
		})

		// Product routes - proxied to product service via gRPC
		protected.GET("/products", func(c *gin.Context) {
			token := c.GetHeader("Authorization")
			token = strings.TrimPrefix(token, "Bearer ")
			productProxy.ListProducts(c.Writer, c.Request, token)
		})
		protected.GET("/products/:id", func(c *gin.Context) {
			token := c.GetHeader("Authorization")
			token = strings.TrimPrefix(token, "Bearer ")
			// Append id to query for proxy
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			productProxy.GetProduct(c.Writer, c.Request, token)
		})
		protected.POST("/products", func(c *gin.Context) {
			token := c.GetHeader("Authorization")
			token = strings.TrimPrefix(token, "Bearer ")
			productProxy.CreateProduct(c.Writer, c.Request, token)
		})
		protected.PUT("/products/:id", func(c *gin.Context) {
			token := c.GetHeader("Authorization")
			token = strings.TrimPrefix(token, "Bearer ")
			productProxy.UpdateProduct(c.Writer, c.Request, token)
		})
		protected.DELETE("/products/:id", func(c *gin.Context) {
			token := c.GetHeader("Authorization")
			token = strings.TrimPrefix(token, "Bearer ")
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			productProxy.DeleteProduct(c.Writer, c.Request, token)
		})
	}

	address := fmt.Sprintf(":%d", cfg.GRPC.Port)
	srv := &http.Server{
		Addr:    address,
		Handler: router,
	}

	serveErr := make(chan error, 1)
	go func() {
		log.Info("gateway HTTP server starting", zap.String("address", srv.Addr))
		serveErr <- srv.ListenAndServe()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("gateway shutdown error", zap.Error(err))
		return err
	}
	log.Info("gateway stopped")
	return nil
}

func validateJWTConfig(secret, issuer string) error {
	if strings.TrimSpace(secret) == "" {
		return errors.New("jwt secret is required")
	}
	if strings.TrimSpace(issuer) == "" {
		return errors.New("jwt issuer is required")
	}
	return nil
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func jwtMiddleware(tokens *commonjwt.Manager, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			return
		}
		claims, err := tokens.Verify(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set("subject", claims.RegisteredClaims.Subject)
		c.Set("role", claims.Role)
		c.Set("scope", claims.Scope)
		c.Next()
	}
}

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
	"talabat/gateway/internal/proxy"
	gatewaylogger "talabat/gateway/logger"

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

	// Base port for services (each service runs on 9001+)
	basePort := 9001
	svcAddr := func(offset int) string {
		return fmt.Sprintf("127.0.0.1:%d", basePort+offset)
	}

	// Initialize gRPC proxies to all services
	proxies := map[string]any{}
	closeAll := func() {}

	// Product
	productProxy, err := proxy.NewProductProxy(svcAddr(0))
	if err != nil {
		return fmt.Errorf("init product proxy: %w", err)
	}
	proxies["product"] = productProxy

	// Customer
	customerProxy, err := proxy.NewCustomerProxy(svcAddr(1))
	if err != nil {
		return fmt.Errorf("init customer proxy: %w", err)
	}
	proxies["customer"] = customerProxy

	// Employee
	employeeProxy, err := proxy.NewEmployeeProxy(svcAddr(3))
	if err != nil {
		return fmt.Errorf("init employee proxy: %w", err)
	}
	proxies["employee"] = employeeProxy

	// Department
	departmentProxy, err := proxy.NewDepartmentProxy(svcAddr(4))
	if err != nil {
		return fmt.Errorf("init department proxy: %w", err)
	}
	proxies["department"] = departmentProxy

	// CRM
	crmProxy, err := proxy.NewCRMProxy(svcAddr(5))
	if err != nil {
		return fmt.Errorf("init crm proxy: %w", err)
	}
	proxies["crm"] = crmProxy

	// HR
	hrProxy, err := proxy.NewHRProxy(svcAddr(6))
	if err != nil {
		return fmt.Errorf("init hr proxy: %w", err)
	}
	proxies["hr"] = hrProxy

	// Content
	contentProxy, err := proxy.NewContentProxy(svcAddr(7))
	if err != nil {
		return fmt.Errorf("init content proxy: %w", err)
	}
	proxies["content"] = contentProxy

	// Admin
	adminProxy, err := proxy.NewAdminProxy(svcAddr(8))
	if err != nil {
		return fmt.Errorf("init admin proxy: %w", err)
	}
	proxies["admin"] = adminProxy

	// Inventory
	inventoryProxy, err := proxy.NewInventoryProxy(svcAddr(9))
	if err != nil {
		return fmt.Errorf("init inventory proxy: %w", err)
	}
	proxies["inventory"] = inventoryProxy

	// Payment
	paymentProxy, err := proxy.NewPaymentProxy(svcAddr(10))
	if err != nil {
		return fmt.Errorf("init payment proxy: %w", err)
	}
	proxies["payment"] = paymentProxy

	// Accountant
	accountantProxy, err := proxy.NewAccountantProxy(svcAddr(11))
	if err != nil {
		return fmt.Errorf("init accountant proxy: %w", err)
	}
	proxies["accountant"] = accountantProxy

	// Analysis
	analysisProxy, err := proxy.NewAnalysisProxy(svcAddr(12))
	if err != nil {
		return fmt.Errorf("init analysis proxy: %w", err)
	}
	proxies["analysis"] = analysisProxy

	// Upload
	uploadProxy, err := proxy.NewUploadProxy(svcAddr(13))
	if err != nil {
		return fmt.Errorf("init upload proxy: %w", err)
	}
	proxies["upload"] = uploadProxy

	// Auth
	authProxy, err := proxy.NewAuthProxy(svcAddr(14))
	if err != nil {
		return fmt.Errorf("init auth proxy: %w", err)
	}
	proxies["auth"] = authProxy

	defer func() {
		closeAll()
		_ = productProxy.Close()
		_ = customerProxy.Close()
		_ = employeeProxy.Close()
		_ = departmentProxy.Close()
		_ = crmProxy.Close()
		_ = hrProxy.Close()
		_ = contentProxy.Close()
		_ = adminProxy.Close()
		_ = inventoryProxy.Close()
		_ = paymentProxy.Close()
		_ = accountantProxy.Close()
		_ = analysisProxy.Close()
		_ = uploadProxy.Close()
		_ = authProxy.Close()
	}()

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

		tokenFrom := func(c *gin.Context) string {
			return strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		}

		// Product routes
		protected.GET("/products", func(c *gin.Context) {
			productProxy.ListProducts(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/products/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			productProxy.GetProduct(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/products", func(c *gin.Context) {
			productProxy.CreateProduct(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/products/:id", func(c *gin.Context) {
			productProxy.UpdateProduct(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/products/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			productProxy.DeleteProduct(c.Writer, c.Request, tokenFrom(c))
		})

		// Customer routes
		protected.GET("/customers", func(c *gin.Context) {
			customerProxy.ListCustomers(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/customers/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			customerProxy.GetCustomer(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/customers", func(c *gin.Context) {
			customerProxy.CreateCustomer(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/customers/:id", func(c *gin.Context) {
			customerProxy.UpdateCustomer(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/customers/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			customerProxy.DeleteCustomer(c.Writer, c.Request, tokenFrom(c))
		})

		// Employee routes
		protected.GET("/employees", func(c *gin.Context) {
			employeeProxy.ListEmployees(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/employees/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			employeeProxy.GetEmployee(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/employees", func(c *gin.Context) {
			employeeProxy.CreateEmployee(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/employees/:id", func(c *gin.Context) {
			employeeProxy.UpdateEmployee(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/employees/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			employeeProxy.DeleteEmployee(c.Writer, c.Request, tokenFrom(c))
		})

		// Department routes
		protected.GET("/departments", func(c *gin.Context) {
			departmentProxy.ListDepartments(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/departments/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			departmentProxy.GetDepartment(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/departments", func(c *gin.Context) {
			departmentProxy.CreateDepartment(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/departments/:id", func(c *gin.Context) {
			departmentProxy.UpdateDepartment(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/departments/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			departmentProxy.DeleteDepartment(c.Writer, c.Request, tokenFrom(c))
		})

		// CRM routes
		protected.GET("/leads", func(c *gin.Context) {
			crmProxy.ListLeads(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/leads/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			crmProxy.GetLead(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/leads", func(c *gin.Context) {
			crmProxy.CreateLead(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/leads/:id", func(c *gin.Context) {
			crmProxy.UpdateLead(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/leads/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			crmProxy.DeleteLead(c.Writer, c.Request, tokenFrom(c))
		})

		// HR routes
		protected.GET("/leave-requests", func(c *gin.Context) {
			hrProxy.ListLeaveRequests(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/leave-requests/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			hrProxy.GetLeaveRequest(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/leave-requests", func(c *gin.Context) {
			hrProxy.CreateLeaveRequest(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/leave-requests/:id", func(c *gin.Context) {
			hrProxy.UpdateLeaveRequest(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/leave-requests/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			hrProxy.DeleteLeaveRequest(c.Writer, c.Request, tokenFrom(c))
		})

		// Content routes
		protected.GET("/contents", func(c *gin.Context) {
			contentProxy.ListContents(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/contents/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			contentProxy.GetContent(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/contents", func(c *gin.Context) {
			contentProxy.CreateContent(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/contents/:id", func(c *gin.Context) {
			contentProxy.UpdateContent(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/contents/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			contentProxy.DeleteContent(c.Writer, c.Request, tokenFrom(c))
		})

		// Admin routes
		protected.GET("/admins", func(c *gin.Context) {
			adminProxy.ListAdmins(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/admins/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			adminProxy.GetAdmin(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/admins", func(c *gin.Context) {
			adminProxy.CreateAdmin(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/admins/:id", func(c *gin.Context) {
			adminProxy.UpdateAdmin(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/admins/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			adminProxy.DeleteAdmin(c.Writer, c.Request, tokenFrom(c))
		})

		// Inventory routes
		protected.GET("/inventory-items", func(c *gin.Context) {
			inventoryProxy.ListItems(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/inventory-items/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			inventoryProxy.GetItem(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/inventory-items", func(c *gin.Context) {
			inventoryProxy.CreateItem(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/inventory-items/:id", func(c *gin.Context) {
			inventoryProxy.UpdateItem(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/inventory-items/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			inventoryProxy.DeleteItem(c.Writer, c.Request, tokenFrom(c))
		})

		// Payment routes
		protected.GET("/payment-attempts", func(c *gin.Context) {
			paymentProxy.ListPaymentAttempts(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/payment-attempts/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			paymentProxy.GetPaymentAttempt(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/payment-attempts", func(c *gin.Context) {
			paymentProxy.CreatePaymentAttempt(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/payment-attempts/:id", func(c *gin.Context) {
			paymentProxy.UpdatePaymentAttempt(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/payment-attempts/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			paymentProxy.DeletePaymentAttempt(c.Writer, c.Request, tokenFrom(c))
		})

		// Accountant routes
		protected.GET("/invoices", func(c *gin.Context) {
			accountantProxy.ListInvoices(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/invoices/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			accountantProxy.GetInvoice(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/invoices", func(c *gin.Context) {
			accountantProxy.CreateInvoice(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/invoices/:id", func(c *gin.Context) {
			accountantProxy.UpdateInvoice(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/invoices/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			accountantProxy.DeleteInvoice(c.Writer, c.Request, tokenFrom(c))
		})

		// Analysis routes
		protected.GET("/dashboards", func(c *gin.Context) {
			analysisProxy.ListDashboards(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/dashboards/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			analysisProxy.GetDashboard(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/dashboards", func(c *gin.Context) {
			analysisProxy.CreateDashboard(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/dashboards/:id", func(c *gin.Context) {
			analysisProxy.UpdateDashboard(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/dashboards/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			analysisProxy.DeleteDashboard(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/summary", func(c *gin.Context) {
			analysisProxy.GetSummary(c.Writer, c.Request, tokenFrom(c))
		})

		// Upload routes
		protected.GET("/files", func(c *gin.Context) {
			uploadProxy.ListFiles(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/files/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			uploadProxy.GetFile(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/files/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			uploadProxy.DeleteFile(c.Writer, c.Request, tokenFrom(c))
		})

		// Auth routes
		protected.GET("/users", func(c *gin.Context) {
			authProxy.ListUsers(c.Writer, c.Request, tokenFrom(c))
		})
		protected.GET("/users/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			authProxy.GetUser(c.Writer, c.Request, tokenFrom(c))
		})
		protected.POST("/users", func(c *gin.Context) {
			authProxy.CreateUser(c.Writer, c.Request, tokenFrom(c))
		})
		protected.PUT("/users/:id", func(c *gin.Context) {
			authProxy.UpdateUser(c.Writer, c.Request, tokenFrom(c))
		})
		protected.DELETE("/users/:id", func(c *gin.Context) {
			c.Request.URL.RawQuery = "id=" + c.Param("id")
			authProxy.DeleteUser(c.Writer, c.Request, tokenFrom(c))
		})
	}

	_ = proxies
	_ = closeAll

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

func jwtMiddleware(tokens *commonjwt.Manager, _ *zap.Logger) gin.HandlerFunc {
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

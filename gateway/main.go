package main

import (
	"context"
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
	productv1 "talabat/services/product/api/v1/gen/go"
	customerv1 "talabat/services/customer/api/v1/gen/go"
	employeev1 "talabat/services/employee/api/v1/gen/go"
	crmv1 "talabat/services/crm/api/v1/gen/go"
	departmentv1 "talabat/services/department/api/v1/gen/go"
	hrv1 "talabat/services/hr/api/v1/gen/go"
	contentv1 "talabat/services/content/api/v1/gen/go"
	adminv1 "talabat/services/admin/api/v1/gen/go"
	inventoryv1 "talabat/services/inventory/api/v1/gen/go"
	paymentv1 "talabat/services/payment/api/v1/gen/go"
	accountantv1 "talabat/services/accountant/api/v1/gen/go"
	analysisv1 "talabat/services/analysis/api/v1/gen/go"
	uploadv1 "talabat/services/upload/api/v1/gen/go"
	authv1 "talabat/services/auth/api/v1/gen/go"

	product "talabat/gateway/internal/proxy"
	customer "talabat/gateway/internal/proxy"
	employee "talabat/gateway/internal/proxy"
	department "talabat/gateway/internal/proxy"
	crm "talabat/gateway/internal/proxy"
	hr "talabat/gateway/internal/proxy"
	content "talabat/gateway/internal/proxy"
	admin "talabat/gateway/internal/proxy"
	inventory "talabat/gateway/internal/proxy"
	payment "talabat/gateway/internal/proxy"
	accountant "talabat/gateway/internal/proxy"
	analysis "talabat/gateway/internal/proxy"
	upload "talabat/gateway/internal/proxy"
	auth "talabat/gateway/internal/proxy"

	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"google.golang.org/grpc"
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

	// Base port for services (each service runs on 9001+)
	basePort := 9001

	svcAddr := func(offset int) string {
		return fmt.Sprintf("127.0.0.1:%d", basePort+offset)
	}

	// Initialize gRPC proxies to all services
	productProxy, err := product.NewProductProxy(svcAddr(0))
	if err != nil {
		return fmt.Errorf("init product proxy: %w", err)
	}
	customerProxy, err := customer.NewCustomerProxy(svcAddr(1))
	if err != nil {
		return fmt.Errorf("init customer proxy: %w", err)
	}
	employeeProxy, err := employee.NewEmployeeProxy(svcAddr(3))
	if err != nil {
		return fmt.Errorf("init employee proxy: %w", err)
	}
	departmentProxy, err := department.NewDepartmentProxy(svcAddr(4))
	if err != nil {
		return fmt.Errorf("init department proxy: %w", err)
	}
	crmProxy, err := crm.NewCRMProxy(svcAddr(5))
	if err != nil {
		return fmt.Errorf("init crm proxy: %w", err)
	}
	hrProxy, err := hr.NewHRProxy(svcAddr(6))
	if err != nil {
		return fmt.Errorf("init hr proxy: %w", err)
	}
	contentProxy, err := content.NewContentProxy(svcAddr(7))
	if err != nil {
		return fmt.Errorf("init content proxy: %w", err)
	}
	adminProxy, err := admin.NewAdminProxy(svcAddr(8))
	if err != nil {
		return fmt.Errorf("init admin proxy: %w", err)
	}
	inventoryProxy, err := inventory.NewInventoryProxy(svcAddr(9))
	if err != nil {
		return fmt.Errorf("init inventory proxy: %w", err)
	}
	paymentProxy, err := payment.NewPaymentProxy(svcAddr(10))
	if err != nil {
		return fmt.Errorf("init payment proxy: %w", err)
	}
	accountantProxy, err := accountant.NewAccountantProxy(svcAddr(11))
	if err != nil {
		return fmt.Errorf("init accountant proxy: %w", err)
	}
	analysisProxy, err := analysis.NewAnalysisProxy(svcAddr(12))
	if err != nil {
		return fmt.Errorf("init analysis proxy: %w", err)
	}
	uploadProxy, err := upload.NewUploadProxy(svcAddr(13))
	if err != nil {
		return fmt.Errorf("init upload proxy: %w", err)
	}
	authProxy, err := auth.NewAuthProxy(svcAddr(14))
	if err != nil {
		return fmt.Errorf("init auth proxy: %w", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register all proxy services using adapter structs
	RegisterProductService(grpcServer, *productProxy)
	RegisterCustomerService(grpcServer, *customerProxy)
	RegisterEmployeeService(grpcServer, *employeeProxy)
	RegisterDepartmentService(grpcServer, *departmentProxy)
	RegisterCRMService(grpcServer, *crmProxy)
	RegisterHRService(grpcServer, *hrProxy)
	RegisterContentService(grpcServer, *contentProxy)
	RegisterAdminService(grpcServer, *adminProxy)
	RegisterInventoryService(grpcServer, *inventoryProxy)
	RegisterPaymentService(grpcServer, *paymentProxy)
	RegisterAccountantService(grpcServer, *accountantProxy)
	RegisterAnalysisService(grpcServer, *analysisProxy)
	RegisterUploadService(grpcServer, *uploadProxy)
	RegisterAuthService(grpcServer, *authProxy)

	// Add gRPC-Web support
	wrappedGrpc := grpcweb.WrapServer(grpcServer)

	// Create HTTP server with gRPC-Web support
	mux := http.NewServeMux()
	mux.Handle("/", wrappedGrpc)

	address := fmt.Sprintf(":%d", cfg.GRPC.Port)
	srv := &http.Server{
		Addr:    address,
		Handler: mux,
	}

	serveErr := make(chan error, 1)
	go func() {
		log.Info("gateway gRPC server starting", zap.String("address", srv.Addr))
		serveErr <- srv.ListenAndServe()
	}()

	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()

	select {
	case err := <-serveErr:
		if err != nil {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("gateway shutdown error", zap.Error(err))
		return err
	}
	log.Info("gateway stopped")
	return nil
}

func validateJWTConfig(secret, issuer string) error {
	if strings.TrimSpace(secret) == "" {
		return fmt.Errorf("jwt secret is required")
	}
	if strings.TrimSpace(issuer) == "" {
		return fmt.Errorf("jwt issuer is required")
	}
	return nil
}

// Adapter functions that wrap proxy logic and implement gRPC service interfaces

// RegisterProductService registers the product service on the gRPC server
func RegisterProductService(grpcServer *grpc.Server, productProxy product.ProductServiceImpl) {
	productService := &productAdapter{
		productProxy: productProxy,
	}
	productv1.RegisterProductServiceServer(grpcServer, productService)
}

type productAdapter struct {
	productProxy product.ProductServiceImpl
	UnimplementedProductServiceServer
}

func (a *productAdapter) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsResponse, error) {
	return a.productProxy.ListProducts(ctx, req)
}

func (a *productAdapter) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.Product, error) {
	return a.productProxy.GetProduct(ctx, req)
}

func (a *productAdapter) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.Product, error) {
	return a.productProxy.CreateProduct(ctx, req)
}

func (a *productAdapter) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.Product, error) {
	return a.productProxy.UpdateProduct(ctx, req)
}

func (a *productAdapter) DeleteProduct(ctx context.Context, req *productv1.DeleteProductRequest) (*productv1.DeleteProductResponse, error) {
	return a.productProxy.DeleteProduct(ctx, req)
}

// RegisterCustomerService registers the customer service on the gRPC server
func RegisterCustomerService(grpcServer *grpc.Server, customerProxy customer.CustomerServiceImpl) {
	customerService := &customerAdapter{
		customerProxy: customerProxy,
	}
	customerv1.RegisterCustomerServiceServer(grpcServer, customerService)
}

type customerAdapter struct {
	customerProxy customer.CustomerServiceImpl
	UnimplementedCustomerServiceServer
}

func (a *customerAdapter) ListCustomers(ctx context.Context, req *customerv1.ListCustomersRequest) (*customerv1.ListCustomersResponse, error) {
	return a.customerProxy.ListCustomers(ctx, req)
}

func (a *customerAdapter) GetCustomer(ctx context.Context, req *customerv1.GetCustomerRequest) (*customerv1.Customer, error) {
	return a.customerProxy.GetCustomer(ctx, req)
}

func (a *customerAdapter) CreateCustomer(ctx context.Context, req *customerv1.CreateCustomerRequest) (*customerv1.Customer, error) {
	return a.customerProxy.CreateCustomer(ctx, req)
}

func (a *customerAdapter) UpdateCustomer(ctx context.Context, req *customerv1.UpdateCustomerRequest) (*customerv1.Customer, error) {
	return a.customerProxy.UpdateCustomer(ctx, req)
}

func (a *customerAdapter) DeleteCustomer(ctx context.Context, req *customerv1.DeleteCustomerRequest) (*customerv1.DeleteCustomerResponse, error) {
	return a.customerProxy.DeleteCustomer(ctx, req)
}

// RegisterEmployeeService registers the employee service on the gRPC server
func RegisterEmployeeService(grpcServer *grpc.Server, employeeProxy employee.EmployeeServiceImpl) {
	employeeService := &employeeAdapter{
		employeeProxy: employeeProxy,
	}
	employeev1.RegisterEmployeeServiceServer(grpcServer, employeeService)
}

type employeeAdapter struct {
	employeeProxy employee.EmployeeServiceImpl
	UnimplementedEmployeeServiceServer
}

func (a *employeeAdapter) ListEmployees(ctx context.Context, req *employeev1.ListEmployeesRequest) (*employeev1.ListEmployeesResponse, error) {
	return a.employeeProxy.ListEmployees(ctx, req)
}

func (a *employeeAdapter) GetEmployee(ctx context.Context, req *employeev1.GetEmployeeRequest) (*employeev1.Employee, error) {
	return a.employeeProxy.GetEmployee(ctx, req)
}

func (a *employeeAdapter) CreateEmployee(ctx context.Context, req *employeev1.CreateEmployeeRequest) (*employeev1.Employee, error) {
	return a.employeeProxy.CreateEmployee(ctx, req)
}

func (a *employeeAdapter) UpdateEmployee(ctx context.Context, req *employeev1.UpdateEmployeeRequest) (*employeev1.Employee, error) {
	return a.employeeProxy.UpdateEmployee(ctx, req)
}

func (a *employeeAdapter) DeleteEmployee(ctx context.Context, req *employeev1.DeleteEmployeeRequest) (*employeev1.DeleteEmployeeResponse, error) {
	return a.employeeProxy.DeleteEmployee(ctx, req)
}

// RegisterDepartmentService registers the department service on the gRPC server
func RegisterDepartmentService(grpcServer *grpc.Server, departmentProxy department.DepartmentServiceImpl) {
	departmentService := &departmentAdapter{
		departmentProxy: departmentProxy,
	}
	departmentv1.RegisterDepartmentServiceServer(grpcServer, departmentService)
}

type departmentAdapter struct {
	departmentProxy department.DepartmentServiceImpl
	UnimplementedDepartmentServiceServer
}

func (a *departmentAdapter) ListDepartments(ctx context.Context, req *departmentv1.ListDepartmentsRequest) (*departmentv1.ListDepartmentsResponse, error) {
	return a.departmentProxy.ListDepartments(ctx, req)
}

func (a *departmentAdapter) GetDepartment(ctx context.Context, req *departmentv1.GetDepartmentRequest) (*departmentv1.Department, error) {
	return a.departmentProxy.GetDepartment(ctx, req)
}

func (a *departmentAdapter) CreateDepartment(ctx context.Context, req *departmentv1.CreateDepartmentRequest) (*departmentv1.Department, error) {
	return a.departmentProxy.CreateDepartment(ctx, req)
}

func (a *departmentAdapter) UpdateDepartment(ctx context.Context, req *departmentv1.UpdateDepartmentRequest) (*departmentv1.Department, error) {
	return a.departmentProxy.UpdateDepartment(ctx, req)
}

func (a *departmentAdapter) DeleteDepartment(ctx context.Context, req *departmentv1.DeleteDepartmentRequest) (*departmentv1.DeleteDepartmentResponse, error) {
	return a.departmentProxy.DeleteDepartment(ctx, req)
}

// RegisterCRMService registers the CRM service on the gRPC server
func RegisterCRMService(grpcServer *grpc.Server, crmProxy crm.CRMServiceImpl) {
	crmService := &crmAdapter{
		crmProxy: crmProxy,
	}
	crmv1.RegisterCRMServiceServer(grpcServer, crmService)
}

type crmAdapter struct {
	crmProxy crm.CRMServiceImpl
	UnimplementedCRMServiceServer
}

func (a *crmAdapter) ListLeads(ctx context.Context, req *crmv1.ListLeadsRequest) (*crmv1.ListLeadsResponse, error) {
	return a.crmProxy.ListLeads(ctx, req)
}

func (a *crmAdapter) GetLead(ctx context.Context, req *crmv1.GetLeadRequest) (*crmv1.Lead, error) {
	return a.crmProxy.GetLead(ctx, req)
}

func (a *crmAdapter) CreateLead(ctx context.Context, req *crmv1.CreateLeadRequest) (*crmv1.Lead, error) {
	return a.crmProxy.CreateLead(ctx, req)
}

func (a *crmAdapter) UpdateLead(ctx context.Context, req *crmv1.UpdateLeadRequest) (*crmv1.Lead, error) {
	return a.crmProxy.UpdateLead(ctx, req)
}

func (a *crmAdapter) DeleteLead(ctx context.Context, req *crmv1.DeleteLeadRequest) (*crmv1.DeleteLeadResponse, error) {
	return a.crmProxy.DeleteLead(ctx, req)
}

// RegisterHRService registers the HR service on the gRPC server
func RegisterHRService(grpcServer *grpc.Server, hrProxy hr.HRServiceImpl) {
	hrService := &hrAdapter{
		hrProxy: hrProxy,
	}
	hrv1.RegisterHRServiceServer(grpcServer, hrService)
}

type hrAdapter struct {
	hrProxy hr.HRServiceImpl
	UnimplementedHRServiceServer
}

func (a *hrAdapter) ListLeaveRequests(ctx context.Context, req *hrv1.ListLeaveRequestsRequest) (*hrv1.ListLeaveRequestsResponse, error) {
	return a.hrProxy.ListLeaveRequests(ctx, req)
}

func (a *hrAdapter) GetLeaveRequest(ctx context.Context, req *hrv1.GetLeaveRequestRequest) (*hrv1.LeaveRequest, error) {
	return a.hrProxy.GetLeaveRequest(ctx, req)
}

func (a *hrAdapter) CreateLeaveRequest(ctx context.Context, req *hrv1.CreateLeaveRequestRequest) (*hrv1.LeaveRequest, error) {
	return a.hrProxy.CreateLeaveRequest(ctx, req)
}

func (a *hrAdapter) UpdateLeaveRequest(ctx context.Context, req *hrv1.UpdateLeaveRequestRequest) (*hrv1.LeaveRequest, error) {
	return a.hrProxy.UpdateLeaveRequest(ctx, req)
}

func (a *hrAdapter) DeleteLeaveRequest(ctx context.Context, req *hrv1.DeleteLeaveRequestRequest) (*hrv1.DeleteLeaveRequestResponse, error) {
	return a.hrProxy.DeleteLeaveRequest(ctx, req)
}

// RegisterContentService registers the content service on the gRPC server
func RegisterContentService(grpcServer *grpc.Server, contentProxy content.ContentServiceImpl) {
	contentService := &contentAdapter{
		contentProxy: contentProxy,
	}
	contentv1.RegisterContentServiceServer(grpcServer, contentService)
}

type contentAdapter struct {
	contentProxy content.ContentServiceImpl
	UnimplementedContentServiceServer
}

func (a *contentAdapter) ListContents(ctx context.Context, req *contentv1.ListContentsRequest) (*contentv1.ListContentsResponse, error) {
	return a.contentProxy.ListContents(ctx, req)
}

func (a *contentAdapter) GetContent(ctx context.Context, req *contentv1.GetContentRequest) (*contentv1.Content, error) {
	return a.contentProxy.GetContent(ctx, req)
}

func (a *contentAdapter) CreateContent(ctx context.Context, req *contentv1.CreateContentRequest) (*contentv1.Content, error) {
	return a.contentProxy.CreateContent(ctx, req)
}

func (a *contentAdapter) UpdateContent(ctx context.Context, req *contentv1.UpdateContentRequest) (*contentv1.Content, error) {
	return a.contentProxy.UpdateContent(ctx, req)
}

func (a *contentAdapter) DeleteContent(ctx context.Context, req *contentv1.DeleteContentRequest) (*contentv1.DeleteContentResponse, error) {
	return a.contentProxy.DeleteContent(ctx, req)
}

// RegisterAdminService registers the admin service on the gRPC server
func RegisterAdminService(grpcServer *grpc.Server, adminProxy admin.AdminServiceImpl) {
	adminService := &adminAdapter{
		adminProxy: adminProxy,
	}
	adminv1.RegisterAdminServiceServer(grpcServer, adminService)
}

type adminAdapter struct {
	adminProxy admin.AdminServiceImpl
	UnimplementedAdminServiceServer
}

func (a *adminAdapter) ListAdmins(ctx context.Context, req *adminv1.ListAdminsRequest) (*adminv1.ListAdminsResponse, error) {
	return a.adminProxy.ListAdmins(ctx, req)
}

func (a *adminAdapter) GetAdmin(ctx context.Context, req *adminv1.GetAdminRequest) (*adminv1.Admin, error) {
	return a.adminProxy.GetAdmin(ctx, req)
}

func (a *adminAdapter) CreateAdmin(ctx context.Context, req *adminv1.CreateAdminRequest) (*adminv1.Admin, error) {
	return a.adminProxy.CreateAdmin(ctx, req)
}

func (a *adminAdapter) UpdateAdmin(ctx context.Context, req *adminv1.UpdateAdminRequest) (*adminv1.Admin, error) {
	return a.adminProxy.UpdateAdmin(ctx, req)
}

func (a *adminAdapter) DeleteAdmin(ctx context.Context, req *adminv1.DeleteAdminRequest) (*adminv1.DeleteAdminResponse, error) {
	return a.adminProxy.DeleteAdmin(ctx, req)
}

// RegisterInventoryService registers the inventory service on the gRPC server
func RegisterInventoryService(grpcServer *grpc.Server, inventoryProxy inventory.InventoryServiceImpl) {
	inventoryService := &inventoryAdapter{
		inventoryProxy: inventoryProxy,
	}
	inventoryv1.RegisterInventoryServiceServer(grpcServer, inventoryService)
}

type inventoryAdapter struct {
	inventoryProxy inventory.InventoryServiceImpl
	UnimplementedInventoryServiceServer
}

func (a *inventoryAdapter) ListItems(ctx context.Context, req *inventoryv1.ListItemsRequest) (*inventoryv1.ListItemsResponse, error) {
	return a.inventoryProxy.ListItems(ctx, req)
}

func (a *inventoryAdapter) GetItem(ctx context.Context, req *inventoryv1.GetItemRequest) (*inventoryv1.Item, error) {
	return a.inventoryProxy.GetItem(ctx, req)
}

func (a *inventoryAdapter) CreateItem(ctx context.Context, req *inventoryv1.CreateItemRequest) (*inventoryv1.Item, error) {
	return a.inventoryProxy.CreateItem(ctx, req)
}

func (a *inventoryAdapter) UpdateItem(ctx context.Context, req *inventoryv1.UpdateItemRequest) (*inventoryv1.Item, error) {
	return a.inventoryProxy.UpdateItem(ctx, req)
}

func (a *inventoryAdapter) DeleteItem(ctx context.Context, req *inventoryv1.DeleteItemRequest) (*inventoryv1.DeleteItemResponse, error) {
	return a.inventoryProxy.DeleteItem(ctx, req)
}

// RegisterPaymentService registers the payment service on the gRPC server
func RegisterPaymentService(grpcServer *grpc.Server, paymentProxy payment.PaymentServiceImpl) {
	paymentService := &paymentAdapter{
		paymentProxy: paymentProxy,
	}
	paymentv1.RegisterPaymentServiceServer(grpcServer, paymentService)
}

type paymentAdapter struct {
	paymentProxy payment.PaymentServiceImpl
	UnimplementedPaymentServiceServer
}

func (a *paymentAdapter) ListPaymentAttempts(ctx context.Context, req *paymentv1.ListPaymentAttemptsRequest) (*paymentv1.ListPaymentAttemptsResponse, error) {
	return a.paymentProxy.ListPaymentAttempts(ctx, req)
}

func (a *paymentAdapter) GetPaymentAttempt(ctx context.Context, req *paymentv1.GetPaymentAttemptRequest) (*paymentv1.PaymentAttempt, error) {
	return a.paymentProxy.GetPaymentAttempt(ctx, req)
}

func (a *paymentAdapter) CreatePaymentAttempt(ctx context.Context, req *paymentv1.CreatePaymentAttemptRequest) (*paymentv1.PaymentAttempt, error) {
	return a.paymentProxy.CreatePaymentAttempt(ctx, req)
}

func (a *paymentAdapter) UpdatePaymentAttempt(ctx context.Context, req *paymentv1.UpdatePaymentAttemptRequest) (*paymentv1.PaymentAttempt, error) {
	return a.paymentProxy.UpdatePaymentAttempt(ctx, req)
}

func (a *paymentAdapter) DeletePaymentAttempt(ctx context.Context, req *paymentv1.DeletePaymentAttemptRequest) (*paymentv1.DeletePaymentAttemptResponse, error) {
	return a.paymentProxy.DeletePaymentAttempt(ctx, req)
}

// RegisterAccountantService registers the accountant service on the gRPC server
func RegisterAccountantService(grpcServer *grpc.Server, accountantProxy accountant.AccountantServiceImpl) {
	accountantService := &accountantAdapter{
		accountantProxy: accountantProxy,
	}
	accountantv1.RegisterAccountantServiceServer(grpcServer, accountantService)
}

type accountantAdapter struct {
	accountantProxy accountant.AccountantServiceImpl
	UnimplementedAccountantServiceServer
}

func (a *accountantAdapter) ListInvoices(ctx context.Context, req *accountantv1.ListInvoicesRequest) (*accountantv1.ListInvoicesResponse, error) {
	return a.accountantProxy.ListInvoices(ctx, req)
}

func (a *accountantAdapter) GetInvoice(ctx context.Context, req *accountantv1.GetInvoiceRequest) (*accountantv1.Invoice, error) {
	return a.accountantProxy.GetInvoice(ctx, req)
}

func (a *accountantAdapter) CreateInvoice(ctx context.Context, req *accountantv1.CreateInvoiceRequest) (*accountantv1.Invoice, error) {
	return a.accountantProxy.CreateInvoice(ctx, req)
}

func (a *accountantAdapter) UpdateInvoice(ctx context.Context, req *accountantv1.UpdateInvoiceRequest) (*accountantv1.Invoice, error) {
	return a.accountantProxy.UpdateInvoice(ctx, req)
}

func (a *accountantAdapter) DeleteInvoice(ctx context.Context, req *accountantv1.DeleteInvoiceRequest) (*accountantv1.DeleteInvoiceResponse, error) {
	return a.accountantProxy.DeleteInvoice(ctx, req)
}

// RegisterAnalysisService registers the analysis service on the gRPC server
func RegisterAnalysisService(grpcServer *grpc.Server, analysisProxy analysis.AnalysisServiceImpl) {
	analysisService := &analysisAdapter{
		analysisProxy: analysisProxy,
	}
	analysisv1.RegisterAnalysisServiceServer(grpcServer, analysisService)
}

type analysisAdapter struct {
	analysisProxy analysis.AnalysisServiceImpl
	UnimplementedAnalysisServiceServer
}

func (a *analysisAdapter) ListDashboards(ctx context.Context, req *analysisv1.ListDashboardsRequest) (*analysisv1.ListDashboardsResponse, error) {
	return a.analysisProxy.ListDashboards(ctx, req)
}

func (a *analysisAdapter) GetDashboard(ctx context.Context, req *analysisv1.GetDashboardRequest) (*analysisv1.Dashboard, error) {
	return a.analysisProxy.GetDashboard(ctx, req)
}

func (a *analysisAdapter) CreateDashboard(ctx context.Context, req *analysisv1.CreateDashboardRequest) (*analysisv1.Dashboard, error) {
	return a.analysisProxy.CreateDashboard(ctx, req)
}

func (a *analysisAdapter) UpdateDashboard(ctx context.Context, req *analysisv1.UpdateDashboardRequest) (*analysisv1.Dashboard, error) {
	return a.analysisProxy.UpdateDashboard(ctx, req)
}

func (a *analysisAdapter) DeleteDashboard(ctx context.Context, req *analysisv1.DeleteDashboardRequest) (*analysisv1.DeleteDashboardResponse, error) {
	return a.analysisProxy.DeleteDashboard(ctx, req)
}

// RegisterUploadService registers the upload service on the gRPC server
func RegisterUploadService(grpcServer *grpc.Server, uploadProxy upload.UploadServiceImpl) {
	uploadService := &uploadAdapter{
		uploadProxy: uploadProxy,
	}
	uploadv1.RegisterUploadServiceServer(grpcServer, uploadService)
}

type uploadAdapter struct {
	uploadProxy upload.UploadServiceImpl
	UnimplementedUploadServiceServer
}

func (a *uploadAdapter) ListFiles(ctx context.Context, req *uploadv1.ListFilesRequest) (*uploadv1.ListFilesResponse, error) {
	return a.uploadProxy.ListFiles(ctx, req)
}

func (a *uploadAdapter) GetFile(ctx context.Context, req *uploadv1.GetFileRequest) (*uploadv1.UploadedFile, error) {
	return a.uploadProxy.GetFile(ctx, req)
}

func (a *uploadAdapter) DeleteFile(ctx context.Context, req *uploadv1.DeleteFileRequest) (*uploadv1.DeleteFileResponse, error) {
	return a.uploadProxy.DeleteFile(ctx, req)
}

// RegisterAuthService registers the auth service on the gRPC server
func RegisterAuthService(grpcServer *grpc.Server, authProxy auth.AuthServiceImpl) {
	authService := &authAdapter{
		authProxy: authProxy,
	}
	authv1.RegisterAuthServiceServer(grpcServer, authService)
}

type authAdapter struct {
	authProxy auth.AuthServiceImpl
	UnimplementedAuthServiceServer
}

func (a *authAdapter) ListUsers(ctx context.Context, req *authv1.ListUsersRequest) (*authv1.ListUsersResponse, error) {
	return a.authProxy.ListUsers(ctx, req)
}

func (a *authAdapter) GetUser(ctx context.Context, req *authv1.GetUserRequest) (*authv1.User, error) {
	return a.authProxy.GetUser(ctx, req)
}

func (a *authAdapter) CreateUser(ctx context.Context, req *authv1.CreateUserRequest) (*authv1.User, error) {
	return a.authProxy.CreateUser(ctx, req)
}

func (a *authAdapter) UpdateUser(ctx context.Context, req *authv1.UpdateUserRequest) (*authv1.User, error) {
	return a.authProxy.UpdateUser(ctx, req)
}

func (a *authAdapter) DeleteUser(ctx context.Context, req *authv1.DeleteUserRequest) (*authv1.DeleteUserResponse, error) {
	return a.authProxy.DeleteUser(ctx, req)
}
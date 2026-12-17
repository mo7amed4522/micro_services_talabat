package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	customerv1 "talabat/services/customer/api/v1/gen/go"
)

// CustomerServiceImpl implements the talabat.customer.v1.CustomerService server interface.
type CustomerServiceImpl struct {
	unimplemented customerv1.UnimplementedCustomerServiceServer
	client          customerv1.CustomerServiceClient
	conn              *grpc.ClientConn
}

// NewCustomerProxy creates a new CustomerProxy and returns a CustomerServiceImpl.
func NewCustomerProxy(addr string) (*CustomerServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &CustomerServiceImpl{
		unimplemented: customerv1.UnimplementedCustomerServiceServer{},
		client:        customerv1.NewCustomerServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *CustomerServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListCustomers implements the CustomerService.ListCustomers RPC.
func (p *CustomerServiceImpl) ListCustomers(ctx context.Context, req *customerv1.ListCustomersRequest) (*customerv1.ListCustomersResponse, error) {
	resp, err := p.client.ListCustomers(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetCustomer implements the CustomerService.GetCustomer RPC.
func (p *CustomerServiceImpl) GetCustomer(ctx context.Context, req *customerv1.GetCustomerRequest) (*customerv1.Customer, error) {
	resp, err := p.client.GetCustomer(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateCustomer implements the CustomerService.CreateCustomer RPC.
func (p *CustomerServiceImpl) CreateCustomer(ctx context.Context, req *customerv1.CreateCustomerRequest) (*customerv1.Customer, error) {
	resp, err := p.client.CreateCustomer(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateCustomer implements the CustomerService.UpdateCustomer RPC.
func (p *CustomerServiceImpl) UpdateCustomer(ctx context.Context, req *customerv1.UpdateCustomerRequest) (*customerv1.Customer, error) {
	resp, err := p.client.UpdateCustomer(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteCustomer implements the CustomerService.DeleteCustomer RPC.
func (p *CustomerServiceImpl) DeleteCustomer(ctx context.Context, req *customerv1.DeleteCustomerRequest) (*customerv1.DeleteCustomerResponse, error) {
	resp, err := p.client.DeleteCustomer(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
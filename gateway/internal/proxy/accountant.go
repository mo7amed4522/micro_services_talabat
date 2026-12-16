package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	accountantv1 "talabat/services/accountant/api/v1/gen/go"
)

// AccountantServiceImpl implements the talabat.accountant.v1.AccountantService server interface.
type AccountantServiceImpl struct {
	unimplemented accountantv1.UnimplementedAccountantServiceServer
	client          accountantv1.AccountantServiceClient
	conn              *grpc.ClientConn
}

// NewAccountantProxy creates a new AccountantProxy and returns a AccountantServiceImpl.
func NewAccountantProxy(addr string) (*AccountantServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &AccountantServiceImpl{
		unimplemented: accountantv1.UnimplementedAccountantServiceServer{},
		client:        accountantv1.NewAccountantServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *AccountantServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListInvoices implements the AccountantService.ListInvoices RPC.
func (p *AccountantServiceImpl) ListInvoices(ctx context.Context, req *accountantv1.ListInvoicesRequest) (*accountantv1.ListInvoicesResponse, error) {
	resp, err := p.client.ListInvoices(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetInvoice implements the AccountantService.GetInvoice RPC.
func (p *AccountantServiceImpl) GetInvoice(ctx context.Context, req *accountantv1.GetInvoiceRequest) (*accountantv1.Invoice, error) {
	resp, err := p.client.GetInvoice(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateInvoice implements the AccountantService.CreateInvoice RPC.
func (p *AccountantServiceImpl) CreateInvoice(ctx context.Context, req *accountantv1.CreateInvoiceRequest) (*accountantv1.Invoice, error) {
	resp, err := p.client.CreateInvoice(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateInvoice implements the AccountantService.UpdateInvoice RPC.
func (p *AccountantServiceImpl) UpdateInvoice(ctx context.Context, req *accountantv1.UpdateInvoiceRequest) (*accountantv1.Invoice, error) {
	resp, err := p.client.UpdateInvoice(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteInvoice implements the AccountantService.DeleteInvoice RPC.
func (p *AccountantServiceImpl) DeleteInvoice(ctx context.Context, req *accountantv1.DeleteInvoiceRequest) (*accountantv1.DeleteInvoiceResponse, error) {
	resp, err := p.client.DeleteInvoice(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
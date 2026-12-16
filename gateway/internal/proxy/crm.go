package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	crmv1 "talabat/services/crm/api/v1/gen/go"
)

// CRMServiceImpl implements the talabat.crm.v1.CRMService server interface.
type CRMServiceImpl struct {
	unimplemented crmv1.UnimplementedCRMServiceServer
	client          crmv1.CRMServiceClient
	conn              *grpc.ClientConn
}

// NewCRMProxy creates a new CRMProxy and returns a CRMServiceImpl.
func NewCRMProxy(addr string) (*CRMServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &CRMServiceImpl{
		unimplemented: crmv1.UnimplementedCRMServiceServer{},
		client:        crmv1.NewCRMServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *CRMServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListLeads implements the CRMService.ListLeads RPC.
func (p *CRMServiceImpl) ListLeads(ctx context.Context, req *crmv1.ListLeadsRequest) (*crmv1.ListLeadsResponse, error) {
	resp, err := p.client.ListLeads(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetLead implements the CRMService.GetLead RPC.
func (p *CRMServiceImpl) GetLead(ctx context.Context, req *crmv1.GetLeadRequest) (*crmv1.Lead, error) {
	resp, err := p.client.GetLead(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateLead implements the CRMService.CreateLead RPC.
func (p *CRMServiceImpl) CreateLead(ctx context.Context, req *crmv1.CreateLeadRequest) (*crmv1.Lead, error) {
	resp, err := p.client.CreateLead(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateLead implements the CRMService.UpdateLead RPC.
func (p *CRMServiceImpl) UpdateLead(ctx context.Context, req *crmv1.UpdateLeadRequest) (*crmv1.Lead, error) {
	resp, err := p.client.UpdateLead(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteLead implements the CRMService.DeleteLead RPC.
func (p *CRMServiceImpl) DeleteLead(ctx context.Context, req *crmv1.DeleteLeadRequest) (*crmv1.DeleteLeadResponse, error) {
	resp, err := p.client.DeleteLead(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	analysisv1 "talabat/services/analysis/api/v1/gen/go"
)

// AnalysisServiceImpl implements the talabat.analysis.v1.AnalysisService server interface.
type AnalysisServiceImpl struct {
	unimplemented analysisv1.UnimplementedAnalysisServiceServer
	client          analysisv1.AnalysisServiceClient
	conn              *grpc.ClientConn
}

// NewAnalysisProxy creates a new AnalysisProxy and returns a AnalysisServiceImpl.
func NewAnalysisProxy(addr string) (*AnalysisServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &AnalysisServiceImpl{
		unimplemented: analysisv1.UnimplementedAnalysisServiceServer{},
		client:        analysisv1.NewAnalysisServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *AnalysisServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListDashboards implements the AnalysisService.ListDashboards RPC.
func (p *AnalysisServiceImpl) ListDashboards(ctx context.Context, req *analysisv1.ListDashboardsRequest) (*analysisv1.ListDashboardsResponse, error) {
	resp, err := p.client.ListDashboards(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetDashboard implements the AnalysisService.GetDashboard RPC.
func (p *AnalysisServiceImpl) GetDashboard(ctx context.Context, req *analysisv1.GetDashboardRequest) (*analysisv1.Dashboard, error) {
	resp, err := p.client.GetDashboard(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateDashboard implements the AnalysisService.CreateDashboard RPC.
func (p *AnalysisServiceImpl) CreateDashboard(ctx context.Context, req *analysisv1.CreateDashboardRequest) (*analysisv1.Dashboard, error) {
	resp, err := p.client.CreateDashboard(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateDashboard implements the AnalysisService.UpdateDashboard RPC.
func (p *AnalysisServiceImpl) UpdateDashboard(ctx context.Context, req *analysisv1.UpdateDashboardRequest) (*analysisv1.Dashboard, error) {
	resp, err := p.client.UpdateDashboard(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteDashboard implements the AnalysisService.DeleteDashboard RPC.
func (p *AnalysisServiceImpl) DeleteDashboard(ctx context.Context, req *analysisv1.DeleteDashboardRequest) (*analysisv1.DeleteDashboardResponse, error) {
	resp, err := p.client.DeleteDashboard(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
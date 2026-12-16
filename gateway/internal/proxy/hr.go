package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	hrv1 "talabat/services/hr/api/v1/gen/go"
)

// HRServiceImpl implements the talabat.hr.v1.HRService server interface.
type HRServiceImpl struct {
	unimplemented hrv1.UnimplementedHRServiceServer
	client          hrv1.HRServiceClient
	conn              *grpc.ClientConn
}

// NewHRProxy creates a new HRProxy and returns a HRServiceImpl.
func NewHRProxy(addr string) (*HRServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &HRServiceImpl{
		unimplemented: hrv1.UnimplementedHRServiceServer{},
		client:        hrv1.NewHRServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *HRServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListLeaveRequests implements the HRService.ListLeaveRequests RPC.
func (p *HRServiceImpl) ListLeaveRequests(ctx context.Context, req *hrv1.ListLeaveRequestsRequest) (*hrv1.ListLeaveRequestsResponse, error) {
	resp, err := p.client.ListLeaveRequests(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetLeaveRequest implements the HRService.GetLeaveRequest RPC.
func (p *HRServiceImpl) GetLeaveRequest(ctx context.Context, req *hrv1.GetLeaveRequestRequest) (*hrv1.LeaveRequest, error) {
	resp, err := p.client.GetLeaveRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateLeaveRequest implements the HRService.CreateLeaveRequest RPC.
func (p *HRServiceImpl) CreateLeaveRequest(ctx context.Context, req *hrv1.CreateLeaveRequestRequest) (*hrv1.LeaveRequest, error) {
	resp, err := p.client.CreateLeaveRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateLeaveRequest implements the HRService.UpdateLeaveRequest RPC.
func (p *HRServiceImpl) UpdateLeaveRequest(ctx context.Context, req *hrv1.UpdateLeaveRequestRequest) (*hrv1.LeaveRequest, error) {
	resp, err := p.client.UpdateLeaveRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteLeaveRequest implements the HRService.DeleteLeaveRequest RPC.
func (p *HRServiceImpl) DeleteLeaveRequest(ctx context.Context, req *hrv1.DeleteLeaveRequestRequest) (*hrv1.DeleteLeaveRequestResponse, error) {
	resp, err := p.client.DeleteLeaveRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
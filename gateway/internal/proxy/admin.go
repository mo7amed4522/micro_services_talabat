package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	adminv1 "talabat/services/admin/api/v1/gen/go"
)

// AdminServiceImpl implements the talabat.admin.v1.AdminService server interface.
type AdminServiceImpl struct {
	unimplemented adminv1.UnimplementedAdminServiceServer
	client          adminv1.AdminServiceClient
	conn              *grpc.ClientConn
}

// NewAdminProxy creates a new AdminProxy and returns a AdminServiceImpl.
func NewAdminProxy(addr string) (*AdminServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &AdminServiceImpl{
		unimplemented: adminv1.UnimplementedAdminServiceServer{},
		client:        adminv1.NewAdminServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *AdminServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListAdmins implements the AdminService.ListAdmins RPC.
func (p *AdminServiceImpl) ListAdmins(ctx context.Context, req *adminv1.ListAdminsRequest) (*adminv1.ListAdminsResponse, error) {
	resp, err := p.client.ListAdmins(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetAdmin implements the AdminService.GetAdmin RPC.
func (p *AdminServiceImpl) GetAdmin(ctx context.Context, req *adminv1.GetAdminRequest) (*adminv1.Admin, error) {
	resp, err := p.client.GetAdmin(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateAdmin implements the AdminService.CreateAdmin RPC.
func (p *AdminServiceImpl) CreateAdmin(ctx context.Context, req *adminv1.CreateAdminRequest) (*adminv1.Admin, error) {
	resp, err := p.client.CreateAdmin(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateAdmin implements the AdminService.UpdateAdmin RPC.
func (p *AdminServiceImpl) UpdateAdmin(ctx context.Context, req *adminv1.UpdateAdminRequest) (*adminv1.Admin, error) {
	resp, err := p.client.UpdateAdmin(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteAdmin implements the AdminService.DeleteAdmin RPC.
func (p *AdminServiceImpl) DeleteAdmin(ctx context.Context, req *adminv1.DeleteAdminRequest) (*adminv1.DeleteAdminResponse, error) {
	resp, err := p.client.DeleteAdmin(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
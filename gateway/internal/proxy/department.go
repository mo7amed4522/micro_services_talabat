package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	departmentv1 "talabat/services/department/api/v1/gen/go"
)

// DepartmentServiceImpl implements the talabat.department.v1.DepartmentService server interface.
type DepartmentServiceImpl struct {
	unimplemented departmentv1.UnimplementedDepartmentServiceServer
	client          departmentv1.DepartmentServiceClient
	conn              *grpc.ClientConn
}

// NewDepartmentProxy creates a new DepartmentProxy and returns a DepartmentServiceImpl.
func NewDepartmentProxy(addr string) (*DepartmentServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &DepartmentServiceImpl{
		unimplemented: departmentv1.UnimplementedDepartmentServiceServer{},
		client:        departmentv1.NewDepartmentServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *DepartmentServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListDepartments implements the DepartmentService.ListDepartments RPC.
func (p *DepartmentServiceImpl) ListDepartments(ctx context.Context, req *departmentv1.ListDepartmentsRequest) (*departmentv1.ListDepartmentsResponse, error) {
	resp, err := p.client.ListDepartments(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetDepartment implements the DepartmentService.GetDepartment RPC.
func (p *DepartmentServiceImpl) GetDepartment(ctx context.Context, req *departmentv1.GetDepartmentRequest) (*departmentv1.Department, error) {
	resp, err := p.client.GetDepartment(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateDepartment implements the DepartmentService.CreateDepartment RPC.
func (p *DepartmentServiceImpl) CreateDepartment(ctx context.Context, req *departmentv1.CreateDepartmentRequest) (*departmentv1.Department, error) {
	resp, err := p.client.CreateDepartment(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateDepartment implements the DepartmentService.UpdateDepartment RPC.
func (p *DepartmentServiceImpl) UpdateDepartment(ctx context.Context, req *departmentv1.UpdateDepartmentRequest) (*departmentv1.Department, error) {
	resp, err := p.client.UpdateDepartment(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteDepartment implements the DepartmentService.DeleteDepartment RPC.
func (p *DepartmentServiceImpl) DeleteDepartment(ctx context.Context, req *departmentv1.DeleteDepartmentRequest) (*departmentv1.DeleteDepartmentResponse, error) {
	resp, err := p.client.DeleteDepartment(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
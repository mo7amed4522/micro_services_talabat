package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	employeev1 "talabat/services/employee/api/v1/gen/go"
)

// EmployeeServiceImpl implements the talabat.employee.v1.EmployeeService server interface.
type EmployeeServiceImpl struct {
	unimplemented employeev1.UnimplementedEmployeeServiceServer
	client          employeev1.EmployeeServiceClient
	conn              *grpc.ClientConn
}

// NewEmployeeProxy creates a new EmployeeProxy and returns a EmployeeServiceImpl.
func NewEmployeeProxy(addr string) (*EmployeeServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &EmployeeServiceImpl{
		unimplemented: employeev1.UnimplementedEmployeeServiceServer{},
		client:        employeev1.NewEmployeeServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *EmployeeServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListEmployees implements the EmployeeService.ListEmployees RPC.
func (p *EmployeeServiceImpl) ListEmployees(ctx context.Context, req *employeev1.ListEmployeesRequest) (*employeev1.ListEmployeesResponse, error) {
	resp, err := p.client.ListEmployees(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetEmployee implements the EmployeeService.GetEmployee RPC.
func (p *EmployeeServiceImpl) GetEmployee(ctx context.Context, req *employeev1.GetEmployeeRequest) (*employeev1.Employee, error) {
	resp, err := p.client.GetEmployee(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateEmployee implements the EmployeeService.CreateEmployee RPC.
func (p *EmployeeServiceImpl) CreateEmployee(ctx context.Context, req *employeev1.CreateEmployeeRequest) (*employeev1.Employee, error) {
	resp, err := p.client.CreateEmployee(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateEmployee implements the EmployeeService.UpdateEmployee RPC.
func (p *EmployeeServiceImpl) UpdateEmployee(ctx context.Context, req *employeev1.UpdateEmployeeRequest) (*employeev1.Employee, error) {
	resp, err := p.client.UpdateEmployee(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteEmployee implements the EmployeeService.DeleteEmployee RPC.
func (p *EmployeeServiceImpl) DeleteEmployee(ctx context.Context, req *employeev1.DeleteEmployeeRequest) (*employeev1.DeleteEmployeeResponse, error) {
	resp, err := p.client.DeleteEmployee(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
package server

import (
	"context"

	"talabat/common/errs"
	employeepb "talabat/services/employee/api/v1/gen/go"
	"talabat/services/employee/internal/model"
	"talabat/services/employee/internal/service"
)

type EmployeeServer struct {
	employeepb.UnimplementedEmployeeServiceServer
	svc *service.EmployeeService
}

func NewEmployeeServer(svc *service.EmployeeService) *EmployeeServer {
	return &EmployeeServer{svc: svc}
}

func (s *EmployeeServer) CreateEmployee(ctx context.Context, req *employeepb.CreateEmployeeRequest) (*employeepb.Employee, error) {
	employee, err := s.svc.Create(ctx, req.GetFirstName(), req.GetLastName(), req.GetEmail(), req.GetPhone(), req.GetDepartmentId(), req.GetPosition())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoEmployee(employee), nil
}

func (s *EmployeeServer) GetEmployee(ctx context.Context, req *employeepb.GetEmployeeRequest) (*employeepb.Employee, error) {
	employee, err := s.svc.Get(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoEmployee(employee), nil
}

func (s *EmployeeServer) ListEmployees(ctx context.Context, req *employeepb.ListEmployeesRequest) (*employeepb.ListEmployeesResponse, error) {
	employees, total, page, pageSize, err := s.svc.List(ctx, req.GetPage(), req.GetPageSize(), req.GetDepartmentId(), req.GetActive())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &employeepb.ListEmployeesResponse{
		Employees: make([]*employeepb.Employee, 0, len(employees)),
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}
	for i := range employees {
		resp.Employees = append(resp.Employees, toProtoEmployee(&employees[i]))
	}
	return resp, nil
}

func (s *EmployeeServer) UpdateEmployee(ctx context.Context, req *employeepb.UpdateEmployeeRequest) (*employeepb.Employee, error) {
	employee, err := s.svc.Update(ctx, req.GetId(), req.FirstName, req.LastName, req.Email, req.Phone, req.DepartmentId, req.Position, req.Active)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoEmployee(employee), nil
}

func (s *EmployeeServer) DeleteEmployee(ctx context.Context, req *employeepb.DeleteEmployeeRequest) (*employeepb.DeleteEmployeeResponse, error) {
	if err := s.svc.Delete(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &employeepb.DeleteEmployeeResponse{Deleted: true}, nil
}

func toProtoEmployee(employee *model.Employee) *employeepb.Employee {
	return &employeepb.Employee{
		Id:           employee.ID,
		UserId:       employee.UserID,
		FirstName:    employee.FirstName,
		LastName:     employee.LastName,
		Email:        employee.Email,
		Phone:        employee.Phone,
		DepartmentId: employee.DepartmentID,
		Position:     employee.Position,
		Active:       employee.Active,
		CreatedAt:    employee.CreatedAt.Unix(),
		UpdatedAt:    employee.UpdatedAt.Unix(),
	}
}

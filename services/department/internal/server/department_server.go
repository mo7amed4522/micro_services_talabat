package server

import (
	"context"

	"talabat/common/errs"
	departmentpb "talabat/services/department/api/v1/gen/go"
	"talabat/services/department/internal/model"
	"talabat/services/department/internal/service"
)

type DepartmentServer struct {
	departmentpb.UnimplementedDepartmentServiceServer
	svc *service.DepartmentService
}

func NewDepartmentServer(svc *service.DepartmentService) *DepartmentServer {
	return &DepartmentServer{svc: svc}
}

func (s *DepartmentServer) CreateDepartment(ctx context.Context, req *departmentpb.CreateDepartmentRequest) (*departmentpb.Department, error) {
	department, err := s.svc.Create(ctx, req.GetName(), req.GetDescription(), req.GetParentId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoDepartment(department), nil
}

func (s *DepartmentServer) GetDepartment(ctx context.Context, req *departmentpb.GetDepartmentRequest) (*departmentpb.Department, error) {
	department, err := s.svc.Get(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoDepartment(department), nil
}

func (s *DepartmentServer) ListDepartments(ctx context.Context, req *departmentpb.ListDepartmentsRequest) (*departmentpb.ListDepartmentsResponse, error) {
	departments, total, page, pageSize, err := s.svc.List(ctx, req.GetPage(), req.GetPageSize(), req.GetParentId(), req.GetActive())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &departmentpb.ListDepartmentsResponse{
		Departments: make([]*departmentpb.Department, 0, len(departments)),
		Total:       total,
		Page:        page,
		PageSize:    pageSize,
	}
	for i := range departments {
		resp.Departments = append(resp.Departments, toProtoDepartment(&departments[i]))
	}
	return resp, nil
}

func (s *DepartmentServer) UpdateDepartment(ctx context.Context, req *departmentpb.UpdateDepartmentRequest) (*departmentpb.Department, error) {
	department, err := s.svc.Update(ctx, req.GetId(), req.Name, req.Description, req.ParentId, req.Active)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoDepartment(department), nil
}

func (s *DepartmentServer) DeleteDepartment(ctx context.Context, req *departmentpb.DeleteDepartmentRequest) (*departmentpb.DeleteDepartmentResponse, error) {
	if err := s.svc.Delete(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &departmentpb.DeleteDepartmentResponse{Deleted: true}, nil
}

func toProtoDepartment(department *model.Department) *departmentpb.Department {
	return &departmentpb.Department{
		Id:          department.ID,
		Name:        department.Name,
		Description: department.Description,
		ParentId:    department.ParentID,
		Active:      department.Active,
		CreatedAt:   department.CreatedAt.Unix(),
		UpdatedAt:   department.UpdatedAt.Unix(),
	}
}

package server

import (
	"context"

	"talabat/common/errs"
	adminv1 "talabat/services/admin/api/v1/gen/go"
	"talabat/services/admin/internal/model"
	"talabat/services/admin/internal/service"
)

type AdminServer struct {
	adminv1.UnimplementedAdminServiceServer
	svc *service.AdminService
}

func NewAdminServer(svc *service.AdminService) *AdminServer {
	return &AdminServer{svc: svc}
}

func (s *AdminServer) CreateAdmin(ctx context.Context, req *adminv1.CreateAdminRequest) (*adminv1.Admin, error) {
	admin, err := s.svc.CreateAdmin(ctx, req.GetEmail(), req.GetPassword(), req.GetName(), req.GetRole())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoAdmin(admin), nil
}

func (s *AdminServer) GetAdmin(ctx context.Context, req *adminv1.GetAdminRequest) (*adminv1.Admin, error) {
	admin, err := s.svc.GetAdmin(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoAdmin(admin), nil
}

func (s *AdminServer) ListAdmins(ctx context.Context, req *adminv1.ListAdminsRequest) (*adminv1.ListAdminsResponse, error) {
	admins, total, page, pageSize, err := s.svc.ListAdmins(ctx, req.GetPage(), req.GetPageSize(), req.GetRole())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &adminv1.ListAdminsResponse{
		Admins:   make([]*adminv1.Admin, 0, len(admins)),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
	for i := range admins {
		resp.Admins = append(resp.Admins, toProtoAdmin(&admins[i]))
	}
	return resp, nil
}

func (s *AdminServer) UpdateAdmin(ctx context.Context, req *adminv1.UpdateAdminRequest) (*adminv1.Admin, error) {
	admin, err := s.svc.UpdateAdmin(ctx, req.GetId(), req.Name, req.Role, req.Active)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoAdmin(admin), nil
}

func (s *AdminServer) DeleteAdmin(ctx context.Context, req *adminv1.DeleteAdminRequest) (*adminv1.DeleteAdminResponse, error) {
	if err := s.svc.DeleteAdmin(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &adminv1.DeleteAdminResponse{Deleted: true}, nil
}

func (s *AdminServer) CreateRole(ctx context.Context, req *adminv1.CreateRoleRequest) (*adminv1.Role, error) {
	role, err := s.svc.CreateRole(ctx, req.GetName(), req.GetDescription(), req.GetPermissions())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoRole(role), nil
}

func (s *AdminServer) GetRole(ctx context.Context, req *adminv1.GetRoleRequest) (*adminv1.Role, error) {
	role, err := s.svc.GetRole(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoRole(role), nil
}

func (s *AdminServer) ListRoles(ctx context.Context, req *adminv1.ListRolesRequest) (*adminv1.ListRolesResponse, error) {
	roles, total, page, pageSize, err := s.svc.ListRoles(ctx, req.GetPage(), req.GetPageSize())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &adminv1.ListRolesResponse{
		Roles:    make([]*adminv1.Role, 0, len(roles)),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
	for i := range roles {
		resp.Roles = append(resp.Roles, toProtoRole(&roles[i]))
	}
	return resp, nil
}

func (s *AdminServer) UpdateRole(ctx context.Context, req *adminv1.UpdateRoleRequest) (*adminv1.Role, error) {
	role, err := s.svc.UpdateRole(ctx, req.GetId(), req.Description, req.GetPermissions())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoRole(role), nil
}

func (s *AdminServer) DeleteRole(ctx context.Context, req *adminv1.DeleteRoleRequest) (*adminv1.DeleteRoleResponse, error) {
	if err := s.svc.DeleteRole(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &adminv1.DeleteRoleResponse{Deleted: true}, nil
}

func (s *AdminServer) CreatePolicy(ctx context.Context, req *adminv1.CreatePolicyRequest) (*adminv1.Policy, error) {
	policy, err := s.svc.CreatePolicy(ctx, req.GetRole(), req.GetResource(), req.GetAction())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoPolicy(policy), nil
}

func (s *AdminServer) GetPolicy(ctx context.Context, req *adminv1.GetPolicyRequest) (*adminv1.Policy, error) {
	policy, err := s.svc.GetPolicy(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoPolicy(policy), nil
}

func (s *AdminServer) ListPolicies(ctx context.Context, req *adminv1.ListPoliciesRequest) (*adminv1.ListPoliciesResponse, error) {
	policies, total, page, pageSize, err := s.svc.ListPolicies(ctx, req.GetPage(), req.GetPageSize(), req.GetRole(), req.GetResource())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &adminv1.ListPoliciesResponse{
		Policies: make([]*adminv1.Policy, 0, len(policies)),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
	for i := range policies {
		resp.Policies = append(resp.Policies, toProtoPolicy(&policies[i]))
	}
	return resp, nil
}

func (s *AdminServer) UpdatePolicy(ctx context.Context, req *adminv1.UpdatePolicyRequest) (*adminv1.Policy, error) {
	policy, err := s.svc.UpdatePolicy(ctx, req.GetId(), req.Resource, req.Action)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoPolicy(policy), nil
}

func (s *AdminServer) DeletePolicy(ctx context.Context, req *adminv1.DeletePolicyRequest) (*adminv1.DeletePolicyResponse, error) {
	if err := s.svc.DeletePolicy(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &adminv1.DeletePolicyResponse{Deleted: true}, nil
}

func toProtoAdmin(admin *model.Admin) *adminv1.Admin {
	return &adminv1.Admin{
		Id:        admin.ID,
		Email:     admin.Email,
		Name:      admin.Name,
		Role:      admin.Role,
		Active:    admin.Active,
		CreatedAt: admin.CreatedAt.Unix(),
		UpdatedAt: admin.UpdatedAt.Unix(),
	}
}

func toProtoRole(role *model.Role) *adminv1.Role {
	return &adminv1.Role{
		Id:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: role.Permissions,
		CreatedAt:   role.CreatedAt.Unix(),
		UpdatedAt:   role.UpdatedAt.Unix(),
	}
}

func toProtoPolicy(policy *model.Policy) *adminv1.Policy {
	return &adminv1.Policy{
		Id:        policy.ID,
		Role:      policy.Role,
		Resource:  policy.Resource,
		Action:    policy.Action,
		CreatedAt: policy.CreatedAt.Unix(),
	}
}

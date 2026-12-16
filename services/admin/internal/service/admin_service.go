package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"talabat/common/authorization"
	"talabat/common/errs"
	"talabat/common/request"
	"talabat/services/admin/internal/model"
	"talabat/services/admin/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	defaultPage = int32(20)
	maxPageSize = int32(100)
	minPassword = 8
	maxPassword = 72
)

// PolicyEnforcer is the subset of the Casbin enforcer used to publish policy state.
// The admin service owns policies; other services consume the same stored rules.
type PolicyEnforcer interface {
	ClearPolicy()
	AddPolicies(rules [][]string) (bool, error)
}

type AdminService struct {
	repo     repository.Repository
	enforcer PolicyEnforcer
}

func New(repo repository.Repository, enforcer PolicyEnforcer) *AdminService {
	return &AdminService{repo: repo, enforcer: enforcer}
}

// ReloadPolicies publishes stored policies to the enforcer.
// A nil enforcer is allowed so the server can start with protected RPCs failing closed.
func (s *AdminService) ReloadPolicies(ctx context.Context) error {
	if s.enforcer == nil {
		return nil
	}
	policies, err := s.repo.ListAllPolicies(ctx)
	if err != nil {
		return err
	}
	rules := make([][]string, 0, len(policies))
	for _, policy := range policies {
		rules = append(rules, []string{policy.Role, policy.Resource, policy.Action})
	}
	s.enforcer.ClearPolicy()
	if _, err := s.enforcer.AddPolicies(rules); err != nil {
		return err
	}
	return nil
}

func (s *AdminService) CreateAdmin(ctx context.Context, email, password, name, role string) (*model.Admin, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	if len(password) < minPassword || len(password) > maxPassword {
		return nil, fmt.Errorf("%w: password must be %d to %d characters", errs.ErrInvalidArgument, minPassword, maxPassword)
	}
	name, err = normalizeName(name, "name")
	if err != nil {
		return nil, err
	}
	role, err = normalizeRole(role)
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	admin := &model.Admin{
		ID:           uuid.NewString(),
		Email:        email,
		PasswordHash: string(hash),
		Name:         name,
		Role:         role,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateAdmin(ctx, admin); err != nil {
		return nil, err
	}
	return admin, nil
}

func (s *AdminService) GetAdmin(ctx context.Context, id string) (*model.Admin, error) {
	if err := requireID(id); err != nil {
		return nil, err
	}
	return s.repo.GetAdminByID(ctx, id)
}

func (s *AdminService) ListAdmins(ctx context.Context, page, pageSize int32, role string) ([]model.Admin, int64, int32, int32, error) {
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	admins, total, err := s.repo.ListAdmins(ctx, strings.TrimSpace(role), offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return admins, total, normalizedPage, normalizedSize, nil
}

func (s *AdminService) UpdateAdmin(ctx context.Context, id string, name, role *string, active *bool) (*model.Admin, error) {
	if err := requireID(id); err != nil {
		return nil, err
	}
	admin, err := s.repo.GetAdminByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != nil {
		admin.Name, err = normalizeName(*name, "name")
		if err != nil {
			return nil, err
		}
	}
	if role != nil {
		admin.Role, err = normalizeRole(*role)
		if err != nil {
			return nil, err
		}
	}
	if active != nil {
		admin.Active = *active
	}
	if err := s.repo.UpdateAdmin(ctx, admin); err != nil {
		return nil, err
	}
	return admin, nil
}

func (s *AdminService) DeleteAdmin(ctx context.Context, id string) error {
	if err := requireID(id); err != nil {
		return err
	}
	return s.repo.DeleteAdmin(ctx, id)
}

func (s *AdminService) CreateRole(ctx context.Context, name, description string, permissions []string) (*model.Role, error) {
	name, err := normalizeRole(name)
	if err != nil {
		return nil, err
	}
	permissions, err = normalizePermissions(permissions)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	role := &model.Role{
		ID:          uuid.NewString(),
		Name:        name,
		Description: strings.TrimSpace(description),
		Permissions: permissions,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateRole(ctx, role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *AdminService) GetRole(ctx context.Context, id string) (*model.Role, error) {
	if err := requireID(id); err != nil {
		return nil, err
	}
	return s.repo.GetRoleByID(ctx, id)
}

func (s *AdminService) ListRoles(ctx context.Context, page, pageSize int32) ([]model.Role, int64, int32, int32, error) {
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	roles, total, err := s.repo.ListRoles(ctx, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return roles, total, normalizedPage, normalizedSize, nil
}

// UpdateRole replaces the role permissions with the provided list. An empty list clears them.
func (s *AdminService) UpdateRole(ctx context.Context, id string, description *string, permissions []string) (*model.Role, error) {
	if err := requireID(id); err != nil {
		return nil, err
	}
	role, err := s.repo.GetRoleByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if description != nil {
		role.Description = strings.TrimSpace(*description)
	}
	normalized, err := normalizePermissions(permissions)
	if err != nil {
		return nil, err
	}
	role.Permissions = normalized
	if err := s.repo.UpdateRole(ctx, role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *AdminService) DeleteRole(ctx context.Context, id string) error {
	if err := requireID(id); err != nil {
		return err
	}
	role, err := s.repo.GetRoleByID(ctx, id)
	if err != nil {
		return err
	}
	return s.withEnforcer(ctx, func() error {
		if err := s.repo.DeleteRole(ctx, id); err != nil {
			return err
		}
		return s.repo.DeletePoliciesByRole(ctx, role.Name)
	})
}

func (s *AdminService) CreatePolicy(ctx context.Context, role, resource, action string) (*model.Policy, error) {
	var err error
	role, err = normalizeRole(role)
	if err != nil {
		return nil, err
	}
	resource, err = normalizeResource(resource)
	if err != nil {
		return nil, err
	}
	action, err = normalizeAction(action)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.FindPolicy(ctx, role, resource, action)
	if err == nil && existing != nil {
		return nil, errs.ErrAlreadyExists
	}
	if err != nil && !errors.Is(err, errs.ErrNotFound) {
		return nil, err
	}
	policy := &model.Policy{
		ID:        uuid.NewString(),
		Role:      role,
		Resource:  resource,
		Action:    action,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.withEnforcer(ctx, func() error {
		return s.repo.CreatePolicy(ctx, policy)
	}); err != nil {
		return nil, err
	}
	return policy, nil
}

func (s *AdminService) GetPolicy(ctx context.Context, id string) (*model.Policy, error) {
	if err := requireID(id); err != nil {
		return nil, err
	}
	return s.repo.GetPolicyByID(ctx, id)
}

func (s *AdminService) ListPolicies(ctx context.Context, page, pageSize int32, role, resource string) ([]model.Policy, int64, int32, int32, error) {
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	policies, total, err := s.repo.ListPolicies(ctx, strings.TrimSpace(role), strings.ToLower(strings.TrimSpace(resource)), offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return policies, total, normalizedPage, normalizedSize, nil
}

func (s *AdminService) UpdatePolicy(ctx context.Context, id string, resource, action *string) (*model.Policy, error) {
	if err := requireID(id); err != nil {
		return nil, err
	}
	policy, err := s.repo.GetPolicyByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if resource != nil {
		policy.Resource, err = normalizeResource(*resource)
		if err != nil {
			return nil, err
		}
	}
	if action != nil {
		policy.Action, err = normalizeAction(*action)
		if err != nil {
			return nil, err
		}
	}
	existing, err := s.repo.FindPolicy(ctx, policy.Role, policy.Resource, policy.Action)
	if err == nil && existing != nil && existing.ID != policy.ID {
		return nil, errs.ErrAlreadyExists
	}
	if err != nil && !errors.Is(err, errs.ErrNotFound) {
		return nil, err
	}
	if err := s.withEnforcer(ctx, func() error {
		return s.repo.UpdatePolicy(ctx, policy)
	}); err != nil {
		return nil, err
	}
	return policy, nil
}

func (s *AdminService) DeletePolicy(ctx context.Context, id string) error {
	if err := requireID(id); err != nil {
		return err
	}
	return s.withEnforcer(ctx, func() error {
		return s.repo.DeletePolicy(ctx, id)
	})
}

// withEnforcer applies a policy mutation and then republishes stored rules.
// Without an enforcer, policy mutations fail closed instead of leaving stale state.
func (s *AdminService) withEnforcer(ctx context.Context, mutate func() error) error {
	if s.enforcer == nil {
		return errs.ErrUnavailable
	}
	if err := mutate(); err != nil {
		return err
	}
	return s.ReloadPolicies(ctx)
}

func requireID(id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	return nil
}

func normalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if len(normalized) < 3 || len(normalized) > 255 || strings.Count(normalized, "@") != 1 {
		return "", fmt.Errorf("%w: email is invalid", errs.ErrInvalidArgument)
	}
	parts := strings.SplitN(normalized, "@", 2)
	if parts[0] == "" || parts[1] == "" || !strings.Contains(parts[1], ".") {
		return "", fmt.Errorf("%w: email is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeName(value, field string) (string, error) {
	normalized := strings.TrimSpace(value)
	if normalized == "" || len(normalized) > 128 {
		return "", fmt.Errorf("%w: %s is invalid", errs.ErrInvalidArgument, field)
	}
	return normalized, nil
}

func normalizeRole(role string) (string, error) {
	normalized := strings.TrimSpace(role)
	if normalized == "" || len(normalized) > 64 {
		return "", fmt.Errorf("%w: role is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeResource(resource string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(resource))
	if normalized == "" || len(normalized) > 64 {
		return "", fmt.Errorf("%w: resource is invalid", errs.ErrInvalidArgument)
	}
	for _, r := range normalized {
		isAllowed := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-'
		if !isAllowed {
			return "", fmt.Errorf("%w: resource is invalid", errs.ErrInvalidArgument)
		}
	}
	return normalized, nil
}

func normalizeAction(action string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(action))
	switch authorization.Action(normalized) {
	case authorization.ActionCreate, authorization.ActionRead, authorization.ActionUpdate, authorization.ActionDelete:
		return normalized, nil
	default:
		return "", fmt.Errorf("%w: action must be create, read, update, or delete", errs.ErrInvalidArgument)
	}
}

func normalizePermissions(permissions []string) ([]string, error) {
	normalized := make([]string, 0, len(permissions))
	seen := make(map[string]struct{}, len(permissions))
	for _, permission := range permissions {
		value := strings.TrimSpace(permission)
		if value == "" || len(value) > 128 {
			return nil, fmt.Errorf("%w: permission is invalid", errs.ErrInvalidArgument)
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}
	return normalized, nil
}

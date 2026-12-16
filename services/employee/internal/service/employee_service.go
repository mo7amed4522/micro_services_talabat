package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/employee/internal/model"
	"talabat/services/employee/internal/repository"

	"github.com/google/uuid"
)

const (
	defaultPage  = int32(20)
	maxPageSize  = int32(100)
	employeeRole = "employee"
)

type EmployeeService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *EmployeeService {
	return &EmployeeService{repo: repo}
}

func (s *EmployeeService) Create(ctx context.Context, firstName, lastName, email, phone, departmentID, position string) (*model.Employee, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, err
	}
	// CreateEmployeeRequest has no user_id field. The record owner is the token subject.
	userID := strings.TrimSpace(claims.RegisteredClaims.Subject)
	if userID == "" || len(userID) > 36 {
		return nil, fmt.Errorf("%w: user_id is invalid", errs.ErrInvalidArgument)
	}
	firstName, err = normalizeName(firstName, "first_name")
	if err != nil {
		return nil, err
	}
	lastName, err = normalizeName(lastName, "last_name")
	if err != nil {
		return nil, err
	}
	email, err = normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	departmentID, position, err = normalizeDetails(departmentID, position)
	if err != nil {
		return nil, err
	}
	phone, err = normalizePhone(phone)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	employee := &model.Employee{
		ID:           uuid.NewString(),
		UserID:       userID,
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		Phone:        phone,
		DepartmentID: departmentID,
		Position:     position,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.Create(ctx, employee); err != nil {
		return nil, err
	}
	return employee, nil
}

func (s *EmployeeService) Get(ctx context.Context, id string) (*model.Employee, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	employee, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkOwnership(ctx, employee); err != nil {
		return nil, err
	}
	return employee, nil
}

func (s *EmployeeService) List(ctx context.Context, page, pageSize int32, departmentID string, activeOnly bool) ([]model.Employee, int64, int32, int32, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	// An employee principal only sees its own records.
	userID := ""
	if claims.Role == employeeRole {
		userID = claims.RegisteredClaims.Subject
	}
	departmentID = strings.TrimSpace(departmentID)
	if len(departmentID) > 36 {
		return nil, 0, 0, 0, fmt.Errorf("%w: department_id is invalid", errs.ErrInvalidArgument)
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	employees, total, err := s.repo.List(ctx, userID, departmentID, activeOnly, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return employees, total, normalizedPage, normalizedSize, nil
}

func (s *EmployeeService) Update(ctx context.Context, id string, firstName, lastName, email, phone, departmentID, position *string, active *bool) (*model.Employee, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	employee, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkOwnership(ctx, employee); err != nil {
		return nil, err
	}
	if firstName != nil {
		employee.FirstName, err = normalizeName(*firstName, "first_name")
		if err != nil {
			return nil, err
		}
	}
	if lastName != nil {
		employee.LastName, err = normalizeName(*lastName, "last_name")
		if err != nil {
			return nil, err
		}
	}
	if email != nil {
		employee.Email, err = normalizeEmail(*email)
		if err != nil {
			return nil, err
		}
	}
	if phone != nil {
		employee.Phone, err = normalizePhone(*phone)
		if err != nil {
			return nil, err
		}
	}
	if departmentID != nil || position != nil {
		currentDepartmentID, currentPosition := employee.DepartmentID, employee.Position
		if departmentID != nil {
			currentDepartmentID = *departmentID
		}
		if position != nil {
			currentPosition = *position
		}
		currentDepartmentID, currentPosition, err = normalizeDetails(currentDepartmentID, currentPosition)
		if err != nil {
			return nil, err
		}
		employee.DepartmentID = currentDepartmentID
		employee.Position = currentPosition
	}
	if active != nil {
		// Activation is an admin decision, so employees cannot change their own active state.
		if claims, ok := commonjwt.ClaimsFromContext(ctx); ok && claims.Role == employeeRole && *active != employee.Active {
			return nil, errs.ErrPermissionDenied
		}
		employee.Active = *active
	}
	if err := s.repo.Update(ctx, employee); err != nil {
		return nil, err
	}
	return employee, nil
}

func (s *EmployeeService) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	employee, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := checkOwnership(ctx, employee); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}

func checkOwnership(ctx context.Context, employee *model.Employee) error {
	claims, err := requireClaims(ctx)
	if err != nil {
		return err
	}
	if claims.Role == employeeRole && claims.RegisteredClaims.Subject != employee.UserID {
		return errs.ErrPermissionDenied
	}
	return nil
}

func normalizeName(value, field string) (string, error) {
	normalized := strings.TrimSpace(value)
	if normalized == "" || len(normalized) > 128 {
		return "", fmt.Errorf("%w: %s is invalid", errs.ErrInvalidArgument, field)
	}
	return normalized, nil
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

func normalizePhone(phone string) (string, error) {
	normalized := strings.TrimSpace(phone)
	if len(normalized) > 32 {
		return "", fmt.Errorf("%w: phone is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeDetails(departmentID, position string) (string, string, error) {
	departmentID = strings.TrimSpace(departmentID)
	position = strings.TrimSpace(position)
	if len(departmentID) > 36 || len(position) > 128 {
		return "", "", fmt.Errorf("%w: department_id or position is invalid", errs.ErrInvalidArgument)
	}
	return departmentID, position, nil
}

package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/department/internal/model"
	"talabat/services/department/internal/repository"

	"github.com/google/uuid"
)

const (
	defaultPage = int32(20)
	maxPageSize = int32(100)
)

type DepartmentService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

func (s *DepartmentService) Create(ctx context.Context, name, description, parentID string) (*model.Department, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	name, err := normalizeName(name)
	if err != nil {
		return nil, err
	}
	description, err = normalizeDescription(description)
	if err != nil {
		return nil, err
	}
	parentID, err = normalizeParentID(parentID)
	if err != nil {
		return nil, err
	}
	if parentID != "" {
		if _, err := s.repo.GetByID(ctx, parentID); err != nil {
			return nil, fmt.Errorf("%w: parent department not found", err)
		}
	}
	exists, err := s.repo.NameExists(ctx, name, "")
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%w: department name already exists", errs.ErrAlreadyExists)
	}
	now := time.Now().UTC()
	department := &model.Department{
		ID:          uuid.NewString(),
		Name:        name,
		Description: description,
		ParentID:    parentID,
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.Create(ctx, department); err != nil {
		return nil, err
	}
	return department, nil
}

func (s *DepartmentService) Get(ctx context.Context, id string) (*model.Department, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *DepartmentService) List(ctx context.Context, page, pageSize int32, parentID string, activeOnly bool) ([]model.Department, int64, int32, int32, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, 0, 0, 0, err
	}
	parentID, err := normalizeParentID(parentID)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	departments, total, err := s.repo.List(ctx, parentID, activeOnly, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return departments, total, normalizedPage, normalizedSize, nil
}

func (s *DepartmentService) Update(ctx context.Context, id string, name, description, parentID *string, active *bool) (*model.Department, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	department, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != nil {
		normalizedName, err := normalizeName(*name)
		if err != nil {
			return nil, err
		}
		exists, err := s.repo.NameExists(ctx, normalizedName, department.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("%w: department name already exists", errs.ErrAlreadyExists)
		}
		department.Name = normalizedName
	}
	if description != nil {
		department.Description, err = normalizeDescription(*description)
		if err != nil {
			return nil, err
		}
	}
	if parentID != nil {
		normalizedParentID, err := normalizeParentID(*parentID)
		if err != nil {
			return nil, err
		}
		if err := s.checkParent(ctx, department.ID, normalizedParentID); err != nil {
			return nil, err
		}
		department.ParentID = normalizedParentID
	}
	if active != nil {
		department.Active = *active
	}
	if err := s.repo.Update(ctx, department); err != nil {
		return nil, err
	}
	return department, nil
}

func (s *DepartmentService) Delete(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return err
	}
	hasChildren, err := s.repo.HasChildren(ctx, id)
	if err != nil {
		return err
	}
	if hasChildren {
		return fmt.Errorf("%w: department has child departments", errs.ErrAborted)
	}
	return s.repo.Delete(ctx, id)
}

// checkParent rejects a missing parent and rejects a parent that would create a cycle.
func (s *DepartmentService) checkParent(ctx context.Context, departmentID, parentID string) error {
	if parentID == "" {
		return nil
	}
	if parentID == departmentID {
		return fmt.Errorf("%w: department cannot be its own parent", errs.ErrInvalidArgument)
	}
	currentID := parentID
	for currentID != "" {
		if currentID == departmentID {
			return fmt.Errorf("%w: parent_id creates a cycle", errs.ErrInvalidArgument)
		}
		parent, err := s.repo.GetByID(ctx, currentID)
		if err != nil {
			return fmt.Errorf("%w: parent department not found", err)
		}
		currentID = parent.ParentID
	}
	return nil
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}

func normalizeName(name string) (string, error) {
	normalized := strings.TrimSpace(name)
	if normalized == "" || len(normalized) > 128 {
		return "", fmt.Errorf("%w: name is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeDescription(description string) (string, error) {
	normalized := strings.TrimSpace(description)
	if len(normalized) > 1024 {
		return "", fmt.Errorf("%w: description is too long", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeParentID(parentID string) (string, error) {
	normalized := strings.TrimSpace(parentID)
	if len(normalized) > 36 {
		return "", fmt.Errorf("%w: parent_id is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

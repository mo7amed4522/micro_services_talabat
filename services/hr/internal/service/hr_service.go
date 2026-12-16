package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/hr/internal/model"
	"talabat/services/hr/internal/repository"

	"github.com/google/uuid"
)

const (
	defaultPage         = int32(20)
	maxPageSize         = int32(100)
	defaultLeaveStatus  = "pending"
	employeeRole        = "employee"
	maxReasonLength     = 1024
	maxEmployeeIDLength = 36
)

var validLeaveTypes = map[string]struct{}{
	"annual":    {},
	"sick":      {},
	"unpaid":    {},
	"maternity": {},
	"paternity": {},
	"emergency": {},
	"other":     {},
}

var validLeaveStatuses = map[string]struct{}{
	"pending":   {},
	"approved":  {},
	"rejected":  {},
	"cancelled": {},
}

type HRService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *HRService {
	return &HRService{repo: repo}
}

func (s *HRService) Create(ctx context.Context, employeeID, leaveType string, startDate, endDate int64, reason string) (*model.LeaveRequest, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	employeeID = strings.TrimSpace(employeeID)
	if employeeID == "" || len(employeeID) > maxEmployeeIDLength {
		return nil, fmt.Errorf("%w: employee_id is invalid", errs.ErrInvalidArgument)
	}
	leaveType, err := normalizeLeaveType(leaveType)
	if err != nil {
		return nil, err
	}
	if err := validateDates(startDate, endDate); err != nil {
		return nil, err
	}
	reason, err = normalizeReason(reason)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	leaveRequest := &model.LeaveRequest{
		ID:         uuid.NewString(),
		EmployeeID: employeeID,
		Type:       leaveType,
		StartDate:  startDate,
		EndDate:    endDate,
		Reason:     reason,
		Status:     defaultLeaveStatus,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.repo.Create(ctx, leaveRequest); err != nil {
		return nil, err
	}
	return leaveRequest, nil
}

func (s *HRService) Get(ctx context.Context, id string) (*model.LeaveRequest, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *HRService) List(ctx context.Context, page, pageSize int32, employeeID, status string) ([]model.LeaveRequest, int64, int32, int32, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, 0, 0, 0, err
	}
	employeeID = strings.TrimSpace(employeeID)
	if len(employeeID) > maxEmployeeIDLength {
		return nil, 0, 0, 0, fmt.Errorf("%w: employee_id is invalid", errs.ErrInvalidArgument)
	}
	normalizedStatus := strings.ToLower(strings.TrimSpace(status))
	if normalizedStatus != "" {
		if _, ok := validLeaveStatuses[normalizedStatus]; !ok {
			return nil, 0, 0, 0, fmt.Errorf("%w: status is invalid", errs.ErrInvalidArgument)
		}
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	requests, total, err := s.repo.List(ctx, employeeID, normalizedStatus, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return requests, total, normalizedPage, normalizedSize, nil
}

func (s *HRService) Update(ctx context.Context, id string, leaveType *string, startDate, endDate *int64, reason, status *string) (*model.LeaveRequest, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	leaveRequest, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if leaveType != nil {
		leaveRequest.Type, err = normalizeLeaveType(*leaveType)
		if err != nil {
			return nil, err
		}
	}
	if startDate != nil || endDate != nil {
		newStart, newEnd := leaveRequest.StartDate, leaveRequest.EndDate
		if startDate != nil {
			newStart = *startDate
		}
		if endDate != nil {
			newEnd = *endDate
		}
		if err := validateDates(newStart, newEnd); err != nil {
			return nil, err
		}
		leaveRequest.StartDate = newStart
		leaveRequest.EndDate = newEnd
	}
	if reason != nil {
		leaveRequest.Reason, err = normalizeReason(*reason)
		if err != nil {
			return nil, err
		}
	}
	if status != nil {
		normalized, err := normalizeLeaveStatus(*status)
		if err != nil {
			return nil, err
		}
		// Leave approval is an HR decision, so employees cannot approve or reject requests.
		if claims.Role == employeeRole && (normalized == "approved" || normalized == "rejected") {
			return nil, errs.ErrPermissionDenied
		}
		leaveRequest.Status = normalized
	}
	if err := s.repo.Update(ctx, leaveRequest); err != nil {
		return nil, err
	}
	return leaveRequest, nil
}

func (s *HRService) Delete(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	if _, err := s.repo.GetByID(ctx, id); err != nil {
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

func normalizeLeaveType(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if _, ok := validLeaveTypes[normalized]; !ok {
		return "", fmt.Errorf("%w: type is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeLeaveStatus(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if _, ok := validLeaveStatuses[normalized]; !ok {
		return "", fmt.Errorf("%w: status must be pending, approved, rejected, or cancelled", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeReason(reason string) (string, error) {
	normalized := strings.TrimSpace(reason)
	if len(normalized) > maxReasonLength {
		return "", fmt.Errorf("%w: reason is too long", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func validateDates(startDate, endDate int64) error {
	if startDate <= 0 || endDate <= 0 {
		return fmt.Errorf("%w: start_date and end_date are required", errs.ErrInvalidArgument)
	}
	if endDate < startDate {
		return fmt.Errorf("%w: end_date must not be before start_date", errs.ErrInvalidArgument)
	}
	return nil
}

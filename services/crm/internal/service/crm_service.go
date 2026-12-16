package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/crm/internal/model"
	"talabat/services/crm/internal/repository"

	"github.com/google/uuid"
)

const (
	defaultPage       = int32(20)
	maxPageSize       = int32(100)
	defaultLeadStatus = "new"
	agentRole         = "agent"
	maxIDLength       = 36
	maxNameLength     = 128
	maxEmailLength    = 255
	maxPhoneLength    = 32
	maxCompanyLength  = 255
	maxSourceLength   = 64
	maxChannelLength  = 64
	maxNoteLength     = 2048
)

var validLeadStatuses = map[string]struct{}{
	"new":         {},
	"contacted":   {},
	"qualified":   {},
	"proposal":    {},
	"negotiation": {},
	"won":         {},
	"lost":        {},
}

type CRMService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *CRMService {
	return &CRMService{repo: repo}
}

func (s *CRMService) CreateLead(ctx context.Context, customerID, name, email, phone, company, source, assignedTo string) (*model.Lead, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, err
	}
	customerID = strings.TrimSpace(customerID)
	if len(customerID) > maxIDLength {
		return nil, fmt.Errorf("%w: customer_id is invalid", errs.ErrInvalidArgument)
	}
	name, err = normalizeRequired(name, "name", maxNameLength)
	if err != nil {
		return nil, err
	}
	email, err = normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	phone, err = normalizeOptional(phone, "phone", maxPhoneLength)
	if err != nil {
		return nil, err
	}
	company, err = normalizeOptional(company, "company", maxCompanyLength)
	if err != nil {
		return nil, err
	}
	source, err = normalizeOptional(source, "source", maxSourceLength)
	if err != nil {
		return nil, err
	}
	assignedTo, err = normalizeOptional(assignedTo, "assigned_to", maxIDLength)
	if err != nil {
		return nil, err
	}
	// An agent principal may only assign leads to itself.
	if claims.Role == agentRole {
		if assignedTo == "" {
			assignedTo = claims.RegisteredClaims.Subject
		} else if assignedTo != claims.RegisteredClaims.Subject {
			return nil, errs.ErrPermissionDenied
		}
	}
	now := time.Now().UTC()
	lead := &model.Lead{
		ID:         uuid.NewString(),
		CustomerID: customerID,
		Name:       name,
		Email:      email,
		Phone:      phone,
		Company:    company,
		Source:     source,
		Status:     defaultLeadStatus,
		AssignedTo: assignedTo,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.repo.CreateLead(ctx, lead); err != nil {
		return nil, err
	}
	return lead, nil
}

func (s *CRMService) GetLead(ctx context.Context, id string) (*model.Lead, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	lead, err := s.repo.GetLeadByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkLeadOwnership(ctx, lead); err != nil {
		return nil, err
	}
	return lead, nil
}

func (s *CRMService) ListLeads(ctx context.Context, page, pageSize int32, status, assignedTo string) ([]model.Lead, int64, int32, int32, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	normalizedStatus := strings.ToLower(strings.TrimSpace(status))
	if normalizedStatus != "" {
		if _, ok := validLeadStatuses[normalizedStatus]; !ok {
			return nil, 0, 0, 0, fmt.Errorf("%w: status is invalid", errs.ErrInvalidArgument)
		}
	}
	assignedTo = strings.TrimSpace(assignedTo)
	if len(assignedTo) > maxIDLength {
		return nil, 0, 0, 0, fmt.Errorf("%w: assigned_to is invalid", errs.ErrInvalidArgument)
	}
	// An agent principal only sees leads assigned to itself.
	if claims.Role == agentRole {
		assignedTo = claims.RegisteredClaims.Subject
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	leads, total, err := s.repo.ListLeads(ctx, normalizedStatus, assignedTo, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return leads, total, normalizedPage, normalizedSize, nil
}

func (s *CRMService) UpdateLead(ctx context.Context, id string, name, email, phone, company, status, assignedTo *string) (*model.Lead, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	lead, err := s.repo.GetLeadByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkLeadOwnership(ctx, lead); err != nil {
		return nil, err
	}
	if name != nil {
		lead.Name, err = normalizeRequired(*name, "name", maxNameLength)
		if err != nil {
			return nil, err
		}
	}
	if email != nil {
		lead.Email, err = normalizeEmail(*email)
		if err != nil {
			return nil, err
		}
	}
	if phone != nil {
		lead.Phone, err = normalizeOptional(*phone, "phone", maxPhoneLength)
		if err != nil {
			return nil, err
		}
	}
	if company != nil {
		lead.Company, err = normalizeOptional(*company, "company", maxCompanyLength)
		if err != nil {
			return nil, err
		}
	}
	if status != nil {
		normalized, err := normalizeLeadStatus(*status)
		if err != nil {
			return nil, err
		}
		lead.Status = normalized
	}
	if assignedTo != nil {
		normalized, err := normalizeOptional(*assignedTo, "assigned_to", maxIDLength)
		if err != nil {
			return nil, err
		}
		// An agent principal cannot reassign its leads to another user.
		if claims.Role == agentRole && normalized != claims.RegisteredClaims.Subject {
			return nil, errs.ErrPermissionDenied
		}
		lead.AssignedTo = normalized
	}
	lead.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateLead(ctx, lead); err != nil {
		return nil, err
	}
	return lead, nil
}

func (s *CRMService) DeleteLead(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	lead, err := s.repo.GetLeadByID(ctx, id)
	if err != nil {
		return err
	}
	if err := checkLeadOwnership(ctx, lead); err != nil {
		return err
	}
	return s.repo.DeleteLead(ctx, id)
}

func (s *CRMService) CreateInteraction(ctx context.Context, leadID, channel, note string) (*model.Interaction, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, err
	}
	leadID = strings.TrimSpace(leadID)
	if leadID == "" || len(leadID) > maxIDLength {
		return nil, fmt.Errorf("%w: lead_id is invalid", errs.ErrInvalidArgument)
	}
	channel, err = normalizeRequired(channel, "channel", maxChannelLength)
	if err != nil {
		return nil, err
	}
	note, err = normalizeOptional(note, "note", maxNoteLength)
	if err != nil {
		return nil, err
	}
	lead, err := s.repo.GetLeadByID(ctx, leadID)
	if err != nil {
		return nil, err
	}
	if err := checkLeadOwnership(ctx, lead); err != nil {
		return nil, err
	}
	interaction := &model.Interaction{
		ID:        uuid.NewString(),
		LeadID:    leadID,
		Channel:   strings.ToLower(channel),
		Note:      note,
		OwnerID:   claims.RegisteredClaims.Subject,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.repo.CreateInteraction(ctx, interaction); err != nil {
		return nil, err
	}
	return interaction, nil
}

func (s *CRMService) ListInteractions(ctx context.Context, page, pageSize int32, leadID string) ([]model.Interaction, int64, int32, int32, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	leadID = strings.TrimSpace(leadID)
	if len(leadID) > maxIDLength {
		return nil, 0, 0, 0, fmt.Errorf("%w: lead_id is invalid", errs.ErrInvalidArgument)
	}
	// An agent principal only sees interactions for leads assigned to itself.
	// When no lead_id is given, require one so agents cannot browse all leads.
	if claims.Role == agentRole && leadID == "" {
		return nil, 0, 0, 0, fmt.Errorf("%w: lead_id is required for agent principals", errs.ErrInvalidArgument)
	}
	if leadID != "" {
		lead, err := s.repo.GetLeadByID(ctx, leadID)
		if err != nil {
			return nil, 0, 0, 0, err
		}
		if err := checkLeadOwnership(ctx, lead); err != nil {
			return nil, 0, 0, 0, err
		}
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	interactions, total, err := s.repo.ListInteractions(ctx, leadID, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return interactions, total, normalizedPage, normalizedSize, nil
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}

func checkLeadOwnership(ctx context.Context, lead *model.Lead) error {
	claims, err := requireClaims(ctx)
	if err != nil {
		return err
	}
	if claims.Role == agentRole && claims.RegisteredClaims.Subject != lead.AssignedTo {
		return errs.ErrPermissionDenied
	}
	return nil
}

func normalizeLeadStatus(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if _, ok := validLeadStatuses[normalized]; !ok {
		return "", fmt.Errorf("%w: status is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeRequired(value, field string, maxLen int) (string, error) {
	normalized := strings.TrimSpace(value)
	if normalized == "" || len(normalized) > maxLen {
		return "", fmt.Errorf("%w: %s is invalid", errs.ErrInvalidArgument, field)
	}
	return normalized, nil
}

func normalizeOptional(value, field string, maxLen int) (string, error) {
	normalized := strings.TrimSpace(value)
	if len(normalized) > maxLen {
		return "", fmt.Errorf("%w: %s is too long", errs.ErrInvalidArgument, field)
	}
	return normalized, nil
}

func normalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if len(normalized) < 3 || len(normalized) > maxEmailLength || strings.Count(normalized, "@") != 1 {
		return "", fmt.Errorf("%w: email is invalid", errs.ErrInvalidArgument)
	}
	parts := strings.SplitN(normalized, "@", 2)
	if parts[0] == "" || parts[1] == "" || !strings.Contains(parts[1], ".") {
		return "", fmt.Errorf("%w: email is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

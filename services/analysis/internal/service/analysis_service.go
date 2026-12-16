package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/analysis/internal/model"
	"talabat/services/analysis/internal/repository"
)

type AnalysisService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *AnalysisService {
	return &AnalysisService{repo: repo}
}

func (s *AnalysisService) CreateDashboard(ctx context.Context, name, description, ownerID, configJSON string) (*model.Dashboard, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	dashboard := model.NewDashboard(name, description, ownerID, configJSON)
	if err := s.repo.CreateDashboard(ctx, dashboard); err != nil {
		return nil, err
	}
	return dashboard, nil
}

func (s *AnalysisService) GetDashboard(ctx context.Context, id string) (*model.Dashboard, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	return s.repo.GetDashboardByID(ctx, id)
}

func (s *AnalysisService) ListDashboards(ctx context.Context, page, pageSize int32, ownerID string) ([]model.Dashboard, int64, int32, int32, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, 0, 0, 0, err
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(20, 100)
	offset := int((normalizedPage - 1) * normalizedSize)
	dashboards, total, err := s.repo.ListDashboards(ctx, ownerID, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return dashboards, total, normalizedPage, normalizedSize, nil
}

func (s *AnalysisService) UpdateDashboard(ctx context.Context, id string, name, description, configJSON *string) (*model.Dashboard, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	dashboard, err := s.repo.GetDashboardByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed != "" {
			dashboard.Name = trimmed
		}
	}
	if description != nil {
		trimmed := strings.TrimSpace(*description)
		if trimmed != "" {
			dashboard.Description = trimmed
		}
	}
	if configJSON != nil {
		dashboard.ConfigJSON = *configJSON
	}
	dashboard.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateDashboard(ctx, dashboard); err != nil {
		return nil, err
	}
	return dashboard, nil
}

func (s *AnalysisService) DeleteDashboard(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	if _, err := s.repo.GetDashboardByID(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteDashboard(ctx, id)
}

func (s *AnalysisService) GetSummary(ctx context.Context, fromTime, toTime int64) (*model.Summary, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	return s.repo.GetSummary(ctx, fromTime, toTime)
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}

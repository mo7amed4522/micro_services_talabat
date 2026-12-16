package server

import (
	"context"

	"talabat/common/errs"
	analysispb "talabat/services/analysis/api/v1/gen/go"
	"talabat/services/analysis/internal/model"
	"talabat/services/analysis/internal/service"
)

type AnalysisServiceServer struct {
	analysispb.UnimplementedAnalysisServiceServer
	svc *service.AnalysisService
}

func NewAnalysisServiceServer(svc *service.AnalysisService) *AnalysisServiceServer {
	return &AnalysisServiceServer{svc: svc}
}

func (s *AnalysisServiceServer) CreateDashboard(ctx context.Context, req *analysispb.CreateDashboardRequest) (*analysispb.Dashboard, error) {
	dashboard, err := s.svc.CreateDashboard(ctx, req.GetName(), req.GetDescription(), req.GetOwnerId(), req.GetConfigJson())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoDashboard(dashboard), nil
}

func (s *AnalysisServiceServer) GetDashboard(ctx context.Context, req *analysispb.GetDashboardRequest) (*analysispb.Dashboard, error) {
	dashboard, err := s.svc.GetDashboard(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoDashboard(dashboard), nil
}

func (s *AnalysisServiceServer) ListDashboards(ctx context.Context, req *analysispb.ListDashboardsRequest) (*analysispb.ListDashboardsResponse, error) {
	dashboards, total, page, pageSize, err := s.svc.ListDashboards(ctx, req.GetPage(), req.GetPageSize(), req.GetOwnerId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &analysispb.ListDashboardsResponse{
		Dashboards: make([]*analysispb.Dashboard, 0, len(dashboards)),
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
	}
	for i := range dashboards {
		resp.Dashboards = append(resp.Dashboards, toProtoDashboard(&dashboards[i]))
	}
	return resp, nil
}

func (s *AnalysisServiceServer) UpdateDashboard(ctx context.Context, req *analysispb.UpdateDashboardRequest) (*analysispb.Dashboard, error) {
	dashboard, err := s.svc.UpdateDashboard(ctx, req.GetId(), req.Name, req.Description, req.ConfigJson)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoDashboard(dashboard), nil
}

func (s *AnalysisServiceServer) DeleteDashboard(ctx context.Context, req *analysispb.DeleteDashboardRequest) (*analysispb.DeleteDashboardResponse, error) {
	if err := s.svc.DeleteDashboard(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &analysispb.DeleteDashboardResponse{Deleted: true}, nil
}

func (s *AnalysisServiceServer) GetSummary(ctx context.Context, req *analysispb.GetSummaryRequest) (*analysispb.Summary, error) {
	summary, err := s.svc.GetSummary(ctx, req.GetFromTime(), req.GetToTime())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoSummary(summary), nil
}

func toProtoDashboard(dashboard *model.Dashboard) *analysispb.Dashboard {
	return &analysispb.Dashboard{
		Id:          dashboard.ID,
		Name:        dashboard.Name,
		Description: dashboard.Description,
		OwnerId:     dashboard.OwnerID,
		ConfigJson:  dashboard.ConfigJSON,
		CreatedAt:   dashboard.CreatedAt.Unix(),
		UpdatedAt:   dashboard.UpdatedAt.Unix(),
	}
}

func toProtoSummary(summary *model.Summary) *analysispb.Summary {
	return &analysispb.Summary{
		TotalRevenueCents: summary.TotalRevenueCents,
		TotalOrders:       summary.TotalOrders,
		ActiveCustomers:   summary.ActiveCustomers,
		ActiveVendors:     summary.ActiveVendors,
		PendingPayments:   summary.PendingPayments,
		FromTime:          summary.FromTime,
		ToTime:            summary.ToTime,
	}
}

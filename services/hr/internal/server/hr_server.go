package server

import (
	"context"

	"talabat/common/errs"
	hrpb "talabat/services/hr/api/v1/gen/go"
	"talabat/services/hr/internal/model"
	"talabat/services/hr/internal/service"
)

type HRServer struct {
	hrpb.UnimplementedHRServiceServer
	svc *service.HRService
}

func NewHRServer(svc *service.HRService) *HRServer {
	return &HRServer{svc: svc}
}

func (s *HRServer) CreateLeaveRequest(ctx context.Context, req *hrpb.CreateLeaveRequestRequest) (*hrpb.LeaveRequest, error) {
	leaveRequest, err := s.svc.Create(ctx, req.GetEmployeeId(), req.GetType(), req.GetStartDate(), req.GetEndDate(), req.GetReason())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoLeaveRequest(leaveRequest), nil
}

func (s *HRServer) GetLeaveRequest(ctx context.Context, req *hrpb.GetLeaveRequestRequest) (*hrpb.LeaveRequest, error) {
	leaveRequest, err := s.svc.Get(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoLeaveRequest(leaveRequest), nil
}

func (s *HRServer) ListLeaveRequests(ctx context.Context, req *hrpb.ListLeaveRequestsRequest) (*hrpb.ListLeaveRequestsResponse, error) {
	requests, total, page, pageSize, err := s.svc.List(ctx, req.GetPage(), req.GetPageSize(), req.GetEmployeeId(), req.GetStatus())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &hrpb.ListLeaveRequestsResponse{
		LeaveRequests: make([]*hrpb.LeaveRequest, 0, len(requests)),
		Total:         total,
		Page:          page,
		PageSize:      pageSize,
	}
	for i := range requests {
		resp.LeaveRequests = append(resp.LeaveRequests, toProtoLeaveRequest(&requests[i]))
	}
	return resp, nil
}

func (s *HRServer) UpdateLeaveRequest(ctx context.Context, req *hrpb.UpdateLeaveRequestRequest) (*hrpb.LeaveRequest, error) {
	leaveRequest, err := s.svc.Update(ctx, req.GetId(), req.Type, req.StartDate, req.EndDate, req.Reason, req.Status)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoLeaveRequest(leaveRequest), nil
}

func (s *HRServer) DeleteLeaveRequest(ctx context.Context, req *hrpb.DeleteLeaveRequestRequest) (*hrpb.DeleteLeaveRequestResponse, error) {
	if err := s.svc.Delete(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &hrpb.DeleteLeaveRequestResponse{Deleted: true}, nil
}

func toProtoLeaveRequest(leaveRequest *model.LeaveRequest) *hrpb.LeaveRequest {
	return &hrpb.LeaveRequest{
		Id:         leaveRequest.ID,
		EmployeeId: leaveRequest.EmployeeID,
		Type:       leaveRequest.Type,
		StartDate:  leaveRequest.StartDate,
		EndDate:    leaveRequest.EndDate,
		Reason:     leaveRequest.Reason,
		Status:     leaveRequest.Status,
		CreatedAt:  leaveRequest.CreatedAt.Unix(),
		UpdatedAt:  leaveRequest.UpdatedAt.Unix(),
	}
}

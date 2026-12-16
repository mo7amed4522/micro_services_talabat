package server

import (
	"context"

	"talabat/common/errs"
	paymentpb "talabat/services/payment/api/v1/gen/go"
	"talabat/services/payment/internal/model"
	"talabat/services/payment/internal/service"
)

type PaymentServiceServer struct {
	paymentpb.UnimplementedPaymentServiceServer
	svc *service.PaymentService
}

func NewPaymentServiceServer(svc *service.PaymentService) *PaymentServiceServer {
	return &PaymentServiceServer{svc: svc}
}

func (s *PaymentServiceServer) CreatePaymentAttempt(ctx context.Context, req *paymentpb.CreatePaymentAttemptRequest) (*paymentpb.PaymentAttempt, error) {
	attempt, err := s.svc.CreatePaymentAttempt(ctx, req.GetOrderRef(), req.GetCustomerId(), req.GetAmountCents(), req.GetCurrency(), req.GetMethod())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoPaymentAttempt(attempt), nil
}

func (s *PaymentServiceServer) GetPaymentAttempt(ctx context.Context, req *paymentpb.GetPaymentAttemptRequest) (*paymentpb.PaymentAttempt, error) {
	attempt, err := s.svc.GetPaymentAttempt(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoPaymentAttempt(attempt), nil
}

func (s *PaymentServiceServer) ListPaymentAttempts(ctx context.Context, req *paymentpb.ListPaymentAttemptsRequest) (*paymentpb.ListPaymentAttemptsResponse, error) {
	attempts, total, page, pageSize, err := s.svc.ListPaymentAttempts(ctx, req.GetPage(), req.GetPageSize(), req.GetStatus(), req.GetCustomerId(), req.GetOrderRef())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &paymentpb.ListPaymentAttemptsResponse{
		Attempts:  make([]*paymentpb.PaymentAttempt, 0, len(attempts)),
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}
	for i := range attempts {
		resp.Attempts = append(resp.Attempts, toProtoPaymentAttempt(&attempts[i]))
	}
	return resp, nil
}

func (s *PaymentServiceServer) UpdatePaymentAttempt(ctx context.Context, req *paymentpb.UpdatePaymentAttemptRequest) (*paymentpb.PaymentAttempt, error) {
	attempt, err := s.svc.UpdatePaymentAttempt(ctx, req.GetId(), req.Status, req.ProviderRef)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoPaymentAttempt(attempt), nil
}

func (s *PaymentServiceServer) DeletePaymentAttempt(ctx context.Context, req *paymentpb.DeletePaymentAttemptRequest) (*paymentpb.DeletePaymentAttemptResponse, error) {
	if err := s.svc.DeletePaymentAttempt(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &paymentpb.DeletePaymentAttemptResponse{Deleted: true}, nil
}

func toProtoPaymentAttempt(attempt *model.PaymentAttempt) *paymentpb.PaymentAttempt {
	return &paymentpb.PaymentAttempt{
		Id:          attempt.ID,
		OrderRef:    attempt.OrderRef,
		CustomerId:  attempt.CustomerID,
		AmountCents: attempt.AmountCents,
		Currency:    attempt.Currency,
		Method:      attempt.Method,
		Status:      attempt.Status,
		ProviderRef: attempt.ProviderRef,
		CreatedAt:   attempt.CreatedAt.Unix(),
		UpdatedAt:   attempt.UpdatedAt.Unix(),
	}
}

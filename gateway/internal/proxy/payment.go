package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	paymentv1 "talabat/services/payment/api/v1/gen/go"
)

// PaymentServiceImpl implements the talabat.payment.v1.PaymentService server interface.
type PaymentServiceImpl struct {
	unimplemented paymentv1.UnimplementedPaymentServiceServer
	client          paymentv1.PaymentServiceClient
	conn              *grpc.ClientConn
}

// NewPaymentProxy creates a new PaymentProxy and returns a PaymentServiceImpl.
func NewPaymentProxy(addr string) (*PaymentServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &PaymentServiceImpl{
		unimplemented: paymentv1.UnimplementedPaymentServiceServer{},
		client:        paymentv1.NewPaymentServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *PaymentServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListPaymentAttempts implements the PaymentService.ListPaymentAttempts RPC.
func (p *PaymentServiceImpl) ListPaymentAttempts(ctx context.Context, req *paymentv1.ListPaymentAttemptsRequest) (*paymentv1.ListPaymentAttemptsResponse, error) {
	resp, err := p.client.ListPaymentAttempts(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetPaymentAttempt implements the PaymentService.GetPaymentAttempt RPC.
func (p *PaymentServiceImpl) GetPaymentAttempt(ctx context.Context, req *paymentv1.GetPaymentAttemptRequest) (*paymentv1.PaymentAttempt, error) {
	resp, err := p.client.GetPaymentAttempt(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreatePaymentAttempt implements the PaymentService.CreatePaymentAttempt RPC.
func (p *PaymentServiceImpl) CreatePaymentAttempt(ctx context.Context, req *paymentv1.CreatePaymentAttemptRequest) (*paymentv1.PaymentAttempt, error) {
	resp, err := p.client.CreatePaymentAttempt(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdatePaymentAttempt implements the PaymentService.UpdatePaymentAttempt RPC.
func (p *PaymentServiceImpl) UpdatePaymentAttempt(ctx context.Context, req *paymentv1.UpdatePaymentAttemptRequest) (*paymentv1.PaymentAttempt, error) {
	resp, err := p.client.UpdatePaymentAttempt(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeletePaymentAttempt implements the PaymentService.DeletePaymentAttempt RPC.
func (p *PaymentServiceImpl) DeletePaymentAttempt(ctx context.Context, req *paymentv1.DeletePaymentAttemptRequest) (*paymentv1.DeletePaymentAttemptResponse, error) {
	resp, err := p.client.DeletePaymentAttempt(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
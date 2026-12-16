package proxy

import (
	"encoding/json"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	paymentv1 "talabat/services/payment/api/v1/gen/go"
)

type PaymentProxy struct {
	client paymentv1.PaymentServiceClient
	conn   *grpc.ClientConn
}

func NewPaymentProxy(addr string) (*PaymentProxy, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &PaymentProxy{
		client: paymentv1.NewPaymentServiceClient(conn),
		conn:   conn,
	}, nil
}

func (p *PaymentProxy) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

func (p *PaymentProxy) ListPaymentAttempts(w http.ResponseWriter, r *http.Request, token string) {
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.ListPaymentAttempts(ctx, &paymentv1.ListPaymentAttemptsRequest{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *PaymentProxy) GetPaymentAttempt(w http.ResponseWriter, r *http.Request, token string) {
	id := r.URL.Query().Get("id")
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.GetPaymentAttempt(ctx, &paymentv1.GetPaymentAttemptRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *PaymentProxy) CreatePaymentAttempt(w http.ResponseWriter, r *http.Request, token string) {
	var req paymentv1.CreatePaymentAttemptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.CreatePaymentAttempt(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (p *PaymentProxy) UpdatePaymentAttempt(w http.ResponseWriter, r *http.Request, token string) {
	var req paymentv1.UpdatePaymentAttemptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.UpdatePaymentAttempt(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *PaymentProxy) DeletePaymentAttempt(w http.ResponseWriter, r *http.Request, token string) {
	id := r.URL.Query().Get("id")
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.DeletePaymentAttempt(ctx, &paymentv1.DeletePaymentAttemptRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

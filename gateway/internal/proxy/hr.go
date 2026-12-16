package proxy

import (
	"encoding/json"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	hrv1 "talabat/services/hr/api/v1/gen/go"
)

type HRProxy struct {
	client hrv1.HRServiceClient
	conn   *grpc.ClientConn
}

func NewHRProxy(addr string) (*HRProxy, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &HRProxy{
		client: hrv1.NewHRServiceClient(conn),
		conn:   conn,
	}, nil
}

func (p *HRProxy) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

func (p *HRProxy) ListLeaveRequests(w http.ResponseWriter, r *http.Request, token string) {
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.ListLeaveRequests(ctx, &hrv1.ListLeaveRequestsRequest{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *HRProxy) GetLeaveRequest(w http.ResponseWriter, r *http.Request, token string) {
	id := r.URL.Query().Get("id")
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.GetLeaveRequest(ctx, &hrv1.GetLeaveRequestRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *HRProxy) CreateLeaveRequest(w http.ResponseWriter, r *http.Request, token string) {
	var req hrv1.CreateLeaveRequestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.CreateLeaveRequest(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (p *HRProxy) UpdateLeaveRequest(w http.ResponseWriter, r *http.Request, token string) {
	var req hrv1.UpdateLeaveRequestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.UpdateLeaveRequest(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *HRProxy) DeleteLeaveRequest(w http.ResponseWriter, r *http.Request, token string) {
	id := r.URL.Query().Get("id")
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.DeleteLeaveRequest(ctx, &hrv1.DeleteLeaveRequestRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

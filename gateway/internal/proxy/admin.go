package proxy

import (
	"encoding/json"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	adminv1 "talabat/services/admin/api/v1/gen/go"
)

type AdminProxy struct {
	client adminv1.AdminServiceClient
	conn   *grpc.ClientConn
}

func NewAdminProxy(addr string) (*AdminProxy, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &AdminProxy{
		client: adminv1.NewAdminServiceClient(conn),
		conn:   conn,
	}, nil
}

func (p *AdminProxy) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

func (p *AdminProxy) ListAdmins(w http.ResponseWriter, r *http.Request, token string) {
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.ListAdmins(ctx, &adminv1.ListAdminsRequest{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *AdminProxy) GetAdmin(w http.ResponseWriter, r *http.Request, token string) {
	id := r.URL.Query().Get("id")
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.GetAdmin(ctx, &adminv1.GetAdminRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *AdminProxy) CreateAdmin(w http.ResponseWriter, r *http.Request, token string) {
	var req adminv1.CreateAdminRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.CreateAdmin(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (p *AdminProxy) UpdateAdmin(w http.ResponseWriter, r *http.Request, token string) {
	var req adminv1.UpdateAdminRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.UpdateAdmin(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *AdminProxy) DeleteAdmin(w http.ResponseWriter, r *http.Request, token string) {
	id := r.URL.Query().Get("id")
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.DeleteAdmin(ctx, &adminv1.DeleteAdminRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

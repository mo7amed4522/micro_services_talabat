package proxy

import (
	"encoding/json"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	accountantv1 "talabat/services/accountant/api/v1/gen/go"
)

type AccountantProxy struct {
	client accountantv1.AccountantServiceClient
	conn   *grpc.ClientConn
}

func NewAccountantProxy(addr string) (*AccountantProxy, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &AccountantProxy{
		client: accountantv1.NewAccountantServiceClient(conn),
		conn:   conn,
	}, nil
}

func (p *AccountantProxy) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

func (p *AccountantProxy) ListInvoices(w http.ResponseWriter, r *http.Request, token string) {
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.ListInvoices(ctx, &accountantv1.ListInvoicesRequest{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *AccountantProxy) GetInvoice(w http.ResponseWriter, r *http.Request, token string) {
	id := r.URL.Query().Get("id")
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.GetInvoice(ctx, &accountantv1.GetInvoiceRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *AccountantProxy) CreateInvoice(w http.ResponseWriter, r *http.Request, token string) {
	var req accountantv1.CreateInvoiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.CreateInvoice(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (p *AccountantProxy) UpdateInvoice(w http.ResponseWriter, r *http.Request, token string) {
	var req accountantv1.UpdateInvoiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.UpdateInvoice(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *AccountantProxy) DeleteInvoice(w http.ResponseWriter, r *http.Request, token string) {
	id := r.URL.Query().Get("id")
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.DeleteInvoice(ctx, &accountantv1.DeleteInvoiceRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

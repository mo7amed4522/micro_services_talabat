package proxy

import (
	"encoding/json"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	productv1 "talabat/services/product/api/v1/gen/go"
)

type ProductProxy struct {
	client productv1.ProductServiceClient
	conn   *grpc.ClientConn
}

func NewProductProxy(addr string) (*ProductProxy, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &ProductProxy{
		client: productv1.NewProductServiceClient(conn),
		conn:   conn,
	}, nil
}

func (p *ProductProxy) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

func (p *ProductProxy) ListProducts(w http.ResponseWriter, r *http.Request, token string) {
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.ListProducts(ctx, &productv1.ListProductsRequest{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *ProductProxy) GetProduct(w http.ResponseWriter, r *http.Request, token string) {
	id := r.URL.Query().Get("id")
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.GetProduct(ctx, &productv1.GetProductRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *ProductProxy) CreateProduct(w http.ResponseWriter, r *http.Request, token string) {
	var req productv1.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.CreateProduct(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (p *ProductProxy) UpdateProduct(w http.ResponseWriter, r *http.Request, token string) {
	var req productv1.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.UpdateProduct(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (p *ProductProxy) DeleteProduct(w http.ResponseWriter, r *http.Request, token string) {
	id := r.URL.Query().Get("id")
	ctx := metadata.NewOutgoingContext(r.Context(), metadata.Pairs("authorization", "Bearer "+token))
	resp, err := p.client.DeleteProduct(ctx, &productv1.DeleteProductRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

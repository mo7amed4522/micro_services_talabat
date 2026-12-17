package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	productv1 "talabat/services/product/api/v1/gen/go"
)

// ProductServiceImpl implements the talabat.product.v1.ProductService server interface.
type ProductServiceImpl struct {
	unimplemented productv1.UnimplementedProductServiceServer
	client          productv1.ProductServiceClient
	conn              *grpc.ClientConn
}

// NewProductProxy creates a new ProductProxy and returns a ProductServiceImpl.
func NewProductProxy(addr string) (*ProductServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &ProductServiceImpl{
		unimplemented: productv1.UnimplementedProductServiceServer{},
		client:        productv1.NewProductServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *ProductServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListProducts implements the ProductService.ListProducts RPC.
func (p *ProductServiceImpl) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsResponse, error) {
	resp, err := p.client.ListProducts(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetProduct implements the ProductService.GetProduct RPC.
func (p *ProductServiceImpl) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.Product, error) {
	resp, err := p.client.GetProduct(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateProduct implements the ProductService.CreateProduct RPC.
func (p *ProductServiceImpl) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.Product, error) {
	resp, err := p.client.CreateProduct(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateProduct implements the ProductService.UpdateProduct RPC.
func (p *ProductServiceImpl) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.Product, error) {
	resp, err := p.client.UpdateProduct(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteProduct implements the ProductService.DeleteProduct RPC.
func (p *ProductServiceImpl) DeleteProduct(ctx context.Context, req *productv1.DeleteProductRequest) (*productv1.DeleteProductResponse, error) {
	resp, err := p.client.DeleteProduct(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
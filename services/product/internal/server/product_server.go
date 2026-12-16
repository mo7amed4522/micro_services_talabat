package server

import (
	"context"

	"talabat/common/errs"
	productpb "talabat/services/product/api/v1/gen/go"
	"talabat/services/product/internal/model"
	"talabat/services/product/internal/service"
)

type ProductServiceServer struct {
	productpb.UnimplementedProductServiceServer
	svc *service.ProductService
}

func NewProductServiceServer(svc *service.ProductService) *ProductServiceServer {
	return &ProductServiceServer{svc: svc}
}

func (s *ProductServiceServer) CreateProduct(ctx context.Context, req *productpb.CreateProductRequest) (*productpb.Product, error) {
	product, err := s.svc.CreateProduct(ctx, req.GetName(), req.GetDescription(), req.GetCategoryId(), req.GetVendorId(), req.GetPriceCents(), req.GetCurrency(), req.GetSku())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoProduct(product), nil
}

func (s *ProductServiceServer) GetProduct(ctx context.Context, req *productpb.GetProductRequest) (*productpb.Product, error) {
	product, err := s.svc.GetProduct(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoProduct(product), nil
}

func (s *ProductServiceServer) ListProducts(ctx context.Context, req *productpb.ListProductsRequest) (*productpb.ListProductsResponse, error) {
	products, total, page, pageSize, err := s.svc.ListProducts(ctx, req.GetPage(), req.GetPageSize(), req.GetCategoryId(), req.GetVendorId(), req.GetActive())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &productpb.ListProductsResponse{
		Products:      make([]*productpb.Product, 0, len(products)),
		Total:         total,
		Page:          page,
		PageSize:      pageSize,
	}
	for i := range products {
		resp.Products = append(resp.Products, toProtoProduct(&products[i]))
	}
	return resp, nil
}

func (s *ProductServiceServer) UpdateProduct(ctx context.Context, req *productpb.UpdateProductRequest) (*productpb.Product, error) {
	product, err := s.svc.UpdateProduct(ctx, req.GetId(), req.Name, req.Description, req.CategoryId, req.PriceCents, req.Currency, req.Sku, req.Active)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoProduct(product), nil
}

func (s *ProductServiceServer) DeleteProduct(ctx context.Context, req *productpb.DeleteProductRequest) (*productpb.DeleteProductResponse, error) {
	if err := s.svc.DeleteProduct(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &productpb.DeleteProductResponse{Deleted: true}, nil
}

func toProtoProduct(product *model.Product) *productpb.Product {
	return &productpb.Product{
		Id:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		CategoryId:  product.CategoryID,
		VendorId:    product.VendorID,
		PriceCents:  product.PriceCents,
		Currency:    product.Currency,
		Sku:         product.SKU,
		Active:      product.Active,
		CreatedAt:   product.CreatedAt.Unix(),
		UpdatedAt:   product.UpdatedAt.Unix(),
	}
}

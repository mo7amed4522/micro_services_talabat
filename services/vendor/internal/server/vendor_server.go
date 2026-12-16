package server

import (
	"context"

	"talabat/common/errs"
	vendorv1 "talabat/services/vendor-service/api/v1/gen/go"
	"talabat/services/vendor-service/internal/model"
	"talabat/services/vendor-service/internal/service"
)

type VendorServer struct {
	vendorv1.UnimplementedVendorServiceServer
	svc *service.VendorService
}

func NewVendorServer(svc *service.VendorService) *VendorServer {
	return &VendorServer{svc: svc}
}

func (s *VendorServer) CreateVendor(ctx context.Context, req *vendorv1.CreateVendorRequest) (*vendorv1.Vendor, error) {
	vendor, err := s.svc.Create(ctx, req.GetOwnerUserId(), req.GetName(), req.GetDescription(), req.GetEmail(), req.GetPhone(), req.GetAddress())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoVendor(vendor), nil
}

func (s *VendorServer) GetVendor(ctx context.Context, req *vendorv1.GetVendorRequest) (*vendorv1.Vendor, error) {
	vendor, err := s.svc.Get(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoVendor(vendor), nil
}

func (s *VendorServer) ListVendors(ctx context.Context, req *vendorv1.ListVendorsRequest) (*vendorv1.ListVendorsResponse, error) {
	vendors, total, page, pageSize, err := s.svc.List(ctx, req.GetPage(), req.GetPageSize(), req.GetStatus(), req.GetQuery())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &vendorv1.ListVendorsResponse{
		Vendors:  make([]*vendorv1.Vendor, 0, len(vendors)),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
	for i := range vendors {
		resp.Vendors = append(resp.Vendors, toProtoVendor(&vendors[i]))
	}
	return resp, nil
}

func (s *VendorServer) UpdateVendor(ctx context.Context, req *vendorv1.UpdateVendorRequest) (*vendorv1.Vendor, error) {
	vendor, err := s.svc.Update(ctx, req.GetId(), req.Name, req.Description, req.Email, req.Phone, req.Address, req.Status)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoVendor(vendor), nil
}

func (s *VendorServer) DeleteVendor(ctx context.Context, req *vendorv1.DeleteVendorRequest) (*vendorv1.DeleteVendorResponse, error) {
	if err := s.svc.Delete(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &vendorv1.DeleteVendorResponse{Deleted: true}, nil
}

func toProtoVendor(vendor *model.Vendor) *vendorv1.Vendor {
	return &vendorv1.Vendor{
		Id:          vendor.ID,
		OwnerUserId: vendor.OwnerUserID,
		Name:        vendor.Name,
		Description: vendor.Description,
		Email:       vendor.Email,
		Phone:       vendor.Phone,
		Address:     vendor.Address,
		Status:      vendor.Status,
		CreatedAt:   vendor.CreatedAt.Unix(),
		UpdatedAt:   vendor.UpdatedAt.Unix(),
	}
}

package server

import (
	"context"

	"talabat/common/errs"
	customerv1 "talabat/services/customer/api/v1/gen/go"
	"talabat/services/customer/internal/model"
	"talabat/services/customer/internal/service"
)

type CustomerServer struct {
	customerv1.UnimplementedCustomerServiceServer
	svc *service.CustomerService
}

func NewCustomerServer(svc *service.CustomerService) *CustomerServer {
	return &CustomerServer{svc: svc}
}

func (s *CustomerServer) CreateCustomer(ctx context.Context, req *customerv1.CreateCustomerRequest) (*customerv1.Customer, error) {
	customer, err := s.svc.Create(ctx, req.GetUserId(), req.GetFirstName(), req.GetLastName(), req.GetEmail(), req.GetPhone(), req.GetAddress())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoCustomer(customer), nil
}

func (s *CustomerServer) GetCustomer(ctx context.Context, req *customerv1.GetCustomerRequest) (*customerv1.Customer, error) {
	customer, err := s.svc.Get(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoCustomer(customer), nil
}

func (s *CustomerServer) ListCustomers(ctx context.Context, req *customerv1.ListCustomersRequest) (*customerv1.ListCustomersResponse, error) {
	customers, total, page, pageSize, err := s.svc.List(ctx, req.GetPage(), req.GetPageSize(), req.GetQuery(), req.GetActive())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &customerv1.ListCustomersResponse{
		Customers: make([]*customerv1.Customer, 0, len(customers)),
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}
	for i := range customers {
		resp.Customers = append(resp.Customers, toProtoCustomer(&customers[i]))
	}
	return resp, nil
}

func (s *CustomerServer) UpdateCustomer(ctx context.Context, req *customerv1.UpdateCustomerRequest) (*customerv1.Customer, error) {
	customer, err := s.svc.Update(ctx, req.GetId(), req.FirstName, req.LastName, req.Email, req.Phone, req.Address, req.Active)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoCustomer(customer), nil
}

func (s *CustomerServer) DeleteCustomer(ctx context.Context, req *customerv1.DeleteCustomerRequest) (*customerv1.DeleteCustomerResponse, error) {
	if err := s.svc.Delete(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &customerv1.DeleteCustomerResponse{Deleted: true}, nil
}

func toProtoCustomer(customer *model.Customer) *customerv1.Customer {
	return &customerv1.Customer{
		Id:        customer.ID,
		UserId:    customer.UserID,
		FirstName: customer.FirstName,
		LastName:  customer.LastName,
		Email:     customer.Email,
		Phone:     customer.Phone,
		Address:   customer.Address,
		Active:    customer.Active,
		CreatedAt: customer.CreatedAt.Unix(),
		UpdatedAt: customer.UpdatedAt.Unix(),
	}
}

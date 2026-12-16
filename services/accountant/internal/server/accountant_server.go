package server

import (
	"context"

	"talabat/common/errs"
	accountantpb "talabat/services/accountant/api/v1/gen/go"
	"talabat/services/accountant/internal/model"
	"talabat/services/accountant/internal/service"
)

type AccountantServiceServer struct {
	accountantpb.UnimplementedAccountantServiceServer
	svc *service.AccountantService
}

func NewAccountantServiceServer(svc *service.AccountantService) *AccountantServiceServer {
	return &AccountantServiceServer{svc: svc}
}

func (s *AccountantServiceServer) CreateInvoice(ctx context.Context, req *accountantpb.CreateInvoiceRequest) (*accountantpb.Invoice, error) {
	invoice, err := s.svc.CreateInvoice(ctx, req.GetNumber(), req.GetCustomerId(), req.GetAmountCents(), req.GetCurrency(), req.GetDueAt())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoInvoice(invoice), nil
}

func (s *AccountantServiceServer) GetInvoice(ctx context.Context, req *accountantpb.GetInvoiceRequest) (*accountantpb.Invoice, error) {
	invoice, err := s.svc.GetInvoice(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoInvoice(invoice), nil
}

func (s *AccountantServiceServer) ListInvoices(ctx context.Context, req *accountantpb.ListInvoicesRequest) (*accountantpb.ListInvoicesResponse, error) {
	invoices, total, page, pageSize, err := s.svc.ListInvoices(ctx, req.GetPage(), req.GetPageSize(), req.GetCustomerId(), req.GetStatus())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &accountantpb.ListInvoicesResponse{
		Invoices:  make([]*accountantpb.Invoice, 0, len(invoices)),
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}
	for i := range invoices {
		resp.Invoices = append(resp.Invoices, toProtoInvoice(&invoices[i]))
	}
	return resp, nil
}

func (s *AccountantServiceServer) UpdateInvoice(ctx context.Context, req *accountantpb.UpdateInvoiceRequest) (*accountantpb.Invoice, error) {
	invoice, err := s.svc.UpdateInvoice(ctx, req.GetId(), req.AmountCents, req.Status, req.DueAt)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoInvoice(invoice), nil
}

func (s *AccountantServiceServer) DeleteInvoice(ctx context.Context, req *accountantpb.DeleteInvoiceRequest) (*accountantpb.DeleteInvoiceResponse, error) {
	if err := s.svc.DeleteInvoice(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &accountantpb.DeleteInvoiceResponse{Deleted: true}, nil
}

func (s *AccountantServiceServer) CreateLedgerEntry(ctx context.Context, req *accountantpb.CreateLedgerEntryRequest) (*accountantpb.LedgerEntry, error) {
	entry, err := s.svc.CreateLedgerEntry(ctx, req.GetReference(), req.GetAccount(), req.GetAmountCents(), req.GetCurrency(), req.GetDirection())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoLedgerEntry(entry), nil
}

func (s *AccountantServiceServer) GetLedgerEntry(ctx context.Context, req *accountantpb.GetLedgerEntryRequest) (*accountantpb.LedgerEntry, error) {
	entry, err := s.svc.GetLedgerEntry(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoLedgerEntry(entry), nil
}

func (s *AccountantServiceServer) ListLedgerEntries(ctx context.Context, req *accountantpb.ListLedgerEntriesRequest) (*accountantpb.ListLedgerEntriesResponse, error) {
	entries, total, page, pageSize, err := s.svc.ListLedgerEntries(ctx, req.GetPage(), req.GetPageSize(), req.GetAccount(), req.GetReference())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &accountantpb.ListLedgerEntriesResponse{
		Entries:   make([]*accountantpb.LedgerEntry, 0, len(entries)),
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}
	for i := range entries {
		resp.Entries = append(resp.Entries, toProtoLedgerEntry(&entries[i]))
	}
	return resp, nil
}

func (s *AccountantServiceServer) UpdateLedgerEntry(ctx context.Context, req *accountantpb.UpdateLedgerEntryRequest) (*accountantpb.LedgerEntry, error) {
	entry, err := s.svc.UpdateLedgerEntry(ctx, req.GetId(), req.Account, req.AmountCents, req.Direction)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoLedgerEntry(entry), nil
}

func (s *AccountantServiceServer) DeleteLedgerEntry(ctx context.Context, req *accountantpb.DeleteLedgerEntryRequest) (*accountantpb.DeleteLedgerEntryResponse, error) {
	if err := s.svc.DeleteLedgerEntry(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &accountantpb.DeleteLedgerEntryResponse{Deleted: true}, nil
}

func toProtoInvoice(invoice *model.Invoice) *accountantpb.Invoice {
	return &accountantpb.Invoice{
		Id:          invoice.ID,
		Number:      invoice.Number,
		CustomerId:  invoice.CustomerID,
		AmountCents: invoice.AmountCents,
		Currency:    invoice.Currency,
		Status:      invoice.Status,
		IssuedAt:    invoice.IssuedAt,
		DueAt:       invoice.DueAt,
		CreatedAt:   invoice.CreatedAt.Unix(),
		UpdatedAt:   invoice.UpdatedAt.Unix(),
	}
}

func toProtoLedgerEntry(entry *model.LedgerEntry) *accountantpb.LedgerEntry {
	return &accountantpb.LedgerEntry{
		Id:          entry.ID,
		Reference:   entry.Reference,
		Account:     entry.Account,
		AmountCents: entry.AmountCents,
		Currency:    entry.Currency,
		Direction:   entry.Direction,
		CreatedAt:   entry.CreatedAt.Unix(),
		UpdatedAt:   entry.UpdatedAt.Unix(),
	}
}

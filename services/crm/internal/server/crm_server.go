package server

import (
	"context"

	"talabat/common/errs"
	crmpb "talabat/services/crm/api/v1/gen/go"
	"talabat/services/crm/internal/model"
	"talabat/services/crm/internal/service"
)

type CRMServiceServer struct {
	crmpb.UnimplementedCRMServiceServer
	svc *service.CRMService
}

func NewCRMServiceServer(svc *service.CRMService) *CRMServiceServer {
	return &CRMServiceServer{svc: svc}
}

func (s *CRMServiceServer) CreateLead(ctx context.Context, req *crmpb.CreateLeadRequest) (*crmpb.Lead, error) {
	lead, err := s.svc.CreateLead(ctx, req.GetCustomerId(), req.GetName(), req.GetEmail(), req.GetPhone(), req.GetCompany(), req.GetSource(), req.GetAssignedTo())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoLead(lead), nil
}

func (s *CRMServiceServer) GetLead(ctx context.Context, req *crmpb.GetLeadRequest) (*crmpb.Lead, error) {
	lead, err := s.svc.GetLead(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoLead(lead), nil
}

func (s *CRMServiceServer) ListLeads(ctx context.Context, req *crmpb.ListLeadsRequest) (*crmpb.ListLeadsResponse, error) {
	leads, total, page, pageSize, err := s.svc.ListLeads(ctx, req.GetPage(), req.GetPageSize(), req.GetStatus(), req.GetAssignedTo())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &crmpb.ListLeadsResponse{
		Leads:    make([]*crmpb.Lead, 0, len(leads)),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
	for i := range leads {
		resp.Leads = append(resp.Leads, toProtoLead(&leads[i]))
	}
	return resp, nil
}

func (s *CRMServiceServer) UpdateLead(ctx context.Context, req *crmpb.UpdateLeadRequest) (*crmpb.Lead, error) {
	lead, err := s.svc.UpdateLead(ctx, req.GetId(), req.Name, req.Email, req.Phone, req.Company, req.Status, req.AssignedTo)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoLead(lead), nil
}

func (s *CRMServiceServer) DeleteLead(ctx context.Context, req *crmpb.DeleteLeadRequest) (*crmpb.DeleteLeadResponse, error) {
	if err := s.svc.DeleteLead(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &crmpb.DeleteLeadResponse{Deleted: true}, nil
}

func (s *CRMServiceServer) CreateInteraction(ctx context.Context, req *crmpb.CreateInteractionRequest) (*crmpb.Interaction, error) {
	interaction, err := s.svc.CreateInteraction(ctx, req.GetLeadId(), req.GetChannel(), req.GetNote())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoInteraction(interaction), nil
}

func (s *CRMServiceServer) ListInteractions(ctx context.Context, req *crmpb.ListInteractionsRequest) (*crmpb.ListInteractionsResponse, error) {
	interactions, total, page, pageSize, err := s.svc.ListInteractions(ctx, req.GetPage(), req.GetPageSize(), req.GetLeadId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &crmpb.ListInteractionsResponse{
		Interactions: make([]*crmpb.Interaction, 0, len(interactions)),
		Total:        total,
		Page:         page,
		PageSize:     pageSize,
	}
	for i := range interactions {
		resp.Interactions = append(resp.Interactions, toProtoInteraction(&interactions[i]))
	}
	return resp, nil
}

func toProtoLead(lead *model.Lead) *crmpb.Lead {
	return &crmpb.Lead{
		Id:         lead.ID,
		CustomerId: lead.CustomerID,
		Name:       lead.Name,
		Email:      lead.Email,
		Phone:      lead.Phone,
		Company:    lead.Company,
		Source:     lead.Source,
		Status:     lead.Status,
		AssignedTo: lead.AssignedTo,
		CreatedAt:  lead.CreatedAt.Unix(),
		UpdatedAt:  lead.UpdatedAt.Unix(),
	}
}

func toProtoInteraction(interaction *model.Interaction) *crmpb.Interaction {
	return &crmpb.Interaction{
		Id:        interaction.ID,
		LeadId:    interaction.LeadID,
		Channel:   interaction.Channel,
		Note:      interaction.Note,
		OwnerId:   interaction.OwnerID,
		CreatedAt: interaction.CreatedAt.Unix(),
	}
}

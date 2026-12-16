package server

import (
	"context"

	"talabat/common/errs"
	inventorypb "talabat/services/inventory/api/v1/gen/go"
	"talabat/services/inventory/internal/model"
	"talabat/services/inventory/internal/service"
)

type InventoryServiceServer struct {
	inventorypb.UnimplementedInventoryServiceServer
	svc *service.InventoryService
}

func NewInventoryServiceServer(svc *service.InventoryService) *InventoryServiceServer {
	return &InventoryServiceServer{svc: svc}
}

func (s *InventoryServiceServer) CreateItem(ctx context.Context, req *inventorypb.CreateItemRequest) (*inventorypb.InventoryItem, error) {
	item, err := s.svc.CreateItem(ctx, req.GetProductId(), req.GetVendorId(), req.GetWarehouse(), req.GetQuantity())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoInventoryItem(item), nil
}

func (s *InventoryServiceServer) GetItem(ctx context.Context, req *inventorypb.GetItemRequest) (*inventorypb.InventoryItem, error) {
	item, err := s.svc.GetItem(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoInventoryItem(item), nil
}

func (s *InventoryServiceServer) ListItems(ctx context.Context, req *inventorypb.ListItemsRequest) (*inventorypb.ListItemsResponse, error) {
	items, total, page, pageSize, err := s.svc.ListItems(ctx, req.GetPage(), req.GetPageSize(), req.GetProductId(), req.GetVendorId(), req.GetWarehouse())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &inventorypb.ListItemsResponse{
		Items:     make([]*inventorypb.InventoryItem, 0, len(items)),
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}
	for i := range items {
		resp.Items = append(resp.Items, toProtoInventoryItem(&items[i]))
	}
	return resp, nil
}

func (s *InventoryServiceServer) UpdateItem(ctx context.Context, req *inventorypb.UpdateItemRequest) (*inventorypb.InventoryItem, error) {
	item, err := s.svc.UpdateItem(ctx, req.GetId(), req.Warehouse, req.Quantity, req.Reserved)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoInventoryItem(item), nil
}

func (s *InventoryServiceServer) DeleteItem(ctx context.Context, req *inventorypb.DeleteItemRequest) (*inventorypb.DeleteItemResponse, error) {
	if err := s.svc.DeleteItem(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &inventorypb.DeleteItemResponse{Deleted: true}, nil
}

func (s *InventoryServiceServer) AdjustStock(ctx context.Context, req *inventorypb.AdjustStockRequest) (*inventorypb.InventoryItem, error) {
	item, err := s.svc.AdjustStock(ctx, req.GetId(), req.GetDelta(), req.GetReason())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoInventoryItem(item), nil
}

func toProtoInventoryItem(item *model.InventoryItem) *inventorypb.InventoryItem {
	return &inventorypb.InventoryItem{
		Id:        item.ID,
		ProductId: item.ProductID,
		VendorId:  item.VendorID,
		Warehouse: item.Warehouse,
		Quantity:  item.Quantity,
		Reserved:  item.Reserved,
		CreatedAt: item.CreatedAt.Unix(),
		UpdatedAt: item.UpdatedAt.Unix(),
	}
}

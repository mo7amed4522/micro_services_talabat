package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	inventoryv1 "talabat/services/inventory/api/v1/gen/go"
)

// InventoryServiceImpl implements the talabat.inventory.v1.InventoryService server interface.
type InventoryServiceImpl struct {
	unimplemented inventoryv1.UnimplementedInventoryServiceServer
	client          inventoryv1.InventoryServiceClient
	conn              *grpc.ClientConn
}

// NewInventoryProxy creates a new InventoryProxy and returns a InventoryServiceImpl.
func NewInventoryProxy(addr string) (*InventoryServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &InventoryServiceImpl{
		unimplemented: inventoryv1.UnimplementedInventoryServiceServer{},
		client:        inventoryv1.NewInventoryServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *InventoryServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListItems implements the InventoryService.ListItems RPC.
func (p *InventoryServiceImpl) ListItems(ctx context.Context, req *inventoryv1.ListItemsRequest) (*inventoryv1.ListItemsResponse, error) {
	resp, err := p.client.ListItems(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetItem implements the InventoryService.GetItem RPC.
func (p *InventoryServiceImpl) GetItem(ctx context.Context, req *inventoryv1.GetItemRequest) (*inventoryv1.InventoryItem, error) {
	resp, err := p.client.GetItem(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateItem implements the InventoryService.CreateItem RPC.
func (p *InventoryServiceImpl) CreateItem(ctx context.Context, req *inventoryv1.CreateItemRequest) (*inventoryv1.InventoryItem, error) {
	resp, err := p.client.CreateItem(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateItem implements the InventoryService.UpdateItem RPC.
func (p *InventoryServiceImpl) UpdateItem(ctx context.Context, req *inventoryv1.UpdateItemRequest) (*inventoryv1.InventoryItem, error) {
	resp, err := p.client.UpdateItem(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteItem implements the InventoryService.DeleteItem RPC.
func (p *InventoryServiceImpl) DeleteItem(ctx context.Context, req *inventoryv1.DeleteItemRequest) (*inventoryv1.DeleteItemResponse, error) {
	resp, err := p.client.DeleteItem(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
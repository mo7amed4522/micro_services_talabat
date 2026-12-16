package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	contentv1 "talabat/services/content/api/v1/gen/go"
)

// ContentServiceImpl implements the talabat.content.v1.ContentService server interface.
type ContentServiceImpl struct {
	unimplemented contentv1.UnimplementedContentServiceServer
	client          contentv1.ContentServiceClient
	conn              *grpc.ClientConn
}

// NewContentProxy creates a new ContentProxy and returns a ContentServiceImpl.
func NewContentProxy(addr string) (*ContentServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &ContentServiceImpl{
		unimplemented: contentv1.UnimplementedContentServiceServer{},
		client:        contentv1.NewContentServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *ContentServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListContents implements the ContentService.ListContents RPC.
func (p *ContentServiceImpl) ListContents(ctx context.Context, req *contentv1.ListContentsRequest) (*contentv1.ListContentsResponse, error) {
	resp, err := p.client.ListContents(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetContent implements the ContentService.GetContent RPC.
func (p *ContentServiceImpl) GetContent(ctx context.Context, req *contentv1.GetContentRequest) (*contentv1.Content, error) {
	resp, err := p.client.GetContent(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateContent implements the ContentService.CreateContent RPC.
func (p *ContentServiceImpl) CreateContent(ctx context.Context, req *contentv1.CreateContentRequest) (*contentv1.Content, error) {
	resp, err := p.client.CreateContent(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateContent implements the ContentService.UpdateContent RPC.
func (p *ContentServiceImpl) UpdateContent(ctx context.Context, req *contentv1.UpdateContentRequest) (*contentv1.Content, error) {
	resp, err := p.client.UpdateContent(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteContent implements the ContentService.DeleteContent RPC.
func (p *ContentServiceImpl) DeleteContent(ctx context.Context, req *contentv1.DeleteContentRequest) (*contentv1.DeleteContentResponse, error) {
	resp, err := p.client.DeleteContent(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
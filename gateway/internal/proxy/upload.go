package proxy

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	uploadv1 "talabat/services/upload/api/v1/gen/go"
)

// UploadServiceImpl implements the talabat.upload.v1.UploadService server interface.
type UploadServiceImpl struct {
	unimplemented uploadv1.UnimplementedUploadServiceServer
	client          uploadv1.UploadServiceClient
	conn              *grpc.ClientConn
}

// NewUploadProxy creates a new UploadProxy and returns a UploadServiceImpl.
func NewUploadProxy(addr string) (*UploadServiceImpl, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &UploadServiceImpl{
		unimplemented: uploadv1.UnimplementedUploadServiceServer{},
		client:        uploadv1.NewUploadServiceClient(conn),
		conn:          conn,
	}, nil
}

func (p *UploadServiceImpl) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// ListFiles implements the UploadService.ListFiles RPC.
func (p *UploadServiceImpl) ListFiles(ctx context.Context, req *uploadv1.ListFilesRequest) (*uploadv1.ListFilesResponse, error) {
	resp, err := p.client.ListFiles(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetFile implements the UploadService.GetFile RPC.
func (p *UploadServiceImpl) GetFile(ctx context.Context, req *uploadv1.GetFileRequest) (*uploadv1.UploadedFile, error) {
	resp, err := p.client.GetFile(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteFile implements the UploadService.DeleteFile RPC.
func (p *UploadServiceImpl) DeleteFile(ctx context.Context, req *uploadv1.DeleteFileRequest) (*uploadv1.DeleteFileResponse, error) {
	resp, err := p.client.DeleteFile(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
package server

import (
	"context"

	"talabat/common/errs"
	uploadpb "talabat/services/upload/api/v1/gen/go"
	"talabat/services/upload/internal/model"
	"talabat/services/upload/internal/service"
)

type UploadServiceServer struct {
	uploadpb.UnimplementedUploadServiceServer
	svc *service.UploadService
}

func NewUploadServiceServer(svc *service.UploadService) *UploadServiceServer {
	return &UploadServiceServer{svc: svc}
}

func (s *UploadServiceServer) UploadFile(ctx context.Context, req *uploadpb.UploadFileRequest) (*uploadpb.UploadedFile, error) {
	file, err := s.svc.CreateFile(ctx, "", req.GetFileName(), req.GetMimeType(), int64(len(req.GetContent())))
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoUploadedFile(file), nil
}

func (s *UploadServiceServer) GetFile(ctx context.Context, req *uploadpb.GetFileRequest) (*uploadpb.UploadedFile, error) {
	file, err := s.svc.GetFile(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoUploadedFile(file), nil
}

func (s *UploadServiceServer) ListFiles(ctx context.Context, req *uploadpb.ListFilesRequest) (*uploadpb.ListFilesResponse, error) {
	files, total, page, pageSize, err := s.svc.ListFiles(ctx, req.GetPage(), req.GetPageSize(), req.GetOwnerId(), req.GetMimeType())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &uploadpb.ListFilesResponse{
		Files:     make([]*uploadpb.UploadedFile, 0, len(files)),
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}
	for i := range files {
		resp.Files = append(resp.Files, toProtoUploadedFile(&files[i]))
	}
	return resp, nil
}

func (s *UploadServiceServer) DeleteFile(ctx context.Context, req *uploadpb.DeleteFileRequest) (*uploadpb.DeleteFileResponse, error) {
	if err := s.svc.DeleteFile(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &uploadpb.DeleteFileResponse{Deleted: true}, nil
}

func toProtoUploadedFile(file *model.UploadedFile) *uploadpb.UploadedFile {
	return &uploadpb.UploadedFile{
		Id:        file.ID,
		OwnerId:   file.OwnerID,
		FileName:  file.FileName,
		MimeType:  file.MimeType,
		SizeBytes: file.SizeBytes,
		Url:       file.URL,
		CreatedAt: file.CreatedAt.Unix(),
		UpdatedAt: file.UpdatedAt.Unix(),
	}
}

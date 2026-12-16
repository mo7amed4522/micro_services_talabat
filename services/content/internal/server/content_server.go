package server

import (
	"context"

	"talabat/common/errs"
	contentpb "talabat/services/content/api/v1/gen/go"
	"talabat/services/content/internal/model"
	"talabat/services/content/internal/service"
)

type ContentServiceServer struct {
	contentpb.UnimplementedContentServiceServer
	svc *service.ContentService
}

func NewContentServiceServer(svc *service.ContentService) *ContentServiceServer {
	return &ContentServiceServer{svc: svc}
}

func (s *ContentServiceServer) CreateContent(ctx context.Context, req *contentpb.CreateContentRequest) (*contentpb.Content, error) {
	content, err := s.svc.CreateContent(ctx, req.GetSlug(), req.GetTitle(), req.GetBody(), req.GetAuthorId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoContent(content), nil
}

func (s *ContentServiceServer) GetContent(ctx context.Context, req *contentpb.GetContentRequest) (*contentpb.Content, error) {
	content, err := s.svc.GetContent(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoContent(content), nil
}

func (s *ContentServiceServer) GetContentBySlug(ctx context.Context, req *contentpb.GetContentBySlugRequest) (*contentpb.Content, error) {
	content, err := s.svc.GetContentBySlug(ctx, req.GetSlug())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoContent(content), nil
}

func (s *ContentServiceServer) ListContents(ctx context.Context, req *contentpb.ListContentsRequest) (*contentpb.ListContentsResponse, error) {
	contents, total, page, pageSize, err := s.svc.ListContents(ctx, req.GetPage(), req.GetPageSize(), req.GetStatus(), req.GetQuery())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &contentpb.ListContentsResponse{
		Contents: make([]*contentpb.Content, 0, len(contents)),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
	for i := range contents {
		resp.Contents = append(resp.Contents, toProtoContent(&contents[i]))
	}
	return resp, nil
}

func (s *ContentServiceServer) UpdateContent(ctx context.Context, req *contentpb.UpdateContentRequest) (*contentpb.Content, error) {
	content, err := s.svc.UpdateContent(ctx, req.GetId(), req.Slug, req.Title, req.Body, req.Status, req.PublishedAt)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoContent(content), nil
}

func (s *ContentServiceServer) DeleteContent(ctx context.Context, req *contentpb.DeleteContentRequest) (*contentpb.DeleteContentResponse, error) {
	if err := s.svc.DeleteContent(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &contentpb.DeleteContentResponse{Deleted: true}, nil
}

func toProtoContent(content *model.Content) *contentpb.Content {
	return &contentpb.Content{
		Id:          content.ID,
		Slug:        content.Slug,
		Title:       content.Title,
		Body:        content.Body,
		Status:      content.Status,
		AuthorId:    content.AuthorID,
		PublishedAt: content.PublishedAt,
		CreatedAt:   content.CreatedAt.Unix(),
		UpdatedAt:   content.UpdatedAt.Unix(),
	}
}

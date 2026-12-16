package service

import (
	"context"
	"fmt"
	"strings"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/upload/internal/model"
	"talabat/services/upload/internal/repository"
)

type UploadService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *UploadService {
	return &UploadService{repo: repo}
}

func (s *UploadService) CreateFile(ctx context.Context, ownerID, fileName, mimeType string, sizeBytes int64) (*model.UploadedFile, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	ownerID = strings.TrimSpace(ownerID)
	if ownerID == "" {
		return nil, fmt.Errorf("%w: owner_id is required", errs.ErrInvalidArgument)
	}
	fileName = strings.TrimSpace(fileName)
	if fileName == "" {
		return nil, fmt.Errorf("%w: file_name is required", errs.ErrInvalidArgument)
	}
	mimeType = strings.TrimSpace(mimeType)
	if mimeType == "" {
		return nil, fmt.Errorf("%w: mime_type is required", errs.ErrInvalidArgument)
	}
	file := model.NewUploadedFile(ownerID, fileName, mimeType, sizeBytes)
	if err := s.repo.CreateFile(ctx, file); err != nil {
		return nil, err
	}
	return file, nil
}

func (s *UploadService) GetFile(ctx context.Context, id string) (*model.UploadedFile, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	return s.repo.GetFileByID(ctx, id)
}

func (s *UploadService) ListFiles(ctx context.Context, page, pageSize int32, ownerID, mimeType string) ([]model.UploadedFile, int64, int32, int32, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, 0, 0, 0, err
	}
	ownerID = strings.TrimSpace(ownerID)
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(20, 100)
	offset := int((normalizedPage - 1) * normalizedSize)
	files, total, err := s.repo.ListFiles(ctx, ownerID, mimeType, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return files, total, normalizedPage, normalizedSize, nil
}

func (s *UploadService) DeleteFile(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	if _, err := s.repo.GetFileByID(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteFile(ctx, id)
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}

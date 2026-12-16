package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/common/request"
	"talabat/services/content/internal/model"
	"talabat/services/content/internal/repository"
)

const (
	defaultPage          = int32(20)
	maxPageSize          = int32(100)
	defaultContentStatus = "draft"
	editorRole           = "editor"
	maxIDLength          = 36
	maxSlugLength        = 128
	maxTitleLength       = 255
	maxBodyLength        = 10000
	maxAuthorIDLength    = 36
)

var validContentStatuses = map[string]struct{}{
	"draft":     {},
	"published": {},
	"archived":  {},
}

type ContentService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *ContentService {
	return &ContentService{repo: repo}
}

func (s *ContentService) CreateContent(ctx context.Context, slug, title, body, authorID string) (*model.Content, error) {
	claims, err := requireClaims(ctx)
	if err != nil {
		return nil, err
	}
	slug = strings.TrimSpace(slug)
	if slug == "" || len(slug) > maxSlugLength {
		return nil, fmt.Errorf("%w: slug is invalid", errs.ErrInvalidArgument)
	}
	title, err = normalizeRequired(title, "title", maxTitleLength)
	if err != nil {
		return nil, err
	}
	body, err = normalizeOptional(body, "body", maxBodyLength)
	if err != nil {
		return nil, err
	}
	// An editor principal may only set author_id to itself.
	if claims.Role == editorRole {
		if authorID == "" {
			authorID = claims.RegisteredClaims.Subject
		} else if authorID != claims.RegisteredClaims.Subject {
			return nil, errs.ErrPermissionDenied
		}
	} else if authorID == "" {
		authorID = claims.RegisteredClaims.Subject
	}
	content, err := model.NewContent(slug, title, body, authorID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateContent(ctx, content); err != nil {
		if errors.Is(err, errs.ErrAlreadyExists) {
			return nil, fmt.Errorf("%w: slug already exists", errs.ErrAlreadyExists)
		}
		return nil, err
	}
	return content, nil
}

func (s *ContentService) GetContentBySlug(ctx context.Context, slug string) (*model.Content, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	slug = strings.TrimSpace(slug)
	if slug == "" || len(slug) > maxSlugLength {
		return nil, fmt.Errorf("%w: slug is invalid", errs.ErrInvalidArgument)
	}
	content, err := s.repo.GetContentBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if err := checkContentOwnership(ctx, content); err != nil {
		return nil, err
	}
	return content, nil
}

func (s *ContentService) GetContent(ctx context.Context, id string) (*model.Content, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	content, err := s.repo.GetContentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkContentOwnership(ctx, content); err != nil {
		return nil, err
	}
	return content, nil
}

func (s *ContentService) ListContents(ctx context.Context, page, pageSize int32, status, query string) ([]model.Content, int64, int32, int32, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, 0, 0, 0, err
	}
	normalizedStatus := strings.ToLower(strings.TrimSpace(status))
	if normalizedStatus != "" {
		if _, ok := validContentStatuses[normalizedStatus]; !ok {
			return nil, 0, 0, 0, fmt.Errorf("%w: status is invalid", errs.ErrInvalidArgument)
		}
	}
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	contents, total, err := s.repo.ListContents(ctx, normalizedStatus, query, offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return contents, total, normalizedPage, normalizedSize, nil
}

func (s *ContentService) UpdateContent(ctx context.Context, id string, slug, title, body, status *string, publishedAt *int64) (*model.Content, error) {
	if _, err := requireClaims(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	content, err := s.repo.GetContentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkContentOwnership(ctx, content); err != nil {
		return nil, err
	}
	if slug != nil {
		normalized := strings.TrimSpace(*slug)
		if len(normalized) > maxSlugLength {
			return nil, fmt.Errorf("%w: slug is invalid", errs.ErrInvalidArgument)
		}
		content.Slug = normalized
	}
	if title != nil {
		normalized, err := normalizeRequired(*title, "title", maxTitleLength)
		if err != nil {
			return nil, err
		}
		content.Title = normalized
	}
	if body != nil {
		normalized, err := normalizeOptional(*body, "body", maxBodyLength)
		if err != nil {
			return nil, err
		}
		content.Body = normalized
	}
	if status != nil {
		normalized, err := normalizeContentStatusString(*status)
		if err != nil {
			return nil, err
		}
		content.Status = normalized
		// If published status, default published_at to now if not set.
		if normalized == "published" && content.PublishedAt == 0 {
			content.PublishedAt = time.Now().UTC().Unix()
		}
	}
	if publishedAt != nil {
		content.PublishedAt = *publishedAt
	}
	content.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateContent(ctx, content); err != nil {
		return nil, err
	}
	return content, nil
}

func (s *ContentService) DeleteContent(ctx context.Context, id string) error {
	if _, err := requireClaims(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	content, err := s.repo.GetContentByID(ctx, id)
	if err != nil {
		return err
	}
	if err := checkContentOwnership(ctx, content); err != nil {
		return err
	}
	return s.repo.DeleteContent(ctx, id)
}

func requireClaims(ctx context.Context) (*commonjwt.Claims, error) {
	claims, ok := commonjwt.ClaimsFromContext(ctx)
	if !ok || claims.RegisteredClaims.Subject == "" || claims.Role == "" {
		return nil, errs.ErrUnauthenticated
	}
	return claims, nil
}

func checkContentOwnership(ctx context.Context, content *model.Content) error {
	claims, err := requireClaims(ctx)
	if err != nil {
		return err
	}
	// An editor principal may only modify its own content.
	if claims.Role == editorRole && claims.RegisteredClaims.Subject != content.AuthorID {
		return errs.ErrPermissionDenied
	}
	return nil
}

func normalizeContentStatusString(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if _, ok := validContentStatuses[normalized]; !ok {
		return "", fmt.Errorf("%w: status is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeRequired(value, field string, maxLen int) (string, error) {
	normalized := strings.TrimSpace(value)
	if normalized == "" || len(normalized) > maxLen {
		return "", fmt.Errorf("%w: %s is invalid", errs.ErrInvalidArgument, field)
	}
	return normalized, nil
}

func normalizeOptional(value, field string, maxLen int) (string, error) {
	normalized := strings.TrimSpace(value)
	if len(normalized) > maxLen {
		return "", fmt.Errorf("%w: %s is too long", errs.ErrInvalidArgument, field)
	}
	return normalized, nil
}

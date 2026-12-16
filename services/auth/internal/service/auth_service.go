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
	"talabat/services/auth/internal/model"
	"talabat/services/auth/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	defaultScope = "api"
	defaultPage  = int32(20)
	maxPageSize  = int32(100)
	minPassword  = 8
	maxPassword  = 72
)

type Config struct {
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type AuthService struct {
	repo       repository.UserRepository
	tokens     *commonjwt.Manager
	accessTTL  time.Duration
	refreshTTL time.Duration
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}

func New(repo repository.UserRepository, tokens *commonjwt.Manager, cfg Config) *AuthService {
	return &AuthService{
		repo:       repo,
		tokens:     tokens,
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
	}
}

func (s *AuthService) CreateUser(ctx context.Context, email, password, role string) (*model.User, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	if len(password) < minPassword || len(password) > maxPassword {
		return nil, fmt.Errorf("%w: password must be %d to %d characters", errs.ErrInvalidArgument, minPassword, maxPassword)
	}
	role, err = normalizeRole(role)
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	user := &model.User{
		ID:           uuid.NewString(),
		Email:        email,
		PasswordHash: string(hash),
		Role:         role,
		Scope:        defaultScope,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) GetUser(ctx context.Context, id string) (*model.User, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	return s.repo.GetUserByID(ctx, id)
}

func (s *AuthService) ListUsers(ctx context.Context, page, pageSize int32, role string) ([]model.User, int64, int32, int32, error) {
	normalizedPage, normalizedSize := request.Page{Page: page, PageSize: pageSize}.Normalize(defaultPage, maxPageSize)
	offset := int((normalizedPage - 1) * normalizedSize)
	users, total, err := s.repo.ListUsers(ctx, strings.TrimSpace(role), offset, int(normalizedSize))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return users, total, normalizedPage, normalizedSize, nil
}

func (s *AuthService) UpdateUser(ctx context.Context, id string, email, role *string, active *bool) (*model.User, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if email != nil {
		normalized, err := normalizeEmail(*email)
		if err != nil {
			return nil, err
		}
		if normalized != user.Email {
			existing, err := s.repo.GetUserByEmail(ctx, normalized)
			if err == nil && existing.ID != user.ID {
				return nil, errs.ErrAlreadyExists
			}
			if err != nil && !isNotFound(err) {
				return nil, err
			}
			user.Email = normalized
		}
	}
	if role != nil {
		normalizedRole, err := normalizeRole(*role)
		if err != nil {
			return nil, err
		}
		user.Role = normalizedRole
	}
	if active != nil {
		user.Active = *active
	}
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) DeleteUser(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", errs.ErrInvalidArgument)
	}
	return s.repo.DeleteUser(ctx, id)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return nil, errs.ErrUnauthenticated
	}
	user, err := s.repo.GetUserByEmail(ctx, normalizedEmail)
	if err != nil {
		if isNotFound(err) {
			return nil, errs.ErrUnauthenticated
		}
		return nil, err
	}
	if !user.Active {
		return nil, errs.ErrUnauthenticated
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, errs.ErrUnauthenticated
	}
	return s.issueTokens(ctx, user)
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, fmt.Errorf("%w: refresh token is required", errs.ErrInvalidArgument)
	}
	claims, err := s.tokens.Verify(refreshToken)
	if err != nil {
		return nil, errs.ErrUnauthenticated
	}
	user, err := s.repo.GetUserByID(ctx, claims.RegisteredClaims.Subject)
	if err != nil {
		if isNotFound(err) {
			return nil, errs.ErrUnauthenticated
		}
		return nil, err
	}
	if !user.Active {
		return nil, errs.ErrUnauthenticated
	}
	pair, next, err := s.signTokens(user, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	rotated, err := s.repo.RotateRefreshToken(ctx, claims.JTI, user.ID, next)
	if err != nil {
		return nil, err
	}
	if !rotated {
		return nil, errs.ErrUnauthenticated
	}
	return pair, nil
}

type Validation struct {
	Valid  bool
	UserID string
	Role   string
	Scope  string
}

func (s *AuthService) ValidateToken(accessToken string) Validation {
	claims, err := s.tokens.Verify(accessToken)
	if err != nil {
		return Validation{}
	}
	return Validation{
		Valid:  true,
		UserID: claims.RegisteredClaims.Subject,
		Role:   claims.Role,
		Scope:  claims.Scope,
	}
}

func (s *AuthService) issueTokens(ctx context.Context, user *model.User) (*TokenPair, error) {
	pair, record, err := s.signTokens(user, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	if err := s.repo.SaveRefreshToken(ctx, record); err != nil {
		return nil, err
	}
	return pair, nil
}

// signTokens builds an access/refresh pair and the matching refresh token record.
// Both tokens share the same signing path; only stored refresh JTIs can be rotated.
func (s *AuthService) signTokens(user *model.User, now time.Time) (*TokenPair, *model.RefreshToken, error) {
	accessJTI := uuid.NewString()
	refreshJTI := uuid.NewString()
	accessToken, err := s.tokens.SignAccess(user.ID, user.Role, user.Scope, accessJTI)
	if err != nil {
		return nil, nil, err
	}
	refreshToken, err := s.tokens.SignRefresh(user.ID, user.Role, user.Scope, refreshJTI)
	if err != nil {
		return nil, nil, err
	}
	record := &model.RefreshToken{
		ID:        refreshJTI,
		UserID:    user.ID,
		ExpiresAt: now.Add(s.refreshTTL).UTC(),
		CreatedAt: now,
	}
	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.accessTTL / time.Second),
	}, record, nil
}

func normalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if len(normalized) < 3 || len(normalized) > 255 || strings.Count(normalized, "@") != 1 {
		return "", fmt.Errorf("%w: email is invalid", errs.ErrInvalidArgument)
	}
	parts := strings.SplitN(normalized, "@", 2)
	if parts[0] == "" || parts[1] == "" || !strings.Contains(parts[1], ".") {
		return "", fmt.Errorf("%w: email is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func normalizeRole(role string) (string, error) {
	normalized := strings.TrimSpace(role)
	if normalized == "" || len(normalized) > 64 {
		return "", fmt.Errorf("%w: role is invalid", errs.ErrInvalidArgument)
	}
	return normalized, nil
}

func isNotFound(err error) bool {
	return errors.Is(err, errs.ErrNotFound)
}

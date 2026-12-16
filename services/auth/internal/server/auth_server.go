package server

import (
	"context"

	"talabat/common/errs"
	authv1 "talabat/services/auth/api/v1/gen/go"
	"talabat/services/auth/internal/model"
	"talabat/services/auth/internal/service"
)

type AuthServer struct {
	authv1.UnimplementedAuthServiceServer
	svc *service.AuthService
}

func NewAuthServer(svc *service.AuthService) *AuthServer {
	return &AuthServer{svc: svc}
}

func (s *AuthServer) CreateUser(ctx context.Context, req *authv1.CreateUserRequest) (*authv1.User, error) {
	user, err := s.svc.CreateUser(ctx, req.GetEmail(), req.GetPassword(), req.GetRole())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoUser(user), nil
}

func (s *AuthServer) GetUser(ctx context.Context, req *authv1.GetUserRequest) (*authv1.User, error) {
	user, err := s.svc.GetUser(ctx, req.GetId())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoUser(user), nil
}

func (s *AuthServer) ListUsers(ctx context.Context, req *authv1.ListUsersRequest) (*authv1.ListUsersResponse, error) {
	users, total, page, pageSize, err := s.svc.ListUsers(ctx, req.GetPage(), req.GetPageSize(), req.GetRole())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	resp := &authv1.ListUsersResponse{
		Users:    make([]*authv1.User, 0, len(users)),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
	for i := range users {
		resp.Users = append(resp.Users, toProtoUser(&users[i]))
	}
	return resp, nil
}

func (s *AuthServer) UpdateUser(ctx context.Context, req *authv1.UpdateUserRequest) (*authv1.User, error) {
	user, err := s.svc.UpdateUser(ctx, req.GetId(), req.Email, req.Role, req.Active)
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return toProtoUser(user), nil
}

func (s *AuthServer) DeleteUser(ctx context.Context, req *authv1.DeleteUserRequest) (*authv1.DeleteUserResponse, error) {
	if err := s.svc.DeleteUser(ctx, req.GetId()); err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &authv1.DeleteUserResponse{Deleted: true}, nil
}

func (s *AuthServer) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.TokenResponse, error) {
	pair, err := s.svc.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &authv1.TokenResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresIn,
	}, nil
}

func (s *AuthServer) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.TokenResponse, error) {
	pair, err := s.svc.RefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, errs.ToGRPC(err)
	}
	return &authv1.TokenResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresIn,
	}, nil
}

func (s *AuthServer) ValidateToken(ctx context.Context, req *authv1.ValidateTokenRequest) (*authv1.ValidateTokenResponse, error) {
	result := s.svc.ValidateToken(req.GetAccessToken())
	return &authv1.ValidateTokenResponse{
		Valid:  result.Valid,
		UserId: result.UserID,
		Role:   result.Role,
		Scope:  result.Scope,
	}, nil
}

func toProtoUser(user *model.User) *authv1.User {
	return &authv1.User{
		Id:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		Active:    user.Active,
		CreatedAt: user.CreatedAt.Unix(),
		UpdatedAt: user.UpdatedAt.Unix(),
	}
}

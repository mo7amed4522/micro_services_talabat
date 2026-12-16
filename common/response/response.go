package response

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Page struct {
	Page     int32 `json:"page"`
	PageSize int32 `json:"page_size"`
	Total    int64 `json:"total"`
}

func InvalidArgument(message string) error {
	return status.Error(codes.InvalidArgument, message)
}

func NotFound(message string) error {
	return status.Error(codes.NotFound, message)
}

func AlreadyExists(message string) error {
	return status.Error(codes.AlreadyExists, message)
}

func Unavailable(message string) error {
	return status.Error(codes.Unavailable, message)
}

func Internal(message string) error {
	return status.Error(codes.Internal, message)
}

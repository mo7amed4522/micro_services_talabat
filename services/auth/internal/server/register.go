package server

import (
	authv1 "talabat/services/auth/api/v1/gen/go"

	"google.golang.org/grpc"
)

func registerAuthService(server grpc.ServiceRegistrar, implementation *AuthServer) {
	authv1.RegisterAuthServiceServer(server, implementation)
}

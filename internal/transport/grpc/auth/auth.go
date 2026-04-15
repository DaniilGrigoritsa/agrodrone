package auth

import (
	"context"
	"errors"
	"log"

	pb "agrodrone/api/gen/auth"
	"agrodrone/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type UserService interface {
	Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error)
	Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error)
	RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error)
	Verify(ctx context.Context, req *pb.VerifyTokenRequest) (*pb.VerifyTokenResponse, error)
	SendPasswordResetCode(ctx context.Context, req *pb.ForgotPasswordRequest) (*pb.ForgotPasswordResponse, error)
	VerifyPasswordResetCode(ctx context.Context, req *pb.ResetPasswordRequest) error
}

type AuthHandler struct {
	pb.UnimplementedAuthServiceServer
	service UserService
}

func NewAuthHandler(service UserService) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

func (s *AuthHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	res, err := s.service.Register(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrPhoneOrEmailExists) {
			return nil, status.Error(codes.AlreadyExists, err.Error())
		}

		log.Printf("failed to register user: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *AuthHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	res, err := s.service.Login(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrWrongEmail) || errors.Is(err, service.ErrWrongPassword) {
			return nil, status.Error(codes.Unauthenticated, "Invalid email or password")
		}

		log.Printf("failed to login user: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *AuthHandler) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error) {
	res, err := s.service.RefreshToken(ctx, req)
	if err != nil {
		log.Printf("failed to refresh token: %v", err)
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}
	return res, nil
}

func (s *AuthHandler) VerifyToken(ctx context.Context, req *pb.VerifyTokenRequest) (*pb.VerifyTokenResponse, error) {
	res, err := s.service.Verify(ctx, req)
	if err != nil {
		log.Printf("failed to verify token: %v", err)
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	return res, nil
}

func (s *AuthHandler) ForgotPassword(ctx context.Context, req *pb.ForgotPasswordRequest) (*pb.ForgotPasswordResponse, error) {
	res, err := s.service.SendPasswordResetCode(ctx, req)
	if err != nil && !errors.Is(err, service.ErrWrongEmail) {
		log.Printf("failed to forgot password: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *AuthHandler) ResetPassword(ctx context.Context, req *pb.ResetPasswordRequest) (*emptypb.Empty, error) {
	err := s.service.VerifyPasswordResetCode(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrWrongEmail) {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		if errors.Is(err, service.ErrWrongCode) || errors.Is(err, service.ErrCodeExpired) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}

		log.Printf("failed to reset password: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

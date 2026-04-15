package users

import (
	pb "agrodrone/api/gen/users"
	"agrodrone/internal/service"
	"context"
	"errors"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Service interface {
	Me(ctx context.Context) (*pb.User, error)
	GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error)
	GetUserByPhone(ctx context.Context, req *pb.GetUserByPhoneRequest) (*pb.User, error)
	GetUserByEmail(ctx context.Context, req *pb.GetUserByEmailRequest) (*pb.User, error)
	UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.User, error)
	DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) error
	ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error)
	ListOperators(ctx context.Context, req *pb.ListOperatorsRequest) (*pb.ListOperatorsResponse, error)
	VerifyEmail(ctx context.Context, req *pb.VerifyEmailRequest) error
	SendEmailVerificationCode(ctx context.Context, req *pb.SendEmailVerificationCodeRequest) error
}

type UsersHandler struct {
	pb.UnimplementedUsersServiceServer
	service Service
}

func NewUserHandler(service Service) *UsersHandler {
	return &UsersHandler{
		service: service,
	}
}

func (s *UsersHandler) Me(ctx context.Context, req *emptypb.Empty) (*pb.User, error) {
	res, err := s.service.Me(ctx)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to get me: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *UsersHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	res, err := s.service.GetUser(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to get user: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *UsersHandler) GetUserByPhoneNumber(ctx context.Context, req *pb.GetUserByPhoneRequest) (*pb.User, error) {
	res, err := s.service.GetUserByPhone(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to get user by phone: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *UsersHandler) GetUserByEmail(ctx context.Context, req *pb.GetUserByEmailRequest) (*pb.User, error) {
	res, err := s.service.GetUserByEmail(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to get user by email: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *UsersHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.User, error) {
	res, err := s.service.UpdateUser(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		if errors.Is(err, service.ErrPhoneOrEmailExists) {
			return nil, status.Error(codes.AlreadyExists, err.Error())
		}

		log.Printf("failed to update user: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *UsersHandler) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*emptypb.Empty, error) {
	err := s.service.DeleteUser(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to delete user: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return nil, nil
}

func (s *UsersHandler) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	res, err := s.service.ListUsers(ctx, req)
	if err != nil {
		log.Printf("failed to list users: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *UsersHandler) ListOperators(ctx context.Context, req *pb.ListOperatorsRequest) (*pb.ListOperatorsResponse, error) {
	res, err := s.service.ListOperators(ctx, req)
	if err != nil {
		log.Printf("failed to list operators: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *UsersHandler) SendEmailVerificationCode(ctx context.Context, req *pb.SendEmailVerificationCodeRequest) (*emptypb.Empty, error) {
	err := s.service.SendEmailVerificationCode(ctx, req)
	if err != nil {
		log.Printf("failed to send email verification code: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return nil, nil
}

func (s *UsersHandler) VerifyEmail(ctx context.Context, req *pb.VerifyEmailRequest) (*emptypb.Empty, error) {
	err := s.service.VerifyEmail(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyVerified) {
			return nil, status.Error(codes.AlreadyExists, err.Error())
		}

		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		if errors.Is(err, service.ErrCodeExpired) || errors.Is(err, service.ErrWrongCode) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}

		log.Printf("failed to verify email: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return nil, nil
}

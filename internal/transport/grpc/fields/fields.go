package fields

import (
	pb "agrodrone/api/gen/fields"
	"agrodrone/internal/service"
	"context"
	"errors"
	"fmt"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Service interface {
	CreateField(ctx context.Context, req *pb.CreateFieldRequest) (*pb.Field, error)
	GetField(ctx context.Context, req *pb.GetFieldRequest) (*pb.Field, error)
	UpdateField(ctx context.Context, req *pb.UpdateFieldRequest) (*pb.Field, error)
	DeleteField(ctx context.Context, req *pb.DeleteFieldRequest) error
	ListFields(ctx context.Context, req *pb.ListFieldsRequest) (*pb.ListFieldsResponse, error)
	GetFieldsByOrderId(ctx context.Context, req *pb.GetFieldsByOrderIdRequest) (*pb.ListFieldsResponse, error)
	GetFieldsByUserId(ctx context.Context, req *pb.GetFieldByUserIDRequest) (*pb.ListFieldsResponse, error)
}

type FieldsHandler struct {
	pb.UnimplementedFieldsServiceServer
	service Service
}

func NewFieldsHandler(service Service) *FieldsHandler {
	return &FieldsHandler{
		service: service,
	}
}

func (s *FieldsHandler) CreateField(ctx context.Context, req *pb.CreateFieldRequest) (*pb.Field, error) {
	cadastralNumber := req.CadastralNumber
	if !ValidateCadastralNumber(cadastralNumber) {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("invalid cadastral number format: %v", cadastralNumber))
	}

	res, err := s.service.CreateField(ctx, req)
	if err != nil {
		log.Printf("failed to create field: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *FieldsHandler) GetField(ctx context.Context, req *pb.GetFieldRequest) (*pb.Field, error) {
	res, err := s.service.GetField(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to get field: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *FieldsHandler) UpdateField(ctx context.Context, req *pb.UpdateFieldRequest) (*pb.Field, error) {
	cadastralNumber := req.CadastralNumber
	if !ValidateCadastralNumber(cadastralNumber) {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("invalid cadastral number format: %v", cadastralNumber))
	}

	res, err := s.service.UpdateField(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to update field: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *FieldsHandler) DeleteField(ctx context.Context, req *pb.DeleteFieldRequest) (*emptypb.Empty, error) {
	err := s.service.DeleteField(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to delete field: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (s *FieldsHandler) ListFields(ctx context.Context, req *pb.ListFieldsRequest) (*pb.ListFieldsResponse, error) {
	res, err := s.service.ListFields(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to list fields: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *FieldsHandler) GetFieldsByOrderId(ctx context.Context, req *pb.GetFieldsByOrderIdRequest) (*pb.ListFieldsResponse, error) {
	res, err := s.service.GetFieldsByOrderId(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to list fields: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *FieldsHandler) GetFieldsByUserId(ctx context.Context, req *pb.GetFieldByUserIDRequest) (*pb.ListFieldsResponse, error) {
	res, err := s.service.GetFieldsByUserId(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to list fields: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

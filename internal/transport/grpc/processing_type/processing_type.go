package processingtype

import (
	pb "agrodrone/api/gen/processing"
	"agrodrone/internal/service"
	"context"
	"errors"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Service interface {
	CreateProcessingType(ctx context.Context, req *pb.CreateProcessingTypeRequest) (*pb.ProcessingType, error)
	GetProcessingType(ctx context.Context, req *pb.GetProcessingTypeRequest) (*pb.ProcessingType, error)
	UpdateProcessingType(ctx context.Context, req *pb.UpdateProcessingTypeRequest) (*pb.ProcessingType, error)
	DeleteProcessingType(ctx context.Context, req *pb.DeleteProcessingTypeRequest) error
	ListProcessingTypes(ctx context.Context) (*pb.ListProcessingTypesResponse, error)
}

type ProcessingTypesHandler struct {
	pb.UnimplementedProcessingServiceServer
	service Service
}

func NewProcessingTypeHandler(service Service) *ProcessingTypesHandler {
	return &ProcessingTypesHandler{
		service: service,
	}
}

func (s *ProcessingTypesHandler) CreateProcessingType(ctx context.Context, req *pb.CreateProcessingTypeRequest) (*pb.ProcessingType, error) {
	res, err := s.service.CreateProcessingType(ctx, req)
	if err != nil {
		log.Printf("failed to create processing type: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *ProcessingTypesHandler) GetProcessingType(ctx context.Context, req *pb.GetProcessingTypeRequest) (*pb.ProcessingType, error) {
	res, err := s.service.GetProcessingType(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to get processing type: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *ProcessingTypesHandler) UpdateProcessingType(ctx context.Context, req *pb.UpdateProcessingTypeRequest) (*pb.ProcessingType, error) {
	res, err := s.service.UpdateProcessingType(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to update processing type: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *ProcessingTypesHandler) DeleteProcessingType(ctx context.Context, req *pb.DeleteProcessingTypeRequest) (*emptypb.Empty, error) {
	err := s.service.DeleteProcessingType(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to delete processing type: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (s *ProcessingTypesHandler) ListProcessingTypes(ctx context.Context, _ *emptypb.Empty) (*pb.ListProcessingTypesResponse, error) {
	res, err := s.service.ListProcessingTypes(ctx)
	if err != nil {
		log.Printf("failed to list processing type: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

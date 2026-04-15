package materials

import (
	pb "agrodrone/api/gen/materials"
	"agrodrone/internal/service"
	"context"
	"errors"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Service interface {
	CreateMaterial(ctx context.Context, req *pb.CreateMaterialRequest) (*pb.Material, error)
	GetMaterial(ctx context.Context, req *pb.GetMaterialRequest) (*pb.Material, error)
	UpdateMaterial(ctx context.Context, req *pb.UpdateMaterialRequest) (*pb.Material, error)
	DeleteMaterial(ctx context.Context, req *pb.DeleteMaterialRequest) error
	ListMaterials(ctx context.Context, req *pb.ListMaterialsRequest) (*pb.ListMaterialsResponse, error)
	GetMaterialsByUserId(ctx context.Context, req *pb.GetMaterialsByUserIdRequest) (*pb.ListMaterialsResponse, error)
	SelectMaterial(ctx context.Context, req *pb.SelectMaterialRequest) (*pb.SelectedMaterial, error)
	UnselectMaterial(ctx context.Context, req *pb.UnselectMaterialRequest) error
	ListSelectedMaterials(ctx context.Context, req *pb.ListSelectedMaterialsRequest) (*pb.ListSelectedMaterialsResponse, error)
}

type MaterialsHandler struct {
	pb.UnimplementedMaterialsServiceServer
	service Service
}

func NewMaterialsHandler(service Service) *MaterialsHandler {
	return &MaterialsHandler{
		service: service,
	}
}

func (s *MaterialsHandler) CreateMaterial(ctx context.Context, req *pb.CreateMaterialRequest) (*pb.Material, error) {
	res, err := s.service.CreateMaterial(ctx, req)
	if err != nil {
		log.Printf("failed to create material: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *MaterialsHandler) GetMaterial(ctx context.Context, req *pb.GetMaterialRequest) (*pb.Material, error) {
	res, err := s.service.GetMaterial(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to get material: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *MaterialsHandler) UpdateMaterial(ctx context.Context, req *pb.UpdateMaterialRequest) (*pb.Material, error) {
	res, err := s.service.UpdateMaterial(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to update material: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *MaterialsHandler) DeleteMaterial(ctx context.Context, req *pb.DeleteMaterialRequest) (*emptypb.Empty, error) {
	err := s.service.DeleteMaterial(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to delete material: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (s *MaterialsHandler) ListMaterials(ctx context.Context, req *pb.ListMaterialsRequest) (*pb.ListMaterialsResponse, error) {
	res, err := s.service.ListMaterials(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to list materials: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *MaterialsHandler) GetMaterialsByUserId(ctx context.Context, req *pb.GetMaterialsByUserIdRequest) (*pb.ListMaterialsResponse, error) {
	res, err := s.service.GetMaterialsByUserId(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to list materials: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *MaterialsHandler) SelectMaterial(ctx context.Context, req *pb.SelectMaterialRequest) (*pb.SelectedMaterial, error) {
	res, err := s.service.SelectMaterial(ctx, req)
	if err != nil {
		log.Printf("failed to select material: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *MaterialsHandler) UnselectMaterial(ctx context.Context, req *pb.UnselectMaterialRequest) (*emptypb.Empty, error) {
	err := s.service.UnselectMaterial(ctx, req)
	if err != nil {
		log.Printf("failed to unselect material: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (s *MaterialsHandler) ListSelectedMaterials(ctx context.Context, req *pb.ListSelectedMaterialsRequest) (*pb.ListSelectedMaterialsResponse, error) {
	res, err := s.service.ListSelectedMaterials(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to list selected materials: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

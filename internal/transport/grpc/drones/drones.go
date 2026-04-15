package drones

import (
	pb "agrodrone/api/gen/drones"
	"agrodrone/internal/service"
	"context"
	"errors"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Service interface {
	CreateDrone(ctx context.Context, req *pb.CreateDroneRequest) (*pb.Drone, error)
	GetDrone(ctx context.Context, req *pb.GetDroneRequest) (*pb.Drone, error)
	UpdateDrone(ctx context.Context, req *pb.UpdateDroneRequest) (*pb.Drone, error)
	UpdateDroneQuantity(ctx context.Context, req *pb.UpdateDroneQuantityRequest) error
	DeleteDrone(ctx context.Context, req *pb.DeleteDroneRequest) error
	ListDrones(ctx context.Context, req *pb.ListDronesRequest) (*pb.ListDronesResponse, error)
	GetDronesByUserId(ctx context.Context, req *pb.GetDronesByUserIdRequest) (*pb.ListDronesResponse, error)
	GenerateUploadURL(ctx context.Context, req *pb.GenerateUrlRequest) (*pb.GenerateUrlResponse, error)
	GenerateDownloadURL(ctx context.Context, req *pb.GenerateUrlRequest) (*pb.GenerateUrlResponse, error)
	ConfirmUpload(ctx context.Context, req *pb.ConfirmUploadRequest) error
	SelectDrone(ctx context.Context, req *pb.SelectDroneRequest) (*pb.SelectedDrone, error)
	UnselectDrone(ctx context.Context, req *pb.UnselectDroneRequest) error
	UpdateSelectedDroneQuantity(ctx context.Context, req *pb.UpdateSelectedDroneQuantityRequest) error
	ListSelectedDrones(ctx context.Context, req *pb.ListSelectedDronesRequest) (*pb.ListSelectedDronesResponse, error)
	AddRecommendedDrone(ctx context.Context, req *pb.AddRecommendedDroneRequest) error
	RemoveRecommendedDrone(ctx context.Context, req *pb.RemoveRecommendedDroneRequest) error
	ListRecommendedDrones(ctx context.Context, req *pb.ListRecommendedDronesRequest) (*pb.ListRecommendedDronesResponse, error)
}

type DronesHandler struct {
	pb.UnimplementedDronesServiceServer
	service Service
}

func NewDronesHandler(service Service) *DronesHandler {
	return &DronesHandler{
		service: service,
	}
}

func (s *DronesHandler) CreateDrone(ctx context.Context, req *pb.CreateDroneRequest) (*pb.Drone, error) {
	res, err := s.service.CreateDrone(ctx, req)
	if err != nil {
		log.Printf("failed to create drone: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *DronesHandler) GetDrone(ctx context.Context, req *pb.GetDroneRequest) (*pb.Drone, error) {
	res, err := s.service.GetDrone(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to get drone: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *DronesHandler) UpdateDrone(ctx context.Context, req *pb.UpdateDroneRequest) (*pb.Drone, error) {
	res, err := s.service.UpdateDrone(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to update drone: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *DronesHandler) UpdateDroneQuantity(ctx context.Context, req *pb.UpdateDroneQuantityRequest) (*emptypb.Empty, error) {
	if req.Quantity < 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid quantity")
	}

	err := s.service.UpdateDroneQuantity(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to update drone quantity: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

func (s *DronesHandler) DeleteDrone(ctx context.Context, req *pb.DeleteDroneRequest) (*emptypb.Empty, error) {
	err := s.service.DeleteDrone(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to delete drone: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

func (s *DronesHandler) ListDrones(ctx context.Context, req *pb.ListDronesRequest) (*pb.ListDronesResponse, error) {
	res, err := s.service.ListDrones(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to list drones: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *DronesHandler) GetDronesByUserId(ctx context.Context, req *pb.GetDronesByUserIdRequest) (*pb.ListDronesResponse, error) {
	res, err := s.service.GetDronesByUserId(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to list drones by user id: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *DronesHandler) GenerateUploadURL(ctx context.Context, req *pb.GenerateUrlRequest) (*pb.GenerateUrlResponse, error) {
	res, err := s.service.GenerateUploadURL(ctx, req)
	if err != nil {
		log.Printf("failed to generate upload url: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *DronesHandler) GenerateDownloadURL(ctx context.Context, req *pb.GenerateUrlRequest) (*pb.GenerateUrlResponse, error) {
	res, err := s.service.GenerateDownloadURL(ctx, req)
	if err != nil {
		log.Printf("failed to generate download url: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *DronesHandler) ConfirmUpload(ctx context.Context, req *pb.ConfirmUploadRequest) (*emptypb.Empty, error) {
	err := s.service.ConfirmUpload(ctx, req)
	if err != nil {
		log.Printf("failed to confirm upload url: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

func (s *DronesHandler) SelectDrone(ctx context.Context, req *pb.SelectDroneRequest) (*pb.SelectedDrone, error) {
	if req.Quantity < 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid quantity")
	}

	res, err := s.service.SelectDrone(ctx, req)
	if err != nil {
		log.Printf("failed to select drone: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *DronesHandler) UnselectDrone(ctx context.Context, req *pb.UnselectDroneRequest) (*emptypb.Empty, error) {
	err := s.service.UnselectDrone(ctx, req)
	if err != nil {
		log.Printf("failed to unselect drone: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

func (s *DronesHandler) UpdateSelectedDroneQuantity(ctx context.Context, req *pb.UpdateSelectedDroneQuantityRequest) (*emptypb.Empty, error) {
	if req.Quantity < 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid quantity")
	}

	err := s.service.UpdateSelectedDroneQuantity(ctx, req)
	if err != nil {
		log.Printf("failed to update selected drone quantity: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

func (s *DronesHandler) ListSelectedDrones(ctx context.Context, req *pb.ListSelectedDronesRequest) (*pb.ListSelectedDronesResponse, error) {
	res, err := s.service.ListSelectedDrones(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to list selected drones: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

func (s *DronesHandler) AddRecommendedDrone(ctx context.Context, req *pb.AddRecommendedDroneRequest) (*emptypb.Empty, error) {
	err := s.service.AddRecommendedDrone(ctx, req)
	if err != nil {
		log.Printf("failed to add recommended drone: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

func (s *DronesHandler) RemoveRecommendedDrone(ctx context.Context, req *pb.RemoveRecommendedDroneRequest) (*emptypb.Empty, error) {
	err := s.service.RemoveRecommendedDrone(ctx, req)
	if err != nil {
		log.Printf("failed to remove recommended drone: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

func (s *DronesHandler) ListRecommendedDrones(ctx context.Context, req *pb.ListRecommendedDronesRequest) (*pb.ListRecommendedDronesResponse, error) {
	res, err := s.service.ListRecommendedDrones(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		log.Printf("failed to list recommended drones: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return res, nil
}

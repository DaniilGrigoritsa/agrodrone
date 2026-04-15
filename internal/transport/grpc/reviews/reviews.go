package reviews

import (
	pb "agrodrone/api/gen/reviews"
	"agrodrone/internal/service"
	"context"
	"errors"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Service interface {
	CreateReview(ctx context.Context, req *pb.CreateReviewRequest) (*pb.Review, error)
	GetReview(ctx context.Context, req *pb.GetReviewRequest) (*pb.GetReviewResponse, error)
	UpdateReview(ctx context.Context, req *pb.UpdateReviewRequest) (*pb.Review, error)
	DeleteReview(ctx context.Context, req *pb.DeleteReviewRequest) error
	ListReviews(ctx context.Context, req *pb.ListReviewsRequest) (*pb.ListReviewsResponse, error)
}

type ReviewsHandler struct {
	pb.UnimplementedReviewsServiceServer
	service Service
}

func NewReviewsHandler(service Service) *ReviewsHandler {
	return &ReviewsHandler{
		service: service,
	}
}

func (h *ReviewsHandler) CreateReview(ctx context.Context, req *pb.CreateReviewRequest) (*pb.Review, error) {
	res, err := h.service.CreateReview(ctx, req)
	if err != nil {
		log.Printf("failed to create review: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (h *ReviewsHandler) GetReview(ctx context.Context, req *pb.GetReviewRequest) (*pb.GetReviewResponse, error) {
	res, err := h.service.GetReview(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to get review: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (h *ReviewsHandler) UpdateReview(ctx context.Context, req *pb.UpdateReviewRequest) (*pb.Review, error) {
	res, err := h.service.UpdateReview(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to update review: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (h *ReviewsHandler) DeleteReview(ctx context.Context, req *pb.DeleteReviewRequest) (*emptypb.Empty, error) {
	err := h.service.DeleteReview(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to delete review: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (h *ReviewsHandler) ListReviews(ctx context.Context, req *pb.ListReviewsRequest) (*pb.ListReviewsResponse, error) {
	res, err := h.service.ListReviews(ctx, req)
	if err != nil {
		log.Printf("failed to list reviews: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

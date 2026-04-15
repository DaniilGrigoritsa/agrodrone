package service

import (
	"agrodrone/api/gen/reviews"
	pb "agrodrone/api/gen/users"
	"agrodrone/internal/models"
	"agrodrone/internal/repository"
	"agrodrone/internal/utils"
	"context"
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ReviewRepository interface {
	CreateReview(ctx context.Context, review *models.Review) (*models.Review, error)
	GetReviewByID(ctx context.Context, id int32) (*models.Review, error)
	UpdateReview(ctx context.Context, review *models.Review) error
	DeleteReviewByID(ctx context.Context, id int32) error
	ListReviews(ctx context.Context, limit, offset uint64) ([]*models.Review, error)
}

type ReviewService struct {
	repo ReviewRepository
}

func NewReviewService(repo ReviewRepository) *ReviewService {
	return &ReviewService{
		repo: repo,
	}
}

func (s *ReviewService) CreateReview(ctx context.Context, req *reviews.CreateReviewRequest) (*reviews.Review, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	r := &models.Review{
		UserID: claims.ID,
		Text:   req.GetText(),
	}

	createdReview, err := s.repo.CreateReview(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("failed to create review: %w", err)
	}

	return convertReviewToProto(createdReview), nil
}

func (s *ReviewService) GetReview(ctx context.Context, req *reviews.GetReviewRequest) (*reviews.GetReviewResponse, error) {
	r, err := s.repo.GetReviewByID(ctx, req.GetReviewId())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get review: %w", err)
	}

	return convertGetReviewResponseToProto(r), nil
}

func (s *ReviewService) UpdateReview(ctx context.Context, req *reviews.UpdateReviewRequest) (*reviews.Review, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	if claims.Role != pb.UserRole_MANAGER {
		review, err := s.repo.GetReviewByID(ctx, req.ReviewId)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, status.Error(codes.PermissionDenied, "not authorized")
			}
			return nil, err
		}

		if uint64(claims.ID) != review.UserID {
			return nil, status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	r := &models.Review{
		ID:     uint64(req.GetReviewId()),
		UserID: claims.ID,
		Text:   req.GetText(),
	}

	err = s.repo.UpdateReview(ctx, r)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to update review: %w", err)
	}

	return convertReviewToProto(r), nil
}

func (s *ReviewService) DeleteReview(ctx context.Context, req *reviews.DeleteReviewRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to get user by id: %w", err)
	}

	if claims.Role != pb.UserRole_MANAGER {
		review, err := s.repo.GetReviewByID(ctx, req.ReviewId)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return status.Error(codes.PermissionDenied, "not authorized")
			}
			return err
		}

		if claims.ID != review.UserID {
			return status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	err = s.repo.DeleteReviewByID(ctx, req.GetReviewId())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to delete review: %w", err)
	}
	return nil
}

func (s *ReviewService) ListReviews(ctx context.Context, req *reviews.ListReviewsRequest) (*reviews.ListReviewsResponse, error) {
	page := uint64(req.GetPage())
	limit := uint64(req.GetLimit())

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	offset := (page - 1) * limit

	list, err := s.repo.ListReviews(ctx, limit, offset)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list reviews: %w", err)
	}

	var pbReviews []*reviews.GetReviewResponse
	for _, r := range list {
		pbReviews = append(pbReviews, convertGetReviewResponseToProto(r))
	}

	return &reviews.ListReviewsResponse{Reviews: pbReviews}, nil
}

func convertReviewToProto(r *models.Review) *reviews.Review {
	return &reviews.Review{
		ReviewId: int32(r.ID),
		UserId:   int32(r.UserID),
		Text:     r.Text,
	}
}

func convertGetReviewResponseToProto(r *models.Review) *reviews.GetReviewResponse {
	return &reviews.GetReviewResponse{
		ReviewId: int32(r.ID),
		UserId:   int32(r.UserID),
		UserName: r.UserName,
		Text:     r.Text,
	}
}

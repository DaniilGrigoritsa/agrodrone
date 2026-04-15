package service

import (
	"agrodrone/api/gen/fields"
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

type FieldRepository interface {
	CreateField(ctx context.Context, field *models.Field) (*models.Field, error)
	GetFieldByID(ctx context.Context, id uint64) (*models.Field, error)
	UpdateField(ctx context.Context, field *models.Field) error
	DeleteFieldByID(ctx context.Context, id uint64) error
	ListFields(ctx context.Context, limit, offset uint64) ([]*models.Field, error)
	GetFieldsByOrderId(ctx context.Context, orderID uint64) ([]*models.Field, error)
	GetFieldsByUserId(ctx context.Context, userID uint64) ([]*models.Field, error)
}

type FieldService struct {
	repo FieldRepository
}

func NewFieldService(repo FieldRepository) *FieldService {
	return &FieldService{
		repo: repo,
	}
}

func (s *FieldService) CreateField(ctx context.Context, req *fields.CreateFieldRequest) (*fields.Field, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	field := &models.Field{
		CadastralNumber: req.CadastralNumber,
		MapFile:         req.MapFile,
		UserID:          claims.ID,
	}

	created, err := s.repo.CreateField(ctx, field)
	if err != nil {
		return nil, err
	}

	return convertFieldToProto(created), nil
}

func (s *FieldService) GetField(ctx context.Context, req *fields.GetFieldRequest) (*fields.Field, error) {
	field, err := s.repo.GetFieldByID(ctx, uint64(req.FieldId))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get field: %w", err)
	}

	return convertFieldToProto(field), nil
}

func (s *FieldService) UpdateField(ctx context.Context, req *fields.UpdateFieldRequest) (*fields.Field, error) {
	field := &models.Field{
		ID:              uint64(req.FieldId),
		CadastralNumber: req.CadastralNumber,
		MapFile:         req.MapFile,
	}

	err := s.repo.UpdateField(ctx, field)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to update field: %w", err)
	}

	updated, err := s.repo.GetFieldByID(ctx, uint64(req.FieldId))
	if err != nil {
		return nil, err
	}

	return convertFieldToProto(updated), nil
}

func (s *FieldService) DeleteField(ctx context.Context, req *fields.DeleteFieldRequest) error {
	err := s.repo.DeleteFieldByID(ctx, uint64(req.FieldId))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to delete field: %w", err)
	}
	return nil
}

func (s *FieldService) ListFields(ctx context.Context, req *fields.ListFieldsRequest) (*fields.ListFieldsResponse, error) {
	page := uint64(req.GetPage())
	limit := uint64(req.GetLimit())

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	offset := (page - 1) * limit

	fieldsList, err := s.repo.ListFields(ctx, limit, offset)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list fields: %w", err)
	}

	resp := &fields.ListFieldsResponse{}
	for _, f := range fieldsList {
		resp.Fields = append(resp.Fields, convertFieldToProto(f))
	}

	return resp, nil
}

func (s *FieldService) GetFieldsByOrderId(ctx context.Context, req *fields.GetFieldsByOrderIdRequest) (*fields.ListFieldsResponse, error) {
	fieldsList, err := s.repo.GetFieldsByOrderId(ctx, uint64(req.OrderId))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get fields by order id: %w", err)
	}

	resp := &fields.ListFieldsResponse{}
	for _, f := range fieldsList {
		resp.Fields = append(resp.Fields, convertFieldToProto(f))
	}

	return resp, nil
}

func (s *FieldService) GetFieldsByUserId(ctx context.Context, req *fields.GetFieldByUserIDRequest) (*fields.ListFieldsResponse, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	if claims.Role == pb.UserRole_CONTRACTOR {
		if req.UserId != int32(claims.ID) {
			return nil, status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	fieldsList, err := s.repo.GetFieldsByUserId(ctx, uint64(req.UserId))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get fields by user id: %w", err)
	}

	resp := &fields.ListFieldsResponse{}
	for _, f := range fieldsList {
		resp.Fields = append(resp.Fields, convertFieldToProto(f))
	}

	return resp, nil
}

func convertFieldToProto(m *models.Field) *fields.Field {
	if m == nil {
		return nil
	}

	return &fields.Field{
		FieldId:         int32(m.ID),
		UserId:          int32(m.UserID),
		CadastralNumber: m.CadastralNumber,
		MapFile:         m.MapFile,
	}
}

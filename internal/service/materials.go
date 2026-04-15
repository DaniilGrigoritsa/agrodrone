package service

import (
	"agrodrone/api/gen/materials"
	pb "agrodrone/api/gen/users"
	"agrodrone/internal/models"
	"agrodrone/internal/repository"
	"agrodrone/internal/utils"
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MaterialRepository interface {
	CreateMaterial(ctx context.Context, material *models.Material) (*models.Material, error)
	GetMaterialByID(ctx context.Context, id uint64) (*models.Material, error)
	UpdateMaterial(ctx context.Context, material *models.Material) error
	DeleteMaterialByID(ctx context.Context, id uint64) error
	ListMaterials(ctx context.Context, limit, offset uint64) ([]*models.Material, error)
	GetMaterialsByUserId(ctx context.Context, userID uint64) ([]*models.Material, error)
	SelectMaterial(ctx context.Context, sm *models.SelectedMaterial) (*models.SelectedMaterial, error)
	UnselectMaterial(ctx context.Context, materialID, orderID int32) error
	ListSelectedMaterials(ctx context.Context, orderID int32) ([]*models.SelectedMaterial, error)
}

type MaterialService struct {
	repo      MaterialRepository
	orderRepo OrderRepository
}

func NewMaterialService(repo MaterialRepository, orderRepo OrderRepository) *MaterialService {
	return &MaterialService{
		repo:      repo,
		orderRepo: orderRepo,
	}
}

func (s *MaterialService) CreateMaterial(ctx context.Context, req *materials.CreateMaterialRequest) (*materials.Material, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	m := &models.Material{
		UserID: claims.ID,
		Type:   req.GetMaterialType(),
		Name:   req.GetMaterialName(),
		Amount: uint64(req.GetAmount()),
		Status: req.GetStatus(),
	}

	res, err := s.repo.CreateMaterial(ctx, m)
	if err != nil {
		return nil, fmt.Errorf("failed to create material: %w", err)
	}

	return convertMaterialToProto(res), nil
}

func (s *MaterialService) GetMaterial(ctx context.Context, req *materials.GetMaterialRequest) (*materials.Material, error) {
	m, err := s.repo.GetMaterialByID(ctx, uint64(req.GetMaterialId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get material: %w", err)
	}

	return convertMaterialToProto(m), nil
}

func (s *MaterialService) UpdateMaterial(ctx context.Context, req *materials.UpdateMaterialRequest) (*materials.Material, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	material, err := s.repo.GetMaterialByID(ctx, uint64(req.GetMaterialId()))
	if err != nil {
		return nil, fmt.Errorf("failed to get material by id: %w", err)
	}

	if claims.Role != pb.UserRole_MANAGER {
		if claims.ID != material.UserID {
			return nil, status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	m := &models.Material{
		ID:     uint64(req.GetMaterialId()),
		Type:   req.GetMaterialType(),
		Name:   req.GetMaterialName(),
		Amount: uint64(req.GetAmount()),
		Status: req.GetStatus(),
	}

	err = s.repo.UpdateMaterial(ctx, m)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to update material: %w", err)
	}

	return convertMaterialToProto(m), nil
}

func (s *MaterialService) DeleteMaterial(ctx context.Context, req *materials.DeleteMaterialRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to get user by id: %w", err)
	}

	material, err := s.repo.GetMaterialByID(ctx, uint64(req.GetMaterialId()))
	if err != nil {
		return fmt.Errorf("failed to get material by id: %w", err)
	}

	if claims.Role != pb.UserRole_MANAGER {
		if claims.ID != material.UserID {
			return status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	err = s.repo.DeleteMaterialByID(ctx, uint64(req.GetMaterialId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to delete material: %w", err)
	}
	return nil
}

func (s *MaterialService) ListMaterials(ctx context.Context, req *materials.ListMaterialsRequest) (*materials.ListMaterialsResponse, error) {
	page := uint64(req.GetPage())
	limit := uint64(req.GetLimit())

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	offset := (page - 1) * limit

	list, err := s.repo.ListMaterials(ctx, limit, offset)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list materials: %w", err)
	}

	var pbMaterials []*materials.Material
	for _, m := range list {
		pbMaterials = append(pbMaterials, convertMaterialToProto(m))
	}

	return &materials.ListMaterialsResponse{Materials: pbMaterials}, nil
}

func (s *MaterialService) GetMaterialsByUserId(ctx context.Context, req *materials.GetMaterialsByUserIdRequest) (*materials.ListMaterialsResponse, error) {
	list, err := s.repo.GetMaterialsByUserId(ctx, uint64(req.GetUserId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list materials: %w", err)
	}

	var pbMaterials []*materials.Material
	for _, m := range list {
		pbMaterials = append(pbMaterials, convertMaterialToProto(m))
	}

	return &materials.ListMaterialsResponse{Materials: pbMaterials}, nil
}

func (s *MaterialService) SelectMaterial(ctx context.Context, req *materials.SelectMaterialRequest) (*materials.SelectedMaterial, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	orderIds, err := s.orderRepo.GetOrdersByContractorID(ctx, claims.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotAuthorized
		}
		return nil, err
	}

	authorized := false
	for _, id := range orderIds {
		if id == uint64(req.OrderId) {
			authorized = true
			break
		}
	}
	if !authorized {
		return nil, ErrNotAuthorized
	}

	sm := &models.SelectedMaterial{
		OrderID:    uint64(req.GetOrderId()),
		MaterialID: uint64(req.GetMaterialId()),
		Amount:     uint64(req.GetAmount()),
	}

	res, err := s.repo.SelectMaterial(ctx, sm)
	if err != nil {
		return nil, fmt.Errorf("failed to select material: %w", err)
	}

	return convertSelectedMaterialToProto(res), nil
}

func (s *MaterialService) UnselectMaterial(ctx context.Context, req *materials.UnselectMaterialRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to get user by id: %w", err)
	}

	orderIds, err := s.orderRepo.GetOrdersByContractorID(ctx, claims.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotAuthorized
		}
		return err
	}

	authorized := false
	for _, id := range orderIds {
		if id == uint64(req.OrderId) {
			authorized = true
			break
		}
	}
	if !authorized {
		return ErrNotAuthorized
	}

	err = s.repo.UnselectMaterial(ctx, req.MaterialId, req.OrderId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to unselect material: %w", err)
	}
	return nil
}

func (s *MaterialService) ListSelectedMaterials(ctx context.Context, req *materials.ListSelectedMaterialsRequest) (*materials.ListSelectedMaterialsResponse, error) {
	list, err := s.repo.ListSelectedMaterials(ctx, req.OrderId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list selected materials: %w", err)
	}

	resp := &materials.ListSelectedMaterialsResponse{}
	for _, sm := range list {
		resp.SelectedMaterials = append(resp.SelectedMaterials, convertSelectedMaterialToProto(sm))
	}

	return resp, nil
}

func convertMaterialToProto(m *models.Material) *materials.Material {
	return &materials.Material{
		MaterialId:   int32(m.ID),
		MaterialType: m.Type,
		MaterialName: m.Name,
		Amount:       int32(m.Amount),
		Status:       m.Status,
		CreatedAt:    m.CreatedAt.Format(time.RFC3339),
	}
}

func convertSelectedMaterialToProto(sm *models.SelectedMaterial) *materials.SelectedMaterial {
	return &materials.SelectedMaterial{
		Id:         int32(sm.ID),
		OrderId:    int32(sm.OrderID),
		MaterialId: int32(sm.MaterialID),
		Amount:     int32(sm.Amount),
	}
}

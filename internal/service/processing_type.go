package service

import (
	"agrodrone/api/gen/processing"
	"agrodrone/internal/models"
	"agrodrone/internal/repository"
	"context"
	"errors"
	"fmt"
)

type ProcessingTypeRepository interface {
	CreateProcessingType(ctx context.Context, pt *models.ProcessingType) (*models.ProcessingType, error)
	GetProcessingTypeByID(ctx context.Context, id uint64) (*models.ProcessingType, error)
	UpdateProcessingType(ctx context.Context, pt *models.ProcessingType) error
	DeleteProcessingTypeByID(ctx context.Context, id uint64) error
	ListProcessingTypes(ctx context.Context) ([]*models.ProcessingType, error)
}

type ProcessingTypeService struct {
	repo ProcessingTypeRepository
}

func NewProcessingTypeService(repo ProcessingTypeRepository) *ProcessingTypeService {
	return &ProcessingTypeService{
		repo: repo,
	}
}

func (s *ProcessingTypeService) CreateProcessingType(ctx context.Context, req *processing.CreateProcessingTypeRequest) (*processing.ProcessingType, error) {
	pt := &models.ProcessingType{
		TypeName:        req.TypeName,
		TypeDescription: req.TypeDescription,
	}

	created, err := s.repo.CreateProcessingType(ctx, pt)
	if err != nil {
		return nil, err
	}

	return processingTypeModelToProto(created), nil
}

func (s *ProcessingTypeService) GetProcessingType(ctx context.Context, req *processing.GetProcessingTypeRequest) (*processing.ProcessingType, error) {
	pt, err := s.repo.GetProcessingTypeByID(ctx, uint64(req.TypeId))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get processing type: %w", err)
	}
	return processingTypeModelToProto(pt), nil
}

func (s *ProcessingTypeService) UpdateProcessingType(ctx context.Context, req *processing.UpdateProcessingTypeRequest) (*processing.ProcessingType, error) {
	pt := &models.ProcessingType{
		ID:              uint64(req.TypeId),
		TypeName:        req.TypeName,
		TypeDescription: req.TypeDescription,
	}

	if err := s.repo.UpdateProcessingType(ctx, pt); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to update processing type: %w", err)
	}

	return processingTypeModelToProto(pt), nil
}

func (s *ProcessingTypeService) DeleteProcessingType(ctx context.Context, req *processing.DeleteProcessingTypeRequest) error {
	err := s.repo.DeleteProcessingTypeByID(ctx, uint64(req.TypeId))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to delete processing type: %w", err)
	}
	return nil
}

func (s *ProcessingTypeService) ListProcessingTypes(ctx context.Context) (*processing.ListProcessingTypesResponse, error) {
	pts, err := s.repo.ListProcessingTypes(ctx)
	if err != nil {
		return nil, err
	}

	resp := &processing.ListProcessingTypesResponse{}
	for _, pt := range pts {
		resp.Types = append(resp.Types, processingTypeModelToProto(pt))
	}

	return resp, nil
}

func processingTypeModelToProto(pt *models.ProcessingType) *processing.ProcessingType {
	return &processing.ProcessingType{
		TypeId:          int32(pt.ID),
		TypeName:        pt.TypeName,
		TypeDescription: pt.TypeDescription,
	}
}

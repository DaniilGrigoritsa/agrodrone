package service

import (
	"agrodrone/api/gen/drones"
	pb "agrodrone/api/gen/users"
	"agrodrone/internal/models"
	"agrodrone/internal/repository"
	"agrodrone/internal/utils"
	"agrodrone/pkg/config"
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type DroneRepository interface {
	CreateDrone(ctx context.Context, drone *models.Drone) (*models.Drone, error)
	GetDroneByID(ctx context.Context, id uint64) (*models.Drone, error)
	UpdateDrone(ctx context.Context, drone *models.Drone) (*models.Drone, error)
	UpdateDroneQuantity(ctx context.Context, droneID, quantity int32) error
	DeleteDroneByID(ctx context.Context, id uint64) error
	ListDrones(ctx context.Context, limit, offset uint64) ([]*models.Drone, error)
	GetDronesByIds(ctx context.Context, droneIDs []uint64) ([]*models.Drone, error)
	GetDronesByUserId(ctx context.Context, userID uint64) ([]*models.Drone, error)
	SelectDrone(ctx context.Context, sd *models.SelectedDrone) (*models.SelectedDrone, error)
	UpdateSelectedDroneQuantity(ctx context.Context, id, quantity int32) error
	DeleteSelectedDrone(ctx context.Context, id int32) error
	GetSelectedDroneByID(ctx context.Context, id int32) (*models.SelectedDrone, error)
	GetTotalSelectedQuantityByDroneID(ctx context.Context, droneID int32) (int32, error)
	ListSelectedDrones(ctx context.Context, orderID int32) ([]*models.SelectedDrone, error)
	AddRecommendedDrone(ctx context.Context, typeID, droneID int32) error
	RemoveRecommendedDrone(ctx context.Context, typeID, droneID int32) error
	ListRecommendedDrones(ctx context.Context, typeID int32) ([]*models.RecommendedDrone, error)
	SetDroneImageKey(ctx context.Context, droneID int32, imageKey string) error
}

type DroneService struct {
	repo          DroneRepository
	orderRepo     OrderRepository
	bucket        string
	objectStorage *ObjectStorageService
}

func NewDroneService(cfg config.DroneDonfig, repo DroneRepository, orderRepo OrderRepository, objectStorage *ObjectStorageService) *DroneService {
	return &DroneService{
		repo:          repo,
		orderRepo:     orderRepo,
		bucket:        cfg.BucketName,
		objectStorage: objectStorage,
	}
}

func (s *DroneService) CreateDrone(ctx context.Context, req *drones.CreateDroneRequest) (*drones.Drone, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	drone := &models.Drone{
		Name:                 req.GetDroneName(),
		UserID:               claims.ID,
		BatteryChargeTime:    req.GetBatteryChargeTime(),
		FlightTime:           req.GetFlightTime(),
		MaxWindSpeed:         req.GetMaxWindSpeed(),
		MaxFlightSpeed:       req.GetMaxFlightSpeed(),
		MaxWorkingSpeed:      req.GetMaxWorkingSpeed(),
		Weight:               req.GetWeight(),
		LiftCapacity:         req.GetLiftCapacity(),
		Width:                req.GetWidth(),
		Height:               req.GetHeight(),
		OperatingTemperature: req.GetOperatingTemperature(),
		MaxFlightHeight:      req.GetMaxFlightHeight(),
		RotationSpeed:        req.GetRotationSpeed(),
		Quantity:             uint64(req.GetQuantity()),
	}

	if req.Spraying != nil {
		drone.SprayingParams = &models.DroneSprayingParams{
			FlowRate: req.Spraying.GetFlowRate(),
			Capacity: req.Spraying.GetCapacity(),
			Width:    req.Spraying.GetWidth(),
		}
	}

	if req.Spreading != nil {
		drone.SpreadingParams = &models.DroneSpreadingParams{
			FlowRate: req.Spreading.GetFlowRate(),
			Capacity: req.Spreading.GetCapacity(),
			Width:    req.Spreading.GetWidth(),
		}
	}

	res, err := s.repo.CreateDrone(ctx, drone)
	if err != nil {
		return nil, fmt.Errorf("failed to create drone: %w", err)
	}

	return s.convertDroneToProto(res), nil
}

func (s *DroneService) GetDrone(ctx context.Context, req *drones.GetDroneRequest) (*drones.Drone, error) {
	drone, err := s.repo.GetDroneByID(ctx, uint64(req.GetDroneId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get drone by id: %w", err)
	}

	return s.convertDroneToProto(drone), nil
}

func (s *DroneService) UpdateDrone(ctx context.Context, req *drones.UpdateDroneRequest) (*drones.Drone, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	d, err := s.repo.GetDroneByID(ctx, uint64(req.GetDroneId()))
	if err != nil {
		return nil, fmt.Errorf("failed to get drone by id: %w", err)
	}

	if claims.Role != pb.UserRole_MANAGER {
		if claims.ID != d.UserID {
			return nil, status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	drone := &models.Drone{
		ID:                   uint64(req.GetDroneId()),
		Name:                 req.GetDroneName(),
		BatteryChargeTime:    req.GetBatteryChargeTime(),
		FlightTime:           req.GetFlightTime(),
		MaxWindSpeed:         req.GetMaxWindSpeed(),
		MaxFlightSpeed:       req.GetMaxFlightSpeed(),
		MaxWorkingSpeed:      req.GetMaxWorkingSpeed(),
		Weight:               req.GetWeight(),
		LiftCapacity:         req.GetLiftCapacity(),
		Width:                req.GetWidth(),
		Height:               req.GetHeight(),
		OperatingTemperature: req.GetOperatingTemperature(),
		MaxFlightHeight:      req.GetMaxFlightHeight(),
		RotationSpeed:        req.GetRotationSpeed(),
	}

	if req.Spraying != nil {
		drone.SprayingParams = &models.DroneSprayingParams{
			FlowRate: req.Spraying.GetFlowRate(),
			Capacity: req.Spraying.GetCapacity(),
			Width:    req.Spraying.GetWidth(),
		}
	}

	if req.Spreading != nil {
		drone.SpreadingParams = &models.DroneSpreadingParams{
			FlowRate: req.Spreading.GetFlowRate(),
			Capacity: req.Spreading.GetCapacity(),
			Width:    req.Spreading.GetWidth(),
		}
	}

	drone, err = s.repo.UpdateDrone(ctx, drone)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to update drone: %w", err)
	}

	return s.convertDroneToProto(drone), nil
}

func (s *DroneService) UpdateDroneQuantity(ctx context.Context, req *drones.UpdateDroneQuantityRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to get user by id: %w", err)
	}

	droneID := uint64(req.GetDroneId())
	d, err := s.repo.GetDroneByID(ctx, droneID)
	if err != nil {
		return fmt.Errorf("failed to get drone by id: %w", err)
	}

	if claims.Role != pb.UserRole_MANAGER {
		if claims.ID != d.UserID {
			return status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	selectedQuantity, err := s.repo.GetTotalSelectedQuantityByDroneID(ctx, int32(droneID))
	if err != nil {
		return fmt.Errorf("failed to get total selected quantity by drone id: %w", err)
	}

	newQuantity := req.Quantity
	if newQuantity < selectedQuantity {
		return fmt.Errorf("new quantity: %v is less then currenly selected quantity: %v", newQuantity, selectedQuantity)
	}

	if err := s.repo.UpdateDroneQuantity(ctx, int32(droneID), newQuantity); err != nil {
		return fmt.Errorf("failed to update drone quantity: %w", err)
	}

	return nil
}

func (s *DroneService) DeleteDrone(ctx context.Context, req *drones.DeleteDroneRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to get user by id: %w", err)
	}

	d, err := s.repo.GetDroneByID(ctx, uint64(req.GetDroneId()))
	if err != nil {
		return fmt.Errorf("failed to get drone by id: %w", err)
	}

	if claims.Role != pb.UserRole_MANAGER {
		if claims.ID != d.UserID {
			return status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	err = s.repo.DeleteDroneByID(ctx, uint64(req.GetDroneId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to delete drone: %w", err)
	}

	return nil
}

func (s *DroneService) ListDrones(ctx context.Context, req *drones.ListDronesRequest) (*drones.ListDronesResponse, error) {
	page := uint64(req.GetPage())
	limit := uint64(req.GetLimit())

	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 10
	}

	offset := (page - 1) * limit

	dronesList, err := s.repo.ListDrones(ctx, limit, offset)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list drones: %w", err)
	}

	var pbDrones []*drones.Drone
	for _, drone := range dronesList {
		pbDrones = append(pbDrones, s.convertDroneToProto(drone))
	}

	return &drones.ListDronesResponse{Drones: pbDrones}, nil
}

func (s *DroneService) GetDronesByUserId(ctx context.Context, req *drones.GetDronesByUserIdRequest) (*drones.ListDronesResponse, error) {
	dronesList, err := s.repo.GetDronesByUserId(ctx, uint64(req.GetUserId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list drones: %w", err)
	}

	var pbDrones []*drones.Drone
	for _, drone := range dronesList {
		pbDrones = append(pbDrones, s.convertDroneToProto(drone))
	}

	return &drones.ListDronesResponse{Drones: pbDrones}, nil
}

func (s *DroneService) GenerateUploadURL(ctx context.Context, req *drones.GenerateUrlRequest) (*drones.GenerateUrlResponse, error) {
	drone, err := s.repo.GetDroneByID(ctx, uint64(req.DroneId))
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("drone-%d.jpg", drone.ID)
	url, err := s.objectStorage.GenerateUploadURL(s.bucket, key)
	if err != nil {
		return nil, err
	}

	return &drones.GenerateUrlResponse{Url: url}, nil
}

func (s *DroneService) GenerateDownloadURL(ctx context.Context, req *drones.GenerateUrlRequest) (*drones.GenerateUrlResponse, error) {
	drone, err := s.repo.GetDroneByID(ctx, uint64(req.DroneId))
	if err != nil {
		return nil, err
	}

	if drone.ImageKey == "" {
		return nil, fmt.Errorf("no image for this drone")
	}

	url, err := s.objectStorage.GenerateDownloadURL(s.bucket, drone.ImageKey)
	if err != nil {
		return nil, err
	}

	return &drones.GenerateUrlResponse{Url: url}, nil
}

func (s *DroneService) ConfirmUpload(ctx context.Context, req *drones.ConfirmUploadRequest) error {
	key := fmt.Sprintf("drone-%d.jpg", req.DroneId)

	exists, err := s.objectStorage.ObjectExists(ctx, s.bucket, key)
	if err != nil {
		return fmt.Errorf("failed to check object in storage: %w", err)
	}
	if !exists {
		return fmt.Errorf("object not found in storage for drone %d", req.DroneId)
	}

	if err := s.repo.SetDroneImageKey(ctx, req.DroneId, key); err != nil {
		return fmt.Errorf("failed to save image key for drone %d: %w", req.DroneId, err)
	}

	return nil
}

func (s *DroneService) SelectDrone(ctx context.Context, req *drones.SelectDroneRequest) (*drones.SelectedDrone, error) {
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

	var endDate *time.Time
	if req.EndDate != nil {
		t := req.EndDate.AsTime()
		endDate = &t
	}

	sd := &models.SelectedDrone{
		DroneID:   uint64(req.DroneId),
		OrderID:   uint64(req.OrderId),
		StartDate: req.StartDate.AsTime(),
		EndDate:   endDate,
		Quantity:  uint64(req.Quantity),
	}

	sd, err = s.repo.SelectDrone(ctx, sd)
	if err != nil {
		return nil, err
	}

	return convertSelectedDroneToProto(sd), nil
}

func (s *DroneService) UnselectDrone(ctx context.Context, req *drones.UnselectDroneRequest) error {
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

	selectedDrone, err := s.repo.GetSelectedDroneByID(ctx, req.Id)
	if err != nil {
		if err == ErrNotFound {
			return fmt.Errorf("invalid selected drone id: %v", req.Id)
		}
		return fmt.Errorf("failed to get drone by id: %w", err)
	}

	authorized := false
	for _, id := range orderIds {
		if id == selectedDrone.OrderID {
			authorized = true
			break
		}
	}
	if !authorized {
		return ErrNotAuthorized
	}

	if err := s.repo.DeleteSelectedDrone(ctx, req.Id); err != nil {
		return fmt.Errorf("failed to delete selected drone: %w", err)
	}

	return nil
}

func (s *DroneService) UpdateSelectedDroneQuantity(ctx context.Context, req *drones.UpdateSelectedDroneQuantityRequest) error {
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

	selectedDrone, err := s.repo.GetSelectedDroneByID(ctx, req.Id)
	if err != nil {
		if err == ErrNotFound {
			return fmt.Errorf("invalid selected drone id: %v", req.Id)
		}
		return fmt.Errorf("failed to get drone by id: %w", err)
	}

	authorized := false
	for _, id := range orderIds {
		if id == selectedDrone.OrderID {
			authorized = true
			break
		}
	}
	if !authorized {
		return ErrNotAuthorized
	}

	drone, err := s.repo.GetDroneByID(ctx, selectedDrone.DroneID)
	if err != nil {
		return fmt.Errorf("failed to get drone by id: %w", err)
	}

	totalSelectedQuantity, err := s.repo.GetTotalSelectedQuantityByDroneID(ctx, int32(drone.ID))
	if err != nil {
		return fmt.Errorf("failed to get total selected drone quantity: %w", err)
	}

	availQ := int32(drone.Quantity) + int32(selectedDrone.Quantity) - totalSelectedQuantity

	if req.Quantity > availQ {
		return fmt.Errorf("requested quantity: %v is greater then available: %v", req.Quantity, availQ)
	}

	if err := s.repo.UpdateSelectedDroneQuantity(ctx, req.Id, req.Quantity); err != nil {
		return fmt.Errorf("failed to update selected drone quantity: %w", err)
	}

	return nil
}

func (s *DroneService) ListSelectedDrones(ctx context.Context, req *drones.ListSelectedDronesRequest) (*drones.ListSelectedDronesResponse, error) {
	selected, err := s.repo.ListSelectedDrones(ctx, req.OrderId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	resp := &drones.ListSelectedDronesResponse{}
	for _, sd := range selected {
		resp.SelectedDrones = append(resp.SelectedDrones, convertSelectedDroneToProto(sd))
	}

	return resp, nil
}

func (s *DroneService) AddRecommendedDrone(ctx context.Context, req *drones.AddRecommendedDroneRequest) error {
	return s.repo.AddRecommendedDrone(ctx, req.TypeId, req.DroneId)
}

func (s *DroneService) RemoveRecommendedDrone(ctx context.Context, req *drones.RemoveRecommendedDroneRequest) error {
	return s.repo.RemoveRecommendedDrone(ctx, req.TypeId, req.DroneId)
}

func (s *DroneService) ListRecommendedDrones(ctx context.Context, req *drones.ListRecommendedDronesRequest) (*drones.ListRecommendedDronesResponse, error) {
	recommended, err := s.repo.ListRecommendedDrones(ctx, req.TypeId)
	if err != nil {
		return nil, err
	}

	resp := &drones.ListRecommendedDronesResponse{}
	for _, rd := range recommended {
		resp.RecommendedDrones = append(resp.RecommendedDrones, convertRecommendedDroneToProto(rd))
	}

	return resp, nil
}

func (s *DroneService) convertDroneToProto(drone *models.Drone) *drones.Drone {
	pbDrone := &drones.Drone{
		DroneId:              int32(drone.ID),
		DroneName:            drone.Name,
		BatteryChargeTime:    drone.BatteryChargeTime,
		FlightTime:           drone.FlightTime,
		MaxWindSpeed:         drone.MaxWindSpeed,
		MaxFlightSpeed:       drone.MaxFlightSpeed,
		MaxWorkingSpeed:      drone.MaxWorkingSpeed,
		Weight:               drone.Weight,
		LiftCapacity:         drone.LiftCapacity,
		Width:                drone.Width,
		Height:               drone.Height,
		OperatingTemperature: drone.OperatingTemperature,
		MaxFlightHeight:      drone.MaxFlightHeight,
		RotationSpeed:        drone.RotationSpeed,
		Quantity:             int32(drone.Quantity),
	}

	if drone.SprayingParams != nil {
		pbDrone.Spraying = &drones.DronesSprayingParams{
			Id:       int32(drone.SprayingParams.ID),
			FlowRate: drone.SprayingParams.FlowRate,
			Capacity: drone.SprayingParams.Capacity,
			Width:    drone.SprayingParams.Width,
		}
	}

	if drone.SpreadingParams != nil {
		pbDrone.Spreading = &drones.DronesSpreadingParams{
			Id:       int32(drone.SpreadingParams.ID),
			FlowRate: drone.SpreadingParams.FlowRate,
			Capacity: drone.SpreadingParams.Capacity,
			Width:    drone.SpreadingParams.Width,
		}
	}

	if drone.ImageKey != "" {
		pbDrone.ImageKey = s.objectStorage.ConvertBucketKeyToUrl(s.bucket, drone.ImageKey)
	}

	return pbDrone
}

func convertSelectedDroneToProto(drone *models.SelectedDrone) *drones.SelectedDrone {
	return &drones.SelectedDrone{
		Id:        int32(drone.ID),
		DroneId:   int32(drone.DroneID),
		OrderId:   int32(drone.OrderID),
		StartDate: timestamppb.New(drone.StartDate),
		EndDate: func() *timestamppb.Timestamp {
			if drone.EndDate != nil {
				return timestamppb.New(*drone.EndDate)
			}
			return nil
		}(),
		Quantity: int32(drone.Quantity),
	}
}

func convertRecommendedDroneToProto(drone *models.RecommendedDrone) *drones.RecommendedDrone {
	return &drones.RecommendedDrone{
		TypeId:  int32(drone.TypeID),
		DroneId: int32(drone.DroneID),
	}
}

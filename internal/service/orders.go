package service

import (
	"agrodrone/api/gen/orders"
	"agrodrone/internal/models"
	"agrodrone/internal/repository"
	"agrodrone/internal/utils"
	"context"
	"errors"
	"fmt"
	"time"

	pb "agrodrone/api/gen/users"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type OrderRepository interface {
	CreateOrder(ctx context.Context, order *models.Order) (*models.Order, error)
	GetOrderByID(ctx context.Context, id uint64) (*models.Order, error)
	UpdateOrder(ctx context.Context, order *models.Order) error
	UpdateOrderStatus(ctx context.Context, order *models.Order) error
	UpdateOrderManagerAndOperator(ctx context.Context, order *models.Order) error
	DeleteOrderByID(ctx context.Context, id uint64) error
	ListOrders(ctx context.Context, limit, offset uint64) ([]*models.Order, error)
	ListContractorOrders(ctx context.Context, contractorID uint64) ([]*models.Order, error)
	AddFieldToOrder(ctx context.Context, orderID, fieldID uint64) error
	RemoveFieldFromOrder(ctx context.Context, orderID, fieldID uint64) error
	ListFieldsForOrder(ctx context.Context, orderID uint64) ([]uint64, error)
	ActivateOrder(ctx context.Context, orderID uint64, expectedCompletion time.Time) error
	DeactivateOrder(ctx context.Context, orderID uint64) error
	GetActiveOrder(ctx context.Context, orderID uint64) (*models.ActiveOrder, error)
	GetOrdersByContractorID(ctx context.Context, contractorID uint64) ([]uint64, error)
	GetOrdersByOperatorID(ctx context.Context, operatorID uint64) ([]*models.Order, error)
}

type OrderService struct {
	repo OrderRepository
}

func NewOrderService(repo OrderRepository) *OrderService {
	return &OrderService{
		repo: repo,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, req *orders.CreateOrderRequest) (*orders.Order, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	o := &models.Order{
		ContractorID:      claims.ID,
		TypeProcessID:     uint64(req.GetTypeProcessId()),
		Status:            "In progress",
		StartDate:         req.GetDataStart().AsTime(),
		EndDate:           req.GetDataEnd().AsTime(),
		CreatedAt:         time.Now().UTC(),
		MaterialsProvided: req.GetMaterialsProvided(),
		OrderType:         *req.OrderType,
	}

	res, err := s.repo.CreateOrder(ctx, o)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return convertOrderToProto(res), nil
}

func (s *OrderService) GetOrder(ctx context.Context, req *orders.GetOrderRequest) (*orders.OrderResponse, error) {
	o, err := s.repo.GetOrderByID(ctx, uint64(req.GetOrderId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return convertOrderResponseToProto(o), nil
}

func (s *OrderService) UpdateOrder(ctx context.Context, req *orders.UpdateOrderRequest) (*orders.Order, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	if claims.Role == pb.UserRole_CONTRACTOR {
		orderIds, err := s.repo.GetOrdersByContractorID(ctx, claims.ID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, status.Error(codes.PermissionDenied, "not authorized")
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
			return nil, status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	o := &models.Order{
		ID:                uint64(req.GetOrderId()),
		ContractorID:      claims.ID,
		TypeProcessID:     uint64(req.GetTypeProcessId()),
		StartDate:         req.GetDataStart().AsTime(),
		EndDate:           req.GetDataEnd().AsTime(),
		MaterialsProvided: req.GetMaterialsProvided(),
	}

	err = s.repo.UpdateOrder(ctx, o)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	return convertOrderToProto(o), nil
}

func (s *OrderService) UpdateOrderStatus(ctx context.Context, req *orders.UpdateOrderStatusRequest) (*orders.Order, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	orderId := uint64(req.GetOrderId())
	if claims.Role == pb.UserRole_OPERATOR {
		order, err := s.repo.GetOrderByID(ctx, orderId)
		if err != nil {
			return nil, fmt.Errorf("failed to get order: %w", err)
		}

		if order.OperatorID == nil {
			return nil, fmt.Errorf("operator is not authorized to process order: %v", orderId)
		}

		if *order.OperatorID != claims.ID {
			return nil, status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	o := &models.Order{
		ID:     orderId,
		Status: req.GetStatus(),
	}

	err = s.repo.UpdateOrderStatus(ctx, o)
	if err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	o, err = s.repo.GetOrderByID(ctx, orderId)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return convertOrderToProto(o), nil
}

func (s *OrderService) DeleteOrder(ctx context.Context, req *orders.DeleteOrderRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to get user by id: %w", err)
	}

	if claims.Role == pb.UserRole_CONTRACTOR {
		orderIds, err := s.repo.GetOrdersByContractorID(ctx, claims.ID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return status.Error(codes.PermissionDenied, "not authorized")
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
			return status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	err = s.repo.DeleteOrderByID(ctx, uint64(req.GetOrderId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to delete order: %w", err)
	}
	return nil
}

func (s *OrderService) ListOrders(ctx context.Context, req *orders.ListOrdersRequest) (*orders.ListOrdersResponse, error) {
	page := uint64(req.GetPage())
	limit := uint64(req.GetLimit())

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	offset := (page - 1) * limit

	list, err := s.repo.ListOrders(ctx, limit, offset)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}

	var pbOrders []*orders.OrderResponse
	for _, o := range list {
		pbOrders = append(pbOrders, convertOrderResponseToProto(o))
	}

	return &orders.ListOrdersResponse{Orders: pbOrders}, nil
}

func (s *OrderService) ListContractorOrders(ctx context.Context, req *orders.ListContractorOrdersRequest) (*orders.ListOrdersResponse, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	contractorId := uint64(req.GetContractorId())

	if claims.Role == pb.UserRole_CONTRACTOR {
		if claims.ID != contractorId {
			return nil, status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	list, err := s.repo.ListContractorOrders(ctx, uint64(req.GetContractorId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}

	var pbOrders []*orders.OrderResponse
	for _, o := range list {
		pbOrders = append(pbOrders, convertOrderResponseToProto(o))
	}

	return &orders.ListOrdersResponse{Orders: pbOrders}, nil
}

func (s *OrderService) GetOrdersByOperator(ctx context.Context, req *orders.GetOrdersByOperatorRequest) (*orders.GetOrdersByOperatorResponse, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	operatorId := uint64(req.GetUserId())

	if claims.Role == pb.UserRole_OPERATOR {
		if claims.ID != operatorId {
			return nil, status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	list, err := s.repo.GetOrdersByOperatorID(ctx, operatorId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}

	var pbOrders []*orders.OrderResponse
	for _, o := range list {
		pbOrders = append(pbOrders, convertOrderResponseToProto(o))
	}

	return &orders.GetOrdersByOperatorResponse{Orders: pbOrders}, nil
}

func (s *OrderService) AddFieldToOrder(ctx context.Context, req *orders.AddFieldToOrderRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to extract user claims: %w", err)
	}

	if claims.Role == pb.UserRole_CONTRACTOR {
		orderIds, err := s.repo.GetOrdersByContractorID(ctx, claims.ID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return status.Error(codes.PermissionDenied, "not authorized")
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
			return status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	return s.repo.AddFieldToOrder(ctx, uint64(req.GetOrderId()), uint64(req.GetFieldId()))
}

func (s *OrderService) RemoveFieldFromOrder(ctx context.Context, req *orders.RemoveFieldFromOrderRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to extract user claims: %w", err)
	}

	if claims.Role == pb.UserRole_CONTRACTOR {
		orderIds, err := s.repo.GetOrdersByContractorID(ctx, claims.ID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return status.Error(codes.PermissionDenied, "not authorized")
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
			return status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	err = s.repo.RemoveFieldFromOrder(ctx, uint64(req.GetOrderId()), uint64(req.GetFieldId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to remove field from order: %w", err)
	}
	return nil
}

func (s *OrderService) ListFieldsForOrder(ctx context.Context, req *orders.GetFieldsForOrderRequest) (*orders.ListFieldsForOrderResponse, error) {
	fieldIDs, err := s.repo.ListFieldsForOrder(ctx, uint64(req.GetOrderId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to list fields for order: %w", err)
	}

	var pbFieldIDs []int32
	for _, f := range fieldIDs {
		pbFieldIDs = append(pbFieldIDs, int32(f))
	}

	return &orders.ListFieldsForOrderResponse{FieldIds: pbFieldIDs}, nil
}

func (s *OrderService) ActivateOrder(ctx context.Context, req *orders.ActivateOrderRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to extract user claims: %w", err)
	}

	if claims.Role == pb.UserRole_CONTRACTOR {
		orderIds, err := s.repo.GetOrdersByContractorID(ctx, claims.ID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return status.Error(codes.PermissionDenied, "not authorized")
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
			return status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	return s.repo.ActivateOrder(ctx, uint64(req.GetOrderId()), req.GetExpectedCompletion().AsTime())
}

func (s *OrderService) DeactivateOrder(ctx context.Context, req *orders.DeactivateOrderRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to extract user claims: %w", err)
	}

	if claims.Role == pb.UserRole_CONTRACTOR {
		orderIds, err := s.repo.GetOrdersByContractorID(ctx, claims.ID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return status.Error(codes.PermissionDenied, "not authorized")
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
			return status.Error(codes.PermissionDenied, "not authorized")
		}
	}

	err = s.repo.DeactivateOrder(ctx, uint64(req.GetOrderId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to deactivate order: %w", err)
	}
	return nil
}

func (s *OrderService) GetActiveOrder(ctx context.Context, req *orders.GetActiveOrderRequest) (*orders.ActiveOrderResponse, error) {
	ao, err := s.repo.GetActiveOrder(ctx, uint64(req.GetOrderId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get active order: %w", err)
	}

	return &orders.ActiveOrderResponse{
		OrderId:            int32(ao.OrderID),
		ExpectedCompletion: timestamppb.New(ao.ExpectedCompletion),
	}, nil
}

func (s *OrderService) TakeOrderToWork(ctx context.Context, orderID int32, managerID uint64, operatorID uint64) error {
	order, err := s.repo.GetOrderByID(ctx, uint64(orderID))
	if err != nil {
		return err
	}

	order.ManagerID = &managerID
	order.OperatorID = &operatorID

	return s.repo.UpdateOrderManagerAndOperator(ctx, order)
}

func convertOrderToProto(o *models.Order) *orders.Order {
	return &orders.Order{
		OrderId:           int32(o.ID),
		ContractorId:      int32(o.ContractorID),
		TypeProcessId:     int32(o.TypeProcessID),
		Status:            o.Status,
		CreatedAt:         timestamppb.New(o.CreatedAt),
		DataStart:         timestamppb.New(o.StartDate),
		DataEnd:           timestamppb.New(o.EndDate),
		MaterialsProvided: o.MaterialsProvided,
		OrderType:         o.OrderType,
	}
}

func convertOrderResponseToProto(o *models.Order) *orders.OrderResponse {
	var managerID *wrapperspb.Int32Value
	var operatorID *wrapperspb.Int32Value

	if o.ManagerID != nil {
		managerID = wrapperspb.Int32(int32(*o.ManagerID))
	}
	if o.OperatorID != nil {
		operatorID = wrapperspb.Int32(int32(*o.OperatorID))
	}

	return &orders.OrderResponse{
		OrderId:           int32(o.ID),
		ContractorId:      int32(o.ContractorID),
		TypeProcessId:     int32(o.TypeProcessID),
		Status:            o.Status,
		CreatedAt:         timestamppb.New(o.CreatedAt),
		DataStart:         timestamppb.New(o.StartDate),
		DataEnd:           timestamppb.New(o.EndDate),
		MaterialsProvided: o.MaterialsProvided,
		OrderType:         o.OrderType,
		ManagerId:         managerID,
		OperatorId:        operatorID,
	}
}

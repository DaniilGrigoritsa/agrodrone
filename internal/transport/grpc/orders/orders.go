package orders

import (
	pb "agrodrone/api/gen/orders"
	"agrodrone/internal/service"
	"agrodrone/internal/utils"
	"context"
	"errors"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Service interface {
	CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.Order, error)
	GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.OrderResponse, error)
	UpdateOrder(ctx context.Context, req *pb.UpdateOrderRequest) (*pb.Order, error)
	UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.Order, error)
	DeleteOrder(ctx context.Context, req *pb.DeleteOrderRequest) error
	ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error)
	ListContractorOrders(ctx context.Context, req *pb.ListContractorOrdersRequest) (*pb.ListOrdersResponse, error)
	AddFieldToOrder(ctx context.Context, req *pb.AddFieldToOrderRequest) error
	RemoveFieldFromOrder(ctx context.Context, req *pb.RemoveFieldFromOrderRequest) error
	ListFieldsForOrder(ctx context.Context, req *pb.GetFieldsForOrderRequest) (*pb.ListFieldsForOrderResponse, error)
	ActivateOrder(ctx context.Context, req *pb.ActivateOrderRequest) error
	DeactivateOrder(ctx context.Context, req *pb.DeactivateOrderRequest) error
	GetActiveOrder(ctx context.Context, req *pb.GetActiveOrderRequest) (*pb.ActiveOrderResponse, error)
	TakeOrderToWork(ctx context.Context, orderID int32, managerID uint64, operatorID uint64) error
	GetOrdersByOperator(ctx context.Context, req *pb.GetOrdersByOperatorRequest) (*pb.GetOrdersByOperatorResponse, error)
}

type OrdersHandler struct {
	pb.UnimplementedOrdersServiceServer
	service Service
}

func NewOrdersHandler(service Service) *OrdersHandler {
	return &OrdersHandler{
		service: service,
	}
}

func (s *OrdersHandler) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.Order, error) {
	orderType := req.GetOrderType()
	if orderType != "DEFAULT" && orderType != "SPLIT" {
		return nil, status.Errorf(codes.InvalidArgument, "invalid order type: %s", orderType)
	}

	req.OrderType = &orderType
	res, err := s.service.CreateOrder(ctx, req)
	if err != nil {
		log.Printf("failed to create order: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *OrdersHandler) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.OrderResponse, error) {
	res, err := s.service.GetOrder(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to get order: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *OrdersHandler) UpdateOrder(ctx context.Context, req *pb.UpdateOrderRequest) (*pb.Order, error) {
	res, err := s.service.UpdateOrder(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to update order: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *OrdersHandler) UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.Order, error) {
	res, err := s.service.UpdateOrderStatus(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to update order status: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *OrdersHandler) DeleteOrder(ctx context.Context, req *pb.DeleteOrderRequest) (*emptypb.Empty, error) {
	err := s.service.DeleteOrder(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to delete order: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (s *OrdersHandler) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	res, err := s.service.ListOrders(ctx, req)
	if err != nil {
		log.Printf("failed to list orders: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *OrdersHandler) ListContractorOrders(ctx context.Context, req *pb.ListContractorOrdersRequest) (*pb.ListOrdersResponse, error) {
	res, err := s.service.ListContractorOrders(ctx, req)
	if err != nil {
		log.Printf("failed to list orders: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *OrdersHandler) GetOrdersByOperator(ctx context.Context, req *pb.GetOrdersByOperatorRequest) (*pb.GetOrdersByOperatorResponse, error) {
	res, err := s.service.GetOrdersByOperator(ctx, req)
	if err != nil {
		log.Printf("failed to get orders by operator: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *OrdersHandler) AddFieldToOrder(ctx context.Context, req *pb.AddFieldToOrderRequest) (*emptypb.Empty, error) {
	if err := s.service.AddFieldToOrder(ctx, req); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to add field to order: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (s *OrdersHandler) RemoveFieldFromOrder(ctx context.Context, req *pb.RemoveFieldFromOrderRequest) (*emptypb.Empty, error) {
	if err := s.service.RemoveFieldFromOrder(ctx, req); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to remove field from order: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (s *OrdersHandler) ListFieldsForOrder(ctx context.Context, req *pb.GetFieldsForOrderRequest) (*pb.ListFieldsForOrderResponse, error) {
	res, err := s.service.ListFieldsForOrder(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to list fields for order: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *OrdersHandler) ActivateOrder(ctx context.Context, req *pb.ActivateOrderRequest) (*emptypb.Empty, error) {
	if err := s.service.ActivateOrder(ctx, req); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to activate order: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (s *OrdersHandler) DeactivateOrder(ctx context.Context, req *pb.DeactivateOrderRequest) (*emptypb.Empty, error) {
	if err := s.service.DeactivateOrder(ctx, req); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to deactivate order: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (s *OrdersHandler) GetActiveOrder(ctx context.Context, req *pb.GetActiveOrderRequest) (*pb.ActiveOrderResponse, error) {
	res, err := s.service.GetActiveOrder(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to get active order: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *OrdersHandler) TakeOrderToWork(ctx context.Context, req *pb.TakeOrderToWorkRequest) (*pb.TakeOrderToWorkResponse, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	managerID := claims.ID

	err = s.service.TakeOrderToWork(ctx, req.OrderId, managerID, uint64(req.OperatorId))
	if err != nil {
		return nil, err
	}

	return &pb.TakeOrderToWorkResponse{}, nil
}

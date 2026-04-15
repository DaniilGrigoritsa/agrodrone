package workflow

import (
	"context"
	"fmt"
	"log"
	"regexp"

	pb "agrodrone/api/gen/workflow"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service interface {
	AnalyzeField(ctx context.Context, req *pb.AnalyzeFieldRequest) (*pb.AnalyzeFieldResponse, error)
	SplitFieldWithoutIndex(ctx context.Context, req *pb.SplitFieldWithoutIndexRequest) (*pb.SplitFieldWithoutIndexResponse, error)
	MergePlots(ctx context.Context, req *pb.MergePlotsRequest) (*pb.MergePlotsResponse, error)
	CalculateDronePaths(ctx context.Context, req *pb.CalculateDronePathsRequest) (*pb.CalculateDronePathsResponse, error)
	GetInputsByOrderId(ctx context.Context, req *pb.GetInputsByOrderIdRequest) (*pb.GetInputsByOrderIdResponse, error)
	GetResultByInputId(ctx context.Context, req *pb.GetResultByInputIdRequest) (*pb.GetResultByInputIdResponse, error)
}

type WorkflowHandler struct {
	pb.UnimplementedWorkflowServiceServer
	service Service
}

func NewWorkflowHandler(service Service) *WorkflowHandler {
	return &WorkflowHandler{
		service: service,
	}
}

func (s *WorkflowHandler) AnalyzeField(ctx context.Context, req *pb.AnalyzeFieldRequest) (*pb.AnalyzeFieldResponse, error) {
	res, err := s.service.AnalyzeField(ctx, req)
	if err != nil {
		log.Printf("analyze field error: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *WorkflowHandler) SplitFieldWithoutIndex(ctx context.Context, req *pb.SplitFieldWithoutIndexRequest) (*pb.SplitFieldWithoutIndexResponse, error) {
	res, err := s.service.SplitFieldWithoutIndex(ctx, req)
	if err != nil {
		log.Printf("split field without index error: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *WorkflowHandler) MergePlots(ctx context.Context, req *pb.MergePlotsRequest) (*pb.MergePlotsResponse, error) {
	if !isValidPlotId(req.PlotId1) {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("invalid plot id format: %v:", req.PlotId1))
	}
	if !isValidPlotId(req.PlotId2) {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("invalid plot id format: %v:", req.PlotId2))
	}

	res, err := s.service.MergePlots(ctx, req)
	if err != nil {
		log.Printf("merge plots error: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *WorkflowHandler) CalculateDronePaths(ctx context.Context, req *pb.CalculateDronePathsRequest) (*pb.CalculateDronePathsResponse, error) {
	if req.ProcessingMode != "spraying" && req.ProcessingMode != "spreading" {
		return nil, status.Error(codes.InvalidArgument, "drones are not provided")
	}
	if len(req.DroneIds) == 0 {
		return nil, status.Error(codes.InvalidArgument, "drones are not provided")
	}
	if len(req.DroneTasks) == 0 {
		return nil, status.Error(codes.InvalidArgument, "drone tasks are not provided")
	}
	if len(req.NumType) == 0 {
		return nil, status.Error(codes.InvalidArgument, "num type are not provided")
	}

	res, err := s.service.CalculateDronePaths(ctx, req)
	if err != nil {
		log.Printf("calculate drone paths error: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *WorkflowHandler) GetInputsByOrderId(ctx context.Context, req *pb.GetInputsByOrderIdRequest) (*pb.GetInputsByOrderIdResponse, error) {
	res, err := s.service.GetInputsByOrderId(ctx, req)
	if err != nil {
		log.Printf("get inputs by order error: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func (s *WorkflowHandler) GetResultByInputId(ctx context.Context, req *pb.GetResultByInputIdRequest) (*pb.GetResultByInputIdResponse, error) {
	res, err := s.service.GetResultByInputId(ctx, req)
	if err != nil {
		log.Printf("get result by input error: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}
	return res, nil
}

func isValidPlotId(s string) bool {
	pattern := `^(\d+\.?\d*)-(\d+\.?\d*)$`
	formatRegex := regexp.MustCompile(pattern)
	return formatRegex.MatchString(s)
}

package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"agrodrone/internal/models"
	"agrodrone/internal/utils"

	pb_analytics "agrodrone/api/gen/analytics"
	pb "agrodrone/api/gen/users"
	pb_workflow "agrodrone/api/gen/workflow"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type WorkflowRepository interface {
	InsertInput(ctx context.Context, input *models.FieldAnalysisInput) (*models.FieldAnalysisInput, error)
	InsertResult(ctx context.Context, result *models.FieldAnalysisResult) (*models.FieldAnalysisResult, error)
	GetInputByID(ctx context.Context, inputID uint64) (*models.FieldAnalysisInput, error)
	GetInputsByOrderId(ctx context.Context, orderID uint64) ([]*models.FieldAnalysisInput, error)
	GetResultByInputID(ctx context.Context, inputID uint64) (*models.FieldAnalysisResult, error)
	UpdateMergeResult(ctx context.Context, result *models.FieldAnalysisResult) error
	UpdateCalculateDronePathsResult(ctx context.Context, result *models.FieldAnalysisResult) error
}

type AnalyticsService interface {
	AnalyzeField(ctx context.Context, req *pb_analytics.AnalyzeFieldRequest) (*pb_analytics.AnalyzeFieldResponse, error)
	SplitFieldWithoutIndex(ctx context.Context, req *pb_analytics.SplitFieldWithoutIndexRequest) (*pb_analytics.SplitFieldWithoutIndexResponse, error)
	MergePlots(ctx context.Context, req *pb_analytics.MergePlotsRequest) (*pb_analytics.MergePlotsResponse, error)
	CalculateDronePaths(ctx context.Context, req *pb_analytics.CalculateDronePathsRequest) (*pb_analytics.CalculateDronePathsResponse, error)
}

type WorkflowService struct {
	repo      WorkflowRepository
	orderRepo OrderRepository
	droneRepo DroneRepository
	analytics AnalyticsService
}

func NewWorkflowService(
	repo WorkflowRepository,
	orderRepo OrderRepository,
	droneRepo DroneRepository,
	analytics AnalyticsService,
) *WorkflowService {
	return &WorkflowService{
		repo:      repo,
		orderRepo: orderRepo,
		droneRepo: droneRepo,
		analytics: analytics,
	}
}

func (s *WorkflowService) AnalyzeField(ctx context.Context, req *pb_workflow.AnalyzeFieldRequest) (*pb_workflow.AnalyzeFieldResponse, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	orderID := uint64(req.OrderId)
	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order by id: %w", err)
	}

	if order.OperatorID == nil {
		return nil, fmt.Errorf("operator is not authorized to process order: %v", orderID)
	}

	if *order.OperatorID != claims.ID {
		return nil, fmt.Errorf("operator is not authorized to process order: %v", orderID)
	}

	if order.OrderType != "DEFAULT" {
		return nil, fmt.Errorf("action anavailable for order type: %v", order.OrderType)
	}

	analyticsReq := &pb_analytics.AnalyzeFieldRequest{
		IndexName: req.IndexName,
		Payload:   req.Payload,
	}

	analyticsRes, err := s.analytics.AnalyzeField(ctx, analyticsReq)
	if err != nil {
		return nil, fmt.Errorf("analytics client error: %w", err)
	}

	jsonBytes, _ := json.Marshal(struct{}{})
	input, err := s.repo.InsertInput(ctx, &models.FieldAnalysisInput{
		OrderID:   orderID,
		IndexName: stringToSqlNullString(req.IndexName),
		Payload:   jsonBytes,
	})
	if err != nil {
		return nil, fmt.Errorf("input insertion failed: %w", err)
	}

	output := analyticsRes.Output
	resultModel := &models.FieldAnalysisResult{
		InputID: input.ID,

		OriginalImage:         stringToSqlNullString(output.OriginalImage),
		IndexImage:            stringToSqlNullString(output.IndexImage),
		AreasWithFullIDsImage: stringToSqlNullString(output.AreasWithFullIdsImage),
		IndexWithBoundsImage:  stringToSqlNullString(output.IndexWithBoundsImage),

		CoordinatesArray: stringToSqlNullString(output.CoordinatesArray),
		FinalClusters:    stringToSqlNullString(output.FinalClusters),
		FieldMask:        stringToSqlNullString(output.FieldMask),
		CanvasBands:      stringToSqlNullString(output.CanvasBands),
		CanvasIndex:      stringToSqlNullString(output.CanvasIndex),
		StationCoords:    stringToSqlNullString(output.StationCoords),
		ClusterStatsDF:   stringToSqlNullString(output.ClusterStatsDf),
	}

	_, err = s.repo.InsertResult(ctx, resultModel)
	if err != nil {
		return nil, fmt.Errorf("result insertion failed: %w", err)
	}

	res := &pb_workflow.AnalyzeFieldResponse{
		OrderId:   int32(orderID),
		InputId:   int32(input.ID),
		IndexName: req.IndexName,
		Output: &pb_workflow.AnalyzeFieldOutput{
			OriginalImage:         output.OriginalImage,
			IndexImage:            output.IndexImage,
			AreasWithFullIdsImage: output.AreasWithFullIdsImage,
			IndexWithBoundsImage:  output.IndexWithBoundsImage,
			ClusterStatsDf:        output.ClusterStatsDf,
		},
	}

	return res, nil
}

func (s *WorkflowService) SplitFieldWithoutIndex(ctx context.Context, req *pb_workflow.SplitFieldWithoutIndexRequest) (*pb_workflow.SplitFieldWithoutIndexResponse, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	orderID := uint64(req.OrderId)
	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order by id: %w", err)
	}

	if order.OperatorID == nil {
		return nil, fmt.Errorf("operator is not authorized to process order: %v", orderID)
	}

	if *order.OperatorID != claims.ID {
		return nil, fmt.Errorf("operator is not authorized to process order: %v", orderID)
	}

	if order.OrderType != "SPLIT" {
		return nil, fmt.Errorf("action anavailable for order type: %v", order.OrderType)
	}

	analyticsReq := &pb_analytics.SplitFieldWithoutIndexRequest{
		Payload: req.Payload,
	}

	analyticsRes, err := s.analytics.SplitFieldWithoutIndex(ctx, analyticsReq)
	if err != nil {
		return nil, fmt.Errorf("analytics client error: %w", err)
	}

	jsonBytes, _ := json.Marshal(struct{}{})
	input, err := s.repo.InsertInput(ctx, &models.FieldAnalysisInput{
		OrderID:   orderID,
		IndexName: stringToSqlNullString(""),
		Payload:   jsonBytes,
	})
	if err != nil {
		return nil, fmt.Errorf("input insertion failed: %w", err)
	}

	output := analyticsRes.Output
	resultModel := &models.FieldAnalysisResult{
		InputID:               input.ID,
		AreasWithFullIDsImage: stringToSqlNullString(output.AreasWithFullIdsImage),
		CoordinatesArray:      stringToSqlNullString(output.CoordinatesArray),
		StationCoords:         stringToSqlNullString(output.StationCoords),
		ClusterStatsDF:        stringToSqlNullString(output.ClusterStatsDf),
	}

	_, err = s.repo.InsertResult(ctx, resultModel)
	if err != nil {
		return nil, fmt.Errorf("result insertion failed: %w", err)
	}

	res := &pb_workflow.SplitFieldWithoutIndexResponse{
		OrderId: int32(orderID),
		InputId: int32(input.ID),
		Output: &pb_workflow.SplitFieldWithoutIndexOutput{
			AreasWithFullIdsImage: output.AreasWithFullIdsImage,
			ClusterStatsDf:        output.ClusterStatsDf,
		},
	}

	return res, nil
}

func (s *WorkflowService) MergePlots(ctx context.Context, req *pb_workflow.MergePlotsRequest) (*pb_workflow.MergePlotsResponse, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	inputId := uint64(req.InputId)
	input, err := s.repo.GetInputByID(ctx, inputId)
	if err != nil {
		return nil, fmt.Errorf("failed to get input by input id: %v: %w", inputId, err)
	}

	orderID := input.OrderID
	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order by id: %w", err)
	}

	if order.OperatorID == nil {
		return nil, fmt.Errorf("operator is not authorized to process order: %v", orderID)
	}

	if *order.OperatorID != claims.ID {
		return nil, fmt.Errorf("operator is not authorized to process order: %v", orderID)
	}

	if order.OrderType != "DEFAULT" {
		return nil, fmt.Errorf("action anavailable for order type: %v", order.OrderType)
	}

	result, err := s.repo.GetResultByInputID(ctx, inputId)
	if err != nil {
		return nil, fmt.Errorf("failed to get result by input id: %v: %w", inputId, err)
	}

	mergeReq, err := assembleMergePlotRequest(input.IndexName.String, req.PlotId1, req.PlotId2, result)
	if err != nil {
		return nil, fmt.Errorf("cannot merge plots for input %d: %w", inputId, err)
	}

	mergeRes, err := s.analytics.MergePlots(ctx, mergeReq)
	if err != nil {
		return nil, fmt.Errorf("analytics client error: %w", err)
	}

	output := mergeRes.Output
	resultModel := &models.FieldAnalysisResult{
		ID:                    result.ID,
		CoordinatesArray:      stringToSqlNullString(output.CoordinatesArray),
		AreasWithFullIDsImage: stringToSqlNullString(output.AreasWithFullIdsImage),
		IndexWithBoundsImage:  stringToSqlNullString(output.IndexWithBoundsImage),
	}

	if err := s.repo.UpdateMergeResult(ctx, resultModel); err != nil {
		return nil, fmt.Errorf("result updating failed: %w", err)
	}

	res := &pb_workflow.MergePlotsResponse{
		AreasWithFullIdsImage: output.AreasWithFullIdsImage,
		IndexWithBoundsImage:  output.IndexWithBoundsImage,
	}

	return res, nil
}

func (s *WorkflowService) CalculateDronePaths(ctx context.Context, req *pb_workflow.CalculateDronePathsRequest) (*pb_workflow.CalculateDronePathsResponse, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	inputId := uint64(req.InputId)
	input, err := s.repo.GetInputByID(ctx, inputId)
	if err != nil {
		return nil, fmt.Errorf("failed to get input by input id: %v: %w", inputId, err)
	}

	orderID := input.OrderID
	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order by id: %w", err)
	}

	if order.OperatorID == nil {
		return nil, fmt.Errorf("operator is not authorized to process order: %v", orderID)
	}

	if *order.OperatorID != claims.ID {
		return nil, fmt.Errorf("operator is not authorized to process order: %v", orderID)
	}

	result, err := s.repo.GetResultByInputID(ctx, inputId)
	if err != nil {
		return nil, fmt.Errorf("failed to get result by input id: %v: %w", inputId, err)
	}

	droneIds := make([]uint64, len(req.DroneIds))
	for i, droneId := range req.DroneIds {
		droneIds[i] = uint64(droneId)
	}

	droneModels, err := s.droneRepo.GetDronesByIds(ctx, droneIds)
	if err != nil {
		return nil, fmt.Errorf("failed to get drones by drone ids: %v: %w", inputId, err)
	}

	drones := make([]*pb_analytics.DroneParams, len(droneModels))
	for i, drone := range droneModels {
		spraying := &pb_analytics.DronesSprayingParams{
			FlowRate: drone.SprayingParams.FlowRate,
			Capacity: drone.SprayingParams.Capacity,
			Width:    drone.SprayingParams.Width,
		}

		spreading := &pb_analytics.DronesSpreadingParams{
			FlowRate: drone.SpreadingParams.FlowRate,
			Capacity: drone.SpreadingParams.Capacity,
			Width:    drone.SpreadingParams.Width,
		}

		drones[i] = &pb_analytics.DroneParams{
			MaxFlightSpeed:    drone.MaxWindSpeed,
			BatteryChargeTime: drone.BatteryChargeTime,
			FlightTime:        drone.FlightTime,
			TurnaroundTime:    drone.RotationSpeed,
			MaxWorkingSpeed:   drone.MaxWorkingSpeed,
			Spraying:          spraying,
			Spreading:         spreading,
		}
	}

	coordinatesArray, err := getStringValue(result.CoordinatesArray)
	if err != nil {
		return nil, fmt.Errorf("cannot calculate drone paths for input %d: %w", inputId, err)
	}

	stationCoords, err := getStringValue(result.StationCoords)
	if err != nil {
		return nil, fmt.Errorf("cannot calculate drone paths for input %d: %w", inputId, err)
	}

	dronePathReq := &pb_analytics.CalculateDronePathsRequest{
		ProcessingMode:   req.ProcessingMode,
		CoordinatesArray: coordinatesArray,
		StationCoords:    stationCoords,
		DroneTasks:       req.DroneTasks,
		NumType:          req.NumType,
		Drones:           drones,
	}

	dronePathRes, err := s.analytics.CalculateDronePaths(ctx, dronePathReq)
	if err != nil {
		return nil, fmt.Errorf("analytics client error: %w", err)
	}

	output := dronePathRes.Output
	resultModel := &models.FieldAnalysisResult{
		ID:                          result.ID,
		AreasWithSegmentsAndFullIDs: stringToSqlNullString(output.AreasWithSegmentsAndFullIds),
		DronesDF:                    stringToSqlNullString(output.DronesDf),
		SegmentsDF:                  stringToSqlNullString(output.SegmentsDf),
		SegmentSummaryDF:            stringToSqlNullString(output.SegmentSummaryDf),
	}

	if err := s.repo.UpdateCalculateDronePathsResult(ctx, resultModel); err != nil {
		return nil, fmt.Errorf("result updating failed: %w", err)
	}

	res := &pb_workflow.CalculateDronePathsResponse{
		AreasWithSegmentsAndFullIds: output.AreasWithSegmentsAndFullIds,
		DronesDf:                    output.DronesDf,
		SegmentsDf:                  output.SegmentsDf,
		SegmentSummaryDf:            output.SegmentSummaryDf,
	}

	return res, nil
}

func (s *WorkflowService) GetInputsByOrderId(ctx context.Context, req *pb_workflow.GetInputsByOrderIdRequest) (*pb_workflow.GetInputsByOrderIdResponse, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	orderID := uint64(req.OrderId)
	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order by id: %w", err)
	}

	if claims.Role != pb.UserRole_MANAGER {
		if claims.Role == pb.UserRole_OPERATOR {
			if order.OperatorID == nil {
				return nil, fmt.Errorf("operator is not authorized to access order: %v", orderID)
			}

			if *order.OperatorID != claims.ID {
				return nil, fmt.Errorf("operator is not authorized to access order: %v", orderID)
			}
		}
		if claims.Role == pb.UserRole_CONTRACTOR {
			if order.ContractorID != claims.ID {
				return nil, fmt.Errorf("contractor is not authorized to access order: %v", orderID)
			}
		}
	}

	inputs, err := s.repo.GetInputsByOrderId(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get inputs by order id: %v: %w", orderID, err)
	}

	var pbInputs []*pb_workflow.Input
	for _, i := range inputs {
		pbInputs = append(pbInputs, convertInputToProto(i))
	}

	res := &pb_workflow.GetInputsByOrderIdResponse{
		Inputs: pbInputs,
	}

	return res, nil
}

func (s *WorkflowService) GetResultByInputId(ctx context.Context, req *pb_workflow.GetResultByInputIdRequest) (*pb_workflow.GetResultByInputIdResponse, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to extract user claims: %w", err)
	}

	inputId := uint64(req.InputId)
	input, err := s.repo.GetInputByID(ctx, inputId)
	if err != nil {
		return nil, fmt.Errorf("failed to get input by id: %w", err)
	}

	orderID := input.OrderID
	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order by id: %w", err)
	}

	if claims.Role != pb.UserRole_MANAGER {
		if claims.Role == pb.UserRole_OPERATOR {
			if order.OperatorID == nil {
				return nil, fmt.Errorf("operator is not authorized to access order: %v", orderID)
			}

			if *order.OperatorID != claims.ID {
				return nil, fmt.Errorf("operator is not authorized to access order: %v", orderID)
			}
		}
		if claims.Role == pb.UserRole_CONTRACTOR {
			if order.ContractorID != claims.ID {
				return nil, fmt.Errorf("contractor is not authorized to access order: %v", orderID)
			}
		}
	}

	result, err := s.repo.GetResultByInputID(ctx, inputId)
	if err != nil {
		return nil, fmt.Errorf("failed to get result by input id: %v: %w", inputId, err)
	}

	res := &pb_workflow.GetResultByInputIdResponse{
		Result: convertResultToProto(result),
	}

	return res, nil
}

func assembleMergePlotRequest(indexName, plotId1, plotId2 string, r *models.FieldAnalysisResult) (*pb_analytics.MergePlotsRequest, error) {
	coordinatesArray, err := getStringValue(r.CoordinatesArray)
	finalClusters, err := getStringValue(r.FinalClusters)
	fieldMask, err := getStringValue(r.FieldMask)
	canvasBands, err := getStringValue(r.CanvasBands)
	canvasIndex, err := getStringValue(r.CanvasIndex)

	if err != nil {
		return nil, fmt.Errorf("analyze field first: %w", err)
	}

	return &pb_analytics.MergePlotsRequest{
		IndexName:        indexName,
		CoordinatesArray: coordinatesArray,
		FinalClusters:    finalClusters,
		FieldMask:        fieldMask,
		CanvasBands:      canvasBands,
		CanvasIndex:      canvasIndex,
		PlotId1:          plotId1,
		PlotId2:          plotId2,
	}, nil
}

func convertInputToProto(i *models.FieldAnalysisInput) *pb_workflow.Input {
	return &pb_workflow.Input{
		Id:        int32(i.ID),
		OrderId:   int32(i.OrderID),
		CreatedAt: timestamppb.New(i.CreatedAt),
		IndexName: i.IndexName.String,
	}
}

func convertResultToProto(r *models.FieldAnalysisResult) *pb_workflow.Result {
	return &pb_workflow.Result{
		Id:        int32(r.ID),
		InputId:   int32(r.InputID),
		CreatedAt: timestamppb.New(r.CreatedAt),

		OriginalImage:               r.OriginalImage.String,
		IndexImage:                  r.IndexImage.String,
		AreasWithFullIdsImage:       r.AreasWithFullIDsImage.String,
		IndexWithBoundsImage:        r.IndexWithBoundsImage.String,
		AreasWithSegmentsAndFullIds: r.AreasWithSegmentsAndFullIDs.String,
		ClusterStatsDf:              r.ClusterStatsDF.String,
		DronesDf:                    r.DronesDF.String,
		SegmentsDf:                  r.SegmentsDF.String,
		SegmentSummaryDf:            r.SegmentSummaryDF.String,
	}
}

func getStringValue(ns sql.NullString) (string, error) {
	if !ns.Valid {
		return "", fmt.Errorf("required field is NULL")
	}
	return ns.String, nil
}

func stringToSqlNullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

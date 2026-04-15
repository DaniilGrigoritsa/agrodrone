package analytics

import (
	"context"
	"fmt"
	"time"

	pb "agrodrone/api/gen/analytics"
	"agrodrone/pkg/config"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client interface {
	AnalyzeField(ctx context.Context, req *pb.AnalyzeFieldRequest) (*pb.AnalyzeFieldResponse, error)
	SplitFieldWithoutIndex(ctx context.Context, req *pb.SplitFieldWithoutIndexRequest) (*pb.SplitFieldWithoutIndexResponse, error)
	MergePlots(ctx context.Context, req *pb.MergePlotsRequest) (*pb.MergePlotsResponse, error)
	CalculateDronePaths(ctx context.Context, req *pb.CalculateDronePathsRequest) (*pb.CalculateDronePathsResponse, error)
	Close() error
}

type GRPCClient struct {
	client pb.AnalyticsServiceClient
	conn   *grpc.ClientConn
}

func NewGRPCClient(cfg config.AnalyticsConfig) (*GRPCClient, error) {
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(config.MaxRecvMsgSize),
			grpc.MaxCallSendMsgSize(config.MaxRecvMsgSize),
		),
	}

	addr := cfg.Host + ":" + cfg.Port
	conn, err := grpc.NewClient(addr, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect analytics service: %w", err)
	}

	return &GRPCClient{
		conn:   conn,
		client: pb.NewAnalyticsServiceClient(conn),
	}, nil
}

func (c *GRPCClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *GRPCClient) AnalyzeField(ctx context.Context, req *pb.AnalyzeFieldRequest) (*pb.AnalyzeFieldResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	resp, err := c.client.AnalyzeField(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("analytics.AnalyzeField failed: %w", err)
	}
	if resp != nil {
		if resp.Result != "success" {
			return nil, fmt.Errorf("analytics.AnalyzeField failed. Result: %v ErrorMessage: %v", resp.Result, resp.ErrorMessage)
		}
	}

	return resp, nil
}

func (c *GRPCClient) SplitFieldWithoutIndex(ctx context.Context, req *pb.SplitFieldWithoutIndexRequest) (*pb.SplitFieldWithoutIndexResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	resp, err := c.client.SplitFieldWithoutIndex(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("analytics.SplitFieldWithoutIndex failed: %w", err)
	}
	if resp != nil {
		if resp.Result != "success" {
			return nil, fmt.Errorf("analytics.SplitFieldWithoutIndex failed. Result: %v ErrorMessage: %v", resp.Result, resp.ErrorMessage)
		}
	}

	return resp, nil
}

func (c *GRPCClient) MergePlots(ctx context.Context, req *pb.MergePlotsRequest) (*pb.MergePlotsResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	resp, err := c.client.MergePlots(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("analytics.MergePlots failed: %w", err)
	}
	if resp != nil {
		if resp.Result != "success" {
			return nil, fmt.Errorf("analytics.MergePlots failed. Result: %v ErrorMessage: %v", resp.Result, resp.ErrorMessage)
		}
	}

	return resp, nil
}

func (c *GRPCClient) CalculateDronePaths(ctx context.Context, req *pb.CalculateDronePathsRequest) (*pb.CalculateDronePathsResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	resp, err := c.client.CalculateDronePaths(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("analytics.CalculateDronePaths failed: %w", err)
	}
	if resp != nil {
		if resp.Result != "success" {
			return nil, fmt.Errorf("analytics.CalculateDronePaths failed. Result: %v ErrorMessage: %v", resp.Result, resp.ErrorMessage)
		}
	}

	return resp, nil
}

package service

import (
	"agrodrone/pkg/config"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

type ObjectStorageService struct {
	client       *s3.Client
	baseEndpoint string
}

func NewObjectStorageService(cfg config.ObjectStorageConfig) *ObjectStorageService {
	client := s3.New(s3.Options{
		Region: "ru-central1",
		Credentials: aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(
			cfg.AccessKey,
			cfg.SecretKey,
			"",
		)),
		BaseEndpoint: aws.String(cfg.BaseEndpoint),
	})

	return &ObjectStorageService{
		client:       client,
		baseEndpoint: cfg.BaseEndpoint,
	}
}

func (s *ObjectStorageService) GenerateUploadURL(bucket, key string) (string, error) {
	ps := s3.NewPresignClient(s.client)

	resp, err := ps.PresignPutObject(context.Background(), &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(15*time.Minute))

	if err != nil {
		return "", fmt.Errorf("error generating upload url: %v", err)
	}

	return resp.URL, nil
}

func (s *ObjectStorageService) GenerateDownloadURL(bucket, key string) (string, error) {
	ps := s3.NewPresignClient(s.client)

	resp, err := ps.PresignGetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(5*time.Minute))

	if err != nil {
		return "", fmt.Errorf("error generating download url: %v", err)
	}

	return resp.URL, nil
}

func (s *ObjectStorageService) ObjectExists(ctx context.Context, bucket, key string) (bool, error) {
	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var apiErr *smithy.GenericAPIError
		if errors.As(err, &apiErr) && apiErr.Code == "NotFound" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check object: %w", err)
	}
	return true, nil
}

func (s *ObjectStorageService) ConvertBucketKeyToUrl(bucket, key string) string {
	return fmt.Sprintf("%s/%s/%s", s.baseEndpoint, bucket, key)
}

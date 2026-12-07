package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Storage struct {
	client    *s3.Client
	presigner *s3.PresignClient
	bucket    string
}

func NewS3Storage(ctx context.Context) (*S3Storage, error) {
	client, err := NewStorageS3Client(ctx)
	if err != nil {
		return nil, fmt.Errorf("create internal S3 client: %w", err)
	}

	presignClient, err := NewStorageS3PresignClient()
	if err != nil {
		return nil, fmt.Errorf("create public S3 presign client: %w", err)
	}

	bucket := os.Getenv("S3_BUCKET")
	if bucket == "" {
		return nil, fmt.Errorf("S3_BUCKET is required")
	}

	return &S3Storage{
		client:    client,
		presigner: s3.NewPresignClient(presignClient),
		bucket:    bucket,
	}, nil
}

func (s *S3Storage) PutObject(
	ctx context.Context,
	key string,
	body io.Reader,
	contentType string,
	size int64,
) error {
	_, err := s.client.PutObject(
		ctx,
		&s3.PutObjectInput{
			Bucket:        aws.String(s.bucket),
			Key:           aws.String(key),
			Body:          body,
			ContentType:   aws.String(contentType),
			ContentLength: aws.Int64(size),
		},
		s3.WithAPIOptions(
			v4.SwapComputePayloadSHA256ForUnsignedPayloadMiddleware,
		),
	)
	if err != nil {
		return fmt.Errorf("put S3 object %q: %w", key, err)
	}

	return nil
}

func (s *S3Storage) DeleteObject(
	ctx context.Context,
	key string,
) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete S3 object %q: %w", key, err)
	}

	return nil
}

func (s *S3Storage) PresignGetObject(
	ctx context.Context,
	key string,
	expires time.Duration,
) (string, error) {
	if expires <= 0 {
		return "", fmt.Errorf("expiration must be greater than zero")
	}

	result, err := s.presigner.PresignGetObject(
		ctx,
		&s3.GetObjectInput{
			Bucket: aws.String(s.bucket),
			Key:    aws.String(key),
		},
		s3.WithPresignExpires(expires),
	)
	if err != nil {
		return "", fmt.Errorf("presign S3 object %q: %w", key, err)
	}

	return result.URL, nil
}

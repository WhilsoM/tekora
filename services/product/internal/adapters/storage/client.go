package storage

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func newS3Client(endpoint string) (*s3.Client, error) {
	region := os.Getenv("S3_REGION")
	accessKeyID := os.Getenv("S3_ACCESS_KEY_ID")
	secretAccessKey := os.Getenv("S3_SECRET_ACCESS_KEY")

	if region == "" || accessKeyID == "" || secretAccessKey == "" || endpoint == "" {
		return nil, fmt.Errorf("missing required S3 configuration")
	}

	cfg := aws.Config{
		Region: region,
		Credentials: aws.NewCredentialsCache(
			credentials.NewStaticCredentialsProvider(
				accessKeyID,
				secretAccessKey,
				"",
			),
		),
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})

	return client, nil
}

func NewStorageS3Client(ctx context.Context) (*s3.Client, error) {
	endpoint := os.Getenv("S3_ENDPOINT_URL")
	bucket := os.Getenv("S3_BUCKET")

	if bucket == "" {
		return nil, fmt.Errorf("S3_BUCKET is required")
	}

	client, err := newS3Client(endpoint)
	if err != nil {
		return nil, err
	}

	_, err = client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		return nil, fmt.Errorf(
			"failed to connect to S3 bucket %q: %w",
			bucket,
			err,
		)
	}

	return client, nil
}

func NewStorageS3PresignClient() (*s3.Client, error) {
	endpoint := os.Getenv("S3_PUBLIC_ENDPOINT_URL")

	if endpoint == "" {
		return nil, fmt.Errorf("S3_PUBLIC_ENDPOINT_URL is required")
	}

	return newS3Client(endpoint)
}

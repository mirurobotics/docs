package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func newR2(ctx context.Context, endpoint, name string) (r2, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("auto"))
	if err != nil {
		return r2{}, fmt.Errorf("load R2 credentials: %w", err)
	}
	client := s3.NewFromConfig(cfg, func(opts *s3.Options) {
		opts.BaseEndpoint = aws.String(endpoint)
		opts.UsePathStyle = true
		opts.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		opts.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
	})
	return r2{client: client, name: name}, nil
}

type r2 struct {
	client *s3.Client
	name   string
}

func (b r2) find(ctx context.Context, key string) (object, error) {
	out, err := b.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(b.name),
		Key:    aws.String(key),
	})
	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return object{}, nil
	}
	if err != nil {
		return object{}, fmt.Errorf("head %s: %w", key, err)
	}
	etag := strings.Trim(aws.ToString(out.ETag), `"`)
	return object{exists: true, etag: etag}, nil
}

func (b r2) putNew(
	ctx context.Context, key string, body []byte, mimeType string,
) error {
	_, err := b.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:             aws.String(b.name),
		Key:                aws.String(key),
		Body:               bytes.NewReader(body),
		ContentType:        aws.String(mimeType),
		ContentDisposition: disposition(mimeType),
		IfNoneMatch:        aws.String("*"),
	})
	if err != nil {
		return fmt.Errorf("put %s: %w", key, err)
	}
	return nil
}

func disposition(mimeType string) *string {
	if mimeType == "image/svg+xml" {
		return aws.String("attachment")
	}
	return nil
}

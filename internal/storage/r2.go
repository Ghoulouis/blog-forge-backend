package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type R2Storage struct {
	client *s3.Client
	bucket string
}

func NewR2Storage(accountID, accessKey, secretKey, bucket string) *R2Storage {
	client := s3.New(s3.Options{
		Region: "auto",
		BaseEndpoint: aws.String(
			fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID),
		),
		Credentials: credentials.NewStaticCredentialsProvider(
			accessKey,
			secretKey,
			"",
		),
	})

	return &R2Storage{
		client: client,
		bucket: bucket,
	}
}

func (s *R2Storage) PresignPutObject(
	ctx context.Context,
	key string,
	contentType string,
	expires time.Duration,
) (string, error) {
	presignClient := s3.NewPresignClient(s.client)

	req, err := presignClient.PresignPutObject(
		ctx,
		&s3.PutObjectInput{
			Bucket:      aws.String(s.bucket),
			Key:         aws.String(key),
			ContentType: aws.String(contentType),
		},
		s3.WithPresignExpires(expires),
	)

	if err != nil {
		return "", err
	}

	return req.URL, nil
}

func (s *R2Storage) HeadObject(
	ctx context.Context,
	key string,
) (int64, string, error) {
	out, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return 0, "", err
	}

	var size int64
	if out.ContentLength != nil {
		size = *out.ContentLength
	}

	contentType := ""
	if out.ContentType != nil {
		contentType = *out.ContentType
	}

	return size, contentType, nil
}

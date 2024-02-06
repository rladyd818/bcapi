package awssdk

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/pkg/errors"
)

type S3Client struct {
	Client *s3.Client
	region string
}

type S3PresignClient struct {
	Client *s3.PresignClient
	region string
}

func NewS3Client() (*S3Client, error) {
	cfg, err := getAwsConfig()
	if err != nil {
		return nil, errors.Wrap(err, "getAwsConfig error")
	}

	client := s3.NewFromConfig(cfg)

	return &S3Client{client, cfg.Region}, nil
}

func NewS3PresignClient() (*S3PresignClient, error) {
	cfg, err := getAwsConfig()
	if err != nil {
		return nil, errors.Wrap(err, "getAwsConfig error")
	}

	client := s3.NewPresignClient(s3.NewFromConfig(cfg))

	return &S3PresignClient{client, cfg.Region}, nil
}

func (s *S3Client) GetObject(bucket string, key string) (*s3.GetObjectOutput, error) {
	getObjcetInput := &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}

	getObjectOutput, err := s.Client.GetObject(context.Background(), getObjcetInput)
	if err != nil {
		return nil, err
	}

	return getObjectOutput, nil
}

func (s *S3Client) GetObjectTags(pBucket string, pKey string) (map[string]*string, error) {

	getObjectTaggingInput := &s3.GetObjectTaggingInput{
		Bucket: aws.String(pBucket),
		Key:    aws.String(pKey),
	}

	getObjectTaggingOutput, err := s.Client.GetObjectTagging(context.Background(), getObjectTaggingInput)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get object tag")
	}

	objectTag := map[string]*string{}
	for _, tag := range getObjectTaggingOutput.TagSet {
		objectTag[*tag.Key] = tag.Value
	}

	return objectTag, nil
}

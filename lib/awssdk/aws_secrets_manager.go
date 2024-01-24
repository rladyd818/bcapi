package awssdk

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/pkg/errors"
)

type SecretsManagerClient struct {
	client secretsmanager.Client
}

func NewSecretsManagerClient() (SecretsManagerClient, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		return SecretsManagerClient{}, errors.Wrap(err, "LoadDefaultConfig error")
	}

	return SecretsManagerClient{
		client: *secretsmanager.NewFromConfig(cfg),
	}, nil
}

func (smc SecretsManagerClient) GetSecretValue(secretName string) (string, error) {
	getSecretValueInput := &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(secretName),
		VersionStage: aws.String("AWSCURRENT"),
	}

	getSecretValueOutput, err := smc.client.GetSecretValue(context.Background(), getSecretValueInput)
	if err != nil {
		return "", errors.Errorf("GetSecretValue error: %v, key: %v", err, secretName)
	}

	return *getSecretValueOutput.SecretString, nil
}

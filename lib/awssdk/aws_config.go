package awssdk

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/pkg/errors"
)

func getAwsConfig() (aws.Config, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("ap-northeast-2"))
	if err != nil {
		return aws.Config{}, errors.Wrap(err, "GetAwsConfig error")
	}

	if isAssumeRoleMode() {
		cfg.Credentials = getRoleProvider()
	}

	return cfg, nil
}

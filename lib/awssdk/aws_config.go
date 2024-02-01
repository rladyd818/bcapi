package awssdk

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/pkg/errors"
)

var myCfg *aws.Config

func getAwsConfig() (aws.Config, error) {
	if myCfg != nil {
		return *myCfg, nil
	}

	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("ap-northeast-2"))
	if err != nil {
		return aws.Config{}, errors.Wrap(err, "GetAwsConfig error")
	}

	if isAssumeRoleMode() {
		cfg.Credentials = getRoleProvider()
	}

	myCfg = &cfg

	return cfg, nil
}

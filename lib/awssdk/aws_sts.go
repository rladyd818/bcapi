package awssdk

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

var roleProvider *RoleProvider

type RoleProvider struct {
	*stscreds.AssumeRoleProvider
}

func InitSTSRoleProvider(systemRunMode string, systemMode string) {
	if roleProvider != nil {
		return
	}

	_ = godotenv.Load()

	var (
		awsProfileName  = os.Getenv("AWS_PROFILE_NAME")
		roleArn         = os.Getenv("AWS_ASSUME_ROLE_ARN")
		roleDurationStr = os.Getenv("AWS_ASSUME_ROLE_DURATION")
	)

	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithSharedConfigProfile(awsProfileName))
	if err != nil {
		log.Panicf("failed to load aws default config, err: %s", err.Error())
	}

	roleArn = strings.Replace(roleArn, "{system_run_mode}", systemRunMode, -1)
	roleArn = strings.Replace(roleArn, "{system_mode}", systemMode, -1)

	d, _ := strconv.Atoi(roleDurationStr)
	roleDuration := time.Minute * time.Duration(d)

	log.Println("----------------------------------Start with AWS IAM role---------------------------------")
	log.Println("AWS_ASSUME_ROLE_ARN          :", roleArn)
	log.Println("AWS_ASSUME_ROLE_DURATION     :", roleDuration.String())
	log.Println("------------------------------------------------------------------------------------------")

	roleProvider = &RoleProvider{AssumeRoleProvider: newAssumeRoleProvider(sts.NewFromConfig(cfg), roleArn, roleDuration)}
}

func getRoleProvider() *RoleProvider {
	return roleProvider
}

func isAssumeRoleMode() bool {
	return roleProvider != nil
}

func newAssumeRoleProvider(client stscreds.AssumeRoleAPIClient, roleArn string, duration time.Duration) *stscreds.AssumeRoleProvider {
	return stscreds.NewAssumeRoleProvider(client, roleArn, withDuration(duration))
}

func withDuration(d time.Duration) func(options *stscreds.AssumeRoleOptions) {
	return func(options *stscreds.AssumeRoleOptions) {
		options.Duration = d
	}
}

func withSessionName(name string) func(options *stscreds.AssumeRoleOptions) {
	return func(options *stscreds.AssumeRoleOptions) {
		options.RoleSessionName = name
	}
}

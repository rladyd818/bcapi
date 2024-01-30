package utility

//
//
// import (
// 	bcncommon "bcapi/com/bizconst/common"
// 	bmlcommon "bcapi/com/bizmodels/common"
// 	"context"
//
// 	"github.com/aws/aws-sdk-go-v2/aws"
// 	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
// )
//
// func GetSecretManagerClient() *secretsmanager.Client {
// 	cfg, err := GetAwsConfig(bmlcommon.GetConfig().SecretAccessKey, bmlcommon.GetConfig().SecretSecretKey)
// 	if err != nil {
// 		PrintLog(nil, bcncommon.SystemLogDebug, "GetSecretManagerClient->GetAwsConfig", err)
// 		return nil
// 	}
//
// 	// Create Secrets Manager client
// 	return secretsmanager.NewFromConfig(cfg)
// }
//
// func GetSecretValue(svc *secretsmanager.Client, secretName string) string {
// 	if svc == nil {
// 		PrintLog(nil, bcncommon.SystemLogDebug, "GetSecretValue->secretsmanager.client is nil")
// 		return ""
// 	}
//
// 	input := &secretsmanager.GetSecretValueInput{
// 		SecretId:     aws.String(secretName),
// 		VersionStage: aws.String("AWSCURRENT"),
// 	}
//
// 	result, err := svc.GetSecretValue(context.TODO(), input)
// 	if err != nil {
// 		PrintLog(nil, bcncommon.SystemLogDebug, "GetSecretValue->svc.GetSecretValue", err)
// 		return ""
// 	}
//
// 	return *result.SecretString
// }

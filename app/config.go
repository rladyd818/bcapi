package app

import (
	"bcapi/lib/awssdk"
	"flag"
	"fmt"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
	"log"
	"os"
	"strings"
)

var sysUseConfig SysUseConfig

func init() {
	// 1. os.Args 를 바탕으로 system 설정 초기화
	sysUseConfig.initWithArgs()

	// 2. systemMode 에 따른 secret config 조회
	secretConfig := getConfigFromSecretsManager(sysUseConfig.SystemMode)

	// 3. secretConfig 를 바탕으로 system, service 설정 초기화
	sysUseConfig.initWithSeceret(secretConfig)
}

func GetConfig() SysUseConfig {
	return sysUseConfig
}

func getSystemArgs() (string, string, string, bool) {
	if err := isValidSystemArgs(); err != nil {
		log.Panicf("invalid system arguments, %s", err.Error())
	}

	systemRunMode := flag.String(flagSystemRunMode, "", SystemRunMode)        // required
	systemMode := flag.String(flagSystemMode, "", SystemMode)                 // required
	logSystemMode := flag.String(flagLogSystemMode, "", LogSystemMode)        // required
	awsAssumeRoleYn := flag.Bool(flagAwsAssumeRoleYn, false, AwsAssumeRoleYn) // optional
	flag.Parse()

	return *systemRunMode, *systemMode, *logSystemMode, *awsAssumeRoleYn
}

func getConfigFromSecretsManager(systemMode string) SecretConfig {
	smClient, err := awssdk.NewSecretsManagerClient()
	if err != nil {
		log.Panicf("failed to get aws secrets manager client, %s", err.Error())
	}

	secretName := fmt.Sprintf("secrets-mafia-%s-config", convertSystemModeForSecretName(systemMode))
	strConfig, err := smClient.GetSecretValue(secretName)
	if err != nil {
		log.Panicf("failed to get config in secrets manager, %s", err.Error())
	}

	var secretConfig SecretConfig
	if err := yaml.Unmarshal([]byte(strConfig), &secretConfig); err != nil {
		log.Panicf("failed to unmarshal secret to config, %s", err.Error())
	}

	if len(secretConfig.SystemMode) == 0 ||
		secretConfig.SysConfig.SystemMode != sysUseConfig.SystemMode {
		log.Panicf("invalid config binding result, system mode from os.Args = %s, but from secret = %s", sysUseConfig.SystemMode, secretConfig.SysConfig.SystemMode)
	}

	return secretConfig
}

func (s *SysUseConfig) initWithArgs() {
	// 시스템 관련 모드 획득
	systemRunMode, systemMode, logSystemMode, awsAssumeRoleYn := getSystemArgs()
	s.SystemRunMode = systemRunMode
	s.SystemMode = systemMode
	s.LogSystemMode = logSystemMode

	// AWS 임시자격증명 필요 시 초기화
	if awsAssumeRoleYn {
		awssdk.InitSTSRoleProvider(convertSystemNameForRoleName(systemRunMode, systemMode))
	}
}

func (s *SysUseConfig) initWithSeceret(secret SecretConfig) {
	s.SystemVersion = secret.SystemVersion
	s.SystemLogFlag = secret.SystemLogFlag
	s.SystemLogMode = secret.SystemLogMode
	s.SystemLogPrintMode = secret.SystemLogPrintMode

	s.setServiceInfo(secret.Service)
}

func isValidSystemArgs() error {
	leftArgs := requiredSystemArgs

	log.Println("--------------------------------------System Arguments------------------------------------")
	for i, arg := range os.Args[1:] { // os.Args[0] 은 실행 파일 위치이므로 생략
		kv := strings.Split(arg, "=") // ex) kv = -sm=LOC
		k, v := kv[0][1:], kv[1]      // ex) k = sm, v = LOC
		switch k {
		case flagSystemRunMode, flagSystemMode, flagLogSystemMode:
			log.Printf("os.Args[%d] %-25s: %s\n", i+1, requiredSystemArgs[k], v)
			delete(leftArgs, k)
		case flagAwsAssumeRoleYn:
			log.Printf("os.Args[%d] %-25s: %s\n", i+1, "AWS_ASSUME_ROLE_USE_FLAG", v)
		default:
			return errors.Errorf("unexpected arg, %s", arg)
		}
	}
	log.Println("------------------------------------------------------------------------------------------")

	if len(leftArgs) != 0 {
		return errors.Errorf("insufficient args: %v", leftArgs)
	}

	return nil
}

func convertSystemNameForRoleName(systemRunMode string, systemMode string) (string, string) {
	switch {
	// MAFIAAPPAPI + (REL, STG, DEV, LOC)
	case systemRunMode == systemRunModeMafiaAppAPI && systemMode == systemModeReal:
		return roleNameSystemRunModeApp, roleNameSystemModeRel
	case systemRunMode == systemRunModeMafiaAppAPI && systemMode == systemModeStage:
		return roleNameSystemRunModeApp, roleNameSystemModeStg
	case systemRunMode == systemRunModeMafiaAppAPI && systemMode == systemModeDev:
		return roleNameSystemRunModeApp, roleNameSystemModeDev
	case systemRunMode == systemRunModeMafiaAppAPI && systemMode == systemModeLocal:
		return roleNameSystemRunModeApp, roleNameSystemModeDev

		// MAFIABATCH + (REL, DEV, LOC)
	case systemRunMode == systemRunModeMafiaBatch && systemMode == systemModeReal:
		return roleNameSystemRunModeBatch, roleNameSystemModeRel
	case systemRunMode == systemRunModeMafiaBatch && systemMode == systemModeDev:
		return roleNameSystemRunModeBatch, roleNameSystemModeDev
	case systemRunMode == systemRunModeMafiaBatch && systemMode == systemModeLocal:
		return roleNameSystemRunModeBatch, roleNameSystemModeDev

		// MAFIAMNGAPI + (REL, STG, DEV, LOC)
	case systemRunMode == systemRunModeMafiaMngAPI && systemMode == systemModeReal:
		return roleNameSystemRunModeMng, roleNameSystemModeRel
	case systemRunMode == systemRunModeMafiaMngAPI && systemMode == systemModeStage:
		return roleNameSystemRunModeMng, roleNameSystemModeStg
	case systemRunMode == systemRunModeMafiaMngAPI && systemMode == systemModeDev:
		return roleNameSystemRunModeMng, roleNameSystemModeDev
	case systemRunMode == systemRunModeMafiaMngAPI && systemMode == systemModeLocal:
		return roleNameSystemRunModeMng, roleNameSystemModeDev

	default:
		panic(fmt.Sprintf("unsupported system, systemRunMode: %v, systemMode: %v", systemRunMode, systemMode))
	}
}

func convertSystemModeForSecretName(systemMode string) string {
	switch systemMode {
	case systemModeReal:
		return "prd"
	case systemModeStage:
		return "prd"
	case systemModeDev:
		return "dev"
	case systemModeLocal:
		return "loc"
	default:
		panic(fmt.Sprintf("unsupported system, systemMode: %v", systemMode))
	}
}

func (s *SysUseConfig) setServiceInfo(service Service) {
	s.ServiceNetworkDomain = service.ServiceNetwork.Domain
	s.ServiceNetworkTLSServerCrt = service.ServiceNetwork.TLSServerCrt
	s.ServiceNetworkTLSServerKey = service.ServiceNetwork.TLSServerKey
	s.ServiceNetworkPort = service.ServiceNetwork.Port

	s.Rds = service.Rds
	s.RedisMode = service.Redis.RedisMode
	s.RedisServerIP = service.Redis.ServerIP
	s.RedisServerPort = service.Redis.ServerPort
	s.RedisServerPassword = service.Redis.ServerPassword

	s.SystemLogLocalDirectory = service.SystemLog.LocalDirectory
	s.LocalImageFilePath = service.ImageFile.LocalDirectory
	s.HTTPImageURL = service.ImageFile.ImageURL
	s.LocalUploadFilePath = service.UploadFile.LocalDirectory
	s.LocalTempFilePath = service.TempFile.LocalDirectory

	s.GcloudInfoProjectNm = service.GcloudInfo.ProjectNm
	s.GcloudInfoProjectID = service.GcloudInfo.ProjectID
	s.GcloudInfoStorageFileBucketNm = service.GcloudInfo.StorageFileBucketNm
	s.GcloudInfoStorageFileBucketURL = service.GcloudInfo.StorageFileBucketURL
	s.GcloudInfoStorageImgBucketNm = service.GcloudInfo.StorageImgBucketNm
	s.GcloudInfoStorageImgBucketURL = service.GcloudInfo.StorageImgBucketURL

	s.AwsBucketInfoAwsRegion = service.AwsBucketInfo.AwsRegion
	s.AwsBucketInfoBucketName = service.AwsBucketInfo.BucketName

	s.ShtplPostStreamingSetting = service.StreamingSettings[0]
	s.GenPostStreamingSetting = service.StreamingSettings[1]
	s.SubPostStreamingSetting = service.StreamingSettings[2]

	s.AwsBlockBucketInfoAwsRegion = service.AwsBlockBucketInfo.AwsRegion
	s.AwsBlockBucketInfoBucketName = service.AwsBlockBucketInfo.BucketName

	s.FirebaseInfoProjectID = service.FirebaseInfo.ProjectID

	s.KeyFileGcloudServiceAuthKey = service.KeyFile.GcloudServiceAuthKey
	s.KeyFileFirebaseServiceAuthKey = service.KeyFile.FirebaseServiceAuthKey
	s.KeyFileEthKeyStore = service.KeyFile.EthKeyStore
	s.KeyFileKlayKeyStore = service.KeyFile.KlayKeystore
	s.KeyFilePolygonKeyStore = service.KeyFile.PolygonKeystore

	s.SmsLibDirectory = service.SmsInfo.SmsLibDirectory
	s.SmsSvcSiteCode = service.SmsInfo.SmsSvcSiteCode
	s.SmsSvcSitePwd = service.SmsInfo.SmsSvcSitePwd
	s.SmsSimpleInfo.Api = service.SmsSimpleInfo.Api
	s.SmsSimpleInfo.Key.App = service.SmsSimpleInfo.Key.App
	s.SmsSimpleInfo.Key.Mng = service.SmsSimpleInfo.Key.Mng

	s.HlfUseYn = service.Hlf.HlfUseYn
	s.HlfEnvrFilePath = service.Hlf.HlfEnvrFilePath
	s.HlfChnlNm = service.Hlf.ChnlNm
	s.HlfMspOrg = service.Hlf.MspOrg
	s.HlfMspUsr = service.Hlf.MspUsr
	s.HlfCntnPeer = service.Hlf.CntnPeer

	s.EthUseYn = service.Eth.EthUseYn
	s.EthServer = service.Eth.EthServer
	s.EthOrign = service.Eth.EthOrign
	s.KlaytnUseYn = service.Klaytn.KlaytnUseYn
	s.KlaytnServer = service.Klaytn.KlaytnServer
	s.PolygonUseYn = service.Polygon.PolygonUseYn
	s.PolygonServer = service.Polygon.PolygonServer
	s.PolygonOrign = service.Polygon.PolygonOrign

	s.AuthConfig.SvcURL = service.AuthConfig.SvcURL
	s.AuthConfig.AuthPrvds.Kakao.Ky = service.AuthConfig.AuthPrvds.Kakao.Ky
	s.AuthConfig.AuthPrvds.Kakao.Secrt = service.AuthConfig.AuthPrvds.Kakao.Secrt
	s.AuthConfig.AuthPrvds.Kakao.RdrtLgnPath = service.AuthConfig.AuthPrvds.Kakao.RdrtLgnPath
	s.AuthConfig.AuthPrvds.Kakao.RdrtJnPath = service.AuthConfig.AuthPrvds.Kakao.RdrtJnPath
	s.AuthConfig.AuthPrvds.Kakao.RdrtPath = service.AuthConfig.AuthPrvds.Kakao.RdrtPath
	s.AuthConfig.AuthPrvds.Google.Ky = service.AuthConfig.AuthPrvds.Google.Ky
	s.AuthConfig.AuthPrvds.Google.Secrt = service.AuthConfig.AuthPrvds.Google.Secrt
	s.AuthConfig.AuthPrvds.Google.RdrtLgnPath = service.AuthConfig.AuthPrvds.Google.RdrtLgnPath
	s.AuthConfig.AuthPrvds.Google.RdrtJnPath = service.AuthConfig.AuthPrvds.Google.RdrtJnPath
	s.AuthConfig.AuthPrvds.Google.RdrtPath = service.AuthConfig.AuthPrvds.Google.RdrtPath
	s.AuthConfig.AuthPrvds.Apple.Ky = service.AuthConfig.AuthPrvds.Apple.Ky
	s.AuthConfig.AuthPrvds.Apple.Secrt = service.AuthConfig.AuthPrvds.Apple.Secrt
	s.AuthConfig.AuthPrvds.Apple.RdrtLgnPath = service.AuthConfig.AuthPrvds.Apple.RdrtLgnPath
	s.AuthConfig.AuthPrvds.Apple.RdrtJnPath = service.AuthConfig.AuthPrvds.Apple.RdrtJnPath
	s.AuthConfig.AuthPrvds.Apple.RdrtPath = service.AuthConfig.AuthPrvds.Apple.RdrtPath
	s.AuthConfig.AuthPrvds.Apple.Tid = service.AuthConfig.AuthPrvds.Apple.Tid
	s.AuthConfig.AuthPrvds.Apple.BidApp = service.AuthConfig.AuthPrvds.Apple.BidApp
	s.AuthConfig.AuthPrvds.Apple.BidWeb = service.AuthConfig.AuthPrvds.Apple.BidWeb

	s.CartRegIds = service.AutoNtryCart.CartRegIds

	s.Host = service.PinpointInfo.Host

	s.PgSecretName = service.PgInfo.SecretName
	s.PgBaseUrl = service.PgInfo.BaseUrl
	s.PgTestYn = service.PgInfo.TestYn

	s.KafkaNodes = service.KafkaInfo.KafkaNodes

	s.MafiChatDomain = service.MafiChat.Domain
	s.MafiChatProtocol = service.MafiChat.Protocol

	s.IosAppIapPrivateKey = service.IosAppInfo.IapPrivateKey
	s.IosAppKeyId = service.IosAppInfo.KeyId
	s.IosAppBundleId = service.IosAppInfo.BundleId
	s.IosAppIssuer = service.IosAppInfo.Issuer
	s.IosAppTestYn = service.IosAppInfo.TestYn

	s.LogConfig = service.LogConfig
}

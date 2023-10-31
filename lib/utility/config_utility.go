package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v2"
)

var useConfig bmlcommon.SysUseConfig
var isLoadedConfig bool

func LoadConfig(config *bmlcommon.APIConfig) {
	yamlFilePath, _ := filepath.Abs("./config.yml")
	yamlFile, err := os.ReadFile(yamlFilePath)
	if err != nil {
		fmt.Println(err)
		panic(err)
	}

	err = yaml.Unmarshal(yamlFile, &config)
	if err != nil {
		panic(err)
	}
}

func GetOsArgs(config *bmlcommon.APIConfig) {
	PrintLog(nil, bcncommon.SystemLogInfo, "GetConfig() > os.Args[0:1]", os.Args[0])
	if len(os.Args) > 1 {
		config.SystemRunMode = GetOSArgInfo(1)
		PrintLog(nil, bcncommon.SystemLogInfo, "GetConfig() > os.Args[1:2]", os.Args[1])
	}

	if len(os.Args) > 2 {
		config.SystemMode = GetOSArgInfo(2)
		config.LogSystemMode = config.SystemMode

		if strings.Compare(bcncommon.SystemModeStage, config.SystemMode) == 0 {
			config.SystemMode = bcncommon.SystemModeReal
		}

		PrintLog(nil, bcncommon.SystemLogInfo, "GetConfig() > os.Args[2:3]", os.Args[2])
	}
}

func GetConfig() bmlcommon.SysUseConfig {
	// 최초 한번만 로드. 이미 로드 상태이면 useConfig 반환
	if isLoadedConfig {
		return useConfig
	}

	var config bmlcommon.APIConfig
	LoadConfig(&config)
	useConfig.SystemVersion = config.SystemVersion
	useConfig.ServiceNetworkPort = config.RealService.ServiceNetwork.Port
	useConfig.DataBaseTarget = config.RealService.DataBase.Target

	// 시스템 환경변수 불러오기
	GetOsArgs(&config)
	useConfig.SystemRunMode = config.SystemRunMode // 시스템 실행 모드
	useConfig.SystemMode = config.SystemMode       // 시스템 모드
	useConfig.LogSystemMode = config.LogSystemMode // 로그 시스템 모드

	// 시스템 모드 별 설정
	var targetService bmlcommon.Service
	switch config.SystemMode {
	case bcncommon.SystemModeReal:
		targetService = config.RealService
	case bcncommon.SystemModeDev:
		targetService = config.DevService
	case bcncommon.SystemModeLocal:
		targetService = config.LocalService
	}
	useConfig = convertService(targetService, &useConfig)

	// 시스템 환경변수 다시적용 - 위 convertService()에서 로드한 값들을 덮어씌움
	useConfig.SystemRunMode = config.SystemRunMode // 시스템 실행 모드
	useConfig.SystemMode = config.SystemMode       // 시스템 모드

	isLoadedConfig = true

	return useConfig
}

func convertService(service bmlcommon.Service, useConfig *bmlcommon.SysUseConfig) bmlcommon.SysUseConfig {
	useConfig.SystemLogFlag = service.SystemLogFlag
	useConfig.SystemLogMode = service.SystemLogMode
	useConfig.SystemLogPrintMode = service.SystemLogPrintMode

	useConfig.ServiceName = service.ServiceName
	useConfig.ServiceNetworkDomain = service.ServiceNetwork.Domain
	useConfig.ServiceNetworkTLSServerCrt = service.ServiceNetwork.TLSServerCrt
	useConfig.ServiceNetworkTLSServerKey = service.ServiceNetwork.TLSServerKey
	useConfig.ServiceNetworkPort = service.ServiceNetwork.Port

	useConfig.DataBaseTarget = service.DataBase.Target
	useConfig.RedisMode = service.Redis.RedisMode
	useConfig.RedisServerIP = service.Redis.ServerIP
	useConfig.RedisServerPort = service.Redis.ServerPort
	useConfig.RedisServerPassword = service.Redis.ServerPassword

	useConfig.SystemLogLocalDirectory = service.SystemLog.LocalDirectory
	useConfig.LocalImageFilePath = service.ImageFile.LocalDirectory
	useConfig.HTTPImageURL = service.ImageFile.ImageURL
	useConfig.LocalUploadFilePath = service.UploadFile.LocalDirectory
	useConfig.LocalTempFilePath = service.TempFile.LocalDirectory

	useConfig.GcloudInfoProjectNm = service.GcloudInfo.ProjectNm
	useConfig.GcloudInfoProjectID = service.GcloudInfo.ProjectID
	useConfig.GcloudInfoStorageFileBucketNm = service.GcloudInfo.StorageFileBucketNm
	useConfig.GcloudInfoStorageFileBucketURL = service.GcloudInfo.StorageFileBucketURL
	useConfig.GcloudInfoStorageImgBucketNm = service.GcloudInfo.StorageImgBucketNm
	useConfig.GcloudInfoStorageImgBucketURL = service.GcloudInfo.StorageImgBucketURL

	useConfig.AwsBucketInfoAwsRegion = service.AwsBucketInfo.AwsRegion
	useConfig.AwsBucketInfoAwsAccessKey = service.AwsBucketInfo.AwsAccessKey
	useConfig.AwsBucketInfoAwsSecretKey = service.AwsBucketInfo.AwsSecretKey
	useConfig.AwsBucketInfoBucketName = service.AwsBucketInfo.BucketName

	useConfig.AwsBlockBucketInfoAwsRegion = service.AwsBlockBucketInfo.AwsRegion
	useConfig.AwsBlockBucketInfoAwsAccessKey = service.AwsBlockBucketInfo.AwsAccessKey
	useConfig.AwsBlockBucketInfoAwsSecretKey = service.AwsBlockBucketInfo.AwsSecretKey
	useConfig.AwsBlockBucketInfoBucketName = service.AwsBlockBucketInfo.BucketName

	useConfig.FirebaseInfoProjectID = service.FirebaseInfo.ProjectID

	useConfig.KeyFileGcloudServiceAuthKey = service.KeyFile.GcloudServiceAuthKey
	useConfig.KeyFileFirebaseServiceAuthKey = service.KeyFile.FirebaseServiceAuthKey
	useConfig.KeyFileEthKeyStore = service.KeyFile.EthKeyStore
	useConfig.KeyFileKlayKeyStore = service.KeyFile.KlayKeystore
	useConfig.KeyFilePolygonKeyStore = service.KeyFile.PolygonKeystore

	useConfig.SmsLibDirectory = service.SmsInfo.SmsLibDirectory
	useConfig.SmsSvcSiteCode = service.SmsInfo.SmsSvcSiteCode
	useConfig.SmsSvcSitePwd = service.SmsInfo.SmsSvcSitePwd
	useConfig.SmsSimpleInfo.Api = service.SmsSimpleInfo.Api
	useConfig.SmsSimpleInfo.Key.App = service.SmsSimpleInfo.Key.App
	useConfig.SmsSimpleInfo.Key.Mng = service.SmsSimpleInfo.Key.Mng

	useConfig.HlfUseYn = service.Hlf.HlfUseYn
	useConfig.HlfEnvrFilePath = service.Hlf.HlfEnvrFilePath
	useConfig.HlfChnlNm = service.Hlf.ChnlNm
	useConfig.HlfMspOrg = service.Hlf.MspOrg
	useConfig.HlfMspUsr = service.Hlf.MspUsr
	useConfig.HlfCntnPeer = service.Hlf.CntnPeer

	useConfig.EthUseYn = service.Eth.EthUseYn
	useConfig.EthServer = service.Eth.EthServer
	useConfig.EthOrign = service.Eth.EthOrign
	useConfig.KlaytnUseYn = service.Klaytn.KlaytnUseYn
	useConfig.KlaytnServer = service.Klaytn.KlaytnServer
	useConfig.PolygonUseYn = service.Polygon.PolygonUseYn
	useConfig.PolygonServer = service.Polygon.PolygonServer
	useConfig.PolygonOrign = service.Polygon.PolygonOrign

	useConfig.AuthConfig.SvcURL = service.AuthConfig.SvcURL
	useConfig.AuthConfig.AuthPrvds.Kakao.Ky = service.AuthConfig.AuthPrvds.Kakao.Ky
	useConfig.AuthConfig.AuthPrvds.Kakao.Secrt = service.AuthConfig.AuthPrvds.Kakao.Secrt
	useConfig.AuthConfig.AuthPrvds.Kakao.RdrtPath = service.AuthConfig.AuthPrvds.Kakao.RdrtPath
	useConfig.AuthConfig.AuthPrvds.Google.Ky = service.AuthConfig.AuthPrvds.Google.Ky
	useConfig.AuthConfig.AuthPrvds.Google.Secrt = service.AuthConfig.AuthPrvds.Google.Secrt
	useConfig.AuthConfig.AuthPrvds.Google.RdrtPath = service.AuthConfig.AuthPrvds.Google.RdrtPath
	useConfig.AuthConfig.AuthPrvds.Apple.Ky = service.AuthConfig.AuthPrvds.Apple.Ky
	useConfig.AuthConfig.AuthPrvds.Apple.Secrt = service.AuthConfig.AuthPrvds.Apple.Secrt
	useConfig.AuthConfig.AuthPrvds.Apple.RdrtPath = service.AuthConfig.AuthPrvds.Apple.RdrtPath
	useConfig.AuthConfig.AuthPrvds.Apple.Tid = service.AuthConfig.AuthPrvds.Apple.Tid
	useConfig.AuthConfig.AuthPrvds.Apple.BidApp = service.AuthConfig.AuthPrvds.Apple.BidApp
	useConfig.AuthConfig.AuthPrvds.Apple.BidWeb = service.AuthConfig.AuthPrvds.Apple.BidWeb

	useConfig.CartRegIds = service.AutoNtryCart.CartRegIds

	useConfig.Host = service.PinpointInfo.Host

	useConfig.SecretName = service.SecretManagerInfo.SecretName
	useConfig.SecretAccessKey = service.SecretManagerInfo.SecretAccessKey
	useConfig.SecretSecretKey = service.SecretManagerInfo.SecretSecretKey

	useConfig.PgBaseUrl = service.PgInfo.PgBaseUrl
	useConfig.PgTestYn = service.PgInfo.PgTestYn

	useConfig.KafkaNodes = service.KafkaInfo.KafkaNodes

	useConfig.AwsIvsRegion = service.IvsInfo.AwsRegion
	useConfig.AwsIvsAccessKey = service.IvsInfo.AwsAccessKey
	useConfig.AwsIvsSecretKey = service.IvsInfo.AwsSecretKey

	useConfig.AwsSesInfoRegion = service.AwsSesInfo.AwsRegion
	useConfig.AwsSesInfoAccessKey = service.AwsSesInfo.AwsAccessKey
	useConfig.AwsSesInfoSecretKey = service.AwsSesInfo.AwsSecretKey

	useConfig.MafiChatDomain = service.MafiChat.Domain
	useConfig.MafiChatProtocol = service.MafiChat.Protocol

	useConfig.AppStoreKeyInfo.SecretName = service.AppStoreKeyInfo.SecretName
	useConfig.AppStoreKeyInfo.TestYn = service.AppStoreKeyInfo.TestYn

	useConfig.LogConfig = service.LogConfig

	return *useConfig
}

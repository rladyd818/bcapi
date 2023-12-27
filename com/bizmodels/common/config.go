package common

import (
	bcncommon "bcapi/com/bizconst/common"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strings"
)

var (
	isLoadedConfig bool
	SysConfig      SysUseConfig
)

// APIConfig : API 서버 환경 설정
type APIConfig struct {
	SystemRunMode string  `yaml:"system_run_mode"`
	SystemVersion string  `yaml:"system_version"`
	SystemMode    string  `yaml:"system_mode"`
	LogSystemMode string  `yaml:"log_system_mode"`
	RealService   Service `yaml:"real_service"`
	DevService    Service `yaml:"dev_service"`
	LocalService  Service `yaml:"local_service"`
}

// LoadConfig load config.yml and unmarshal
func (config *APIConfig) LoadConfig() {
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

// GetOsArgs get excute arguments
func (config *APIConfig) GetOsArgs() {
	fmt.Printf("GetConfig() > os.Args[0:1] %v\n", os.Args[0])
	if len(os.Args) > 1 {
		config.SystemRunMode = GetOSArgInfo(1)
		fmt.Printf("GetConfig() > os.Args[1:2] %v\n", os.Args[1])
	}

	if len(os.Args) > 2 {
		config.SystemMode = GetOSArgInfo(2)
		config.LogSystemMode = config.SystemMode

		if strings.Compare(bcncommon.SystemModeStage, config.SystemMode) == 0 {
			config.SystemMode = bcncommon.SystemModeReal
		}

		fmt.Printf("GetConfig() > os.Args[2:3] %v\n", os.Args[2])
	}
}

// ReSetConfigInfo :
func (config *APIConfig) ReSetConfigInfo() *APIConfig {
	if len(GetOSArgInfo(1)) > 0 {
		config.SystemRunMode = GetOSArgInfo(1)
	}

	if len(GetOSArgInfo(2)) > 0 {
		config.SystemMode = GetOSArgInfo(2)
	}

	return config
}

// GetOSArgInfo :
func GetOSArgInfo(pArgNum int) string {
	switch pArgNum {
	case 1:
		argsInfo := os.Args[1]
		return argsInfo
	case 2:
		argsInfo := os.Args[2]
		return argsInfo
	default:
		return ""
	}
}

// SysUseConfig : API 서버 환경 설정
type SysUseConfig struct {
	SystemRunMode string
	SystemVersion string
	SystemMode    string
	LogSystemMode string

	SystemLogFlag      string
	SystemLogMode      string
	SystemLogPrintMode string

	ServiceName                string
	ServiceNetworkDomain       string
	ServiceNetworkTLSServerCrt string
	ServiceNetworkTLSServerKey string
	ServiceNetworkPort         string

	Rds                 Rds
	RedisMode           string
	RedisServerIP       []string
	RedisServerPort     []string
	RedisServerPassword string

	SystemLogLocalDirectory string
	LocalImageFilePath      string
	HTTPImageURL            string
	LocalUploadFilePath     string
	LocalTempFilePath       string

	GcloudInfoProjectNm            string
	GcloudInfoProjectID            string
	GcloudInfoStorageFileBucketNm  string
	GcloudInfoStorageFileBucketURL string
	GcloudInfoStorageImgBucketNm   string
	GcloudInfoStorageImgBucketURL  string

	AwsBucketInfoAwsRegion    string
	AwsBucketInfoAwsAccessKey string
	AwsBucketInfoAwsSecretKey string
	AwsBucketInfoBucketName   []string

	StreamingSetting []StreamingSetting

	AwsBlockBucketInfoAwsRegion    string
	AwsBlockBucketInfoAwsAccessKey string
	AwsBlockBucketInfoAwsSecretKey string
	AwsBlockBucketInfoBucketName   []string

	FirebaseInfoProjectID string

	KeyFileGcloudServiceAuthKey   string
	KeyFileFirebaseServiceAuthKey string
	KeyFileEthKeyStore            string
	KeyFileKlayKeyStore           string
	KeyFilePolygonKeyStore        string

	SmsLibDirectory string
	SmsSvcSiteCode  string
	SmsSvcSitePwd   string
	SmsSimpleInfo   SmsSimpleInfo

	HlfUseYn        string
	HlfEnvrFilePath string
	HlfChnlNm       []string
	HlfMspOrg       []string
	HlfMspUsr       []string
	HlfCntnPeer     []string

	EthUseYn      string
	EthServer     []string
	EthOrign      string
	KlaytnUseYn   string
	KlaytnServer  []string
	PolygonUseYn  string
	PolygonServer []string
	PolygonOrign  string

	AuthConfig AuthConfig

	CartRegIds []string

	Host string

	SecretName      string
	SecretAccessKey string
	SecretSecretKey string

	PgBaseUrl string
	PgTestYn  string

	KafkaNodes []string

	AwsIvsRegion    string
	AwsIvsAccessKey string
	AwsIvsSecretKey string

	AwsSesInfoRegion    string
	AwsSesInfoAccessKey string
	AwsSesInfoSecretKey string

	AwsMediaconvertInfo AwsMediaconvertInfo

	MafiChatDomain   string
	MafiChatProtocol string

	AppStoreKeyInfo AppStoreKeyInfo

	LogConfig LogConfig
}

type Service struct {
	SystemLogFlag       string              `yaml:"system_log_flag"`
	SystemLogMode       string              `yaml:"system_log_mode"`
	SystemLogPrintMode  string              `yaml:"system_log_print_mode"`
	ServiceName         string              `yaml:"service_name"`
	ServiceNetwork      ServiceNetwork      `yaml:"service_network"`
	Rds                 Rds                 `yaml:"rds"`
	Redis               Redis               `yaml:"redis"`
	SystemLog           SystemLog           `yaml:"system_log"`
	ImageFile           ImageFile           `yaml:"image_file"`
	UploadFile          UploadFile          `yaml:"upload_file"`
	TempFile            TempFile            `yaml:"temp_file"`
	GcloudInfo          GcloudInfo          `yaml:"gcloud_info"`
	AwsBucketInfo       AwsBucketInfo       `yaml:"aws_bucket_info"`
	StreamingSettings   []StreamingSetting  `yaml:"streaming_settings"`
	AwsBlockBucketInfo  AwsBlockBucketInfo  `yaml:"aws_block_bucket_info"`
	FirebaseInfo        FirebaseInfo        `yaml:"firebase_info"`
	KeyFile             KeyFile             `yaml:"key_file"`
	SmsInfo             SmsInfo             `yaml:"sms_info"`
	SmsSimpleInfo       SmsSimpleInfo       `yaml:"sms_simple_info"`
	Hlf                 Hlf                 `yaml:"hlf"`
	Eth                 Eth                 `yaml:"eth"`
	Klaytn              Klaytn              `yaml:"klaytn"`
	Polygon             Polygon             `yaml:"polygon"`
	AuthConfig          AuthConfig          `yaml:"auth_config"`
	AutoNtryCart        AutoNtryCart        `yaml:"auto_ntry_cart"`
	PinpointInfo        PinpointInfo        `yaml:"pinpoint_info"`
	SecretManagerInfo   SecretManagerInfo   `yaml:"secret_manager_info"`
	PgInfo              PgInfo              `yaml:"pg_info"`
	KafkaInfo           KafkaInfo           `yaml:"kafka_info"`
	IvsInfo             IvsInfo             `yaml:"ivs_info"`
	AwsSesInfo          AwsSesInfo          `yaml:"ses_info"`
	MafiChat            MafiChat            `yaml:"mafi_chat"`
	AppStoreKeyInfo     AppStoreKeyInfo     `yaml:"app_store_key_info"`
	LogConfig           LogConfig           `yaml:"log_conf"`
	AwsMediaconvertInfo AwsMediaconvertInfo `yaml:"aws_mediaconvert_info"`
}

type ServiceNetwork struct {
	Domain       string `yaml:"domain"`
	TLSServerCrt string `yaml:"tls_server_crt"`
	TLSServerKey string `yaml:"tls_server_key"`
	Port         string `yaml:"port"`
}
type Rds struct {
	Master string `yaml:"master"`
	Slave  string `yaml:"slave"`
}
type Redis struct {
	RedisMode      string   `yaml:"redis_mode"`
	ServerIP       []string `yaml:"server_ip"`
	ServerPort     []string `yaml:"server_port"`
	ServerPassword string   `yaml:"server_password"`
}
type SystemLog struct {
	LocalDirectory string `yaml:"local_directory"`
}
type ImageFile struct {
	LocalDirectory string `yaml:"local_directory"`
	ImageURL       string `yaml:"image_url"`
}
type UploadFile struct {
	LocalDirectory string `yaml:"local_directory"`
}
type TempFile struct {
	LocalDirectory string `yaml:"local_directory"`
}
type GcloudInfo struct {
	ProjectNm            string `yaml:"project_nm"`
	ProjectID            string `yaml:"project_id"`
	StorageFileBucketNm  string `yaml:"storage_file_bucket_nm"`
	StorageFileBucketURL string `yaml:"storage_file_bucket_url"`
	StorageImgBucketNm   string `yaml:"storage_img_bucket_nm"`
	StorageImgBucketURL  string `yaml:"storage_img_bucket_url"`
}
type AwsBucketInfo struct {
	AwsRegion    string   `yaml:"aws_region"`
	AwsAccessKey string   `yaml:"aws_access_key"`
	AwsSecretKey string   `yaml:"aws_secret_key"`
	BucketName   []string `yaml:"bucket_name"`
}

type StreamingSetting struct {
	InputBucket         string `yaml:"input_bucket"`
	OutputBucket        string `yaml:"output_bucket"`
	StreamingDomainName string `yaml:"streaming_domain_name"`
}

type AwsBlockBucketInfo struct {
	AwsRegion    string   `yaml:"aws_region"`
	AwsAccessKey string   `yaml:"aws_access_key"`
	AwsSecretKey string   `yaml:"aws_secret_key"`
	BucketName   []string `yaml:"bucket_name"`
}
type FirebaseInfo struct {
	ProjectID string `yaml:"project_id"`
}
type KeyFile struct {
	GcloudServiceAuthKey   string `yaml:"gcloud_service_auth_key"`
	FirebaseServiceAuthKey string `yaml:"firebase_service_auth_key"`
	EthKeyStore            string `yaml:"eth_keystore"`
	KlayKeystore           string `yaml:"klay_keystore"`
	PolygonKeystore        string `yaml:"polygon_keystore"`
}
type SmsInfo struct {
	SmsLibDirectory string `yaml:"sms_lib_directory"`
	SmsSvcSiteCode  string `yaml:"sms_svc_site_code"`
	SmsSvcSitePwd   string `yaml:"sms_svc_site_pwd"`
}
type SmsSimpleInfo struct {
	Api string           `yaml:"api"`
	Key SmsSimpleInfoKey `yaml:"key"`
}
type SmsSimpleInfoKey struct {
	App string `yaml:"app"`
	Mng string `yaml:"mng"`
}
type Hlf struct {
	HlfUseYn        string   `yaml:"hlf_use_yn"`
	HlfEnvrFilePath string   `yaml:"hlf_config_file_path"`
	ChnlNm          []string `yaml:"channel_name"`
	MspOrg          []string `yaml:"msp_org"`
	MspUsr          []string `yaml:"msp_user"`
	CntnPeer        []string `yaml:"connect_peer"`
}
type Eth struct {
	EthUseYn  string   `yaml:"eth_use_yn"`
	EthServer []string `yaml:"eth_server"`
	EthOrign  string   `yaml:"eth_orign"`
}
type Klaytn struct {
	KlaytnUseYn  string   `yaml:"klaytn_use_yn"`
	KlaytnServer []string `yaml:"klaytn_server"`
}
type Polygon struct {
	PolygonUseYn  string   `yaml:"polygon_use_yn"`
	PolygonServer []string `yaml:"polygon_server"`
	PolygonOrign  string   `yaml:"polygon_orign"`
}

// 인증 구성
type AuthConfig struct {
	SvcURL    string    `yaml:"svc_url"`
	AuthPrvds AuthPrvds `yaml:"prvds"`
}

// SNS인증 공급자
type AuthPrvds struct {
	Apple  Prvd `yaml:"apple"`
	Google Prvd `yaml:"google"`
	Kakao  Prvd `yaml:"kakao"`
}

// 각 공급자별 연동정보
type Prvd struct {
	Ky       string `yaml:"ky"`
	Secrt    string `yaml:"secrt"`
	RdrtPath string `yaml:"rdrt_path"`
	Tid      string `yaml:"tid"`     // apple team id (=apple id prefix, appId)
	BidApp   string `yaml:"bid_app"` // apple app bundle id (=client_id)
	BidWeb   string `yaml:"bid_web"` // apple web bundle id (=client_id)
}
type AutoNtryCart struct {
	CartRegIds []string `yaml:"cart_reg_ids"`
}
type PinpointInfo struct {
	Host string `yaml:"host"`
}
type SecretManagerInfo struct {
	SecretName      string `yaml:"secret_name"`
	SecretAccessKey string `yaml:"secret_access_key"`
	SecretSecretKey string `yaml:"secret_secret_key"`
}

type PgInfo struct {
	PgBaseUrl string `yaml:"pg_base_url"`
	PgTestYn  string `yaml:"pg_test_yn"`
}

type KafkaInfo struct {
	KafkaNodes []string `yaml:"kafka_nodes"`
}

type IvsInfo struct {
	AwsRegion    string `yaml:"aws_region"`
	AwsAccessKey string `yaml:"aws_access_key"`
	AwsSecretKey string `yaml:"aws_secret_key"`
}

type AwsSesInfo struct {
	AwsRegion    string `yaml:"aws_region"`
	AwsAccessKey string `yaml:"aws_access_key"`
	AwsSecretKey string `yaml:"aws_secret_key"`
}

type MafiChat struct {
	Domain   string `yaml:"domain"`
	Protocol string `yaml:"protocol"`
}

type AppStoreKeyInfo struct {
	SecretName string `yaml:"secret_name"`
	TestYn     bool   `yaml:"test_yn"`
}

type TeamsChannel struct {
	Name string           `yaml:"name"`
	Info TeamsChannelInfo `yaml:"info"`
}

type TeamsChannelInfo struct {
	AllowsLogSystemModes string `yaml:"allows_log_system_modes"`
	Url                  string `yaml:"url"`
}

type EmailAddress struct {
	Key   string `yaml:"key"`
	Email string `yaml:"email"`
}

type LogConfig struct {
	TeamsChannel []TeamsChannel `yaml:"teams_channel"`
	Emails       []EmailAddress `yaml:"emails"`
}

type AwsMediaconvertInfo struct {
	AwsRegion   string `yaml:"aws_region"`
	SecretsName string `yaml:"secrets_name"`
	ApiEndpoint string `yaml:"api_endpoint"`
}

func (c *SysUseConfig) ConvertService(service Service) {
	c.SystemLogFlag = service.SystemLogFlag
	c.SystemLogMode = service.SystemLogMode
	c.SystemLogPrintMode = service.SystemLogPrintMode

	c.ServiceName = service.ServiceName
	c.ServiceNetworkDomain = service.ServiceNetwork.Domain
	c.ServiceNetworkTLSServerCrt = service.ServiceNetwork.TLSServerCrt
	c.ServiceNetworkTLSServerKey = service.ServiceNetwork.TLSServerKey
	c.ServiceNetworkPort = service.ServiceNetwork.Port

	c.Rds = service.Rds
	c.RedisMode = service.Redis.RedisMode
	c.RedisServerIP = service.Redis.ServerIP
	c.RedisServerPort = service.Redis.ServerPort
	c.RedisServerPassword = service.Redis.ServerPassword

	c.SystemLogLocalDirectory = service.SystemLog.LocalDirectory
	c.LocalImageFilePath = service.ImageFile.LocalDirectory
	c.HTTPImageURL = service.ImageFile.ImageURL
	c.LocalUploadFilePath = service.UploadFile.LocalDirectory
	c.LocalTempFilePath = service.TempFile.LocalDirectory

	c.GcloudInfoProjectNm = service.GcloudInfo.ProjectNm
	c.GcloudInfoProjectID = service.GcloudInfo.ProjectID
	c.GcloudInfoStorageFileBucketNm = service.GcloudInfo.StorageFileBucketNm
	c.GcloudInfoStorageFileBucketURL = service.GcloudInfo.StorageFileBucketURL
	c.GcloudInfoStorageImgBucketNm = service.GcloudInfo.StorageImgBucketNm
	c.GcloudInfoStorageImgBucketURL = service.GcloudInfo.StorageImgBucketURL

	c.AwsBucketInfoAwsRegion = service.AwsBucketInfo.AwsRegion
	c.AwsBucketInfoAwsAccessKey = service.AwsBucketInfo.AwsAccessKey
	c.AwsBucketInfoAwsSecretKey = service.AwsBucketInfo.AwsSecretKey
	c.AwsBucketInfoBucketName = service.AwsBucketInfo.BucketName
	c.StreamingSetting = service.StreamingSettings

	c.AwsBlockBucketInfoAwsRegion = service.AwsBlockBucketInfo.AwsRegion
	c.AwsBlockBucketInfoAwsAccessKey = service.AwsBlockBucketInfo.AwsAccessKey
	c.AwsBlockBucketInfoAwsSecretKey = service.AwsBlockBucketInfo.AwsSecretKey
	c.AwsBlockBucketInfoBucketName = service.AwsBlockBucketInfo.BucketName

	c.FirebaseInfoProjectID = service.FirebaseInfo.ProjectID

	c.KeyFileGcloudServiceAuthKey = service.KeyFile.GcloudServiceAuthKey
	c.KeyFileFirebaseServiceAuthKey = service.KeyFile.FirebaseServiceAuthKey
	c.KeyFileEthKeyStore = service.KeyFile.EthKeyStore
	c.KeyFileKlayKeyStore = service.KeyFile.KlayKeystore
	c.KeyFilePolygonKeyStore = service.KeyFile.PolygonKeystore

	c.SmsLibDirectory = service.SmsInfo.SmsLibDirectory
	c.SmsSvcSiteCode = service.SmsInfo.SmsSvcSiteCode
	c.SmsSvcSitePwd = service.SmsInfo.SmsSvcSitePwd
	c.SmsSimpleInfo.Api = service.SmsSimpleInfo.Api
	c.SmsSimpleInfo.Key.App = service.SmsSimpleInfo.Key.App
	c.SmsSimpleInfo.Key.Mng = service.SmsSimpleInfo.Key.Mng

	c.HlfUseYn = service.Hlf.HlfUseYn
	c.HlfEnvrFilePath = service.Hlf.HlfEnvrFilePath
	c.HlfChnlNm = service.Hlf.ChnlNm
	c.HlfMspOrg = service.Hlf.MspOrg
	c.HlfMspUsr = service.Hlf.MspUsr
	c.HlfCntnPeer = service.Hlf.CntnPeer

	c.EthUseYn = service.Eth.EthUseYn
	c.EthServer = service.Eth.EthServer
	c.EthOrign = service.Eth.EthOrign
	c.KlaytnUseYn = service.Klaytn.KlaytnUseYn
	c.KlaytnServer = service.Klaytn.KlaytnServer
	c.PolygonUseYn = service.Polygon.PolygonUseYn
	c.PolygonServer = service.Polygon.PolygonServer
	c.PolygonOrign = service.Polygon.PolygonOrign

	c.AuthConfig.SvcURL = service.AuthConfig.SvcURL
	c.AuthConfig.AuthPrvds.Kakao.Ky = service.AuthConfig.AuthPrvds.Kakao.Ky
	c.AuthConfig.AuthPrvds.Kakao.Secrt = service.AuthConfig.AuthPrvds.Kakao.Secrt
	c.AuthConfig.AuthPrvds.Kakao.RdrtPath = service.AuthConfig.AuthPrvds.Kakao.RdrtPath
	c.AuthConfig.AuthPrvds.Google.Ky = service.AuthConfig.AuthPrvds.Google.Ky
	c.AuthConfig.AuthPrvds.Google.Secrt = service.AuthConfig.AuthPrvds.Google.Secrt
	c.AuthConfig.AuthPrvds.Google.RdrtPath = service.AuthConfig.AuthPrvds.Google.RdrtPath
	c.AuthConfig.AuthPrvds.Apple.Ky = service.AuthConfig.AuthPrvds.Apple.Ky
	c.AuthConfig.AuthPrvds.Apple.Secrt = service.AuthConfig.AuthPrvds.Apple.Secrt
	c.AuthConfig.AuthPrvds.Apple.RdrtPath = service.AuthConfig.AuthPrvds.Apple.RdrtPath
	c.AuthConfig.AuthPrvds.Apple.Tid = service.AuthConfig.AuthPrvds.Apple.Tid
	c.AuthConfig.AuthPrvds.Apple.BidApp = service.AuthConfig.AuthPrvds.Apple.BidApp
	c.AuthConfig.AuthPrvds.Apple.BidWeb = service.AuthConfig.AuthPrvds.Apple.BidWeb

	c.CartRegIds = service.AutoNtryCart.CartRegIds

	c.Host = service.PinpointInfo.Host

	c.SecretName = service.SecretManagerInfo.SecretName
	c.SecretAccessKey = service.SecretManagerInfo.SecretAccessKey
	c.SecretSecretKey = service.SecretManagerInfo.SecretSecretKey

	c.PgBaseUrl = service.PgInfo.PgBaseUrl
	c.PgTestYn = service.PgInfo.PgTestYn

	c.KafkaNodes = service.KafkaInfo.KafkaNodes

	c.AwsIvsRegion = service.IvsInfo.AwsRegion
	c.AwsIvsAccessKey = service.IvsInfo.AwsAccessKey
	c.AwsIvsSecretKey = service.IvsInfo.AwsSecretKey

	c.AwsSesInfoRegion = service.AwsSesInfo.AwsRegion
	c.AwsSesInfoAccessKey = service.AwsSesInfo.AwsAccessKey
	c.AwsSesInfoSecretKey = service.AwsSesInfo.AwsSecretKey

	c.MafiChatDomain = service.MafiChat.Domain
	c.MafiChatProtocol = service.MafiChat.Protocol

	c.AppStoreKeyInfo.SecretName = service.AppStoreKeyInfo.SecretName
	c.AppStoreKeyInfo.TestYn = service.AppStoreKeyInfo.TestYn

	c.AwsMediaconvertInfo.AwsRegion = service.AwsMediaconvertInfo.AwsRegion
	c.AwsMediaconvertInfo.SecretsName = service.AwsMediaconvertInfo.SecretsName
	c.AwsMediaconvertInfo.ApiEndpoint = service.AwsMediaconvertInfo.ApiEndpoint

	c.LogConfig = service.LogConfig
}

// GetConfig - 설정 가져오기 (싱글톤으로 동작. 설정파일 로드, 구조체 매핑)
func GetConfig() SysUseConfig {
	// 최초 한번만 로드. 이미 로드 상태이면 SysConfig 반환
	if isLoadedConfig && len(SysConfig.SystemMode) > 0 {
		return SysConfig
	}

	SysConfig = SysUseConfig{}

	var config APIConfig = APIConfig{}

	config.LoadConfig()
	SysConfig.SystemVersion = config.SystemVersion
	SysConfig.ServiceNetworkPort = config.RealService.ServiceNetwork.Port
	SysConfig.Rds.Master = config.RealService.Rds.Master

	// 시스템 환경변수 불러오기
	config.GetOsArgs()
	SysConfig.SystemRunMode = config.SystemRunMode // 시스템 실행 모드
	SysConfig.SystemMode = config.SystemMode       // 시스템 모드
	SysConfig.LogSystemMode = config.LogSystemMode // 로그 시스템 모드

	// 시스템 모드 별 설정
	var targetService Service
	switch config.SystemMode {
	case bcncommon.SystemModeReal:
		targetService = config.RealService
	case bcncommon.SystemModeDev:
		targetService = config.DevService
	case bcncommon.SystemModeLocal:
		targetService = config.LocalService
	}
	SysConfig.ConvertService(targetService)

	// 시스템 환경변수 다시적용 - 위 convertService()에서 로드한 값들을 덮어씌움
	SysConfig.SystemRunMode = config.SystemRunMode // 시스템 실행 모드
	SysConfig.SystemMode = config.SystemMode       // 시스템 모드

	isLoadedConfig = true

	return SysConfig
}

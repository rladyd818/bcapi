package common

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

	DataBaseTarget      string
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

	MafiChatDomain   string
	MafiChatProtocol string

	AppStoreKeyInfo AppStoreKeyInfo

	LogConfig LogConfig
}

type Service struct {
	SystemLogFlag      string             `yaml:"system_log_flag"`
	SystemLogMode      string             `yaml:"system_log_mode"`
	SystemLogPrintMode string             `yaml:"system_log_print_mode"`
	ServiceName        string             `yaml:"service_name"`
	ServiceNetwork     ServiceNetwork     `yaml:"service_network"`
	DataBase           DataBase           `yaml:"data_base"`
	Redis              Redis              `yaml:"redis"`
	SystemLog          SystemLog          `yaml:"system_log"`
	ImageFile          ImageFile          `yaml:"image_file"`
	UploadFile         UploadFile         `yaml:"upload_file"`
	TempFile           TempFile           `yaml:"temp_file"`
	GcloudInfo         GcloudInfo         `yaml:"gcloud_info"`
	AwsBucketInfo      AwsBucketInfo      `yaml:"aws_bucket_info"`
	AwsBlockBucketInfo AwsBlockBucketInfo `yaml:"aws_block_bucket_info"`
	FirebaseInfo       FirebaseInfo       `yaml:"firebase_info"`
	KeyFile            KeyFile            `yaml:"key_file"`
	SmsInfo            SmsInfo            `yaml:"sms_info"`
	SmsSimpleInfo      SmsSimpleInfo      `yaml:"sms_simple_info"`
	Hlf                Hlf                `yaml:"hlf"`
	Eth                Eth                `yaml:"eth"`
	Klaytn             Klaytn             `yaml:"klaytn"`
	Polygon            Polygon            `yaml:"polygon"`
	AuthConfig         AuthConfig         `yaml:"auth_config"`
	AutoNtryCart       AutoNtryCart       `yaml:"auto_ntry_cart"`
	PinpointInfo       PinpointInfo       `yaml:"pinpoint_info"`
	SecretManagerInfo  SecretManagerInfo  `yaml:"secret_manager_info"`
	PgInfo             PgInfo             `yaml:"pg_info"`
	KafkaInfo          KafkaInfo          `yaml:"kafka_info"`
	IvsInfo            IvsInfo            `yaml:"ivs_info"`
	AwsSesInfo         AwsSesInfo         `yaml:"ses_info"`
	MafiChat           MafiChat           `yaml:"mafi_chat"`
	AppStoreKeyInfo    AppStoreKeyInfo    `yaml:"app_store_key_info"`
	LogConfig          LogConfig          `yaml:"log_conf"`
}

type ServiceNetwork struct {
	Domain       string `yaml:"domain"`
	TLSServerCrt string `yaml:"tls_server_crt"`
	TLSServerKey string `yaml:"tls_server_key"`
	Port         string `yaml:"port"`
}
type DataBase struct {
	Target string `yaml:"target"`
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

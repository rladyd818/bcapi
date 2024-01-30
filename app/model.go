package app

// SecretConfig : API 서버 환경 설정
type SecretConfig struct {
	SysConfig `yaml:",inline"`
	Service   Service `yaml:"service"`
}

// SysUseConfig : API 서버 환경 설정
type SysUseConfig struct {
	SysConfig
	UseConfig
}

type SysConfig struct {
	SystemVersion      string `yaml:"system_version"`
	SystemRunMode      string `yaml:"system_run_mode"`
	SystemMode         string `yaml:"system_mode"`
	LogSystemMode      string `yaml:"log_system_mode"`
	SystemLogFlag      string `yaml:"system_log_flag"`
	SystemLogMode      string `yaml:"system_log_mode"`
	SystemLogPrintMode string `yaml:"system_log_print_mode"`
}

type UseConfig struct {
	ServiceName                string `yaml:"service_name"`
	ServiceNetworkDomain       string `yaml:"service_network_domain"`
	ServiceNetworkTLSServerCrt string `yaml:"service_network_tls_server_crt"`
	ServiceNetworkTLSServerKey string `yaml:"service_network_tls_server_key"`
	ServiceNetworkPort         string `yaml:"service_network_port"`

	Rds                 Rds      `yaml:"rds"`
	RedisMode           string   `yaml:"redis_mode"`
	RedisServerIP       []string `yaml:"redis_server_ip"`
	RedisServerPort     []string `yaml:"redis_server_port"`
	RedisServerPassword string   `yaml:"redis_server_password"`

	SystemLogLocalDirectory string `yaml:"system_log_local_directory"`
	LocalImageFilePath      string `yaml:"local_image_file_path"`
	HTTPImageURL            string `yaml:"http_image_url"`
	LocalUploadFilePath     string `yaml:"local_upload_file_path"`
	LocalTempFilePath       string `yaml:"local_temp_file_path"`

	GcloudInfoProjectNm            string `yaml:"gcloud_info_project_nm"`
	GcloudInfoProjectID            string `yaml:"gcloud_info_project_id"`
	GcloudInfoStorageFileBucketNm  string `yaml:"gcloud_info_storage_file_bucket_nm"`
	GcloudInfoStorageFileBucketURL string `yaml:"gcloud_info_storage_file_bucket_url"`
	GcloudInfoStorageImgBucketNm   string `yaml:"gcloud_info_storage_img_bucket_nm"`
	GcloudInfoStorageImgBucketURL  string `yaml:"gcloud_info_storage_img_bucket_url"`

	AwsBucketInfoAwsRegion    string   `yaml:"aws_bucket_info_aws_region"`
	AwsBucketInfoAwsAccessKey string   `yaml:"aws_bucket_info_aws_access_key"`
	AwsBucketInfoAwsSecretKey string   `yaml:"aws_bucket_info_aws_secret_key"`
	AwsBucketInfoBucketName   []string `yaml:"aws_bucket_info_bucket_name"`

	StreamingSetting []StreamingSetting `yaml:"streaming_setting"`

	AwsBlockBucketInfoAwsRegion    string   `yaml:"aws_block_bucket_info_aws_region"`
	AwsBlockBucketInfoAwsAccessKey string   `yaml:"aws_block_bucket_info_aws_access_key"`
	AwsBlockBucketInfoAwsSecretKey string   `yaml:"aws_block_bucket_info_aws_secret_key"`
	AwsBlockBucketInfoBucketName   []string `yaml:"aws_block_bucket_info_bucket_name"`

	FirebaseInfoProjectID string `yaml:"firebase_info_project_id"`

	KeyFileGcloudServiceAuthKey   string `yaml:"key_file_gcloud_service_auth_key"`
	KeyFileFirebaseServiceAuthKey string `yaml:"key_file_firebase_service_auth_key"`
	KeyFileEthKeyStore            string `yaml:"key_file_eth_key_store"`
	KeyFileKlayKeyStore           string `yaml:"key_file_klay_key_store"`
	KeyFilePolygonKeyStore        string `yaml:"key_file_polygon_key_store"`

	SmsLibDirectory string        `yaml:"sms_lib_directory"`
	SmsSvcSiteCode  string        `yaml:"sms_svc_site_code"`
	SmsSvcSitePwd   string        `yaml:"sms_svc_site_pwd"`
	SmsSimpleInfo   SmsSimpleInfo `yaml:"sms_simple_info"`

	HlfUseYn        string   `yaml:"hlf_use_yn"`
	HlfEnvrFilePath string   `yaml:"hlf_envr_file_path"`
	HlfChnlNm       []string `yaml:"hlf_chnl_nm"`
	HlfMspOrg       []string `yaml:"hlf_msp_org"`
	HlfMspUsr       []string `yaml:"hlf_msp_usr"`
	HlfCntnPeer     []string `yaml:"hlf_cntn_peer"`

	EthUseYn      string   `yaml:"eth_use_yn"`
	EthServer     []string `yaml:"eth_server"`
	EthOrign      string   `yaml:"eth_orign"`
	KlaytnUseYn   string   `yaml:"klaytn_use_yn"`
	KlaytnServer  []string `yaml:"klaytn_server"`
	PolygonUseYn  string   `yaml:"polygon_use_yn"`
	PolygonServer []string `yaml:"polygon_server"`
	PolygonOrign  string   `yaml:"polygon_orign"`

	AuthConfig AuthConfig `yaml:"auth_config"`

	CartRegIds []string `yaml:"cart_reg_ids"`

	Host string `yaml:"host"`

	PgId      string `yaml:"pg_id"`
	PgPw      string `yaml:"pg_pw"`
	PgUid     string `yaml:"pg_uid"`
	PgBaseUrl string `yaml:"pg_base_url"`
	PgTestYn  string `yaml:"pg_test_yn"`

	KafkaNodes []string `yaml:"kafka_nodes"`

	MafiChatDomain   string `yaml:"mafi_chat_domain"`
	MafiChatProtocol string `yaml:"mafi_chat_protocol"`

	IosAppIapPrivateKey string `yaml:"ios_app_iap_private_key"`
	IosAppKeyId         string `yaml:"ios_app_key_id"`
	IosAppBundleId      string `yaml:"ios_app_bundle_id"`
	IosAppIssuer        string `yaml:"ios_app_issuer"`
	IosAppTestYn        bool   `yaml:"ios_app_test_yn"`

	LogConfig LogConfig `yaml:"log_config"`
}

type Service struct {
	ServiceNetwork     ServiceNetwork     `yaml:"service_network"`
	Rds                Rds                `yaml:"rds"`
	Redis              Redis              `yaml:"redis"`
	SystemLog          SystemLog          `yaml:"system_log"`
	ImageFile          ImageFile          `yaml:"image_file"`
	UploadFile         UploadFile         `yaml:"upload_file"`
	TempFile           TempFile           `yaml:"temp_file"`
	GcloudInfo         GcloudInfo         `yaml:"gcloud_info"`
	AwsBucketInfo      AwsBucketInfo      `yaml:"aws_bucket_info"`
	StreamingSettings  []StreamingSetting `yaml:"streaming_settings"`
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
	MafiChat           MafiChat           `yaml:"mafi_chat"`
	IosAppInfo         IosAppInfo         `yaml:"ios_app_info"`
	LogConfig          LogConfig          `yaml:"log_conf"`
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
	Id      string `yaml:"id"`
	Pw      string `yaml:"pw"`
	Uid     string `yaml:"uid"`
	BaseUrl string `yaml:"base_url"`
	TestYn  string `yaml:"test_yn"`
}

type KafkaInfo struct {
	KafkaNodes []string `yaml:"kafka_nodes"`
}

type MafiChat struct {
	Domain   string `yaml:"domain"`
	Protocol string `yaml:"protocol"`
}

type IosAppInfo struct {
	IapPrivateKey string `yaml:"iap_private_key"`
	KeyId         string `yaml:"key_id"`
	BundleId      string `yaml:"bundle_id"`
	Issuer        string `yaml:"issuer"`
	TestYn        bool   `yaml:"test_yn"`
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

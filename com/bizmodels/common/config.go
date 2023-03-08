package common

// APIConfig : API 서버 환경 설정
type APIConfig struct {
	SystemRunMode string `yaml:"system_run_mode"`
	SystemVersion string `yaml:"system_version"`
	SystemMode    string `yaml:"system_mode"`
	RealService   struct {
		SystemLogFlag      string `yaml:"system_log_flag"`
		SystemLogMode      string `yaml:"system_log_mode"`
		SystemLogPrintMode string `yaml:"system_log_print_mode"`
		ServiceName        string `yaml:"service_name"`
		ServiceNetwork     struct {
			Domain       string `yaml:"domain"`
			TLSServerCrt string `yaml:"tls_server_crt"`
			TLSServerKey string `yaml:"tls_server_key"`
			Port         string `yaml:"port"`
		} `yaml:"service_network"`
		DataBase struct {
			Target string `yaml:"target"`
		} `yaml:"data_base"`
		Redis struct {
			RedisMode      string   `yaml:"redis_mode"`
			ServerIP       []string `yaml:"server_ip"`
			ServerPort     []string `yaml:"server_port"`
			ServerPassword string   `yaml:"server_password"`
		} `yaml:"redis"`
		SystemLog struct {
			LocalDirectory string `yaml:"local_directory"`
		} `yaml:"system_log"`
		ImageFile struct {
			LocalDirectory string `yaml:"local_directory"`
			ImageURL       string `yaml:"image_url"`
		} `yaml:"image_file"`
		UploadFile struct {
			LocalDirectory string `yaml:"local_directory"`
		} `yaml:"upload_file"`
		TempFile struct {
			LocalDirectory string `yaml:"local_directory"`
		} `yaml:"temp_file"`
		GcloudInfo struct {
			ProjectNm            string `yaml:"project_nm"`
			ProjectID            string `yaml:"project_id"`
			StorageFileBucketNm  string `yaml:"storage_file_bucket_nm"`
			StorageFileBucketURL string `yaml:"storage_file_bucket_url"`
			StorageImgBucketNm   string `yaml:"storage_img_bucket_nm"`
			StorageImgBucketURL  string `yaml:"storage_img_bucket_url"`
		} `yaml:"gcloud_info"`
		AwsBucketInfo struct {
			AwsRegion    string   `yaml:"aws_region"`
			AwsAccessKey string   `yaml:"aws_access_key"`
			AwsSecretKey string   `yaml:"aws_secret_key"`
			BucketName   []string `yaml:"bucket_name"`
		} `yaml:"aws_bucket_info"`
		AwsBlockBucketInfo struct {
			AwsRegion    string   `yaml:"aws_region"`
			AwsAccessKey string   `yaml:"aws_access_key"`
			AwsSecretKey string   `yaml:"aws_secret_key"`
			BucketName   []string `yaml:"bucket_name"`
		} `yaml:"aws_block_bucket_info"`
		FirebaseInfo struct {
			ProjectID string `yaml:"project_id"`
		} `yaml:"firebase_info"`
		KeyFile struct {
			GcloudServiceAuthKey   string `yaml:"gcloud_service_auth_key"`
			FirebaseServiceAuthKey string `yaml:"firebase_service_auth_key"`
			EthKeyStore            string `yaml:"eth_keystore"`
			KlayKeystore           string `yaml:"klay_keystore"`
		} `yaml:"key_file"`
		SmsInfo struct {
			SmsLibDirectory string `yaml:"sms_lib_directory"`
			SmsSvcSiteCode  string `yaml:"sms_svc_site_code"`
			SmsSvcSitePwd   string `yaml:"sms_svc_site_pwd"`
		} `yaml:"sms_info"`
		SmsSimpleInfo struct {
			Api string `yaml:"api"`
			Key struct {
				App string `yaml:"app"`
				Mng string `yaml:"mng"`
			} `yaml:"key"`
		} `yaml:"sms_simple_info"`
		Hlf struct {
			HlfUseYn        string   `yaml:"hlf_use_yn"`
			HlfEnvrFilePath string   `yaml:"hlf_config_file_path"`
			ChnlNm          []string `yaml:"channel_name"`
			MspOrg          []string `yaml:"msp_org"`
			MspUsr          []string `yaml:"msp_user"`
			CntnPeer        []string `yaml:"connect_peer"`
		} `yaml:"hlf"`
		Eth struct {
			EthUseYn  string   `yaml:"eth_use_yn"`
			EthServer []string `yaml:"eth_server"`
			EthOrign  string   `yaml:"orign"`
		} `yaml:"eth"`
		Klaytn struct {
			KlaytnUseYn  string   `yaml:"klaytn_use_yn"`
			KlaytnServer []string `yaml:"klaytn_server"`
		} `yaml:"klaytn"`
		AuthConfig   authConfig `yaml:"auth_config"`
		AutoNtryCart struct {
			CartRegIds []string `yaml:"cart_reg_ids"`
		} `yaml:"auto_ntry_cart"`
		PinpointInfo struct {
			Host string `yaml:"host"`
		} `yaml:"pinpoint_info"`
		SecretManagerInfo struct {
			SecretName      string `yaml:"secret_name"`
			SecretAccessKey string `yaml:"secret_access_key"`
			SecretSecretKey string `yaml:"secret_secret_key"`
		} `yaml:"secret_manager_info"`
	} `yaml:"real_service"`
	DevService struct {
		SystemLogFlag      string `yaml:"system_log_flag"`
		SystemLogMode      string `yaml:"system_log_mode"`
		SystemLogPrintMode string `yaml:"system_log_print_mode"`
		ServiceName        string `yaml:"service_name"`
		ServiceNetwork     struct {
			Domain       string `yaml:"domain"`
			TLSServerCrt string `yaml:"tls_server_crt"`
			TLSServerKey string `yaml:"tls_server_key"`
			Port         string `yaml:"port"`
		} `yaml:"service_network"`
		DataBase struct {
			Target string `yaml:"target"`
		} `yaml:"data_base"`
		Redis struct {
			RedisMode      string   `yaml:"redis_mode"`
			ServerIP       []string `yaml:"server_ip"`
			ServerPort     []string `yaml:"server_port"`
			ServerPassword string   `yaml:"server_password"`
		} `yaml:"redis"`
		SystemLog struct {
			LocalDirectory string `yaml:"local_directory"`
		} `yaml:"system_log"`
		ImageFile struct {
			LocalDirectory string `yaml:"local_directory"`
			ImageURL       string `yaml:"image_url"`
		} `yaml:"image_file"`
		UploadFile struct {
			LocalDirectory string `yaml:"local_directory"`
		} `yaml:"upload_file"`
		TempFile struct {
			LocalDirectory string `yaml:"local_directory"`
		} `yaml:"temp_file"`
		GcloudInfo struct {
			ProjectNm            string `yaml:"project_nm"`
			ProjectID            string `yaml:"project_id"`
			StorageFileBucketNm  string `yaml:"storage_file_bucket_nm"`
			StorageFileBucketURL string `yaml:"storage_file_bucket_url"`
			StorageImgBucketNm   string `yaml:"storage_img_bucket_nm"`
			StorageImgBucketURL  string `yaml:"storage_img_bucket_url"`
		} `yaml:"gcloud_info"`
		AwsBucketInfo struct {
			AwsRegion    string   `yaml:"aws_region"`
			AwsAccessKey string   `yaml:"aws_access_key"`
			AwsSecretKey string   `yaml:"aws_secret_key"`
			BucketName   []string `yaml:"bucket_name"`
		} `yaml:"aws_bucket_info"`
		AwsBlockBucketInfo struct {
			AwsRegion    string   `yaml:"aws_region"`
			AwsAccessKey string   `yaml:"aws_access_key"`
			AwsSecretKey string   `yaml:"aws_secret_key"`
			BucketName   []string `yaml:"bucket_name"`
		} `yaml:"aws_block_bucket_info"`
		KeyFile struct {
			GcloudServiceAuthKey   string `yaml:"gcloud_service_auth_key"`
			FirebaseServiceAuthKey string `yaml:"firebase_service_auth_key"`
			EthKeyStore            string `yaml:"eth_keystore"`
			KlayKeystore           string `yaml:"klay_keystore"`
		} `yaml:"key_file"`
		FirebaseInfo struct {
			ProjectID string `yaml:"project_id"`
		} `yaml:"firebase_info"`
		SmsInfo struct {
			SmsLibDirectory string `yaml:"sms_lib_directory"`
			SmsSvcSiteCode  string `yaml:"sms_svc_site_code"`
			SmsSvcSitePwd   string `yaml:"sms_svc_site_pwd"`
		} `yaml:"sms_info"`
		SmsSimpleInfo struct {
			Api string `yaml:"api"`
			Key struct {
				App string `yaml:"app"`
				Mng string `yaml:"mng"`
			} `yaml:"key"`
		} `yaml:"sms_simple_info"`
		Hlf struct {
			HlfUseYn        string   `yaml:"hlf_use_yn"`
			HlfEnvrFilePath string   `yaml:"hlf_config_file_path"`
			ChnlNm          []string `yaml:"channel_name"`
			MspOrg          []string `yaml:"msp_org"`
			MspUsr          []string `yaml:"msp_user"`
			CntnPeer        []string `yaml:"connect_peer"`
		} `yaml:"hlf"`
		Eth struct {
			EthUseYn  string   `yaml:"eth_use_yn"`
			EthServer []string `yaml:"eth_server"`
			EthOrign  string   `yaml:"orign"`
		} `yaml:"eth"`
		Klaytn struct {
			KlaytnUseYn  string   `yaml:"klaytn_use_yn"`
			KlaytnServer []string `yaml:"klaytn_server"`
		} `yaml:"klaytn"`
		AuthConfig   authConfig `yaml:"auth_config"`
		AutoNtryCart struct {
			CartRegIds []string `yaml:"cart_reg_ids"`
		} `yaml:"auto_ntry_cart"`
		PinpointInfo struct {
			Host string `yaml:"host"`
		} `yaml:"pinpoint_info"`
		SecretManagerInfo struct {
			SecretName      string `yaml:"secret_name"`
			SecretAccessKey string `yaml:"secret_access_key"`
			SecretSecretKey string `yaml:"secret_secret_key"`
		} `yaml:"secret_manager_info"`
	} `yaml:"dev_service"`
	LocalService struct {
		SystemLogFlag      string `yaml:"system_log_flag"`
		SystemLogMode      string `yaml:"system_log_mode"`
		SystemLogPrintMode string `yaml:"system_log_print_mode"`
		ServiceName        string `yaml:"service_name"`
		ServiceNetwork     struct {
			Domain       string `yaml:"domain"`
			TLSServerCrt string `yaml:"tls_server_crt"`
			TLSServerKey string `yaml:"tls_server_key"`
			Port         string `yaml:"port"`
		} `yaml:"service_network"`
		DataBase struct {
			Target string `yaml:"target"`
		} `yaml:"data_base"`
		Redis struct {
			RedisMode      string   `yaml:"redis_mode"`
			ServerIP       []string `yaml:"server_ip"`
			ServerPort     []string `yaml:"server_port"`
			ServerPassword string   `yaml:"server_password"`
		} `yaml:"redis"`
		SystemLog struct {
			LocalDirectory string `yaml:"local_directory"`
		} `yaml:"system_log"`
		ImageFile struct {
			LocalDirectory string `yaml:"local_directory"`
			ImageURL       string `yaml:"image_url"`
		} `yaml:"image_file"`
		UploadFile struct {
			LocalDirectory string `yaml:"local_directory"`
		} `yaml:"upload_file"`
		TempFile struct {
			LocalDirectory string `yaml:"local_directory"`
		} `yaml:"temp_file"`
		GcloudInfo struct {
			ProjectNm            string `yaml:"project_nm"`
			ProjectID            string `yaml:"project_id"`
			StorageFileBucketNm  string `yaml:"storage_file_bucket_nm"`
			StorageFileBucketURL string `yaml:"storage_file_bucket_url"`
			StorageImgBucketNm   string `yaml:"storage_img_bucket_nm"`
			StorageImgBucketURL  string `yaml:"storage_img_bucket_url"`
		} `yaml:"gcloud_info"`
		AwsBucketInfo struct {
			AwsRegion    string   `yaml:"aws_region"`
			AwsAccessKey string   `yaml:"aws_access_key"`
			AwsSecretKey string   `yaml:"aws_secret_key"`
			BucketName   []string `yaml:"bucket_name"`
		} `yaml:"aws_bucket_info"`
		AwsBlockBucketInfo struct {
			AwsRegion    string   `yaml:"aws_region"`
			AwsAccessKey string   `yaml:"aws_access_key"`
			AwsSecretKey string   `yaml:"aws_secret_key"`
			BucketName   []string `yaml:"bucket_name"`
		} `yaml:"aws_block_bucket_info"`
		KeyFile struct {
			GcloudServiceAuthKey   string `yaml:"gcloud_service_auth_key"`
			FirebaseServiceAuthKey string `yaml:"firebase_service_auth_key"`
			EthKeyStore            string `yaml:"eth_keystore"`
			KlayKeystore           string `yaml:"klay_keystore"`
		} `yaml:"key_file"`
		FirebaseInfo struct {
			ProjectID string `yaml:"project_id"`
		} `yaml:"firebase_info"`
		SmsInfo struct {
			SmsLibDirectory string `yaml:"sms_lib_directory"`
			SmsSvcSiteCode  string `yaml:"sms_svc_site_code"`
			SmsSvcSitePwd   string `yaml:"sms_svc_site_pwd"`
		} `yaml:"sms_info"`
		SmsSimpleInfo struct {
			Api string `yaml:"api"`
			Key struct {
				App string `yaml:"app"`
				Mng string `yaml:"mng"`
			} `yaml:"key"`
		} `yaml:"sms_simple_info"`
		Hlf struct {
			HlfUseYn        string   `yaml:"hlf_use_yn"`
			HlfEnvrFilePath string   `yaml:"hlf_config_file_path"`
			ChnlNm          []string `yaml:"channel_name"`
			MspOrg          []string `yaml:"msp_org"`
			MspUsr          []string `yaml:"msp_user"`
			CntnPeer        []string `yaml:"connect_peer"`
		} `yaml:"hlf"`
		Eth struct {
			EthUseYn  string   `yaml:"eth_use_yn"`
			EthServer []string `yaml:"eth_server"`
			EthOrign  string   `yaml:"orign"`
		} `yaml:"eth"`
		Klaytn struct {
			KlaytnUseYn  string   `yaml:"klaytn_use_yn"`
			KlaytnServer []string `yaml:"klaytn_server"`
		} `yaml:"klaytn"`
		AuthConfig   authConfig `yaml:"auth_config"`
		AutoNtryCart struct {
			CartRegIds []string `yaml:"cart_reg_ids"`
		} `yaml:"auto_ntry_cart"`
		PinpointInfo struct {
			Host string `yaml:"host"`
		} `yaml:"pinpoint_info"`
		SecretManagerInfo struct {
			SecretName      string `yaml:"secret_name"`
			SecretAccessKey string `yaml:"secret_access_key"`
			SecretSecretKey string `yaml:"secret_secret_key"`
		} `yaml:"secret_manager_info"`
	} `yaml:"local_service"`
}

// SysUseConfig : API 서버 환경 설정
type SysUseConfig struct {
	SystemRunMode                  string
	SystemMode                     string
	SystemLogFlag                  string
	SystemLogMode                  string
	SystemLogPrintMode             string
	ServiceName                    string
	ServiceNetworkDomain           string
	ServiceNetworkTLSServerCrt     string
	ServiceNetworkTLSServerKey     string
	ServiceNetworkPort             string
	DataBaseTarget                 string
	RedisMode                      string
	RedisServerIP                  []string
	RedisServerPort                []string
	RedisServerPassword            string
	SystemLogLocalDirectory        string
	LocalImageFilePath             string
	LocalUploadFilePath            string
	LocalTempFilePath              string
	HTTPImageURL                   string
	GcloudInfoProjectNm            string
	GcloudInfoProjectID            string
	GcloudInfoStorageFileBucketNm  string
	GcloudInfoStorageFileBucketURL string
	GcloudInfoStorageImgBucketNm   string
	GcloudInfoStorageImgBucketURL  string
	AwsBucketInfoAwsRegion         string
	AwsBucketInfoAwsAccessKey      string
	AwsBucketInfoAwsSecretKey      string
	AwsBucketInfoBucketName        []string
	AwsBlockBucketInfoAwsRegion    string
	AwsBlockBucketInfoAwsAccessKey string
	AwsBlockBucketInfoAwsSecretKey string
	AwsBlockBucketInfoBucketName   []string
	FirebaseInfoProjectID          string
	KeyFileGcloudServiceAuthKey    string
	KeyFileFirebaseServiceAuthKey  string
	KeyFileEthKeyStore             string
	KeyFileKlayKeyStore            string
	SmsLibDirectory                string
	SmsSvcSiteCode                 string
	SmsSvcSitePwd                  string
	SmsSimpleInfo                  smsSimpleInfo
	HlfUseYn                       string
	HlfEnvrFilePath                string
	HlfChnlNm                      []string
	HlfMspOrg                      []string
	HlfMspUsr                      []string
	HlfCntnPeer                    []string
	EthUseYn                       string
	EthServer                      []string
	EthOrign                       string
	KlaytnUseYn                    string
	KlaytnServer                   []string
	AuthConfig                     authConfig
	CartRegIds                     []string
	Host                           string
	SecretName                     string
	SecretAccessKey                string
	SecretSecretKey                string
}

// 인증 구성
type authConfig struct {
	SvcURL    string    `yaml:"svc_url"`
	AuthPrvds authPrvds `yaml:"prvds"`
}

// SNS인증 공급자
type authPrvds struct {
	Apple  prvd `yaml:"apple"`
	Google prvd `yaml:"google"`
	Kakao  prvd `yaml:"kakao"`
}

// 각 공급자별 연동정보
type prvd struct {
	Ky       string `yaml:"ky"`
	Secrt    string `yaml:"secrt"`
	RdrtPath string `yaml:"rdrt_path"`
	Tid      string `yaml:"tid"`     //apple team id (=apple id prefix, appId)
	BidApp   string `yaml:"bid_app"` //apple app bundle id (=client_id)
	BidWeb   string `yaml:"bid_web"` //apple web bundle id (=client_id)
}

// sms simple info
type smsSimpleInfo struct {
	Api string `yaml:"api"`
	Key key
}

// sms keys
type key struct {
	App string `yaml:"app"`
	Mng string `yaml:"mng"`
}

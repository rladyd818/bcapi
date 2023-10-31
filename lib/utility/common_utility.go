package utility

import (
	"bytes"
	"crypto/sha512"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"github.com/gin-gonic/gin"

	"github.com/gochain/gochain/v3/common/hexutil"
	logrus "github.com/sirupsen/logrus"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"github.com/hako/durafmt"
)

// 환경설정
const charset = "abcdefghijklmnopqrstuvwxyz" + "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const numberset = "0123456789"

// var useConfig bmlcommon.SysUseConfig
// var isLoadedConfig bool
var seededRand *rand.Rand = rand.New(rand.NewSource(time.Now().UnixNano()))

// 패키지 로드시 초기화
func init() {
	// 개발/운영모드 환경설정 가져오기
	//useConfig = GetConfig()
}

// MakeFileLogName :
func MakeFileLogName(pLogType string) string {
	var byteBuff bytes.Buffer
	var retVal string = ""
	curTime := GetCurTime("20060102") //2006_01_21_15_04_05

	switch pLogType {
	case "SYS_LOG":
		byteBuff.WriteString("log")
		byteBuff.WriteString(curTime)
		retVal = byteBuff.String()
		byteBuff.Reset()
	case "ERR_LOG":
		byteBuff.WriteString("err")
		byteBuff.WriteString(curTime)
		retVal = byteBuff.String()
		byteBuff.Reset()
	case "API_LOG":
		byteBuff.WriteString("api")
		byteBuff.WriteString(curTime)
		retVal = byteBuff.String()
		byteBuff.Reset()
	default:
	}
	return retVal
}

// MakeFileLogPathName :
func MakeFileLogPathName(pLogType string, pLogPath string, pLogFileName string) string {
	var byteBuff bytes.Buffer
	var retVal string = ""
	switch pLogType {
	case "SYS_LOG":
		byteBuff.WriteString(pLogPath)
		byteBuff.WriteString("/")
		byteBuff.WriteString(pLogFileName)
		retVal = byteBuff.String()
		byteBuff.Reset()
	case "ERR_LOG":
		byteBuff.WriteString(pLogPath)
		byteBuff.WriteString("/")
		byteBuff.WriteString(pLogFileName)
		retVal = byteBuff.String()
		byteBuff.Reset()
	case "API_LOG":
		byteBuff.WriteString(pLogPath)
		byteBuff.WriteString("/")
		byteBuff.WriteString(pLogFileName)
		retVal = byteBuff.String()
		byteBuff.Reset()
	default:
	}
	return retVal
}

//// GetConfig :
//func GetConfig() bmlcommon.SysUseConfig {
//
//	// 최초 한번만 로드. 이미 로드 상태이면 useConfig 반환
//	if isLoadedConfig {
//		return useConfig
//	}
//
//	//var useConfig bmlcommon.SysUseConfig
//	var config bmlcommon.APIConfig
//	yamlFilePath, _ := filepath.Abs("./config.yml")
//	yamlFile, err := os.ReadFile(yamlFilePath)
//	if err != nil {
//		fmt.Println(err)
//		panic(err)
//	}
//
//	err = yaml.Unmarshal(yamlFile, &config)
//	if err != nil {
//		panic(err)
//	}
//
//	PrintLog(nil, bcncommon.SystemLogInfo, "GetConfig() > os.Args[0:1]", os.Args[0])
//	if len(os.Args) > 1 {
//		config.SystemRunMode = GetOSArgInfo(1)
//		PrintLog(nil, bcncommon.SystemLogInfo, "GetConfig() > os.Args[1:2]", os.Args[1])
//	}
//
//	if len(os.Args) > 2 {
//		config.SystemMode = GetOSArgInfo(2)
//		PrintLog(nil, bcncommon.SystemLogInfo, "GetConfig() > os.Args[2:3]", os.Args[2])
//	}
//
//	useConfig.SystemRunMode = config.SystemRunMode
//	useConfig.SystemMode = config.SystemMode
//
//	PrintLog(nil, bcncommon.SystemLogInfo, "GetConfig() >config.SystemRunMode", config.SystemRunMode)
//	PrintLog(nil, bcncommon.SystemLogInfo, "GetConfig() >config.SystemMode", config.SystemMode)
//
//	// 시스템 모드 별 설정
//	switch config.SystemMode {
//	case bcncommon.SystemModeReal:
//		useConfig.SystemLogFlag = config.RealService.SystemLogFlag
//		useConfig.SystemLogMode = config.RealService.SystemLogMode
//		useConfig.SystemLogPrintMode = config.RealService.SystemLogPrintMode
//		useConfig.DataBaseTarget = config.RealService.DataBase.Target
//		useConfig.RedisMode = config.RealService.Redis.RedisMode
//		useConfig.RedisServerIP = config.RealService.Redis.ServerIP
//		useConfig.RedisServerPort = config.RealService.Redis.ServerPort
//		useConfig.RedisServerPassword = config.RealService.Redis.ServerPassword
//
//		useConfig.LocalImageFilePath = config.RealService.ImageFile.LocalDirectory
//		useConfig.LocalUploadFilePath = config.RealService.UploadFile.LocalDirectory
//		useConfig.LocalTempFilePath = config.RealService.TempFile.LocalDirectory
//		useConfig.HTTPImageURL = config.RealService.ImageFile.ImageURL
//
//		useConfig.GcloudInfoProjectNm = config.RealService.GcloudInfo.ProjectNm
//		useConfig.GcloudInfoProjectID = config.RealService.GcloudInfo.ProjectID
//		useConfig.GcloudInfoStorageFileBucketNm = config.RealService.GcloudInfo.StorageFileBucketNm
//		useConfig.GcloudInfoStorageFileBucketURL = config.RealService.GcloudInfo.StorageFileBucketURL
//		useConfig.GcloudInfoStorageImgBucketNm = config.RealService.GcloudInfo.StorageImgBucketNm
//		useConfig.GcloudInfoStorageImgBucketURL = config.RealService.GcloudInfo.StorageImgBucketURL
//
//		useConfig.AwsBucketInfoAwsAccessKey = config.RealService.AwsBucketInfo.AwsAccessKey
//		useConfig.AwsBucketInfoAwsRegion = config.RealService.AwsBucketInfo.AwsRegion
//		useConfig.AwsBucketInfoAwsSecretKey = config.RealService.AwsBucketInfo.AwsSecretKey
//		useConfig.AwsBucketInfoBucketName = config.RealService.AwsBucketInfo.BucketName
//
//		useConfig.AwsBlockBucketInfoAwsAccessKey = config.RealService.AwsBlockBucketInfo.AwsAccessKey
//		useConfig.AwsBlockBucketInfoAwsRegion = config.RealService.AwsBlockBucketInfo.AwsRegion
//		useConfig.AwsBlockBucketInfoAwsSecretKey = config.RealService.AwsBlockBucketInfo.AwsSecretKey
//		useConfig.AwsBlockBucketInfoBucketName = config.RealService.AwsBlockBucketInfo.BucketName
//
//		useConfig.FirebaseInfoProjectID = config.RealService.FirebaseInfo.ProjectID
//
//		useConfig.KeyFileGcloudServiceAuthKey = config.RealService.KeyFile.GcloudServiceAuthKey
//		useConfig.KeyFileFirebaseServiceAuthKey = config.RealService.KeyFile.FirebaseServiceAuthKey
//		useConfig.KeyFileEthKeyStore = config.RealService.KeyFile.EthKeyStore
//		useConfig.KeyFileKlayKeyStore = config.RealService.KeyFile.KlayKeystore
//		useConfig.SmsLibDirectory = config.RealService.SmsInfo.SmsLibDirectory
//		useConfig.SmsSvcSiteCode = config.RealService.SmsInfo.SmsSvcSiteCode
//		useConfig.SmsSvcSitePwd = config.RealService.SmsInfo.SmsSvcSitePwd
//		useConfig.SmsSimpleInfo.Api = config.RealService.SmsSimpleInfo.Api
//		useConfig.SmsSimpleInfo.Key.App = config.RealService.SmsSimpleInfo.Key.App
//		useConfig.SmsSimpleInfo.Key.Mng = config.RealService.SmsSimpleInfo.Key.Mng
//
//		useConfig.HlfUseYn = config.RealService.Hlf.HlfUseYn
//		useConfig.HlfEnvrFilePath = config.RealService.Hlf.HlfEnvrFilePath
//		useConfig.HlfChnlNm = config.RealService.Hlf.ChnlNm
//		useConfig.HlfMspOrg = config.RealService.Hlf.MspOrg
//		useConfig.HlfMspUsr = config.RealService.Hlf.MspUsr
//		useConfig.HlfCntnPeer = config.RealService.Hlf.CntnPeer
//
//		useConfig.EthUseYn = config.RealService.Eth.EthUseYn
//		useConfig.EthServer = config.RealService.Eth.EthServer
//		useConfig.EthOrign = config.RealService.Eth.EthOrign
//		useConfig.KlaytnUseYn = config.RealService.Klaytn.KlaytnUseYn
//		useConfig.KlaytnServer = config.RealService.Klaytn.KlaytnServer
//
//		useConfig.AuthConfig.SvcURL = config.RealService.AuthConfig.SvcURL
//		useConfig.AuthConfig.AuthPrvds.Kakao.Ky = config.RealService.AuthConfig.AuthPrvds.Kakao.Ky
//		useConfig.AuthConfig.AuthPrvds.Kakao.Secrt = config.RealService.AuthConfig.AuthPrvds.Kakao.Secrt
//		useConfig.AuthConfig.AuthPrvds.Kakao.RdrtPath = config.RealService.AuthConfig.AuthPrvds.Kakao.RdrtPath
//		useConfig.AuthConfig.AuthPrvds.Google.Ky = config.RealService.AuthConfig.AuthPrvds.Google.Ky
//		useConfig.AuthConfig.AuthPrvds.Google.Secrt = config.RealService.AuthConfig.AuthPrvds.Google.Secrt
//		useConfig.AuthConfig.AuthPrvds.Google.RdrtPath = config.RealService.AuthConfig.AuthPrvds.Google.RdrtPath
//		useConfig.AuthConfig.AuthPrvds.Apple.Ky = config.RealService.AuthConfig.AuthPrvds.Apple.Ky
//		useConfig.AuthConfig.AuthPrvds.Apple.Secrt = config.RealService.AuthConfig.AuthPrvds.Apple.Secrt
//		useConfig.AuthConfig.AuthPrvds.Apple.RdrtPath = config.RealService.AuthConfig.AuthPrvds.Apple.RdrtPath
//		useConfig.AuthConfig.AuthPrvds.Apple.Tid = config.RealService.AuthConfig.AuthPrvds.Apple.Tid
//		useConfig.AuthConfig.AuthPrvds.Apple.BidApp = config.RealService.AuthConfig.AuthPrvds.Apple.BidApp
//		useConfig.AuthConfig.AuthPrvds.Apple.BidWeb = config.RealService.AuthConfig.AuthPrvds.Apple.BidWeb
//
//		useConfig.CartRegIds = config.RealService.AutoNtryCart.CartRegIds
//
//		useConfig.Host = config.RealService.PinpointInfo.Host
//
//		useConfig.SecretName = config.RealService.SecretManagerInfo.SecretName
//		useConfig.SecretAccessKey = config.RealService.SecretManagerInfo.SecretAccessKey
//		useConfig.SecretSecretKey = config.RealService.SecretManagerInfo.SecretSecretKey
//	case bcncommon.SystemModeDev:
//		useConfig.SystemLogFlag = config.DevService.SystemLogFlag
//		useConfig.SystemLogMode = config.DevService.SystemLogMode
//		useConfig.SystemLogPrintMode = config.DevService.SystemLogPrintMode
//		useConfig.DataBaseTarget = config.DevService.DataBase.Target
//		useConfig.RedisMode = config.DevService.Redis.RedisMode
//		useConfig.RedisServerIP = config.DevService.Redis.ServerIP
//		useConfig.RedisServerPort = config.DevService.Redis.ServerPort
//		useConfig.RedisServerPassword = config.DevService.Redis.ServerPassword
//
//		useConfig.LocalImageFilePath = config.DevService.ImageFile.LocalDirectory
//		useConfig.LocalUploadFilePath = config.DevService.UploadFile.LocalDirectory
//		useConfig.LocalTempFilePath = config.DevService.TempFile.LocalDirectory
//		useConfig.HTTPImageURL = config.DevService.ImageFile.ImageURL
//
//		useConfig.GcloudInfoProjectNm = config.DevService.GcloudInfo.ProjectNm
//		useConfig.GcloudInfoProjectID = config.DevService.GcloudInfo.ProjectID
//		useConfig.GcloudInfoStorageFileBucketNm = config.DevService.GcloudInfo.StorageFileBucketNm
//		useConfig.GcloudInfoStorageFileBucketURL = config.DevService.GcloudInfo.StorageFileBucketURL
//		useConfig.GcloudInfoStorageImgBucketNm = config.DevService.GcloudInfo.StorageImgBucketNm
//		useConfig.GcloudInfoStorageImgBucketURL = config.DevService.GcloudInfo.StorageImgBucketURL
//
//		useConfig.AwsBucketInfoAwsAccessKey = config.DevService.AwsBucketInfo.AwsAccessKey
//		useConfig.AwsBucketInfoAwsRegion = config.DevService.AwsBucketInfo.AwsRegion
//		useConfig.AwsBucketInfoAwsSecretKey = config.DevService.AwsBucketInfo.AwsSecretKey
//		useConfig.AwsBucketInfoBucketName = config.DevService.AwsBucketInfo.BucketName
//
//		useConfig.AwsBlockBucketInfoAwsAccessKey = config.DevService.AwsBlockBucketInfo.AwsAccessKey
//		useConfig.AwsBlockBucketInfoAwsRegion = config.DevService.AwsBlockBucketInfo.AwsRegion
//		useConfig.AwsBlockBucketInfoAwsSecretKey = config.DevService.AwsBlockBucketInfo.AwsSecretKey
//		useConfig.AwsBlockBucketInfoBucketName = config.DevService.AwsBlockBucketInfo.BucketName
//
//		useConfig.FirebaseInfoProjectID = config.DevService.FirebaseInfo.ProjectID
//
//		useConfig.KeyFileGcloudServiceAuthKey = config.DevService.KeyFile.GcloudServiceAuthKey
//		useConfig.KeyFileFirebaseServiceAuthKey = config.DevService.KeyFile.FirebaseServiceAuthKey
//		useConfig.KeyFileEthKeyStore = config.DevService.KeyFile.EthKeyStore
//		useConfig.KeyFileKlayKeyStore = config.DevService.KeyFile.KlayKeystore
//		useConfig.SmsLibDirectory = config.DevService.SmsInfo.SmsLibDirectory
//		useConfig.SmsSvcSiteCode = config.DevService.SmsInfo.SmsSvcSiteCode
//		useConfig.SmsSvcSitePwd = config.DevService.SmsInfo.SmsSvcSitePwd
//		useConfig.SmsSimpleInfo.Api = config.DevService.SmsSimpleInfo.Api
//		useConfig.SmsSimpleInfo.Key.App = config.DevService.SmsSimpleInfo.Key.App
//		useConfig.SmsSimpleInfo.Key.Mng = config.DevService.SmsSimpleInfo.Key.Mng
//
//		useConfig.HlfUseYn = config.DevService.Hlf.HlfUseYn
//		useConfig.HlfEnvrFilePath = config.DevService.Hlf.HlfEnvrFilePath
//		useConfig.HlfChnlNm = config.DevService.Hlf.ChnlNm
//		useConfig.HlfMspOrg = config.DevService.Hlf.MspOrg
//		useConfig.HlfMspUsr = config.DevService.Hlf.MspUsr
//		useConfig.HlfCntnPeer = config.DevService.Hlf.CntnPeer
//
//		useConfig.EthUseYn = config.DevService.Eth.EthUseYn
//		useConfig.EthServer = config.DevService.Eth.EthServer
//		useConfig.EthOrign = config.DevService.Eth.EthOrign
//		useConfig.KlaytnUseYn = config.DevService.Klaytn.KlaytnUseYn
//		useConfig.KlaytnServer = config.DevService.Klaytn.KlaytnServer
//
//		useConfig.AuthConfig.SvcURL = config.DevService.AuthConfig.SvcURL
//		useConfig.AuthConfig.AuthPrvds.Kakao.Ky = config.DevService.AuthConfig.AuthPrvds.Kakao.Ky
//		useConfig.AuthConfig.AuthPrvds.Kakao.Secrt = config.DevService.AuthConfig.AuthPrvds.Kakao.Secrt
//		useConfig.AuthConfig.AuthPrvds.Kakao.RdrtPath = config.DevService.AuthConfig.AuthPrvds.Kakao.RdrtPath
//		useConfig.AuthConfig.AuthPrvds.Google.Ky = config.DevService.AuthConfig.AuthPrvds.Google.Ky
//		useConfig.AuthConfig.AuthPrvds.Google.Secrt = config.DevService.AuthConfig.AuthPrvds.Google.Secrt
//		useConfig.AuthConfig.AuthPrvds.Google.RdrtPath = config.DevService.AuthConfig.AuthPrvds.Google.RdrtPath
//		useConfig.AuthConfig.AuthPrvds.Apple.Ky = config.DevService.AuthConfig.AuthPrvds.Apple.Ky
//		useConfig.AuthConfig.AuthPrvds.Apple.Secrt = config.DevService.AuthConfig.AuthPrvds.Apple.Secrt
//		useConfig.AuthConfig.AuthPrvds.Apple.RdrtPath = config.DevService.AuthConfig.AuthPrvds.Apple.RdrtPath
//		useConfig.AuthConfig.AuthPrvds.Apple.Tid = config.DevService.AuthConfig.AuthPrvds.Apple.Tid
//		useConfig.AuthConfig.AuthPrvds.Apple.BidApp = config.DevService.AuthConfig.AuthPrvds.Apple.BidApp
//		useConfig.AuthConfig.AuthPrvds.Apple.BidWeb = config.DevService.AuthConfig.AuthPrvds.Apple.BidWeb
//
//		useConfig.CartRegIds = config.DevService.AutoNtryCart.CartRegIds
//
//		useConfig.Host = config.DevService.PinpointInfo.Host
//
//		useConfig.SecretName = config.DevService.SecretManagerInfo.SecretName
//		useConfig.SecretAccessKey = config.DevService.SecretManagerInfo.SecretAccessKey
//		useConfig.SecretSecretKey = config.DevService.SecretManagerInfo.SecretSecretKey
//
//	case bcncommon.SystemModeLocal:
//		useConfig.SystemLogFlag = config.LocalService.SystemLogFlag
//		useConfig.SystemLogMode = config.LocalService.SystemLogMode
//		useConfig.SystemLogPrintMode = config.LocalService.SystemLogPrintMode
//		useConfig.DataBaseTarget = config.LocalService.DataBase.Target
//		useConfig.RedisMode = config.LocalService.Redis.RedisMode
//		useConfig.RedisServerIP = config.LocalService.Redis.ServerIP
//		useConfig.RedisServerPort = config.LocalService.Redis.ServerPort
//		useConfig.RedisServerPassword = config.LocalService.Redis.ServerPassword
//
//		useConfig.LocalImageFilePath = config.LocalService.ImageFile.LocalDirectory
//		useConfig.LocalUploadFilePath = config.LocalService.UploadFile.LocalDirectory
//		useConfig.LocalTempFilePath = config.LocalService.TempFile.LocalDirectory
//		useConfig.HTTPImageURL = config.LocalService.ImageFile.ImageURL
//
//		useConfig.GcloudInfoProjectNm = config.LocalService.GcloudInfo.ProjectNm
//		useConfig.GcloudInfoProjectID = config.LocalService.GcloudInfo.ProjectID
//		useConfig.GcloudInfoStorageFileBucketNm = config.LocalService.GcloudInfo.StorageFileBucketNm
//		useConfig.GcloudInfoStorageFileBucketURL = config.LocalService.GcloudInfo.StorageFileBucketURL
//		useConfig.GcloudInfoStorageImgBucketNm = config.LocalService.GcloudInfo.StorageImgBucketNm
//		useConfig.GcloudInfoStorageImgBucketURL = config.LocalService.GcloudInfo.StorageImgBucketURL
//
//		useConfig.AwsBucketInfoAwsAccessKey = config.LocalService.AwsBucketInfo.AwsAccessKey
//		useConfig.AwsBucketInfoAwsRegion = config.LocalService.AwsBucketInfo.AwsRegion
//		useConfig.AwsBucketInfoAwsSecretKey = config.LocalService.AwsBucketInfo.AwsSecretKey
//		useConfig.AwsBucketInfoBucketName = config.LocalService.AwsBucketInfo.BucketName
//
//		useConfig.AwsBlockBucketInfoAwsAccessKey = config.LocalService.AwsBlockBucketInfo.AwsAccessKey
//		useConfig.AwsBlockBucketInfoAwsRegion = config.LocalService.AwsBlockBucketInfo.AwsRegion
//		useConfig.AwsBlockBucketInfoAwsSecretKey = config.LocalService.AwsBlockBucketInfo.AwsSecretKey
//		useConfig.AwsBlockBucketInfoBucketName = config.LocalService.AwsBlockBucketInfo.BucketName
//
//		useConfig.FirebaseInfoProjectID = config.LocalService.FirebaseInfo.ProjectID
//
//		useConfig.KeyFileGcloudServiceAuthKey = config.LocalService.KeyFile.GcloudServiceAuthKey
//		useConfig.KeyFileFirebaseServiceAuthKey = config.LocalService.KeyFile.FirebaseServiceAuthKey
//		useConfig.KeyFileEthKeyStore = config.LocalService.KeyFile.EthKeyStore
//		useConfig.KeyFileKlayKeyStore = config.LocalService.KeyFile.KlayKeystore
//		useConfig.SmsLibDirectory = config.LocalService.SmsInfo.SmsLibDirectory
//		useConfig.SmsSvcSiteCode = config.LocalService.SmsInfo.SmsSvcSiteCode
//		useConfig.SmsSvcSitePwd = config.LocalService.SmsInfo.SmsSvcSitePwd
//		useConfig.SmsSimpleInfo.Api = config.LocalService.SmsSimpleInfo.Api
//		useConfig.SmsSimpleInfo.Key.App = config.LocalService.SmsSimpleInfo.Key.App
//		useConfig.SmsSimpleInfo.Key.Mng = config.LocalService.SmsSimpleInfo.Key.Mng
//
//		useConfig.HlfUseYn = config.LocalService.Hlf.HlfUseYn
//		useConfig.HlfEnvrFilePath = config.LocalService.Hlf.HlfEnvrFilePath
//		useConfig.HlfChnlNm = config.LocalService.Hlf.ChnlNm
//		useConfig.HlfMspOrg = config.LocalService.Hlf.MspOrg
//		useConfig.HlfMspUsr = config.LocalService.Hlf.MspUsr
//		useConfig.HlfCntnPeer = config.LocalService.Hlf.CntnPeer
//
//		useConfig.EthUseYn = config.LocalService.Eth.EthUseYn
//		useConfig.EthServer = config.LocalService.Eth.EthServer
//		useConfig.EthOrign = config.LocalService.Eth.EthOrign
//		useConfig.KlaytnUseYn = config.LocalService.Klaytn.KlaytnUseYn
//		useConfig.KlaytnServer = config.LocalService.Klaytn.KlaytnServer
//
//		useConfig.AuthConfig.SvcURL = config.LocalService.AuthConfig.SvcURL
//		useConfig.AuthConfig.AuthPrvds.Kakao.Ky = config.LocalService.AuthConfig.AuthPrvds.Kakao.Ky
//		useConfig.AuthConfig.AuthPrvds.Kakao.Secrt = config.LocalService.AuthConfig.AuthPrvds.Kakao.Secrt
//		useConfig.AuthConfig.AuthPrvds.Kakao.RdrtPath = config.LocalService.AuthConfig.AuthPrvds.Kakao.RdrtPath
//		useConfig.AuthConfig.AuthPrvds.Google.Ky = config.LocalService.AuthConfig.AuthPrvds.Google.Ky
//		useConfig.AuthConfig.AuthPrvds.Google.Secrt = config.LocalService.AuthConfig.AuthPrvds.Google.Secrt
//		useConfig.AuthConfig.AuthPrvds.Google.RdrtPath = config.LocalService.AuthConfig.AuthPrvds.Google.RdrtPath
//		useConfig.AuthConfig.AuthPrvds.Apple.Ky = config.LocalService.AuthConfig.AuthPrvds.Apple.Ky
//		useConfig.AuthConfig.AuthPrvds.Apple.Secrt = config.LocalService.AuthConfig.AuthPrvds.Apple.Secrt
//		useConfig.AuthConfig.AuthPrvds.Apple.RdrtPath = config.LocalService.AuthConfig.AuthPrvds.Apple.RdrtPath
//		useConfig.AuthConfig.AuthPrvds.Apple.Tid = config.LocalService.AuthConfig.AuthPrvds.Apple.Tid
//		useConfig.AuthConfig.AuthPrvds.Apple.BidApp = config.LocalService.AuthConfig.AuthPrvds.Apple.BidApp
//		useConfig.AuthConfig.AuthPrvds.Apple.BidWeb = config.LocalService.AuthConfig.AuthPrvds.Apple.BidWeb
//
//		useConfig.CartRegIds = config.LocalService.AutoNtryCart.CartRegIds
//
//		useConfig.Host = config.LocalService.PinpointInfo.Host
//
//		useConfig.SecretName = config.LocalService.SecretManagerInfo.SecretName
//		useConfig.SecretAccessKey = config.LocalService.SecretManagerInfo.SecretAccessKey
//		useConfig.SecretSecretKey = config.LocalService.SecretManagerInfo.SecretSecretKey
//	default:
//	}
//
//	isLoadedConfig = true
//
//	return useConfig
//}

func GetTail(str string, div string) string {
	if str == "" {
		return ""
	}
	funcStrs := strings.Split(str, div)
	return funcStrs[len(funcStrs)-1]
}

// SprintfLog example:
// SprintfLog(bcncommon.SystemLogDebug, "회원등록아이디 = %s, 회원등록번호 = %s", mmbInfo.MmbRegId, mmbInfo.MmbNo)
func SprintfLog(pLogMode bcncommon.SystemLogMode, format string, a ...any) {
	PrintLog(nil, pLogMode, format, a...)
	s := fmt.Sprintln(a...)
	_, err := io.WriteString(os.Stdout, s)
	if err != nil {
		fmt.Println("err WriteString failed")
	}
}

// ReSetConfigInfo :
func ReSetConfigInfo(pConfig *bmlcommon.APIConfig) *bmlcommon.APIConfig {
	if len(GetOSArgInfo(1)) > 0 {
		pConfig.SystemRunMode = GetOSArgInfo(1)
	}

	if len(GetOSArgInfo(2)) > 0 {
		pConfig.SystemMode = GetOSArgInfo(2)
	}

	return pConfig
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

// InfoLog :
func InfoLog(args ...interface{}) {
	logrus.Info(args...)
}

// DebugLog :
func DebugLog(args ...interface{}) {
	logrus.Debug(args...)
}

// TraceLog :
func TraceLog(args ...interface{}) {
	logrus.Trace(args...)
}

// WarnLog :
func WarnLog(args ...interface{}) {
	logrus.Warn(args...)
}

// ErrorLog :
func ErrorLog(args ...interface{}) {
	logrus.Error(args...)
}

// BytesToString :
func BytesToString(b []byte) string {
	bh := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	sh := reflect.StringHeader{bh.Data, bh.Len}
	return *(*string)(unsafe.Pointer(&sh))
}

// MakeResultDetailInfo : API 회신
func MakeResultDetailInfo(pResultDivCd string, pResultCd string, pResultMessage string) bmlcommon.ComResultDetailInfo {
	var resultDeatilinfo bmlcommon.ComResultDetailInfo
	resultDeatilinfo = bmlcommon.ComResultDetailInfo{
		ResultDivCD:   pResultDivCd,
		ResultCD:      pResultCd,
		ResultMessage: pResultMessage,
	}
	return resultDeatilinfo
}

// GetSrvrTime: 서버시각 가져오기
// @Summary
// @Description
func GetSrvrTime(db *gorm.DB) (time.Time, string) {
	type dummy struct {
		SrvrTime time.Time `json:"-" gorm:"column:srvr_time"`
	}

	var reDb dummy
	var errMessage string = ""

	//row := db.Select("NOW() srvr_time").Table("dummy")
	// dummy 테이블로 인식되는 오류로 아래와 같이 수정함.
	row := db.Raw("select now() srvr_time")

	if err := row.Take(&reDb).Error; err != nil {
		PrintLog(nil, bcncommon.SystemLogInfo, "Error", err.Error())
		errMessage = err.Error()
	}

	return reDb.SrvrTime, errMessage
}

// CompareDates 두 시간을 비교하여 이전, 이후, 같음을 각각 -1, 1, 0 으로 반환
func CompareDates(date1, date2 time.Time) int {
	if date1.Before(date2) {
		return -1 // date1이 date2보다 이전
	} else if date1.After(date2) {
		return 1 // date1이 date2보다 이후
	}
	return 0 // date1과 date2가 같음
}

// GetMemScrtNoCre : 회원 보안번호 생성
// @Summary
// @Description
func GetMemScrtNoCre(db *gorm.DB, pNoLength int) (bool, string, string, string) {

	// db sequence 조회

	// 랜덤 문자/숫자 생성 : pNoLength - db sequence length

	// db sequence 랜덤 결합

	// db 중복 체크

	return true, "", "", MakeBizID("M", pNoLength)
}

// GetDbTimeTerm : 날짜와 날짜사이 차이 계산
// @Summary
// @Description
func GetDbTimeTerm(db *gorm.DB, pStrDateTime string, pEndDateTime string) (bmlcommon.DbTimeTerm, bool) {

	var (
		dbTimeTerm bmlcommon.DbTimeTerm
	)

	d := db.Select(`
	TIMESTAMPDIFF(SECOND, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_second,
	TIMESTAMPDIFF(MINUTE, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_minute,
	TIMESTAMPDIFF(HOUR, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_hour,
	TIMESTAMPDIFF(DAY, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_day,
	TIMESTAMPDIFF(WEEK, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_week,
	TIMESTAMPDIFF(MONTH, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_month,
	TIMESTAMPDIFF(QUARTER, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_quarter,
	TIMESTAMPDIFF(YEAR, '` + pStrDateTime + `', '` + pEndDateTime + `') AS term_year
	`)
	d = d.Table("dummy")
	if err := d.First(&dbTimeTerm).Error; err != nil {
		return dbTimeTerm, false
	}

	return dbTimeTerm, true
}

// MakeID :
func MakeID(pDivCd string) string {
	var byteBuff bytes.Buffer
	byteBuff.WriteString(pDivCd)
	byteBuff.WriteString(GetCurTime("20060102150405"))
	byteBuff.WriteString(RandomString(2, 5))
	retVal := byteBuff.String()
	return retVal
}

// CurDBtimeNumber :
func CurDBtimeNumber() string {
	var byteBuff bytes.Buffer
	byteBuff.WriteString(GetCurTime("20060102150405"))
	retVal := byteBuff.String()
	return retVal
}

// RandomString :
func RandomString(pDiv int, pLength int) string {
	var refChar string = ""

	switch pDiv {
	case 1:
		refChar = "0123456789"
	case 2:
		refChar = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	default:
		refChar = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	}

	var letters = []rune(refChar)

	retVal := make([]rune, pLength)
	for i := range retVal {
		retVal[i] = letters[rand.Intn(len(letters))]
	}

	PrintLog(nil, bcncommon.SystemLogInfo, "retVal", string(retVal))

	return string(retVal)
}

// CustumRandomString :
func CustumRandomString(pRendomChar string, pLength int) string {

	var letters = []rune(pRendomChar)

	retVal := make([]rune, pLength)
	for i := range retVal {
		retVal[i] = letters[rand.Intn(len(letters))]
	}

	return string(retVal)
}

// StringWithCharset :
func StringWithCharset(length int, charset string) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

// MakeStrRandom :
func MakeStrRandom(length int) string {
	return StringWithCharset(length, charset)
}

// NumberSet :
func NumberSet(length int, numberset string) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = numberset[seededRand.Intn(len(numberset))]
	}
	return string(b)
}

// MakeNumRandom :
func MakeNumRandom(length int) string {
	return NumberSet(length, numberset)
}

func stripSpaces(str string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			// if the character is a space, drop it
			return -1
		}
		// else keep it in the string
		return r
	}, str)
}

func stripChars(str, chr string) string {
	return strings.Map(func(r rune) rune {
		if strings.IndexRune(chr, r) < 0 {
			return r
		}
		return -1
	}, str)
}

func SpaceMap(str string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, str)
}

func SpaceFieldsJoin(str string) string {
	return strings.Join(strings.Fields(str), "")
}

func SpaceStringsBuilder(str string) string {
	var b strings.Builder
	b.Grow(len(str))
	for _, ch := range str {
		if !unicode.IsSpace(ch) {
			b.WriteRune(ch)
		}
	}
	return b.String()
}

// KornAmtTrnf : 금액을 한글금액 단위로 변환
func KornAmtTrnf(pAmt string) (string, string) {
	var (
		shortAmt  string
		kornAmtNm string
	)

	switch len(pAmt) {
	case 1:
		shortAmt = pAmt //1
		kornAmtNm = "원"
	case 2:
		shortAmt = pAmt //10
		kornAmtNm = "원"
	case 3:
		shortAmt = pAmt[:1] //100
		kornAmtNm = "원"
	case 4:
		shortAmt = pAmt[:1] //1,000
		kornAmtNm = "원"
	case 5:
		shortAmt = pAmt[:1] //10,000
		kornAmtNm = "만원"
	case 6:
		shortAmt = pAmt[:2] //100,000
		kornAmtNm = "만원"
	case 7:
		shortAmt = pAmt[:3] //1,000,000
		kornAmtNm = "만원"
	case 8:
		shortAmt = pAmt[:4] //10,000,000
		kornAmtNm = "만원"
	case 9:
		amt, _ := strconv.Atoi(pAmt[1:2])
		if amt > 0 {
			shortAmt = pAmt[:1] + "억" + pAmt[1:2] //10,000,000
			kornAmtNm = "천만원"
		} else {
			shortAmt = pAmt[:1] //10,000,000
			kornAmtNm = "억원"
		}
	case 10:
		shortAmt = pAmt[:2] //1,000,000,000
		kornAmtNm = "억원"
	default:
	}

	runStr := []rune(kornAmtNm)

	return shortAmt, string(runStr)
}

func PackArgs(paras []string) [][]byte {
	var args [][]byte
	for _, k := range paras {
		args = append(args, []byte(k))
	}
	return args
}

func PackByteArgs(paras [][]byte) [][]byte {
	var args [][]byte
	for _, k := range paras {
		args = append(args, k)
	}
	return args
}

// MakeHResultInfo : 기본 응답
func MakeHResultInfo(errCd string, errMsg string) gin.H {
	return gin.H{bcncommon.CommonResulInfo: MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg)}
}

// MakeHResultCustomInfo : 기본 응답에서 성공구분코드를 커스텀
func MakeHResultCustomInfo(resultDv bcncommon.CommonResultType, errCd string, errMsg string) gin.H {
	return gin.H{bcncommon.CommonResulInfo: MakeResultDetailInfo(string(resultDv), errCd, errMsg)}
}

// MakeHashForSignup target string to hash with member reg id
func MakeHashForSignup(mmbRegId string, target string) string {
	// 핀번호 Hash : SHA512 HASH( SMS본인인증세션토큰->회원등록ID + SMS본인인증세션토큰->핀번호)
	pinHash := sha512.Sum512([]byte(mmbRegId + target))
	return hexutil.Encode(pinHash[:])[2:]
}

// RecastStruct recast struct a to b
func RecastStruct(a, b interface{}) error {
	js, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return json.Unmarshal(js, &b)
}

// IsStructEmpty 구조체가 비어 있는지 확인하는 함수
func IsStructEmpty(s interface{}) bool {
	val := reflect.ValueOf(s)

	// 구조체가 아닌 경우 또는 nil인 경우
	if val.Kind() != reflect.Struct {
		return false
	}

	// 구조체의 각 필드를 반복하면서 제로 값인지 확인
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		zero := reflect.Zero(field.Type())

		if !reflect.DeepEqual(field.Interface(), zero.Interface()) {
			return false
		}
	}

	return true
}

// ConvertStructToMap : struct to map
func ConvertStructToMap(pData ...interface{}) (bool, string, map[string]string) {
	var unMarshVal map[string]string // struct to map 변환용

	// struct to byte
	bMarshVal, err := json.Marshal(&pData[0])
	if err != nil {
		return false, err.Error(), nil
	}

	// byte to map
	err = json.Unmarshal(bMarshVal, &unMarshVal)
	if err != nil {
		return false, err.Error(), nil
	}

	return true, "", unMarshVal
}

// MatchRegexString input 문자열이 regex 정규식에 부합하는지 여부 확인. mismatch 문자열 'mis' 반환
func MatchRegexString(regex string, input string) (yn bool, mis string) {
	r, _ := regexp.Compile(regex)
	for _, v := range input {
		if !r.MatchString(string(v)) {
			mis = mis + string(v)
		}
	}
	if len(mis) > 0 {
		yn = false
		return
	}
	yn = true
	return
}

// ContainsString checks if a string is present in a string
func ContainsString(s string, str rune) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}

	return false
}

// ContainsStringInSlice checks if a string is present in a slice
func ContainsStringInSlice(s []string, str string) bool {
	for _, v := range s {
		if strings.Compare(v, str) == 0 {
			return true
		}
	}

	return false
}

// GetLikeSearchSrchw : like 검색어 만들기 - escape 포함
func GetLikeSearchSrchw(pSrchw string, escStr string) string {
	var rtnStr = "%" + escStr + pSrchw + "%"
	// escape 문자열이 없는 경우
	if len(escStr) < 1 {
		rtnStr = "%" + pSrchw + "%"
	}
	return rtnStr
}

// ShortTaleString 말미 줄임
func ShortTaleString(s string, maxLen int) string {
	b := []byte(s)  // 대상문자열을 바이트로 변환
	idxs := []int{} // 각 문자의 바이트스트링 인덱스
	idx := 0        // 현재 문자의 바이트스트링 인덱스
	for i := 0; i <= maxLen; i++ {
		_, size := utf8.DecodeRune(b[idx:])
		// maxLen 보다 글자수가 많으면 중단
		if i == maxLen && size > 0 {
			idx = idxs[i-4]
			return s[:idx] + "..."
		}
		idx += size
		idxs = append(idxs, idx)
	}
	return s[:idx]
}

// InsertCharAfterMax 함수는 주어진 문자열(input)이 최대 길이(maxLength)를 초과하는 경우,
// 문자열을 최대 길이로 자르고 지정한 특정 문자(char)를 뒤에 추가하여 반환합니다.
func InsertCharAfterMax(input string, maxLength int, char string) string {
	if utf8.RuneCountInString(input) >= maxLength {
		runes := []rune(input)

		// 추가할 문자의 바이트 길이를 고려하여 최대 길이 조정
		maxLength -= utf8.RuneLen([]rune(char)[0])

		// 문자열을 최대 길이로 자르고 지정한 특정 문자 추가
		return string(runes[:maxLength]) + char
	}

	// 문자열의 길이가 최대 길이 미만인 경우 그대로 반환
	return input
}

// Percent returns a values percent of the total
func Percent(val, total int) float64 {
	if total == 0 {
		return float64(0)
	}
	return (float64(val) / float64(total)) * 100
}

// FormatDuration converts seconds into a duration string
func FormatDuration(secs int) string {
	vals := regexp.MustCompile(`\d+`)
	matches := vals.FindAllString(DurationStr(secs), -1)
	switch len(matches) {
	case 3:
		return fmt.Sprintf("%sh %2sm %2ss", matches[0], matches[1], matches[2])
	case 2:
		return fmt.Sprintf("%sm %2ss", matches[0], matches[1])
	case 1:
		return fmt.Sprintf("%ss", matches[0])
	default:
		return ""
	}
}

// DurationStr returns seconds as a duration string, i.e. 9h10m30s
func DurationStr(secs int) string {
	return (time.Duration(secs) * time.Second).String()
}

// DurationStrLong returns a human readable format for the duration
func DurationStrLong(secs int) string {
	d, err := durafmt.ParseString(DurationStr(secs))
	if err != nil {
		return ""
	}
	return d.String()
}

// RightPad2Len :
func RightPad2Len(s string, padStr string, overallLen int) string {
	var padCountInt = 1 + ((overallLen - len(padStr)) / len(padStr))
	var retStr = s + strings.Repeat(padStr, padCountInt)
	return retStr[:overallLen]
}

// LeftPad2Len :
func LeftPad2Len(s string, padStr string, overallLen int) string {
	var padCountInt = 1 + ((overallLen - len(padStr)) / len(padStr))
	var retStr = strings.Repeat(padStr, padCountInt) + s
	return retStr[(len(retStr) - overallLen):]
}

// StringInSlice :
func StringInSlice(list []string, a string) bool {
	for _, b := range list {
		if b == a {
			return true
		}
	}
	return false
}

// Map applys a func to a string array
func Map(vs []string, f func(string) string) []string {
	vsm := make([]string, len(vs))
	for i, v := range vs {
		vsm[i] = f(v)
	}
	return vsm
}

// UcFirst Uppercase first letter
func UcFirst(str string) string {
	for i, v := range str {
		return string(unicode.ToUpper(v)) + str[i+1:]
	}
	return ""
}

// PathEscape : 도메인을 제외한 path의 문자열들을 슬래쉬 제외하여 PathEscape
func PathEscape(pathStr string) string {
	var escapeKeySlice []string
	keySlice := strings.Split(pathStr, "/")
	for _, v := range keySlice {
		escapeKeySlice = append(escapeKeySlice, url.PathEscape(v))
	}
	return strings.Join(escapeKeySlice, "/")
}

// PathEscape : 도메인을 제외한 path의 문자열들을 슬래쉬 제외하여 PathEscape
func PathEscapeEmpty(pathStr string) string {
	var escapeKeySlice []string
	keySlice := strings.Split(pathStr, "/")
	for _, v := range keySlice {
		if v != "" {
			escapeKeySlice = append(escapeKeySlice, url.PathEscape(v))
		}
	}
	return strings.Join(escapeKeySlice, "/")
}

// PathUnescape : 도메인을 제외한 path의 문자열들을 슬래쉬 제외하여 PathUnescape
func PathUnescape(pathStr string) (escapeKey string, err error) {
	var (
		escapeKeySlice []string
	)
	keySlice := strings.Split(pathStr, "/")
	for _, v := range keySlice {
		escapeKey, err = url.PathUnescape(v)
		if err != nil {
			return
		}
		escapeKeySlice = append(escapeKeySlice, escapeKey)
	}
	escapeKey = strings.Join(escapeKeySlice, "/")
	return
}

// GetFilePathFromURL 함수는 파일 URL을 받아 파일명을 제외한 디렉토리 경로를 반환합니다.
func GetFilePathFromURL(fileURL string) (string, error) {
	// URL 파싱
	parsedURL, err := url.Parse(fileURL)
	if err != nil {
		return "", err
	}

	// 파일 경로 추출
	filePath := parsedURL.Path
	dirPath := filepath.Dir(filePath)

	return dirPath, nil
}

// AppendD 응답 D 생성
func AppendD(org, d interface{}) gin.H {
	if d != nil {
		if orgMap, isGinH := org.(gin.H); isGinH {
			if val, ok := orgMap[bcncommon.CommonResultD]; ok {
				if dMap, isGinH := d.(gin.H); isGinH {
					merged := DeepMergeMaps(val.(gin.H), dMap)
					orgMap[bcncommon.CommonResultD] = merged

					// TODO: val("d") 암호화
					NewEnc(nil, bcncommon.SystemLogDebug).Logging("encode d", merged)
				}
			} else {
				// orgMap에 bcncommon.CommonResultD 키가 없는 경우 새로운 맵을 생성하고 d 값을 넣어준다.
				orgMap[bcncommon.CommonResultD] = d
			}
		}
	}
	return org.(gin.H)
}

// DeepMergeMaps 응답 D를 병합
func DeepMergeMaps(org, d gin.H) gin.H {
	merged := make(gin.H)

	for k, v := range org {
		merged[k] = v
	}

	for k, v := range d {
		if existingVal, found := merged[k]; found {
			if val, ok := v.(gin.H); ok {
				if existingValMap, ok := existingVal.(gin.H); ok {
					merged[k] = DeepMergeMaps(existingValMap, val)
				} else {
					merged[k] = v
				}
			} else {
				merged[k] = v
			}
		} else {
			merged[k] = v
		}
	}

	return merged
}

// GetKeyByValue map의 값에 해당하는 키 가져오기
func GetKeyByValue(myMap map[string]int, targetValue int) (string, bool) {
	for key, value := range myMap {
		if value == targetValue {
			return key, true // 특정 값을 가지는 키를 찾은 경우
		}
	}
	return "", false // 특정 값을 가지는 키를 찾지 못한 경우
}

package biznftservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	dbmlnft "bcapi/database/dbmodels/nft"
	"bcapi/lib/utility"
	"context"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {
}

type DataS struct {
	Data   Coin   `json:"data"`
	Status string `json:"status"`
}

//코인등록 요청정보
type Coin struct {
	OpeningPrice     string `json:"opening_price"`
	ClosingPrice     string `json:"closing_price"`
	MinPrice         string `json:"min_price"`
	MaxPrice         string `json:"max_price"`
	PrevClosingPrice string `json:"prev_closing_price"`
	Date             string `json:"date"`
}

type S3Info struct {
	AwsS3Region       string
	AwsAccessKey      string
	AwsSecretKey      string
	AwsSetProfileName string
	BucketName        string
	S3Client          *s3.Client
}

// Client 생성
func SetS3ConfigByKey(s *S3Info) error {
	creds := credentials.NewStaticCredentialsProvider(s.AwsAccessKey, s.AwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
		config.WithRegion(s.AwsS3Region))
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SetS3ConfigByKey->LoadDefaultConfig", err)
		return err
	}

	s.S3Client = s3.NewFromConfig(cfg)
	return nil
}

// aws구성, 다운로드
func AWSDownLoad(s *S3Info, s3UserPath string) (bool, string, string, []byte) {

	err := SetS3ConfigByKey(s)
	if err != nil {
		return false, "", err.Error(), []byte{}
	}

	u, err := url.Parse("https://testgajae.s3.ap-northeast-2.amazonaws.com")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetKeystorePath->Parse", err)
		return false, "", err.Error(), []byte{}
	}

	u.Path = path.Join(u.Path, s3UserPath)
	resp, err := http.Get(u.String())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "AWSDownLoad->Get", err)
		return false, "", err.Error(), []byte{}
	}
	defer resp.Body.Close()

	// 결과 출력
	fileData, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GetKey->ReadAll", err)
		return false, "", err.Error(), []byte{}
	}

	return true, "", "", fileData
}

// aws구성, 업로드
func AWSUpLoad(s *S3Info, c *gin.Context) (bool, string, string) {

	err := SetS3ConfigByKey(s)
	if err != nil {
		return false, "", err.Error()
	}

	out, err := UploadFile(c, s)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "AWSUpLoad->UploadFile", err)
		return false, "", err.Error()
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "AWSUpLoad->UploadFile OK", out)

	return true, "", ""
}

// presigned 업로드 url
func PSUpLoadFile(s *S3Info, m bmlcommon.PSFileInfo, key string) (bool, string, string, string) {
	// client 생성
	creds := credentials.NewStaticCredentialsProvider(s.AwsAccessKey, s.AwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
		config.WithRegion(s.AwsS3Region),
	)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PSUpLoadFile->LoadDefaultConfig", err)
		return false, "", "", ""
	}

	s.S3Client = s3.NewFromConfig(cfg)

	// 업로드할 내용
	input := &s3.PutObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(key),
	}

	// presign client 생성
	psClient := s3.NewPresignClient(s.S3Client)

	// presign url 생성
	resp, err := psClient.PresignPutObject(context.TODO(), input)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PSUpLoadFile->PresignPutObject", err)
		return false, "", "", ""
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "PSUpLoadFile->resp.URL", resp.URL)

	return true, "", "", resp.URL
}

// presinged 다운로드 url
func PSDownLoadFile(s *S3Info, m bmlcommon.PSFileInfo, key string) (bool, string, string, string) {
	// client 생성
	creds := credentials.NewStaticCredentialsProvider(s.AwsAccessKey, s.AwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
		config.WithRegion(s.AwsS3Region),
	)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PSDownLoadFile->LoadDefaultConfig", err)
		return false, "", "", ""
	}

	s.S3Client = s3.NewFromConfig(cfg)

	// 다운로드 할 내용
	input := &s3.GetObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(key),
	}

	// presign client 생성
	psClient := s3.NewPresignClient(s.S3Client)

	// presign url 생성
	resp, err := psClient.PresignGetObject(context.TODO(), input)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PSDownLoadFile->PresignGetObject", err)
		return false, "", "", ""
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "PSDownLoadFile->resp.URL", resp.URL)

	return true, "", "", resp.URL
}

// UploadFile s3에 파일 업로드
func UploadFile(c *gin.Context, s *S3Info) (*manager.UploadOutput, error) {

	// 10메가 제한
	c.Request.ParseMultipartForm(10 << 20)

	// 키로 파일 반환(이름, 헤더)
	file, header, err := c.Request.FormFile("aaa")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "UploadFile->FormFile", err)
		return &manager.UploadOutput{}, err
	}
	defer file.Close()

	// 파일 이름
	filename := header.Filename

	// s3파일 업로드
	uploader := manager.NewUploader(s.S3Client)
	result, err := uploader.Upload(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(filename),
		Body:   file,
	})
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "UploadFile->Upload", err)
		return &manager.UploadOutput{}, err
	}

	return result, nil
}

// //원하는 파일을 다운로드 받을 때 사용
// func DownloadFile(s *S3Info, targetDirectory, key string) (string, error) {
// 	var emptyRet string
// 	splitKeyArr := strings.Split(key, "/")
// 	file := path.Join(targetDirectory, splitKeyArr[len(splitKeyArr)-1])
// 	if err := os.MkdirAll(path.Dir(file), 0775); err != nil {
// 		utility.PrintLog(bcncommon.SystemLogDebug, "DownloadFile->MkdirAll", err)
// 		return emptyRet, err
// 	}

// 	// Set up the local file
// 	fd, err := os.Create(file)
// 	if err != nil {
// 		utility.PrintLog(bcncommon.SystemLogDebug, "DownloadFile->Create", err)
// 		return emptyRet, err
// 	}

// 	defer fd.Close()

// 	downloader := manager.NewDownloader(s.S3Client)
// 	out, err := downloader.Download(context.TODO(), fd,
// 		&s3.GetObjectInput{
// 			Bucket: &s.BucketName,
// 			Key:    &key,
// 		})
// 	if err != nil {
// 		utility.PrintLog(bcncommon.SystemLogDebug, "DownloadFile->Download", err)
// 		return emptyRet, err
// 	}

// 	utility.PrintLog(bcncommon.SystemLogDebug, "DownloadFile->Download OK", out)

// 	return strconv.FormatInt(out, 10), err
// }

// GetPrice 코인 openAPI
func GetPrice(coinType string) (dbmlnft.Data, error) {
	resp, err := http.Get("https://api.bithumb.com/public/ticker/" + coinType)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "GetPrice->Get", err)
		return dbmlnft.Data{}, err
	}
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "GetPrice->Create", err)
		return dbmlnft.Data{}, err
	}

	coinTypeInfo := strings.Split(coinType, "_")
	coinName := coinTypeInfo[0]

	var COIN DataS
	err = json.Unmarshal(respBody, &COIN)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "GetPrice->Unmarshal", err)
		return dbmlnft.Data{}, err
	}

	// ETH 작은단위
	if coinName == "ETH" {
		LowPrice := COIN.Data.ClosingPrice
		a, err := strconv.ParseFloat(LowPrice, 32)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, "GetPrice->ParseFloat", err)
			return dbmlnft.Data{}, err
		}
		a = a * 0.001
		LowPrice = strconv.FormatFloat(a, 'f', -1, 32)

		// 코인 정보 등록
		coinInfo := dbmlnft.Data{
			CoinName:         coinName,
			OpeningPrice:     COIN.Data.OpeningPrice,
			ClosingPrice:     LowPrice,
			MinPrice:         COIN.Data.MinPrice,
			MaxPrice:         COIN.Data.MaxPrice,
			PrevClosingPrice: COIN.Data.PrevClosingPrice,
			Date:             COIN.Data.Date,
		}
		return coinInfo, nil

	} else {
		// 코인 정보 등록
		coinInfo := dbmlnft.Data{
			CoinName:         coinName,
			OpeningPrice:     COIN.Data.OpeningPrice,
			ClosingPrice:     COIN.Data.ClosingPrice,
			MinPrice:         COIN.Data.MinPrice,
			MaxPrice:         COIN.Data.MaxPrice,
			PrevClosingPrice: COIN.Data.PrevClosingPrice,
			Date:             COIN.Data.Date,
		}
		return coinInfo, nil
	}

}

// CoinReg : COIN 등록
func CoinReg(db *gorm.DB) (bool, string, string) {

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 거래소 api
	eth, err := GetPrice("ETH_KRW")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "CoinReg->GetPrice(ETH_KRW)", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	klay, err := GetPrice("KLAY_KRW")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "CoinReg->GetPrice(KLAY_KRW)", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	//COIN 등록
	coinInfo := []dbmlnft.Data{}
	coinInfo = append(coinInfo, eth)
	coinInfo = append(coinInfo, klay)

	if err := tx.Create(&coinInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "CoinReg->Create", err)
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "CoinReg->Commit", txErr)
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

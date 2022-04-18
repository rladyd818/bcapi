package biznftservice

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlnft "bcapi/database/dbmodels/nft"
	"bcapi/lib/utility"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
)

func init() {
}

type FileName struct {
	Name string `json:"filename"`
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

// presign 업로드 api
type S3PresignPutObjectAPI interface {
	PresignPutObject(
		ctx context.Context,
		params *s3.PutObjectInput,
		optFns ...func(*s3.PresignOptions)) (*v4.PresignedHTTPRequest, error)
}

func PutPresignedURL(c context.Context, api S3PresignPutObjectAPI, input *s3.PutObjectInput) (*v4.PresignedHTTPRequest, error) {
	return api.PresignPutObject(c, input)
}

// presign 다운로드 api
type S3PresignGetObjectAPI interface {
	PresignGetObject(
		ctx context.Context,
		params *s3.GetObjectInput,
		optFns ...func(*s3.PresignOptions)) (*v4.PresignedHTTPRequest, error)
}

func GetPresignedURL(c context.Context, api S3PresignGetObjectAPI, input *s3.GetObjectInput) (*v4.PresignedHTTPRequest, error) {
	return api.PresignGetObject(c, input)
}

// Client 생성
func (s *S3Info) SetS3ConfigByKey() error {
	creds := credentials.NewStaticCredentialsProvider(s.AwsAccessKey, s.AwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
		config.WithRegion(s.AwsS3Region),
	)
	if err != nil {
		log.Printf("error: %v", err)
		panic(err)
		return errors.New(err.Error())
	}
	s.S3Client = s3.NewFromConfig(cfg)
	return nil
}

// aws구성, 다운로드
func AWSDownLoad(s *S3Info) (bool, string, string) {

	s.SetS3ConfigByKey()
	s.DownloadFile("D:\\", "lizard.jpg")

	return true, "", ""
}

// aws구성, 업로드
func AWSUpLoad(s *S3Info, c *gin.Context) (bool, string, string) {

	s.SetS3ConfigByKey()
	s.UploadFile(c)
	return true, "", ""
}

// presigned 업로드 url
func PSUpLoadFile(s *S3Info, c *gin.Context) (bool, string, string, string, string) {

	var fileName FileName

	if err := c.BindJSON(&fileName); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return false, "", "", "", ""
	}

	Fn := strings.Split(fileName.Name, ".")
	Fname := Fn[1]

	// client 생성
	creds := credentials.NewStaticCredentialsProvider(s.AwsAccessKey, s.AwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
		config.WithRegion(s.AwsS3Region),
	)
	if err != nil {
		log.Printf("error: %v", err)
		panic(err)
	}

	s.S3Client = s3.NewFromConfig(cfg)

	userName := "gajae"

	// 업로드할 내용
	input := &s3.PutObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(userName + "/" + utility.GetCurTime("20060102150405") + "." + Fname),
	}

	// presign client 생성
	psClient := s3.NewPresignClient(s.S3Client)

	// 업로드된 새로운 키이름
	splKey := strings.Split(*input.Key, "/")
	pKey := splKey[len(splKey)-1]

	// presign url 생성
	resp, err := PutPresignedURL(context.TODO(), psClient, input)
	if err != nil {
		fmt.Println("Got an error retrieving pre-signed object:")
		fmt.Println(err)
	}

	url := resp.URL

	fmt.Println("The URL: ")
	fmt.Println(url)

	return true, "", "", url, pKey
}

// presinged 다운로드 url
func PSDownLoadFile(s *S3Info, c *gin.Context) (bool, string, string, string) {

	var fileName FileName

	if err := c.BindJSON(&fileName); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return false, "", "", ""
	}

	// client 생성
	creds := credentials.NewStaticCredentialsProvider(s.AwsAccessKey, s.AwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
		config.WithRegion(s.AwsS3Region),
	)
	if err != nil {
		log.Printf("error: %v", err)
		panic(err)
	}

	s.S3Client = s3.NewFromConfig(cfg)

	userName := "gajae"

	// 다운로드 할 내용
	input := &s3.GetObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(userName + "/" + fileName.Name),
	}

	// presign client 생성
	psClient := s3.NewPresignClient(s.S3Client)

	// presign url 생성
	resp, err := GetPresignedURL(context.TODO(), psClient, input)
	if err != nil {
		fmt.Println("Got an error retrieving pre-signed object:")
		fmt.Println(err)
	}

	url := resp.URL

	fmt.Println("The URL: ")
	fmt.Println(url)

	return true, "", "", url
}

// UploadFile s3에 파일 업로드
func (s *S3Info) UploadFile(c *gin.Context) *manager.UploadOutput {

	// 10메가 제한
	c.Request.ParseMultipartForm(10 << 20)

	// 키로 파일 반환(이름, 헤더)
	file, header, err := c.Request.FormFile("aaa")
	if err != nil {
		fmt.Println("Error Retrieving the File")
		fmt.Println(err)
		return nil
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
		log.Fatal(err)
		panic(err)
	}
	return result
}

//원하는 파일을 다운로드 받을 때 사용
func (s *S3Info) DownloadFile(targetDirectory, key string) error {

	splitKeyArr := strings.Split(key, "/")
	file := path.Join(targetDirectory, splitKeyArr[len(splitKeyArr)-1])
	if err := os.MkdirAll(path.Dir(file), 0775); err != nil {
		return err
	}

	// Set up the local file
	fd, err := os.Create(file)
	if err != nil {
		return err
	}

	defer fd.Close()

	downloader := manager.NewDownloader(s.S3Client)
	_, err = downloader.Download(context.TODO(), fd,
		&s3.GetObjectInput{
			Bucket: &s.BucketName,
			Key:    &key,
		})

	return err
}

// GetPrice 코인 openAPI
func GetPrice(coinType string) dbmlnft.Data {
	resp, err := http.Get("https://api.bithumb.com/public/ticker/" + coinType)
	if err != nil {
		panic(err)
	}
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	coinTypeInfo := strings.Split(coinType, "_")
	coinName := coinTypeInfo[0]

	var COIN DataS
	_ = json.Unmarshal(respBody, &COIN)

	// ETH 작은단위
	if coinName == "ETH" || coinName == "BTC" {
		LowPrice := COIN.Data.ClosingPrice
		a, err := strconv.ParseFloat(LowPrice, 32)
		if err != nil {
			panic(err)
		}
		a = a * 0.001
		fmt.Println(a)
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
		return coinInfo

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
		return coinInfo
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
	//btc := GetPrice("BTC_KRW")
	eth := GetPrice("ETH_KRW")
	klay := GetPrice("KLAY_KRW")

	//COIN 등록
	coinInfo := []dbmlnft.Data{}
	coinInfo = append(coinInfo, eth)
	coinInfo = append(coinInfo, klay)
	//coinInfo = append(coinInfo, btc)

	if err := tx.Create(&coinInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "", err.Error())
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

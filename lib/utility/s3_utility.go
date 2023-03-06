package utility

// reference https://github.com/tae2089/goAws/blob/main/s3/s3.go

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"io"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type S3Info struct {
	AwsS3Region    string
	AwsAccessKey   string
	AwsSecretKey   string
	AwsProfileName string
	BucketName     string
	S3Client       *s3.Client
}

func (s *S3Info) SetConfigByDefault() error {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(s.AwsS3Region))
	if err != nil {
		log.Fatal(err)
		return errors.New(err.Error())
	}
	s.S3Client = s3.NewFromConfig(cfg)
	return nil
}

// SetConfigByProfile profile Name을 활용해서 Client 생성
func (s *S3Info) SetConfigByProfile() error {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(s.AwsS3Region),
		config.WithSharedConfigProfile(s.AwsProfileName))
	if err != nil {
		log.Fatal(err)
		return errors.New(err.Error())
	}
	s.S3Client = s3.NewFromConfig(cfg)
	return nil
}

// SetConfigByKey key를 활용해서 Client 생성
func (s *S3Info) SetConfigByKey() error {
	creds := credentials.NewStaticCredentialsProvider(s.AwsAccessKey, s.AwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(creds),
		config.WithRegion(s.AwsS3Region),
	)
	if err != nil {
		log.Printf("error: %v", err)
		//panic(err)
		return errors.New(err.Error())
	}
	s.S3Client = s3.NewFromConfig(cfg)
	return nil
}

// UploadFile 서버를 통해 파일을 받아왔을 때 사용
func (s *S3Info) UploadFile(file io.Reader, filename, preFix string) (*manager.UploadOutput, error) {
	uploader := manager.NewUploader(s.S3Client)
	return uploader.Upload(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(filename),
		Body:   file,
	})
}

// AwsS3CopyFile : 업로드된 S3 Bucket에서 대상 S3 Bucket 으로 복사
func AwsS3CopyFile(pBckNm string, pOrgUrl string, pTgtUrl string) (rslt bool, errCd string, errMsg string) {
	var bckDmn string
	bckDmn = "https://" + pBckNm + ".s3.ap-northeast-2.amazonaws.com/"

	imageS3Client := AwsS3Client()
	_, err := imageS3Client.CopyObject(context.TODO(), &s3.CopyObjectInput{
		Bucket:     aws.String(pBckNm),
		CopySource: aws.String(bckDmn + pOrgUrl),
		Key:        aws.String(pTgtUrl),
	})
	if err != nil {
		return false, "", err.Error()
	}

	return true, "", ""
}

// AwsS3CopyDeleteFile : 업로드된 S3 Bucket에서 대상 S3 Bucket 으로 복사후 원본 삭제
func AwsS3CopyDeleteFile(pBckNm string, pOrgUrl string, pTgtUrl string) (rslt bool, errCd string, errMsg string) {
	var bckDmn string
	bckDmn = "https://" + pBckNm + ".s3.ap-northeast-2.amazonaws.com/"
	pOrgUrl = strings.ReplaceAll(pOrgUrl, bckDmn, "")

	imageS3Client := AwsS3Client()
	_, err := imageS3Client.CopyObject(context.TODO(), &s3.CopyObjectInput{
		Bucket:     aws.String(pBckNm),
		CopySource: aws.String(bckDmn + pOrgUrl),
		Key:        aws.String(pTgtUrl),
	})
	if err != nil {
		return false, "", err.Error()
	}

	_, err = imageS3Client.DeleteObject(context.TODO(), &s3.DeleteObjectInput{
		Bucket: aws.String(pBckNm),
		Key:    aws.String(pOrgUrl),
	})
	if err != nil {
		return false, "", err.Error()
	}
	return true, "", ""
}

// UploadFileByFileName 파일이름을 통해 파일을 불러와 서버에 업로드
func (s *S3Info) UploadFileByFileName(originalFilename, fileName, preFix string) (*manager.UploadOutput, error) {
	file, err := ioutil.ReadFile(originalFilename)
	if err != nil {
		return nil, err
		//panic(err)
	}
	uploader := manager.NewUploader(s.S3Client)
	return uploader.Upload(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(preFix + "/" + fileName),
		Body:   bytes.NewReader(file),
	})
}

// DownloadFile 원하는 파일을 다운로드 받을 때 사용
func (s *S3Info) DownloadFile(targetDirectory, key string) error {
	// Create the directories in the path
	splitKeyArr := strings.Split(key, "/")
	file := filepath.Join(targetDirectory, splitKeyArr[len(splitKeyArr)-1])
	if err := os.MkdirAll(filepath.Dir(file), 0775); err != nil {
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

// DownloadFile2 원하는 파일을 다운로드 받을 때 사용
func (s *S3Info) DownloadFile2(targetDirectory, key string) error {
	// Create the directories in the path
	splitKeyArr := strings.Split(key, "/")
	file := filepath.Join(targetDirectory, splitKeyArr[len(splitKeyArr)-1])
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

// GetItems 버킷안에 있는 Objects 확인할때 사용
func (s *S3Info) GetItems(prefix string) {
	paginator := s3.NewListObjectsV2Paginator(s.S3Client, &s3.ListObjectsV2Input{
		Bucket: &s.BucketName,
		Prefix: aws.String(prefix),
	})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.TODO())
		if err != nil {
			log.Fatalln("error:", err)
		}
		for _, obj := range page.Contents {

			fmt.Println(aws.ToString(obj.Key))
		}
	}
}

// GetBucketList 버킷 리스트 확인
func (s *S3Info) GetBucketList() {
	output, err := s.S3Client.ListBuckets(context.TODO(), &s3.ListBucketsInput{})
	if err != nil {
		//panic(err)
	}
	for _, bucket := range output.Buckets {
		fmt.Println(*bucket.Name)
	}
}

// CreateBucket 버킷 생성하기
func (s *S3Info) CreateBucket(bucketName string, region types.BucketLocationConstraint) {
	output, err := s.S3Client.CreateBucket(context.TODO(), &s3.CreateBucketInput{
		Bucket: &bucketName,
		CreateBucketConfiguration: &types.CreateBucketConfiguration{
			LocationConstraint: region,
		},
	})

	if err != nil {
		//panic(err)
	}
	fmt.Println(output.Location)
}

// NftCardMove : S3 NFT Card 이미지 를 대상 이미지 폴더로 이동
// @Summary
// @Description
// @Param pNftCrdDvCd string, pOrgFldr string, pTgtFldr string
// @Return result bool, imgUrl string, errCd string, errMsg string
func NftCardMove(pNftCrdDvCd string, pOrgFldr string, pTgtFldr string) (result bool, imgUrl string, errCd string, errMsg string) {

	// AWS S3 Client 생성
	//s3Client := AwsS3Client()
	//s3Client.CopyObject()

	//uploader := manager.NewUploader(s3Client)
	//uploadOutput, err := uploader.Upload(context.TODO(), &s3.PutObjectInput{
	//	Bucket: aws.String(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
	//	Key:    aws.String(bucketUrl + "/" + upldFileHeadr.Filename),
	//	Body:   upldFile,
	//})
	//if err != nil {
	//	// 오류 회신
	//	c.JSON(http.StatusOK, gin.H{
	//		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
	//		bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
	//	})
	//	return
	//}
	//
	//utility.PrintLog(bcncommon.SystemLogDebug, "ApndFileReg->uploadOutput", uploadOutput)
	//
	//apndFileRegUrlReplyInfo.FileUrl = uploadOutput.Location

	return true, "", "", ""
}

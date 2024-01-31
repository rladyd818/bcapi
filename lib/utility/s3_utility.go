package utility

// reference https://github.com/tae2089/goAws/blob/main/s3/s3.go

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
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
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// 첨부파일 등록할 때, uploader 는 한글을 유니코드로 변경하여 업로드 되는 듯함. 반환되는 Location 의 경로(key)를 확인해보면 unicode 로 반환해줌.
// aws sdk 로 디렉토리내 파일목록을 조회하거나, copyobject 시에는

// uploader로 업로드하면 utf8로 저장이 되는듯함. - copyobject나 NewListObjectsV2Paginator로 파일 목록을 불러올 때 반환되는 파일명이 utf8 로 반환됨
// 주의 : AWS SDK 사용시 파일 목록 조회, 파일 복제 등 한글로 된 경로인 경우 유니코드로만 처리되므로 한글이 정상적으로 보여지려면 url.Escape, url.Unescape를 이용하고, 한글 자모음이 나누어져 나오는 경우는 normalize (norm.NFC) 하여야 함
// 위 문제로 인하여 첨부파일 등록시 unescape 하지 않고 AWS SDK 가 반환해주는 그대로의 URL 을 사용하기로 함. 결국. url은 가공하지 않고 sdk 가 반환해주는 그대로를 사용.

// parameter 범례
// domain = https:// + bucketname + s3 + region + aws domain (no tail slash)
// url = domain + dir + filename + extension
// path = (no domain) dir + filename + extension (no tail slash)
// dir = (no domain) dir (no filename, extension, tail slash) - only dir

type S3Info struct {
	AwsS3Region    string
	AwsAccessKey   string
	AwsSecretKey   string
	AwsProfileName string
	BucketName     string
	S3Client       *s3.Client
}

func MakeBucketDomainUri(bucket, region string) string {
	return "https://" + bucket + ".s3." + region + ".amazonaws.com/"
}

func (s *S3Info) GetBucketDomainUri() string {
	return "https://" + s.BucketName + ".s3." + s.AwsS3Region + ".amazonaws.com"
}

func (s *S3Info) GetFullUrlOfPath(path string) string {
	return s.GetBucketDomainUri() + "/" + path
}

func NewS3InfoByDefault(bucketName string) *S3Info {
	s := &S3Info{
		AwsS3Region: bmlcommon.GetConfig().AwsBucketInfoAwsRegion,
		BucketName:  bucketName,
	}

	s.SetConfigByDefault()
	return s
}

func NewS3InfoByProfile(awsProfileName, bucketName string) *S3Info {
	s := &S3Info{
		AwsS3Region:    bmlcommon.GetConfig().AwsBucketInfoAwsRegion,
		AwsProfileName: awsProfileName,
		BucketName:     bucketName,
	}

	s.SetConfigByProfile()
	return s
}

func NewS3InfoByKey(bucketName string) *S3Info {
	s := &S3Info{
		AwsS3Region:  bmlcommon.GetConfig().AwsBucketInfoAwsRegion,
		AwsAccessKey: bmlcommon.GetConfig().AwsBucketInfoAwsAccessKey,
		AwsSecretKey: bmlcommon.GetConfig().AwsBucketInfoAwsSecretKey,
		BucketName:   bucketName,
	}

	s.SetConfigByKey()
	return s
}

func (s *S3Info) SetBucketName(bucketName string) {
	s.BucketName = bucketName
}

func (s *S3Info) SetConfigByDefault() error {
	cfg, err := config.LoadDefaultConfig(context.Background(),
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
	cfg, err := config.LoadDefaultConfig(context.Background(),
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
	// AWS 액세스 키와 시크릿 키로 정적 자격 증명 공급자 생성
	creds := credentials.NewStaticCredentialsProvider(s.AwsAccessKey, s.AwsSecretKey, "")
	// AWS S3 클라이언트를 구성하기 위해 기본 구성 로드 및 설정
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithCredentialsProvider(creds), // 자격 증명 공급자 설정
		config.WithRegion(s.AwsS3Region),      // AWS 리전 설정
	)
	if err != nil {
		log.Printf("error: %v", err)
		// panic(err)
		return errors.New(err.Error())
	}
	// S3 클라이언트 생성 및 설정
	s.S3Client = s3.NewFromConfig(cfg)
	return nil
}

// UploadFile 서버를 통해 파일을 받아왔을 때 사용
func (s *S3Info) UploadFile(file io.Reader, filename string) (*manager.UploadOutput, error) {
	uploader := manager.NewUploader(s.S3Client)
	return uploader.Upload(context.Background(), &s3.PutObjectInput{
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
	_, err := imageS3Client.CopyObject(context.Background(), &s3.CopyObjectInput{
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
	_, err := imageS3Client.CopyObject(context.Background(), &s3.CopyObjectInput{
		Bucket:     aws.String(pBckNm),
		CopySource: aws.String(bckDmn + pOrgUrl),
		Key:        aws.String(pTgtUrl),
	})
	if err != nil {
		return false, "", err.Error()
	}

	_, err = imageS3Client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: aws.String(pBckNm),
		Key:    aws.String(pOrgUrl),
	})
	if err != nil {
		return false, "", err.Error()
	}
	return true, "", ""
}

// UploadFileByFileName 파일이름을 통해 파일을 불러와 서버에 업로드
func (s *S3Info) UploadFileByFileName(targetFilename, destFileName, destDir string) (*manager.UploadOutput, error) {
	file, err := os.ReadFile(targetFilename)
	if err != nil {
		return nil, err
		// panic(err)
	}
	uploader := manager.NewUploader(s.S3Client)
	return uploader.Upload(context.Background(), &s3.PutObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(destDir + "/" + destFileName),
		Body:   bytes.NewReader(file),
	})
}

// DownloadFileWithMakeDir 원하는 파일을 다운로드 받을 때 사용
func (s *S3Info) DownloadFileWithMakeDir(targetDir, key string) error {
	// Create the directories in the path
	splitKeyArr := strings.Split(key, "/")
	file := filepath.Join(targetDir, splitKeyArr[len(splitKeyArr)-1])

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
	_, err = downloader.Download(context.Background(), fd,
		&s3.GetObjectInput{
			Bucket: &s.BucketName,
			Key:    &key,
		})
	return err
}

// DownloadFile2 원하는 파일을 다운로드 받을 때 사용
func (s *S3Info) DownloadFile2(targetDir, key string) error {
	// Create the directories in the path
	splitKeyArr := strings.Split(key, "/")
	file := filepath.Join(targetDir, splitKeyArr[len(splitKeyArr)-1])

	// Set up the local file
	fd, err := os.Create(file)
	if err != nil {
		return err
	}

	defer fd.Close()

	downloader := manager.NewDownloader(s.S3Client)
	_, err = downloader.Download(context.Background(), fd,
		&s3.GetObjectInput{
			Bucket: &s.BucketName,
			Key:    &key,
		})
	return err
}

// GetItems File List 불러오기. 버킷안에 있는 Objects 확인할때 사용. path = 경로 + 파일명 (도메인 제외), 디렉토리라면 path = 경로 + "/" (도메인 제외)
func (s *S3Info) GetItems(path string) (files []string, err error) {
	paginator := s3.NewListObjectsV2Paginator(s.S3Client, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.BucketName),
		Prefix: aws.String(path),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.Background())
		if err != nil {
			return files, err
		}

		for _, obj := range page.Contents {
			if strings.Compare(path, aws.ToString(obj.Key)) != 0 {
				files = append(files, aws.ToString(obj.Key))
			}
		}
	}

	return files, nil
}

// GetBucketList 버킷 리스트 확인
func (s *S3Info) GetBucketList() (buckets []types.Bucket, err error) {
	output, err := s.S3Client.ListBuckets(context.Background(), &s3.ListBucketsInput{})
	if err != nil {
		return buckets, err
	}
	// for _, bucket := range output.Buckets {
	// fmt.Println(*bucket.Name)
	// }
	return output.Buckets, err
}

// CreateBucket 버킷 생성하기
func (s *S3Info) CreateBucket(bucketName string, region types.BucketLocationConstraint) (*s3.CreateBucketOutput, error) {
	return s.S3Client.CreateBucket(context.Background(), &s3.CreateBucketInput{
		Bucket: &bucketName,
		CreateBucketConfiguration: &types.CreateBucketConfiguration{
			LocationConstraint: region,
		},
	})
}

// DeleteBucket deletes a bucket. The bucket must be empty or an error is returned.
func (s *S3Info) DeleteBucket() (*s3.DeleteBucketOutput, error) {
	return s.S3Client.DeleteBucket(context.Background(), &s3.DeleteBucketInput{
		Bucket: aws.String(s.BucketName)})
}

// CopyObject copies an object in a bucket to a subfolder in the same bucket.
func (s *S3Info) CopyObject(targetPath string, destPath string) (*s3.CopyObjectOutput, error) {
	// 중요!! CopySource escape 해야 함.
	targetPath = PathEscape(targetPath)
	return s.S3Client.CopyObject(context.Background(), &s3.CopyObjectInput{
		Bucket:     aws.String(s.BucketName),
		CopySource: aws.String(fmt.Sprintf("%v/%v", s.BucketName, targetPath)),
		Key:        aws.String(destPath),
	})
}

// CopyObjectFilterEmptyPath copies an object in a bucket to a subfolder in the same bucket.
func (s *S3Info) CopyObjectFilterEmptyPath(targetPath string, destPath string) (*s3.CopyObjectOutput, error) {
	// 중요!! CopySource escape 해야 함.
	targetPath = PathEscapeEmpty(targetPath)
	return s.S3Client.CopyObject(context.Background(), &s3.CopyObjectInput{
		Bucket:     aws.String(s.BucketName),
		CopySource: aws.String(fmt.Sprintf("%v/%v", s.BucketName, targetPath)),
		Key:        aws.String(destPath),
	})
}

// GetBucketNPathForUrl full url 로부터 버킷명과 디렉토리 가져오기
func GetBucketNPathForUrl(inputUrl string) (bucket, outputPath string) {
	var (
		inputSlice, inputDomain []string
	)

	inputSlice = strings.Split(inputUrl, "/")
	outputPath = path.Join(inputSlice[3:]...)
	inputDomain = strings.Split(inputSlice[2], ".")
	bucket = inputDomain[0]

	return
}

// CopyObjectToDifferentBucket 원본 url과 다른 버킷의 destPath로 복사
func (s *S3Info) CopyObjectToDifferentBucket(targetFullUrl string, destPath, destBucketName string) (*s3.CopyObjectOutput, error) {
	var (
		targetPath       string
		targetBucketName string
	)

	// full url 로부터 버킷명과 디렉토리 가져오기
	targetBucketName, targetPath = GetBucketNPathForUrl(targetFullUrl)

	// 중요!! CopySource escape 해야 함.
	targetPath = PathEscape(targetPath)
	return s.S3Client.CopyObject(context.Background(), &s3.CopyObjectInput{
		Bucket:     aws.String(destBucketName),
		CopySource: aws.String(fmt.Sprintf("%v/%v", targetBucketName, targetPath)),
		Key:        aws.String(destPath),
	})
}

// CopyAllFilesDir 디렉토리 내 모든 파일 이동
func (s *S3Info) CopyAllFilesDir(targetDir string, destDir string) (err error) {
	var (
		filesInTarget []string
		targetSlice   []string
	)

	// pTargetPath 내의 파일목록 가져오기
	filesInTarget, err = s.GetItems(targetDir + "/")
	if filesInTarget == nil || err != nil {
		return
	}
	PrintLog(nil, bcncommon.SystemLogDebug, "CopyAllFilesDir --> len(filesInTarget)", len(filesInTarget))
	PrintLog(nil, bcncommon.SystemLogDebug, "CopyAllFilesDir --> filesInTarget", filesInTarget)

	for _, v := range filesInTarget {
		targetSlice = strings.Split(v, "/")
		// 하위 디렉토리는 제외하도록 필터링
		if strings.Compare(targetDir, path.Join(targetSlice[:len(targetSlice)-1]...)) == 0 {
			v = PathEscape(v)
			_, err = s.S3Client.CopyObject(context.Background(), &s3.CopyObjectInput{
				Bucket:     aws.String(s.BucketName),
				CopySource: aws.String(fmt.Sprintf("%v/%v", s.BucketName, v)),
				Key:        aws.String(destDir + "/" + targetSlice[len(targetSlice)-1]),
			})

			if err != nil {
				return
			}
		}
	}

	return
}

// DeleteObject delete a list of object from a bucket.
func (s *S3Info) DeleteObject(targetUrl string) (*s3.DeleteObjectOutput, error) {
	return s.S3Client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(targetUrl),
	})
}

// DeleteObject delete a list of object from a bucket.
func DeleteObject(BucketName, targetUrl string) (rslt bool, errCd, errMsg string) {
	var bckDmn string
	bckDmn = "https://" + BucketName + ".s3.ap-northeast-2.amazonaws.com/"
	targetUrl = strings.ReplaceAll(targetUrl, bckDmn, "")

	imageS3Client := AwsS3Client()

	_, err := imageS3Client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: aws.String(BucketName),
		Key:    aws.String(targetUrl),
	})

	if err != nil {
		return false, "", err.Error()
	}

	return true, "", ""
}

// DeleteObjects deletes a list of objects from a bucket.
func (s *S3Info) DeleteObjects(objectDirs []string) (*s3.DeleteObjectsOutput, error) {
	var objectIds []types.ObjectIdentifier
	for _, key := range objectDirs {
		objectIds = append(objectIds, types.ObjectIdentifier{Key: aws.String(key)})
	}
	return s.S3Client.DeleteObjects(context.Background(), &s3.DeleteObjectsInput{
		Bucket: aws.String(s.BucketName),
		Delete: &types.Delete{Objects: objectIds},
	})
}

// DeleteAll
// TODO 검증필요
func (s *S3Info) DeleteAll(awsBucketName, awsDirectory string) (err error) {
	var (
		objects *s3.ListObjectsV2Output
		object  types.Object
	)

	// 삭제할 디렉토리 내의 객체들을 가져옴
	objects, err = s.S3Client.ListObjectsV2(context.Background(),
		&s3.ListObjectsV2Input{
			Bucket: aws.String(awsBucketName),
			Prefix: aws.String(awsDirectory + "/"),
		})

	if err != nil {
		fmt.Println("Failed to list objects in the directory:", err)
		return
	}

	// 객체들을 삭제
	for _, object = range objects.Contents {
		_, err = s.S3Client.DeleteObject(context.Background(),
			&s3.DeleteObjectInput{
				Bucket: aws.String(awsBucketName),
				Key:    object.Key,
			})

		if err != nil {
			fmt.Println("Failed to delete object:", err)
			return
		}
	}

	// 디렉토리 자체를 삭제 (S3에는 디렉토리 자체가 저장되지 않으므로 개별 객체만 삭제합니다)
	_, err = s.S3Client.DeleteObject(context.Background(),
		&s3.DeleteObjectInput{
			Bucket: aws.String(awsBucketName),
			Key:    aws.String(awsDirectory + "/"),
		})

	if err != nil {
		fmt.Println("Failed to delete the directory:", err)
		return
	}

	return
}

// MoveObjectName : MoveObject 과 동일하지만, 목적파일의 이름을 pDestNameWithoutExt로 사용자화할 수 있음.
// @Summary : MoveObject 와 달리 단발성으로 복사 후 원본삭제. 복사 + 삭제 = 이동
// @Description : 해당 경로 내 오브젝트가 존재하지 않으면 오류. 한 트랜잭션에서 한 디렉토리에 대하여 다수 파일의 이동은 MoveAllObjectsInDirectory() 이용
// 예시)
// pTargetUrl : "https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700003/CA01000001/M6520914238443440563/random/스크린샷 2022-12-12 오전 11.06.03.png"
// pDestDirs : 버킷네임을 지외한 복사 목적지의 경로의 디렉토리 명들
//
//	댓글 이미지의 경우 예시) 파일업로드코드,	카르텔번호,	게시번호,	게시물투표번호,	댓글번호
func (s *S3Info) MoveObjectName(pTargetUrl string, pDestDirs ...string) (destFileUrl string, err error) {
	var (
		delObjs                                           []string
		targetPath, targetDir, targetObjectName, destPath string
		exists                                            bool
	)

	// 해당 파일 존재 유무 확인
	targetPath, targetDir, targetObjectName, exists, err = s.ExistsObject(pTargetUrl)
	if err != nil {
		return
	}
	if !exists {
		err = errors.New("not exists file")
		return
	}

	// uri 를 제외한 목적지 경로
	destPath = strings.Join(pDestDirs, "/") + "/" + targetObjectName

	// 임시디렉토리 파일을 명명규칙에 따른 디렉토리로 복제
	_, err = s.CopyObject(targetPath, destPath)
	if err != nil {
		return
	}

	// 임시파일 및 디렉토리 삭제
	delObjs = []string{targetPath, targetDir + "/"}
	_, err = s.DeleteObjects(delObjs)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "MoveObjectName", "임시 디렉토리 삭제 오류", err)
		err = nil
	}

	destFileUrl = s.GetBucketDomainUri() + "/" + destPath

	return
}

// MoveAllObjectsInDirectory copies objects in a bucket to a sub-folder in the same bucket.
// @Summary : 해당 디렉토리 내의 모든 오브젝트를 이동
// @Description : 해당 경로 내 오브젝트가 존재하지 않으면 오류
func (s *S3Info) MoveAllObjectsInDirectory(pTargetPath string, pDestPath string) (success bool, err error) {
	var (
		targetPath    string
		filesInTarget []string
		delObjs       []string
	)

	// pTargetPath 내의 파일목록 가져오기
	filesInTarget, err = s.GetItems(pTargetPath + "/")
	if filesInTarget == nil || err != nil {
		return
	}
	if len(filesInTarget) < 1 {
		err = errors.New("해당 디렉토리 내에 이동할 대상 파일이 없습니다.")
		return
	}

	// 목적지디렉토리 파일을 모두 백업디렉토리로 백업

	// 모든 파일들을 목적지디렉토리로 복제
	for _, v := range filesInTarget {
		// pTmpFileUrl의 도메인만을 제거한 경로
		targetPath = strings.ReplaceAll(v, s.GetBucketDomainUri()+"/", "")
		_, err = s.CopyObject(targetPath, pDestPath)
		if err != nil {
			return
		}
		delObjs = append(delObjs, targetPath)
	}

	// 복제된 파일 모두 삭제
	if len(delObjs) > 0 {
		_, err = s.DeleteObjects(delObjs)
		PrintLog(nil, bcncommon.SystemLogDebug, "MoveObjectName", "임시 디렉토리 삭제 오류", err)
		err = nil
	}

	success = true
	return
}

// ExistsObject :
// @Summary : 해당 경로에 오브젝트 존재여부 확인
// @Description : 해당 경로 내 오브젝트가 존재하지 않으면 오류
// targetPath - 요청파라미터의 도메인을 제외한 경로(오브젝트명 포함)
// targetDir - 요청파라미터의 도메인, 오브젝트명을 제외한 순수 경로
// targetObjectName - 파라미터의 도메인, 경로를 제외한 순수 오브젝트명
func (s *S3Info) ExistsObject(pTargetUrl string) (targetPath, targetDir, targetObjectName string, exists bool, err error) {
	var (
		targetPathSlice    []string
		lenTargetPathSlice int
		filesInTarget      []string
	)

	// pTmpFileUrl의 도메인만을 제거한 경로
	targetPath = strings.ReplaceAll(pTargetUrl, s.GetBucketDomainUri()+"/", "")
	targetPathSlice = strings.Split(targetPath, "/")
	lenTargetPathSlice = len(targetPathSlice)
	// pTmpFileUrl의 도메인 및 파일명을 제외한 경로만 추출
	targetDir = strings.Join(targetPathSlice[:(lenTargetPathSlice-1)], "/")

	// pTmpFileUrl의 파일명만 추출하고 한글을 유니코드로 변경
	targetObjectName = targetPathSlice[lenTargetPathSlice-1]

	filesInTarget, err = s.GetItems(targetDir + "/")
	if filesInTarget == nil || err != nil {
		return
	}

	// 해당 파일명 존재 유무 확인
	if !ContainsStringInSlice(filesInTarget, targetDir+"/"+targetObjectName) {
		// 파일이 존재하지 않음
		err = errors.New("not exists object")
		return
	}

	exists = true

	return
}

// HeadObject
// @Summary 오브젝트의 헤더정보 가져오기
// @Description
// example
// tmp = strings.ReplaceAll(u.FileLogicPath, s3Info.GetBucketDomainUri()+"/", "")
// ho1, err = s3Info.HeadObject(tmp)
func (s *S3Info) HeadObject(pTargetUrl string) (*s3.HeadObjectOutput, error) {
	return s.S3Client.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(pTargetUrl),
	})
}

// GetContentType S3에서 파일을 읽어들여 컨텐츠 타입을 판별하는 함수
func (s *S3Info) GetContentType(pTargetUrl string) (string, error) {
	// S3에서 객체 가져오기
	resp, err := s.S3Client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(pTargetUrl),
	})

	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// 객체 내용을 읽어들여 바이트 슬라이스로 저장
	objectBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// 바이트 슬라이스에서 컨텐츠 타입을 추출
	contentType := http.DetectContentType(objectBytes)

	return contentType, nil
}

// NftCardMove : S3 NFT Card 이미지 를 대상 이미지 폴더로 이동
// @Summary
// @Description
func NftCardMove(pNftCrdDvCd string, pOrgFldr string, pTgtFldr string) (result bool, imgUrl string, errCd string, errMsg string) {

	// AWS S3 Client 생성
	// s3Client := AwsS3Client()
	// s3Client.CopyObject()

	// uploader := manager.NewUploader(s3Client)
	// uploadOutput, err := uploader.Upload(context.Background(), &s3.PutObjectInput{
	// Bucket: aws.String(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
	// Key:    aws.String(bucketUrl + "/" + upldFileHeadr.Filename),
	// Body:   upldFile,
	// })
	// if err != nil {
	// // 오류 회신
	// c.JSON(http.StatusOK, gin.H{
	// 	bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
	// 	bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
	// })
	// return
	// }
	//
	// utility.PrintLog(bcncommon.SystemLogDebug, "ApndFileReg->uploadOutput", uploadOutput)
	//
	// apndFileRegUrlReplyInfo.FileUrl = uploadOutput.Location

	return true, "", "", ""
}

package utility

// reference https://github.com/tae2089/goAws/blob/main/s3/s3.go

import (
	bcncommon "bcapi/com/bizconst/common"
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
	"os"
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

func (s *S3Info) GetBucketDomainUri() string {
	return "https://" + s.BucketName + ".s3." + s.AwsS3Region + ".amazonaws.com"
}

func (s *S3Info) GetFullUrlOfPath(path string) string {
	return s.GetBucketDomainUri() + "/" + path
}

func NewS3InfoByDefault(bucketName string) *S3Info {
	s := &S3Info{
		AwsS3Region: GetConfig().AwsBucketInfoAwsRegion,
		BucketName:  bucketName,
	}

	s.SetConfigByDefault()
	return s
}

func NewS3InfoByProfile(awsProfileName, bucketName string) *S3Info {
	s := &S3Info{
		AwsS3Region:    GetConfig().AwsBucketInfoAwsRegion,
		AwsProfileName: awsProfileName,
		BucketName:     bucketName,
	}

	s.SetConfigByProfile()
	return s
}

func NewS3InfoByKey(bucketName string) *S3Info {
	s := &S3Info{
		AwsS3Region:  GetConfig().AwsBucketInfoAwsRegion,
		AwsAccessKey: GetConfig().AwsBucketInfoAwsAccessKey,
		AwsSecretKey: GetConfig().AwsBucketInfoAwsSecretKey,
		BucketName:   bucketName,
	}

	s.SetConfigByKey()
	return s
}

func (s *S3Info) SetBucketName(bucketName string) {
	s.BucketName = bucketName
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
func (s *S3Info) UploadFile(file io.Reader, filename string) (*manager.UploadOutput, error) {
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
func (s *S3Info) UploadFileByFileName(targetFilename, destFileName, destDir string) (*manager.UploadOutput, error) {
	file, err := os.ReadFile(targetFilename)
	if err != nil {
		return nil, err
		//panic(err)
	}
	uploader := manager.NewUploader(s.S3Client)
	return uploader.Upload(context.TODO(), &s3.PutObjectInput{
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
	_, err = downloader.Download(context.TODO(), fd,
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
	_, err = downloader.Download(context.TODO(), fd,
		&s3.GetObjectInput{
			Bucket: &s.BucketName,
			Key:    &key,
		})
	return err
}

// GetItems File List 불러오기. 버킷안에 있는 Objects 확인할때 사용. path = 경로 + 파일명 (도메인 제외)
func (s *S3Info) GetItems(path string) (files []string, err error) {
	paginator := s3.NewListObjectsV2Paginator(s.S3Client, &s3.ListObjectsV2Input{
		Bucket: &s.BucketName,
		Prefix: aws.String(path),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.TODO())
		if err != nil {
			return files, err
		}
		for _, obj := range page.Contents {
			// key는 utf-8 이므로 DB에 유니코드로 된 경로와 비교하려면 escape 해야 함.
			if strings.Compare(path, aws.ToString(obj.Key)) != 0 {
				//// 첨부파일 등록시 url.PathUnescape(uploadOutput.Location) 하지 않았다면 여기서 escape 해줘야 프론트에서 받은 unicode 로 된 url 과 비교하여 같은 것을 찾을 수가 있음
				//files = append(files, PathToUnicode(aws.ToString(obj.Key)))
				files = append(files, aws.ToString(obj.Key))
			}
		}
	}
	return files, err
}

// GetBucketList 버킷 리스트 확인
func (s *S3Info) GetBucketList() (buckets []types.Bucket, err error) {
	output, err := s.S3Client.ListBuckets(context.TODO(), &s3.ListBucketsInput{})
	if err != nil {
		return buckets, err
	}
	//for _, bucket := range output.Buckets {
	// fmt.Println(*bucket.Name)
	//}
	return output.Buckets, err
}

// CreateBucket 버킷 생성하기
func (s *S3Info) CreateBucket(bucketName string, region types.BucketLocationConstraint) (*s3.CreateBucketOutput, error) {
	return s.S3Client.CreateBucket(context.TODO(), &s3.CreateBucketInput{
		Bucket: &bucketName,
		CreateBucketConfiguration: &types.CreateBucketConfiguration{
			LocationConstraint: region,
		},
	})
}

// DeleteBucket deletes a bucket. The bucket must be empty or an error is returned.
func (s *S3Info) DeleteBucket() (*s3.DeleteBucketOutput, error) {
	return s.S3Client.DeleteBucket(context.TODO(), &s3.DeleteBucketInput{
		Bucket: aws.String(s.BucketName)})
}

// CopyObject copies an object in a bucket to a subfolder in the same bucket.
func (s *S3Info) CopyObject(targetPath string, destPath string) (*s3.CopyObjectOutput, error) {
	return s.S3Client.CopyObject(context.TODO(), &s3.CopyObjectInput{
		Bucket:     aws.String(s.BucketName),
		CopySource: aws.String(fmt.Sprintf("%v/%v", s.BucketName, targetPath)),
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
	if err != nil {
		return
	}
	PrintLog(nil, bcncommon.SystemLogDebug, "CopyAllFilesDir --> len(filesInTarget)", len(filesInTarget))
	PrintLog(nil, bcncommon.SystemLogDebug, "CopyAllFilesDir --> filesInTarget", filesInTarget)

	for _, v := range filesInTarget {
		targetSlice = strings.Split(v, "/")
		_, err = s.S3Client.CopyObject(context.TODO(), &s3.CopyObjectInput{
			Bucket:     aws.String(s.BucketName),
			CopySource: aws.String(fmt.Sprintf("%v/%v", s.BucketName, v)),
			Key:        aws.String(destDir + "/" + targetSlice[len(targetSlice)-1]),
		})

		if err != nil {
			return
		}
	}

	return
}

// DeleteObject delete a list of object from a bucket.
func (s *S3Info) DeleteObject(targetUrl string) (*s3.DeleteObjectOutput, error) {
	return s.S3Client.DeleteObject(context.TODO(), &s3.DeleteObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(targetUrl),
	})
}

// DeleteObjects deletes a list of objects from a bucket.
func (s *S3Info) DeleteObjects(objectDirs []string) (*s3.DeleteObjectsOutput, error) {
	var objectIds []types.ObjectIdentifier
	for _, key := range objectDirs {
		objectIds = append(objectIds, types.ObjectIdentifier{Key: aws.String(key)})
	}
	return s.S3Client.DeleteObjects(context.TODO(), &s3.DeleteObjectsInput{
		Bucket: aws.String(s.BucketName),
		Delete: &types.Delete{Objects: objectIds},
	})
}

// MoveObjectName : MoveObject 과 동일하지만, 목적파일의 이름을 pDestNameWithoutExt로 사용자화할 수 있음.
// @Summary : MoveObject 와 달리 단발성으로 복사 후 원본삭제. 복사 + 삭제 = 이동
// @Description : 해당 경로 내 오브젝트가 존재하지 않으면 오류. 한 트랜잭션에서 한 디렉토리에 대하여 다수 파일의 이동은 MoveAllObjectsInDirectory() 이용
// @Param pTargetUrl string, pDestNameWithoutExt string, pDestDirs ...string
// 예시)
// pTargetUrl : "https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700003/CA01000001/M6520914238443440563/random/스크린샷 2022-12-12 오전 11.06.03.png"
// pDestDirs : 버킷네임을 지외한 복사 목적지의 경로의 디렉토리 명들
// 		댓글 이미지의 경우 예시) 파일업로드코드,	카르텔번호,	게시번호,	게시물투표번호,	댓글번호
// @Return destFileUrl string, err error
func (s *S3Info) MoveObjectName(pTargetUrl string, pDestNameWithoutExt string, pDestDirs ...string) (destFileUrl string, err error) {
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

	if len(pDestNameWithoutExt) > 0 {
		// pDestNameWithoutExt 가 빈문자열이 아닌 경우 파일명은 pDestNameWithoutExt, pTargetUrl과 동일한 확장자 사용
		// targetPath의 확장자만 추출
		targetPathSlice := strings.Split(pTargetUrl, ".")
		// 파일 복제 최종 위치
		destPath = strings.Join(pDestDirs, "/") + "/" + pDestNameWithoutExt + "." + targetPathSlice[len(targetPathSlice)-1]
	} else {
		// pDestNameWithoutExt 가 "" 빈문자열인 경우 pTargetUrl과 동일한 파일명 사용
		destPath = strings.Join(pDestDirs, "/") + "/" + targetObjectName
	}

	// 임시디렉토리 파일을 명명규칙에 따른 디렉토리로 복제
	targetPath = PathEscape(targetPath)
	destPath = PathEscape(destPath)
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

	// path.Join() 은 uri의 https:// --> https:/ 로 저장되므로 사용해서는 안됨
	// ExistsObject()에서 unescape를 했기 때문에 DB에 저장할 경로는 다시 escape 로 반환해주어야 함.
	destFileUrl = s.GetBucketDomainUri() + "/" + PathEscape(destPath)
	//destFileUrl = s.GetBucketDomainUri() + "/" + destPath
	//destFileUrl = bytes.NewBuffer(norm.NFC.Bytes(bytes.NewBufferString(destFileUrl).Bytes())).String()

	return
}

// MoveAllObjectsInDirectory copies objects in a bucket to a sub-folder in the same bucket.
// @Summary : 해당 디렉토리 내의 모든 오브젝트를 이동
// @Description : 해당 경로 내 오브젝트가 존재하지 않으면 오류
// @Param pTargetUrl string, pDestPath string
// @Return err error
func (s *S3Info) MoveAllObjectsInDirectory(pTargetPath string, pDestPath string) (success bool, err error) {
	var (
		targetPath    string
		filesInTarget []string
		delObjs       []string
	)

	// pTargetPath 내의 파일목록 가져오기
	filesInTarget, err = s.GetItems(pTargetPath + "/")
	if err != nil {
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
// @Param pTargetUrl string
// @Return targetPath, targetDir, targetObjectName string, err error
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
	//targetPath = strings.ReplaceAll(pTargetUrl, s.GetBucketDomainUri()+"/", "")
	targetPath, err = PathUnescape(strings.ReplaceAll(pTargetUrl, s.GetBucketDomainUri()+"/", ""))
	if err != nil {
		return
	}
	targetPathSlice = strings.Split(targetPath, "/")
	lenTargetPathSlice = len(targetPathSlice)
	// pTmpFileUrl의 도메인 및 파일명을 제외한 경로만 추출
	targetDir = strings.Join(targetPathSlice[:(lenTargetPathSlice-1)], "/")

	// pTmpFileUrl의 파일명만 추출하고 한글을 유니코드로 변경
	targetObjectName = targetPathSlice[lenTargetPathSlice-1]

	filesInTarget, err = s.GetItems(targetDir + "/")
	if err != nil {
		return
	}

	//fmt.Println("targetPath : ", targetPath)
	//fmt.Println("targetPathSlice : ", targetPathSlice)
	//fmt.Println("filesInTarget : ", filesInTarget)
	//
	//target := targetDir + "/" + targetObjectName
	//fmt.Println("target org : ", target)
	//
	////target = base64.StdEncoding.EncodeToString(bytes.NewBufferString(target).Bytes())
	////fiResultVal, err := base64.StdEncoding.DecodeString(string(target))
	////if err != nil {
	////	fmt.Println(err)
	////	return
	////}
	//target = bytes.NewBuffer(norm.NFC.Bytes(bytes.NewBufferString(target).Bytes())).String()
	//fmt.Println("target : ", string(target))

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
// @Param pTargetUrl string (도메인을 제외한 경로 + 파일명)
// @Return *s3.HeadObjectOutput, error
// example
// tmp = strings.ReplaceAll(u.FileLogicPath, s3Info.GetBucketDomainUri()+"/", "")
// ho1, err = s3Info.HeadObject(tmp)
func (s *S3Info) HeadObject(pTargetUrl string) (*s3.HeadObjectOutput, error) {
	return s.S3Client.HeadObject(context.TODO(), &s3.HeadObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(pTargetUrl),
	})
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
	// Bucket: aws.String(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
	// Key:    aws.String(bucketUrl + "/" + upldFileHeadr.Filename),
	// Body:   upldFile,
	//})
	//if err != nil {
	// // 오류 회신
	// c.JSON(http.StatusOK, gin.H{
	// 	bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
	// 	bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
	// })
	// return
	//}
	//
	//utility.PrintLog(bcncommon.SystemLogDebug, "ApndFileReg->uploadOutput", uploadOutput)
	//
	//apndFileRegUrlReplyInfo.FileUrl = uploadOutput.Location

	return true, "", "", ""
}

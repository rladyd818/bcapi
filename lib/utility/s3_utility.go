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
	"log"
	"net/url"
	"os"
	"path"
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

func (s *S3Info) GetBucketDomainUri() string {
	return "https://" + s.BucketName + ".s3." + s.AwsS3Region + ".amazonaws.com"
	//return "https://s3." + s.AwsS3Region + ".amazonaws.com/"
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
func (s *S3Info) UploadFileByFileName(originalFilename, fileName, preFix string) (*manager.UploadOutput, error) {
	file, err := os.ReadFile(originalFilename)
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

// GetItems File List 불러오기. 버킷안에 있는 Objects 확인할때 사용
func (s *S3Info) GetItems(prefix string) (files []string, err error) {
	paginator := s3.NewListObjectsV2Paginator(s.S3Client, &s3.ListObjectsV2Input{
		Bucket: &s.BucketName,
		Prefix: aws.String(prefix),
	})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.TODO())
		if err != nil {
			return files, err
		}
		for _, obj := range page.Contents {
			if strings.Compare(prefix, aws.ToString(obj.Key)) != 0 {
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
	//	fmt.Println(*bucket.Name)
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
func (s *S3Info) CopyObject(pTargetUrl string, pDestUrl string) (*s3.CopyObjectOutput, error) {
	return s.S3Client.CopyObject(context.TODO(), &s3.CopyObjectInput{
		Bucket:     aws.String(s.BucketName),
		CopySource: aws.String(url.PathEscape(fmt.Sprintf("%v/%v", s.BucketName, pTargetUrl))),
		Key:        aws.String(pDestUrl),
	})
}

// DeleteObject delete a list of object from a bucket.
func (s *S3Info) DeleteObject(targetUrl string) (*s3.DeleteObjectOutput, error) {
	return s.S3Client.DeleteObject(context.TODO(), &s3.DeleteObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(targetUrl),
	})
}

// DeleteObjects deletes a list of objects from a bucket.
func (s *S3Info) DeleteObjects(objectKeys []string) (*s3.DeleteObjectsOutput, error) {
	var objectIds []types.ObjectIdentifier
	for _, key := range objectKeys {
		objectIds = append(objectIds, types.ObjectIdentifier{Key: aws.String(key)})
	}
	return s.S3Client.DeleteObjects(context.TODO(), &s3.DeleteObjectsInput{
		Bucket: aws.String(s.BucketName),
		Delete: &types.Delete{Objects: objectIds},
	})
}

// MoveObject : pTargetObjectUrl 을  pDestDirs 디렉토리로 이동 후 pTargetObjectUrl 파일을 삭제, pTargetObjectUrl 디렉토리를 삭제
// @Summary : 각 API 별로 명명규칙에 해당하는 디렉토리로 임시디렉토리에 올린 파일을 복제, 임시디렉토리의 파일은 삭제
// @Description
// 첨부파일 저장 프로세스
//  1. 프론트 -> 백엔드 : 'COM-05-004	첨부 파일 등록 (multipart/form-data)' 으로 프론트에서 파일을 업로드
//     백엔드 : 해당 임시디렉토리에 파일을 저장 후 해당 파일경로 반환
//  2. 프론트 : 각 파일을 저장하는 API 들을 호출
//     백엔드 : 각 API 별로 명명규칙에 해당하는 디렉토리로 임시디렉토리에 올린 파일을 복제, 임시디렉토리의 파일은 삭제
//
// @Param pTargetObjectUrl string, pDestDirs ...string
// 예시)
//	pTargetObjectUrl : "https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700003/CA01000001/M6520914238443440563/random/스크린샷 2022-12-12 오전 11.06.03.png"
//	pDestDirs : 버킷네임을 지외한 복사 목적지의 경로의 디렉토리 명들
//			댓글 이미지의 경우 예시) 파일업로드코드,	카르텔번호,	게시번호,	게시물투표번호,	댓글번호
//
// sample)
// s3 정보
// s3Info = utility.S3Info{
// AwsS3Region:  useConfig.AwsBucketInfoAwsRegion,
// AwsAccessKey: useConfig.AwsBucketInfoAwsAccessKey,
// AwsSecretKey: useConfig.AwsBucketInfoAwsSecretKey,
// BucketName:   useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile],
// }
//
// // s3 설정
// err = s3Info.SetConfigByKey()
// if err != nil {
// enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> s3Info.SetConfigByKey", bcncommon.E000100007, bcncommon.E000100007Caus, bcncommon.E000100007Msg, err)
// return reply, false, enc.Code(), enc.Msg()
// }
// postFile.FileLogicPath, err = s3Info.MoveObject(v.PostFileUrl, "CM00700003", cartPost.BltnNo)
//
// @Return targetUrl string, err error
func (s *S3Info) MoveObject(pTargetObjectUrl string, pDestDirs ...string) (destFileUrl string, err error) {
	var (
		delObjs                                     []string
		targetPath, targetUrlPath, targetObjectName string
		exists                                      bool
	)

	// 해당 파일 존재 유무 확인
	targetPath, targetUrlPath, targetObjectName, exists, err = s.ExistsObject(pTargetObjectUrl)
	if err != nil {
		destFileUrl = ""
		return
	}
	if !exists {
		destFileUrl = ""
		errors.New("not exists file")
		return
	}

	// 파일 복제 최종 위치
	destFileUrl = strings.Join(pDestDirs, "/") + "/" + targetObjectName

	// 임시디렉토리 파일을 명명규칙에 따른 디렉토리로 복제
	_, err = s.CopyObject(targetPath, destFileUrl)
	if err != nil {
		destFileUrl = ""
		return
	}

	// 임시파일 및 디렉토리 삭제
	delObjs = []string{targetPath, targetUrlPath + "/"}
	_, err = s.DeleteObjects(delObjs)
	if err != nil {
		destFileUrl = ""
		return
	}

	destFileUrl, err = url.PathUnescape(path.Join(s.GetBucketDomainUri(), destFileUrl))

	return
}

// MoveObjectName : MoveObject 과 동일하지만, 목적파일의 이름을 pDestName로 사용자화할 수 있음
func (s *S3Info) MoveObjectName(pTargetObjectUrl string, pDestName string, pDestDirs ...string) (destFileUrl string, err error) {
	var (
		delObjs                                     []string
		targetPath, targetUrlPath, targetObjectName string
		exists                                      bool
	)

	// 해당 파일 존재 유무 확인
	targetPath, targetUrlPath, targetObjectName, exists, err = s.ExistsObject(pTargetObjectUrl)
	if err != nil {
		destFileUrl = ""
		return
	}
	if !exists {
		destFileUrl = ""
		errors.New("not exists file")
		return
	}

	// 파일 복제 최종 위치
	destFileUrl = strings.Join(pDestDirs, "/") + "/" + targetObjectName

	// 임시디렉토리 파일을 명명규칙에 따른 디렉토리로 복제
	_, err = s.CopyObject(targetPath, destFileUrl)
	if err != nil {
		destFileUrl = ""
		return
	}

	// 임시파일 및 디렉토리 삭제
	delObjs = []string{targetPath, targetUrlPath + "/"}
	_, err = s.DeleteObjects(delObjs)
	if err != nil {
		destFileUrl = ""
		return
	}

	pDestName = strings.Join(pDestDirs, "/") + "/" + pDestName
	destFileUrl, err = url.PathUnescape(path.Join(s.GetBucketDomainUri(), pDestName))

	return
}

// MoveObjects copies objects in a bucket to a subfolder in the same bucket.
func (s *S3Info) MoveObjects(pTargetPath string, pDestPath string) (err error) {
	var (
		targetUrl     string
		filesInTarget []string
		delObjs       []string
	)

	// pTargetPath 내의 파일목록 가져오기
	filesInTarget, err = s.GetItems(pTargetPath + "/")

	// 모두 복제
	for _, v := range filesInTarget {
		// pTmpFileUrl의 도메인만을 제거한 경로
		targetUrl = strings.ReplaceAll(v, s.GetBucketDomainUri()+"/", "")
		_, err = s.CopyObject(targetUrl, pDestPath)
		if err != nil {
			return err
		}
		delObjs = append(delObjs, targetUrl)
	}

	// 복제된 파일 모두 삭제
	if len(delObjs) > 0 {
		_, err = s.DeleteObjects(delObjs)
		if err != nil {
			return err
		}
	}
	return err
}

// ExistsObject :
// @Summary : 해당 경로에 오브젝트 존재여부 확인
// @Description : 해당 경로 내 오브젝트가 존재하지 않으면 오류
// @Param
// targetUrlPath string - 도메인을 제외한 순수 path
// targetObjectName string - 확인하고자 하는 오브젝트의 path + name
// @Return targetPath, targetUrlPath, targetObjectName string, err error
// targetPath - 요청파라미터의 도메인을 제외한 경로(오브젝트명 포함)
// targetUrlPath - 요청파라미터의 도메인, 오브젝트명을 제외한 순수 경로
// targetObjectName - 파라미터의 도메인, 경로를 제외한 순수 오브젝트명
func (s *S3Info) ExistsObject(pTargetObjectUrl string) (targetPath, targetUrlPath, targetObjectName string, exists bool, err error) {
	var (
		targetPathSlice    []string
		lenTargetPathSlice int
		filesInTarget      []string
	)

	// pTmpFileUrl의 도메인만을 제거한 경로
	targetPath = strings.ReplaceAll(pTargetObjectUrl, s.GetBucketDomainUri()+"/", "")
	targetPathSlice = strings.Split(targetPath, "/")
	lenTargetPathSlice = len(targetPathSlice)
	// pTmpFileUrl의 도메인 및 파일명을 제외한 경로만 추출
	targetUrlPath = strings.Join(targetPathSlice[:(lenTargetPathSlice-1)], "/")

	// pTmpFileUrl의 파일명만 추출
	targetObjectName = targetPathSlice[lenTargetPathSlice-1]

	filesInTarget, err = s.GetItems(targetUrlPath + "/")
	if err != nil {
		return
	}
	// 해당 파일명 존재 유무 확인
	if !ContainsStringInSlice(filesInTarget, path.Join(targetUrlPath, targetObjectName)) {
		// 파일이 존재하지 않음
		err = errors.New("not exists object")
		return
	}

	exists = true
	return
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

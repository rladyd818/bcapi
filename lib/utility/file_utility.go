package utility

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"bufio"
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	// "image"
	// "image/jpeg"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"cloud.google.com/go/storage"
	// "golang.org/x/oauth2/google"
	// cloudkms "google.golang.org/api/cloudkms/v1"
	"google.golang.org/api/option"
	"google.golang.org/appengine"
)

// CreateFile : CreateFile
func CreateFile(pFilePathAndName string) {
	file, err := os.Create(pFilePathAndName)

	if err != nil {
		// log.Fatalf("failed creating file: %s", err)
	}

	// Defer is used for purposes of cleanup like
	// closing a running file after the file has
	// been written and main //function has
	// completed execution
	defer file.Close()

	// len variable captures the length
	// of the string written to the file.
	len, err := file.WriteString("Welcome to GeeksforGeeks." +
		" This program demonstrates reading and writing" +
		" operations to a file in Go lang.")

	if err != nil {
		// log.Fatalf("failed writing to file: %s", err)
	}

	// Name() method returns the name of the
	// file as presented to Create() method.
	fmt.Printf("\nFile Name: %s", file.Name())
	fmt.Printf("\nLength: %d bytes", len)
}

// ReadFile :
func ReadFile() {

	fmt.Printf("\n\nReading a file in Go lang\n")
	fileName := "test.txt"

	// The ioutil package contains inbuilt
	// methods like ReadFile that reads the
	// filename and returns the contents.
	data, err := os.ReadFile("test.txt")
	if err != nil {
		// log.Panicf("failed reading data from file: %s", err)
	}
	fmt.Printf("\nFile Name: %s", fileName)
	fmt.Printf("\nSize: %d bytes", len(data))
	fmt.Printf("\nData: %s", data)

}

// FileCheck : FileCheck
func FileCheck(pFilePathAndName string) bool {
	if _, err := os.Stat(pFilePathAndName); err == nil {
		return false
	}
	return true
}

// UploadGcloudImg : 이미지 정보 구글 클라우드 저장
// @Summary
// @Description
func UploadGcloudImg(c *gin.Context, pHTMLFormName string, pFilesFlag bool, pPhFileNameUseFlag bool, pUploadPath string, pUploadFileName string, pExtension string) (result bool, filecnt int, errCd string) {

	var imageFound bool = false
	var iCNt int = 0

	// explicit("./keys/relserviceauthkey.json", "wish-quiz-project")

	if pFilesFlag {
		err := c.Request.ParseMultipartForm(32 << 20) // 32GB
		if err != nil {
			log.Println("out of memeory Error", err)
			return false, iCNt, ""
		}

		form := c.Request.MultipartForm
		files := form.File[pHTMLFormName]
		for i := range files {
			file, err := files[i].Open()
			if err != nil {
				c.String(http.StatusBadRequest, "file open err: %s", err.Error())
				return
			} else {
				imageFound = true
				iCNt++
			}
			defer file.Close()

			ctx := context.Background()
			client, err := storage.NewClient(ctx, option.WithCredentialsFile(bmlcommon.GetConfig().KeyFileGcloudServiceAuthKey))
			if err != nil {
				log.Println(bmlcommon.GetConfig().KeyFileGcloudServiceAuthKey+" failed to storage.NewClient", err)
				return false, iCNt, ""
			}

			sw := client.Bucket(bmlcommon.GetConfig().GcloudInfoStorageImgBucketNm).Object(pUploadPath + "/" + files[i].Filename).NewWriter(ctx)
			if _, err := io.Copy(sw, file); err != nil {
				log.Println("Could not write file", err)
				return false, iCNt, ""
			}

			if err := sw.Close(); err != nil {
				log.Println("Could not put file", err)
				return false, iCNt, ""
			}
		}
	} else {
		var fileName string = pUploadFileName

		if c.Request.Method != "POST" {
			log.Println("http.Error", http.StatusMethodNotAllowed)
			return false, iCNt, ""
		}

		ctx := appengine.NewContext(c.Request)
		client, err := storage.NewClient(ctx, option.WithCredentialsFile(bmlcommon.GetConfig().KeyFileGcloudServiceAuthKey))
		if err != nil {
			log.Println(bmlcommon.GetConfig().KeyFileGcloudServiceAuthKey+" failed to storage.NewClient", err)
			return false, iCNt, ""
		}

		// CacheControl = "public, max-age=86400"

		f, fh, err := c.Request.FormFile(pHTMLFormName)
		if err != nil {
			log.Println("Could not get file", err)
			return false, iCNt, ""
		} else {
			imageFound = true
			iCNt++
		}
		defer f.Close()

		if pPhFileNameUseFlag {
			fileName = fh.Filename
		} else {
			fileName = pUploadFileName
		}

		ctx, cancel := context.WithTimeout(ctx, time.Second*50)
		defer cancel()

		sw := client.Bucket(bmlcommon.GetConfig().GcloudInfoStorageImgBucketNm).Object(pUploadPath + "/" + fileName).NewWriter(ctx)
		if _, err := io.Copy(sw, f); err != nil {
			log.Println("Could not write file", err)
			return false, iCNt, ""
		}

		// max-age = 0, no-transform"
		// max-age=0, s-maxage=86400
		// sw.CacheControl = "public, max-age=0,  no-transform"
		// sw.CacheControl = "no-cache, max-age=0"
		// sw.Attrs().CacheControl = "public, max-age=0,  no-transform"
		// w.Header().Set("Cache-Control", "public, max-age=86400")

		sw.CacheControl = "private, max-age=0, no-transform"

		if err := sw.Close(); err != nil {
			log.Println("Could not put file", err)
			return false, iCNt, ""
		}

		u, _ := url.Parse("/" + bmlcommon.GetConfig().GcloudInfoStorageImgBucketNm + "/" + sw.Attrs().Name)
		log.Println("upload path", u.EscapedPath())
	}

	if !imageFound {
		log.Println("not found image file")
		return false, iCNt, ""
	}

	return true, iCNt, ""
}

// UploadMultipartGcloud : 구글 클라우드 저장
// @Summary
// @Description
func UploadMultipartGcloud(c *gin.Context, pHTMLFormName string, pUploadPath string) (result bool, fileDownloadURL string, fileName string, errCd string, errMsg string) {

	err := c.Request.ParseMultipartForm(32 << 20) // 32GB
	if err != nil {
		log.Println("out of memeory Error", err)
		return false, "", "", "", ""
	}

	if c.Request.Method != "POST" {
		log.Println("http.Error", http.StatusMethodNotAllowed)
		return false, "", "", "", ""
	}

	log.Println("KeyFileGcloudServiceAuthKey path", bmlcommon.GetConfig().KeyFileGcloudServiceAuthKey)

	ctx := appengine.NewContext(c.Request)
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(bmlcommon.GetConfig().KeyFileGcloudServiceAuthKey))
	if err != nil {
		log.Println(bmlcommon.GetConfig().KeyFileGcloudServiceAuthKey+" failed to storage.NewClient", err)
		return false, "", "", "", ""
	}

	f, fh, err := c.Request.FormFile(pHTMLFormName)
	if err != nil {
		log.Println("Could not get file", err)
		return false, "", "", "", ""
	}
	defer f.Close()

	localfileName := fh.Filename

	ctx, cancel := context.WithTimeout(ctx, time.Second*6000)
	defer cancel()

	sw := client.Bucket(bmlcommon.GetConfig().GcloudInfoStorageFileBucketNm).Object(pUploadPath + localfileName).NewWriter(ctx)
	if _, err := io.Copy(sw, f); err != nil {
		log.Println("Could not write file", err)
		return false, "", "", "", ""
	}

	if err := sw.Close(); err != nil {
		log.Println("Could not put file", err)
		return false, "", "", "", ""
	}

	u, _ := url.Parse("/" + bmlcommon.GetConfig().GcloudInfoStorageFileBucketNm + "/" + sw.Attrs().Name)
	log.Println("upload path", u.EscapedPath())

	return true, pUploadPath + localfileName, localfileName, "", ""
}

// UploadGcloudFile : 구글 클라우드 파일 저장
// @Summary
// @Description
func UploadGcloudFile(pLocalFilePath string, pUploadPath string, pUploadFileName string) (result bool, fileurl string, errCd string, errMsg string) {
	ctx := context.Background()
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(bmlcommon.GetConfig().KeyFileGcloudServiceAuthKey))
	if err != nil {
		return false, "", "", ""
	}
	defer client.Close()

	// Open local file.
	f, err := os.Open(pLocalFilePath)
	if err != nil {
		return true, "", "", ""
	}
	defer f.Close()

	ctx, cancel := context.WithTimeout(ctx, time.Second*50)
	defer cancel()

	// Upload an object with storage.Writer.
	wc := client.Bucket(bmlcommon.GetConfig().GcloudInfoStorageFileBucketNm).Object(pUploadPath + pUploadFileName).NewWriter(ctx)
	if _, err = io.Copy(wc, f); err != nil {
		return false, "", "", ""
	}
	if err := wc.Close(); err != nil {
		return false, "", "", ""
	}

	return true, "", "", ""
}

// DownloadFile downloads an object.
func DownloadFile(pURL string, pKey string, pBucketNm string) ([]byte, error) {
	ctx := context.Background()
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(pKey))
	if err != nil {
		return nil, fmt.Errorf("storage.NewClient: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(ctx, time.Second*50)
	defer cancel()

	rc, err := client.Bucket(pBucketNm).Object(pURL).NewReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("client.Bucket: %v", err)
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, fmt.Errorf("io.ReadAll: %v", err)
	}
	fmt.Fprintf(io.Discard, "Blob %v downloaded.\n", data)
	return data, nil
}

// DownloadWriteFile :
func DownloadWriteFile(c *gin.Context, pLocalFilePath string) {

	if !checkFileIsExist(pLocalFilePath) {
		File, err := os.Create(pLocalFilePath) // Create a file
		if err != nil {
			c.String(400, err.Error())
			return
		}
		buf := bufio.NewWriter(File) // Create a new Writer object
		buf.WriteString("test")
		buf.Flush()
		defer File.Close()
	}
	// Return to the file stream
	c.File(pLocalFilePath)
}

// Determine whether the file exists. Presents true. Does not exist, returns false.
func checkFileIsExist(filename string) bool {
	var exist = true
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		exist = false
	}
	return exist
}

// aws client에서 사용할 config 가져옴
func GetAwsConfig(accessKey string, secretKey string) (aws.Config, error) {
	creds := credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")
	return config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(creds),
		config.WithRegion(bmlcommon.GetConfig().AwsBucketInfoAwsRegion),
	)
}

// AWS s3.Client 생성
func AwsS3Client() *s3.Client {
	creds := credentials.NewStaticCredentialsProvider(bmlcommon.GetConfig().AwsBucketInfoAwsAccessKey, bmlcommon.GetConfig().AwsBucketInfoAwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
		config.WithRegion(bmlcommon.GetConfig().AwsBucketInfoAwsRegion),
	)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PSUpLoadFile->LoadDefaultConfig", err)
		return nil
	}

	return s3.NewFromConfig(cfg)
}

// AWS s3 PresignClient 생성
func AwsS3PresignClient() *s3.PresignClient {
	creds := credentials.NewStaticCredentialsProvider(bmlcommon.GetConfig().AwsBucketInfoAwsAccessKey, bmlcommon.GetConfig().AwsBucketInfoAwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
		config.WithRegion(bmlcommon.GetConfig().AwsBucketInfoAwsRegion),
	)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PSUpLoadFile->LoadDefaultConfig", err)
		return nil
	}

	return s3.NewPresignClient(s3.NewFromConfig(cfg))
}

// AWS S3 presigned 업로드 url
func AwsS3PresingnUpLoadFile(pAwsBucketName string, pKey string) (bool, string) {

	// AWS S3 PresignClient 생성
	s3Client := AwsS3PresignClient()

	// 업로드할 내용
	input := &s3.PutObjectInput{
		Bucket: aws.String(pAwsBucketName),
		Key:    aws.String(pKey),
	}

	// presign url 생성
	resp, err := s3Client.PresignPutObject(context.TODO(), input)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PSUpLoadFile->PresignPutObject", err)
		return false, ""
	}
	PrintLog(nil, bcncommon.SystemLogDebug, "PSUpLoadFile->resp.URL", resp.URL)

	return true, resp.URL
}

// AWS S3 presinged 다운로드 url
func AwsS3PresingnDownLoadFile(pAwsBucketName string, pKey string) (bool, string) {

	// AWS S3 PresignClient 생성
	s3Client := AwsS3PresignClient()

	// 다운로드 할 내용
	input := &s3.GetObjectInput{
		Bucket: aws.String(pAwsBucketName),
		Key:    aws.String(pKey),
	}

	// presign url 생성
	resp, err := s3Client.PresignGetObject(context.TODO(), input)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PSDownLoadFile->PresignGetObject", err)
		return false, ""
	}
	PrintLog(nil, bcncommon.SystemLogDebug, "PSDownLoadFile->resp.URL", resp.URL)

	return true, resp.URL
}

// AWS S3 UploadFile s3에 파일 업로드
func AwsS3UploadFile(c *gin.Context, pAwsBucketName string) *manager.UploadOutput {

	// AWS S3 Client 생성
	s3Client := AwsS3Client()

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
	uploader := manager.NewUploader(s3Client)
	result, err := uploader.Upload(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(pAwsBucketName),
		Key:    aws.String(filename),
		Body:   file,
	})
	if err != nil {
		log.Fatal(err)
		return nil
	}
	return result
}

// AWS S3 파일 다운
func AwsS3DownloadFile(pAwsBucketName string, pTargetDirectory string, pKey string) error {

	// AWS S3 Client 생성
	s3Client := AwsS3Client()

	splitKeyArr := strings.Split(pKey, "/")
	file := path.Join(pTargetDirectory, splitKeyArr[len(splitKeyArr)-1])
	if err := os.MkdirAll(path.Dir(file), 0775); err != nil {
		return err
	}

	// Set up the local file
	fd, err := os.Create(file)
	if err != nil {
		return err
	}

	defer fd.Close()

	downloader := manager.NewDownloader(s3Client)
	_, err = downloader.Download(context.TODO(), fd,
		&s3.GetObjectInput{
			Bucket: &pAwsBucketName,
			Key:    &pKey,
		})

	return err
}

// AWS S3 삭제 url
func AwsS3DeleteFile(pAwsBucketName string, pKey string) bool {

	// AWS S3 PresignClient 생성
	s3Client := AwsS3Client()

	// 업로드할 내용
	input := &s3.DeleteObjectInput{
		Bucket: aws.String(pAwsBucketName),
		Key:    aws.String(pKey),
	}

	// presign url 생성
	out, err := s3Client.DeleteObject(context.TODO(), input)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "AwsS3DeleteFile->DeleteObject", err)
		return false
	}
	PrintLog(nil, bcncommon.SystemLogDebug, "AwsS3DeleteFile->out.DeleteMarker", out.DeleteMarker)
	PrintLog(nil, bcncommon.SystemLogDebug, "AwsS3DeleteFile->out.RequestCharged", out.RequestCharged)
	PrintLog(nil, bcncommon.SystemLogDebug, "AwsS3DeleteFile->DeleteObject", pAwsBucketName+" 버킷의 '"+pKey+"' 파일 삭제 완료")

	return true
}

// AwsS3UploadLocalFile 로컬파일을 버킷에 업로드
func AwsS3UploadLocalFile(info interface{}, qrFileName string, bucket int, bucketUrl string) (url string, enc *ErrNCode) {
	var (
		s3Info       S3Info
		uploadOutput *manager.UploadOutput

		err error
	)

	// s3 정보
	s3Info = S3Info{
		AwsS3Region:  bmlcommon.GetConfig().AwsBucketInfoAwsRegion,
		AwsAccessKey: bmlcommon.GetConfig().AwsBucketInfoAwsAccessKey,
		AwsSecretKey: bmlcommon.GetConfig().AwsBucketInfoAwsSecretKey,
		BucketName:   bmlcommon.GetConfig().AwsBucketInfoBucketName[bucket],
	}

	// s3 설정
	err = s3Info.SetConfigByKey()
	if err != nil {
		return url, enc.NewTxSuccess(info, "AwsS3UploadLocalFile --> AwsS3PresingnUpLoadFile", bcncommon.E000100007, bcncommon.E000100007Caus, bcncommon.E000100007Msg, err)
	}

	// upload file
	uploadOutput, err = s3Info.UploadFileByFileName(qrFileName, qrFileName, bucketUrl)
	if err != nil {
		return url, enc.NewTxSuccess(info, "AwsS3UploadLocalFile --> os.Open", bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg, err)
	}
	SprintfLog(bcncommon.SystemLogDebug, "AwsS3UploadLocalFile --> s3Info.UploadFile uploadOutput.Location", uploadOutput.Location)

	url = uploadOutput.Location

	return url, enc
}

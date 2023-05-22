package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"context"
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"image"
	"image/jpeg"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type SesInfo struct {
	AwsRegion    string
	AwsAccessKey string
	AwsSecretKey string
	SesClient    *sesv2.Client
}

func NewSesInfoByKey() *SesInfo {
	s := &SesInfo{
		AwsRegion:    GetConfig().AwsSesInfoRegion,
		AwsAccessKey: GetConfig().AwsSesInfoAccessKey,
		AwsSecretKey: GetConfig().AwsSesInfoSecretKey,
	}

	s.GetSesConfigByKey()
	return s
}

// GetConfigByKey key를 활용해서 Client 생성
func (s *SesInfo) GetSesConfigByKey() error {
	creds := credentials.NewStaticCredentialsProvider(s.AwsAccessKey, s.AwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(creds),
		config.WithRegion(s.AwsRegion),
	)
	if err != nil {
		log.Printf("error: %v", err)
		// panic(err)
		return errors.New(err.Error())
	}
	s.SesClient = sesv2.NewFromConfig(cfg)

	return nil
}

// AWS ses.Client 생성
func NewEmailSender() *SesInfo {
	creds := credentials.NewStaticCredentialsProvider(useConfig.AwsSesInfoAccessKey, useConfig.AwsSesInfoSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
		config.WithRegion(useConfig.AwsBucketInfoAwsRegion),
	)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PSUpLoadFile->LoadDefaultConfig", err)
		return nil
	}

	client := sesv2.NewFromConfig(cfg)

	return &SesInfo{SesClient: client}
}

// SendEmail
// @Summary 오브젝트의 헤더정보 가져오기
// @Description
// @Param pTargetUrl string (도메인을 제외한 경로 + 파일명)
// @Return *s3.HeadObjectOutput, error
// example
// tmp = strings.ReplaceAll(u.FileLogicPath, s3Info.GetBucketDomainUri()+"/", "")
// ho1, err = s3Info.HeadObject(tmp)
func SendingEmail(fromEmail, toEmail, subject, textBody, htmlBody string) (*sesv2.SendEmailOutput, error) {

	var resp *sesv2.SendEmailOutput

	creds := credentials.NewStaticCredentialsProvider(useConfig.AwsSesInfoAccessKey, useConfig.AwsSesInfoSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
		config.WithRegion(useConfig.AwsBucketInfoAwsRegion),
	)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PSUpLoadFile->LoadDefaultConfig", err)
		return resp, nil
	}

	client := sesv2.NewFromConfig(cfg)

	// 텍스트 본문 구성
	textContent := &types.Content{
		Data:    aws.String(textBody),
		Charset: aws.String("UTF-8"),
	}

	// HTML 본문 구성
	//htmlContent := &types.Content{
	//	Data:    aws.String(htmlBody),
	//	Charset: aws.String("UTF-8"),
	//}

	// 이메일 메시지 구성
	message := &types.Message{
		Body: &types.Body{
			Text: textContent,
		},
		Subject: &types.Content{
			Data:    aws.String(subject),
			Charset: aws.String("UTF-8"),
		},
	}

	// 이메일 전송 요청
	result, err := client.SendEmail(context.TODO(), &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(fromEmail),
		Destination: &types.Destination{
			ToAddresses: []string{toEmail},
		},
		Content: &types.EmailContent{
			Simple: message,
		},
	})
	if err != nil {
		return result, err
	}

	return result, nil
}

//// SendBulkEmail
//// @Summary 오브젝트의 헤더정보 가져오기
//// @Description
//// @Param pTargetUrl string (도메인을 제외한 경로 + 파일명)
//// @Return *s3.HeadObjectOutput, error
//// example
//// tmp = strings.ReplaceAll(u.FileLogicPath, s3Info.GetBucketDomainUri()+"/", "")
//// ho1, err = s3Info.HeadObject(tmp)
//func (s *SesInfo) SendBulkEmail(fromEmail, subject, textBody, htmlBody string, toEmails []string) (*sesv2.SendBulkEmailOutput, error) {
//	// AWS SDK 설정 로드
//	cfg, err := config.LoadDefaultConfig(context.TODO())
//	if err != nil {
//		return nil, err
//	}
//
//	// SESV2 클라이언트 생성
//	s.SesClient = sesv2.NewFromConfig(cfg)
//
//	// 이메일 전송 요청
//	return s.SesClient.SendBulkEmail(context.TODO(), &sesv2.SendBulkEmailInput{
//		FromEmailAddress: aws.String(fromEmail),
//		BulkEmailEntries: []types.BulkEmailEntry{
//			{
//				Destination: &types.Destination{
//					ToAddresses: []string(toEmails),
//				},
//				ReplacementEmailContent: &types.ReplacementEmailContent{
//					ReplacementTemplate: &types.ReplacementTemplate{
//						ReplacementTemplateData: &textBody,
//					},
//				},
//			},
//		},
//	})
//
//}
//
//func (s *SesInfo) SendBulkEmail1(fromEmail string, toEmails []string, subject string, htmlBody string, textBody string) error {
//	// AWS SDK 설정 로드
//	cfg, err := config.LoadDefaultConfig(context.TODO())
//	if err != nil {
//		return err
//	}
//
//	// Amazon SESv2 클라이언트 생성
//	svc := sesv2.NewFromConfig(cfg)
//
//	templateData := aws.String(fmt.Sprintf(`{"subject": "%s", "textBody": "%s", "htmlBody": "%s"}`,
//		subject, textBody, htmlBody))
//
//	// 이메일 전송 요청
//	_, err = svc.SendBulkEmail(context.TODO(), &sesv2.SendBulkEmailInput{
//		FromEmailAddress: &fromEmail,
//		BulkEmailEntries: []types.BulkEmailEntry{
//			{
//				Destination: &types.Destination{
//					ToAddresses: toEmails,
//				},
//			},
//		},
//		DefaultContent: &types.BulkEmailContent{
//			Template: &types.Template{
//				TemplateData: templateData,
//			},
//		},
//	})
//
//	if err != nil {
//		return err
//	}
//
//	fmt.Println("대량 이메일이 성공적으로 전송되었습니다.")
//	return nil
//}

//func SendBulkEmail2(fromEmail string, toEmails []string, customRecipients []string, subject string, htmlBody string, textBody string) error {
//	// AWS SDK 설정 로드
//	cfg, err := config.LoadDefaultConfig(context.TODO())
//	if err != nil {
//		return err
//	}
//
//	// Amazon SESv2 클라이언트 생성
//	svc := sesv2.NewFromConfig(cfg)
//
//	bulkEmailEntries := make([]types.BulkEmailEntry, len(toEmails))
//	for i, toEmail := range toEmails {
//		var replacementEmailContent *types.ReplacementEmailContent
//		if contains(customRecipients, toEmail) {
//			templateData := aws.String(fmt.Sprintf(`{"subject": "%s", "textBody": "%s", "htmlBody": "%s"}`,
//				subject, textBody, htmlBody))
//
//			replacementEmailContent = &types.ReplacementEmailContent{
//				ReplacementTemplate: &types.ReplacementTemplate{
//					ReplacementTemplateData: templateData,
//				},
//			}
//		}
//
//		bulkEmailEntries[i] = types.BulkEmailEntry{
//			Destination: &types.Destination{
//				ToAddresses: []string{toEmail},
//			},
//			ReplacementEmailContent: &types.ReplacementEmailContent{
//				ReplacementTemplate: &types.ReplacementTemplate{
//					ReplacementTemplateData: &htmlBody,
//				},
//			},
//		}
//
//		// 커스텀 수신자에 대한 BulkEmailContent 설정
//		if replacementEmailContent != nil {
//			bulkEmailEntries[i].ReplacementEmailContent = replacementEmailContent
//		}
//	}
//
//	// 이메일 전송 요청
//	_, err = svc.SendBulkEmail(context.TODO(), &sesv2.SendBulkEmailInput{
//		FromEmailAddress: &fromEmail,
//		BulkEmailEntries: bulkEmailEntries,
//		DefaultContent: &types.BulkEmailContent{
//			Template: &types.Template{
//				TemplateData: &htmlBody,
//			},
//		},
//	})
//
//	if err != nil {
//		return err
//	}
//
//	fmt.Println("대량 이메일이 성공적으로 전송되었습니다.")
//	return nil
//}

// 문자열 슬라이스에서 특정 문자열이 포함되어 있는지 확인하는 유틸리티 함수
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func getImageFiles(imagePath string) ([]string, error) {
	var imageFiles []string

	err := filepath.Walk(imagePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && isImageFile(path) {
			imageFiles = append(imageFiles, path)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return imageFiles, nil
}

func isImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png"
}

func createImageSlice(imageFiles []string) ([]image.Image, error) {
	var imageSlice []image.Image

	for _, imagePath := range imageFiles {
		file, err := os.Open(imagePath)
		if err != nil {
			return nil, err
		}
		defer file.Close()

		var img image.Image
		if strings.HasSuffix(strings.ToLower(imagePath), ".jpg") || strings.HasSuffix(strings.ToLower(imagePath), ".jpeg") {
			img, err = jpeg.Decode(file)
		} else if strings.HasSuffix(strings.ToLower(imagePath), ".png") {
			img, err = png.Decode(file)
		} else {
			return nil, fmt.Errorf("지원하지 않는 이미지 포맷입니다")
		}

		if err != nil {
			return nil, err
		}

		imageSlice = append(imageSlice, img)
	}
	return imageSlice, nil
}

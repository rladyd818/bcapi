package utility

//
// import (
// 	bcncommon "bcapi/com/bizconst/common"
// 	bmlcommon "bcapi/com/bizmodels/common"
// 	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
// 	"context"
// 	"errors"
// 	"fmt"
// 	"github.com/aws/aws-sdk-go-v2/aws"
// 	"github.com/aws/aws-sdk-go-v2/config"
// 	"github.com/aws/aws-sdk-go-v2/credentials"
// 	"github.com/aws/aws-sdk-go-v2/service/sesv2"
// 	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
// 	"log"
// )
//
// type SesInfo struct {
// 	AwsRegion    string
// 	AwsAccessKey string
// 	AwsSecretKey string
// 	SesClient    *sesv2.Client
// }
//
// func NewSesInfoByKey() *SesInfo {
// 	s := &SesInfo{
// 		AwsRegion:    bmlcommon.GetConfig().AwsSesInfoRegion,
// 		AwsAccessKey: bmlcommon.GetConfig().AwsSesInfoAccessKey,
// 		AwsSecretKey: bmlcommon.GetConfig().AwsSesInfoSecretKey,
// 	}
//
// 	s.GetSesConfigByKey()
// 	return s
// }
//
// // GetConfigByKey key를 활용해서 Client 생성
// func (s *SesInfo) GetSesConfigByKey() error {
// 	creds := credentials.NewStaticCredentialsProvider(s.AwsAccessKey, s.AwsSecretKey, "")
// 	cfg, err := config.LoadDefaultConfig(context.TODO(),
// 		config.WithCredentialsProvider(creds),
// 		config.WithRegion(s.AwsRegion),
// 	)
// 	if err != nil {
// 		log.Printf("error: %v", err)
// 		// panic(err)
// 		return errors.New(err.Error())
// 	}
// 	s.SesClient = sesv2.NewFromConfig(cfg)
//
// 	return nil
// }
//
// // AWS ses.Client 생성
// func NewEmailSender() *SesInfo {
// 	creds := credentials.NewStaticCredentialsProvider(bmlcommon.GetConfig().AwsSesInfoAccessKey, bmlcommon.GetConfig().AwsSesInfoSecretKey, "")
// 	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
// 		config.WithRegion(bmlcommon.GetConfig().AwsBucketInfoAwsRegion),
// 	)
// 	if err != nil {
// 		PrintLog(nil, bcncommon.SystemLogDebug, "PSUpLoadFile->LoadDefaultConfig", err)
// 		return nil
// 	}
//
// 	client := sesv2.NewFromConfig(cfg)
//
// 	return &SesInfo{SesClient: client}
// }
//
// // AWS SesV2Client 생성
// func AwsSesV2Client() *sesv2.Client {
// 	creds := credentials.NewStaticCredentialsProvider(bmlcommon.GetConfig().AwsSesInfoAccessKey, bmlcommon.GetConfig().AwsSesInfoSecretKey, "")
// 	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(creds),
// 		config.WithRegion(bmlcommon.GetConfig().AwsSesInfoRegion),
// 	)
// 	if err != nil {
// 		PrintLog(nil, bcncommon.SystemLogDebug, "PSUpLoadFile->LoadDefaultConfig", err)
// 		return nil
// 	}
//
// 	return sesv2.NewFromConfig(cfg)
// }
//
// // SendingEmail
// // @Summary
// // @Description
// // example
// // tmp = strings.ReplaceAll(u.FileLogicPath, s3Info.GetBucketDomainUri()+"/", "")
// // ho1, err = s3Info.HeadObject(tmp)
// func SendingEmail(fromEmail, toEmail, subject, textBody, htmlBody string) (*sesv2.SendEmailOutput, error) {
//
// 	client := AwsSesV2Client()
//
// 	// 텍스트 본문 구성
// 	textContent := &types.Content{
// 		Data:    aws.String(textBody),
// 		Charset: aws.String("UTF-8"),
// 	}
//
// 	//HTML 본문 구성
// 	htmlContent := &types.Content{
// 		Data:    aws.String(htmlBody),
// 		Charset: aws.String("UTF-8"),
// 	}
//
// 	// 이메일 메시지 구성
// 	message := &types.Message{
// 		Body: &types.Body{
// 			Text: textContent,
// 			Html: htmlContent,
// 		},
// 		Subject: &types.Content{
// 			Data:    aws.String(subject),
// 			Charset: aws.String("UTF-8"),
// 		},
// 	}
//
// 	// 이메일 전송 요청
// 	result, err := client.SendEmail(context.TODO(), &sesv2.SendEmailInput{
// 		FromEmailAddress: aws.String(fromEmail),
// 		Destination: &types.Destination{
// 			ToAddresses: []string{toEmail},
// 		},
// 		Content: &types.EmailContent{
// 			Simple: message,
// 		},
// 	})
// 	if err != nil {
// 		return result, err
// 	}
//
// 	return result, nil
// }
//
// // SendEmails
// // @Summary
// // @Description
// // example
// // tmp = strings.ReplaceAll(u.FileLogicPath, s3Info.GetBucketDomainUri()+"/", "")
// // ho1, err = s3Info.HeadObject(tmp)
// func SendEmails(fromEmail, subject, textBody, htmlBody string, toEmails []string) (*sesv2.SendEmailOutput, error) {
//
// 	client := AwsSesV2Client()
//
// 	// 텍스트 본문 구성
// 	textContent := &types.Content{
// 		Data:    aws.String(textBody),
// 		Charset: aws.String("UTF-8"),
// 	}
//
// 	//HTML 본문 구성
// 	htmlContent := &types.Content{
// 		Data:    aws.String(htmlBody),
// 		Charset: aws.String("UTF-8"),
// 	}
//
// 	// 이메일 메시지 구성
// 	message := &types.Message{
// 		Body: &types.Body{
// 			Text: textContent,
// 			Html: htmlContent,
// 		},
// 		Subject: &types.Content{
// 			Data:    aws.String(subject),
// 			Charset: aws.String("UTF-8"),
// 		},
// 	}
//
// 	// 이메일 전송 요청
// 	result, err := client.SendEmail(context.TODO(), &sesv2.SendEmailInput{
// 		FromEmailAddress: aws.String(fromEmail),
// 		Destination: &types.Destination{
// 			ToAddresses: toEmails,
// 		},
// 		Content: &types.EmailContent{
// 			Simple: message,
// 		},
// 	})
//
// 	if err != nil {
// 		return result, err
// 	}
//
// 	return result, nil
// }
//
// func SendBulkEmail(emailInfo []bmlmafiamem.SendEmailInfo) (*sesv2.SendBulkEmailOutput, error) {
//
// 	var (
// 		resp *sesv2.SendBulkEmailOutput
// 	)
//
// 	SesV2Client := AwsSesV2Client()
//
// 	// 그룹1: 커스텀 이메일 내용
// 	group1Entries := make([]types.BulkEmailEntry, len(emailInfo))
// 	for i, info := range emailInfo {
// 		// 템플릿 데이터 설정
// 		templateData := fmt.Sprintf(`{"name": "%s", "coupon_value":  "%s"}`, info.Nick, "10%")
//
// 		group1Entries[i] = types.BulkEmailEntry{
// 			Destination: &types.Destination{
// 				ToAddresses: []string{info.Eml},
// 			},
// 			ReplacementEmailContent: &types.ReplacementEmailContent{
// 				ReplacementTemplate: &types.ReplacementTemplate{
// 					ReplacementTemplateData: aws.String(templateData),
// 				},
// 			},
// 		}
// 	}
//
// 	DefaultTemplateData := `{"name":"AA", "coupon_value":"BB"}`
//
// 	input := &sesv2.SendBulkEmailInput{
// 		FromEmailAddress: aws.String("mohora@naver.com"),
// 		BulkEmailEntries: append(group1Entries),
// 		DefaultContent: &types.BulkEmailContent{
// 			Template: &types.Template{
// 				TemplateName: aws.String("test_Template"),
// 				TemplateData: aws.String(DefaultTemplateData),
// 			},
// 		},
// 	}
//
// 	resp, err := SesV2Client.SendBulkEmail(context.TODO(), input)
// 	if err != nil {
// 		fmt.Println("resp : ", resp)
// 		fmt.Println("err : ", err)
// 	}
//
// 	return resp, err
// }
//
// // 문자열 슬라이스에서 특정 문자열이 포함되어 있는지 확인하는 유틸리티 함수
// func contains(slice []string, item string) bool {
// 	for _, s := range slice {
// 		if s == item {
// 			return true
// 		}
// 	}
// 	return false
// }
//
// // CreateEmailTemplate : 이메일 템플릿 생성
// func CreateEmailTemplate(pTemplateName, pSubject, pText, pHtml string) (*sesv2.CreateEmailTemplateOutput, error) {
//
// 	var (
// 		resp *sesv2.CreateEmailTemplateOutput
// 	)
//
// 	SesV2Client := AwsSesV2Client()
//
// 	// 이메일 템플릿 생성 요청을 위한 입력 구성
// 	input := &sesv2.CreateEmailTemplateInput{
// 		TemplateName: aws.String(pTemplateName),
// 		TemplateContent: &types.EmailTemplateContent{
// 			Subject: aws.String(pSubject),
// 			Text:    aws.String(pText),
// 			Html:    aws.String(pHtml),
// 		},
// 	}
//
// 	// 이메일 템플릿 생성 요청 전송
// 	resp, err := SesV2Client.CreateEmailTemplate(context.TODO(), input)
// 	if err != nil {
// 		fmt.Println("이메일 템플릿 생성 실패:", err)
// 		return resp, err
// 	}
//
// 	return resp, err
// }
//
// // DeleteEmailTemplate : 이메일 템플릿 삭제
// func DeleteEmailTemplate(pTemplateName string) (*sesv2.DeleteEmailTemplateOutput, error) {
//
// 	var (
// 		resp *sesv2.DeleteEmailTemplateOutput
// 	)
//
// 	SesV2Client := AwsSesV2Client()
//
// 	// 이메일 템플릿 생성 요청을 위한 입력 구성
// 	input := &sesv2.DeleteEmailTemplateInput{
// 		TemplateName: aws.String(pTemplateName),
// 	}
//
// 	// 이메일 템플릿 생성 요청 전송
// 	resp, err := SesV2Client.DeleteEmailTemplate(context.TODO(), input)
// 	if err != nil {
// 		fmt.Println("이메일 템플릿 삭제 실패:", err)
// 		return resp, err
// 		fmt.Println(err)
// 	}
// 	fmt.Println(resp)
//
// 	return resp, err
// }
//
// // CheckEmailTemplate : 이메일 템플릿 확인
// func CheckEmailTemplate(pTemplateName string) (*sesv2.GetEmailTemplateOutput, error) {
//
// 	var (
// 		resp *sesv2.GetEmailTemplateOutput
// 	)
//
// 	SesV2Client := AwsSesV2Client()
//
// 	// 이메일 템플릿 생성 요청을 위한 입력 구성
// 	input := &sesv2.GetEmailTemplateInput{
// 		TemplateName: aws.String(pTemplateName),
// 	}
//
// 	// 이메일 템플릿 생성 요청 전송
// 	resp, err := SesV2Client.GetEmailTemplate(context.TODO(), input)
// 	if err != nil {
// 		fmt.Println("이메일 템플릿 생성 실패:", err)
// 		return resp, err
// 		fmt.Println(err)
// 	}
// 	fmt.Println(resp)
//
// 	return resp, err
// }
//
// // EmailTemplateList : 이메일 템플릿 목록
// func EmailTemplateList(pNextToken string, pPageSize int) (*sesv2.ListEmailTemplatesOutput, error) {
//
// 	var (
// 		resp *sesv2.ListEmailTemplatesOutput
// 	)
//
// 	SesV2Client := AwsSesV2Client()
//
// 	// 이메일 템플릿 생성 요청을 위한 입력 구성
// 	input := &sesv2.ListEmailTemplatesInput{
// 		NextToken: aws.String(pNextToken),
// 		PageSize:  aws.Int32(int32(pPageSize)), // 선택적으로 템플릿_ARN 설정
// 	}
//
// 	// 이메일 템플릿 생성 요청 전송
// 	resp, err := SesV2Client.ListEmailTemplates(context.TODO(), input)
// 	if err != nil {
// 		fmt.Println("이메일 템플릿 생성 실패:", err)
// 		return resp, err
// 	}
// 	// 템플릿 메타데이터에 액세스하여 이름과 생성 시간을 출력
// 	for _, template := range resp.TemplatesMetadata {
// 		fmt.Println("다음 토큰:", resp.NextToken)
// 		fmt.Println("템플릿 이름:", *template.TemplateName)
// 		fmt.Println("생성 시간:", template.CreatedTimestamp)
// 	}
//
// 	return resp, err
// }

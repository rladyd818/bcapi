package awssdk

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/pkg/errors"
)

type SesClient struct {
	client *sesv2.Client
}

func NewSesClient() (*SesClient, error) {
	cfg, err := getAwsConfig()
	if err != nil {
		return nil, errors.Wrap(err, "getAwsConfig error")
	}

	client := sesv2.NewFromConfig(cfg, sesv2.WithEndpointResolverV2(sesv2.NewDefaultEndpointResolverV2()))

	return &SesClient{client}, nil
}

// SendingEmail
// @Summary
// @Description
func (s *SesClient) SendingEmail(fromEmail, toEmail, subject, textBody, htmlBody string) (*sesv2.SendEmailOutput, error) {
	// 텍스트 본문 구성
	textContent := &types.Content{
		Data:    aws.String(textBody),
		Charset: aws.String("UTF-8"),
	}

	// HTML 본문 구성
	htmlContent := &types.Content{
		Data:    aws.String(htmlBody),
		Charset: aws.String("UTF-8"),
	}

	// 이메일 메시지 구성
	message := &types.Message{
		Body: &types.Body{
			Text: textContent,
			Html: htmlContent,
		},
		Subject: &types.Content{
			Data:    aws.String(subject),
			Charset: aws.String("UTF-8"),
		},
	}

	// 이메일 전송 요청
	result, err := s.client.SendEmail(context.TODO(), &sesv2.SendEmailInput{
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

// SendEmails
// @Summary
// @Description
func (s *SesClient) SendEmails(fromEmail, subject, textBody, htmlBody string, toEmails []string) (*sesv2.SendEmailOutput, error) {
	// 텍스트 본문 구성
	textContent := &types.Content{
		Data:    aws.String(textBody),
		Charset: aws.String("UTF-8"),
	}

	// HTML 본문 구성
	htmlContent := &types.Content{
		Data:    aws.String(htmlBody),
		Charset: aws.String("UTF-8"),
	}

	// 이메일 메시지 구성
	message := &types.Message{
		Body: &types.Body{
			Text: textContent,
			Html: htmlContent,
		},
		Subject: &types.Content{
			Data:    aws.String(subject),
			Charset: aws.String("UTF-8"),
		},
	}

	// 이메일 전송 요청
	result, err := s.client.SendEmail(context.TODO(), &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(fromEmail),
		Destination: &types.Destination{
			ToAddresses: toEmails,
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

type SendEmailInfo struct {
	Nick string `json:"nickname" gorm:"column:nick"` // 닉네임
	Eml  string `json:"email" gorm:"column:eml"`     // 이메일
}

func (s *SesClient) SendBulkEmail(emailInfo []SendEmailInfo) (*sesv2.SendBulkEmailOutput, error) {
	// 그룹1: 커스텀 이메일 내용
	group1Entries := make([]types.BulkEmailEntry, len(emailInfo))
	for i, info := range emailInfo {
		// 템플릿 데이터 설정
		templateData := fmt.Sprintf(`{"name": "%s", "coupon_value":  "%s"}`, info.Nick, "10%")

		group1Entries[i] = types.BulkEmailEntry{
			Destination: &types.Destination{
				ToAddresses: []string{info.Eml},
			},
			ReplacementEmailContent: &types.ReplacementEmailContent{
				ReplacementTemplate: &types.ReplacementTemplate{
					ReplacementTemplateData: aws.String(templateData),
				},
			},
		}
	}

	DefaultTemplateData := `{"name":"AA", "coupon_value":"BB"}`

	input := &sesv2.SendBulkEmailInput{
		FromEmailAddress: aws.String("mohora@naver.com"),
		BulkEmailEntries: append(group1Entries),
		DefaultContent: &types.BulkEmailContent{
			Template: &types.Template{
				TemplateName: aws.String("test_Template"),
				TemplateData: aws.String(DefaultTemplateData),
			},
		},
	}

	resp, err := s.client.SendBulkEmail(context.TODO(), input)
	if err != nil {
		fmt.Println("resp : ", resp)
		fmt.Println("err : ", err)
	}

	return resp, err
}

// CreateEmailTemplate : 이메일 템플릿 생성
func (s *SesClient) CreateEmailTemplate(pTemplateName, pSubject, pText, pHtml string) (*sesv2.CreateEmailTemplateOutput, error) {
	input := &sesv2.CreateEmailTemplateInput{
		TemplateName: aws.String(pTemplateName),
		TemplateContent: &types.EmailTemplateContent{
			Subject: aws.String(pSubject),
			Text:    aws.String(pText),
			Html:    aws.String(pHtml),
		},
	}

	resp, err := s.client.CreateEmailTemplate(context.TODO(), input)
	if err != nil {
		fmt.Println("이메일 템플릿 생성 실패:", err)
		return resp, err
	}

	return resp, err
}

// DeleteEmailTemplate : 이메일 템플릿 삭제
func (s *SesClient) DeleteEmailTemplate(pTemplateName string) (*sesv2.DeleteEmailTemplateOutput, error) {
	input := &sesv2.DeleteEmailTemplateInput{
		TemplateName: aws.String(pTemplateName),
	}

	resp, err := s.client.DeleteEmailTemplate(context.TODO(), input)
	if err != nil {
		fmt.Println("이메일 템플릿 삭제 실패:", err)
		return resp, err
	}
	fmt.Println(resp)

	return resp, err
}

// CheckEmailTemplate : 이메일 템플릿 확인
func (s *SesClient) CheckEmailTemplate(pTemplateName string) (*sesv2.GetEmailTemplateOutput, error) {
	input := &sesv2.GetEmailTemplateInput{
		TemplateName: aws.String(pTemplateName),
	}

	resp, err := s.client.GetEmailTemplate(context.TODO(), input)
	if err != nil {
		fmt.Println("이메일 템플릿 생성 실패:", err)
		return resp, err
	}
	fmt.Println(resp)

	return resp, err
}

// EmailTemplateList : 이메일 템플릿 목록
func (s *SesClient) EmailTemplateList(pNextToken string, pPageSize int) (*sesv2.ListEmailTemplatesOutput, error) {
	input := &sesv2.ListEmailTemplatesInput{
		NextToken: aws.String(pNextToken),
		PageSize:  aws.Int32(int32(pPageSize)), // 선택적으로 템플릿_ARN 설정
	}

	resp, err := s.client.ListEmailTemplates(context.TODO(), input)
	if err != nil {
		fmt.Println("이메일 템플릿 생성 실패:", err)
		return resp, err
	}
	// 템플릿 메타데이터에 액세스하여 이름과 생성 시간을 출력
	for _, template := range resp.TemplatesMetadata {
		fmt.Println("다음 토큰:", resp.NextToken)
		fmt.Println("템플릿 이름:", *template.TemplateName)
		fmt.Println("생성 시간:", template.CreatedTimestamp)
	}

	return resp, err
}

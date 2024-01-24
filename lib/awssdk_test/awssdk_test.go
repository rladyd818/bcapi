package awssdk_test

import (
	"bcapi/lib/awssdk"
	"testing"
)

func init() {
	awssdk.InitSTSRoleProvider("bnd", "dev")
}

func TestAWS(t *testing.T) {
	cases := []struct {
		name          string
		systemRunMode string
		systemMode    string
	}{
		{
			name:          "MAFIAMNGAPI REL",
			systemRunMode: "bof",
			systemMode:    "prd",
		},
		{
			name:          "MAFIAMNGAPI STG",
			systemRunMode: "bof",
			systemMode:    "stg",
		},
		{
			name:          "MAFIAMNGAPI DEV",
			systemRunMode: "bof",
			systemMode:    "dev",
		},
		{
			name:          "MAFIABATCH REL",
			systemRunMode: "batch",
			systemMode:    "prd",
		},
		{
			name:          "MAFIABATCH DEV",
			systemRunMode: "batch",
			systemMode:    "dev",
		},
		{
			name:          "MAFIAAPPAPI REL",
			systemRunMode: "bnd",
			systemMode:    "prd",
		},
		{
			name:          "MAFIAAPPAPI STG",
			systemRunMode: "bnd",
			systemMode:    "stg",
		},
		{
			name:          "MAFIAAPPAPI DEV",
			systemRunMode: "bnd",
			systemMode:    "dev",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			awssdk.InitSTSRoleProvider(tc.systemRunMode, tc.systemMode)
		})
	}

}

func TestS3(t *testing.T) {
	cases := []struct {
		name   string
		bucket string
		key    string
	}{
		{
			name:   "퍼블릭 버켓 조회",
			bucket: "mafia-d-file",
			key:    "CM00700014/M3750367232472719979/M3750367232472719979.png",
		},
		{
			name:   "프라이빗 버켓 조회",
			bucket: "mafia-d-sc-file",
			key:    "CM00700003/31238667920b24d/03856864981334902303/CA01000001/CM00300375/CM01200001/bWFmaWFfaXNfMTcwOS5wbmc=_1.png",
		},
	}

	s3Client, err := awssdk.NewS3Client()
	if err != nil {
		t.Error(err)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s3Client.GetObject(tc.bucket, tc.key)
			// defer output.Body.Close()
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSecretsManager(t *testing.T) {
	cases := []struct {
		name       string
		secretName string
	}{
		{
			name:       "시크릿 조회",
			secretName: "secrets-mafia-mediaconvert",
		},
	}

	smClient, err := awssdk.NewSecretsManagerClient()
	if err != nil {
		t.Error(err)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := smClient.GetSecretValue(tc.secretName)
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSes(t *testing.T) {
	cases := []struct {
		name      string
		fromEmail string
		subject   string
		textBody  string
		htmlBody  string
		toEmails  []string
	}{
		{
			name:      "1:N 이메일 전송",
			fromEmail: "reappay@gmail.com",
			subject:   "awssdk/ses 테스트" + " lio",
			textBody:  "",
			htmlBody:  "",
			toEmails:  []string{"yc7210@reappay.co.kr"},
		},
	}

	sesClient, err := awssdk.NewSesClient()
	if err != nil {
		t.Error(err)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := sesClient.SendEmails(tc.fromEmail, tc.subject, tc.textBody, tc.htmlBody, tc.toEmails)
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestIvs(t *testing.T) {
	cases := []struct {
		name       string
		channelArn string
	}{
		{
			name:       "채널 조회",
			channelArn: "arn:aws:ivs:ap-northeast-2:086849521175:channel/8E3igQcsPmiv",
		},
	}

	ivsClient, err := awssdk.NewIvsClient()
	if err != nil {
		t.Error(err)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ivsClient.GetChannel(tc.channelArn)
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestMediaConvert(t *testing.T) {
	cases := []struct {
		name  string
		jobId string
	}{
		{
			name:  "채널 조회",
			jobId: "1705998811737-vrowny",
		},
	}

	mcClient, err := awssdk.NewMediaConvertClient()
	if err != nil {
		t.Error(err)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := mcClient.GetJob(tc.jobId)
			if err != nil {
				t.Error(err)
			}
		})
	}
}

// func TestCloudFront(t *testing.T) {
// 	cases := []struct {
// 		name string
// 		url  string
// 		t    time.Duration
// 	}{
// 		{
// 			name: "CloudFront URL Sign",
// 			url:  "https://devstrmsub.mafinft.com/",
// 			t:    time.Minute,
// 		},
// 	}
//
// 	smClient, err := awssdk.NewSecretsManagerClient()
// 	if err != nil {
// 		t.Error(err)
// 	}
// 	for _, tc := range cases {
//
// 		secret, err := smClient.GetSecretValue("secrets-mafia-dev-stream-url-signing-key")
// 		if err != nil {
// 			t.Error(err)
// 		}
//
// 		var signingKeyInfo awssdk.SigningKeyInfo
// 		if err := json.Unmarshal([]byte(secret), &signingKeyInfo); err != nil {
// 			t.Error(err)
// 		}
//
// 		cfClient, err := awssdk.NewCloudFrontSigner(signingKeyInfo)
// 		if err != nil {
// 			t.Error(err)
// 		}
//
// 		t.Run(tc.name, func(t *testing.T) {
// 			_, err := cfClient.GetSignedUrl(tc.url, tc.t)
// 			if err != nil {
// 				t.Error(err)
// 			}
// 		})
// 	}
// }

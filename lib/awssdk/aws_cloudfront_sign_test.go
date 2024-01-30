package awssdk

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"io"
	"log"
	"net/http"
	"testing"
	"time"
)

var signingKeyInfo = SigningKeyInfo{
	KeyId:      "",
	PrivateKey: "",
	PublicKey:  "",
}

var host = "https://devstrmsub.mafinft.com/" // cloudfront 도메인

func init() {
	secretsManagerClient, _ := NewSecretsManagerClient()
	secret, err := secretsManagerClient.GetSecretValue("secrets-mafia-dev-stream-url-signing-key")
	if err != nil {
		log.Println(err)
	}
	if err := json.Unmarshal([]byte(secret), &signingKeyInfo); err != nil {
		log.Println(err)
	}
}

func TestGetSignedCookies(t *testing.T) {
	cloudFrontSigner, _ := NewCloudFrontSigner(signingKeyInfo)

	t.Run("SUCCESS", func(t *testing.T) {
		_, err := cloudFrontSigner.GetSignedCookies(host+"*", time.Hour)
		if err != nil {
			assert.Error(t, err)
		}
	})

	t.Run("FAIL-invalid url", func(t *testing.T) {
		_, err := cloudFrontSigner.GetSignedCookies("invalid_url", time.Hour)
		if err != nil {
			assert.Error(t, err)
		}
	})

}

// Ensure the function returns signers when provided valid key information
func TestNewCloudFrontSigner(t *testing.T) {
	validSigningKeyInfo := signingKeyInfo

	t.Run("SUCCESS)", func(t *testing.T) {
		cfs, _ := NewCloudFrontSigner(validSigningKeyInfo)

		assert.NotNil(t, cfs.cookieSigner)
		assert.NotNil(t, cfs.urlSigner)
	})

	t.Run("FAIL) invalid private key(base64)", func(t *testing.T) {
		invalidSigingKeyInfo := validSigningKeyInfo
		invalidSigingKeyInfo.PrivateKey = "^&*"

		_, err := NewCloudFrontSigner(invalidSigingKeyInfo)
		if err != nil {
			assert.Error(t, err)
		}
	})

	t.Run("FAIL) invalid private key(PEM)", func(t *testing.T) {
		invalidSigingKeyInfo := validSigningKeyInfo
		invalidSigingKeyInfo.PrivateKey = "abcd"

		_, err := NewCloudFrontSigner(invalidSigingKeyInfo)
		assert.Error(t, err)
	})
}

func TestGetPrivateResource(t *testing.T) {
	var targetResource = "sign_cookie_test.json" // 조회할 리소스

	cloudFrontSigner, _ := NewCloudFrontSigner(signingKeyInfo)
	signedCookies, err := cloudFrontSigner.GetSignedCookies(host+"*", time.Hour)
	if err != nil {
		assert.Error(t, err)
	}

	request, _ := http.NewRequest(http.MethodGet, host+targetResource, nil)
	for _, cookie := range signedCookies {
		request.AddCookie(cookie)
	}

	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		assert.Error(t, err)
	} else if resp.StatusCode != http.StatusOK {
		assert.Error(t, err, "resp.StatusCode: %v", resp.StatusCode)
	}

	jsonData, err := io.ReadAll(resp.Body)
	if err != nil {
		assert.Error(t, err)
	}

	assert.Equal(t, "{\r\n  \"sub_post\": \"구독 게시물 컨텐츠\"\r\n}\r\n", string(jsonData))
}

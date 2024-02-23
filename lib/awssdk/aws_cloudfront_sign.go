package awssdk

import (
	"fmt"
	"github.com/aws/aws-sdk-go-v2/feature/cloudfront/sign"
	"github.com/pkg/errors"
	"net/http"
	"strings"
	"time"
)

type SigningKey struct {
	KeyId      string
	PrivateKey string
}

type CloudFrontUrlSigner struct {
	urlSigner *sign.URLSigner
}

type CloudFrontCookieSigner struct {
	cookieSigner *sign.CookieSigner
}

func NewCloudFrontUrlSigner(signingKey SigningKey) (*CloudFrontUrlSigner, error) {
	if len(signingKey.KeyId) <= 1 || len(signingKey.PrivateKey) <= 1 {
		return nil, fmt.Errorf("wrong sigining key: %s", signingKey.KeyId)
	}

	pk, err := sign.LoadPEMPrivKey(strings.NewReader(signingKey.PrivateKey))
	if err != nil {
		return nil, errors.Wrap(err, "LoadPEMPrivKey error")
	}

	return &CloudFrontUrlSigner{
		sign.NewURLSigner(signingKey.KeyId, pk),
	}, nil
}

// NewCloudFrontCookieSigner "domain/path" 로 전송될 서명된 쿠키를 생성하는 CookieSigner 반환
func NewCloudFrontCookieSigner(signingKey SigningKey, domain string, path string) (*CloudFrontCookieSigner, error) {
	if len(signingKey.KeyId) <= 1 || len(signingKey.PrivateKey) <= 1 {
		return nil, fmt.Errorf("wrong sigining key: %s", signingKey.KeyId)
	}

	pk, err := sign.LoadPEMPrivKey(strings.NewReader(signingKey.PrivateKey))
	if err != nil {
		return nil, errors.Wrap(err, "LoadPEMPrivKey error")
	}

	return &CloudFrontCookieSigner{
		sign.NewCookieSigner(signingKey.KeyId, pk,
			// withDomain(domain),
			withPath("/"),
			withSecure(true)),
	}, nil
}

func (cf *CloudFrontCookieSigner) GetSignedCookies(url string, duration time.Duration) ([]*http.Cookie, error) {
	signedCookies, err := cf.cookieSigner.Sign(url, time.Now().Add(duration))
	if err != nil {
		return nil, errors.Wrap(err, "failed to sign cookies")
	}

	return signedCookies, nil
}

func withPath(path string) func(options *sign.CookieOptions) {
	return func(options *sign.CookieOptions) {
		options.Path = path
	}
}

func withDomain(domain string) func(options *sign.CookieOptions) {
	return func(options *sign.CookieOptions) {
		options.Domain = domain
	}
}

func withSecure(flag bool) func(options *sign.CookieOptions) {
	return func(options *sign.CookieOptions) {
		options.Secure = flag
	}
}

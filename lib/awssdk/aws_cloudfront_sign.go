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

type CloudFrontSigner struct {
	urlSigner    *sign.URLSigner
	cookieSigner *sign.CookieSigner
}

func NewCloudFrontSigner(signingKey SigningKey) (*CloudFrontSigner, error) {
	if len(signingKey.KeyId) <= 1 || len(signingKey.PrivateKey) <= 1 {
		return nil, fmt.Errorf("wrong sigining key: %s", signingKey.KeyId)
	}

	pk, err := sign.LoadPEMPrivKey(strings.NewReader(signingKey.PrivateKey))
	if err != nil {
		return nil, errors.Wrap(err, "LoadPEMPrivKey error")
	}

	return &CloudFrontSigner{
		urlSigner:    sign.NewURLSigner(signingKey.KeyId, pk),
		cookieSigner: sign.NewCookieSigner(signingKey.KeyId, pk),
	}, nil
}

func (cfs *CloudFrontSigner) GetSignedCookies(url string, duration time.Duration) ([]*http.Cookie, error) {
	signedCookies, err := cfs.cookieSigner.Sign(url, time.Now().Add(duration))
	if err != nil {
		return nil, errors.Wrap(err, "failed to sign cookies")
	}

	return signedCookies, nil
}

//
// func (cfs CloudFrontSigner) GetSignedUrl(url string, duration time.Duration) (string, error) {
// 	if cfs.urlSigner == nil {
// 		return "", errors.New("invalid urlSigner")
// 	}
//
// 	signedUrl, err := cfs.urlSigner.Sign(url, time.Now().Add(duration))
// 	if err != nil {
// 		log.Println(err)
// 		return "", errors.New("failed to sign url")
// 	}
//
// 	return signedUrl, nil
// }

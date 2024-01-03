package awssdk

import (
	"bytes"
	"encoding/base64"
	"github.com/aws/aws-sdk-go-v2/feature/cloudfront/sign"
	"github.com/pkg/errors"
	"net/http"
	"time"
)

type SigningKeyInfo struct {
	KeyId      string `json:"key_id"`
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"private_key"`
}

type CloudFrontSigner struct {
	urlSigner    sign.URLSigner
	cookieSigner sign.CookieSigner
}

func NewCloudFrontSigner(signingKeyInfo SigningKeyInfo) (CloudFrontSigner, error) {
	bytePrivateKey, err := base64.StdEncoding.DecodeString(signingKeyInfo.PrivateKey)
	if err != nil {
		return CloudFrontSigner{}, errors.Wrap(err, "NewCloudFrontSigner error")
	}

	privateKey, err := sign.LoadPEMPrivKey(bytes.NewReader(bytePrivateKey))
	if err != nil {
		return CloudFrontSigner{}, errors.Wrap(err, "NewCloudFrontSigner error")
	}

	return CloudFrontSigner{
		urlSigner:    *sign.NewURLSigner(signingKeyInfo.KeyId, privateKey),
		cookieSigner: *sign.NewCookieSigner(signingKeyInfo.KeyId, privateKey),
	}, nil
}

func (cfs CloudFrontSigner) GetSignedCookies(url string, duration time.Duration) ([]*http.Cookie, error) {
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

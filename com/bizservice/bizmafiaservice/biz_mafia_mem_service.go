// 클라이언트 : 마피아 앱
// 마피아 서버 : 마피아 API 서버
// 공급자 : 카카오, 구글, 애플 등
// 회원가입 프로세스
// 절차 : 엑세스토큰으로 소셜 회원조회 후 회원원장 저장(소셜인증완료) --> 관심분야저장(관심분야완료) --> 닉네임저장(닉네임완료) --> 구글OTP키조회 --> 구글OTP인증(구글OTP인증완료) --> 핀번호 설정 --> 핀번호 설정 확인(핀번호 완료/회원가입 완료)

package bizmafiaservice

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"google.golang.org/appengine"
	"gorm.io/gorm/clause"
	"image"
	"image/png"
	"io"
	"io/ioutil"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/utility"

	"github.com/Timothylock/go-signin-with-apple/apple"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/kakao"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/shopspring/decimal"
	"github.com/tideland/gorest/jwt"
	"gorm.io/gorm"
)

var (
	// 토큰의 접속구분코드를 로그인구분코드로 변환
	cntnToLgnDvCd = map[string]string{
		"CM00500001": "MB00200001", // APP(CM00500001) : APP 로그인(MB00200001)
		"CM00500002": "MB00200003", // Web(CM00500002) : 모바일웹 로그인(MB00200003)
		"CM00500003": "MB00200002", // Mobile Web(CM00500003) : 웹 로그인(MB00200002)
	}

	// 소셜 인증 공급자의 공통코드와 공급자명
	providersName = map[string]string{
		"MB00400001": "kakao",
		"MB00400002": "apple",
		"MB00400003": "google",
	}
	// 소셜 인증 공급자별 로그인 구분 코드
	providerLoginDvCd = map[string]string{
		"kakao":  "MB00400001",
		"apple":  "MB00400002",
		"google": "MB00400003",
	}
	// 소셜 로그인 성공여부의 코드
	stLoginSocial = map[string]string{
		"Y": "MB00300001",
		"N": "MB00300002",
	}

	authCnfgrn bmlcommon.SysUseConfig

	notAllowedString = " !@#$%^&*()-=_+`~[]\\{}|;':\",./<>?"
	nickRuneSizeMax  = 20
	stMsgRuneSizeMax = 30

	qrFileNameSuffix = ".png"
)

func init() {
	var (
		//appleRedirectPath  string
		googleRedirectPath string
		kakaoRedirectPath  string
	)

	// 설정 파일에서 각 공급자별 정보를 가져옴
	authCnfgrn = utility.GetConfig()
	// redirect_uri
	//appleRedirectPath = authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Apple.RdrtPath
	googleRedirectPath = authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Google.RdrtPath
	kakaoRedirectPath = authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Kakao.RdrtPath
	utility.PrintLog(bcncommon.SystemLogTrace, "--> AUTH SERVICE URL", authCnfgrn.AuthConfig.SvcURL)
	//utility.PrintLog(bcncommon.SystemLogTrace, "--> REDIRECT PATH", "APPLE", appleRedirectPath, "GOOGLE", googleRedirectPath, "KAKAO", kakaoRedirectPath)

	goth.UseProviders(
		//apple.New(authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky, authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, appleRedirectPath, nil, apple.ScopeName, apple.ScopeEmail),
		google.New(authCnfgrn.AuthConfig.AuthPrvds.Google.Ky, authCnfgrn.AuthConfig.AuthPrvds.Google.Secrt, googleRedirectPath, "email", "profile"),
		kakao.New(authCnfgrn.AuthConfig.AuthPrvds.Kakao.Ky, authCnfgrn.AuthConfig.AuthPrvds.Kakao.Secrt, kakaoRedirectPath),
	)
}

// getQRUrl create QR image and upload bucket
func getQRUrl(key *otp.Key) (url string, enc *utility.ErrNCode) {
	var (
		err error

		qrFileName            string // qr 파일명
		reverseKeyFront       string // otp 키의 역정렬 문자열의 앞자리
		reverseKeyBack        string // otp 키의 역정렬 문자열의 뒷자리
		reverseStrSeperateNum = 16   //otp 키의 역정렬 문자열의 분리위치 - otp 키는 총 32자리임

		buf bytes.Buffer
		img image.Image
	)

	// otp 키의 앞 10자리의 역정렬 문자
	for i, v := range key.Secret() {
		if i <= reverseStrSeperateNum {
			reverseKeyFront = string(v) + reverseKeyFront
		} else {
			reverseKeyBack = string(v) + reverseKeyBack
		}
	}

	// QR 이미지 파일명 : "QR" + otp키 앞 16자리의 역정렬 문자열 + 랜덤문자2자리 + otp키 뒤 16자리의 역정렬 문자열 + ".png" - 총문자열수 : 40
	qrFileName = "QR" + reverseKeyFront + utility.MakeStrRandom(2) + reverseKeyBack + qrFileNameSuffix

	// QR 이미지 생성
	img, err = key.Image(200, 200)
	if err != nil {
		enc = enc.NewErrNCode("getQRUrl --> key.Image", bcnmafiacommon.E000400057, bcnmafiacommon.E000400057Caus, bcnmafiacommon.E000400057Msg, errors.New("key.Secret() -> "+key.Secret()))
	}
	err = png.Encode(&buf, img)
	if err != nil {
		enc = enc.NewErrNCode("getQRUrl --> png.Encode", bcnmafiacommon.E000400058, bcnmafiacommon.E000400058Caus, bcnmafiacommon.E000400058Msg, nil)
	}

	// qr 이미지 파일 저장
	err = ioutil.WriteFile(qrFileName, buf.Bytes(), 0644)
	if err != nil {
		enc = enc.NewErrNCode("getQRUrl --> ioutil.WriteFile", bcnmafiacommon.E000400059, bcnmafiacommon.E000400059Caus, bcnmafiacommon.E000400059Msg, errors.New("qrFileName -> "+qrFileName))
	}

	defer func() {
		// 업로드 성공여부와 관계없이 로컬 파일 삭제. 실패하더라도 파일은 삭제
		err = os.Remove(qrFileName)
		if err != nil {
			enc = enc.NewErrNCode("getQRUrl --> os.Remove", bcncommon.E000100011, bcncommon.E000100011Caus, bcncommon.E000100011Msg, err)
		}
	}()

	// 로컬파일을 버킷에 업로드
	url, enc = utility.AwsS3UploadLocalFile(qrFileName, bcnmafiacommon.MafiaBucketFile, bcnmafiamem.FileUploadOtp+"/"+time.Now().Format(bcncommon.TimeFormatDay))
	if enc != nil {
		enc = enc.NewErrNCode("getQRUrl --> utility.UploadLocalFileIntoS3", bcncommon.E000100010, bcncommon.E000100010Caus, bcncommon.E000100010Msg, err)
		return url, enc
	}
	return url, enc
}

// User 소셜 회원정보
type User struct {
	RawData           map[string]interface{}
	Provider          string
	Email             string
	Name              string
	FirstName         string
	LastName          string
	NickName          string
	Description       string
	UserID            string
	AvatarURL         string
	Location          string
	AccessToken       string
	AccessTokenSecret string
	RefreshToken      string
	ExpiresAt         time.Time
	IDToken           string
}

// GetSocFetchUsr 소셜 공급자별 사용자정보 가져오기
// @Summary : 소셜 유저정보를 가져오고 오류를 반환
// @Description : 앱에서 소셜 공급자로부터 소셜엑세스토큰을 받은 후 백엔드로 소셜엑세스토큰을 이용하여 인증을 요청하면 이 함수에서 소셜엑세스토큰을 이용(애플은 인증코드를 이용)하여 각 공급자별 유저정보를 가져옴
// @Param pProvider, pSocCertCd string
// @Return enc *utility.ErrNCode
func (usr *User) GetSocFetchUsr(pPrvdrCd, pSocCertCd string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo) (enc *utility.ErrNCode) {

	var (
		err      error
		provider goth.Provider
	)

	// 파라미터 검사
	if len(pPrvdrCd) < 1 || len(pSocCertCd) < 1 {
		// Data is not yet retrieved, since accessToken is still empty.
		return enc.NewErrNCode("GetSocFetchUsr() --> SocCertCd", bcnmafiacommon.E001400005, bcnmafiacommon.E001400005Caus, bcnmafiacommon.E001400005Msg, nil)
	}

	// 공급자 코드로부터 공급자명 얻기
	usr.Provider = providersName[pPrvdrCd]

	//-- 소셜 사용자 정보 조회
	switch {
	// 애플 - ssl 도메인을 등록 후 사용가능
	case strings.Compare(usr.Provider, "apple") == 0:

		var (
			bid    string                          // apple client id
			unique string                          // apple unique identifier
			secret string                          // client secret. secret, teamID, clientID, keyID로 생성
			vReq   apple.AppValidationTokenRequest // request body for authorization code verification
			resp   apple.ValidationResponse        // response by authorization code verification
			claim  *jwt.Claims

			email, emailVerified, isPrivateEmail interface{}

			client = apple.New() // Generate a new validation client
		)

		bid = authCnfgrn.AuthConfig.AuthPrvds.Apple.BidApp
		// 애플 클라이언트 아이디는 iOS App이 아닌 경우 모두 웹으로 처리
		if !(strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0) {
			bid = authCnfgrn.AuthConfig.AuthPrvds.Apple.BidWeb
		}
		utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr --> bid", bid)

		// Generate the client secret used to authenticate with Apple's validation servers
		// Refer to the example files to see where to get secret, teamID, clientID, keyID

		//signingKey - Private key from Apple obtained by going to the keys section of the developer section
		//teamID - Your 10-character Team ID
		//clientID - Your Services ID, e.g. com.aaronparecki.services
		//keyID - Find the 10-char Key ID value from the portal
		secret, err = apple.GenerateClientSecret(authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, authCnfgrn.AuthConfig.AuthPrvds.Apple.Tid, bid, authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky)
		if err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> apple.GenerateClientSecret()", bcnmafiacommon.E001400011, bcnmafiacommon.E001400011Caus, bcnmafiacommon.E001400011Msg, err)
		}

		vReq = apple.AppValidationTokenRequest{
			ClientID:     bid,
			ClientSecret: secret,
			Code:         pSocCertCd,
		}

		// Do the verification
		err = client.VerifyAppToken(context.Background(), vReq, &resp)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr --> VerifyAppToken : secret", secret)
			return enc.NewErrNCode("GetSocFetchUsr() --> VerifyAppToken()", bcnmafiacommon.E001400012, bcnmafiacommon.E001400012Caus, bcnmafiacommon.E001400012Msg, err)
		}

		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> VerifyAppToken.resp", resp)

		if resp.Error != "" {
			utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr --> VerifyAppToken : vReq", vReq)
			return enc.NewErrNCode("GetSocFetchUsr() --> VerifyAppToken() response", bcnmafiacommon.E001400006, bcnmafiacommon.E001400006Caus, bcnmafiacommon.E001400006Msg, errors.New("apple returned an error: "+resp.Error+" - "+resp.ErrorDescription))
		}

		// Get the unique user ID
		unique, err = apple.GetUniqueID(resp.IDToken)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "resp.IDToken", resp.IDToken)
			return enc.NewErrNCode("GetSocFetchUsr() --> VerifyAppToken() unique", bcnmafiacommon.E001400014, bcnmafiacommon.E001400014Caus, bcnmafiacommon.E001400014Msg, err)
		}

		// Get the email
		claim, err = apple.GetClaims(resp.IDToken)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "resp.IDToken", resp.IDToken)
			return enc.NewErrNCode("GetSocFetchUsr() --> VerifyAppToken() claim", bcnmafiacommon.E001400013, bcnmafiacommon.E001400013Caus, bcnmafiacommon.E001400013Msg, err)
		}

		email = (*claim)["email"]
		emailVerified = (*claim)["email_verified"]
		isPrivateEmail = (*claim)["is_private_email"]

		utility.PrintLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> unique", unique)
		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> email", email)
		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> emailVerified", emailVerified)
		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> isPrivateEmail", isPrivateEmail)

		usr.UserID = unique
		usr.Email = fmt.Sprintf("%v", email)

		return enc
	// 구글
	case strings.Compare(usr.Provider, "google") == 0:

		type googleUser struct {
			ID        string `json:"id"`
			Email     string `json:"email"`
			Name      string `json:"name"`
			FirstName string `json:"given_name"`
			LastName  string `json:"family_name"`
			Link      string `json:"link"`
			Picture   string `json:"picture"`
		}

		var (
			u             googleUser
			response      *http.Response
			responseBytes []byte
		)

		// get goth.Provider
		provider, err = goth.GetProvider(usr.Provider)
		if err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> GetProvider()", bcnmafiacommon.E001400001, bcnmafiacommon.E001400001Caus, bcnmafiacommon.E001400001Msg, err)
		}
		// get google.Provider
		p := provider.(*google.Provider)

		// get google user info
		response, err = p.Client().Get(bcnmafiamem.GoogleEndpointProfile + "?access_token=" + url.QueryEscape(pSocCertCd))
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			return enc.NewErrNCode("GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}
		defer func(Body io.ReadCloser) {
			err = Body.Close()
			if err != nil {
				enc = enc.NewErrNCode("GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
				return
			}
		}(response.Body)

		// check response code
		if response.StatusCode != http.StatusOK {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> response.StatusCode", fmt.Errorf("%s responded with a %d trying to fetch user information", "google", response.StatusCode))
			return enc.NewErrNCode("GetSocFetchUsr() --> response.StatusCode", bcnmafiacommon.E001400008, bcnmafiacommon.E001400008Caus, bcnmafiacommon.E001400008Msg, nil)
		}

		// read response body
		responseBytes, err = ioutil.ReadAll(response.Body)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> ioutil.ReadAll(response.Body) response.Body : ", response.Body)
			utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> ioutil.ReadAll(response.Body) response.Body : ", response.Body)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> ioutil.ReadAll(response.Body)", err)
			return enc.NewErrNCode("GetSocFetchUsr() --> ioutil.ReadAll(response.Body)", bcnmafiacommon.E001400009, bcnmafiacommon.E001400009Caus, bcnmafiacommon.E001400009Msg, err)
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "googleUser responseBytes", responseBytes)

		// Unmarshal google user to response body
		if err = json.Unmarshal(responseBytes, &u); err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> json.Unmarshal(responseBytes, &u)", bcnmafiacommon.E001400010, bcnmafiacommon.E001400010Caus, bcnmafiacommon.E001400010Msg, err)
		}

		// Extract the user data we got from Google into our goth.User.
		usr.Name = u.Name
		usr.FirstName = u.FirstName
		usr.LastName = u.LastName
		usr.NickName = u.Name
		usr.Email = u.Email
		usr.AvatarURL = u.Picture
		usr.UserID = u.ID

		// Google provides other useful fields such as 'hd'; get them from RawData
		if err := json.Unmarshal(responseBytes, &usr.RawData); err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> json.Unmarshal(responseBytes, &usr.RawData)", bcnmafiacommon.E001400010, bcnmafiacommon.E001400010Caus, bcnmafiacommon.E001400010Msg, err)
		}

		return enc
	// 카카오
	case strings.Compare(usr.Provider, "kakao") == 0:

		type kakaoUser struct {
			ID         int `json:"id"`
			Properties struct {
				Nickname       string `json:"nickname"`
				ThumbnailImage string `json:"thumbnail_image"`
				ProfileImage   string `json:"profile_image"`
			} `json:"properties"`
			KakaoAccount struct {
				Email string `json:"email"`
			} `json:"kakao_account"`
		}

		var (
			u             kakaoUser
			c             *http.Client
			req           *http.Request
			response      *http.Response
			responseBytes []byte
		)

		// get goth.Provider
		provider, err = goth.GetProvider(usr.Provider)
		if err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> GetProvider()", bcnmafiacommon.E001400001, bcnmafiacommon.E001400001Caus, bcnmafiacommon.E001400001Msg, err)
		}
		// get kakao.Provider
		p := provider.(*kakao.Provider)

		// get kakao user info
		req, err = http.NewRequest("GET", bcnmafiamem.KakaoEndpointUser, nil)
		if err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> bcnmafiamem.KakaoEndpointUser", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}
		req.Header.Add("Authorization", "Bearer "+pSocCertCd)
		c = p.Client()
		response, err = c.Do(req)
		if err != nil {
			if response != nil {
				err = response.Body.Close()
				if err != nil {
					return enc.NewErrNCode("GetSocFetchUsr() --> c.Do(req)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
				}
			}
			return enc.NewErrNCode("GetSocFetchUsr() --> c.Do(req)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}

		// check response code
		if response.StatusCode != http.StatusOK {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> response.StatusCode", fmt.Errorf("%s responded with a %d trying to fetch user information", "kakao", response.StatusCode))
			return enc.NewErrNCode("GetSocFetchUsr() --> response.StatusCode", bcnmafiacommon.E001400008, bcnmafiacommon.E001400008Caus, bcnmafiacommon.E001400008Msg, nil)
		}

		// read response body
		responseBytes, err = ioutil.ReadAll(response.Body)
		if err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> ioutil.ReadAll(response.Body)", bcnmafiacommon.E001400009, bcnmafiacommon.E001400009Caus, bcnmafiacommon.E001400009Msg, err)
		}

		// decode kakao user to response body
		if err = json.NewDecoder(bytes.NewReader(responseBytes)).Decode(&u); err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> json.NewDecoder", bcnmafiacommon.E001400010, bcnmafiacommon.E001400010Caus, bcnmafiacommon.E001400010Msg, err)
		}

		id := strconv.Itoa(u.ID)

		usr.NickName = u.Properties.Nickname
		usr.AvatarURL = u.Properties.ProfileImage
		usr.UserID = id
		usr.Email = u.KakaoAccount.Email

		return enc
	}
	return enc
}

// getMmbInfoAndSocialGearInfo 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Summary : pMmbRegId로 조회
// @Description : 회원등록아이디로 회원정보 및 소셜연동정보 조회
// @Param db *gorm.DB, err error, mmbRegId string, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return error
func getMmbInfoAndSocialGearInfo(db *gorm.DB, err error, pMmbRegId string, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo) (enc *utility.ErrNCode) {
	// 등록된 사용자 정보 조회
	utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoAndSocialGearInfo() --> pMmbRegId", pMmbRegId)
	err = db.Model(&pMmbInfo).Where("mmb_reg_id = ?", pMmbRegId).
		Limit(1).Find(&pMmbInfo).Error
	if err != nil {
		return enc.NewErrNCode("getMmbInfoAndSocialGearInfo() --> pMmbInfo", bcnmafiacommon.E000400001, bcnmafiacommon.E000400001Caus, bcnmafiacommon.E000400001Msg, err)
	}
	if len(pMmbInfo.MmbRegId) < 1 {
		return enc.NewErrNCode("getMmbInfoAndSocialGearInfo() --> pMmbInfo", bcnmafiacommon.E000400001, bcnmafiacommon.E000400001Caus, bcnmafiacommon.E000400001Msg, err)
	}
	// 등록된 사용자의 소셜연동정보 조회
	err = db.Model(&pMsgi).Where("mmb_reg_id = ?", pMmbRegId).
		Limit(1).Find(&pMsgi).Error
	if err != nil {
		return enc.NewErrNCode("getMmbInfoAndSocialGearInfo() --> pMsgi", bcnmafiacommon.E000400002, bcnmafiacommon.E000400002Caus, bcnmafiacommon.E000400002Msg, err)
	}
	if len(pMsgi.MmbRegId) < 1 {
		return enc.NewErrNCode("getMmbInfoAndSocialGearInfo() --> pMsgi", bcnmafiacommon.E000400002, bcnmafiacommon.E000400002Caus, bcnmafiacommon.E000400002Msg, err)
	}
	return enc
}

// getMmbInfoNSocial
// @Summary : 공급자와 소셜키(소셜아이디)로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Description : 탈퇴된 회원은 가장 마지막으로 탈퇴한 회원을 조회함.
// @Param db *gorm.DB, err error, mmbRegId string, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return error
func getMmbInfoNSocial(db *gorm.DB, pSocUserID string, pProvider string, pMmbInfo *dbmlmafiamem.MmbInfo,
	pMsgi *dbmlmafiamem.MmbSocGearInfo, pMmbInfoNSocial *bmlmafiamem.MmbInfoNSocial) (enc *utility.ErrNCode) {
	var (
		err      error
		cnt      int64
		crdValid *gorm.DB
	)
	// 애플의 경우 이메일이 변경될 수 있음. 애플회원이 이메일을 숨길 경우 애플에서 제공하는 별도의 이메일 주소로 변경됨. 그러므로 이메일이 아닌 소셜키로 조회
	crdValid = db.Select(`mi.mmb_reg_id
								, mi.mmb_ntry_typ_cd
								, mi.mmb_st_cd
								, mi.mmb_no
								, mi.nick
								, mi.st_msg
								, mi.korn_nm
								, mi.eng_nm
								, mi.birthdt
								, mi.gndr_cd
								, mi.eml
								, mi.cphone_cnty_no
								, mi.cphone_no
								, mi.ci
								, mi.pin_no
								, mi.mmb_grd_cd
								, mi.prof_nft_crd_reg_id
								, mi.act_info_rlse_yn
								, mi.sys_noti_notc_yn
								, mi.stk_notc_yn
								, mi.ntrydt
								, mi.wtddt
								, mi.inactdt
								, mi.gogl_otimp_ky
								, mi.chg_gogl_otimp_ky
								, mi.moddt
								, mi.modifr
								, msgi.mmb_soc_cert_cd
								, msgi.regdt
								, msgi.soc_gear_ky
								`).
		Table(`mmb_info mi`).
		Joins(`inner join (select * from mmb_soc_gear_info where mmb_soc_cert_cd = ?) msgi
				on msgi.mmb_reg_id = mi.mmb_reg_id
				and msgi.soc_gear_ky = ?`, pProvider, pSocUserID) // 소셜연동키(이메일), 회원 소셜 인증 코드(공급자)
	err = crdValid.Count(&cnt).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
		return enc.NewErrNCode("getMmbInfoNSocial() --> count(pMmbInfoNSocial)", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
	}

	// db 인스언스 재사용을 위한 신규 세션 생성
	crdValid = crdValid.Session(&gorm.Session{})
	// 탈퇴한 회원이 신규 가입시 탈퇴했던 계정을 유지한 채로 새로 회원등록이 되므로 한 소셜정보로 탈퇴한 계정으로 인해 여러 계정이 있을 수 있으므로 탈퇴한 계정은 제거시킴
	// 계정이 1개만 존재하는 경우 탈퇴계정을 확인하여야 하기 때문에 조회된 계정 개수를 확인해야만 함
	if cnt > 0 {
		// 탈퇴된 회원을 제외하고 조회 - 회원이 조회되지 않을 수 있기 때문에 가상으로 조회
		err = crdValid.Where(`mmb_st_cd != ?`, bcnmafiamem.Memberstatewithddt).Count(&cnt).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
			return enc.NewErrNCode("getMmbInfoNSocial() --> count(pMmbInfoNSocial)", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
		}
		if cnt < 1 {
			// 전혀 조회되지 않았다면 탈퇴회원중 탈퇴일 마지막인 회원으로 조회
			crdValid = crdValid.Order(`wtddt desc`).Limit(1)
		} else {
			// 탈퇴회원이 아닌 정상회원을 조회
			crdValid = crdValid.Where(`mmb_st_cd != ?`, bcnmafiamem.Memberstatewithddt)
		}
	}
	err = crdValid.Find(&pMmbInfoNSocial).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
		return enc.NewErrNCode("getMmbInfoNSocial() --> pMmbInfoNSocial", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial > pMmbInfoNSocial", pMmbInfoNSocial)

	if crdValid.RowsAffected < 1 {
		return enc
	}

	pMmbInfo.MmbRegId = pMmbInfoNSocial.MmbRegId
	pMmbInfo.MmbNtryTypCd = pMmbInfoNSocial.MmbNtryTypCd
	pMmbInfo.MmbStCd = pMmbInfoNSocial.MmbStCd
	pMmbInfo.MmbNo = pMmbInfoNSocial.MmbNo
	pMmbInfo.Nick = pMmbInfoNSocial.Nick
	pMmbInfo.StMsg = pMmbInfoNSocial.StMsg
	pMmbInfo.KornNm = pMmbInfoNSocial.KornNm
	pMmbInfo.EngNm = pMmbInfoNSocial.EngNm
	pMmbInfo.Birthdt = pMmbInfoNSocial.Birthdt
	pMmbInfo.GndrCd = pMmbInfoNSocial.GndrCd
	pMmbInfo.Eml = pMmbInfoNSocial.Eml
	pMmbInfo.CphoneCntyNo = pMmbInfoNSocial.CphoneCntyNo
	pMmbInfo.CphoneNo = pMmbInfoNSocial.CphoneNo
	pMmbInfo.Ci = pMmbInfoNSocial.Ci
	pMmbInfo.PinNo = pMmbInfoNSocial.PinNo
	pMmbInfo.MmbGrdCd = pMmbInfoNSocial.MmbGrdCd
	pMmbInfo.ProfNftCrdRegId = pMmbInfoNSocial.ProfNftCrdRegId
	pMmbInfo.ActInfoRlseYn = pMmbInfoNSocial.ActInfoRlseYn
	pMmbInfo.SysNotiNotcYn = pMmbInfoNSocial.SysNotiNotcYn
	pMmbInfo.StkNotcYn = pMmbInfoNSocial.StkNotcYn
	pMmbInfo.Ntrydt = pMmbInfoNSocial.Ntrydt
	pMmbInfo.Wtddt = pMmbInfoNSocial.Wtddt
	pMmbInfo.Inactdt = pMmbInfoNSocial.Inactdt
	pMmbInfo.GoglOtimpKy = pMmbInfoNSocial.GoglOtimpKy
	pMmbInfo.ChgGoglOtimpKy = pMmbInfoNSocial.ChgGoglOtimpKy
	pMmbInfo.Moddt = pMmbInfoNSocial.Moddt
	pMmbInfo.Modifr = pMmbInfoNSocial.Modifr

	pMsgi.MmbRegId = pMmbInfoNSocial.MmbRegId
	pMsgi.MmbSocCertCd = pMmbInfoNSocial.MmbSocCertCd
	pMsgi.SocGearKy = pMmbInfoNSocial.SocGearKy
	pMsgi.Regdt = pMmbInfoNSocial.Regdt
	pMsgi.Moddt = pMmbInfoNSocial.Moddt

	utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial > pMmbInfo %+v", *pMmbInfo)
	utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial > pMsgi %+v", *pMsgi)

	return enc
}

// deleteAndMakeAppSessionToken 앱세션정보를 레디스에서 삭제 후 재등록
// @Summary :
// @Description : 앱세션토큰을 갱신하고 갱신한 앱세션토큰을 반환
// @Param c *gin.Context, db *gorm.DB, rClient *utility.RedisClient, err error, pTknType string, pTokenInfo bmlmafiacommon.WebAppTokenInfo, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return token string, error
func deleteAndMakeAppSessionToken(pTokenKey string, db *gorm.DB, rClient *utility.RedisClient, err error, pTknType string,
	pTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo) (encToken string, enc *utility.ErrNCode) {
	// [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// 해당 키가 없더라도 무관할 것으로 생각됨. 있다면 삭제하고 없다고 해도 오류를 클라이언트까지 응답을 반환하지 않아도 됨.
	err = rClient.DelKey(pTokenKey)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "deleteAndMakeAppSessionToken --> DelKey() pTokenKey", pTokenKey)
		return encToken, enc.NewErrNCode("deleteAndMakeAppSessionToken --> Error to delete redis appToken", bcnmafiacommon.E000400004, bcnmafiacommon.E000400004Caus, bcnmafiacommon.E000400004Msg, err)
	}

	newWebAppTokenInfo := bmlmafiacommon.WebAppTokenInfo{
		TokenType:         pTknType,                  // pTknType(토큰타입), --> Public(b) : 최초 접속,  Private(p) : 로그인, Security(s) : 보안 적용
		TokenCntnDvCd:     pTokenInfo.TokenCntnDvCd,  // pCntnDvCd(접속구분코드)
		TokenMmbSocCertCd: pMsgi.MmbSocCertCd,        // 소셜인증코드
		TokenMmbNo:        pMmbInfo.MmbNo,            // pMmbNo(회원번호)
		TokenMmbRegID:     pMmbInfo.MmbRegId,         // pMmbRegID(회원등록ID)
		TokenMmbStCd:      pMmbInfo.MmbStCd,          // 회원상태코드
		TokenMmbCntnIP:    pTokenInfo.TokenMmbCntnIP, // pMmbCntnIP(회원접속IP)
		TokenUDID:         pTokenInfo.TokenUDID,      // pUDID(앱UDID)
		TokenMbleOsCd:     pTokenInfo.TokenMbleOsCd,
		TokenTimeStamp:    pTokenInfo.TokenTimeStamp,
		TokenTimeGap:      pTokenInfo.TokenTimeGap,
	}

	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	token, encToken, success, errCd, errMsg := utility.MakeToken(db,
		newWebAppTokenInfo.TokenType,
		newWebAppTokenInfo.TokenCntnDvCd,
		newWebAppTokenInfo.TokenMmbSocCertCd,
		newWebAppTokenInfo.TokenMmbNo,
		newWebAppTokenInfo.TokenMmbRegID,
		newWebAppTokenInfo.TokenMmbCntnIP,
		newWebAppTokenInfo.TokenUDID,
		newWebAppTokenInfo.TokenMbleOsCd,
	)
	if success != true {
		utility.PrintLog(bcncommon.SystemLogDebug, `newWebAppTokenInfo TokenType=%s TokenCntnDvCd=%s TokenMmbSocCertCd=%s TokenMmbSocCertCd=%s TokenMmbNo=%s
		TokenMmbRegID=%s TokenMmbStCd=%s TokenMmbCntnIP=%s TokenUDID=%s TokenMbleOsCd=%s TokenTimeStamp=%s TokenTimeGap=%s`,
			newWebAppTokenInfo.TokenType,
			newWebAppTokenInfo.TokenCntnDvCd,
			newWebAppTokenInfo.TokenMmbSocCertCd,
			newWebAppTokenInfo.TokenMmbNo,
			newWebAppTokenInfo.TokenMmbRegID,
			newWebAppTokenInfo.TokenMmbStCd,
			newWebAppTokenInfo.TokenMmbCntnIP,
			newWebAppTokenInfo.TokenUDID,
			newWebAppTokenInfo.TokenMbleOsCd,
			newWebAppTokenInfo.TokenTimeStamp,
			newWebAppTokenInfo.TokenTimeGap,
		)
		return encToken, enc.NewErrNCode("deleteAndMakeAppSessionToken --> Error MakeToken", errCd, "", errMsg, errors.New("신규 토큰생성 실패"))
	}

	// 토큰 저장
	if rClient == nil {
		rClient = utility.RedisInit()
	}
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:       token,
		RsaPrivateKey:   "",
		RsaPublicKey:    "",
		AppRsaPublicKey: "",
		SessionAesKey:   "",
	}
	err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "deleteAndMakeAppSessionToken --> SetKey() newRedisTokenInfo", newRedisTokenInfo)
		return encToken, enc.NewErrNCode("deleteAndMakeAppSessionToken --> SetKey() newRedisTokenInfo", bcnmafiacommon.E000400005, bcnmafiacommon.E000400005Caus, bcnmafiacommon.E000400005Msg, err)
	}

	return encToken, enc
}

// saveMmbLgnHist 회원가입/로그인시 로그인 히스토리 저장
// @Summary :
// @Description : 앱세션토큰을 갱신하고 갱신한 앱세션토큰을 반환
// @Param tx *gorm.DB, err error, pTokenInfo bmlmafiacommon.WebAppTokenInfo, srvrTime time.Time, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return error
func saveMmbLgnHist(tx *gorm.DB, err error, pTokenInfo bmlmafiacommon.WebAppTokenInfo, pSrvrTime time.Time, pMmbInfo *dbmlmafiamem.MmbInfo,
	pMsgi *dbmlmafiamem.MmbSocGearInfo) (enc *utility.ErrNCode) {
	// 로그인 이력 갱신 - 성공이든 실패든 모두 기록
	mmbLgnHist := dbmlmafiamem.MmbLgnHist{
		MmbRegId:     pMmbInfo.MmbRegId,
		LgnDtm:       pSrvrTime,
		MmbSocCertCd: pMsgi.MmbSocCertCd,
		LgnStCd:      stLoginSocial["Y"],
		LgnIp:        pTokenInfo.TokenMmbCntnIP,
		LgnDvCd:      cntnToLgnDvCd[pTokenInfo.TokenCntnDvCd],
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "saveMmbLgnHist --> mmbLgnHist", mmbLgnHist)
	switch {
	case len(mmbLgnHist.MmbRegId) < 1:
		return enc.NewErrNCode("saveMmbLgnHist", bcnmafiacommon.E000500007, bcnmafiacommon.E000500007Caus, bcnmafiacommon.E000500007Msg, nil)
	case len(mmbLgnHist.MmbSocCertCd) < 1:
		return enc.NewErrNCode("saveMmbLgnHist", bcnmafiacommon.E000500008, bcnmafiacommon.E000500008Caus, bcnmafiacommon.E000500008Msg, nil)
	case len(mmbLgnHist.LgnStCd) < 1:
		return enc.NewErrNCode("saveMmbLgnHist", bcnmafiacommon.E000500009, bcnmafiacommon.E000500009Caus, bcnmafiacommon.E000500009Msg, nil)
	case len(mmbLgnHist.LgnIp) < 1:
		return enc.NewErrNCode("saveMmbLgnHist", bcnmafiacommon.E000500010, bcnmafiacommon.E000500010Caus, bcnmafiacommon.E000500010Msg, nil)
	}
	tx1 := tx.Model(&mmbLgnHist).Create(&mmbLgnHist)
	err = tx1.Error
	if err != nil {
		return enc.NewErrNCode("saveMmbLgnHist --> mmbLgnHist", bcnmafiacommon.E000500011, bcnmafiacommon.E000500011Caus, bcnmafiacommon.E000500011Msg, err)
	}
	if tx1.RowsAffected < 1 {
		return enc.NewErrNCode("saveMmbLgnHist --> mmbLgnHist", bcnmafiacommon.E000500012, bcnmafiacommon.E000500012Caus, bcnmafiacommon.E000500012Msg, nil)
	}
	return enc
}

// checkSignUpProcessStep 회원의 가입상태코드로 가입단계를 체크
// @Summary : 가입상태코드가 원하는 단계와 일치하는지를 확인. 일치할 경우 enc = nil
// @Description :
// @Param db *gorm.DB, pMmbStCd string, pTargetStep bcnmafiamem.Status, pWithdrawalDt time.Time
// @Return enc *utility.ErrNCode
func checkSignUpProcessStep(db *gorm.DB, pMmbStCd string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pTargetStep string, pWithdrawalDt time.Time) (enc *utility.ErrNCode) {
	utility.PrintLog(bcncommon.SystemLogDebug, "checkSignUpProcessStep --> pMmbStCd", pMmbStCd, "pTargetStep", pTargetStep, "pWithdrawalDt", pWithdrawalDt)

	switch pMmbStCd {
	case bcnmafiamem.Memberstatestop: // 회원상태정지
		return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400012, bcnmafiacommon.E000400012Caus, bcnmafiacommon.E000400012Msg, nil)
	case bcnmafiamem.Memberstatewithddt: // 회원상태탈퇴
		// 탈퇴 후 7일 경과되지 않은 회원의 경우에만 안내
		if !nowIsAfterDays(db, pWithdrawalDt, 7) {
			return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400013, bcnmafiacommon.E000400013Caus,
				bcnmafiacommon.E000400013Msg, errors.New("탈퇴일 : "+pWithdrawalDt.String()+", "+getKoreanDateString(pWithdrawalDt)))
		}
		return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400035, bcnmafiacommon.E000400035Caus, bcnmafiacommon.E000400035Msg, nil)
	case bcnmafiamem.Memberstateinatvt: // 회원상태휴면
		return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400014, bcnmafiacommon.E000400014Caus, bcnmafiacommon.E000400014Msg, nil)
	default:
		if strings.Compare(pMmbStCd, pTargetStep) != 0 {
			switch pMmbStCd {
			case bcnmafiamem.Nothing: // 미가입
				return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400054, bcnmafiacommon.E000400054Caus, bcnmafiacommon.E000400054Msg, nil)
			case bcnmafiamem.Socialcertfccompl: // 소셜인증완료
				return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400015, bcnmafiacommon.E000400015Caus, bcnmafiacommon.E000400015Msg, nil)
			case bcnmafiamem.Otpcertfccompl: // OTP인증완료
				return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400017, bcnmafiacommon.E000400017Caus, bcnmafiacommon.E000400017Msg, nil)
			case bcnmafiamem.Concernsphereregcompl: // 관심분야등록완료
				return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400016, bcnmafiacommon.E000400016Caus, bcnmafiacommon.E000400016Msg, nil)
			case bcnmafiamem.Nicknameregcompl: // 닉네임등록완료
				// 아이폰은 예외 - 구글 OTP를 건너띄고 핀번호 입력단계로 안내
				if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
					return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400017, bcnmafiacommon.E000400017Caus, bcnmafiacommon.E000400017Msg, nil)
				}
				return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400043, bcnmafiacommon.E000400043Caus, bcnmafiacommon.E000400043Msg, nil)
			case bcnmafiamem.Pinnumbersettupcompl: // 핀번호설정완료(회원등록완료)
				return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Caus, bcnmafiacommon.E000400045Msg, nil)
			}
		}
	}
	return enc
}

// checkStepAndGetMmbInfoAndGetSocialGearInfo 회원정보와 소셜연동정보를 조회하여 가입 단계를 체크
// @Summary : 회원상태코드를 확인하여 프로세스에 맞는 단계가 맞는지 확인.
// @Description : pConditionStep이 회원상태코드와 동일하다면 오류 메시지가 없음.
// @Param db *gorm.DB, mmbStCd string, pTargetStep bcnmafiamem.Status, withdrawalDt time.Time
// @Return error
func checkStepAndGetMmbInfoAndGetSocialGearInfo(db *gorm.DB, err error, mmbRegId string, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo,
	pTargetStep string) (enc *utility.ErrNCode) {
	utility.PrintLog(bcncommon.SystemLogDebug, "checkStepAndGetMmbInfoAndGetSocialGearInfo --> pTargetStep", pTargetStep)
	// 회원정보와 소셜연동정보를 조회
	enc = getMmbInfoAndSocialGearInfo(db, err, mmbRegId, pMmbInfo, pMsgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "checkStepAndGetMmbInfoAndGetSocialGearInfo --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return enc
	}
	// 가입 단계를 체크
	enc = checkSignUpProcessStep(db, pMmbInfo.MmbStCd, pWebAppTokenInfo, pTargetStep, pMmbInfo.Wtddt.Time)
	return enc
}

// nowIsAfterDays 현재 시간이 targetT 시간보다 rangeDt 날짜만큼 이후인지 확인
// @Summary :
// @Description :
// @Param db *gorm.DB, targetT time.Time, rangeDt int
// @Return bool
func nowIsAfterDays(db *gorm.DB, targetT time.Time, pDuration int) bool {
	destDt := targetT.AddDate(0, 0, +pDuration)
	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	return srvrTime.After(destDt)
}

// MmbStplList MEM-01-001 회원 약관 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB
// @Return bmlmafiamem.MmbStplListReply, bool, string, string
func MmbStplList(db *gorm.DB) (bmlmafiamem.MmbStplListReply, bool, string, string) {
	var (
		dbmlStplInfo dbmlmafiamem.StplInfo
		membersTips  []bmlmafiamem.MmbStp
		reply        bmlmafiamem.MmbStplListReply
		err          error
		enc          *utility.ErrNCode
	)

	// 약관 목록 조회
	err = db.Select(`stpl_info.stpl_no				StplNo
							, cci.com_cd_nm 				StplNm
							, stpl_info.mdty_yn 			MdtyYn
							, stpl_info.stpl_cd 			StplCd
							, stpl_info.stpl_offr_cd 		StplOffrCd
							, stpl_info.stpl_ctt 			StplCtt
							, stpl_info.stpl_file_logic_path StplFileUrl
							`).
		Model(&dbmlStplInfo).
		Joins(`inner join com_cd_info cci on cci.com_cd = stpl_info.stpl_offr_cd`).
		Scan(&membersTips).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbStplList --> Find(&dbmlStplInfos, &dbmlStplInfos)", bcnmafiacommon.E000400047, bcnmafiacommon.E000400047Caus, bcnmafiacommon.E000400047Msg, err)
		return reply, false, enc.Code(), err.Error()
	}

	reply.StplList = membersTips

	if len(reply.StplList) < 1 || reply.StplList == nil {
		reply.StplList = make([]bmlmafiamem.MmbStp, 0)
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "MmbStplList > reply %+v", reply)

	return reply, true, "", ""
}

// SocCert MEM-02-001 소셜 인증 요청
// @Summary : 클라이언트에서 소셜공급자와 연동하여 엑세스토큰을 받고, 백앤드로 엑세스토큰을 던져 소셜공급자로부터 사용자를 조회한 후 회원가입
// @Description : 카카오, 구글은 엑세스토큰으로 사용자 조회를 하고, 애플은 인증코드로 id토큰을 받아서 디코딩하여 사용자정보를 획득함. 이 때 사용자의 소셜 유니크아이디를 DB에 저장 후 다른 서비스에서 소셜관련 연동시 키로 사용되어짐.
// @Param c *gin.Context, pTokenKey string, pHttpReqNRes *bmlmafiamem.HttpReqNRes, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.SocCertReq
// @Return bmlmafiamem.SocCertReply, bool, string, string
// TODO : 소셜 로그인을 생략하여 임의로 가입시 아래 파라미터들을 요청 파라미터에 추가하여 테스트한다.
//"social_user_eml": "test3@gmail.com",
//"social_prvd": "kakao"
//"social_fake": "Y"
func SocCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.SocCertReq) (bmlmafiamem.SocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		srvrTime time.Time
		tx       *gorm.DB
		crdValid *gorm.DB

		reply          bmlmafiamem.SocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		comCdInfo    dbmlcommon.ComCdInfo
		mmbInfo      dbmlmafiamem.MmbInfo
		msgi         dbmlmafiamem.MmbSocGearInfo
		mmbDvic      dbmlmafiamem.MmbDvic
		mmbStplAgrm  dbmlmafiamem.MmbStplAgrm
		mmbStplAgrms []dbmlmafiamem.MmbStplAgrm
		stpls        []dbmlmafiamem.StplInfo

		rClient utility.RedisClient
		enc     *utility.ErrNCode
		err     error

		user User
	)

	// 동의항목 확인 - 필수
	if len(pRequest.AgrmStplList) < 1 {
		enc = enc.NewErrNCode("SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E000400006, bcnmafiacommon.E000400006Caus, bcnmafiacommon.E000400006Msg, enc)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입단계에서의 토큰은 b토큰 - 회원가입이 완전히 끝나는 핀번호 저장이 완료되어야만 p토큰으로 발행함.
	tokenType = bcnmafiamem.TokenTypeB

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	utility.PrintLog(bcncommon.SystemLogDebug, "서버 시간", srvrTime)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 임의로 소셜인증을 건너뛸 때
	// TODO : 개발용 소스코드. 로그모드가 디버그 일 때만
	if strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) && strings.Compare(pRequest.SocialFake, "Y") == 0 {
		user.Email = pRequest.SocialUserEmail
		user.AccessToken = pRequest.SocCertCd
		user.Provider = pRequest.SocialPrvd
		user.UserID = uuid.New().String()
	} else {
		// 소셜인증
		enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo)
		if enc != nil {
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(user.UserID) < 1 {
			enc = enc.NewErrNCode("SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, enc)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(user.Email) < 1 {
			enc = enc.NewErrNCode("SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, enc)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 소셜키(소셜아이디)로 회원을 조회
		enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SocCert --> getMmbInfoNSocial()", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}

		// 이미 회원인 경우
		if len(mmbInfo.MmbRegId) > 0 {
			// 소셜인증요청시에는 가입상태코드가 비어 있어야 가입이 가능하므로 타겟단계는 nothing
			enc = checkSignUpProcessStep(db, mmbInfo.MmbStCd, pWebAppTokenInfo, bcnmafiamem.Nothing, mmbInfo.Wtddt.Time)
			// 이미 회원이기 때문에 무조건 enc는 nil일 수 엇음
			if enc != nil {
				utility.PrintLog(bcncommon.SystemLogError, "SocCert --> checkSignUpProcessStep()", enc.Code(), enc.Msg())

				// 회원의 상태에 따른 처리
				switch mmbInfo.MmbStCd {
				case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
					return reply, false, enc.Code(), enc.Msg()
				case bcnmafiamem.Memberstatewithddt:
					if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
						// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
					} else {
						// E000400013 탈퇴 후 7일 경과되지 않은 회원
						return reply, false, enc.Code(), enc.Msg()
					}
				case bcnmafiamem.Socialcertfccompl, bcnmafiamem.Otpcertfccompl, bcnmafiamem.Concernsphereregcompl, bcnmafiamem.Nicknameregcompl:
					// 아이폰은 예외 - 닉네임까지만 진행된었다면, 핀번호를 설정할 수 있도록 Otp완료로 설정
					if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
						switch mmbInfo.MmbStCd {
						case bcnmafiamem.Nicknameregcompl:
							// 회원정보 가입상태코드를 닉네임 완료로 변경
							mmbInfo.MmbStCd = bcnmafiamem.Otpcertfccompl
							mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
							mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
							crdValid = tx.Updates(&mmbInfo)
							err = crdValid.Error
							if err != nil {
								tx.Rollback()
								utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> Updates(&mmbInfo) mmbInfo", mmbDvic)
								enc = enc.NewErrNCode("LgnSocCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
								return reply, false, enc.Code(), enc.Msg()
							}
							if crdValid.RowsAffected < 1 {
								tx.Rollback()
								enc = enc.NewErrNCode("LgnSocCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
								return reply, false, enc.Code(), enc.Msg()
							}
							crdValid = nil
						}
					}
					// 상태코드 메시지
					err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
						Limit(1).Find(&comCdInfo).Error
					if err != nil {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
						enc = enc.NewErrNCode("SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
						return reply, false, enc.Code(), enc.Msg()
					}

					// -------------3-8. [Redis] 기존 앱세션토큰 삭제
					// -------------3-9. [Redis] 앱세션토큰 저장
					sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, tx, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
					if enc != nil {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken()", enc.Error())
						return reply, false, enc.Code(), enc.Msg()
					}

					// 트랜잭션 COMMIT and 오류시 Rollback
					txErr := tx.Commit().Error
					if txErr != nil {
						tx.Rollback()
						enc = enc.NewErrNCode("SocCert --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
						return reply, false, enc.Code(), enc.Msg()
					}

					reply.SessTkn = sessTkn
					reply.MmbStCd = mmbInfo.MmbStCd
					reply.MmbNtryStMsg = comCdInfo.RefnValue1

					return reply, true, "", ""
				case bcnmafiamem.Pinnumbersettupcompl:
					// 회원가입이 완료된 경우 로그인을 안내해야 함.
					enc = enc.NewErrNCode("SocCert --> checkSignUpProcessStep()", bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Caus, bcnmafiacommon.E000400045Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				default:
					// 이 경우는 있을 수 없으므로 오류 처리
					// bcnmafiamem.Nothing 포함
					enc = enc.NewErrNCode("SocCert --> checkSignUpProcessStep()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, errors.New(enc.Code()))
					return reply, false, enc.Code(), enc.Msg()
				}
			}
		}
	}

	// -------------3-6. 회원 등록절차
	// -------------3-6-1. [DB] 회원등록 - 회원 정보 저장(*회원등록ID, *회원상태코드 :  MB00500001, *회원번호, 한글성명, 생년월일, 성별코드, 이메일)
	// 회원정보
	mmbInfo.InitMmbInfo()
	mmbInfo.MmbRegId = utility.MakeBizID("M", 5)
	mmbInfo.MmbStCd = bcnmafiamem.Socialcertfccompl // 소셜인증완료
	mmbInfo.MmbNo = utility.MakeBizNumber("M", 19)
	mmbInfo.Nick = user.NickName
	mmbInfo.KornNm = user.Name
	mmbInfo.Eml = user.Email
	mmbInfo.MmbGrdCd = bcnmafiamem.MmbGrdCommon
	mmbInfo.ActInfoRlseYn = bcnmafiacart.FlagY
	mmbInfo.SysNotiNotcYn = bcnmafiacart.FlagY
	mmbInfo.StkNotcYn = bcnmafiacart.FlagY
	mmbInfo.Ntrydt = srvrTime

	crdValid = tx.Create(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "SocCert --> Create(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewErrNCode("SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400018, bcnmafiacommon.E000400018Caus, bcnmafiacommon.E000400018Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400019, bcnmafiacommon.E000400019Caus, bcnmafiacommon.E000400019Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-6-2. [DB] 회원소셜정보등록 - 회원 소셜 연동 정보 저장(회원등록ID, 회원소셜인증코드 : MB00400001, 소셜연동키)
	// 회원소셜연동정보
	msgi.MmbRegId = mmbInfo.MmbRegId
	msgi.MmbSocCertCd = providerLoginDvCd[user.Provider]
	msgi.SocGearKy = user.UserID // 소셜연동키 = 소셜사용자아이디
	msgi.Regdt = srvrTime

	crdValid = tx.Create(&msgi)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "SocCert --> Create(&msgi) msgi", msgi)
		enc = enc.NewErrNCode("SocCert --> Create(&msgi)", bcnmafiacommon.E000400020, bcnmafiacommon.E000400020Caus, bcnmafiacommon.E000400020Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("SocCert --> Create(&msgi)", bcnmafiacommon.E000400021, bcnmafiacommon.E000400021Caus, bcnmafiacommon.E000400021Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 약관 목록 조회
	err = tx.Model(&stpls).Scan(&stpls).Error
	if err != nil {
		tx.Rollback()
		enc = enc.NewErrNCode("MmbStplList --> Find(&dbmlStplInfos, &dbmlStplInfos)", bcnmafiacommon.E000400047, bcnmafiacommon.E000400047Caus, bcnmafiacommon.E000400047Msg, err)
		return reply, false, enc.Code(), err.Error()
	}

	// 약관 동의항목 저장
	for _, v := range pRequest.AgrmStplList {
		mmbStplAgrm.InitMmbStplAgrm()
		mmbStplAgrm.MmbRegId = mmbInfo.MmbRegId
		for i := 0; i < len(stpls); i++ {
			// StplRegId 구하기
			if strings.Compare(stpls[i].StplNo, v.StplNo) == 0 {
				mmbStplAgrm.StplRegId = stpls[i].StplRegId
				break
			}
		}
		// 동의항목 유효성 검사 - 동의항목의 약관번호에 맞는 약관등록아이디가 없다면 오류 발생
		if len(mmbStplAgrm.StplRegId) < 1 {
			tx.Rollback()
			enc = enc.NewErrNCode("SocCert --> Compare(stpls[i].StplRegId, v.StplNo)", bcnmafiacommon.E000400009, bcnmafiacommon.E000400009Caus, bcnmafiacommon.E000400009Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		mmbStplAgrm.AgrmYn = bcnmafiacart.FlagY
		mmbStplAgrm.AgrmDtm = srvrTime
		mmbStplAgrms = append(mmbStplAgrms, mmbStplAgrm)
	}

	crdValid = tx.Create(&mmbStplAgrms)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "SocCert --> Create(&mmbStplAgrms) mmbStplAgrms", mmbStplAgrms)
		enc = enc.NewErrNCode("SocCert --> Create(&msgi)", bcnmafiacommon.E000400007, bcnmafiacommon.E000400007Caus, bcnmafiacommon.E000400007Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("SocCert --> Create(&msgi)", bcnmafiacommon.E000400008, bcnmafiacommon.E000400008Caus, bcnmafiacommon.E000400008Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)
	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "SocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewErrNCode("SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400052, bcnmafiacommon.E000400052Caus, bcnmafiacommon.E000400052Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			tx.Rollback()
			enc = enc.NewErrNCode("SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보. 회원의 디바이스 상태코드를 사용중으로 변경
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "SocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewErrNCode("SocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400023, bcnmafiacommon.E000400023Caus, bcnmafiacommon.E000400023Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			enc = enc.NewErrNCode("SocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400024, bcnmafiacommon.E000400024Caus, bcnmafiacommon.E000400024Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, tx, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	utility.PrintLog(bcncommon.SystemLogDebug, "SocCert --> 3")
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionToken", sessTkn)

	// -------------3-5-3. 기타 상태 메시지 반환
	err = tx.Model(&comCdInfo).
		Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "SocCert --> Find(&comCdInfo) mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewErrNCode("SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewErrNCode("SocCert --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

	return reply, true, "", ""
}

// CncrnSphrSave MEM-04-001 관심분야 저장 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pCncrnSphrSave *bmlmafiamem.CncrnSphrSaveReq
// @Return bmlmafiamem.CncrnSphrSaveReply, bool, string, string
func CncrnSphrSave(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.CncrnSphrSaveReq) (bmlmafiamem.CncrnSphrSaveReply, bool, string, string) {

	var (
		enc      *utility.ErrNCode
		err      error
		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		reply bmlmafiamem.CncrnSphrSaveReply

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo

		comCds []string
	)

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Socialcertfccompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CncrnSphrSave --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 관심분야 코드 검사
	comCdInfo.ComCdGrpCd = bcnmafiamem.CdGrpIdConcernsphere
	crdValid = db.Select(`com_cd`).Model(&comCdInfo).Scan(&comCds)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("CncrnSphrSave --> Find(comCdInfos)", bcnmafiacommon.E000400049, bcnmafiacommon.E000400049Caus, bcnmafiacommon.E000400049Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 || len(comCds) < 1 {
		enc = enc.NewErrNCode("CncrnSphrSave --> Find(comCdInfos)", bcnmafiacommon.E000400050, bcnmafiacommon.E000400050Caus, bcnmafiacommon.E000400050Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 대상회원의 관심분야공통코드목록을 모두를 다시 생성
	for _, v := range pRequest.CncrnSphrCds {
		// 관심분야코드 검사
		if !utility.ContainsStringInSlice(comCds, v.CncrnSphrCd) {
			tx.Rollback()
			enc = enc.NewErrNCode("CncrnSphrSave --> ContainsStringInSlice", bcnmafiacommon.E000400051, bcnmafiacommon.E000400051Caus, bcnmafiacommon.E000400051Msg, errors.New("v.CncrnSphrCd : "+v.CncrnSphrCd))
			return reply, false, enc.Code(), enc.Msg()
		}

		crdValid = tx.Create(dbmlmafiamem.MmbCncrnSphr{
			MmbRegId:    mmbInfo.MmbRegId,
			CncrnSphrCd: v.CncrnSphrCd,
			Regdt:       srvrTime,
		})
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave --> Create(dbmlmafiamem.MmbCncrnSphr{}) mmbInfo.MmbRegId", mmbInfo.MmbRegId, "v.CncrnSphrCd", v.CncrnSphrCd)
			enc = enc.NewErrNCode("CncrnSphrSave --> Create(dbmlmafiamem.MmbCncrnSphr{})", bcnmafiacommon.E000400026, bcnmafiacommon.E000400026Caus, bcnmafiacommon.E000400026Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			enc = enc.NewErrNCode("CncrnSphrSave --> Create(dbmlmafiamem.MmbCncrnSphr{})", bcnmafiacommon.E000400027, bcnmafiacommon.E000400027Caus, bcnmafiacommon.E000400027Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// 회원상태 변경
	mmbInfo.MmbStCd = bcnmafiamem.Concernsphereregcompl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewErrNCode("CncrnSphrSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("CncrnSphrSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewErrNCode("CncrnSphrSave --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// NickSave MEM-04-002 닉네임 저장 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pNicknameSave *bmlmafiamem.NickSaveReq
// @Return bmlmafiamem.NickSaveReply, bool, string, string
func NickSave(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.NickSaveReq) (bmlmafiamem.NickSaveReply, bool, string, string) {

	var (
		enc           *utility.ErrNCode
		err           error
		tx            *gorm.DB
		crdValid      *gorm.DB
		srvrTime      time.Time
		yn            bool
		failedStrings string

		reply bmlmafiamem.NickSaveReply

		mmbInfo        dbmlmafiamem.MmbInfo
		mmbInfoForNick dbmlmafiamem.MmbInfo
		msgi           dbmlmafiamem.MmbSocGearInfo
	)

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Concernsphereregcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NickSave --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 닉네임 길이 검사
	utility.PrintLog(bcncommon.SystemLogDebug, "NickSave --> utf8.RuneCountInString(pRequest.Nick)", utf8.RuneCountInString(pRequest.Nick), len(pRequest.Nick), pRequest.Nick)
	if utf8.RuneCountInString(pRequest.Nick) > nickRuneSizeMax {
		utility.PrintLog(bcncommon.SystemLogError, "NickSave --> utf8.RuneCountInString(pRequest.Nick)", utf8.RuneCountInString(pRequest.Nick), pRequest.Nick)
		enc = enc.NewErrNCode("NickSave --> utf8.RuneCountInString(pRequest.Nick)", bcnmafiacommon.E000400055, bcnmafiacommon.E000400055Caus, bcnmafiacommon.E000400055Msg+" "+failedStrings, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 상태메시지 길이 검사
	if utf8.RuneCountInString(pRequest.StMsg) > stMsgRuneSizeMax {
		utility.PrintLog(bcncommon.SystemLogError, "NickSave --> utf8.RuneCountInString(pRequest.StMsg)", utf8.RuneCountInString(pRequest.StMsg), pRequest.StMsg)
		enc = enc.NewErrNCode("NickSave --> utf8.RuneCountInString(pRequest.StMsg)", bcnmafiacommon.E000400056, bcnmafiacommon.E000400056Caus, bcnmafiacommon.E000400056Msg+" "+failedStrings, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 닉네임 허용특수문자(_)
	yn, failedStrings = utility.NotAllowContainsString(pRequest.Nick, notAllowedString, "_")
	if !yn {
		enc = enc.NewErrNCode("NickSave --> utility.NotAllowContainsString", bcnmafiacommon.E000400053, bcnmafiacommon.E000400053Caus, bcnmafiacommon.E000400053Msg+" "+failedStrings, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 닉네임 중복 확인
	mmbInfoForNick.Nick = pRequest.Nick
	// 이미 닉네임이 소셜에서 조회된 것으로 들어가 있을 수 있고, 또한 그와 동일한 닉네임을 사용자가 입력했을 수 있으므로 자신의 닉네임은 제외하고 조회함.
	crdValid = db.Where(`mmb_reg_id != ?`, mmbInfo.MmbRegId).Find(&mmbInfoForNick, &mmbInfoForNick)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("NickSave --> Select(nick)", bcnmafiacommon.E000400036, bcnmafiacommon.E000400036Caus, bcnmafiacommon.E000400036Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected > 0 {
		// 이미 있는 닉네임
		enc = enc.NewErrNCode("NickSave --> Select(nick)", bcnmafiacommon.E000400048, bcnmafiacommon.E000400048Caus, bcnmafiacommon.E000400048Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	mmbInfo.Nick = pRequest.Nick
	mmbInfo.StMsg = pRequest.StMsg
	utility.PrintLog(bcncommon.SystemLogError, "NickSave --> mmbInfo.StMsg", mmbInfo.StMsg)
	// 회원상태 변경
	mmbInfo.MmbStCd = bcnmafiamem.Nicknameregcompl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "NickSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewErrNCode("NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400030, bcnmafiacommon.E000400030Caus, bcnmafiacommon.E000400030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400031, bcnmafiacommon.E000400031Caus, bcnmafiacommon.E000400031Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewErrNCode("NickSave --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// Pin_NoSave MEM-04-003 핀번호 저장 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pPinNumberSave *bmlmafiamem.Pin_NoSaveReq
// @Return bmlmafiamem.Pin_NoSaveReply, bool, string, string
func Pin_NoSave(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.Pin_NoSaveReq) (bmlmafiamem.Pin_NoSaveReply, bool, string, string) {

	var (
		enc        *utility.ErrNCode
		err        error
		sessTkn    string
		pinHashStr string
		srvrTime   time.Time
		tx         *gorm.DB
		crdValid   *gorm.DB

		reply bmlmafiamem.Pin_NoSaveReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	utility.PrintLog(bcncommon.SystemLogDebug, "Pin_NoSave --> pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		enc = enc.NewErrNCode("Pin_NoSave --> ParseInt(Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.CnfmPin_No, 10, 64); err != nil {
		enc = enc.NewErrNCode("Pin_NoSave --> CParseInt(nfmPin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.Pin_No, pRequest.CnfmPin_No) != 0 {
		utility.PrintLog(bcncommon.SystemLogDebug, "Pin_NoSave --> Compare pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewErrNCode("Pin_NoSave Compare", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Otpcertfccompl)
	// 아이폰은 예외 - 닉네임 입력이 완료되었는지도 확인
	if enc != nil && strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		enc = checkSignUpProcessStep(db, mmbInfo.MmbStCd, pWebAppTokenInfo, bcnmafiamem.Nicknameregcompl, mmbInfo.Wtddt.Time)
	}
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr

	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = bcnmafiamem.Pinnumbersettupcompl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Pin_NoSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewErrNCode("Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------5. 로그인 이력 저장
	enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Pin_NoSave --> saveMmbLgnHist", enc.Error(), "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------6. 앱세션토큰 삭제
	// -------------6-1. 앱세션토큰 갱신 및 저장
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, tx, &rClient, err, bcnmafiamem.TokenTypeP, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Pin_NoSave --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewErrNCode("Pin_NoSave --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply = bmlmafiamem.Pin_NoSaveReply{
		SessTkn: sessTkn,
		MmbNo:   mmbInfo.MmbNo,
	}
	return reply, true, "", ""
}

// GoglOtimpKyInq MEM-04-004 Google OTP 키 조회
// @Summary :
// @Description : QR 코드 생성 후 반환
// @Param c *gin.Context, db *gorm.DB, pCncrnSphrSave *bmlmafiamem.CncrnSphrSaveReq
// @Return bmlmafiamem.CncrnSphrSaveReply, bool, string, string
func GoglOtimpKyInq(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB) (bmlmafiamem.GoglOtimpKyInqReply, bool, string, string) {
	var (
		enc      *utility.ErrNCode
		err      error
		srvrTime time.Time
		crdValid *gorm.DB
		key      *otp.Key

		reply   bmlmafiamem.GoglOtimpKyInqReply
		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	// 아이폰은 예외
	utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpKyInq --> pWebAppTokenInfo.TokenMbleOsCd", pWebAppTokenInfo.TokenMbleOsCd)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		enc = enc.NewErrNCode("GoglOtimpKyInq --> TokenMbleOsCd", bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Nicknameregcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpKyInq --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 3. OTP 키 생성
	key, err = totp.Generate(totp.GenerateOpts{
		Issuer:      bcnmafiamem.MafiaDomain,
		AccountName: mmbInfo.Eml,
		Algorithm:   otp.AlgorithmSHA512,
	})
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpKyInq --> totp.Generate() mmbInfo.Eml", mmbInfo.Eml)
		enc = enc.NewErrNCode("GoglOtimpKyInq --> totp.Generate()", bcnmafiacommon.E000400041, bcnmafiacommon.E000400041Caus, bcnmafiacommon.E000400041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 5. key를 해당 사용자의 데이터베이스에 저장
	mmbInfo.ChgGoglOtimpKy = key.Secret()
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewErrNCode("GoglOtimpKyInq --> Updates(&mmbInfo)", bcnmafiacommon.E000400039, bcnmafiacommon.E000400039Caus, bcnmafiacommon.E000400039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("GoglOtimpKyInq --> Updates(&mmbInfo)", bcnmafiacommon.E000400040, bcnmafiacommon.E000400040Caus, bcnmafiacommon.E000400040Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 8. 키 반환
	reply.GoglOtimpKy = key.Secret()
	reply.MmbNo = mmbInfo.MmbNo

	return reply, true, "", ""
}

// GoglOtimpCert MEM-04-005 Google OTP 인증
// @Summary :
// @Description : 사용자가 인증기로부터 입력한 인증번호를 검증
// @Param c *gin.Context, db *gorm.DB, pCncrnSphrSave *bmlmafiamem.CncrnSphrSaveReq
// @Return bmlmafiamem.CncrnSphrSaveReply, bool, string, string
func GoglOtimpCert(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.GoglOtimpCertReq) (bmlmafiamem.GoglOtimpCertReply, bool, string, string) {
	var (
		enc      *utility.ErrNCode
		err      error
		srvrTime time.Time
		crdValid *gorm.DB
		valid    bool

		reply   bmlmafiamem.GoglOtimpCertReply
		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	// 아이폰은 예외
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		enc = enc.NewErrNCode("GoglOtimpKyInq --> TokenMbleOsCd", bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Nicknameregcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.ChgGoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpCert --> totp.Validate() mmbInfo.GoglOtimpKy", mmbInfo.ChgGoglOtimpKy)
		utility.PrintLog(bcncommon.SystemLogError, "OTP Invalid passcode!")
		enc = enc.NewErrNCode("GoglOtimpCert --> totp.Validate()", bcnmafiacommon.E000400042, bcnmafiacommon.E000400042Caus, bcnmafiacommon.E000400042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(bcncommon.SystemLogError, "OTP Valid passcode!")

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// OTP 키 조회시 임시컬럼에 저장 후 인증완료되면 본래의 컬럼에 복제
	mmbInfo.GoglOtimpKy = mmbInfo.ChgGoglOtimpKy
	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = bcnmafiamem.Otpcertfccompl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpCert --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewErrNCode("Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// LgnSocCert MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginSocialCertfc *bmlmafiamem.LgnSocCertReq
// @Return bmlmafiamem.LgnSocCertReply, bool, string, string
func LgnSocCert(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pTokenKey string, db *gorm.DB, pRequest *bmlmafiamem.LgnSocCertReq) (bmlmafiamem.LgnSocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		err      error
		user     User
		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		reply          bmlmafiamem.LgnSocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo
		mmbDvic   dbmlmafiamem.MmbDvic

		rClient utility.RedisClient
		enc     *utility.ErrNCode
	)

	tokenType = bcnmafiamem.TokenTypeB

	// TODO : 개발용 소스코드. 로그모드가 디버그 일 때만
	if strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) && strings.Compare(pRequest.SocialFake, bcnmafiacart.FlagY) == 0 {
		tokenType = bcnmafiamem.TokenTypeP

		var (
			crdValid   *gorm.DB
			pinHashStr string
			key        *otp.Key
			socUserID  string
		)

		err = db.Table(`(select * from mmb_info where eml = ?) mi`, pRequest.SocialUserEmail).
			Joins(`inner join mmb_soc_gear_info msgi on msgi.mmb_reg_id = mi.mmb_reg_id`).
			Select(`msgi.soc_gear_ky`).
			Find(&socUserID).Error
		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> Find(&socUserID)", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}

		enc = getMmbInfoNSocial(db, socUserID, providerLoginDvCd[pRequest.SocialPrvd], &mmbInfo, &msgi, &mmbInfoNSocial)
		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> getMmbInfoNSocial()", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원조회 실패시
		if len(mmbInfo.MmbRegId) < 1 {
			enc = enc.NewErrNCode("LgnSocCert --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
			return reply, false, enc.Code(), enc.Msg()
		}

		utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> strings.Compare", strings.Compare(mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl))

		if strings.Compare(mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl) != 0 {

			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)

			// 3. OTP 키 생성
			key, err = totp.Generate(totp.GenerateOpts{
				Issuer:      bcnmafiamem.MafiaDomain,
				AccountName: pRequest.SocialUserEmail,
				Algorithm:   otp.AlgorithmSHA512,
			})
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> totp.Generate() mmbInfo.Eml", pRequest.SocialUserEmail)
				enc = enc.NewErrNCode("totp.Generate", bcnmafiacommon.E000400041, bcnmafiacommon.E000400041Caus, bcnmafiacommon.E000400041Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> key", key.String())
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> code", key.Secret())

			// 5. key를 해당 사용자의 데이터베이스에 저장
			mmbInfo.GoglOtimpKy = key.Secret()

			mmbInfo.Nick = strings.Split(pRequest.SocialUserEmail, "@")[0]

			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> Nick", mmbInfo.Nick)

			// -------------2. 핀번호 해시 변환
			pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, "1532")

			// -------------3. 핀번호 저장
			mmbInfo.PinNo = pinHashStr

			// -------------4. 회원상태 변경 저장
			mmbInfo.MmbStCd = bcnmafiamem.Pinnumbersettupcompl
			mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
			mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
			crdValid = db.Updates(&mmbInfo)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> mmbInfo", mmbInfo)
				enc = enc.NewErrNCode("Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				enc = enc.NewErrNCode("Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
				return reply, false, enc.Code(), enc.Msg()
			}
		}
		crdValid = nil
	} else {
		enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo)
		if enc != nil {
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(user.UserID) < 1 {
			enc = enc.NewErrNCode("LgnSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, enc)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(user.Email) < 1 {
			enc = enc.NewErrNCode("LgnSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, enc)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 소셜키(소셜아이디)로 회원을 조회
		enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> getMmbInfoNSocial()", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원조회 실패시
		if len(mmbInfo.MmbRegId) < 1 {
			enc = enc.NewErrNCode("LgnSocCert --> getMmbInfoNSocial()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, errors.New("회원정보 없음"))
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 가입 단계를 체크
	enc = checkSignUpProcessStep(db, mmbInfo.MmbStCd, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> checkSignUpProcessStep", enc.Code(), enc.Msg())

		// 회원의 상태에 따른 처리
		switch mmbInfo.MmbStCd {
		case bcnmafiamem.Nothing:
			// 회원조회는 실패하지 않았는데, 회원상태코드가 없는 경우로 오류임.
			enc = enc.NewErrNCode("LgnSocCert --> checkSignUpProcessStep()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatewithddt:
			if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
				// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
				enc = enc.NewErrNCode("LgnSocCert --> checkSignUpProcessStep()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, err)
			}
			// E000400013 탈퇴 후 7일 경과되지 않은 회원
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Socialcertfccompl, bcnmafiamem.Otpcertfccompl, bcnmafiamem.Concernsphereregcompl, bcnmafiamem.Nicknameregcompl:
			// 상태코드 메시지
			err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
				Limit(1).Find(&comCdInfo).Error
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				enc = enc.NewErrNCode("LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			// -------------3-8. [Redis] 기존 앱세션토큰 삭제
			// -------------3-9. [Redis] 앱세션토큰 저장
			sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
			if enc != nil {
				utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
				return reply, false, enc.Code(), enc.Msg()
			}

			reply.SessTkn = sessTkn
			reply.MmbStCd = mmbInfo.MmbStCd
			reply.MmbNtryStMsg = comCdInfo.RefnValue1
			return reply, true, "", ""
		case bcnmafiamem.Pinnumbersettupcompl:
			// 정상회원이면 로그인 진행
		}
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 아이폰인 경우 구글 OTP를 건너띄었기 때문에 아이폰이 아닌 경우 - OTP 인증이 완료되었는지도 확인 - 안되어있다면 OTP 인증으로 안내
	if !(strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0) {
		if len(mmbInfo.GoglOtimpKy) < 1 {
			// 회원정보 가입상태코드를 닉네임 완료로 변경
			mmbInfo.MmbStCd = bcnmafiamem.Nicknameregcompl
			mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
			mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
			crdValid = tx.Updates(&mmbInfo)
			err = crdValid.Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> Updates(&mmbInfo) mmbInfo", mmbDvic)
				enc = enc.NewErrNCode("LgnSocCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				enc = enc.NewErrNCode("LgnSocCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
				return reply, false, enc.Code(), enc.Msg()
			}
			crdValid = nil

			// 상태코드 메시지
			err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
				Limit(1).Find(&comCdInfo).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				enc = enc.NewErrNCode("LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			// -------------3-8. [Redis] 기존 앱세션토큰 삭제
			// -------------3-9. [Redis] 앱세션토큰 저장
			sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, tx, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
			if enc != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
				return reply, false, enc.Code(), enc.Msg()
			}

			// 트랜잭션 COMMIT and 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				enc = enc.NewErrNCode("LgnSocCert --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
				return reply, false, enc.Code(), enc.Msg()
			}

			reply.SessTkn = sessTkn
			reply.MmbStCd = mmbInfo.MmbStCd
			reply.MmbNtryStMsg = comCdInfo.RefnValue1
			return reply, true, "", ""
		}
	}

	pWebAppTokenInfo.TokenMmbRegID = mmbInfo.MmbRegId
	utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewErrNCode("LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500003, bcnmafiacommon.E000500003Caus, bcnmafiacommon.E000500003Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			tx.Rollback()
			enc = enc.NewErrNCode("LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500004, bcnmafiacommon.E000500004Caus, bcnmafiacommon.E000500004Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewErrNCode("LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500005, bcnmafiacommon.E000500005Caus, bcnmafiacommon.E000500005Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			enc = enc.NewErrNCode("LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500006, bcnmafiacommon.E000500006Caus, bcnmafiacommon.E000500006Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// -------------3-6. [DB] 로그인 이력 저장
	enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> saveMmbLgnHist", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewErrNCode("LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	// 핀번호 확인 요청에서 최종 p토큰이 생성됨
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, tx, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewErrNCode("LgnSocCert --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// LgnPin_NoCnfm MEM-05-002 로그인 핀번호 확인 요청
// @Summary :
// @Description : 앱의 웨이크업 또는 앱전환 후 사용시 핀번호를 확인하는 API 임과 동시에 로그인 후 핀번호를 확인하여야만 정상 p토큰을 발급해주는 API 임.
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func LgnPin_NoCnfm(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.LgnPin_NoCnfmReq) (bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string) {
	var (
		enc        *utility.ErrNCode
		err        error
		sessTkn    string // 반환할 세션 토큰
		pinHashStr string

		srvrTime time.Time

		tx       *gorm.DB
		crdValid *gorm.DB

		reply bmlmafiamem.LgnPin_NoCnfmReply

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo

		rClient utility.RedisClient
	)

	// -------------1. 회원조회 및 회원상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "LgnPin_NoCnfm --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> strconv.ParseInt(pRequest.Pin_No) pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewErrNCode("LgnPin_NoCnfm --> strconv.ParseInt(pRequest.Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if mmbInfo.PinNo != pinHashStr {
		utility.PrintLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> MakeHashForSignup mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewErrNCode("LgnPin_NoCnfm --> MakeHashForSignup", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> pTokenKey", pTokenKey, "\npTokenInfo", pWebAppTokenInfo, "\npMmbInfo", &mmbInfo, "\npMsgi", &msgi)

	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = bcnmafiamem.Pinnumbersettupcompl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Pin_NoSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewErrNCode("Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> Find(&comCdInfo) mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewErrNCode("LgnPin_NoCnfm --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, tx, &rClient, err, bcnmafiamem.TokenTypeP, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "LgnPin_NoCnfm --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewErrNCode("LgnPin_NoCnfm --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply = bmlmafiamem.LgnPin_NoCnfmReply{
		SessTkn: sessTkn,
		MmbNo:   mmbInfo.MmbNo,
	}
	return reply, true, "", ""
}

// PinNoChgPinCert MEM-17-001 핀 번호 변경 핀 인증
// @Summary :
// @Description : 로그인 상태에서의 호출
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func PinNoChgPinCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.PinNoChgPinCertReq) (bmlmafiamem.PinNoChgSocCertCertReply, bool, string, string) {
	var (
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		pinHashStr string

		reply bmlmafiamem.PinNoChgSocCertCertReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
		enc     *utility.ErrNCode
		err     error
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PinNoChgPinCert --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PinNoChgPinCert --> ParseInt(pRequest.Pin_No) pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewErrNCode("PinNoChgPinCert ParseInt(pRequest.Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) != 0 {
		utility.PrintLog(bcncommon.SystemLogDebug, "PinNoChgPinCert --> Compare mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewErrNCode("PinNoChgPinCert --> MakeHashForSignup", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PinNoChgPinCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoChgSave MEM-17-002 핀번호 변경 저장
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pRequest *bmlmafiamem.PinNoChgSaveReq
// @Return bmlmafiamem.PinNoChgSaveReply, bool, string, string
func PinNoChgSave(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.PinNoChgSaveReq) (bmlmafiamem.PinNoChgSaveReply, bool, string, string) {
	var (
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		enc        *utility.ErrNCode
		err        error
		pinHashStr string
		srvrTime   time.Time
		tx         *gorm.DB
		crdValid   *gorm.DB

		rClient utility.RedisClient

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		reply bmlmafiamem.PinNoChgSaveReply
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PinNoChgSave --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.ChgPin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "PinNoChgSave --> ParseInt() pRequest.Pin_No", pRequest.ChgPin_No)
		enc = enc.NewErrNCode("PinNoChgSave --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.ChgPin_NoCnfm, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "PinNoChgSave --> ParseInt() pRequest.Pin_No", pRequest.ChgPin_NoCnfm)
		enc = enc.NewErrNCode("PinNoChgSave --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.ChgPin_No, pRequest.ChgPin_NoCnfm) != 0 {
		utility.PrintLog(bcncommon.SystemLogDebug, "PinNoLostSave --> Compare() pRequest.Pin_No", pRequest.ChgPin_No, "pRequest.CnfmPin_No", pRequest.ChgPin_NoCnfm)
		enc = enc.NewErrNCode("PinNoChgSave --> Compare()", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.ChgPin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) == 0 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PinNoChgSave --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewErrNCode("PinNoChgSave --> Compare()", bcnmafiacommon.E000400046, bcnmafiacommon.E000400046Caus, bcnmafiacommon.E000400046Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Model(&mmbInfo).Updates(mmbInfo)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PinNoChgSave --> Updates(mmbInfo)", mmbInfo)
		enc = enc.NewErrNCode("PinNoChgSave --> Updates(mmbInfo)", bcnmafiacommon.E000400033, bcnmafiacommon.E000400033Caus, bcnmafiacommon.E000400033Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("PinNoChgSave --> Updates(mmbInfo)", bcnmafiacommon.E000400034, bcnmafiacommon.E000400034Caus, bcnmafiacommon.E000400034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, tx, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "PinNoChgSave --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewErrNCode("PinNoChgSave --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// GoglOtimpChgSocCertCnfm MEM-21-001 구글 OTP 변경 소셜 인증 확인
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func GoglOtimpChgSocCertCnfm(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.GoglOtimpChgSocCertCnfmReq) (bmlmafiamem.GoglOtimpChgSocCertCnfmReply, bool, string, string) {

	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		reply          bmlmafiamem.GoglOtimpChgSocCertCnfmReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
		enc     *utility.ErrNCode
		err     error

		//user goth.User
		user User
	)

	// 아이폰은 예외
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		enc = enc.NewErrNCode("GoglOtimpChgSocCertCnfm --> TokenMbleOsCd", bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	tokenType = bcnmafiamem.TokenTypeP

	// 소셜 회원정보 조회
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewErrNCode("GoglOtimpChgSocCertCnfm --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, enc)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewErrNCode("GoglOtimpChgSocCertCnfm --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, enc)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpChgSocCertCnfm --> getMmbInfoNSocial()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewErrNCode("GoglOtimpChgSocCertCnfm --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청자와 소셜로그인한 사람 일치 여부
	if strings.Compare(mmbInfo.MmbRegId, pMmbInfo.MmbRegId) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpChgSocCertCnfm --> Compare(mbInfo.MmbRegId, pMmbInfo.MmbRegId)", mmbInfo.MmbRegId, pMmbInfo.MmbRegId)
		enc = enc.NewErrNCode("GoglOtimpChgSocCertCnfm --> Compare(mbInfo.MmbRegId, pMmbInfo.MmbRegId)", bcnmafiacommon.E000400011, bcnmafiacommon.E000400011Caus, bcnmafiacommon.E000400011Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입 단계를 체크
	enc = checkSignUpProcessStep(db, mmbInfo.MmbStCd, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpChgSocCertCnfm --> checkSignUpProcessStep", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청회원번호와 소셜인증한 회원정보를 확인 후 일치하지 않으면 오류
	if strings.Compare(mmbInfo.MmbNo, pRequest.MmbNo) != 0 {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> Compare() mmbInfo.MmbNo, pRequest.MmbNo", mmbInfo.MmbNo, pRequest.MmbNo)
		enc = enc.NewErrNCode("GoglOtimpChgSocCertCnfm --> Compare()", bcnmafiacommon.E000400044, bcnmafiacommon.E000400044Caus, bcnmafiacommon.E000400044Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpChgSocCertCnfm --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// GoglPtimpChgPinNoCnfm MEM-21-002 구글 OTP 변경 핀번호 확인
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func GoglPtimpChgPinNoCnfm(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.GoglPtimpChgPinNoCnfmReq) (bmlmafiamem.GoglPtimpChgPinNoCnfmReply, bool, string, string) {
	var (
		enc        *utility.ErrNCode
		err        error
		pinHashStr string

		reply bmlmafiamem.GoglPtimpChgPinNoCnfmReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	// 아이폰은 예외
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		enc = enc.NewErrNCode("GoglPtimpChgPinNoCnfm --> TokenMbleOsCd", bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglPtimpChgPinNoCnfm --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglPtimpChgPinNoCnfm --> ParseInt() pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewErrNCode("GoglPtimpChgPinNoCnfm --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) != 0 {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglPtimpChgPinNoCnfm --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewErrNCode("GoglPtimpChgPinNoCnfm --> Compare()", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// GoglOtimpChgKyInq MEM-21-003 Google OTP 변경 키 조회
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func GoglOtimpChgKyInq(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB) (bmlmafiamem.GoglOtimpChgKyInqReply, bool, string, string) {
	var (
		enc      *utility.ErrNCode
		err      error
		srvrTime time.Time
		crdValid *gorm.DB
		key      *otp.Key

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		reply   bmlmafiamem.GoglOtimpChgKyInqReply
	)

	// 아이폰은 예외
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		enc = enc.NewErrNCode("GoglOtimpChgKyInq --> TokenMbleOsCd", bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpChgKyInq --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 3. OTP 키 생성
	key, err = totp.Generate(totp.GenerateOpts{
		Issuer:      bcnmafiamem.MafiaDomain,
		AccountName: mmbInfo.Eml,
		Algorithm:   otp.AlgorithmSHA512,
	})
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpChgKyInq --> totp.Generate() mmbInfo.Eml", mmbInfo.Eml)
		enc = enc.NewErrNCode("GoglOtimpChgKyInq --> totp.Generate()", bcnmafiacommon.E000400041, bcnmafiacommon.E000400041Caus, bcnmafiacommon.E000400041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 5. key를 해당 사용자의 데이터베이스에 저장
	mmbInfo.ChgGoglOtimpKy = key.Secret()
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpChgKyInq --> Updates(&mmbInfo)", mmbInfo)
		enc = enc.NewErrNCode("GoglOtimpChgKyInq --> Updates(&mmbInfo)", bcnmafiacommon.E000400039, bcnmafiacommon.E000400039Caus, bcnmafiacommon.E000400039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("GoglOtimpChgKyInq --> Updates(&mmbInfo)", bcnmafiacommon.E000400040, bcnmafiacommon.E000400040Caus, bcnmafiacommon.E000400040Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	reply.GoglOtimpKy = mmbInfo.ChgGoglOtimpKy
	reply.MmbNo = mmbInfo.MmbNo

	return reply, true, "", ""
}

// GoglOtimpChgCert MEM-21-004 구글 OTP 변경 인증
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func GoglOtimpChgCert(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.GoglOtimpChgCertReq) (bmlmafiamem.GoglOtimpChgCertReply, bool, string, string) {
	var (
		srvrTime time.Time
		crdValid *gorm.DB

		enc   *utility.ErrNCode
		err   error
		valid bool

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		reply   bmlmafiamem.GoglOtimpChgCertReply
	)

	// 아이폰은 예외
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		enc = enc.NewErrNCode("GoglOtimpChgCert --> TokenMbleOsCd", bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpChgCert --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.ChgGoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpChgCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpChgCert --> totp.Validate() mmbInfo.GoglOtimpKy", mmbInfo.ChgGoglOtimpKy)
		utility.PrintLog(bcncommon.SystemLogError, "OTP Invalid passcode!")
		enc = enc.NewErrNCode("GoglOtimpChgCert --> totp.Validate()", bcnmafiacommon.E000400042, bcnmafiacommon.E000400042Caus, bcnmafiacommon.E000400042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// OTP 키 조회시 임시컬럼에 저장 후 인증완료되면 본래의 컬럼에 복제
	mmbInfo.GoglOtimpKy = mmbInfo.ChgGoglOtimpKy
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpChgCert --> Updates(&mmbInfo)", mmbInfo)
		enc = enc.NewErrNCode("GoglOtimpChgCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400039, bcnmafiacommon.E000400039Caus, bcnmafiacommon.E000400039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("GoglOtimpChgCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400040, bcnmafiacommon.E000400040Caus, bcnmafiacommon.E000400040Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	utility.PrintLog(bcncommon.SystemLogError, "OTP Valid passcode!")

	return reply, true, "", ""
}

// PinNoLostRegSocCert MEM-22-001 핀 번호 분실 등록 소셜 인증
// @Summary :
// @Description : 로그인시 핀번호 입력 때 핀번호 분실 프로세스이므로, 사용자 정보 없이 소셜로 사용자 조회하여 인증하는 절차
// @Param c *gin.Context, db *gorm.DB, PinNoLostRegSocCertReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.PinNoLostRegSocCertReply, bool, string, string
func PinNoLostRegSocCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.PinNoLostRegSocCertReq) (bmlmafiamem.PinNoLostRegSocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		reply          bmlmafiamem.PinNoLostRegSocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
		enc     *utility.ErrNCode
		err     error

		//user goth.User
		user User
	)

	tokenType = bcnmafiamem.TokenTypeB

	// 소셜 회원정보 조회
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewErrNCode("PinNoLostRegSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, enc)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewErrNCode("PinNoLostRegSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, enc)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PinNoLostRegSocCert --> getMmbInfoNSocial()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewErrNCode("PinNoLostRegSocCert --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입 단계를 체크
	enc = checkSignUpProcessStep(db, mmbInfo.MmbStCd, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PinNoLostRegSocCert --> checkSignUpProcessStep", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PinNoLostRegSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoLostRegGoglOtimpCert MEM-22-002 핀 번호 분실 등록 구글 OTP 인증
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, PinNoLostRegGoglOtimpCertReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.PinNoLostRegGoglOtimpCertReply, bool, string, string
func PinNoLostRegGoglOtimpCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.PinNoLostRegGoglOtimpCertReq) (bmlmafiamem.PinNoLostRegGoglOtimpCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string
		enc       *utility.ErrNCode
		err       error
		valid     bool

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		reply   bmlmafiamem.PinNoLostRegGoglOtimpCertReply

		rClient utility.RedisClient
	)

	// 아이폰은 예외
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		enc = enc.NewErrNCode("PinNoLostRegGoglOtimpCert --> TokenMbleOsCd", bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	tokenType = bcnmafiamem.TokenTypeB

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PinNoLostRegGoglOtimpCert --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogDebug, "PinNoLostRegGoglOtimpCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(bcncommon.SystemLogDebug, "PinNoLostRegGoglOtimpCert --> totp.Validate() mmbInfo.GoglOtimpKy", mmbInfo.GoglOtimpKy)
		utility.PrintLog(bcncommon.SystemLogError, "OTP Invalid passcode!")
		enc = enc.NewErrNCode("PinNoLostRegGoglOtimpCert --> totp.Validate()", bcnmafiacommon.E000400042, bcnmafiacommon.E000400042Caus, bcnmafiacommon.E000400042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(bcncommon.SystemLogError, "OTP Valid passcode!")

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PinNoLostRegGoglOtimpCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoLostSave MEM-22-003 핀번호 분실 저장
// @Summary :
// @Description : 핀번호 저장과 함께 로그인 처리(이력을 남기고, 디바이스 정보 갱신)
// @Param c *gin.Context, db *gorm.DB, PinNoLostRegGoglOtimpCertReq *bmlmafiamem.PinNoLostSaveReq
// @Return bmlmafiamem.PinNoLostSaveReply, bool, string, string
func PinNoLostSave(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.PinNoLostSaveReq) (bmlmafiamem.PinNoLostSaveReply, bool, string, string) {
	var (
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		enc        *utility.ErrNCode
		err        error
		pinHashStr string
		srvrTime   time.Time
		tx         *gorm.DB
		crdValid   *gorm.DB

		rClient utility.RedisClient

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		mmbDvic dbmlmafiamem.MmbDvic

		reply bmlmafiamem.PinNoLostSaveReply
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, pWebAppTokenInfo, bcnmafiamem.Pinnumbersettupcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PinNoLostSave --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "PinNoLostSave --> ParseInt() Pin_No pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		enc = enc.NewErrNCode("PinNoLostSave Pin_No", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.CnfmPin_No, 10, 64); err != nil {
		enc = enc.NewErrNCode("PinNoLostSave CnfmPin_No", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.Pin_No, pRequest.CnfmPin_No) != 0 {
		utility.PrintLog(bcncommon.SystemLogDebug, "PinNoLostSave --> Compare() pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewErrNCode("PinNoLostSave --> Compare()", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewErrNCode("tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) == 0 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PinNoLostSave --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewErrNCode("PinNoLostSave --> Compare(mmbInfo.PinNo)", bcnmafiacommon.E000400046, bcnmafiacommon.E000400046Caus, bcnmafiacommon.E000400046Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Model(&mmbInfo).Updates(mmbInfo)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "PinNoLostSave --> Updates(mmbInfo)", mmbInfo)
		enc = enc.NewErrNCode("PinNoLostSave --> Updates(mmbInfo)", bcnmafiacommon.E000400033, bcnmafiacommon.E000400033Caus, bcnmafiacommon.E000400033Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("PinNoLostSave --> Updates(mmbInfo)", bcnmafiacommon.E000400034, bcnmafiacommon.E000400034Caus, bcnmafiacommon.E000400034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-6. [DB] 로그인 이력 저장
	enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "PinNoLostSave --> saveMmbLgnHist", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "PinNoLostSave --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)
	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PinNoLostSave --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewErrNCode("PinNoLostSave --> Find(&mmbDvic)", bcnmafiacommon.E000400052, bcnmafiacommon.E000400052Caus, bcnmafiacommon.E000400052Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			tx.Rollback()
			enc = enc.NewErrNCode("PinNoLostSave --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PinNoLostSave --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewErrNCode("PinNoLostSave --> Create(&mmbDvic)", bcnmafiacommon.E000400023, bcnmafiacommon.E000400023Caus, bcnmafiacommon.E000400023Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			enc = enc.NewErrNCode("PinNoLostSave --> Create(&mmbDvic)", bcnmafiacommon.E000400024, bcnmafiacommon.E000400024Caus, bcnmafiacommon.E000400024Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, tx, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "PinNoLostSave --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewErrNCode("PinNoLostSave --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// SocLgoutWithDelAppSessTkn 소셜 로그아웃 및 앱세션토큰 삭제
// @Summary :
// @Description : 플랫폼 로그아웃/탈퇴시 소셜도 함께 로그아웃. 소셜 로그아웃을 했다는 것은 플랫폼을 다시 이용하기 위해서는 소셜로그인이 반드시 필요하기 때문에 앱세션토큰을 삭제하여 플랫폼 로그인을 유도하기 위함.
// @Param pTokenKey string, c *gin.Context
// @Return error
func SocLgoutWithDelAppSessTkn(pTokenKey string, pHttp bmlmafiamem.HttpReqNRes) error {
	var (
		err     error
		rClient utility.RedisClient
	)

	// 소셜 로그아웃
	err = gothic.Logout(pHttp.Res, pHttp.Req)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Error gothic.Logout()", err.Error())
		return errors.New("소셜 로그아웃에 실패하였습니다.")
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 앱세션토큰삭제 레디스
	err = rClient.DelKey(pTokenKey)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Error to delete redis appToken", err.Error())
		return errors.New("소셜 로그아웃에 실패하였습니다.")
	}

	return err
}

// SendSocAplRevoke 마피아 회원탈퇴시 소셜공급자 애플에게 마피아와 연결된 개인정보 삭제 요청
// @Summary : 마피아 회원탈퇴시 소셜공급자에 등록된 엑세스토큰 및 리프래시 토큰을 삭제 요청. 애플이 아닌 다른 공급자로 요청시 무시됨.
// @Description : 소셜로그인을 필요로 하며, 소셜아이디와 회원의 소셜아이디가 동일 계정인지 확인 후 처리하기 때문에 회원번호 또는 회원등록아이디가 필요함.
// @Param db *gorm.DB, ctx context.Context, pMmbNo, pMmbRegId, pMmbSocCertCd, pSocCertCd string
// @Return error
func SendSocAplRevoke(db *gorm.DB, c *gin.Context, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbNo, pMmbRegId, pMmbSocCertCd, pSocCertCd string) (enc *utility.ErrNCode) {
	var (
		err    error
		user   User
		secret string
		bid    string
		dump   []byte

		result  *interface{}
		data    url.Values
		reqBody apple.AppValidationTokenRequest

		crdValid *gorm.DB
		request  *http.Request
		res      *http.Response
		ctx      context.Context

		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		mmbInfo       dbmlmafiamem.MmbInfo
		verifyMmbInfo dbmlmafiamem.MmbInfo
		msgi          dbmlmafiamem.MmbSocGearInfo
	)

	// 요청정보 누락 검사
	if (len(pMmbNo) < 1 && len(pMmbRegId) < 1) || len(pMmbSocCertCd) < 1 || len(pSocCertCd) < 1 {
		return enc.NewErrNCode("SendSocAplRevoke --> 회원번호, 회원등록아이디, 소셜공급자코드, 소셜인증코드", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, nil)
	}

	// 각 공급자별 처리
	if strings.Compare(pMmbSocCertCd, bcnmafiamem.Apl) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SendSocAplRevoke --> Compare(pMmbSocCertCd, bcnmafiamem.Apl)", "애플이 아니므로 아무런 처리 없음.")
		return
	}

	enc = user.GetSocFetchUsr(pMmbSocCertCd, pSocCertCd, pWebAppTokenInfo)
	if enc != nil {
		return
	}
	if len(user.UserID) < 1 {
		return enc.NewErrNCode("SendSocAplRevoke --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, enc)
	}
	if len(user.Email) < 1 {
		return enc.NewErrNCode("SendSocAplRevoke --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, enc)
	}

	// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
	// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
	// -------------3-4. 엑세스토큰으로 회원정보를 조회 - 소셜인증코드(엑세스토큰), 소셜연동키(소셜회원번호), 회원상태코드(MB00500005) 등
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SendSocAplRevoke --> getMmbInfoNSocial()", enc.Error())
		return
	}

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		return enc.NewErrNCode("SendSocAplRevoke --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
	}

	// 요청자와 소셜로그인한 회원 일치 여부 확인
	verifyMmbInfo.MmbRegId = mmbInfo.MmbRegId
	verifyMmbInfo.MmbNo = mmbInfo.MmbNo
	crdValid = db.Where(`if(? = '' or ? is null, 1=1, mmb_reg_id = ?)`, pMmbRegId, pMmbRegId, pMmbRegId).
		Where(`if(? = '' or ? is null, 1=1, mmb_no = ?)`, pMmbNo, pMmbNo, pMmbNo).
		Find(&verifyMmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SendSocAplRevoke --> Find(&verifyMmbInfo)", pMmbRegId, pMmbNo, mmbInfo.MmbRegId, mmbInfo.MmbNo)
		return enc.NewErrNCode("SendSocAplRevoke --> getMmbInfoNSocial", bcnmafiacommon.E000400010, bcnmafiacommon.E000400010Caus, bcnmafiacommon.E000400010Msg, nil)
	}
	if len(verifyMmbInfo.MmbRegId) < 1 {
		utility.PrintLog(bcncommon.SystemLogError, "SendSocAplRevoke --> Find(&verifyMmbInfo)", pMmbRegId, pMmbNo, mmbInfo.MmbRegId, mmbInfo.MmbNo)
		return enc.NewErrNCode("SendSocAplRevoke --> Compare(user.UserID, msgi.SocGearKy)", bcnmafiacommon.E000400011, bcnmafiacommon.E000400011Caus, bcnmafiacommon.E000400011Msg, nil)
	}

	utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd)
	utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> bcnmafiamem.CntnDvApp", bcnmafiamem.CntnDvApp)
	utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> !(strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0)", !(strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0))
	utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> ??", !(strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0))
	bid = authCnfgrn.AuthConfig.AuthPrvds.Apple.BidApp
	// 애플 클라이언트 아이디는 iOS App이 아닌 경우 모두 웹으로 처리
	if !(strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0) {
		bid = authCnfgrn.AuthConfig.AuthPrvds.Apple.BidWeb
	}
	utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> bid", bid)

	// Generate the client secret used to authenticate with Apple's validation servers
	// Refer to the example files to see where to get secret, teamID, clientID, keyID

	//signingKey - Private key from Apple obtained by going to the keys section of the developer section
	//teamID - Your 10-character Team ID
	//clientID - Your Services ID, e.g. com.aaronparecki.services
	//keyID - Find the 10-char Key ID value from the portal
	secret, err = apple.GenerateClientSecret(authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, authCnfgrn.AuthConfig.AuthPrvds.Apple.Tid, bid, authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky)
	if err != nil {
		return enc.NewErrNCode("SendSocAplRevoke() --> apple.GenerateClientSecret()", bcnmafiacommon.E001400011, bcnmafiacommon.E001400011Caus, bcnmafiacommon.E001400011Msg, err)
	}

	reqBody = apple.AppValidationTokenRequest{
		ClientID:     bid,
		ClientSecret: secret,
		Code:         pSocCertCd,
	}

	data = url.Values{}
	data.Set("client_id", reqBody.ClientID)
	data.Set("client_secret", reqBody.ClientSecret)
	data.Set("token", reqBody.Code)
	data.Set("token_type_hint", bcnmafiamem.TokenTypeHint)

	ctx = appengine.NewContext(c.Request)
	request, err = http.NewRequestWithContext(ctx, "POST", bcnmafiamem.RevokeAplUri, strings.NewReader(data.Encode()))
	if err != nil {
		return enc.NewErrNCode("SendSocAplRevoke() --> http.NewRequestWithContext()", bcnmafiacommon.E001400016, bcnmafiacommon.E001400016Caus, bcnmafiacommon.E001400016Msg, err)
	}

	client := NewWithURL(bcnmafiamem.RevokeAplUri)

	request.Header.Add("content-type", bcnmafiamem.ContentType)
	request.Header.Add("accept", bcnmafiamem.AcceptHeader)
	request.Header.Add("user-agent", bcnmafiamem.UserAgent) // apple requires a user agent

	dump, err = httputil.DumpRequestOut(request, true)
	if err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> httputil.DumpRequestOut", err)
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> httputil.DumpRequestOut REQUEST:", string(dump))

	res, err = client.client.Do(request)
	if err != nil {
		return enc.NewErrNCode("SendSocAplRevoke() --> client.Do(request)", bcnmafiacommon.E001400015, bcnmafiacommon.E001400015Caus, bcnmafiacommon.E001400015Msg, err)
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			enc = enc.NewErrNCode("SendSocAplRevoke() --> client.Do(request)", bcnmafiacommon.E001400015, bcnmafiacommon.E001400015Caus, bcnmafiacommon.E001400015Msg, err)
			return
		}
	}(res.Body)

	dump, err = httputil.DumpResponse(res, true)
	if err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> httputil.DumpResponse", err)
	}

	utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> httputil.DumpResponse RESPONSE:", string(dump))

	if res.StatusCode != 200 {
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> secret", secret)
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> providersName[pMmbSocCertCd]", providersName[pMmbSocCertCd])
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> reqBody", reqBody)
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> data", data)
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> request", request)
		return enc.NewErrNCode("SendSocAplRevoke() --> client.Do(request) res.StatusCode", bcnmafiacommon.E001400015, bcnmafiacommon.E001400015Caus, bcnmafiacommon.E001400015Msg, errors.New(strconv.Itoa(res.StatusCode)))
	}

	dec := json.NewDecoder(res.Body)
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> json.NewDecoder(res.Body)", dec)
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> json.NewDecoder(res.Body)", &dec)
	err = dec.Decode(&result)
	if err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> Decode", err)
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> res.Body", res.Body)
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> res.Body", &res.Body)
		return enc.NewErrNCode("SendSocAplRevoke() --> Decode(result)", bcnmafiacommon.E001400002, bcnmafiacommon.E001400002Caus, bcnmafiacommon.E001400002Msg, err)
	}
	utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> result", result)

	return
}

// Client implements ValidationClient
type Client struct {
	validationURL string
	client        *http.Client
}

// NewWithURL creates a Client object with a custom URL provided
func NewWithURL(url string) *Client {
	client := &Client{
		validationURL: url,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
	return client
}

func getKoreanDateString(tm time.Time) string {
	return strconv.Itoa(tm.Year()) + "년 " + strconv.Itoa(int(tm.Month())) + "월 " + strconv.Itoa(tm.Day()) + "일"
}

// DelMbrReq : member hard delete
// @Summary : 회원삭제시 DB delete
// @Description :
// @Param db *gorm.DB, pDelMbrInfoReq *bmlmafiamem.DelMbrInfoReq
// @Return gin.H
// TODO: 개발 완료 후 서비스 오픈시 삭제 예정
func DelMbrReq(db *gorm.DB, pTokenKey string, pHttp bmlmafiamem.HttpReqNRes, pRequest *bmlmafiamem.DelMbrInfoReq) ([]bmlmafiamem.MmbInfoForDel, bool, string, string) {
	var (
		err, txErr        error
		enc               *utility.ErrNCode
		cartNEntyList     []bmlmafiacart.CartNEnty
		mmbInfoForDels    []bmlmafiamem.MmbInfoForDel
		rtnMmbInfoForDels []bmlmafiamem.MmbInfoForDel
		cart              dbmlmafiacart.Cart
		cai               dbmlmafiacart.CartAuthInfo
		mmbNtryCart       dbmlmafiacart.MmbNtryCart
		mmbInfo           dbmlmafiamem.MmbInfo
		bosMmbInfo        dbmlmafiamem.MmbInfo
		undbosMmbInfo     dbmlmafiamem.MmbInfo
		msgi              dbmlmafiamem.MmbSocGearInfo
		mmbDvic           dbmlmafiamem.MmbDvic
		undBosNftCrd      dbmlmafianft.NftCrd         // 언더보스 NFT 카드 정보
		bosMmbWlt         dbmlmafiawlt.MmbWlt         // 언더보스 회원 지갑 정보
		undbosMmbWlt      dbmlmafiawlt.MmbWlt         // 언더보스 회원 지갑 정보
		ncti              dbmlmafianft.NftCrdTrscInfo // nft카드 거래 내역
		rClient           utility.RedisClient
		testDb            *gorm.DB
		srvrTime          time.Time
		cleanYn           bool
		errMsg            string
	)
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	srvrTime, _ = utility.GetSrvrTime(db)

	// 회원조회
	testDb = db.Select(`mmb_info.mmb_reg_id, mmb_info.mmb_st_cd, mmb_info.eml, mmb_soc_gear_info.mmb_soc_cert_cd, mmb_soc_gear_info.soc_gear_ky, mmb_dvic.udid`).Model(&mmbInfo)
	testDb = testDb.Joins(`left join mmb_soc_gear_info ON mmb_soc_gear_info.mmb_reg_id = mmb_info.mmb_reg_id`)
	testDb = testDb.Joins(`left join mmb_dvic ON mmb_dvic.mmb_reg_id = mmb_info.mmb_reg_id`)
	switch {
	case len(pRequest.MmbRegID) > 0 && len(pRequest.SocialUserEmail) < 1 && len(pRequest.SocialPrvd) < 1:
		// 조건1 회원등록아이디로만 삭제
		testDb = testDb.Where("mmb_info.mmb_reg_id=?", pRequest.MmbRegID)
	case len(pRequest.MmbRegID) > 0 && len(pRequest.SocialUserEmail) > 0 && len(pRequest.SocialPrvd) > 0:
		// 조건2 회원등록아이디, 이메일, 소셜공급자로 삭제
		testDb = testDb.Where("mmb_info.mmb_reg_id=? and mmb_info.eml=? and mmb_soc_gear_info.mmb_soc_cert_cd=?", pRequest.MmbRegID, pRequest.SocialUserEmail, providerLoginDvCd[pRequest.SocialPrvd])
	case len(pRequest.MmbRegID) < 1 && len(pRequest.SocialUserEmail) > 0 && len(pRequest.SocialPrvd) < 1:
		// 조건3 이메일로만 삭제
		testDb = testDb.Where("mmb_info.eml=?", pRequest.SocialUserEmail)
	case len(pRequest.MmbRegID) < 1 && len(pRequest.SocialUserEmail) > 0 && len(pRequest.SocialPrvd) > 0:
		// 조건4 이메일, 소셜공급자로만 삭제
		testDb = testDb.Where("mmb_info.eml=? and mmb_soc_gear_info.mmb_soc_cert_cd=?", pRequest.SocialUserEmail, providerLoginDvCd[pRequest.SocialPrvd])
	default:
		return rtnMmbInfoForDels, false, "", "삭제조건 불충분으로 오류 발생"
	}
	testDb = testDb.Find(&mmbInfoForDels)
	err = testDb.Error
	if err != nil {
		return rtnMmbInfoForDels, false, "", err.Error()
	}
	if testDb.RowsAffected < 1 {
		return rtnMmbInfoForDels, false, "", "회원정보 조회 실패. 회원이 아닙니다."
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {

		return rtnMmbInfoForDels, false, "", err.Error()
	}

	for _, v := range mmbInfoForDels {

		if len(v.MmbRegId) > 0 {
			// 카르텔 관련 정리
			_, cleanYn, _, errMsg = CleanCartByMmbRegId(tx, v)
			if !cleanYn {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "Error clean cartel", errMsg)
			}

			// 사용자의 디바이스 정보가 여러개 일 수 있으므로 모두 삭제
			if len(v.Udid) > 0 {
				mmbDvic.MmbRegId = v.MmbRegId
				mmbDvic.Udid = v.Udid
				// 디바이스정보 삭제
				testDb = tx.Delete(&mmbDvic)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbDvic failed", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}
				if testDb.RowsAffected < 1 {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbDvic failed", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}
			}

			// 가입된 카르텔 모두 조회
			testDb = tx.Select(`cart.cart_reg_id
							, cart.cart_no
							, cart.cart_nm
							, cart.cart_st_cd
							, cart.cart_credt
							, cart.cur_mmb_cnt
							, cart.cart_destn
							, cart.cncrn_sphr_cd
							, cart.cart_lvl_cd
							, cart.ntry_apv_yn
							, mnc.mmb_reg_id
							, mnc.cart_ntry_st_cd
							, mnc.ntry_reqdt
							, mnc.ntry_aprdt
							, mnc.stop_strdt
							, mnc.stop_enddt
							, mnc.stop_reledt
							, mnc.wtddt
							, mnc.cart_acqs_scor
							, mnc.noti_notc_yn
							, mnc.coment_notc_yn
							, mnc.cart_mmb_grd_cd
							, mnc.undbos_appott_st_cd
							, mnc.undbos_auth_regdt
							, mnc.undbos_auth_dtdissl
							, mnc.undbos_nft_crd_reg_id
							, mnc.vist_tcnt
							, mi.mmb_no
							, mi.mmb_st_cd
							, mi.wtddt MmbWtddt
							`).
				Model(&cart).
				Joins(`inner join mmb_ntry_cart mnc on mnc.cart_reg_id = cart.cart_reg_id`).
				Joins(`inner join mmb_info mi on mi.mmb_reg_id = mnc.mmb_reg_id and mi.mmb_reg_id = ?`, pRequest.MmbRegID).
				Scan(&cartNEntyList)
			err = testDb.Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogError, "Scan(&cartNEntyList)", err.Error())
				return rtnMmbInfoForDels, false, "", err.Error()
			}
			utility.PrintLog(bcncommon.SystemLogDebug, "Scan(&cartNEntyList)", cartNEntyList)
			for _, w := range cartNEntyList {
				// 마피아 탈퇴자가 언더보스인 경우 카르텔별 언더보스 nft카드 처리
				if strings.Compare(w.CartMmbGrdCd, bcnmafiacart.CartMmbLvUnder) == 0 && strings.Compare(w.UndbosAppottStCd.String, bcnmafiacart.UndbosAppott) == 0 {
					// 언더보스 nft카드 정보 조회
					testDb = tx.Model(&undBosNftCrd).
						Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ?) mi
										on mi.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id
										and nc.nft_crd_dv_cd  = ?
										and nc.nft_crd_st_cd in ('NF00300004','NF00300005') and nc.nft_crd_reg_id = ?`,
							w.MmbRegId, bcnmafiamem.Pinnumbersettupcompl, bcnmafiacommon.CardA, w.UndbosNftCrdRegId).
						Find(&undBosNftCrd)
					err = testDb.Error
					if err != nil {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogError, "Find(&undBosNftCrd)", err.Error())
						return rtnMmbInfoForDels, false, "", err.Error()
					}
					if testDb.RowsAffected < 1 {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogError, "Find(&undBosNftCrd)", "failed select underboss's nft card")
						return rtnMmbInfoForDels, false, "", err.Error()
					}

					// 카르텔의 보스 지갑 조회
					testDb = tx.Model(&bosMmbInfo).
						Joins(`inner join mmb_ntry_cart mnc
										on mnc.mmb_reg_id = mmb_info.mmb_reg_id and mmb_info.mmb_st_cd = ? and mnc.cart_mmb_grd_cd = ?`,
							bcnmafiamem.Pinnumbersettupcompl, bcnmafiacart.CartMmbLvBoss).
						Joins(`inner join cart ct
										on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = ? and ct.cart_no = ?`,
							bcnmafiacart.CartUsing, w.CartNo).
						Joins(`inner join mmb_wlt mw
										on mw.mmb_reg_id = mmb_info.mmb_reg_id
										and mw.blkchn_dv_cd  = ?
										and mw.wlt_st_cd  = ?`,
							undBosNftCrd.BlkchnDvCd, bcnmafiacommon.WltStatusUse).
						Limit(1).Find(&bosMmbWlt)
					err = testDb.Error
					if err != nil {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogError, "Find(&bosMmbInfo)", err.Error())
						return rtnMmbInfoForDels, false, "", err.Error()
					}
					if testDb.RowsAffected < 1 {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogError, "Find(&bosMmbInfo)", "failed select boss wallet")
						return rtnMmbInfoForDels, false, "", err.Error()
					}

					// 언더보스 지갑 주소 조회
					testDb = tx.Model(&undbosMmbInfo).
						Joins(`inner join mmb_wlt mw
										on mw.mmb_reg_id = mi.mmb_reg_id
										and mw.blkchn_dv_cd = ?
										and mw.wlt_st_cd  = ?
										and mmb_info.mmb_reg_id = ?
										and mmb_info.mmb_st_cd = ?`,
							undBosNftCrd.BlkchnDvCd, bcnmafiacommon.WltStatusUse, w.MmbRegId, bcnmafiamem.Pinnumbersettupcompl).
						Limit(1).Find(&undbosMmbWlt)
					err = testDb.Error
					if err != nil {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogError, "Find(&undbosMmbWlt)", err.Error())
						return rtnMmbInfoForDels, false, "", err.Error()
					}
					if testDb.RowsAffected < 1 {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogError, "Find(&undbosMmbWlt)", "failed select underboss wallet")
						return rtnMmbInfoForDels, false, "", err.Error()
					}

					// 언더보스 A카드가 임명으로 양도된 카드이면 보스에게 양도 처리
					if strings.Compare(undBosNftCrd.NftCrdHoldDvCd, bcnmafiamem.NftOwnDvUndbossAppmt) == 0 {
						// 언더보스가 소유하고 있던 nft 카드의 소유자를 보스로 변경
						undBosNftCrd.CurOwnrMmbRegId = bosMmbInfo.MmbRegId
						undBosNftCrd.NftCrdHoldDvCd = bcnmafiamem.NftOwnDvUndbossDismissalWithdraw
						undBosNftCrd.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
						undBosNftCrd.Modifr = sql.NullString{String: w.MmbRegId, Valid: true}
						testDb = tx.Updates(&undBosNftCrd)
						err = testDb.Error
						if err != nil {
							tx.Rollback()
							utility.PrintLog(bcncommon.SystemLogError, "Updates(&undBosNftCrd)", err.Error())
							return rtnMmbInfoForDels, false, "", err.Error()
						}
						if testDb.RowsAffected < 1 {
							tx.Rollback()
							utility.PrintLog(bcncommon.SystemLogError, "Updates(&undBosNftCrd)", "failed update nft card owner : underboss --> boss")
							return rtnMmbInfoForDels, false, "", err.Error()
						}

						// nft카드 거래 내역 생성
						ncti.NftTrscRegId = utility.MakeBizID("N", 5)             //NFT거래등록ID
						ncti.NftCrdRegId = undBosNftCrd.NftCrdRegId               //NFT카드등록ID
						ncti.InoutDvCd = bcnmafiamem.TxIn                         //내외부구분코드
						ncti.TrscDvCd = bcnmafiamem.TxDvUndbossDismissal          //거래구분코드
						ncti.TnsfMmbRegId = w.MmbRegId                            //양도회원등록ID
						ncti.TnsfWltAddr = undbosMmbWlt.WltAddr                   //양도지갑주소
						ncti.UdtkMmbRegId = bosMmbInfo.MmbRegId                   //양수회원등록ID
						ncti.UdtkWltAddr = bosMmbWlt.WltAddr                      //양수지갑주소
						ncti.Trddy = srvrTime                                     //거래일
						ncti.TrscCpldt = srvrTime                                 //거래완료일
						ncti.NftTrscStCd = bcnmafiamem.NftTxStTransOwnerCompleted //NFT거래상태코드
						ncti.TrscBlkchnDvCd = undBosNftCrd.BlkchnDvCd             //거래블록체인구분코드
						ncti.TrscCoinTknCd = ""                                   //거래코인토큰코드
						ncti.TrscCoinQnt = decimal.NewFromFloat(0.0)              //거래코인수량
						ncti.TrscCommCoinQnt = decimal.NewFromFloat(0.0)          //거래수수료코인수량
						ncti.TrscAmt = 0                                          //거래금액
						ncti.NftTknId = undBosNftCrd.NftTknId                     //NFT토큰ID
						ncti.PchTrsnId = ""                                       //구매트랜잭션ID
						testDb = tx.Create(&ncti)
						err = testDb.Error
						if err != nil {
							tx.Rollback()
							utility.PrintLog(bcncommon.SystemLogError, "Create(&ncti)", err.Error())
							return rtnMmbInfoForDels, false, "", err.Error()
						}
						if testDb.RowsAffected < 1 {
							tx.Rollback()
							utility.PrintLog(bcncommon.SystemLogError, "Create(&ncti)", "failed create nft card transaction information")
							return rtnMmbInfoForDels, false, "", err.Error()
						}
					}
				}

				// cart_auth_info 삭제
				cai.CartRegId = w.CartRegId
				cai.MmbRegId = w.MmbRegId
				testDb = tx.Delete(&cai)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogError, "Create(&ncti)", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}

				// 카르텔 탈퇴처리
				mmbNtryCart.CartRegId = w.CartRegId
				mmbNtryCart.MmbRegId = w.MmbRegId
				testDb = tx.Delete(&mmbNtryCart)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogError, "Create(&ncti)", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}

				// 이미 탈퇴된 회원은 회원수를 줄이지 않음.
				if strings.Compare(w.MmbStCd, bcnmafiamem.Memberstatewithddt) != 0 {
					// 카르텔 회원 수 정보 업데이트
					testDb = tx.Model(&cart).Where(`cart_reg_id = ?`, w.CartRegId).
						Updates(dbmlmafiacart.Cart{
							CurMmbCnt: w.CurMmbCnt - 1,
							Moddt:     sql.NullTime{Time: srvrTime, Valid: true},
							Modifr:    sql.NullString{String: w.MmbRegId, Valid: true},
						})
					err = testDb.Error
					if err != nil {
						tx.Rollback()
						enc = enc.NewErrNCode("CartNtryReq --> Create(&cart)", bcnmafiacommon.E001201039, bcnmafiacommon.E001201039Caus, bcnmafiacommon.E001201039Msg, err)
						return rtnMmbInfoForDels, false, enc.Code(), enc.Msg()
					}
					if testDb.RowsAffected < 1 {
						tx.Rollback()
						enc = enc.NewErrNCode("CartNtryReq --> Create(&cart)", bcnmafiacommon.E001201040, bcnmafiacommon.E001201040Caus, bcnmafiacommon.E001201040Msg, errors.New("회원의 카르텔가입에 따른 회원수 업데이트 실패"))
						return rtnMmbInfoForDels, false, enc.Code(), enc.Msg()
					}
				}
			}

			if len(v.MmbSocCertCd) > 0 {
				msgi.MmbRegId = v.MmbRegId
				msgi.MmbSocCertCd = v.MmbSocCertCd
				// 소셜연동정보 삭제
				testDb = tx.Delete(&msgi, &msgi)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete msgi failed", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}
				if testDb.RowsAffected < 1 {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete msgi failed", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}
			}

			mmbInfo.MmbRegId = v.MmbRegId
			// 회원정보 삭제
			testDb = tx.Delete(&mmbInfo, &mmbInfo)
			err = testDb.Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbInfo failed", err.Error())
				return rtnMmbInfoForDels, false, "", err.Error()
			}
			if testDb.RowsAffected < 1 {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbInfo failed", err.Error())
				return rtnMmbInfoForDels, false, "", err.Error()
			}

			// 로그아웃 및 세션토큰 삭제
			err = SocLgoutWithDelAppSessTkn(pTokenKey, pHttp)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "Error to delete redis appToken", err.Error())
				return rtnMmbInfoForDels, false, "", err.Error()
			}

			rtnMmbInfoForDels = append(rtnMmbInfoForDels, v)

		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "DelMbrReq Commit", txErr.Error())
		tx.Rollback()
		return rtnMmbInfoForDels, false, "", txErr.Error()
	}

	return rtnMmbInfoForDels, true, "", ""
}

// CleanCartByMmbRegId 삭제된 회원에 대해 카르텔 정보를 클리닝
func CleanCartByMmbRegId(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfoForDel) (bmlmafiamem.MmbCleanReply, bool, string, string) {
	var (
		reply        bmlmafiamem.MmbCleanReply
		postNComents []bmlmafiamem.PostNComent

		err      error
		crdValid *gorm.DB
		srvrTime time.Time

		//cart              dbmlmafiacart.Cart
		carts             []dbmlmafiacart.Cart
		cartPost          dbmlmafiacart.CartPost
		cartPosts         []dbmlmafiacart.CartPost
		cartPostsByComent []dbmlmafiacart.CartPost
		postComent        dbmlmafiacart.PostComent
		//postComents       []dbmlmafiacart.PostComent
	)

	if len(pMmbInfo.MmbRegId) < 0 {
		db.Rollback()
		return reply, false, "", err.Error()
	}

	srvrTime, _ = utility.GetSrvrTime(db)

	// 카르텔의 보스 조회
	crdValid = db.Select(`c.cart_reg_id
							, c.cart_no
							, c.cart_nm
							, c.cart_st_cd
							, c.cart_credt
							, c.cur_mmb_cnt
							, c.cart_destn
							, c.cncrn_sphr_cd
							, c.cart_lvl_cd
							, c.ntry_apv_yn
							, c.nft_crd_reg_id
							, c.regdt
							, c.regr
							, c.moddt
							, c.modifr
							`).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_ntry_cart mnc on mi.mmb_reg_id = mnc.mmb_reg_id and mnc.mmb_reg_id = ? and mnc.cart_mmb_grd_cd = ?`, pMmbInfo.MmbRegId, bcnmafiacart.CartMmbLvBoss).
		Joins(`inner join cart c on c.cart_reg_id = mnc.cart_reg_id`).
		Find(&carts)
	err = crdValid.Error
	if err != nil {
		db.Rollback()
		return reply, false, "", err.Error()
	}

	for _, v := range carts {
		// 카르텔 상태 폐쇄로 변경
		v.CartStCd = bcnmafiacart.CartLockOut

		// 카르텔 업데이트
		crdValid = db.Model(&v).Clauses(clause.Returning{})
		err = crdValid.Updates(&v).Error
		if err != nil {
			db.Rollback()
			return reply, false, "", err.Error()
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "Updates(&v)", v)
		if crdValid.RowsAffected < 0 {
			db.Rollback()
			return reply, false, "", "카르텔 상태 업데이트 폐쇄 실패"
		}

		// 폐쇄된 카르텔 번호 회신
		reply.CartsNo = append(reply.CartsNo, v.CartNo)
	}

	crdValid = nil

	// 작성한 댓글과 그 댓글의 게시물 그리고 작성한 글을 조회
	crdValid = db.Select(`pc.coment_reg_id
								, pc.coment_no
								, pc.prts_coment_reg_id
								, pc.cart_post_reg_id
								, pc.coment_lvl
								, pc.mmb_reg_id			CMmbRegId
								, pc.coment
								, pc.coment_img_url
								, pc.del_yn
								, pc.regdt 				CRegdt
								, pc.moddt 				CModdt
								, cp.cart_brd_reg_id
								, cp.prts_cart_post_reg_id
								, cp.post_lvl
								, cp.mmb_reg_id 		PMmbRegId
								, cp.bltn_no
								, cp.title
								, cp.ctt
								, cp.post_st_cd
								, cp.file_apnd_yn
								, cp.vot_yn
								, cp.file_tot_cnt
								, cp.coment_tot_cnt
								, cp.coment_wrtg_yn
								, cp.regdt 				PRegdt
								, cp.regr 				PRegr
								, cp.moddt 				PModdt
								, cp.modifr 			PModifr
								`).
		Table(`mmb_info mi`).
		Joins(`inner join post_coment pc on pc.mmb_reg_id = mi.mmb_reg_id and mi.mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		Joins(`inner join cart_post cp on cp.cart_post_reg_id = pc.cart_post_reg_id`).
		Joins(`inner join cart_brd cb on cb.cart_brd_reg_id = cp.cart_brd_reg_id`).
		Joins(`inner join cart ct on ct.cart_reg_id = cb.cart_reg_id`).
		Find(&postNComents)
	err = crdValid.Error
	if err != nil {
		db.Rollback()
		return reply, false, "", err.Error()
	}
	// 작성한 댓글들의 삭제여부를 삭제로 변경
	for _, v := range postNComents {
		postComent.InitPostComment()
		postComent.ComentRegId = v.ComentRegId
		postComent.ComentNo = v.ComentNo
		postComent.PrtsComentRegId = v.PrtsComentRegId
		postComent.CartPostRegId = v.CartPostRegId
		postComent.ComentLvl = v.ComentLvl
		postComent.MmbRegId = v.CMmbRegId
		postComent.Coment = v.Coment
		postComent.ComentImgUrl = v.ComentImgUrl
		postComent.DelYn = bcnmafiacart.FlagY
		postComent.Regdt = v.CRegdt
		postComent.Moddt = sql.NullTime{Time: srvrTime, Valid: true}

		//postComents = append(postComents, postComent)

		// 댓글 정보 업데이트
		crdValid = db.Model(&postComent).Clauses(clause.Returning{})
		err = crdValid.Updates(&postComent).Error
		if err != nil {
			db.Rollback()
			return reply, false, "", err.Error()
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "Updates(&postComent)", postComent)
		if crdValid.RowsAffected < 0 {
			db.Rollback()
			return reply, false, "", "카르텔 댓글 상태 업데이트 삭제 실패"
		}

		reply.PostComentsNo = append(reply.PostComentsNo, v.ComentNo)

		cartPost.InitCartPost()
		cartPost.CartPostRegId = v.CartPostRegId
		cartPost.CartBrdRegId = v.CartBrdRegId
		cartPost.PrtsCartPostRegId = v.PrtsCartPostRegId
		cartPost.PostLvl = v.PostLvl
		cartPost.MmbRegId = v.PMmbRegId
		cartPost.BltnNo = v.BltnNo
		cartPost.Title = &sql.NullString{String: v.Title, Valid: true}
		cartPost.Ctt = v.Ctt
		cartPost.PostStCd = v.PostStCd
		cartPost.FileApndYn = v.FileApndYn
		cartPost.VotYn = v.VotYn
		cartPost.FileTotCnt = v.FileTotCnt
		cartPost.ComentTotCnt = v.ComentTotCnt - 1
		cartPost.ComentWrtgYn = v.ComentWrtgYn
		cartPost.Regdt = v.PRegdt
		cartPost.Regr = v.PRegr
		cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}

		// 이미 업데이트할 게시물목록이 있다면 댓글수를 업데이트
		var isUpdate bool
		if len(cartPostsByComent) > 0 {
			for _, z := range cartPostsByComent {
				if strings.Compare(z.CartPostRegId, cartPost.CartPostRegId) == 0 {
					isUpdate = true
					z.ComentTotCnt = cartPost.ComentTotCnt
				}
			}
		}
		// 게시물 목록에 게시물이 없다면 추가
		if !isUpdate {
			// 댓글에 해당하는 게시물 목록 만들기 - 아래에서 해당 게시물의 댓글 수 갱신
			//cartPostsByComent = append(cartPostsByComent, cartPost)

			// 게시글 정보 업데이트
			crdValid = db.Model(&cartPost).Clauses(clause.Returning{})
			err = crdValid.Updates(&cartPost).Error
			if err != nil {
				db.Rollback()
				return reply, false, "", err.Error()
			}
			utility.PrintLog(bcncommon.SystemLogDebug, "Updates(&cartPost)", cartPost)
			if crdValid.RowsAffected < 0 {
				db.Rollback()
				return reply, false, "", "카르텔 게시글 상태 업데이트 실패"
			}
		}
	}

	// 작성한 게시물 조회
	crdValid = db.Select(`cp.cart_post_reg_id
							, cp.cart_brd_reg_id
							, cp.prts_cart_post_reg_id
							, cp.post_lvl
							, cp.mmb_reg_id
							, cp.bltn_no
							, cp.title
							, cp.ctt
							, cp.post_st_cd
							, cp.file_apnd_yn
							, cp.vot_yn
							, cp.file_tot_cnt
							, cp.coment_tot_cnt
							, cp.coment_wrtg_yn
							, cp.regdt
							, cp.regr
							, cp.moddt
							, cp.modifr
							`).
		Table(`cart_post cp`).
		Joins(`inner join mmb_info mi on mi.mmb_reg_id = cp.mmb_reg_id and mi.mmb_reg_id = ?`, pMmbInfo.MmbRegId)
	err = crdValid.Find(&cartPosts).Error
	if err != nil {
		db.Rollback()
		return reply, false, "", err.Error()
	}
	for _, v := range cartPosts {
		v.PostStCd = bcnmafiacart.CartPostDeleted

		// 게시글 정보 업데이트
		crdValid = db.Model(&v).Clauses(clause.Returning{})
		err = crdValid.Updates(&v).Error
		if err != nil {
			db.Rollback()
			return reply, false, "", err.Error()
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "Updates(&v)", v)
		if crdValid.RowsAffected < 0 {
			db.Rollback()
			return reply, false, "", "카르텔 게시글 상태 업데이트 실패"
		}
	}
	//cartPosts = append(cartPosts, cartPostsByComent...)

	return reply, true, "", ""
}

// CleanCart 삭제된 회원에 대해 카르텔의 모든 정보를 클리닝
func CleanCart(db *gorm.DB) (bmlmafiamem.MmbCleanReply, bool, string, string) {
	var (
		reply                 bmlmafiamem.MmbCleanReply
		postSymptyMmbInfoList []bmlmafiamem.PostSymptyMmbInfo
		postComents           []bmlmafiamem.PostComent
		cartPosts             []bmlmafiamem.CartPost
		carts                 []bmlmafiamem.Cart

		socs       []string
		delRegIds  []string
		comentCnt  int64
		err, txErr error
		tx         *gorm.DB
		crdValid   *gorm.DB

		cart           dbmlmafiacart.Cart
		cartPost       dbmlmafiacart.CartPost
		postComent     dbmlmafiacart.PostComent
		mmbPostSympty  dbmlmafiacart.MmbPostSympty
		mmbNtryCart    dbmlmafiacart.MmbNtryCart
		mmbSocGearInfo dbmlmafiamem.MmbSocGearInfo
	)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		return reply, false, "", err.Error()
	}

	// 소셜로그인 테이블 정리
	crdValid = tx.Select(`msgi.mmb_reg_id`).Table(`mmb_soc_gear_info msgi`).Joins(`left join mmb_info mi on mi.mmb_reg_id = msgi.mmb_reg_id`).
		Where(`mi.mmb_reg_id is null`)
	err = crdValid.Find(&socs).Error
	if err != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}
	crdValid = nil
	for _, t := range socs {
		crdValid = tx.Where(`mmb_reg_id = ?`, t).Delete(&mmbSocGearInfo)
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			return reply, false, "", err.Error()
		}
		if crdValid.RowsAffected == 1 {
			reply.Soc = append(reply.Soc, t)
		} else {
			tx.Rollback()
			return reply, false, "", "미피아 소셜 가입 정보 삭제 실패"
		}
	}

	// 카르텔 가입정보 테이블 정리
	crdValid = tx.Select(`mnc.mmb_reg_id`).Table(`cart c`).Joins(`inner join mmb_ntry_cart mnc on mnc.cart_reg_id = c.cart_reg_id`).
		Joins(`left join mmb_info mi on mnc.mmb_reg_id = mi.mmb_reg_id`).Where(`mi.mmb_reg_id is null`)
	err = crdValid.Find(&delRegIds).Error
	if err != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}
	crdValid = nil
	for _, u := range delRegIds {
		crdValid = tx.Where(`mmb_reg_id = ?`, u).Delete(&mmbNtryCart)
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			return reply, false, "", err.Error()
		}
		if crdValid.RowsAffected == 1 {
			reply.NtryCart = append(reply.NtryCart, u)
		} else {
			tx.Rollback()
			return reply, false, "", "카르텔 가입 정보 삭제 실패"
		}
	}

	// 카르텔의 보스 조회
	crdValid = tx.Select(`ct.cart_reg_id
								, ct.cart_no
								, ct.cart_nm
								, ct.cart_st_cd
								, ct.cart_credt
								, ct.cur_mmb_cnt
								, ct.cart_destn
								, ct.cncrn_sphr_cd
								, ct.cart_lvl_cd
								, ct.ntry_apv_yn
								, ct.nft_crd_reg_id
								, ct.regdt
								, ct.regr
								, ct.moddt
								, ct.modifr
								, mi.mmb_reg_id
								`).
		Table(`cart ct`).
		Joins(`inner join (select * from mmb_ntry_cart group by cart_reg_id) mnc on ct.cart_reg_id = mnc.cart_reg_id`).
		Joins(`left join mmb_info mi on mnc.mmb_reg_id = mi.mmb_reg_id and mnc.cart_mmb_grd_cd = ?`,
			bcnmafiacart.CartMmbLvBoss).
		Find(&carts)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}
	for _, v := range carts {
		// 조회되지 않았다면 카르텔 폐쇄
		if len(v.MiMmbRegId) < 1 && v.CartStCd != bcnmafiacart.CartLockOut {
			crdValid = tx.Model(&cart).Where(`cart_reg_id`, v.CartRegId).Update(`cart_st_cd`, bcnmafiacart.CartLockOut)
			err = crdValid.Error
			if err != nil {
				tx.Rollback()
				return reply, false, "", err.Error()
			}
			if crdValid.RowsAffected < 0 {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "Updates(&cart)", cart)
				return reply, false, "", "카르텔 상태 업데이트 폐쇄 실패"
			}
			// 폐쇄된 카르텔 번호 회신
			reply.CartsNo = append(reply.CartsNo, v.CartRegId)
		}
	}

	// 댓글을 적용 후 아래 게시글에서 카운트 함
	// 모든 댓글을 조회 후 회원정보가 있는지 확인하여 존재하지 않는 회원의 글을 모두 조회
	crdValid = tx.Select(`pc.coment_reg_id ComentRegId
								, pc.coment_no ComentNo
								, pc.prts_coment_reg_id PrtsComentRegId
								, pc.cart_post_reg_id CartPostRegId
								, pc.coment_lvl ComentLvl
								, pc.mmb_reg_id MmbRegId
								, pc.coment Coment
								, pc.coment_img_url ComentImgUrl
								, pc.del_yn DelYn
								, pc.regdt Regdt
								, pc.moddt Moddt
								, mi.mmb_reg_id MiMmbRegId
								`).
		Table(`post_coment pc`).
		Joins(`left join mmb_info mi on mi.mmb_reg_id = pc.mmb_reg_id`).
		Find(&postComents)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}
	// 조회된 모든 댓글의 삭제여부를 삭제로 변경
	for _, v := range postComents {
		if len(v.MiMmbRegId) < 1 && v.DelYn != bcnmafiacart.FlagY {
			crdValid = tx.Model(&postComent).Where(`coment_reg_id`, v.ComentRegId).Update(`del_yn`, bcnmafiacart.FlagY)
			err = crdValid.Error
			if err != nil {
				tx.Rollback()
				return reply, false, "", err.Error()
			}
			if crdValid.RowsAffected < 0 {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "Updates(&postComent)", postComent)
				return reply, false, "", "카르텔 댓글 상태 업데이트 삭제 실패"
			}
			reply.PostComentsNo = append(reply.PostComentsNo, v.ComentNo)
		}
	}

	// 모든 게시물 조회 후 회원정보가 있는지 확인하여 존재하지 않는 회원의 글은 모두 삭제 처리
	crdValid = tx.Select(`cp.cart_post_reg_id
									, cp.cart_brd_reg_id
									, cp.prts_cart_post_reg_id
									, cp.post_lvl
									, cp.mmb_reg_id MmbRegId
									, cp.bltn_no
									, cp.title
									, cp.ctt
									, cp.post_st_cd
									, cp.file_apnd_yn
									, cp.vot_yn
									, cp.file_tot_cnt
									, cp.coment_tot_cnt
									, cp.coment_wrtg_yn
									, cp.regdt
									, cp.regr
									, cp.moddt
									, cp.modifr
									, mi.mmb_reg_id MiMmbRegId
									`).
		Table(`cart_post cp`).
		Joins(`left join mmb_info mi on mi.mmb_reg_id = cp.mmb_reg_id`).
		Find(&cartPosts)
	// 게시물을 등록한 회원정보가 없으면 조회수 0
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}
	for _, v := range cartPosts {
		// 게시물의 댓글 수
		comentCnt = 0
		crdValid = tx.Table(`cart_post cp`).
			Joins(`inner join post_coment pc
						on pc.cart_post_reg_id = cp.cart_post_reg_id
						and cp.cart_post_reg_id = ?
						and pc.del_yn = ?`,
				v.CartPostRegId, bcnmafiacart.FlagN).
			Count(&comentCnt)
		utility.PrintLog(bcncommon.SystemLogDebug, "Count(&comentCnt)", comentCnt)
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			return reply, false, "", err.Error()
		}
		crdValid = nil
		utility.PrintLog(bcncommon.SystemLogDebug, "Find(&cartPost)", cartPost)
		if v.ComentTotCnt != comentCnt {
			crdValid = tx.Model(&cartPost).Where(`cart_post_reg_id`, v.CartPostRegId).Update(`coment_tot_cnt`, comentCnt)
			if len(v.MiMmbRegId) < 1 && v.PostStCd != bcnmafiacart.CartPostDeleted {
				crdValid = crdValid.Update(`post_st_cd`, bcnmafiacart.CartPostDeleted)
				reply.CartPostsNo = append(reply.CartPostsNo, v.BltnNo)
			}
			err = crdValid.Error
			if err != nil {
				tx.Rollback()
				return reply, false, "", err.Error()
			}
			if crdValid.RowsAffected < 0 {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "Updates(&cartPost)", cartPost)
				return reply, false, "", "카르텔 게시물 상태 업데이트 삭제 실패"
			}
		}
		crdValid = nil

		// 공감의 삭제된 사용자의 공감을 삭제
		crdValid = tx.Select(`mps.cart_post_reg_id	CartPostRegId
								, mps.mmb_reg_id			MmbRegId
								, mps.sympty_icon_cd		SymptyIconCd
								, mps.regdt					Regdt
								, mps.regr					Regr
								, mi.mmb_st_cd				MmbStCd
								, mi.mmb_no					MmbNo
								, mi.nick					Nick
								`).
			Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mps`, v.CartPostRegId).
			Joins(`left join mmb_info mi
						on mi.mmb_reg_id = mps.mmb_reg_id`)
		err = crdValid.Find(&postSymptyMmbInfoList).Error
		if err != nil {
			tx.Rollback()
			return reply, false, "", err.Error()
		}
		crdValid = nil
		if len(postSymptyMmbInfoList) > 0 {
			for _, w := range postSymptyMmbInfoList {
				// 게시자가 회원정보가 없다면 삭제
				if len(w.MmbNo) < 1 {
					mmbPostSympty.CartPostRegId = w.CartPostRegId
					mmbPostSympty.MmbRegId = w.MmbRegId
					crdValid = tx.Delete(&mmbPostSympty)
					err = crdValid.Error
					if err != nil {
						tx.Rollback()
						return reply, false, "", err.Error()
					}
					if crdValid.RowsAffected == 1 {
						reply.Sympty = append(reply.Sympty, bmlmafiamem.SymptyInfo{
							CartPostRegId: w.CartPostRegId,
							MmbRegId:      w.MmbRegId,
							SymptyIconCd:  w.SymptyIconCd,
						})
					} else {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogDebug, "Updates(&cartPost)", cartPost)
						return reply, false, "", "공감 삭제 실패"
					}
					crdValid = nil
				}
			}
		}
		crdValid = nil
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

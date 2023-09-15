// 클라이언트 : 마피아 앱
// 마피아 서버 : 마피아 API 서버
// 공급자 : 카카오, 구글, 애플 등
// 회원가입 프로세스
// 절차 : 엑세스토큰으로 소셜 회원조회 후 회원원장 저장(소셜인증완료) --> 관심분야저장(관심분야완료) --> 닉네임저장(닉네임완료) --> 구글OTP키조회 --> 구글OTP인증(구글OTP인증완료) --> 핀번호 설정 --> 핀번호 설정 확인(핀번호 완료/회원가입 완료)

package bizmafiaservice

import (
	bcnmafiaevt "bcapi/com/bizconst/mafia/evt"
	bmlmafiaevt "bcapi/com/bizmodels/mafia/evt"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bytes"
	"context"
	"crypto/sha512"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gochain/gochain/v3/common/hexutil"
	"google.golang.org/appengine"
	"gorm.io/gorm/clause"
	"io"
	"net/http"
	"net/http/httputil"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"

	"github.com/Timothylock/go-signin-with-apple/apple"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/kakao"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/tideland/gorest/jwt"
	"gorm.io/gorm"
)

var (
	// 토큰의 접속구분코드를 회원유형가입코드로 변환
	cntnToMmbNtryDvCd = map[string]string{
		bcnmafiamem.CntnDvApp:    bcnmafiamem.MmbNtryTpApp,   // APP(CM00500001) : 앱회원가입(MB00800001)
		bcnmafiamem.CntnDvWeb:    bcnmafiamem.MmbNtryTpMblWb, // Web(CM00500002) : 모바일웹회원가입(MB00800002)
		bcnmafiamem.CntnDvMblWeb: bcnmafiamem.MmbNtryTpPcWb,  // Mobile Web(CM00500003) : 웹회원가입(MB00800003)
	}

	// 토큰의 접속구분코드를 로그인구분코드로 변환
	cntnToLgnDvCd = map[string]string{
		bcnmafiamem.CntnDvApp:    bcnmafiamem.LgnDvApp,   // APP(CM00500001) : APP 로그인(MB00200001)
		bcnmafiamem.CntnDvWeb:    bcnmafiamem.LgnDvPcWb,  // Web(CM00500002) : 웹 로그인(MB00200003)
		bcnmafiamem.CntnDvMblWeb: bcnmafiamem.LgnDvMblWb, // Mobile Web(CM00500003) : 모바일웹 로그인(MB00200002)
	}

	// 소셜 인증 공급자의 공통코드와 공급자명
	providersName = map[string]string{
		bcnmafiamem.Kko: "kakao",
		bcnmafiamem.Apl: "apple",
		bcnmafiamem.Ggl: "google",
	}
	// 소셜 인증 공급자별 로그인 구분 코드
	providerLoginDvCd = map[string]string{
		"kakao":  bcnmafiamem.Kko,
		"apple":  bcnmafiamem.Apl,
		"google": bcnmafiamem.Ggl,
	}

	authCnfgrn bmlcommon.SysUseConfig

	notAllowedString = " !@#$%^&*()-=_+`~[]\\{}|;':\",./<>?"
	nickRuneSizeMax  = 20
	stMsgRuneSizeMax = 30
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
	utility.PrintLog(nil, bcncommon.SystemLogTrace, "--> AUTH SERVICE URL", authCnfgrn.AuthConfig.SvcURL)
	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogTrace, "--> REDIRECT PATH", "APPLE", appleRedirectPath, "GOOGLE", googleRedirectPath, "KAKAO", kakaoRedirectPath)

	goth.UseProviders(
		//apple.New(authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky, authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, appleRedirectPath, nil, apple.ScopeName, apple.ScopeEmail),
		google.New(authCnfgrn.AuthConfig.AuthPrvds.Google.Ky, authCnfgrn.AuthConfig.AuthPrvds.Google.Secrt, googleRedirectPath, "email", "profile"),
		kakao.New(authCnfgrn.AuthConfig.AuthPrvds.Kakao.Ky, authCnfgrn.AuthConfig.AuthPrvds.Kakao.Secrt, kakaoRedirectPath),
	)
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

func (usr *User) GetSocFetchUsrV120(db *gorm.DB, pPrvdrCd, pSocCertCd string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbRegId string) (enc *utility.ErrNCode) {
	var (
		user     User
		err      error
		srvrTime time.Time
	)
	enc = user.GetSocFetchUsr(pPrvdrCd, pSocCertCd, pWebAppTokenInfo, bmlmafiamem.MmbInfo{})
	if enc != nil || len(user.UserID) < 1 || len(user.Email) < 1 {

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)

		// -------------3-6. [DB] 로그인 이력 저장
		enc = saveMmbLgnHistV110(db, err, pWebAppTokenInfo, srvrTime, &dbmlmafiamem.MmbInfo{}, &dbmlmafiamem.MmbSocGearInfo{}, bmlmafiamem.MmbInfo{}, bcnmafiamem.LgnStPinCertFailed)
		if enc != nil {
			utility.PrintLog(bmlmafiamem.MmbInfo{}, bcncommon.SystemLogDebug, "LgnSocCert --> saveMmbLgnHistV110", enc.Error())
			return
		}
	}
	return
}

// GetSocFetchUsr 소셜 공급자별 사용자정보 가져오기
// @Summary : 소셜 유저정보를 가져오고 오류를 반환
// @Description : 앱에서 소셜 공급자로부터 소셜엑세스토큰을 받은 후 백엔드로 소셜엑세스토큰을 이용하여 인증을 요청하면 이 함수에서 소셜엑세스토큰을 이용(애플은 인증코드를 이용)하여 각 공급자별 유저정보를 가져옴
func (usr *User) GetSocFetchUsr(pPrvdrCd, pSocCertCd string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbInfo bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {

	var (
		err, errReqInfo error
		provider        goth.Provider
	)

	// 파라미터 검사
	if len(pPrvdrCd) < 1 || len(pSocCertCd) < 1 {
		// Data is not yet retrieved, since accessToken is still empty.
		return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> SocCertCd", bcnmafiacommon.E001400005, bcnmafiacommon.E001400005Caus, bcnmafiacommon.E001400005Msg, nil)
	}

	// 오류시 소셜 인증 요청정보를 출력하기 위함
	errReqInfo = errors.New("pPrvdrCd [" + pPrvdrCd + "] pSocCertCd [" + pSocCertCd + "]")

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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr --> bid", bid)

		// Generate the client secret used to authenticate with Apple's validation servers
		// Refer to the example files to see where to get secret, teamID, clientID, keyID

		//signingKey - Private key from Apple obtained by going to the keys section of the developer section
		//teamID - Your 10-character Team ID
		//clientID - Your Services ID, e.g. com.aaronparecki.services
		//keyID - Find the 10-char Key ID value from the portal
		secret, err = apple.GenerateClientSecret(authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, authCnfgrn.AuthConfig.AuthPrvds.Apple.Tid, bid, authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky)
		if err != nil {
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> apple.GenerateClientSecret()", bcnmafiacommon.E001400011, bcnmafiacommon.E001400011Caus, bcnmafiacommon.E001400011Msg, err)
		}

		vReq = apple.AppValidationTokenRequest{
			ClientID:     bid,
			ClientSecret: secret,
			Code:         pSocCertCd,
		}

		// Do the verification
		err = client.VerifyAppToken(context.Background(), vReq, &resp)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetSocFetchUsr --> VerifyAppToken : secret", secret)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> VerifyAppToken()", bcnmafiacommon.E001400012, bcnmafiacommon.E001400012Caus, bcnmafiacommon.E001400012Msg, err)
		}

		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> VerifyAppToken.resp", resp)

		if resp.Error != "" {
			utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> VerifyAppToken : vReq", vReq)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> VerifyAppToken() response", bcnmafiacommon.E001400006, bcnmafiacommon.E001400006Caus, bcnmafiacommon.E001400006Msg, errors.New("pPrvdrCd ["+pPrvdrCd+"] pSocCertCd ["+pSocCertCd+"] "+"apple returned an error: "+resp.Error+" - "+resp.ErrorDescription))
		}

		// Get the unique user ID
		unique, err = apple.GetUniqueID(resp.IDToken)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "resp.IDToken", resp.IDToken)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> VerifyAppToken() unique", bcnmafiacommon.E001400014, bcnmafiacommon.E001400014Caus, bcnmafiacommon.E001400014Msg, err)
		}

		// Get the email
		claim, err = apple.GetClaims(resp.IDToken)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "resp.IDToken", resp.IDToken)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> VerifyAppToken() claim", bcnmafiacommon.E001400013, bcnmafiacommon.E001400013Caus, bcnmafiacommon.E001400013Msg, err)
		}

		email = (*claim)["email"]
		emailVerified = (*claim)["email_verified"]
		isPrivateEmail = (*claim)["is_private_email"]

		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr --> unique", unique)
		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> email", email)
		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> emailVerified", emailVerified)
		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> isPrivateEmail", isPrivateEmail)

		usr.UserID = unique
		usr.Email = fmt.Sprintf("%v", email)
	// 구글
	case strings.Compare(usr.Provider, "google") == 0:
		// reference
		// https://developers.google.com/identity/protocols/oauth2/web-server?hl=ko#httprest_2
		// https://developers.google.com/identity/protocols/oauth2/scopes?hl=ko
		// REFRESH TOKEN - https://hyeonic.github.io/woowacourse/dallog/google-refresh-token.html#%E1%84%8B%E1%85%A5%E1%86%B7%E1%84%80%E1%85%A7%E1%86%A8%E1%84%92%E1%85%A1%E1%86%AB-google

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
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> GetProvider()", bcnmafiacommon.E001400001, bcnmafiacommon.E001400001Caus, bcnmafiacommon.E001400001Msg, err)
		}
		// get google.Provider
		p := provider.(*google.Provider)

		// get google user info
		response, err = p.Client().Get(bcnmafiamem.GoogleEndpointProfile + "?access_token=" + url.QueryEscape(pSocCertCd))
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}
		defer func(Body io.ReadCloser) {
			err = Body.Close()
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
				return
			}
		}(response.Body)

		// check response code
		if response.StatusCode != http.StatusOK {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> response.StatusCode", fmt.Errorf("%s responded with a %d trying to fetch user information", "google", response.StatusCode))
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> response.StatusCode", bcnmafiacommon.E001400008, bcnmafiacommon.E001400008Caus, bcnmafiacommon.E001400008Msg, errReqInfo)
		}

		// read response body
		responseBytes, err = io.ReadAll(response.Body)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> io.ReadAll(response.Body) response.Body : ", response.Body)
			utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr() --> io.ReadAll(response.Body) response.Body : ", response.Body)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> io.ReadAll(response.Body)", err)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> io.ReadAll(response.Body)", bcnmafiacommon.E001400009, bcnmafiacommon.E001400009Caus, bcnmafiacommon.E001400009Msg, err)
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "googleUser responseBytes", responseBytes)

		// Unmarshal google user to response body
		if err = json.Unmarshal(responseBytes, &u); err != nil {
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> json.Unmarshal(responseBytes, &u)", bcnmafiacommon.E001400010, bcnmafiacommon.E001400010Caus, bcnmafiacommon.E001400010Msg, err)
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
		if err = json.Unmarshal(responseBytes, &usr.RawData); err != nil {
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> json.Unmarshal(responseBytes, &usr.RawData)", bcnmafiacommon.E001400010, bcnmafiacommon.E001400010Caus, bcnmafiacommon.E001400010Msg, err)
		}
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
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> GetProvider()", bcnmafiacommon.E001400001, bcnmafiacommon.E001400001Caus, bcnmafiacommon.E001400001Msg, err)
		}
		// get kakao.Provider
		p := provider.(*kakao.Provider)

		// get kakao user info
		req, err = http.NewRequest("GET", bcnmafiamem.KakaoEndpointUser, nil)
		if err != nil {
			utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> http.NewRequest(\"GET\",) endpoint : ", bcnmafiamem.KakaoEndpointUser)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> bcnmafiamem.KakaoEndpointUser", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}
		req.Header.Add("Authorization", "Bearer "+pSocCertCd)
		c = p.Client()
		response, err = c.Do(req)
		if err != nil {
			utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> kakao c.Do(req) response : ", response)
			if response != nil {
				err = response.Body.Close()
				if err != nil {
					return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> c.Do(req)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
				}
			}
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> c.Do(req)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}

		// check response code
		if response.StatusCode != http.StatusOK {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> response.StatusCode", fmt.Errorf("%s responded with a %d trying to fetch user information", "kakao", response.StatusCode))
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> response.StatusCode", bcnmafiacommon.E001400008, bcnmafiacommon.E001400008Caus, bcnmafiacommon.E001400008Msg, errReqInfo)
		}

		// read response body
		responseBytes, err = io.ReadAll(response.Body)
		if err != nil {
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> io.ReadAll(response.Body)", bcnmafiacommon.E001400009, bcnmafiacommon.E001400009Caus, bcnmafiacommon.E001400009Msg, err)
		}

		// decode kakao user to response body
		if err = json.NewDecoder(bytes.NewReader(responseBytes)).Decode(&u); err != nil {
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> json.NewDecoder", bcnmafiacommon.E001400010, bcnmafiacommon.E001400010Caus, bcnmafiacommon.E001400010Msg, err)
		}

		id := strconv.Itoa(u.ID)

		usr.NickName = u.Properties.Nickname
		usr.AvatarURL = u.Properties.ProfileImage
		usr.UserID = id
		usr.Email = u.KakaoAccount.Email
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GetSocFetchUsr --> usr.UserID", usr.UserID)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GetSocFetchUsr --> usr.Email", usr.Email)

	return enc
}

// getMmbInfoAndSocialGearInfo 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Summary : pMmbRegId로 조회
// @Description : 회원등록아이디로 회원정보 및 소셜연동정보 조회
func getMmbInfoAndSocialGearInfo(db *gorm.DB, err error, pMmbRegId string, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo) (enc *utility.ErrNCode) {
	// 등록된 사용자 정보 조회
	err = db.Model(&pMmbInfo).Where("mmb_reg_id = ?", pMmbRegId).
		Limit(1).Find(&pMmbInfo).Error
	if err != nil {
		return enc.NewTxSuccess(pMmbInfo, "getMmbInfoAndSocialGearInfo() --> pMmbInfo", bcnmafiacommon.E000400001, bcnmafiacommon.E000400001Caus, bcnmafiacommon.E000400001Msg, err)
	}
	if len(pMmbInfo.MmbRegId) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "getMmbInfoAndSocialGearInfo() --> pMmbInfo", bcnmafiacommon.E000400001, bcnmafiacommon.E000400001Caus, bcnmafiacommon.E000400001Msg, nil)
	}
	// 등록된 사용자의 소셜연동정보 조회
	err = db.Model(&pMsgi).Where("mmb_reg_id = ?", pMmbRegId).
		Limit(1).Find(&pMsgi).Error
	if err != nil {
		return enc.NewTxSuccess(pMmbInfo, "getMmbInfoAndSocialGearInfo() --> pMsgi", bcnmafiacommon.E000400002, bcnmafiacommon.E000400002Caus, bcnmafiacommon.E000400002Msg, err)
	}
	if len(pMsgi.MmbRegId) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "getMmbInfoAndSocialGearInfo() --> pMsgi", bcnmafiacommon.E000400002, bcnmafiacommon.E000400002Caus, bcnmafiacommon.E000400002Msg, nil)
	}
	return enc
}

// getMmbInfoNSocial
// @Summary : 공급자와 소셜키(소셜아이디)로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Description : 탈퇴된 회원은 가장 마지막으로 탈퇴한 회원을 조회함.
func getMmbInfoNSocial(db *gorm.DB, pSocUserID string, pProvider string, pMmbInfo *dbmlmafiamem.MmbInfo,
	pMsgi *dbmlmafiamem.MmbSocGearInfo, pMmbInfoNSocial *bmlmafiamem.MmbInfoNSocial, pBmlMmbInfo bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {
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
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "getMmbInfoNSocial --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
		return enc.NewTxSuccess(pBmlMmbInfo, "getMmbInfoNSocial() --> count(pMmbInfoNSocial)", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
	}

	// db 인스언스 재사용을 위한 신규 세션 생성
	crdValid = crdValid.Session(&gorm.Session{})
	// 탈퇴한 회원이 신규 가입시 탈퇴했던 계정을 유지한 채로 새로 회원등록이 되므로 한 소셜정보로 탈퇴한 계정으로 인해 여러 계정이 있을 수 있으므로 탈퇴한 계정은 제거시킴
	// 계정이 1개만 존재하는 경우 탈퇴계정을 확인하여야 하기 때문에 조회된 계정 개수를 확인해야만 함
	if cnt > 0 {
		// 탈퇴된 회원을 제외하고 조회 - 회원이 조회되지 않을 수 있기 때문에 가상으로 조회
		err = crdValid.Where(`mmb_st_cd != ?`, bcnmafiamem.Memberstatewithddt).Count(&cnt).Error
		if err != nil {
			utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "getMmbInfoNSocial --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
			return enc.NewTxSuccess(pBmlMmbInfo, "getMmbInfoNSocial() --> count(pMmbInfoNSocial)", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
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
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "getMmbInfoNSocial --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
		return enc.NewTxSuccess(pBmlMmbInfo, "getMmbInfoNSocial() --> pMmbInfoNSocial", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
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

	utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "getMmbInfoNSocial > pMmbInfo %+v", *pMmbInfo)
	utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "getMmbInfoNSocial > pMsgi %+v", *pMsgi)

	return enc
}

// deleteAndMakeAppSessionToken 앱세션정보를 레디스에서 삭제 후 재등록
// @Summary :
// @Description : 앱세션토큰을 갱신하고 갱신한 앱세션토큰을 반환
func deleteAndMakeAppSessionToken(db *gorm.DB, pTokenKey string, rClient *utility.RedisClient, err error, pTknType string,
	pTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo, pBmlMmbInfo bmlmafiamem.MmbInfo) (encToken string, enc *utility.ErrNCode) {
	// [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// 해당 키가 없더라도 무관할 것으로 생각됨. 있다면 삭제하고 없다고 해도 오류를 클라이언트까지 응답을 반환하지 않아도 됨.
	err = rClient.DelKey(pTokenKey)
	if err != nil {
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "deleteAndMakeAppSessionToken --> DelKey() pTokenKey", pTokenKey)
		return encToken, enc.NewTxSuccess(pBmlMmbInfo, "deleteAndMakeAppSessionToken --> Error to delete redis appToken", bcnmafiacommon.E000400004, bcnmafiacommon.E000400004Caus, bcnmafiacommon.E000400004Msg, err)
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
		TokenCphoneNo:     pTokenInfo.TokenCphoneNo,
		TokenTimeStamp:    pTokenInfo.TokenTimeStamp,
		TokenTimeGap:      pTokenInfo.TokenTimeGap,
	}

	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	token, encToken, sessHr, success, errCd, errMsg := utility.MakeToken(
		db,
		newWebAppTokenInfo.TokenType,
		newWebAppTokenInfo.TokenCntnDvCd,
		newWebAppTokenInfo.TokenMmbSocCertCd,
		newWebAppTokenInfo.TokenMmbNo,
		newWebAppTokenInfo.TokenMmbRegID,
		newWebAppTokenInfo.TokenMmbCntnIP,
		newWebAppTokenInfo.TokenUDID,
		newWebAppTokenInfo.TokenMbleOsCd,
		newWebAppTokenInfo.TokenCphoneNo,
	)
	if success != true {
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, `newWebAppTokenInfo TokenType=%s TokenCntnDvCd=%s TokenMmbSocCertCd=%s TokenMmbSocCertCd=%s TokenMmbNo=%s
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
			newWebAppTokenInfo.TokenCphoneNo,
			newWebAppTokenInfo.TokenTimeStamp,
			newWebAppTokenInfo.TokenTimeGap,
		)
		return encToken, enc.NewTxSuccess(pBmlMmbInfo, "deleteAndMakeAppSessionToken --> Error MakeToken", errCd, "", errMsg, errors.New("신규 토큰생성 실패"))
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
		CurCntnHr:       sessHr,
	}
	err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
	if err != nil {
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "deleteAndMakeAppSessionToken --> SetKey() newRedisTokenInfo", newRedisTokenInfo)
		return encToken, enc.NewTxSuccess(pBmlMmbInfo, "deleteAndMakeAppSessionToken --> SetKey() newRedisTokenInfo", bcnmafiacommon.E000400005, bcnmafiacommon.E000400005Caus, bcnmafiacommon.E000400005Msg, err)
	}

	return encToken, enc
}

// saveMmbLgnHist 회원가입/로그인시 로그인 히스토리 저장
// @Summary :
// @Description : 앱세션토큰을 갱신하고 갱신한 앱세션토큰을 반환
func saveMmbLgnHist(tx *gorm.DB, err error, pTokenInfo bmlmafiacommon.WebAppTokenInfo, pSrvrTime time.Time, pMmbInfo *dbmlmafiamem.MmbInfo,
	pMsgi *dbmlmafiamem.MmbSocGearInfo, pBmlMmbInfo bmlmafiamem.MmbInfo, pLgnStCd bcnmafiamem.LgnStCd) (enc *utility.ErrNCode) {
	// 로그인 이력 갱신 - 성공이든 실패든 모두 기록
	mmbLgnHist := dbmlmafiamem.MmbLgnHist{
		MmbRegId:     pMmbInfo.MmbRegId,
		LgnDtm:       pSrvrTime,
		MmbSocCertCd: pMsgi.MmbSocCertCd,
		LgnStCd:      string(pLgnStCd),
		LgnIp:        pTokenInfo.TokenMmbCntnIP,
		LgnDvCd:      cntnToLgnDvCd[pTokenInfo.TokenCntnDvCd],
	}
	utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "saveMmbLgnHist --> mmbLgnHist", mmbLgnHist)
	switch {
	case len(mmbLgnHist.MmbRegId) < 1:
		return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHist", bcnmafiacommon.E000500007, bcnmafiacommon.E000500007Caus, bcnmafiacommon.E000500007Msg, nil)
	case len(mmbLgnHist.MmbSocCertCd) < 1:
		return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHist", bcnmafiacommon.E000500008, bcnmafiacommon.E000500008Caus, bcnmafiacommon.E000500008Msg, nil)
	case len(mmbLgnHist.LgnStCd) < 1:
		return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHist", bcnmafiacommon.E000500009, bcnmafiacommon.E000500009Caus, bcnmafiacommon.E000500009Msg, nil)
	case len(mmbLgnHist.LgnIp) < 1:
		//utility.Logger.Warn().Msg(bcnmafiacommon.E000500010Caus + ", 로그인 히스토리 저장시 접속 IP가 누락되었습니다. 회원등록아이디[" + pMmbInfo.MmbRegId + "]")
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "saveMmbLgnHist --> mmbLgnHist.LgnIp", bcnmafiacommon.E000500010Caus+", 로그인 히스토리 저장시 접속 IP가 누락되었습니다. 회원등록아이디["+pMmbInfo.MmbRegId+"]")
		// 세션토큰 생성시 IP가 옵션으로 변경됨에 따라서 IP가 없어도 정상수행 되도록 수정
		//return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHist", bcnmafiacommon.E000500010, bcnmafiacommon.E000500010Caus, bcnmafiacommon.E000500010Msg, nil)
	}
	tx1 := tx.Model(&mmbLgnHist).Create(&mmbLgnHist)
	err = tx1.Error
	if err != nil {
		return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHist --> mmbLgnHist", bcnmafiacommon.E000500011, bcnmafiacommon.E000500011Caus, bcnmafiacommon.E000500011Msg, err)
	}
	if tx1.RowsAffected < 1 {
		return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHist --> mmbLgnHist", bcnmafiacommon.E000500012, bcnmafiacommon.E000500012Caus, bcnmafiacommon.E000500012Msg, nil)
	}
	return enc
}

// checkSignUpStep 회원의 가입상태코드로 가입단계를 체크
// @Summary : 가입상태코드가 원하는 단계와 일치하는지를 확인. 일치할 경우 enc = nil
// @Description :
func checkSignUpStep(db *gorm.DB, pMmbStCd string, pTargetStep string, pWithdrawalDt time.Time, pMmbInfo bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "checkSignUpStep --> pMmbStCd", pMmbStCd, "pTargetStep", pTargetStep, "pWithdrawalDt", pWithdrawalDt)

	switch pMmbStCd {
	case bcnmafiamem.Memberstatestop: // 회원상태정지
		return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400012, bcnmafiacommon.E000400012Caus, bcnmafiacommon.E000400012Msg, nil)
	case bcnmafiamem.Memberstatewithddt: // 회원상태탈퇴
		// 탈퇴 후 7일 경과되지 않은 회원의 경우에만 안내
		if !nowIsAfterDays(db, pWithdrawalDt, 7) {
			return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400013, bcnmafiacommon.E000400013Caus,
				bcnmafiacommon.E000400013Msg, errors.New("탈퇴일 : "+pWithdrawalDt.String()+", "+getKoreanDateString(pWithdrawalDt)))
		}
		return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400035, bcnmafiacommon.E000400035Caus, bcnmafiacommon.E000400035Msg, nil)
	case bcnmafiamem.Memberstateinatvt: // 회원상태휴면
		return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400014, bcnmafiacommon.E000400014Caus, bcnmafiacommon.E000400014Msg, nil)
	default:
		if strings.Compare(pMmbStCd, pTargetStep) != 0 {
			switch pMmbStCd {
			case bcnmafiamem.Nothing: // 미가입
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400054, bcnmafiacommon.E000400054Caus, bcnmafiacommon.E000400054Msg, nil)
			case bcnmafiamem.Socialcertfccompl: // 소셜인증완료
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400015, bcnmafiacommon.E000400015Caus, bcnmafiacommon.E000400015Msg, nil)
			case bcnmafiamem.Smscompl: // OTP인증완료
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400017, bcnmafiacommon.E000400017Caus, bcnmafiacommon.E000400017Msg, nil)
			case bcnmafiamem.Concernsphereregcompl: // 관심분야등록완료
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400016, bcnmafiacommon.E000400016Caus, bcnmafiacommon.E000400016Msg, nil)
			case bcnmafiamem.Nicknameregcompl: // 닉네임등록완료
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400043, bcnmafiacommon.E000400043Caus, bcnmafiacommon.E000400043Msg, nil)
			case bcnmafiamem.Pinnumbersettupcompl: // 핀번호설정완료(회원등록완료)
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Caus, bcnmafiacommon.E000400045Msg, nil)
			}
		}
	}
	return enc
}

// checkStepAndGetMmbInfoAndGetSocialGearInfo 회원정보와 소셜연동정보를 조회하여 가입 단계를 체크
// @Summary : 회원상태코드를 확인하여 프로세스에 맞는 단계가 맞는지 확인.
// @Description : pConditionStep이 회원상태코드와 동일하다면 오류 메시지가 없음.
func checkStepAndGetMmbInfoAndGetSocialGearInfo(db *gorm.DB, err error, mmbRegId string, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo,
	pTargetStepStCd string, pBmlMmbInfo bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {
	utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "checkStepAndGetMmbInfoAndGetSocialGearInfo --> pTargetStepStCd", pTargetStepStCd)
	// 회원정보와 소셜연동정보를 조회
	enc = getMmbInfoAndSocialGearInfo(db, err, mmbRegId, pMmbInfo, pMsgi)
	if enc != nil {
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "checkStepAndGetMmbInfoAndGetSocialGearInfo --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return enc
	}
	// 가입 단계를 체크
	enc = checkSignUpStep(db, pMmbInfo.MmbStCd, pTargetStepStCd, pMmbInfo.Wtddt.Time, pBmlMmbInfo)
	return enc
}

// nowIsAfterDays 현재 시간이 targetT 시간보다 rangeDt 날짜만큼 이후인지 확인
// @Summary :
// @Description :
func nowIsAfterDays(db *gorm.DB, targetT time.Time, pDuration int) bool {
	destDt := targetT.AddDate(0, 0, +pDuration)
	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	return srvrTime.After(destDt)
}

// MmbStplList MEM-01-001 회원 약관 목록 조회
// @Summary :
// @Description :
func MmbStplList(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo) (bmlmafiamem.MmbStplListReply, bool, string, string) {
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
		enc = enc.NewTxSuccess(pMmbInfo, "MmbStplList --> Find(&dbmlStplInfos, &dbmlStplInfos)", bcnmafiacommon.E000400047, bcnmafiacommon.E000400047Caus, bcnmafiacommon.E000400047Msg, err)
		return reply, false, enc.Code(), err.Error()
	}

	reply.StplList = membersTips

	if len(reply.StplList) < 1 || reply.StplList == nil {
		reply.StplList = make([]bmlmafiamem.MmbStp, 0)
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "MmbStplList > reply %+v", reply)

	return reply, true, "", ""
}

// SocCert MEM-02-001 소셜 인증 요청
// @Summary : 클라이언트에서 소셜공급자와 연동하여 엑세스토큰을 받고, 백앤드로 엑세스토큰을 던져 소셜공급자로부터 사용자를 조회한 후 회원가입
// @Description : 카카오, 구글은 엑세스토큰으로 사용자 조회를 하고, 애플은 인증코드로 id토큰을 받아서 디코딩하여 사용자정보를 획득함. 이 때 사용자의 소셜 유니크아이디를 DB에 저장 후 다른 서비스에서 소셜관련 연동시 키로 사용되어짐.
func SocCert(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.SocCertReq) (
	bmlmafiamem.SocCertReply, dbmlmafiamem.MmbInfo, bool, string, string) {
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

		rClient    utility.RedisClient
		enc        *utility.ErrNCode
		err, txErr error

		user User
	)

	// 동의항목 확인 - 필수
	if len(pRequest.AgrmStplList) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E000400006, bcnmafiacommon.E000400006Caus, bcnmafiacommon.E000400006Msg, nil)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	// 가입단계에서의 토큰은 b토큰 - 회원가입이 완전히 끝나는 핀번호 저장이 완료되어야만 p토큰으로 발행함.
	tokenType = bcnmafiamem.TokenTypeB

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "서버 시간", srvrTime)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	// 소셜인증
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, pMmbInfo)
	if enc != nil {
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	// 소셜키(소셜아이디)로 회원을 조회
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> getMmbInfoNSocial()", enc.Error())
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 이미 회원인 경우
	if len(mmbInfo.MmbRegId) > 0 {
		// 소셜인증요청시에는 가입상태코드가 비어 있어야 가입이 가능하므로 타겟단계는 nothing
		enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.Nothing, mmbInfo.Wtddt.Time, pMmbInfo)
		// 이미 회원이기 때문에 무조건 enc는 nil일 수 엇음
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> checkSignUpStep()", enc.Code(), enc.Msg())

			// 회원의 상태에 따른 처리
			switch mmbInfo.MmbStCd {
			case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
				return reply, mmbInfo, false, enc.Code(), enc.Msg()
			case bcnmafiamem.Memberstatewithddt:
				if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
					// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
				} else {
					// E000400013 탈퇴 후 7일 경과되지 않은 회원
					return reply, mmbInfo, false, enc.Code(), enc.Msg()
				}
			case bcnmafiamem.Socialcertfccompl, bcnmafiamem.Smscompl, bcnmafiamem.Concernsphereregcompl, bcnmafiamem.Nicknameregcompl:
				// 상태코드 메시지
				err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
					Limit(1).Find(&comCdInfo).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
					enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
					return reply, mmbInfo, false, enc.Code(), enc.Msg()
				}

				// -------------3-8. [Redis] 기존 앱세션토큰 삭제
				// -------------3-9. [Redis] 앱세션토큰 저장
				sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
				if enc != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionToken()", enc.Error())
					return reply, mmbInfo, false, enc.Code(), enc.Msg()
				}

				reply.SessTkn = sessTkn
				reply.MmbStCd = mmbInfo.MmbStCd
				reply.MmbNtryStMsg = comCdInfo.RefnValue1

				return reply, mmbInfo, true, "", ""
			case bcnmafiamem.Pinnumbersettupcompl:
				// 회원가입이 완료된 경우 로그인을 안내해야 함.
				enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> checkSignUpStep()", bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Caus, bcnmafiacommon.E000400045Msg, nil)
				return reply, mmbInfo, false, enc.Code(), enc.Msg()
			default:
				// 이 경우는 있을 수 없으므로 오류 처리
				// bcnmafiamem.Nothing 포함
				enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> checkSignUpStep()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, errors.New(enc.Code()))
				return reply, mmbInfo, false, enc.Code(), enc.Msg()
			}
		}
	}

	// -------------3-6. 회원 등록절차
	// -------------3-6-1. [DB] 회원등록 - 회원 정보 저장(*회원등록ID, *회원상태코드 :  MB00500001, *회원번호, 한글성명, 생년월일, 성별코드, 이메일)
	// 회원정보
	mmbInfo.InitMmbInfo()
	mmbInfo.MmbRegId = utility.MakeBizID("M", 5)
	mmbInfo.MmbNtryTypCd = cntnToMmbNtryDvCd[pWebAppTokenInfo.TokenCntnDvCd]
	mmbInfo.MmbStCd = bcnmafiamem.Socialcertfccompl // 소셜인증완료
	mmbInfo.MmbNo = utility.MakeBizNumber("M", 19)
	mmbInfo.Nick = user.NickName
	mmbInfo.KornNm = user.Name
	mmbInfo.Eml = user.Email
	mmbInfo.MmbGrdCd = bcnmafiamem.MmbGrdCommon
	mmbInfo.ActInfoRlseYn = bcnmafiacart.FlagY
	mmbInfo.SysNotiNotcYn = bcnmafiacart.FlagY
	mmbInfo.GoglOtimpRegYn = bcnmafiacart.FlagN
	mmbInfo.StkNotcYn = bcnmafiacart.FlagY
	mmbInfo.Ntrydt = srvrTime

	crdValid = tx.Create(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400018, bcnmafiacommon.E000400018Caus, bcnmafiacommon.E000400018Msg, err)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400019, bcnmafiacommon.E000400019Caus, bcnmafiacommon.E000400019Msg, nil)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-6-2. [DB] 회원소셜정보등록 - 회원 소셜 연동 정보 저장(회원등록ID, 회원소셜인증코드 : MB00400001, 소셜연동키)
	// 회원소셜연동정보
	msgi.InitMmbSocGearInfo()
	msgi.MmbRegId = mmbInfo.MmbRegId
	msgi.MmbSocCertCd = providerLoginDvCd[user.Provider]
	msgi.SocGearKy = user.UserID // 소셜연동키 = 소셜사용자아이디
	msgi.Regdt = srvrTime

	crdValid = tx.Create(&msgi)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&msgi) msgi", msgi)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400020, bcnmafiacommon.E000400020Caus, bcnmafiacommon.E000400020Msg, err)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400021, bcnmafiacommon.E000400021Caus, bcnmafiacommon.E000400021Msg, nil)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 약관 목록 조회
	err = tx.Model(&stpls).Scan(&stpls).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "MmbStplList --> Find(&dbmlStplInfos, &dbmlStplInfos)", bcnmafiacommon.E000400047, bcnmafiacommon.E000400047Caus, bcnmafiacommon.E000400047Msg, err)
		return reply, mmbInfo, false, enc.Code(), err.Error()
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
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Compare(stpls[i].StplRegId, v.StplNo)", bcnmafiacommon.E000400009, bcnmafiacommon.E000400009Caus, bcnmafiacommon.E000400009Msg, nil)
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		}
		mmbStplAgrm.AgrmYn = bcnmafiacart.FlagY
		mmbStplAgrm.AgrmDtm = srvrTime
		mmbStplAgrms = append(mmbStplAgrms, mmbStplAgrm)
	}

	crdValid = tx.Create(&mmbStplAgrms)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbStplAgrms) mmbStplAgrms", mmbStplAgrms)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400007, bcnmafiacommon.E000400007Caus, bcnmafiacommon.E000400007Msg, err)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400008, bcnmafiacommon.E000400008Caus, bcnmafiacommon.E000400008Msg, nil)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)
	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400052, bcnmafiacommon.E000400052Caus, bcnmafiacommon.E000400052Msg, err)
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, nil)
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보. 회원의 디바이스 상태코드를 사용중으로 변경
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400023, bcnmafiacommon.E000400023Caus, bcnmafiacommon.E000400023Msg, err)
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400024, bcnmafiacommon.E000400024Caus, bcnmafiacommon.E000400024Msg, nil)
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> 3")
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionToken", sessTkn)

	// -------------3-5-3. 기타 상태 메시지 반환
	err = tx.Model(&comCdInfo).
		Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Find(&comCdInfo) mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

	return reply, mmbInfo, true, "", ""
}

// CncrnSphrSave MEM-04-001 관심분야 저장 요청
// @Summary :
// @Description :
func CncrnSphrSave(pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.CncrnSphrSaveReq) (bmlmafiamem.CncrnSphrSaveReply, bool, string, string) {

	var (
		enc        *utility.ErrNCode
		err, txErr error
		tx         *gorm.DB
		crdValid   *gorm.DB
		srvrTime   time.Time

		reply bmlmafiamem.CncrnSphrSaveReply

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo

		comCds []string
	)

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Socialcertfccompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CncrnSphrSave --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 관심분야 코드 검사
	comCdInfo.ComCdGrpCd = bcnmafiamem.CdGrpIdConcernsphere
	crdValid = db.Select(`com_cd`).Model(&comCdInfo).Scan(&comCds)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Find(comCdInfos)", bcnmafiacommon.E000400049, bcnmafiacommon.E000400049Caus, bcnmafiacommon.E000400049Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 || len(comCds) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Find(comCdInfos)", bcnmafiacommon.E000400050, bcnmafiacommon.E000400050Caus, bcnmafiacommon.E000400050Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 대상회원의 관심분야공통코드목록을 모두를 다시 생성
	for _, v := range pRequest.CncrnSphrCds {
		// 관심분야코드 검사
		if !utility.ContainsStringInSlice(comCds, v.CncrnSphrCd) {
			enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> ContainsStringInSlice", bcnmafiacommon.E000400051, bcnmafiacommon.E000400051Caus, bcnmafiacommon.E000400051Msg, errors.New("v.CncrnSphrCd : "+v.CncrnSphrCd))
			return reply, false, enc.Code(), enc.Msg()
		}

		crdValid = tx.Create(dbmlmafiamem.MmbCncrnSphr{
			MmbRegId:    mmbInfo.MmbRegId,
			CncrnSphrCd: v.CncrnSphrCd,
			Regdt:       srvrTime,
		})
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CncrnSphrSave --> Create(dbmlmafiamem.MmbCncrnSphr{}) mmbInfo.MmbRegId", mmbInfo.MmbRegId, "v.CncrnSphrCd", v.CncrnSphrCd)
			enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Create(dbmlmafiamem.MmbCncrnSphr{})", bcnmafiacommon.E000400026, bcnmafiacommon.E000400026Caus, bcnmafiacommon.E000400026Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Create(dbmlmafiamem.MmbCncrnSphr{})", bcnmafiacommon.E000400027, bcnmafiacommon.E000400027Caus, bcnmafiacommon.E000400027Msg, nil)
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CncrnSphrSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// NickSave MEM-04-002 닉네임 저장 요청
// @Summary :
// @Description :
func NickSave(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiamem.NickSaveReq) (bmlmafiamem.NickSaveReply, bool, string, string) {

	var (
		enc           *utility.ErrNCode
		err, txErr    error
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
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Concernsphereregcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 닉네임 길이 검사
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> utf8.RuneCountInString(pRequest.Nick)", utf8.RuneCountInString(pRequest.Nick), len(pRequest.Nick), pRequest.Nick)
	if utf8.RuneCountInString(pRequest.Nick) > nickRuneSizeMax {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> utf8.RuneCountInString(pRequest.Nick)", utf8.RuneCountInString(pRequest.Nick), pRequest.Nick)
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> utf8.RuneCountInString(pRequest.Nick)", bcnmafiacommon.E000400055, bcnmafiacommon.E000400055Caus, bcnmafiacommon.E000400055Msg+" "+failedStrings, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 상태메시지 길이 검사
	if utf8.RuneCountInString(pRequest.StMsg) > stMsgRuneSizeMax {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> utf8.RuneCountInString(pRequest.StMsg)", utf8.RuneCountInString(pRequest.StMsg), pRequest.StMsg)
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> utf8.RuneCountInString(pRequest.StMsg)", bcnmafiacommon.E000400056, bcnmafiacommon.E000400056Caus, bcnmafiacommon.E000400056Msg+" "+failedStrings, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 닉네임 유효성 검사
	yn, failedStrings = utility.MatchRegexString(allowNickRegexExp, pRequest.Nick)
	if !yn {
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> utility.NotAllowContainsString", bcnmafiacommon.E000400053, bcnmafiacommon.E000400053Caus, bcnmafiacommon.E000400053Msg, errors.New("불허문자열 : "+failedStrings))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 닉네임 중복 확인
	mmbInfoForNick.Nick = pRequest.Nick
	// 이미 닉네임이 소셜에서 조회된 것으로 들어가 있을 수 있고, 또한 그와 동일한 닉네임을 사용자가 입력했을 수 있으므로 자신의 닉네임은 제외하고 조회함.
	crdValid = db.Where(`mmb_reg_id != ?`, mmbInfo.MmbRegId).Find(&mmbInfoForNick, &mmbInfoForNick)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Select(nick)", bcnmafiacommon.E000400036, bcnmafiacommon.E000400036Caus, bcnmafiacommon.E000400036Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected > 0 {
		// 이미 있는 닉네임
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Select(nick)", bcnmafiacommon.E000400048, bcnmafiacommon.E000400048Caus, bcnmafiacommon.E000400048Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	mmbInfo.Nick = pRequest.Nick
	mmbInfo.StMsg = pRequest.StMsg
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> mmbInfo.StMsg", mmbInfo.StMsg)
	// 회원상태 변경
	mmbInfo.MmbStCd = bcnmafiamem.Nicknameregcompl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400030, bcnmafiacommon.E000400030Caus, bcnmafiacommon.E000400030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400031, bcnmafiacommon.E000400031Caus, bcnmafiacommon.E000400031Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// Pin_NoSave MEM-04-003 핀번호 저장 요청
// @Summary :
// @Description :
func Pin_NoSave(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.Pin_NoSaveReq) (bmlmafiamem.Pin_NoSaveReply, bool, string, string, bmlmafiamem.MmbInfo) {

	var (
		enc        *utility.ErrNCode
		err, txErr error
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

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> ParseInt(Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg(), pMmbInfo
	}

	if _, err = strconv.ParseInt(pRequest.CnfmPin_No, 10, 64); err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> CParseInt(nfmPin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg(), pMmbInfo
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.Pin_No, pRequest.CnfmPin_No) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> Compare pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave Compare", bcnmafiacommon.E000400071, bcnmafiacommon.E000400071Caus, bcnmafiacommon.E000400071Msg, err)
		return reply, false, enc.Code(), enc.Msg(), pMmbInfo
	}

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Smscompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg(), pMmbInfo
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg(), pMmbInfo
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg(), pMmbInfo
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg(), pMmbInfo
	}
	crdValid = nil

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 핀번호 저장 후 다시 로그인화면으로 넘어가기 때문에 로그인 이력 저장하지 않음
	// -------------5. 로그인 이력 저장
	//enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi)
	//if enc != nil {
	//	tx.Rollback()
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> saveMmbLgnHist", enc.Error(), "pWebAppTokenInfo", pWebAppTokenInfo)
	//	return reply, false, enc.Code(), enc.Msg()
	//}

	// -------------6. 앱세션토큰 삭제
	// -------------6-1. 앱세션토큰 갱신 및 저장
	sessTkn, enc = deleteAndMakeAppSessionToken(tx, pTokenKey, &rClient, err, bcnmafiamem.TokenTypeP, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg(), pMmbInfo
	}

	reply = bmlmafiamem.Pin_NoSaveReply{
		SessTkn: sessTkn,
		MmbNo:   mmbInfo.MmbNo,
	}

	return reply, true, "", "", pMmbInfo
}

// GoglOtimpKyInq MEM-04-004 Google OTP 키 조회
// @Summary :
// @Description : QR 코드 생성 후 반환
func GoglOtimpKyInq(pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB) (bmlmafiamem.GoglOtimpKyInqReply, bool, string, string) {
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

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Nicknameregcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpKyInq --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 3. OTP 키 생성
	key, err = totp.Generate(totp.GenerateOpts{
		Issuer:      bcnmafiamem.MafiaDomain,
		AccountName: mmbInfo.Eml,
		Algorithm:   otp.AlgorithmSHA512,
	})
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpKyInq --> totp.Generate() mmbInfo.Eml", mmbInfo.Eml)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpKyInq --> totp.Generate()", bcnmafiacommon.E000400041, bcnmafiacommon.E000400041Caus, bcnmafiacommon.E000400041Msg, err)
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpKyInq --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpKyInq --> Updates(&mmbInfo)", bcnmafiacommon.E000400039, bcnmafiacommon.E000400039Caus, bcnmafiacommon.E000400039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpKyInq --> Updates(&mmbInfo)", bcnmafiacommon.E000400040, bcnmafiacommon.E000400040Caus, bcnmafiacommon.E000400040Msg, nil)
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
func GoglOtimpCert(pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.GoglOtimpCertReq) (bmlmafiamem.GoglOtimpCertReply, bool, string, string) {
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
	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Nicknameregcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpKyInq --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.ChgGoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpCert --> totp.Validate() mmbInfo.GoglOtimpKy", mmbInfo.ChgGoglOtimpKy)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OTP Invalid passcode!")
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpCert --> totp.Validate()", bcnmafiacommon.E000400042, bcnmafiacommon.E000400042Caus, bcnmafiacommon.E000400042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// OTP 키 조회시 임시컬럼에 저장 후 인증완료되면 본래의 컬럼에 복제
	mmbInfo.GoglOtimpKy = mmbInfo.ChgGoglOtimpKy
	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = bcnmafiamem.Smscompl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpCert --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// sendSmsForJoin 마피아 회원가입시의 sms 발송
// Param
// cphoneNo string 수신자 폰번호
// authKey string SMS 발송서버에서 발급받은 인증키
// authNumStr string SMS 인증번호
func sendSmsForJoin(pMmbInfo bmlmafiamem.MmbInfo, cphoneNo string, authKey string, authNumStr string) (enc *utility.ErrNCode) {
	var (
		smsReq     bmlmafiamem.SmsReq
		smsRes     bmlmafiamem.SmsRes
		smsErrMsgs bmlmafiamem.SmsErrMsgs
		data       url.Values
		request    *http.Request
		res        *http.Response
		dump, body []byte

		err error
	)

	// SMS 요청정보 구성
	smsReq = bmlmafiamem.SmsReq{
		From:    bcnmafiamem.SmsSendCPoNo,
		To:      bcnmafiamem.SmsSendCPhoCountry + cphoneNo[1:],
		Message: bcnmafiamem.SmsSendMsg + authNumStr,
	}

	// 요청데이터
	data = url.Values{}
	data.Set("from", smsReq.From)
	data.Set("to", smsReq.To)
	data.Set("message", smsReq.Message)

	// 요청생성
	request, err = http.NewRequest(http.MethodPost, authCnfgrn.SmsSimpleInfo.Api, strings.NewReader(data.Encode()))
	if err != nil {
		return enc.NewTxSuccess(pMmbInfo, "CphoneCertNo() --> http.NewRequestWithContext()", bcnmafiacommon.E000400069, bcnmafiacommon.E000400069Caus, bcnmafiacommon.E000400069Msg, err)
	}

	// 요청경로
	client := NewWithURL(authCnfgrn.SmsSimpleInfo.Api)

	// 요청정보
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> request.RequestURI:", request.URL)
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> authCnfgrn.SmsSimpleInfo.Key.App", authCnfgrn.SmsSimpleInfo.Key.App)
	request.Header.Add("Authorization", authKey)
	request.Header.Add("Content-Type", bcnmafiamem.ContentType)

	// 연동 요청
	res, err = client.client.Do(request)
	if err != nil {
		return enc.NewTxSuccess(pMmbInfo, "CphoneCertNo() --> client.Do(request)", bcnmafiacommon.E000400069, bcnmafiacommon.E000400069Caus, bcnmafiacommon.E000400069Msg, err)
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNo() --> client.Do(request)", bcnmafiacommon.E000400069, bcnmafiacommon.E000400069Caus, bcnmafiacommon.E000400069Msg, err)
			return
		}
	}(res.Body)

	// 응답정보
	dump, err = httputil.DumpResponse(res, true)
	if err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> httputil.DumpResponse", err)
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> httputil.DumpResponse RESPONSE:", string(dump))

	// 연동 결과 코드 200이면 정상 처리.
	if res.StatusCode != 200 {
		// 연동 에러
		return enc.NewTxSuccess(pMmbInfo, "CphoneCertNo() --> client.Do(request) res.StatusCode", bcnmafiacommon.E000400067, bcnmafiacommon.E000400067Caus, bcnmafiacommon.E000400067Msg, errors.New(strconv.Itoa(res.StatusCode)))
	}

	body, err = io.ReadAll(res.Body)

	// !!!!!!!!!! 응답의 메시지가 성공여부의 경우에 따라 데이터 타입이 다르게 들어오는 문제가 있어서 성공했을 경우는 구조체에 매핑이 되지 않아 결과메시지는 알 수 없음
	// {"success":true,"code":"0000","messages":{"success":true,"message":""}}
	// {"success":false,"code":"0001","messages":["Authorization Failed!"]}
	// {"success":false,"code":"0002","messages":["The from field is required.","The to field is required.","The message field is required."]}
	// {"success":false,"code":"0004","messages":["laravel-sms-kor::sms.unknown_error 0004"]}
	// 위 사유로 인해 언마샬은 성공일 때 실패하지만 smsRes.Success 는 값이 넣어지므로 smsRes.Success 만 체크하는 방향으로 정상처리 시킴
	err = json.Unmarshal(body, &smsRes)
	if err != nil { // Parse []byte to go struct pointer
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNo --> json.Unmarshal(body, &smsRes)", bcnmafiacommon.E000400068, bcnmafiacommon.E000400068Caus, bcnmafiacommon.E000400068Msg, err)
		// 정상처리 되어야 하기 때문에 위 로그만 출력하고 nil 로 반환
		enc = nil
	}

	// SMS 성공여부 확인
	if !smsRes.Success {
		err = json.Unmarshal(body, &smsErrMsgs)
		if err != nil { // Parse []byte to go struct pointer
			enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNo --> json.Unmarshal(body, &smsRes)", bcnmafiacommon.E000400068, bcnmafiacommon.E000400068Caus, bcnmafiacommon.E000400068Msg, err)
			// 정상처리 되어야 하기 때문에 위 로그만 출력하고 nil 로 반환
			enc = nil
		}
		// 실패 오류
		return enc.NewTxSuccess(pMmbInfo, "CphoneCertNo --> smsRes.Success", bcnmafiacommon.E000400066, bcnmafiacommon.E000400066Caus+" : "+strings.Join(smsErrMsgs.Messages, ", "), bcnmafiacommon.E000400066Msg, errors.New("ERR_CODE["+smsRes.Code+"]"))
	}

	return
}

// CphoneCertNo MEM-04-006	휴대폰SMS 인증번호 요청
// @Summary :
// @Description :
func CphoneCertNo(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.CphoneCertNoReq) (bmlmafiamem.CphoneCertNoReply, bool, string, string) {
	var (
		authHashKeyStr string // 생성되는 인증키 = SHA512 HASH(소셜인증세션토큰->회원등록ID + 휴대폰번호+인증번호)

		err error

		reply bmlmafiamem.CphoneCertNoReply

		mmbInfo    dbmlmafiamem.MmbInfo
		mmbInfoTmp dbmlmafiamem.MmbInfo
		msgi       dbmlmafiamem.MmbSocGearInfo

		crdValid *gorm.DB
		enc      *utility.ErrNCode
	)

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Nicknameregcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CphoneCertNo --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 휴대폰번호 중복 가입 불가
	mmbInfoTmp.CphoneNo = pRequest.CphoneNo
	// 자신의 휴대폰번호를 제외하고 중복 확인 - 물론 최초 가입시 휴대폰이 등록되어 있지 않겠지만....
	crdValid = db.Where(`cphone_no != ?`, mmbInfo.CphoneNo).Find(&mmbInfoTmp, &mmbInfoTmp)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNo --> Find(&mmbInfoTmp, &mmbInfoTmp)", bcnmafiacommon.E000400065, bcnmafiacommon.E000400065Caus, bcnmafiacommon.E000400065Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected > 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNo --> Find(&mmbInfoTmp, &mmbInfoTmp)", bcnmafiacommon.E000400064, bcnmafiacommon.E000400064Caus, bcnmafiacommon.E000400064Msg, errors.New("휴대폰번호의 기 회원등록아이디 : "+mmbInfoTmp.MmbRegId+", nick : "+mmbInfoTmp.Nick))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 인증키 및 인증번호 생성 - 인증번호, 인증키, 인증키의 해시
	authHashKeyStr, enc = sendSMSSimpleCert(db, pTokenKey, mmbInfo.MmbRegId, pRequest.CphoneNo, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.CertReqKy = authHashKeyStr

	return reply, true, "", ""
}

// CphoneCertNoCnfm MEM-04-007	휴대폰SMS 인증번호 확인
// @Summary :
// @Description :
func CphoneCertNoCnfm(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.CphoneCertNoCnfmReq) (bmlmafiamem.CphoneCertNoCnfmReply, bool, string, string) {
	var (
		verifySuc      bool
		authHashKeyStr string // 생성된 인증키 = SHA512 HASH(소셜인증세션토큰->회원등록ID + 휴대폰번호+인증번호)

		sessTkn   string // 반환할 세션 토큰
		tokenType string

		err, txErr   error
		tx, crdValid *gorm.DB
		srvrTime     time.Time

		reply bmlmafiamem.CphoneCertNoCnfmReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
		enc     *utility.ErrNCode
	)

	tokenType = bcnmafiamem.TokenTypeB

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Nicknameregcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CphoneCertNoCnfm --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 인증번호 검증
	verifySuc, enc = verifySMSSimpleCert(srvrTime, pTokenKey, pMmbInfo, pRequest.CphoneNo, pRequest.CertReqKy, pRequest.CertNo)
	if !verifySuc || enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원정보 저장
	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = bcnmafiamem.Smscompl
	// 휴대폰번호
	mmbInfo.CphoneNo = pRequest.CphoneNo
	// SMS 인증일
	mmbInfo.SmsCphoneCertDay = srvrTime
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CphoneCertNoCnfm --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNoCnfm --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNoCnfm --> crdValid.RowsAffected", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	// 핀번호 확인 요청에서 최종 p토큰이 생성됨
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CphoneCertNoCnfm --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 인증키를 삭제하는 시점은 모든 처리가 정상적으로 처리된 후 삭제함. 처리도중 오류발생시 다시 인증하도록 함.
	// 인증키를 삭제할 때 오류가 발생하는 경우 보안상 오류로 처리하여 재인증하도록 유도
	err = rClient.DelKey(authHashKeyStr) //time.Minute*1
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNoCnfm --> DelKey(authHashKeyStr)", bcnmafiacommon.E000400060, bcnmafiacommon.E000400060Caus, bcnmafiacommon.E000400060Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// LgnSocCert MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description :
func LgnSocCert(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.LgnSocCertReq) (bmlmafiamem.LgnSocCertReply, dbmlmafiamem.MmbInfo, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		err, txErr error
		user       User
		tx         *gorm.DB
		crdValid   *gorm.DB
		srvrTime   time.Time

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

	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, pMmbInfo)
	if enc != nil {
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	// 소셜키(소셜아이디)로 회원을 조회
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> getMmbInfoNSocial()", enc.Error())
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> getMmbInfoNSocial()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, errors.New("회원정보 없음"))
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 가입 단계를 체크
	enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> checkSignUpStep", enc.Code(), enc.Msg())

		// 회원의 상태에 따른 처리
		switch mmbInfo.MmbStCd {
		case bcnmafiamem.Nothing:
			// 회원조회는 실패하지 않았는데, 회원상태코드가 없는 경우로 오류임.
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> checkSignUpStep()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatewithddt:
			if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
				// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
				enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> checkSignUpStep()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, err)
			}
			// E000400013 탈퇴 후 7일 경과되지 않은 회원
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Socialcertfccompl, bcnmafiamem.Smscompl, bcnmafiamem.Concernsphereregcompl, bcnmafiamem.Nicknameregcompl:
			// 상태코드 메시지
			err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
				Limit(1).Find(&comCdInfo).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
				return reply, mmbInfo, false, enc.Code(), enc.Msg()
			}

			// -------------3-8. [Redis] 기존 앱세션토큰 삭제
			// -------------3-9. [Redis] 앱세션토큰 저장
			sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
			if enc != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
				return reply, mmbInfo, false, enc.Code(), enc.Msg()
			}

			reply.SessTkn = sessTkn
			reply.MmbStCd = mmbInfo.MmbStCd
			reply.MmbNtryStMsg = comCdInfo.RefnValue1
			return reply, mmbInfo, true, "", ""
		case bcnmafiamem.Pinnumbersettupcompl:
			// 정상회원이면 로그인 진행
		}
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	pWebAppTokenInfo.TokenMmbRegID = mmbInfo.MmbRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500003, bcnmafiacommon.E000500003Caus, bcnmafiacommon.E000500003Msg, err)
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500004, bcnmafiacommon.E000500004Caus, bcnmafiacommon.E000500004Msg, err)
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500005, bcnmafiacommon.E000500005Caus, bcnmafiacommon.E000500005Msg, err)
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500006, bcnmafiacommon.E000500006Caus, bcnmafiacommon.E000500006Msg, nil)
			return reply, mmbInfo, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// -------------3-6. [DB] 로그인 이력 저장
	enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo, bcnmafiamem.LgnStSucceed)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> saveMmbLgnHist", enc.Error())
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	// 핀번호 확인 요청에서 최종 p토큰이 생성됨
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, mmbInfo, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

	return reply, mmbInfo, true, "", ""
}

// LgnPin_NoCnfm MEM-05-002 로그인 핀번호 확인 요청
// @Summary :
// @Description : 앱의 웨이크업 또는 앱전환 후 사용시 핀번호를 확인하는 API 임과 동시에 로그인 후 핀번호를 확인하여야만 정상 p토큰을 발급해주는 API 임.
func LgnPin_NoCnfm(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.LgnPin_NoCnfmReq) (bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string) {
	var (
		enc        *utility.ErrNCode
		err, txErr error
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
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> strconv.ParseInt(pRequest.Pin_No) pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "LgnPin_NoCnfm --> strconv.ParseInt(pRequest.Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if mmbInfo.PinNo != pinHashStr {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> MakeHashForSignup mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "LgnPin_NoCnfm --> MakeHashForSignup", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> Find(&comCdInfo) mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewTxSuccess(pMmbInfo, "LgnPin_NoCnfm --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, bcnmafiamem.TokenTypeP, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply = bmlmafiamem.LgnPin_NoCnfmReply{
		GoglOtimpRegYn: mmbInfo.GoglOtimpRegYn,
		SessTkn:        sessTkn,
		MmbNo:          mmbInfo.MmbNo,
	}
	return reply, true, "", ""
}

// PinNoChgPinCert MEM-17-001 핀 번호 변경 핀 인증
// @Summary :
// @Description : 로그인 상태에서의 호출
func PinNoChgPinCert(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.PinNoChgPinCertReq) (bmlmafiamem.PinNoChgSocCertCertReply, bool, string, string) {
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
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> ParseInt(pRequest.Pin_No) pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgPinCert ParseInt(pRequest.Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> Compare mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgPinCert --> MakeHashForSignup", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoChgSave MEM-17-002 핀번호 변경 저장
// @Summary :
// @Description :
func PinNoChgSave(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.PinNoChgSaveReq) (bmlmafiamem.PinNoChgSaveReply, bool, string, string) {
	var (
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		enc        *utility.ErrNCode
		err, txErr error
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
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.ChgPin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "PinNoChgSave --> ParseInt() pRequest.Pin_No", pRequest.ChgPin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.ChgPin_NoCnfm, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "PinNoChgSave --> ParseInt() pRequest.Pin_No", pRequest.ChgPin_NoCnfm)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.ChgPin_No, pRequest.ChgPin_NoCnfm) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Compare() pRequest.Pin_No", pRequest.ChgPin_No, "pRequest.CnfmPin_No", pRequest.ChgPin_NoCnfm)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Compare()", bcnmafiacommon.E000400071, bcnmafiacommon.E000400071Caus, bcnmafiacommon.E000400071Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.ChgPin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Compare()", bcnmafiacommon.E000400046, bcnmafiacommon.E000400046Caus, bcnmafiacommon.E000400046Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Model(&mmbInfo).Updates(mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> Updates(mmbInfo)", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Updates(mmbInfo)", bcnmafiacommon.E000400033, bcnmafiacommon.E000400033Caus, bcnmafiacommon.E000400033Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Updates(mmbInfo)", bcnmafiacommon.E000400034, bcnmafiacommon.E000400034Caus, bcnmafiacommon.E000400034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// GoglOtimpChgSocCertCnfm MEM-21-001 구글 OTP 변경 소셜 인증 확인
// @Summary :
// @Description :
func GoglOtimpChgSocCertCnfm(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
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

	tokenType = bcnmafiamem.TokenTypeP

	// 소셜 회원정보 조회
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> getMmbInfoNSocial()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청자와 소셜로그인한 사람 일치 여부
	if strings.Compare(mmbInfo.MmbRegId, pMmbInfo.MmbRegId) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> Compare(mbInfo.MmbRegId, pMmbInfo.MmbRegId)", mmbInfo.MmbRegId, pMmbInfo.MmbRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> Compare(mbInfo.MmbRegId, pMmbInfo.MmbRegId)", bcnmafiacommon.E000400011, bcnmafiacommon.E000400011Caus, bcnmafiacommon.E000400011Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입 단계를 체크
	enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> checkSignUpStep", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청회원번호와 소셜인증한 회원정보를 확인 후 일치하지 않으면 오류
	if strings.Compare(mmbInfo.MmbNo, pRequest.MmbNo) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> Compare() mmbInfo.MmbNo, pRequest.MmbNo", mmbInfo.MmbNo, pRequest.MmbNo)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> Compare()", bcnmafiacommon.E000400044, bcnmafiacommon.E000400044Caus, bcnmafiacommon.E000400044Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// GoglPtimpChgPinNoCnfm MEM-21-002 구글 OTP 변경 핀번호 확인
// @Summary :
// @Description :
func GoglPtimpChgPinNoCnfm(pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.GoglPtimpChgPinNoCnfmReq) (bmlmafiamem.GoglPtimpChgPinNoCnfmReply, bool, string, string) {
	var (
		enc        *utility.ErrNCode
		err        error
		pinHashStr string

		reply bmlmafiamem.GoglPtimpChgPinNoCnfmReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglPtimpChgPinNoCnfm --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglPtimpChgPinNoCnfm --> ParseInt() pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglPtimpChgPinNoCnfm --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglPtimpChgPinNoCnfm --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglPtimpChgPinNoCnfm --> Compare()", bcnmafiacommon.E000400071, bcnmafiacommon.E000400071Caus, bcnmafiacommon.E000400071Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// GoglOtimpChgKyInq MEM-21-003 Google OTP 변경 키 조회
// @Summary :
// @Description :
func GoglOtimpChgKyInq(pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB) (bmlmafiamem.GoglOtimpChgKyInqReply, bool, string, string) {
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

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgKyInq --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 3. OTP 키 생성
	key, err = totp.Generate(totp.GenerateOpts{
		Issuer:      bcnmafiamem.MafiaDomain,
		AccountName: mmbInfo.Eml,
		Algorithm:   otp.AlgorithmSHA512,
	})
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgKyInq --> totp.Generate() mmbInfo.Eml", mmbInfo.Eml)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgKyInq --> totp.Generate()", bcnmafiacommon.E000400041, bcnmafiacommon.E000400041Caus, bcnmafiacommon.E000400041Msg, err)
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgKyInq --> Updates(&mmbInfo)", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgKyInq --> Updates(&mmbInfo)", bcnmafiacommon.E000400039, bcnmafiacommon.E000400039Caus, bcnmafiacommon.E000400039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgKyInq --> Updates(&mmbInfo)", bcnmafiacommon.E000400040, bcnmafiacommon.E000400040Caus, bcnmafiacommon.E000400040Msg, nil)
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
func GoglOtimpChgCert(pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.GoglOtimpChgCertReq) (bmlmafiamem.GoglOtimpChgCertReply, bool, string, string) {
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

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgCert --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.ChgGoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgCert --> totp.Validate() mmbInfo.GoglOtimpKy", mmbInfo.ChgGoglOtimpKy)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OTP Invalid passcode!")
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgCert --> totp.Validate()", bcnmafiacommon.E000400042, bcnmafiacommon.E000400042Caus, bcnmafiacommon.E000400042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// OTP 키 조회시 임시컬럼에 저장 후 인증완료되면 본래의 컬럼에 복제
	mmbInfo.GoglOtimpKy = mmbInfo.ChgGoglOtimpKy
	mmbInfo.GoglOtimpRegYn = bcnmafiacart.FlagY
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgCert --> Updates(&mmbInfo)", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400039, bcnmafiacommon.E000400039Caus, bcnmafiacommon.E000400039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400040, bcnmafiacommon.E000400040Caus, bcnmafiacommon.E000400040Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// PinNoLostRegSocCert MEM-22-001 핀 번호 분실 등록 소셜 인증
// @Summary :
// @Description : 로그인시 핀번호 입력 때 핀번호 분실 프로세스이므로, 사용자 정보 없이 소셜로 사용자 조회하여 인증하는 절차
func PinNoLostRegSocCert(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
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
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostRegSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostRegSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegSocCert --> getMmbInfoNSocial()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostRegSocCert --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입 단계를 체크
	enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegSocCert --> checkSignUpStep", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoLostRegGoglOtimpCert MEM-22-002 핀 번호 분실 등록 구글 OTP 인증
// @Summary :
// @Description :
func PinNoLostRegGoglOtimpCert(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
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

	tokenType = bcnmafiamem.TokenTypeB

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegGoglOtimpCert --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegGoglOtimpCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegGoglOtimpCert --> totp.Validate() mmbInfo.GoglOtimpKy", mmbInfo.GoglOtimpKy)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OTP Invalid passcode!")
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostRegGoglOtimpCert --> totp.Validate()", bcnmafiacommon.E000400042, bcnmafiacommon.E000400042Caus, bcnmafiacommon.E000400042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegGoglOtimpCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoLostSave MEM-22-003 핀번호 분실 저장
// @Summary : 로그인시 핀번호를 분실하였을 때, 인증을 통해 핀번호를 변경하는 절차 중 마지막 단계임 - MEM-05-001 로그인 소셜 인증 요청 의 세션토큰으로만 이용할 수 있는 API임에 유의
// @Description : 최종 간편인증으로 구현되었으며, MEM-22-004	핀번호 분실 휴대폰는 인증번호 요청 으로 인증번호 요청하여 최종 핀번호 저장함.
// 인증 변경이력
// 1. SMS 본인인증
// 2. OTP 인증
// 3. 소셜인증
// 4. SMS 간편인증
func PinNoLostSave(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.PinNoLostSaveReq) (bmlmafiamem.PinNoLostSaveReply, bool, string, string) {
	var (
		verifySuc  bool
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		enc        *utility.ErrNCode
		err, txErr error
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

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostCphoneCertNo --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 인증번호 검증 - 토큰에는 이미 MEM-05-001 로그인 소셜 인증 요청 에서 회원정보가 들어 있음
	verifySuc, enc = verifySMSSimpleCert(srvrTime, pTokenKey, pMmbInfo, pRequest.CphoneNo, pRequest.CertReqKy, pRequest.CertNo)
	if !verifySuc || enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Compare(mmbInfo.PinNo)", bcnmafiacommon.E000400046, bcnmafiacommon.E000400046Caus, bcnmafiacommon.E000400046Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Updates(mmbInfo)", bcnmafiacommon.E000400033, bcnmafiacommon.E000400033Caus, bcnmafiacommon.E000400033Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Updates(mmbInfo)", bcnmafiacommon.E000400034, bcnmafiacommon.E000400034Caus, bcnmafiacommon.E000400034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-6. [DB] 로그인 이력 저장
	enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo, bcnmafiamem.LgnStSucceed)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> saveMmbLgnHist", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)
	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Find(&mmbDvic)", bcnmafiacommon.E000400052, bcnmafiacommon.E000400052Caus, bcnmafiacommon.E000400052Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Create(&mmbDvic)", bcnmafiacommon.E000400023, bcnmafiacommon.E000400023Caus, bcnmafiacommon.E000400023Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Create(&mmbDvic)", bcnmafiacommon.E000400024, bcnmafiacommon.E000400024Caus, bcnmafiacommon.E000400024Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.GoglOtimpRegYn = mmbInfo.GoglOtimpRegYn
	reply.SessTkn = sessTkn
	reply.MmbNo = mmbInfo.MmbNo

	return reply, true, "", ""
}

// PinNoLostCphoneCertNo MEM-22-004	핀번호 분실 휴대폰 인증번호 요청
// @Summary :
// @Description :
func PinNoLostCphoneCertNo(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.PinNoLostCphoneCertNoReq) (bmlmafiamem.PinNoLostCphoneCertNoReply, bool, string, string) {
	var (
		err            error
		authHashKeyStr string

		reply bmlmafiamem.PinNoLostCphoneCertNoReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		enc *utility.ErrNCode
	)

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostCphoneCertNo --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 본인의 휴대폰 번호인지 확인
	if strings.Compare(mmbInfo.CphoneNo, pRequest.CphoneNo) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Create(&mmbDvic)", bcnmafiacommon.E000400057, bcnmafiacommon.E000400057Caus, bcnmafiacommon.E000400057Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 인증키 및 인증번호 생성 - 인증번호, 인증키, 인증키의 해시
	authHashKeyStr, enc = sendSMSSimpleCert(db, pTokenKey, mmbInfo.MmbRegId, pRequest.CphoneNo, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.CertReqKy = authHashKeyStr

	return reply, true, "", ""
}

// SocLgoutWithDelAppSessTkn 소셜 로그아웃 및 앱세션토큰 삭제
// @Summary :
// @Description : 플랫폼 로그아웃/탈퇴시 소셜도 함께 로그아웃. 소셜 로그아웃을 했다는 것은 플랫폼을 다시 이용하기 위해서는 소셜로그인이 반드시 필요하기 때문에 앱세션토큰을 삭제하여 플랫폼 로그인을 유도하기 위함.
func SocLgoutWithDelAppSessTkn(pTokenKey string, pHttp bmlmafiamem.HttpReqNRes) error {
	var (
		err     error
		rClient utility.RedisClient
	)

	// 소셜 로그아웃
	err = gothic.Logout(pHttp.Res, pHttp.Req)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "Error gothic.Logout()", err.Error())
		return errors.New("소셜 로그아웃에 실패하였습니다.")
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 앱세션토큰삭제 레디스
	err = rClient.DelKey(pTokenKey)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "Error to delete redis appToken", err.Error())
		return errors.New("소셜 로그아웃에 실패하였습니다.")
	}

	return err
}

// SendSocAplRevoke 마피아 회원탈퇴시 소셜공급자 애플에게 마피아와 연결된 개인정보 삭제 요청
// @Summary : 마피아 회원탈퇴시 소셜공급자에 등록된 엑세스토큰 및 리프래시 토큰을 삭제 요청. 애플이 아닌 다른 공급자로 요청시 무시됨.
// @Description : 소셜로그인을 필요로 하며, 소셜아이디와 회원의 소셜아이디가 동일 계정인지 확인 후 처리하기 때문에 회원번호 또는 회원등록아이디가 필요함.
// @Reference : https://developer.apple.com/documentation/sign_in_with_apple/revoke_tokens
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

	pMmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// 요청정보 누락 검사
	if (len(pMmbNo) < 1 && len(pMmbRegId) < 1) || len(pMmbSocCertCd) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke --> 회원번호, 회원등록아이디, 소셜공급자코드", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, nil)
	}

	// 각 공급자별 처리
	if strings.Compare(pMmbSocCertCd, bcnmafiamem.Apl) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SendSocAplRevoke --> Compare(pMmbSocCertCd, bcnmafiamem.Apl)", "애플이 아니므로 아무런 처리 없음.")
		return
	}

	// 애플 인증코드(authorization code)
	if len(pSocCertCd) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke --> 소셜인증코드", bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg, nil)
	}

	enc = user.GetSocFetchUsr(pMmbSocCertCd, pSocCertCd, pWebAppTokenInfo, pMmbInfo)
	if enc != nil {
		return
	}
	if len(user.UserID) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
	}
	if len(user.Email) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
	}

	// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
	// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
	// -------------3-4. 엑세스토큰으로 회원정보를 조회 - 소셜인증코드(엑세스토큰), 소셜연동키(소셜회원번호), 회원상태코드(MB00500005) 등
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SendSocAplRevoke --> getMmbInfoNSocial()", enc.Error())
		return
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
	}

	// 요청자와 소셜로그인한 회원 일치 여부 확인
	verifyMmbInfo.MmbRegId = mmbInfo.MmbRegId
	verifyMmbInfo.MmbNo = mmbInfo.MmbNo
	crdValid = db.Where(`if(? = '' or ? is null, 1=1, mmb_reg_id = ?)`, pMmbRegId, pMmbRegId, pMmbRegId).
		Where(`if(? = '' or ? is null, 1=1, mmb_no = ?)`, pMmbNo, pMmbNo, pMmbNo).
		Find(&verifyMmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SendSocAplRevoke --> Find(&verifyMmbInfo)", pMmbRegId, pMmbNo, mmbInfo.MmbRegId, mmbInfo.MmbNo)
		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke --> getMmbInfoNSocial", bcnmafiacommon.E000400010, bcnmafiacommon.E000400010Caus, bcnmafiacommon.E000400010Msg, nil)
	}
	if len(verifyMmbInfo.MmbRegId) < 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SendSocAplRevoke --> Find(&verifyMmbInfo)", pMmbRegId, pMmbNo, mmbInfo.MmbRegId, mmbInfo.MmbNo)
		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke --> Compare(user.UserID, msgi.SocGearKy)", bcnmafiacommon.E000400011, bcnmafiacommon.E000400011Caus, bcnmafiacommon.E000400011Msg, nil)
	}

	bid = authCnfgrn.AuthConfig.AuthPrvds.Apple.BidApp
	// 애플 클라이언트 아이디는 iOS App이 아닌 경우 모두 웹으로 처리
	if !(strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0) {
		bid = authCnfgrn.AuthConfig.AuthPrvds.Apple.BidWeb
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> bid", bid)

	// Generate the client secret used to authenticate with Apple's validation servers
	// Refer to the example files to see where to get secret, teamID, clientID, keyID

	//signingKey - Private key from Apple obtained by going to the keys section of the developer section
	//teamID - Your 10-character Team ID
	//clientID - Your Services ID, e.g. com.aaronparecki.services
	//keyID - Find the 10-char Key ID value from the portal
	secret, err = apple.GenerateClientSecret(authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, authCnfgrn.AuthConfig.AuthPrvds.Apple.Tid, bid, authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky)
	if err != nil {
		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke() --> apple.GenerateClientSecret()", bcnmafiacommon.E001400011, bcnmafiacommon.E001400011Caus, bcnmafiacommon.E001400011Msg, err)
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
		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke() --> http.NewRequestWithContext()", bcnmafiacommon.E001400016, bcnmafiacommon.E001400016Caus, bcnmafiacommon.E001400016Msg, err)
	}

	client := NewWithURL(bcnmafiamem.RevokeAplUri)

	request.Header.Add("content-type", bcnmafiamem.ContentType)
	request.Header.Add("accept", bcnmafiamem.AcceptHeader)
	request.Header.Add("user-agent", bcnmafiamem.UserAgent) // apple requires a user agent

	res, err = client.client.Do(request)
	if err != nil {
		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke() --> client.Do(request)", bcnmafiacommon.E001400015, bcnmafiacommon.E001400015Caus, bcnmafiacommon.E001400015Msg, err)
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke() --> client.Do(request)", bcnmafiacommon.E001400015, bcnmafiacommon.E001400015Caus, bcnmafiacommon.E001400015Msg, err)
			return
		}
	}(res.Body)

	// 요청정보
	dump, err = httputil.DumpRequestOut(request, true)
	if err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> httputil.DumpRequestOut", err)
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> httputil.DumpRequestOut REQUEST:", string(dump))

	// 응답정보
	dump, err = httputil.DumpResponse(res, true)
	if err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> httputil.DumpResponse", err)
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> httputil.DumpResponse RESPONSE:", string(dump))

	// 연동 결과 코드 200이면 정상 처리. body 는 없음
	if res.StatusCode != 200 {

		// 오류 메시지 확인 result.ErrorResponse.error
		dec := json.NewDecoder(res.Body)
		err = dec.Decode(&result)
		if err != nil {
			return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke() --> Decode(result)", bcnmafiacommon.E001400002, bcnmafiacommon.E001400002Caus, bcnmafiacommon.E001400002Msg, err)
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> result", result)

		return enc.NewTxSuccess(pMmbInfo, "SendSocAplRevoke() --> client.Do(request) res.StatusCode", bcnmafiacommon.E001400015, bcnmafiacommon.E001400015Caus, bcnmafiacommon.E001400015Msg, errors.New(strconv.Itoa(res.StatusCode)))
	}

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

// sendSMSSimpleCert 인증키 생성 후 인증번호를 발송
// @Summary : SMS 간편인증시 인증키를 통하여 인증번호를 검증하기 위해 인증키를 생성하고 SMS를 발송하는 함수.
// @Description : 인증키의 해시 문자열 반환
func sendSMSSimpleCert(db *gorm.DB, pTokenKey string, pMmbRegId, pCphoneNo string, pMmbInfo bmlmafiamem.MmbInfo) (authHashKeyStr string, enc *utility.ErrNCode) {
	var (
		authHash            [64]byte
		srvrTime            time.Time
		authNumStr, authKey string // 인증번호, 인증키
		timeStr             string
		rClient             utility.RedisClient
		err                 error
	)

	// 인증번호 검증방법
	// 레디스에
	// 키(토큰 + 인증키(휴대폰번호 + 회원등록아이디)) : 값(인증만료시간(전송시간 + 3분) + 인증번호)
	// 저장 후 검증시 인증번호를 추출하여 비교

	// 인증번호
	authNumStr = utility.MakeNumRandom(6)
	// 인증키 조합
	authKey = pCphoneNo + pMmbRegId
	// 인증키 해시 - 세션토큰을 조합한 이유는 다중로그인이 가능하기 때문
	authHash = sha512.Sum512([]byte(pTokenKey + authKey))
	// 인증키 해시 문자열
	authHashKeyStr = hexutil.Encode(authHash[:])
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "sendSMSSimpleCert --> 휴대폰 인증번호, 인증키, 인증키 해시 문자열 : ", authNumStr, authKey, authHashKeyStr)

	// 회원에게 인증번호 전송
	// 게이트웨이가 이중화되어 있어 매번 다른 IP로 나갈 수 있음. SMS 인증서버에서는 각 IP별 인증키를 1:1로 매핑되어 있는데, 이중화된 IP 중 어느것으로 나갈지 모르기 때문에 두개의 IP 모두를 시도함
	enc = sendSmsForJoin(pMmbInfo, pCphoneNo, authCnfgrn.SmsSimpleInfo.Key.App, authNumStr)
	if enc != nil {
		enc = sendSmsForJoin(pMmbInfo, pCphoneNo, authCnfgrn.SmsSimpleInfo.Key.Mng, authNumStr)
		if enc != nil {
			authHashKeyStr = ""
			return
		}
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	// 3분 후의 시간
	timeStr = srvrTime.Add(time.Minute * 3).Format(bcncommon.TimeFormatHHMMSECNOH)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// Redis 저장 = 인증키 해시 문자열 : 3분 후의 시간 + 인증번호
	err = rClient.SetKey(authHashKeyStr, timeStr+authNumStr, 0) //time.Minute*1
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "sendSMSSimpleCert --> SetKey(authHashKeyStr, authNumStr, 0)", bcnmafiacommon.E000400060, bcnmafiacommon.E000400060Caus, bcnmafiacommon.E000400060Msg, err)
		authHashKeyStr = ""
		return
	}

	return
}

// verifySMSSimpleCert 인증번호를 검증
// @Summary : SMS 간편인증시 검증하는 함수.
// @Description :
func verifySMSSimpleCert(srvrTime time.Time, pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pCphoneNo, pCertReqKy, pCertNo string) (sucs bool, enc *utility.ErrNCode) {
	var (
		authNumStr, authKey, authHashKeyStr string // 생성된 인증키 = SHA512 HASH(소셜인증세션토큰->회원등록ID + 휴대폰번호 + 인증번호)
		verifyCertNum                       string // authNumStr의 3분 후의 시간 + 인증번호 에서 인증번호만 추출한 값
		verifyCertExpireTimeStr             string // authNumStr의 3분 후의 시간 + 인증번호 에서 3분 후의 시간만 추출한 값
		curTime, limitTime                  time.Time
		authHash                            [64]byte
		err                                 error
		rClient                             utility.RedisClient
	)
	sucs = false

	// 인증번호 검증
	// 레디스에서
	// 키(토큰 + 인증키(휴대폰번호 + 회원등록아이디))로 조회한 값에서 인증번호를 추출하여 요청정보의 인증번호와 비교

	// 오청정보로 Redis에서 인증관련 정보 가져오기
	// 인증키 조합(전화번호 + 회원등록아이디)
	authKey = pCphoneNo + pMmbInfo.MmbRegId
	// 인증키 해시
	authHash = sha512.Sum512([]byte(pTokenKey + authKey))
	// 인증키 스트링
	authHashKeyStr = hexutil.Encode(authHash[:])

	// 요청정보(전화번호, 회원등록아이디, 인증번호)와 인증키의 일치여부 확인
	if strings.Compare(pCertReqKy, authHashKeyStr) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "verifySMSSimpleCert --> Compare(pRequest.CertReqKy, authHashKeyStr)", bcnmafiacommon.E000400063, bcnmafiacommon.E000400063Caus, bcnmafiacommon.E000400063Msg, err)
		return
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()
	// 인증키로 인증번호 가져오기. authNumStr = 3분 후의 시간 + 인증번호
	err = rClient.GetKey(authHashKeyStr, &authNumStr)
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "verifySMSSimpleCert --> GetKey(authKey, &authNumStr)", bcnmafiacommon.E000400061, bcnmafiacommon.E000400061Caus, bcnmafiacommon.E000400061Msg, err)
		return
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "verifySMSSimpleCert --> authNumStr", authNumStr)

	// 3분 후의 시간, 인증번호 추출
	verifyCertNum = authNumStr[len(bcncommon.TimeFormatHHMMSECNOH):]
	verifyCertExpireTimeStr = authNumStr[:len(bcncommon.TimeFormatHHMMSECNOH)]
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "verifySMSSimpleCert --> verifyCertNum", verifyCertNum)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "verifySMSSimpleCert --> verifyCertExpireTimeStr", verifyCertExpireTimeStr)

	// 유효시간 내인지 확인 - 상단의 인증키의 일치여부 확인이 되었으므로 오류가 발생할 수 없으므로 시간 변환시 에러 체크하지 않음
	curTime, _ = time.Parse(bcncommon.TimeFormatHHMMSECNOH, srvrTime.Format(bcncommon.TimeFormatHHMMSECNOH))
	limitTime, _ = time.Parse(bcncommon.TimeFormatHHMMSECNOH, verifyCertExpireTimeStr)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "verifySMSSimpleCert --> curTime", curTime)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "verifySMSSimpleCert --> limitTime", limitTime)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "verifySMSSimpleCert --> curTime.After(limitTime)", curTime.After(limitTime))
	// 현재 시간이 제한 시간보다 크면 시간제한 종료되어 오류
	if curTime.After(limitTime) {
		enc = enc.NewTxSuccess(pMmbInfo, "verifySMSSimpleCert --> curTime.After(limitTime)", bcnmafiacommon.E000400070, bcnmafiacommon.E000400070Caus, bcnmafiacommon.E000400070Msg, err)
		return
	}

	// 요청정보의 인증번호 확인
	if strings.Compare(pCertNo, verifyCertNum) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "verifySMSSimpleCert --> Compare(pRequest.CertNo, verifyCertNum)", bcnmafiacommon.E000400062, bcnmafiacommon.E000400062Caus, bcnmafiacommon.E000400062Msg, err)
		return
	}
	sucs = true
	return
}

// ChkNAutoMmbWltsCreAfterJoin 회원가입 후 지갑일괄생성. 생성 오류는 무시함. 지갑을 필요로 하는 기능에서 생성할 수 있기 때문.
func ChkNAutoMmbWltsCreAfterJoin(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo) {
	var (
		comCdInfo  dbmlcommon.ComCdInfo
		comCdInfos []dbmlcommon.ComCdInfo
		enc        *utility.ErrNCode
		err        error
	)

	// 블록체인 종류 조회
	comCdInfo.ComCdGrpCd = bcnmafiamem.BlkchnDvGrp
	err = db.Find(&comCdInfos, &comCdInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ChkNAutoMmbWltsCreAfterJoin --> Find(&comCdInfos, &comCdInfo)", err.Error())
	}

	// 각 블록체인별 지갑 생성
	for _, v := range comCdInfos {
		_, enc = ChkNAutoWltCre(db, v.ComCd, pMmbInfo)
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ChkNAutoMmbWltsCreAfterJoin --> ChkNAutoWltCre(db, v.ComCd, pMmbInfo)", enc.Error())
			enc = nil
		}
	}

	//// 클레이튼 지갑 생성
	//_, _ = ChkNAutoWltCre(db, bcnmafiamem.BlkchnKlaytn, pMmbInfo)
	//// 이더리움 지갑 생성
	//_, _ = ChkNAutoWltCre(db, bcnmafiamem.BlkchnEthereum, pMmbInfo)
}

// ChkNAutoWltCre 지갑 자동생성 - 지갑생성 공통함수임
func ChkNAutoWltCre(db *gorm.DB, blkchnDvCd string, pMmbInfo bmlmafiamem.MmbInfo) (resultFlag bool, enc *utility.ErrNCode) {
	var (
		klytWltCre    bmlmafiawlt.KlytWltCre
		mmbWlts       []dbmlmafiawlt.MmbWlt
		crdValid      *gorm.DB
		err           error
		errCd, errMsg string
	)

	// 지갑자동생성 요청정보
	klytWltCre.MmbNo = pMmbInfo.MmbNo

	// klaytn
	klytWltCre.BlkchnDvCd = blkchnDvCd

	// 회원에 블록체인구분코드에 해당하는 지갑이 이미 생성되어있는지 확인
	crdValid = db.Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ?", pMmbInfo.MmbRegId, klytWltCre.BlkchnDvCd).Scan(&mmbWlts)
	err = crdValid.Error
	if err != nil {
		enc.NewTxSuccess(pMmbInfo, "ChkNAutoWltCre", bcnmafiacommon.E000900003, "지갑 유무 확인 오류", bcnmafiacommon.E000900003Msg, err)
		return
	}
	if crdValid.RowsAffected != 0 {
		enc.NewTxSuccess(pMmbInfo, "ChkNAutoWltCre", bcnmafiacommon.E000900003, "지갑 이미 생성됨", bcnmafiacommon.E000900003Msg, errors.New("조회 수 : "+strconv.FormatInt(crdValid.RowsAffected, 10)))
		resultFlag = true
	} else {
		// 지갑생성
		resultFlag, errCd, errMsg = KlytWltCreReqInfo(db, &klytWltCre, pMmbInfo)
		if !resultFlag {
			enc.NewTxSuccess(pMmbInfo, "ChkNAutoWltCre", errCd, "지갑 생성중 오류", errMsg, nil)
			return
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ChkNAutoWltCre --> 지갑생성 완료", blkchnDvCd, pMmbInfo.MmbRegId)
	}

	return
}

// IdPwdLogn : ID/PWD 로그인
// @Summary :
// @Description :
func IdPwdLogn(db *gorm.DB, pTokenKey string, pTokenInfo bmlmafiacommon.WebAppTokenInfo, pLgnReq *bmlmafiamem.LgnReq) (bmlmafiamem.LgnReply, bool, string, string) {
	var (
		lgnID         string = ""
		mmbInfo       bmlmafiamem.MmbInfo
		lgnReplyReply bmlmafiamem.LgnReply // ID/PWD 로그인 회신 정보
	)

	lgnID = pLgnReq.LgnId
	lgnPwdHash := utility.MakeHash(pLgnReq.LgnPwd)

	// 회원 정보 조회
	if len(pLgnReq.LgnId) > 0 && len(pLgnReq.LgnPwd) > 0 && len(lgnID) > 0 && len(lgnPwdHash) > 0 {
		dMmbInfo := db.Select(`
						mi.mmb_reg_id,
						mi.mmb_st_cd,
						cc1.com_cd_nm as mmb_st_nm,
						mi.mmb_no,
						mi.nick,
						mi.st_msg,
						mi.korn_nm,
						mi.eng_nm,
						mi.birthdt,
						mi.gndr_cd,
						cc2.com_cd_nm as gndr_nm,
						mi.eml,
						mi.lgn_pwd,
						mi.cphone_cnty_no,
						mi.cphone_no,
						mi.pin_no,
						mi.mmb_grd_cd,
						cc3.com_cd_nm as mmb_grd_nm,
						mi.prof_nft_crd_reg_id,
						mi.act_info_rlse_yn,
						mi.ntrydt,
						mi.wtddt,
						mi.inactdt,
						mi.gogl_otimp_reg_yn,
						mi.gogl_otimp_ky,
						mi.chg_gogl_otimp_ky,
						mi.moddt,
						mi.modifr,
						mi.sys_noti_notc_yn,
						mi.stk_notc_yn
					`)
		dMmbInfo = dMmbInfo.Table(`(SELECT
						mmb_reg_id,
						mmb_st_cd,
						mmb_no,
						nick,
						st_msg,
						korn_nm,
						eng_nm,
						birthdt,
						gndr_cd,
						eml,
						lgn_pwd,
						cphone_cnty_no,
						cphone_no,
						pin_no,
						mmb_grd_cd,
						prof_nft_crd_reg_id,
						act_info_rlse_yn,
						ntrydt,
						wtddt,
						inactdt,
						gogl_otimp_reg_yn,
						gogl_otimp_ky,
						chg_gogl_otimp_ky,
						moddt,
						modifr,
						sys_noti_notc_yn,
						stk_notc_yn
			FROM mmb_info
			WHERE eml = ? and lgn_pwd = ?) mi`, lgnID, lgnPwdHash)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "IdPwdLogn-->mmbInfo", err.Error())
			return lgnReplyReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 토큰키 삭제
		rClient := utility.RedisInit()
		err := rClient.DelKey(pTokenKey)
		if err != nil {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "IdPwdLogn-->delete pTokenKey", pTokenKey)
			return lgnReplyReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		newWebAppTokenInfo := bmlmafiacommon.WebAppTokenInfo{
			TokenType:         "p",                       // pTknType(토큰타입), --> Public(b) : 최초 접속,  Private(p) : 로그인, Security(s) : 보안 적용
			TokenCntnDvCd:     pTokenInfo.TokenCntnDvCd,  // pCntnDvCd(접속구분코드)
			TokenMmbSocCertCd: "",                        // 소셜인증코드
			TokenMmbNo:        mmbInfo.MmbNo,             // pMmbNo(회원번호)
			TokenMmbRegID:     mmbInfo.MmbRegId,          // pMmbRegID(회원등록ID)
			TokenMmbStCd:      mmbInfo.MmbStCd,           // 회원상태코드
			TokenMmbCntnIP:    pTokenInfo.TokenMmbCntnIP, // pMmbCntnIP(회원접속IP)
			TokenUDID:         pTokenInfo.TokenUDID,      // pUDID(앱UDID)
			TokenMbleOsCd:     pTokenInfo.TokenMbleOsCd,
			TokenCphoneNo:     pTokenInfo.TokenCphoneNo,
			TokenTimeStamp:    pTokenInfo.TokenTimeStamp,
			TokenTimeGap:      pTokenInfo.TokenTimeGap,
		}

		token, encToken, sessHr, resultVal, errCd, errMsg := utility.MakeToken(
			db,
			newWebAppTokenInfo.TokenType,
			newWebAppTokenInfo.TokenCntnDvCd,
			newWebAppTokenInfo.TokenMmbSocCertCd,
			newWebAppTokenInfo.TokenMmbNo,
			newWebAppTokenInfo.TokenMmbRegID,
			newWebAppTokenInfo.TokenMmbCntnIP,
			newWebAppTokenInfo.TokenUDID,
			newWebAppTokenInfo.TokenMbleOsCd,
			newWebAppTokenInfo.TokenCphoneNo,
		)
		if resultVal != true {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "IdPwdLogn-->MakeToken->token", token)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "IdPwdLogn-->MakeToken->errCd", errCd)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "IdPwdLogn-->MakeToken->errMsg", errMsg)
			return lgnReplyReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 토큰 저장
		newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
			TokenInfo:       token,
			RsaPrivateKey:   "",
			RsaPublicKey:    "",
			AppRsaPublicKey: "",
			SessionAesKey:   "",
			CurCntnHr:       sessHr,
		}
		err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
		if err != nil {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "IdPwdLogn-->RedisTokenInfo", newRedisTokenInfo)
			return lgnReplyReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		lgnReplyReply.SessTkn = encToken
		lgnReplyReply.MmbNo = mmbInfo.MmbNo
		lgnReplyReply.GoglOtimpRegYn = mmbInfo.GoglOtimpRegYn

	} else {
		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "IdPwdLogn-->lgnPwdHash", lgnPwdHash)
		return lgnReplyReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return lgnReplyReply, true, "", ""
}

//
//
//
//
//
// V110
//
//
//
//
//

var (
	// 회원가입 절차에서 각 단계별 허용되는 단계
	acceptableStep = map[string][]string{
		// 소셜 인증 단계는 가입정보 유무만 확인함. 그러므로 허용 단계라는 것이 없음.
		bcnmafiamem.Step1Compl: {bcnmafiamem.Step1Compl},                                                 // 휴대폰 인증 단계 - 소셜인증완료 : 소셜인증완료
		bcnmafiamem.Step2Compl: {bcnmafiamem.Step2Compl},                                                 // 핀번호 설정 단계 - 휴대폰인증완료 : 휴대폰인증완료
		bcnmafiamem.Step3Compl: {bcnmafiamem.Step2Compl, bcnmafiamem.Step3Compl},                         // 관심분야 등록 단계 - 핀번호설정완료 : 핀번호설정완료, 관심분야등록완료
		bcnmafiamem.Step4Compl: {bcnmafiamem.Step2Compl, bcnmafiamem.Step3Compl, bcnmafiamem.Step4Compl}, // 닉네임 등록 단계 - 관심분야등록완료 : 관심분야등록완료, 닉네임등록완료
	}

	// 닉네임 허용 정규식 유일한허용특수문자(_)
	allowNickRegexExp = `[[:alnum:]]|[가-힣_]+`
)

// 2023.03.02 이벤트 호출 - 카르텔 자동가입은 회원가입 핀번호 저장 때에만 호출하도록 결정됨

// ExeAfterJoined 가입시 자동 수행되는 서비스 일괄 처리
func ExeAfterJoined(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo) {
	var (
		suc           bool
		errCd, errMsg string
	)
	// 카르텔 자동가입 이벤트 호출
	suc, errCd, errMsg = EvntProc(db, pMmbInfo,
		bmlmafiaevt.EvntProcReqInfo{
			MmbRegId: pMmbInfo.MmbRegId,
			EvntCd:   bcnmafiaevt.EvtCdJoinAutoCart,
		})
	if !suc {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ExeAfterJoined --> Failed!! EvntProc", errCd, errMsg)
	}
	// 클레이튼 지갑 생성
	suc, _ = ChkNAutoWltCre(db, bcnmafiamem.BlkchnKlaytn, pMmbInfo)
	// 이더리움 지갑 생성
	suc, _ = ChkNAutoWltCre(db, bcnmafiamem.BlkchnEthereum, pMmbInfo)
}

// checkJoined : pTargetStepStCd 과 회원가입상태코드가 같지 않다면 그에 해당하는 가입절차를 안내
func checkJoined(db *gorm.DB, pTargetStepStCd string, pMmbInfo *bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {

	switch pMmbInfo.MmbStCd {
	case bcnmafiamem.Memberstatestop: // 회원상태정지
		return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400012, bcnmafiacommon.E000400012Caus, bcnmafiacommon.E000400012Msg, nil)
	case bcnmafiamem.Memberstatewithddt: // 회원상태탈퇴
		// 탈퇴 후 7일 경과되지 않은 회원의 경우에만 안내
		if !nowIsAfterDays(db, pMmbInfo.Wtddt.Time, 7) {
			return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400013, bcnmafiacommon.E000400013Caus,
				bcnmafiacommon.E000400013Msg, errors.New("탈퇴일 : "+pMmbInfo.Wtddt.Time.String()+", "+getKoreanDateString(pMmbInfo.Wtddt.Time)))
		}
		return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400035, bcnmafiacommon.E000400035Caus, bcnmafiacommon.E000400035Msg, nil)
	case bcnmafiamem.Memberstateinatvt: // 회원상태휴면
		return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400014, bcnmafiacommon.E000400014Caus, bcnmafiacommon.E000400014Msg, nil)
	default:
		if strings.Compare(pTargetStepStCd, pMmbInfo.MmbStCd) != 0 {
			switch pMmbInfo.MmbStCd {
			case bcnmafiamem.Nothing: // 미가입
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400054, bcnmafiacommon.E000400054Caus, bcnmafiacommon.E000400054Msg, nil)
			case bcnmafiamem.Step1Compl:
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400043, bcnmafiacommon.E000400043Caus, bcnmafiacommon.E000400043Msg, errors.New("휴대폰 번호 등록 차례"))
			case bcnmafiamem.Step2Compl:
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400017, bcnmafiacommon.E000400017Caus, bcnmafiacommon.E000400017Msg, errors.New("핀번호 등록 차례"))
			case bcnmafiamem.Step3Compl:
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400015, bcnmafiacommon.E000400015Caus, bcnmafiacommon.E000400015Msg, errors.New("관심분야 등록 차례"))
			case bcnmafiamem.Step4Compl:
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400016, bcnmafiacommon.E000400016Caus, bcnmafiacommon.E000400016Msg, errors.New("닉네임 등록 차례"))
			case bcnmafiamem.StepAllCompl:
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Caus, bcnmafiacommon.E000400045Msg, errors.New("이미 회원가입 완료이므로 로그인 차례"))
			}
		}
	}
	return enc
}

// GetSocFetchUsrV110 소셜 공급자별 사용자정보 가져오기
// @Summary : 소셜 유저정보를 가져오고 오류를 반환
// @Description : 앱에서 소셜 공급자로부터 소셜엑세스토큰을 받은 후 백엔드로 소셜엑세스토큰을 이용하여 인증을 요청하면 이 함수에서 소셜엑세스토큰을 이용(애플은 인증코드를 이용)하여 각 공급자별 유저정보를 가져옴
func (usr *User) GetSocFetchUsrV110(pPrvdrCd, pSocCertCd string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbInfo bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {

	var (
		err, errReqInfo error
		provider        goth.Provider
	)

	// 파라미터 검사
	if len(pPrvdrCd) < 1 || len(pSocCertCd) < 1 {
		// Data is not yet retrieved, since accessToken is still empty.
		return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> SocCertCd", bcnmafiacommon.E001400005, bcnmafiacommon.E001400005Caus, bcnmafiacommon.E001400005Msg, nil)
	}

	// 오류시 소셜 인증 요청정보를 출력하기 위함
	errReqInfo = errors.New("pPrvdrCd [" + pPrvdrCd + "] pSocCertCd [" + pSocCertCd + "]")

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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr --> bid", bid)

		// Generate the client secret used to authenticate with Apple's validation servers
		// Refer to the example files to see where to get secret, teamID, clientID, keyID

		//signingKey - Private key from Apple obtained by going to the keys section of the developer section
		//teamID - Your 10-character Team ID
		//clientID - Your Services ID, e.g. com.aaronparecki.services
		//keyID - Find the 10-char Key ID value from the portal
		secret, err = apple.GenerateClientSecret(authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, authCnfgrn.AuthConfig.AuthPrvds.Apple.Tid, bid, authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky)
		if err != nil {
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> apple.GenerateClientSecret()", bcnmafiacommon.E001400011, bcnmafiacommon.E001400011Caus, bcnmafiacommon.E001400011Msg, err)
		}

		vReq = apple.AppValidationTokenRequest{
			ClientID:     bid,
			ClientSecret: secret,
			Code:         pSocCertCd,
		}

		// Do the verification
		err = client.VerifyAppToken(context.Background(), vReq, &resp)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr --> VerifyAppToken : secret", secret)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> VerifyAppToken()", bcnmafiacommon.E001400012, bcnmafiacommon.E001400012Caus, bcnmafiacommon.E001400012Msg, err)
		}

		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> VerifyAppToken.resp", resp)

		if resp.Error != "" {
			utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> VerifyAppToken : vReq", vReq)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> VerifyAppToken() response", bcnmafiacommon.E001400006, bcnmafiacommon.E001400006Caus, bcnmafiacommon.E001400006Msg, errors.New("pPrvdrCd ["+pPrvdrCd+"] pSocCertCd ["+pSocCertCd+"] "+"apple returned an error: "+resp.Error+" - "+resp.ErrorDescription))
		}

		// Get the unique user ID
		unique, err = apple.GetUniqueID(resp.IDToken)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "resp.IDToken", resp.IDToken)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> VerifyAppToken() unique", bcnmafiacommon.E001400014, bcnmafiacommon.E001400014Caus, bcnmafiacommon.E001400014Msg, err)
		}

		// Get the email
		claim, err = apple.GetClaims(resp.IDToken)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "resp.IDToken", resp.IDToken)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> VerifyAppToken() claim", bcnmafiacommon.E001400013, bcnmafiacommon.E001400013Caus, bcnmafiacommon.E001400013Msg, err)
		}

		email = (*claim)["email"]
		emailVerified = (*claim)["email_verified"]
		isPrivateEmail = (*claim)["is_private_email"]

		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr --> unique", unique)
		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> email", email)
		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> emailVerified", emailVerified)
		utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> isPrivateEmail", isPrivateEmail)

		usr.UserID = unique
		usr.Email = fmt.Sprintf("%v", email)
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
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> GetProvider()", bcnmafiacommon.E001400001, bcnmafiacommon.E001400001Caus, bcnmafiacommon.E001400001Msg, err)
		}
		// get google.Provider
		p := provider.(*google.Provider)

		// get google user info
		response, err = p.Client().Get(bcnmafiamem.GoogleEndpointProfile + "?access_token=" + url.QueryEscape(pSocCertCd))
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}
		defer func(Body io.ReadCloser) {
			err = Body.Close()
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
				return
			}
		}(response.Body)

		// check response code
		if response.StatusCode != http.StatusOK {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> response.StatusCode", fmt.Errorf("%s responded with a %d trying to fetch user information", "google", response.StatusCode))
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> response.StatusCode", bcnmafiacommon.E001400008, bcnmafiacommon.E001400008Caus, bcnmafiacommon.E001400008Msg, errReqInfo)
		}

		// read response body
		responseBytes, err = io.ReadAll(response.Body)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> io.ReadAll(response.Body) response.Body : ", response.Body)
			utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr() --> io.ReadAll(response.Body) response.Body : ", response.Body)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> io.ReadAll(response.Body)", err)
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> io.ReadAll(response.Body)", bcnmafiacommon.E001400009, bcnmafiacommon.E001400009Caus, bcnmafiacommon.E001400009Msg, err)
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "googleUser responseBytes", responseBytes)

		// Unmarshal google user to response body
		if err = json.Unmarshal(responseBytes, &u); err != nil {
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> json.Unmarshal(responseBytes, &u)", bcnmafiacommon.E001400010, bcnmafiacommon.E001400010Caus, bcnmafiacommon.E001400010Msg, err)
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
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> json.Unmarshal(responseBytes, &usr.RawData)", bcnmafiacommon.E001400010, bcnmafiacommon.E001400010Caus, bcnmafiacommon.E001400010Msg, err)
		}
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
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> GetProvider()", bcnmafiacommon.E001400001, bcnmafiacommon.E001400001Caus, bcnmafiacommon.E001400001Msg, err)
		}
		// get kakao.Provider
		p := provider.(*kakao.Provider)

		// get kakao user info
		req, err = http.NewRequest("GET", bcnmafiamem.KakaoEndpointUser, nil)
		if err != nil {
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> bcnmafiamem.KakaoEndpointUser", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}
		req.Header.Add("Authorization", "Bearer "+pSocCertCd)
		c = p.Client()
		response, err = c.Do(req)
		if err != nil {
			if response != nil {
				err = response.Body.Close()
				if err != nil {
					return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> c.Do(req)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
				}
			}
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> c.Do(req)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}

		// check response code
		if response.StatusCode != http.StatusOK {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetSocFetchUsr() --> response.StatusCode", fmt.Errorf("%s responded with a %d trying to fetch user information", "kakao", response.StatusCode))
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> response.StatusCode", bcnmafiacommon.E001400008, bcnmafiacommon.E001400008Caus, bcnmafiacommon.E001400008Msg, errReqInfo)
		}

		// read response body
		responseBytes, err = io.ReadAll(response.Body)
		if err != nil {
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> io.ReadAll(response.Body)", bcnmafiacommon.E001400009, bcnmafiacommon.E001400009Caus, bcnmafiacommon.E001400009Msg, err)
		}

		// decode kakao user to response body
		if err = json.NewDecoder(bytes.NewReader(responseBytes)).Decode(&u); err != nil {
			return enc.NewTxSuccess(pMmbInfo, "GetSocFetchUsr() --> json.NewDecoder", bcnmafiacommon.E001400010, bcnmafiacommon.E001400010Caus, bcnmafiacommon.E001400010Msg, err)
		}

		id := strconv.Itoa(u.ID)

		usr.NickName = u.Properties.Nickname
		usr.AvatarURL = u.Properties.ProfileImage
		usr.UserID = id
		usr.Email = u.KakaoAccount.Email
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GetSocFetchUsr --> usr.UserID", usr.UserID)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GetSocFetchUsr --> usr.Email", usr.Email)

	return enc
}

// getMmbInfoAndSocialGearInfoV110 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Summary : pMmbRegId로 조회
// @Description : 회원등록아이디로 회원정보 및 소셜연동정보 조회
func getMmbInfoAndSocialGearInfoV110(db *gorm.DB, err error, pMmbRegId string, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo) (enc *utility.ErrNCode) {
	// 등록된 사용자 정보 조회
	err = db.Model(&pMmbInfo).Where("mmb_reg_id = ?", pMmbRegId).
		Limit(1).Find(&pMmbInfo).Error
	if err != nil {
		return enc.NewTxSuccess(pMmbInfo, "getMmbInfoAndSocialGearInfoV110() --> pMmbInfo", bcnmafiacommon.E000400001, bcnmafiacommon.E000400001Caus, bcnmafiacommon.E000400001Msg, err)
	}
	if len(pMmbInfo.MmbRegId) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "getMmbInfoAndSocialGearInfoV110() --> pMmbInfo", bcnmafiacommon.E000400001, bcnmafiacommon.E000400001Caus, bcnmafiacommon.E000400001Msg, err)
	}
	// 등록된 사용자의 소셜연동정보 조회
	err = db.Model(&pMsgi).Where("mmb_reg_id = ?", pMmbRegId).
		Limit(1).Find(&pMsgi).Error
	if err != nil {
		return enc.NewTxSuccess(pMmbInfo, "getMmbInfoAndSocialGearInfoV110() --> pMsgi", bcnmafiacommon.E000400002, bcnmafiacommon.E000400002Caus, bcnmafiacommon.E000400002Msg, err)
	}
	if len(pMsgi.MmbRegId) < 1 {
		return enc.NewTxSuccess(pMmbInfo, "getMmbInfoAndSocialGearInfoV110() --> pMsgi", bcnmafiacommon.E000400002, bcnmafiacommon.E000400002Caus, bcnmafiacommon.E000400002Msg, err)
	}
	return enc
}

// getMmbInfoNSocialV110
// @Summary : 공급자와 소셜키(소셜아이디)로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Description : 탈퇴된 회원은 가장 마지막으로 탈퇴한 회원을 조회함.
func getMmbInfoNSocialV110(db *gorm.DB, pSocUserID string, pProvider string, pMmbInfo *dbmlmafiamem.MmbInfo,
	pMsgi *dbmlmafiamem.MmbSocGearInfo, pMmbInfoNSocial *bmlmafiamem.MmbInfoNSocial, pBmlMmbInfo bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {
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
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "getMmbInfoNSocialV110 --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
		return enc.NewTxSuccess(pBmlMmbInfo, "getMmbInfoNSocialV110() --> count(pMmbInfoNSocial)", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
	}

	// db 인스언스 재사용을 위한 신규 세션 생성
	crdValid = crdValid.Session(&gorm.Session{})
	// 탈퇴한 회원이 신규 가입시 탈퇴했던 계정을 유지한 채로 새로 회원등록이 되므로 한 소셜정보로 탈퇴한 계정으로 인해 여러 계정이 있을 수 있으므로 탈퇴한 계정은 제거시킴
	// 계정이 1개만 존재하는 경우 탈퇴계정을 확인하여야 하기 때문에 조회된 계정 개수를 확인해야만 함
	if cnt > 0 {
		// 탈퇴된 회원을 제외하고 조회 - 회원이 조회되지 않을 수 있기 때문에 가상으로 조회
		err = crdValid.Where(`mmb_st_cd != ?`, bcnmafiamem.Memberstatewithddt).Count(&cnt).Error
		if err != nil {
			utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "getMmbInfoNSocialV110 --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
			return enc.NewTxSuccess(pBmlMmbInfo, "getMmbInfoNSocialV110() --> count(pMmbInfoNSocial)", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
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
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "getMmbInfoNSocialV110 --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
		return enc.NewTxSuccess(pBmlMmbInfo, "getMmbInfoNSocialV110() --> pMmbInfoNSocial", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "getMmbInfoNSocialV110 > pMmbInfoNSocial", pMmbInfoNSocial)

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

	utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "getMmbInfoNSocialV110 > pMmbInfo %+v", *pMmbInfo)
	utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "getMmbInfoNSocialV110 > pMsgi %+v", *pMsgi)

	return enc
}

// deleteAndMakeAppSessionTokenV110 앱세션정보를 레디스에서 삭제 후 재등록
// @Summary :
// @Description : 앱세션토큰을 갱신하고 갱신한 앱세션토큰을 반환
func deleteAndMakeAppSessionTokenV110(db *gorm.DB, pTokenKey string, rClient *utility.RedisClient, err error, pTknType string,
	pTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo, pBmlMmbInfo bmlmafiamem.MmbInfo) (
	encToken string, enc *utility.ErrNCode) {
	// [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// 해당 키가 없더라도 무관할 것으로 생각됨. 있다면 삭제하고 없다고 해도 오류를 클라이언트까지 응답을 반환하지 않아도 됨.
	err = rClient.DelKey(pTokenKey)
	if err != nil {
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "deleteAndMakeAppSessionTokenV110 --> DelKey() pTokenKey", pTokenKey)
		return encToken, enc.NewTxSuccess(pBmlMmbInfo, "deleteAndMakeAppSessionTokenV110 --> Error to delete redis appToken", bcnmafiacommon.E000400004, bcnmafiacommon.E000400004Caus, bcnmafiacommon.E000400004Msg, err)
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
		TokenCphoneNo:     pTokenInfo.TokenCphoneNo,
		TokenTimeStamp:    pTokenInfo.TokenTimeStamp,
		TokenTimeGap:      pTokenInfo.TokenTimeGap,
	}

	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	token, encToken, sessHr, success, errCd, errMsg := utility.MakeToken(
		db,
		newWebAppTokenInfo.TokenType,
		newWebAppTokenInfo.TokenCntnDvCd,
		newWebAppTokenInfo.TokenMmbSocCertCd,
		newWebAppTokenInfo.TokenMmbNo,
		newWebAppTokenInfo.TokenMmbRegID,
		newWebAppTokenInfo.TokenMmbCntnIP,
		newWebAppTokenInfo.TokenUDID,
		newWebAppTokenInfo.TokenMbleOsCd,
		newWebAppTokenInfo.TokenCphoneNo,
	)
	if success != true {
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, `newWebAppTokenInfo TokenType=%s TokenCntnDvCd=%s TokenMmbSocCertCd=%s TokenMmbSocCertCd=%s TokenMmbNo=%s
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
			newWebAppTokenInfo.TokenCphoneNo,
			newWebAppTokenInfo.TokenTimeStamp,
			newWebAppTokenInfo.TokenTimeGap,
		)
		return encToken, enc.NewTxSuccess(pBmlMmbInfo, "deleteAndMakeAppSessionTokenV110 --> Error MakeToken", errCd, "", errMsg, errors.New("신규 토큰생성 실패"))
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
		CurCntnHr:       sessHr,
	}
	err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
	if err != nil {
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "deleteAndMakeAppSessionTokenV110 --> SetKey() newRedisTokenInfo", newRedisTokenInfo)
		return encToken, enc.NewTxSuccess(pBmlMmbInfo, "deleteAndMakeAppSessionTokenV110 --> SetKey() newRedisTokenInfo", bcnmafiacommon.E000400005, bcnmafiacommon.E000400005Caus, bcnmafiacommon.E000400005Msg, err)
	}

	return encToken, enc
}

// saveMmbLgnHistV110 회원가입/로그인시 로그인 히스토리 저장
// @Summary :
// @Description : 앱세션토큰을 갱신하고 갱신한 앱세션토큰을 반환
func saveMmbLgnHistV110(tx *gorm.DB, err error, pTokenInfo bmlmafiacommon.WebAppTokenInfo, pSrvrTime time.Time, pMmbInfo *dbmlmafiamem.MmbInfo,
	pMsgi *dbmlmafiamem.MmbSocGearInfo, pBmlMmbInfo bmlmafiamem.MmbInfo, pLgnStCd bcnmafiamem.LgnStCd) (enc *utility.ErrNCode) {
	// 로그인 이력 갱신 - 성공이든 실패든 모두 기록
	mmbLgnHist := dbmlmafiamem.MmbLgnHist{
		MmbRegId:     pMmbInfo.MmbRegId,
		LgnDtm:       pSrvrTime,
		MmbSocCertCd: pMsgi.MmbSocCertCd,
		LgnStCd:      string(pLgnStCd),
		LgnIp:        pTokenInfo.TokenMmbCntnIP,
		LgnDvCd:      cntnToLgnDvCd[pTokenInfo.TokenCntnDvCd],
	}

	_ = utility.RecastStruct(pMmbInfo, &pBmlMmbInfo)

	utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "saveMmbLgnHistV110 --> mmbLgnHist", mmbLgnHist)
	switch {
	case len(mmbLgnHist.MmbRegId) < 1:
		return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHistV110", bcnmafiacommon.E000500007, bcnmafiacommon.E000500007Caus, bcnmafiacommon.E000500007Msg, nil)
	case len(mmbLgnHist.MmbSocCertCd) < 1:
		return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHistV110", bcnmafiacommon.E000500008, bcnmafiacommon.E000500008Caus, bcnmafiacommon.E000500008Msg, nil)
	case len(mmbLgnHist.LgnStCd) < 1:
		return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHistV110", bcnmafiacommon.E000500009, bcnmafiacommon.E000500009Caus, bcnmafiacommon.E000500009Msg, nil)
	case len(mmbLgnHist.LgnIp) < 1:
		//utility.Logger.Warn().Msg(bcnmafiacommon.E000500010Caus + ", 로그인 히스토리 저장시 접속 IP가 누락되었습니다. 회원등록아이디[" + pMmbInfo.MmbRegId + "]")
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "saveMmbLgnHistV110 --> mmbLgnHist.LgnIp", bcnmafiacommon.E000500010Caus+", 로그인 히스토리 저장시 접속 IP가 누락되었습니다. 회원등록아이디["+pMmbInfo.MmbRegId+"]")
		// 세션토큰 생성시 IP가 옵션으로 변경됨에 따라서 IP가 없어도 정상수행 되도록 수정
		//return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHistV110", bcnmafiacommon.E000500010, bcnmafiacommon.E000500010Caus, bcnmafiacommon.E000500010Msg, nil)
	}
	tx1 := tx.Model(&mmbLgnHist).Create(&mmbLgnHist)
	err = tx1.Error
	if err != nil {
		return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHistV110 --> mmbLgnHist", bcnmafiacommon.E000500011, bcnmafiacommon.E000500011Caus, bcnmafiacommon.E000500011Msg, err)
	}
	if tx1.RowsAffected < 1 {
		return enc.NewTxSuccess(pBmlMmbInfo, "saveMmbLgnHistV110 --> mmbLgnHist", bcnmafiacommon.E000500012, bcnmafiacommon.E000500012Caus, bcnmafiacommon.E000500012Msg, nil)
	}
	return enc
}

// checkSignUpStepV110 회원의 가입상태코드로 가입단계를 체크
// @Summary : 회원의 가입상태코드가 회원가입단계가 허용단계가 아니라면 오류
// @Description :
func checkSignUpStepV110(db *gorm.DB, pMmbStCd string, pTargetStep string, pWithdrawalDt time.Time, pMmbInfo bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "checkSignUpStep --> pMmbStCd", pMmbStCd, "pTargetStep", pTargetStep, "pWithdrawalDt", pWithdrawalDt)

	switch pMmbStCd {
	case bcnmafiamem.Memberstatestop: // 회원상태정지
		return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400012, bcnmafiacommon.E000400012Caus, bcnmafiacommon.E000400012Msg, nil)
	case bcnmafiamem.Memberstatewithddt: // 회원상태탈퇴
		// 탈퇴 후 7일 경과되지 않은 회원의 경우에만 안내
		if !nowIsAfterDays(db, pWithdrawalDt, 7) {
			return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400013, bcnmafiacommon.E000400013Caus,
				bcnmafiacommon.E000400013Msg, errors.New("탈퇴일 : "+pWithdrawalDt.String()+", "+getKoreanDateString(pWithdrawalDt)))
		}
		return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400035, bcnmafiacommon.E000400035Caus, bcnmafiacommon.E000400035Msg, nil)
	case bcnmafiamem.Memberstateinatvt: // 회원상태휴면
		return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400014, bcnmafiacommon.E000400014Caus, bcnmafiacommon.E000400014Msg, nil)
	default:
		// 완료했는지 확인
		if !utility.ContainsStringInSlice(acceptableStep[pMmbStCd], pTargetStep) {
			switch pMmbStCd {
			case bcnmafiamem.Nothing: // 미가입
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400054, bcnmafiacommon.E000400054Caus, bcnmafiacommon.E000400054Msg, nil)
			case bcnmafiamem.Step1Compl:
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400043, bcnmafiacommon.E000400043Caus, bcnmafiacommon.E000400043Msg, errors.New("휴대폰 번호 등록 차례"))
			case bcnmafiamem.Step2Compl:
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400017, bcnmafiacommon.E000400017Caus, bcnmafiacommon.E000400017Msg, errors.New("핀번호 등록 차례"))
			case bcnmafiamem.Step3Compl:
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400015, bcnmafiacommon.E000400015Caus, bcnmafiacommon.E000400015Msg, errors.New("관심분야 등록 차례"))
			case bcnmafiamem.Step4Compl:
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400016, bcnmafiacommon.E000400016Caus, bcnmafiacommon.E000400016Msg, errors.New("닉네임 등록 차례"))
			case bcnmafiamem.StepAllCompl:
				return enc.NewTxSuccess(pMmbInfo, "checkSignUpStep", bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Caus, bcnmafiacommon.E000400045Msg, errors.New("이미 회원가입 완료이므로 로그인 차례"))
			}
		}
	}
	return enc
}

// checkStepAndGetMmbInfoAndGetSocialGearInfoV110 회원정보와 소셜연동정보를 조회하여 가입 단계를 체크
// @Summary : 회원상태코드를 확인하여 프로세스에 맞는 단계가 맞는지 확인.
// @Description : pConditionStep이 회원상태코드와 동일하다면 오류 메시지가 없음.
func checkStepAndGetMmbInfoAndGetSocialGearInfoV110(db *gorm.DB, err error, pMmbRegId string, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo,
	pTargetStepStCd string, pBmlMmbInfo bmlmafiamem.MmbInfo) (enc *utility.ErrNCode) {
	utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "checkStepAndGetMmbInfoAndGetSocialGearInfo --> pTargetStepStCd", pTargetStepStCd)
	// 회원정보와 소셜연동정보를 조회
	enc = getMmbInfoAndSocialGearInfoV110(db, err, pMmbRegId, pMmbInfo, pMsgi)
	if enc != nil {
		utility.PrintLog(pBmlMmbInfo, bcncommon.SystemLogDebug, "checkStepAndGetMmbInfoAndGetSocialGearInfo --> getMmbInfoAndSocialGearInfoV110()", enc.Error())
		return enc
	}

	_ = utility.RecastStruct(pMmbInfo, &pBmlMmbInfo)

	// 가입 단계를 체크
	enc = checkSignUpStepV110(db, pMmbInfo.MmbStCd, pTargetStepStCd, pMmbInfo.Wtddt.Time, pBmlMmbInfo)
	return enc
}

// MmbStplListV110 MEM-01-001 회원 약관 목록 조회
// @Summary :
// @Description :
func MmbStplListV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo) (bmlmafiamem.MmbStplListReply, bool, string, string) {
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
		enc = enc.NewTxSuccess(pMmbInfo, "MmbStplList --> Find(&dbmlStplInfos, &dbmlStplInfos)", bcnmafiacommon.E000400047, bcnmafiacommon.E000400047Caus, bcnmafiacommon.E000400047Msg, err)
		return reply, false, enc.Code(), err.Error()
	}

	reply.StplList = membersTips

	if len(reply.StplList) < 1 || reply.StplList == nil {
		reply.StplList = make([]bmlmafiamem.MmbStp, 0)
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "MmbStplList > reply %+v", reply)

	return reply, true, "", ""
}

// SocCertV110 MEM-02-001 소셜 인증 요청
// @Summary : 클라이언트에서 소셜공급자와 연동하여 엑세스토큰을 받고, 백앤드로 엑세스토큰을 던져 소셜공급자로부터 사용자를 조회한 후 회원가입
// @Description : 카카오, 구글은 엑세스토큰으로 사용자 조회를 하고, 애플은 인증코드로 id토큰을 받아서 디코딩하여 사용자정보를 획득함. 이 때 사용자의 소셜 유니크아이디를 DB에 저장 후 다른 서비스에서 소셜관련 연동시 키로 사용되어짐.
func SocCertV110(pTokenKey string, pMmbInfo *bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.SocCertReq) (
	bmlmafiamem.SocCertReply, bool, string, string) {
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
		mmbProfImg   dbmlmafiamem.MmbProfImg
		msgi         dbmlmafiamem.MmbSocGearInfo
		mmbDvic      dbmlmafiamem.MmbDvic
		mmbStplAgrm  dbmlmafiamem.MmbStplAgrm
		mmbStplAgrms []dbmlmafiamem.MmbStplAgrm
		stpls        []dbmlmafiamem.StplInfo

		rClient    utility.RedisClient
		enc        *utility.ErrNCode
		err, txErr error

		user User
	)

	// 동의항목 확인 - 필수
	if len(pRequest.AgrmStplList) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E000400006, bcnmafiacommon.E000400006Caus, bcnmafiacommon.E000400006Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입단계에서의 토큰은 b토큰 - 회원가입이 완전히 끝나는 핀번호 저장이 완료되어야만 p토큰으로 발행함.
	tokenType = bcnmafiamem.TokenTypeB

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "서버 시간", srvrTime)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 소셜인증
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, *pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 소셜키(소셜아이디)로 회원을 조회
	enc = getMmbInfoNSocialV110(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, *pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> getMmbInfoNSocialV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 이미 회원인 경우
	if len(mmbInfo.MmbRegId) > 0 {
		// 소셜인증요청시에는 가입상태코드가 비어 있어야 가입이 가능하므로 타겟단계는 nothing
		enc = checkJoined(db, bcnmafiamem.Nothing, pMmbInfo)
		// 이미 회원이기 때문에 무조건 enc는 nil일 수 엇음
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> checkJoined()", enc.Code(), enc.Msg())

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
			case bcnmafiamem.Step1Compl, bcnmafiamem.Step2Compl, bcnmafiamem.Step3Compl, bcnmafiamem.Step4Compl:
				// 상태코드 메시지
				err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
					Limit(1).Find(&comCdInfo).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
					enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}

				// -------------3-8. [Redis] 기존 앱세션토큰 삭제
				// -------------3-9. [Redis] 앱세션토큰 저장
				sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, *pMmbInfo)
				if enc != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionTokenV110()", enc.Error())
					return reply, false, enc.Code(), enc.Msg()
				}

				reply.SessTkn = sessTkn
				reply.MmbStCd = mmbInfo.MmbStCd
				reply.MmbNtryStMsg = comCdInfo.RefnValue2

				return reply, true, "", ""
			case bcnmafiamem.StepAllCompl:
				// 회원가입이 완료된 경우 로그인을 안내해야 함.
				enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> checkJoined()", bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Caus, bcnmafiacommon.E000400045Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			default:
				// 이 경우는 있을 수 없으므로 오류 처리
				// bcnmafiamem.Nothing 포함
				enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> checkJoined()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, errors.New(enc.Code()))
				return reply, false, enc.Code(), enc.Msg()
			}
		}
	}

	// -------------3-6. 회원 등록절차
	// -------------3-6-1. [DB] 회원등록 - 회원 정보 저장(*회원등록ID, *회원상태코드 :  MB00500001, *회원번호, 한글성명, 생년월일, 성별코드, 이메일)
	// 회원정보
	mmbInfo.InitMmbInfo()
	mmbInfo.MmbRegId = utility.MakeBizID("M", 5)
	mmbInfo.MmbNtryTypCd = cntnToMmbNtryDvCd[pWebAppTokenInfo.TokenCntnDvCd]
	mmbInfo.MmbStCd = bcnmafiamem.Step1Compl // 소셜인증완료
	mmbInfo.MmbNo = utility.MakeBizNumber("M", 19)
	mmbInfo.Nick = user.NickName
	mmbInfo.KornNm = user.Name
	mmbInfo.Eml = user.Email
	mmbInfo.MmbGrdCd = bcnmafiamem.MmbGrdCommon
	mmbInfo.ActInfoRlseYn = bcnmafiacart.FlagY
	mmbInfo.SysNotiNotcYn = bcnmafiacart.FlagY
	mmbInfo.GoglOtimpRegYn = bcnmafiacart.FlagN
	mmbInfo.StkNotcYn = bcnmafiacart.FlagY
	mmbInfo.Ntrydt = srvrTime

	crdValid = tx.Create(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400018, bcnmafiacommon.E000400018Caus, bcnmafiacommon.E000400018Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400019, bcnmafiacommon.E000400019Caus, bcnmafiacommon.E000400019Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 회원 프로필 이미지 생성
	mmbProfImg.InitMmbProfImg()
	mmbProfImg.ImgResolCd = bcnmafiacart.ImgSize1
	mmbProfImg.MmbRegId = mmbInfo.MmbRegId
	mmbProfImg.Regdt = srvrTime
	mmbProfImg.Regr = mmbInfo.MmbRegId

	crdValid = tx.Create(&mmbProfImg)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400018, bcnmafiacommon.E000400018Caus, bcnmafiacommon.E000400018Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400019, bcnmafiacommon.E000400019Caus, bcnmafiacommon.E000400019Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-6-2. [DB] 회원소셜정보등록 - 회원 소셜 연동 정보 저장(회원등록ID, 회원소셜인증코드 : MB00400001, 소셜연동키)
	// 회원소셜연동정보
	msgi.InitMmbSocGearInfo()
	msgi.MmbRegId = mmbInfo.MmbRegId
	msgi.MmbSocCertCd = providerLoginDvCd[user.Provider]
	msgi.SocGearKy = user.UserID // 소셜연동키 = 소셜사용자아이디
	msgi.Regdt = srvrTime

	crdValid = tx.Create(&msgi)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&msgi) msgi", msgi)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400020, bcnmafiacommon.E000400020Caus, bcnmafiacommon.E000400020Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400021, bcnmafiacommon.E000400021Caus, bcnmafiacommon.E000400021Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 약관 목록 조회
	err = tx.Model(&stpls).Scan(&stpls).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "MmbStplList --> Find(&dbmlStplInfos, &dbmlStplInfos)", bcnmafiacommon.E000400047, bcnmafiacommon.E000400047Caus, bcnmafiacommon.E000400047Msg, err)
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
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Compare(stpls[i].StplRegId, v.StplNo)", bcnmafiacommon.E000400009, bcnmafiacommon.E000400009Caus, bcnmafiacommon.E000400009Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		mmbStplAgrm.AgrmYn = bcnmafiacart.FlagY
		mmbStplAgrm.AgrmDtm = srvrTime
		mmbStplAgrms = append(mmbStplAgrms, mmbStplAgrm)
	}

	crdValid = tx.Create(&mmbStplAgrms)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbStplAgrms) mmbStplAgrms", mmbStplAgrms)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400007, bcnmafiacommon.E000400007Caus, bcnmafiacommon.E000400007Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400008, bcnmafiacommon.E000400008Caus, bcnmafiacommon.E000400008Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)
	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400052, bcnmafiacommon.E000400052Caus, bcnmafiacommon.E000400052Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보. 회원의 디바이스 상태코드를 사용중으로 변경
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400023, bcnmafiacommon.E000400023Caus, bcnmafiacommon.E000400023Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400024, bcnmafiacommon.E000400024Caus, bcnmafiacommon.E000400024Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, *pMmbInfo)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> 3")
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionTokenV110", sessTkn)

	// -------------3-5-3. 기타 상태 메시지 반환
	err = tx.Model(&comCdInfo).
		Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SocCert --> Find(&comCdInfo) mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewTxSuccess(pMmbInfo, "SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue2

	return reply, true, "", ""
}

// CncrnSphrSaveV110 MEM-04-001 관심분야 저장 요청
// @Summary :
// @Description :
func CncrnSphrSaveV110(pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.CncrnSphrSaveReq) (bmlmafiamem.CncrnSphrSaveReply, bool, string, string) {

	var (
		enc        *utility.ErrNCode
		err, txErr error
		tx         *gorm.DB
		crdValid   *gorm.DB
		srvrTime   time.Time

		reply bmlmafiamem.CncrnSphrSaveReply

		mmbInfo       dbmlmafiamem.MmbInfo
		msgi          dbmlmafiamem.MmbSocGearInfo
		comCdInfo     dbmlcommon.ComCdInfo
		mmbCncrnSphr  dbmlmafiamem.MmbCncrnSphr
		mmbCncrnSphrs []dbmlmafiamem.MmbCncrnSphr

		comCds []string
	)

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfoV110(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Step3Compl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CncrnSphrSave --> checkStepAndGetMmbInfoAndGetSocialGearInfoV110", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 관심분야 코드 검사
	comCdInfo.ComCdGrpCd = bcnmafiamem.CdGrpIdConcernsphere
	crdValid = db.Select(`com_cd`).Model(&comCdInfo).Scan(&comCds)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Find(comCdInfos)", bcnmafiacommon.E000400049, bcnmafiacommon.E000400049Caus, bcnmafiacommon.E000400049Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 || len(comCds) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Find(comCdInfos)", bcnmafiacommon.E000400050, bcnmafiacommon.E000400050Caus, bcnmafiacommon.E000400050Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 대상회원의 관심분야공통코드목록을 모두를 다시 생성
	for _, v := range pRequest.CncrnSphrCds {
		// 관심분야코드 검사
		if !utility.ContainsStringInSlice(comCds, v.CncrnSphrCd) {
			enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> ContainsStringInSlice", bcnmafiacommon.E000400051, bcnmafiacommon.E000400051Caus, bcnmafiacommon.E000400051Msg, errors.New("v.CncrnSphrCd : "+v.CncrnSphrCd))
			return reply, false, enc.Code(), enc.Msg()
		}
		mmbCncrnSphr.MmbRegId = mmbInfo.MmbRegId
		mmbCncrnSphr.CncrnSphrCd = v.CncrnSphrCd
		mmbCncrnSphr.Regdt = srvrTime
		mmbCncrnSphrs = append(mmbCncrnSphrs, mmbCncrnSphr)
		mmbCncrnSphr.InitMmbCncrnSphr()
	}

	// upsert
	crdValid = tx.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&mmbCncrnSphrs)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Create(dbmlmafiamem.MmbCncrnSphr{})", bcnmafiacommon.E000400026, bcnmafiacommon.E000400026Caus, bcnmafiacommon.E000400026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Create(dbmlmafiamem.MmbCncrnSphr{})", bcnmafiacommon.E000400027, bcnmafiacommon.E000400027Caus, bcnmafiacommon.E000400027Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 회원상태 변경
	mmbInfo.MmbStCd = bcnmafiamem.Step4Compl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CncrnSphrSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CncrnSphrSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// NickSaveV110 MEM-04-002 닉네임 저장 요청
// @Summary :
// @Description :
func NickSaveV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiamem.NickSaveReqV110) (
	bmlmafiamem.NickSaveReplyV110, bmlmafiamem.MmbInfo, bool, string, string) {

	var (
		enc           *utility.ErrNCode
		err, txErr    error
		tx            *gorm.DB
		crdValid      *gorm.DB
		srvrTime      time.Time
		yn            bool
		sessTkn       string
		failedStrings string
		eml           string
		emlAdd        *mail.Address

		reply bmlmafiamem.NickSaveReplyV110

		mmbInfo         dbmlmafiamem.MmbInfo
		mmbInfoForNick  dbmlmafiamem.MmbInfo
		msgi            dbmlmafiamem.MmbSocGearInfo
		mmbUiSettp      dbmlmafiamem.MmbUiSettp
		mmbUiSettpsTest []dbmlmafiamem.MmbUiSettp
		mmbUiSettps     []dbmlmafiamem.MmbUiSettp

		rClient utility.RedisClient
	)

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfoV110(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Step4Compl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> checkStepAndGetMmbInfoAndGetSocialGearInfoV110", enc.Error())
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 닉네임 길이 검사
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> utf8.RuneCountInString(pRequest.Nick)", utf8.RuneCountInString(pRequest.Nick), len(pRequest.Nick), pRequest.Nick)
	if utf8.RuneCountInString(pRequest.Nick) > nickRuneSizeMax {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> utf8.RuneCountInString(pRequest.Nick)", utf8.RuneCountInString(pRequest.Nick), pRequest.Nick)
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> utf8.RuneCountInString(pRequest.Nick)", bcnmafiacommon.E000400055, bcnmafiacommon.E000400055Caus, bcnmafiacommon.E000400055Msg+" "+failedStrings, err)
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}

	// 상태메시지 길이 검사
	if utf8.RuneCountInString(pRequest.StMsg) > stMsgRuneSizeMax {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> utf8.RuneCountInString(pRequest.StMsg)", utf8.RuneCountInString(pRequest.StMsg), pRequest.StMsg)
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> utf8.RuneCountInString(pRequest.StMsg)", bcnmafiacommon.E000400056, bcnmafiacommon.E000400056Caus, bcnmafiacommon.E000400056Msg+" "+failedStrings, err)
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}

	// 닉네임 유효성 검사
	yn, failedStrings = utility.MatchRegexString(allowNickRegexExp, pRequest.Nick)
	if !yn {
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> utility.MatchRegexString", bcnmafiacommon.E000400053, bcnmafiacommon.E000400053Caus, bcnmafiacommon.E000400053Msg, errors.New("불허문자열 : "+failedStrings))
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}

	// 닉네임 중복 확인
	mmbInfoForNick.Nick = pRequest.Nick
	// 이미 닉네임이 소셜에서 조회된 것으로 들어가 있을 수 있고, 또한 그와 동일한 닉네임을 사용자가 입력했을 수 있으므로 자신의 닉네임은 제외하고 조회함.
	crdValid = db.Where(`mmb_reg_id != ?`, mmbInfo.MmbRegId).Find(&mmbInfoForNick, &mmbInfoForNick)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Select(nick)", bcnmafiacommon.E000400036, bcnmafiacommon.E000400036Caus, bcnmafiacommon.E000400036Msg, err)
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected > 0 {
		// 이미 있는 닉네임
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Select(nick)", bcnmafiacommon.E000400048, bcnmafiacommon.E000400048Caus, bcnmafiacommon.E000400048Msg, err)
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}

	// 소셜에서 수집된 이메일로 기본 설정. 요청정보의 이메일 유효성 검사 후 변경
	eml = mmbInfo.Eml
	if len(pRequest.Eml) > 0 {
		// email 유효성 검사
		emlAdd, err = mail.ParseAddress(pRequest.Eml)
		if err != nil {
			enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> utility.MatchRegexString", bcnmafiacommon.E000400072, bcnmafiacommon.E000400072Caus, bcnmafiacommon.E000400072Msg, errors.New("불허이메일 : "+pRequest.Eml))
			return reply, pMmbInfo, false, enc.Code(), enc.Msg()
		}
		eml = emlAdd.Address
		//var emailRegexp = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
		//if !emailRegexp.MatchString(pRequest.Eml) {
		//	enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> utility.MatchRegexString", bcnmafiacommon.E000400072, bcnmafiacommon.E000400072Caus, bcnmafiacommon.E000400072Msg, errors.New("불허이메일 : "+pRequest.Eml))
		//	return reply, pMmbInfo, false, "", ""
		//}
		//eml = pRequest.Eml
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}

	mmbInfo.Nick = pRequest.Nick
	mmbInfo.StMsg = pRequest.StMsg
	// TODO 소셜에서 수집된 이메일은 무시하고, 새로 받은 이메일로 덮어 씌움. 추후 고객이 자신의 이메일을 알고 싶어 한다라면 이메일 주소를 일부만 노출하는걸로 협의됨. 이메일 재설정(이메일 인증 포함)하는 것도 필요할 듯 함.
	mmbInfo.Eml = eml
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> mmbInfo.StMsg", mmbInfo.StMsg)
	// 회원상태 변경
	mmbInfo.MmbStCd = bcnmafiamem.StepAllCompl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400030, bcnmafiacommon.E000400030Caus, bcnmafiacommon.E000400030Msg, err)
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400031, bcnmafiacommon.E000400031Caus, bcnmafiacommon.E000400031Msg, nil)
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// UI 설정구분코드들의 기본값 목록 조회
	crdValid = tx.Select(`? 				MmbRegId
							, ccidv.com_cd 		UiDvCd
							, ccivalue.com_cd 	UiSettpCd
							, now() 			Regdt
							, ?					Regr`,
		// 회원등록아이디
		mmbInfo.MmbRegId,
		// 등록자
		mmbInfo.MmbRegId,
	).
		// 설정 구분 코드 : 회원 UI 설정구분코드그룹
		Table(`(select * from com_cd_info where com_cd_grp_id = ?) ccidv`, bcnmafiamem.MmbUiSettpCdGrpId).
		// 설정값 조회 : 설정 기본값
		Joins(`inner join (select * from com_cd_info where refn_value_1 = ?) ccivalue
							on ccivalue.prts_com_cd = ccidv.com_cd`, bcnmafiacommon.DefaultValue)
	crdValid = crdValid.Find(&mmbUiSettps)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> Updates(&mmbInfo) mmbInfo", mmbUiSettps)
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400073, bcnmafiacommon.E000400073Caus, bcnmafiacommon.E000400073Msg, err)
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400074, bcnmafiacommon.E000400074Caus, bcnmafiacommon.E000400074Msg, nil)
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 회원의 UI 설정정보를 조회
	mmbUiSettp.MmbRegId = pMmbInfo.MmbRegId
	crdValid = tx.Find(&mmbUiSettpsTest, &mmbUiSettp)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400073, bcnmafiacommon.E000400073Caus, bcnmafiacommon.E000400073Msg, err)
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}
	// 회원의 UI설정정보가 없다면 기본값으로 저장
	if crdValid.RowsAffected < 1 {
		// UI 다크모드 설정정보 기본값 저장
		crdValid = tx.Create(&mmbUiSettps)
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> Updates(&mmbInfo) mmbInfo", mmbUiSettps)
			enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400075, bcnmafiacommon.E000400075Caus, bcnmafiacommon.E000400075Msg, err)
			return reply, pMmbInfo, false, enc.Code(), enc.Msg()
		}
		// 저장한 설정정보 개수가 맞지 않으면
		if crdValid.RowsAffected < int64(len(mmbUiSettps)) {
			enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400076, bcnmafiacommon.E000400076Caus, bcnmafiacommon.E000400076Msg, nil)
			return reply, pMmbInfo, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	} else {
		// 기 가입회원의 가입절차를 강제로 설정하는 경우 여기서 기존 설정은 변경하지 않고, 기본 UI 설정값만 넣어줌
		var (
			mmbUiDefaultSettps []dbmlmafiamem.MmbUiSettp
			isExist            bool
		)
		// UI설정이 회원에 모두 설정되어 있는지 확인
		for _, v := range mmbUiSettps {
			isExist = false
			for _, w := range mmbUiSettpsTest {
				if strings.Compare(w.UiDvCd, v.UiDvCd) == 0 {
					isExist = true
				}
			}
			// 설정구분코드가 없으면 기본값으로 저장
			if !isExist {
				mmbUiDefaultSettps = append(mmbUiDefaultSettps, v)
			}
		}

		if len(mmbUiDefaultSettps) > 0 {
			// UI 설정정보 기본값 저장
			crdValid = tx.Create(&mmbUiDefaultSettps)
			err = crdValid.Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NickSave --> Updates(&mmbInfo) mmbInfo", mmbUiSettps)
				enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400075, bcnmafiacommon.E000400075Caus, bcnmafiacommon.E000400075Msg, err)
				return reply, pMmbInfo, false, enc.Code(), enc.Msg()
			}
			// 저장한 설정정보 개수가 맞지 않으면
			if crdValid.RowsAffected < int64(len(mmbUiDefaultSettps)) {
				enc = enc.NewTxSuccess(pMmbInfo, "NickSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400076, bcnmafiacommon.E000400076Caus, bcnmafiacommon.E000400076Msg, nil)
				return reply, pMmbInfo, false, enc.Code(), enc.Msg()
			}
			crdValid = nil
		}
	}
	crdValid = nil

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// -------------6. 앱세션토큰 삭제
	// -------------6-1. 앱세션토큰 갱신 및 저장
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pMmbInfo.SessionToken, &rClient, err, bcnmafiamem.TokenTypeP, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, pMmbInfo, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbNo = mmbInfo.MmbNo

	return reply, pMmbInfo, true, "", ""
}

// Pin_NoSaveV110 MEM-04-003 핀번호 저장 요청
// @Summary :
// @Description :
func Pin_NoSaveV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.Pin_NoSaveReq) (
	bmlmafiamem.Pin_NoSaveReplyV110, bool, string, string) {

	var (
		enc        *utility.ErrNCode
		err, txErr error
		sessTkn    string
		pinHashStr string
		srvrTime   time.Time
		tx         *gorm.DB
		crdValid   *gorm.DB

		reply bmlmafiamem.Pin_NoSaveReplyV110

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> ParseInt(Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.CnfmPin_No, 10, 64); err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> CParseInt(nfmPin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.Pin_No, pRequest.CnfmPin_No) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> Compare pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave Compare", bcnmafiacommon.E000400071, bcnmafiacommon.E000400071Caus, bcnmafiacommon.E000400071Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfoV110(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Step2Compl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> checkStepAndGetMmbInfoAndGetSocialGearInfoV110", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr

	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = bcnmafiamem.Step3Compl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 핀번호 저장 후 다시 로그인화면으로 넘어가기 때문에 로그인 이력 저장하지 않음
	// -------------5. 로그인 이력 저장
	//enc = saveMmbLgnHistV110(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi)
	//if enc != nil {
	//	tx.Rollback()
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> saveMmbLgnHistV110", enc.Error(), "pWebAppTokenInfo", pWebAppTokenInfo)
	//	return reply, false, enc.Code(), enc.Msg()
	//}

	// -------------6. 앱세션토큰 삭제
	// -------------6-1. 앱세션토큰 갱신 및 저장
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(tx, pTokenKey, &rClient, err, bcnmafiamem.TokenTypeB, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// Pin_NoSaveV120 MEM-04-003 핀번호 저장 요청
// @Summary :
// @Description :
func Pin_NoSaveV120(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.Pin_NoSaveReq) (
	bmlmafiamem.Pin_NoSaveReplyV120, bool, string, string) {

	var (
		enc, encNew *utility.ErrNCode
		err, txErr  error
		sessTkn     string
		pinHashStr  string
		srvrTime    time.Time
		tx          *gorm.DB
		crdValid    *gorm.DB

		reply bmlmafiamem.Pin_NoSaveReplyV120

		pinTknRtn bmlmafiacommon.MakePinTknRtn

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> ParseInt(Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.CnfmPin_No, 10, 64); err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> CParseInt(nfmPin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.Pin_No, pRequest.CnfmPin_No) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> Compare pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave Compare", bcnmafiacommon.E000400071, bcnmafiacommon.E000400071Caus, bcnmafiacommon.E000400071Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfoV110(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Step2Compl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> checkStepAndGetMmbInfoAndGetSocialGearInfoV110", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr

	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = bcnmafiamem.Step3Compl
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "Pin_NoSave --> Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 핀번호 저장 후 다시 로그인화면으로 넘어가기 때문에 로그인 이력 저장하지 않음
	// -------------5. 로그인 이력 저장
	//enc = saveMmbLgnHistV110(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi)
	//if enc != nil {
	//	tx.Rollback()
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> saveMmbLgnHistV110", enc.Error(), "pWebAppTokenInfo", pWebAppTokenInfo)
	//	return reply, false, enc.Code(), enc.Msg()
	//}

	// -------------6. 앱세션토큰 삭제
	// -------------6-1. 앱세션토큰 갱신 및 저장
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(tx, pTokenKey, &rClient, err, bcnmafiamem.TokenTypeB, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.EncConverter(enc, encNew)

	// 핀토큰 생성
	pinTknRtn = utility.MakePinTkn(tx, bmlmafiacommon.MakePinTknParam{
		MmbNo:    mmbInfo.MmbNo,
		MmbRegId: mmbInfo.MmbRegId,
		SessTkn:  sessTkn,
	}, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	reply.MmbNo = mmbInfo.MmbNo
	reply.SessTkn = sessTkn
	reply.PinTkn = pinTknRtn.PinTkn

	return reply, true, "", ""
}

// CphoneCertNoV110 MEM-04-006	휴대폰SMS 인증번호 요청
// @Summary :
// @Description :
func CphoneCertNoV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.CphoneCertNoReq) (
	bmlmafiamem.CphoneCertNoReply, bool, string, string) {
	var (
		authHashKeyStr string // 생성되는 인증키 = SHA512 HASH(소셜인증세션토큰->회원등록ID + 휴대폰번호+인증번호)

		err error

		reply bmlmafiamem.CphoneCertNoReply

		mmbInfo    dbmlmafiamem.MmbInfo
		mmbInfoTmp dbmlmafiamem.MmbInfo
		msgi       dbmlmafiamem.MmbSocGearInfo

		crdValid *gorm.DB
		enc      *utility.ErrNCode
	)

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfoV110(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Step1Compl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CphoneCertNo --> checkStepAndGetMmbInfoAndGetSocialGearInfoV110", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 휴대폰번호 중복 가입 불가
	mmbInfoTmp.CphoneNo = pRequest.CphoneNo
	// 자신의 휴대폰번호를 제외하고 중복 확인 - 물론 최초 가입시 휴대폰이 등록되어 있지 않겠지만....
	crdValid = db.Where(`cphone_no != ?`, mmbInfo.CphoneNo).Find(&mmbInfoTmp, &mmbInfoTmp)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNo --> Find(&mmbInfoTmp, &mmbInfoTmp)", bcnmafiacommon.E000400065, bcnmafiacommon.E000400065Caus, bcnmafiacommon.E000400065Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected > 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNo --> Find(&mmbInfoTmp, &mmbInfoTmp)", bcnmafiacommon.E000400064, bcnmafiacommon.E000400064Caus, bcnmafiacommon.E000400064Msg, errors.New("휴대폰번호의 기 회원등록아이디 : "+mmbInfoTmp.MmbRegId+", nick : "+mmbInfoTmp.Nick))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 인증키 및 인증번호 생성 - 인증번호, 인증키, 인증키의 해시
	authHashKeyStr, enc = sendSMSSimpleCert(db, pTokenKey, mmbInfo.MmbRegId, pRequest.CphoneNo, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.CertReqKy = authHashKeyStr

	return reply, true, "", ""
}

// CphoneCertNoCnfmV110 MEM-04-007	휴대폰SMS 인증번호 확인
// @Summary :
// @Description :
func CphoneCertNoCnfmV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.CphoneCertNoCnfmReq) (
	bmlmafiamem.CphoneCertNoCnfmReply, bool, string, string) {
	var (
		verifySuc      bool
		authHashKeyStr string // 생성된 인증키 = SHA512 HASH(소셜인증세션토큰->회원등록ID + 휴대폰번호+인증번호)

		sessTkn   string // 반환할 세션 토큰
		tokenType string

		err, txErr   error
		tx, crdValid *gorm.DB
		srvrTime     time.Time

		reply bmlmafiamem.CphoneCertNoCnfmReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
		enc     *utility.ErrNCode
	)

	tokenType = bcnmafiamem.TokenTypeB

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfoV110(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Step1Compl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CphoneCertNoCnfm --> checkStepAndGetMmbInfoAndGetSocialGearInfoV110", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 인증번호 검증
	verifySuc, enc = verifySMSSimpleCert(srvrTime, pTokenKey, pMmbInfo, pRequest.CphoneNo, pRequest.CertReqKy, pRequest.CertNo)
	if !verifySuc || enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원정보 저장
	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = bcnmafiamem.Step2Compl
	// 휴대폰번호
	mmbInfo.CphoneNo = pRequest.CphoneNo
	// SMS 인증일
	mmbInfo.SmsCphoneCertDay = srvrTime
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CphoneCertNoCnfm --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNoCnfm --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNoCnfm --> crdValid.RowsAffected", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	// 핀번호 확인 요청에서 최종 p토큰이 생성됨
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CphoneCertNoCnfm --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 인증키를 삭제하는 시점은 모든 처리가 정상적으로 처리된 후 삭제함. 처리도중 오류발생시 다시 인증하도록 함.
	// 인증키를 삭제할 때 오류가 발생하는 경우 보안상 오류로 처리하여 재인증하도록 유도
	err = rClient.DelKey(authHashKeyStr) //time.Minute*1
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CphoneCertNoCnfm --> DelKey(authHashKeyStr)", bcnmafiacommon.E000400060, bcnmafiacommon.E000400060Caus, bcnmafiacommon.E000400060Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// LgnSocCertV110 MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description :
func LgnSocCertV110(pTokenKey string, pMmbInfo *bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.LgnSocCertReq) (
	bmlmafiamem.LgnSocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		err, txErr error
		user       User
		tx         *gorm.DB
		crdValid   *gorm.DB
		srvrTime   time.Time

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

	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, *pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 소셜키(소셜아이디)로 회원을 조회
	enc = getMmbInfoNSocialV110(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, *pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> getMmbInfoNSocialV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> getMmbInfoNSocialV110()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 가입 단계를 체크
	enc = checkJoined(db, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> checkSignUpStep", enc.Code(), enc.Msg())

		// 회원의 상태에 따른 처리
		switch mmbInfo.MmbStCd {
		case bcnmafiamem.Nothing:
			// 회원조회는 실패하지 않았는데, 회원상태코드가 없는 경우로 오류임.
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> checkJoined()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatewithddt:
			if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
				// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
				enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> checkJoined()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, err)
			}
			// E000400013 탈퇴 후 7일 경과되지 않은 회원
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Step1Compl, bcnmafiamem.Step2Compl, bcnmafiamem.Step3Compl, bcnmafiamem.Step4Compl:
			// 상태코드 메시지
			err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
				Limit(1).Find(&comCdInfo).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			// -------------3-8. [Redis] 기존 앱세션토큰 삭제
			// -------------3-9. [Redis] 앱세션토큰 저장
			sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, *pMmbInfo)
			if enc != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> deleteAndMakeAppSessionTokenV110()", enc.Error())
				return reply, false, enc.Code(), enc.Msg()
			}

			reply.SessTkn = sessTkn
			reply.MmbStCd = mmbInfo.MmbStCd
			if strings.Compare(mmbInfo.MmbStCd, bcnmafiamem.Step3Compl) == 0 {
				reply.MmbNtryStMsg = "관심 분야를 등록하세요"
			} else {
				reply.MmbNtryStMsg = comCdInfo.RefnValue2
			}
			return reply, true, "", ""
		case bcnmafiamem.StepAllCompl:
			// 정상회원이면 로그인 진행
		default:
			// 이 경우는 있을 수 없으므로 오류 처리
			// bcnmafiamem.Nothing 포함
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> checkJoined()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, errors.New(enc.Code()))
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	pWebAppTokenInfo.TokenMmbRegID = mmbInfo.MmbRegId
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500003, bcnmafiacommon.E000500003Caus, bcnmafiacommon.E000500003Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500004, bcnmafiacommon.E000500004Caus, bcnmafiacommon.E000500004Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500005, bcnmafiacommon.E000500005Caus, bcnmafiacommon.E000500005Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500006, bcnmafiacommon.E000500006Caus, bcnmafiacommon.E000500006Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewTxSuccess(pMmbInfo, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	// 핀번호 확인 요청에서 최종 p토큰이 생성됨
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, *pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue2

	return reply, true, "", ""
}

// LgnPin_NoCnfmV110 MEM-05-002 로그인 핀번호 확인 요청
// @Summary :
// @Description : 앱의 웨이크업 또는 앱전환 후 사용시 핀번호를 확인하는 API 임과 동시에 로그인 후 핀번호를 확인하여야만 정상 p토큰을 발급해주는 API 임.
func LgnPin_NoCnfmV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.LgnPin_NoCnfmReq) (
	bmlmafiamem.LgnPin_NoCnfmReplyV110, bool, string, string) {
	var (
		enc        *utility.ErrNCode
		err, txErr error
		sessTkn    string // 반환할 세션 토큰
		pinHashStr string

		srvrTime time.Time

		tx       *gorm.DB
		crdValid *gorm.DB

		reply       bmlmafiamem.LgnPin_NoCnfmReplyV110
		uiSettpList []bmlmafiamem.UiSettpListForLgnPin_NoCnfmReq

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo

		rClient utility.RedisClient
	)

	// -------------1. 회원조회 및 회원상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> strconv.ParseInt(pRequest.Pin_No) pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "LgnPin_NoCnfm --> strconv.ParseInt(pRequest.Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if mmbInfo.PinNo != pinHashStr {

		// -------------3-6. [DB] 로그인 이력 저장
		enc = saveMmbLgnHistV110(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo, bcnmafiamem.LgnStPinCertFailed)
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> saveMmbLgnHistV110", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}

		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> MakeHashForSignup mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "LgnPin_NoCnfm --> MakeHashForSignup", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// UI 설정 조회 - 해당회원의 여러 설정정보를 모두 조회하여 배열로 반환
	crdValid = db.Select(`ui_dv_cd UiDvCd
							, ui_settp_cd UiSettpCd`).
		Table(`(select * from mmb_ui_settp where mmb_reg_id = ?) mus`, mmbInfo.MmbRegId).
		Find(&uiSettpList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "LgnPin_NoCnfm --> Find(&uiSettpList)", bcnmafiacommon.E000400058, bcnmafiacommon.E000400058Caus, bcnmafiacommon.E000400058Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> pTokenKey", pTokenKey, "\npTokenInfo", pWebAppTokenInfo, "\npMmbInfo", &mmbInfo, "\npMsgi", &msgi)

	// -------------4. 회원상태 변경 저장
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Pin_NoSave --> Updates(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> Find(&comCdInfo) mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewTxSuccess(pMmbInfo, "LgnPin_NoCnfm --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3-6. [DB] 로그인 이력 저장
	enc = saveMmbLgnHistV110(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo, bcnmafiamem.LgnStSucceed)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> saveMmbLgnHistV110", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, bcnmafiamem.TokenTypeP, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.GoglOtimpRegYn = mmbInfo.GoglOtimpRegYn
	reply.SessTkn = sessTkn
	reply.MmbNo = mmbInfo.MmbNo
	reply.UiSettpList = uiSettpList

	return reply, true, "", ""
}

// AddCountMissedPin 회원의 핀번호 오류횟수 증가 처리
func AddCountMissedPin(db *gorm.DB, pMmbRegId, pMmbNo string, encNew *utility.ErrNCode) {

	var (
		mmbInfo  dbmlmafiamem.MmbInfo
		srvrTime time.Time
		crdValid *gorm.DB
		err      error
	)

	if len(pMmbRegId) < 1 && len(pMmbNo) < 1 {
		encNew.SetTag("AddCountMissedPin --> len(pMmbRegId), len(pMmbNo)").
			SetErrCode(bcnmafiacommon.E000400078, bcnmafiacommon.E000400078Caus, bcnmafiacommon.E000400078Msg).
			Log()
		return
	}

	// 회원조회
	mmbInfo.MmbRegId = pMmbRegId
	mmbInfo.MmbNo = pMmbNo
	crdValid = db.Find(&mmbInfo, &mmbInfo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("AddCountMissedPin --> Find(&mmbInfo, &mmbInfo)").
			SetErrCode(bcnmafiacommon.E000400079, bcnmafiacommon.E000400079Caus, bcnmafiacommon.E000400079Msg).
			Logs(mmbInfo)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("AddCountMissedPin --> Find(&mmbInfo, &mmbInfo)").
			SetErrCode(bcnmafiacommon.E000400080, bcnmafiacommon.E000400080Caus, bcnmafiacommon.E000400080Msg).
			Logs(mmbInfo)
		return
	}
	pMmbRegId = mmbInfo.MmbRegId

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	mmbInfo.MmbRegId = pMmbRegId
	// 로그인 오류횟수 추가
	mmbInfo.LgnErrTcnt = sql.NullInt64{Int64: mmbInfo.LgnErrTcnt.Int64 + 1, Valid: true}
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pMmbRegId, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("AddCountMissedPin --> Updates(&mmbInfo)").
			SetErrCode(bcnmafiacommon.E000400081, bcnmafiacommon.E000400081Caus, bcnmafiacommon.E000400081Msg).
			Logs(mmbInfo)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("AddCountMissedPin --> Updates(&mmbInfo)").
			SetErrCode(bcnmafiacommon.E000400082, bcnmafiacommon.E000400082Caus, bcnmafiacommon.E000400082Msg).
			Logs(mmbInfo)
		return
	}

	return
}

// LgnPin_NoCnfmV120 MEM-05-002 로그인 핀번호 확인 요청
// @Summary :
// @Description : 앱의 웨이크업 또는 앱전환 후 사용시 핀번호를 확인하는 API 임과 동시에 로그인 후 핀번호를 확인하여야만 정상 p토큰을 발급해주는 API 임.
func LgnPin_NoCnfmV120(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.LgnPin_NoCnfmReq) (
	bmlmafiamem.LgnPin_NoCnfmReplyV120, bool, string, string) {
	var (
		enc, encNew *utility.ErrNCode
		err, txErr  error
		sessTkn     string // 반환할 세션 토큰
		pinHashStr  string

		srvrTime time.Time

		tx       *gorm.DB
		crdValid *gorm.DB

		reply         bmlmafiamem.LgnPin_NoCnfmReplyV120
		uiSettpList   []bmlmafiamem.UiSettpListForLgnPin_NoCnfmReq
		makePinTknRtn bmlmafiacommon.MakePinTknRtn

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo

		rClient utility.RedisClient
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// -------------1. 회원조회 및 회원상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		encNew.SetTag("LgnPin_NoCnfmV120 --> ParseInt(pRequest.Pin_No, 10, 64)").
			SetErrCode(bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg).
			SetErr(err).
			Logs(pRequest.Pin_No)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).SetErr(txErr).Log()
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).SetErr(err).Log()
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)
	// 핀번호 불일치
	if mmbInfo.PinNo != pinHashStr {
		// -------------3-6. [DB] 로그인 이력 저장
		enc = saveMmbLgnHistV110(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo, bcnmafiamem.LgnStPinCertFailed)
		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnPin_NoCnfmV120 --> saveMmbLgnHistV110", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}
		// 핀번호 오류 횟수 증가 처리
		AddCountMissedPin(tx, mmbInfo.MmbRegId, mmbInfo.MmbNo, encNew)
		if encNew.ErrCode() != nil {
			return reply, false, encNew.Code(), encNew.Msg()
		}

		// 로그인오류횟수 한도초과시 오류
		if mmbInfo.LgnErrTcnt.Int64 > 4 {
			encNew.SetMode(bcncommon.SystemLogError).
				SetTag("LgnPin_NoCnfmV120 --> Find(&mmbInfo, &mmbInfo)").
				SetErrCode(bcncommon.E000100032, bcncommon.E000100032Caus, bcncommon.E000100032Msg).
				Logs(mmbInfo)
			return reply, false, encNew.Code(), encNew.Msg()
		}

		encNew.SetTag("LgnPin_NoCnfmV120 --> MakeHashForSignup()").
			SetErrCode(bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg).
			Logs("mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// UI 설정 조회 - 해당회원의 여러 설정정보를 모두 조회하여 배열로 반환
	crdValid = tx.Select(`ui_dv_cd UiDvCd
							, ui_settp_cd UiSettpCd`).
		Table(`(select * from mmb_ui_settp where mmb_reg_id = ?) mus`, mmbInfo.MmbRegId).
		Find(&uiSettpList)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("LgnPin_NoCnfmV120 --> Find(&uiSettpList)").
			SetErrCode(bcnmafiacommon.E000400058, bcnmafiacommon.E000400058Caus, bcnmafiacommon.E000400058Msg).
			SetErr(err).
			Logs(mmbInfo.MmbRegId)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	utility.SprintfLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfmV120 --> pTokenKey", pTokenKey, "\npTokenInfo", pWebAppTokenInfo, "\npMmbInfo", &mmbInfo, "\npMsgi", &msgi)

	// -------------4. 회원상태 변경 저장
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	// 로그인 오류횟수 초기화
	mmbInfo.LgnErrTcnt = sql.NullInt64{Int64: 0, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("LgnPin_NoCnfmV120 --> Updates(&mmbInfo)").
			SetErrCode(bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg).
			SetErr(err).
			Logs(mmbInfo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("LgnPin_NoCnfmV120 --> Updates(&mmbInfo)").
			SetErrCode(bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg).
			Logs(mmbInfo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		encNew.SetTag("LgnPin_NoCnfmV120 --> Find(&comCdInfo)").
			SetErrCode(bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg).
			SetErr(err).
			Logs(mmbInfo.MmbStCd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(tx, pTokenKey, &rClient, err, bcnmafiamem.TokenTypeP, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		encNew.SetTag("LgnPin_NoCnfmV120 --> Find(&comCdInfo)").
			SetErrCode(enc.Code(), enc.Name(), enc.Msg()).
			SetErr(enc.Err()).
			Logs(mmbInfo.MmbStCd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 핀토큰 생성
	makePinTknRtn = utility.MakePinTkn(tx, bmlmafiacommon.MakePinTknParam{
		MmbNo:    mmbInfo.MmbNo,
		MmbRegId: mmbInfo.MmbRegId,
		SessTkn:  sessTkn,
	}, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// -------------3-6. [DB] 로그인 이력 저장
	enc = saveMmbLgnHistV110(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo, bcnmafiamem.LgnStSucceed)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "LgnSocCert --> saveMmbLgnHistV110", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.GoglOtimpRegYn = mmbInfo.GoglOtimpRegYn
	reply.SessTkn = sessTkn
	reply.MmbNo = mmbInfo.MmbNo
	reply.PinTkn = makePinTknRtn.PinTkn
	reply.UiSettpList = uiSettpList

	return reply, true, "", ""
}

func DeleteNMakePinTkn(db *gorm.DB, pPinTkn string, rClient *utility.RedisClient, pMakePinTknParam bmlmafiacommon.MakePinTknParam, encNew *utility.ErrNCode) (
	rMakePinTknRtn bmlmafiacommon.MakePinTknRtn) {
	var err error
	// 핀토큰 삭제
	err = rClient.DelKey(pPinTkn)
	if err != nil {
		encNew.SetTag("DeleteNMakePinTkn --> Error to delete redis pPinTkn").
			SetErrCode(bcnmafiacommon.E000400004, bcnmafiacommon.E000400004Caus, bcnmafiacommon.E000400004Msg).
			SetErr(err).Log()
	}

	// 핀토큰 생성
	rMakePinTknRtn = utility.MakePinTkn(db, pMakePinTknParam, encNew)
	return
}

func DeleteNMakePinCertSessTkn(db *gorm.DB, pPinertSessTkn string, rClient *utility.RedisClient, pMakePinCertSessTknParam bmlmafiacommon.MakePinCertSessTknParam, encNew *utility.ErrNCode) (
	rMakePinCertSessTknRtn bmlmafiacommon.MakePinCertSessTknRtn) {
	var err error
	// 핀토큰 삭제
	err = rClient.DelKey(pPinertSessTkn)
	if err != nil {
		encNew.SetTag("DeleteNMakePinTkn --> Error to delete redis pPinertSessTkn").
			SetErrCode(bcnmafiacommon.E000400004, bcnmafiacommon.E000400004Caus, bcnmafiacommon.E000400004Msg).
			SetErr(err).Log()
	}

	// 핀토큰 생성
	rMakePinCertSessTknRtn = utility.MakePinCertSessTkn(db, pMakePinCertSessTknParam, encNew)
	return
}

// LgnPinNoPinTknCnfm MEM-05-004 로그인 핀번호 핀토큰 확인 요청
// @Summary :
// @Description : 앱의 웨이크업 또는 앱전환 후 사용시 핀번호를 확인하는 API 임과 동시에 로그인 후 핀번호를 확인하여야만 정상 p토큰을 발급해주는 API 임.
func LgnPinNoPinTknCnfm(db *gorm.DB, pRequest *bmlmafiamem.LgnPinNoPinTknCnfmReq) gin.H {

	var (
		enc, encNew *utility.ErrNCode
		err, txErr  error
		sessTkn     string // 반환할 세션 토큰
		pinHashStr  string

		tx       *gorm.DB
		crdValid *gorm.DB

		reply         bmlmafiamem.LgnPinNoPinTknCnfmReply
		uiSettpList   []bmlmafiamem.UiSettpListForLgnPin_NoCnfmReq
		makePinTknRtn bmlmafiacommon.MakePinTknRtn
		bmlMmbInfo    bmlmafiamem.MmbInfo

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
	)

	encNew = utility.NewEnc(bmlMmbInfo, bcncommon.SystemLogDebug)

	// 회원정보조회
	mmbInfo.MmbNo = pRequest.MmbNo
	crdValid = db.Find(&mmbInfo, &mmbInfo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("LgnPinNoPinTknCnfm --> Find(&mmbInfo, &mmbInfo)").
			SetErrCode(bcnmafiacommon.E000400079, bcnmafiacommon.E000400079Caus, bcnmafiacommon.E000400079Msg).
			Logs(mmbInfo)
		return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("LgnPinNoPinTknCnfm --> Find(&mmbInfo, &mmbInfo)").
			SetErrCode(bcnmafiacommon.E000400080, bcnmafiacommon.E000400080Caus, bcnmafiacommon.E000400080Msg).
			Logs(mmbInfo)
		return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
	}
	crdValid = nil

	// 로그인오류횟수 한도초과시 오류
	if mmbInfo.LgnErrTcnt.Int64 > 4 {
		encNew.SetMode(bcncommon.SystemLogError).
			SetTag("LgnPinNoPinTknCnfm --> Find(&mmbInfo, &mmbInfo)").
			SetErrCode(bcncommon.E000100032, bcncommon.E000100032Caus, bcncommon.E000100032Msg).
			Logs(mmbInfo)
		return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
	}

	// -------------1. 회원조회 및 회원상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, mmbInfo.MmbRegId, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, bmlMmbInfo)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
	}

	_ = utility.RecastStruct(mmbInfo, &bmlMmbInfo)

	// 핀번호 포맷 확인
	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		encNew.SetTag("LgnPinNoPinTknCnfm --> ParseInt(pRequest.Pin_No, 10, 64)").
			SetErrCode(bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg).
			SetErr(err).
			Logs(pRequest.Pin_No)
		return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bmlMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(bmlMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(bmlMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(bmlMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return utility.MakeHResultInfo(encNew.Code(), encNew.Msg())
	}

	// UI 설정 조회 - 해당회원의 여러 설정정보를 모두 조회하여 배열로 반환
	crdValid = tx.Select(`ui_dv_cd UiDvCd
							, ui_settp_cd UiSettpCd`).
		Table(`(select * from mmb_ui_settp where mmb_reg_id = ?) mus`, mmbInfo.MmbRegId).
		Find(&uiSettpList)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("LgnPinNoPinTknCnfm --> Find(&uiSettpList)").
			SetErrCode(bcnmafiacommon.E000400058, bcnmafiacommon.E000400058Caus, bcnmafiacommon.E000400058Msg).
			SetErr(err).
			Logs(mmbInfo.MmbRegId)
		return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
	}
	crdValid = nil

	// UI 설정 정보를 포함하여 응답
	reply.UiSettpList = uiSettpList

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	var (
		pinTknInfoInRedis           bmlmafiacommon.PinTknInfo
		pinTknInRedisPinCertSessTkn string
		sessTknDecryptInfo          bmlmafiacommon.WebAppTokenInfo
		sessTknInRedisPinTkn        string
	)

	// 회원의 핀번호 오류 횟수가 0인지 확인
	if mmbInfo.LgnErrTcnt.Int64 > 0 {
		// 한번이라도 핀번호가 틀린 적이 있다면 핀인증세션토큰이 필수임.
		// 만약 고의로 본인이 아닌 누군가가 핀인증세션토큰 없이 오류를 5회까지 범하게 되면, 계정 본인도 역시 더이상 핀토큰을 사용할 수 없으므로 소셜로그인하여야 함.
		// 0보다 크면 핀인증세션토큰이 있어야만 함
		if len(pRequest.PinCertSessTkn) < 1 {
			encNew.SetTag("LgnPinNoPinTknCnfm --> len(pRequest.PinCertSessTkn) < 0").
				SetErrCode(bcnmafiacommon.E000500013, bcnmafiacommon.E000500013Caus, bcnmafiacommon.E000500013Msg).
				Logs(pRequest.PinCertSessTkn)
			return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
		}

		// 이 때, 핀인증세션토큰을 레디스로부터 핀인증세션토큰정보를 가져옴
		pinTknInRedisPinCertSessTkn, pinTknInfoInRedis = utility.GetPinTknInfoFromPinCertSessTknAtRedis(pRequest.PinCertSessTkn, &rClient, encNew)
		if encNew.ErrCode() != nil {
			// 핀인증세션토큰의 문제이므로 오류
			return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
		}
		// 핀인증세션토큰정보의 핀토큰이 요청정보의 핀토큰과 일치하는지 확인
		if !IsSame(pRequest.PinTkn, pinTknInRedisPinCertSessTkn) {
			// 토큰 체크시 오류
			// -------------3-6. [DB] 로그인 이력 저장
			enc := saveMmbLgnHistV110(tx, err, bmlmafiacommon.WebAppTokenInfo{}, srvrTime, &mmbInfo, &msgi, bmlMmbInfo, bcnmafiamem.LgnStPinCertFailed)
			if enc != nil {
				utility.PrintLog(bmlmafiamem.MmbInfo{}, bcncommon.SystemLogDebug, "LgnPinNoPinTknCnfm --> saveMmbLgnHistV110", enc.Error())
				utility.EncConverter(enc, encNew)
				encNew.SetErr(err)
				return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
			}

			encNew.SetTag("LgnPinNoPinTknCnfm --> !IsSame(pRequest.PinTkn, pinTknInRedisPinCertSessTkn)").
				SetErrCode(bcncommon.E000100033, bcncommon.E000100033Caus, bcncommon.E000100033Msg).
				Logs(pRequest.PinTkn, pinTknInRedisPinCertSessTkn, pinTknInfoInRedis)

			return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
		}
	} else
	// 로그인 이후 최초 1회 핀번호 오류 후 시도시에는 핀인증세션토큰이 없어야 함.
	if mmbInfo.LgnErrTcnt.Int64 == 0 {
		// 핀번호 오류가 전혀 없는데, 핀인증세션토큰을 보내주는 경우 오류
		if len(pRequest.PinCertSessTkn) > 0 {
			encNew.SetTag("LgnPinNoPinTknCnfm --> len(pRequest.PinCertSessTkn) > 0").
				SetErrCode(bcnmafiacommon.E000400078, bcnmafiacommon.E000400078Caus, bcnmafiacommon.E000400078Msg).
				Logs(pRequest.PinCertSessTkn)
			return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
		}
	}

	// 0인데 핀인증세션토큰이 있는 것은 무시하고 요청정보의 핀토큰을 레디스에서 조회하고 핀토큰정보를 가져옴
	sessTknInRedisPinTkn, sessTknDecryptInfo = utility.GetPTknFromPinTknAtRedis(pRequest.PinTkn, &rClient, encNew)
	if encNew.ErrCode() != nil {
		// 핀토큰의 문제이므로 오류
		return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
	}
	// 핀토큰의 세션토큰을 복호화하여 회원정보가 회원번호와 일치하는지 확인
	if !IsSame(mmbInfo.MmbRegId, sessTknDecryptInfo.TokenMmbRegID) {
		// 토큰 체크시 오류
		// -------------3-6. [DB] 로그인 이력 저장
		enc := saveMmbLgnHistV110(tx, err, bmlmafiacommon.WebAppTokenInfo{}, srvrTime, &mmbInfo, &msgi, bmlMmbInfo, bcnmafiamem.LgnStPinCertFailed)
		if enc != nil {
			utility.PrintLog(bmlmafiamem.MmbInfo{}, bcncommon.SystemLogDebug, "LgnPinNoPinTknCnfm --> saveMmbLgnHistV110", enc.Error())
			utility.EncConverter(enc, encNew)
			encNew.SetErr(err)
			return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
		}

		encNew.SetTag("LgnPinNoPinTknCnfm --> !IsSame(pRequest.PinTkn, pinTknInRedisPinCertSessTkn)").
			SetErrCode(bcncommon.E000100034, bcncommon.E000100034Caus, bcncommon.E000100034Msg).
			Logs(mmbInfo.MmbRegId, sessTknDecryptInfo.TokenMmbRegID, sessTknDecryptInfo)

		return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
	}

	// 핀번호 일치여부 확인
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)
	// 핀번호 불일치
	if mmbInfo.PinNo != pinHashStr {
		// 핀번호 오류 횟수 증가 처리 - 핀번호가 틀렸을 경우만 카운팅됨. 즉, 핀인증세션토큰은 정상인 것이 기본조건
		AddCountMissedPin(tx, mmbInfo.MmbRegId, mmbInfo.MmbNo, encNew)
		if encNew.ErrCode() != nil {
			return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
		}

		// 로그인이력 저장, 핀인증세션토큰 생성 후 반환데이터(핀인증세션토큰) 생성
		reply = failedCertPostProcessing(db, rClient, srvrTime, pRequest, mmbInfo, msgi, bmlMmbInfo, encNew)
		// 에러는 처리 후 encNew에 포함됨
		if encNew.ErrCode() != nil {
			// 핀인증세션토큰을 발급할 수 없으므로 오류
			return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
		}

		// UI 설정 정보를 포함하여 응답
		reply.UiSettpList = uiSettpList

		encNew.SetTag("LgnPinNoPinTknCnfm --> MakeHashForSignup()").
			SetErrCode(bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg).
			Logs("mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		return utility.AppendD(utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg()), reply)
	}

	// ----------- 핀번호 인증이 성공하면 세션토큰들 갱신

	// 세션토큰 생성
	// 세션토큰 삭제
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(tx, sessTknInRedisPinTkn, &rClient, err, bcnmafiamem.TokenTypeP, sessTknDecryptInfo, &mmbInfo, &msgi, bmlMmbInfo)
	if enc != nil {
		encNew.SetTag("LgnPinNoPinTknCnfm --> Find(&comCdInfo)").
			SetErrCode(enc.Code(), enc.Name(), enc.Msg()).
			SetErr(enc.Err()).
			Logs(mmbInfo.MmbStCd)
		return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
	}

	// 핀토큰 생성
	// 핀토큰 삭제
	makePinTknRtn = DeleteNMakePinTkn(tx, pRequest.PinTkn, &rClient, bmlmafiacommon.MakePinTknParam{
		MmbNo:    mmbInfo.MmbNo,
		MmbRegId: mmbInfo.MmbRegId,
		SessTkn:  sessTkn,
	}, encNew)
	if encNew.ErrCode() != nil {
		return utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError, encNew.Code(), encNew.Msg())
	}

	// 핀인증세션토큰 삭제 - 성공시에는 반환하지 않음
	err = rClient.DelKey(pRequest.PinCertSessTkn)
	if err != nil {
		encNew.SetTag("DeleteNMakePinTkn --> Error to delete redis pPinertSessTkn").
			SetErrCode(bcnmafiacommon.E000400004, bcnmafiacommon.E000400004Caus, bcnmafiacommon.E000400004Msg).
			SetErr(err).Log()
	}
	// 핀인증세션토큰은 다시 생성하지 않음
	//rMakePinCertSessTknRtn, encNew = DeleteNMakePinCertSessTkn(tx, pRequest.PinCertSessTkn, &rClient, bmlmafiacommon.MakePinCertSessTknParam{
	//	MmbNo:    mmbInfo.MmbNo,
	//	MmbRegId: mmbInfo.MmbRegId,
	//	PinTkn:   pRequest.PinTkn,
	//	ErrTcnt:  mmbInfo.LgnErrTcnt,
	//})
	//if encNew.ErrCode() != nil {
	//	return utility.MakeHResultCustomInfo(encNew.Code(), encNew.Msg())
	//}

	// 성공시 회원번호, 핀토큰, 세션토큰 반환
	reply.GoglOtimpRegYn = mmbInfo.GoglOtimpRegYn
	reply.SessTkn = sessTkn
	reply.MmbNo = mmbInfo.MmbNo
	reply.PinTkn = makePinTknRtn.PinTkn
	reply.PinCertSessTkn = ""

	return utility.AppendD(utility.MakeHResultInfo("", ""), reply)
}

// failedCertPostProcessing 로그인 이력 핀번호 오류 저장, 핀인증세션토큰 삭제 후 재생성
func failedCertPostProcessing(tx *gorm.DB, rClient utility.RedisClient, srvrTime time.Time, pRequest *bmlmafiamem.LgnPinNoPinTknCnfmReq,
	mmbInfo dbmlmafiamem.MmbInfo, msgi dbmlmafiamem.MmbSocGearInfo, bmlMmbInfo bmlmafiamem.MmbInfo, encNew *utility.ErrNCode) (reply bmlmafiamem.LgnPinNoPinTknCnfmReply) {
	var (
		err error
	)

	// -------------3-6. [DB] 로그인 이력 저장
	enc := saveMmbLgnHistV110(tx, err, bmlmafiacommon.WebAppTokenInfo{}, srvrTime, &mmbInfo, &msgi, bmlMmbInfo, bcnmafiamem.LgnStPinCertFailed)
	if enc != nil {
		utility.PrintLog(bmlmafiamem.MmbInfo{}, bcncommon.SystemLogDebug, "LgnSocCert --> saveMmbLgnHistV110", enc.Error())
		utility.EncConverter(enc, encNew)
		encNew.SetErr(err)
		return
	}

	// 핀인증세션토큰 삭제 후 재생성
	rMakePinCertSessTknRtn := DeleteNMakePinCertSessTkn(tx, pRequest.PinCertSessTkn, &rClient, bmlmafiacommon.MakePinCertSessTknParam{
		MmbNo:    mmbInfo.MmbNo,
		MmbRegId: mmbInfo.MmbRegId,
		PinTkn:   pRequest.PinTkn,
		ErrTcnt:  mmbInfo.LgnErrTcnt.Int64,
	}, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 실패시 핀인증세션토큰만 반환
	reply.GoglOtimpRegYn = mmbInfo.GoglOtimpRegYn
	reply.SessTkn = ""
	reply.MmbNo = mmbInfo.MmbNo
	reply.PinTkn = ""
	reply.PinCertSessTkn = rMakePinCertSessTknRtn.PinCertSessTkn

	return
}

// PinNoChgPinCertV110 MEM-17-001 핀 번호 변경 핀 인증
// @Summary :
// @Description : 로그인 상태에서의 호출
func PinNoChgPinCertV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.PinNoChgPinCertReq) (
	bmlmafiamem.PinNoChgSocCertCertReply, bool, string, string) {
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
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> getMmbInfoAndSocialGearInfoV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> ParseInt(pRequest.Pin_No) pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgPinCert ParseInt(pRequest.Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> Compare mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgPinCert --> MakeHashForSignup", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoChgPinCertV120 MEM-17-001 핀 번호 변경 핀 인증
// @Summary :
// @Description : 로그인 상태에서의 호출
func PinNoChgPinCertV120(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.PinNoChgPinCertReq) (
	bmlmafiamem.PinNoChgSocCertCertReplyV120, bool, string, string) {
	var (
		pinHashStr string

		reply bmlmafiamem.PinNoChgSocCertCertReplyV120

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		enc *utility.ErrNCode
		err error
	)

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> getMmbInfoAndSocialGearInfoV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> ParseInt(pRequest.Pin_No) pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgPinCert ParseInt(pRequest.Pin_No)", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgPinCert --> Compare mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgPinCert --> MakeHashForSignup", bcnmafiacommon.E000400038, bcnmafiacommon.E000400038Caus, bcnmafiacommon.E000400038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// PinNoChgSaveV110 MEM-17-002 핀번호 변경 저장
// @Summary :
// @Description :
func PinNoChgSaveV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.PinNoChgSaveReq) (
	bmlmafiamem.PinNoChgSaveReply, bool, string, string) {
	var (
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		enc        *utility.ErrNCode
		err, txErr error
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
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> getMmbInfoAndSocialGearInfoV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.ChgPin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "PinNoChgSave --> ParseInt() pRequest.Pin_No", pRequest.ChgPin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.ChgPin_NoCnfm, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "PinNoChgSave --> ParseInt() pRequest.Pin_No", pRequest.ChgPin_NoCnfm)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.ChgPin_No, pRequest.ChgPin_NoCnfm) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Compare() pRequest.Pin_No", pRequest.ChgPin_No, "pRequest.CnfmPin_No", pRequest.ChgPin_NoCnfm)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Compare()", bcnmafiacommon.E000400071, bcnmafiacommon.E000400071Caus, bcnmafiacommon.E000400071Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.ChgPin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Compare()", bcnmafiacommon.E000400046, bcnmafiacommon.E000400046Caus, bcnmafiacommon.E000400046Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Model(&mmbInfo).Updates(mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> Updates(mmbInfo)", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Updates(mmbInfo)", bcnmafiacommon.E000400033, bcnmafiacommon.E000400033Caus, bcnmafiacommon.E000400033Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Updates(mmbInfo)", bcnmafiacommon.E000400034, bcnmafiacommon.E000400034Caus, bcnmafiacommon.E000400034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoChgSaveV120 MEM-17-002 핀번호 변경 저장
// @Summary :
// @Description :
func PinNoChgSaveV120(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.PinNoChgSaveReq) (
	bmlmafiamem.PinNoChgSaveReplyV120, bool, string, string) {
	var (
		enc        *utility.ErrNCode
		err, txErr error
		pinHashStr string
		srvrTime   time.Time
		tx         *gorm.DB
		crdValid   *gorm.DB

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		reply bmlmafiamem.PinNoChgSaveReplyV120
	)

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> getMmbInfoAndSocialGearInfoV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.ChgPin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "PinNoChgSave --> ParseInt() pRequest.Pin_No", pRequest.ChgPin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if _, err = strconv.ParseInt(pRequest.ChgPin_NoCnfm, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogDebug, "PinNoChgSave --> ParseInt() pRequest.Pin_No", pRequest.ChgPin_NoCnfm)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.ChgPin_No, pRequest.ChgPin_NoCnfm) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Compare() pRequest.Pin_No", pRequest.ChgPin_No, "pRequest.CnfmPin_No", pRequest.ChgPin_NoCnfm)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Compare()", bcnmafiacommon.E000400071, bcnmafiacommon.E000400071Caus, bcnmafiacommon.E000400071Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.ChgPin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Compare()", bcnmafiacommon.E000400046, bcnmafiacommon.E000400046Caus, bcnmafiacommon.E000400046Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Model(&mmbInfo).Updates(mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoChgSave --> Updates(mmbInfo)", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Updates(mmbInfo)", bcnmafiacommon.E000400033, bcnmafiacommon.E000400033Caus, bcnmafiacommon.E000400033Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoChgSave --> Updates(mmbInfo)", bcnmafiacommon.E000400034, bcnmafiacommon.E000400034Caus, bcnmafiacommon.E000400034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// GoglOtimpChgSocCertCnfmV110 MEM-21-001 구글 OTP 변경 소셜 인증 확인
// @Summary :
// @Description :
func GoglOtimpChgSocCertCnfmV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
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

	tokenType = bcnmafiamem.TokenTypeP

	// 소셜 회원정보 조회
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
	enc = getMmbInfoNSocialV110(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> getMmbInfoNSocialV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> getMmbInfoNSocialV110", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청자와 소셜로그인한 사람 일치 여부
	if strings.Compare(mmbInfo.MmbRegId, pMmbInfo.MmbRegId) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> Compare(mbInfo.MmbRegId, pMmbInfo.MmbRegId)", mmbInfo.MmbRegId, pMmbInfo.MmbRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> Compare(mbInfo.MmbRegId, pMmbInfo.MmbRegId)", bcnmafiacommon.E000400011, bcnmafiacommon.E000400011Caus, bcnmafiacommon.E000400011Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입 단계를 체크
	enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.StepAllCompl, mmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> checkSignUpStep", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청회원번호와 소셜인증한 회원정보를 확인 후 일치하지 않으면 오류
	if strings.Compare(mmbInfo.MmbNo, pRequest.MmbNo) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> Compare() mmbInfo.MmbNo, pRequest.MmbNo", mmbInfo.MmbNo, pRequest.MmbNo)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> Compare()", bcnmafiacommon.E000400044, bcnmafiacommon.E000400044Caus, bcnmafiacommon.E000400044Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// GoglOtimpChgSocCertCnfmV120 MEM-21-001 구글 OTP 변경 소셜 인증 확인
// @Summary :
// @Description :
func GoglOtimpChgSocCertCnfmV120(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.GoglOtimpChgSocCertCnfmReq) (bmlmafiamem.GoglOtimpChgSocCertCnfmReplyV120, bool, string, string) {

	var (
		reply          bmlmafiamem.GoglOtimpChgSocCertCnfmReplyV120
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		enc *utility.ErrNCode

		//user goth.User
		user User
	)

	// 소셜 회원정보 조회
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
	enc = getMmbInfoNSocialV110(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> getMmbInfoNSocialV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> getMmbInfoNSocialV110", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청자와 소셜로그인한 사람 일치 여부
	if strings.Compare(mmbInfo.MmbRegId, pMmbInfo.MmbRegId) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> Compare(mbInfo.MmbRegId, pMmbInfo.MmbRegId)", mmbInfo.MmbRegId, pMmbInfo.MmbRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> Compare(mbInfo.MmbRegId, pMmbInfo.MmbRegId)", bcnmafiacommon.E000400011, bcnmafiacommon.E000400011Caus, bcnmafiacommon.E000400011Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입 단계를 체크
	enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.StepAllCompl, mmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> checkSignUpStep", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청회원번호와 소셜인증한 회원정보를 확인 후 일치하지 않으면 오류
	if strings.Compare(mmbInfo.MmbNo, pRequest.MmbNo) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> Compare() mmbInfo.MmbNo, pRequest.MmbNo", mmbInfo.MmbNo, pRequest.MmbNo)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgSocCertCnfm --> Compare()", bcnmafiacommon.E000400044, bcnmafiacommon.E000400044Caus, bcnmafiacommon.E000400044Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// GoglPtimpChgPinNoCnfmV110 MEM-21-002 구글 OTP 변경 핀번호 확인
// @Summary :
// @Description :
func GoglPtimpChgPinNoCnfmV110(pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.GoglPtimpChgPinNoCnfmReq) (
	bmlmafiamem.GoglPtimpChgPinNoCnfmReply, bool, string, string) {
	var (
		enc        *utility.ErrNCode
		err        error
		pinHashStr string

		reply bmlmafiamem.GoglPtimpChgPinNoCnfmReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglPtimpChgPinNoCnfm --> getMmbInfoAndSocialGearInfoV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglPtimpChgPinNoCnfm --> ParseInt() pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglPtimpChgPinNoCnfm --> ParseInt()", bcnmafiacommon.E000400032, bcnmafiacommon.E000400032Caus, bcnmafiacommon.E000400032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglPtimpChgPinNoCnfm --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglPtimpChgPinNoCnfm --> Compare()", bcnmafiacommon.E000400071, bcnmafiacommon.E000400071Caus, bcnmafiacommon.E000400071Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// GoglOtimpChgKyInqV110 MEM-21-003 Google OTP 변경 키 조회
// @Summary :
// @Description :
func GoglOtimpChgKyInqV110(pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB) (bmlmafiamem.GoglOtimpChgKyInqReply, bool, string, string) {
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

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgKyInq --> getMmbInfoAndSocialGearInfoV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 3. OTP 키 생성
	key, err = totp.Generate(totp.GenerateOpts{
		Issuer:      bcnmafiamem.MafiaDomain,
		AccountName: mmbInfo.Eml,
		Algorithm:   otp.AlgorithmSHA512,
	})
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgKyInq --> totp.Generate() mmbInfo.Eml", mmbInfo.Eml)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgKyInq --> totp.Generate()", bcnmafiacommon.E000400041, bcnmafiacommon.E000400041Caus, bcnmafiacommon.E000400041Msg, err)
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgKyInq --> Updates(&mmbInfo)", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgKyInq --> Updates(&mmbInfo)", bcnmafiacommon.E000400039, bcnmafiacommon.E000400039Caus, bcnmafiacommon.E000400039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgKyInq --> Updates(&mmbInfo)", bcnmafiacommon.E000400040, bcnmafiacommon.E000400040Caus, bcnmafiacommon.E000400040Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	reply.GoglOtimpKy = mmbInfo.ChgGoglOtimpKy
	reply.MmbNo = mmbInfo.MmbNo

	return reply, true, "", ""
}

// GoglOtimpChgCertV110 MEM-21-004 구글 OTP 변경 인증
// @Summary :
// @Description :
func GoglOtimpChgCertV110(pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.GoglOtimpChgCertReq) (
	bmlmafiamem.GoglOtimpChgCertReply, bool, string, string) {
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

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgCert --> getMmbInfoAndSocialGearInfoV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.ChgGoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgCert --> totp.Validate() mmbInfo.GoglOtimpKy", mmbInfo.ChgGoglOtimpKy)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OTP Invalid passcode!")
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgCert --> totp.Validate()", bcnmafiacommon.E000400042, bcnmafiacommon.E000400042Caus, bcnmafiacommon.E000400042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// OTP 키 조회시 임시컬럼에 저장 후 인증완료되면 본래의 컬럼에 복제
	mmbInfo.GoglOtimpKy = mmbInfo.ChgGoglOtimpKy
	mmbInfo.GoglOtimpRegYn = bcnmafiacart.FlagY
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GoglOtimpChgCert --> Updates(&mmbInfo)", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400039, bcnmafiacommon.E000400039Caus, bcnmafiacommon.E000400039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "GoglOtimpChgCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400040, bcnmafiacommon.E000400040Caus, bcnmafiacommon.E000400040Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// PinNoLostRegSocCertV110 MEM-22-001 핀 번호 분실 등록 소셜 인증
// @Summary :
// @Description : 로그인시 핀번호 입력 때 핀번호 분실 프로세스이므로, 사용자 정보 없이 소셜로 사용자 조회하여 인증하는 절차
func PinNoLostRegSocCertV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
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
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.UserID) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostRegSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(user.Email) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostRegSocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
	enc = getMmbInfoNSocialV110(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegSocCert --> getMmbInfoNSocialV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostRegSocCert --> getMmbInfoNSocialV110", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입 단계를 체크
	enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.StepAllCompl, mmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegSocCert --> checkSignUpStep", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegSocCert --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoLostRegGoglOtimpCertV110 MEM-22-002 핀 번호 분실 등록 구글 OTP 인증
// @Summary :
// @Description :
func PinNoLostRegGoglOtimpCertV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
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

	tokenType = bcnmafiamem.TokenTypeB

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegGoglOtimpCert --> getMmbInfoAndSocialGearInfoV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegGoglOtimpCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegGoglOtimpCert --> totp.Validate() mmbInfo.GoglOtimpKy", mmbInfo.GoglOtimpKy)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OTP Invalid passcode!")
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostRegGoglOtimpCert --> totp.Validate()", bcnmafiacommon.E000400042, bcnmafiacommon.E000400042Caus, bcnmafiacommon.E000400042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostRegGoglOtimpCert --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoLostSaveV110 MEM-22-003 핀번호 분실 저장
// @Summary : 로그인시 핀번호를 분실하였을 때, 인증을 통해 핀번호를 변경하는 절차 중 마지막 단계임 - MEM-05-001 로그인 소셜 인증 요청 의 세션토큰으로만 이용할 수 있는 API임에 유의
// @Description : 최종 간편인증으로 구현되었으며, MEM-22-004	핀번호 분실 휴대폰는 인증번호 요청 으로 인증번호 요청하여 최종 핀번호 저장함.
// 인증 변경이력
// 1. SMS 본인인증
// 2. OTP 인증
// 3. 소셜인증
// 4. SMS 간편인증
func PinNoLostSaveV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.PinNoLostSaveReq) (bmlmafiamem.PinNoLostSaveReply, bool, string, string) {
	var (
		verifySuc  bool
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		enc        *utility.ErrNCode
		err, txErr error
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

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostCphoneCertNo --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 인증번호 검증 - 토큰에는 이미 MEM-05-001 로그인 소셜 인증 요청 에서 회원정보가 들어 있음
	verifySuc, enc = verifySMSSimpleCert(srvrTime, pTokenKey, pMmbInfo, pRequest.CphoneNo, pRequest.CertReqKy, pRequest.CertNo)
	if !verifySuc || enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Compare(mmbInfo.PinNo)", bcnmafiacommon.E000400046, bcnmafiacommon.E000400046Caus, bcnmafiacommon.E000400046Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Updates(mmbInfo)", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Updates(mmbInfo)", bcnmafiacommon.E000400033, bcnmafiacommon.E000400033Caus, bcnmafiacommon.E000400033Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Updates(mmbInfo)", bcnmafiacommon.E000400034, bcnmafiacommon.E000400034Caus, bcnmafiacommon.E000400034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-6. [DB] 로그인 이력 저장
	enc = saveMmbLgnHistV110(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo, bcnmafiamem.LgnStSucceed)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> saveMmbLgnHistV110", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)
	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Find(&mmbDvic)", bcnmafiacommon.E000400052, bcnmafiacommon.E000400052Caus, bcnmafiacommon.E000400052Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Create(&mmbDvic)", bcnmafiacommon.E000400023, bcnmafiacommon.E000400023Caus, bcnmafiacommon.E000400023Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Create(&mmbDvic)", bcnmafiacommon.E000400024, bcnmafiacommon.E000400024Caus, bcnmafiacommon.E000400024Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionTokenV110(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> deleteAndMakeAppSessionTokenV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.GoglOtimpRegYn = mmbInfo.GoglOtimpRegYn
	reply.SessTkn = sessTkn
	reply.MmbNo = mmbInfo.MmbNo

	return reply, true, "", ""
}

// PinNoLostSaveV120 MEM-22-003 핀번호 분실 저장
// @Summary : 로그인시 핀번호를 분실하였을 때, 인증을 통해 핀번호를 변경하는 절차 중 마지막 단계임 - MEM-05-001 로그인 소셜 인증 요청 의 세션토큰으로만 이용할 수 있는 API임에 유의
// @Description : 최종 간편인증으로 구현되었으며, MEM-22-004	핀번호 분실 휴대폰는 인증번호 요청 으로 인증번호 요청하여 최종 핀번호 저장함.
// 인증 변경이력
// 1. SMS 본인인증
// 2. OTP 인증
// 3. 소셜인증
// 4. SMS 간편인증
func PinNoLostSaveV120(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.PinNoLostSaveReq) (bmlmafiamem.PinNoLostSaveReplyV120, bool, string, string) {
	var (
		verifySuc  bool
		enc        *utility.ErrNCode
		err, txErr error
		pinHashStr string
		srvrTime   time.Time
		tx         *gorm.DB
		crdValid   *gorm.DB

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		mmbDvic dbmlmafiamem.MmbDvic

		reply bmlmafiamem.PinNoLostSaveReplyV120
	)

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostCphoneCertNo --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 인증번호 검증 - 토큰에는 이미 MEM-05-001 로그인 소셜 인증 요청 에서 회원정보가 들어 있음
	verifySuc, enc = verifySMSSimpleCert(srvrTime, pTokenKey, pMmbInfo, pRequest.CphoneNo, pRequest.CertReqKy, pRequest.CertNo)
	if !verifySuc || enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Compare() mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Compare(mmbInfo.PinNo)", bcnmafiacommon.E000400046, bcnmafiacommon.E000400046Caus, bcnmafiacommon.E000400046Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Updates(mmbInfo)", mmbInfo)
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Updates(mmbInfo)", bcnmafiacommon.E000400033, bcnmafiacommon.E000400033Caus, bcnmafiacommon.E000400033Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Updates(mmbInfo)", bcnmafiacommon.E000400034, bcnmafiacommon.E000400034Caus, bcnmafiacommon.E000400034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-6. [DB] 로그인 이력 저장
	enc = saveMmbLgnHistV110(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo, bcnmafiamem.LgnStSucceed)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> saveMmbLgnHistV110", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)
	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Find(&mmbDvic)", bcnmafiacommon.E000400052, bcnmafiacommon.E000400052Caus, bcnmafiacommon.E000400052Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostSave --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Create(&mmbDvic)", bcnmafiacommon.E000400023, bcnmafiacommon.E000400023Caus, bcnmafiacommon.E000400023Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Create(&mmbDvic)", bcnmafiacommon.E000400024, bcnmafiacommon.E000400024Caus, bcnmafiacommon.E000400024Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	reply.GoglOtimpRegYn = mmbInfo.GoglOtimpRegYn
	reply.MmbNo = mmbInfo.MmbNo

	return reply, true, "", ""
}

// PinNoLostCphoneCertNoV110 MEM-22-004	핀번호 분실 휴대폰 인증번호 요청
// @Summary :
// @Description :
func PinNoLostCphoneCertNoV110(pTokenKey string, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.PinNoLostCphoneCertNoReq) (bmlmafiamem.PinNoLostCphoneCertNoReply, bool, string, string) {
	var (
		err            error
		authHashKeyStr string

		reply bmlmafiamem.PinNoLostCphoneCertNoReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		enc *utility.ErrNCode
	)

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkStepAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.StepAllCompl, pMmbInfo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PinNoLostCphoneCertNo --> checkStepAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 본인의 휴대폰 번호인지 확인
	if strings.Compare(mmbInfo.CphoneNo, pRequest.CphoneNo) != 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PinNoLostSave --> Create(&mmbDvic)", bcnmafiacommon.E000400057, bcnmafiacommon.E000400057Caus, bcnmafiacommon.E000400057Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 인증키 및 인증번호 생성 - 인증번호, 인증키, 인증키의 해시
	authHashKeyStr, enc = sendSMSSimpleCert(db, pTokenKey, mmbInfo.MmbRegId, pRequest.CphoneNo, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.CertReqKy = authHashKeyStr

	return reply, true, "", ""
}

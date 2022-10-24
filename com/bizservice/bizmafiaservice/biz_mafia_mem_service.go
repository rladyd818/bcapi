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
	"io/ioutil"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"github.com/google/uuid"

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
	// 회원상태코드 메시지
	stMsgMmb = map[string]string{
		"":           "비회원",
		"MB00500001": "소셜인증완료",
		"MB00500002": "sms인증완료",
		"MB00500003": "관심분야등록완료",
		"MB00500004": "닉네임등록완료",
		"MB00500005": "핀번호설정완료(회원등록완료)",
		"MB00500006": "회원상태정지",
		"MB00500007": "회원상태탈퇴",
		"MB00500008": "회원상태휴면",
	}
)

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
// @Summary : 소셜 유저정보를 가져오고 엑세스토큰을 반환
// @Description : 앱에서 소셜 상태정보(소셜 인증코드 요청 때 전달했떤 status)와 인증코드로 소셜엑세스토큰을 받은 후 백엔드로 요청파라미터로 소셜엑세스토큰을 이용하여 인증을 요청하면 소셜엑세스토큰을 이용하여 각 공급자별 유저정보를 가져옴
// @Param pRequest *bmlmafiamem.SocCertReq
// @Return enc *utility.ErrNCode
func (usr *User) GetSocFetchUsr(pProvider, pSocCertCd string) (enc *utility.ErrNCode) {

	var (
		err      error
		provider goth.Provider
	)

	if len(pSocCertCd) < 1 {
		// Data is not yet retrieved, since accessToken is still empty.
		return enc.NewErrNCode("GetSocFetchUsr() --> SocCertCd", bcnmafiacommon.E001400005, bcnmafiacommon.E001400005Caus, bcnmafiacommon.E001400005Msg, nil)
	}

	usr.Provider = providersName[pProvider]

	// 소셜 사용자 정보 조회
	switch {
	// 애플 - ssl 도메인을 등록 후 사용가능
	case strings.Compare(usr.Provider, "apple") == 0:

		var (
			unique string                          // apple unique identifier
			secret string                          // client secret. secret, teamID, clientID, keyID로 생성
			vReq   apple.AppValidationTokenRequest // request body for authorization code verification
			resp   apple.ValidationResponse        // response by authorization code verification
			claim  *jwt.Claims

			email, emailVerified, isPrivateEmail interface{}

			client = apple.New() // Generate a new validation client
		)

		// 설정 파일에서 각 공급자별 정보를 가져옴
		authCnfgrn := utility.GetConfig()

		// Generate the client secret used to authenticate with Apple's validation servers
		// Refer to the example files to see where to get secret, teamID, clientID, keyID

		//signingKey - Private key from Apple obtained by going to the keys section of the developer section
		//teamID - Your 10-character Team ID
		//clientID - Your Services ID, e.g. com.aaronparecki.services
		//keyID - Find the 10-char Key ID value from the portal
		secret, err = apple.GenerateClientSecret(authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, authCnfgrn.AuthConfig.AuthPrvds.Apple.Tid, authCnfgrn.AuthConfig.AuthPrvds.Apple.Bid, authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky)
		if err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> apple.GenerateClientSecret()", bcnmafiacommon.E001400011, bcnmafiacommon.E001400011Caus, bcnmafiacommon.E001400011Msg, err)
		}

		vReq = apple.AppValidationTokenRequest{
			ClientID:     authCnfgrn.AuthConfig.AuthPrvds.Apple.Bid,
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
		var (
			response      *http.Response
			responseBytes []byte
		)

		provider, err = goth.GetProvider(usr.Provider)
		if err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> GetProvider()", bcnmafiacommon.E001400001, bcnmafiacommon.E001400001Caus, bcnmafiacommon.E001400001Msg, err)
		}
		p := provider.(*google.Provider)

		response, err = p.Client().Get(bcnmafiamem.GoogleEndpointProfile + "?access_token=" + url.QueryEscape(pSocCertCd))
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			return enc.NewErrNCode("GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}
		defer response.Body.Close()

		if response.StatusCode != http.StatusOK {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile) provider : ", p)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> response.StatusCode", fmt.Errorf("%s responded with a %d trying to fetch user information", "google", response.StatusCode))
			return enc.NewErrNCode("GetSocFetchUsr() --> response.StatusCode", bcnmafiacommon.E001400008, bcnmafiacommon.E001400008Caus, bcnmafiacommon.E001400008Msg, nil)
		}

		responseBytes, err = ioutil.ReadAll(response.Body)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> ioutil.ReadAll(response.Body) response.Body : ", response.Body)
			utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> ioutil.ReadAll(response.Body) response.Body : ", response.Body)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> ioutil.ReadAll(response.Body)", err)
			return enc.NewErrNCode("GetSocFetchUsr() --> ioutil.ReadAll(response.Body)", bcnmafiacommon.E001400009, bcnmafiacommon.E001400009Caus, bcnmafiacommon.E001400009Msg, err)
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "googleUser responseBytes", responseBytes)

		type googleUser struct {
			ID        string `json:"id"`
			Email     string `json:"email"`
			Name      string `json:"name"`
			FirstName string `json:"given_name"`
			LastName  string `json:"family_name"`
			Link      string `json:"link"`
			Picture   string `json:"picture"`
		}

		var u googleUser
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
		var (
			c        *http.Client
			req      *http.Request
			response *http.Response
			bits     []byte
		)

		provider, err = goth.GetProvider(usr.Provider)
		if err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> GetProvider()", bcnmafiacommon.E001400001, bcnmafiacommon.E001400001Caus, bcnmafiacommon.E001400001Msg, err)
		}
		p := provider.(*kakao.Provider)

		req, err = http.NewRequest("GET", bcnmafiamem.KakaoEndpointUser, nil)
		if err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> bcnmafiamem.KakaoEndpointUser", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}

		req.Header.Add("Authorization", "Bearer "+pSocCertCd)

		c = p.Client()
		response, err = c.Do(req)
		if err != nil {
			if response != nil {
				response.Body.Close()
			}
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do req.URL : ", req.URL)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do req.Host : ", req.Host)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do req.URL.Host : ", req.URL.Host)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do req.Method : ", req.Method)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do p.Name() : ", p.Name())
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do p.CallbackURL : ", p.CallbackURL)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do p.ClientKey : ", p.ClientKey)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do p.Secret : ", p.Secret)
			return enc.NewErrNCode("GetSocFetchUsr() --> c.Do(req)", bcnmafiacommon.E001400007, bcnmafiacommon.E001400007Caus, bcnmafiacommon.E001400007Msg, err)
		}

		if response.StatusCode != http.StatusOK {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do req.URL : ", req.URL)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do req.Host : ", req.Host)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do req.URL.Host : ", req.URL.Host)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do req.Method : ", req.Method)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do p.Name() : ", p.Name())
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do p.CallbackURL : ", p.CallbackURL)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do p.ClientKey : ", p.ClientKey)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do p.Secret : ", p.Secret)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> response.StatusCode", fmt.Errorf("%s responded with a %d trying to fetch user information", "kakao", response.StatusCode))
			return enc.NewErrNCode("GetSocFetchUsr() --> response.StatusCode", bcnmafiacommon.E001400008, bcnmafiacommon.E001400008Caus, bcnmafiacommon.E001400008Msg, nil)
		}

		bits, err = ioutil.ReadAll(response.Body)
		if err != nil {
			return enc.NewErrNCode("GetSocFetchUsr() --> ioutil.ReadAll(response.Body)", bcnmafiacommon.E001400009, bcnmafiacommon.E001400009Caus, bcnmafiacommon.E001400009Msg, err)
		}

		u := struct {
			ID         int `json:"id"`
			Properties struct {
				Nickname       string `json:"nickname"`
				ThumbnailImage string `json:"thumbnail_image"`
				ProfileImage   string `json:"profile_image"`
			} `json:"properties"`
			KakaoAccount struct {
				Email string `json:"email"`
			} `json:"kakao_account"`
		}{}

		if err = json.NewDecoder(bytes.NewReader(bits)).Decode(&u); err != nil {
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

func init() {
	initAuthProviders() // 소셜 인증 관련 초기화
}

// initAuthProviders : 소셜 인증을 위한 초기화
// @Summary : goth 모듈에서 필요로 하는 설정
// @Description : 각 소셜 인증 공급자별 redirect url 및 인증에 필요한 키, 클라이언트 아이디 등을 초기화
// @Param
// @Return
func initAuthProviders() {
	/*
		key := "Secret-session-key" // Replace with your SESSION_SECRET or similar
		maxAge := 86400 * 30        // 30 days
		isProd := false             // Set to true when serving over https

		store := sessions.NewCookieStore([]byte(key))
		store.MaxAge(maxAge)
		store.Options.Path = "/"
		store.Options.HttpOnly = true // HttpOnly should always be enabled
		store.Options.Secure = isProd

		gothic.Store = store
	*/

	// 설정 파일에서 각 공급자별 정보를 가져옴
	authCnfgrn := utility.GetConfig()
	// redirect_uri
	//appleRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Apple.RdrtPath
	googleRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Google.RdrtPath
	kakaoRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Kakao.RdrtPath
	//utility.PrintLog(bcncommon.SystemLogTrace, "--> AUTH SERVICE URL", authCnfgrn.AuthConfig.SvcURL)
	//utility.PrintLog(bcncommon.SystemLogTrace, "--> REDIRECT PATH", "APPLE", appleRedirectPath, "GOOGLE", googleRedirectPath, "KAKAO", kakaoRedirectPath)

	goth.UseProviders(
		//apple.New(authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky, authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, appleRedirectPath, nil, apple.ScopeName, apple.ScopeEmail),
		google.New(authCnfgrn.AuthConfig.AuthPrvds.Google.Ky, authCnfgrn.AuthConfig.AuthPrvds.Google.Secrt, googleRedirectPath, "email", "profile"),
		kakao.New(authCnfgrn.AuthConfig.AuthPrvds.Kakao.Ky, authCnfgrn.AuthConfig.AuthPrvds.Kakao.Secrt, kakaoRedirectPath),
	)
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
// @Summary : 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Description : 회원탈퇴된 회원은 필터링하여 조회함.
// @Param db *gorm.DB, err error, mmbRegId string, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return error
func getMmbInfoNSocial(db *gorm.DB, pSocUserID string, pProvider string, pMmbInfo *dbmlmafiamem.MmbInfo,
	pMsgi *dbmlmafiamem.MmbSocGearInfo, pMmbInfoNSocial *bmlmafiamem.MmbInfoNSocial) (enc *utility.ErrNCode) {
	var (
		err      error
		cnt      int64
		crdValid *gorm.DB
	)
	// TODO : 애플의 경우 이메일이 변경될 수 있음. 애플회원이 이메일을 숨길 경우 애플에서 제공하는 별도의 이메일 주소로 변경됨. 그러므로 이메일이 아닌 소셜키로 조회
	crdValid = db.Table(`mmb_info mi`).
		Joins(`inner join (select * from mmb_soc_gear_info where mmb_soc_cert_cd = ?) msgi
				on msgi.mmb_reg_id = mi.mmb_reg_id
				and msgi.soc_gear_ky = ?`, pProvider, pSocUserID) // 소셜연동키(이메일), 회원 소셜 인증 코드(공급자)
	err = crdValid.Count(&cnt).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
		return enc.NewErrNCode("getMmbInfoNSocial() --> count(pMmbInfoNSocial)", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
	}
	// 탈퇴한 회원이 신규 가입시 탈퇴했던 계정을 유지한 채로 새로 회원등록이 되므로 한 소셜정보로 탈퇴한 계정으로 인해 여러 계정이 있을 수 있으므로 탈퇴한 계정은 제거시킴
	// 계정이 1개만 존재하는 경우 탈퇴계정을 확인하여야 하기 때문에 조회된 계정 개수를 확인해야만 함
	if cnt > 1 {
		crdValid = crdValid.Where(`mi.mmb_st_cd != ?`, bcnmafiamem.Memberstatewithddt)
	}
	err = crdValid.Select(`mi.mmb_reg_id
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
								, mi.moddt
								, mi.modifr
								, msgi.mmb_soc_cert_cd
								, msgi.regdt
								, msgi.soc_gear_ky
								`).
		Find(&pMmbInfoNSocial).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial --> pSocUserID %s, pProvider %s", pSocUserID, pProvider)
		return enc.NewErrNCode("getMmbInfoNSocial() --> pMmbInfoNSocial", bcnmafiacommon.E000400003, bcnmafiacommon.E000400003Caus, bcnmafiacommon.E000400003Msg, err)
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial > pMmbInfoNSocial %+v", pMmbInfoNSocial)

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
	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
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
	)
	if success != true {
		utility.PrintLog(bcncommon.SystemLogDebug, `newWebAppTokenInfo TokenType=%s TokenCntnDvCd=%s TokenMmbSocCertCd=%s TokenMmbSocCertCd=%s TokenMmbNo=%s
		TokenMmbRegID=%s TokenMmbStCd=%s TokenMmbCntnIP=%s TokenUDID=%s TokenTimeStamp=%s TokenTimeGap=%s`,
			newWebAppTokenInfo.TokenType,
			newWebAppTokenInfo.TokenCntnDvCd,
			newWebAppTokenInfo.TokenMmbSocCertCd,
			newWebAppTokenInfo.TokenMmbNo,
			newWebAppTokenInfo.TokenMmbRegID,
			newWebAppTokenInfo.TokenMmbStCd,
			newWebAppTokenInfo.TokenMmbCntnIP,
			newWebAppTokenInfo.TokenUDID,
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
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "saveMmbLgnHist --> mmbLgnHist", mmbLgnHist)
	switch {
	case len(mmbLgnHist.MmbRegId) < 1:
		return enc.NewErrNCode("saveMmbLgnHist", bcnmafiacommon.E000400006, bcnmafiacommon.E000400006Caus, bcnmafiacommon.E000400006Msg, nil)
	case len(mmbLgnHist.MmbSocCertCd) < 1:
		return enc.NewErrNCode("saveMmbLgnHist", bcnmafiacommon.E000400007, bcnmafiacommon.E000400007Caus, bcnmafiacommon.E000400007Msg, nil)
	case len(mmbLgnHist.LgnStCd) < 1:
		return enc.NewErrNCode("saveMmbLgnHist", bcnmafiacommon.E000400008, bcnmafiacommon.E000400008Caus, bcnmafiacommon.E000400008Msg, nil)
	case len(mmbLgnHist.LgnIp) < 1:
		return enc.NewErrNCode("saveMmbLgnHist", bcnmafiacommon.E000400009, bcnmafiacommon.E000400009Caus, bcnmafiacommon.E000400009Msg, nil)
	}
	tx1 := tx.Model(&mmbLgnHist).Create(&mmbLgnHist)
	err = tx1.Error
	if err != nil {
		return enc.NewErrNCode("saveMmbLgnHist --> mmbLgnHist", bcnmafiacommon.E000400010, bcnmafiacommon.E000400010Caus, bcnmafiacommon.E000400010Msg, err)
	}
	if tx1.RowsAffected < 1 {
		return enc.NewErrNCode("saveMmbLgnHist --> mmbLgnHist", bcnmafiacommon.E000400011, bcnmafiacommon.E000400011Caus, bcnmafiacommon.E000400011Msg, nil)
	}
	return enc
}

// checkSignUpProcessStep 회원가입 단계 수행 중 회원정보를 조회하여 회원상태보다 이전 이전단계를 요청했을 때 예외처리
// @Summary :
// @Description : nowStep 기수행 조건임 - 이 단계를 완료해야지만 진행할 수 있으므로 이 단계가 아닌 경우 예외처리됨.
// @Param db *gorm.DB, mmbStCd string, conditionStep bcnmafiamem.Status, withdrawalDt time.Time
// @Return error
func checkSignUpProcessStep(db *gorm.DB, pMmbStCd string, pConditionStep bcnmafiamem.Status, pWithdrawalDt time.Time) (enc *utility.ErrNCode) {
	utility.PrintLog(bcncommon.SystemLogDebug, "checkSignUpProcessStep --> pMmbStCd", pMmbStCd, "pConditionStep", pConditionStep, "pWithdrawalDt", pWithdrawalDt)

	switch pMmbStCd {
	case string(bcnmafiamem.Memberstatestop): // 회원상태정지
		return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400012, bcnmafiacommon.E000400012Caus, bcnmafiacommon.E000400012Msg, nil)
	case string(bcnmafiamem.Memberstatewithddt): // 회원상태탈퇴
		// 탈퇴 후 7일 경과되지 않은 회원의 경우에만 안내
		if !nowIsAfterDays(db, pWithdrawalDt, 7) {
			return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400013, bcnmafiacommon.E000400013Caus,
				bcnmafiacommon.E000400013Msg+getKoreanDateString(pWithdrawalDt), errors.New("탈퇴일 : "+pWithdrawalDt.String()+", "+getKoreanDateString(pWithdrawalDt)))
		}
		return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400035, bcnmafiacommon.E000400035Caus, bcnmafiacommon.E000400035Msg, nil)
	case string(bcnmafiamem.Memberstateinatvt): // 회원상태휴면
		return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400014, bcnmafiacommon.E000400014Caus, bcnmafiacommon.E000400014Msg, nil)
	default:
		if strings.Compare(pMmbStCd, string(pConditionStep)) != 0 {
			switch bcnmafiamem.Status(pMmbStCd) {
			case bcnmafiamem.Nothing: // 회원가입시 탈퇴후 7일이 경과한 상태, 이 상태는 DB상에 저장되지 않는 상태임. 실제 회원의 상태가 아닌 로직 구현을 위한 상태값임.
			case bcnmafiamem.Socialcertfccompl: // 소셜인증완료
				return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400015, bcnmafiacommon.E000400015Caus, bcnmafiacommon.E000400015Msg, nil)
			case bcnmafiamem.Otpcertfccompl: // OTP인증완료
				return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400017, bcnmafiacommon.E000400017Caus, bcnmafiacommon.E000400017Msg, nil)
			case bcnmafiamem.Concernsphereregcompl: // 관심분야등록완료
				return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400016, bcnmafiacommon.E000400016Caus, bcnmafiacommon.E000400016Msg, nil)
			case bcnmafiamem.Nicknameregcompl: // 닉네임등록완료
				return enc.NewErrNCode("checkSignUpProcessStep", bcnmafiacommon.E000400043, bcnmafiacommon.E000400043Caus, bcnmafiacommon.E000400043Msg, nil)
			case bcnmafiamem.Pinnumbersettupcompl: // 핀번호설정완료(회원등록완료)
			}
		}
	}
	return enc
}

// checkSetpAndGetMmbInfoAndGetSocialGearInfo 회원정보와 소셜연동정보를 조회하여 가입 단계를 체크
// @Summary :
// @Description : 회원상태코드를 확인하여 프로세스에 맞는 단계가 맞는지 확인
// @Param db *gorm.DB, mmbStCd string, conditionStep bcnmafiamem.Status, withdrawalDt time.Time
// @Return error
func checkSetpAndGetMmbInfoAndGetSocialGearInfo(db *gorm.DB, err error, mmbRegId string, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo,
	pConditionStep bcnmafiamem.Status) (enc *utility.ErrNCode) {
	utility.PrintLog(bcncommon.SystemLogDebug, "checkSetpAndGetMmbInfoAndGetSocialGearInfo --> pConditionStep", pConditionStep)
	// 회원정보와 소셜연동정보를 조회
	enc = getMmbInfoAndSocialGearInfo(db, err, mmbRegId, pMmbInfo, pMsgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "checkSetpAndGetMmbInfoAndGetSocialGearInfo --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return enc
	}
	// 가입 단계를 체크
	enc = checkSignUpProcessStep(db, pMmbInfo.MmbStCd, pConditionStep, pMmbInfo.Wtddt.Time)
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
// @Summary :
// @Description : 클라이언트로부터 받은 소셜키와 인증코드로 소셜측으로부터 엑세스토큰을 받은 후 소셜측으로부터 회원정보를 조회하여 그 정보들과 함께 마피아서비스에 회원을 등록하고 앱세션토큰을 발행하여 반환
// @Param c *gin.Context, db *gorm.DB, pSocCertInfo *bmlmafiamem.SocCertReq
// @Return bmlmafiamem.SocCertReply, bool, string, string
// 개발단계이므로 소셜 로그인을 생략하도록 아래 파라미터들을 요청 파라미터에 추가하여 테스트한다.
//"social_user_id": "1",
//"social_user_eml": "test3@gmail.com",
//"social_acs_tkn": "qwert12345",
//"social_prvd": "kakao"
//"social_fake": "Y"
func SocCert(c *gin.Context, pTokenKey string, pHttpReqNRes *bmlmafiamem.HttpReqNRes, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo,
	db *gorm.DB, pRequest *bmlmafiamem.SocCertReq) (bmlmafiamem.SocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string
		joinStep  string // 회원가입시 단계
		//user      goth.User // 소셜 인증 후 사용자 조회한 결과값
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

		//user goth.User
		user User
	)

	if len(pRequest.AgrmStplList) < 1 {
		enc = enc.NewErrNCode("SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E000400053, bcnmafiacommon.E000400053Caus, bcnmafiacommon.E000400053Msg, enc)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원가입시 단계 초기값은 신규가입
	joinStep = bcnmafiamem.JoinStepNew

	// 토큰타입을 기본적으로 b토큰이지만, 등록된 회원이라면 p토큰이어야 함.
	tokenType = bcnmafiamem.TokenTypeB

	// -------------3-1. 앱세션토큰을 검사 - 컨트롤러에서 이미 수행함
	// -------------3-2. [마피아 서버 -> 소셜 인증서버] 상태값과 인증코드로 인가 및 엑세스토큰을 요청함. 소셜 인증서버는 엑세스토큰을 반환해 줌
	// -------------3-3. [마피아 서버 -> 소셜 인증서버] 엑세스 토큰으로 소셜 사용자 정보(닉네임, 이메일 등)를 획득
	//enc = takeSocialToken(pHttpReqNRes, &user, pRequest)
	//if enc != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "SocCert --> takeSocialToken", enc.Error())
	//	return reply, false, enc.Code(), enc.Msg()
	//}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 임의로 소셜인증을 건너뛸 때
	// TODO : 개발용 소스코드. 서비스 오픈시 삭제 예정
	if strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) && strings.Compare(pRequest.SocialFake, "Y") == 0 {
		user.Email = pRequest.SocialUserEmail
		user.AccessToken = pRequest.SocCertCd
		user.Provider = pRequest.SocialPrvd
		user.UserID = uuid.New().String()
	} else {
		enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd)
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

		// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
		// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
		// -------------3-4. 엑세스토큰으로 회원정보를 조회 - 소셜인증코드(엑세스토큰), 소셜연동키(소셜회원번호), 회원상태코드(MB00500005) 등
		enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SocCert --> getMmbInfoNSocial()", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}

		// 이미 회원인 경우
		if len(mmbInfo.MmbRegId) > 0 {

			// 회원인 경우 기본적으로 회원가입이 아닌 로그인을 안내
			joinStep = bcnmafiamem.JoinStepX

			// 회원 상태에 따른 에러 메시지
			enc = checkSignUpProcessStep(db, mmbInfo.MmbStCd, bcnmafiamem.Nothing, mmbInfo.Wtddt.Time)
			if enc != nil {
				utility.PrintLog(bcncommon.SystemLogError, "SocCert --> checkSignUpProcessStep", enc.Error())

				if strings.Compare(enc.Code(), bcnmafiacommon.E000400012) == 0 || strings.Compare(enc.Code(), bcnmafiacommon.E000400012) == 0 || strings.Compare(enc.Code(), bcnmafiacommon.E000400013) == 0 {
					// 정지, 휴면 그리고 탈퇴일 이후 7일이 경과하지 않은 경우
					joinStep = bcnmafiamem.JoinStepErr
				} else if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 {
					// 탈퇴일 이후 7일이 경과한 경우
					joinStep = bcnmafiamem.JoinStepRejoin
				} else {
					// 다음 단계 유도
					joinStep = bcnmafiamem.JoinStepContinue
				}
			}

			// 상태코드 메시지
			err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
				Limit(1).Find(&comCdInfo).Error
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				enc = enc.NewErrNCode("SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			reply.SessTkn = sessTkn
			reply.MmbStCd = mmbInfo.MmbStCd
			reply.MmbNtryStMsg = comCdInfo.RefnValue1

			// 로그인 안내
			if strings.Compare(joinStep, string(bcnmafiamem.JoinStepX)) == 0 {
				enc = enc.NewErrNCode("SocCert --> JoinStepX", bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Caus, bcnmafiacommon.E000400045Msg, err)
				return reply, true, enc.Code(), enc.Msg()
			}

			// 정지, 휴면 그리고 탈퇴일 이후 7일이 경과하지 않은 경우
			if strings.Compare(joinStep, string(bcnmafiamem.JoinStepErr)) == 0 {
				return reply, true, enc.Code(), enc.Msg()
			}

			// 다음 단계 안내
			if strings.Compare(joinStep, string(bcnmafiamem.JoinStepContinue)) == 0 {
				// -------------3-8. [Redis] 기존 앱세션토큰 삭제
				// -------------3-9. [Redis] 앱세션토큰 저장
				sessTkn, enc1 := deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
				if enc1 != nil {
					utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken()", enc1.Error())
					return reply, false, enc1.Code(), enc1.Msg()
				}

				reply.SessTkn = sessTkn
				reply.MmbStCd = mmbInfo.MmbStCd
				reply.MmbNtryStMsg = comCdInfo.RefnValue1

				return reply, true, enc.Code(), enc.Msg()
			}
		}
	}

	// 예상치 못한 케이스
	if !(strings.Compare(joinStep, bcnmafiamem.JoinStepRejoin) == 0 || strings.Compare(joinStep, bcnmafiamem.JoinStepNew) == 0) {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> EXT", enc.Error())
		enc = enc.NewErrNCode("SocCert --> EXT", "999", "999", "999", errors.New("예상치 못한 가입단계"))
		return reply, false, enc.Code(), enc.Msg()
	}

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

	// -------------3-6. 회원 등록절차
	// -------------3-6-1. [DB] 회원등록 - 회원 정보 저장(*회원등록ID, *회원상태코드 :  MB00500001, *회원번호, 한글성명, 생년월일, 성별코드, 이메일)
	// 회원정보
	mmbInfo.InitMmbInfo()
	mmbInfo.MmbRegId = utility.MakeBizID("M", 5)
	mmbInfo.MmbStCd = string(bcnmafiamem.Socialcertfccompl) // 소셜인증완료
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
	// 소셜연동키 = 사용자 이메일 주소
	//msgi.SocGearKy = user.Email
	msgi.SocGearKy = user.UserID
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
	err = db.Model(&stpls).Scan(&stpls).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbStplList --> Find(&dbmlStplInfos, &dbmlStplInfos)", bcnmafiacommon.E000400047, bcnmafiacommon.E000400047Caus, bcnmafiacommon.E000400047Msg, err)
		return reply, false, enc.Code(), err.Error()
	}

	// 약관 동의항목 저장
	for _, v := range pRequest.AgrmStplList {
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
			enc = enc.NewErrNCode("SocCert --> Compare(stpls[i].StplRegId, v.StplNo)", bcnmafiacommon.E000400061, bcnmafiacommon.E000400061Caus, bcnmafiacommon.E000400061Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		mmbStplAgrm.AgrmYn = bcnmafiacart.FlagY
		mmbStplAgrm.AgrmDtm = srvrTime
		mmbStplAgrms = append(mmbStplAgrms, mmbStplAgrm)
		mmbStplAgrm.InitMmbStplAgrm()
	}

	crdValid = db.Create(&mmbStplAgrms)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "SocCert --> Create(&mmbStplAgrm) mmbStplAgrm", mmbStplAgrm)
		enc = enc.NewErrNCode("SocCert --> Create(&msgi)", bcnmafiacommon.E000400054, bcnmafiacommon.E000400054Caus, bcnmafiacommon.E000400054Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("SocCert --> Create(&msgi)", bcnmafiacommon.E000400055, bcnmafiacommon.E000400055Caus, bcnmafiacommon.E000400055Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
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

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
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

	// -------------3-6-6. 소셜 엑세스트큰 반환 - 응답(세션토큰(소셜인증세션토큰), 회원상태코드, 회원가입상태메시지)
	utility.PrintLog(bcncommon.SystemLogDebug, "mmbNtryStMsg", comCdInfo.RefnValue1)

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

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

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Nicknameregcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpKyInq --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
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
	utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpKyInq --> key", key.String())
	utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpKyInq --> code", key.Secret())

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 5. key를 해당 사용자의 데이터베이스에 저장
	mmbInfo.GoglOtimpKy = key.Secret()
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpKyInq --> Updates(&mmbInfo) mmbInfo", mmbInfo)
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

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Nicknameregcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpCert --> totp.Validate() mmbInfo.GoglOtimpKy", mmbInfo.GoglOtimpKy)
		utility.PrintLog(bcncommon.SystemLogError, "OTP Invalid passcode!")
		enc = enc.NewErrNCode("GoglOtimpCert --> totp.Validate()", bcnmafiacommon.E000400042, bcnmafiacommon.E000400042Caus, bcnmafiacommon.E000400042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(bcncommon.SystemLogError, "OTP Valid passcode!")

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = string(bcnmafiamem.Otpcertfccompl)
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
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Socialcertfccompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CncrnSphrSave --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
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

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 대상회원의 관심분야공통코드목록을 모두를 다시 생성
	for _, v := range pRequest.CncrnSphrCds {
		// 관심분야코드 검사
		if !utility.ContainsString(comCds, v.CncrnSphrCd) {
			tx.Rollback()
			enc = enc.NewErrNCode("CncrnSphrSave --> ContainsString", bcnmafiacommon.E000400051, bcnmafiacommon.E000400051Caus, bcnmafiacommon.E000400051Msg, errors.New("v.CncrnSphrCd : "+v.CncrnSphrCd))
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
	mmbInfo.MmbStCd = string(bcnmafiamem.Concernsphereregcompl)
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
func NickSave(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.NickSaveReq) (bmlmafiamem.NickSaveReply, bool, string, string) {

	var (
		enc      *utility.ErrNCode
		err      error
		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		reply bmlmafiamem.NickSaveReply

		mmbInfo        dbmlmafiamem.MmbInfo
		mmbInfoForNick dbmlmafiamem.MmbInfo
		msgi           dbmlmafiamem.MmbSocGearInfo
	)

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Concernsphereregcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NickSave --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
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

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	mmbInfo.Nick = pRequest.Nick
	mmbInfo.StMsg = pRequest.StMsg
	// 회원상태 변경
	mmbInfo.MmbStCd = string(bcnmafiamem.Nicknameregcompl)
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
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
func Pin_NoSave(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.Pin_NoSaveReq) (bmlmafiamem.Pin_NoSaveReply, bool, string, string) {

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
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Otpcertfccompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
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
	mmbInfo.MmbStCd = string(bcnmafiamem.Pinnumbersettupcompl)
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
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, bcnmafiamem.TokenTypeP, pWebAppTokenInfo, &mmbInfo, &msgi)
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

// LgnSocCert MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginSocialCertfc *bmlmafiamem.LgnSocCertReq
// @Return bmlmafiamem.LgnSocCertReply, bool, string, string
func LgnSocCert(c *gin.Context, pHttpReqNRes *bmlmafiamem.HttpReqNRes, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pTokenKey string, db *gorm.DB,
	pRequest *bmlmafiamem.LgnSocCertReq) (bmlmafiamem.LgnSocCertReply, bool, string, string) {
	var (
		err       error
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		//user goth.User // 소셜 인증 후 사용자 조회한 결과값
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

	// TODO : 개발용 소스코드. 서비스 오픈시 삭제 예정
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

		utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> strings.Compare", strings.Compare(mmbInfo.MmbStCd, string(bcnmafiamem.Pinnumbersettupcompl)))

		if strings.Compare(mmbInfo.MmbStCd, string(bcnmafiamem.Pinnumbersettupcompl)) != 0 {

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
			mmbInfo.MmbStCd = string(bcnmafiamem.Pinnumbersettupcompl)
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
		//mmbInfo.InitMmbInfo()
		//msgi.InitMmbSocGearInfo()
		//mmbInfoNSocial = bmlmafiamem.MmbInfoNSocial{}
	} else {

		// -------------3-1. 앱세션토큰을 검사 - 컨트롤러에서 이미 수행함
		// -------------3-2. [마피아 서버 -> 소셜 인증서버] 상태값과 인증코드로 인가 및 엑세스토큰을 요청함. 소셜 인증서버는 엑세스토큰을 반환해 줌
		// -------------3-3. [마피아 서버 -> 소셜 인증서버] 엑세스 토큰으로 소셜 사용자 정보(닉네임, 이메일 등)를 획득
		//enc = takeSocialToken(pHttpReqNRes, &user, pRequest)
		//if enc != nil {
		//	utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> takeSocialToken", enc.Error())
		//	return reply, false, enc.Code(), enc.Msg()
		//}
		enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd)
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

		// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
		// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
		// -------------3-4. 엑세스토큰으로 회원정보를 조회 - 소셜인증코드(엑세스토큰), 소셜연동키(소셜회원번호), 회원상태코드(MB00500005) 등
		enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> getMmbInfoNSocial()", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원조회 실패시
		if len(mmbInfo.MmbRegId) < 1 {
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> mmbInfo.MmbRegId providerLoginDvCd[user.Provider]", providerLoginDvCd[user.Provider], "user.Email", user.Email)
			enc = enc.NewErrNCode("LgnSocCert --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 검증
		if strings.Compare(user.UserID, msgi.SocGearKy) != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> Compare(user.UserID, msgi.SocGearKy)", user.UserID, msgi.SocGearKy)
			enc = enc.NewErrNCode("LgnSocCert --> Compare(user.UserID, msgi.SocGearKy)", bcnmafiacommon.E000400056, bcnmafiacommon.E000400056Caus, bcnmafiacommon.E000400056Msg, errors.New("소셜 연동키와 유일한 사용자 아이디 불일치"))
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 가입 단계를 체크
	enc = checkSignUpProcessStep(db, mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> checkSignUpProcessStep", enc.Error())

		// TODO 다음 절차를 진행할 수 있도록 에러가 아닌 정상응답으로 토큰과 상태코드를 반환
		// 단, 정지, 휴면, 탈퇴시 오류반환
		if strings.Compare(mmbInfo.MmbStCd, string(bcnmafiamem.Memberstatestop)) == 0 ||
			strings.Compare(mmbInfo.MmbStCd, string(bcnmafiamem.Memberstatewithddt)) == 0 ||
			strings.Compare(mmbInfo.MmbStCd, string(bcnmafiamem.Memberstateinatvt)) == 0 {
			return reply, false, enc.Code(), enc.Msg()
		}

		// 반환할 회원 상태에 따른 메시지
		rtnEnc := enc

		// 상태코드 메시지
		err = db.Model(&comCdInfo).
			Where("com_cd=?", mmbInfo.MmbStCd).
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

		return reply, true, rtnEnc.Code(), rtnEnc.Msg()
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

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	pWebAppTokenInfo.TokenMmbRegID = mmbInfo.MmbRegId

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회
	err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
		Limit(1).Find(&mmbDvic).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
		enc = enc.NewErrNCode("LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400052, bcnmafiacommon.E000400052Caus, bcnmafiacommon.E000400052Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(mmbDvic.Udid) < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원 디바이스 정보
	crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
		enc = enc.NewErrNCode("LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400023, bcnmafiacommon.E000400023Caus, bcnmafiacommon.E000400023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewErrNCode("LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400024, bcnmafiacommon.E000400024Caus, bcnmafiacommon.E000400024Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-5. 회원상태코드에 따라 수행
	// 탈퇴회원의 경우 탈퇴 7일 경과 후 정상 회원으로 복구 처리 후 후처리 필요
	if strings.Compare(mmbInfo.MmbStCd, string(bcnmafiamem.Memberstatewithddt)) == 0 {
		if nowIsAfterDays(db, mmbInfo.Wtddt.Time, 7) {
			// 7일 경과이므로 회원 등록 프로세스가 진행될 수 있도록 상태값을 변경
			mmbInfo.MmbStCd = string(bcnmafiamem.Nothing)
		}
	}

	// -------------3-6. [DB] 로그인 이력 저장
	switch mmbInfo.MmbStCd {
	case string(bcnmafiamem.Nothing), string(bcnmafiamem.Pinnumbersettupcompl):
		enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi)
		if enc != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> saveMmbLgnHist", enc.Error())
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
	case string(bcnmafiamem.Memberstatestop), string(bcnmafiamem.Memberstateinatvt), string(bcnmafiamem.Memberstatewithddt):
	default:
	}

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "LgnSocCert --> Find(&comCdInfo) mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewErrNCode("LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewErrNCode("LgnSocCert --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------4. 앱세션트큰 반환 - 응답(앱세션토큰, 회원상태코드, 회원가입상태메시지)
	utility.PrintLog(bcncommon.SystemLogDebug, "mmbNtryStMsg", comCdInfo.RefnValue1)
	reply = bmlmafiamem.LgnSocCertReply{
		SessTkn:      sessTkn,
		MmbStCd:      mmbInfo.MmbStCd,
		MmbNtryStMsg: comCdInfo.RefnValue1, // 회원상태메시지 - 반환할 값
	}

	return reply, true, "", ""
}

// LgnPin_NoCnfm MEM-05-002 로그인 핀번호 확인 요청
// @Summary :
// @Description : 앱의 웨이크업 또는 앱전환 후 사용시 핀번호를 확인하는 API 임과 동시에 로그인 후 핀번호를 확인하여야만 정상 p토큰을 발급해주는 API 임.
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func LgnPin_NoCnfm(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.LgnPin_NoCnfmReq) (bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string) {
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
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "LgnPin_NoCnfm --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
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

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = string(bcnmafiamem.Pinnumbersettupcompl)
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
func PinNoChgPinCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.PinNoChgPinCertReq) (bmlmafiamem.PinNoChgSocCertCertReply, bool, string, string) {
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
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl)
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
func PinNoChgSave(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.PinNoChgSaveReq) (bmlmafiamem.PinNoChgSaveReply, bool, string, string) {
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
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl)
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

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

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
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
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
func GoglOtimpChgSocCertCnfm(c *gin.Context, pTokenKey string, pHttpReqNRes *bmlmafiamem.HttpReqNRes, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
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
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd)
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
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpChgSocCertCnfm --> mmbInfo.MmbRegId providerLoginDvCd[user.Provider]", providerLoginDvCd[user.Provider], "user.Email", user.Email)
		enc = enc.NewErrNCode("GoglOtimpChgSocCertCnfm --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원 검증
	if strings.Compare(user.UserID, msgi.SocGearKy) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpChgSocCertCnfm --> Compare(user.UserID, msgi.SocGearKy)", user.UserID, msgi.SocGearKy)
		enc = enc.NewErrNCode("GoglOtimpChgSocCertCnfm --> Compare(user.UserID, msgi.SocGearKy)", bcnmafiacommon.E000400057, bcnmafiacommon.E000400057Caus, bcnmafiacommon.E000400057Msg, errors.New("소셜 연동키와 유일한 사용자 아이디 불일치"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 요청자와 소셜로그인한 사람 일치 여부
	if strings.Compare(mmbInfo.MmbRegId, pMmbInfo.MmbRegId) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SendSocRevoke --> Compare(mbInfo.MmbRegId, pMmbInfo.MmbRegId)", mmbInfo.MmbRegId, pMmbInfo.MmbRegId)
		enc = enc.NewErrNCode("GoglOtimpChgSocCertCnfm --> Compare(mbInfo.MmbRegId, pMmbInfo.MmbRegId)", bcnmafiacommon.E000400058, bcnmafiacommon.E000400058Caus, bcnmafiacommon.E000400058Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입 단계를 체크
	enc = checkSignUpProcessStep(db, mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time)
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
func GoglPtimpChgPinNoCnfm(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.GoglPtimpChgPinNoCnfmReq) (bmlmafiamem.GoglPtimpChgPinNoCnfmReply, bool, string, string) {
	var (
		enc        *utility.ErrNCode
		err        error
		pinHashStr string

		reply bmlmafiamem.GoglPtimpChgPinNoCnfmReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl)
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
func GoglOtimpChgKyInq(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.GoglOtimpChgKyInqReq) (bmlmafiamem.GoglOtimpChgKyInqReply, bool, string, string) {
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
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl)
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
	mmbInfo.GoglOtimpKy = key.Secret()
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

	reply.GoglOtimpKy = mmbInfo.GoglOtimpKy

	return reply, true, "", ""
}

// GoglOtimpChgCert MEM-21-004 구글 OTP 변경 인증
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func GoglOtimpChgCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.GoglOtimpChgCertReq) (bmlmafiamem.GoglOtimpChgCertReply, bool, string, string) {
	var (
		enc   *utility.ErrNCode
		err   error
		valid bool

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		reply   bmlmafiamem.GoglOtimpChgCertReply
	)

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpChgCert --> getMmbInfoAndSocialGearInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpChgCert --> totp.Validate() pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
		utility.PrintLog(bcncommon.SystemLogDebug, "GoglOtimpChgCert --> totp.Validate() mmbInfo.GoglOtimpKy", mmbInfo.GoglOtimpKy)
		utility.PrintLog(bcncommon.SystemLogError, "OTP Invalid passcode!")
		enc = enc.NewErrNCode("GoglOtimpChgCert --> totp.Validate()", bcnmafiacommon.E000400042, bcnmafiacommon.E000400042Caus, bcnmafiacommon.E000400042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(bcncommon.SystemLogError, "OTP Valid passcode!")

	return reply, true, "", ""
}

// PinNoLostRegSocCert MEM-22-001 핀 번호 분실 등록 소셜 인증
// @Summary :
// @Description : 로그인시 핀번호 입력 때 핀번호 분실 프로세스이므로, 사용자 정보 없이 소셜로 사용자 조회하여 인증하는 절차
// @Param c *gin.Context, db *gorm.DB, PinNoLostRegSocCertReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.PinNoLostRegSocCertReply, bool, string, string
func PinNoLostRegSocCert(c *gin.Context, pTokenKey string, pHttpReqNRes *bmlmafiamem.HttpReqNRes, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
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
	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd)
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
		utility.PrintLog(bcncommon.SystemLogDebug, "PinNoLostRegSocCert --> mmbInfo.MmbRegId providerLoginDvCd[user.Provider]", providerLoginDvCd[user.Provider], "user.Email", user.Email)
		enc = enc.NewErrNCode("PinNoLostRegSocCert --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원 검증
	if strings.Compare(user.UserID, msgi.SocGearKy) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "PinNoLostRegSocCert --> Compare(user.UserID, msgi.SocGearKy)", user.UserID, msgi.SocGearKy)
		enc = enc.NewErrNCode("PinNoLostRegSocCert --> Compare(user.UserID, msgi.SocGearKy)", bcnmafiacommon.E000400056, bcnmafiacommon.E000400056Caus, bcnmafiacommon.E000400056Msg, errors.New("소셜 연동키와 유일한 사용자 아이디 불일치"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 가입 단계를 체크
	enc = checkSignUpProcessStep(db, mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time)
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

	tokenType = bcnmafiamem.TokenTypeB

	// 회원 정보 및 소셜연동정보 조회와 회원가입완료상태 확인
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl)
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
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi, bcnmafiamem.Pinnumbersettupcompl)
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

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if strings.Compare(mmbInfo.PinNo, pinHashStr) == 0 {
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

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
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
		enc = enc.NewErrNCode("SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, err)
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

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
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

// SendSocRevoke 마피아 회원탈퇴시 소셜공급자에게 마피아와 연결된 개인정보 삭제 요청
func SendSocRevoke(db *gorm.DB, ctx context.Context, pMmbNo, pMmbRegId, pMmbSocCertCd, pSocCertCd string) (enc *utility.ErrNCode) {
	var (
		err    error
		user   User
		secret string

		result  interface{}
		data    url.Values
		reqBody apple.AppValidationTokenRequest

		request *http.Request
		res     *http.Response

		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	enc = user.GetSocFetchUsr(pMmbSocCertCd, pSocCertCd)
	if enc != nil {
		return
	}
	if len(user.UserID) < 1 {
		return enc.NewErrNCode("SendSocRevoke --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg, enc)
	}
	if len(user.Email) < 1 {
		return enc.NewErrNCode("SendSocRevoke --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg, enc)
	}

	// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
	// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
	// -------------3-4. 엑세스토큰으로 회원정보를 조회 - 소셜인증코드(엑세스토큰), 소셜연동키(소셜회원번호), 회원상태코드(MB00500005) 등
	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SendSocRevoke --> getMmbInfoNSocial()", enc.Error())
		return
	}

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		utility.PrintLog(bcncommon.SystemLogError, "SendSocRevoke --> mmbInfo.MmbRegId providerLoginDvCd[user.Provider]", providerLoginDvCd[user.Provider], "user.Email", user.Email)
		return enc.NewErrNCode("SendSocRevoke --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
	}

	// 회원 검증
	if strings.Compare(user.UserID, msgi.SocGearKy) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SendSocRevoke --> Compare(user.UserID, msgi.SocGearKy)", user.UserID, msgi.SocGearKy)
		return enc.NewErrNCode("SendSocRevoke --> Compare(user.UserID, msgi.SocGearKy)", bcnmafiacommon.E000400056, bcnmafiacommon.E000400056Caus, bcnmafiacommon.E000400056Msg, errors.New("소셜 연동키와 유일한 사용자 아이디 불일치"))
	}

	// 요청자와 소셜로그인한 사람 일치 여부
	switch {
	case len(pMmbNo) > 0 && len(pMmbRegId) > 0:
		if strings.Compare(mmbInfo.MmbNo, pMmbNo) != 0 || strings.Compare(mmbInfo.MmbRegId, pMmbRegId) != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "SendSocRevoke --> Compare(mmbInfo.MmbNo, pMmbNo)", mmbInfo.MmbNo, pMmbNo)
			utility.PrintLog(bcncommon.SystemLogError, "SendSocRevoke --> Compare(mmbInfo.MmbRegId, pMmbRegId)", mmbInfo.MmbRegId, pMmbRegId)
			return enc.NewErrNCode("SendSocRevoke --> Compare(user.UserID, msgi.SocGearKy)", bcnmafiacommon.E000400058, bcnmafiacommon.E000400058Caus, bcnmafiacommon.E000400058Msg, nil)
		}
	case len(pMmbNo) > 0 && len(pMmbRegId) < 1:
		if strings.Compare(mmbInfo.MmbNo, pMmbNo) != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "SendSocRevoke --> Compare(mmbInfo.MmbNo, pMmbNo)", mmbInfo.MmbNo, pMmbNo)
			return enc.NewErrNCode("SendSocRevoke --> Compare(user.UserID, msgi.SocGearKy)", bcnmafiacommon.E000400058, bcnmafiacommon.E000400058Caus, bcnmafiacommon.E000400058Msg, nil)
		}
	case len(pMmbNo) < 1 && len(pMmbRegId) > 0:
		if strings.Compare(mmbInfo.MmbRegId, pMmbRegId) != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "SendSocRevoke --> Compare(mmbInfo.MmbRegId, pMmbRegId)", mmbInfo.MmbRegId, pMmbRegId)
			return enc.NewErrNCode("SendSocRevoke --> Compare(user.UserID, msgi.SocGearKy)", bcnmafiacommon.E000400058, bcnmafiacommon.E000400058Caus, bcnmafiacommon.E000400058Msg, nil)
		}
	default:
		return enc.NewErrNCode("SendSocRevoke --> Compare(user.UserID, msgi.SocGearKy)", bcnmafiacommon.E000400060, bcnmafiacommon.E000400060Caus, bcnmafiacommon.E000400060Msg, nil)
	}

	// 설정 파일에서 각 공급자별 정보를 가져옴
	authCnfgrn := utility.GetConfig()

	// 각 공급자별 처리
	if strings.Compare(pMmbSocCertCd, bcnmafiamem.Apl) == 0 {

		// Generate the client secret used to authenticate with Apple's validation servers
		// Refer to the example files to see where to get secret, teamID, clientID, keyID

		//signingKey - Private key from Apple obtained by going to the keys section of the developer section
		//teamID - Your 10-character Team ID
		//clientID - Your Services ID, e.g. com.aaronparecki.services
		//keyID - Find the 10-char Key ID value from the portal
		secret, err = apple.GenerateClientSecret(authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, authCnfgrn.AuthConfig.AuthPrvds.Apple.Tid, authCnfgrn.AuthConfig.AuthPrvds.Apple.Bid, authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky)
		if err != nil {
			return enc.NewErrNCode("SendSocRevoke() --> apple.GenerateClientSecret()", bcnmafiacommon.E001400011, bcnmafiacommon.E001400011Caus, bcnmafiacommon.E001400011Msg, err)
		}
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocRevoke --> secret", secret)
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocRevoke --> providersName[pMmbSocCertCd]", providersName[pMmbSocCertCd])

		reqBody = apple.AppValidationTokenRequest{
			ClientID:     authCnfgrn.AuthConfig.AuthPrvds.Apple.Bid,
			ClientSecret: secret,
			Code:         pSocCertCd,
		}
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocRevoke --> reqBody", reqBody)

		data = url.Values{}
		data.Set("client_id", reqBody.ClientID)
		data.Set("client_secret", reqBody.ClientSecret)
		data.Set("token", reqBody.Code)

		request, err = http.NewRequestWithContext(ctx, "POST", bcnmafiamem.RevokeAplUri, strings.NewReader(data.Encode()))
		if err != nil {
			return enc.NewErrNCode("SendSocRevoke() --> http.NewRequestWithContext()", bcnmafiacommon.E000400059, bcnmafiacommon.E000400059Caus, bcnmafiacommon.E000400059Msg, err)
		}

		client := NewWithURL(bcnmafiamem.RevokeAplUri)

		request.Header.Add("content-type", bcnmafiamem.ContentType)
		request.Header.Add("accept", bcnmafiamem.AcceptHeader)
		request.Header.Add("user-agent", bcnmafiamem.UserAgent) // apple requires a user agent

		res, err = client.client.Do(request)
		if err != nil {
			return enc.NewErrNCode("SendSocRevoke() --> client.Do(request)", bcnmafiacommon.E001400015, bcnmafiacommon.E001400015Caus, bcnmafiacommon.E001400015Msg, err)
		}

		defer res.Body.Close()

		err = json.NewDecoder(res.Body).Decode(result)
		if err != nil {
			utility.SprintfLog(bcncommon.SystemLogError, "SendSocRevoke --> Decode", err)
			utility.SprintfLog(bcncommon.SystemLogError, "SendSocRevoke --> res.Body", res.Body)
			utility.SprintfLog(bcncommon.SystemLogError, "SendSocRevoke --> result", result)
			return enc.NewErrNCode("SendSocRevoke() --> Decode(result)", bcnmafiacommon.E001400002, bcnmafiacommon.E001400002Caus, bcnmafiacommon.E001400002Msg, err)
		}
		return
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

// DelMbrReq : member hard delete
// @Summary : 회원삭제시 DB delete
// @Description :
// @Param db *gorm.DB, pDelMbrInfoReq *bmlmafiamem.DelMbrInfoReq
// @Return gin.H
// TODO: 개발 완료 후 서비스 오픈시 삭제 예정
func DelMbrReq(db *gorm.DB, ctx context.Context, pRequest *bmlmafiamem.DelMbrInfoReq) (bmlmafiamem.MmbInfoForDel, bool, string, string) {
	var (
		err            error
		mmbInfoForDels []bmlmafiamem.MmbInfoForDel
		mmbInfo        dbmlmafiamem.MmbInfo
		msgi           dbmlmafiamem.MmbSocGearInfo
		mmbDvic        dbmlmafiamem.MmbDvic
		rClient        utility.RedisClient
		testDb         *gorm.DB
	)
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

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
		return mmbInfoForDels[0], false, "", "삭제조건 불충분으로 오류 발생"
	}
	testDb = testDb.Find(&mmbInfoForDels)
	err = testDb.Error
	if err != nil {
		return mmbInfoForDels[0], false, "", err.Error()
	}
	if testDb.RowsAffected < 1 {
		return mmbInfoForDels[0], false, "", "회원정보 조회 실패. 회원이 아닙니다."
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {

		return mmbInfoForDels[0], false, "", err.Error()
	}

	for i, v := range mmbInfoForDels {

		if len(v.MmbRegId) > 0 {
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
					return mmbInfoForDels[0], false, "", err.Error()
				}
				if testDb.RowsAffected < 1 {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbDvic failed", err.Error())
					return mmbInfoForDels[0], false, "", err.Error()
				}
			}

			if i == 0 {

				if len(v.MmbSocCertCd) > 0 {
					msgi.MmbRegId = v.MmbRegId
					msgi.MmbSocCertCd = v.MmbSocCertCd
					// 소셜연동정보 삭제
					testDb = tx.Delete(&msgi, &msgi)
					err = testDb.Error
					if err != nil {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogDebug, "delete msgi failed", err.Error())
						return mmbInfoForDels[0], false, "", err.Error()
					}
					if testDb.RowsAffected < 1 {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogDebug, "delete msgi failed", err.Error())
						return mmbInfoForDels[0], false, "", err.Error()
					}
				}

				mmbInfo.MmbRegId = v.MmbRegId
				// 회원정보 삭제
				testDb = tx.Delete(&mmbInfo, &mmbInfo)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbInfo failed", err.Error())
					return mmbInfoForDels[0], false, "", err.Error()
				}
				if testDb.RowsAffected < 1 {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbInfo failed", err.Error())
					return mmbInfoForDels[0], false, "", err.Error()
				}

				// 앱세션토큰삭제 레디스
				err = rClient.DelKey(v.MmbRegId)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogDebug, "Error to delete redis appToken", err.Error())
				}
			}
		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "DelMbrReq Commit", txErr.Error())
		tx.Rollback()
		return mmbInfoForDels[0], false, "", txErr.Error()
	}

	return mmbInfoForDels[0], true, "", ""
}

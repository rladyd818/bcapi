package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/apple"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/kakao"
	"gorm.io/gorm"
	"log"
)

var (
	// 소셜 인증 공급자의 공통코드와 공급자명
	providersName = map[string]string{
		"MB00400001": "kakao",
		"MB00400002": "apple",
		"MB00400003": "google",
	}
)

func init() {
	initAuthProviders()
}

// function name :
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func memfunctionname(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// 인증을 위한 초기화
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
	appleRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Apple.RdrtPath
	googleRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Google.RdrtPath
	kakaoRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Kakao.RdrtPath
	utility.PrintLog(bcncommon.SystemLogTrace, "--> AUTH SERVICE URL", authCnfgrn.AuthConfig.SvcURL)
	utility.PrintLog(bcncommon.SystemLogTrace, "--> REDIRECT PATH", "APPLE", appleRedirectPath, "GOOGLE", googleRedirectPath, "KAKAO", kakaoRedirectPath)

	goth.UseProviders(
		apple.New(authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky, authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, appleRedirectPath, nil, apple.ScopeName, apple.ScopeEmail),
		google.New(authCnfgrn.AuthConfig.AuthPrvds.Google.Ky, authCnfgrn.AuthConfig.AuthPrvds.Google.Secrt, googleRedirectPath, "email", "profile"),
		kakao.New(authCnfgrn.AuthConfig.AuthPrvds.Kakao.Ky, authCnfgrn.AuthConfig.AuthPrvds.Kakao.Secrt, kakaoRedirectPath),
	)

	/*
			// OpenID Connect is based on OpenID Connect Auto Discovery URL (https://openid.net/specs/openid-connect-discovery-1_0-17.html)
			// because the OpenID Connect provider initialize it self in the New(), it can return an error which should be handled or ignored
			// ignore the error for now
			connect, _ := openidConnect.New(authCnfgrn.AuthConfig.Openid.Ky, authCnfgrn.AuthConfig.Openid.Secrt, authCnfgrn.AuthConfig.Openid.RdrtPath, authCnfgrn.AuthConfig.Openid.DscvrURL)
			if connect != nil {
				goth.UseProviders(connect)
			}

		ProvidersStringMap["apple"] = "Apple"
		ProvidersStringMap["google"] = "Google"
		ProvidersStringMap["kakao"] = "Kakao"

		for k := range ProvidersStringMap {
			ProvidersKeyArray = append(ProvidersKeyArray, k)
		}
		sort.Strings(ProvidersKeyArray)
	*/
}

// SocialCertfc
// @Summary :
// @Description : 소셜 인증 요청(토큰 요청)
// @Param db *gorm.DB,
// @Return bool, string, string
// 인증 콜백 - 토큰받기
func SocialCertfc(c *gin.Context, db *gorm.DB, socCertReqInfo mem.ReqSocCertInfo) gin.H {
	res := c.Writer
	req := c.Request

	utility.PrintLog(bcncommon.SystemLogDebug, "---------SocialCertfc", "provider", providersName[socCertReqInfo.MmbSocCertCd], "code", socCertReqInfo.SocCertCd)

	q := req.URL.Query()
	// 공통코드에서 조회한 소셜 공급자명을 provider에 저장
	q.Add("provider", providersName[socCertReqInfo.MmbSocCertCd])
	// 카카오로부터 받은 인증 코드를 code 키에 추가해 줌으로써 gothic.CompleteUserAuth에서 그 코드로 엑세스토큰을 요청함.
	q.Add("code", socCertReqInfo.SocCertCd)
	req.URL.RawQuery = q.Encode()

	user, err := gothic.CompleteUserAuth(res, req)
	if err != nil {
		log.Println(res, err)
		return utility.DfltRspns("", err.Error())
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "AUTH SocialCertfc", "provider : ", user.Provider,
		"\nlocation : ", user.Location,
		"\nfirstname : ", user.FirstName,
		"\nlastname : ", user.LastName,
		"\nname : ", user.Name,
		"\nnickname : ", user.NickName,
		"\naccessToken : ", user.AccessToken,
		"\nexpiresAt : ", user.ExpiresAt,
		"\nidToken : ", user.IDToken,
		"\nrefreshToken : ", user.RefreshToken)

	rslt := gin.H{
		bcncommon.CommonResultD: mem.ResSocCertInfo{
			SessTkn:      user.AccessToken,
			MmbStCd:      "",
			MmbNtryStMsg: "",
		},
	}

	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

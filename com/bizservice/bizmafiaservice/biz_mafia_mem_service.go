package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/apple"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/kakao"
	"github.com/markbates/goth/providers/openidConnect"
	"gorm.io/gorm"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"sort"
)

var ProvidersStringMap = make(map[string]string)
var ProvidersKeyArray []string

// TODO : 인증 개발용 더미. 삭제 예정
// 인덱스 페이지
var indexTemplate = `
<!doctype html>
<html>
<head>
<title>Google SignIn</title>
<link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.4.1/css/bootstrap.min.css"> <!-- load bulma css -->
<link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/font-awesome/4.7.0/css/font-awesome.min.css"> <!-- load fontawesome -->
<style>
body        { padding-top:70px; }
</style>
</head>
<body>
<div class="container">
<div class="jumbotron text-center text-success">
<h1><span class="fa fa-lock"></span> Social Authentication</h1>
<p>Login or Register with:</p>
<a href="/nftwebapi/mem/apple" class="btn btn-danger"><span class="fa fa-apple"></span> SignIn with apple</a>
<a href="/nftwebapi/mem/kakao" class="btn btn-danger"><span class="fa fa-kakao"></span> SignIn with Kakao</a>
<a href="/nftwebapi/mem/google" class="btn btn-danger"><span class="fa fa-google"></span> SignIn with Google</a>
</div>
</div>
</body>
</html>
`

// TODO : 인증 개발용 더미. 삭제 예정
// 유저정보 페이지
var userTemplate = `
<p><a href="http://ec2-15-164-195-182.ap-northeast-2.compute.amazonaws.com:8081/auth/logout/{{.Provider}}">logout</a></p>
<p>Name: {{.Name}} [{{.LastName}}, {{.FirstName}}]</p>
<p>Email: {{.Email}}</p>
<p>NickName: {{.NickName}}</p>
<p>Location: {{.Location}}</p>
<p>AvatarURL: {{.AvatarURL}} <img src="{{.AvatarURL}}"></p>
<p>Description: {{.Description}}</p>
<p>UserID: {{.UserID}}</p>
<p>AccessToken: {{.AccessToken}}</p>
<p>ExpiresAt: {{.ExpiresAt}}</p>
<p>RefreshToken: {{.RefreshToken}}</p>
`

func init() {
	/*
		// 통합 인증 라우터 등록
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
	er := godotenv.Load(".env")

	if er != nil {
		log.Fatalf("Error loading .env file")
	}

	authCnfgrn := utility.GetAuthCnfgrn()
	serviceURL := utility.GetServiceURLAccdgt(utility.GetConfig().SystemMode)
	appleRedirectPath := serviceURL + authCnfgrn.AuthConfig.AuthPrvds.Apple.RdrtPath
	googleRedirectPath := serviceURL + authCnfgrn.AuthConfig.AuthPrvds.Google.RdrtPath
	kakaoRedirectPath := serviceURL + authCnfgrn.AuthConfig.AuthPrvds.Kakao.RdrtPath
	utility.PrintLog(bcncommon.SystemLogTrace, "--> AUTH SERVICE URL", serviceURL)
	utility.PrintLog(bcncommon.SystemLogTrace, "--> REDIRECT PATH", "APPLE", appleRedirectPath, "GOOGLE", googleRedirectPath, "KAKAO", kakaoRedirectPath)

	goth.UseProviders(
		apple.New(authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky, authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, appleRedirectPath, nil, apple.ScopeName, apple.ScopeEmail),
		google.New(authCnfgrn.AuthConfig.AuthPrvds.Google.Ky, authCnfgrn.AuthConfig.AuthPrvds.Google.Secrt, googleRedirectPath, "email", "profile"),
		kakao.New(authCnfgrn.AuthConfig.AuthPrvds.Kakao.Ky, authCnfgrn.AuthConfig.AuthPrvds.Kakao.Secrt, kakaoRedirectPath),
	)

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
}

// function name :
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func memfunctionname(db *gorm.DB) (bool, string, string) {

	return true, "", ""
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
	if req.Form == nil {
		req.Form = url.Values{}
	}
	if req.PostForm == nil {
		req.PostForm = url.Values{}
	}

	store := sessions.NewCookieStore([]byte(socCertReqInfo.SocCertCd))
	gothic.Store = store

	req.PostForm.Add("provider", "kakao")
	req.URL.Query().Add("provider", "kakao")
	req.Form.Add("provider", "kakao")
	req.Header.Add("provider", "kakao")

	utility.PrintLog(bcncommon.SystemLogDebug, "~~~ provider post", req.PostForm.Get("provider"))
	utility.PrintLog(bcncommon.SystemLogDebug, "~~~ provider url", req.URL.Query().Get("provider"))
	utility.PrintLog(bcncommon.SystemLogDebug, "~~~ provider form", req.Form.Get("provider"))
	utility.PrintLog(bcncommon.SystemLogDebug, "~~~ provider header", req.Header.Get("provider"))

	// 카카오로부터 받은 인증 코드를 code 키에 추가해 줌으로써 gothic.CompleteUserAuth에서 그 코드로 엑세스토큰을 요청함.
	req.Form.Add("code", socCertReqInfo.SocCertCd)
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

// CalbkAuthtcn
// @Summary :
// @Description : 인증 요청 후 회신받는 함수로써 유저 정보 및 토큰을 받게됨
// @Param db *gorm.DB,
// @Return bool, string, string
// 인증 콜백 - 토큰받기
func CalbkAuthtcn(c *gin.Context) {
	res := c.Writer
	req := c.Request
	user, err := gothic.CompleteUserAuth(res, req)
	if err != nil {
		log.Println(res, err)
		return
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "AUTH callback", "provider : ", user.Provider,
		"\nlocation : ", user.Location,
		"\nfirstname : ", user.FirstName,
		"\nlastname : ", user.LastName,
		"\nname : ", user.Name,
		"\nnickname : ", user.NickName,
		"\naccessToken : ", user.AccessToken,
		"\nexpiresAt : ", user.ExpiresAt,
		"\nidToken : ", user.IDToken,
		"\nrefreshToken : ", user.RefreshToken)
	t, _ := template.New("foo").Parse(userTemplate)
	err = t.Execute(res, user)
	if err != nil {
		// TODO exception
		return
	}
}

func Logout(c *gin.Context) {
	res := c.Writer
	req := c.Request
	utility.PrintLog(bcncommon.SystemLogDebug, "AUTH logout", "logout provider : ", c.Param("provider"))
	err := gothic.Logout(res, req)
	if err != nil {
		// TODO exception
		log.Println("Logout ERROR", err.Error())
		return
	}
	res.Header().Set("Location", "/")
	res.WriteHeader(http.StatusTemporaryRedirect)
}

// CmpltUsrAuthtctn
// @Summary :
// @Description : 세션이 있다면 유저 정보를 가져오고, 없다면 인증(토큰) 요청
// @Param db *gorm.DB,
// @Return bool, string, string
func CmpltUsrAuthtctn(db *gorm.DB, c *gin.Context) (bool, string, string) {
	res := c.Writer
	req := c.Request
	q := c.Request.URL.Query()
	utility.PrintLog(bcncommon.SystemLogDebug, "completeUserAuth", "provider : ", c.Param("provider"))
	q.Add("provider", c.Param("provider"))
	c.Request.URL.RawQuery = q.Encode()
	gothUser, err := gothic.CompleteUserAuth(res, req)
	utility.PrintLog(bcncommon.SystemLogDebug, "AUTH User Info", "provider : ", gothUser.Provider,
		"\nlocation : ", gothUser.Location,
		"\nfirstname : ", gothUser.FirstName,
		"\nlastname : ", gothUser.LastName,
		"\nname : ", gothUser.Name,
		"\nnickname : ", gothUser.NickName,
		"\naccessToken : ", gothUser.AccessToken,
		"\nexpiresAt : ", gothUser.ExpiresAt,
		"\nidToken : ", gothUser.IDToken,
		"\nrefreshToken : ", gothUser.RefreshToken,
		"\nerr : ", err)
	if err == nil {
		t, _ := template.New("foo").Parse(userTemplate)
		err := t.Execute(res, gothUser)
		if err != nil {
			// TODO exception
			return false, "", ""
		}
		return true, "", ""
	} else {
		gothic.BeginAuthHandler(res, req)
		return true, "", ""
	}
}

// TODO : 인증 개발용 더미. 삭제 예정
// 인증 첫페이지
func ReqAuth(res http.ResponseWriter, providerIndex *mem.ProviderIndex) {
	t, _ := template.New("foo").Parse(indexTemplate)
	err := t.Execute(res, providerIndex)
	if err != nil {
		// TODO exception
		return
	}
}

package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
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
	"os"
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
<a href="/mafia/auth/apple" class="btn btn-danger"><span class="fa fa-apple"></span> SignIn with apple</a>
<a href="/mafia/auth/kakao" class="btn btn-danger"><span class="fa fa-kakao"></span> SignIn with Kakao</a>
<a href="/mafia/auth/google" class="btn btn-danger"><span class="fa fa-google"></span> SignIn with Google</a>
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

	serviceURL := os.Getenv(utility.GetConfig().SystemMode + "_URL")
	appleRedirectPath := serviceURL + os.Getenv("APPLE_REDIRECT_URL_PATH")
	googleRedirectPath := serviceURL + os.Getenv("GOOGLE_REDIRECT_URL_PATH")
	kakaoRedirectPath := serviceURL + os.Getenv("KAKAO_REDIRECT_URL_PATH")
	utility.PrintLog(bcncommon.SystemLogTrace, "AUTH environment", "systemMode : ", utility.GetConfig().SystemMode, "URL : ", os.Getenv(utility.GetConfig().SystemMode+"_URL"))
	utility.PrintLog(bcncommon.SystemLogTrace, "** REDIRECT PATH **", "APPLE", appleRedirectPath, "GOOGLE", googleRedirectPath, "KAKAO", kakaoRedirectPath)

	goth.UseProviders(
		apple.New(os.Getenv("APPLE_KEY"), os.Getenv("APPLE_SECRET"), appleRedirectPath, nil, apple.ScopeName, apple.ScopeEmail),
		google.New(os.Getenv("GOOGLE_KEY"), os.Getenv("GOOGLE_SECRET"), googleRedirectPath, "email", "profile"),
		kakao.New(os.Getenv("KAKAO_KEY"), os.Getenv("KAKAO_SECRET"), kakaoRedirectPath),
	)

	// OpenID Connect is based on OpenID Connect Auto Discovery URL (https://openid.net/specs/openid-connect-discovery-1_0-17.html)
	// because the OpenID Connect provider initialize it self in the New(), it can return an error which should be handled or ignored
	// ignore the error for now
	connect, _ := openidConnect.New(os.Getenv("OPENID_CONNECT_KEY"), os.Getenv("OPENID_CONNECT_SECRET"), serviceURL+os.Getenv("OPENID_REDIRECT_URL_PATH"), os.Getenv("OPENID_CONNECT_DISCOVERY_URL"))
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

// CalbkAuthtctn
// @Summary :
// @Description : 인증 요청 후 회신받는 함수로써 유저 정보 및 토큰을 받게됨
// @Param db *gorm.DB,
// @Return bool, string, string
// 인증 콜백 - 토큰받기
func CalbkAuthtctn(c *gin.Context) {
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
	if gothUser, err := gothic.CompleteUserAuth(res, req); err == nil {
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

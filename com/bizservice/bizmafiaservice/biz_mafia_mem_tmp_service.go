// 향후 인증 개발 완료 후 삭제할 파일
package bizmafiaservice

import (
	"bytes"
	"compress/gzip"
	"html/template"
	"log"
	"net/http"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
)

var ProvidersStringMap = make(map[string]string)
var ProvidersKeyArray []string

// ProviderIndex : 인증 공급자
type ProviderIndex struct {
	Providers    []string
	ProvidersMap map[string]string
}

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
<a href="/mafiaa/mem/auth/apple" class="btn btn-danger"><span class="fa fa-apple"></span> SignIn with apple</a>
<a href="/mafiaa/mem/auth/kakao" class="btn btn-danger"><span class="fa fa-kakao"></span> SignIn with Kakao</a>
<a href="/mafiaa/mem/auth/google" class="btn btn-danger"><span class="fa fa-google"></span> SignIn with Google</a>
</div>
</div>
</body>
</html>
`

// 유저정보 페이지
var userTemplate = `
<p><a href="/mafiaa/mem/logout/{{.Provider}}">logout</a></p>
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

var (
	logoutTemplate = `
<p><a href="/mafiaa/mem/logout/{{.Provider}}">logout</a></p>
<h3><span class="fa fa-lock"></span> ** Provider **</h3>
<p>{{.Provider}}</p>
<h3><span class="fa fa-lock"></span> ** Code **</h3>
<p>{{.Code}}</p>
<h3><span class="fa fa-lock"></span> ** State **</h3>
<p>{{.State}}</p>
`
)

// ReqAuth 인증 첫페이지
func ReqAuth(res http.ResponseWriter, providerIndex *ProviderIndex) {
	//gothic.StoreInSession(gothic.SessionName, "", nil, res)
	t, _ := template.New("foo").Parse(indexTemplate)
	err := t.Execute(res, providerIndex)
	if err != nil {
		return
	}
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
	utility.SprintfLog(bcncommon.SystemLogDebug, "CALLBACK -> res : ", res)
	utility.SprintfLog(bcncommon.SystemLogDebug, "CALLBACK -> req : ", req)
	user, err := gothic.CompleteUserAuth(res, req)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CALLBACK -> CompleteUserAuth.err : ", err.Error())
		log.Println(res, err)
		return
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "@@@@@@@@@ AUTH callback", "provider : ", user.Provider,
		"\nlocation : ", user.Location,
		"\nfirstname : ", user.FirstName,
		"\nlastname : ", user.LastName,
		"\nname : ", user.Name,
		"\nnickname : ", user.NickName,
		"\naccessToken : ", user.AccessToken,
		"\nexpiresAt : ", user.ExpiresAt,
		"\nidToken : ", user.IDToken,
		"\nrefreshToken : ", user.RefreshToken,
		"\nstate : ", gothic.GetState(req),
	)
	t, _ := template.New("foo").Parse(userTemplate)
	err = t.Execute(res, user)
	if err != nil {
		return
	}
}

// CalbkAuthtcnEmpty 인증코드를 요청 후 콜백되는 함수
// 인증코드 및 상태를 반환 - 받은 값으로 소셜인증API에 값을 채워 요청하면 엑세스토큰을 받을 수 있음
// 콜백시 엑세스 토큰까지 발급 받아버리면 하나의 인증코드로 토큰을 여러번 받아 오류가 발생하기 때문에 토큰은 발급하지 않은 인증코드를 사용하여야 함
func CalbkAuthtcnEmpty(c *gin.Context) {
	var (
		err          error
		providerName string
	)

	res := c.Writer
	req := c.Request
	queryString := req.URL.RawQuery
	type authCode struct {
		Provider string
		Code     string
		State    string
	}
	providerName, err = gothic.GetProviderName(req)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, ">>>> GetAuthCode.GetProviderName", goth.User{}.UserID, err.Error())
		return
	}
	slice := strings.Split(queryString, "=")
	sliceCode := strings.Split(slice[1], "&")
	authCodeSt := authCode{
		Provider: providerName,
		Code:     sliceCode[0],
		State:    slice[2],
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "AUTH Code %s", authCodeSt.Code)
	utility.PrintLog(bcncommon.SystemLogDebug, "AUTH State %s", authCodeSt.State)
	t, _ := template.New("foo").Parse(logoutTemplate)
	err = t.Execute(res, authCodeSt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "logoutTemplate Execute %+v", err)
		return
	}
}

// Logout 소셜 인증 로그아웃
func Logout(c *gin.Context) {
	res := c.Writer
	req := c.Request
	utility.PrintLog(bcncommon.SystemLogDebug, "AUTH logout", "logout provider : ", c.Param("provider"))
	err := gothic.Logout(res, req)
	if err != nil {
		log.Println("Logout ERROR", err.Error())
		return
	}
	res.Header().Set("Location", "/mafiaa/mem/test")
	res.WriteHeader(http.StatusTemporaryRedirect)
}

func gzipString(value string) string {
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	if _, err := gz.Write([]byte(value)); err != nil {
		return "err"
	}
	if err := gz.Flush(); err != nil {
		return "err"
	}
	if err := gz.Close(); err != nil {
		return "err"
	}

	return b.String()
}

// CmpltUsrAuthtctn
// @Summary :
// @Description : 세션이 있다면 유저 정보를 가져오고, 없다면 인증(토큰) 요청
// @Param db *gorm.DB,
// @Return bool, string, string
func CmpltUsrAuthtctn(c *gin.Context) (bool, string, string) {
	res := c.Writer
	req := c.Request
	q := c.Request.URL.Query()
	utility.PrintLog(bcncommon.SystemLogDebug, "completeUserAuth", "provider : ", c.Param("provider"))
	q.Add("provider", c.Param("provider"))
	c.Set("provider", c.Param("provider"))
	c.Request.URL.Query().Set("state", c.Param("state"))
	//c.Request.Form.Set(c.Param("provider"), req)
	c.Request.URL.RawQuery = q.Encode()

	//sess := faux.Session{Name: "Homer Simpson", Email: "homer@example.com"}
	//session, _ := gothic.Store.Get(req, gothic.SessionName)
	//session.Values["faux"] = gzipString(sess.Marshal())
	//err := session.Save(req, res)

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
			return false, "", ""
		}
		return true, "", ""
	} else {
		utility.SprintfLog(bcncommon.SystemLogDebug, "BeginAuthHandler", "BeginAuthHandler : ", req)
		gothic.BeginAuthHandler(res, req)
		return true, "", ""
	}
}

// GetAuthCode
// @Summary :
// @Description : 클라이언트 앱에서 인증코드 받는 것까지의 시뮬레이션 코드
// @Param db *gorm.DB,
// @Return bool, string, string
func GetAuthCode(c *gin.Context) (bool, string, string) {
	res := c.Writer
	req := c.Request

	q := req.URL.Query()
	// 공통코드에서 조회한 소셜 공급자명을 provider에 저장
	q.Add("provider", "kakao")
	// 카카오로부터 받은 인증 코드를 code 키에 추가해 줌으로써 gothic.CompleteUserAuth에서 그 코드로 엑세스토큰을 요청함.
	req.URL.RawQuery = q.Encode()

	authUrl, err := gothic.GetAuthURL(res, req)

	utility.PrintLog(bcncommon.SystemLogDebug, "*** authUrl", authUrl)

	providerName, err := gothic.GetProviderName(req)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, ">>>> GetAuthCode.GetProviderName", goth.User{}.UserID, err.Error())
		return true, goth.User{}.UserID, err.Error()
	}

	provider, err := goth.GetProvider(providerName)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, ">>>> GetAuthCode.GetProvider", goth.User{}.UserID, err.Error())
		return true, goth.User{}.UserID, err.Error()
	}

	value, err := gothic.GetFromSession(providerName, req)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, ">>>> GetAuthCode.GetFromSession", goth.User{}.UserID, err.Error())
		return true, goth.User{}.UserID, err.Error()
	}
	defer gothic.Logout(res, req)
	sess, err := provider.UnmarshalSession(value)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, ">>>> GetAuthCode.UnmarshalSession", goth.User{}.UserID, err.Error())
		return true, goth.User{}.UserID, err.Error()
	}

	/*
		err = validateState(c, sess)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, ">>>> GetAuthCode.validateState", goth.User{}.UserID, err.Error())
			return true, goth.User{}.UserID, err.Error()
		}
	*/

	user, err := provider.FetchUser(sess)
	if err == nil {
		// user can be found with existing session data
		utility.PrintLog(bcncommon.SystemLogDebug, ">>>> GetAuthCode.FetchUser", user.UserID, err.Error())
		return true, user.UserID, err.Error()
	}

	utility.PrintLog(bcncommon.SystemLogDebug, ">>>> GetAuthCode", sess.Marshal())
	authUrl, err = sess.GetAuthURL()
	utility.PrintLog(bcncommon.SystemLogDebug, ">>>> GetAuthCode", authUrl)

	return true, "", ""
}

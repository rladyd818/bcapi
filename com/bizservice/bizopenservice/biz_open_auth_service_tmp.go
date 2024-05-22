package bizopenservice

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	gothapple "github.com/markbates/goth/providers/apple"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/kakao"
	"github.com/markbates/goth/providers/openidConnect"
	"html/template"
	"log"
	"net/http"
	"sort"
	"strings"
)

var ProvidersStringMap = make(map[string]string)
var ProvidersKeyArray []string

// ProviderIndex : 인증 공급자
type ProviderIndex struct {
	Providers    []string
	ProvidersMap map[string]string
}

func init() {
	ProvidersStringMap["apple"] = "Apple"
	ProvidersStringMap["google"] = "Google"
	ProvidersStringMap["kakao"] = "Kakao"

	for k := range ProvidersStringMap {
		ProvidersKeyArray = append(ProvidersKeyArray, k)
	}
	sort.Strings(ProvidersKeyArray)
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
<a href="/auth/join/apple/1.0.0" class="btn btn-danger"><span class="fa fa-apple"></span> SignIn with apple</a>
<a href="/auth/join/kakao/1.0.0" class="btn btn-danger"><span class="fa fa-kakao"></span> SignIn with Kakao</a>
<a href="/auth/join/google/1.0.0" class="btn btn-danger"><span class="fa fa-google"></span> SignIn with Google</a>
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

func SocStart(res http.ResponseWriter) {
	//gothic.StoreInSession(gothic.SessionName, "", nil, res)
	res.Header().Set("Content-Type", "text/html; charset=utf-8")
	t, err := template.New("index").Parse(indexTemplate)
	if err != nil {
		log.Printf("Template parse error: %v", err)
		http.Error(res, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = t.Execute(res, nil)
	if err != nil {
		log.Printf("Template execute error: %v", err)
		http.Error(res, "Internal Server Error", http.StatusInternalServerError)
	}
}

func SocLgn() {

}

func SocJn(c *gin.Context) {
	var (
		appleRedirectPath  string
		googleRedirectPath string
		kakaoRedirectPath  string
		serviceUrl         string
	)

	// service host
	serviceUrl = app.GetConfig().AuthConfig.SvcURL
	if strings.Compare(app.GetConfig().SystemMode, bcncommon.SystemModeLocal) == 0 {
		serviceUrl = "http://localhost:8081"
	}

	// redirect_uri
	appleRedirectPath = serviceUrl + app.GetConfig().AuthConfig.AuthPrvds.Apple.RdrtJnPath
	googleRedirectPath = serviceUrl + app.GetConfig().AuthConfig.AuthPrvds.Google.RdrtJnPath
	kakaoRedirectPath = serviceUrl + app.GetConfig().AuthConfig.AuthPrvds.Kakao.RdrtJnPath
	utility.PrintLog(nil, bcncommon.SystemLogTrace, "--> AUTH SERVICE URL", serviceUrl)
	utility.PrintLog(nil, bcncommon.SystemLogTrace, "--> REDIRECT PATH" /*"APPLE", appleRedirectPath,*/, "GOOGLE", googleRedirectPath, "KAKAO", kakaoRedirectPath)

	goth.UseProviders(
		gothapple.New(app.GetConfig().AuthConfig.AuthPrvds.Apple.Ky, app.GetConfig().AuthConfig.AuthPrvds.Apple.Secrt, appleRedirectPath, nil, gothapple.ScopeName, gothapple.ScopeEmail),
		google.New(app.GetConfig().AuthConfig.AuthPrvds.Google.Ky, app.GetConfig().AuthConfig.AuthPrvds.Google.Secrt, googleRedirectPath, "email", "profile"),
		kakao.New(app.GetConfig().AuthConfig.AuthPrvds.Kakao.Ky, app.GetConfig().AuthConfig.AuthPrvds.Kakao.Secrt, kakaoRedirectPath),
	)

	//OpenID Connect is based on OpenID Connect Auto Discovery URL (https://openid.net/specs/openid-connect-discovery-1_0-17.html)
	//because the OpenID Connect provider initialize it self in the New(), it can return an error which should be handled or ignored
	//ignore the error for now
	connect, _ := openidConnect.New(app.GetConfig().AuthConfig.AuthPrvds.Kakao.Ky, app.GetConfig().AuthConfig.AuthPrvds.Kakao.Secrt, kakaoRedirectPath, "")
	if connect != nil {
		goth.UseProviders(connect)
	}

	res := c.Writer
	req := c.Request
	q := c.Request.URL.Query()
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "completeUserAuth", "provider : ", c.Param("provider"))
	q.Add("provider", c.Param("provider"))
	c.Set("provider", c.Param("provider"))
	c.Request.URL.Query().Set("state", c.Param("state"))
	// c.Request.Form.Set(c.Param("provider"), req)
	c.Request.URL.RawQuery = q.Encode()

	// sess := faux.Session{Name: "Homer Simpson", Email: "homer@example.com"}
	// session, _ := gothic.Store.Get(req, gothic.SessionName)
	// session.Values["faux"] = gzipString(sess.Marshal())
	// err := session.Save(req, res)

	gothUser, err := gothic.CompleteUserAuth(res, req)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "AUTH User Info", "provider : ", gothUser.Provider,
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
			return
		}
	} else {
		utility.SprintfLog(bcncommon.SystemLogDebug, "BeginAuthHandler", "BeginAuthHandler : ", req)
		gothic.BeginAuthHandler(res, req)
	}
}

func SocLgot(c *gin.Context) {
	res := c.Writer
	req := c.Request
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "AUTH logout", "logout provider : ", c.Param("provider"))
	err := gothic.Logout(res, req)
	if err != nil {
		log.Println("Logout ERROR", err.Error())
		return
	}
	res.Header().Set("Location", "/auth/start/1.0.0")
	res.WriteHeader(http.StatusTemporaryRedirect)
}

package auth

import (
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/apple"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/kakao"
	"github.com/markbates/goth/providers/openidConnect"
	"html/template"
	"log"
	"net/http"
	"os"
	"sort"
)

// kakao https://pkg.go.dev/github.com/chenarmy/goth/providers/kakao
// https://www.loginradius.com/blog/engineering/google-authentication-with-golang-and-goth/

// 환경설정 분리 - https://gobuffalo.io/documentation/guides/goth/

func init() {

}

// 통합 인증 라우터 등록
func ApplyRoutes(re *gin.Engine) {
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
	er := godotenv.Load(".env")

	if er != nil {
		log.Fatalf("Error loading .env file")
	}

	log.Println("systemMode : ", utility.GetConfig().SystemMode)
	log.Println("URL : ", os.Getenv(utility.GetConfig().SystemMode+"_URL"))
	serviceURL := os.Getenv(utility.GetConfig().SystemMode + "_URL")

	goth.UseProviders(
		apple.New(os.Getenv("APPLE_KEY"), os.Getenv("APPLE_SECRET"), serviceURL+"/auth/apple/callback", nil, apple.ScopeName, apple.ScopeEmail),
		google.New(os.Getenv("GOOGLE_KEY"), os.Getenv("GOOGLE_SECRET"), serviceURL+"/auth/google/callback", "email", "profile"),
		kakao.New(os.Getenv("KAKAO_KEY"), os.Getenv("KAKAO_SECRET"), serviceURL+"/auth/kakao/callback"),
	)

	// OpenID Connect is based on OpenID Connect Auto Discovery URL (https://openid.net/specs/openid-connect-discovery-1_0-17.html)
	// because the OpenID Connect provider initialize it self in the New(), it can return an error which should be handled or ignored
	// ignore the error for now
	connect, _ := openidConnect.New(os.Getenv("OPENID_CONNECT_KEY"), os.Getenv("OPENID_CONNECT_SECRET"), serviceURL+"/auth/openid-connect/callback", os.Getenv("OPENID_CONNECT_DISCOVERY_URL"))
	if connect != nil {
		goth.UseProviders(connect)
	}

	m := make(map[string]string)
	m["apple"] = "Apple"
	m["google"] = "Google"
	m["kakao"] = "Kakao"

	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	providerIndex := &ProviderIndex{Providers: keys, ProvidersMap: m}

	// 인증 API
	authAPI := re.Group("/auth")
	authAPI.GET("/:provider/callback", callbackAuth)
	authAPI.GET("/logout/:provider", logout)
	authAPI.GET("/:provider", completeUserAuth)
	authAPI.GET("/", func(c *gin.Context) {
		reqAuth(c.Writer, providerIndex)
	})
}

// 인증 콜백 - 토큰받기
func callbackAuth(c *gin.Context) {
	res := c.Writer
	req := c.Request
	log.Println("callbackAuth provider : ", c.Param("provider"))
	user, err := gothic.CompleteUserAuth(res, req)
	if err != nil {
		log.Println(res, err)
		return
	}
	log.Println("provider : ", user.Provider)
	log.Println("userid : ", user.UserID)
	log.Println("email : ", user.Email)
	log.Println("location : ", user.Location)
	log.Println("firstname : ", user.FirstName)
	log.Println("lastname : ", user.LastName)
	log.Println("name : ", user.Name)
	log.Println("nickname : ", user.NickName)
	log.Println("accessToken : ", user.AccessToken)
	log.Println("expiresAt : ", user.ExpiresAt)
	log.Println("idToken : ", user.IDToken)
	log.Println("refreshToken : ", user.RefreshToken)
	t, _ := template.New("foo").Parse(userTemplate)
	err = t.Execute(res, user)
	if err != nil {
		// TODO exception
		return
	}
}

func logout(c *gin.Context) {
	res := c.Writer
	req := c.Request
	log.Println("logout provider : ", c.Param("provider"))
	err := gothic.Logout(res, req)
	if err != nil {
		// TODO exception
		log.Println("Logout ERROR", err.Error())
		return
	}
	res.Header().Set("Location", "/")
	res.WriteHeader(http.StatusTemporaryRedirect)
}

// 다시 인증하지 않고 사용자를 얻을 때
func completeUserAuth(c *gin.Context) {
	res := c.Writer
	req := c.Request
	q := c.Request.URL.Query()
	log.Println("completeUserAuth provider : ", c.Param("provider"))
	q.Add("provider", c.Param("provider"))
	c.Request.URL.RawQuery = q.Encode()
	if gothUser, err := gothic.CompleteUserAuth(res, req); err == nil {
		t, _ := template.New("foo").Parse(userTemplate)
		err := t.Execute(res, gothUser)
		if err != nil {
			// TODO exception
			return
		}
	} else {
		gothic.BeginAuthHandler(res, req)
	}
}

func reqAuth(res http.ResponseWriter, providerIndex *ProviderIndex) {
	t, _ := template.New("foo").Parse(indexTemplate)
	err := t.Execute(res, providerIndex)
	if err != nil {
		// TODO exception
		return
	}
}

type ProviderIndex struct {
	Providers    []string
	ProvidersMap map[string]string
}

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
<a href="/auth/apple" class="btn btn-danger"><span class="fa fa-apple"></span> SignIn with apple</a>
<a href="/auth/kakao" class="btn btn-danger"><span class="fa fa-kakao"></span> SignIn with Kakao</a>
<a href="/auth/google" class="btn btn-danger"><span class="fa fa-google"></span> SignIn with Google</a>
</div>
</div>
</body>
</html>
`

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

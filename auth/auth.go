package auth

import (
	bmlcommon "bcapi/com/bizmodels/common"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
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

var config bmlcommon.APIConfig

func init() {

}

// 통합 인증 라우터 등록
func ApplyRoutes(re *gin.Engine) {
	/*
		var redirectDomain string = ""
		switch config.SystemMode {
		case bcncommon.SystemModeReal:
		case bcncommon.SystemModeDev:
			redirectDomain = "http://ec2-15-164-195-182.ap-northeast-2.compute.amazonaws.com"
		case bcncommon.SystemModeLocal:
		default:
			redirectDomain = "http://localhost"
		}
	*/

	redirectDomain := "http://ec2-15-164-195-182.ap-northeast-2.compute.amazonaws.com"
	log.Println("-------------------- authentication --------------------", config.SystemMode)

	key := "Secret-session-key" // Replace with your SESSION_SECRET or similar
	maxAge := 86400 * 30        // 30 days
	isProd := false             // Set to true when serving over https

	store := sessions.NewCookieStore([]byte(key))
	store.MaxAge(maxAge)
	store.Options.Path = "/"
	store.Options.HttpOnly = true // HttpOnly should always be enabled
	store.Options.Secure = isProd

	gothic.Store = store

	er := godotenv.Load(".env")

	if er != nil {
		log.Fatalf("Error loading .env file")
	}

	goth.UseProviders(
		apple.New(os.Getenv("APPLE_KEY"), os.Getenv("APPLE_SECRET"), redirectDomain+":8081/auth/apple/callback", nil, apple.ScopeName, apple.ScopeEmail),
		google.New(os.Getenv("GOOGLE_KEY"), os.Getenv("GOOGLE_SECRET"), redirectDomain+":8081/auth/google/callback", "email", "profile"),
		kakao.New(os.Getenv("KAKAO_KEY"), os.Getenv("KAKAO_SECRET"), redirectDomain+":8081/auth/kakao/callback"),
	)

	// OpenID Connect is based on OpenID Connect Auto Discovery URL (https://openid.net/specs/openid-connect-discovery-1_0-17.html)
	// because the OpenID Connect provider initialize it self in the New(), it can return an error which should be handled or ignored
	// ignore the error for now
	connect, _ := openidConnect.New(os.Getenv("OPENID_CONNECT_KEY"), os.Getenv("OPENID_CONNECT_SECRET"), redirectDomain+":8081/auth/openid-connect/callback", os.Getenv("OPENID_CONNECT_DISCOVERY_URL"))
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
		//t, _ := template.New("foo").Parse(userTemplate)
		t, _ := template.ParseFiles("templates/success.html")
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
	t, _ := template.ParseFiles("templates/index.html")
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

var userTemplate = `
<p><a href="/auth/logout/{{.Provider}}">logout</a></p>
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

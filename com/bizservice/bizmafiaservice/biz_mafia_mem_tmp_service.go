package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth/gothic"
	"gorm.io/gorm"
	"html/template"
	"log"
	"net/http"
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

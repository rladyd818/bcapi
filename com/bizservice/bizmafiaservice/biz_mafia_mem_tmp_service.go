// 향후 인증 개발 완료 후 삭제할 파일
package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/com/bizmodels/mafia/mem"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth"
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
<a href="/mafiaa/mem/apple" class="btn btn-danger"><span class="fa fa-apple"></span> SignIn with apple</a>
<a href="/mafiaa/mem/kakao" class="btn btn-danger"><span class="fa fa-kakao"></span> SignIn with Kakao</a>
<a href="/mafiaa/mem/google" class="btn btn-danger"><span class="fa fa-google"></span> SignIn with Google</a>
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
		// TODO exception
		return
	}
}

// 인증코드를 요청 후 콜백되는 함수
// 인증코드 및 상태를 반환 - 받은 값으로 소셜인증API에 값을 채워 요청하면 엑세스토큰을 받을 수 있음
// 콜백시 엑세스 토큰까지 발급 받아버리면 하나의 인증코드로 토큰을 여러번 받아 오류가 발생하기 때문에 토큰은 발급하지 않은 인증코드를 사용하여야 함
func CalbkAuthtcnEmpty(c *gin.Context) {
	req := c.Request
	utility.PrintLog(bcncommon.SystemLogDebug, "^^^^^ auth code", req.URL.RawQuery)
}

// 소셜 인증 로그아웃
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

func DelMbrReq(db *gorm.DB, pDelMbrInfoReq *bmlmafiamem.DelMbrInfoReq) gin.H {
	var err error
	// 회원정보 스키마
	mmbInfos := []dbmlmafiamem.MmbInfo{}
	// 맴버 스키마
	mmbInfo := dbmlmafiamem.MmbInfo{}
	// 맴버 소셜 스키마
	msgi := dbmlmafiamem.MmbSocGearInfo{}
	// 맴버 디바이스 스키마
	mmbDvic := dbmlmafiamem.MmbDvic{}
	// redis client
	rClient := *utility.RedisInit()
	defer rClient.Close()
	// 회원조회
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}

	tx1 := tx.Model(&mmbInfo)
	switch {
	case pDelMbrInfoReq.MmbRegID != "" && pDelMbrInfoReq.SocialUserEmail == "" && pDelMbrInfoReq.SocialPrvd == "":
		// 조건1 회원등록아이디로만 삭제
		tx1 = tx1.Where("mmb_info.mmb_reg_id=?", pDelMbrInfoReq.MmbRegID)
	case pDelMbrInfoReq.MmbRegID != "" && pDelMbrInfoReq.SocialUserEmail != "" && pDelMbrInfoReq.SocialPrvd != "":
		// 조건2 회원등록아이디, 이메일, 소셜공급자로 삭제
		tx1 = tx1.Joins(fmt.Sprintf(`JOIN ` + msgi.TableName() + ` ON mmb_soc_gear_info.mmb_reg_id = mmb_info.mmb_reg_id`))
		tx1 = tx1.Where("mmb_info.mmb_reg_id=? and mmb_info.eml=? and mmb_soc_gear_info.mmb_soc_cert_cd=?", pDelMbrInfoReq.MmbRegID, pDelMbrInfoReq.SocialUserEmail, providerLoginDvCd[pDelMbrInfoReq.SocialPrvd])
	case pDelMbrInfoReq.MmbRegID == "" && pDelMbrInfoReq.SocialUserEmail != "" && pDelMbrInfoReq.SocialPrvd == "":
		// 조건3 이메일로만 삭제
		tx1 = tx1.Where("mmb_info.eml=?", pDelMbrInfoReq.SocialUserEmail)
	case pDelMbrInfoReq.MmbRegID == "" && pDelMbrInfoReq.SocialUserEmail != "" && pDelMbrInfoReq.SocialPrvd != "":
		// 조건4 이메일, 소셜공급자로만 삭제
		tx1 = tx1.Joins(fmt.Sprintf(`JOIN ` + msgi.TableName() + ` ON mmb_soc_gear_info.mmb_reg_id = mmb_info.mmb_reg_id`))
		tx1 = tx1.Where("mmb_info.eml=? and mmb_soc_gear_info.mmb_soc_cert_cd=?", pDelMbrInfoReq.SocialUserEmail, providerLoginDvCd[pDelMbrInfoReq.SocialPrvd])
	default:
		return utility.MakeHResultInfo("", utility.ErrWithPrintLog(bcncommon.SystemLogDebug, errors.New("삭제조건 불충분으로 오류 발생")).Error())
	}
	err = tx1.Find(&mmbInfos).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "[]mmbInfo select", err.Error())
		return utility.MakeHResultInfo("", err.Error())
	}
	// 반복하며 삭제
	for _, mmbInfo = range mmbInfos {
		// 디바이스정보 삭제
		if mmbInfo.MmbRegId != "" {
			err = tx.Model(&mmbDvic).Where("mmb_reg_id=?", mmbInfo.MmbRegId).Delete(&mmbDvic).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbDvic failed", err.Error())
				return utility.MakeHResultInfo("", err.Error())
			}
			// 소셜연동정보 삭제
			err = tx.Model(&msgi).Where("mmb_reg_id=?", mmbInfo.MmbRegId).Delete(&msgi).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "delete msgi failed", err.Error())
				return utility.MakeHResultInfo("", err.Error())
			}
			// 회원정보 삭제
			err = tx.Model(&mmbInfo).Where("mmb_reg_id=?", mmbInfo.MmbRegId).Delete(&mmbInfo).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbInfo failed", err.Error())
				return utility.MakeHResultInfo("", err.Error())
			}
			// 앱세션토큰삭제 레디스
			err = rClient.DelKey(mmbInfo.MmbRegId)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "Error to delete redis appToken", err.Error())
			}
		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", txErr.Error())
		tx.Rollback()
		return utility.MakeHResultInfo("", txErr.Error())
	}

	rslt := gin.H{
		bcncommon.CommonResultD: mmbInfo,
	}
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// 향후 인증 개발 완료 후 삭제할 파일
package bizmafiaservice

import (
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bytes"
	"compress/gzip"
	"database/sql"
	"errors"
	"html/template"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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
	// gothic.StoreInSession(gothic.SessionName, "", nil, res)
	t, _ := template.New("foo").Parse(indexTemplate)
	err := t.Execute(res, providerIndex)
	if err != nil {
		return
	}
}

// CalbkAuthtcn
// @Summary :
// @Description : 인증 요청 후 회신받는 함수로써 유저 정보 및 토큰을 받게됨
// 인증 콜백 - 토큰받기
func CalbkAuthtcn(c *gin.Context) {
	res := c.Writer
	req := c.Request
	utility.SprintfLog(bcncommon.SystemLogDebug, "CALLBACK -> res : ", res)
	utility.SprintfLog(bcncommon.SystemLogDebug, "CALLBACK -> req : ", req)
	user, err := gothic.CompleteUserAuth(res, req)
	if !reflect.ValueOf(user).IsZero() {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "@@@@@@@@@ AUTH callback", "provider : ", user.Provider,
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
	}
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "CALLBACK -> CompleteUserAuth.err : ", err.Error())
		log.Println(res, err)
		return
	}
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
		utility.PrintLog(nil, bcncommon.SystemLogDebug, ">>>> GetAuthCode.GetProviderName", goth.User{}.UserID, err.Error())
		return
	}
	slice := strings.Split(queryString, "=")
	sliceCode := strings.Split(slice[1], "&")
	authCodeSt := authCode{
		Provider: providerName,
		Code:     sliceCode[0],
		State:    slice[2],
	}
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "AUTH Code %s", authCodeSt.Code)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "AUTH State %s", authCodeSt.State)
	t, _ := template.New("foo").Parse(logoutTemplate)
	err = t.Execute(res, authCodeSt)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "logoutTemplate Execute %+v", err)
		return
	}
}

// Logout 소셜 인증 로그아웃
func Logout(c *gin.Context) {
	res := c.Writer
	req := c.Request
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "AUTH logout", "logout provider : ", c.Param("provider"))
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
func CmpltUsrAuthtctn(c *gin.Context) (bool, string, string) {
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
func GetAuthCode(c *gin.Context) (bool, string, string) {
	res := c.Writer
	req := c.Request

	q := req.URL.Query()
	// 공통코드에서 조회한 소셜 공급자명을 provider에 저장
	q.Add("provider", "kakao")
	// 카카오로부터 받은 인증 코드를 code 키에 추가해 줌으로써 gothic.CompleteUserAuth에서 그 코드로 엑세스토큰을 요청함.
	req.URL.RawQuery = q.Encode()

	authUrl, err := gothic.GetAuthURL(res, req)

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "*** authUrl", authUrl)

	providerName, err := gothic.GetProviderName(req)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, ">>>> GetAuthCode.GetProviderName", goth.User{}.UserID, err.Error())
		return true, goth.User{}.UserID, err.Error()
	}

	provider, err := goth.GetProvider(providerName)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, ">>>> GetAuthCode.GetProvider", goth.User{}.UserID, err.Error())
		return true, goth.User{}.UserID, err.Error()
	}

	value, err := gothic.GetFromSession(providerName, req)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, ">>>> GetAuthCode.GetFromSession", goth.User{}.UserID, err.Error())
		return true, goth.User{}.UserID, err.Error()
	}
	defer func(res http.ResponseWriter, req *http.Request) {
		err := gothic.Logout(res, req)
		if err != nil {

		}
	}(res, req)
	sess, err := provider.UnmarshalSession(value)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, ">>>> GetAuthCode.UnmarshalSession", goth.User{}.UserID, err.Error())
		return true, goth.User{}.UserID, err.Error()
	}

	/*
		err = validateState(c, sess)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogDebug, ">>>> GetAuthCode.validateState", goth.User{}.UserID, err.Error())
			return true, goth.User{}.UserID, err.Error()
		}
	*/

	user, err := provider.FetchUser(sess)
	if err == nil {
		// user can be found with existing session data
		utility.PrintLog(nil, bcncommon.SystemLogDebug, ">>>> GetAuthCode.FetchUser", user.UserID, err.Error())
		return true, user.UserID, err.Error()
	}

	utility.PrintLog(nil, bcncommon.SystemLogDebug, ">>>> GetAuthCode", sess.Marshal())
	authUrl, err = sess.GetAuthURL()
	utility.PrintLog(nil, bcncommon.SystemLogDebug, ">>>> GetAuthCode", authUrl)

	return true, "", ""
}

// SocCertFk MEM-02-001 소셜 인증 요청
// @Summary : 클라이언트에서 소셜공급자와 연동하여 엑세스토큰을 받고, 백앤드로 엑세스토큰을 던져 소셜공급자로부터 사용자를 조회한 후 회원가입
// @Description : 카카오, 구글은 엑세스토큰으로 사용자 조회를 하고, 애플은 인증코드로 id토큰을 받아서 디코딩하여 사용자정보를 획득함. 이 때 사용자의 소셜 유니크아이디를 DB에 저장 후 다른 서비스에서 소셜관련 연동시 키로 사용되어짐.
// TODO : 소셜 로그인을 생략하여 임의로 가입시 아래 파라미터들을 요청 파라미터에 추가하여 테스트한다.
// "social_user_eml": "test3@gmail.com",
// "social_prvd": "kakao"
func SocCertFk(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.SocCertFakeReq) (bmlmafiamem.SocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		srvrTime time.Time
		tx       *gorm.DB
		crdValid *gorm.DB

		reply bmlmafiamem.SocCertReply
		// mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		comCdInfo dbmlcommon.ComCdInfo
		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		mmbDvic   dbmlmafiamem.MmbDvic
		// mmbStplAgrm  dbmlmafiamem.MmbStplAgrm
		// mmbStplAgrms []dbmlmafiamem.MmbStplAgrm
		// stpls        []dbmlmafiamem.StplInfo

		rClient utility.RedisClient
		enc     *utility.ErrNCode
		err     error

		user User
	)

	// 동의항목 확인 - 필수
	// if len(pRequest.AgrmStplList) < 1 {
	//	enc = enc.NewTxSuccess(nil, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E000400006, bcnmafiacommon.E000400006Caus, bcnmafiacommon.E000400006Msg)
	//	return reply, false, enc.Code(), enc.Msg()
	// }

	// 가입단계에서의 토큰은 b토큰 - 회원가입이 완전히 끝나는 핀번호 저장이 완료되어야만 p토큰으로 발행함.
	tokenType = utility.TokenTypeT

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "서버 시간", srvrTime)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(nil, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 임의로 소셜인증을 건너뛸 때
	// TODO : 개발용 소스코드. 로그모드가 디버그 일 때만
	// if strings.ContainsAny(app.GetConfig().SystemLogMode, bcncommon.SystemLogDebug) && strings.Compare(pRequest.SocialFake, "Y") == 0 {
	user.Email = pRequest.SocialUserEmail
	// user.AccessToken = pRequest.SocCertCd
	user.Provider = pRequest.SocialPrvd
	user.UserID = uuid.New().String()
	// } else {
	//	// 소셜인증
	//	enc = user.GetSocFetchUsr(pRequest.MmbSocCertCd, pRequest.SocCertCd, pWebAppTokenInfo)
	//	if enc != nil {
	//		return reply, false, enc.Code(), enc.Msg()
	//	}
	//	if len(user.UserID) < 1 {
	//		enc = enc.NewTxSuccess(nil, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400003, bcnmafiacommon.E001400003Caus, bcnmafiacommon.E001400003Msg)
	//		return reply, false, enc.Code(), enc.Msg()
	//	}
	//	if len(user.Email) < 1 {
	//		enc = enc.NewTxSuccess(nil, "SocCert --> user.GetSocFetchUsr()", bcnmafiacommon.E001400004, bcnmafiacommon.E001400004Caus, bcnmafiacommon.E001400004Msg)
	//		return reply, false, enc.Code(), enc.Msg()
	//	}
	//
	//	// 소셜키(소셜아이디)로 회원을 조회
	//	enc = getMmbInfoNSocial(db, user.UserID, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	//	if enc != nil {
	//		utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> getMmbInfoNSocial()", enc.Error())
	//		return reply, false, enc.Code(), enc.Msg()
	//	}
	//
	//	// 이미 회원인 경우
	//	if len(mmbInfo.MmbRegId) > 0 {
	//		// 소셜인증요청시에는 가입상태코드가 비어 있어야 가입이 가능하므로 타겟단계는 nothing
	//		enc = checkSignUpStep(db, mmbInfo.MmbStCd, pWebAppTokenInfo, bcnmafiamem.Nothing, mmbInfo.Wtddt.Time)
	//		// 이미 회원이기 때문에 무조건 enc는 nil일 수 엇음
	//		if enc != nil {
	//			utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> checkSignUpStep()", enc.Code(), enc.Msg())
	//
	//			// 회원의 상태에 따른 처리
	//			switch mmbInfo.MmbStCd {
	//			case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
	//				return reply, false, enc.Code(), enc.Msg()
	//			case bcnmafiamem.Memberstatewithddt:
	//				if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
	//					// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
	//				} else {
	//					// E000400013 탈퇴 후 7일 경과되지 않은 회원
	//					return reply, false, enc.Code(), enc.Msg()
	//				}
	//			case bcnmafiamem.Socialcertfccompl, bcnmafiamem.Smscompl, bcnmafiamem.Concernsphereregcompl, bcnmafiamem.Nicknameregcompl:
	//				// 아이폰은 예외 - 닉네임까지만 진행된었다면, 핀번호를 설정할 수 있도록 Otp완료로 설정
	//				if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
	//					switch mmbInfo.MmbStCd {
	//					case bcnmafiamem.Nicknameregcompl:
	//						// 회원정보 가입상태코드를 닉네임 완료로 변경
	//						mmbInfo.MmbStCd = bcnmafiamem.Smscompl
	//						mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	//						mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	//						crdValid = tx.Updates(&mmbInfo)
	//						err = crdValid.Error
	//						if err != nil {
	//							tx.Rollback()
	//							utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> Updates(&mmbInfo) mmbInfo", mmbDvic)
	//							enc = enc.NewTxSuccess(nil, "LgnSocCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400028, bcnmafiacommon.E000400028Caus, bcnmafiacommon.E000400028Msg, err)
	//							return reply, false, enc.Code(), enc.Msg()
	//						}
	//						if crdValid.RowsAffected < 1 {
	//							tx.Rollback()
	//							enc = enc.NewTxSuccess(nil, "LgnSocCert --> Updates(&mmbInfo)", bcnmafiacommon.E000400029, bcnmafiacommon.E000400029Caus, bcnmafiacommon.E000400029Msg, nil)
	//							return reply, false, enc.Code(), enc.Msg()
	//						}
	//						crdValid = nil
	//					}
	//				}
	//				// 상태코드 메시지
	//				err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
	//					Limit(1).Find(&comCdInfo).Error
	//				if err != nil {
	//					tx.Rollback()
	//					utility.PrintLog(nil, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
	//					enc = enc.NewTxSuccess(nil, "SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
	//					return reply, false, enc.Code(), enc.Msg()
	//				}
	//
	//				// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	//				// -------------3-9. [Redis] 앱세션토큰 저장
	//				sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, tx, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	//				if enc != nil {
	//					tx.Rollback()
	//					utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionToken()", enc.Error())
	//					return reply, false, enc.Code(), enc.Msg()
	//				}
	//
	//				// 트랜잭션 COMMIT and 오류시 Rollback
	//				txErr := tx.Commit().Error
	//				if txErr != nil {
	//					tx.Rollback()
	//					enc = enc.NewTxSuccess(nil, "SocCert --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
	//					return reply, false, enc.Code(), enc.Msg()
	//				}
	//
	//				reply.SessTkn = sessTkn
	//				reply.MmbStCd = mmbInfo.MmbStCd
	//				reply.MmbNtryStMsg = comCdInfo.RefnValue1
	//
	//				return reply, true, "", ""
	//			case bcnmafiamem.Pinnumbersettupcompl:
	//				// 회원가입이 완료된 경우 로그인을 안내해야 함.
	//				enc = enc.NewTxSuccess(nil, "SocCert --> checkSignUpStep()", bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Caus, bcnmafiacommon.E000400045Msg, err)
	//				return reply, false, enc.Code(), enc.Msg()
	//			default:
	//				// 이 경우는 있을 수 없으므로 오류 처리
	//				// bcnmafiamem.Nothing 포함
	//				enc = enc.NewTxSuccess(nil, "SocCert --> checkSignUpStep()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, errors.New(enc.Code()))
	//				return reply, false, enc.Code(), enc.Msg()
	//			}
	//		}
	//	}
	// }

	// -------------3-6. 회원 등록절차
	// -------------3-6-1. [DB] 회원등록 - 회원 정보 저장(*회원등록ID, *회원상태코드 :  MB00500001, *회원번호, 한글성명, 생년월일, 성별코드, 이메일)
	// 회원정보
	mmbInfo.InitMmbInfo()
	mmbInfo.MmbRegId = utility.MakeBizID("M", 5)
	mmbInfo.MmbStCd = bcnmafiamem.Socialcertfccompl // 소셜인증완료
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
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbInfo) mmbInfo", mmbInfo)
		enc = enc.NewTxSuccess(nil, "SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400018, bcnmafiacommon.E000400018Caus, bcnmafiacommon.E000400018Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewTxSuccess(nil, "SocCert --> Create(&mmbInfo)", bcnmafiacommon.E000400019, bcnmafiacommon.E000400019Caus, bcnmafiacommon.E000400019Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// -------------3-6-2. [DB] 회원소셜정보등록 - 회원 소셜 연동 정보 저장(회원등록ID, 회원소셜인증코드 : MB00400001, 소셜연동키)
	// 회원소셜연동정보
	msgi.MmbRegId = mmbInfo.MmbRegId
	msgi.MmbSocCertCd = providerLoginDvCd[user.Provider]
	msgi.SocGearKy = user.UserID // 소셜연동키 = 소셜사용자아이디
	msgi.Regdt = srvrTime

	crdValid = tx.Create(&msgi)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> Create(&msgi) msgi", msgi)
		enc = enc.NewTxSuccess(nil, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400020, bcnmafiacommon.E000400020Caus, bcnmafiacommon.E000400020Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		enc = enc.NewTxSuccess(nil, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400021, bcnmafiacommon.E000400021Caus, bcnmafiacommon.E000400021Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 약관 목록 조회
	// err = tx.Model(&stpls).Scan(&stpls).Error
	// if err != nil {
	//	tx.Rollback()
	//	enc = enc.NewTxSuccess(nil, "MmbStplList --> Find(&dbmlStplInfos, &dbmlStplInfos)", bcnmafiacommon.E000400047, bcnmafiacommon.E000400047Caus, bcnmafiacommon.E000400047Msg, err)
	//	return reply, false, enc.Code(), err.Error()
	// }

	// 약관 동의항목 저장
	// for _, v := range pRequest.AgrmStplList {
	//	mmbStplAgrm.InitMmbStplAgrm()
	//	mmbStplAgrm.MmbRegId = mmbInfo.MmbRegId
	//	for i := 0; i < len(stpls); i++ {
	//		// StplRegId 구하기
	//		if strings.Compare(stpls[i].StplNo, v.StplNo) == 0 {
	//			mmbStplAgrm.StplRegId = stpls[i].StplRegId
	//			break
	//		}
	//	}
	//	// 동의항목 유효성 검사 - 동의항목의 약관번호에 맞는 약관등록아이디가 없다면 오류 발생
	//	if len(mmbStplAgrm.StplRegId) < 1 {
	//		tx.Rollback()
	//		enc = enc.NewTxSuccess(nil, "SocCert --> Compare(stpls[i].StplRegId, v.StplNo)", bcnmafiacommon.E000400009, bcnmafiacommon.E000400009Caus, bcnmafiacommon.E000400009Msg, nil)
	//		return reply, false, enc.Code(), enc.Msg()
	//	}
	//	mmbStplAgrm.AgrmYn = bcnmafiacart.FlagY
	//	mmbStplAgrm.AgrmDtm = srvrTime
	//	mmbStplAgrms = append(mmbStplAgrms, mmbStplAgrm)
	// }
	//
	// crdValid = tx.Create(&mmbStplAgrms)
	// err = crdValid.Error
	// if err != nil {
	//	tx.Rollback()
	//	utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbStplAgrms) mmbStplAgrms", mmbStplAgrms)
	//	enc = enc.NewTxSuccess(nil, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400007, bcnmafiacommon.E000400007Caus, bcnmafiacommon.E000400007Msg, err)
	//	return reply, false, enc.Code(), enc.Msg()
	// }
	// if crdValid.RowsAffected < 1 {
	//	tx.Rollback()
	//	enc = enc.NewTxSuccess(nil, "SocCert --> Create(&msgi)", bcnmafiacommon.E000400008, bcnmafiacommon.E000400008Caus, bcnmafiacommon.E000400008Msg, nil)
	//	return reply, false, enc.Code(), enc.Msg()
	// }
	// crdValid = nil

	utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)
	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 && strings.Compare(pWebAppTokenInfo.TokenMbleOsCd, bcnmafiamem.MblOsApl) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(nil, "SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400052, bcnmafiacommon.E000400052Caus, bcnmafiacommon.E000400052Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			tx.Rollback()
			enc = enc.NewTxSuccess(nil, "SocCert --> Find(&mmbDvic)", bcnmafiacommon.E000400022, bcnmafiacommon.E000400022Caus, bcnmafiacommon.E000400022Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보. 회원의 디바이스 상태코드를 사용중으로 변경
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, DvicStCd: bcnmafiamem.DvicStUsing, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(nil, "SocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400023, bcnmafiacommon.E000400023Caus, bcnmafiacommon.E000400023Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			enc = enc.NewTxSuccess(nil, "SocCert --> Create(&mmbDvic)", bcnmafiacommon.E000400024, bcnmafiacommon.E000400024Caus, bcnmafiacommon.E000400024Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, bmlmafiamem.MmbInfo{})
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> 3")
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> deleteAndMakeAppSessionToken", sessTkn)

	// -------------3-5-3. 기타 상태 메시지 반환
	err = tx.Model(&comCdInfo).
		Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "SocCert --> Find(&comCdInfo) mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewTxSuccess(nil, "SocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewTxSuccess(nil, "SocCert --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

	return reply, true, "", ""
}

// LgnSocCertFk MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description :
func LgnSocCertFk(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pTokenKey string, db *gorm.DB, pRequest *bmlmafiamem.LgnSocCertFakeReq) (bmlmafiamem.LgnSocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		err error
		// user     User
		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		reply          bmlmafiamem.LgnSocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo
		mmbDvic   dbmlmafiamem.MmbDvic

		rClient  utility.RedisClient
		enc      *utility.ErrNCode
		pMmbInfo bmlmafiamem.MmbInfo
	)

	tokenType = utility.TokenTypeT

	// 회원등록아이디가 우선시됨.
	err = db.Table(`(select * from mmb_info
							where if(? <> '' and ? is not null, mmb_reg_id = ?, 1=1 
							and if(? <> '' and ? is not null, mmb_no = ?, 1=1
							and if(? <> '' and ? is not null, eml = ?, 1=1)))) mi`,
		pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID,
		pRequest.MmbNo, pRequest.MmbNo, pRequest.MmbNo,
		pRequest.SocialUserEmail, pRequest.SocialUserEmail, pRequest.SocialUserEmail).
		Joins(`inner join (select * from mmb_soc_gear_info
							where if(? <> '' and ? is not null, mmb_reg_id = ?, 1 = 1
							and if(? <> '' and ? is not null, mmb_soc_cert_cd = ?, 1 = 1))) msgi
                    on msgi.mmb_reg_id = mi.mmb_reg_id`,
			pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, providerLoginDvCd[pRequest.SocialPrvd]).
		Select(`msgi.soc_gear_ky, msgi.mmb_reg_id, msgi.mmb_soc_cert_cd, msgi.regdt, msgi.moddt`).
		Find(&msgi).Error
	if enc != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> Find(&socUserID)", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	enc = getMmbInfoNSocial(db, msgi.SocGearKy, msgi.MmbSocCertCd, &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> getMmbInfoNSocial()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(nil, "LgnSocCert --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 가입 단계를 체크
	enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> checkSignUpStep", enc.Code(), enc.Msg())

		// 회원의 상태에 따른 처리
		switch mmbInfo.MmbStCd {
		case bcnmafiamem.Nothing:
			// 회원조회는 실패하지 않았는데, 회원상태코드가 없는 경우로 오류임.
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> checkSignUpStep()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatewithddt:
			if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
				// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
				enc = enc.NewTxSuccess(nil, "LgnSocCert --> checkSignUpStep()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, err)
			}
			// E000400013 탈퇴 후 7일 경과되지 않은 회원
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Socialcertfccompl, bcnmafiamem.Smscompl, bcnmafiamem.Concernsphereregcompl, bcnmafiamem.Nicknameregcompl:
			// 상태코드 메시지
			err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
				Limit(1).Find(&comCdInfo).Error
			if err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			// -------------3-8. [Redis] 기존 앱세션토큰 삭제
			// -------------3-9. [Redis] 앱세션토큰 저장
			sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
			if enc != nil {
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
				return reply, false, enc.Code(), enc.Msg()
			}

			reply.SessTkn = sessTkn
			reply.MmbStCd = mmbInfo.MmbStCd
			reply.MmbNtryStMsg = comCdInfo.RefnValue2
			return reply, true, "", ""
		case bcnmafiamem.Pinnumbersettupcompl:
			// 정상회원이면 로그인 진행
		}
	}

	tokenType = utility.TokenTypeP

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(nil, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	pWebAppTokenInfo.TokenMmbRegID = mmbInfo.MmbRegId
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500003, bcnmafiacommon.E000500003Caus, bcnmafiacommon.E000500003Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			tx.Rollback()
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500004, bcnmafiacommon.E000500004Caus, bcnmafiacommon.E000500004Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500005, bcnmafiacommon.E000500005Caus, bcnmafiacommon.E000500005Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500006, bcnmafiacommon.E000500006Caus, bcnmafiacommon.E000500006Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// // -------------3-6. [DB] 로그인 이력 저장
	// enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo, )
	// if enc != nil {
	//	tx.Rollback()
	//	utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> saveMmbLgnHist", enc.Error())
	//	return reply, false, enc.Code(), enc.Msg()
	// }

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	// 핀번호 확인 요청에서 최종 p토큰이 생성됨
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewTxSuccess(nil, "LgnSocCert --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// LgnSocCertFkV110 MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description :
func LgnSocCertFkV110(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pTokenKey string, db *gorm.DB, pRequest *bmlmafiamem.LgnSocCertFakeReq) (bmlmafiamem.LgnSocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		err error
		// user     User
		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		reply          bmlmafiamem.LgnSocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo
		mmbDvic   dbmlmafiamem.MmbDvic

		rClient  utility.RedisClient
		enc      *utility.ErrNCode
		pMmbInfo bmlmafiamem.MmbInfo
	)

	tokenType = utility.TokenTypeT

	// 회원등록아이디가 우선시됨.
	crdValid = db.Table(`(select * from mmb_info where if(? <> '' and ? is not null, mmb_reg_id = ?, if(? <> '' and ? is not null, mmb_no = ?, 1=1 and if(? <> '' and ? is not null, eml = ?, 1=1)))) mi`,
		pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbNo, pRequest.MmbNo, pRequest.MmbNo, pRequest.SocialUserEmail, pRequest.SocialUserEmail, pRequest.SocialUserEmail).
		Joins(`inner join (select * from mmb_soc_gear_info where if(? <> '' and ? is not null, mmb_reg_id = ?, 1=1)) msgi
					on msgi.mmb_reg_id = mi.mmb_reg_id and if(? <> '' and ? is not null, 1=1, if(? <> '' and ? is not null, msgi.mmb_soc_cert_cd = ?, 1=1))`,
			pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, providerLoginDvCd[pRequest.SocialPrvd], providerLoginDvCd[pRequest.SocialPrvd], providerLoginDvCd[pRequest.SocialPrvd]).
		Select(`msgi.soc_gear_ky, msgi.mmb_reg_id, msgi.mmb_soc_cert_cd, msgi.regdt, msgi.moddt`)
	err = crdValid.Find(&msgi).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> Find(&msgi)", "lgn1", "오류", "소셜가입정보조회", err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected > 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMmbGrdInfoInq --> Find(&msgi)", "lgn1", "오류", "소셜가입정보조회시 여러 회원이 조회됨", nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	enc = getMmbInfoNSocial(db, msgi.SocGearKy, msgi.MmbSocCertCd, &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		enc = enc.NewTxSuccess(nil, "LgnSocCert --> getMmbInfoNSocial", bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg, errors.New("회원정보 없음"))
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 가입 단계를 체크
	enc = checkSignUpStepV110(db, mmbInfo.MmbStCd, bcnmafiamem.StepAllCompl, mmbInfo.Wtddt.Time, pMmbInfo)
	if enc != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> checkSignUpStep", enc.Code(), enc.Msg())

		// 회원의 상태에 따른 처리
		switch mmbInfo.MmbStCd {
		case bcnmafiamem.Nothing:
			// 회원조회는 실패하지 않았는데, 회원상태코드가 없는 경우로 오류임.
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> checkSignUpStep()", bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Memberstatewithddt:
			if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
				// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
				enc = enc.NewTxSuccess(nil, "LgnSocCert --> checkSignUpStep()", bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg, err)
			}
			// E000400013 탈퇴 후 7일 경과되지 않은 회원
			return reply, false, enc.Code(), enc.Msg()
		case bcnmafiamem.Step1Compl, bcnmafiamem.Step2Compl, bcnmafiamem.Step3Compl, bcnmafiamem.Step4Compl:
			// 상태코드 메시지
			err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
				Limit(1).Find(&comCdInfo).Error
			if err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			// -------------3-8. [Redis] 기존 앱세션토큰 삭제
			// -------------3-9. [Redis] 앱세션토큰 저장
			sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
			if enc != nil {
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
				return reply, false, enc.Code(), enc.Msg()
			}

			reply.SessTkn = sessTkn
			reply.MmbStCd = mmbInfo.MmbStCd
			reply.MmbNtryStMsg = comCdInfo.RefnValue1
			return reply, true, "", ""
		case bcnmafiamem.StepAllCompl:
			// 정상회원이면 로그인 진행
		}
	}

	tokenType = utility.TokenTypeP

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(nil, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	pWebAppTokenInfo.TokenMmbRegID = mmbInfo.MmbRegId
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> Find(&mmbDvic) pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500003, bcnmafiacommon.E000500003Caus, bcnmafiacommon.E000500003Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			tx.Rollback()
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&mmbDvic)", bcnmafiacommon.E000500004, bcnmafiacommon.E000500004Caus, bcnmafiacommon.E000500004Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> Create(&mmbDvic) mmbDvic", mmbDvic)
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500005, bcnmafiacommon.E000500005Caus, bcnmafiacommon.E000500005Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			enc = enc.NewTxSuccess(nil, "LgnSocCert --> Create(&mmbDvic)", bcnmafiacommon.E000500006, bcnmafiacommon.E000500006Caus, bcnmafiacommon.E000500006Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
	}

	// // -------------3-6. [DB] 로그인 이력 저장
	// enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo)
	// if enc != nil {
	//	tx.Rollback()
	//	utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> saveMmbLgnHist", enc.Error())
	//	return reply, false, enc.Code(), enc.Msg()
	// }

	// // 상태코드 메시지
	// err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
	//	Limit(1).Find(&comCdInfo).Error
	// if err != nil {
	//	tx.Rollback()
	//	utility.PrintLog(nil, bcncommon.SystemLogDebug, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
	//	enc = enc.NewTxSuccess(nil, "LgnSocCert --> Find(&comCdInfo)", bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg, err)
	//	return reply, false, enc.Code(), enc.Msg()
	// }

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	// 핀번호 확인 요청에서 최종 p토큰이 생성됨
	sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> deleteAndMakeAppSessionToken()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	// reply.MmbNtryStMsg = comCdInfo.RefnValue1

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		enc = enc.NewTxSuccess(nil, "LgnSocCert --> Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

func NunStopLogin( /*pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pTokenKey string, */ db *gorm.DB, pRequest *bmlmafiamem.NonStopLoginReq) (
	reply bmlmafiamem.LgnSocCertReply, yn bool, errCd string, errMsg string) {

	var (
		mmbDvic    dbmlmafiamem.MmbDvic
		crdValid   *gorm.DB
		err, txErr error
		encNew     *utility.ErrNCode

		tokenType string

		// user     User
		tx       *gorm.DB
		srvrTime time.Time

		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		appVer    dbmlmafiacommon.AppVerInfo
		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo

		rClient  *utility.RedisClient
		enc      *utility.ErrNCode
		pMmbInfo bmlmafiamem.MmbInfo
	)

	encNew = utility.NewEnc(nil, bcncommon.SystemLogDebug)

	if IsEmptyString(pRequest.CntnDvCd) {
		pRequest.CntnDvCd = bcnmafiamem.CntnDvWeb
	}

	if IsEmptyString(pRequest.Udid) {
		pRequest.Udid = "FAKE_DEVICE"
	}

	if IsEmptyString(pRequest.MbleOsCd) {
		pRequest.MbleOsCd = bcnmafiamem.MblOsAnd
	}

	if IsEmptyString(pRequest.OsVer) {
		pRequest.OsVer = "mac silicon"
	}

	if IsEmptyString(pRequest.PushId) {
		pRequest.PushId = "FAKE_DEVICE_PUSH_ID"
	}

	if IsEmptyString(pRequest.AppVer) {
		pRequest.AppVer = "1.1.14"
	}

	if IsEmptyString(pRequest.CntnIp) {
		pRequest.CntnIp = "0.0.0.0"
	}

	mmbDvic.Udid = pRequest.Udid

	// 회원 디바이스 정보 존재 체크 - 여러 사람이 한 디바이스를 사용할 경우가 있음
	crdValid = db.Order(`moddt desc, regdt desc`).Find(&mmbDvic)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("NunStopLogin --> Find(&mmbDvic)").
			SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
			SetErr(err).
			Logfs("mmbDvic", mmbDvic)
		return reply, yn, encNew.Code(), encNew.Msg()
	}
	// 디바이스가 등록되지 않았던 것이라면 회원 디바이스 정보 등록
	if crdValid.RowsAffected < 1 {
		crdValid = nil

		newMmbDvic := dbmlmafiamem.MmbDvic{
			MmbRegId: "",
			Udid:     pRequest.Udid,
			MbleOsCd: pRequest.MbleOsCd,
			OsVer:    pRequest.OsVer,
			DvicStCd: bcnmafiamem.DvicStReg,
			PushId:   pRequest.PushId,
			AppVer:   pRequest.AppVer,
		}

		crdValid = db.Create(&newMmbDvic)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("NunStopLogin --> Create(&newMmbDvic)").
				SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
				SetErr(err).
				Logfs("mmbDvic", mmbDvic)
			return reply, yn, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("NunStopLogin --> Create(&newMmbDvic)").
				SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
				Logfs("mmbDvic", mmbDvic)
			return reply, yn, encNew.Code(), encNew.Msg()
		}
	}
	crdValid = nil

	// 회원등록아이디가 우선시됨.
	err = db.Table(`(select * from mmb_info
							where if(? <> '' and ? is not null, mmb_reg_id = ?, 1=1 
							and if(? <> '' and ? is not null, mmb_no = ?, 1=1
							and if(? <> '' and ? is not null, eml = ?, 1=1)))) mi`,
		pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID,
		pRequest.MmbNo, pRequest.MmbNo, pRequest.MmbNo,
		pRequest.SocialUserEmail, pRequest.SocialUserEmail, pRequest.SocialUserEmail).
		Joins(`inner join (select * from mmb_soc_gear_info
							where if(? <> '' and ? is not null, mmb_reg_id = ?, 1 = 1
							and if(? <> '' and ? is not null, mmb_soc_cert_cd = ?, 1 = 1))) msgi
                    on msgi.mmb_reg_id = mi.mmb_reg_id`,
			pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, pRequest.MmbRegID, providerLoginDvCd[pRequest.SocialPrvd]).
		Select(`msgi.soc_gear_ky, msgi.mmb_reg_id, msgi.mmb_soc_cert_cd, msgi.regdt, msgi.moddt`).
		Find(&msgi).Error
	if enc != nil {
		utility.EncConverter(enc, encNew)
		encNew.SetTag("NunStopLogin --> Find(&msgi)").
			SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
			SetErr(err).
			Logfs("pRequest.MmbRegID", pRequest.MmbRegID, "pRequest.MmbNo", pRequest.MmbNo, "pRequest.SocialUserEmail", pRequest.SocialUserEmail, "pRequest.SocialPrvd", pRequest.SocialPrvd, "providerLoginDvCd[pRequest.SocialPrvd]", providerLoginDvCd[pRequest.SocialPrvd])
		return reply, yn, encNew.Code(), encNew.Msg()
	}

	enc = getMmbInfoNSocial(db, msgi.SocGearKy, msgi.MmbSocCertCd, &mmbInfo, &msgi, &mmbInfoNSocial, pMmbInfo)
	if enc != nil {
		utility.EncConverter(enc, encNew)
		encNew.SetTag("NunStopLogin --> Find(&msgi)").
			SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
			SetErr(err).
			Logfs("mmbDvic", mmbDvic, "mmbDvic", mmbDvic, "mmbDvic", mmbDvic, "mmbDvic", mmbDvic, "mmbDvic", mmbDvic)
		return reply, yn, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(mmbInfo, &pMmbInfo)

	// 회원조회 실패시
	if len(mmbInfo.MmbRegId) < 1 {
		encNew.SetTag("NunStopLogin --> Find(&msgi)").
			SetErrCode(bcnmafiacommon.E000400037, bcnmafiacommon.E000400037Caus, bcnmafiacommon.E000400037Msg).
			Logfs("mmbInfo.MmbRegId", mmbInfo.MmbRegId)
		return reply, yn, encNew.Code(), encNew.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// redis client
	rClient = utility.RedisInit()
	defer rClient.Close()

	// 가입 단계를 체크
	enc = checkSignUpStep(db, mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt.Time, pMmbInfo)
	utility.EncConverter(enc, encNew)
	if enc != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> checkSignUpStep", enc.Code(), enc.Msg())

		// 회원의 상태에 따른 처리
		switch mmbInfo.MmbStCd {
		case bcnmafiamem.Nothing:
			// 회원조회는 실패하지 않았는데, 회원상태코드가 없는 경우로 오류임.
			encNew.SetTag("LgnSocCert --> checkSignUpStep()").
				SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
				Logfs("mmbInfo.MmbStCd", mmbInfo.MmbStCd)
			return reply, yn, encNew.Code(), encNew.Msg()
		case bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt:
			return reply, yn, encNew.Code(), encNew.Msg()
		case bcnmafiamem.Memberstatewithddt:
			if strings.Compare(enc.Code(), bcnmafiacommon.E000400035) == 0 { // E000400035 탈퇴 후 7일 경과
				// 정상 회원가입 절차를 거치며, 세션토큰 및 회원상태에 대해 가입 이후의 값으로 응답하게 됨.
				encNew.SetTag("LgnSocCert --> checkSignUpStep()").
					SetErrCode(bcnmafiacommon.E000500001, bcnmafiacommon.E000500001Caus, bcnmafiacommon.E000500001Msg).
					Logfs("mmbInfo.MmbStCd", mmbInfo.MmbStCd)
			}
			// E000400013 탈퇴 후 7일 경과되지 않은 회원
			return reply, yn, encNew.Code(), encNew.Msg()
		case bcnmafiamem.Socialcertfccompl, bcnmafiamem.Smscompl, bcnmafiamem.Concernsphereregcompl, bcnmafiamem.Nicknameregcompl:
			// 상태코드 메시지
			err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
				Limit(1).Find(&comCdInfo).Error
			if err != nil {
				encNew.SetTag("LgnSocCert --> Find(&comCdInfo)").
					SetErrCode(bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg).
					SetErr(err).
					Logfs("mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				return reply, yn, encNew.Code(), encNew.Msg()
			}

			// // -------------3-8. [Redis] 기존 앱세션토큰 삭제
			// // -------------3-9. [Redis] 앱세션토큰 저장
			// sessTkn, enc = deleteAndMakeAppSessionToken(db, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
			// utility.EncConverter(enc, encNew)
			// if enc != nil {
			//	return reply, yn, encNew.Code(), encNew.Msg()
			// }

			token, encToken, tokenExpireDateTimeString, resultVal, errCd, errMsg := utility.MakeToken(db, utility.TokenTypeB, pRequest.CntnDvCd, "", "", "", pRequest.CntnIp, pRequest.Udid, pRequest.MbleOsCd, "")
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->token", token)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->tokenExpireDateTimeString", tokenExpireDateTimeString)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

			// 토큰 저장
			newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
				TokenInfo:           token,
				RsaPrivateKey:       "",
				RsaPublicKey:        "",
				AppRsaPublicKey:     "",
				SessionAesKey:       "",
				CurCntnHr:           "",
				TokenExpireDateTime: tokenExpireDateTimeString,
			}
			err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) // time.Minute*1
			if err != nil {
				encNew.SetTag("NunStopLogin --> Create(&newMmbDvic)").
					SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
					SetErr(err).
					Logfs("mmbDvic", mmbDvic)
				return reply, yn, encNew.Code(), encNew.Msg()
			}

			reply.SessTkn = encToken
			reply.MmbStCd = mmbInfo.MmbStCd
			reply.MmbNtryStMsg = comCdInfo.RefnValue2
			return reply, true, "", ""
		case bcnmafiamem.Pinnumbersettupcompl:
			// 정상회원이면 로그인 진행
		}
	}

	tokenType = utility.TokenTypeP

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 유저가 사용중인 디바이스의 os 코드가 디비에 등록된 os 코드가 다를 경우 다음 요청시 토큰 체크할 때 os에 해당하는 디바이스가 조회되지 않아 오류가 발생하기 때문에
	// os 코드가 다릴 경우 강제로 업데이트
	// if strings.Compare(mmbDvic.MbleOsCd, pRequest.MbleOsCd) != 0 {
	appVer.MbleOsCd = pRequest.MbleOsCd
	crdValid = tx.Select(`app_ver`).Limit(1).Order(`inet_aton(app_ver) desc`).
		Model(&appVer).Find(&mmbDvic.AppVer, appVer)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("NunStopLogin --> Find(&mmbDvic.AppVer)").
			SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
			SetErr(err).
			Logfs("mmbDvic", mmbDvic)
		return reply, yn, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("NunStopLogin --> Find(&mmbDvic.AppVer)").
			SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
			Logfs("mmbDvic", mmbDvic)
		return reply, yn, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	mmbDvic.MbleOsCd = pRequest.MbleOsCd
	crdValid = tx.Updates(&mmbDvic)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("NunStopLogin --> Updates(&newMmbDvic)").
			SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
			SetErr(err).
			Logfs("mmbDvic", mmbDvic)
		return reply, yn, encNew.Code(), encNew.Msg()
	}
	// if crdValid.RowsAffected < 1 {
	//	encNew.SetTag("NunStopLogin --> Updates(&newMmbDvic)").
	//		SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
	//		Logfs("mmbDvic", mmbDvic)
	//	return reply, yn, encNew.Code(), encNew.Msg()
	// }
	crdValid = nil
	// }

	// pWebAppTokenInfo.TokenMmbRegID = mmbInfo.MmbRegId
	// utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> pWebAppTokenInfo.TokenCntnDvCd", pWebAppTokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp)

	// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
	if strings.Compare(pRequest.CntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회 - 디바이스의 상태는 다중접속이 가능하기에 체크하지 않음.
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pRequest.Udid).
			Limit(1).Find(&mmbDvic).Error
		if err != nil {
			encNew.SetTag("LgnSocCert --> Find(&mmbDvic)").
				SetErrCode(bcnmafiacommon.E000500003, bcnmafiacommon.E000500003Caus, bcnmafiacommon.E000500003Msg).
				SetErr(err).
				Logfs("pWebAppTokenInfo.MmbRegId", mmbInfo.MmbRegId)
			return reply, yn, encNew.Code(), encNew.Msg()
		}
		if len(mmbDvic.Udid) < 1 {
			encNew.SetTag("LgnSocCert --> Find(&mmbDvic)").
				SetErrCode(bcnmafiacommon.E000500004, bcnmafiacommon.E000500004Caus, bcnmafiacommon.E000500004Msg).
				Logfs("pWebAppTokenInfo.MmbRegId", mmbInfo.MmbRegId)
			return reply, yn, encNew.Code(), encNew.Msg()
		}

		// 회원 디바이스 정보
		crdValid = tx.Model(&mmbDvic).Updates(dbmlmafiamem.MmbDvic{MmbRegId: mmbInfo.MmbRegId, Moddt: sql.NullTime{Time: srvrTime, Valid: true}})
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("LgnSocCert --> Updates(&mmbDvic)").
				SetErrCode(bcnmafiacommon.E000500005, bcnmafiacommon.E000500005Caus, bcnmafiacommon.E000500005Msg).
				SetErr(err).
				Logfs("mmbDvic", mmbDvic)
			return reply, yn, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("LgnSocCert --> Updates(&mmbDvic)").
				SetErrCode(bcnmafiacommon.E000500006, bcnmafiacommon.E000500006Caus, bcnmafiacommon.E000500006Msg).
				Logfs("mmbDvic", mmbDvic)
			return reply, yn, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	// // -------------3-6. [DB] 로그인 이력 저장
	// enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi, pMmbInfo, )
	// if enc != nil {
	//	tx.Rollback()
	//	utility.PrintLog(nil, bcncommon.SystemLogDebug, "LgnSocCert --> saveMmbLgnHist", enc.Error())
	//	return reply, false, enc.Code(), enc.Msg()
	// }

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).
		Limit(1).Find(&comCdInfo).Error
	if err != nil {
		encNew.SetTag("LgnSocCert --> Find(&comCdInfo)").
			SetErrCode(bcnmafiacommon.E000400025, bcnmafiacommon.E000400025Caus, bcnmafiacommon.E000400025Msg).
			SetErr(err).
			Logfs("mmbInfo", mmbInfo)
		return reply, yn, encNew.Code(), encNew.Msg()
	}

	// // -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// // -------------3-9. [Redis] 앱세션토큰 저장
	// // 핀번호 확인 요청에서 최종 p토큰이 생성됨
	// sessTkn, enc = deleteAndMakeAppSessionToken(tx, pTokenKey, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi, pMmbInfo)
	// utility.EncConverter(enc, encNew)
	// if enc != nil {
	//	return reply, yn, encNew.Code(), encNew.Msg()
	// }

	token, encToken, tokenExpireDateTimeString, resultVal, errCd, errMsg := utility.MakeToken(db, tokenType, pRequest.CntnDvCd, msgi.MmbSocCertCd, mmbInfo.MmbNo, mmbInfo.MmbRegId, pRequest.CntnIp, pRequest.Udid, pRequest.MbleOsCd, mmbInfo.CphoneNo)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->tokenExpireDateTimeString", tokenExpireDateTimeString)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

	// 토큰 저장
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:           token,
		RsaPrivateKey:       "",
		RsaPublicKey:        "",
		AppRsaPublicKey:     "",
		SessionAesKey:       "",
		CurCntnHr:           "",
		TokenExpireDateTime: tokenExpireDateTimeString,
	}
	err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) // time.Minute*1
	if err != nil {
		encNew.SetTag("NunStopLogin --> Create(&newMmbDvic)").
			SetErrCode(bcncommon.E000100001, "", bcncommon.E000100001Msg).
			SetErr(err).
			Logfs("mmbDvic", mmbDvic)
		return reply, yn, encNew.Code(), encNew.Msg()
	}

	reply.SessTkn = encToken
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

	return reply, true, encNew.Code(), encNew.Msg()
}

// JoinForceToTheMafiaOfficialReq : 마피아 카르텔 미가입자 강제가입
// @Summary : 회원삭제시 DB delete
// @Description :
// TODO: 개발 완료 후 서비스 오픈시 삭제 예정
func JoinForceToTheMafiaOfficialReq(db *gorm.DB, pTokenKey string, pHttp bmlmafiamem.HttpReqNRes, pRequest *bmlmafiamem.JoinForceToTheMafiaOfficialReq) (
	[]bmlmafiamem.JoinForceToTheMafiaOfficialReply, bool, string, string) {
	var (
		reply            []bmlmafiamem.JoinForceToTheMafiaOfficialReply
		mmbInfo          dbmlmafiamem.MmbInfo
		mmbInfos         []dbmlmafiamem.MmbInfo
		mmbNtryCartInfo  dbmlmafiacart.MmbNtryCartInfo
		mmbNtryCartInfos []dbmlmafiacart.MmbNtryCartInfo
		cartMmbGrd       dbmlmafiacart.CartMmbGrd

		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		err            error
		srvrTime       time.Time
	)

	// 마피아 카르텔 등록아이디
	const MafiaOfficialRegId = "C20221213052329MZW5m"

	// 카르텔 가입 기본 등급 조회
	cartMmbGrd.CartRegId = MafiaOfficialRegId
	// 일반회원
	cartMmbGrd.CartMmbDvCd = bcnmafiacart.CartMmbDvCommon
	// 기본등급 여부
	cartMmbGrd.BaseAuthYn = bcnmafiacart.FlagY
	cartMmbGrd.UseYn = bcnmafiacart.FlagY
	crdValid = db.Find(&cartMmbGrd, cartMmbGrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(nil, "JoinForceToTheMafiaOfficialReq --> Find(&mmbInfo, mmbInfos)", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected > 1 {
		// 1개 이상이면 오류
		enc = enc.NewTxSuccess(nil, "JoinForceToTheMafiaOfficialReq --> Find(&mmbInfo, mmbInfos)", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	mmbNtryCartInfo.CartRegId = MafiaOfficialRegId
	// 카르텔 참여중 상태
	mmbNtryCartInfo.CartNtryStCd = bcnmafiacart.CartNtryStJoined
	subQ = db.Find(&mmbNtryCartInfo, &mmbNtryCartInfos)

	// 가입 완료된 회원
	mmbInfo.MmbStCd = bcnmafiamem.StepAllCompl
	// 마피아 카르텔에 등록되지 않은 회원 조회
	crdValid = db.Find(&mmbInfos, &mmbInfo).Where(`mmb_reg_id not in (?)`, subQ)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(nil, "JoinForceToTheMafiaOfficialReq --> Find(&mmbInfo, mmbInfos)", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	srvrTime, _ = utility.GetSrvrTime(db)

	mmbNtryCartInfos = []dbmlmafiacart.MmbNtryCartInfo{}

	// 마피아 카르텔 가입
	for _, v := range mmbInfos {
		mmbNtryCartInfo.InitMmbNtryCartInfo()
		// 마피아 오피셜 카르텔 등록아이디
		mmbNtryCartInfo.CartRegId = MafiaOfficialRegId
		mmbNtryCartInfo.MmbRegId = v.MmbRegId
		// 일반회원 기본등급
		mmbNtryCartInfo.CartMmbGrdRegId = cartMmbGrd.CartMmbGrdRegId
		// 참여중
		mmbNtryCartInfo.CartNtryStCd = bcnmafiacart.CartNtryStJoined
		mmbNtryCartInfo.NtryReqdt = srvrTime
		mmbNtryCartInfo.NtryAprdt = &sql.NullTime{Time: srvrTime, Valid: true}

		mmbNtryCartInfos = append(mmbNtryCartInfos, mmbNtryCartInfo)
	}

	crdValid = db.Create(&mmbNtryCartInfos)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(nil, "JoinForceToTheMafiaOfficialReq --> Find(&mmbInfo, mmbInfos)", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// DelMbrReq : member hard delete
// @Summary : 회원삭제시 DB delete
// @Description :
// TODO: 개발 완료 후 서비스 오픈시 삭제 예정
func DelMbrReq(db *gorm.DB, pTokenKey string, pHttp bmlmafiamem.HttpReqNRes, pRequest *bmlmafiamem.DelMbrInfoReq) ([]bmlmafiamem.MmbInfoForDel, bool, string, string) {
	var (
		err, txErr        error
		enc               *utility.ErrNCode
		cartNEntyList     []bmlmafiacart.CartNEnty
		mmbInfoForDels    []bmlmafiamem.MmbInfoForDel
		rtnMmbInfoForDels []bmlmafiamem.MmbInfoForDel
		cart              dbmlmafiacart.Cart
		cai               dbmlmafiacart.CartAuthInfo
		mmbNtryCart       dbmlmafiacart.MmbNtryCart
		mmbInfo           dbmlmafiamem.MmbInfo
		bosMmbInfo        dbmlmafiamem.MmbInfo
		undbosMmbInfo     dbmlmafiamem.MmbInfo
		msgi              dbmlmafiamem.MmbSocGearInfo
		mmbDvic           dbmlmafiamem.MmbDvic
		undBosNftCrd      dbmlmafianft.NftCrd         // 언더보스 NFT 카드 정보
		bosMmbWlt         dbmlmafiawlt.MmbWlt         // 언더보스 회원 지갑 정보
		undbosMmbWlt      dbmlmafiawlt.MmbWlt         // 언더보스 회원 지갑 정보
		ncti              dbmlmafianft.NftCrdTrscInfo // nft카드 거래 내역
		rClient           utility.RedisClient
		testDb            *gorm.DB
		srvrTime          time.Time
		cleanYn           bool
		errMsg            string
	)
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	srvrTime, _ = utility.GetSrvrTime(db)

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
		return rtnMmbInfoForDels, false, "", "삭제조건 불충분으로 오류 발생"
	}
	testDb = testDb.Find(&mmbInfoForDels)
	err = testDb.Error
	if err != nil {
		return rtnMmbInfoForDels, false, "", err.Error()
	}
	if testDb.RowsAffected < 1 {
		return rtnMmbInfoForDels, false, "", "회원정보 조회 실패. 회원이 아닙니다."
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		return rtnMmbInfoForDels, false, "", err.Error()
	}

	for _, v := range mmbInfoForDels {

		if len(v.MmbRegId) > 0 {
			// 카르텔 관련 정리
			_, cleanYn, _, errMsg = CleanCartByMmbRegId(tx, v)
			if !cleanYn {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "Error clean cartel", errMsg)
				return rtnMmbInfoForDels, false, "", err.Error()
			}

			// 사용자의 디바이스 정보가 여러개 일 수 있으므로 모두 삭제
			if len(v.Udid) > 0 {
				mmbDvic.MmbRegId = v.MmbRegId
				mmbDvic.Udid = v.Udid
				// 디바이스정보 삭제
				testDb = tx.Delete(&mmbDvic)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(nil, bcncommon.SystemLogDebug, "delete mmbDvic failed", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}
				if testDb.RowsAffected < 1 {
					tx.Rollback()
					utility.PrintLog(nil, bcncommon.SystemLogDebug, "delete mmbDvic failed", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}
			}

			// 가입된 카르텔 모두 조회
			testDb = tx.Select(`cart.cart_reg_id
							, cart.cart_no
							, cart.cart_nm
							, cart.cart_st_cd
							, cart.cart_credt
							, cart.cur_mmb_cnt
							, cart.cart_destn
							, cart.cncrn_sphr_cd
							, cart.cart_lvl_cd
							, cart.ntry_apv_yn
							, mnc.mmb_reg_id
							, mnc.cart_ntry_st_cd
							, mnc.ntry_reqdt
							, mnc.ntry_aprdt
							, mnc.stop_strdt
							, mnc.stop_enddt
							, mnc.stop_reledt
							, mnc.wtddt
							, mnc.cart_acqs_scor
							, mnc.noti_notc_yn
							, mnc.coment_notc_yn
							, mnc.cart_mmb_grd_cd
							, mnc.undbos_appott_st_cd
							, mnc.undbos_auth_regdt
							, mnc.undbos_auth_dtdissl
							, mnc.undbos_nft_crd_reg_id
							, mnc.vist_tcnt
							, mi.mmb_no
							, mi.mmb_st_cd
							, mi.wtddt MmbWtddt
							`).
				Model(&cart).
				Joins(`inner join mmb_ntry_cart mnc on mnc.cart_reg_id = cart.cart_reg_id`).
				Joins(`inner join mmb_info mi on mi.mmb_reg_id = mnc.mmb_reg_id and mi.mmb_reg_id = ?`, pRequest.MmbRegID).
				Scan(&cartNEntyList)
			err = testDb.Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "Scan(&cartNEntyList)", err.Error())
				return rtnMmbInfoForDels, false, "", err.Error()
			}
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "Scan(&cartNEntyList)", cartNEntyList)
			for _, w := range cartNEntyList {
				// 마피아 탈퇴자가 언더보스인 경우 카르텔별 언더보스 nft카드 처리
				if strings.Compare(w.CartMmbGrdCd, bcnmafiacart.CartMmbLvUnder) == 0 /*&& strings.Compare(w.UndbosAppottStCd.String, bcnmafiacart.UndbosAppottStCd) == 0*/ {
					// 언더보스 nft카드 정보 조회
					testDb = tx.Model(&undBosNftCrd).
						Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ?) mi
										on mi.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id
										and nc.nft_crd_dv_cd  = ?
										and nc.nft_crd_st_cd in ('NF00300004','NF00300005') and nc.nft_crd_reg_id = ?`,
							w.MmbRegId, bcnmafiamem.Pinnumbersettupcompl, bcnmafiacommon.CardA, w.UndbosNftCrdRegId).
						Find(&undBosNftCrd)
					err = testDb.Error
					if err != nil {
						tx.Rollback()
						utility.PrintLog(nil, bcncommon.SystemLogDebug, "Find(&undBosNftCrd)", err.Error())
						return rtnMmbInfoForDels, false, "", err.Error()
					}
					if testDb.RowsAffected < 1 {
						tx.Rollback()
						utility.PrintLog(nil, bcncommon.SystemLogDebug, "Find(&undBosNftCrd)", "failed select underboss's nft card")
						return rtnMmbInfoForDels, false, "", err.Error()
					}

					// 카르텔의 보스 지갑 조회
					testDb = tx.Model(&bosMmbInfo).
						Joins(`inner join mmb_ntry_cart mnc
										on mnc.mmb_reg_id = mmb_info.mmb_reg_id and mmb_info.mmb_st_cd = ? and mnc.cart_mmb_grd_cd = ?`,
							bcnmafiamem.Pinnumbersettupcompl, bcnmafiacart.CartMmbLvBoss).
						Joins(`inner join cart ct
										on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = ? and ct.cart_no = ?`,
							bcnmafiacart.CartUsing, w.CartNo).
						Joins(`inner join mmb_wlt mw
										on mw.mmb_reg_id = mmb_info.mmb_reg_id
										and mw.blkchn_dv_cd  = ?
										and mw.wlt_st_cd  = ?`,
							undBosNftCrd.BlkchnDvCd, bcnmafiacommon.WltStatusUse).
						Limit(1).Find(&bosMmbWlt)
					err = testDb.Error
					if err != nil {
						tx.Rollback()
						utility.PrintLog(nil, bcncommon.SystemLogDebug, "Find(&bosMmbInfo)", err.Error())
						return rtnMmbInfoForDels, false, "", err.Error()
					}
					if testDb.RowsAffected < 1 {
						tx.Rollback()
						utility.PrintLog(nil, bcncommon.SystemLogDebug, "Find(&bosMmbInfo)", "failed select boss wallet")
						return rtnMmbInfoForDels, false, "", err.Error()
					}

					// 언더보스 지갑 주소 조회
					testDb = tx.Model(&undbosMmbInfo).
						Joins(`inner join mmb_wlt mw
										on mw.mmb_reg_id = mi.mmb_reg_id
										and mw.blkchn_dv_cd = ?
										and mw.wlt_st_cd  = ?
										and mmb_info.mmb_reg_id = ?
										and mmb_info.mmb_st_cd = ?`,
							undBosNftCrd.BlkchnDvCd, bcnmafiacommon.WltStatusUse, w.MmbRegId, bcnmafiamem.Pinnumbersettupcompl).
						Limit(1).Find(&undbosMmbWlt)
					err = testDb.Error
					if err != nil {
						tx.Rollback()
						utility.PrintLog(nil, bcncommon.SystemLogDebug, "Find(&undbosMmbWlt)", err.Error())
						return rtnMmbInfoForDels, false, "", err.Error()
					}
					if testDb.RowsAffected < 1 {
						tx.Rollback()
						utility.PrintLog(nil, bcncommon.SystemLogDebug, "Find(&undbosMmbWlt)", "failed select underboss wallet")
						return rtnMmbInfoForDels, false, "", err.Error()
					}

					// 언더보스 A카드가 임명으로 양도된 카드이면 보스에게 양도 처리
					if strings.Compare(undBosNftCrd.NftCrdHoldDvCd, bcnmafiamem.NftOwnDvUndbossAppmt) == 0 {
						// 언더보스가 소유하고 있던 nft 카드의 소유자를 보스로 변경
						undBosNftCrd.CurOwnrMmbRegId = bosMmbInfo.MmbRegId
						undBosNftCrd.NftCrdHoldDvCd = bcnmafiamem.NftOwnDvUndbossDismissalWithdraw
						undBosNftCrd.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
						undBosNftCrd.Modifr = sql.NullString{String: w.MmbRegId, Valid: true}
						testDb = tx.Updates(&undBosNftCrd)
						err = testDb.Error
						if err != nil {
							tx.Rollback()
							utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&undBosNftCrd)", err.Error())
							return rtnMmbInfoForDels, false, "", err.Error()
						}
						if testDb.RowsAffected < 1 {
							tx.Rollback()
							utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&undBosNftCrd)", "failed update nft card owner : underboss --> boss")
							return rtnMmbInfoForDels, false, "", err.Error()
						}

						// nft카드 거래 내역 생성
						ncti.NftTrscRegId = utility.MakeBizID("N", 5)              // NFT거래등록ID
						ncti.NftCrdRegId = undBosNftCrd.NftCrdRegId                // NFT카드등록ID
						ncti.InoutDvCd = bcnmafiamem.TxIn                          // 내외부구분코드
						ncti.TrscDvCd = bcnmafiamem.TxDvUndbossDismissal           // 거래구분코드
						ncti.TnsfMmbRegId = w.MmbRegId                             // 양도회원등록ID
						ncti.TnsfWltAddr = undbosMmbWlt.WltAddr                    // 양도지갑주소
						ncti.UdtkMmbRegId = bosMmbInfo.MmbRegId                    // 양수회원등록ID
						ncti.UdtkWltAddr = bosMmbWlt.WltAddr                       // 양수지갑주소
						ncti.Trddy = srvrTime                                      // 거래일
						ncti.TrscCpldt = sql.NullTime{Time: srvrTime, Valid: true} // 거래완료일
						ncti.NftTrscStCd = bcnmafiamem.NftTxStTransOwnerCompleted  // NFT거래상태코드
						ncti.TrscBlkchnDvCd = undBosNftCrd.BlkchnDvCd              // 거래블록체인구분코드
						ncti.TrscCoinTknCd = ""                                    // 거래코인토큰코드
						ncti.TrscCoinQnt = decimal.NewFromFloat(0.0)               // 거래코인수량
						ncti.TrscCommCoinQnt = decimal.NewFromFloat(0.0)           // 거래수수료코인수량
						ncti.TrscAmt = 0                                           // 거래금액
						ncti.NftTknId = undBosNftCrd.NftTknId                      // NFT토큰ID
						ncti.PchTrsnId = ""                                        // 구매트랜잭션ID
						testDb = tx.Create(&ncti)
						err = testDb.Error
						if err != nil {
							tx.Rollback()
							utility.PrintLog(nil, bcncommon.SystemLogDebug, "Create(&ncti)", err.Error())
							return rtnMmbInfoForDels, false, "", err.Error()
						}
						if testDb.RowsAffected < 1 {
							tx.Rollback()
							utility.PrintLog(nil, bcncommon.SystemLogDebug, "Create(&ncti)", "failed create nft card transaction information")
							return rtnMmbInfoForDels, false, "", err.Error()
						}
					}
				}

				// cart_auth_info 삭제
				cai.CartRegId = w.CartRegId
				cai.MmbRegId = w.MmbRegId
				testDb = tx.Delete(&cai)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(nil, bcncommon.SystemLogDebug, "Create(&ncti)", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}

				// 카르텔 탈퇴처리
				mmbNtryCart.CartRegId = w.CartRegId
				mmbNtryCart.MmbRegId = w.MmbRegId
				testDb = tx.Delete(&mmbNtryCart)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(nil, bcncommon.SystemLogDebug, "Create(&ncti)", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}

				// 이미 탈퇴된 회원은 회원수를 줄이지 않음.
				if strings.Compare(w.MmbStCd, bcnmafiamem.Memberstatewithddt) != 0 {
					// 카르텔 회원 수 정보 업데이트
					testDb = tx.Model(&cart).Where(`cart_reg_id = ?`, w.CartRegId).
						Updates(dbmlmafiacart.Cart{
							CurMmbCnt: w.CurMmbCnt - 1,
							Moddt:     sql.NullTime{Time: srvrTime, Valid: true},
							Modifr:    sql.NullString{String: w.MmbRegId, Valid: true},
						})
					err = testDb.Error
					if err != nil {
						tx.Rollback()
						enc = enc.NewTxSuccess(nil, "CartNtryReq --> Create(&cart)", bcnmafiacommon.E001201039, bcnmafiacommon.E001201039Caus, bcnmafiacommon.E001201039Msg, err)
						return rtnMmbInfoForDels, false, enc.Code(), enc.Msg()
					}
					if testDb.RowsAffected < 1 {
						tx.Rollback()
						enc = enc.NewTxSuccess(nil, "CartNtryReq --> Create(&cart)", bcnmafiacommon.E001201040, bcnmafiacommon.E001201040Caus, bcnmafiacommon.E001201040Msg, errors.New("회원의 카르텔가입에 따른 회원수 업데이트 실패"))
						return rtnMmbInfoForDels, false, enc.Code(), enc.Msg()
					}
				}
			}

			if len(v.MmbSocCertCd) > 0 {
				msgi.MmbRegId = v.MmbRegId
				msgi.MmbSocCertCd = v.MmbSocCertCd
				// 소셜연동정보 삭제
				testDb = tx.Delete(&msgi, &msgi)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(nil, bcncommon.SystemLogDebug, "delete msgi failed", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}
				if testDb.RowsAffected < 1 {
					tx.Rollback()
					utility.PrintLog(nil, bcncommon.SystemLogDebug, "delete msgi failed", err.Error())
					return rtnMmbInfoForDels, false, "", err.Error()
				}
			}

			mmbInfo.MmbRegId = v.MmbRegId
			// 회원정보 삭제
			testDb = tx.Delete(&mmbInfo, &mmbInfo)
			err = testDb.Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "delete mmbInfo failed", err.Error())
				return rtnMmbInfoForDels, false, "", err.Error()
			}
			if testDb.RowsAffected < 1 {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "delete mmbInfo failed", err.Error())
				return rtnMmbInfoForDels, false, "", err.Error()
			}

			// 로그아웃 및 세션토큰 삭제
			err = SocLgoutWithDelAppSessTkn(pTokenKey, pHttp)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "Error to delete redis appToken", err.Error())
				return rtnMmbInfoForDels, false, "", err.Error()
			}

			rtnMmbInfoForDels = append(rtnMmbInfoForDels, v)

		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "DelMbrReq Commit", txErr.Error())
		tx.Rollback()
		return rtnMmbInfoForDels, false, "", txErr.Error()
	}

	return rtnMmbInfoForDels, true, "", ""
}

// CleanCartByMmbRegId 삭제된 회원에 대해 카르텔 정보를 클리닝
func CleanCartByMmbRegId(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfoForDel) (bmlmafiamem.MmbCleanReply, bool, string, string) {
	var (
		reply        bmlmafiamem.MmbCleanReply
		postNComents []bmlmafiamem.PostNComent

		err      error
		crdValid *gorm.DB
		srvrTime time.Time

		// cart              dbmlmafiacart.Cart
		carts             []dbmlmafiacart.Cart
		cartPost          dbmlmafiacart.CartPost
		cartPosts         []dbmlmafiacart.CartPost
		cartPostsByComent []dbmlmafiacart.CartPost
		postComent        dbmlmafiacart.PostComent
		// postComents       []dbmlmafiacart.PostComent
	)

	if len(pMmbInfo.MmbRegId) < 0 {
		db.Rollback()
		return reply, false, "", err.Error()
	}

	srvrTime, _ = utility.GetSrvrTime(db)

	// 카르텔의 보스 조회
	crdValid = db.Select(`c.cart_reg_id
							, c.cart_no
							, c.cart_nm
							, c.cart_st_cd
							, c.cart_credt
							, c.cur_mmb_cnt
							, c.cart_destn
							, c.cncrn_sphr_cd
							, c.cart_lvl_cd
							, c.ntry_apv_yn
							, c.nft_crd_reg_id
							, c.regdt
							, c.regr
							, c.moddt
							, c.modifr
							`).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_ntry_cart mnc on mi.mmb_reg_id = mnc.mmb_reg_id and mnc.mmb_reg_id = ? and mnc.cart_mmb_grd_cd = ?`, pMmbInfo.MmbRegId, bcnmafiacart.CartMmbLvBoss).
		Joins(`inner join cart c on c.cart_reg_id = mnc.cart_reg_id`).
		Find(&carts)
	err = crdValid.Error
	if err != nil {
		db.Rollback()
		return reply, false, "", err.Error()
	}

	for _, v := range carts {
		// 카르텔 상태 폐쇄로 변경
		v.CartStCd = bcnmafiacart.CartLockOut

		// 카르텔 업데이트
		crdValid = db.Model(&v).Clauses(clause.Returning{})
		err = crdValid.Updates(&v).Error
		if err != nil {
			db.Rollback()
			return reply, false, "", err.Error()
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&v)", v)
		if crdValid.RowsAffected < 0 {
			db.Rollback()
			return reply, false, "", "카르텔 상태 업데이트 폐쇄 실패"
		}

		// 폐쇄된 카르텔 번호 회신
		reply.CartsNo = append(reply.CartsNo, v.CartNo)
	}

	crdValid = nil

	// 작성한 댓글과 그 댓글의 게시물 그리고 작성한 글을 조회
	crdValid = db.Select(`pc.coment_reg_id
								, pc.coment_no
								, pc.prts_coment_reg_id
								, pc.cart_post_reg_id
								, pc.coment_lvl
								, pc.mmb_reg_id			CMmbRegId
								, pc.coment
								, pc.coment_img_url
								, pc.del_yn
								, pc.regdt 				CRegdt
								, pc.moddt 				CModdt
								, cp.cart_brd_reg_id
								, cp.prts_cart_post_reg_id
								, cp.post_lvl
								, cp.mmb_reg_id 		PMmbRegId
								, cp.bltn_no
								, cp.title
								, cp.ctt
								, cp.post_st_cd
								, cp.file_apnd_yn
								, cp.vot_yn
								, cp.file_tot_cnt
								, cp.coment_tot_cnt
								, cp.coment_wrtg_yn
								, cp.regdt 				PRegdt
								, cp.regr 				PRegr
								, cp.moddt 				PModdt
								, cp.modifr 			PModifr
								`).
		Table(`mmb_info mi`).
		Joins(`inner join post_coment pc on pc.mmb_reg_id = mi.mmb_reg_id and mi.mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		Joins(`inner join cart_post cp on cp.cart_post_reg_id = pc.cart_post_reg_id`).
		Joins(`inner join cart_brd cb on cb.cart_brd_reg_id = cp.cart_brd_reg_id`).
		Joins(`inner join cart ct on ct.cart_reg_id = cb.cart_reg_id`).
		Find(&postNComents)
	err = crdValid.Error
	if err != nil {
		db.Rollback()
		return reply, false, "", err.Error()
	}
	// 작성한 댓글들의 삭제여부를 삭제로 변경
	for _, v := range postNComents {
		postComent.InitPostComment()
		postComent.ComentRegId = v.ComentRegId
		postComent.ComentNo = v.ComentNo
		postComent.PrtsComentRegId = v.PrtsComentRegId
		postComent.CartPostRegId = v.CartPostRegId
		postComent.ComentLvl = v.ComentLvl
		postComent.MmbRegId = v.CMmbRegId
		postComent.Coment = v.Coment
		postComent.ComentImgUrl = v.ComentImgUrl
		postComent.DelYn = bcnmafiacart.FlagY
		postComent.Regdt = v.CRegdt
		postComent.Moddt = sql.NullTime{Time: srvrTime, Valid: true}

		// postComents = append(postComents, postComent)

		// 댓글 정보 업데이트
		crdValid = db.Model(&postComent).Clauses(clause.Returning{})
		err = crdValid.Updates(&postComent).Error
		if err != nil {
			db.Rollback()
			return reply, false, "", err.Error()
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&postComent)", postComent)
		if crdValid.RowsAffected < 0 {
			db.Rollback()
			return reply, false, "", "카르텔 댓글 상태 업데이트 삭제 실패"
		}

		reply.PostComentsNo = append(reply.PostComentsNo, v.ComentNo)

		cartPost.InitCartPost()
		cartPost.CartPostRegId = v.CartPostRegId
		cartPost.CartBrdRegId = v.CartBrdRegId
		cartPost.PrtsCartPostRegId = v.PrtsCartPostRegId
		cartPost.PostLvl = v.PostLvl
		cartPost.MmbRegId = v.PMmbRegId
		cartPost.BltnNo = v.BltnNo
		cartPost.Title = sql.NullString{String: v.Title, Valid: true}
		cartPost.Ctt = v.Ctt
		cartPost.PostStCd = v.PostStCd
		cartPost.FileApndYn = v.FileApndYn
		cartPost.VotYn = v.VotYn
		cartPost.FileTotCnt = sql.NullInt64{Int64: v.FileTotCnt, Valid: true}
		cartPost.ComentTotCnt = v.ComentTotCnt - 1
		cartPost.ComentWrtgYn = v.ComentWrtgYn
		cartPost.SscrpPostInqYn = v.SscrpPostInqYn
		cartPost.SscrpComentInqYn = v.SscrpComentInqYn
		cartPost.Regdt = v.PRegdt
		cartPost.Regr = v.PRegr
		cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}

		// 이미 업데이트할 게시물목록이 있다면 댓글수를 업데이트
		var isUpdate bool
		if len(cartPostsByComent) > 0 {
			for _, z := range cartPostsByComent {
				if strings.Compare(z.CartPostRegId, cartPost.CartPostRegId) == 0 {
					isUpdate = true
					z.ComentTotCnt = cartPost.ComentTotCnt
				}
			}
		}
		// 게시물 목록에 게시물이 없다면 추가
		if !isUpdate {
			// 댓글에 해당하는 게시물 목록 만들기 - 아래에서 해당 게시물의 댓글 수 갱신
			// cartPostsByComent = append(cartPostsByComent, cartPost)

			// 게시글 정보 업데이트
			crdValid = db.Model(&cartPost).Clauses(clause.Returning{})
			err = crdValid.Updates(&cartPost).Error
			if err != nil {
				db.Rollback()
				return reply, false, "", err.Error()
			}
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&cartPost)", cartPost)
			if crdValid.RowsAffected < 0 {
				db.Rollback()
				return reply, false, "", "카르텔 게시글 상태 업데이트 실패"
			}
		}
	}

	// 작성한 게시물 조회
	crdValid = db.Select(`cp.cart_post_reg_id
							, cp.cart_brd_reg_id
							, cp.prts_cart_post_reg_id
							, cp.post_lvl
							, cp.mmb_reg_id
							, cp.bltn_no
							, cp.title
							, cp.ctt
							, cp.post_st_cd
							, cp.file_apnd_yn
							, cp.vot_yn
							, cp.file_tot_cnt
							, cp.coment_tot_cnt
							, cp.coment_wrtg_yn
							, cp.regdt
							, cp.regr
							, cp.moddt
							, cp.modifr
							`).
		Table(`cart_post cp`).
		Joins(`inner join mmb_info mi on mi.mmb_reg_id = cp.mmb_reg_id and mi.mmb_reg_id = ?`, pMmbInfo.MmbRegId)
	err = crdValid.Find(&cartPosts).Error
	if err != nil {
		db.Rollback()
		return reply, false, "", err.Error()
	}
	for _, v := range cartPosts {
		v.PostStCd = bcnmafiacart.CartPostDeleted

		// 게시글 정보 업데이트
		crdValid = db.Model(&v).Clauses(clause.Returning{})
		err = crdValid.Updates(&v).Error
		if err != nil {
			db.Rollback()
			return reply, false, "", err.Error()
		}
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&v)", v)
		if crdValid.RowsAffected < 0 {
			db.Rollback()
			return reply, false, "", "카르텔 게시글 상태 업데이트 실패"
		}
	}
	// cartPosts = append(cartPosts, cartPostsByComent...)

	return reply, true, "", ""
}

// CleanCart 삭제된 회원에 대해 카르텔의 모든 정보를 클리닝
func CleanCart(db *gorm.DB) (bmlmafiamem.MmbCleanReply, bool, string, string) {
	var (
		reply                 bmlmafiamem.MmbCleanReply
		postSymptyMmbInfoList []bmlmafiamem.PostSymptyMmbInfo
		postComents           []bmlmafiamem.PostComent
		cartPosts             []bmlmafiamem.CartPost
		carts                 []bmlmafiamem.Cart

		socs       []string
		delRegIds  []string
		comentCnt  int64
		err, txErr error
		tx         *gorm.DB
		crdValid   *gorm.DB

		cart           dbmlmafiacart.Cart
		cartPost       dbmlmafiacart.CartPost
		postComent     dbmlmafiacart.PostComent
		mmbPostSympty  dbmlmafiacart.MmbPostSympty
		mmbNtryCart    dbmlmafiacart.MmbNtryCart
		mmbSocGearInfo dbmlmafiamem.MmbSocGearInfo
	)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		return reply, false, "", err.Error()
	}

	// 소셜로그인 테이블 정리
	crdValid = tx.Select(`msgi.mmb_reg_id`).Table(`mmb_soc_gear_info msgi`).Joins(`left join mmb_info mi on mi.mmb_reg_id = msgi.mmb_reg_id`).
		Where(`mi.mmb_reg_id is null`)
	err = crdValid.Find(&socs).Error
	if err != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}
	crdValid = nil
	for _, t := range socs {
		crdValid = tx.Where(`mmb_reg_id = ?`, t).Delete(&mmbSocGearInfo)
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			return reply, false, "", err.Error()
		}
		if crdValid.RowsAffected == 1 {
			reply.Soc = append(reply.Soc, t)
		} else {
			tx.Rollback()
			return reply, false, "", "미피아 소셜 가입 정보 삭제 실패"
		}
	}

	// 카르텔 가입정보 테이블 정리
	crdValid = tx.Select(`mnc.mmb_reg_id`).Table(`cart c`).Joins(`inner join mmb_ntry_cart mnc on mnc.cart_reg_id = c.cart_reg_id`).
		Joins(`left join mmb_info mi on mnc.mmb_reg_id = mi.mmb_reg_id`).Where(`mi.mmb_reg_id is null`)
	err = crdValid.Find(&delRegIds).Error
	if err != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}
	crdValid = nil
	for _, u := range delRegIds {
		crdValid = tx.Where(`mmb_reg_id = ?`, u).Delete(&mmbNtryCart)
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			return reply, false, "", err.Error()
		}
		if crdValid.RowsAffected < 0 {
			reply.NtryCart = append(reply.NtryCart, u)
		}
	}

	// 카르텔의 보스 조회
	crdValid = tx.Select(`ct.cart_reg_id
								, ct.cart_no
								, ct.cart_nm
								, ct.cart_st_cd
								, ct.cart_credt
								, ct.cur_mmb_cnt
								, ct.cart_destn
								, ct.cncrn_sphr_cd
								, ct.cart_lvl_cd
								, ct.ntry_apv_yn
								, ct.nft_crd_reg_id
								, ct.regdt
								, ct.regr
								, ct.moddt
								, ct.modifr
								, mi.mmb_reg_id
								`).
		Table(`cart ct`).
		Joins(`inner join (select * from mmb_ntry_cart where cart_mmb_grd_cd = ? and cart_ntry_st_cd = ?) mnc on ct.cart_reg_id = mnc.cart_reg_id`,
			bcnmafiacart.CartMmbLvBoss, bcnmafiacart.CartNtryStJoined).
		Joins(`left join mmb_info mi on mnc.mmb_reg_id = mi.mmb_reg_id`).
		Find(&carts)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}
	for _, v := range carts {
		// 조회되지 않았다면 카르텔 폐쇄
		if len(v.MiMmbRegId) < 1 && v.CartStCd != bcnmafiacart.CartLockOut {
			crdValid = tx.Model(&cart).Where(`cart_reg_id`, v.CartRegId).Update(`cart_st_cd`, bcnmafiacart.CartLockOut)
			err = crdValid.Error
			if err != nil {
				tx.Rollback()
				return reply, false, "", err.Error()
			}
			if crdValid.RowsAffected < 0 {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&cart)", cart)
				return reply, false, "", "카르텔 상태 업데이트 폐쇄 실패"
			}
			// 폐쇄된 카르텔 번호 회신
			reply.CartsNo = append(reply.CartsNo, v.CartNo)
		}
	}

	// 댓글을 적용 후 아래 게시글에서 카운트 함
	// 모든 댓글을 조회 후 회원정보가 있는지 확인하여 존재하지 않는 회원의 글을 모두 조회
	crdValid = tx.Select(`pc.coment_reg_id ComentRegId
								, pc.coment_no ComentNo
								, pc.prts_coment_reg_id PrtsComentRegId
								, pc.cart_post_reg_id CartPostRegId
								, pc.coment_lvl ComentLvl
								, pc.mmb_reg_id MmbRegId
								, pc.coment Coment
								, pc.coment_img_url ComentImgUrl
								, pc.del_yn DelYn
								, pc.regdt Regdt
								, pc.moddt Moddt
								, mi.mmb_reg_id MiMmbRegId
								`).
		Table(`post_coment pc`).
		Joins(`left join mmb_info mi on mi.mmb_reg_id = pc.mmb_reg_id`).
		Find(&postComents)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}
	// 조회된 모든 댓글의 삭제여부를 삭제로 변경
	for _, v := range postComents {
		if len(v.MiMmbRegId) < 1 && v.DelYn != bcnmafiacart.FlagY {
			crdValid = tx.Model(&postComent).Where(`coment_reg_id`, v.ComentRegId).Update(`del_yn`, bcnmafiacart.FlagY)
			err = crdValid.Error
			if err != nil {
				tx.Rollback()
				return reply, false, "", err.Error()
			}
			if crdValid.RowsAffected < 0 {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&postComent)", postComent)
				return reply, false, "", "카르텔 댓글 상태 업데이트 삭제 실패"
			}
			reply.PostComentsNo = append(reply.PostComentsNo, v.ComentNo)
		}
	}

	// 모든 게시물 조회 후 회원정보가 있는지 확인하여 존재하지 않는 회원의 글은 모두 삭제 처리
	crdValid = tx.Select(`cp.cart_post_reg_id
									, cp.cart_brd_reg_id
									, cp.prts_cart_post_reg_id
									, cp.post_lvl
									, cp.mmb_reg_id MmbRegId
									, cp.bltn_no
									, cp.title
									, cp.ctt
									, cp.post_st_cd
									, cp.file_apnd_yn
									, cp.vot_yn
									, cp.file_tot_cnt
									, cp.coment_tot_cnt
									, cp.coment_wrtg_yn
									, cp.regdt
									, cp.regr
									, cp.moddt
									, cp.modifr
									, mi.mmb_reg_id MiMmbRegId
									`).
		Table(`cart_post cp`).
		Joins(`left join mmb_info mi on mi.mmb_reg_id = cp.mmb_reg_id`).
		Find(&cartPosts)
	// 게시물을 등록한 회원정보가 없으면 조회수 0
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}
	for _, v := range cartPosts {
		if len(v.MiMmbRegId) < 1 {
			crdValid = tx.Model(&cartPost).Where(`cart_post_reg_id`, v.CartPostRegId).Update(`post_st_cd`, bcnmafiacart.CartPostDeleted)
			err = crdValid.Error
			if err != nil {
				tx.Rollback()
				return reply, false, "", err.Error()
			}
			if crdValid.RowsAffected < 0 {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&cartPost)", cartPost)
				return reply, false, "", "카르텔 게시물 상태를 삭제로 변경 실패"
			}
			reply.CartPostDelNo = append(reply.CartPostDelNo, v.BltnNo)
		}
		// 게시물의 댓글 수
		comentCnt = 0
		crdValid = tx.Table(`cart_post cp`).
			Joins(`inner join post_coment pc
						on pc.cart_post_reg_id = cp.cart_post_reg_id
						and cp.cart_post_reg_id = ?
						and pc.del_yn = ?`,
				v.CartPostRegId, bcnmafiacart.FlagN).
			Count(&comentCnt)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "Count(&comentCnt)", comentCnt)
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			return reply, false, "", err.Error()
		}
		crdValid = nil
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "Find(&cartPost)", cartPost)
		if v.ComentTotCnt != comentCnt {
			crdValid = tx.Model(&cartPost).Where(`cart_post_reg_id`, v.CartPostRegId).Update(`coment_tot_cnt`, comentCnt)
			if len(v.MiMmbRegId) < 1 && v.PostStCd != bcnmafiacart.CartPostDeleted {
				crdValid = crdValid.Update(`post_st_cd`, bcnmafiacart.CartPostDeleted)
				reply.CartPostsNo = append(reply.CartPostsNo, v.BltnNo)
			}
			err = crdValid.Error
			if err != nil {
				tx.Rollback()
				return reply, false, "", err.Error()
			}
			if crdValid.RowsAffected < 0 {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&cartPost)", cartPost)
				return reply, false, "", "카르텔 게시물 상태 업데이트 삭제 실패"
			}
		}
		crdValid = nil

		// 공감의 삭제된 사용자의 공감을 삭제
		crdValid = tx.Select(`mps.cart_post_reg_id	CartPostRegId
								, mps.mmb_reg_id			MmbRegId
								, mps.sympty_icon_cd		SymptyIconCd
								, mps.regdt					Regdt
								, mps.regr					Regr
								, mi.mmb_st_cd				MmbStCd
								, mi.mmb_no					MmbNo
								, mi.nick					Nick
								`).
			Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mps`, v.CartPostRegId).
			Joins(`left join mmb_info mi
						on mi.mmb_reg_id = mps.mmb_reg_id`)
		err = crdValid.Find(&postSymptyMmbInfoList).Error
		if err != nil {
			tx.Rollback()
			return reply, false, "", err.Error()
		}
		crdValid = nil
		if len(postSymptyMmbInfoList) > 0 {
			for _, w := range postSymptyMmbInfoList {
				// 게시자가 회원정보가 없다면 삭제
				if len(w.MmbNo) < 1 {
					mmbPostSympty.CartPostRegId = w.CartPostRegId
					mmbPostSympty.MmbRegId = w.MmbRegId
					crdValid = tx.Delete(&mmbPostSympty)
					err = crdValid.Error
					if err != nil {
						tx.Rollback()
						return reply, false, "", err.Error()
					}
					if crdValid.RowsAffected == 1 {
						reply.Sympty = append(reply.Sympty, bmlmafiamem.SymptyInfo{
							CartPostRegId: w.CartPostRegId,
							MmbRegId:      w.MmbRegId,
							SymptyIconCd:  w.SymptyIconCd,
						})
					} else {
						tx.Rollback()
						utility.PrintLog(nil, bcncommon.SystemLogDebug, "Updates(&cartPost)", cartPost)
						return reply, false, "", "공감 삭제 실패"
					}
					crdValid = nil
				}
			}
		}
		crdValid = nil
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

func EventPanic(pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.PanicReq) (enc *utility.ErrNCode) {
	if pRequest.PanicBool {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "TEST", "!!!   P A N I C   !!! "+pMmbInfo.Nick)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "!!!   P A N I C   !!!", enc.Err())
	}
	enc = enc.NewTxSuccess(pMmbInfo, "테스트 PANIC", bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg, nil)
	return
}

func CheckToken(db *gorm.DB, pRequest *bmlmafiamem.CheckTokenReq) (bmlmafiamem.CheckTokenReply, bool, string, string) {
	var (
		mmbInfo bmlmafiamem.MmbInfo
		reply   bmlmafiamem.CheckTokenReply
	)

	// tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, pRequest.Token) // 토큰 체크
	// utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
	// utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
	// utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errCd", errCd)
	// utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "errMsg", errMsg)
	//
	// if !tokenCheck {
	//	utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "CheckToken()-->WebAppTokenCheck", "토큰 검증 오류")
	//	return reply, false, errCd, errMsg
	// }

	// 값이 존재하면 복호화
	aesDecVal, aesErr := utility.Ase256cbcDec(pRequest.Token[1:], bcnmafiacommon.AesKey)
	if strings.Compare(aesErr, "err") == 0 {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->Ase256cbcDec-->err : ", aesErr)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->pTkn : ", pRequest.Token)
		return reply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 보안토큰 문자열 구조체 변환
	tokenInfoTmp, resultFlag, errCd, errMsg := utility.TokenInfoSplit(aesDecVal)
	if !resultFlag {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck-->resultFlag", resultFlag)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck-->errCd", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck-->errMsg", errMsg)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck-->aesDecVal", aesDecVal)
		return reply, false, errCd, errMsg
	}

	err := utility.RecastStruct(tokenInfoTmp, &reply.WebAppTokenInfo)
	if err != nil {
		utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "CheckToken()-->RecastStruct", "토큰 응답 오류")
		return reply, false, err.Error(), ""
	}

	utility.NewEnc(nil, bcncommon.SystemLogDebug).Loggingf("CheckToken", "tokenInfoTmp", tokenInfoTmp, "reply.WebAppTokenInfo", reply.WebAppTokenInfo)

	// Redis 보안토큰 조회
	rClient := utility.RedisInit()
	defer rClient.Close()
	err = rClient.GetKey(pRequest.Token, &reply.RedisTokenInfo)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck-->GetKey(pRequest.Token, reply.RedisTokenInfo)", err.Error())
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->GetKey(pRequest.Token, reply.RedisTokenInfo) : ", pRequest.Token)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->GetKey(pRequest.Token, reply.RedisTokenInfo) : ", reply.RedisTokenInfo)
		// return reply, false, err.Error(), ""
	}

	return reply, true, "", ""
}

// ChangeSessionExpireTime 세션 만료 시간 변경
func ChangeSessionExpireTime(pRequest *bmlmafiamem.ChangeSessionExpireTimeReq) (bmlmafiamem.ChangeSessionExpireTimeReply, bool, string, string) {
	// utility.SessionExpireSecondTime, _ = time.ParseDuration(pRequest.ExpireTimeSecond + "s")
	// return bmlmafiamem.ChangeSessionExpireTimeReply{
	//	ExpireTimeSecond: utility.SessionExpireSecondTime.String(),
	// }, true, "", ""
	var (
		err                  error
		appSessionExpireTime int64
		webSessionExpireTime int64
		mblSessionExpireTime int64
		reply                bmlmafiamem.ChangeSessionExpireTimeReply
	)

	appSessionExpireTime, err = strconv.ParseInt(pRequest.AppExpireTimeHours, 0, 64)
	if err != nil {
		return bmlmafiamem.ChangeSessionExpireTimeReply{}, false, "", err.Error()
	}

	webSessionExpireTime, err = strconv.ParseInt(pRequest.WebExpireTimeHours, 0, 64)
	if err != nil {
		return bmlmafiamem.ChangeSessionExpireTimeReply{}, false, "", err.Error()
	}

	mblSessionExpireTime, err = strconv.ParseInt(pRequest.MblExpireTimeHours, 0, 64)
	if err != nil {
		return bmlmafiamem.ChangeSessionExpireTimeReply{}, false, "", err.Error()
	}

	utility.SessionExpireTimeMap[bcnmafiamem.CntnDvApp] = appSessionExpireTime
	utility.SessionExpireTimeMap[bcnmafiamem.CntnDvWeb] = webSessionExpireTime
	utility.SessionExpireTimeMap[bcnmafiamem.CntnDvMblWeb] = mblSessionExpireTime

	switch strings.ToLower(pRequest.ExpireTimeDurationOfToken) {
	case "day":
		utility.SessionExpireTimeDuration = 24 * time.Hour
	case "hour":
		utility.SessionExpireTimeDuration = time.Hour
	case "minute":
		utility.SessionExpireTimeDuration = time.Minute
	case "second":
		utility.SessionExpireTimeDuration = time.Second
	default:
		utility.SessionExpireTimeDuration = time.Hour
	}

	reply.AppExpireTimeHours = strconv.FormatInt(appSessionExpireTime, 10)
	reply.WebExpireTimeHours = strconv.FormatInt(webSessionExpireTime, 10)
	reply.MblExpireTimeHours = strconv.FormatInt(mblSessionExpireTime, 10)
	reply.ExpireTimeDurationOfToken = utility.SessionExpireTimeDuration.String()

	return reply, true, "", ""
}

// MigratePostFileThumn 게시물 첨부파일 썸네일 로직경로 마이그레이션
func MigratePostFileThumn(db *gorm.DB) (yn bool, errCd string, errMsg string) {
	var (
		// posts []dbmlmafiacart.CartPost
		// postFiles      []dbmlmafiacart.PostFile
		postFileThumn         *dbmlmafiacart.PostFileThumn
		postFileThumns        []dbmlmafiacart.PostFileThumn
		updatedPostFileThumns []dbmlmafiacart.PostFileThumn

		urlSlipt, fileSplit []string
		lastIdx             int

		encNew   *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	encNew = utility.NewEnc(nil, bcncommon.SystemLogDebug)

	// 전체 게시물 조회
	crdValid = db.Find(&postFileThumns)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("MigratePostFileThumn -> Find(&post)").
			SetErrCode("", "", "모든 게시물 썸네일 조회 실패").
			SetErr(err).
			Logfs("postFileThumns", postFileThumns)
		return false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 삭제된 게시물 모두 첨부파일, 썸네일 삭제
	for _, v := range postFileThumns {
		// 경로가 없는 경우 패스
		if len(v.FileLogicPath) < 1 {
			continue
		}

		postFileThumn = &v

		// 경로 분할해서 마지막 문자열 추출
		urlSlipt = strings.Split(v.FileLogicPath, "/")
		lastIdx = len(urlSlipt) - 1
		// 경로가 슬래쉬로 끝난 경우
		if len(urlSlipt[lastIdx]) < 1 {
			// 그냥 파일명과 결합
			postFileThumn.FileLogicPath = v.FileLogicPath + v.FileNm
			updatedPostFileThumns = append(updatedPostFileThumns, *postFileThumn)
			continue
		} else {
			fileSplit = strings.Split(urlSlipt[lastIdx], bcnmafiacart.DotSeparator)
			// 경로에 파일명이 없는 경우 = 파일명에 "." 이 존재하면 파일명이라고 치부
			if len(fileSplit) < 2 {
				// 파일명이 있는지 확인 후 파일명 합치기
				if len(v.FileNm) > 0 {
					// 그냥 파일명과 결합
					postFileThumn.FileLogicPath = v.FileLogicPath + "/" + v.FileNm
					updatedPostFileThumns = append(updatedPostFileThumns, *postFileThumn)
					continue
				}
			} else {
				// 파일명인 경우
				// 파일명 컬럼이 비어있다면 경로에서 파일명 추출하여 저장
				if len(v.FileNm) < 1 {
					postFileThumn.FileNm = urlSlipt[lastIdx]
					updatedPostFileThumns = append(updatedPostFileThumns, *postFileThumn)
					continue
				}
			}
		}
	}
	// 이전 첨부파일은 50글자 이상 자르기 가공이 없어 정상적이지 않을 수 있는 것에 대해 무시
	for i, w := range updatedPostFileThumns {
		utility.NewEnc(nil, bcncommon.SystemLogDebug).Loggingf("MigratePostFileThumn", i, w)
	}

	// upsert
	crdValid = db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&updatedPostFileThumns)
	err = crdValid.Error
	if err != nil {
		utility.NewEnc(nil, bcncommon.SystemLogDebug).Loggingf("MigratePostFileThumn", "err", err, "updatedPostFileThumns", updatedPostFileThumns)
		return
	}
	// utility.NewEnc(nil, bcncommon.SystemLogDebug).Loggingf("MigratePostFileThumn", "crdValid.RowsAffected", crdValid.RowsAffected, "len(updatedPostFileThumns)", len(updatedPostFileThumns))
	if crdValid.RowsAffected < int64(len(updatedPostFileThumns)) {
		utility.NewEnc(nil, bcncommon.SystemLogDebug).Loggingf("MigratePostFileThumn", "updatedPostFileThumns", updatedPostFileThumns)
		return
	}

	return true, "", ""
}

package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/apple"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/kakao"
	"gorm.io/gorm"
	"net/url"
	"time"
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
	initAuthProviders() // 소셜 인증 관련 초기화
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
}

// 테스트 코드
func sampleService(c *gin.Context, db *gorm.DB) gin.H {

	rslt := gin.H{}

	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// 인증상태값 유효성 확인
// 인증코드발급시의 인증상태값과 엑세스토큰 발급시의 인증상태값이 동일한지의 여부를 확인
// 디버깅/테스트용도로 남겨둠
func validateState(c *gin.Context, sess goth.Session) error {
	req := c.Request
	rawAuthURL, err := sess.GetAuthURL()
	if err != nil {
		return err
	}

	authURL, err := url.Parse(rawAuthURL)
	if err != nil {
		return err
	}

	reqState := gothic.GetState(req)

	originalState := authURL.Query().Get("state")

	utility.PrintLog(bcncommon.SystemLogDebug, "originalState", originalState)
	utility.PrintLog(bcncommon.SystemLogDebug, "reqState", reqState)

	if originalState != "" && (originalState != reqState) {
		return errors.New("state token mismatch")
	}
	return nil
}

// SocialCertfc
// @Summary :
// @Description : 소셜 인증 요청(토큰 요청)
// @Param db *gorm.DB,
// @Return bool, string, string
// 인증 콜백 - 토큰받기
func SocialCertfc(c *gin.Context, db *gorm.DB, socCertReqInfo bmlmafiamem.ReqSocCertInfo) gin.H {
	res := c.Writer
	req := c.Request

	utility.PrintLog(bcncommon.SystemLogDebug, "---------SocialCertfc", "provider", providersName[socCertReqInfo.MmbSocCertCd], "code", socCertReqInfo.SocCertCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "*** RawQuery", req.URL.RawQuery)
	utility.PrintLog(bcncommon.SystemLogDebug, "*** Path", req.URL.Path)

	q := req.URL.Query()
	// 공통코드에서 조회한 소셜 공급자명을 provider에 저장
	q.Add("provider", providersName[socCertReqInfo.MmbSocCertCd])
	// 카카오로부터 받은 code(인증 코드)
	q.Add("code", socCertReqInfo.SocCertCd)
	// 카카오로부터 받은 state
	q.Add("state", socCertReqInfo.SocCertStateInfo)
	req.URL.RawQuery = q.Encode()

	/*
		authUrl, err := gothic.GetAuthURL(res, req)
		utility.PrintLog(bcncommon.SystemLogDebug, "*** authUrl", authUrl)
		user, err := gothic.CompleteUserAuth(res, req)
		if err != nil {
			log.Println(res, err)
			return utility.DfltRspns("", err.Error())
		}
	*/

	// goth.provider를 가져오기 위해 공급자명을 추출
	providerName, err := gothic.GetProviderName(req)
	utility.PrintLog(bcncommon.SystemLogDebug, "***1 providerName", providerName)
	if err != nil {
		return utility.DfltRspns(goth.User{}.UserID, err.Error())
	}

	// goth.provider가져오기
	provider, err := goth.GetProvider(providerName)
	utility.PrintLog(bcncommon.SystemLogDebug, "***2 provider.name", provider.Name())
	if err != nil {
		return utility.DfltRspns(goth.User{}.UserID, err.Error())
	}

	// 세션으로부터 이전에 저장된 공급자 정보값을 검색합니다. 지정된 키에 이전에 값이 저장되지 않은 경우 오류를 반환합니다.
	value, err := gothic.GetFromSession(providerName, req)
	utility.PrintLog(bcncommon.SystemLogDebug, "***3 GetFromSession value", value)
	if err != nil {
		return utility.DfltRspns(goth.User{}.UserID, err.Error())
	}

	// state를 세션에 설정
	provider.BeginAuth(socCertReqInfo.SocCertStateInfo)

	// JSON 문자열을 세션으로 비정렬화
	sess, err := provider.UnmarshalSession(value)
	utility.PrintLog(bcncommon.SystemLogDebug, "***4 UnmarshalSession sess", sess)
	if err != nil {
		return utility.DfltRspns(goth.User{}.UserID, err.Error())
	}

	// 요청의 form 정보를 파라미터에 담기
	params := req.URL.Query()
	if params.Encode() == "" && req.Method == "POST" {
		req.ParseForm()
		params = req.Form
	}

	// 신규 엑세스토큰을 발행
	_, err = sess.Authorize(provider, params)
	if err != nil {
		return utility.DfltRspns(goth.User{}.UserID, err.Error())
	}

	// 세션에 정보 업데이트하기
	err = gothic.StoreInSession(providerName, sess.Marshal(), req, res)
	if err != nil {
		return utility.DfltRspns(goth.User{}.UserID, err.Error())
	}

	// 사용자정보 받아오기
	user, err := provider.FetchUser(sess)

	utility.PrintLog(bcncommon.SystemLogDebug, "AUTH SocialCertfc", "provider : ", user.Provider,
		"\nlocation : ", user.Location,
		"\nfirstname : ", user.FirstName,
		"\nlastname : ", user.LastName,
		"\nEmail : ", user.Email,
		"\nname : ", user.Name,
		"\nnickname : ", user.NickName,
		"\naccessToken : ", user.AccessToken,
		"\nexpiresAt : ", user.ExpiresAt,
		"\nidToken : ", user.IDToken,
		"\nrefreshToken : ", user.RefreshToken,
		"\nProvider : ", user.RawData)

	rslt := gin.H{
		bcncommon.CommonResultD: bmlmafiamem.ResSocCertInfo{
			SessTkn:      user.AccessToken,
			MmbStCd:      "",
			MmbNtryStMsg: "",
		},
	}

	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

func GetListSocCert(db *gorm.DB) gin.H {
	var (
		dbmlStplInfos []dbmlmafiamem.StplInfo
		dbmlStplInfo  dbmlmafiamem.StplInfo
		resMmbStpls   []bmlmafiamem.ResMmbStpl
		//resMmbStpl   bmlmafiamem.ResMmbStpl
		rslt gin.H = nil
	)
	dbmlStplInfos = []dbmlmafiamem.StplInfo{}
	resMmbStpls = []bmlmafiamem.ResMmbStpl{}
	// 약관 목록 조회
	d1 := db.Table(dbmlStplInfo.TableName()).Scan(&dbmlStplInfos)
	_, err := d1.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "ERROR dbmlStplInfos", err.Error())
		// 조회한 값이 없을 때, 빈 응답
		rslt = nil
	} else {
		for _, val := range dbmlStplInfos {
			resMmbStpls = append(resMmbStpls, bmlmafiamem.ResMmbStpl{
				// TODO : StplNo - DB에 일치하는 값이 없어서 SrtSeq로 대체함. 차후 확인 후 수정요.
				StplNo:      val.SrtSeq,
				StplNm:      val.StplOffrCd,
				MdtyYn:      val.MdtyYn,
				StplOffrCd:  val.StplOffrCd,
				StplCtt:     val.StplCtt,
				StplFileUrl: val.StplFileLogicPath,
			})
		}
		rslt = gin.H{
			"stip_list": resMmbStpls,
		}
	}

	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// SaveConcernSphere 관심분야목록 저장
func SaveConcernSphere(db *gorm.DB, reqCncrnSphrSave bmlmafiamem.ReqCncrnSphrSave) gin.H {
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err := tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return utility.DfltRspns("", err.Error())
	}

	tx.Model(dbmlmafiamem.MmbCncrnSphr{})

	// 대상회원의 관심분야공통코드를 모두 삭제
	err := tx.Where("mmb_reg_id", reqCncrnSphrSave.MmbNo).Delete(&dbmlmafiamem.MmbCncrnSphr{}).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : Delete MmbCncrnSphr", err.Error())
		return utility.DfltRspns("", "Delete all concern sphere of member Failed!")
	}
	// 대상회원의 관심분야공통코드목록을 모두를 다시 생성
	for _, v := range reqCncrnSphrSave.CncrnSphrCds {
		if err = tx.Create(dbmlmafiamem.MmbCncrnSphr{
			MmbRegId:    reqCncrnSphrSave.MmbNo,
			CncrnSphrCd: v.CncrnSphrCd,
			Regdt:       time.Now(),
		}).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : Create MmbCncrnSphr", err.Error())
			return utility.DfltRspns(v.CncrnSphrCd, err.Error())
		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", txErr.Error())
		tx.Rollback()
		return utility.DfltRspns("", txErr.Error())
	}

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// 약관 동의 관련 데이터베이스임
func SocCert(c *gin.Context, db *gorm.DB) gin.H {
	var dbmlmafiamem dbmlmafiamem.MmbStplAgrm

	tx := db.Select("*").Table(dbmlmafiamem.TableName())
	_, err := tx.Scan(&dbmlmafiamem).Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, dbmlmafiamem.TableName()+"select list", err.Error())
		return utility.DfltRspns("", dbmlmafiamem.TableName()+"select list rows [0]")
	}

	rslt := gin.H{}

	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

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

// 회원 상태 코드
type status string

const (
	socialcertfccompl     = status("MB00500001") //socialcertfccompl	소셜인증완료
	smscertfccompl        = status("MB00500002") //smscertfccompl	sms인증완료
	concernsphereregcompl = status("MB00500003") //concernsphereregcompl	관심분야등록완료
	nicknameregcompl      = status("MB00500004") //nicknameregcompl	닉네임등록완료
	pinnumbersettupcompl  = status("MB00500005") //pinnumbersettupcompl	핀번호설정완료(회원등록완료)
	memberstatestop       = status("MB00500006") //memberstatestop	회원상태정지
	memberstatewithddt    = status("MB00500007") //memberstatewithddt	회원상태탈퇴
	memberstateinatvt     = status("MB00500008") //memberstateinatvt	회원상태휴면
)

type mmbSt struct {
	mmbStCd string
}

func init() {
	initAuthProviders() // 소셜 인증 관련 초기화
}

// 소셜 인증을 위한 초기화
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

// MembersTipList 회원 약관 목록 조회
func MembersTipList(db *gorm.DB) gin.H {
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

// SocialCertfc
// @Summary :
// @Description : 소셜 인증 요청(토큰 요청)
// @Param db *gorm.DB,
// @Return bool, string, string
// 인증 콜백 - 토큰받기
func SocialCertfc(c *gin.Context, db *gorm.DB, socCertReqInfo *bmlmafiamem.ReqSocCertInfo) gin.H {

	// ---------------------------------------------------------
	// SNS 인증 후 유저정보 및 엑세스 토큰 가져오기. 통합 인증 패키지 사용 : https://github.com/markbates/goth
	// ---------------------------------------------------------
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
	sess, err := provider.BeginAuth(socCertReqInfo.SocCertStateInfo)
	if err != nil {
		return utility.DfltRspns(goth.User{}.UserID, err.Error())
	}

	// JSON 문자열을 세션으로 비정렬화
	sess, err = provider.UnmarshalSession(value)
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
		"\nuserID : ", user.UserID,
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

	// ---------------------------------------------------------
	// 회원정보 등록
	// ---------------------------------------------------------
	// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
	// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
	// 1. 회원정보조회 - 소셜인증코드, 회원번호, 회원상태코드(MB00500005) 등
	/*
		err = db.Model(&dbmlmafiamem.MmbInfo{}).Where("mmb_reg_id", reqNicknameSave.MmbNo).Update("nick", reqNicknameSave.Nick).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", err.Error())
			return utility.DfltRspns("", err.Error())
		}

		//

		mmbInfo := dbmlmafiamem.MmbInfo{}
		// 상태코드 확인 - 회원 등록이 완료된 회원에 한해 조회, 맴버 상태코드와 소셜인증키(엑세스토큰)의 조건으로 검색. 회원번호는 애플은 없기 때문에 제외
		err = db.Model(&mmbInfo).Where("mmb_st_cd = ?", pinnumbersettupcompl).Association("MmbSocGearInfos").Find(&mmbInfo)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "1. 회원정보조회", err.Error())
			return utility.DfltRspns("", err.Error())
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "1. 회원정보조회 mmbInfo", mmbInfo.MmbRegId, mmbInfo.Nick)
	*/

	// === 기 가입 회원인 경우
	// 2. 회원탈퇴 7일 체크 : 회원상태코드(MB00500007) -> 탈퇴 7일 이상 경과시 회원상태코드 ""(빈값) 처리
	// 3. 회원 정지, 휴면 안내 : 회원상태코드 MB00500006,MB00500008
	// 4. 회원 가입 진행 중 처리 : 회원상태코드 == MB00500002~4
	// 5. 회원가입상태메시지 설정
	// === 미가입
	// 2. 회원 미가입, 재 가입 시 처리 : 회원상태코드  == ""
	// 3. 회원등록ID, 회원번호 생성
	// 4. 회원 정보 저장(*회원등록ID, *회원상태코드 :  MB00500001, *회원번호, 한글성명, 생년월일, 성별코드, 이메일)
	// 5. 회원 소셜 연동 정보 저장(회원등록ID, 회원소셜인증코드 : MB00400001, 소셜연동키)
	// 6. 디바이스 정보 수정(세션토큰->UDID, 회원등록ID)
	// 7. 소셜인증세션토큰 생성
	// 8. 소셜인증세션토큰 저장
	// 9. 세션 토큰 삭제
	// 10. 응답(세션토큰(소셜인증세션토큰), 회원상태코드, 회원가입상태메시지)

	rslt := gin.H{
		bcncommon.CommonResultD: bmlmafiamem.ResSocCertInfo{
			SessTkn:      user.AccessToken,
			MmbStCd:      "",
			MmbNtryStMsg: "",
		},
	}

	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// SmsSelfCertfcInfo SMS 본인인증 정보 요청
func SmsSelfCertfcInfo(db *gorm.DB, reqNicknameSave bmlmafiamem.ReqSmsSelfCertfcInfo) gin.H {

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// SmsSelfCertfcResultConfirmation MEM-03-003 SMS 본인인증 결과 확인 요청
func SmsSelfCertfcResultConfirmation(db *gorm.DB, reqNicknameSave bmlmafiamem.ReqSmsSelfCertfcResultConfirmation) gin.H {

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// SaveConcernSphere MEM-04-001 관심분야 저장 요청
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

// NicknameSave MEM-04-002 닉네임 저장 요청
func NicknameSave(db *gorm.DB, reqNicknameSave bmlmafiamem.ReqNicknameSave) gin.H {
	err := db.Model(&dbmlmafiamem.MmbInfo{}).Where("mmb_reg_id", reqNicknameSave.MmbNo).Update("nick", reqNicknameSave.Nick).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", err.Error())
		return utility.DfltRspns("", err.Error())
	}

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", "OK"), rslt)
}

// PinNumberSave MEM-04-003 핀번호 저장 요청
func PinNumberSave(db *gorm.DB, reqPinNumberSave bmlmafiamem.ReqPinNumberSave) gin.H {
	err := db.Model(&dbmlmafiamem.MmbInfo{}).Where("mmb_reg_id", reqPinNumberSave.MmbNo).Update("nick", reqPinNumberSave.Pin_No).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", err.Error())
		return utility.DfltRspns("", err.Error())
	}

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// LoginSocialCertfc MEM-05-001 로그인 소셜 인증 요청
func LoginSocialCertfc(c *gin.Context, db *gorm.DB, reqNicknameSave bmlmafiamem.ReqLoginSocialCertfc) gin.H {

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// LoginPinNumberConfirmation MEM-05-002 로그인 핀번호 확인 요청
func LoginPinNumberConfirmation(db *gorm.DB, reqNicknameSave bmlmafiamem.ReqLoginPinNumberConfirmation) gin.H {

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// ---------------------------------------------------------
// service code sample
// ---------------------------------------------------------

// defaultServiceFormat 서비스 기본 포맷
func defaultServiceFormat(db *gorm.DB, reqNicknameSave bmlmafiamem.ReqNicknameSave) gin.H {

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// ---------------------------------------------------------
// service code sample
// ---------------------------------------------------------

// SocCert 약관 동의 관련 데이터베이스임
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

// validateState 인증상태값 유효성 확인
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

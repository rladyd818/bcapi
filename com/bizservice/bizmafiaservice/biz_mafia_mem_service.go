package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"errors"
	"fmt"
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
	// 소셜 인증 공급자별 로그인 구분 코드
	providerLoginDvCd = map[string]string{
		"kakao":  "MB00200001",
		"apple":  "MB00200002",
		"google": "MB00200003",
	}
	// 소셜 로그인 성공여부의 코드
	stLoginSocial = map[string]string{
		"Y": "MB00300001",
		"N": "MB00300002",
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

// 소셜 로그인 후 엑세스토큰 및 기타 유저정보 가져오기
func takeSocialToken(c *gin.Context, socCertReqInfo *bmlmafiamem.ReqSocCertInfo) (goth.User, error) {

	user := goth.User{}
	return user, nil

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
		return user, err
	}

	// goth.provider가져오기
	provider, err := goth.GetProvider(providerName)
	utility.PrintLog(bcncommon.SystemLogDebug, "***2 provider.name", provider.Name())
	if err != nil {
		return user, err
	}

	// 세션으로부터 이전에 저장된 공급자 정보값을 검색합니다. 지정된 키에 이전에 값이 저장되지 않은 경우 오류를 반환합니다.
	value, err := gothic.GetFromSession(providerName, req)
	utility.PrintLog(bcncommon.SystemLogDebug, "***3 GetFromSession value", value)
	if err != nil {
		return user, err
	}

	// state를 세션에 설정
	sess, err := provider.BeginAuth(socCertReqInfo.SocCertStateInfo)
	if err != nil {
		return user, err
	}

	// JSON 문자열을 세션으로 비정렬화
	sess, err = provider.UnmarshalSession(value)
	utility.PrintLog(bcncommon.SystemLogDebug, "***4 UnmarshalSession sess", sess)
	if err != nil {
		return user, err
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
		return user, err
	}

	// 세션에 정보 업데이트하기
	err = gothic.StoreInSession(providerName, sess.Marshal(), req, res)
	if err != nil {
		return user, err
	}

	// 사용자정보 받아오기
	user, err = provider.FetchUser(sess)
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

	if user.AccessToken == "" {
		return user, errors.New("take AccessToken failed")
	}

	if user.UserID == "" {
		return user, errors.New("take UserID failed")
	}

	if user.Email == "" {
		return user, errors.New("take Email failed")
	}

	return user, err
}

func selectMmbInfo() {

}

// SocialCertfc
// @Summary :
// @Description : 소셜 인증 요청(토큰 요청)
// @Param db *gorm.DB,
// @Return bool, string, string
// 인증 콜백 - 토큰받기
func SocialCertfc(c *gin.Context, db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiamem.ReqSocCertInfo) gin.H {
	// 소셜 인증 및 소셜 유저정보 가져오기
	user, err := takeSocialToken(c, reqSocCertInfo)
	user.Email = reqSocCertInfo.SocialUserEmail
	user.UserID = reqSocCertInfo.SocialUserID
	user.AccessToken = reqSocCertInfo.SocialAcsTkn
	user.Provider = reqSocCertInfo.SocialPrvd
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "take access token failed", err.Error())
		return utility.DfltRspns("", err.Error())
	}

	// ---------------------------------------------------------
	// 회원정보 등록
	// ---------------------------------------------------------
	// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
	// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
	// 1. 회원정보조회 - 소셜인증코드(엑세스토큰), 소셜연동키(소셜회원번호), 회원상태코드(MB00500005) 등
	mmbInfo := dbmlmafiamem.MmbInfo{}
	msgi := dbmlmafiamem.MmbSocGearInfo{}
	mmbDvic := dbmlmafiamem.MmbDvic{}
	memberStatusWithSocial := bmlmafiamem.MmbStWithSocial{}
	err = db.Model(&mmbInfo).
		Select(`mmb_soc_gear_info.mmb_soc_cert_cd AS MmbSocCertCd
						, mmb_soc_gear_info.soc_gear_ky AS SocGearKy
						, mmb_info.mmb_st_cd AS MmbStCd
						, mmb_info.wtddt AS WithdrawalDate
				`).
		// 소셜 로그인 후 회원번호가 없을 경우(애플 지원안함)가 있으므로 체크 필요하므로 조건에서 배제함
		// Where("mmb_soc_gear_info.soc_gear_ky=?"+user.UserID).
		// TODO 이메일 주소 정상적으로 받았는지 확인 필요
		Where("mmb_info.eml = ? and mmb_soc_gear_info.soc_gear_ky = ?", user.Email, user.UserID).
		Joins(fmt.Sprintf(`JOIN ` + msgi.TableName() +
			` ON mmb_soc_gear_info.mmb_reg_id = mmb_info.mmb_reg_id`)).
		Find(&memberStatusWithSocial).Error
	utility.PrintLog(bcncommon.SystemLogDebug, "회원가입 전 기존 회원여부 확인을 위한 맴버조회 후 회원상태코드", memberStatusWithSocial.MmbStCd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "mmbInfo select", err.Error())
		return utility.DfltRspns("", err.Error())
	}
	var rslt gin.H
	// 2. 회원탈퇴 7일 체크 : 회원상태코드(MB00500007) -> 탈퇴 7일 이상 경과시 회원상태코드 ""(빈값) 처리
	// 3. 회원 정지, 휴면 안내 : 회원상태코드 MB00500006,MB00500008
	// 4. 회원 가입 진행 중 처리 : 회원상태코드 == MB00500002~4
	switch memberStatusWithSocial.MmbStCd {
	case string(memberstatestop): //회원상태정지
		utility.PrintLog(bcncommon.SystemLogDebug, "회원상태 정지 : 회원소셜인증코드(엑세스토큰)", memberStatusWithSocial.MmbSocCertCd, "소셜연동키(소셜 회원번호)", memberStatusWithSocial.SocGearKy)
	case string(socialcertfccompl): //소셜인증완료 - SMS 본인인증을 진행하세요.
		utility.PrintLog(bcncommon.SystemLogDebug, "소셜인증완료 : 회원소셜인증코드(엑세스토큰)", memberStatusWithSocial.MmbSocCertCd, "소셜연동키(소셜 회원번호)", memberStatusWithSocial.SocGearKy)
	case string(smscertfccompl): //sms인증완료 - 관심 분야를 등록하세요.
		utility.PrintLog(bcncommon.SystemLogDebug, "sms인증완료 : 회원소셜인증코드(엑세스토큰)", memberStatusWithSocial.MmbSocCertCd, "소셜연동키(소셜 회원번호)", memberStatusWithSocial.SocGearKy)
	case string(concernsphereregcompl): //관심분야등록완료 - 닉네임을 입력하세요.
		utility.PrintLog(bcncommon.SystemLogDebug, "관심분야등록완료 : 회원소셜인증코드(엑세스토큰)", memberStatusWithSocial.MmbSocCertCd, "소셜연동키(소셜 회원번호)", memberStatusWithSocial.SocGearKy)
	case string(nicknameregcompl): //닉네임등록완료 - 핀번호를 입력하세요.
		utility.PrintLog(bcncommon.SystemLogDebug, "닉네임등록완료 : 회원소셜인증코드(엑세스토큰)", memberStatusWithSocial.MmbSocCertCd, "소셜연동키(소셜 회원번호)", memberStatusWithSocial.SocGearKy)
	case string(pinnumbersettupcompl): //핀번호설정완료(회원등록완료) - 등록된 회원입니다.
		utility.PrintLog(bcncommon.SystemLogDebug, "핀번호설정완료(회원등록완료)", memberStatusWithSocial.MmbSocCertCd, "소셜연동키(소셜 회원번호)", memberStatusWithSocial.SocGearKy)
	case string(memberstatewithddt): //회원상태탈퇴 - 탈퇴된 회원입니다 7일 이후 재가입 가능합니다
		utility.PrintLog(bcncommon.SystemLogDebug, "회원상태 탈퇴 : 회원소셜인증코드(엑세스토큰)", memberStatusWithSocial.MmbSocCertCd, "소셜연동키(소셜 회원번호)", memberStatusWithSocial.SocGearKy)
		// 탈퇴일로부터 7일을 더한 날짜
		targetDt := memberStatusWithSocial.WithdrawalDt.AddDate(0, 0, +7).Format("2000-01-01 01:01:01")
		// 현재
		nowDt := time.Now().Format("2000-01-01 01:01:01")
		if targetDt > nowDt {
			memberStatusWithSocial.MmbStCd = ""
		}
	case string(memberstateinatvt): //회원상태휴면 - 휴면 회원입니다 휴면 회원 해제 신청을 하십시요
		utility.PrintLog(bcncommon.SystemLogDebug, "회원상태 휴면 : 회원소셜인증코드(엑세스토큰)", memberStatusWithSocial.MmbSocCertCd, "소셜연동키(소셜 회원번호)", memberStatusWithSocial.SocGearKy)
		return utility.DfltRspns("", "회원 휴면 상태")
	}
	// 5. 회원가입상태메시지 설정
	comCdInfo := dbmlcommon.ComCdInfo{}
	if memberStatusWithSocial.MmbStCd != "" {
		// 5-1. 회원 상태코드가 없는 경우는 이미 등록된 회원임
		err := db.Model(&comCdInfo).Where("com_cd=?", memberStatusWithSocial.MmbStCd).Find(&comCdInfo).Error
		// 참조값에서 응답 메시지 가져오기
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "nothing common code ref value", memberStatusWithSocial.MmbStCd)
			return utility.DfltRspns("", err.Error())
		}
	} else {
		// 5-2. 회원 상태코드가 없는 경우(미가입, 탈퇴7일 이상) 회원 등록
		// 회원 미가입, 재 가입 시 처리 : 회원상태코드  == ""
		// 결과 상태코드는 소셜 인증 완료 상태임
		memberStatusWithSocial.MmbStCd = string(socialcertfccompl) // 소셜인증완료
		// 3. 회원등록ID, 회원번호 생성
		// 4. 회원 정보 저장(*회원등록ID, *회원상태코드 :  MB00500001, *회원번호, 한글성명, 생년월일, 성별코드, 이메일)
		mmbInfo = dbmlmafiamem.MmbInfo{}
		mmbInfo.MmbRegId = utility.MakeBizID("M", 5)

		// TODO 디버깅 코드 - 세션토큰에 맴버 등록 아이디가 없어서 임의로 넣음
		tokenInfo.TokenMmbRegID = mmbInfo.MmbRegId

		// TODO 회원등록아이디 규칙에 맞춰서 재작성 필요
		mmbInfo.MmbNo = utility.MakeBizID("MN", 4)
		mmbInfo.MmbStCd = memberStatusWithSocial.MmbStCd
		// TODO check correct email
		mmbInfo.Eml = user.Email
		mmbInfo.Ntrydt = time.Now()
		utility.PrintLog(bcncommon.SystemLogDebug, "회원등록아이디", mmbInfo.MmbRegId, "회원등록번호", mmbInfo.MmbNo)
		// DB 트랜잭션 시작
		tx := db.Begin()
		err = tx.Model(&mmbInfo).Select("mmb_reg_id", "mmb_st_cd", "mmb_no", "nick", "eml", "ntrydt").Create(&mmbInfo).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "create member info", err.Error())
			return utility.DfltRspns("", err.Error())
		}
		// 5. 회원 소셜 연동 정보 저장(회원등록ID, 회원소셜인증코드 : MB00400001, 소셜연동키)
		msgi.MmbRegId = mmbInfo.MmbRegId
		msgi.MmbSocCertCd = user.AccessToken
		msgi.SocGearKy = user.UserID
		msgi.Regdt = time.Now()
		msgi.Moddt = time.Now()
		err = tx.Model(&msgi).Create(&msgi).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "create member social gear", err.Error())
			return utility.DfltRspns("", err.Error())
		}
		// 6. 디바이스 정보 수정(세션토큰->UDID, 회원등록ID)
		mmbDvic = dbmlmafiamem.MmbDvic{}
		mmbDvic.MmbRegId = tokenInfo.TokenMmbRegID
		mmbDvic.Udid = tokenInfo.TokenUDID
		mmbDvic.Regdt = time.Now()
		//err = tx.Model(&mmbDvic).Where("mmb_reg_id = ?", msgi.MmbRegId).Update("udid", tokenInfo.TokenUDID).Error
		// TODO : 디바이스 정보는 세션토큰에서 생성되므로 업데이트 되어야 하지만, 현재 세션토큰에서 구현되지 않았기에 생성하는 것으로 대체함
		err = tx.Model(&mmbDvic).Create(&mmbDvic).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "error update Udid", err.Error())
			return utility.DfltRspns("", err.Error())
		}
		// 7. 소셜인증세션토큰(엑세스토큰) 저장(redis)
		rClient := utility.RedisInit()
		defer rClient.Close()
		err := rClient.SetKey(msgi.MmbRegId, user.AccessToken, 0)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "Error to set redis accessToken", err.Error())
			return utility.DfltRspns("", err.Error())
		}
		// 8. 세션 토큰 삭제(redis)
		// TODO 세션 토큰 삭제 함수 제공 요청해야 함.

		// 트랜잭션 COMMIT and 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", txErr.Error())
			tx.Rollback()
			return utility.DfltRspns("", txErr.Error())
		}
	}

	// 9. 응답(세션토큰(소셜인증세션토큰), 회원상태코드, 회원가입상태메시지)
	utility.PrintLog(bcncommon.SystemLogDebug, "mmbNtryStMsg", comCdInfo.RefnValue1)
	rslt = gin.H{
		bcncommon.CommonResultD: bmlmafiamem.ResLoginSocialCertfc{
			SessTkn:      memberStatusWithSocial.MmbSocCertCd,
			MmbStCd:      memberStatusWithSocial.MmbStCd,
			MmbNtryStMsg: comCdInfo.RefnValue1, // 회원상태메시지 - 반환할 값
		},
	}

	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// SmsSelfCertfcInfo SMS 본인인증 정보 요청
func SmsSelfCertfcInfo(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqNicknameSave *bmlmafiamem.ReqSmsSelfCertfcInfo) gin.H {

	// 1. 인증요청키 생성 : SHA512 HASH(소셜인증세션토큰->회원등록ID + 소셜인증세션토큰->소셜연동키)
	// 2. 인증요청키  저장

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// SmsSelfCertfcResultConfirmation MEM-03-003 SMS 본인인증 결과 확인 요청
func SmsSelfCertfcResultConfirmation(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqNicknameSave *bmlmafiamem.ReqSmsSelfCertfcResultConfirmation) gin.H {

	// 1. 회원상태 변경
	mmbInfo := dbmlmafiamem.MmbInfo{}
	// 회원의 이전 상태가 socialcertfccompl 소셜 인증이 완료 되었는지 확인
	err := db.Model(&mmbInfo).Where("mmb_reg_id = ?", tokenInfo.TokenMmbRegID).Find(&mmbInfo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select member info", err.Error())
		return utility.DfltRspns("", err.Error())
	}
	if mmbInfo.MmbStCd != string(socialcertfccompl) {
		utility.PrintLog(bcncommon.SystemLogDebug, "member status code", mmbInfo.MmbStCd)
		return utility.DfltRspns("", "이전 단계를 수행하지 않아 실행할 수 없음.")
	}

	tx := db.Begin()
	err = tx.Model(&mmbInfo).Update("mmb_st_cd = ?", smscertfccompl).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return utility.DfltRspns("", err.Error())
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

// SaveConcernSphere MEM-04-001 관심분야 저장 요청
func SaveConcernSphere(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqCncrnSphrSave *bmlmafiamem.ReqCncrnSphrSave) gin.H {

	mmbInfo := dbmlmafiamem.MmbInfo{}
	// 회원의 이전 상태가 socialcertfccompl 소셜 인증이 완료 되었는지 확인
	err := db.Model(&mmbInfo).Where("mmb_reg_id = ?", tokenInfo.TokenMmbRegID).Find(&mmbInfo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select member info", err.Error())
		return utility.DfltRspns("", err.Error())
	}
	if mmbInfo.MmbStCd != string(smscertfccompl) {
		utility.PrintLog(bcncommon.SystemLogDebug, "member status code", mmbInfo.MmbStCd)
		return utility.DfltRspns("", "이전 단계를 수행하지 않아 실행할 수 없음.")
	}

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
	err = tx.Where("mmb_reg_id", reqCncrnSphrSave.MmbNo).Delete(&dbmlmafiamem.MmbCncrnSphr{}).Error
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

	// 회원상태 변경
	mmbInfo = dbmlmafiamem.MmbInfo{}
	err = tx.Model(&mmbInfo).Update("mmb_st_cd = ?", concernsphereregcompl).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return utility.DfltRspns("", err.Error())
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
func NicknameSave(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqNicknameSave *bmlmafiamem.ReqNicknameSave) gin.H {

	mmbInfo := dbmlmafiamem.MmbInfo{}
	// 회원의 이전 상태가 socialcertfccompl 소셜 인증이 완료 되었는지 확인
	err := db.Model(&mmbInfo).Where("mmb_reg_id = ?", tokenInfo.TokenMmbRegID).Find(&mmbInfo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select member info", err.Error())
		return utility.DfltRspns("", err.Error())
	}
	if mmbInfo.MmbStCd != string(concernsphereregcompl) {
		utility.PrintLog(bcncommon.SystemLogDebug, "member status code", mmbInfo.MmbStCd)
		return utility.DfltRspns("", "이전 단계를 수행하지 않아 실행할 수 없음.")
	}

	tx := db.Begin()
	err = tx.Model(&dbmlmafiamem.MmbInfo{}).Where("mmb_reg_id", reqNicknameSave.MmbNo).Update("nick", reqNicknameSave.Nick).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", err.Error())
		return utility.DfltRspns("", err.Error())
	}

	// 회원상태 변경
	mmbInfo = dbmlmafiamem.MmbInfo{}
	err = tx.Model(&mmbInfo).Update("mmb_st_cd = ?", nicknameregcompl).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return utility.DfltRspns("", err.Error())
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", txErr.Error())
		tx.Rollback()
		return utility.DfltRspns("", txErr.Error())
	}

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", "OK"), rslt)
}

// PinNumberSave MEM-04-003 핀번호 저장 요청
func PinNumberSave(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqPinNumberSave *bmlmafiamem.ReqPinNumberSave) gin.H {

	mmbInfo := dbmlmafiamem.MmbInfo{}
	// 회원의 이전 상태가 socialcertfccompl 소셜 인증이 완료 되었는지 확인
	err := db.Model(&mmbInfo).Where("mmb_reg_id = ?", tokenInfo.TokenMmbRegID).Find(&mmbInfo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select member info", err.Error())
		return utility.DfltRspns("", err.Error())
	}
	if mmbInfo.MmbStCd != string(nicknameregcompl) {
		utility.PrintLog(bcncommon.SystemLogDebug, "member status code", mmbInfo.MmbStCd)
		return utility.DfltRspns("", "이전 단계를 수행하지 않아 실행할 수 없음.")
	}

	tx := db.Begin()
	// TODO : 핀번호 hash 변환
	err = tx.Model(&dbmlmafiamem.MmbInfo{}).Where("mmb_reg_id", reqPinNumberSave.MmbNo).Update("nick", reqPinNumberSave.Pin_No).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", err.Error())
		return utility.DfltRspns("", err.Error())
	}

	// 회원상태 변경
	mmbInfo = dbmlmafiamem.MmbInfo{}
	err = tx.Model(&mmbInfo).Update("mmb_st_cd = ?", pinnumbersettupcompl).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return utility.DfltRspns("", err.Error())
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

// LoginSocialCertfc MEM-05-001 로그인 소셜 인증 요청
func LoginSocialCertfc(c *gin.Context, db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqLoginSocialCertfc *bmlmafiamem.ReqLoginSocialCertfc) gin.H {
	var rslt gin.H = nil
	// 소셜로그인 성공여부
	lgnStCd := stLoginSocial["N"]
	tx := db.Begin()
	// 소셜 인증 및 소셜 유저정보 가져오기
	user, err := takeSocialToken(c, reqLoginSocialCertfc)
	user.Email = reqLoginSocialCertfc.SocialUserEmail
	user.UserID = reqLoginSocialCertfc.SocialUserID
	user.AccessToken = reqLoginSocialCertfc.SocialAcsTkn
	user.Provider = reqLoginSocialCertfc.SocialPrvd
	// 로그인 실패 이력을 기록하기 위해 에러시 그대로 진행
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "take access token failed", err.Error())
		//return utility.DfltRspns("", err.Error())
	} else {
		// 소셜로그인 성공
		lgnStCd = stLoginSocial["Y"]
		// 1. 회원정보조회
		mmbInfo := dbmlmafiamem.MmbInfo{}
		msgi := dbmlmafiamem.MmbSocGearInfo{}
		memberStatusWithSocial := bmlmafiamem.MmbStWithSocial{}
		err = db.Model(&mmbInfo).
			Select(`mmb_soc_gear_info.mmb_soc_cert_cd AS MmbSocCertCd
						, mmb_soc_gear_info.soc_gear_ky AS SocGearKy
						, mmb_info.mmb_st_cd AS MmbStCd
						, mmb_info.wtddt AS WithdrawalDate
				`).
			// 소셜 로그인 후 회원번호가 없을 경우(애플 지원안함)가 있으므로 체크 필요하므로 조건에서 배제함
			// Where("mmb_soc_gear_info.soc_gear_ky=?"+user.UserID).
			// TODO 이메일 주소 정상적으로 받았는지 확인 필요
			Where("mmb_info.eml = ? and mmb_soc_gear_info.soc_gear_ky = ?", user.Email, user.UserID).
			Joins(fmt.Sprintf(`JOIN ` + msgi.TableName() +
				` ON mmb_soc_gear_info.mmb_reg_id = mmb_info.mmb_reg_id`)).
			Find(&memberStatusWithSocial).Error
		utility.PrintLog(bcncommon.SystemLogDebug, "회원가입 전 기존 회원여부 확인을 위한 맴버조회 후 회원상태코드", memberStatusWithSocial.MmbStCd)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "mmbInfo select", err.Error())
			return utility.DfltRspns("", err.Error())
		}

		comCdInfo := dbmlcommon.ComCdInfo{}
		if memberStatusWithSocial.MmbStCd != "" {
			// 회원이 아닌 경우 회원 가입 안내 메시지 응답
			err := db.Model(&comCdInfo).Where("com_cd=?", memberStatusWithSocial.MmbStCd).Find(&comCdInfo).Error
			// 참조값에서 응답 메시지 가져오기
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "nothing common code ref value", memberStatusWithSocial.MmbStCd)
				return utility.DfltRspns("", err.Error())
			}
			utility.PrintLog(bcncommon.SystemLogDebug, "단계 안내 메시지", comCdInfo.RefnValue1)
		} else {
			// 회원인 경우
			// 1. 신규로 발급받은 엑세스토큰 저장
			err = tx.Model(&msgi).Where("mmb_reg_id = ?", tokenInfo.TokenMmbRegID).Update("mmb_soc_cert_cd", user.AccessToken).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "update mmb_soc_cert_cd(AccessToken)", err.Error())
				return utility.DfltRspns("", err.Error())
			}
			utility.PrintLog(bcncommon.SystemLogDebug, "login div code", providerLoginDvCd[user.Provider])
			// 2. 회원 디바이스 정보 갱신
			mmbDvic := dbmlmafiamem.MmbDvic{}
			//mmbDvic.MmbRegId = mmbRegId
			//mmbDvic.Udid = tokenInfo.TokenUDID
			err = tx.Model(&mmbDvic).Where("mmb_reg_id = ?", msgi.MmbRegId).Update("udid", tokenInfo.TokenUDID).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "error update Udid", err.Error())
				return utility.DfltRspns("", err.Error())
			}
			// 3. 소셜인증세션토큰(엑세스토큰) 저장(redis)
			rClient := utility.RedisInit()
			defer rClient.Close()
			err := rClient.SetKey(msgi.MmbRegId, user.AccessToken, 0)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "Error to set redis accessToken", err.Error())
				return utility.DfltRspns("", err.Error())
			}
			// 4. 세션 토큰 삭제(redis)
			// TODO 세션 토큰 삭제 함수 제공 요청해야 함.

			// 트랜잭션 COMMIT and 오류시 Rollback
			txErr := tx.Commit().Error
			if txErr != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "SaveConcernSphere Commit", txErr.Error())
				tx.Rollback()
				return utility.DfltRspns("", txErr.Error())
			}
		}
		rslt = gin.H{
			bcncommon.CommonResultD: bmlmafiamem.ResLoginSocialCertfc{
				SessTkn:      user.AccessToken,
				MmbStCd:      mmbInfo.MmbStCd,
				MmbNtryStMsg: comCdInfo.RefnValue1, // 회원상태메시지 - 반환할 값
			},
		}
	}

	// 로그인 이력 갱신 - 성공이든 실패든 모두 기록
	mmbLgnHist := dbmlmafiamem.MmbLgnHist{
		MmbRegId: tokenInfo.TokenMmbRegID,
		LgnDtm:   time.Now(),
		// 로그인 구분코드
		//LgnDvCd: providerLoginDvCd[user.Provider],
		MmbSocCertCd: user.AccessToken,
		// 소셜인증 성공 실패
		LgnStCd: lgnStCd,
		LgnIp:   "ip",
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "reg id =", tokenInfo.TokenMmbRegID, ", dv code = ", providerLoginDvCd[user.Provider], ", st cd = ", lgnStCd)
	err = tx.Model(&mmbLgnHist).Create(&mmbLgnHist).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "create login history failed", err.Error())
		return utility.DfltRspns("", err.Error())
	}
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// LoginPinNumberConfirmation MEM-05-002 로그인 핀번호 확인 요청
func LoginPinNumberConfirmation(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqNicknameSave *bmlmafiamem.ReqLoginPinNumberConfirmation) gin.H {

	mmbInfo := dbmlmafiamem.MmbInfo{}
	// 회원의 이전 상태가 socialcertfccompl 소셜 인증이 완료 되었는지 확인
	err := db.Model(&mmbInfo).Where("mmb_reg_id = ?", tokenInfo.TokenMmbRegID).Find(&mmbInfo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select member info", err.Error())
		return utility.DfltRspns("", err.Error())
	}
	if mmbInfo.MmbStCd != string(nicknameregcompl) {
		utility.PrintLog(bcncommon.SystemLogDebug, "member status code", mmbInfo.MmbStCd)
		return utility.DfltRspns("", "이전 단계를 수행하지 않아 실행할 수 없음.")
	}

	var rslt gin.H = nil
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// ---------------------------------------------------------
// service code sample
// ---------------------------------------------------------

// defaultServiceFormat 서비스 기본 포맷
func defaultServiceFormat(db *gorm.DB, reqNicknameSave *bmlmafiamem.ReqNicknameSave) gin.H {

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

// Package bizmafiaservice
//클라이언트 : 마피아 앱
//마피아 서버 : 마피아 API 서버
//공급자 : 카카오, 구글, 애플 등
//회원가입 프로세스
//1. [클라이언트 -> 마피아 서버] 클라이언트에서 소셜 로그인/가입 후 소셜 공급자에게 상태값(state)을 전달하고 인증코드(authentication)을 요청하여 인증코드를 발급받음
//2. [클라이언트 -> 마피아 서버] 클라이언트는 마피아 서버에 state, authenticate code를 전달하면서 인가(authorization)와 엑세스토큰(access token)을 요청함
//3. [마피아 서버] 소셜 공급사에 엑세스토큰을 요청하여 받은 후 마피아 회원가입 처리(회원 가입은 되었지만 회원상태가 가입완료가 아님에 주의)
//3-1. 앱세션토큰을 검사
//3-2. [마피아 서버 -> 소셜 인증서버] 상태값과 인증코드로 인가 및 엑세스토큰을 요청함. 소셜 인증서버는 엑세스토큰을 반환해 줌
//3-3. [마피아 서버 -> 소셜 인증서버] 엑세스 토큰으로 소셜 사용자 정보(닉네임, 이메일 등)를 획득
//3-4. 엑세스토큰으로 회원정보를 조회
//3-5. 회원상태코드에 따라 수행
//3-5-1. 회원탈퇴 : 7일 경과 유무 확인. 경과시 가입처리. 미경과시 상태메시지 반환
//3-5-2. 회원정지, 휴면 : 상태메시지 반환
//3-5-3. 기타 상태 메시지 반환
//3-6. 회원 등록절차
//3-6-1. [DB] 회원등록
//3-6-2. [DB] 회원소셜정보등록
//3-6-3. [DB] 디바이스정보등록 또는 수정
//3-6-4. [Redis] 기존 앱세션토큰 삭제
//3-6-5. [Redis] 앱세션토큰 저장
//3-6-6. 회원상태값 변경 - 소셜인증완료
//--------3-6-7. [DB] 회원로그인 이력 저장 -> 로그인이 아니기에 저장하면 안됨 핀번호가 저장되면 로그인이 완료되므로 그 때 이력을 저장
//3-6-8. 소셜 엑세스트큰 반환
//4. [클라이언트 -> 마피아 서버] SMS 본인인증 정보 요청 및 인증요청키 반환
//4-1. .....
//5. [클라이언트 -> 마피아 서버] SMS 본인인증
//5-1. 세션토큰 검사
//5-2. .....
//6. [클라이언트 -> 마피아 서버] 관심분야 등록
//6-1. 관심분야 저장 및 회원상태값 변경
//7. [클라이언트 -> 마피아 서버] 닉네임 저장
//7-1. 닉네임 저장 및 회원상태값 변경
//8. [클라이언트 -> 마피아 서버] 핀번호 저장 --> 회원가입 완료
//8-1. 핀번호 저장 및 회원상태값 "" 빈 값 처리
//8-2. [DB] 회원로그인 이력 저장
//회원로그인 프로세스
//1. [클라이언트 -> 마피아 서버] 클라이언트에서 소셜 로그인/가입 후 소셜 공급자에게 상태값(state)을 전달하고 인증코드(authentication)을 요청하여 인증코드를 발급받음
//2. [클라이언트 -> 마피아 서버] 클라이언트는 마피아 서버에 state, authenticate code를 전달하면서 인가(authorization)와 엑세스토큰(access token)을 요청함
//3. [마피아 서버] 소셜 공급사에 엑세스토큰을 요청하여 받은 후 마피아 회원 로그인 처리
//3-1. 앱세션토큰을 검사
//3-2. [마피아 서버 -> 소셜 인증서버] 상태값과 인증코드로 인가 및 엑세스토큰을 요청함. 소셜 인증서버는 엑세스토큰을 반환해 줌
//3-3. [마피아 서버 -> 소셜 인증서버] 엑세스 토큰으로 소셜 사용자 정보(닉네임, 이메일 등)를 획득
//3-4. 엑세스토큰으로 회원정보를 조회
//3-5. 회원상태코드에 따라 수행
//3-5-1. 회원탈퇴 : 7일 경과 유무 확인. 경과시 탈퇴 7일 경과 메시지 반환. 미경과시 탈퇴상태메시지 반환
//3-5-2. 회원정지, 휴면 : 상태메시지 반환
//3-5-3. 기타 상태 메시지 반환
//3-6. [DB] 로그인 이력 저장
//3-7. [DB] 디바이스정보 일치 여부확인 후 수정
//3-8. [Redis] 기존 앱세션토큰 삭제
//3-9. [Redis] 앱세션토큰 저장
//4. [마피아 서버 -> 클라이언트] 엑세스 토큰 반환
package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"crypto/sha512"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/gochain/gochain/v3/common/hexutil"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/apple"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/kakao"
	smapping "github.com/mashingan/smapping"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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
	// 회원상태코드 메시지
	stMsgMmb = map[string]string{
		"":           "비회원",
		"MB00500001": "소셜인증완료",
		"MB00500002": "sms인증완료",
		"MB00500003": "관심분야등록완료",
		"MB00500004": "닉네임등록완료",
		"MB00500005": "핀번호설정완료(회원등록완료)",
		"MB00500006": "회원상태정지",
		"MB00500007": "회원상태탈퇴",
		"MB00500008": "회원상태휴면",
	}
)

func init() {
	initAuthProviders() // 소셜 인증 관련 초기화
}

// initAuthProviders : 소셜 인증을 위한 초기화
// @Summary : goth 모듈에서 필요로 하는 설정
// @Description : 각 소셜 인증 공급자별 redirect url 및 인증에 필요한 키, 클라이언트 아이디 등을 초기화
// @Param
// @Return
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

// takeSocialToken : 소셜 로그인 후 엑세스토큰 및 기타 유저정보 가져오기
// @Summary : 소셜 유저정보를 가져오고 엑세스토큰을 반환
// @Description : 클라이언트로부터 받은 소셜 상태정보(소셜 인증코드 요청 때 전달했떤 status)와 인증코드로 소셜엑세스토큰을 요청하여 발급 받은 후 소셜엑세스토큰을 이용하여 유저정보를 가져옴
// @Param c *gin.Context, user *goth.User, pSocCertInfo *bmlmafiamem.SocialCertfcReq
// @Return error
func takeSocialToken(httpReqNRes *bmlmafiamem.HttpReqNRes, user *goth.User, pSocCertInfo *bmlmafiamem.SocialCertfcReq) (string, error) {

	// 임의로 소셜인증을 건너뛸 때
	if pSocCertInfo.SocialFake == "Y" {
		user.Email = pSocCertInfo.SocialUserEmail
		user.UserID = pSocCertInfo.SocialUserID
		user.AccessToken = pSocCertInfo.SocialAcsTkn
		user.Provider = pSocCertInfo.SocialPrvd
		return "", nil
	}

	// ---------------------------------------------------------
	// SNS 인증 후 유저정보 및 엑세스 토큰 가져오기. 통합 인증 패키지 사용 : https://github.com/markbates/goth
	// ---------------------------------------------------------
	var (
		q            url.Values
		params       url.Values
		provider     goth.Provider
		sess         goth.Session
		providerName string
		value        string
		err          error
		fetchUser    goth.User
	)

	utility.PrintLog(bcncommon.SystemLogDebug, "---------SocialCertfc", "provider", providersName[pSocCertInfo.MmbSocCertCd], "code", pSocCertInfo.SocCertCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "*** RawQuery", httpReqNRes.Req.URL.RawQuery)
	utility.PrintLog(bcncommon.SystemLogDebug, "*** Path", httpReqNRes.Req.URL.Path)

	q = httpReqNRes.Req.URL.Query()
	// 공통코드에서 조회한 소셜 공급자명을 provider에 저장
	q.Add("provider", providersName[pSocCertInfo.MmbSocCertCd])
	// 카카오로부터 받은 code(인증 코드)
	q.Add("code", pSocCertInfo.SocCertCd)
	// 카카오로부터 받은 state
	q.Add("state", pSocCertInfo.SocCertStateInfo)
	httpReqNRes.Req.URL.RawQuery = q.Encode()

	/*
		authUrl, err := gothic.GetAuthURL(httpReqNRes.Res, httpReqNRes.Req)
		utility.PrintLog(bcncommon.SystemLogDebug, "*** authUrl", authUrl)
		user, err := gothic.CompleteUserAuth(httpReqNRes.Res, httpReqNRes.Req)
		if err != nil {
			log.Println(httpReqNRes.Res, err)
			return utility.MakeHResultInfo("", err.Error())
		}
	*/

	// goth.provider를 가져오기 위해 공급자명을 추출
	providerName, err = gothic.GetProviderName(httpReqNRes.Req)
	utility.PrintLog(bcncommon.SystemLogDebug, "***1 providerName", providerName)
	if err != nil {
		return "", err
	}

	// goth.provider가져오기
	provider, err = goth.GetProvider(providerName)
	utility.PrintLog(bcncommon.SystemLogDebug, "***2 provider.name", provider.Name())
	if err != nil {
		return "", err
	}

	// 세션으로부터 이전에 저장된 공급자 정보값을 검색합니다. 지정된 키에 이전에 값이 저장되지 않은 경우 오류를 반환합니다.
	value, err = gothic.GetFromSession(providerName, httpReqNRes.Req)
	utility.PrintLog(bcncommon.SystemLogDebug, "***3 GetFromSession value", value)
	if err != nil {
		return "", err
	}

	// state를 세션에 설정
	sess, err = provider.BeginAuth(pSocCertInfo.SocCertStateInfo)
	if err != nil {
		return "", err
	}

	// JSON 문자열을 세션으로 비정렬화
	sess, err = provider.UnmarshalSession(value)
	utility.PrintLog(bcncommon.SystemLogDebug, "***4 UnmarshalSession sess", sess)
	if err != nil {
		return "", err
	}

	// 요청의 form 정보를 파라미터에 담기
	params = httpReqNRes.Req.URL.Query()
	if strings.EqualFold(params.Encode(), "") && httpReqNRes.Req.Method == "POST" {
		httpReqNRes.Req.ParseForm()
		params = httpReqNRes.Req.Form
	}

	// 신규 엑세스토큰을 발행
	_, err = sess.Authorize(provider, params)
	if err != nil {
		return "", err
	}

	// 세션에 정보 업데이트하기
	err = gothic.StoreInSession(providerName, sess.Marshal(), httpReqNRes.Req, httpReqNRes.Res)
	if err != nil {
		return "", err
	}

	// 사용자정보 받아오기
	fetchUser, err = provider.FetchUser(sess)
	utility.PrintLog(bcncommon.SystemLogDebug, "AUTH SocialCertfc", "provider : ", fetchUser.Provider,
		"\nuserID : ", fetchUser.UserID,
		"\nlocation : ", fetchUser.Location,
		"\nfirstname : ", fetchUser.FirstName,
		"\nlastname : ", fetchUser.LastName,
		"\nEmail : ", fetchUser.Email,
		"\nname : ", fetchUser.Name,
		"\nnickname : ", fetchUser.NickName,
		"\naccessToken : ", fetchUser.AccessToken,
		"\nexpiresAt : ", fetchUser.ExpiresAt,
		"\nidToken : ", fetchUser.IDToken,
		"\nrefreshToken : ", fetchUser.RefreshToken,
		"\nProvider : ", fetchUser.RawData)

	mapped := smapping.MapFields(&fetchUser)
	err = smapping.FillStruct(&user, mapped)
	if err != nil {
		return "", err
	}

	//user.Provider = fetchUser.Provider
	//user.UserID = fetchUser.UserID
	//user.Location = fetchUser.Location
	//user.FirstName = fetchUser.FirstName
	//user.LastName = fetchUser.LastName
	//user.Email = fetchUser.Email
	//user.Name = fetchUser.Name
	//user.NickName = fetchUser.NickName
	//user.AccessToken = fetchUser.AccessToken
	//user.ExpiresAt = fetchUser.ExpiresAt
	//user.IDToken = fetchUser.IDToken
	//user.RefreshToken = fetchUser.RefreshToken
	//user.RawData = fetchUser.RawData

	switch {
	case strings.EqualFold(user.AccessToken, ""):
		return utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("take AccessToken failed"))
	case strings.EqualFold(user.UserID, ""):
		return utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("take UserID failed"))
	case strings.EqualFold(user.Email, ""):
		return utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("take Email failed"))
	}

	return "", err
}

// getMmbStatusWithSocial MmbStWithSocial 정보 가져오기(소셜연동정보 및 회원상태정보)
// @Summary : 회원상태 및 소셜연동정보를 조회하고 bmlmafiamem.MmbStWithSocial{}로 반환
// @Description : 조회된 회원이 없을 수 있음. 회원가입에서는 조회가 안된 회원이면 회원등록을 진행하며, 로그인에서는 회원이 없으므로 오류를 발생시켜야 함.
// @Param db *gorm.DB, err error, user *goth.User, memberStatusWithSocial *bmlmafiamem.MmbStWithSocial
// @Return error
func getMmbStatusWithSocial(db *gorm.DB, err error, user *goth.User, memberStatusWithSocial *bmlmafiamem.MmbStWithSocial) error {
	mmbInfo := dbmlmafiamem.MmbInfo{}
	err = db.Model(&mmbInfo).
		Select(`mmb_info.mmb_reg_id AS mmb_reg_id
							, mmb_soc_gear_info.mmb_soc_cert_cd AS mmb_soc_cert_cd
							, mmb_soc_gear_info.soc_gear_ky AS soc_gear_ky
							, mmb_info.mmb_st_cd AS mmb_st_cd
							, mmb_info.wtddt AS withdrawal_dt
					`).
		// 소셜연동키 = 사용자 이메일 주소
		Where("mmb_soc_gear_info.soc_gear_ky=? and mmb_soc_gear_info.mmb_soc_cert_cd=?", user.Email, providerLoginDvCd[user.Provider]).
		Joins(`inner join mmb_soc_gear_info
			ON mmb_soc_gear_info.mmb_reg_id = mmb_info.mmb_reg_id`).
		Find(&memberStatusWithSocial).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : getMmbStatusWithSocial", err.Error())
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "user.AccessToken=%s, session's provider code=%s", user.AccessToken, providerLoginDvCd[user.Provider])
	utility.SprintfLog(bcncommon.SystemLogDebug, "회원가입 전 기존 회원여부 확인을 위한 맴버를 조회\n"+
		" MmbRegId(회원등록아이디)=%s\n MmbSocCertCd(회원소셜인증코드)=%s\n SocGearKy(소셜연동키)=%s\n MmbStCd(회원상태코드)=%s\n MmbNtryStMsg(회원상태메시지)=%s\n WithdrawalDt(회원탈퇴일)=%s",
		memberStatusWithSocial.MmbRegId,
		memberStatusWithSocial.MmbSocCertCd,
		memberStatusWithSocial.SocGearKy,
		memberStatusWithSocial.MmbStCd,
		memberStatusWithSocial.MmbNtryStMsg,
		memberStatusWithSocial.WithdrawalDt)

	return err
}

// getMmbInfoAndSocialGearInfo 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Summary :
// @Description : 회원등록아이디로 회원정보 및 소셜연동정보 조회
// @Param db *gorm.DB, err error, mmbRegId string, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return error
func getMmbInfoAndSocialGearInfo(db *gorm.DB, err error, mmbRegId string, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo) error {
	// 등록된 사용자 정보 조회
	err = db.Model(&mmbInfo).Where("mmb_reg_id = ?", mmbRegId).Find(&mmbInfo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select member info", err.Error())
	}
	// 등록된 사용자의 소셜연동정보 조회
	err = db.Model(&msgi).Where("mmb_reg_id = ?", mmbRegId).Find(&msgi).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select member info", err.Error())
	}
	return err
}

// getMmbInfoNSocial
// @Summary : 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Description : 회원탈퇴된 회원은 필터링하여 조회함.
// @Param db *gorm.DB, err error, mmbRegId string, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return error
func getMmbInfoNSocial(db *gorm.DB, email string, provider string, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo, mmbInfoNSocial *bmlmafiamem.MmbInfoNSocial) error {
	var err error
	err = db.Select(`mi.mmb_reg_id, mi.mmb_st_cd, mi.mmb_no, mi.nick, mi.st_msg, mi.korn_nm, mi.eng_nm, mi.birthdt, mi.gndr_cd, mi.eml, mi.cphone_cnty_no, mi.cphone_no, mi.ci, mi.pin_no
				, mi.mmb_grd_cd, mi.prof_nft_crd_reg_id, mi.act_info_rlse_yn, mi.sys_noti_notc_yn, mi.stk_notc_yn, mi.cart_coment_notc_yn, mi.ntrydt, mi.wtddt, mi.inactdt, mi.moddt, mi.modifr
				, mi.cart_noti_notc_yn, msgi.mmb_soc_cert_cd, msgi.regdt, msgi.soc_gear_ky, msgi.moddt`).
		Table(`(select * from mmb_info where eml = ?/*이메일*/) mi`, email).
		Joins(`left join (select * from mmb_soc_gear_info where soc_gear_ky = ?/*소셜연동키(이메일)*/ and mmb_soc_cert_cd = ?/*회원 소셜 인증 코드(공급자)*/) msgi
				on msgi.mmb_reg_id = mi.mmb_reg_id`, email, provider).
		Limit(1).Find(&mmbInfoNSocial).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select member info", err.Error())
		return err
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial > mmbInfoNSocial %+v", mmbInfoNSocial)

	mmbInfo.MmbRegId = mmbInfoNSocial.MmbRegId
	mmbInfo.MmbStCd = mmbInfoNSocial.MmbStCd
	mmbInfo.MmbNo = mmbInfoNSocial.MmbNo
	mmbInfo.Nick = mmbInfoNSocial.Nick
	mmbInfo.StMsg = mmbInfoNSocial.StMsg
	mmbInfo.KornNm = mmbInfoNSocial.KornNm
	mmbInfo.EngNm = mmbInfoNSocial.EngNm
	mmbInfo.Birthdt = mmbInfoNSocial.Birthdt
	mmbInfo.GndrCd = mmbInfoNSocial.GndrCd
	mmbInfo.Eml = mmbInfoNSocial.Eml
	mmbInfo.CphoneCntyNo = mmbInfoNSocial.CphoneCntyNo
	mmbInfo.CphoneNo = mmbInfoNSocial.CphoneNo
	mmbInfo.Ci = mmbInfoNSocial.Ci
	mmbInfo.PinNo = mmbInfoNSocial.PinNo
	mmbInfo.MmbGrdCd = mmbInfoNSocial.MmbGrdCd
	mmbInfo.ProfNftCrdRegId = mmbInfoNSocial.ProfNftCrdRegId
	mmbInfo.ActInfoRlseYn = mmbInfoNSocial.ActInfoRlseYn
	mmbInfo.SysNotiNotcYn = mmbInfoNSocial.SysNotiNotcYn
	mmbInfo.CartComentNotcYn = mmbInfoNSocial.CartComentNotcYn
	mmbInfo.Ntrydt = mmbInfoNSocial.Ntrydt
	mmbInfo.Wtddt = mmbInfoNSocial.Wtddt
	mmbInfo.Inactdt = mmbInfoNSocial.Inactdt
	mmbInfo.Moddt = mmbInfoNSocial.Moddt
	mmbInfo.Modifr = mmbInfoNSocial.Modifr
	mmbInfo.CartNotiNotcYn = mmbInfoNSocial.CartNotiNotcYn

	msgi.MmbRegId = mmbInfoNSocial.MmbRegId
	msgi.MmbSocCertCd = mmbInfoNSocial.MmbSocCertCd
	msgi.SocGearKy = mmbInfoNSocial.SocGearKy
	msgi.Regdt = mmbInfoNSocial.Regdt
	msgi.Moddt = mmbInfoNSocial.Moddt

	utility.SprintfLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial > mmbInfo %+v", mmbInfo)
	utility.SprintfLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial > msgi %+v", msgi)

	return err
}

// deleteAndMakeAppSessionToken 앱세션정보를 레디스에서 삭제 후 재등록
// @Summary :
// @Description : 앱세션토큰을 갱신하고 갱신한 앱세션토큰을 반환
// @Param c *gin.Context, db *gorm.DB, rClient *utility.RedisClient, err error, pTknType string, pTokenInfo bmlmafiacommon.WebAppTokenInfo, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return token string, error
func deleteAndMakeAppSessionToken(tokenString string, db *gorm.DB, rClient *utility.RedisClient, err error,
	pTknType string, pTokenInfo bmlmafiacommon.WebAppTokenInfo, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo) (string, error) {
	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	err = rClient.DelKey(tokenString)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error to delete redis appToken", err.Error())
	}

	newWebAppTokenInfo := bmlmafiacommon.WebAppTokenInfo{
		TokenType:         pTknType,                  // pTknType(토큰타입), --> Public(b) : 최초 접속,  Private(p) : 로그인, Security(s) : 보안 적용
		TokenCntnDvCd:     pTokenInfo.TokenCntnDvCd,  // pCntnDvCd(접속구분코드)
		TokenMmbSocCertCd: msgi.MmbSocCertCd,         // 소셜인증코드
		TokenMmbNo:        mmbInfo.MmbNo,             // pMmbNo(회원번호)
		TokenMmbRegID:     mmbInfo.MmbRegId,          // pMmbRegID(회원등록ID)
		TokenMmbStCd:      mmbInfo.MmbStCd,           // 회원상태코드
		TokenMmbCntnIP:    pTokenInfo.TokenMmbCntnIP, // pMmbCntnIP(회원접속IP)
		TokenUDID:         pTokenInfo.TokenUDID,      // pUDID(앱UDID)
		TokenTimeStamp:    pTokenInfo.TokenTimeStamp,
		TokenTimeGap:      pTokenInfo.TokenTimeGap,
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "newWebAppTokenInfo TokenType=%s TokenCntnDvCd=%s TokenMmbSocCertCd=%s TokenMmbSocCertCd=%s TokenMmbNo=%s TokenMmbRegID=%s TokenMmbStCd=%s TokenMmbCntnIP=%s TokenUDID=%s TokenTimeStamp=%s TokenTimeGap=%s",
		newWebAppTokenInfo.TokenType,
		newWebAppTokenInfo.TokenCntnDvCd,
		newWebAppTokenInfo.TokenMmbSocCertCd,
		newWebAppTokenInfo.TokenMmbNo,
		newWebAppTokenInfo.TokenMmbRegID,
		newWebAppTokenInfo.TokenMmbStCd,
		newWebAppTokenInfo.TokenMmbCntnIP,
		newWebAppTokenInfo.TokenUDID,
		newWebAppTokenInfo.TokenTimeStamp,
		newWebAppTokenInfo.TokenTimeGap,
	)

	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	token, encToken, resultVal, errCd, errMsg := utility.MakeToken(db,
		newWebAppTokenInfo.TokenType,
		newWebAppTokenInfo.TokenCntnDvCd,
		newWebAppTokenInfo.TokenMmbSocCertCd,
		newWebAppTokenInfo.TokenMmbNo,
		newWebAppTokenInfo.TokenMmbRegID,
		newWebAppTokenInfo.TokenMmbCntnIP,
		newWebAppTokenInfo.TokenUDID,
	)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

	// 토큰 저장
	if rClient == nil {
		rClient = utility.RedisInit()
	}
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:       token,
		RsaPrivateKey:   "",
		RsaPublicKey:    "",
		AppRsaPublicKey: "",
		SessionAesKey:   "",
	}
	err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1

	return encToken, err
}

// saveMmbLgnHist 회원가입/로그인시 로그인 히스토리 저장
// @Summary :
// @Description : 앱세션토큰을 갱신하고 갱신한 앱세션토큰을 반환
// @Param tx *gorm.DB, err error, pTokenInfo bmlmafiacommon.WebAppTokenInfo, srvrTime time.Time, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return error
func saveMmbLgnHist(tx *gorm.DB, err error, pTokenInfo bmlmafiacommon.WebAppTokenInfo, srvrTime time.Time, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo) (string, error) {
	var errCode string
	// 로그인 이력 갱신 - 성공이든 실패든 모두 기록
	mmbLgnHist := dbmlmafiamem.MmbLgnHist{
		MmbRegId:     mmbInfo.MmbRegId,
		LgnDtm:       srvrTime,
		MmbSocCertCd: msgi.MmbSocCertCd,
		LgnStCd:      stLoginSocial["Y"],
		LgnIp:        pTokenInfo.TokenMmbCntnIP,
	}
	sY, sM, sD := srvrTime.Date()
	nY, nM, nD := time.Now().Date()
	switch {
	case strings.EqualFold(mmbLgnHist.MmbRegId, ""):
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (회원등록아이디 누락)"))
		return errCode, err
	case strings.EqualFold(mmbLgnHist.MmbSocCertCd, ""):
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (소셜공급자 누락)"))
		return errCode, err
	case strings.EqualFold(mmbLgnHist.LgnStCd, ""):
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (로그인성공실패 누락)"))
		return errCode, err
	case strings.EqualFold(mmbLgnHist.LgnIp, ""):
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (IP 누락)"))
		return errCode, err
	case !(sY == nY && sM == nM && sD == nD && srvrTime.Hour() == time.Now().Hour()) || srvrTime.IsZero():
		utility.SprintfLog(bcncommon.SystemLogDebug, "srvrTime=%s time.Now()=%s", srvrTime, time.Now())
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (DB 시간과 API 서버시간의 년월일시가 불일치 - 분초는 다를 수 있음)"))
		return errCode, err
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "reg id = %s, st cd = %s", mmbLgnHist.MmbRegId, mmbLgnHist.LgnStCd)
	err = tx.Model(&mmbLgnHist).Create(&mmbLgnHist).Error
	return "", err
}

// CheckSignUpProcessStep 회원가입 단계 수행 중 회원정보를 조회하여 회원상태보다 이전 이전단계를 요청했을 때 예외처리
// @Summary :
// @Description : nowStep 기수행 조건임 - 이 단계를 완료해야지만 진행할 수 있으므로 이 단계가 아닌 경우 예외처리됨.
// @Param db *gorm.DB, mmbStCd string, conditionStep bcnmafiamem.Status, withdrawalDt time.Time
// @Return error
func CheckSignUpProcessStep(db *gorm.DB, mmbStCd string, conditionStep bcnmafiamem.Status, withdrawalDt time.Time) error {
	var err error = nil
	utility.PrintLog(bcncommon.SystemLogDebug, "CheckSignUpProcessStep", mmbStCd)
	switch mmbStCd {
	case string(bcnmafiamem.Memberstatestop): // 회원상태정지
		err = errors.New("회원이 정지 상태입니다. 관리자에게 문의 바랍니다.")
	case string(bcnmafiamem.Memberstatewithddt): // 회원상태탈퇴
		// 탈퇴 후 7일 경과되지 않은 회원의 경우에만 안내
		if !isAfterDate(db, withdrawalDt, 7) {
			err = errors.New("회원이 탈퇴 7일이 경과되지 않은 상태입니다. 탈퇴 7일 경과 후 회원가입을 진행해 주시기 바랍니다.")
		}
	case string(bcnmafiamem.Memberstateinatvt): // 회원상태휴면
		err = errors.New("회원이 휴면 상태입니다. 관리자에게 문의 바랍니다.")
	default:
		if !strings.EqualFold(mmbStCd, string(conditionStep)) {
			switch bcnmafiamem.Status(mmbStCd) {
			case bcnmafiamem.Nothing: // 비회원
				// 비회원이면 단계 확인 필요 없음
			case bcnmafiamem.Socialcertfccompl: // 소셜인증완료
				err = errors.New("회원가입이 완료되지 않았습니다. SMS본인인증을 진행하시기 바랍니다.")
			case bcnmafiamem.Smscertfccompl: // sms인증완료
				err = errors.New("회원가입이 완료되지 않았습니다. 관심분야등록을 진행하시기 바랍니다.")
			case bcnmafiamem.Concernsphereregcompl: // 관심분야등록완료
				err = errors.New("회원가입이 완료되지 않았습니다. 닉네임등록을 진행하시기 바랍니다.")
			case bcnmafiamem.Nicknameregcompl: // 닉네임등록완료
				err = errors.New("회원가입이 완료되지 않았습니다. 핀번호설정을 진행하시기 바랍니다.")
			case bcnmafiamem.Pinnumbersettupcompl: // 핀번호설정완료(회원등록완료)
			}
		}
	}
	return err
}

// checkSetpAndGetMmbInfoAndGetSocialGearInfo 회원정보와 소셜연동정보를 조회하여 가입 단계를 체크
// @Summary :
// @Description : 회원상태코드를 확인하여 프로세스에 맞는 단계가 맞는지 확인
// @Param db *gorm.DB, mmbStCd string, conditionStep bcnmafiamem.Status, withdrawalDt time.Time
// @Return error
func checkSetpAndGetMmbInfoAndGetSocialGearInfo(db *gorm.DB, err error, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo, conditionStep bcnmafiamem.Status) (string, error) {
	var errCode string
	// 회원정보와 소셜연동정보를 조회
	err = getMmbInfoAndSocialGearInfo(db, err, mmbInfo.MmbRegId, mmbInfo, msgi)
	if err != nil {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("회원 소셜 연동정보 조회에 실패하였습니다. 재로그인 해주시기 바랍니다."))
	}
	// 가입 단계를 체크
	err = CheckSignUpProcessStep(db, mmbInfo.MmbStCd, conditionStep, mmbInfo.Wtddt)
	if err != nil {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "",
			errors.New("checkSetpAndGetMmbInfoAndGetSocialGearInfo -> CheckSignUpProcessStep MmbStCd["+mmbInfo.MmbStCd+"], nowStep["+string(conditionStep)+"]"))
	}
	return errCode, err
}

// isAfterDate 현재 시간이 targetT 시간보다 rangeDt 날짜만큼 이후인지 확인
// @Summary :
// @Description :
// @Param db *gorm.DB, targetT time.Time, rangeDt int
// @Return bool
func isAfterDate(db *gorm.DB, targetT time.Time, rangeDt int) bool {
	var rtlBool bool = false

	destDt := targetT.AddDate(0, 0, +rangeDt)
	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	if srvrTime.After(destDt) {
		rtlBool = true
	}
	return rtlBool
}

// MembersTipList MEM-01-001 회원 약관 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB
// @Return bmlmafiamem.MembersTipListReply, bool, string, string
func MembersTipList(db *gorm.DB) (bmlmafiamem.MembersTipListReply, bool, string, string) {
	var (
		dbmlStplInfos       []dbmlmafiamem.StplInfo
		membersTips         []bmlmafiamem.MembersTip
		membersTipListReply bmlmafiamem.MembersTipListReply
		err                 error
	)

	// 약관 목록 조회
	err = db.Find(&dbmlStplInfos, &dbmlStplInfos).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "ERROR MembersTipList dbmlStplInfos", err.Error())
		return membersTipListReply, false, "", err.Error()
	}

	for _, val := range dbmlStplInfos {
		membersTips = append(membersTips, bmlmafiamem.MembersTip{
			StplNo:      val.StplNo,
			StplNm:      val.StplOffrCd,
			MdtyYn:      val.MdtyYn,
			StplOffrCd:  val.StplOffrCd,
			StplCtt:     val.StplCtt,
			StplFileUrl: val.StplFileLogicPath,
		})
	}
	membersTipListReply.StplList = membersTips
	utility.SprintfLog(bcncommon.SystemLogDebug, "MembersTipList > membersTipListReply %+v", membersTipListReply)

	return membersTipListReply, true, "", ""
}

// SocialCertfc MEM-02-001 소셜 인증 요청
// @Summary :
// @Description : 클라이언트로부터 받은 소셜키와 인증코드로 소셜측으로부터 엑세스토큰을 받은 후 소셜측으로부터 회원정보를 조회하여 그 정보들과 함께 마피아서비스에 회원을 등록하고 앱세션토큰을 발행하여 반환
// @Param c *gin.Context, db *gorm.DB, pSocCertInfo *bmlmafiamem.SocialCertfcReq
// @Return bmlmafiamem.SocialCertfcReply, bool, string, string
// 개발단계이므로 소셜 로그인을 생략하도록 아래 파라미터들을 요청 파라미터에 추가하여 테스트한다.
//"social_user_id": "1",
//"social_user_eml": "test3@gmail.com",
//"social_acs_tkn": "qwert12345",
//"social_prvd": "kakao"
//"social_fake": "Y"
func SocialCertfc(tokenString string, httpReqNRes *bmlmafiamem.HttpReqNRes, webAppTokenInfo bmlmafiacommon.WebAppTokenInfo,
	db *gorm.DB, pSocCertInfo *bmlmafiamem.SocialCertfcReq) (bmlmafiamem.SocialCertfcReply, bool, string, string) {
	var (
		err       error
		errCode   string
		sessTkn   string // 반환할 세션 토큰
		tokenType string
		user      goth.User // 소셜 인증 후 사용자 조회한 결과값
		srvrTime  time.Time
		tx        *gorm.DB
		nowTime   time.Time
		sY, nY    int        // 년
		sM, nM    time.Month // 월
		sD, nD    int        // 일

		socialCertfcReply bmlmafiamem.SocialCertfcReply
		mmbInfoNSocial    bmlmafiamem.MmbInfoNSocial

		comCdInfo dbmlcommon.ComCdInfo
		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		mmbDvic   dbmlmafiamem.MmbDvic

		rClient utility.RedisClient
	)

	// 토큰타입을 기본적으로 b토큰이지만, 등록된 회원이라면 p토큰이어야 함.
	tokenType = bcnmafiamem.TokenTypeB

	// -------------3-1. 앱세션토큰을 검사 - 컨트롤러에서 이미 수행함
	// -------------3-2. [마피아 서버 -> 소셜 인증서버] 상태값과 인증코드로 인가 및 엑세스토큰을 요청함. 소셜 인증서버는 엑세스토큰을 반환해 줌
	// -------------3-3. [마피아 서버 -> 소셜 인증서버] 엑세스 토큰으로 소셜 사용자 정보(닉네임, 이메일 등)를 획득
	errCode, err = takeSocialToken(httpReqNRes, &user, pSocCertInfo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "take access token failed", err.Error())
		return socialCertfcReply, false, errCode, err.Error()
	}

	// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
	// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
	// -------------3-4. 엑세스토큰으로 회원정보를 조회 - 소셜인증코드(엑세스토큰), 소셜연동키(소셜회원번호), 회원상태코드(MB00500005) 등
	err = getMmbInfoNSocial(db, user.Email, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SocialCertfc > mmbInfoNSocial select", err.Error())
		return socialCertfcReply, false, "", err.Error()
	}

	// 이미 회원인 경우
	if !strings.EqualFold(mmbInfo.MmbRegId, "") {
		// 회원 상태에 따른 에러 메시지
		err = CheckSignUpProcessStep(db, mmbInfo.MmbStCd, bcnmafiamem.Nothing, mmbInfo.Wtddt)
		if err != nil {
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
			utility.PrintLog(bcncommon.SystemLogDebug, "SocialCertfc > mmbInfo.MmbStCd", mmbInfo.MmbStCd)
			return socialCertfcReply, false, errCode, err.Error()
		}

		// 탈퇴 회원이 재가입할 수 있도록 하기 위해 임의로 회원의 가입상태코드를 초기화 함. 단, DB와 동기화 하지 않고, 새로 요청파라미터로 받은 값으로 신규 등록(insert)함.
		if strings.EqualFold(mmbInfo.MmbStCd, string(bcnmafiamem.Memberstatewithddt)) {
			if isAfterDate(db, mmbInfo.Wtddt, 7) {
				mmbInfo.MmbStCd = string(bcnmafiamem.Nothing)
			}
		}
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return socialCertfcReply, false, "", err.Error()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)
	utility.PrintLog(bcncommon.SystemLogDebug, "서버 시간", srvrTime)

	// 회원정보가 없거나 회원정보가 있지만, 탈퇴된지 7일 이상이면 신규생성(탈퇴 회원은 신규로 회원등록아이디를 재발급함.기존 회원등록아이디는 사용하지 않음)
	switch mmbInfo.MmbStCd {
	case string(bcnmafiamem.Nothing):

		mmbInfo.InitMmbInfo()
		// -------------3-6. 회원 등록절차
		// -------------3-6-1. [DB] 회원등록 - 회원 정보 저장(*회원등록ID, *회원상태코드 :  MB00500001, *회원번호, 한글성명, 생년월일, 성별코드, 이메일)
		// 회원정보
		mmbInfo.MmbRegId = utility.MakeBizID("M", 5)
		mmbInfo.MmbStCd = string(bcnmafiamem.Socialcertfccompl) // 소셜인증완료
		mmbInfo.MmbNo = utility.MakeBizNumber("M", 19)
		//mmbInfo.Nick = user.NickName
		mmbInfo.Nick = pSocCertInfo.SocialUserID

		// -------------3-5-3. 기타 상태 메시지 반환
		err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).Find(&comCdInfo).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Nothing common code ref value", mmbInfo.MmbStCd)
			return socialCertfcReply, false, "", err.Error()
		}

		mmbInfo.StMsg = comCdInfo.ComCdNm
		mmbInfo.KornNm = user.Name
		mmbInfo.Eml = user.Email
		mmbInfo.MmbGrdCd = string(bcnmafiamem.MmbGrdCommon) // TODO 이게 안되고 있음..
		mmbInfo.Ntrydt = srvrTime

		nowTime = time.Now()
		sY, sM, sD = mmbInfo.Ntrydt.Date()
		nY, nM, nD = nowTime.Date()
		switch {
		case strings.EqualFold(mmbInfo.MmbRegId, ""):
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (회원등록아이디 누락)"))
			return socialCertfcReply, false, errCode, err.Error()
		case strings.EqualFold(mmbInfo.MmbNo, ""):
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (회원번호 누락)"))
			return socialCertfcReply, false, errCode, err.Error()
		case !(sY == nY && sM == nM && sD == nD && mmbInfo.Ntrydt.Hour() == nowTime.Hour()) || mmbInfo.Ntrydt.IsZero():
			utility.SprintfLog(bcncommon.SystemLogDebug, "srvrTime=%s time.Now()=%s", mmbInfo.Ntrydt, nowTime)
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (DB 시간과 API 서버시간의 년월일시가 불일치 - 분초는 다를 수 있음)"))
			return socialCertfcReply, false, errCode, err.Error()
		}
		err = tx.Model(&mmbInfo).Select("mmb_reg_id", "mmb_st_cd", "mmb_no", "nick", "eml", "ntrydt").Create(&mmbInfo).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "create member info", err.Error())
			return socialCertfcReply, false, errCode, err.Error()
		}

		// -------------3-6-2. [DB] 회원소셜정보등록 - 회원 소셜 연동 정보 저장(회원등록ID, 회원소셜인증코드 : MB00400001, 소셜연동키)
		// 회원소셜연동정보
		msgi.MmbRegId = mmbInfo.MmbRegId
		msgi.MmbSocCertCd = providerLoginDvCd[user.Provider]
		// 소셜연동키 = 사용자 이메일 주소
		msgi.SocGearKy = user.Email
		msgi.Regdt = srvrTime

		switch {
		case strings.EqualFold(msgi.MmbRegId, ""):
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (회원등록아이디 누락)"))
			return socialCertfcReply, false, errCode, err.Error()
		case strings.EqualFold(msgi.MmbSocCertCd, ""):
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (소셜공급자 누락)"))
			return socialCertfcReply, false, errCode, err.Error()
		case strings.EqualFold(msgi.SocGearKy, ""):
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (소셜 엑세스코드 누락)"))
			return socialCertfcReply, false, errCode, err.Error()
		case !(sY == nY && sM == nM && sD == nD && srvrTime.Hour() == time.Now().Hour()) || srvrTime.IsZero():
			utility.SprintfLog(bcncommon.SystemLogDebug, "srvrTime=%s time.Now()=%s", srvrTime, time.Now())
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (DB 시간과 API 서버시간의 년월일시가 불일치 - 분초는 다를 수 있음)"))
			return socialCertfcReply, false, errCode, err.Error()
		}
		err = tx.Model(&msgi).Create(&msgi).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "create member social gear", err.Error())
			return socialCertfcReply, false, errCode, err.Error()
		}

		// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
		// 회원 디바이스 정보
		mmbDvic.MmbRegId = mmbInfo.MmbRegId
		mmbDvic.Udid = webAppTokenInfo.TokenUDID
		mmbDvic.Regdt = srvrTime

		switch {
		case strings.EqualFold(mmbDvic.MmbRegId, ""):
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (회원등록아이디 누락)"))
			return socialCertfcReply, false, errCode, err.Error()
		case strings.EqualFold(mmbDvic.Udid, ""):
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (UDID 누락)"))
			return socialCertfcReply, false, errCode, err.Error()
		case !(sY == nY && sM == nM && sD == nD && srvrTime.Hour() == time.Now().Hour()) || srvrTime.IsZero():
			utility.SprintfLog(bcncommon.SystemLogDebug, "srvrTime=%s time.Now()=%s", srvrTime, time.Now())
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (DB 시간과 API 서버시간의 년월일시가 불일치 - 분초는 다를 수 있음)"))
			return socialCertfcReply, false, errCode, err.Error()
		}
		// 디바이스 정보 조회 후 없을 시 생성
		err = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "mmb_reg_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"udid"}),
		}).Create(&mmbDvic).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "error update Udid", err.Error())
			return socialCertfcReply, false, "", err.Error()
		}
	case string(bcnmafiamem.Pinnumbersettupcompl), string(bcnmafiamem.Memberstatestop), string(bcnmafiamem.Memberstatewithddt), string(bcnmafiamem.Memberstateinatvt):
		// 등록된 회원은 p토큰
		tokenType = bcnmafiamem.TokenTypeP
	}

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, err = deleteAndMakeAppSessionToken(tokenString, db, &rClient, err, tokenType, webAppTokenInfo, &mmbInfo, &msgi)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error to set redis appToken", err.Error())
		return socialCertfcReply, false, "", err.Error()
	}

	// -------------3-5-3. 기타 상태 메시지 반환
	err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).Find(&comCdInfo).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Nothing common code ref value", mmbInfo.MmbStCd)
		return socialCertfcReply, false, "", err.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		return socialCertfcReply, false, "", txErr.Error()
	}

	// -------------3-6-6. 소셜 엑세스트큰 반환 - 응답(세션토큰(소셜인증세션토큰), 회원상태코드, 회원가입상태메시지)
	utility.PrintLog(bcncommon.SystemLogDebug, "mmbNtryStMsg", comCdInfo.RefnValue1)

	socialCertfcReply = bmlmafiamem.SocialCertfcReply{
		SessTkn:      sessTkn,
		MmbStCd:      mmbInfo.MmbStCd,
		MmbNtryStMsg: comCdInfo.RefnValue1, // 회원상태메시지 - 반환할 값
	}
	return socialCertfcReply, true, "", ""
}

// SmsSelfCertfcInfo SMS 본인인증 정보 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pSmsSelfCertfcInfoReq *bmlmafiamem.SmsSelfCertfcInfoReq
// @Return bmlmafiamem.SmsSelfCertfcInfoReply, bool, string, string
func SmsSelfCertfcInfo(webAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pSmsSelfCertfcInfoReq *bmlmafiamem.SmsSelfCertfcInfoReq) (bmlmafiamem.SmsSelfCertfcInfoReply, bool, string, string) {

	var (
		err           error
		authReqKeyStr string

		smsSelfCertfcInfoReply bmlmafiamem.SmsSelfCertfcInfoReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
	)

	if strings.EqualFold(webAppTokenInfo.TokenMmbRegID, "") {
		utility.PrintLog(bcncommon.SystemLogInfo, "AddMmbInfoForContext - 토큰이 유효하지 않습니다. 앱세션토큰에 회원등록아이디가 없음. 소셜인증 필요", mmbInfo.MmbRegId)
		return smsSelfCertfcInfoReply, false, "", "로그인 후 사용해 주시기 바랍니다."
	}

	// 회원 정보 및 소셜연동정보 조회
	err = getMmbInfoAndSocialGearInfo(db, err, webAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi)
	if err != nil {
		utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("SmsSelfCertfcInfo > getMmbInfoAndSocialGearInfo"))
		return smsSelfCertfcInfoReply, false, "", err.Error()
	}

	// 1. 인증요청키 생성 : SHA512 HASH(소셜인증세션토큰->회원등록ID + 소셜인증세션토큰->소셜연동키)
	authReqKeyStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, msgi.SocGearKy)

	// 2. 인증요청키  저장
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()
	err = rClient.SetKey("smsCertfcReqKey", authReqKeyStr, 0)
	if err != nil {
		utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("SmsSelfCertfcInfo > redis set smsCertfcReqKey"))
		return smsSelfCertfcInfoReply, false, "", err.Error()
	}

	smsSelfCertfcInfoReply = bmlmafiamem.SmsSelfCertfcInfoReply{
		SmsCertfcRequestKey: authReqKeyStr,
	}
	return smsSelfCertfcInfoReply, true, "", ""
}

// SmsSelfCertfcResultConfirmation MEM-03-003 SMS 본인인증 결과 확인 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pNicknameSave *bmlmafiamem.SmsSelfCertfcResultConfirmationReq
// @Return bmlmafiamem.SmsSelfCertfcResultConfirmationReply, bool, string, string
func SmsSelfCertfcResultConfirmation(tokenString string, webAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pNicknameSave *bmlmafiamem.SmsSelfCertfcResultConfirmationReq) (bmlmafiamem.SmsSelfCertfcResultConfirmationReply, bool, string, string) {

	var (
		err             error
		errCode         string
		smsCertfcReqKey string
		sessTkn         string
		tx              *gorm.DB

		smsSelfCertfcResultConfirmationReply bmlmafiamem.SmsSelfCertfcResultConfirmationReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
	)

	if strings.EqualFold(webAppTokenInfo.TokenMmbRegID, "") {
		utility.PrintLog(bcncommon.SystemLogInfo, "AddMmbInfoForContext - 토큰이 유효하지 않습니다. 앱세션토큰에 회원등록아이디가 없음. 소셜인증 필요", mmbInfo.MmbRegId)
		return smsSelfCertfcResultConfirmationReply, false, "", "로그인 후 사용해 주시기 바랍니다."
	}

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	mmbInfo.MmbRegId = webAppTokenInfo.TokenMmbRegID
	errCode, err = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, &mmbInfo, &msgi, bcnmafiamem.Socialcertfccompl)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error SmsSelfCertfcResultConfirmation checkSetpAndGetMmbInfoAndGetSocialGearInfo : ", err.Error())
		return smsSelfCertfcResultConfirmationReply, false, errCode, err.Error()
	}

	// 1. 인증요청키 생성 : SHA512 HASH(소셜인증세션토큰->회원등록ID + 소셜인증세션토큰->소셜연동키)
	//authReqKey := sha512.Sum512([]byte(mmbInfo.MmbRegId + msgi.SocGearKy))
	//authReqKeyStr := hexutil.Encode(authReqKey[:])[2:]

	// 인증요청기 조회
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()
	err = rClient.GetKey("smsCertfcReqKey", &smsCertfcReqKey)

	// TODO : SMS 본인인증 API 이용하여 본인인증 후 CI 획득
	// TODO : CI hash 생성

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return smsSelfCertfcResultConfirmationReply, false, "", err.Error()
	}

	// TODO : 회원정보(성명, 생년월일, 성별, 이메일, 휴대폰번호, CI, 회원상태코드) 업데이트
	err = tx.Model(&mmbInfo).Update("mmb_st_cd", bcnmafiamem.Smscertfccompl).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return smsSelfCertfcResultConfirmationReply, false, "", err.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return smsSelfCertfcResultConfirmationReply, false, "", txErr.Error()
	}

	// -------------[Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------[Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, err = deleteAndMakeAppSessionToken(tokenString, db, &rClient, err, bcnmafiamem.TokenTypeB, webAppTokenInfo, &mmbInfo, &msgi)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error to set redis appToken", err.Error())
		tx.Rollback()
		return smsSelfCertfcResultConfirmationReply, false, "", err.Error()
	}

	smsSelfCertfcResultConfirmationReply = bmlmafiamem.SmsSelfCertfcResultConfirmationReply{
		SessTkn: sessTkn,
	}
	return smsSelfCertfcResultConfirmationReply, true, "", ""
}

// CncrnSphrSave MEM-04-001 관심분야 저장 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pCncrnSphrSave *bmlmafiamem.CncrnSphrSaveReq
// @Return bmlmafiamem.CncrnSphrSaveReply, bool, string, string
func CncrnSphrSave(webAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pCncrnSphrSave *bmlmafiamem.CncrnSphrSaveReq) (bmlmafiamem.CncrnSphrSaveReply, bool, string, string) {

	var (
		err      error
		errCode  string
		tx       *gorm.DB
		srvrTime time.Time

		cncrnSphrSaveReply bmlmafiamem.CncrnSphrSaveReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		mcs     dbmlmafiamem.MmbCncrnSphr
	)

	if strings.EqualFold(webAppTokenInfo.TokenMmbRegID, "") {
		utility.PrintLog(bcncommon.SystemLogInfo, "AddMmbInfoForContext - 토큰이 유효하지 않습니다. 앱세션토큰에 회원등록아이디가 없음. 소셜인증 필요", mmbInfo.MmbRegId)
		return cncrnSphrSaveReply, false, "", "로그인 후 사용해 주시기 바랍니다."
	}

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	mmbInfo.MmbRegId = webAppTokenInfo.TokenMmbRegID
	errCode, err = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, &mmbInfo, &msgi, bcnmafiamem.Smscertfccompl)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error CncrnSphrSave checkSetpAndGetMmbInfoAndGetSocialGearInfo : ", err.Error())
		return cncrnSphrSaveReply, false, errCode, err.Error()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return cncrnSphrSaveReply, false, "", err.Error()
	}

	tx.Model(&mcs)

	// 대상회원의 관심분야공통코드를 모두 삭제
	err = tx.Where("mmb_reg_id", mmbInfo.MmbRegId).Delete(&mcs).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : Delete MmbCncrnSphr", err.Error())
		return cncrnSphrSaveReply, false, "", "Delete all concern sphere of member Failed!"
	}
	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	// 대상회원의 관심분야공통코드목록을 모두를 다시 생성
	for _, v := range pCncrnSphrSave.CncrnSphrCds {
		if err = tx.Create(dbmlmafiamem.MmbCncrnSphr{
			MmbRegId:    mmbInfo.MmbRegId,
			CncrnSphrCd: v.CncrnSphrCd,
			Regdt:       srvrTime,
		}).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : Create MmbCncrnSphr", err.Error())
			return cncrnSphrSaveReply, false, "", err.Error()
		}
	}

	// 회원상태 변경
	err = tx.Model(&mmbInfo).Update("mmb_st_cd", bcnmafiamem.Concernsphereregcompl).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return cncrnSphrSaveReply, false, "", err.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return cncrnSphrSaveReply, false, "", err.Error()
	}

	return cncrnSphrSaveReply, true, "", ""
}

// NicknameSave MEM-04-002 닉네임 저장 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pNicknameSave *bmlmafiamem.NicknameSaveReq
// @Return bmlmafiamem.NicknameSaveReply, bool, string, string
func NicknameSave(webAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pNicknameSave *bmlmafiamem.NicknameSaveReq) (bmlmafiamem.NicknameSaveReply, bool, string, string) {

	var (
		err     error
		errCode string
		tx      *gorm.DB

		nicknameSaveReply bmlmafiamem.NicknameSaveReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	if strings.EqualFold(webAppTokenInfo.TokenMmbRegID, "") {
		utility.PrintLog(bcncommon.SystemLogInfo, "AddMmbInfoForContext - 토큰이 유효하지 않습니다. 앱세션토큰에 회원등록아이디가 없음. 소셜인증 필요", mmbInfo.MmbRegId)
		return nicknameSaveReply, false, "", "로그인 후 사용해 주시기 바랍니다."
	}

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	mmbInfo.MmbRegId = webAppTokenInfo.TokenMmbRegID
	errCode, err = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, &mmbInfo, &msgi, bcnmafiamem.Concernsphereregcompl)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error NicknameSave checkSetpAndGetMmbInfoAndGetSocialGearInfo : ", err.Error())
		return nicknameSaveReply, false, errCode, err.Error()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return nicknameSaveReply, false, "", err.Error()
	}

	err = tx.Model(&mmbInfo).Update("nick", pNicknameSave.Nick).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", err.Error())
		return nicknameSaveReply, false, "", err.Error()
	}

	// 회원상태 변경
	err = tx.Model(&mmbInfo).Update("mmb_st_cd", bcnmafiamem.Nicknameregcompl).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return nicknameSaveReply, false, "", err.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return nicknameSaveReply, false, "", txErr.Error()
	}

	return nicknameSaveReply, true, "", ""
}

// PinNumberSave MEM-04-003 핀번호 저장 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pPinNumberSave *bmlmafiamem.PinNumberSaveReq
// @Return bmlmafiamem.PinNumberSaveReply, bool, string, string
func PinNumberSave(tokenString string, webAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pPinNumberSave *bmlmafiamem.PinNumberSaveReq) (bmlmafiamem.PinNumberSaveReply, bool, string, string) {

	var (
		err        error
		errCode    string
		sessTkn    string
		pinHash    [64]byte
		pinHashStr string
		srvrTime   time.Time
		tx         *gorm.DB

		pinNumberSaveReply bmlmafiamem.PinNumberSaveReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
	)

	if strings.EqualFold(webAppTokenInfo.TokenMmbRegID, "") {
		utility.PrintLog(bcncommon.SystemLogInfo, "AddMmbInfoForContext - 토큰이 유효하지 않습니다. 앱세션토큰에 회원등록아이디가 없음. 소셜인증 필요", mmbInfo.MmbRegId)
		return pinNumberSaveReply, false, "", "로그인 후 사용해 주시기 바랍니다."
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 핀번호 일치 여부 확인
	if pPinNumberSave.Pin_No != pPinNumberSave.CnfmPin_No {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error PinNumberSave not equals pin number : ", pPinNumberSave.Pin_No, pPinNumberSave.CnfmPin_No)
		return pinNumberSaveReply, false, "", "핀번호가 일치하지 않습니다."
	}

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	mmbInfo.MmbRegId = webAppTokenInfo.TokenMmbRegID
	errCode, err = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, &mmbInfo, &msgi, bcnmafiamem.Nicknameregcompl)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error PinNumberSave checkSetpAndGetMmbInfoAndGetSocialGearInfo : ", err.Error())
		return pinNumberSaveReply, false, errCode, err.Error()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return pinNumberSaveReply, false, "", err.Error()
	}

	// -------------2. 핀번호 해시 변환
	// 핀번호 Hash : SHA512 HASH( SMS본인인증세션토큰->회원등록ID + SMS본인인증세션토큰->핀번호)
	pinHash = sha512.Sum512([]byte(mmbInfo.MmbRegId + strconv.FormatInt(pPinNumberSave.Pin_No, 10)))
	pinHashStr = hexutil.Encode(pinHash[:])[2:]
	// -------------3. 핀번호 저장
	err = tx.Model(&mmbInfo).Update("pin_no", pinHashStr).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", err.Error())
		return pinNumberSaveReply, false, "", err.Error()
	}

	// -------------4. 회원상태 변경 저장
	err = tx.Model(&mmbInfo).Update("mmb_st_cd", bcnmafiamem.Pinnumbersettupcompl).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return pinNumberSaveReply, false, "", err.Error()
	}

	// -------------5. 로그인 이력 저장
	errCode, err = saveMmbLgnHist(tx, err, webAppTokenInfo, srvrTime, &mmbInfo, &msgi)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "create login history failed", err.Error())
		return pinNumberSaveReply, false, errCode, err.Error()
	}

	// -------------6. 앱세션토큰 삭제
	// -------------6-1. 앱세션토큰 갱신 및 저장
	sessTkn, err = deleteAndMakeAppSessionToken(tokenString, db, &rClient, err, bcnmafiamem.TokenTypeP, webAppTokenInfo, &mmbInfo, &msgi)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error to set redis appToken", err.Error())
		tx.Rollback()
		return pinNumberSaveReply, false, "", err.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return pinNumberSaveReply, false, "", txErr.Error()
	}

	pinNumberSaveReply = bmlmafiamem.PinNumberSaveReply{
		SessTkn: sessTkn,
		MmbNo:   mmbInfo.MmbNo,
	}
	return pinNumberSaveReply, true, "", ""
}

// LoginSocialCertfc MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginSocialCertfc *bmlmafiamem.LoginSocialCertfcReq
// @Return bmlmafiamem.LoginSocialCertfcReply, bool, string, string
func LoginSocialCertfc(httpReqNRes *bmlmafiamem.HttpReqNRes, webAppTokenInfo bmlmafiacommon.WebAppTokenInfo, tokenString string, db *gorm.DB,
	pLoginSocialCertfc *bmlmafiamem.LoginSocialCertfcReq) (bmlmafiamem.LoginSocialCertfcReply, bool, string, string) {
	var (
		err       error
		errCode   string
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		user     goth.User // 소셜 인증 후 사용자 조회한 결과값
		tx       *gorm.DB
		srvrTime time.Time

		memberStatusWithSocial bmlmafiamem.MmbStWithSocial
		loginSocialCertfcReply bmlmafiamem.LoginSocialCertfcReply

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo

		rClient utility.RedisClient
	)

	// 토큰타입을 기본적으로 b토큰이지만, 등록된 회원이라면 p토큰이어야 함.
	tokenType = bcnmafiamem.TokenTypeB

	// -------------3-1. 앱세션토큰을 검사 - 컨트롤러에서 이미 수행함
	// -------------3-2. [마피아 서버 -> 소셜 인증서버] 상태값과 인증코드로 인가 및 엑세스토큰을 요청함. 소셜 인증서버는 엑세스토큰을 반환해 줌
	// -------------3-3. [마피아 서버 -> 소셜 인증서버] 엑세스 토큰으로 소셜 사용자 정보(닉네임, 이메일 등)를 획득
	errCode, err = takeSocialToken(httpReqNRes, &user, pLoginSocialCertfc)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "take access token failed", err.Error())
		return loginSocialCertfcReply, false, errCode, err.Error()
	}
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()
	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	utility.PrintLog(bcncommon.SystemLogDebug, "서버 시간", srvrTime)

	// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
	// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
	// -------------3-4. 엑세스토큰으로 회원정보를 조회 - 소셜인증코드(엑세스토큰), 소셜연동키(소셜회원번호), 회원상태코드(MB00500005) 등
	err = getMmbStatusWithSocial(db, err, &user, &memberStatusWithSocial)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "mmbInfo select", err.Error())
		return loginSocialCertfcReply, false, "", err.Error()
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "LoginSocialCertfc memberStatusWithSocial.MmbRegId", memberStatusWithSocial.MmbRegId)

	// 회원인 경우
	if !strings.EqualFold(memberStatusWithSocial.MmbRegId, "") {

		// DB 트랜잭션 시작
		tx = db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
			}
		}()

		if err = tx.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
			return loginSocialCertfcReply, false, "", err.Error()
		}

		// 등록된 사용자 정보, 소셜연동정보 조회
		err = getMmbInfoAndSocialGearInfo(db, err, memberStatusWithSocial.MmbRegId, &mmbInfo, &msgi)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : getMmbInfoAndSocialGearInfo", err.Error())
		}
		webAppTokenInfo.TokenMmbRegID = memberStatusWithSocial.MmbRegId

		// -------------3-5. 회원상태코드에 따라 수행
		utility.SprintfLog(bcncommon.SystemLogDebug, stMsgMmb[memberStatusWithSocial.MmbStCd]+" 회원소셜인증코드(공급자) = %s, 소셜연동키(엑세스코드) = %s",
			memberStatusWithSocial.MmbSocCertCd, memberStatusWithSocial.SocGearKy)

		// 탈퇴회원의 경우 탈퇴 7일 경과 후 정상 회원으로 복구 처리 후 후처리 필요
		if memberStatusWithSocial.MmbStCd == string(bcnmafiamem.Memberstatewithddt) {
			var nowDt, destDt time.Time
			// -------------3-5-1. 회원탈퇴 : 7일 경과 유무 확인. 경과시 가입처리. 미경과시 상태메시지 반환
			// 탈퇴일로부터 7일을 더한 날짜
			destDt, err = time.Parse(time.RFC3339, memberStatusWithSocial.WithdrawalDt.AddDate(0, 0, +7).Format("2000-01-01 01:01:01"))
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "time.Parse destDt", err.Error())
				return loginSocialCertfcReply, false, "", err.Error()
			}
			// 현재
			nowDt, err = time.Parse(time.RFC3339, srvrTime.Format("2000-01-01 01:01:01"))
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "time.Parse nowDt", err.Error())
				return loginSocialCertfcReply, false, "", err.Error()
			}
			if nowDt.After(destDt) {
				// 7일 경과이므로 회원 등록 프로세스가 진행될 수 있도록 상태값을 변경
				memberStatusWithSocial.MmbStCd = string(bcnmafiamem.Nothing)
			}
		}

		// -------------3-6. [DB] 로그인 이력 저장
		switch memberStatusWithSocial.MmbStCd {
		case string(bcnmafiamem.Nothing):
			utility.SprintfLog(bcncommon.SystemLogDebug, "회원등록아이디 = %s, 회원등록번호 = %s", mmbInfo.MmbRegId, mmbInfo.MmbNo)
			errCode, err = saveMmbLgnHist(tx, err, webAppTokenInfo, srvrTime, &mmbInfo, &msgi)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "create login history failed", err.Error())
				return loginSocialCertfcReply, false, "", err.Error()
			}
		case string(bcnmafiamem.Pinnumbersettupcompl), string(bcnmafiamem.Memberstatestop), string(bcnmafiamem.Memberstateinatvt), string(bcnmafiamem.Memberstatewithddt):
			// 등록된 회원은 p토큰
			tokenType = bcnmafiamem.TokenTypeP
		default:
		}

		// 상태코드 메시지
		err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).Find(&comCdInfo).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "Nothing common code ref value", mmbInfo.MmbStCd)
			return loginSocialCertfcReply, false, "", err.Error()
		}
		// -------------3-8. [Redis] 기존 앱세션토큰 삭제
		// -------------3-9. [Redis] 앱세션토큰 저장
		sessTkn, err = deleteAndMakeAppSessionToken(tokenString, db, &rClient, err, tokenType, webAppTokenInfo, &mmbInfo, &msgi)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "Error to set redis appToken", err.Error())
			tx.Rollback()
			return loginSocialCertfcReply, false, "", err.Error()
		}

		// 트랜잭션 COMMIT and 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
			tx.Rollback()
			return loginSocialCertfcReply, false, "", txErr.Error()
		}

		// -------------4. 앱세션트큰 반환 - 응답(앱세션토큰, 회원상태코드, 회원가입상태메시지)
		utility.PrintLog(bcncommon.SystemLogDebug, "mmbNtryStMsg", comCdInfo.RefnValue1)
		loginSocialCertfcReply = bmlmafiamem.LoginSocialCertfcReply{
			SessTkn:      sessTkn,
			MmbStCd:      mmbInfo.MmbStCd,
			MmbNtryStMsg: comCdInfo.RefnValue1, // 회원상태메시지 - 반환할 값
		}
	} else {
		return loginSocialCertfcReply, false, "", "회원이 아닙니다. 가입 후 이용해 주시기 바랍니다."
	}

	return loginSocialCertfcReply, true, "", ""
}

// LoginPinNumberConfirmation MEM-05-002 로그인 핀번호 확인 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LoginPinNumberConfirmationReq
// @Return bmlmafiamem.LoginPinNumberConfirmationReply, bool, string, string
func LoginPinNumberConfirmation(tokenString string, webAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pLoginPinNumberConfirmationReq *bmlmafiamem.LoginPinNumberConfirmationReq) (bmlmafiamem.LoginPinNumberConfirmationReply, bool, string, string) {
	var (
		err        error
		sessTkn    string // 반환할 세션 토큰
		pinHashStr string

		tx *gorm.DB

		loginPinNumberConfirmationReply bmlmafiamem.LoginPinNumberConfirmationReply

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo

		rClient utility.RedisClient
	)

	if strings.EqualFold(webAppTokenInfo.TokenMmbRegID, "") {
		utility.PrintLog(bcncommon.SystemLogInfo, "AddMmbInfoForContext - 토큰이 유효하지 않습니다. 앱세션토큰에 회원등록아이디가 없음. 소셜인증 필요", mmbInfo.MmbRegId)
		return loginPinNumberConfirmationReply, false, "", "로그인 후 사용해 주시기 바랍니다."
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 회원 정보 및 소셜연동정보 조회
	mmbInfo.MmbRegId = webAppTokenInfo.TokenMmbRegID
	err = getMmbInfoAndSocialGearInfo(db, err, webAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi)
	if err != nil {
		utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("SmsSelfCertfcInfo > getMmbInfoAndSocialGearInfo"))
		return loginPinNumberConfirmationReply, false, "", err.Error()
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return loginPinNumberConfirmationReply, false, "", err.Error()
	}

	// -------------2. 핀번호 해시 변환
	// 핀번호 Hash : SHA512 HASH( SMS본인인증세션토큰->회원등록ID + SMS본인인증세션토큰->핀번호)
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, strconv.FormatInt(pLoginPinNumberConfirmationReq.Pin_No, 10))

	if mmbInfo.PinNo != pinHashStr {
		utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("mmbInfo.PinNo["+mmbInfo.PinNo+"] pinHashStr["+pinHashStr+"]"))
		return loginPinNumberConfirmationReply, false, "", err.Error()
	}

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	sessTkn, err = deleteAndMakeAppSessionToken(tokenString, db, &rClient, err, bcnmafiamem.TokenTypeP, webAppTokenInfo, &mmbInfo, &msgi)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error to set redis appToken", err.Error())
		tx.Rollback()
		return loginPinNumberConfirmationReply, false, "", err.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return loginPinNumberConfirmationReply, false, "", err.Error()
	}

	// 상태코드 메시지
	err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).Find(&comCdInfo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Nothing common code ref value", mmbInfo.MmbStCd)
		return loginPinNumberConfirmationReply, false, "", err.Error()
	}

	loginPinNumberConfirmationReply = bmlmafiamem.LoginPinNumberConfirmationReply{
		SessTkn:      sessTkn,
		MmbStCd:      mmbInfo.MmbStCd,
		MmbNtryStMsg: comCdInfo.RefnValue1, // 회원상태메시지 - 반환할 값
	}
	return loginPinNumberConfirmationReply, true, "", ""
}

// SocialLogout 소셜 로그아웃
// @Summary :
// @Description : 플랫폼 로그아웃/탈퇴시 소셜도 함께 로그아웃
// @Param c *gin.Context
// @Return error
func SocialLogout(pHttp bmlmafiamem.HttpReqNRes) error {
	var (
		err error
	)

	err = gothic.Logout(pHttp.Res, pHttp.Req)
	// Temporary Redirect 처리
	pHttp.Res.Header().Set("Location", "/")
	pHttp.Res.WriteHeader(http.StatusTemporaryRedirect)
	return err
}

// validateState 인증상태값 유효성 확인
// @Summary : 인증코드발급시의 인증상태값과 엑세스토큰 발급시의 인증상태값이 동일한지의 여부를 확인
// @Description : 디버깅/테스트용도로 남겨둠
// @Param c *gin.Context, sess goth.Session
// @Return error
func validateState(c *gin.Context, sess goth.Session) error {
	var (
		req           *http.Request
		rawAuthURL    string
		authURL       *url.URL
		reqState      string
		originalState string
		err           error
	)

	req = c.Request
	rawAuthURL, err = sess.GetAuthURL()
	if err != nil {
		return err
	}

	authURL, err = url.Parse(rawAuthURL)
	if err != nil {
		return err
	}

	reqState = gothic.GetState(req)

	originalState = authURL.Query().Get("state")

	utility.PrintLog(bcncommon.SystemLogDebug, "originalState", originalState)
	utility.PrintLog(bcncommon.SystemLogDebug, "reqState", reqState)

	if !(strings.EqualFold(originalState, "") && strings.EqualFold(originalState, reqState)) {
		return errors.New("state token mismatch")
	}
	return nil
}

// DelMbrReq : member hard delete
// @Summary : 회원삭제시 DB delete
// @Description :
// @Param db *gorm.DB, pDelMbrInfoReq *bmlmafiamem.DelMbrInfoReq
// @Return gin.H
func DelMbrReq(db *gorm.DB, pDelMbrInfoReq *bmlmafiamem.DelMbrInfoReq) (dbmlmafiamem.MmbInfo, bool, string, string) {
	var (
		err      error
		errCode  string
		mmbInfos []dbmlmafiamem.MmbInfo
		mmbInfo  dbmlmafiamem.MmbInfo
		msgi     dbmlmafiamem.MmbSocGearInfo
		mmbDvic  dbmlmafiamem.MmbDvic
		rClient  utility.RedisClient
	)
	// redis client
	rClient = *utility.RedisInit()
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
		return mmbInfo, false, "", err.Error()
	}

	tx1 := tx.Model(&mmbInfo)
	switch {
	case !strings.EqualFold(pDelMbrInfoReq.MmbRegID, "") && strings.EqualFold(pDelMbrInfoReq.SocialUserEmail, "") && strings.EqualFold(pDelMbrInfoReq.SocialPrvd, ""):
		// 조건1 회원등록아이디로만 삭제
		tx1 = tx1.Where("mmb_info.mmb_reg_id=?", pDelMbrInfoReq.MmbRegID)
	case !strings.EqualFold(pDelMbrInfoReq.MmbRegID, "") && !strings.EqualFold(pDelMbrInfoReq.SocialUserEmail, "") && !strings.EqualFold(pDelMbrInfoReq.SocialPrvd, ""):
		// 조건2 회원등록아이디, 이메일, 소셜공급자로 삭제
		tx1 = tx1.Joins(`inner join mmb_soc_gear_info ON mmb_soc_gear_info.mmb_reg_id = mmb_info.mmb_reg_id`)
		tx1 = tx1.Where("mmb_info.mmb_reg_id=? and mmb_info.eml=? and mmb_soc_gear_info.mmb_soc_cert_cd=?", pDelMbrInfoReq.MmbRegID, pDelMbrInfoReq.SocialUserEmail, providerLoginDvCd[pDelMbrInfoReq.SocialPrvd])
	case strings.EqualFold(pDelMbrInfoReq.MmbRegID, "") && !strings.EqualFold(pDelMbrInfoReq.SocialUserEmail, "") && strings.EqualFold(pDelMbrInfoReq.SocialPrvd, ""):
		// 조건3 이메일로만 삭제
		tx1 = tx1.Where("mmb_info.eml=?", pDelMbrInfoReq.SocialUserEmail)
	case strings.EqualFold(pDelMbrInfoReq.MmbRegID, "") && !strings.EqualFold(pDelMbrInfoReq.SocialUserEmail, "") && !strings.EqualFold(pDelMbrInfoReq.SocialPrvd, ""):
		// 조건4 이메일, 소셜공급자로만 삭제
		tx1 = tx1.Joins(`inner join mmb_soc_gear_info ON mmb_soc_gear_info.mmb_reg_id = mmb_info.mmb_reg_id`)
		tx1 = tx1.Where("mmb_info.eml=? and mmb_soc_gear_info.mmb_soc_cert_cd=?", pDelMbrInfoReq.SocialUserEmail, providerLoginDvCd[pDelMbrInfoReq.SocialPrvd])
	default:
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("삭제조건 불충분으로 오류 발생"))
		return mmbInfo, false, errCode, err.Error()
	}
	err = tx1.Find(&mmbInfos).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "[]mmbInfo select", err.Error())
		return mmbInfo, false, "", err.Error()
	}
	// 반복하며 삭제
	for _, mmbInfo = range mmbInfos {
		// 디바이스정보 삭제
		if !strings.EqualFold(mmbInfo.MmbRegId, "") {
			err = tx.Model(&mmbDvic).Where("mmb_reg_id=?", mmbInfo.MmbRegId).Delete(&mmbDvic).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbDvic failed", err.Error())
				return mmbInfo, false, "", err.Error()
			}
			// 소셜연동정보 삭제
			err = tx.Model(&msgi).Where("mmb_reg_id=?", mmbInfo.MmbRegId).Delete(&msgi).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "delete msgi failed", err.Error())
				return mmbInfo, false, "", err.Error()
			}
			// 회원정보 삭제
			err = tx.Model(&mmbInfo).Where("mmb_reg_id=?", mmbInfo.MmbRegId).Delete(&mmbInfo).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbInfo failed", err.Error())
				return mmbInfo, false, "", err.Error()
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
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return mmbInfo, false, "", txErr.Error()
	}

	return mmbInfo, false, "", err.Error()
}

package utility

import (
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"errors"
	"fmt"
	"github.com/go-redis/redis"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
)

// 토큰타입
const (
	TokenTypeB = "b" // 인가 전 서비스 이용을 위한 인증용 토큰임. 회원 정보는 없어야 하는 API 에서만 사용됨.
	TokenTypeP = "p" // 서비스 이용을 위한 API 사용 인가된 토큰
	TokenTypeS = "s" // 핀토큰
	TokenTypeC = "c" // 핀세션토큰
	TokenTypeT = "t" // p토큰 발급 전까지 회원가입 또는 로그인 절차 중간에 사용되는 토큰
)

var (
	// 관리자 세션시간 관련
	SessionExpireTimeDuration time.Duration = time.Hour // 관리자 세션 만료시간 단위
)

// SessionExpireTime 세션 만료시간 - 앱 30일, 그 외 1시간
var SessionExpireTimeMap = map[bcnmafiamem.CntnDv]int64{
	bcnmafiamem.CntnDvApp:    30 * bcncommon.SessionExpireHoursPerDay,
	bcnmafiamem.CntnDvWeb:    1,
	bcnmafiamem.CntnDvMblWeb: 1,
}

// getSessionExpireTime 세션만료시간 가져오기 - 접속구분코드가 문제가 있는 경우 기본값 bcncommon.SessionExpireHoursPerDay(24)로 설정됨
func getSessionExpireTime(pCntnDvCd bcnmafiamem.CntnDv, pSessionExpireTime map[bcnmafiamem.CntnDv]int64) (t int64) {
	var ok bool
	t = bcncommon.SessionExpireHoursPerDay
	t, ok = pSessionExpireTime[pCntnDvCd]
	// 키가 없다면 기본값 1일로 설정
	if !ok {
		t = bcncommon.SessionExpireHoursPerDay
	}
	return t
}

// MakePinTkn 핀토큰 생성
func MakePinTkn(db *gorm.DB, pPinTkn bmlmafiacommon.MakePinTknParam, encNew *ErrNCode) (reply bmlmafiacommon.MakePinTknRtn) {
	var (
		pinTknSrc  string
		err        error
		pinTknInfo bmlmafiacommon.PinTknInfo
		mmbInfo    dbmlmafiamem.MmbInfo
	)

	mmbInfo.MmbNo = pPinTkn.MmbNo
	mmbInfo.MmbRegId = pPinTkn.MmbRegId

	// 회원등록아이디가 없으면 테이블 조회
	if len(mmbInfo.MmbRegId) < 1 && len(mmbInfo.MmbNo) > 0 {
		db = db.Find(&mmbInfo, mmbInfo)
		err = db.Error
		if err != nil {
			encNew.SetTag("MakePinTkn --> Find(&mmbInfo, mmbInfo)").
				SetErrCode(bcncommon.E000100024, bcncommon.E000100024Caus, bcncommon.E000100024Msg).
				SetErr(err).Log()
			return
		}
		if db.RowsAffected < 1 {
			encNew.SetTag("MakePinTkn --> Find(&mmbInfo, mmbInfo)").
				SetErrCode(bcncommon.E000100025, bcncommon.E000100025Caus, bcncommon.E000100025Msg).
				Log()
			return
		}
	} else if len(mmbInfo.MmbRegId) < 1 && len(mmbInfo.MmbNo) < 1 {
		// 모두 없다면 요청정보 오류
		encNew.SetTag("MakePinTkn --> Find(&mmbInfo, mmbInfo)").
			SetErrCode(bcncommon.E000100026, bcncommon.E000100026Caus, bcncommon.E000100026Msg).
			Log()
		return
	} else {
		// mmbInfo.MmbRegId 유효하므로 진행
	}

	pinTknInfo.MmbRegId = mmbInfo.MmbRegId
	pinTknInfo.SessTkn = pPinTkn.SessTkn
	pinTknInfo.TimeStamp = GetCurDBTime(db, bcncommon.TimeFormatMili)

	// 핀토큰 정보 생성
	pinTknSrc = strings.Join([]string{
		pinTknInfo.MmbRegId,
		pinTknInfo.SessTkn,
		pinTknInfo.TimeStamp,
	}, bcncommon.SessionInfoDvStr)
	pinTknSrc = fmt.Sprintf("%s%s%s%s%s", pinTknInfo.MmbRegId, bcncommon.SessionInfoDvStr, pinTknInfo.SessTkn, bcncommon.SessionInfoDvStr, pinTknInfo.TimeStamp)

	// 암호화 하여 반한
	reply.PinTkn = TokenTypeS + Ase256cbcEnc(pinTknSrc, bcnmafiacommon.AesKey)
	reply.MmbInfo = mmbInfo

	// 토큰 저장
	rClient := RedisInit()

	err = rClient.SetKey(reply.PinTkn, &pinTknInfo, 0)
	if err != nil {
		encNew.SetTag("MakePinTkn --> SetKey(reply.PinTkn, &pinTknInfo, 0)").
			SetErrCode(bcncommon.E000100030, bcncommon.E000100030Caus, bcncommon.E000100030Msg).
			SetErr(err).
			Logs(mmbInfo.MmbStCd)
		return
	}

	return
}

// ParsePinTkn 복호화된 토큰을 핀토큰 구조체로 파싱
func ParsePinTkn(pPinTkn string, encNew *ErrNCode) (pinTknInfo bmlmafiacommon.PinTknInfo) {
	var parts []string

	parts = strings.Split(pPinTkn, bcncommon.SessionInfoDvStr)
	if len(parts) != 3 {
		encNew.SetTag("MakePinTkn --> Find(&mmbInfo, mmbInfo)").
			SetErrCode(bcncommon.E000100029, bcncommon.E000100029Caus, bcncommon.E000100029Msg).
			Log()
		return
	}

	pinTknInfo.MmbRegId = parts[0]
	pinTknInfo.SessTkn = parts[1]
	pinTknInfo.TimeStamp = parts[2]

	return
}

// GetPTknFromPinTknAtRedis 핀토큰으로 레디스에서 핀토큰정보를 조회하여 p토큰과 p토큰정보 가져오기
func GetPTknFromPinTknAtRedis(pPinTkn string, rClient *RedisClient, encNew *ErrNCode) (
	sessTkn string, sessTknDecryptInfo bmlmafiacommon.WebAppTokenInfo) {
	var (
		aesDecVal, aesErr string
		err               error
		pinTknInfo        bmlmafiacommon.PinTknInfo
		success           bool
		errCd, errMsg     string
	)

	// 핀토큰가져오기
	err = rClient.GetKey(pPinTkn, &pinTknInfo)
	if err != nil {
		encNew.SetTag("LgnPinNoPinTknCnfm --> GetKey(pRequest.PinTkn, &pinTknInfo)").
			SetErrCode(bcncommon.E000100001, "핀토큰가져오기 실패", bcncommon.E000100001Msg).
			SetErr(err).
			Logs(pPinTkn)
		return
	}

	sessTkn = pinTknInfo.SessTkn

	// 핀토큰 복호화
	if len(sessTkn) < 1 {
		encNew.SetTag("LgnPinNoPinTknCnfm --> len(pinTknInfo.SessTkn) < 1").
			SetErrCode(bcncommon.E000100001, "핀토큰가져왔지만 토큰 문제", bcncommon.E000100001Msg).
			Logs(pPinTkn)
		return
	}

	aesDecVal, aesErr = Ase256cbcDec(sessTkn[1:], bcnmafiacommon.AesKey)
	if strings.Compare(aesErr, "err") == 0 {
		encNew.SetTag("LgnPinNoPinTknCnfm --> IsSame(aesErr, err)").
			SetErrCode(bcncommon.E000100013, "핀토큰 복호화 오류", bcncommon.E000100013Msg).
			Logs(pPinTkn)
		return
	}

	// 복호화된 토큰을 핀토큰 구조체로
	sessTknDecryptInfo, success, errCd, errMsg = TokenInfoSplit(aesDecVal)
	if !success {
		encNew.SetTag("LgnPinNoPinTknCnfm --> IsSame(aesErr, err)").
			SetErrCode(errCd, "세션토큰 복호화 오류", errMsg).
			Logs(aesDecVal)
		return
	}

	// p토큰 추출
	sessTkn = pinTknInfo.SessTkn

	return
}

// MakePinCertSessTkn 핀세션토큰 생성
func MakePinCertSessTkn(db *gorm.DB, pPinCertSessTkn bmlmafiacommon.MakePinCertSessTknParam, encNew *ErrNCode) (reply bmlmafiacommon.MakePinCertSessTknRtn) {
	var (
		pinCertSessTknSrc  string
		err                error
		pinCertSessTknInfo bmlmafiacommon.PinCertSessTknInfo
		mmbInfo            dbmlmafiamem.MmbInfo
	)

	mmbInfo.MmbNo = pPinCertSessTkn.MmbNo
	mmbInfo.MmbRegId = pPinCertSessTkn.MmbRegId

	// 회원등록아이디가 없으면 테이블 조회
	if len(mmbInfo.MmbRegId) < 1 && len(mmbInfo.MmbNo) > 0 {
		db = db.Find(&mmbInfo, mmbInfo)
		err = db.Error
		if err != nil {
			encNew.SetTag("MakePinTkn --> Find(&mmbInfo, mmbInfo)").
				SetErrCode(bcncommon.E000100024, bcncommon.E000100024Caus, bcncommon.E000100024Msg).
				SetErr(err).Log()
			return
		}
		if db.RowsAffected < 1 {
			encNew.SetTag("MakePinTkn --> Find(&mmbInfo, mmbInfo)").
				SetErrCode(bcncommon.E000100025, bcncommon.E000100025Caus, bcncommon.E000100025Msg).
				Log()
			return
		}
	} else if len(mmbInfo.MmbRegId) < 1 && len(mmbInfo.MmbNo) < 1 {
		// 모두 없다면 요청정보 오류
		encNew.SetTag("MakePinTkn --> Find(&mmbInfo, mmbInfo)").
			SetErrCode(bcncommon.E000100026, bcncommon.E000100026Caus, bcncommon.E000100026Msg).
			Log()
		return
	} else {
		// mmbInfo.MmbRegId 유효하므로 진행
	}

	pinCertSessTknInfo.MmbRegId = mmbInfo.MmbRegId
	pinCertSessTknInfo.PinTkn = pPinCertSessTkn.PinTkn
	pinCertSessTknInfo.ErrTcnt = pPinCertSessTkn.ErrTcnt
	pinCertSessTknInfo.TimeStamp = GetCurDBTime(db, bcncommon.TimeFormatMili)

	// 핀토큰 정보 생성
	pinCertSessTknSrc = strings.Join([]string{
		pinCertSessTknInfo.MmbRegId,
		pinCertSessTknInfo.PinTkn,
		strconv.Itoa(int(pinCertSessTknInfo.ErrTcnt)),
		pinCertSessTknInfo.TimeStamp,
	}, bcncommon.SessionInfoDvStr)
	pinCertSessTknSrc = fmt.Sprintf("%s%s%s%s%s%s%s",
		pinCertSessTknInfo.MmbRegId,
		bcncommon.SessionInfoDvStr,
		pinCertSessTknInfo.PinTkn,
		bcncommon.SessionInfoDvStr,
		strconv.Itoa(int(pinCertSessTknInfo.ErrTcnt)),
		bcncommon.SessionInfoDvStr,
		pinCertSessTknInfo.TimeStamp)

	// 암호화 하여 반한
	reply.PinCertSessTkn = TokenTypeC + Ase256cbcEnc(pinCertSessTknSrc, bcnmafiacommon.AesKey)
	reply.MmbInfo = mmbInfo

	// 토큰 저장
	rClient := RedisInit()

	err = rClient.SetKey(reply.PinCertSessTkn, &pinCertSessTknInfo, 0)
	if err != nil {
		encNew.SetTag("MakePinCertSessTkn --> SetKey(reply.PinCertSessTkn, &pinCertSessTknInfo, 0)").
			SetErrCode(bcncommon.E000100031, bcncommon.E000100031Caus, bcncommon.E000100031Msg).
			SetErr(err).
			Logs(mmbInfo.MmbStCd)
		return
	}

	return
}

// ParsePinCertSessTkn 핀인증세션토큰을 복호화
func ParsePinCertSessTkn(pPinCertSessTkn string, encNew *ErrNCode) (pinCertSessTknInfo bmlmafiacommon.PinCertSessTknInfo) {
	var (
		parts   []string
		errTcnt int64
	)

	parts = strings.Split(pPinCertSessTkn, bcncommon.SessionInfoDvStr)
	if len(parts) != 4 {
		encNew.SetTag("MakePinTkn --> Find(&mmbInfo, mmbInfo)").
			SetErrCode(bcncommon.E000100028, bcncommon.E000100028Caus, bcncommon.E000100028Msg).
			Log()
		return
	}

	errTcnt = 0
	fmt.Sscanf(parts[2], "%d", &errTcnt)

	pinCertSessTknInfo.MmbRegId = parts[0]
	pinCertSessTknInfo.PinTkn = parts[1]
	pinCertSessTknInfo.ErrTcnt = errTcnt
	pinCertSessTknInfo.TimeStamp = parts[3]

	return
}

// GetPinTknInfoFromPinCertSessTknAtRedis 핀인증세션토큰으로부터 레디스에서 핀토큰 복호화정보 가져오기
func GetPinTknInfoFromPinCertSessTknAtRedis(pPinCertSessTkn string, rClient *RedisClient, encNew *ErrNCode) (
	pinTkn string, pinTknDecryptInfo bmlmafiacommon.PinTknInfo) {
	var (
		aesDecVal, aesErr string
		err               error

		pinCertSessTknInfo bmlmafiacommon.PinCertSessTknInfo
	)

	// 핀인증세션토큰정보 가져오기
	err = rClient.GetKey(pPinCertSessTkn, &pinCertSessTknInfo)
	if err != nil {
		encNew.SetTag("LgnPinNoPinTknCnfm --> GetKey(pRequest.PinTkn, &pinCertSessTknInfo)").
			SetErrCode(bcncommon.E000100001, "핀토큰가져오기 실패", bcncommon.E000100001Msg).
			SetErr(err).
			Logs(pPinCertSessTkn)
		return
	}

	// 핀토큰
	pinTkn = pinCertSessTknInfo.PinTkn

	// 핀토큰 존재여부 확인
	if len(pinTkn) < 1 {
		encNew.SetTag("LgnPinNoPinTknCnfm --> len(pinCertSessTknInfo.SessTkn) < 1").
			SetErrCode(bcncommon.E000100001, "핀토큰 가져왔지만 토큰 문제", bcncommon.E000100001Msg).
			Logs(pinCertSessTknInfo)
		return
	}

	// 핀토큰 복호화
	aesDecVal, aesErr = Ase256cbcDec(pinTkn[1:], bcnmafiacommon.AesKey)
	if strings.Compare(aesErr, "err") == 0 {
		encNew.SetTag("LgnPinNoPinTknCnfm --> IsSame(aesErr, err)").
			SetErrCode(bcncommon.E000100013, "핀토큰 복호화 오류", bcncommon.E000100013Msg).
			Logs(pPinCertSessTkn)
		return
	}

	// 복호화된 토큰을 핀토큰 구조체로
	pinTknDecryptInfo = ParsePinTkn(aesDecVal, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	return
}

// MakeToken : p, b, t 토큰생성
func MakeToken(
	db *gorm.DB,
	pTknType string, //토큰타입
	pCntnDvCd string, //접속구분코드
	pMmbSocCertCd string, //회원소셜인증코드
	pMmbNo string, //회원번호
	pMmbRegID string, //회원등록ID
	pMmbCntnIP string, //회원접속IP
	pUDID string, //앱UDID
	pMbleOsCd string, //모바일OS코드
	pCphoneNo string, //휴대폰번호
) (
	tokenSource string, //토큰소스
	encToken string, //암호화토큰
	tokenExpireDateTimeString string, //토큰만료시간
	succeed bool, //토큰생성 성공여부
	errCd string, //에러코드
	errMsg string, //에러메시지
) {

	var (
		nowTimeString  string        = "" // 현재시간
		expireDuration time.Duration      // 계산할 토큰 만료시간
		err            error
	)

	{ // 토큰타입에 따른 사전검사
		// 공통
		if strings.Compare(pCntnDvCd, bcnmafiamem.CntnDvApp) != 0 &&
			strings.Compare(pCntnDvCd, bcnmafiamem.CntnDvMblWeb) != 0 &&
			strings.Compare(pCntnDvCd, bcnmafiamem.CntnDvWeb) != 0 {
			PrintLog(nil, bcncommon.SystemLogError, "MakeToken-->pCntnDvCd", pCntnDvCd, bcncommon.E000100059Caus)
		}
		if strings.Compare(pTknType, TokenTypeP) == 0 || strings.Compare(pTknType, TokenTypeT) == 0 {
			//회원소셜인증코드
			if strings.Compare(pMmbSocCertCd, bcnmafiamem.Kko) != 0 &&
				strings.Compare(pMmbSocCertCd, bcnmafiamem.Ggl) != 0 &&
				strings.Compare(pMmbSocCertCd, bcnmafiamem.Apl) != 0 {
				PrintLog(nil, bcncommon.SystemLogError, "MakeToken-->pMmbSocCertCd", pMmbSocCertCd, bcncommon.E000100060Caus)
			}
			//회원번호
			if len(pMmbNo) < 1 {
				PrintLog(nil, bcncommon.SystemLogError, "MakeToken-->pMmbNo", pMmbNo, bcncommon.E000100061Caus)
			}
			//회원등록ID
			if len(pMmbRegID) < 1 {
				PrintLog(nil, bcncommon.SystemLogError, "MakeToken-->pMmbRegID", pMmbRegID, bcncommon.E000100062Caus)
			}
			//회원등록ID
			if len(pUDID) < 1 {
				PrintLog(nil, bcncommon.SystemLogError, "MakeToken-->pUDID", pUDID, bcncommon.E000100063Caus)
			}
		}
	}

	// 현재시간
	nowTimeString, err = convertTimeToLocationDateTimeString(time.Now(), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenSource, encToken, tokenExpireDateTimeString, false, "", err.Error()
	}

	// 세션만료시간
	expireDuration = time.Duration(getSessionExpireTime(bcnmafiamem.CntnDv(pCntnDvCd), SessionExpireTimeMap)) * SessionExpireTimeDuration

	// 발급하는 토큰의 만료시간
	tokenExpireDateTimeString, err = convertTimeToLocationDateTimeString(time.Now().Add(expireDuration), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenSource, encToken, tokenExpireDateTimeString, false, "", err.Error()
	}

	// IP 정보 없을 시 더미 IP 정보 설정
	if len(pMmbCntnIP) <= 0 {
		pMmbCntnIP = "0.0.0.0"
	}

	parts := []string{
		pTknType,      // 토큰타입[0]
		pCntnDvCd,     // 접속구분코드[1]
		pMmbSocCertCd, // 회원소셜인증코드[2]
		pMmbNo,        // 회원번호[3]
		pMmbRegID,     // 회원등록ID[4]
		pMmbCntnIP,    // 회원접속IP[5]
		pUDID,         // 앱UDID[6]
		pMbleOsCd,     // 모바일OS코드[7]
		pCphoneNo,     // 휴대폰번호[8]
		nowTimeString, // timestamp[9] (토큰 발행시간)
		"nil"}
	tokenSource = strings.Join(parts, "||")
	encToken = pTknType + Ase256cbcEnc(tokenSource, bcnmafiacommon.AesKey)

	PrintLog(nil, bcncommon.SystemLogDebug, "MakeToken-->tokenSource", tokenSource)
	PrintLog(nil, bcncommon.SystemLogDebug, "MakeToken-->encToken", encToken)

	return tokenSource, encToken, tokenExpireDateTimeString, true, "", ""
}

// WebAppTokenCheck : MngTokenCheck 관리자 토큰 체크와 로직이 동일하지만 오류코드와 일부 상수, 함수명이 다름
// '다른부분!!!!!!' 으로 관리자와 다른부분임을 표시함
func WebAppTokenCheck(db *gorm.DB, pTkn string) (bmlmafiacommon.WebAppTokenInfo, bool, string, string) {
	var (
		dbmlMmbInfo dbmlmafiamem.MmbInfo

		tokenInfo bmlmafiacommon.WebAppTokenInfo

		nowTime                   time.Time     // 현재시간
		expireTime                time.Time     // 토큰만료시간
		expireDuration            time.Duration // 연장할 시간
		tokenExpireDateTimeString string        // 연장된 시간 문자열

		aesDecVal, aesErr string // 토큰키 복호화 반환 정보
		errMsg            string // 보안토큰 문자열 구조체 변환 정보
		resultFlag        bool

		errLogEnc *ErrNCode
		err       error
		crdValid  *gorm.DB
	)

	errLogEnc = NewEnc(nil, bcncommon.SystemLogInfo)

	// 토큰이 없으면 오류
	if len(pTkn) < 1 {
		errLogEnc.SetTag("WebAppTokenCheck --> len(pTkn) > 0").
			SetErrCode(bcncommon.E000100015, bcncommon.E000100015Caus, bcncommon.E000100015Msg).
			SetErr(nil).
			Logfs("pTkn", pTkn)
		return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
	}

	// Redis 보안토큰 조회
	var redisTokenInfo bmlmafiacommon.RedisTokenInfo
	redisTokenInfoData := &redisTokenInfo
	rClient := RedisInit()
	defer rClient.Close()

	// Redis 보안토큰 조회
	err = rClient.GetKey(pTkn, redisTokenInfoData)
	if err != nil {
		// 레디스에 조회하여 값이 없는 경우
		if err == redis.Nil {
			errLogEnc.SetTag("WebAppTokenCheck --> rClient.GetKey()").
				SetErrCode(bcncommon.E000100014, bcncommon.E000100014Caus, bcncommon.E000100014Msg).
				SetErr(err).
				Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		} else
		// 그 이외의 오류
		if err != nil {
			errLogEnc.SetTag("WebAppTokenCheck --> rClient.GetKey()").
				SetErrCode(bcncommon.E000100016, bcncommon.E000100016Caus, bcncommon.E000100016Msg).
				SetErr(err).
				Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}
	}

	// 레디스토큰정보에 토큰정보 존재여부 확인
	if len(redisTokenInfoData.TokenInfo) < 1 {
		errLogEnc.SetTag("WebAppTokenCheck --> len(redisTokenInfoData.TokenInfo) < 1").
			SetErrCode(bcncommon.E000100012, bcncommon.E000100012Caus, bcncommon.E000100012Msg).
			Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

		return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
	}

	{ // 토큰키의 복호화
		aesDecVal, aesErr = Ase256cbcDec(pTkn[1:], bcnmafiacommon.AesKey)
		if strings.Compare(aesErr, "err") == 0 {
			errLogEnc.SetTag("WebAppTokenCheck --> Ase256cbcDec()").
				SetErrCode(bcncommon.E000100013, bcncommon.E000100013Caus, bcncommon.E000100013Msg).
				SetErr(errors.New(aesErr)).
				Logfs("pTkn", pTkn)
			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		// 값이 없으면 오류
		if len(aesDecVal) < 1 {
			errLogEnc.SetTag("WebAppTokenCheck --> Ase256cbcDec()").
				SetErrCode(bcncommon.E000100018, bcncommon.E000100018Caus, bcncommon.E000100018Msg).
				Logfs("pTkn", pTkn)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		// 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
		if strings.Compare(aesDecVal, redisTokenInfoData.TokenInfo) != 0 {
			errLogEnc.SetTag("WebAppTokenCheck --> strings.Compare(tkn, redisTokenInfoData.TokenInfo) != 0").
				SetErrCode(bcncommon.E000100052, bcncommon.E000100052Caus, bcncommon.E000100052Msg).
				SetErr(err).
				Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		// 보안토큰 문자열 구조체 변환
		// TODO 다른부분!!!!!!
		tokenInfo, resultFlag, _, errMsg = TokenInfoSplit(aesDecVal)
		if !resultFlag {
			errLogEnc.SetTag("WebAppTokenCheck --> TokenInfoSplit(aesDecVal)").
				SetErrCode(bcncommon.E000100053, bcncommon.E000100053Caus, bcncommon.E000100053Msg).
				SetErr(nil).
				Logfs("aesDecVal", aesDecVal, "errMsg", errMsg)
			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}
	}

	{ // 토큰 유효성 체크
		// 공통
		if strings.Compare(tokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvApp) != 0 &&
			strings.Compare(tokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvMblWeb) != 0 &&
			strings.Compare(tokenInfo.TokenCntnDvCd, bcnmafiamem.CntnDvWeb) != 0 {
			errLogEnc.SetTag("WebAppTokenCheck --> tokenInfo.TokenCntnDvCd").
				SetErrCode(bcncommon.E000100059, bcncommon.E000100059Caus, bcncommon.E000100059Msg).
				ErrorModeLogs(nil, "tokenInfo", tokenInfo)
		}
		if strings.Compare(tokenInfo.TokenType, TokenTypeB) != 0 {
			//회원소셜인증코드
			if strings.Compare(tokenInfo.TokenMmbSocCertCd, bcnmafiamem.Kko) != 0 &&
				strings.Compare(tokenInfo.TokenMmbSocCertCd, bcnmafiamem.Ggl) != 0 &&
				strings.Compare(tokenInfo.TokenMmbSocCertCd, bcnmafiamem.Apl) != 0 {
				errLogEnc.SetTag("WebAppTokenCheck --> ").
					SetErrCode(bcncommon.E000100060, bcncommon.E000100060Caus, bcncommon.E000100060Msg).
					ErrorModeLogs(nil, "tokenInfo", tokenInfo)
			}
			//회원번호
			if len(tokenInfo.TokenMmbNo) < 1 {
				errLogEnc.SetTag("WebAppTokenCheck --> ").
					SetErrCode(bcncommon.E000100061, bcncommon.E000100061Caus, bcncommon.E000100061Msg).
					ErrorModeLogs(nil, "tokenInfo", tokenInfo)
			}
			//회원등록ID
			if len(tokenInfo.TokenMmbRegID) < 1 {
				errLogEnc.SetTag("WebAppTokenCheck --> ").
					SetErrCode(bcncommon.E000100062, bcncommon.E000100062Caus, bcncommon.E000100062Msg).
					ErrorModeLogs(nil, "tokenInfo", tokenInfo)
			}
			//UDID
			if len(tokenInfo.TokenUDID) < 1 {
				errLogEnc.SetTag("WebAppTokenCheck --> ").
					SetErrCode(bcncommon.E000100063, bcncommon.E000100063Caus, bcncommon.E000100063Msg).
					ErrorModeLogs(nil, "tokenInfo", tokenInfo)
			}

			// select mmbNo
			dbmlMmbInfo.MmbNo = tokenInfo.TokenMmbNo
			crdValid = db.Find(&dbmlMmbInfo, dbmlMmbInfo)
			err = crdValid.Error
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck-->db.Find(&dbmlMmbInfo, dbmlMmbInfo)").
					SetErrCode(bcncommon.E000100064, bcncommon.E000100064Caus, bcncommon.E000100064Msg).
					SetErr(err).
					Logfs("dbmlMmbInfo", dbmlMmbInfo)
				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}
			// 회원조회 실패
			if crdValid.RowsAffected < 1 {
				errLogEnc.SetTag("WebAppTokenCheck-->db.Find(&dbmlMmbInfo, dbmlMmbInfo)").
					SetErrCode(bcncommon.E000100065, bcncommon.E000100065Caus, bcncommon.E000100065Msg).
					Logfs("dbmlMmbInfo", dbmlMmbInfo)
				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 회원등록아이디가 토큰과 db가 다름. 즉 변조됨
			if strings.Compare(tokenInfo.TokenMmbRegID, dbmlMmbInfo.MmbRegId) != 0 {
				errLogEnc.SetTag("WebAppTokenCheck-->strings.Compare(tokenInfo.TokenMmbRegID, dbmlMmbInfo.MmbRegId)").
					SetErrCode(bcncommon.E000100066, bcncommon.E000100066Caus, bcncommon.E000100066Msg).
					Logfs("dbmlMmbInfo", dbmlMmbInfo, "tokenInfo", tokenInfo)
				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}
		}
	}

	{ // 토큰만료 검사 및 처리
		// 현재시간
		nowTime, err = getNowLocationDateTime(time.Now(), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
		if err != nil {
			errLogEnc.SetTag("WebAppTokenCheck-->getNowLocationDateTime()").
				SetErrCode(bcncommon.E000100004, bcncommon.E000100004Caus, bcncommon.E000100004Msg).
				SetErr(err).
				Logfs("time.Now()", time.Now())

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		// 레디스에 만료시간이 없다면
		if len(redisTokenInfoData.TokenExpireDateTime) < 1 {

			var (
				tokenGenerationTime            time.Time // 토큰생성시간
				tokenFirstExpireDateTime       time.Time // 토큰 발행시간으로부터의 만료시간
				tokenFirstExpireDateTimeString string
			)

			// 발급시간을 기준으로 만료시간 초과를 체크하여 토큰만료처리
			// 토큰 발행시간
			tokenGenerationTime, err = convertStringToLocationDateTime(tokenInfo.TokenTimeStamp, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck --> convertStringToLocationDateTime(tokenInfo.TokenTimeStamp)").
					SetErrCode(bcncommon.E000100054, bcncommon.E000100054Caus, bcncommon.E000100054Msg).
					Logfs("tokenGenerationTime", tokenGenerationTime)

				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 세션만료시간
			expireDuration = time.Duration(SessionAdminExpireTime) * SessionAdminExpireTimeDuration

			// 토큰 발행시간으로부터의 만료시간
			tokenFirstExpireDateTime, err = getNowLocationDateTime(tokenGenerationTime.Add(expireDuration), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck --> convertStringToLocationDateTime(tokenInfo.TokenTimeStamp)").
					SetErrCode(bcncommon.E000100055, bcncommon.E000100055Caus, bcncommon.E000100055Msg).
					Logfs("tokenFirstExpireDateTime", tokenFirstExpireDateTime)

				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 토큰 발행시간으로부터의 만료시간 문자열 변환
			tokenFirstExpireDateTimeString, err = convertTimeToLocationDateTimeString(tokenFirstExpireDateTime, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck --> convertTimeToLocationDateTimeString(tokenFirstExpireDateTime)").
					SetErrCode(bcncommon.E000100056, bcncommon.E000100056Caus, bcncommon.E000100056Msg).
					Logfs("tokenFirstExpireDateTimeString", tokenFirstExpireDateTimeString)

				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 토큰만료시간을 토큰최초생성시간으로부터의 만료시간으로 대입하여주고, 아래에서 만료여부를 검사 후 그 시간을 레디스에 저장해 줌
			redisTokenInfoData.TokenExpireDateTime = tokenFirstExpireDateTimeString
		}

		// 토큰만료시간 문자열
		expireTime, err = convertStringToLocationDateTime(redisTokenInfoData.TokenExpireDateTime, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
		if err != nil {
			errLogEnc.SetTag("WebAppTokenCheck-->convertStringToLocationDateTime()").
				SetErrCode(bcncommon.E000100019, bcncommon.E000100019Caus, bcncommon.E000100019Msg).
				SetErr(err).
				Logfs("redisTokenInfoData.TokenExpireDateTime", redisTokenInfoData.TokenExpireDateTime)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck-->CHECK!! Expire", "nowTime", nowTime, "expireTime", expireTime, "nowTime.After(expireTime)", nowTime.After(expireTime))
		// 만료시간 >= 현재시간 --> 토큰만료
		if nowTime.After(expireTime) {

			// 토큰 삭제 - 삭제 실패해도 무시
			err = rClient.DelKey(pTkn)
			if err != nil {
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck-->rClient.DelKey(pTkn)", "del redis token", err.Error())
			}

			return tokenInfo, false, bcncommon.E000100002, bcncommon.E000100002Msg
		}

		{ // 만료시간 < 현재시간 --> 토큰만료시간 갱신
			// 시간 연장 = 현재시간 + 세션만료시간
			// TODO 다른부분!!!!!!
			expireDuration = time.Duration(getSessionExpireTime(bcnmafiamem.CntnDv(tokenInfo.TokenCntnDvCd), SessionExpireTimeMap)) * SessionExpireTimeDuration
			tokenExpireDateTimeString, err = convertTimeToLocationDateTimeString(time.Now().Add(expireDuration), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck-->convertTimeToLocationDateTimeString()").
					SetErrCode(bcncommon.E000100017, bcncommon.E000100017Caus, bcncommon.E000100017Msg).
					SetErr(err).
					Logfs("bcnmafiamem.CntnDv(tokenInfo.TokenCntnDvCd)", bcnmafiamem.CntnDv(tokenInfo.TokenCntnDvCd), "SessionExpireTimeDuration", SessionExpireTimeDuration, "expireDuration", expireDuration)

				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 연장된 토큰 만료시간 업데이트(덮어씌움)
			rClient := RedisInit()
			defer rClient.Close()
			newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
				TokenInfo:           redisTokenInfoData.TokenInfo,
				RsaPrivateKey:       "",
				RsaPublicKey:        "",
				AppRsaPublicKey:     "",
				SessionAesKey:       "",
				CurCntnHr:           "",
				TokenExpireDateTime: tokenExpireDateTimeString,
			}
			err = rClient.SetKey(pTkn, &newRedisTokenInfo, 0) //time.Minute*1
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck-->rClient.SetKey()").
					SetErrCode(bcncommon.E000100057, bcncommon.E000100057Caus, bcncommon.E000100057Msg).
					SetErr(err).
					Logfs("pTkn", pTkn, "newRedisTokenInfo", newRedisTokenInfo)

				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			{ // 저장된 만료시간 확인을 위한 레디스 조회
				err = rClient.GetKey(pTkn, redisTokenInfoData)
				if err != nil {
					errLogEnc.SetTag("WebAppTokenCheck-->rClient.GetKey()").
						SetErrCode(bcncommon.E000100005, bcncommon.E000100005Caus, bcncommon.E000100005Msg).
						SetErr(err).
						Logfs("pTkn", pTkn, "newRedisTokenInfo", newRedisTokenInfo)

					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}

				// 토큰만료시간 검증
				if strings.Compare(tokenExpireDateTimeString, redisTokenInfoData.TokenExpireDateTime) != 0 {
					errLogEnc.SetTag("WebAppTokenCheck --> strings.Compare(tokenExpireDateTimeString, redisTokenInfoData.TokenExpireDateTime) != 0").
						SetErrCode(bcncommon.E000100006, bcncommon.E000100006Caus, bcncommon.E000100006Msg).
						Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)
					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}

				// 토큰키와 토큰키로 조회한 레디스토큰정보의 토큰정보가 다르면 이건 시스템 오류 - 토큰발급시 문제임
				if strings.Compare(aesDecVal, redisTokenInfoData.TokenInfo) != 0 {
					errLogEnc.SetTag("WebAppTokenCheck --> strings.Compare(tkn, redisTokenInfoData.TokenInfo) != 0").
						SetErrCode(bcncommon.E000100058, bcncommon.E000100058Caus, bcncommon.E000100058Msg).
						Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				} else {
					// 최종 검증깢 완료하여 정상 반환
					return tokenInfo, true, "", ""
				}
			}
		}
	}
}

// AppVerCheck 앱 버전 확인
// 참고!! UDID 는 한 디바이스에서 앱을 여러개 설치하더라도 동일하지 않고 모두 다름. 프론트에서 앱을 두개 설치 할 수 없다고 답변 받음.
// 또한, 업데이트하여도 삭제 후 설치이기 때문에 UDID 가 변경됨
func AppVerCheck(db *gorm.DB, errLogEnc *ErrNCode, tokenInfoTmp bmlmafiacommon.WebAppTokenInfo) {

	var err error

	// 접속구분코드가 앱인 경우 앱 버전 체크
	if strings.Compare(tokenInfoTmp.TokenCntnDvCd, bcnmafiamem.CntnDvApp) == 0 {
		var (
			mmbDvic    dbmlmafiamem.MmbDvic
			appVerInfo dbmlmafiacommon.AppVerInfo
			avi        bmlmafiacommon.AppVerInfoForSession

			crdValid *gorm.DB
		)

		{ // 토큰의 디바이스가 정상 앱인증 받은 디바이스인지 확인
			// 만약 udid가 여러 운영체제를 사용하는 경우 조회되지 않을 수 있음
			// 하나의 디바이스에 여러 운영체제 사용이 불가능하므로 udid가 마스터키가 됨.
			// 토큰기반 디바이스 정보
			mmbDvic.Udid = tokenInfoTmp.TokenUDID
			mmbDvic.MbleOsCd = tokenInfoTmp.TokenMbleOsCd

			// 디바이스 정보 조회
			crdValid = db.Find(&mmbDvic, mmbDvic)
			err = crdValid.Error
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck --> Find(&mmbDvic)").
					SetErrCode(bcncommon.E000100037, bcncommon.E000100037Caus, bcncommon.E000100037Msg).
					SetErr(err).
					Logfs("tokenInfoTmp", tokenInfoTmp, "mmbDvic", mmbDvic)
				return
			}
			// 디바이스가 없다는 것은 앱인증되지 않은 단말이기 때문에 오류
			if crdValid.RowsAffected < 1 {
				errLogEnc.SetTag("WebAppTokenCheck --> Find(&mmbDvic).RowsAffected < 1").
					SetErrCode(bcncommon.E000100038, bcncommon.E000100038Caus, bcncommon.E000100038Msg).
					Logfs("tokenInfoTmp", tokenInfoTmp, "mmbDvic", mmbDvic)
				return
			}
			// 디바이스가 여러개라는 것은 있을 수 없으므로 오류
			if crdValid.RowsAffected > 1 {
				errLogEnc.SetTag("WebAppTokenCheck --> Find(&mmbDvic).RowsAffected > 1").
					SetErrCode(bcncommon.E000100039, bcncommon.E000100039Caus, bcncommon.E000100039Msg).
					Logfs("tokenInfoTmp", tokenInfoTmp, "mmbDvic", mmbDvic)
				return
			}
			crdValid = nil
		}

		{ // 회원이 최신버전을 이용중인지, 그리고 최신버전이 아닌 경우 강제업데이트가 있는지를 체크
			avi.InitAppVerInfoForSession()
			// 회원이 사용하는 모바일 OS 종류의 마피아 마지막 앱 버전을 조회하여 필수업데이트 여부 확인
			crdValid = db.Select(`*
								, inet_aton(app_ver) AvNew -- 최신 앱버전 정수화
								, inet_aton(?) MmbDvicAv -- 회원 디바이스의 앱버전 정수화
								`,
				// 회원 디바이스의 앱 버전 정수화
				mmbDvic.AppVer).
				Model(&appVerInfo).
				Where(`mble_os_cd = ?`, mmbDvic.MbleOsCd).
				Where(`app_ver_st_cd = ?`, bcnmafiamem.AppVerStUse).
				Order(`AvNew desc`).
				Limit(1).
				Find(&avi)
			err = crdValid.Error
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck --> Find(&avi).Order(`app_ver desc`).Limit(1)").
					SetErrCode(bcncommon.E000100047, bcncommon.E000100047Caus, bcncommon.E000100047Msg).
					SetErr(err).
					Logfs("avi", avi, "mmbDvic", mmbDvic)
				return
			}

			// 조회되지 않았다면 배포되지 않은 버전임
			if crdValid.RowsAffected < 1 {
				errLogEnc.SetTag("CartVotInfoInq --> Find(&avi).Order(`app_ver desc`).Limit(1).RowsAffected < 1").
					SetErrCode(bcncommon.E000100048, bcncommon.E000100048Caus, bcncommon.E000100048Msg).
					Logfs("avi", avi, "mmbDvic", mmbDvic)
				return
			}
			crdValid = nil

			// 회원 디바이스의 앱 버전이 최신버전이 아닌 경우 체크
			if avi.MmbDvicAv < avi.AvNew {
				// 마지막 버전의 앱 업데이트 코드 확인
				switch avi.UpdateCd {
				case bcnmafiamem.AppUdtNone:
					// 업데이트 없음
				case bcnmafiamem.AppUdtRecommend:
					// 권장 업데이트
				case bcnmafiamem.AppUdtMust:
					// 강제 업데이트
					errLogEnc.SetTag("CartVotInfoInq --> bcnmafiamem.AppUdtMust").
						SetErrCode(bcncommon.E000100045, bcncommon.E000100045Caus, bcncommon.E000100045Msg).
						Logfs("avi", avi, "mmbDvic", mmbDvic)
					return
				default:
					// TODO 이를 오류로 보아야 하는지 확인이 필요할 듯 함!!
					errLogEnc.SetTag("CartVotInfoInq --> avi.UpdateCd.default").
						//	SetErrCode(bcncommon.E000100045, bcncommon.E000100045Caus, bcncommon.E000100045Msg).
						//Logfs("avi", avi, "mmbDvic", mmbDvic)
						Loggingf("avi", avi, "mmbDvic", mmbDvic)
					//return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}
			} else if avi.MmbDvicAv > avi.AvNew {
				// 출시된 앱 버전보다 높은 버전 사용중
				errLogEnc.SetTag("CartVotInfoInq --> avi.MmbDvicAv > avi.AvNew").
					SetErrCode(bcncommon.E000100044, bcncommon.E000100044Caus, bcncommon.E000100044Msg).
					Logfs("avi", avi, "mmbDvic", mmbDvic)
				return
			}
		}

		{ // 회원 디바이스보다 높은 버전들 중 (가장 최신 버전이 아니더라도) 강제업데이트 버전이 있는 경우 그 강제업데이트 버전보다 낮은 버전을 사용중이라면 오류
			avi.InitAppVerInfoForSession()
			// 강제업데이트 버전 조회
			crdValid = db.Select(`*
								, inet_aton(app_ver) AvNew -- 최신 앱버전 정수화
								, inet_aton(?) MmbDvicAv -- 회원 디바이스의 앱버전 정수화
								`,
				// 회원 디바이스의 앱 버전 정수화
				mmbDvic.AppVer).
				Model(&appVerInfo).
				Where(`mble_os_cd = ?`, mmbDvic.MbleOsCd).
				Where(`app_ver_st_cd = ?`, bcnmafiamem.AppVerStUse).
				Where(`update_cd = ?`, bcnmafiamem.AppUdtMust).
				Order(`AvNew desc`).
				Limit(1).
				Find(&avi)
			err = crdValid.Error
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck --> Find(&avi).Order(`app_ver desc`).Limit(1)").
					SetErrCode(bcncommon.E000100047, bcncommon.E000100047Caus, bcncommon.E000100047Msg).
					SetErr(err).
					Logfs("avi", avi, "mmbDvic", mmbDvic)
				return
			}

			// 강제업데이트 최신버전보다 낮은 버전 사용중이면 강제업데이트 오류
			if avi.MmbDvicAv < avi.AvNew {
				// 강제 업데이트
				errLogEnc.SetTag("CartVotInfoInq --> bcnmafiamem.AppUdtMust").
					SetErrCode(bcncommon.E000100045, bcncommon.E000100045Caus, bcncommon.E000100045Msg).
					Logfs("avi", avi, "mmbDvic", mmbDvic)
				return
			}
		}

		{ // 회원의 디바이스에 설치된 앱이 정상적으로 이용 중인 앱 인지를 확인하기 위함
			// 토큰의 앱 버전 정보
			appVerInfo.InitAppVerInfo()
			appVerInfo.MbleOsCd = mmbDvic.MbleOsCd
			appVerInfo.AppVer = mmbDvic.AppVer

			// 해당 디바이스의 앱 버전 조회
			crdValid = db.Find(&appVerInfo)
			err = crdValid.Error
			if err != nil {
				errLogEnc.SetTag("WebAppTokenCheck --> Find(&appVerInfo)").
					SetErrCode(bcncommon.E000100037, bcncommon.E000100037Caus, bcncommon.E000100037Msg).
					SetErr(err).
					Logfs("appVerInfo", appVerInfo, "mmbDvic", mmbDvic)
				return
			}

			// 조회되지 않았다면 배포되지 않은 버전임
			if crdValid.RowsAffected < 1 {
				errLogEnc.SetTag("CartVotInfoInq --> Find(&appVerInfo).RowsAffected < 1").
					SetErrCode(bcncommon.E000100040, bcncommon.E000100040Caus, bcncommon.E000100040Msg).
					Logfs("appVerInfo", appVerInfo, "mmbDvic", mmbDvic)
				return
			}
			crdValid = nil

			// 앱 버전 상태 코드
			switch appVerInfo.AppVerStCd {
			case bcnmafiamem.AppVerStReg:
				// 앱 버전 등록 상태
				errLogEnc.SetTag("CartVotInfoInq --> appVerInfo.AppVerStCd.AppVerStReg").
					SetErrCode(bcncommon.E000100041, bcncommon.E000100041Caus, bcncommon.E000100041Msg).
					Logfs("appVerInfo", appVerInfo, "mmbDvic", mmbDvic)
				return
			case bcnmafiamem.AppVerStUnused:
				// 앱 버전에 해당하는 앱이 '미사용'상태인 경우 오류
				errLogEnc.SetTag("CartVotInfoInq --> appVerInfo.AppVerStCd.AppVerStUnused").
					SetErrCode(bcncommon.E000100042, bcncommon.E000100042Caus, bcncommon.E000100042Msg).
					Logfs("appVerInfo", appVerInfo, "mmbDvic", mmbDvic)
				return
			case bcnmafiamem.AppVerStUse:
				// 정상 사용가능
			default:
				// 그 외 알 수 없는 앱버전상태코드
				errLogEnc.SetTag("CartVotInfoInq --> appVerInfo.AppVerStCd.default").
					SetErrCode(bcncommon.E000100046, bcncommon.E000100046Caus, bcncommon.E000100046Msg).
					Logfs("appVerInfo", appVerInfo, "mmbDvic", mmbDvic)
				return
			}

			//// 앱실행코드 - 별도로 처리할게 없다고 함
			//switch appVerInfo.AppExecCd {
			//case bcnmafiamem.AppExecSteady:
			//	// 정상실행
			//case bcnmafiamem.AppExecEndAfterNoti:
			//	// 공지후 실행
			//case bcnmafiamem.AppExecRunAfterNoti:
			//	// 공지후 종료
			//}
		}
	}
}

// LogLevel log level
type TokenSplitIdx int

const (
	AppTknType TokenSplitIdx = iota
	TokenCntnDvCd
	TokenMmbSocCertCd
	TokenMmbNo
	TokenMmbRegID
	TokenMmbCntnIP
	TokenUDID
	TokenMbleOsCd
	TokenCphoneNo
	AppTimestamp
)

// TokenInfoSplit : 토큰 split 처리하여 구조체로 리턴
func TokenInfoSplit(pToken string) (bmlmafiacommon.WebAppTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlmafiacommon.WebAppTokenInfo
		tokenTime time.Time
		err       error
	)

	spltVal := strings.Split(pToken, "||")
	tokenInfo.TokenType = strings.TrimSpace(spltVal[AppTknType])
	tokenInfo.TokenCntnDvCd = strings.TrimSpace(spltVal[TokenCntnDvCd])
	tokenInfo.TokenMmbSocCertCd = strings.TrimSpace(spltVal[TokenMmbSocCertCd])
	tokenInfo.TokenMmbNo = strings.TrimSpace(spltVal[TokenMmbNo])
	tokenInfo.TokenMmbRegID = strings.TrimSpace(spltVal[TokenMmbRegID])
	tokenInfo.TokenMmbCntnIP = strings.TrimSpace(spltVal[TokenMmbCntnIP])
	tokenInfo.TokenUDID = strings.TrimSpace(spltVal[TokenUDID])
	tokenInfo.TokenMbleOsCd = strings.TrimSpace(spltVal[TokenMbleOsCd])
	tokenInfo.TokenCphoneNo = strings.TrimSpace(spltVal[TokenCphoneNo])
	tokenInfo.TokenTimeStamp = strings.TrimSpace(spltVal[AppTimestamp])

	// 토큰 발행시간
	tokenTime, err = convertStringToLocationDateTime(tokenInfo.TokenTimeStamp, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenInfo, false, "", err.Error()
	}

	// 토큰 발행시간과의 차이
	tokenInfo.TokenTimeGap = tokenTime.Sub(time.Now())

	return tokenInfo, true, "", ""
}

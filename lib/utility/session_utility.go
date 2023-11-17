package utility

import (
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bytes"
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

	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
)

// SessionExpireTime 세션 만료시간 - 앱 30일, 그 외 1시간
var SessionExpireTime = map[bcnmafiamem.CntnDv]int64{
	bcnmafiamem.CntnDvApp:    30 * bcncommon.SessionExpireHoursPerDay,
	bcnmafiamem.CntnDvWeb:    1,
	bcnmafiamem.CntnDvMblWeb: 1,
}

var (
	// 토큰타입
	TokenTypeT = "t" // 인가 전 서비스 이용을 위한 인증용 토큰임. 회원 정보는 없어야 하는 API 에서만 사용됨.
	TokenTypeP = "p" // 서비스 이용을 위한 API 사용 인가된 토큰

	// 관리자 세션시간 관련
	SessionAdminExpireTime         int64         = 1         // 관리자 세션 만료시간
	SessionAdminExpireTimeDuration time.Duration = time.Hour // 관리자 세션 만료시간 단위
)

// getSessionExpireTime 세션만료시간 가져오기 - 접속구분코드가 문제가 있는 경우 기본값 1일로 설정됨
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
				SetErr(err).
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
	reply.PinTkn = bcnmafiamem.TokenTypeS + Ase256cbcEnc(pinTknSrc, bcnmafiacommon.AesKey)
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
			SetErrCode(bcncommon.E000100002, "핀토큰가져왔지만 토큰 문제", bcncommon.E000100002Msg).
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
				SetErr(err).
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
	reply.PinCertSessTkn = bcnmafiamem.TokenTypeC + Ase256cbcEnc(pinCertSessTknSrc, bcnmafiacommon.AesKey)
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
			SetErrCode(bcncommon.E000100002, "핀토큰 가져왔지만 토큰 문제", bcncommon.E000100002Msg).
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

// MakeToken : pTknType(토큰타입), pCntnDvCd(접속구분코드), pMmbSocCertCd(회원소셜인증코드), pMmbNo(회원번호), pMmbRegID(회원등록ID), pMmbCntnIP(회원접속IP), pUDID(앱UDID), pMbleOsCd(모바일OS코드), pCphoneNo(휴대폰번호)
func MakeToken(
	db *gorm.DB,
	pTknType string,
	pCntnDvCd string,
	pMmbSocCertCd string,
	pMmbNo string,
	pMmbRegID string,
	pMmbCntnIP string,
	pUDID string,
	pMbleOsCd string,
	pCphoneNo string) (string, string, string, bool, string, string) {

	var (
		tokenSource string = ""
		encToken    string = ""
	)

	// switch pCntnDvCd {
	// case "CM00500001":
	//	pCntnDvCd = "A"
	// case "CM00500002":
	//	pCntnDvCd = "W"
	// case "CM00500003":
	//	pCntnDvCd = "M"
	// default:
	// }

	// 발급하는 토큰의 만료시간을 저장
	SessHr := GetSessionDBTime(db, bcncommon.TimeFormatMili, getSessionExpireTime(bcnmafiamem.CntnDv(pCntnDvCd), SessionExpireTime))

	// IP 정보 없을 시 더미 IP 정보 설정
	if len(pMmbCntnIP) <= 0 {
		pMmbCntnIP = "0.0.0.0"
	}

	var byteBuff bytes.Buffer
	byteBuff.WriteString(pTknType) // 토큰타입[0]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pCntnDvCd) // 접속구분코드[1]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbSocCertCd) // 회원소셜인증코드[2]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbNo) // 회원번호[3]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbRegID) // 회원등록ID[4]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbCntnIP) // 회원접속IP[5]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pUDID) // 앱UDID[6]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMbleOsCd) // 모바일OS코드[7]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pCphoneNo) // 휴대폰번호[8]
	byteBuff.WriteString("||")
	byteBuff.WriteString(SessHr) //timestamp[9]
	byteBuff.WriteString("||")
	byteBuff.WriteString("nil")
	byteBuff.WriteString("||")
	tokenSource = byteBuff.String()
	byteBuff.Reset()
	encToken = pTknType + Ase256cbcEnc(tokenSource, bcnmafiacommon.AesKey)

	PrintLog(nil, bcncommon.SystemLogDebug, "MakeToken-->tokenSource", tokenSource)
	PrintLog(nil, bcncommon.SystemLogDebug, "MakeToken-->encToken", encToken)

	return tokenSource, encToken, SessHr, true, "", ""
}

// WebAppTokenCheck :
func WebAppTokenCheck(db *gorm.DB, pTkn string) (bmlmafiacommon.WebAppTokenInfo, bool, string, string) {

	// 용어
	// 요청토큰 : 요청헤더의 토큰.
	// 요청토큰 timestamp : 요청토큰 timestamp는 최초 발급 이후 값이 갱신되지 않고 고정됨. 즉, timestamp는 발급당시 시간으로부터의 만료시간이 저장되며, 이 토큰이 삭제되기 전까지(연장되어도) timestamp는 변경되지 않음
	// 레디스보안토큰 : 레디스에 저장된 해당 토큰의 관리용 데이터 정보
	// 레디스보안토큰 '현재접속시간' : 요청토큰 만료 후 토큰연장에 사용됨. 레디스보안토큰의 '현재접속시간'이 유효시간 내이면 계속 연장된 시간으로 갱신됨.
	//		사실상 레디스보안토큰 '현재접속시간'이 요청토큰의 만료시간임.

	/*
		[ 토큰 연장 시나리오 ]
		- 한줄요약 : 최초 토큰발급 후 24시간까지는 토큰이 항상 유효하며, 토큰발급 후 24시간 이후부터 레디스보안토큰의 '현재접속시간'으로부터 24시간 이내이면 항상 유효하며, 초과되면 만료로 레디스보안토큰을 삭제 처리함.

		[ 프로세스 ]
		1. 요청토큰의 'timestamp'(만료시간)을 초과하였는지 확인하여 초과시에만 레디스보안토큰 편집 또는 삭제됨.
		2. 요청토큰이 만료되었다면,
			2-1. 레디스보안토큰의 '현재접속시간'이 현재시간과의 차이가 24시간인지 확인.
				- 즉, 레디스보안토큰의 '현재접속시간' 이후 24시간 이내이면 유효하고, 초과이면 만료임.
				2-1-1. 레디스보안토큰의 '현재접속시간'이 현재시간과의 차이가 24시간 이내이면 시간연장.
				2-1-2. 레디스보안토큰의 '현재접속시간'이 현재시간과의 차이가 24시간 초과이면 만료처리. (레디스보안토큰 삭제)
	*/

	var (
		tokenInfo         bmlmafiacommon.WebAppTokenInfo
		sessionExpireTime int64
		errLogEnc         *ErrNCode
	)

	errLogEnc = NewEnc(nil, bcncommon.SystemLogDebug)

	if len(pTkn) > 0 {

		var redisTokenInfo bmlmafiacommon.RedisTokenInfo
		redisTokenInfoData := &redisTokenInfo // redis 에서 조회한 토큰에 대한 RedisTokenInfo 정보
		rClient := RedisInit()
		defer rClient.Close()

		// Redis 보안토큰 조회
		err := rClient.GetKey(pTkn, redisTokenInfoData)
		if err != nil {
			errLogEnc.SetTag("WebAppTokenCheck --> rClient.GetKey()").
				SetErrCode(bcncommon.E000100001, "Redis 보안토큰 조회 오류", bcncommon.E000100001Msg).
				SetErr(err).
				Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)
			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		if len(redisTokenInfo.TokenInfo) <= 0 {
			PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck-->len(redisTokenInfo.TokenInfo) > 0", "Redis 토큰 정보 없음")
			return tokenInfo, false, bcncommon.E000100012, bcncommon.E000100012Msg
		} else {

			// 요청토큰 값이 존재하면 복호화
			aesDecVal, aesErr := Ase256cbcDec(pTkn[1:], bcnmafiacommon.AesKey)
			if strings.Compare(aesErr, "err") == 0 {
				errLogEnc.SetTag("WebAppTokenCheck --> Ase256cbcDec()").
					SetErrCode(bcncommon.E000100013, "토큰 복호화 오류", bcncommon.E000100013Msg).
					SetErr(errors.New(aesErr)).
					Logfs("pTkn", pTkn)
				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 요청토큰의 보안토큰 문자열을 구조체로 변환
			tokenInfoTmp, resultFlag, errCd, errMsg := TokenInfoSplit(aesDecVal)
			if !resultFlag {
				errLogEnc.SetTag("WebAppTokenCheck --> TokenInfoSplit(aesDecVal)").
					SetErrCode(errCd, "요청토큰의 보안토큰 문자열을 구조체로 변환 실패", errMsg).
					SetErr(nil).
					Logfs("aesDecVal", aesDecVal)
				return tokenInfo, false, errCd, errMsg
			}

			// 앱 버전 확인
			AppVerCheck(db, errLogEnc, tokenInfoTmp)
			if errLogEnc.ErrCode() != nil {
				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			sessionExpireTime = getSessionExpireTime(bcnmafiamem.CntnDv(tokenInfoTmp.TokenCntnDvCd), SessionExpireTime)

			// Redis 회원 접속 로그 접속 시간 제한 체크
			if len(redisTokenInfo.CurCntnHr) > 0 {

				// 토큰 유효기간 체크
				srvrTime, _ := GetSrvrTime(db)
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->srvrTime : ", srvrTime)
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->srvrTime.UTC() : ", srvrTime.UTC())
				// 현재시간의 UTC
				curTimeUTC := srvrTime.UTC().Add(time.Hour * 9)
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->curTimeUTC : ", curTimeUTC)
				// 요청토큰의 토큰발행시간 문자열을 타임 포맷으로 변환
				tokenTimeStamp, err := time.Parse(bcncommon.TimeFormatMili, tokenInfoTmp.TokenTimeStamp)
				if err != nil {
					errLogEnc.SetTag("WebAppTokenCheck --> time.Parse()").
						SetErrCode(bcncommon.E000100014, "요청토큰의 토큰발행시간 문자열을 타임 포맷으로 변환 오류", bcncommon.E000100014Msg).
						SetErr(err).
						Logfs("tokenInfo.TokenTimeStamp", tokenInfo.TokenTimeStamp, "tokenTimeStamp", tokenTimeStamp)
					return tokenInfo, false, bcncommon.E000100014, bcncommon.E000100014Msg
				}

				// 요청토큰의 토큰발행시간의 UTC
				tokenTimeStampUTC := tokenTimeStamp.UTC()
				// 요청토큰의 사용기간 - 요청토큰의 timestamp에서 현재시간을 빼서 시간차를 구함. 현재시간이 더 크기 때문에 음수값이 나오는 관계로 -1을 곱하여 양수로 전환해줌.
				tokenTimeStampUTCGap := tokenTimeStampUTC.Sub(curTimeUTC) * -1
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->time.Since(tokenTimeStampUTCGap) : ", time.Since(tokenTimeStampUTC))
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->tokenTimeStampUTCGap : ", tokenTimeStampUTCGap)
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->tokenTimeStampUTCGap.Milliseconds() : ", tokenTimeStampUTCGap.Milliseconds())
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->tokenTimeStampUTCGap.Hours() : ", tokenTimeStampUTCGap.Hours())

				// 레디스에 저장된 만료시간
				curCntnHrTime, err := time.Parse(bcncommon.TimeFormatMili, redisTokenInfo.CurCntnHr)
				if err != nil {
					errLogEnc.SetTag("WebAppTokenCheck --> time.Parse()").
						SetErrCode(bcncommon.E000100019, "레디스에 저장된 만료시간 파싱 오류", bcncommon.E000100019Msg).
						SetErr(err).
						Logfs("redisTokenInfo.CurCntnHr", redisTokenInfo.CurCntnHr, "curCntnHrTime", curCntnHrTime)
					return tokenInfo, false, bcncommon.E000100019, bcncommon.E000100019Msg
				}

				curCntnHrTimeUTC := curCntnHrTime.UTC()
				// 레디스보안토큰의 사용기간 - 보안토큰의 현재접속시간에서 현재시간을 빼서 시간차를 구함. 현재시간이 더 크기 때문에 음수값이 나오는 관계로 -1을 곱하여 양수로 전환해줌.
				curCntnHrTimeUTCGap := curCntnHrTimeUTC.Sub(curTimeUTC) * -1
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->time.Since(curCntnHrTime) : ", time.Since(curCntnHrTime))
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->curCntnHrTimeUTCGap : ", curCntnHrTimeUTCGap)
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->curCntnHrTimeUTCGap.Milliseconds() : ", curCntnHrTimeUTCGap.Milliseconds())
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->curCntnHrTimeUTCGap.Hours() : ", curCntnHrTimeUTCGap.Hours())

				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->float64(SessionExpireTime) : ", float64(sessionExpireTime))
				PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck->curCntnHrTimeUTCGap.Hours() > float64(SessionExpireTime) : ", curCntnHrTimeUTCGap.Hours() > float64(sessionExpireTime))

				// 요청토큰의 timestamp 24시간 만료 체크  24, 1440
				// 토큰발급 후 24시간 이후에만 분기 안으로 들어감
				if tokenTimeStampUTCGap > 0 {
					// 만료시간 지남
					if strings.Compare(pTkn[:1], "p") == 0 {

						// 레디스보안토큰의 '현재접속시간'이 현재시간과의 차이가 24시간인지 확인
						// 24시간 지났으면 토큰 삭제 후 401 오류 발생
						// 1초 : 1000
						if curCntnHrTimeUTCGap.Hours() > float64(sessionExpireTime) {
							// 토큰 삭제
							err = rClient.DelKey(pTkn)
							if err != nil {
								errLogEnc.SetTag("WebAppTokenCheck --> rClient.DelKey(pTkn)").
									SetErrCode(bcncommon.E000100002, "레디스에 토큰 만료로 삭제시 오류", bcncommon.E000100002Msg).
									SetErr(err).
									Logfs("pTkn", pTkn)
							}

							// 토큰 만료 에러코드를 반환하고 반환된 것은 호출된 함수에 status 401로 반환하게 됨.
							return tokenInfo, false, bcncommon.E000100002, bcncommon.E000100002Msg
						} else {
							// 시간 연장
							newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
								TokenInfo:       redisTokenInfoData.TokenInfo,
								RsaPrivateKey:   redisTokenInfoData.RsaPrivateKey,
								RsaPublicKey:    redisTokenInfoData.RsaPublicKey,
								AppRsaPublicKey: redisTokenInfoData.AppRsaPublicKey,
								SessionAesKey:   redisTokenInfoData.SessionAesKey,
								// 현재시간으로부터 접속가능한(만료) 시간을 저장
								CurCntnHr: GetSessionDBTime(db, bcncommon.TimeFormatMili, sessionExpireTime),
							}
							err := rClient.SetKey(pTkn, &newRedisTokenInfo, 0) // time.Minute*1
							if err != nil {
								errLogEnc.SetTag("WebAppTokenCheck --> rClient.SetKey(pTkn)").
									SetErrCode(bcncommon.E000100017, "레디스에 만료시간 연장된 토큰 저장시 오류", bcncommon.E000100017Msg).
									SetErr(err).
									Logfs("pTkn", pTkn, "newRedisTokenInfo", newRedisTokenInfo)

								// Redis 토큰 유효 기간 재설정 오류 시 토큰 유효 기간 만료 오류 발생
								return tokenInfo, false, bcncommon.E000100017, bcncommon.E000100017Msg
							}
						}

					} else {
						// b토큰 만료일 경우 토큰 유효 기간 만료 오류 발생
						return tokenInfo, false, bcncommon.E000100018, bcncommon.E000100018Msg
					}
				}
				return tokenInfoTmp, true, "", ""
			} else {
				// Redis 접속 시간이 없으면 토큰 유효 기간 만료 오류 발생
				return tokenInfo, false, bcncommon.E000100016, bcncommon.E000100016Msg
			}
		}
	} else {
		errLogEnc.SetTag("WebAppTokenCheck --> len(pTkn) > 0").
			SetErrCode(bcncommon.E000100015, "토큰 정보 없음", bcncommon.E000100015Msg).
			SetErr(nil).
			Logfs("pTkn", pTkn)
		return tokenInfo, false, bcncommon.E000100015, bcncommon.E000100015Msg
	}

}

// AppVerCheck 앱 버전 확인
// 참고!! UDID 는 한 디바이스에서 앱을 여러개 설치하더라도 동일하지 않고 모두 다름. 프론트에서 앱을 두개 설치 할 수 없다고 답변 받. 또한, 업데이트하여도 삭제 후 설치이기 때문에 UDID 가 변경됨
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
			// 토큰기반 디바이스 정보
			mmbDvic.Udid = tokenInfoTmp.TokenUDID
			mmbDvic.MbleOsCd = tokenInfoTmp.TokenMbleOsCd

			// 디바이스 정보 조회
			crdValid = db.Find(&mmbDvic)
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

// TokenInfoSplit : 토큰 split 처리하여 구조체로 리턴
func TokenInfoSplit(pToken string) (bmlmafiacommon.WebAppTokenInfo, bool, string, string) {
	var tokenInfo bmlmafiacommon.WebAppTokenInfo

	spltVal := strings.Split(pToken, "||")
	tokenInfo.TokenType = strings.TrimSpace(spltVal[0])
	tokenInfo.TokenCntnDvCd = strings.TrimSpace(spltVal[1])
	tokenInfo.TokenMmbSocCertCd = strings.TrimSpace(spltVal[2])
	tokenInfo.TokenMmbNo = strings.TrimSpace(spltVal[3])
	tokenInfo.TokenMmbRegID = strings.TrimSpace(spltVal[4])
	tokenInfo.TokenMmbCntnIP = strings.TrimSpace(spltVal[5])
	tokenInfo.TokenUDID = strings.TrimSpace(spltVal[6])
	tokenInfo.TokenMbleOsCd = strings.TrimSpace(spltVal[7])
	tokenInfo.TokenCphoneNo = strings.TrimSpace(spltVal[8])
	tokenInfo.TokenTimeStamp = strings.TrimSpace(spltVal[9])
	tokenTime, err := time.Parse(bcncommon.TimeFormatMili, tokenInfo.TokenTimeStamp)
	if err != nil {
		return tokenInfo, false, "", err.Error()
	}
	tokenInfo.TokenTimeGap = tokenTime.Sub(time.Now())

	return tokenInfo, true, "", ""
}

// MakeMngToken :pAdmnNo(관리자번호), pAdmnRegId(관리자등록ID), pAdmnCntnIp(관리자접속IP), pAuthGrpCd(권한그룹코드), pTimeStamp(접속시간)
func MakeMngToken(db *gorm.DB, pTknType string, pAdmnNo string, pAdmnRegId string, pAdmnCntnIp string, pAuthGrpCd string) (string, string, string, bool, string, string) {

	var (
		tokenSource               string        = ""
		encToken                  string        = ""
		nowTimeString             string        = "" // 현재시간
		tokenExpireDateTimeString string        = "" // 반환할 토큰 만료시간
		expireDuration            time.Duration      // 계산할 토큰 만료시간
		err                       error
	)

	// 현재시간
	nowTimeString, err = getNowLocationDateTimeString(time.Now(), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenSource, encToken, tokenExpireDateTimeString, false, "", err.Error()
	}

	// 현재시간 + 세션만료시간
	expireDuration = time.Duration(SessionAdminExpireTime) * SessionAdminExpireTimeDuration
	tokenExpireDateTimeString, err = getNowLocationDateTimeString(time.Now().Add(expireDuration), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenSource, encToken, tokenExpireDateTimeString, false, "", err.Error()
	}

	var byteBuff bytes.Buffer
	byteBuff.WriteString(pTknType) // 토큰타입[0]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pAdmnNo) // 관리자번호[1]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pAdmnRegId) // 관리자등록ID[2]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pAdmnCntnIp) // 관리자접속IP[3]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pAuthGrpCd) // 권한그룹코드[4]
	byteBuff.WriteString("||")
	byteBuff.WriteString(nowTimeString) // timestamp[5] (토큰 발행시간)
	byteBuff.WriteString("||")
	byteBuff.WriteString("nil")
	byteBuff.WriteString("||")
	tokenSource = byteBuff.String()
	byteBuff.Reset()
	encToken = pTknType + Ase256cbcEnc(tokenSource, bcnmafiacommon.MngAesKey)

	PrintLog(nil, bcncommon.SystemLogDebug, "MakeMngToken-->tokenSource", tokenSource)
	PrintLog(nil, bcncommon.SystemLogDebug, "MakeMngToken-->encToken", encToken)

	return tokenSource, encToken, tokenExpireDateTimeString, true, "", ""
}

// MngTokenCheck :
func MngTokenCheck(pTkn string) (bmlmafiamngcommon.MngTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlmafiamngcommon.MngTokenInfo

		nowTime                   time.Time     // 현재시간
		expireTime                time.Time     // 토큰만료시간
		regTime                   time.Time     // 토큰발급시간
		regExpireTime             time.Time     // 토큰발급 후 최초 만료시간
		expireDuration            time.Duration // 연장할 시간
		tokenExpireDateTimeString string        // 연장된 시간 문자열

		errLogEnc *ErrNCode
		err       error
	)

	errLogEnc = NewEnc(nil, bcncommon.SystemLogDebug)

	if len(pTkn) > 0 {

		// Redis 보안토큰 조회
		var redisTokenInfo bmlmafiacommon.RedisTokenInfo
		redisTokenInfoData := &redisTokenInfo
		rClient := RedisInit()
		defer rClient.Close()

		// Redis 보안토큰 조회
		err = rClient.GetKey(pTkn, redisTokenInfoData)
		if err == redis.Nil {

			{ // 토큰 조회에 실패하였다면 토큰이 없는 경우임. 이 때는 요청정보의 토큰을 파싱하여 발행시간이 만료시간보다 큰 경우 오래된 토큰이므로 만료로 간주

				// 값이 존재하면 복호화
				aesDecVal, aesErr := Ase256cbcDec(pTkn[1:], bcnmafiacommon.MngAesKey)
				if strings.Compare(aesErr, "err") == 0 {
					errLogEnc.SetTag("WebAppTokenCheck --> Ase256cbcDec()").
						SetErrCode(bcncommon.E000100013, "토큰 복호화 오류", bcncommon.E000100013Msg).
						SetErr(errors.New(aesErr)).
						Logfs("pTkn", pTkn)
					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}

				// 보안토큰 문자열 구조체 변환
				tokenInfo, resultFlag, errCd, errMsg := MngTokenInfoSplit(aesDecVal)
				if !resultFlag {
					errLogEnc.SetTag("WebAppTokenCheck --> TokenInfoSplit(aesDecVal)").
						SetErrCode(errCd, "요청토큰의 보안토큰 문자열을 구조체로 변환 실패", errMsg).
						SetErr(nil).
						Logfs("aesDecVal", aesDecVal)
					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}

				// 현재시간
				nowTime, err = getNowLocationDateTime(time.Now(), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
				if err != nil {
					PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->getNowLocationDateTime()", "get now time failed", err.Error())
					return tokenInfo, false, bcncommon.E000100004, bcncommon.E000100004Msg
				}

				// 토큰발급시간
				regTime, err = convertLStringToocationDateTime(tokenInfo.TokenTimeStamp, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
				if err != nil {
					PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->convertLStringToocationDateTime()", "get redis token expired time failed", err.Error())
					return tokenInfo, false, bcncommon.E000100019, bcncommon.E000100019Msg
				}

				expireDuration = time.Duration(SessionAdminExpireTime) * SessionAdminExpireTimeDuration
				regExpireTime = regTime.Add(expireDuration)
				if nowTime.After(regExpireTime) {
					errLogEnc.SetTag("WebAppTokenCheck --> Ase256cbcDec()").
						SetErrCode(bcncommon.E000100002, "토큰이 레디스에 없어서 토큰정보의 발급시간에서 만료시간을 더한 시간을 초과한 경우 만료로 치부", bcncommon.E000100002Msg).
						SetErr(errors.New(aesErr)).
						Logfs("pTkn", pTkn)
					return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
				}

			}

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()

		} else if err != nil {
			PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->rClient.GetKey(pTkn, redisTokenInfoData)", "get redis token failed", err.Error())
			errLogEnc.SetTag("MngTokenCheck --> rClient.GetKey()").
				SetErrCode(bcncommon.E000100001, "Redis 보안토큰 조회 오류", bcncommon.E000100001Msg).
				SetErr(err).
				Logfs("pTkn", pTkn, "redisTokenInfoData", redisTokenInfoData)

			return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
		}

		if len(redisTokenInfo.TokenInfo) <= 0 {
			PrintLog(nil, bcncommon.SystemLogDebug, "WebAppTokenCheck-->len(redisTokenInfo.TokenInfo) > 0", "Redis 토큰 정보 없음")
			return tokenInfo, false, bcncommon.E000100012, bcncommon.E000100012Msg
		} else {

			// 값이 존재하면 복호화
			aesDecVal, aesErr := Ase256cbcDec(pTkn[1:], bcnmafiacommon.MngAesKey)
			if strings.Compare(aesErr, "err") == 0 {
				errLogEnc.SetTag("WebAppTokenCheck --> Ase256cbcDec()").
					SetErrCode(bcncommon.E000100013, "토큰 복호화 오류", bcncommon.E000100013Msg).
					SetErr(errors.New(aesErr)).
					Logfs("pTkn", pTkn)
				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			// 보안토큰 문자열 구조체 변환
			tokenInfo, resultFlag, errCd, errMsg := MngTokenInfoSplit(aesDecVal)
			if !resultFlag {
				errLogEnc.SetTag("WebAppTokenCheck --> TokenInfoSplit(aesDecVal)").
					SetErrCode(errCd, "요청토큰의 보안토큰 문자열을 구조체로 변환 실패", errMsg).
					SetErr(nil).
					Logfs("aesDecVal", aesDecVal)
				return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
			}

			{ // 토큰만료 검사 및 처리
				// 현재시간
				nowTime, err = getNowLocationDateTime(time.Now(), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
				if err != nil {
					PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->getNowLocationDateTime()", "get now time failed", err.Error())
					return tokenInfo, false, bcncommon.E000100004, bcncommon.E000100004Msg
				}

				expireTime, err = convertLStringToocationDateTime(redisTokenInfoData.TokenExpireDateTime, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
				if err != nil {
					PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->convertLStringToocationDateTime()", "get redis token expired time failed", err.Error())
					return tokenInfo, false, bcncommon.E000100019, bcncommon.E000100019Msg
				}

				PrintLog(nil, bcncommon.SystemLogDebug, "MngTokenCheck-->CHECK!! Expire", "nowTime", nowTime, "expireTime", expireTime, "nowTime.Before(expireTime)", nowTime.Before(expireTime))
				// 만료시간 < 현재시간 --> 토큰만료시간 갱신
				if nowTime.Before(expireTime) {

					// 시간 연장 = 현재시간 + 세션만료시간
					expireDuration = time.Duration(SessionAdminExpireTime) * SessionAdminExpireTimeDuration
					tokenExpireDateTimeString, err = getNowLocationDateTimeString(time.Now().Add(expireDuration), bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
					if err != nil {
						PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->getNowLocationDateTimeString()", "get redis token expire extend time string failed", err.Error())
						return tokenInfo, false, bcncommon.E000100017, bcncommon.E000100017Msg
					}

					// 연장된 토큰 만료시간 업데이트(덮어씌움)
					rClient := RedisInit()
					defer rClient.Close()
					newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
						TokenInfo:           redisTokenInfo.TokenInfo,
						RsaPrivateKey:       "",
						RsaPublicKey:        "",
						AppRsaPublicKey:     "",
						SessionAesKey:       "",
						TokenExpireDateTime: tokenExpireDateTimeString,
					}
					err = rClient.SetKey(pTkn, &newRedisTokenInfo, 0) //time.Minute*1
					if err != nil {
						PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->rClient.SetKey(pTkn, &newRedisTokenInfo, 0)", "set redis token expired time failed", err.Error())
						return tokenInfo, false, bcncommon.E000100017, bcncommon.E000100017Msg
					}

					// 저장된 만료시간 확인을 위한 레디스 조회
					err = rClient.GetKey(pTkn, redisTokenInfoData)
					if err != nil {
						PrintLog(nil, bcncommon.SystemLogInfo, "MngTokenCheck-->rClient.GetKey(pTkn, redisTokenInfoData)", "get redis token failed", err.Error())
						return tokenInfo, false, bcncommon.E000100005, bcncommon.E000100005Msg
					}
					PrintLog(nil, bcncommon.SystemLogDebug, "MngTokenCheck-->EXTENDED TIME!!", "redisTokenInfoData", redisTokenInfoData)
					if strings.Compare(tokenExpireDateTimeString, redisTokenInfoData.TokenExpireDateTime) != 0 {
						errLogEnc.SetTag("WebAppTokenCheck --> strings.Compare(tokenExpireDateTimeString, redisTokenInfoData.TokenExpireDateTime) != 0").
							SetErrCode(bcncommon.E000100006, "토큰 복호화 오류", bcncommon.E000100006Msg).
							SetErr(errors.New(aesErr)).
							Logfs("pTkn", pTkn)
						return tokenInfo, false, errLogEnc.Code(), errLogEnc.Msg()
					}

				} else {
					// 만료시간 >= 현재시간 --> 토큰만료

					// 토큰 삭제
					err = rClient.DelKey(pTkn)
					if err != nil {
						PrintLog(nil, bcncommon.SystemLogDebug, "MngTokenCheck-->rClient.DelKey(pTkn)", "del redis token", err.Error())
					}

					return tokenInfo, false, bcncommon.E000100002, bcncommon.E000100002Msg
				}
			}

			if len(redisTokenInfo.TokenInfo) > 0 {
				return tokenInfo, true, "", ""
			} else {
				return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
		}
	} else {
		return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
}

// convertLStringToocationDateTime 시간 문자열로 location 적용한 시간 가져오기
func convertLStringToocationDateTime(t, location, format string) (time.Time, error) {
	var (
		loc   *time.Location
		rTime time.Time
		err   error
	)

	loc, err = time.LoadLocation(location)
	if err != nil {
		return rTime, err
	}

	rTime, err = time.ParseInLocation(format, t, loc)
	if err != nil {
		return rTime, err
	}

	return rTime, nil
}

// getNowLocationDateTime location 적용한 시간 가져오기
func getNowLocationDateTime(t time.Time, location, format string) (time.Time, error) {
	var (
		loc   *time.Location
		rTime time.Time
		err   error
	)

	loc, err = time.LoadLocation(location)
	if err != nil {
		return rTime, err
	}

	rTime, err = time.ParseInLocation(format, t.Format(format), loc)
	if err != nil {
		return rTime, err
	}

	return rTime, nil
}

// getNowLocationDateTimeString location 적용한 시간 가져오기
func getNowLocationDateTimeString(t time.Time, location, format string) (string, error) {
	var (
		loc   *time.Location
		rTime time.Time
		err   error
	)

	loc, err = time.LoadLocation(location)
	if err != nil {
		return "", err
	}

	rTime, err = time.ParseInLocation(format, t.Format(format), loc)
	if err != nil {
		return "", err
	}

	return rTime.Format(format), nil
}

// LogLevel log level
type TokenMngSplitIdx int

const (
	TknType TokenMngSplitIdx = iota
	AdmnNo
	AdmnRegId
	AdmnCntnIp
	AuthGrpCd
	Timestamp
)

// MngTokenInfoSplit : 토큰 split 처리하여 구조체로 리턴
func MngTokenInfoSplit(pToken string) (bmlmafiamngcommon.MngTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlmafiamngcommon.MngTokenInfo
		tokenTime time.Time
		err       error
	)

	spltVal := strings.Split(pToken, "||")
	tokenInfo.TokenType = strings.TrimSpace(spltVal[TknType])
	tokenInfo.TokenAdmnNo = strings.TrimSpace(spltVal[AdmnNo])
	tokenInfo.TokenAdmnRegId = strings.TrimSpace(spltVal[AdmnRegId])
	tokenInfo.TokenAdmnCntnIp = strings.TrimSpace(spltVal[AdmnCntnIp])
	tokenInfo.TokenAuthGrpCd = strings.TrimSpace(spltVal[AuthGrpCd])
	tokenInfo.TokenTimeStamp = strings.TrimSpace(spltVal[Timestamp])

	// 토큰 발행시간
	tokenTime, err = convertLStringToocationDateTime(tokenInfo.TokenTimeStamp, bcnmafiacart.TmLocation, bcncommon.TimeFormatHHMMSEC)
	if err != nil {
		return tokenInfo, false, "", err.Error()
	}

	// 토큰 발행시간과의 차이
	tokenInfo.TokenTimeGap = tokenTime.Sub(time.Now())

	return tokenInfo, true, "", ""
}

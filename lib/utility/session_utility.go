package utility

import (
	"bytes"
	"strings"
	"time"

	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	dbmlmember "bcapi/database/dbmodels/member"
)

// MakeToken : pTknType(토큰타입), pCntnSysCd(접속시스템구분코드), pCntnDvCd(접속구분코드), pCoopcoPara(제휴사파라메터), pMmbDvCd(회원구분코드), pLgnDvCd(로그인구분코드), pMmbNo(회원번호), pMmbRegID(회원등록ID), pMmbCntnIP(회원접속IP), pUDID(앱UDID)
func MakeToken(db *gorm.DB, pTknType string, pCntnSysCd string, pCntnDvCd string, pCoopcoPara string, pMmbDvCd string, pLgnDvCd string, pMmbNo string, pMmbRegID string, pMmbCntnIP string, pUDID string) (string, string, bool, string, string) {

	var (
		mmbInfo     dbmlmember.MmbInfo
		coopcoRegID string = ""
		mmbStCd     string = "STNC"
	)

	// 토큰 구성 : 토큰타입코드[0]+시스템구분코드[1]+회원구분코드[2]+로그인구분코드[3]+회원번호[4]+회원등록ID[5]+회원접속IP[6]+회원상태코드[7]+앱UDID[8]+timestamp[9]
	// 토큰타입 : Public(B),Private(P),Security(S)
	// Public(B) : 최초 접속
	// Private(P) : 로그인
	// Security(S) : 결제,간편결제등록
	// 접속시스템구분코드 : PC웹(PW,CM01100001),모바일웹(MW,CM01100002),앱(AP,CM01100003)
	// 접속구분코드 : 제휴접속(CC)
	// 제휴사파라메터 :
	// 회원구분코드 : 비회원(NM,MB00100001),정회원(MM,MB00100002),제휴사회원(CM,MB00100003)
	// 로그인구분코드 : ID/PWD(ID,MB00200001),SMS본인인증(SM,MB00200002),휴대폰번호/계약번호(CN,MB00200003)
	// 회원번호 :
	// 회원등록ID :
	// 회원접속IP :
	// 회원상태코드 : 미인증(STNC,MB00700001),가입완료(STCC, MB00700002),회원탈퇴(STMR, MB00700003),휴면회원(STIM, MB00700004),정지회원(STSM, MB00700005
	// 앱UDID :
	// timestamp : application system datetime

	switch pCntnSysCd {
	case "CM01100001":
		pCntnSysCd = "PW"
	case "CM01100002":
		pCntnSysCd = "MW"
	case "CM01100003":
		pCntnSysCd = "AP"
	default:
	}

	switch pMmbDvCd {
	case "MB00100001":
		pMmbDvCd = "NM"
	case "MB00100002":
		pMmbDvCd = "MM"
	case "MB00100003":
		pMmbDvCd = "CM"
	default:
	}

	switch pLgnDvCd {
	case "MB00200001":
		pLgnDvCd = "ID"
	case "MB00200002":
		pLgnDvCd = "SM"
	case "MB00200003":
		pLgnDvCd = "CN"
	default:
	}

	// 회원 정보 조회 : 등록된 회원 체크
	if strings.Compare(pTknType, "P") == 0 || strings.Compare(pTknType, "S") == 0 {
		//db.SingularTable(true)
		//if err := db.Where("mmb_no = ?", pMmbNo).Where("mmb_st_cd = ?", "MB00700002").Find(&mmbInfo).Error; err != nil {
		//	PrintLog(bcncommon.SystemLogInfo, "MakeToken-->member info", err.Error())
		//	return "", "", false, "", ""
		//}
		//
		//switch mmbInfo.MmbStCd {
		//case "MB00700001":
		//	mmbStCd = "STNC"
		//case "MB00700002":
		//	mmbStCd = "STCC"
		//case "MB00700003":
		//	mmbStCd = "STMR"
		//case "MB00700004":
		//	mmbStCd = "STIM"
		//case "MB00700005":
		//	mmbStCd = "STSM"
		//default:
		//	mmbStCd = mmbInfo.MmbStCd
		//}
	}

	// 제휴사 토큰 복호화
	if strings.Compare(pCntnDvCd, "CC") == 0 {
		decVal, errCd := Ase256cbcDec(pCoopcoPara, bcncommon.AesCoopKey)
		if strings.Compare(errCd, "err") == 0 {
			return "", "", false, "", ""
		}
		coopcoRegID = decVal
	}

	//pTknType(토큰타입), pCntnSysCd(접속시스템구분코드), pCntnDvCd(접속구분코드), pCoopcoPara(제휴사파라메터), pMmbDvCd(회원구분코드), pLgnDvCd(로그인구분코드), pMmbNo(회원번호), pMmbRegID(회원등록ID), pMmbCntnIP(회원접속IP), pUDID(앱UDID)

	var byteBuff bytes.Buffer
	byteBuff.WriteString(pTknType) //토큰타입[0]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pCntnSysCd) //접속시스템구분코드[1]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pCntnDvCd) //접속구분코드[2]
	byteBuff.WriteString("||")
	byteBuff.WriteString(coopcoRegID) //제휴사등록ID[3]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbDvCd) //회원구분코드[4]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pLgnDvCd) //로그인구분코드[5]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbNo) //회원번호[6]
	byteBuff.WriteString("||")
	byteBuff.WriteString(mmbInfo.MmbRegID) //회원등록ID[7]
	byteBuff.WriteString("||")
	byteBuff.WriteString(mmbStCd) //회원상태코드[8]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbCntnIP) //회원접속IP[9]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pUDID) //앱UDID[10]
	byteBuff.WriteString("||")
	byteBuff.WriteString(GetCurTime(bcncommon.TimeFormatMili)) //timestamp[11]
	byteBuff.WriteString("||")
	byteBuff.WriteString("nil")
	byteBuff.WriteString("||")
	tokenSource := byteBuff.String()
	byteBuff.Reset()

	PrintLog(bcncommon.SystemLogInfo, "MakeToken-->tokenSource", tokenSource)

	encToken := pTknType + Ase256cbcEnc(tokenSource, bcncommon.AesKey)

	return tokenSource, encToken, true, "", ""
}

// WebAppTokenCheck :
func WebAppTokenCheck(db *gorm.DB, pTkn string) (bmlcommon.WebAppTokenInfo, bool, string, string) {
	var (
		tokenInfo  bmlcommon.WebAppTokenInfo
		resultFlag bool   = false
		errCd      string = ""
		errMsg     string = ""
	)

	if len(pTkn) > 0 {
		// 값이 존재하면 복호화
		aesDecVal, aesErr := Ase256cbcDec(pTkn[1:], bcncommon.AesKey)
		if strings.Compare(aesErr, "err") == 0 {
			return tokenInfo, false, "", ""
		}

		// 보안토큰 문자열 구조체 변환
		tokenInfo, resultFlag, errCd, errMsg = TokenInfoSplit(aesDecVal)
		if !resultFlag {
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->resultFlag", resultFlag)
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->errCd", errCd)
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->errMsg", errMsg)
			return tokenInfo, false, errCd, errMsg
		}

		// Redis 보안토큰 조회
		var redisTokenInfo bmlcommon.RedisTokenInfo
		redisTokenInfoData := &redisTokenInfo
		rClient := RedisInit()
		defer rClient.Close()
		err := rClient.GetKey(pTkn, redisTokenInfoData)
		if err != nil {
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->redisTokenInfoData", err.Error())
			return tokenInfo, false, "", ""
		}

		// 보안토큰 별 타입갭 체크

		// AES키 설정
		tokenInfo.TokenSessionAESKey = redisTokenInfo.SessionAesKey

		return tokenInfo, true, "", ""
	} else {
		return tokenInfo, false, "", ""
	}
}

// TokenInfoSplit : 토큰 split 처리하여 구조체로 리턴
func TokenInfoSplit(pToken string) (bmlcommon.WebAppTokenInfo, bool, string, string) {
	var tokenInfo bmlcommon.WebAppTokenInfo

	spltVal := strings.Split(pToken, "||")
	tokenInfo.TokenType = strings.TrimSpace(spltVal[0])
	tokenInfo.TokenCntnSysCd = strings.TrimSpace(spltVal[1])
	tokenInfo.TokenCntnDvCd = strings.TrimSpace(spltVal[2])
	tokenInfo.TokenCoopcoRegID = strings.TrimSpace(spltVal[3])
	tokenInfo.TokenMmbDvCd = strings.TrimSpace(spltVal[4])
	tokenInfo.TokenLgnDvCd = strings.TrimSpace(spltVal[5])
	tokenInfo.TokenMmbNo = strings.TrimSpace(spltVal[6])
	tokenInfo.TokenMmbRegID = strings.TrimSpace(spltVal[7])
	tokenInfo.TokenMmbStCd = strings.TrimSpace(spltVal[8])
	tokenInfo.TokenMmbCntnIP = strings.TrimSpace(spltVal[9])
	tokenInfo.TokenUDID = strings.TrimSpace(spltVal[10])
	tokenInfo.TokenTimeStamp = strings.TrimSpace(spltVal[11])

	tokenTime, err := time.Parse(bcncommon.TimeFormatMili, tokenInfo.TokenTimeStamp)
	if err != nil {
		return tokenInfo, false, "", err.Error()
	}
	tokenInfo.TokenTimeGap = tokenTime.Sub(time.Now())

	return tokenInfo, true, "", ""
}

// MngTokenCheck : 관리자 토큰 체크
func MngTokenCheck(db *gorm.DB, pTkn string) (bmlcommon.MngTokenInfo, bool, string, string) {
	var tokenInfo bmlcommon.MngTokenInfo
	var resultFlag bool = false
	var errCd string = ""
	var errMsg string = ""

	if len(pTkn) > 0 {
		// 값이 존재하면 복호화
		aesDecVal, aesErr := Ase256cbcDec(pTkn, bcncommon.AesKey)
		if strings.Compare(aesErr, "err") == 0 {
			return tokenInfo, false, "", ""
		}

		// 보안토큰 문자열 구조체 변환
		tokenInfo, resultFlag, errCd, errMsg = MngTokenInfoSplit(aesDecVal)
		if !resultFlag {
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->resultFlag", resultFlag)
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->errCd", errCd)
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->errMsg", errMsg)
			return tokenInfo, false, errCd, errMsg
		}
		return tokenInfo, true, "", ""
	} else {
		return tokenInfo, false, "", ""
	}
	return tokenInfo, true, "", "" //임시로
}

// MngTokenInfoSplit : 관리자토큰 split 처리하여 구조체로 리턴
func MngTokenInfoSplit(pToken string) (bmlcommon.MngTokenInfo, bool, string, string) {
	var mngTokenInfo bmlcommon.MngTokenInfo

	spltVal := strings.Split(pToken, "||")
	mngTokenInfo.TokenTimeStamp = strings.TrimSpace(spltVal[0])
	mngTokenInfo.TokenMngUserID = strings.TrimSpace(spltVal[1])
	mngTokenInfo.TokenAuthGrpCd = strings.TrimSpace(spltVal[2])
	mngTokenInfo.TokenInsucomRegId = strings.TrimSpace(spltVal[3])
	mngTokenInfo.TokenCoopcoRegId = strings.TrimSpace(spltVal[4])

	tokenTime, err := time.Parse(bcncommon.TimeFormatMili, mngTokenInfo.TokenTimeStamp)
	if err != nil {
		return mngTokenInfo, false, "", err.Error()
	}
	mngTokenInfo.TokenTimeGap = tokenTime.Sub(time.Now())

	return mngTokenInfo, true, "", ""
}

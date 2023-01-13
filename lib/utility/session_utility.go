package utility

import (
	"bytes"
	"strings"
	"time"

	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"

	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
)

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
	pCphoneNo string) (string, string, bool, string, string) {

	var (
		tokenSource string = ""
		encToken    string = ""
	)

	//switch pCntnDvCd {
	//case "CM00500001":
	//	pCntnDvCd = "A"
	//case "CM00500002":
	//	pCntnDvCd = "W"
	//case "CM00500003":
	//	pCntnDvCd = "M"
	//default:
	//}

	var byteBuff bytes.Buffer
	byteBuff.WriteString(pTknType) //토큰타입[0]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pCntnDvCd) //접속구분코드[1]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbSocCertCd) //회원소셜인증코드[2]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbNo) //회원번호[3]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbRegID) //회원등록ID[4]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbCntnIP) //회원접속IP[5]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pUDID) //앱UDID[6]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMbleOsCd) //모바일OS코드[7]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pCphoneNo) //휴대폰번호[8]
	byteBuff.WriteString("||")
	byteBuff.WriteString(GetSessionTime(bcncommon.TimeFormatMili)) //timestamp[9]
	byteBuff.WriteString("||")
	byteBuff.WriteString("nil")
	byteBuff.WriteString("||")
	tokenSource = byteBuff.String()
	byteBuff.Reset()
	encToken = pTknType + Ase256cbcEnc(tokenSource, bcnmafiacommon.AesKey)

	PrintLog(bcncommon.SystemLogDebug, "MakeToken-->tokenSource", tokenSource)
	PrintLog(bcncommon.SystemLogDebug, "MakeToken-->encToken", encToken)

	return tokenSource, encToken, true, "", ""
}

// WebAppTokenCheck :
func WebAppTokenCheck(db *gorm.DB, pTkn string) (bmlmafiacommon.WebAppTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlmafiacommon.WebAppTokenInfo
	)

	if len(pTkn) > 0 {
		// 값이 존재하면 복호화
		aesDecVal, aesErr := Ase256cbcDec(pTkn[1:], bcnmafiacommon.AesKey)
		if strings.Compare(aesErr, "err") == 0 {
			return tokenInfo, false, "", ""
		}

		// 보안토큰 문자열 구조체 변환
		tokenInfo, resultFlag, errCd, errMsg := TokenInfoSplit(aesDecVal)
		if !resultFlag {
			PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck-->resultFlag", resultFlag)
			PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck-->errCd", errCd)
			PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck-->errMsg", errMsg)
			return tokenInfo, false, errCd, errMsg
		}

		// 토큰 유효기간 체크
		srvrTime, _ := GetSrvrTime(db)
		curTimeUTC := srvrTime.UTC().Add(time.Hour * 9)
		tokenTimeStamp, err := time.Parse(bcncommon.TimeFormatMili, tokenInfo.TokenTimeStamp)
		if err != nil {
			PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck->tokenTimeStamp : ", tokenTimeStamp)
			PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck->tokenTimeStamp-->err : ", err)
			return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		tokenTimeStampUTC := tokenTimeStamp.UTC()
		tokenTimeStampUTCGap := curTimeUTC.Sub(tokenTimeStampUTC)
		PrintLog(bcncommon.SystemLogDebug, "WebAppTokenCheck->time.Since(tokenTimeStampUTCGap) : ", time.Since(tokenTimeStampUTC))
		PrintLog(bcncommon.SystemLogDebug, "WebAppTokenCheck->tokenTimeStampUTCGap : ", tokenTimeStampUTCGap)
		PrintLog(bcncommon.SystemLogDebug, "WebAppTokenCheck->tokenTimeStampUTCGap.Hours() : ", tokenTimeStampUTCGap.Hours())

		var redisTokenInfo bmlmafiacommon.RedisTokenInfo
		redisTokenInfoData := &redisTokenInfo
		rClient := RedisInit()
		defer rClient.Close()

		//// 24시간 만료 체크  24, 1440
		//if tokenTimeStampUTCGap > 0 {
		//
		//	// 토큰 삭제
		//	err = rClient.DelKey(pTkn)
		//	if err != nil {
		//		PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck-->redisTokenInfoData", err.Error())
		//		PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck->rClient.DelKey(pTkn) : ", pTkn)
		//	}
		//
		//	return tokenInfo, false, bcncommon.E000100002, bcncommon.E000100002Msg
		//}

		// Redis 보안토큰 조회
		err = rClient.GetKey(pTkn, redisTokenInfoData)
		if err != nil {
			PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck-->redisTokenInfoData", err.Error())
			PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck->rrClient.GetKey(pTkn, redisTokenInfoData) : ", pTkn)
			return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		if len(redisTokenInfo.TokenInfo) > 0 {
			return tokenInfo, true, "", ""
		} else {
			PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck-->len(redisTokenInfo.TokenInfo) > 0", "토큰 정보 없음")
			return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
	} else {
		PrintLog(bcncommon.SystemLogError, "WebAppTokenCheck-->len(pTkn) > 0", "토큰 정보 없음")
		return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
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
func MakeMngToken(db *gorm.DB, pAdmnNo string, pAdmnRegId string, pAdmnCntnIp string, pAuthGrpCd string) (string, string, bool, string, string) {

	var (
		tokenSource string = ""
		encToken    string = ""
	)

	var byteBuff bytes.Buffer
	byteBuff.WriteString(pAdmnNo) //관리자번호[0]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pAdmnRegId) //관리자등록ID[1]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pAdmnCntnIp) //관리자접속IP[2]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pAuthGrpCd) //권한그룹코드[3]
	byteBuff.WriteString("||")
	byteBuff.WriteString(GetSessionTime(bcncommon.TimeFormatMili)) //timestamp[4]
	byteBuff.WriteString("||")
	byteBuff.WriteString("nil")
	byteBuff.WriteString("||")
	tokenSource = byteBuff.String()
	byteBuff.Reset()
	encToken = Ase256cbcEnc(tokenSource, bcnmafiacommon.MngAesKey)

	PrintLog(bcncommon.SystemLogDebug, "MakeToken-->tokenSource", tokenSource)
	PrintLog(bcncommon.SystemLogDebug, "MakeToken-->encToken", encToken)

	return tokenSource, encToken, true, "", ""
}

// MngTokenCheck :
func MngTokenCheck(db *gorm.DB, pTkn string) (bmlmafiamngcommon.MngTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlmafiamngcommon.MngTokenInfo
	)

	if len(pTkn) > 0 {
		// 값이 존재하면 복호화
		aesDecVal, aesErr := Ase256cbcDec(pTkn, bcnmafiacommon.MngAesKey)
		if strings.Compare(aesErr, "err") == 0 {
			return tokenInfo, false, "", ""
		}

		// 보안토큰 문자열 구조체 변환
		tokenInfo, resultFlag, errCd, errMsg := MngTokenInfoSplit(aesDecVal)
		if !resultFlag {
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->resultFlag", resultFlag)
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->errCd", errCd)
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->errMsg", errMsg)
			return tokenInfo, false, errCd, errMsg
		}

		// Redis 보안토큰 조회
		var redisTokenInfo bmlmafiacommon.RedisTokenInfo
		redisTokenInfoData := &redisTokenInfo
		rClient := RedisInit()
		defer rClient.Close()
		err := rClient.GetKey(pTkn, redisTokenInfoData)
		if err != nil {
			PrintLog(bcncommon.SystemLogInfo, "WebAppTokenCheck-->redisTokenInfoData", err.Error())
			return tokenInfo, false, "", ""
		}

		if len(redisTokenInfo.TokenInfo) > 0 {
			return tokenInfo, true, "", ""
		} else {
			return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
	} else {
		return tokenInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

}

// MngTokenInfoSplit : 토큰 split 처리하여 구조체로 리턴
func MngTokenInfoSplit(pToken string) (bmlmafiamngcommon.MngTokenInfo, bool, string, string) {
	var tokenInfo bmlmafiamngcommon.MngTokenInfo

	spltVal := strings.Split(pToken, "||")
	tokenInfo.TokenAdmnNo = strings.TrimSpace(spltVal[0])
	tokenInfo.TokenAdmnRegId = strings.TrimSpace(spltVal[1])
	tokenInfo.TokenAdmnCntnIp = strings.TrimSpace(spltVal[2])
	tokenInfo.TokenAuthGrpCd = strings.TrimSpace(spltVal[3])
	tokenInfo.TokenTimeStamp = strings.TrimSpace(spltVal[4])
	tokenTime, err := time.Parse(bcncommon.TimeFormatMili, tokenInfo.TokenTimeStamp)
	if err != nil {
		return tokenInfo, false, "", err.Error()
	}
	tokenInfo.TokenTimeGap = tokenTime.Sub(time.Now())

	return tokenInfo, true, "", ""
}

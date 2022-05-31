package utility

import (
	"bytes"

	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
)

// MakeToken : pTknType(토큰타입), pCntnDvCd(접속구분코드), pMmbSocCertCd(회원소셜인증코드), pMmbNo(회원번호), pMmbRegID(회원등록ID), pMmbCntnIP(회원접속IP), pUDID(앱UDID)
func MakeToken(db *gorm.DB, pTknType string, pCntnDvCd string, pMmbSocCertCd string, pMmbNo string, pMmbRegID string, pMmbCntnIP string, pUDID string) (string, string, bool, string, string) {

	var (
		tokenSource string = ""
		encToken    string = ""
	)

	switch pCntnDvCd {
	case "CM00500001":
		pCntnDvCd = "A"
	case "CM00500002":
		pCntnDvCd = "W"
	case "CM00500003":
		pCntnDvCd = "M"
	default:
	}

	var byteBuff bytes.Buffer
	byteBuff.WriteString(pTknType) //토큰타입[0]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pCntnDvCd) //접속구분코드[1]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbSocCertCd) //회원소셜인증코드[2]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbNo) //회원번호[6]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbRegID) //회원등록ID[7]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pMmbCntnIP) //회원접속IP[9]
	byteBuff.WriteString("||")
	byteBuff.WriteString(pUDID) //앱UDID[10]
	byteBuff.WriteString("||")
	byteBuff.WriteString(GetCurTime(bcncommon.TimeFormatMili)) //timestamp[11]
	byteBuff.WriteString("||")
	byteBuff.WriteString("nil")
	byteBuff.WriteString("||")
	tokenSource = byteBuff.String()
	byteBuff.Reset()
	encToken = pTknType + Ase256cbcEnc(tokenSource, bcncommon.AesKey)

	PrintLog(bcncommon.SystemLogInfo, "MakeToken-->tokenSource", tokenSource)
	PrintLog(bcncommon.SystemLogInfo, "MakeToken-->encToken", encToken)

	return tokenSource, encToken, true, "", ""
}

// WebAppTokenCheck :
func WebAppTokenCheck(db *gorm.DB, pTkn string) (bmlcommon.WebAppTokenInfo, bool, string, string) {
	var (
		tokenInfo bmlcommon.WebAppTokenInfo
		// resultFlag bool   = false
		// errCd      string = ""
		// errMsg     string = ""
	)

	if len(pTkn) > 0 {

		return tokenInfo, true, "", ""
	} else {
		return tokenInfo, false, "", ""
	}
}

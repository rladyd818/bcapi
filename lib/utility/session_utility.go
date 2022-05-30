package utility

import (
	"gorm.io/gorm"

	bmlcommon "bcapi/com/bizmodels/common"
)

// MakeToken : pTknType(토큰타입), pCntnSysCd(접속시스템구분코드), pCntnDvCd(접속구분코드), pCoopcoPara(제휴사파라메터), pMmbDvCd(회원구분코드), pLgnDvCd(로그인구분코드), pMmbNo(회원번호), pMmbRegID(회원등록ID), pMmbCntnIP(회원접속IP), pUDID(앱UDID)
func MakeToken(db *gorm.DB, pTknType string, pCntnSysCd string, pCntnDvCd string, pCoopcoPara string, pMmbDvCd string, pLgnDvCd string, pMmbNo string, pMmbRegID string, pMmbCntnIP string, pUDID string) (string, string, bool, string, string) {

	var (
		// coopcoRegID string = ""
		// mmbStCd     string = "STNC"
		tokenSource string = ""
		encToken    string = ""
	)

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

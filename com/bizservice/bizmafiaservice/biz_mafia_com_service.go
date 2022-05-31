package bizmafiaservice

import (
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	"bcapi/lib/utility"
)

func init() {
}

// DummyFunction : 더미 함수 : 삭제 예정
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func DummyFunction(db *gorm.DB) (bool, string, string) {
	return true, "", ""
}

// AppSessTknCre : 앱 세션 토큰 생성
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func AppSessTknCre(db *gorm.DB, pAppSessTknReqInfo bmlmafiacommon.AppSessTknReqInfo) (bool, string, string) {

	// 토큰 생성
	// pTknType(토큰타입), --> Public(B) : 최초 접속,  Private(P) : 로그인, Security(S) : 결제,간편결제등록
	// pCntnDvCd(접속구분코드), -->
	// pLgnDvCd(로그인구분코드), -->
	// pMmbNo(회원번호), -->
	// pMmbRegID(회원등록ID), -->
	// pMmbCntnIP(회원접속IP), -->
	// pUDID(앱UDID) -->
	token, encToken, resultVal, errCd, errMsg := utility.MakeToken(db, "B", pAppSessTknReqInfo.CntnDvCd, "", "", "", pAppSessTknReqInfo.CntnIp, pAppSessTknReqInfo.Udid)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

	return true, "", ""
}

package bizmafiaservice

import (
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	dbmlmember "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
)

func init() {
}

// DummyFunction : 더미 함수 : 삭제 예정
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func DummyFunction(db *gorm.DB) (bool, string, string) {
	return true, "", ""
}

// AppSessTknCre : 앱 세션 토큰 생성
// @Summary :
// @Description :
// @Param db *gorm.DB, pAppSessTknReqInfo bmlmafiacommon.AppSessTknReqInfo
// @Return bool, string, string
func AppSessTknCre(db *gorm.DB, pAppSessTknReqInfo bmlmafiacommon.AppSessTknReqInfo) (bool, string, string, bmlmafiacommon.AppSessTknReplyInfo) {
	var (
		appSessTknReplyInfo bmlmafiacommon.AppSessTknReplyInfo
		mmbMbleMchryInfo    dbmlmember.MmbMbleMchryInfo
		mmbDvicCnt          int64 = 0
	)

	// 회원 디바이스 정보 존재 체크
	db.Table("mmb_dvic").Where("udid = ?", pAppSessTknReqInfo.Udid).Count(&mmbDvicCnt)

	// 앱 디바이스 정보 등록
	if mmbDvicCnt == 0 {
		srvrTime, _ := utility.GetSrvrTime(db)
		newMmbMbleMchryInfo := dbmlmember.MmbMbleMchryInfo{
			Udid:          pAppSessTknReqInfo.Udid,
			MmbRegID:      "",
			MbleMchryStCd: "DV00200001",
			OsDvCd:        pAppSessTknReqInfo.MbleOsCd,
			OsInfo:        pAppSessTknReqInfo.OsVer,
			PushID:        pAppSessTknReqInfo.PushId,
			CntnIP:        pAppSessTknReqInfo.CntnIp,
			Instdd:        srvrTime,
			Modd:          srvrTime,
		}

		if err := db.Create(&newMmbMbleMchryInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, "AppSessTknCre-->newMmbMbleMchryInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
		}
	} else {
		// 앱 디바이스 정보 조회
		d1 := db.Where("udid = ?", pAppSessTknReqInfo.Udid)
		if err := d1.Find(&mmbMbleMchryInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
		}
	}

	// 앱 버전 정보 조회
	d2 := db.Where("mble_os_cd = ?", pAppSessTknReqInfo.Udid)
	d2 = db.Where("app_ver = ?", pAppSessTknReqInfo.AppVer)
	if err := d2.Find(&mmbMbleMchryInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
	}

	// 토큰 생성
	// pTknType(토큰타입), --> Public(B) : 최초 접속,  Private(P) : 로그인, Security(S) : 보안 적용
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

	// 토큰 저장
	rClient := utility.RedisInit()
	defer rClient.Close()
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:       token,
		RsaPrivateKey:   "",
		RsaPublicKey:    "",
		AppRsaPublicKey: "",
		SessionAesKey:   "",
	}
	err := rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
	if err != nil {
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
	}

	appSessTknReplyInfo.SessTkn = encToken
	appSessTknReplyInfo.UpdateCd = "AP00300001"
	appSessTknReplyInfo.LnkCd = ""
	appSessTknReplyInfo.LnkScrnCd = ""
	appSessTknReplyInfo.NotcCtt = ""
	appSessTknReplyInfo.LnkUrl = ""

	return true, "", "", appSessTknReplyInfo
}

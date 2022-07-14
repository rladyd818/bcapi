package bizmafiaservice

import (
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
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
func AppSessTknCre(db *gorm.DB, pAppSessTknReqInfo *bmlmafiacommon.AppSessTknReqInfo) (bool, string, string, bmlmafiacommon.AppSessTknReplyInfo) {
	var (
		appSessTknReplyInfo bmlmafiacommon.AppSessTknReplyInfo
		appVerInfo          dbmlmafiacommon.AppVerInfo
		mmbDvic             dbmlmafiamem.MmbDvic
		mmbDvicCnt          int64 = 0
	)

	// 회원 디바이스 정보 존재 체크
	db.Table("mmb_dvic").Where("udid = ?", pAppSessTknReqInfo.Udid).Count(&mmbDvicCnt)

	// 회원 디바이스 정보 등록
	if mmbDvicCnt == 0 {
		newMmbDvic := dbmlmafiamem.MmbDvic{
			MmbRegId: "",
			Udid:     pAppSessTknReqInfo.Udid,
			MbleOsCd: pAppSessTknReqInfo.MbleOsCd,
			OsVer:    pAppSessTknReqInfo.OsVer,
			DvicStCd: "DV00200001",
			PushId:   pAppSessTknReqInfo.PushId,
		}

		if err := db.Create(&newMmbDvic).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, "AppSessTknCre-->newMmbMbleMchryInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
		}
	} else {
		// 회원 디바이스 정보 조회
		d1 := db.Where("udid = ?", pAppSessTknReqInfo.Udid)
		if err := d1.Find(&mmbDvic).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
		}
	}

	// 앱 버전 정보 조회
	d2 := db.Where("mble_os_cd = ?", pAppSessTknReqInfo.MbleOsCd)
	d2 = db.Where("app_ver = ?", pAppSessTknReqInfo.AppVer)
	if err := d2.Find(&appVerInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
	}

	// 토큰 생성
	// pTknType(토큰타입), --> Public(b) : 최초 접속,  Private(p) : 로그인, Security(s) : 보안 적용
	// pCntnDvCd(접속구분코드), -->
	// pLgnDvCd(로그인구분코드), -->
	// pMmbNo(회원번호), -->
	// pMmbRegID(회원등록ID), -->
	// pMmbCntnIP(회원접속IP), -->
	// pUDID(앱UDID) -->
	token, encToken, resultVal, errCd, errMsg := utility.MakeToken(db, "b", pAppSessTknReqInfo.CntnDvCd, "", "", "", pAppSessTknReqInfo.CntnIp, pAppSessTknReqInfo.Udid)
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

// GetMmbInfo : 회원 정보 조회
// @Summary :
// @Description :
// @Paramdb *gorm.DB, pTokenMmbRegID string, pMmbNo string
// @Return bool, string, string, bmlmafiamem.MmbInfo
func GetMmbInfo(db *gorm.DB, pTokenMmbRegID string, pMmbNo string) (bool, string, string, bmlmafiamem.MmbInfo) {
	var (
		mmbInfo bmlmafiamem.MmbInfo
	)

	if len(pTokenMmbRegID) > 0 && len(pMmbNo) > 0 {
		dMmbInfo := db.Select(`
					mi.mmb_reg_id,
					mi.mmb_st_cd,
					cc1.com_cd_nm as mmb_st_nm,
					mi.mmb_no,
					mi.nick,
					mi.st_msg,
					mi.korn_nm,
					mi.eng_nm,
					mi.birthdt,
					mi.gndr_cd,
					cc2.com_cd_nm as gndr_nm,
					mi.eml,
					mi.cphone_cnty_no,
					mi.cphone_no,
					mi.pin_no,
					mi.mmb_grd_cd,
					cc3.com_cd_nm as mmb_grd_nm,
					mi.prof_nft_crd_reg_id,
					mi.act_info_rlse_yn,
					mi.ntrydt,
					mi.wtddt,
					mi.inactdt,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn,
					mi.all_coment_notc_yn
				`)
		dMmbInfo = dMmbInfo.Table(`(SELECT
					mmb_reg_id,
					mmb_st_cd,
					mmb_no,
					nick,
					st_msg,
					korn_nm,
					eng_nm,
					birthdt,
					gndr_cd,
					eml,
					cphone_cnty_no,
					cphone_no,
					pin_no,
					mmb_grd_cd,
					prof_nft_crd_reg_id,
					act_info_rlse_yn,
					ntrydt,
					wtddt,
					inactdt,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn,
					all_coment_notc_yn
		FROM mmb_info
		WHERE mmb_reg_id = ?) mi`, pTokenMmbRegID)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")
		dMmbInfo = dMmbInfo.Where("mi.mmb_no = ?", pMmbNo)

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartReg-->mmbInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
		}
	} else if len(pTokenMmbRegID) > 0 && len(pMmbNo) == 0 {
		dMmbInfo := db.Select(`
					mi.mmb_reg_id,
					mi.mmb_st_cd,
					cc1.com_cd_nm as mmb_st_nm,
					mi.mmb_no,
					mi.nick,
					mi.st_msg,
					mi.korn_nm,
					mi.eng_nm,
					mi.birthdt,
					mi.gndr_cd,
					cc2.com_cd_nm as gndr_nm,
					mi.eml,
					mi.cphone_cnty_no,
					mi.cphone_no,
					mi.pin_no,
					mi.mmb_grd_cd,
					cc3.com_cd_nm as mmb_grd_nm,
					mi.prof_nft_crd_reg_id,
					mi.act_info_rlse_yn,
					mi.ntrydt,
					mi.wtddt,
					mi.inactdt,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn,
					mi.all_coment_notc_yn
				`)
		dMmbInfo = dMmbInfo.Table(`(SELECT
					mmb_reg_id,
					mmb_st_cd,
					mmb_no,
					nick,
					st_msg,
					korn_nm,
					eng_nm,
					birthdt,
					gndr_cd,
					eml,
					cphone_cnty_no,
					cphone_no,
					pin_no,
					mmb_grd_cd,
					prof_nft_crd_reg_id,
					act_info_rlse_yn,
					ntrydt,
					wtddt,
					inactdt,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn,
					all_coment_notc_yn
		FROM mmb_info
		WHERE mmb_reg_id = ?) mi`, pTokenMmbRegID)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartReg-->mmbInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
		}
	} else if len(pTokenMmbRegID) == 0 && len(pMmbNo) > 0 {
		dMmbInfo := db.Select(`
					mi.mmb_reg_id,
					mi.mmb_st_cd,
					cc1.com_cd_nm as mmb_st_nm,
					mi.mmb_no,
					mi.nick,
					mi.st_msg,
					mi.korn_nm,
					mi.eng_nm,
					mi.birthdt,
					mi.gndr_cd,
					cc2.com_cd_nm as gndr_nm,
					mi.eml,
					mi.cphone_cnty_no,
					mi.cphone_no,
					mi.pin_no,
					mi.mmb_grd_cd,
					cc3.com_cd_nm as mmb_grd_nm,
					mi.prof_nft_crd_reg_id,
					mi.act_info_rlse_yn,
					mi.ntrydt,
					mi.wtddt,
					mi.inactdt,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn,
					mi.all_coment_notc_yn
				`)
		dMmbInfo = dMmbInfo.Table(`(SELECT
					mmb_reg_id,
					mmb_st_cd,
					mmb_no,
					nick,
					st_msg,
					korn_nm,
					eng_nm,
					birthdt,
					gndr_cd,
					eml,
					cphone_cnty_no,
					cphone_no,
					pin_no,
					mmb_grd_cd,
					prof_nft_crd_reg_id,
					act_info_rlse_yn,
					ntrydt,
					wtddt,
					inactdt,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn,
					all_coment_notc_yn
		FROM mmb_info
		WHERE mmb_no = ?) mi`, pMmbNo)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartReg-->mmbInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, mmbInfo
		}
	}

	return true, "", "", mmbInfo
}

// MmbGrdRnw : 회원정보 테이블의 회원등급코드와 회원 가입 카르텔 테이블의 카르텔 회원 등급코드를 업데이트한다.
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return bool, string, string
func MmbGrdRnw(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo) (bool, string, string) {

	resultFlag, errCd, errMsg, mmbGrdCd := GetMmbGrdCd(db, pMmbInfo)

	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "MmbGrdRnw-->GetMmbGrdCd", errMsg)
		return false, errCd, errMsg
	}

	// 회원정보테이블의 회원등급 업데이트
	dbMmbInfo := db.Model(&dbmlmafiamem.MmbInfo{}).Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Updates(map[string]interface{}{"mmb_grd_cd": mmbGrdCd.MmbGrdCd})
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbGrdRnw-->Updates", err.Error())
		return false, "", ""
	}

	// 가입중인 카르텔 리스트중에 등급 변화가 있는 것만 가져옴
	var mmbNtryCart []dbmlmafiacart.MmbNtryCart
	dbMmbNtryCart := db.Model(&dbmlmafiacart.MmbNtryCart{})
	dbMmbNtryCart = dbMmbNtryCart.Select("cart_reg_id, cart_mmb_grd_cd")
	dbMmbNtryCart = dbMmbNtryCart.Where("mmb_reg_id = ? AND cart_mmb_grd_cd != ?", pMmbInfo.MmbRegId, mmbGrdCd.CartMmbGrdCd)
	dbMmbNtryCart = dbMmbNtryCart.Scan(&mmbNtryCart)
	if err := dbMmbNtryCart.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbGrdRnw-->Scan", err.Error())
		return false, "", ""
	}

	// 회원가입카르텔 테이블에 업데이트
	for _, usrCartInfo := range mmbNtryCart {
		dbMmbNtryCartUpdate := db.Model(&dbmlmafiacart.MmbNtryCart{})
		dbMmbNtryCartUpdate = dbMmbNtryCartUpdate.Where("mmb_reg_id = ? AND cart_reg_id = ?", pMmbInfo.MmbRegId, usrCartInfo.CartRegId)
		dbMmbNtryCartUpdate = dbMmbNtryCartUpdate.Updates(map[string]interface{}{"cart_mmb_grd_cd": mmbGrdCd.CartMmbGrdCd})
		if err := dbMmbNtryCartUpdate.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbGrdRnw-->Updates", err.Error())
			return false, "", ""
		}
	}

	return true, "", ""
}

// GetMmbGrdCd : 현재 소지중인 카드를 확인하여 회원정보 테이블의 회원등급코드와 회원가입카르텔 테이블의 카르텔 회원 등급코드를 계산하여 반환한다
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlcommon.MmbGrdCd
func GetMmbGrdCd(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo) (bool, string, string, bmlcommon.MmbGrdCd) {

	cardGroup := []map[string]interface{}{}

	// A등급카드와 일반등급카드인 것만 그룹화함
	dbNftCrd := db.Select("nft_crd_grd_cd, COUNT(nft_crd_grd_cd) as cnt")
	dbNftCrd = dbNftCrd.Table("nft_crd")
	dbNftCrd = dbNftCrd.Where("cur_ownr_mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbNftCrd = dbNftCrd.Group("nft_crd_grd_cd")
	dbNftCrd = dbNftCrd.Scan(&cardGroup)
	if err := dbNftCrd.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbGrdRnw-->Scan", err.Error())
		return false, "", "", bmlcommon.MmbGrdCd{}
	}

	serializedArray := make([]int64, 4)
	for _, mmbInfo := range cardGroup {
		grdCd := mmbInfo["nft_crd_grd_cd"].(string)
		cnt := mmbInfo["cnt"].(int64)

		switch grdCd {
		case "NF00200003": // A
			serializedArray[0] = cnt
		case "NF00200004": // 일반
			serializedArray[1] = cnt
		}
	}

	mmbGrdCd := bmlcommon.MmbGrdCd{
		MmbGrdCd:     "MB00700003", // 시민
		CartMmbGrdCd: "CA00400005", // 시민
	}

	if serializedArray[1] > 0 && serializedArray[1] >= 4 {
		// A등급 + 일반 4개
		mmbGrdCd.MmbGrdCd = "MB00700001"     // 카포
		mmbGrdCd.CartMmbGrdCd = "CA00400003" // 카포
	} else if serializedArray[1] >= 4 {
		// 일반 4개
		mmbGrdCd.MmbGrdCd = "MB00700001"     // 카포
		mmbGrdCd.CartMmbGrdCd = "CA00400003" // 카포
	} else if serializedArray[1] > 0 && serializedArray[1] < 4 {
		// 일반 1~3
		mmbGrdCd.MmbGrdCd = "MB00700002"     // 갱스터
		mmbGrdCd.CartMmbGrdCd = "CA00400004" // 갱스터
	}

	return true, "", "", mmbGrdCd
}

// MmbInfoInq : 회원정보조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbInfoReq *bmlmafiacommon.MmbInfoReq) (bool, string, string, bmlmafiacommon.MmbInfoReply) {
	var mmbInfoReply bmlmafiacommon.MmbInfoReply

	subQuery1 := db.Select("COUNT(cp.cart_post_reg_id)").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart_brd cb ON mnc.cart_reg_id = cb.cart_reg_id AND mnc.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pMmbInfoReq.CartNo)
	subQuery1 = subQuery1.Joins("INNER JOIN cart_post cp ON cb.cart_brd_reg_id = cp.cart_post_reg_id AND cp.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbMmbInfo := db.Select("mi.mmb_no, nci.img_logic_path, mi.nick, mi.st_msg, mnc.vist_tcnt, (?) AS cc", subQuery1).Table("mmb_info mi")
	dbMmbInfo = dbMmbInfo.Joins("INNER JOIN nft_crd nc ON mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id and mi.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbMmbInfo = dbMmbInfo.Joins("INNER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	dbMmbInfo = dbMmbInfo.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id and mnc.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pMmbInfoReq.CartNo)
	row := dbMmbInfo.Row()

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfoInq-->Row", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiacommon.MmbInfoReply{}
	}

	err := row.Scan(&mmbInfoReply.MmbNo, &mmbInfoReply.ProfNftCrdImg, &mmbInfoReply.Nick, &mmbInfoReply.StMsg, &mmbInfoReply.VstCnt, &mmbInfoReply.WrtgAtclCnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfoInq-->Scan", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiacommon.MmbInfoReply{}
	}

	subQuery2 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
	dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
	dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery2)
	dbCncrnSphr = dbCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbCncrnSphr = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList)
	if dbCncrnSphr.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfo-->Select", dbCncrnSphr.Error.Error())
		return false, "", "", bmlmafiacommon.MmbInfoReply{}
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if mmbInfoReply.CncrnSphrList == nil {
		mmbInfoReply.CncrnSphrList = make([]bmlmafiacommon.CncrnSphrList, 0)
	}

	return true, "", "", mmbInfoReply
}

// MmbNtryCartListInq : 회원가입카르텔목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbNtryCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbNtryCartListReq *bmlmafiacommon.MmbNtryCartListReq) (bool, string, string, bmlmafiacommon.MmbNtryCartListReply) {
	var mmbNtryCartListReply bmlmafiacommon.MmbNtryCartListReply

	offset := (pMmbNtryCartListReq.PageNo - 1) * pMmbNtryCartListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pMmbNtryCartListReq.PageNo, PageSize: pMmbNtryCartListReq.Pagerecnum, Sort: "mnc.ntry_aprdt ASC"}
	db.Select("mnc.cart_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("mnc.mmb_reg_id = ? and mnc.cart_ntry_st_cd = 'CA003000004'", pMmbInfo.MmbRegId).Count(&pageInfo.TotalRows)

	dbMmbNtryCartList := db.Scopes(utility.Paginate(&pageInfo))
	dbMmbNtryCartList = dbMmbNtryCartList.Select("c.cart_no, c.cart_nm, ci.img_logic_path").Table("cart c").Joins("INNER JOIN cart_img ci ON ci.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
	dbMmbNtryCartList = dbMmbNtryCartList.Joins("INNER JOIN mmb_ntry_cart mnc ON mnc.cart_reg_id = c.cart_reg_id AND mnc.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbMmbNtryCartList = dbMmbNtryCartList.Scan(&mmbNtryCartListReply.CartSrchRslt)

	if dbMmbNtryCartList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbNtryCartListInq-->Select", dbMmbNtryCartList.Error.Error())
		return false, "", "", bmlmafiacommon.MmbNtryCartListReply{}
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbNtryCartListInq-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiacommon.MmbNtryCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if mmbNtryCartListReply.CartSrchRslt == nil {
		mmbNtryCartListReply.CartSrchRslt = make([]bmlmafiacommon.CartSrchRslt, 0)
	}

	mmbNtryCartListReply.PageInfo.BefPage = pageInfo.PrevPage
	mmbNtryCartListReply.PageInfo.NextPage = pageInfo.NextPage
	mmbNtryCartListReply.PageInfo.Page = pageInfo.Page
	mmbNtryCartListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
	mmbNtryCartListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return true, "", "", mmbNtryCartListReply
}

// FrndAdd : 친구추가
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FrndAdd(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndAddInfoReq *bmlmafiacommon.FrndAddInfoReq) (bool, string, string) {
	return true, "", ""
}

// FrndDel : 친구삭제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FrndDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndDelInfoReq *bmlmafiacommon.FrndDelInfoReq) (bool, string, string) {
	return true, "", ""
}

// MmbBlk : 회원차단
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbBlk(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbBlkInfoReq *bmlmafiacommon.MmbBlkInfoReq) (bool, string, string) {
	return true, "", ""
}

// FrndNpotNotcSettp : 친구새글알림설정
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FrndNpotNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndNpotNotcReq *bmlmafiacommon.FrndNpotNotcReq) (bool, string, string) {
	return true, "", ""
}

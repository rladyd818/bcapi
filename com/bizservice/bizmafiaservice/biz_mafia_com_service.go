package bizmafiaservice

import (
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	"bcapi/lib/polygonsdk/polygonsdkservice"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"

	"github.com/ethereum/go-ethereum"
	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/ethereumsdk/smartcontract/reapchain"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
)

func init() {
}

// DummyFunction : 더미 함수 : 삭제 예정
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func DummyFunction() (bool, string, string) {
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
		lgnMainSettp        dbmlmafiacommon.LgnMainSettp
	)

	// sqlDB, err := db.DB()
	// if err != nil {
	//	log.Println("Database sqlDB  Error :", err)
	//	panic(err)
	// }
	//
	// utility.PrintLog(nil, bcncommon.SystemLogInfo, "AppSessTknCre-->sqlDB.Stats()", sqlDB.Stats())

	// 예전에 '앱'(1)에서 사용하지만 '모바일 웹'(3)으로 구분코드로 요청하는 경우가 있었어서 저 예외처리가 있었는데 앱, 웹, 모바일웹 구분하는게 보장된다면 저 예외처리를 제거
	// // UDID와 PUSH ID 가 같을 경우 웹으로 인식하고 접속구분을 모바일웹 접속으로 강제 변경
	// if strings.Compare(pAppSessTknReqInfo.Udid, pAppSessTknReqInfo.PushId) == 0 {
	//	pAppSessTknReqInfo.CntnDvCd = "CM00500003"
	// }

	// 앱 접속 시 디바이스 정보 처리
	if strings.Compare(pAppSessTknReqInfo.CntnDvCd, "CM00500001") == 0 {

		var (
			appVerInfo dbmlmafiacommon.AppVerInfo
			mmbDvic    dbmlmafiamem.MmbDvic
			udid       string
		)

		if pAppSessTknReqInfo.MbleOsCd != bcnmafiamem.MblOsAnd && pAppSessTknReqInfo.MbleOsCd != bcnmafiamem.MblOsApl {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "AppSessTknCre", "invalid MbleOsCd: ", pAppSessTknReqInfo.MbleOsCd)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
		}

		// 회원 디바이스 정보 존재 체크
		db.Select("udid").Table("mmb_dvic").Where("udid = ?", pAppSessTknReqInfo.Udid).Limit(1).Find(&udid)

		// 회원 디바이스 정보 등록
		if len(udid) == 0 {
			newMmbDvic := dbmlmafiamem.MmbDvic{
				MmbRegId: "",
				Udid:     pAppSessTknReqInfo.Udid,
				MbleOsCd: pAppSessTknReqInfo.MbleOsCd,
				OsVer:    pAppSessTknReqInfo.OsVer,
				DvicStCd: "AP00400001",
				PushId:   pAppSessTknReqInfo.PushId,
				AppVer:   pAppSessTknReqInfo.AppVer,
			}

			if err := db.Create(&newMmbDvic).Error; err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogInfo, "AppSessTknCre-->newMmbMbleMchryInfo", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
			}
		} else {
			// 회원 디바이스 정보 조회
			d1 := db.Where("udid = ?", pAppSessTknReqInfo.Udid)
			if err := d1.Find(&mmbDvic).Error; err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
			}

			// 앱 버전 정보 없을 경우 수집
			// srvrTime, _ = utility.GetSrvrTime(db)
			// if len(mmbDvic.AppVer) <= 0 {
			//	dMmbDvic := db.Table("mmb_dvic").Where("mmb_reg_id = ?", mmbDvic.MmbRegId).Where("udid = ?", mmbDvic.Udid)
			//	err = dMmbDvic.Updates(map[string]interface{}{
			//		"os_ver":   pAppSessTknReqInfo.OsVer,
			//		"moddt": srvrTime,
			//	}).Error
			//	if err != nil {
			//		utility.PrintLog(nil, bcncommon.SystemLogError, "AppSessTknCre-->update mmb_dvic", err.Error())
			//		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
			//	}
			// }

		}

		// 앱 버전 정보 조회
		d2 := db.Where("mble_os_cd = ?", pAppSessTknReqInfo.MbleOsCd)
		d2 = db.Where("app_ver = ?", pAppSessTknReqInfo.AppVer)
		if err := d2.Find(&appVerInfo).Error; err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
		}

		appSessTknReplyInfo.AppExecCd = appVerInfo.AppExecCd
		appSessTknReplyInfo.UpdateCd = appVerInfo.UpdateCd
		appSessTknReplyInfo.LnkCd = appVerInfo.LnkCd
		appSessTknReplyInfo.LnkScrnCd = appVerInfo.LnkScrnCd
		appSessTknReplyInfo.NotcCtt = appVerInfo.NotcCtt
		appSessTknReplyInfo.LnkUrl = appVerInfo.LnkUrl
	}

	// 토큰 생성
	// pTknType(토큰타입), --> Public(b) : 최초 접속,  Private(p) : 로그인, Security(s) : 보안 적용
	// pCntnDvCd(접속구분코드), -->
	// pLgnDvCd(로그인구분코드), -->
	// pMmbNo(회원번호), -->
	// pMmbRegID(회원등록ID), -->
	// pMmbCntnIP(회원접속IP), -->
	// pUDID(앱UDID) -->
	token, encToken, sessHr, resultVal, errCd, errMsg := utility.MakeToken(db, "b", pAppSessTknReqInfo.CntnDvCd, "", "", "", pAppSessTknReqInfo.CntnIp, pAppSessTknReqInfo.Udid, pAppSessTknReqInfo.MbleOsCd, "")
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->sessHr", sessHr)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

	// 토큰 저장
	rClient := utility.RedisInit()
	defer rClient.Close()
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:       token,
		RsaPrivateKey:   "",
		RsaPublicKey:    "",
		AppRsaPublicKey: "",
		SessionAesKey:   "",
		CurCntnHr:       sessHr,
	}
	err := rClient.SetKey(encToken, &newRedisTokenInfo, 0) // time.Minute*1
	if err != nil {
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
	}

	appSessTknReplyInfo.SessTkn = encToken

	// 메인 링크 화면 정보 조회
	d3 := db.Where("cntn_dv_cd = ?", pAppSessTknReqInfo.CntnDvCd)
	if err := d3.Find(&lgnMainSettp).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
	}

	appSessTknReplyInfo.MainLnkScrnCd = lgnMainSettp.LnkScrnCd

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
					mi.gogl_otimp_ky,
					mi.chg_gogl_otimp_ky,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn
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
					gogl_otimp_ky,
					chg_gogl_otimp_ky,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn
		FROM mmb_info
		WHERE mmb_reg_id = ?) mi`, pTokenMmbRegID)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")
		dMmbInfo = dMmbInfo.Where("mi.mmb_no = ?", pMmbNo)

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bmlmafiamem.MmbInfo{MmbNo: pMmbNo}, bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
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
					mi.gogl_otimp_ky,
					mi.chg_gogl_otimp_ky,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn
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
					gogl_otimp_ky,
					chg_gogl_otimp_ky,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn
		FROM mmb_info
		WHERE mmb_reg_id = ?) mi`, pTokenMmbRegID)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bmlmafiamem.MmbInfo{MmbNo: pMmbNo}, bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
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
					mi.gogl_otimp_ky,
					mi.chg_gogl_otimp_ky,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn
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
					gogl_otimp_ky,
					chg_gogl_otimp_ky,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn
		FROM mmb_info
		WHERE mmb_no = ?) mi`, pMmbNo)
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
		dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
			utility.PrintLog(bmlmafiamem.MmbInfo{MmbNo: pMmbNo}, bcncommon.SystemLogError, "GetMmbInfo-->mmbInfo", err.Error())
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbGrdRnw-->GetMmbGrdCd", errMsg)
		return false, errCd, "회원등급과 회원가입 카르텔 등급 변경중에 오류가 발생했습니다."
	}

	// 회원등급의 변화가 있을 때
	if pMmbInfo.MmbGrdCd != mmbGrdCd.MmbGrdCd {
		// 회원정보테이블의 회원등급 업데이트
		dbMmbInfo := db.Model(&dbmlmafiamem.MmbInfo{}).Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Updates(map[string]interface{}{"mmb_grd_cd": mmbGrdCd.MmbGrdCd})
		if err := dbMmbInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbGrdRnw-->Updates", err.Error())
			return false, "", ""
		}
	}

	// 가입중인 카르텔 리스트중에 등급 변화가 있는 것만 가져옴
	var mmbNtryCart []dbmlmafiacart.MmbNtryCart
	dbMmbNtryCart := db.Model(&dbmlmafiacart.MmbNtryCart{})
	dbMmbNtryCart = dbMmbNtryCart.Select("cart_reg_id, cart_mmb_grd_cd")
	dbMmbNtryCart = dbMmbNtryCart.Where("mmb_reg_id = ? AND cart_mmb_grd_cd != ?", pMmbInfo.MmbRegId, mmbGrdCd.CartMmbGrdCd)
	dbMmbNtryCart = dbMmbNtryCart.Scan(&mmbNtryCart)
	if err := dbMmbNtryCart.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbGrdRnw-->Scan", err.Error())
		return false, "", ""
	}

	// 회원가입카르텔 테이블에 업데이트
	for _, usrCartInfo := range mmbNtryCart {
		dbMmbNtryCartUpdate := db.Model(&dbmlmafiacart.MmbNtryCart{})
		dbMmbNtryCartUpdate = dbMmbNtryCartUpdate.Where("mmb_reg_id = ? AND cart_reg_id = ?", pMmbInfo.MmbRegId, usrCartInfo.CartRegId)
		dbMmbNtryCartUpdate = dbMmbNtryCartUpdate.Updates(map[string]interface{}{"cart_mmb_grd_cd": mmbGrdCd.CartMmbGrdCd})
		if err := dbMmbNtryCartUpdate.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbGrdRnw-->Updates", err.Error())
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
func GetMmbGrdCd(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiacommon.MmbGrdCd) {

	var ret bmlmafiacommon.MmbGrdCd
	cardGroup := []map[string]interface{}{}

	// A등급카드와 일반등급카드인 것만 그룹화함
	dbNftCrd := db.Select("nft_crd_dv_cd, COUNT(nft_crd_dv_cd) as cnt")
	dbNftCrd = dbNftCrd.Table("nft_crd")
	dbNftCrd = dbNftCrd.Where("cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd IN('NF00100001', 'NF00100003')", pMmbInfo.MmbRegId)
	dbNftCrd = dbNftCrd.Group("nft_crd_dv_cd")
	dbNftCrd = dbNftCrd.Scan(&cardGroup)
	if err := dbNftCrd.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbGrdCd-->Scan", err.Error())
		return false, "", "", bmlmafiacommon.MmbGrdCd{}
	}

	var crdU, crdA, crdN int64
	for _, crdInfo := range cardGroup {
		grdCd := crdInfo["nft_crd_dv_cd"].(string)
		cnt := crdInfo["cnt"].(int64)

		switch grdCd {
		case "NF00100001": // Union
			crdU = cnt
		case "NF00100002": // A
			crdA = cnt
		case "NF00100003": // Normal
			crdN = cnt
		}
	}

	// 변경될 회원등급 가져옴
	dbMmbGrdInfo := db.Select("mmb_grd_cd")
	dbMmbGrdInfo = dbMmbGrdInfo.Table("mmb_grd_info")
	dbMmbGrdInfo = dbMmbGrdInfo.Where(`
	? BETWEEN unin_crd_hold_str_cnt AND unin_crd_hold_end_cnt
	OR ? BETWEEN a_crd_hold_str_cnt AND a_crd_hold_end_cnt
	OR ? BETWEEN gen_crd_hold_str_cnt AND gen_crd_hold_end_cnt
	`, crdU, crdA, crdN).Find(&ret).Order("srt_seq")
	if err := dbMmbGrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbGrdCd-->dbMmbGrdInfo.Scan", err.Error())
		return false, "", "", bmlmafiacommon.MmbGrdCd{}
	}

	// 변경될 카르텔등급 가져옴
	dbCartGrdInfo := db.Select("cart_mmb_grd_cd")
	dbCartGrdInfo = dbCartGrdInfo.Table("cart_mmb_grd_info")
	dbCartGrdInfo = dbCartGrdInfo.Where(`
	? BETWEEN unin_crd_hold_str_cnt AND unin_crd_hold_end_cnt
	AND CASE WHEN ? > 0 THEN 4 ELSE ? END BETWEEN a_crd_hold_str_cnt AND a_crd_hold_end_cnt
	AND CASE WHEN ? > 0 THEN 4 ELSE ? END BETWEEN gen_crd_hold_str_cnt AND gen_crd_hold_end_cnt
	`, crdU, crdU, crdA, crdU, crdN).Scan(&ret)
	if err := dbCartGrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbGrdCd-->dbCartGrdInfo.Scan", err.Error())
		return false, "", "", bmlmafiacommon.MmbGrdCd{}
	}

	return true, "", "", ret
}

// ApndFileRegUrl : 첨부파일등록URL요청정보
// @Summary :
// @Description :
// @Param : db *gorm.DB, pApndFileRegUrlReqInfo *bmlmafiacommon.ApndFileRegUrlReqInfo
// @Return : string, bool, string, string
func ApndFileRegUrl(pMmbInfo bmlmafiamem.MmbInfo, pApndFileRegUrlReqInfo *bmlmafiacommon.ApndFileRegUrlReqInfo) (bmlmafiacommon.ApndFileRegUrlReplyInfo, bool, string, string) {
	var (
		apndFileRegUrlReplyInfo bmlmafiacommon.ApndFileRegUrlReplyInfo
		bucketUrl               string
	)

	bucketUrl = useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile] + "/" + pApndFileRegUrlReqInfo.FileUpldCd + "/" + pApndFileRegUrlReqInfo.ApndFileDvCd

	resultFlag, uploadUrl := utility.AwsS3PresingnUpLoadFile(bucketUrl, pApndFileRegUrlReqInfo.ApndFileNm)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApndFileRegUrl->AwsS3PresingnUpLoadFile", "aws s3 파일 업로드 url 생성 오류")
		return apndFileRegUrlReplyInfo, false, "", ""
	}

	apndFileRegUrlReplyInfo.FileUrl = uploadUrl

	return apndFileRegUrlReplyInfo, true, "", ""
}

// function name : EthTrsnTrmsCommInq
// @Summary : 이더리움 가스수수료를 예측한다
// @Description :
// @Param db *gorm.DB, client web3.Client
// @Return bool, string, string, string
func EthFeeHistory(pMmbInfo bmlmafiamem.MmbInfo, out uint64, client ethclient.Client) (bool, string, string, string) {
	feeHistory, err := client.FeeHistory(context.TODO(), 1, nil, make([]float64, 0))
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "EthFeeHistory-->FeeHistory")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, ""
	}

	if feeHistory.BaseFee == nil || len(feeHistory.BaseFee) == 0 {
		err := errors.New("length error")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "EthFeeHistory->length check")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, ""
	}

	gasInt64, err := strconv.ParseInt(feeHistory.BaseFee[0].String(), 0, 64)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetEstimateGas->ParseInt", err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, ""
	}

	gasUsed := strconv.FormatUint(out, 10)
	gasUsedInt64, err := strconv.ParseInt(gasUsed, 0, 64)

	ret := klaytnsdkutility.GetTxFee(gasInt64, gasUsedInt64)

	return true, "", "", ret
}

// function name : EthCoinTrsnTrmsCommInq
// @Summary : 이더리움 가스수수료를 예측한다
// @Description :
// @Param exponent int32, client *ethclient.Client
// @Return bool, string, string, string
func EthCoinTrsnTrmsCommInq(pMmbInfo bmlmafiamem.MmbInfo, exponent int32, client *ethclient.Client) (bool, string, string, uint64) {
	gasFeeCap, err := client.SuggestGasPrice(context.TODO())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "EthTrsnTrmsCommInq-->SuggestGasPrice")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, uint64(0)
	}

	out := decimal.NewFromBigInt(gasFeeCap, exponent).Mul(decimal.NewFromInt(21000)).BigInt().Uint64()

	return true, "", "", out
}

// function name : EthTrsnTrmsCommInq
// @Summary : 이더리움 가스수수료를 예측한다
// @Description :
// @Param db *gorm.DB, client web3.Client
// @Return bool, string, string, string
func EthTrsnTrmsCommInq(pMmbInfo bmlmafiamem.MmbInfo, from string, to string, value *big.Int, data []byte, client *ethclient.Client) (bool, string, string, uint64) {
	toAddr := ethcommon.HexToAddress(from)

	gasFeeCap, err := client.SuggestGasPrice(context.TODO())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "EthTrsnTrmsCommInq-->SuggestGasPrice")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, uint64(0)
	}

	gasTipCap, err := client.SuggestGasTipCap(context.TODO())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "EthTrsnTrmsCommInq-->SuggestGasTipCap")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, uint64(0)
	}

	out, err := client.EstimateGas(context.TODO(), ethereum.CallMsg{
		From:      ethcommon.HexToAddress(from),
		To:        &toAddr,
		Gas:       uint64(8500000),
		GasPrice:  gasFeeCap,
		GasFeeCap: gasFeeCap,
		GasTipCap: gasTipCap,
		Value:     value,
		Data:      data,
	})

	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "EthTrsnTrmsCommInq-->EstimateGas")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, uint64(0)
	}

	return true, "", "", out
}

// TrsnTrmsCommInqReq : 가스수수료를 예측한다
// @Summary : 가스수수료를 예측한다(체인o)
// @Description :
// @Param db *gorm.DB, client web3.Client
// @Return bool, string, string, string
func TrsnTrmsCommInqReq(db *gorm.DB, pTrsnTrmsCommInq *bmlmafiacommon.TrsnTrmsCommInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client, ethsdk *ethclient.Client) (bool, string, string, bmlmafiacommon.TrsnTrmsCommInqReply) {

	var (
		value   = hexutil.EncodeUint64(0)
		data    = string(make([]byte, 0))
		to      common.Address
		wltAddr string
		ret     bmlmafiacommon.TrsnTrmsCommInqReply
	)

	// 회원 지갑에 맵핑된 업무지갑 가져옴
	wltSubQuery := db.Select("biz_wlt_reg_id").Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pTrsnTrmsCommInq.BlkchnDvCd, pTrsnTrmsCommInq.CoinTknCd)
	dbBizWltInfo := db.Select("wlt_addr").Table("biz_wlt").Where("blkchn_dv_cd = ? AND biz_wlt_reg_id = (?)", pTrsnTrmsCommInq.BlkchnDvCd, wltSubQuery).Take(&wltAddr)
	if err := dbBizWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbBizWltInfo.Take", "mmb_reg_id", pMmbInfo.MmbRegId, "blockchain_div_code", pTrsnTrmsCommInq.BlkchnDvCd, "coin_token_code", pTrsnTrmsCommInq.CoinTknCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}

	if dbBizWltInfo.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbBizWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, dbBizWltInfo.RowsAffected)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}

	// from
	wltAddr = "0x" + wltAddr
	from := common.HexToAddress(wltAddr)

	prefixedAddr := pTrsnTrmsCommInq.RcvWltAddr
	if !strings.HasPrefix(prefixedAddr, "0x") {
		prefixedAddr = "0x" + prefixedAddr
	}
	receiveAddr := common.HexToAddress(prefixedAddr)

	// 입금대상자 회원정보 찾음
	var targetRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_wlt").Where("wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", prefixedAddr[2:], pTrsnTrmsCommInq.BlkchnDvCd, pTrsnTrmsCommInq.CoinTknCd).Scan(&targetRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbMmbInfo.Scan", "wlt_addr", prefixedAddr[2:], "blockchain_div_code", pTrsnTrmsCommInq.BlkchnDvCd, "coin_token_code", pTrsnTrmsCommInq.CoinTknCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}

	// 지갑주소를 가진 회원이 있는 경우 내부거래로 취급하여 수수료 "0" 반환하고 함수 종료
	if strings.Compare(targetRegId, "") != 0 {
		ret.TrmsComm = "0"
		return true, "", "", ret
	}

	switch pTrsnTrmsCommInq.CoinTknCd {
	case bcnmafiacommon.CoinTknEth:
		ok, errCd, errMsg, out := EthCoinTrsnTrmsCommInq(pMmbInfo, 0, ethsdk)
		if !ok {
			return ok, errCd, errMsg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		// ok, errCd, errMsg, gasFee := EthFeeHistory(out, *ethsdk)
		// if !ok {
		// 	return ok, errCd, errMsg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		// }

		gasUsed := strconv.FormatUint(out, 10)
		gasUsedInt64, _ := strconv.ParseInt(gasUsed, 0, 64)

		ret.TrmsComm = decimal.NewFromBigInt(big.NewInt(gasUsedInt64), -18).String()

		return ok, errCd, errMsg, ret

	case bcnmafiacommon.CoinTknKlay:
		// 코인전송 klay
		value = hexutil.EncodeBig(big.NewInt(1))

		// 코인 전송시 to
		to = receiveAddr

		msg := map[string]interface{}{
			"From":  from,
			"To":    to,
			"Value": value,
			"Data":  data,
		}

		out, _, _, err := klaytnsdkservice.GetEstimateGas(msg, client)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->GetEstimateGas", "from", from.String(), "to", to.String(), "value", value, "data", data)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}
		ret.TrmsComm = out

		return true, "", "", ret

	case bcnmafiacommon.CoinTknKlayMafi:
		// 토큰전송 klaymafi

		var smctrtInfo map[string]interface{}
		dbSmctrtInfo := db.Select("smctrt_addr, IFNULL(refn_value_1, '') as refn_value_1")
		dbSmctrtInfo = dbSmctrtInfo.Table("smctrt_info si")
		dbSmctrtInfo = dbSmctrtInfo.Joins("JOIN com_cd_info ccm ON si.smctrt_cd = ccm.com_cd")
		dbSmctrtInfo = dbSmctrtInfo.Where("smctrt_cd = 'BC00300006' AND smctrt_st_cd = 'BC00400001'")
		dbSmctrtInfo = dbSmctrtInfo.Scan(&smctrtInfo)
		if err := dbSmctrtInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		smctrtAddr, ok := smctrtInfo["smctrt_addr"].(string)
		if !ok {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->smctrtAddr", "'smctrt_addr' interface타입을 string으로 변환에 실패했습니다.")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, ok)
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		smctrtType, ok := smctrtInfo["refn_value_1"].(string)
		if !ok {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->com_cd_nm", "'refn_value_1' interface타입을 string으로 변환에 실패했습니다.")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, ok)
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		var funcName string
		switch smctrtType {
		case "metaMafia":
			funcName = "transfer"
			// transferFrom을 사용할 경우 아래쪽의 GetInputData호출시 파라미터를 transferFrom에 맞게 바꿔줘야함
			// funcName = "transferFrom"
		case "mafiaNft":
			funcName = "safeTransferFrom"
		case "unionCard":
			funcName = "safeTransferFrom"
		}

		abiMap := klaytnsdkservice.GetAbiMap()

		input, errMsg := klaytnsdkutility.GetInputData(abiMap["BC00300006"], funcName, receiveAddr, big.NewInt(1))
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->GetInputData", "funcName", funcName)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, errMsg)
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		data = hexutil.Encode(input)

		// 컨트랙트의 함수를 호출해야하므로 to는 스마트 컨트랙트 주소로 설정
		to = common.HexToAddress(smctrtAddr)

		msg := map[string]interface{}{
			"From":  from,
			"To":    to,
			"Value": value,
			"Data":  data,
		}

		out, _, _, err := klaytnsdkservice.GetEstimateGas(msg, client)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->GetEstimateGas", "from", from.String(), "to", to.String(), "value", value, "data", data)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}
		ret.TrmsComm = out

		return true, "", "", ret

	case bcnmafiacommon.CoinTknEthReap:
		// 토큰전송 ethreap

		var smctrtInfo map[string]interface{}
		dbSmctrtInfo := db.Select("smctrt_addr, IFNULL(refn_value_1, '') as refn_value_1")
		dbSmctrtInfo = dbSmctrtInfo.Table("smctrt_info si")
		dbSmctrtInfo = dbSmctrtInfo.Joins("JOIN com_cd_info ccm ON si.smctrt_cd = ccm.com_cd")
		dbSmctrtInfo = dbSmctrtInfo.Where("smctrt_cd = 'BC00300007' AND smctrt_st_cd = 'BC00400001'")
		dbSmctrtInfo = dbSmctrtInfo.Scan(&smctrtInfo)
		if err := dbSmctrtInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		smctrtAddr, ok := smctrtInfo["smctrt_addr"].(string)
		if !ok {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->smctrtAddr", "'smctrt_addr' interface타입을 string으로 변환에 실패했습니다.")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, ok)
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		smctrtType, ok := smctrtInfo["refn_value_1"].(string)
		if !ok {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->com_cd_nm", "'refn_value_1' interface타입을 string으로 변환에 실패했습니다.")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, ok)
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		var funcName string
		switch smctrtType {
		case "metaMafia", "reapChain":
			funcName = "transfer"
			// transferFrom을 사용할 경우 아래쪽의 GetInputData호출시 파라미터를 transferFrom에 맞게 바꿔줘야함
			// funcName = "transferFrom"
		case "mafiaNft":
			funcName = "safeTransferFrom"
		case "unionCard":
			funcName = "safeTransferFrom"
		}

		input, errMsg := klaytnsdkutility.GetInputData(reapchain.ReapchainABI, funcName, receiveAddr, big.NewInt(1))
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->GetInputData", "funcName", funcName)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, errMsg)
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		ok, errCd, errMsg, out := EthTrsnTrmsCommInq(pMmbInfo, wltAddr, smctrtAddr, big.NewInt(1), input, ethsdk)
		if !ok {
			return ok, errCd, errMsg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		ok, errCd, errMsg, gasFee := EthFeeHistory(pMmbInfo, out, *ethsdk)
		if !ok {
			return ok, errCd, errMsg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}

		ret.TrmsComm = gasFee

		return ok, errCd, errMsg, ret

	case bcnmafiacommon.CoinTknMatic:
		// 코인전송 Matic
		value = hexutil.EncodeBig(big.NewInt(1))

		// 코인 전송시 to
		to = receiveAddr

		msg := map[string]interface{}{
			"From":  from,
			"To":    to,
			"Value": value,
			"Data":  data,
		}

		out, _, _, err := polygonsdkservice.GetEstimateGas(msg, client)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->GetEstimateGas", "from", from.String(), "to", to.String(), "value", value, "data", data)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
			return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
		}
		ret.TrmsComm = out

		return true, "", "", ret
	}

	return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
}

// TrsnTrmsCommInqReqInfo : 가스수수료를 예측한다
// @Summary : 가스수수료를 예측한다(고정 수수료 정책용, 체인과 관련x)
// @Description :
// @Param db *gorm.DB, client web3.Client
// @Return bool, string, string, string
func TrsnTrmsCommInqReqInfo(db *gorm.DB, pTrsnTrmsCommInq *bmlmafiacommon.TrsnTrmsCommInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client, ethsdk *ethclient.Client) (bool, string, string, bmlmafiacommon.TrsnTrmsCommInqReply) {

	var (
		wltAddr string
		ret     bmlmafiacommon.TrsnTrmsCommInqReply
	)

	// 회원 지갑에 맵핑된 업무지갑 가져옴
	wltSubQuery := db.Select("biz_wlt_reg_id").Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pTrsnTrmsCommInq.BlkchnDvCd, pTrsnTrmsCommInq.CoinTknCd)
	dbBizWltInfo := db.Select("wlt_addr").Table("biz_wlt").Where("blkchn_dv_cd = ? AND biz_wlt_reg_id = (?)", pTrsnTrmsCommInq.BlkchnDvCd, wltSubQuery).Take(&wltAddr)
	if err := dbBizWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbBizWltInfo.Take", "mmb_reg_id", pMmbInfo.MmbRegId, "blockchain_div_code", pTrsnTrmsCommInq.BlkchnDvCd, "coin_token_code", pTrsnTrmsCommInq.CoinTknCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}

	if dbBizWltInfo.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbBizWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, dbBizWltInfo.RowsAffected)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}

	// from
	wltAddr = "0x" + wltAddr

	prefixedAddr := pTrsnTrmsCommInq.RcvWltAddr
	if !strings.HasPrefix(prefixedAddr, "0x") {
		prefixedAddr = "0x" + prefixedAddr
	}

	// 입금대상자 회원정보 찾음
	var targetRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_wlt").Where("wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", prefixedAddr[2:], pTrsnTrmsCommInq.BlkchnDvCd, pTrsnTrmsCommInq.CoinTknCd).Scan(&targetRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbMmbInfo.Scan", "wlt_addr", prefixedAddr[2:], "blockchain_div_code", pTrsnTrmsCommInq.BlkchnDvCd, "coin_token_code", pTrsnTrmsCommInq.CoinTknCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}

	// 지갑주소를 가진 회원이 있는 경우 내부거래로 취급하여 수수료 "0" 반환하고 함수 종료
	if strings.Compare(targetRegId, "") != 0 {
		ret.TrmsComm = "0"
		return true, "", "", ret
	}

	var fixedFee string
	dbFixedFeeInfo := db.Select("refn_value_1").Table("com_cd_info").Where("com_cd = ?", pTrsnTrmsCommInq.CoinTknCd).Take(&fixedFee)
	if err := dbFixedFeeInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TrsnTrmsCommInqReqInfo-->dbMmbInfo.Scan", "wlt_addr", prefixedAddr[2:], "blockchain_div_code", pTrsnTrmsCommInq.BlkchnDvCd, "coin_token_code", pTrsnTrmsCommInq.CoinTknCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiacommon.TrsnTrmsCommInqReply{}
	}
	ret.TrmsComm = fixedFee

	return true, "", "", ret
}

// MmbInfoInq : 회원정보조회
// @Summary : MAF_098, MAF_098-1
// @Description : 타회원의 정보조회
// @Param db *gorm.DB, pMmbInfoReq *bmlmafiacommon.MmbInfoReq
// @Return bool, string, string
func MmbInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbInfoReq *bmlmafiacommon.MmbInfoReq) (bool, string, string, bmlmafiacommon.MmbInfoReply) {
	var (
		mmbInfoReply  bmlmafiacommon.MmbInfoReply // 회신정보
		actInfoRlseYn string                      // 활동공개여부
		inqId         string                      // 조회하는 회원 ID
		inqStCd       string                      // 조회하는 회원 상태코드
		frndId        []string                    // 회원의 친구인 회원 ID
		blkId         []string                    // 회원이 차단한 회원 ID
	)
	// 활동정보공개여부 조회
	err := db.Select("act_info_rlse_yn").Table("mmb_info").Where("mmb_no = ?", pMmbInfoReq.InqMmbNo).Find(&actInfoRlseYn).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbInfoInq-->actInfoRlseYn InqMmbNo : ", pMmbInfoReq.InqMmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600001, err.Error())
		return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
	}

	// 조회하는 회원 ID
	err = db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pMmbInfoReq.InqMmbNo).Find(&inqId).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbInfoInq-->inqRegId InqMmbNo : ", pMmbInfoReq.InqMmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600002, err.Error())
		return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
	}

	// 조회하는 회원 상태코드
	err = db.Select("mmb_st_cd").Table("mmb_info").Where("mmb_no = ?", pMmbInfoReq.InqMmbNo).Find(&inqStCd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbInfoInq-->inqStCd InqMmbNo : ", pMmbInfoReq.InqMmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600010, err.Error())
		return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
	}
	// 본인 친구들 ID
	err = db.Select("mmb_frnd_reg_id").Table("mmb_frnd").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Scan(&frndId).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbInfoInq-->frndId SlfMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600003, err.Error())
		return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
	}

	// 본인 기준 차단한 회원ID
	err = db.Select("blk_mmb_reg_id").Table("mmb_blk").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Scan(&blkId).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbInfoInq-->frndId SlfMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600006, err.Error())
		return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
	}

	// 탈퇴회원을 제외한 회원정보조회
	if strings.Compare(inqStCd, "MB00500007") != 0 {

		switch actInfoRlseYn {
		// 활동정보공개 ON 인 경우
		case "Y":
			// 카르텔정보가 있을경우
			if strings.Compare(pMmbInfoReq.CartNo, "") != 0 {
				// 회원번호, 프로필NFT카드이미지, 닉네임, 상태메시지, 방문자수, 작성글수 조회
				subQuery1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbInfoReq.InqMmbNo)
				subQuery2 := db.Select("COUNT(cp.cart_post_reg_id)").Table("(SELECT cart_reg_id FROM cart WHERE cart_no = ?) as c", pMmbInfoReq.CartNo)
				subQuery2 = subQuery2.Joins("INNER JOIN cart_brd cb ON c.cart_reg_id = cb.cart_reg_id")
				subQuery2 = subQuery2.Joins("INNER JOIN cart_post cp ON cb.cart_brd_reg_id = cp.cart_brd_reg_id AND cp.mmb_reg_id = (?) AND cp.post_st_cd = 'CA00900002'", subQuery1)
				dbMmbInfo := db.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, IFNULL(mi.st_msg, '') as st_msg, IFNULL(mnc.vist_tcnt, 0) as vist_tcnt, (?) AS cart_post_cnt", subQuery2).Table("mmb_info mi")
				dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id")
				dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
				dbMmbInfo = dbMmbInfo.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id and mnc.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pMmbInfoReq.CartNo)
				dbMmbInfo = dbMmbInfo.Where("mi.mmb_reg_id = (?)", subQuery1)
				if err = dbMmbInfo.Find(&mmbInfoReply.MmbBasicInfo).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(Y)-->CartNo(Y)-->Find", dbMmbInfo.Error.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600005, err.Error())
					return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
				}

				// 관심분야 조회
				subQuery3 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
				dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
				dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery3)
				dbCncrnSphr = dbCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = (?)", subQuery1)
				if err = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(Y)-->CartNo(Y)-->CncrnSphr-->Scan", dbCncrnSphr.Error.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600007, err.Error())
					return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
				}

				// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
				if mmbInfoReply.CncrnSphrList == nil {
					mmbInfoReply.CncrnSphrList = make([]bmlmafiacommon.CncrnSphrList, 0)
				}

				// 대상이 본인일 경우
				mmbInfoReply.MmbBasicInfo.SelfYn = "N"
				if pMmbInfo.MmbNo == pMmbInfoReq.InqMmbNo {
					mmbInfoReply.MmbBasicInfo.SelfYn = "Y"
				}

				// 친구목록에 해당회원이 있는지 확인
				mmbInfoReply.MmbBasicInfo.MmbFrndYn = "N"
				for _, v := range frndId {
					if v == inqId {
						mmbInfoReply.MmbBasicInfo.MmbFrndYn = "Y"
						break
					}
				}
				// 차단목록에 해당회원이 있는지 확인
				mmbInfoReply.MmbBasicInfo.BlkMmbYn = "N"
				for _, v := range blkId {
					if v == inqId {
						mmbInfoReply.MmbBasicInfo.BlkMmbYn = "Y"
						break
					}
				}

				// 카르텔정보가 없을경우
			} else if strings.Compare(pMmbInfoReq.CartNo, "") == 0 {
				// 회원번호, 프로필NFT카드이미지, 닉네임, 상태메시지 조회
				subQuery1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbInfoReq.InqMmbNo)
				dbMmbInfo := db.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, IFNULL(mi.st_msg, '') as st_msg").Table("mmb_info mi")
				dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id AND mi.mmb_reg_id = (?)", subQuery1)
				dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
				dbMmbInfo = dbMmbInfo.Where("mi.mmb_reg_id = (?)", subQuery1)

				if err = dbMmbInfo.Find(&mmbInfoReply.MmbBasicInfo).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(Y)-->CartNo(N)-->Find", dbMmbInfo.Error.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600005, err.Error())
					return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
				}
				// 관심분야 조회
				subQuery3 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
				dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
				dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery3)
				dbCncrnSphr = dbCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = (?)", subQuery1)
				if err = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(Y)-->CartNo(N)-->CncrnSphr-->Scan", dbCncrnSphr.Error.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600007, err.Error())
					return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
				}
				// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
				if mmbInfoReply.CncrnSphrList == nil {
					mmbInfoReply.CncrnSphrList = make([]bmlmafiacommon.CncrnSphrList, 0)
				}

				// 대상이 본인일 경우
				mmbInfoReply.MmbBasicInfo.SelfYn = "N"
				if pMmbInfo.MmbNo == pMmbInfoReq.InqMmbNo {
					mmbInfoReply.MmbBasicInfo.SelfYn = "Y"
				}

				// 친구목록에 해당회원이 있는지 확인
				mmbInfoReply.MmbBasicInfo.MmbFrndYn = "N"
				for _, v := range frndId {
					if v == inqId {
						mmbInfoReply.MmbBasicInfo.MmbFrndYn = "Y"
						break
					}
				}
				// 차단목록에 해당회원이 있는지 확인
				mmbInfoReply.MmbBasicInfo.BlkMmbYn = "N"
				for _, v := range blkId {
					if v == inqId {
						mmbInfoReply.MmbBasicInfo.BlkMmbYn = "Y"
						break
					}
				}
			}

		// 활동정보공개가 OFF인 경우
		case "N":
			// 회원번호, 프로필NFT카드이미지, 닉네임, 상태메시지 조회
			subQuery1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbInfoReq.InqMmbNo)
			dbMmbInfo := db.Select("mi.mmb_no, IFNULL(nci.img_logic_path, '') as img_logic_path, mi.nick, IFNULL(mi.st_msg, '') as st_msg").Table("mmb_info mi")
			dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd nc ON mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id")
			dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
			dbMmbInfo = dbMmbInfo.Where("mi.mmb_reg_id = (?)", subQuery1)

			if err = dbMmbInfo.Find(&mmbInfoReply.MmbBasicInfo).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(N)-->Find", dbMmbInfo.Error.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600005, err.Error())
				return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
			}
			// 관심분야 조회
			subQuery3 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
			dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
			dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery3)
			dbCncrnSphr = dbCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = (?)", subQuery1)
			dbCncrnSphr = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList)
			if err = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(N)-->CncrnSphr-->Scan", dbCncrnSphr.Error.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600007, err.Error())
				return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
			}
			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if mmbInfoReply.CncrnSphrList == nil {
				mmbInfoReply.CncrnSphrList = make([]bmlmafiacommon.CncrnSphrList, 0)
			}

			// 대상이 본인일 경우
			mmbInfoReply.MmbBasicInfo.SelfYn = "N"
			if pMmbInfo.MmbNo == pMmbInfoReq.InqMmbNo {
				mmbInfoReply.MmbBasicInfo.SelfYn = "Y"
			}

			// 친구목록에 해당회원이 있는지 확인
			mmbInfoReply.MmbBasicInfo.MmbFrndYn = "N"
			for _, v := range frndId {
				if v == inqId {
					mmbInfoReply.MmbBasicInfo.MmbFrndYn = "Y"
					break
				}
			}
			// 차단목록에 해당회원이 있는지 확인
			mmbInfoReply.MmbBasicInfo.BlkMmbYn = "N"
			for _, v := range blkId {
				if v == inqId {
					mmbInfoReply.MmbBasicInfo.BlkMmbYn = "Y"
					break
				}
			}

		default:
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfoRlseYn : ", actInfoRlseYn)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600009Msg)
			return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
		}
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->inqStCd : ", inqStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600008Msg)
		return false, bcnmafiacommon.E000600008, bcnmafiacommon.E000600008Msg, bmlmafiacommon.MmbInfoReply{}
	}

	return true, "", "", mmbInfoReply
}

// MmbNtryCartListInq : 회원가입카르텔목록조회
// @Summary : MAF_099
// @Description : 활동정보공개를 한 회원에 한해 그 회원이 가입한 카르텔목록조회 가능
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbNtryCartListReq *bmlmafiacommon.MmbNtryCartListReq
// @Return bool, string, string, bmlmafiacommon.MmbNtryCartListReply
func MmbNtryCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbNtryCartListReq *bmlmafiacommon.MmbNtryCartListReq) (bool, string, string, bmlmafiacommon.MmbNtryCartListReply) {

	var (
		mmbNtryCartListReply bmlmafiacommon.MmbNtryCartListReply
		actInfoRlseYn        string // 활동정보공개여부
	)

	// 조회하는 회원의 활동정보공개 여부
	d1 := db.Select("act_info_rlse_yn").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbNtryCartListReq.InqMmbNo)
	if err := d1.Find(&actInfoRlseYn).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbNtryCartListInq-->Scan", d1.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700016, err.Error())
		return false, bcnmafiacommon.E000700016, bcnmafiacommon.E000700016Msg, bmlmafiacommon.MmbNtryCartListReply{}
	}

	// 조회대상의 활동정보공개가 Y일때
	if strings.Compare(actInfoRlseYn, "Y") == 0 {

		// 회원의 가입한 카르텔 목록조회
		subQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbNtryCartListReq.InqMmbNo)
		dbMmbNtryCartList := db.Scopes(utility.MblePaginate(int(pMmbNtryCartListReq.PageNo), int(pMmbNtryCartListReq.Pagerecnum), "mnc.ntry_aprdt ASC"))
		dbMmbNtryCartList = dbMmbNtryCartList.Select("c.cart_no, c.cart_nm, ci.img_logic_path").Table("cart c").Joins("INNER JOIN cart_img ci ON ci.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbMmbNtryCartList = dbMmbNtryCartList.Joins("INNER JOIN mmb_ntry_cart mnc ON mnc.cart_reg_id = c.cart_reg_id AND mnc.mmb_reg_id = (?) AND mnc.cart_ntry_st_cd = 'CA00300004'", subQuery)
		if err := dbMmbNtryCartList.Scan(&mmbNtryCartListReply.CartSrchRslt).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbNtryCartListInq-->Scan", dbMmbNtryCartList.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700016, err.Error())
			return false, bcnmafiacommon.E000700016, bcnmafiacommon.E000700016Msg, bmlmafiacommon.MmbNtryCartListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if mmbNtryCartListReply.CartSrchRslt == nil {
			mmbNtryCartListReply.CartSrchRslt = make([]bmlmafiacommon.CartSrchRslt, 0)
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfoRlseYn : ", actInfoRlseYn)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600009)
		return false, bcnmafiacommon.E000700016, bcnmafiacommon.E000700016Msg, bmlmafiacommon.MmbNtryCartListReply{}
	}

	return true, "", "", mmbNtryCartListReply
}

// FrndAdd : 친구추가
// @Summary : MAF_98-1, 98-2
// @Description : 해당회원 친구추가
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndAddInfoReq *bmlmafiacommon.FrndAddInfoReq
// @Return bool, string, string
func FrndAdd(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndAddInfoReq *bmlmafiacommon.FrndAddInfoReq) (bool, string, string) {

	var (
		FrndRegId string
	)

	// 본인 친구 추가 불가
	if pMmbInfo.MmbNo == pFrndAddInfoReq.FrndMmbNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FrndAdd-->FrndNo == MyNo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700027)
		return false, bcnmafiacommon.E000700027, bcnmafiacommon.E000700027Msg
	}

	// 친구의 회원등록ID
	err := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pFrndAddInfoReq.FrndMmbNo).Find(&FrndRegId).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FrndAdd-->FrndId-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700017, err.Error())
		return false, bcnmafiacommon.E000700017, bcnmafiacommon.E000700017Msg
	}

	// 알림여부
	notcYn := strings.ToUpper(strings.TrimSpace(pFrndAddInfoReq.NotcYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(notcYn, "Y") != 0 && strings.Compare(notcYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "notcYn-->Compare", "'notcYn' is not Y or N")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700005, err.Error())
		return false, bcnmafiacommon.E000700005, bcnmafiacommon.E000700005Msg
	}

	if len(FrndRegId) > 0 {
		// 친구추가
		srvrTime, _ := utility.GetSrvrTime(db)
		FrndAdd := dbmlmafiamem.MmbFrnd{
			MmbRegId:     pMmbInfo.MmbRegId,
			MmbFrndRegId: FrndRegId,
			NotcYn:       notcYn,
			Regdt:        srvrTime,
			Moddt:        sql.NullTime{},
		}
		if err = db.Create(&FrndAdd).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FrndAdd-->Create", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700017, err.Error())
			return false, bcnmafiacommon.E000700017, bcnmafiacommon.E000700017Msg
		}
	} else {
		return false, bcnmafiacommon.E000700017, bcnmafiacommon.E000700017Msg
	}
	return true, "", ""
}

// FrndDel : 친구삭제
// @Summary : MAF_102, 98-1, 98-2(친구취소팝업)
// @Description : 친구취소, 삭제
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndDelInfoReq *bmlmafiacommon.FrndDelInfoReq
// @Return bool, string, string
func FrndDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndDelInfoReq *bmlmafiacommon.FrndDelInfoReq) (bool, string, string) {

	// 친구삭제
	subQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pFrndDelInfoReq.FrndMmbNo)
	err := db.Where("mmb_reg_id = ? AND mmb_frnd_reg_id = (?)", pMmbInfo.MmbRegId, subQuery).Delete(dbmlmafiamem.MmbFrnd{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FrndDel-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700018, err.Error())
		return false, bcnmafiacommon.E000700018, bcnmafiacommon.E000700018Msg
	}

	return true, "", ""
}

// MmbBlk : 회원차단
// @Summary : MAF_062
// @Description : 회원차단
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbBlkInfoReq *bmlmafiacommon.MmbBlkInfoReq
// @Return bool, string, string
func MmbBlk(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbBlkInfoReq *bmlmafiacommon.MmbBlkInfoReq) (bool, string, string) {

	var (
		BlkRegId string
	)

	// 본인 차단 불가
	if pMmbInfo.MmbNo == pMmbBlkInfoReq.BlkMmbNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbBlk-->blkMmbRegNo == MyNo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700028)
		return false, bcnmafiacommon.E000700028, bcnmafiacommon.E000700028Msg
	}

	// 차단할 회원의 등록ID
	dbBlkMmbRegId := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbBlkInfoReq.BlkMmbNo)
	if err := dbBlkMmbRegId.Find(&BlkRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbBlk-->blkMmbRegId-->Find", dbBlkMmbRegId.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700019, err.Error())
		return false, bcnmafiacommon.E000700019, bcnmafiacommon.E000700019Msg
	}

	// 회원차단
	srvrTime, _ := utility.GetSrvrTime(db)
	MmbBlk := dbmlmafiamem.MmbBlk{
		MmbRegId:    pMmbInfo.MmbRegId,
		BlkMmbRegId: BlkRegId,
		Blkfrddt:    srvrTime,
	}
	if err := db.Create(&MmbBlk).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbBlk-->Create", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700019, err.Error())
		return false, bcnmafiacommon.E000700019, bcnmafiacommon.E000700019Msg
	}

	// 차단회원이 친구추가 되어있으면 친구삭제
	err := db.Where("mmb_reg_id = ? AND mmb_frnd_reg_id = ?", pMmbInfo.MmbRegId, BlkRegId).Delete(dbmlmafiamem.MmbFrnd{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "BlkMmbSettp-->frndList-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700031, err.Error())
		return false, bcnmafiacommon.E000700019, bcnmafiacommon.E000700019Msg
	}

	return true, "", ""
}

// FrndNpotNotcSettp : 친구새글알림설정
// @Summary : MAF_102 종모양 이미지 on/off
// @Description : 친구가 새글작성시 알림
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndNpotNotcReq *bmlmafiacommon.FrndNpotNotcReq
// @Return bool, string, string
func FrndNpotNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndNpotNotcReq *bmlmafiacommon.FrndNpotNotcReq) (bool, string, string) {

	// 알림여부
	notcYn := strings.ToUpper(strings.TrimSpace(pFrndNpotNotcReq.NotcYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(notcYn, "Y") != 0 && strings.Compare(notcYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "notcYn-->Compare", "'notcYn' is not Y or N")
		return false, bcnmafiacommon.E000700005, bcnmafiacommon.E000700005Msg
	}

	// 새글 알림 설정
	srvrTime, _ := utility.GetSrvrTime(db)
	dbFrndNpotNotc := db.Model(&dbmlmafiamem.MmbFrnd{})
	dbFrndNpotNotc = dbFrndNpotNotc.Where("mmb_reg_id = ? AND mmb_frnd_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?)", pMmbInfo.MmbRegId, pFrndNpotNotcReq.FrndMmbNo)
	err := dbFrndNpotNotc.Updates(map[string]interface{}{
		"notc_yn": notcYn,
		"moddt":   srvrTime,
	}).Error
	// 에러
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FrndNpotNotcSettp-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700006, err.Error())
		return false, bcnmafiacommon.E000700006, bcnmafiacommon.E000700006Msg
	}

	return true, "", ""
}

// AppVerInq : 앱버전조회
// @Summary : MAF_116, 117
// @Description : 현재앱버전, 서버앱버전 비교 및 업데이트 확인
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pFrndNpotNotcReq *bmlmafiacommon.AppVerInfoReq
// @Return bool, string, string
func AppVerInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pFrndNpotNotcReq *bmlmafiacommon.AppVerInfoReq) (bool, string, string, bmlmafiacommon.AppVerInfoReply) {
	var (
		VrInfo    dbmlcommon.ComCdInfo
		SrvAppVer string
	)

	// 앱의 최신 서버앱버전
	subQuery1 := db.Select("mble_os_cd").Table("mmb_dvic").Where("udid = ?", pWebAppTokenInfo.TokenUDID)
	dbSrvAppVer := db.Select("avi.app_ver").Table("app_ver_info avi")
	dbSrvAppVer = dbSrvAppVer.Joins("INNER JOIN mmb_dvic md ON md.mble_os_cd = avi.mble_os_cd AND md.mble_os_cd = (?) AND avi.app_ver_st_cd = 'AP00200002'", subQuery1)
	dbSrvAppVer = dbSrvAppVer.Where("md.mmb_reg_id = ?", pMmbInfo.MmbRegId).Order("avi.app_ver DESC LIMIT 1").Find(&SrvAppVer)
	if err := dbSrvAppVer.Find(&SrvAppVer).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AppVerInq-->Select", dbSrvAppVer.Error.Error())
		return false, bcnmafiacommon.E000700020, bcnmafiacommon.E000700020Msg, bmlmafiacommon.AppVerInfoReply{}
	}

	// 업데이트 코드
	subQuery2 := db.Select("com_cd, refn_value_1").Table("com_cd_info").Where("com_cd_grp_id = 'AP003' AND use_yn = 'Y'")
	dbUpdtCd := db.Select("cc.com_cd, cc.refn_value_1").Table("(?) AS cc", subQuery2)
	dbUpdtCd = dbUpdtCd.Joins("INNER JOIN app_ver_info avi ON cc.com_cd = avi.update_cd").Where("avi.app_ver = ? AND avi.mble_os_cd = (?)", pFrndNpotNotcReq.AppVer, subQuery1)
	row := dbUpdtCd.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UpdtCd-->Row", err.Error())
		return false, bcnmafiacommon.E000700021, bcnmafiacommon.E000700021Msg, bmlmafiacommon.AppVerInfoReply{}
	}

	err := row.Scan(&VrInfo.ComCd, &VrInfo.RefnValue1)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UpdtCd-->Scan", err.Error())
		return false, bcnmafiacommon.E000700021, bcnmafiacommon.E000700021Msg, bmlmafiacommon.AppVerInfoReply{}
	}
	// 서버앱버전과 현재앱버전이 같을 떄
	if strings.Compare(pFrndNpotNotcReq.AppVer, SrvAppVer) == 0 {

		res := bmlmafiacommon.AppVerInfoReply{
			UpdateCd:  VrInfo.ComCd,
			UpdateMsg: VrInfo.RefnValue1,
		}

		return true, "", "", res

		// 서버앱버전이 현재앱버전보다 높을 떄
	} else if strings.Compare(pFrndNpotNotcReq.AppVer, SrvAppVer) < 0 {

		res := bmlmafiacommon.AppVerInfoReply{
			UpdateCd:  VrInfo.ComCd,
			UpdateMsg: VrInfo.RefnValue1,
			UpdateUrl: "",
		}

		return true, "", "", res
	}
	return true, "", "", bmlmafiacommon.AppVerInfoReply{}
}

// MmbNrstNotcInq : 회원최근알림조회
// @Summary : Mafia_030 종모양
// @Description : 받은 알림 중 읽지 않은 알림 개수
// @Param db *gorm.DB, pMmbInfo bmlmafiacommon.MmbInfo, pMmbNrstNotcReq *bmlmafiamem.MmbNrstNotcReq
// @Return bool, string, string, bmlmafiacommon.MmbNrstNotcInfoReply
func MmbNrstNotcInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbNrstNotcReq *bmlmafiacommon.MmbNrstNotcReq) (bool, string, string, bmlmafiacommon.MmbNrstNotcInfoReply) {

	var mmbNrstNotcInfoReply bmlmafiacommon.MmbNrstNotcInfoReply // 회신정보

	// 토큰에서 꺼낸 멤버정보에 대해 rd_yn = 'N'인 알림 카운트
	d1 := db.Table(`mmb_notc`).Where(`mmb_reg_id = ? AND rd_yn = 'N'`, pMmbInfo.MmbRegId)
	err := d1.Count(&mmbNrstNotcInfoReply.SymptyCnt).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbNrstNotcInq-->Count", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700029, err.Error())
		return false, bcnmafiacommon.E000700029, bcnmafiacommon.E000700029Msg, bmlmafiacommon.MmbNrstNotcInfoReply{}
	}

	// rd_yn = 'N'인 알림 존재 확인
	if mmbNrstNotcInfoReply.SymptyCnt > 0 {
		mmbNrstNotcInfoReply.Ctt = "Y"
	} else if mmbNrstNotcInfoReply.SymptyCnt == 0 {
		mmbNrstNotcInfoReply.Ctt = "N"
	}

	return true, "", "", mmbNrstNotcInfoReply
}

// MmbInfoInqV110 : 회원정보조회V110
// @Summary : MAF_098, MAF_098-1
// @Description : 타회원의 정보조회
// @Param db *gorm.DB, pMmbInfoReq *bmlmafiacommon.MmbInfoReq
// @Return bool, string, string
func MmbInfoInqV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbInfoReq *bmlmafiacommon.MmbInfoReq) (bool, string, string, bmlmafiacommon.MmbInfoReply) {
	var (
		mmbInfoReply  bmlmafiacommon.MmbInfoReply // 회신정보
		actInfoRlseYn string                      // 활동공개여부
		inqId         string                      // 조회하는 회원 ID
		inqStCd       string                      // 조회하는 회원 상태코드
		frndId        []string                    // 회원의 친구인 회원 ID
		blkId         []string                    // 회원이 차단한 회원 ID
	)
	// 활동정보공개여부 조회
	err := db.Select("act_info_rlse_yn").Table("mmb_info").Where("mmb_no = ?", pMmbInfoReq.InqMmbNo).Find(&actInfoRlseYn).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbInfoInq-->actInfoRlseYn InqMmbNo : ", pMmbInfoReq.InqMmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600001, err.Error())
		return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
	}

	// 조회하는 회원 ID
	err = db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pMmbInfoReq.InqMmbNo).Find(&inqId).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbInfoInq-->inqRegId InqMmbNo : ", pMmbInfoReq.InqMmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600002, err.Error())
		return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
	}

	// 조회하는 회원 상태코드
	err = db.Select("mmb_st_cd").Table("mmb_info").Where("mmb_no = ?", pMmbInfoReq.InqMmbNo).Find(&inqStCd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbInfoInq-->inqStCd InqMmbNo : ", pMmbInfoReq.InqMmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600010, err.Error())
		return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
	}
	// 본인 친구들 ID
	err = db.Select("mmb_frnd_reg_id").Table("mmb_frnd").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Scan(&frndId).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbInfoInq-->frndId SlfMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600003, err.Error())
		return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
	}

	// 본인 기준 차단한 회원ID
	err = db.Select("blk_mmb_reg_id").Table("mmb_blk").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Scan(&blkId).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbInfoInq-->frndId SlfMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600006, err.Error())
		return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
	}

	// 탈퇴회원을 제외한 회원정보조회
	if strings.Compare(inqStCd, "MB00500007") != 0 {

		switch actInfoRlseYn {
		// 활동정보공개 ON 인 경우
		case "Y":
			// 카르텔정보가 있을경우
			if strings.Compare(pMmbInfoReq.CartNo, "") != 0 {
				// 회원번호, 프로필NFT카드이미지, 닉네임, 상태메시지, 방문자수, 작성글수 조회
				subQuery1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbInfoReq.InqMmbNo)
				subQuery2 := db.Select("COUNT(cp.cart_post_reg_id)").Table("(SELECT cart_reg_id FROM cart WHERE cart_no = ?) as c", pMmbInfoReq.CartNo)
				subQuery2 = subQuery2.Joins("INNER JOIN cart_brd cb ON c.cart_reg_id = cb.cart_reg_id")
				subQuery2 = subQuery2.Joins("INNER JOIN cart_post cp ON cb.cart_brd_reg_id = cp.cart_brd_reg_id AND cp.mmb_reg_id = (?) AND cp.post_st_cd = 'CA00900002'", subQuery1)
				dbMmbInfo := db.Select("mi.mmb_no, IFNULL(mpi.file_logic_path, '') as img_logic_path, mi.nick, IFNULL(mi.st_msg, '') as st_msg, IFNULL(mnci.vist_tcnt, 0) as vist_tcnt, (?) AS cart_post_cnt", subQuery2).Table("mmb_info mi")
				dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")
				dbMmbInfo = dbMmbInfo.Joins("INNER JOIN mmb_ntry_cart_info mnci ON mi.mmb_reg_id = mnci.mmb_reg_id and mnci.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pMmbInfoReq.CartNo)
				dbMmbInfo = dbMmbInfo.Where("mi.mmb_reg_id = (?)", subQuery1)
				if err = dbMmbInfo.Find(&mmbInfoReply.MmbBasicInfo).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(Y)-->CartNo(Y)-->Find", dbMmbInfo.Error.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600005, err.Error())
					return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
				}

				// 관심분야 조회
				subQuery3 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
				dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
				dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery3)
				dbCncrnSphr = dbCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = (?)", subQuery1)
				if err = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(Y)-->CartNo(Y)-->CncrnSphr-->Scan", dbCncrnSphr.Error.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600007, err.Error())
					return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
				}

				// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
				if mmbInfoReply.CncrnSphrList == nil {
					mmbInfoReply.CncrnSphrList = make([]bmlmafiacommon.CncrnSphrList, 0)
				}

				// 대상이 본인일 경우
				mmbInfoReply.MmbBasicInfo.SelfYn = "N"
				if pMmbInfo.MmbNo == pMmbInfoReq.InqMmbNo {
					mmbInfoReply.MmbBasicInfo.SelfYn = "Y"
				}

				// 친구목록에 해당회원이 있는지 확인
				mmbInfoReply.MmbBasicInfo.MmbFrndYn = "N"
				for _, v := range frndId {
					if v == inqId {
						mmbInfoReply.MmbBasicInfo.MmbFrndYn = "Y"
						break
					}
				}
				// 차단목록에 해당회원이 있는지 확인
				mmbInfoReply.MmbBasicInfo.BlkMmbYn = "N"
				for _, v := range blkId {
					if v == inqId {
						mmbInfoReply.MmbBasicInfo.BlkMmbYn = "Y"
						break
					}
				}

				// 카르텔정보가 없을경우
			} else if strings.Compare(pMmbInfoReq.CartNo, "") == 0 {
				// 회원번호, 프로필NFT카드이미지, 닉네임, 상태메시지 조회
				subQuery1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbInfoReq.InqMmbNo)
				dbMmbInfo := db.Select("mi.mmb_no, IFNULL(mpi.file_logic_path, '') as img_logic_path, mi.nick, IFNULL(mi.st_msg, '') as st_msg").Table("mmb_info mi")
				dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")
				dbMmbInfo = dbMmbInfo.Where("mi.mmb_reg_id = (?)", subQuery1)

				if err = dbMmbInfo.Find(&mmbInfoReply.MmbBasicInfo).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(Y)-->CartNo(N)-->Find", dbMmbInfo.Error.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600005, err.Error())
					return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
				}
				// 관심분야 조회
				subQuery3 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
				dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
				dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery3)
				dbCncrnSphr = dbCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = (?)", subQuery1)
				if err = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(Y)-->CartNo(N)-->CncrnSphr-->Scan", dbCncrnSphr.Error.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600007, err.Error())
					return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
				}
				// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
				if mmbInfoReply.CncrnSphrList == nil {
					mmbInfoReply.CncrnSphrList = make([]bmlmafiacommon.CncrnSphrList, 0)
				}

				// 대상이 본인일 경우
				mmbInfoReply.MmbBasicInfo.SelfYn = "N"
				if pMmbInfo.MmbNo == pMmbInfoReq.InqMmbNo {
					mmbInfoReply.MmbBasicInfo.SelfYn = "Y"
				}

				// 친구목록에 해당회원이 있는지 확인
				mmbInfoReply.MmbBasicInfo.MmbFrndYn = "N"
				for _, v := range frndId {
					if v == inqId {
						mmbInfoReply.MmbBasicInfo.MmbFrndYn = "Y"
						break
					}
				}
				// 차단목록에 해당회원이 있는지 확인
				mmbInfoReply.MmbBasicInfo.BlkMmbYn = "N"
				for _, v := range blkId {
					if v == inqId {
						mmbInfoReply.MmbBasicInfo.BlkMmbYn = "Y"
						break
					}
				}
			}

		// 활동정보공개가 OFF인 경우
		case "N":
			// 회원번호, 프로필NFT카드이미지, 닉네임, 상태메시지 조회
			subQuery1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbInfoReq.InqMmbNo)
			dbMmbInfo := db.Select("mi.mmb_no, IFNULL(mpi.file_logic_path, '') as img_logic_path, mi.nick, IFNULL(mi.st_msg, '') as st_msg").Table("mmb_info mi")
			dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")
			dbMmbInfo = dbMmbInfo.Where("mi.mmb_reg_id = (?)", subQuery1)

			if err = dbMmbInfo.Find(&mmbInfoReply.MmbBasicInfo).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(N)-->Find", dbMmbInfo.Error.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600005, err.Error())
				return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
			}
			// 관심분야 조회
			subQuery3 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
			dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
			dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery3)
			dbCncrnSphr = dbCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = (?)", subQuery1)
			dbCncrnSphr = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList)
			if err = dbCncrnSphr.Scan(&mmbInfoReply.CncrnSphrList).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfo(N)-->CncrnSphr-->Scan", dbCncrnSphr.Error.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600007, err.Error())
				return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
			}
			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if mmbInfoReply.CncrnSphrList == nil {
				mmbInfoReply.CncrnSphrList = make([]bmlmafiacommon.CncrnSphrList, 0)
			}

			// 대상이 본인일 경우
			mmbInfoReply.MmbBasicInfo.SelfYn = "N"
			if pMmbInfo.MmbNo == pMmbInfoReq.InqMmbNo {
				mmbInfoReply.MmbBasicInfo.SelfYn = "Y"
			}

			// 친구목록에 해당회원이 있는지 확인
			mmbInfoReply.MmbBasicInfo.MmbFrndYn = "N"
			for _, v := range frndId {
				if v == inqId {
					mmbInfoReply.MmbBasicInfo.MmbFrndYn = "Y"
					break
				}
			}
			// 차단목록에 해당회원이 있는지 확인
			mmbInfoReply.MmbBasicInfo.BlkMmbYn = "N"
			for _, v := range blkId {
				if v == inqId {
					mmbInfoReply.MmbBasicInfo.BlkMmbYn = "Y"
					break
				}
			}

		default:
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfoRlseYn : ", actInfoRlseYn)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600009Msg)
			return false, bcnmafiacommon.E000600004, bcnmafiacommon.E000600004Msg, bmlmafiacommon.MmbInfoReply{}
		}
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->inqStCd : ", inqStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600008Msg)
		return false, bcnmafiacommon.E000600008, bcnmafiacommon.E000600008Msg, bmlmafiacommon.MmbInfoReply{}
	}

	return true, "", "", mmbInfoReply
}

// MmbNtryCartListInqV110 : 회원가입카르텔목록조회V110
// @Summary : MAF_099
// @Description : 활동정보공개를 한 회원에 한해 그 회원이 가입한 카르텔목록조회 가능
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbNtryCartListReq *bmlmafiacommon.MmbNtryCartListReq
// @Return bool, string, string, bmlmafiacommon.MmbNtryCartListReply
func MmbNtryCartListInqV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbNtryCartListReq *bmlmafiacommon.MmbNtryCartListReq) (bool, string, string, bmlmafiacommon.MmbNtryCartListReply) {

	var (
		mmbNtryCartListReply bmlmafiacommon.MmbNtryCartListReply
		actInfoRlseYn        string // 활동정보공개여부
	)

	// 조회하는 회원의 활동정보공개 여부
	d1 := db.Select("act_info_rlse_yn").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbNtryCartListReq.InqMmbNo)
	if err := d1.Find(&actInfoRlseYn).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbNtryCartListInq-->Scan", d1.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700016, err.Error())
		return false, bcnmafiacommon.E000700016, bcnmafiacommon.E000700016Msg, bmlmafiacommon.MmbNtryCartListReply{}
	}

	// 조회대상의 활동정보공개가 Y일때
	if strings.Compare(actInfoRlseYn, "Y") == 0 {

		// 회원의 가입한 카르텔 목록조회
		subQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pMmbNtryCartListReq.InqMmbNo)
		dbMmbNtryCartList := db.Scopes(utility.MblePaginate(int(pMmbNtryCartListReq.PageNo), int(pMmbNtryCartListReq.Pagerecnum), "mnci.ntry_aprdt ASC"))
		dbMmbNtryCartList = dbMmbNtryCartList.Select("c.cart_no, c.cart_nm, ci.img_logic_path").Table("cart c").Joins("INNER JOIN cart_img ci ON ci.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbMmbNtryCartList = dbMmbNtryCartList.Joins("INNER JOIN mmb_ntry_cart_info mnci ON mnci.cart_reg_id = c.cart_reg_id AND mnci.mmb_reg_id = (?) AND mnci.cart_ntry_st_cd = 'CA00300004'", subQuery)
		if err := dbMmbNtryCartList.Scan(&mmbNtryCartListReply.CartSrchRslt).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbNtryCartListInq-->Scan", dbMmbNtryCartList.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700016, err.Error())
			return false, bcnmafiacommon.E000700016, bcnmafiacommon.E000700016Msg, bmlmafiacommon.MmbNtryCartListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if mmbNtryCartListReply.CartSrchRslt == nil {
			mmbNtryCartListReply.CartSrchRslt = make([]bmlmafiacommon.CartSrchRslt, 0)
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbInfoInq-->actInfoRlseYn : ", actInfoRlseYn)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000600009)
		return false, bcnmafiacommon.E000700016, bcnmafiacommon.E000700016Msg, bmlmafiacommon.MmbNtryCartListReply{}
	}

	return true, "", "", mmbNtryCartListReply
}

// LgnMainPoupInfoInq : 로그인 메인 팝업 정보 조회
// @Summary :
// @Description : 로그인 메인 화면 공지 팝업용
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiMttrInfoReq *bmlmafiamem.NotiMttrInfoReq
// @Return bool, string, string, bmlmafiamem.NotiMttrInfoReply
func LgnMainPoupInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pLgnMainPoupInfoReqInfo *bmlmafiacommon.LgnMainPoupInfoReqInfo) (bmlmafiacommon.LgnMainPoupInfoReplyInfo, bool, string, string) {

	var lgnMainPoupInfoReplyInfo bmlmafiacommon.LgnMainPoupInfoReplyInfo

	dbNotiMttrInfo := db.Select("noti_no as poup_id, noti_title, noti_ctt").Table("noti_mttr").Where("noti_strdt <= now()").Where("noti_enddt >= now()").Where("main_bltn_yn = 'Y'")

	if err := dbNotiMttrInfo.Find(&lgnMainPoupInfoReplyInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LgnMainPoupInfoInq-->noti_mttr", dbNotiMttrInfo.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
		return lgnMainPoupInfoReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return lgnMainPoupInfoReplyInfo, true, "", ""
}

// GetPGAcsTkn : PG 액세스토큰 획득
// @Summary : PG 로그인 후 액세스 토큰을 반환함
// @Description :
// @Param pMmbInfo bmlmafiamem.MmbInfo
// @Return string, error
func GetPGAcsTkn(pMmbInfo bmlmafiamem.MmbInfo) (string, error) {
	// aws secrets manager에서 저장된 key-value쌍 데이터들을 가져옴
	var secrets utility.Secrets
	value := utility.GetSecretValue(utility.GetSecretManagerClient(), useConfig.SecretName)
	if err := json.Unmarshal([]byte(value), &secrets); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetPGAcsTkn->Unmarshal", "src: ", value)
		return "", err
	}

	// pg사의 계정정보로 로그인 후 토큰발급
	err, loginRes := utility.Login(secrets)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetPGAcsTkn-->Login", "secrets: ", fmt.Sprintf("%#v", secrets))
		return "", err
	}

	if loginRes.Status != http.StatusOK {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetPGAcsTkn-->Login response err", fmt.Sprintf("%#v", loginRes))
		return "", err
	}
	return loginRes.Content.AccessToken, nil
}

package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/utility"
	"database/sql"
	"strings"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CartSscrpPlanListInqReqInfo : 카르텔 구독 플랜 목록 조회
// @Summary : 카르텔 구독 플랜 목록을 조회한다.
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, bmlmafiacart.CartSscrpPlanListInqReply
func CartSscrpPlanListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanListInq *bmlmafiassc.CartSscrpPlanListInq) (bool, string, string, bmlmafiassc.CartSscrpPlanListInqReply) {
	var ret bmlmafiassc.CartSscrpPlanListInqReply

	if authInfo, err := cartAdminAuthInfo(db, pCartSscrpPlanListInq.CartNo, pMmbInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "dbSscrpPlanInfo-->cartAdminAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanListInqReply{}
	} else {
		if strings.Compare(authInfo.CartMmbDvCd, "CA02500001") != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "dbSscrpPlanInfo-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
			return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanListInqReply{}
		}
	}

	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_st_cd,
		cc1.com_cd_nm as sscrp_plan_st_nm,
		sp.sscrp_plan_lvl,
		spi.img_phyc_path,
		sp.sscrp_amt
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanListInq.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sp.sscrp_plan_st_cd")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ?", pCartSscrpPlanListInq.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Order("sscrp_plan_lvl ASC")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Scan(&ret.SscrpPlanList)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "dbSscrpPlanInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanListInqReply{}
	}

	ret.CartNo = pCartSscrpPlanListInq.CartNo

	// null 반환 방지 코드
	if ret.SscrpPlanList == nil {
		ret.SscrpPlanList = make([]bmlmafiassc.SscrpPlan, 0)
	}

	return true, "", "", ret
}

// CartSscrpPlanDtlsInfoInqReqInfo : 카르텔 구독 플랜 상세 정보 조회
// @Summary : 카르텔 구독 플랜 상세 정보를 조회한다.
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, bmlmafiacart.CartSscrpPlanListInqReply
func CartSscrpPlanDtlsInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanDtlsInfoInq *bmlmafiassc.CartSscrpPlanDtlsInfoInq) (bool, string, string, bmlmafiassc.CartSscrpPlanDtlsInfoInqReply) {
	var ret bmlmafiassc.CartSscrpPlanDtlsInfoInqReply

	if authInfo, err := cartAdminAuthInfo(db, pCartSscrpPlanDtlsInfoInq.CartNo, pMmbInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanDtlsInfoInqReqInfo-->cartAdminAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanDtlsInfoInqReply{}
	} else {
		if strings.Compare(authInfo.CartMmbDvCd, "CA02500001") != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanDtlsInfoInqReqInfo-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
			return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanDtlsInfoInqReply{}
		}
	}

	dbSscrpPlanInfo := db.Select(`
		c.cart_no,
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_destn,
		sp.sscrp_plan_st_cd,
		cc1.com_cd_nm as sscrp_plan_st_nm,
		spi.img_resol_cd,
		spi.img_phyc_path,
		sp.sscrp_mms_cnt,
		sp.sscrp_amt
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanDtlsInfoInq.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sp.sscrp_plan_st_cd")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("sp.sscrp_plan_no = ? AND cart_no = ?", pCartSscrpPlanDtlsInfoInq.SscrpPlanNo, pCartSscrpPlanDtlsInfoInq.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&ret)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanDtlsInfoInqReqInfo-->dbSscrpPlanInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanDtlsInfoInqReply{}
	}

	// 서브 쿼리
	dbSscrpPlanPmtSubQuery := db.Select(`
		sppmsi.sscrp_plan_pmt_metd_reg_id,
		sppmsi.sscrp_plan_pmt_metd_basc_reg_id,
		sppmsi.cart_reg_id,
		sppmsi.sscrp_plan_reg_id,
		sppmsi.regdt,
		sppmsi.regr
	`)
	dbSscrpPlanPmtSubQuery = dbSscrpPlanPmtSubQuery.Table("sscrp_plan_pmt_metd_settp_info sppmsi")
	dbSscrpPlanPmtSubQuery = dbSscrpPlanPmtSubQuery.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
	dbSscrpPlanPmtSubQuery = dbSscrpPlanPmtSubQuery.Joins("JOIN cart c ON c.cart_reg_id = sp.cart_reg_id")
	dbSscrpPlanPmtSubQuery = dbSscrpPlanPmtSubQuery.Where("c.cart_no = ? AND sp.sscrp_plan_no = ?", pCartSscrpPlanDtlsInfoInq.CartNo, pCartSscrpPlanDtlsInfoInq.SscrpPlanNo)

	// 메인 쿼리
	dbSscrpPlanPmtInfo := db.Select(`
		sppmbi.sscrp_plan_pmt_metd_no,
		sppmbi.pmt_typ_cd,

		sppmbi.blkchn_dv_cd,
		sppmbi.coin_tkn_cd,
		CASE
			WHEN sscrp_plan_pmt_metd_reg_id = "" THEN "N"
			WHEN sscrp_plan_pmt_metd_reg_id IS NULL THEN "N"
			ELSE "Y"
		END as use_yn
	`)
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Table("sscrp_plan_pmt_metd_basc_info sppmbi")
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Joins("LEFT OUTER JOIN (?) as pmi ON pmi.sscrp_plan_pmt_metd_basc_reg_id = sppmbi.sscrp_plan_pmt_metd_basc_reg_id", dbSscrpPlanPmtSubQuery)
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Scan(&ret.PmtMetdList)
	if err := dbSscrpPlanPmtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCreBascInfoInqReqInfo-->dbSscrpPlanPmtInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// CartSscrpPlanCreBascInfoInqReqInfo : 카르텔 구독 플랜 생성 기준 정보 조회
// @Summary : 카르텔 구독 플랜 상세 정보를 조회한다.
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, bmlmafiacart.CartSscrpPlanCreBascInfoInqReqInfoReply
func CartSscrpPlanCreBascInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanCreBascInfoInq *bmlmafiassc.CartSscrpPlanCreBascInfoInq) (bool, string, string, bmlmafiassc.CartSscrpPlanCreBascInfoInqReply) {
	var ret bmlmafiassc.CartSscrpPlanCreBascInfoInqReply

	if authInfo, err := cartAdminAuthInfo(db, pCartSscrpPlanCreBascInfoInq.CartNo, pMmbInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCreBascInfoInqReqInfo-->cartAdminAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCreBascInfoInqReply{}
	} else {
		if strings.Compare(authInfo.CartMmbDvCd, "CA02500001") != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCreBascInfoInqReqInfo-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
			return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCreBascInfoInqReply{}
		}
	}

	dbCartInfo := db.Select("sscrp_plan_comm_rt")
	dbCartInfo = dbCartInfo.Table("cart c")
	dbCartInfo = dbCartInfo.Where("c.cart_no = ?", pCartSscrpPlanCreBascInfoInq.CartNo)
	dbCartInfo = dbCartInfo.Take(&ret)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCreBascInfoInqReqInfo-->dbSscrpPlanInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCreBascInfoInqReply{}
	}

	// 서브 쿼리
	dbSscrpPlanPmtSubQuery := db.Select(`
		sppmsi.sscrp_plan_pmt_metd_reg_id,
		sppmsi.sscrp_plan_pmt_metd_basc_reg_id,
		sppmsi.cart_reg_id,
		sppmsi.sscrp_plan_reg_id,
		sppmsi.regdt,
		sppmsi.regr
	`)
	dbSscrpPlanPmtSubQuery = dbSscrpPlanPmtSubQuery.Table("sscrp_plan_pmt_metd_settp_info sppmsi")
	dbSscrpPlanPmtSubQuery = dbSscrpPlanPmtSubQuery.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
	dbSscrpPlanPmtSubQuery = dbSscrpPlanPmtSubQuery.Joins("JOIN cart c ON c.cart_reg_id = sp.cart_reg_id")
	dbSscrpPlanPmtSubQuery = dbSscrpPlanPmtSubQuery.Where("c.cart_no = ? AND sp.sscrp_plan_no = ?", pCartSscrpPlanCreBascInfoInq.CartNo, pCartSscrpPlanCreBascInfoInq.SscrpPlanNo)

	// 메인 쿼리
	dbSscrpPlanPmtInfo := db.Select(`
		sppmbi.sscrp_plan_pmt_metd_no,
		sppmbi.pmt_typ_cd,
		sppmbi.sscrp_plan_pmt_metd_st_cd,
		sppmbi.blkchn_dv_cd,
		sppmbi.coin_tkn_cd,
		CASE
			WHEN sscrp_plan_pmt_metd_reg_id = "" THEN "N"
			WHEN sscrp_plan_pmt_metd_reg_id IS NULL THEN "N"
			ELSE "Y"
		END as use_yn
	`)
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Table("sscrp_plan_pmt_metd_basc_info sppmbi")
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Joins("LEFT OUTER JOIN (?) as pmi ON pmi.sscrp_plan_pmt_metd_basc_reg_id = sppmbi.sscrp_plan_pmt_metd_basc_reg_id", dbSscrpPlanPmtSubQuery)
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Scan(&ret.PmtMetdList)
	if err := dbSscrpPlanPmtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCreBascInfoInqReqInfo-->dbSscrpPlanPmtInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCreBascInfoInqReply{}
	}

	return true, "", "", ret
}

// CartSscrpPlanSaveReqInfo : 카르텔 구독 플랜 저장
// @Summary : 카르텔 구독 플랜 저장을 저장한다.
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanSave *bmlmafiacart.CartSscrpPlanSave
// @Return bool, string, string
func CartSscrpPlanSaveReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanSave *bmlmafiassc.CartSscrpPlanSave) (bool, string, string) {

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartSscrpPlanSave.Pin_No)

	// pin체크
	var isValid bool
	dbMmbInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM mmb_info
			WHERE mmb_reg_id = ? AND pin_no = ?
		)
	`, pMmbInfo.MmbRegId, hashPinNo)
	if err := dbMmbInfo.Take(&isValid).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg
	}

	if !isValid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->isValid")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800004, isValid)
		return false, bcnmafiacommon.E001800004, bcnmafiacommon.E001800004Msg
	}

	if authInfo, err := cartAdminAuthInfo(db, pCartSscrpPlanSave.CartNo, pMmbInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->cartAdminAuthInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg
	} else {
		if strings.Compare(authInfo.CartMmbDvCd, "CA02500001") != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
			return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg
		}
	}

	// 구독 플랜 존재여부 확인
	var isExists bool
	dbExistSscrpPlan := db.Raw(`
		SELECT EXISTS(
			SELECT 1 
			FROM sscrp_plan sp 
			JOIN cart c ON c.cart_reg_id = sp.cart_reg_id 
			WHERE sp.sscrp_plan_no = ? AND c.cart_no = ?
		)`, pCartSscrpPlanSave.SscrpPlanNo, pCartSscrpPlanSave.CartNo)
	if err := dbExistSscrpPlan.Take(&isExists).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg
	}

	if !isExists {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->isExists")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, isExists)
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 카르텔 등록 ID 쿼리
	var cartRegID string
	dbCartInfo := db.Select("cart_reg_id")
	dbCartInfo = dbCartInfo.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ?", pCartSscrpPlanSave.CartNo)
	dbCartInfo = dbCartInfo.Take(&cartRegID)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbCartInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
	}

	// 기존 구독 플랜 정보 쿼리
	var sscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbSscrpPlanInfo := db.Table("sscrp_plan")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("sscrp_plan_no = ?", pCartSscrpPlanSave.SscrpPlanNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&sscrpPlanInfo)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbSscrpPlanInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
	}

	sscrpAmtDec := decimal.NewFromInt(sscrpPlanInfo.SscrpAmt).Div(decimal.NewFromInt(10)).Ceil()

	sscrpPlanChgInfo := dbmlmafiassc.SscrpPlanChgPtcl{
		Chgdt:          srvrTime,
		SscrpPlanRegId: sscrpPlanInfo.SscrpPlanRegId,
		CartRegId:      cartRegID,
		SscrpPlanNo:    sscrpPlanInfo.SscrpPlanNo,
		SscrpPlanNm:    sscrpPlanInfo.SscrpPlanNm,
		SscrpPlanDestn: sscrpPlanInfo.SscrpPlanDestn,
		SscrpPlanLvl:   sscrpPlanInfo.SscrpPlanLvl,
		SscrpPlanStCd:  sscrpPlanInfo.SscrpPlanStCd,
		SscrpMmsCnt:    sscrpPlanInfo.SscrpMmsCnt,
		SscrpAmt:       sscrpPlanInfo.SscrpAmt,
		SscrpAmtVat:    sscrpAmtDec.BigInt().Int64(),
	}

	newSscrpPlanInfo := dbmlmafiassc.SscrpPlan{
		Moddt: sql.NullTime{Time: srvrTime, Valid: true},
	}

	// 구독 플랜 이름
	if strings.Compare(pCartSscrpPlanSave.SscrpPlanNm, "") != 0 {
		newSscrpPlanInfo.SscrpPlanNm = pCartSscrpPlanSave.SscrpPlanNm
		sscrpPlanChgInfo.SscrpPlanNm = pCartSscrpPlanSave.SscrpPlanNm
	}

	// 구독 플랜 설명
	newSscrpPlanInfo.SscrpPlanDestn = pCartSscrpPlanSave.SscrpPlanDestn
	sscrpPlanChgInfo.SscrpPlanDestn = pCartSscrpPlanSave.SscrpPlanNm

	// 구독 플랜 가격
	if pCartSscrpPlanSave.SscrpPlanPrice >= 3000 {
		newSscrpPlanInfo.SscrpAmt = pCartSscrpPlanSave.SscrpPlanPrice
		sscrpPlanChgInfo.SscrpAmt = pCartSscrpPlanSave.SscrpPlanPrice

		vat := decimal.NewFromInt(sscrpPlanInfo.SscrpAmt).Div(decimal.NewFromInt(10)).Ceil()
		sscrpPlanChgInfo.SscrpAmtVat = vat.BigInt().Int64()
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 구독 플랜 업데이트
	dbSscrpPlanUpdate := tx.Table("sscrp_plan sp")
	dbSscrpPlanUpdate = dbSscrpPlanUpdate.Where("sscrp_plan_no = ? AND cart_reg_id = ?", pCartSscrpPlanSave.SscrpPlanNo, cartRegID)
	dbSscrpPlanUpdate = dbSscrpPlanUpdate.Updates(&newSscrpPlanInfo)
	if err := dbSscrpPlanUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbSscrpPlanUpdate.Updates")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
	}

	// 구독 플랜 이미지 정보가 있는지 확인
	var isExistsImg bool
	dbIsExistsImgInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM sscrp_plan_img
			WHERE sscrp_plan_reg_id = ?
		)
	`, sscrpPlanInfo.SscrpPlanRegId)
	if err := dbIsExistsImgInfo.Take(&isExistsImg).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbIsExistsImgInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
	}

	if isExistsImg {
		// 구독 플랜 이미지 업데이트
		sscrpPlanImgInfo := dbmlmafiassc.SscrpPlanImg{
			ImgPhycPath: pCartSscrpPlanSave.ImgFilePath,
			Moddt:       sql.NullTime{Time: srvrTime, Valid: true},
		}
		dbSscrpPlanImgUpdates := tx.Table("sscrp_plan_img")
		dbSscrpPlanImgUpdates = dbSscrpPlanImgUpdates.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
		dbSscrpPlanImgUpdates = dbSscrpPlanImgUpdates.Updates(&sscrpPlanImgInfo)
		if err := dbSscrpPlanImgUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbSscrpPlanImgUpdates.Update")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
			return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
		}
	} else {
		sscrpPlanImgInfo := dbmlmafiassc.SscrpPlanImg{
			SscrpPlanRegId: sscrpPlanInfo.SscrpPlanRegId,
			ImgResolCd:     "CM00300064",
			ImgPhycPath:    pCartSscrpPlanSave.ImgFilePath,
			Regdt:          srvrTime,
		}

		if err := tx.Create(&sscrpPlanImgInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
			return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
		}
	}

	for _, pmtMetdList := range pCartSscrpPlanSave.PmtMetdList {
		// 이전에 설정한 데이터가 있는지 확인
		var pmtMetdSettRegID string
		dbPmtMetdSettpInfo := db.Select("sppmsi.sscrp_plan_pmt_metd_reg_id")
		dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Table("sscrp_plan_pmt_metd_settp_info sppmsi")
		dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Joins("JOIN sscrp_plan_pmt_metd_basc_info sppmbi ON sppmbi.sscrp_plan_pmt_metd_basc_reg_id = sppmsi.sscrp_plan_pmt_metd_basc_reg_id")
		dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
		dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Joins("JOIN cart c ON c.cart_reg_id = sppmsi.cart_reg_id")
		dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("c.cart_no = ? AND sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_no = ?", pCartSscrpPlanSave.CartNo, pCartSscrpPlanSave.SscrpPlanNo, pmtMetdList.SscrpPlanPmtMetdNo)
		dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Limit(1).Find(&pmtMetdSettRegID)
		if err := dbPmtMetdSettpInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbPmtMetdSettpInfo.Find")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
			return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
		}

		switch pmtMetdList.UseYn {
		case "Y":
			// 이전에 설정한 데이터가 없을 때만 insert
			if strings.Compare(pmtMetdSettRegID, "") == 0 {
				var pmtMetdBascRegID string
				dbPmtMetdBascInfo := db.Select("sscrp_plan_pmt_metd_basc_reg_id")
				dbPmtMetdBascInfo = dbPmtMetdBascInfo.Table("sscrp_plan_pmt_metd_basc_info")
				dbPmtMetdBascInfo = dbPmtMetdBascInfo.Where("sscrp_plan_pmt_metd_no = ?", pmtMetdList.SscrpPlanPmtMetdNo)
				dbPmtMetdBascInfo = dbPmtMetdBascInfo.Take(&pmtMetdBascRegID)
				if err := dbPmtMetdBascInfo.Error; err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbPmtMetdBascInfo.Take")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
					return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
				}

				var cartRegID string
				dbCartInfo := db.Select("cart_reg_id")
				dbCartInfo = dbCartInfo.Table("cart")
				dbCartInfo = dbCartInfo.Where("cart_no = ?", pCartSscrpPlanSave.CartNo)
				dbCartInfo = dbCartInfo.Take(&cartRegID)
				if err := dbCartInfo.Error; err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbCartInfo.Take")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
					return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
				}

				var sscrpPlanRegID string
				dbSscrpPlanInfo := db.Select("sscrp_plan_reg_id")
				dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan")
				dbSscrpPlanInfo = dbSscrpPlanInfo.Where("sscrp_plan_no = ?", pCartSscrpPlanSave.SscrpPlanNo)
				dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&sscrpPlanRegID)
				if err := dbSscrpPlanInfo.Error; err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbSscrpPlanInfo.Take")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
					return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
				}

				pmtMetdSettpInfo := dbmlmafiassc.SscrpPlanPmtMetdSettpInfo{
					SscrpPlanPmtMetdRegId:     utility.MakeBizID("SM", 4),
					SscrpPlanPmtMetdBascRegId: pmtMetdBascRegID,
					CartRegId:                 cartRegID,
					SscrpPlanRegId:            sscrpPlanRegID,
					Regdt:                     srvrTime,
				}

				if err := tx.Create(&pmtMetdSettpInfo).Error; err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->tx.Create")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
					return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
				}
			}

		case "N":
			// 이전에 설정한 데이터가 있을 때만 delete
			if strings.Compare(pmtMetdSettRegID, "") != 0 {
				dbPmtSettpDelete := tx.Table("sscrp_plan_pmt_metd_settp_info").Where("sscrp_plan_pmt_metd_reg_id = ?", pmtMetdSettRegID).Delete(&dbmlmafiassc.SscrpPlanPmtMetdSettpInfo{})
				if err := dbPmtSettpDelete.Error; err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->dbPmtSettpDelete.Delete")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
					return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
				}
			}
		default:
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->UseYn data error")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001)
			return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo-->tx.Commit")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
	}

	return true, "", ""
}

// CartSscrpPosbPlanListInqReqInfo : 카르텔 구독 가능 플랜 목록 조회
// @Summary : 카르텔 구독 가능 플랜 목록을 반환한다.
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPosbPlanListInq *bmlmafiacart.CartSscrpPosbPlanListInq
// @Return bool, string, string, bmlmafiassc.CartSscrpPosbPlanListInqReply
func CartSscrpPosbPlanListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPosbPlanListInq *bmlmafiassc.CartSscrpPosbPlanListInq) (bool, string, string, bmlmafiassc.CartSscrpPosbPlanListInqReply) {
	var ret bmlmafiassc.CartSscrpPosbPlanListInqReply

	// 구독 플랜 존재여부 확인
	var isExists bool
	dbExistSscrpPlan := db.Raw(`
		SELECT EXISTS(
			SELECT 1 
			FROM sscrp_plan sp 
			JOIN cart c ON c.cart_reg_id = sp.cart_reg_id 
			WHERE sp.sscrp_plan_no = ? AND c.cart_no = ?
		)`, pCartSscrpPosbPlanListInq.SscrpPlanNo, pCartSscrpPosbPlanListInq.CartNo)
	if err := dbExistSscrpPlan.Take(&isExists).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPosbPlanListInqReqInfo-->dbExistSscrpPlan.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPosbPlanListInqReply{}
	}

	if !isExists {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPosbPlanListInqReqInfo-->isExists")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, isExists)
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPosbPlanListInqReply{}
	}

	// 카르텔 번호 검증
	var isExistsCartNo bool
	dbIsExistsCartNo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart
			WHERE cart_no = ? AND cart_st_cd = 'CA00100002'
		)
	`, pCartSscrpPosbPlanListInq.CartNo)
	if err := dbIsExistsCartNo.Take(&isExistsCartNo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPosbPlanListInqReqInfo-->dbIsExistsCartNo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPosbPlanListInqReply{}
	}

	if !isExistsCartNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPosbPlanListInqReqInfo-->isExistsCartNo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800005, isExistsCartNo)
		return false, bcnmafiacommon.E001800005, bcnmafiacommon.E001800005Msg, bmlmafiassc.CartSscrpPosbPlanListInqReply{}
	}

	ret.CartNo = pCartSscrpPosbPlanListInq.CartNo

	// 기존에 구독중인 플랜정보 쿼리
	dbCurSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_no as cur_sscrp_plan_no,
		sp.sscrp_plan_nm as cur_sscrp_plan_nm,
		cc1.com_cd_nm as cur_sscrp_plan_st_nm,
		sp.sscrp_plan_lvl as cur_sscrp_plan_lvl,
		spi.img_phyc_path as cur_sscrp_plan_img_url,
		msp.enddt as cur_sscrp_enddt,
		sp.sscrp_amt as cur_sscrp_plan_price
	`)
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Table("sscrp_plan sp")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPosbPlanListInq.CartNo)
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sp.sscrp_plan_st_cd")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("JOIN mmb_sscrp_plan msp ON msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Where("cart_no = ? AND msp.mmb_reg_id = ? AND mmb_sscrp_st_cd = 'SS00400001'", pCartSscrpPosbPlanListInq.CartNo, pMmbInfo.MmbRegId)
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Limit(1).Find(&ret)
	if err := dbCurSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "dbSscrpPlanInfo-->dbCurSscrpPlanInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPosbPlanListInqReply{}
	}

	// 목록으로 보여줄 구독 플랜 쿼리
	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_st_cd,
		cc1.com_cd_nm as sscrp_plan_st_nm,
		sp.sscrp_plan_lvl,
		spi.img_phyc_path,
		sp.sscrp_amt
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPosbPlanListInq.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sp.sscrp_plan_st_cd")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ?", pCartSscrpPosbPlanListInq.CartNo)

	// 기존에 구독중인 플랜이 있을 때, 구독중인 플랜보다 높은 등급만 쿼리
	if strings.Compare(ret.CurSscrpPlanNo, "") != 0 {
		dbSscrpPlanInfo = dbSscrpPlanInfo.Where("sp.sscrp_plan_lvl < ?", ret.CurSscrpPlanLvl)
	}
	dbSscrpPlanInfo = dbSscrpPlanInfo.Order("sscrp_plan_lvl ASC")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Scan(&ret.SscrpPlanList)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "dbSscrpPlanInfo-->dbSscrpPlanInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPosbPlanListInqReply{}
	}

	// null 방지 코드
	if ret.SscrpPlanList == nil {
		ret.SscrpPlanList = make([]bmlmafiassc.CartSscrpPosbPlan, 0)
	}

	return true, "", "", ret
}

// CartSscrpPlanPchInfoInqReqInfo : 카르텔 구독 플랜 구매 정보 조회
// @Summary : 카르텔 구독 플랜 구매 정보를 반환한다.
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanPchInfoInq *bmlmafiassc.CartSscrpPlanPchInfoInq
// @Return bool, string, string, bmlmafiassc.CartSscrpPosbPlanListInqReply
func CartSscrpPlanPchInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanPchInfoInq *bmlmafiassc.CartSscrpPlanPchInfoInq) (bool, string, string, bmlmafiassc.CartSscrpPlanPchInfoInqReply) {
	var ret bmlmafiassc.CartSscrpPlanPchInfoInqReply

	// 구독 플랜 존재여부 확인
	var isExists bool
	dbExistSscrpPlan := db.Raw(`
			SELECT EXISTS(
				SELECT 1 
				FROM sscrp_plan sp 
				JOIN cart c ON c.cart_reg_id = sp.cart_reg_id 
				WHERE sp.sscrp_plan_no = ? AND c.cart_no = ?
			)`, pCartSscrpPlanPchInfoInq.SscrpPlanNo, pCartSscrpPlanPchInfoInq.CartNo)
	if err := dbExistSscrpPlan.Take(&isExists).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPchInfoInqReqInfo-->dbExistSscrpPlan.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPchInfoInqReply{}
	}

	if !isExists {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPchInfoInqReqInfo-->isExists")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, isExists)
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPchInfoInqReply{}
	}

	// 카르텔 번호 검증
	var isExistsCartNo bool
	dbIsExistsCartNo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM cart
				WHERE cart_no = ? AND cart_st_cd = 'CA00100002'
			)
		`, pCartSscrpPlanPchInfoInq.CartNo)
	if err := dbIsExistsCartNo.Take(&isExistsCartNo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPchInfoInqReqInfo-->dbIsExistsCartNo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPchInfoInqReply{}
	}

	if !isExistsCartNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPchInfoInqReqInfo-->isExistsCartNo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800005, isExistsCartNo)
		return false, bcnmafiacommon.E001800005, bcnmafiacommon.E001800005Msg, bmlmafiassc.CartSscrpPlanPchInfoInqReply{}
	}

	ret.CartNo = pCartSscrpPlanPchInfoInq.CartNo

	// 구독하려고 하는 플랜의 정보 확인
	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_destn,
		sp.sscrp_amt as sscrp_plan_price,
		sp.sscrp_plan_lvl,
		spi.img_phyc_path as sscrp_plan_img_url
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanPchInfoInq.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sp.sscrp_plan_st_cd")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ? AND sscrp_plan_no = ?", pCartSscrpPlanPchInfoInq.CartNo, pCartSscrpPlanPchInfoInq.SscrpPlanNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&ret)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "dbSscrpPlanInfo-->dbSscrpPlanInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPchInfoInqReply{}
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	ret.SscrpEnddt = srvrTime.AddDate(0, 0, 30).Format("2006-01-02 15:04:05")

	return true, "", "", ret
}

// CartSscrpPlanPmtMetdListInqReqInfo : 카르텔 구독 플랜 결제 수단 목록 조회
// @Summary : 카르텔 구독 플랜 결제 수단 목록을 반환한다.
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanPmtMetdListInq *bmlmafiassc.CartSscrpPlanPmtMetdListInq
// @Return bool, string, string, bmlmafiassc.CartSscrpPlanPmtMetdListInqReply
func CartSscrpPlanPmtMetdListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanPmtMetdListInq *bmlmafiassc.CartSscrpPlanPmtMetdListInq) (bool, string, string, bmlmafiassc.CartSscrpPlanPmtMetdListInqReply) {
	var ret bmlmafiassc.CartSscrpPlanPmtMetdListInqReply

	// 구독 플랜 존재여부 확인
	var isExists bool
	dbExistSscrpPlan := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM sscrp_plan sp
				JOIN cart c ON c.cart_reg_id = sp.cart_reg_id
				WHERE sp.sscrp_plan_no = ? AND c.cart_no = ?
			)`, pCartSscrpPlanPmtMetdListInq.SscrpPlanNo, pCartSscrpPlanPmtMetdListInq.CartNo)
	if err := dbExistSscrpPlan.Take(&isExists).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPmtMetdListInqReqInfo-->dbExistSscrpPlan.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPmtMetdListInqReply{}
	}

	if !isExists {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPmtMetdListInqReqInfo-->isExists")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, isExists)
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPmtMetdListInqReply{}
	}

	// 카르텔 번호 검증
	var isExistsCartNo bool
	dbIsExistsCartNo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM cart
				WHERE cart_no = ? AND cart_st_cd = 'CA00100002'
			)
		`, pCartSscrpPlanPmtMetdListInq.CartNo)
	if err := dbIsExistsCartNo.Take(&isExistsCartNo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPmtMetdListInqReqInfo-->dbIsExistsCartNo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPmtMetdListInqReply{}
	}

	if !isExistsCartNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPmtMetdListInqReqInfo-->isExistsCartNo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800005, isExistsCartNo)
		return false, bcnmafiacommon.E001800005, bcnmafiacommon.E001800005Msg, bmlmafiassc.CartSscrpPlanPmtMetdListInqReply{}
	}

	// 결제 수단 정보 쿼리
	dbSscrpPlanPmtInfo := db.Select(`
		sppmbi.sscrp_plan_pmt_metd_no,
		sppmbi.pmt_typ_cd,
		sppmbi.sscrp_plan_pmt_metd_st_cd,
		sppmbi.blkchn_dv_cd,
		sppmbi.coin_tkn_cd,
		cc1.com_cd_nm as coin_tkn_nm
	`)
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Table("sscrp_plan_pmt_metd_settp_info sppmsi")
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Joins("JOIN sscrp_plan_pmt_metd_basc_info sppmbi ON sppmbi.sscrp_plan_pmt_metd_basc_reg_id = sppmsi.sscrp_plan_pmt_metd_basc_reg_id")
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sppmbi.coin_tkn_cd")
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Where("sp.sscrp_plan_no = ?", pCartSscrpPlanPmtMetdListInq.SscrpPlanNo)
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Scan(&ret.PmtMetdList)
	if err := dbSscrpPlanPmtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanDtlsInfoInqReqInfo-->dbSscrpPlanPmtInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPmtMetdListInqReply{}
	}

	// null 방지 코드
	if ret.PmtMetdList == nil {
		ret.PmtMetdList = make([]bmlmafiassc.CartSscrpPlanPmtMetdPmtMetd, 0)
	}

	return true, "", "", ret
}

// SscrpPlanCoinTknPriceInfoInqReqInfo : 구독 플랜 코인 토큰 가격 정보 조회
// @Summary : 구독 플랜의 코인or토큰 가격 정보를 조회한다
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSscrpPlanCoinTknPriceInfoInq *bmlmafiassc.SscrpPlanCoinTknPriceInfoInq
// @Return bool, string, string, bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply
func SscrpPlanCoinTknPriceInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSscrpPlanCoinTknPriceInfoInq *bmlmafiassc.SscrpPlanCoinTknPriceInfoInq) (bool, string, string, bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply) {
	var ret bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply

	// 구독 플랜 존재여부 확인
	var isExists bool
	dbExistSscrpPlan := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM sscrp_plan sp
				JOIN cart c ON c.cart_reg_id = sp.cart_reg_id
				WHERE sp.sscrp_plan_no = ? AND c.cart_no = ?
			)`, pSscrpPlanCoinTknPriceInfoInq.SscrpPlanNo, pSscrpPlanCoinTknPriceInfoInq.CartNo)
	if err := dbExistSscrpPlan.Take(&isExists).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanCoinTknPriceInfoInqReqInfo-->dbExistSscrpPlan.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply{}
	}

	if !isExists {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanCoinTknPriceInfoInqReqInfo-->isExists")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, isExists)
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply{}
	}

	// 카르텔 번호 검증
	var isExistsCartNo bool
	dbIsExistsCartNo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM cart
				WHERE cart_no = ? AND cart_st_cd = 'CA00100002'
			)
		`, pSscrpPlanCoinTknPriceInfoInq.CartNo)
	if err := dbIsExistsCartNo.Take(&isExistsCartNo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanCoinTknPriceInfoInqReqInfo-->dbIsExistsCartNo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply{}
	}

	if !isExistsCartNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanCoinTknPriceInfoInqReqInfo-->isExistsCartNo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800005, isExistsCartNo)
		return false, bcnmafiacommon.E001800005, bcnmafiacommon.E001800005Msg, bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply{}
	}

	// 결제 수단 정보 쿼리
	dbSscrpPlanPmtInfo := db.Select(`
		sppmbi.blkchn_dv_cd,
		sppmbi.coin_tkn_cd,
		cc1.com_cd_nm as coin_tkn_nm
	`)
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Table("sscrp_plan_pmt_metd_settp_info sppmsi")
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Joins("JOIN sscrp_plan_pmt_metd_basc_info sppmbi ON sppmbi.sscrp_plan_pmt_metd_basc_reg_id = sppmsi.sscrp_plan_pmt_metd_basc_reg_id")
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sppmbi.coin_tkn_cd")
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Where("sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_st_cd = 'SS00100002' AND sppmbi.sscrp_plan_pmt_metd_no = ? AND sp.sscrp_amt = ?", pSscrpPlanCoinTknPriceInfoInq.SscrpPlanNo, pSscrpPlanCoinTknPriceInfoInq.SscrpPlanPmtMetdNo, pSscrpPlanCoinTknPriceInfoInq.SscrpPlanPrice)
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Take(&ret)
	if err := dbSscrpPlanPmtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanCoinTknPriceInfoInqReqInfo-->dbSscrpPlanPmtInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply{}
	}

	// klay price
	coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(pSscrpPlanCoinTknPriceInfoInq.CoinTknCd, "BC00800001")
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SscrpPlanCoinTknPriceInfoInqReqInfo-->GetCoinLegtPriceRatio", "coinBasePrice", coinBasePrice.String())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanCoinTknPriceInfoInqReqInfo-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply{}
	}

	ret.CoinTknQnt = coinBasePrice.Mul(decimal.NewFromInt(pSscrpPlanCoinTknPriceInfoInq.SscrpPlanPrice)).String()

	return true, "", "", ret
}

// SscrpPlanPintPriceInfoInqReqInfo : 구독 플랜 포인트 가격 정보 조회
// @Summary : 구독 플랜의 포인트 가격 정보를 조회한다
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSscrpPlanPintPriceInfoInq *bmlmafiassc.SscrpPlanCoinTknPriceInfoInq
// @Return bool, string, string, bmlmafiassc.SscrpPlanPintPriceInfoInqReply
func SscrpPlanPintPriceInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSscrpPlanPintPriceInfoInq *bmlmafiassc.SscrpPlanPintPriceInfoInq) (bool, string, string, bmlmafiassc.SscrpPlanPintPriceInfoInqReply) {
	var ret bmlmafiassc.SscrpPlanPintPriceInfoInqReply

	// 구독 플랜 존재여부 확인
	var isExists bool
	dbExistSscrpPlan := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM sscrp_plan sp
			JOIN cart c ON c.cart_reg_id = sp.cart_reg_id
			WHERE sp.sscrp_plan_no = ? AND c.cart_no = ?
		)
	`, pSscrpPlanPintPriceInfoInq.SscrpPlanNo, pSscrpPlanPintPriceInfoInq.CartNo)
	if err := dbExistSscrpPlan.Take(&isExists).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanPintPriceInfoInqReqInfo-->dbExistSscrpPlan.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.SscrpPlanPintPriceInfoInqReply{}
	}

	if !isExists {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanPintPriceInfoInqReqInfo-->isExists")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, isExists)
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.SscrpPlanPintPriceInfoInqReply{}
	}

	// 카르텔 번호 검증
	var isExistsCartNo bool
	dbIsExistsCartNo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart
			WHERE cart_no = ? AND cart_st_cd = 'CA00100002'
		)
	`, pSscrpPlanPintPriceInfoInq.CartNo)
	if err := dbIsExistsCartNo.Take(&isExistsCartNo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanPintPriceInfoInqReqInfo-->dbIsExistsCartNo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.SscrpPlanPintPriceInfoInqReply{}
	}

	if !isExistsCartNo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanPintPriceInfoInqReqInfo-->isExistsCartNo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800005, isExistsCartNo)
		return false, bcnmafiacommon.E001800005, bcnmafiacommon.E001800005Msg, bmlmafiassc.SscrpPlanPintPriceInfoInqReply{}
	}

	// 결제 수단 정보 검증
	var isExistsPmt bool
	dbExistsPmtInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM sscrp_plan_pmt_metd_settp_info sppmsi
			JOIN sscrp_plan_pmt_metd_basc_info sppmbi ON sppmbi.sscrp_plan_pmt_metd_basc_reg_id = sppmsi.sscrp_plan_pmt_metd_basc_reg_id
			JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id
			WHERE sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_st_cd = 'SS00100002' AND sppmbi.sscrp_plan_pmt_metd_no = ? AND sp.sscrp_amt = ? AND sppmbi.pmt_typ_cd = 'PM00300003' 
		)
	`, pSscrpPlanPintPriceInfoInq.SscrpPlanNo, pSscrpPlanPintPriceInfoInq.SscrpPlanPmtMetdNo, pSscrpPlanPintPriceInfoInq.SscrpPlanPrice)
	if err := dbExistsPmtInfo.Take(&isExistsPmt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanPintPriceInfoInqReqInfo-->dbExistsPmtInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.SscrpPlanPintPriceInfoInqReply{}
	}

	if !isExistsPmt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanPintPriceInfoInqReqInfo-->isExistsPmt")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, isExistsPmt)
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.SscrpPlanPintPriceInfoInqReply{}
	}

	// 포인트 정보 쿼리
	dbPointInfo := db.Select(`
		pint_reg_no,
		? DIV pint_cvs_amt as pint,
		pint_nm
	`, pSscrpPlanPintPriceInfoInq.SscrpPlanPrice)
	dbPointInfo = dbPointInfo.Table("pint")
	dbPointInfo = dbPointInfo.Where("pint_nm = '하트'")
	dbPointInfo = dbPointInfo.Take(&ret)
	if err := dbPointInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanPintPriceInfoInqReqInfo-->dbPointInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.SscrpPlanPintPriceInfoInqReply{}
	}

	return true, "", "", ret
}

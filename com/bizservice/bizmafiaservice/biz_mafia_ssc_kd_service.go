package bizmafiaservice

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bcnmafiassc "bcapi/com/bizconst/mafia/ssc"
	bcnmafiawlt "bcapi/com/bizconst/mafia/wlt"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	dbmlmafiapmt "bcapi/database/dbmodels/mafia/pmt"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/awssdk"
	"bcapi/lib/utility"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/plugin/dbresolver"
)

// CartSscrpPlanListInqReqInfo : 카르텔 구독 플랜 목록 조회
// @Summary : 카르텔 구독 플랜 목록을 조회한다.
// @Description :
func CartSscrpPlanListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanListInq *bmlmafiassc.CartSscrpPlanListInq) (bool, string, string, bmlmafiassc.CartSscrpPlanListInqReply) {
	var ret bmlmafiassc.CartSscrpPlanListInqReply

	if ok, errCd, errMsg := checkCartAdmin(pMmbInfo, db, pCartSscrpPlanListInq.CartNo); !ok {
		return ok, errCd, errMsg, bmlmafiassc.CartSscrpPlanListInqReply{}
	}

	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_st_cd,
		cc1.com_cd_nm as sscrp_plan_st_nm,
		sp.sscrp_plan_lvl,
		spi.img_logic_path as img_phyc_path,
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
func CartSscrpPlanDtlsInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanDtlsInfoInq *bmlmafiassc.CartSscrpPlanDtlsInfoInq) (bool, string, string, bmlmafiassc.CartSscrpPlanDtlsInfoInqReply) {
	var ret bmlmafiassc.CartSscrpPlanDtlsInfoInqReply

	if ok, errCd, errMsg := checkCartAdmin(pMmbInfo, db, pCartSscrpPlanDtlsInfoInq.CartNo); !ok {
		return ok, errCd, errMsg, bmlmafiassc.CartSscrpPlanDtlsInfoInqReply{}
	}

	dbSscrpPlanInfo := db.Select(`
		c.cart_no,
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_destn,
		sp.sscrp_plan_st_cd,
		cc1.com_cd_nm as sscrp_plan_st_nm,
		spi.img_resol_cd,
		spi.img_logic_path as img_phyc_path,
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
		sppmbi.pmt_metd_nm,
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
func CartSscrpPlanCreBascInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanCreBascInfoInq *bmlmafiassc.CartSscrpPlanCreBascInfoInq) (bool, string, string, bmlmafiassc.CartSscrpPlanCreBascInfoInqReply) {
	var ret bmlmafiassc.CartSscrpPlanCreBascInfoInqReply

	if ok, errCd, errMsg := checkCartAdmin(pMmbInfo, db, pCartSscrpPlanCreBascInfoInq.CartNo); !ok {
		return ok, errCd, errMsg, bmlmafiassc.CartSscrpPlanCreBascInfoInqReply{}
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

	if ok, errCd, errMsg := checkCartAdmin(pMmbInfo, db, pCartSscrpPlanSave.CartNo); !ok {
		return ok, errCd, errMsg
	}

	// 구독 플랜 존재여부 확인
	var isExists bool
	dbExistSscrpPlan := db.Raw(`
		SELECT EXISTS(
			SELECT 1 
			FROM sscrp_plan sp 
			JOIN cart c ON c.cart_reg_id = sp.cart_reg_id 
			WHERE sp.sscrp_plan_no = ? AND c.cart_no = ?
		)
	`, pCartSscrpPlanSave.SscrpPlanNo, pCartSscrpPlanSave.CartNo)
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
	if pCartSscrpPlanSave.SscrpPlanPrice >= bcnmafiassc.SscrpPlanMinimumPrice {
		newSscrpPlanInfo.SscrpAmt = pCartSscrpPlanSave.SscrpPlanPrice
		sscrpPlanChgInfo.SscrpAmt = pCartSscrpPlanSave.SscrpPlanPrice

		vat := decimal.NewFromInt(sscrpPlanInfo.SscrpAmt).Div(decimal.NewFromInt(10)).Ceil()
		sscrpPlanChgInfo.SscrpAmtVat = vat.BigInt().Int64()
	}

	// 구독 플랜 상태 코드
	newSscrpPlanInfo.SscrpPlanStCd = pCartSscrpPlanSave.SscrpPlanStCd
	sscrpPlanChgInfo.SscrpPlanStCd = pCartSscrpPlanSave.SscrpPlanStCd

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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800003, err.Error())
		return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
	}

	var imgFilePath string
	if strings.Compare(pCartSscrpPlanSave.ImgFilePath, "") != 0 {
		_, fileName := path.Split(pCartSscrpPlanSave.ImgFilePath)
		pTgtUrl := path.Join(bcnmafiassc.FileUploadCdSscrpPlanIconImg, pCartSscrpPlanSave.CartNo, pCartSscrpPlanSave.SscrpPlanNo, fileName)
		ok, _, errMsg := utility.AwsS3CopyDeleteFile(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pCartSscrpPlanSave.ImgFilePath, pTgtUrl)
		if !ok {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo->AwsS3CopyDeleteFile")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800003, errMsg)
			return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
		}

		u, err := url.Parse(pCartSscrpPlanSave.ImgFilePath)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSaveReqInfo->Parse")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800003, errMsg)
			return false, bcnmafiacommon.E001800003, bcnmafiacommon.E001800003Msg
		}
		imgFilePath = strings.Replace(pCartSscrpPlanSave.ImgFilePath, u.EscapedPath(), "/"+pTgtUrl, -1)
	}

	if isExistsImg {
		// 구독 플랜 이미지 업데이트
		sscrpPlanImgInfo := dbmlmafiassc.SscrpPlanImg{
			ImgLogicPath: imgFilePath,
			Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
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
			ImgResolCd:     bcnmafiassc.ImgResolCd64,
			ImgLogicPath:   imgFilePath,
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
func CartSscrpPosbPlanListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPosbPlanListInq *bmlmafiassc.CartSscrpPosbPlanListInq) (bool, string, string, bmlmafiassc.CartSscrpPosbPlanListInqReply) {
	var ret bmlmafiassc.CartSscrpPosbPlanListInqReply

	if strings.Compare(pCartSscrpPosbPlanListInq.SscrpPlanNo, "") != 0 {
		// 구독 플랜 존재여부 확인
		var isExists bool
		dbExistSscrpPlan := db.Raw(`
			SELECT EXISTS(
				SELECT 1 
				FROM sscrp_plan sp 
				JOIN cart c ON c.cart_reg_id = sp.cart_reg_id 
				WHERE sp.sscrp_plan_no = ? AND c.cart_no = ?
			)
		`, pCartSscrpPosbPlanListInq.SscrpPlanNo, pCartSscrpPosbPlanListInq.CartNo)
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
	}

	// 카르텔 번호 검증
	var isExistsCartNo bool
	dbIsExistsCartNo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart
			WHERE cart_no = ? AND cart_st_cd = ?
		)
	`, pCartSscrpPosbPlanListInq.CartNo, bcnmafiacart.CartUsing)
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
		spi.img_logic_path as cur_sscrp_plan_img_url,
		DATE_FORMAT(msp.enddt, '%Y-%m-%d') as cur_sscrp_enddt,
		sp.sscrp_amt as cur_sscrp_plan_price
	`)
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Table("sscrp_plan sp")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPosbPlanListInq.CartNo)
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sp.sscrp_plan_st_cd")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("JOIN mmb_sscrp_plan msp ON msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Where("cart_no = ? AND msp.mmb_reg_id = ? AND sp.sscrp_plan_no = ? AND msp.mmb_sscrp_st_cd = ? AND DATE(enddt) >= CURDATE()", pCartSscrpPosbPlanListInq.CartNo, pMmbInfo.MmbRegId, pCartSscrpPosbPlanListInq.SscrpPlanNo, bcnmafiassc.MmbSscrpStCdSscrp)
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
		spi.img_logic_path as img_phyc_path,
		sp.sscrp_plan_destn,
		sp.sscrp_amt
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPosbPlanListInq.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sp.sscrp_plan_st_cd")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ? AND sscrp_plan_st_cd = ?", pCartSscrpPosbPlanListInq.CartNo, bcnmafiassc.SscrpPlanStCdSale)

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
		)
	`, pCartSscrpPlanPchInfoInq.SscrpPlanNo, pCartSscrpPlanPchInfoInq.CartNo)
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
			WHERE cart_no = ? AND cart_st_cd = ?
		)
	`, pCartSscrpPlanPchInfoInq.CartNo, bcnmafiacart.CartUsing)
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

	// 현재 구독중인 플랜 정보(존재 하면 안됨)
	dbCurSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_no as cur_sscrp_plan_no,
		sp.sscrp_plan_nm as cur_sscrp_plan_nm,
		msp.enddt as cur_sscrp_enddt
	`)
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Table("sscrp_plan sp")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanPchInfoInq.CartNo)
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("JOIN mmb_sscrp_plan msp ON msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Where("cart_no = ? AND msp.mmb_reg_id = ? AND sp.sscrp_plan_no = ? AND msp.mmb_sscrp_st_cd = ? AND DATE(enddt) >= CURDATE()", pCartSscrpPlanPchInfoInq.CartNo, pMmbInfo.MmbRegId, pCartSscrpPlanPchInfoInq.SscrpPlanNo, bcnmafiassc.MmbSscrpStCdSscrp)
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Limit(1).Find(&ret)
	if err := dbCurSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPchInfoInqReqInfo-->dbCurSscrpPlanInfo.Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPchInfoInqReply{}
	}

	// 현재 구독중인 플랜이 있다는 의미. 현재 구독중인 플랜이 있을 경우에 '구독 플랜 업그레이드 정보 조회'를 요청해야함
	if dbCurSscrpPlanInfo.RowsAffected != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPchInfoInqReqInfo-->dbCurSscrpPlanInfo.Find result not 0")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800012)
		return false, bcnmafiacommon.E001800012, bcnmafiacommon.E001800012Msg, bmlmafiassc.CartSscrpPlanPchInfoInqReply{}
	}

	// 구독하려고 하는 플랜의 정보 확인
	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_destn,
		sp.sscrp_amt as sscrp_plan_price,
		sp.sscrp_plan_lvl,
		spi.img_logic_path as sscrp_plan_img_url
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

	ret.SscrpEnddt = srvrTime.AddDate(0, 0, 30).Format("2006-01-02")

	return true, "", "", ret
}

// CartSscrpPlanPmtMetdListInqReqInfo : 카르텔 구독 플랜 결제 수단 목록 조회
// @Summary : 카르텔 구독 플랜 결제 수단 목록을 반환한다.
// @Description :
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
		)
	`, pCartSscrpPlanPmtMetdListInq.SscrpPlanNo, pCartSscrpPlanPmtMetdListInq.CartNo)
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
			WHERE cart_no = ? AND cart_st_cd = ?
		)
	`, pCartSscrpPlanPmtMetdListInq.CartNo, bcnmafiacart.CartUsing)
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
	dbSscrpPlanPmtSubQuery = dbSscrpPlanPmtSubQuery.Where("c.cart_no = ? AND sp.sscrp_plan_no = ?", pCartSscrpPlanPmtMetdListInq.CartNo, pCartSscrpPlanPmtMetdListInq.SscrpPlanNo)

	// 메인 쿼리
	dbSscrpPlanPmtInfo := db.Select(`
		sppmbi.sscrp_plan_pmt_metd_no,
		sppmbi.pmt_typ_cd,
		sppmbi.pmt_metd_nm,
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPmtMetdListInqReqInfo-->dbSscrpPlanPmtInfo.Scan")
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
		)
	`, pSscrpPlanCoinTknPriceInfoInq.SscrpPlanNo, pSscrpPlanCoinTknPriceInfoInq.CartNo)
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
			WHERE cart_no = ? AND cart_st_cd = ?
		)
	`, pSscrpPlanCoinTknPriceInfoInq.CartNo, bcnmafiacart.CartUsing)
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
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Where("sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_st_cd = ? AND sppmbi.sscrp_plan_pmt_metd_no = ?", pSscrpPlanCoinTknPriceInfoInq.SscrpPlanNo, pSscrpPlanCoinTknPriceInfoInq.SscrpPlanPmtMetdNo, bcnmafiassc.SscrpPlanPmtMetdStCdUse)
	dbSscrpPlanPmtInfo = dbSscrpPlanPmtInfo.Take(&ret)
	if err := dbSscrpPlanPmtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanCoinTknPriceInfoInqReqInfo-->dbSscrpPlanPmtInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply{}
	}

	// klay price
	coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(pSscrpPlanCoinTknPriceInfoInq.CoinTknCd, bcnmafiassc.LegtPmtDvCdKRW)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SscrpPlanCoinTknPriceInfoInqReqInfo-->GetCoinLegtPriceRatio", "coinBasePrice", coinBasePrice.String())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanCoinTknPriceInfoInqReqInfo-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.SscrpPlanCoinTknPriceInfoInqReply{}
	}

	planPrice := coinBasePrice.Mul(decimal.NewFromInt(pSscrpPlanCoinTknPriceInfoInq.SscrpPlanPrice))

	if pSscrpPlanCoinTknPriceInfoInq.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
		planPrice = planPrice.RoundCeil(8)
	}

	// VAT
	vat := planPrice.Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))

	if pSscrpPlanCoinTknPriceInfoInq.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
		vat = vat.RoundCeil(8)
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SscrpPlanCoinTknPriceInfoInqReqInfo-->vat", "VAT", vat.String())

	// VAT포함 총 가격
	withVatPrice := planPrice.Add(vat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SscrpPlanCoinTknPriceInfoInqReqInfo-->withVatPrice", "VAT포함 총 가격", withVatPrice.String())

	ret.CoinTknQnt = planPrice.String()
	ret.VatIclsCoinTknQnt = withVatPrice.String()

	return true, "", "", ret
}

// SscrpPlanPintPriceInfoInqReqInfo : 구독 플랜 포인트 가격 정보 조회
// @Summary : 구독 플랜의 포인트 가격 정보를 조회한다
// @Description :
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
			WHERE cart_no = ? AND cart_st_cd = ?
		)
	`, pSscrpPlanPintPriceInfoInq.CartNo, bcnmafiacart.CartUsing)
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
			WHERE sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_st_cd = ? AND sppmbi.sscrp_plan_pmt_metd_no = ? AND sppmbi.pmt_typ_cd = ? 
		)
	`, pSscrpPlanPintPriceInfoInq.SscrpPlanNo, bcnmafiassc.SscrpPlanPmtMetdStCdUse, pSscrpPlanPintPriceInfoInq.SscrpPlanPmtMetdNo, bcnmafiassc.PmtTypCdPint)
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

	planPrice := decimal.NewFromInt(pSscrpPlanPintPriceInfoInq.SscrpPlanPrice)

	// VAT
	vat := planPrice.Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SscrpPlanCoinTknPriceInfoInqReqInfo-->vat", "VAT", vat.String())

	// VAT포함 총 가격
	withVatPrice := planPrice.Add(vat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SscrpPlanCoinTknPriceInfoInqReqInfo-->withVatPrice", "VAT포함 총 가격", withVatPrice.String())

	// 포인트 정보 쿼리
	dbPointInfo := db.Select(`
		pint_reg_no,
		? DIV pint_cvs_amt as pint,
		? DIV pint_cvs_amt as vat_icls_pint,
		pint_nm
	`, planPrice, withVatPrice)
	dbPointInfo = dbPointInfo.Table("pint")
	dbPointInfo = dbPointInfo.Where("pint_st_cd = ? AND pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
	dbPointInfo = dbPointInfo.Take(&ret)
	if err := dbPointInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanPintPriceInfoInqReqInfo-->dbPointInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.SscrpPlanPintPriceInfoInqReply{}
	}

	return true, "", "", ret
}

// CartSscrpPlanSttrMnyPchReqInfo : 카르텔 구독 플랜 법정 화폐 구매
// @Summary : 카르텔 구독 플랜을 법정 화폐로 구매한다
// @Description :
func CartSscrpPlanSttrMnyPchReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanSttrMnyPch *bmlmafiassc.CartSscrpPlanSttrMnyPch) (bool, string, string, bmlmafiassc.CartSscrpPlanSttrMnyPchReply) {
	var ret bmlmafiassc.CartSscrpPlanSttrMnyPchReply

	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartSscrpPlanSttrMnyPch.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800007)
		return false, bcnmafiacommon.E001800007, bcnmafiacommon.E001800007Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// 카르텔 번호 검증
	var cartInfo dbmlmafiacart.Cart
	dbCartInfo := db.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ? AND cart_st_cd = ?", pCartSscrpPlanSttrMnyPch.CartNo, bcnmafiacart.CartUsing)
	dbCartInfo = dbCartInfo.Take(&cartInfo)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbCartInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// 구독하려고 하는 플랜의 정보 확인
	var sscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_reg_id,
		sp.cart_reg_id,
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_destn,
		sp.sscrp_plan_lvl,
		sp.sscrp_plan_st_cd,
		sp.sscrp_mms_cnt,
		sp.sscrp_amt
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanSttrMnyPch.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ? AND sscrp_plan_no = ?", pCartSscrpPlanSttrMnyPch.CartNo, pCartSscrpPlanSttrMnyPch.SscrpPlanNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&sscrpPlanInfo)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbSscrpPlanInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// 구독 플랜 이미지 쿼리
	dbSscrpPlanImgInfo := db.Select("img_logic_path")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Table("sscrp_plan_img")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Limit(1).Find(&ret.SscrpPlanImgUrl)
	if err := dbSscrpPlanImgInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbSscrpPlanImgInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdBascInfo dbmlmafiassc.SscrpPlanPmtMetdBascInfo
	dbPmtMetdBascInfo := db.Select(`
		sppmbi.sscrp_plan_pmt_metd_basc_reg_id,
		sppmbi.pmt_metd_nm,
		sppmbi.sscrp_plan_pmt_metd_no,
		sppmbi.pmt_typ_cd,
		sppmbi.blkchn_dv_cd,
		sppmbi.coin_tkn_cd,
		sppmbi.sscrp_plan_pmt_metd_st_cd
	`)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Table("sscrp_plan_pmt_metd_basc_info sppmbi")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan_pmt_metd_settp_info sppmsi ON sppmsi.sscrp_plan_pmt_metd_basc_reg_id = sppmbi.sscrp_plan_pmt_metd_basc_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Where("sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_st_cd = ? AND sppmbi.sscrp_plan_pmt_metd_no = ? AND sppmbi.pmt_typ_cd = ?", pCartSscrpPlanSttrMnyPch.SscrpPlanNo, bcnmafiassc.SscrpPlanPmtMetdStCdUse, pCartSscrpPlanSttrMnyPch.SscrpPlanPmtMetdNo, bcnmafiassc.PmtTypCdCreditCrd)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Take(&pmtMetdBascInfo)
	if err := dbPmtMetdBascInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbPmtMetdBascInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdSettpInfo dbmlmafiassc.SscrpPlanPmtMetdSettpInfo
	dbPmtMetdSettpInfo := db.Table("sscrp_plan_pmt_metd_settp_info")
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_pmt_metd_basc_reg_id = ?", pmtMetdBascInfo.SscrpPlanPmtMetdBascRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("cart_reg_id = ?", cartInfo.CartRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Take(&pmtMetdSettpInfo)
	if err := dbPmtMetdSettpInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbPmtMetdSettpInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// 신용카드 정보 확인
	var mmbLegtPmtMetdInfo dbmlmafiapmt.MmbLegtPmtMetdInfo
	dbMmbLegtPmtMetdInfo := db.Table("mmb_legt_pmt_metd_info")
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Where("mmb_reg_id = ? AND pmt_metd_no = ?", pMmbInfo.MmbRegId, pCartSscrpPlanSttrMnyPch.PmtMetdNo)
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Take(&mmbLegtPmtMetdInfo)
	if err := dbMmbLegtPmtMetdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbMmbLegtPmtMetdInfo.Take", "신용카드정보를 찾을 수 없음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// aws secrets manager에서 저장된 key-value쌍 데이터들을 가져옴
	var secrets utility.Secrets
	smClient, err := awssdk.NewSecretsManagerClient()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->NewSecretsManagerClient")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	value, err := smClient.GetSecretValue(bmlcommon.GetConfig().PgSecretName)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->GetSecretValue")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	if err := json.Unmarshal([]byte(value), &secrets); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->Unmarshal")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// pg사의 계정정보로 로그인 후 토큰발급
	err, loginRes := utility.Login(secrets)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->Login err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	if loginRes.Status != http.StatusOK {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->Login response err", "loginRes.Status: ", loginRes.Status, "loginRes.Message: ", loginRes.Message)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	planPrice := decimal.NewFromInt(pCartSscrpPlanSttrMnyPch.SscrpPlanPrice)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanSttrMnyPchReqInfo-->planPrice", planPrice.String())

	// VAT이 포함되지 않은 총 가격 비교
	srvrPlanPrice := decimal.NewFromInt(sscrpPlanInfo.SscrpAmt)
	if planPrice.Cmp(srvrPlanPrice) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->compare price", "client", planPrice.String(), "server", srvrPlanPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// VAT
	vat := planPrice.Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanSttrMnyPchReqInfo-->vat", "VAT", vat.String())

	// VAT포함 총 가격
	withVatPrice := planPrice.Add(vat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanSttrMnyPchReqInfo-->withVatPrice", "VAT포함 총 가격", withVatPrice.String())

	// VAT포함 총 가격 비교
	totVatPrice := decimal.NewFromInt(pCartSscrpPlanSttrMnyPch.TotVatPrice)
	if withVatPrice.Cmp(totVatPrice) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->compare price", "client", totVatPrice.String(), "server", withVatPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	enddt := srvrTime.AddDate(0, 0, 30)

	// 구독 게시판 찾음
	var cartBrdRegIDs []string
	dbCartBrdInfo := db.Select("cart_brd_reg_id")
	dbCartBrdInfo = dbCartBrdInfo.Table("cart_brd")
	dbCartBrdInfo = dbCartBrdInfo.Where("cart_reg_id = ? AND brd_typ_cd = ? AND brd_st_cd NOT IN (?, ?) AND rlse_yn = 'Y'", cartInfo.CartRegId, bcnmafiacart.CartBrdTypeSscrp, bcnmafiacart.CartBrdReg, bcnmafiacart.CartBrdDeleted)
	dbCartBrdInfo = dbCartBrdInfo.Scan(&cartBrdRegIDs)
	if err := dbCartBrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbCartBrdInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// 구독게시판 즐겨찾기
	var mmbCartBrdMkmksInfo []dbmlmafiacart.MmbCartBrdBkmk
	for _, cartBrdRegID := range cartBrdRegIDs {
		// 해당 구독 게시판에 본 플랜과 관련된 게시물이 있는지 확인
		var isExistsPost bool
		dbPostSscrpPlanInfo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM post_sscrp_plan psp
				JOIN cart_post cp ON cp.cart_post_reg_id = psp.cart_post_reg_id
				WHERE psp.sscrp_plan_reg_id = ? AND cart_brd_reg_id = ?
			)
		`, sscrpPlanInfo.SscrpPlanRegId, cartBrdRegID).Take(&isExistsPost)
		if err := dbPostSscrpPlanInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbPostSscrpPlanInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
		}

		if isExistsPost {
			// 이미 북마크 되어있는지 확인
			var isExistsBkmk bool
			dbIsExistsBkmk := db.Raw(`
				SELECT EXISTS(
					SELECT 1
					FROM mmb_cart_brd_bkmk
					WHERE mmb_reg_id = ? AND cart_brd_reg_id = ?
				)
			`, pMmbInfo.MmbRegId, cartBrdRegID)
			dbIsExistsBkmk = dbIsExistsBkmk.Take(&isExistsBkmk)
			if err := dbIsExistsBkmk.Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbIsExistsBkmk.Take")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
				return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
			}

			if !isExistsBkmk {
				mmbCartBrdMkmksInfo = append(mmbCartBrdMkmksInfo, dbmlmafiacart.MmbCartBrdBkmk{
					MmbRegId:     pMmbInfo.MmbRegId,
					CartBrdRegId: cartBrdRegID,
					Regdt:        srvrTime,
					Regr:         pMmbInfo.MmbRegId,
				})
			}
		}
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회원 구독 플랜 데이터
	mmbSscrpPlanInfo := dbmlmafiassc.MmbSscrpPlan{
		MmbRegId:       pMmbInfo.MmbRegId,
		SscrpPlanRegId: sscrpPlanInfo.SscrpPlanRegId,
		MmbSscrpStCd:   bcnmafiassc.MmbSscrpStCdSscrp,
		Strdt:          srvrTime,
		Enddt:          enddt,
		Regdt:          srvrTime,
	}

	// 구독 결제 정보
	sscrpPmtRegID := utility.MakeBizID("SP", 4)
	sscrpPmtInfo := dbmlmafiassc.SscrpPmtInfo{
		SscrpPmtRegId:         sscrpPmtRegID,
		MmbRegId:              pMmbInfo.MmbRegId,
		SscrpPlanRegId:        sscrpPlanInfo.SscrpPlanRegId,
		SscrpPlanNm:           sscrpPlanInfo.SscrpPlanNm,
		SscrpPlanLvl:          sscrpPlanInfo.SscrpPlanLvl,
		SscrpMmsCnt:           1,
		SscrpAmt:              sscrpPlanInfo.SscrpAmt,
		SscrpStrdt:            srvrTime,
		SscrpEnddt:            enddt,
		PmtTypCd:              pmtMetdBascInfo.PmtTypCd,
		PmtNo:                 utility.MakeBizNumber("PM", 18),
		Pmtdt:                 srvrTime,
		PmtStCd:               bcnmafiassc.PmtStCdPaying,
		SscrpPlanPmtMetdRegId: pmtMetdSettpInfo.SscrpPlanPmtMetdRegId,
		BlkchnDvCd:            "",
		CoinTknCd:             "",
		CoinQnt:               decimal.Zero,
		PmtMetdRegId:          mmbLegtPmtMetdInfo.PmtMetdRegId,
		ItlmMmsCnt:            0,
		SllCoinMrkpAmt:        decimal.Zero,
		SllPmtAmt:             decimal.Zero,
		SllKy:                 "",
		SllStCd:               "",
		PintUseRegId:          "",
		PmtPint:               0,
		PmtAmt:                planPrice.BigInt().Int64(),
		TotDcAmt:              0,
		DcApclPmtAmt:          planPrice.BigInt().Int64(),
		DcApclPmtAmtAdtx:      vat.BigInt().Int64(),
		LstPmtAmt:             withVatPrice.BigInt().Int64(),
		SttlPmtAmt:            withVatPrice,
	}

	// 회원의 이전 구독 데이터가 있는지 확인
	var prevMmbSscrpInfo dbmlmafiassc.MmbSscrpPlan
	dbPrevMmbSscrpInfo := db.Table("mmb_sscrp_plan")
	dbPrevMmbSscrpInfo = dbPrevMmbSscrpInfo.Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ? AND DATE(enddt) <= CURDATE()", pMmbInfo.MmbRegId, sscrpPlanInfo.SscrpPlanRegId)
	dbPrevMmbSscrpInfo = dbPrevMmbSscrpInfo.Limit(1).Find(&prevMmbSscrpInfo)
	if err := dbPrevMmbSscrpInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbPrevMmbSscrpInfo.Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// 신규
	if dbPrevMmbSscrpInfo.RowsAffected == 0 {
		var isExistsPrevSscrp bool
		dbIsExistsPrevSscrpInfo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM mmb_sscrp_plan msp
				JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id
				JOIN cart c ON c.cart_reg_id = sp.cart_reg_id
				WHERE msp.mmb_reg_id = ? AND msp.mmb_sscrp_st_cd = ? AND DATE(msp.enddt) >= CURDATE() AND c.cart_reg_id = ?
			)
		`, pMmbInfo.MmbRegId, bcnmafiassc.MmbSscrpStCdSscrp, cartInfo.CartRegId)
		dbIsExistsPrevSscrpInfo = dbIsExistsPrevSscrpInfo.Take(&isExistsPrevSscrp)
		if err := dbIsExistsPrevSscrpInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbIsExistsPrevSscrpInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
		}

		// 이미 구독중인 플랜이 있음
		if isExistsPrevSscrp {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->isExistsPrevSscrp")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800010)
			return false, bcnmafiacommon.E001800010, bcnmafiacommon.E001800010Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
		}

		mmbSscrpPlanInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdNew
		sscrpPmtInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdNew

		// 회원 구독 플랜 데이터 생성
		if err := tx.Create(&mmbSscrpPlanInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
		}
	} else {
		mmbSscrpPlanInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdResscrp
		sscrpPmtInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdResscrp

		// 회원 구독 데이터 업데이트
		mmbSscrpPlanInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		if err := tx.Table("mmb_sscrp_plan").Updates(&mmbSscrpPlanInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->tx.Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
		}

		// 이전 구독했던 플랜의 결제 정보를 기반으로 스냅샷
		var mmbSscrpPlanChgHist dbmlmafiassc.MmbSscrpPlanChgHist
		dbPrevSscrpAmt := db.Select(`
			mmb_reg_id,
			sscrp_plan_reg_id,
			sscrp_strdt,
			sscrp_enddt,
			sscrp_plan_chg_cd,
			sscrp_plan_nm,
			sscrp_plan_lvl,
			sscrp_mms_cnt,
			sscrp_amt
		`)
		dbPrevSscrpAmt = dbPrevSscrpAmt.Table("sscrp_pmt_info")
		dbPrevSscrpAmt = dbPrevSscrpAmt.Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, sscrpPlanInfo.SscrpPlanRegId)
		dbPrevSscrpAmt = dbPrevSscrpAmt.Order("pmtdt DESC")
		dbPrevSscrpAmt = dbPrevSscrpAmt.Take(&mmbSscrpPlanChgHist)
		if err := dbPrevSscrpAmt.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbPrevSscrpAmt.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
		}

		// 회원 구독 플랜 변경 이력
		mmbSscrpPlanChgHist.Chgdt = srvrTime
		mmbSscrpPlanChgHist.MmbSscrpStCd = mmbSscrpPlanInfo.MmbSscrpStCd
		mmbSscrpPlanChgHist.SscrpPlanNo = sscrpPlanInfo.SscrpPlanNo
		mmbSscrpPlanChgHist.Regdt = srvrTime

		// 회원 구독 플랜 변경 이력 데이터 생성
		if err := tx.Create(&mmbSscrpPlanChgHist).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
		}
	}

	// 구독 결제정보 1차 생성
	if err := tx.Create(&sscrpPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// 카르텔 개설자 쿼리
	var cartOwnerMmbRegID string
	dbCartOwnerInfo := db.Select("mmb_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Table("mmb_ntry_cart_info mnci")
	dbCartOwnerInfo = dbCartOwnerInfo.Joins("JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Where("cmg.cart_reg_id = ? AND cart_mmb_dv_cd = ?", cartInfo.CartRegId, bcnmafiacart.CartMmbDvMaster)
	dbCartOwnerInfo = dbCartOwnerInfo.Take(&cartOwnerMmbRegID)
	if err := dbCartOwnerInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbCartOwnerInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	// 카르텔 회원 정산 데이터 생성
	mmbSttlStat := dbmlmafiassc.CartMmbSttlStat{
		CartRegId:      cartInfo.CartRegId,
		MmbRegId:       cartOwnerMmbRegID,
		TotPmtAmt:      sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		TotSttlPmtAmt:  0,
		SttlSchePmtAmt: 0,
		UsttlPmtAmt:    sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		Regdt:          srvrTime,
	}

	upsert := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "cart_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"tot_pmt_amt":   gorm.Expr("tot_pmt_amt + ?", sscrpPmtInfo.SttlPmtAmt.String()),
			"usttl_pmt_amt": gorm.Expr("tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt)"),
		}),
	}).Create(&mmbSttlStat)

	if err := upsert.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->tx.Clauses")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	/*********************************신용카드결제*********************************/

	var cardCate string
	switch mmbLegtPmtMetdInfo.PmtMetdDvCd {
	case bcnmafiassc.PmtMetdDvCdPrvt:
		// 개인
		cardCate = "0"
	case bcnmafiassc.PmtMetdDvCdCorp:
		// 법인
		cardCate = "1"
	}

	// 빌키결제 요청
	payInfo := utility.BillKeyPayReq{
		BillingToken: mmbLegtPmtMetdInfo.PmtTkn,
		BuyerTel:     pMmbInfo.CphoneNo,
		CardCate:     cardCate,
		GoodsName:    sscrpPlanInfo.SscrpPlanNm,
		Installment:  "0",
		InterestFree: "",
		Payload:      sscrpPlanInfo.SscrpPlanRegId,
		ProductType:  1,
		TaxFlag:      "00",
		TestPay:      bmlcommon.GetConfig().PgTestYn,
		TotalAmount:  withVatPrice.String(),
		VatAmount:    vat.String(),
	}
	err, payRes := utility.BillKeyApiRequest(loginRes.Content.AccessToken, "billkeypay", payInfo)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->BillKeyApiRequest")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	if !utility.ResValidator(&payRes).ResValid() {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->BillKeyApiRequest response err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanSttrMnyPchReqInfo-->payInfo", "approvalNumber", *payRes.Content.ApprovalNumber, "transeq", *payRes.Content.Transeq)

	// 망취소
	var isCompl bool
	defer func() {
		if !isCompl {
			tx.Rollback()
			if ok, payCancelRes := VoidTransaction(loginRes.Content.AccessToken, pMmbInfo, withVatPrice, payRes); ok {
				canclDt, _ := utility.GetSrvrTime(db)

				sscrpPmtInfo.PmtStCd = bcnmafiassc.PmtStCdPayFailed // 결제실패
				sscrpPmtInfo.PmtCancldt = sql.NullTime{Valid: true, Time: canclDt}
				sscrpPmtInfo.LegtCanTrsnNo = *payCancelRes.Content.TranSeq

				if err := db.Table("sscrp_pmt_info").Where("sscrp_pmt_reg_id = ?", sscrpPmtRegID).Updates(&sscrpPmtInfo).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->Cancel Trsc Create", "sscrpPmtRegID", sscrpPmtRegID)
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
				}
			}
		}
	}()

	sscrpPmtInfo.PmtStCd = bcnmafiassc.PmtStCdPayed // 결제완료
	sscrpPmtInfo.LegtPmtApvNo = *payRes.Content.ApprovalNumber
	sscrpPmtInfo.LegtTrsnNo = *payRes.Content.Transeq
	sscrpPmtInfo.PgTrscNo = *payRes.Content.ID
	sscrpPmtInfo.PgOrdrNo = *payRes.Content.OrderNo

	if err := tx.Table("sscrp_pmt_info").Where("sscrp_pmt_reg_id = ?", sscrpPmtRegID).Updates(&sscrpPmtInfo).Error; err != nil {
		isCompl = false
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->Updates", "sscrpPmtRegID", sscrpPmtRegID)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	if mmbCartBrdMkmksInfo != nil {
		// 구독 게시판을 즐겨찾기로 등록
		if err := tx.Create(&mmbCartBrdMkmksInfo).Error; err != nil {
			isCompl = false
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->dbPrevMmbSscrpInfo.Find")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
		}
	}

	if err := tx.Commit().Error; err != nil {
		isCompl = false
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyPchReqInfo-->tx.Commit", "sscrpPmtRegID", sscrpPmtRegID)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyPchReply{}
	}

	isCompl = true

	ret.CartNo = cartInfo.CartNo
	ret.CurSscrpPlanNo = sscrpPlanInfo.SscrpPlanNo
	ret.PmtMetdNm = pmtMetdBascInfo.PmtMetdNm
	ret.SscrpEnddt = enddt.Format("2006-01-02")
	ret.SscrpPlanDestn = sscrpPlanInfo.SscrpPlanDestn
	ret.SscrpPlanNm = sscrpPlanInfo.SscrpPlanNm
	ret.SscrpStrdt = srvrTime.Format("2006-01-02")
	ret.TotVatIclsPrice = withVatPrice.BigInt().Int64()

	return true, "", "", ret
}

// CartSscrpPlanCoinTknPchReqInfo : 카르텔 구독 플랜 코인 토큰 구매
// @Summary : 카르텔 구독 플랜을 코인 토큰으로 구매한다
// @Description :
func CartSscrpPlanCoinTknPchReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanCoinTknPch *bmlmafiassc.CartSscrpPlanCoinTknPch) (bool, string, string, bmlmafiassc.CartSscrpPlanCoinTknPchReply) {
	var ret bmlmafiassc.CartSscrpPlanCoinTknPchReply

	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartSscrpPlanCoinTknPch.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800007)
		return false, bcnmafiacommon.E001800007, bcnmafiacommon.E001800007Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 카르텔 번호 검증
	var cartInfo dbmlmafiacart.Cart
	dbCartInfo := db.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ? AND cart_st_cd = ?", pCartSscrpPlanCoinTknPch.CartNo, bcnmafiacart.CartUsing)
	dbCartInfo = dbCartInfo.Take(&cartInfo)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbCartInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 구독하려고 하는 플랜의 정보 확인
	var sscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_reg_id,
		sp.cart_reg_id,
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_destn,
		sp.sscrp_plan_lvl,
		sp.sscrp_plan_st_cd,
		sp.sscrp_mms_cnt,
		sp.sscrp_amt
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanCoinTknPch.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ? AND sscrp_plan_no = ?", pCartSscrpPlanCoinTknPch.CartNo, pCartSscrpPlanCoinTknPch.SscrpPlanNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&sscrpPlanInfo)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbSscrpPlanInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 구독 플랜 이미지 쿼리
	dbSscrpPlanImgInfo := db.Select("img_logic_path")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Table("sscrp_plan_img")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Limit(1).Find(&ret.SscrpPlanImgUrl)
	if err := dbSscrpPlanImgInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbSscrpPlanImgInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdBascInfo dbmlmafiassc.SscrpPlanPmtMetdBascInfo
	dbPmtMetdBascInfo := db.Select(`
		sppmbi.sscrp_plan_pmt_metd_basc_reg_id,
		sppmbi.pmt_metd_nm,
		sppmbi.sscrp_plan_pmt_metd_no,
		sppmbi.pmt_typ_cd,
		sppmbi.blkchn_dv_cd,
		sppmbi.coin_tkn_cd,
		sppmbi.sscrp_plan_pmt_metd_st_cd
	`)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Table("sscrp_plan_pmt_metd_basc_info sppmbi")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan_pmt_metd_settp_info sppmsi ON sppmsi.sscrp_plan_pmt_metd_basc_reg_id = sppmbi.sscrp_plan_pmt_metd_basc_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Where("sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_st_cd = ? AND sppmbi.sscrp_plan_pmt_metd_no = ? AND sppmbi.blkchn_dv_cd = ? AND sppmbi.coin_tkn_cd = ?", pCartSscrpPlanCoinTknPch.SscrpPlanNo, bcnmafiassc.SscrpPlanPmtMetdStCdUse, pCartSscrpPlanCoinTknPch.SscrpPlanPmtMetdNo, pCartSscrpPlanCoinTknPch.BlkchnDvCd, pCartSscrpPlanCoinTknPch.CoinTknCd)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Take(&pmtMetdBascInfo)
	if err := dbPmtMetdBascInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbPmtMetdBascInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdSettpInfo dbmlmafiassc.SscrpPlanPmtMetdSettpInfo
	dbPmtMetdSettpInfo := db.Table("sscrp_plan_pmt_metd_settp_info")
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_pmt_metd_basc_reg_id = ?", pmtMetdBascInfo.SscrpPlanPmtMetdBascRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("cart_reg_id = ?", cartInfo.CartRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Take(&pmtMetdSettpInfo)
	if err := dbPmtMetdSettpInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbPmtMetdSettpInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 가격 계산
	coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(pCartSscrpPlanCoinTknPch.CoinTknCd, bcnmafiassc.LegtPmtDvCdKRW)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknPchReqInfo-->coinBasePrice", "1달러당 코인 갯수", coinBasePrice.String())

	planPrice, err := decimal.NewFromString(pCartSscrpPlanCoinTknPch.CoinTknQnt)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->NewFromString")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknPchReqInfo-->planPrice", planPrice.String())

	// 서버의 플랜 가격과 요청으로 들어온 플랜 가격 비교
	if sscrpPlanInfo.SscrpAmt != pCartSscrpPlanCoinTknPch.SscrpPlanPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->compare sscrp plan price")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	srvrPlanPrice := coinBasePrice.Mul(decimal.NewFromInt(pCartSscrpPlanCoinTknPch.SscrpPlanPrice))

	// MAF는 소수점 8자리까지만 사용하기 때문에 별도 처리
	if pCartSscrpPlanCoinTknPch.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
		srvrPlanPrice = srvrPlanPrice.RoundCeil(8)
	}

	// VAT
	vat := srvrPlanPrice.Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))

	if pCartSscrpPlanCoinTknPch.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
		vat = vat.RoundCeil(8)
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknPchReqInfo-->vat", "VAT", vat.String())

	// VAT포함 총 가격
	withVatPrice := srvrPlanPrice.Add(vat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknPchReqInfo-->withVatPrice", "VAT포함 총 가격", withVatPrice.String())

	// 서버에서 계산한 코인토큰 개수과 요청으로 들어온 개수 비교
	if planPrice.Cmp(withVatPrice) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->compare price", "client", planPrice.String(), "server", srvrPlanPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	legtVat := decimal.NewFromInt(sscrpPlanInfo.SscrpAmt).Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknPchReqInfo-->legtVat", "legtVat", legtVat.String())

	legtWithVat := decimal.NewFromInt(sscrpPlanInfo.SscrpAmt).Add(legtVat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknPchReqInfo-->legtVat", "legtVat", legtVat.String())

	// 회원 지갑 가져옴
	var wltInfo dbmlmafiawlt.MmbWlt
	dbMmbWltInfo := db.Select(`
		mmb_reg_id,
		wlt_addr,
		blkchn_dv_cd,
		coin_tkn_cd,
		wlt_nm,
		wlt_st_cd,
		prvkey_file_path,
		wlt_psw,
		hold_coin_qnt,
		biz_wlt_reg_id,
		wlt_reg_seq
	`)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND wlt_st_cd = ?", pMmbInfo.MmbRegId, pCartSscrpPlanCoinTknPch.CoinTknCd, bcnmafiacommon.WltStatusUse)
	dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknPchReqInfo-->holdCoinQnt", "회원 보유 코인", wltInfo.HoldCoinQnt.String())

	// 플랜 구매에 필요한 코인토큰 개수보다 보유량이 적을 때
	if withVatPrice.Cmp(wltInfo.HoldCoinQnt) > 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->balance Cmp")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800011, "보유: "+wltInfo.HoldCoinQnt.String()+", 총 가격: "+srvrPlanPrice.String())
		return false, bcnmafiacommon.E001800011, bcnmafiacommon.E001800011Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	enddt := srvrTime.AddDate(0, 0, 30)

	// 구매자 회원 지갑 이력 생성
	mmbWltHist := dbmlmafiawlt.MmbWltHist{
		LogCredt:       srvrTime,
		MmbRegId:       pMmbInfo.MmbRegId,
		WltRegSeq:      wltInfo.WltRegSeq,
		BlkchnDvCd:     wltInfo.BlkchnDvCd,
		CoinTknCd:      wltInfo.CoinTknCd,
		WltNm:          wltInfo.WltNm,
		WltStCd:        wltInfo.WltStCd,
		PrvkeyFilePath: wltInfo.PrvkeyFilePath,
		WltAddr:        wltInfo.WltAddr,
		WltPsw:         wltInfo.WltPsw,
		HoldCoinQnt:    wltInfo.HoldCoinQnt,
		BizWltRegId:    wltInfo.BizWltRegId,
		WltHistDvCd:    bcnmafiawlt.WltHistDvCdPlanSscrp, // 플랜 구독
		Regdt:          srvrTime,
		Regr:           "",
	}

	if err := db.Create(&mmbWltHist).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->db.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 구독 게시판 찾음
	var cartBrdRegIDs []string
	dbCartBrdInfo := db.Select("cart_brd_reg_id")
	dbCartBrdInfo = dbCartBrdInfo.Table("cart_brd")
	dbCartBrdInfo = dbCartBrdInfo.Where("cart_reg_id = ? AND brd_typ_cd = ? AND brd_st_cd NOT IN (?, ?) AND rlse_yn = 'Y'", cartInfo.CartRegId, bcnmafiacart.CartBrdTypeSscrp, bcnmafiacart.CartBrdReg, bcnmafiacart.CartBrdDeleted)
	dbCartBrdInfo = dbCartBrdInfo.Scan(&cartBrdRegIDs)
	if err := dbCartBrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbCartBrdInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 구독게시판 즐겨찾기
	var mmbCartBrdMkmksInfo []dbmlmafiacart.MmbCartBrdBkmk
	for _, cartBrdRegID := range cartBrdRegIDs {
		// 해당 구독 게시판에 본 플랜과 관련된 게시물이 있는지 확인
		var isExistsPost bool
		dbPostSscrpPlanInfo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM post_sscrp_plan psp
				JOIN cart_post cp ON cp.cart_post_reg_id = psp.cart_post_reg_id
				WHERE psp.sscrp_plan_reg_id = ? AND cart_brd_reg_id = ?
			)
		`, sscrpPlanInfo.SscrpPlanRegId, cartBrdRegID).Take(&isExistsPost)
		if err := dbPostSscrpPlanInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbPostSscrpPlanInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
		}

		if isExistsPost {
			// 이미 북마크 되어있는지 확인
			var isExistsBkmk bool
			dbIsExistsBkmk := db.Raw(`
				SELECT EXISTS(
					SELECT 1
					FROM mmb_cart_brd_bkmk
					WHERE mmb_reg_id = ? AND cart_brd_reg_id = ?
				)
			`, pMmbInfo.MmbRegId, cartBrdRegID)
			dbIsExistsBkmk = dbIsExistsBkmk.Take(&isExistsBkmk)
			if err := dbIsExistsBkmk.Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbIsExistsBkmk.Take")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
				return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
			}

			if !isExistsBkmk {
				mmbCartBrdMkmksInfo = append(mmbCartBrdMkmksInfo, dbmlmafiacart.MmbCartBrdBkmk{
					MmbRegId:     pMmbInfo.MmbRegId,
					CartBrdRegId: cartBrdRegID,
					Regdt:        srvrTime,
					Regr:         pMmbInfo.MmbRegId,
				})
			}
		}
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회원 구독 플랜 데이터
	mmbSscrpPlanInfo := dbmlmafiassc.MmbSscrpPlan{
		MmbRegId:       pMmbInfo.MmbRegId,
		SscrpPlanRegId: sscrpPlanInfo.SscrpPlanRegId,
		MmbSscrpStCd:   bcnmafiassc.MmbSscrpStCdSscrp,
		Strdt:          srvrTime,
		Enddt:          enddt,
		Regdt:          srvrTime,
	}

	// 구독 결제 정보
	sscrpPmtRegID := utility.MakeBizID("SP", 4)
	sscrpPmtInfo := dbmlmafiassc.SscrpPmtInfo{
		SscrpPmtRegId:         sscrpPmtRegID,
		MmbRegId:              pMmbInfo.MmbRegId,
		SscrpPlanRegId:        sscrpPlanInfo.SscrpPlanRegId,
		SscrpPlanNm:           sscrpPlanInfo.SscrpPlanNm,
		SscrpPlanLvl:          sscrpPlanInfo.SscrpPlanLvl,
		SscrpMmsCnt:           1,
		SscrpAmt:              sscrpPlanInfo.SscrpAmt,
		SscrpStrdt:            srvrTime,
		SscrpEnddt:            enddt,
		PmtTypCd:              pmtMetdBascInfo.PmtTypCd,
		PmtNo:                 utility.MakeBizNumber("PM", 18),
		Pmtdt:                 srvrTime,
		PmtStCd:               bcnmafiassc.PmtStCdPayed,
		SscrpPlanPmtMetdRegId: pmtMetdSettpInfo.SscrpPlanPmtMetdRegId,
		BlkchnDvCd:            pCartSscrpPlanCoinTknPch.BlkchnDvCd,
		CoinTknCd:             pCartSscrpPlanCoinTknPch.CoinTknCd,
		CoinQnt:               withVatPrice,
		PmtMetdRegId:          "",
		ItlmMmsCnt:            0,
		SllCoinMrkpAmt:        decimal.Zero,
		SllPmtAmt:             decimal.Zero,
		SllKy:                 "",
		SllStCd:               "",
		PintUseRegId:          "",
		PmtPint:               0,
		PmtAmt:                sscrpPlanInfo.SscrpAmt,
		TotDcAmt:              0,
		DcApclPmtAmt:          sscrpPlanInfo.SscrpAmt,
		DcApclPmtAmtAdtx:      legtVat.BigInt().Int64(),
		LstPmtAmt:             legtWithVat.BigInt().Int64(),
		SttlPmtAmt:            legtWithVat,
	}

	var trmsStCd string
	switch pCartSscrpPlanCoinTknPch.CoinTknCd {
	case bcnmafiacommon.CoinTknKlay, bcnmafiacommon.CoinTknEth, bcnmafiacommon.CoinTknMatic:
		trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
	case bcnmafiacommon.CoinTknKlayMafi, bcnmafiacommon.CoinTknEthReap:
		trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
	}

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:     utility.MakeBizID("T", 5),
		BlkchnDvCd:    wltInfo.BlkchnDvCd,
		CoinTknCd:     pCartSscrpPlanCoinTknPch.CoinTknCd,
		WltTrscDvCd:   bcnmafiawlt.WltTrscDvCdBuy,
		TrmsDvCd:      trmsStCd,
		TrmsStCd:      bcnmafiacommon.TxStatusS,
		WdrwMmbRegId:  pMmbInfo.MmbRegId,
		WdrwWltAddr:   wltInfo.WltAddr,
		RcvMmbRegId:   "",
		RcvWltAddr:    "",
		SmctrtAddr:    "",
		TrmsCoin:      withVatPrice,
		TrmsCoinComm:  decimal.Zero, // 테이블 거래는 수수료 0
		TrsnId:        "",
		MmbRegId:      pMmbInfo.MmbRegId,
		WltTrscNo:     utility.MakeBizNumber("W", 19),
		WltRegSeq:     wltInfo.WltRegSeq,
		InoutDvCd:     bcnmafiawlt.InoutDvCdIn,
		TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
		Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
		PlfrmTrmsComm: decimal.Zero,
	}

	// 회원의 이전 구독 데이터가 있는지 확인
	var prevMmbSscrpInfo dbmlmafiassc.MmbSscrpPlan
	dbPrevMmbSscrpInfo := db.Table("mmb_sscrp_plan")
	dbPrevMmbSscrpInfo = dbPrevMmbSscrpInfo.Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ? AND DATE(enddt) <= CURDATE()", pMmbInfo.MmbRegId, sscrpPlanInfo.SscrpPlanRegId)
	dbPrevMmbSscrpInfo = dbPrevMmbSscrpInfo.Limit(1).Find(&prevMmbSscrpInfo)
	if err := dbPrevMmbSscrpInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbPrevMmbSscrpInfo.Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 신규
	if dbPrevMmbSscrpInfo.RowsAffected == 0 {
		var isExistsPrevSscrp bool
		dbIsExistsPrevSscrpInfo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM mmb_sscrp_plan msp
				JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id
				JOIN cart c ON c.cart_reg_id = sp.cart_reg_id
				WHERE msp.mmb_reg_id = ? AND msp.mmb_sscrp_st_cd = ? AND DATE(msp.enddt) >= CURDATE() AND c.cart_reg_id = ?
			)
		`, pMmbInfo.MmbRegId, bcnmafiassc.MmbSscrpStCdSscrp, cartInfo.CartRegId)
		dbIsExistsPrevSscrpInfo = dbIsExistsPrevSscrpInfo.Take(&isExistsPrevSscrp)
		if err := dbIsExistsPrevSscrpInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbIsExistsPrevSscrpInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
		}

		// 이미 구독중인 플랜이 있음
		if isExistsPrevSscrp {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->isExistsPrevSscrp")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800010)
			return false, bcnmafiacommon.E001800010, bcnmafiacommon.E001800010Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
		}

		mmbSscrpPlanInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdNew
		sscrpPmtInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdNew

		// 회원 구독 플랜 데이터 생성
		if err := tx.Create(&mmbSscrpPlanInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
		}
	} else {
		mmbSscrpPlanInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdResscrp
		sscrpPmtInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdResscrp

		// 회원 구독 데이터 업데이트
		mmbSscrpPlanInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		if err := tx.Table("mmb_sscrp_plan").Updates(&mmbSscrpPlanInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->tx.Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
		}

		// 이전 구독했던 플랜의 결제 정보를 기반으로 스냅샷
		var mmbSscrpPlanChgHist dbmlmafiassc.MmbSscrpPlanChgHist
		dbPrevSscrpAmt := db.Select(`
			mmb_reg_id,
			sscrp_plan_reg_id,
			sscrp_strdt,
			sscrp_enddt,
			sscrp_plan_chg_cd,
			sscrp_plan_nm,
			sscrp_plan_lvl,
			sscrp_mms_cnt,
			sscrp_amt
		`)
		dbPrevSscrpAmt = dbPrevSscrpAmt.Table("sscrp_pmt_info")
		dbPrevSscrpAmt = dbPrevSscrpAmt.Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, sscrpPlanInfo.SscrpPlanRegId)
		dbPrevSscrpAmt = dbPrevSscrpAmt.Order("pmtdt DESC")
		dbPrevSscrpAmt = dbPrevSscrpAmt.Take(&mmbSscrpPlanChgHist)
		if err := dbPrevSscrpAmt.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbPrevSscrpAmt.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
		}

		// 회원 구독 플랜 변경 이력
		mmbSscrpPlanChgHist.Chgdt = srvrTime
		mmbSscrpPlanChgHist.MmbSscrpStCd = mmbSscrpPlanInfo.MmbSscrpStCd
		mmbSscrpPlanChgHist.SscrpPlanNo = sscrpPlanInfo.SscrpPlanNo
		mmbSscrpPlanChgHist.Regdt = srvrTime

		// 회원 구독 플랜 변경 이력 데이터 생성
		if err := tx.Create(&mmbSscrpPlanChgHist).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
		}
	}

	// 회원 지갑 거래 정보 생성
	if err := tx.Create(&wltTrscInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 회원 보유 코인 토큰 업데이트
	dbMmbWltUpdate := tx.Exec(`
		UPDATE mmb_wlt
		SET hold_coin_qnt = hold_coin_qnt - ?
		WHERE mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ? AND hold_coin_qnt - ? >= 0
	`, srvrPlanPrice, pMmbInfo.MmbRegId, pCartSscrpPlanCoinTknPch.BlkchnDvCd, pCartSscrpPlanCoinTknPch.CoinTknCd, srvrPlanPrice)
	if err := dbMmbWltUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->tx.Exec")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800011)
		return false, bcnmafiacommon.E001800011, bcnmafiacommon.E001800011Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	if dbMmbWltUpdate.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->tx.Exec result 0")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800011)
		return false, bcnmafiacommon.E001800011, bcnmafiacommon.E001800011Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 구독 결제정보 생성
	sscrpPmtInfo.WltPmtTrscRegId = wltTrscInfo.TrscRegId
	if err := tx.Create(&sscrpPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 카르텔 개설자 쿼리
	var cartOwnerMmbRegID string
	dbCartOwnerInfo := db.Select("mmb_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Table("mmb_ntry_cart_info mnci")
	dbCartOwnerInfo = dbCartOwnerInfo.Joins("JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Where("cmg.cart_reg_id = ? AND cart_mmb_dv_cd = ?", cartInfo.CartRegId, bcnmafiacart.CartMmbDvMaster)
	dbCartOwnerInfo = dbCartOwnerInfo.Take(&cartOwnerMmbRegID)
	if err := dbCartOwnerInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbCartOwnerInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	// 카르텔 회원 정산 데이터 생성
	mmbSttlStat := dbmlmafiassc.CartMmbSttlStat{
		CartRegId:      cartInfo.CartRegId,
		MmbRegId:       cartOwnerMmbRegID,
		TotPmtAmt:      sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		TotSttlPmtAmt:  0,
		SttlSchePmtAmt: 0,
		UsttlPmtAmt:    sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		Regdt:          srvrTime,
	}

	upsert := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "cart_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"tot_pmt_amt":   gorm.Expr("tot_pmt_amt + ?", sscrpPmtInfo.SttlPmtAmt.String()),
			"usttl_pmt_amt": gorm.Expr("tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt)"),
		}),
	}).Create(&mmbSttlStat)

	if err := upsert.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->tx.Clauses")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	if mmbCartBrdMkmksInfo != nil {
		// 구독 게시판을 즐겨찾기로 등록
		if err := tx.Create(&mmbCartBrdMkmksInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->dbPrevMmbSscrpInfo.Find")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
		}
	}

	if err := tx.Commit().Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknPchReqInfo-->tx.Commit", "sscrpPmtRegID", sscrpPmtRegID)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknPchReply{}
	}

	ret.CartNo = cartInfo.CartNo
	ret.CurSscrpPlanNo = sscrpPlanInfo.SscrpPlanNo
	ret.PmtMetdNm = pmtMetdBascInfo.PmtMetdNm
	ret.SscrpEnddt = enddt.Format("2006-01-02")
	ret.SscrpPlanDestn = sscrpPlanInfo.SscrpPlanDestn
	ret.SscrpPlanNm = sscrpPlanInfo.SscrpPlanNm
	ret.SscrpStrdt = srvrTime.Format("2006-01-02")
	ret.CoinTknQnt = withVatPrice.String()

	return true, "", "", ret
}

// CartSscrpPlanPintPchReqInfo : 카르텔 구독 플랜 포인트 구매
// @Summary : 카르텔 구독 플랜을 포인트로 구매한다
// @Description :
func CartSscrpPlanPintPchReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanPintPch *bmlmafiassc.CartSscrpPlanPintPch) (bool, string, string, bmlmafiassc.CartSscrpPlanPintPchReply) {
	var ret bmlmafiassc.CartSscrpPlanPintPchReply

	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartSscrpPlanPintPch.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800007)
		return false, bcnmafiacommon.E001800007, bcnmafiacommon.E001800007Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 카르텔 번호 검증
	var cartInfo dbmlmafiacart.Cart
	dbCartInfo := db.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ? AND cart_st_cd = ?", pCartSscrpPlanPintPch.CartNo, bcnmafiacart.CartUsing)
	dbCartInfo = dbCartInfo.Take(&cartInfo)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbCartInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 구독하려고 하는 플랜의 정보 확인
	var sscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_reg_id,
		sp.cart_reg_id,
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_destn,
		sp.sscrp_plan_lvl,
		sp.sscrp_plan_st_cd,
		sp.sscrp_mms_cnt,
		sp.sscrp_amt
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanPintPch.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ? AND sscrp_plan_no = ?", pCartSscrpPlanPintPch.CartNo, pCartSscrpPlanPintPch.SscrpPlanNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&sscrpPlanInfo)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbSscrpPlanInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 구독 플랜 이미지 쿼리
	dbSscrpPlanImgInfo := db.Select("img_logic_path")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Table("sscrp_plan_img")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Limit(1).Find(&ret.SscrpPlanImgUrl)
	if err := dbSscrpPlanImgInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbSscrpPlanImgInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdBascInfo dbmlmafiassc.SscrpPlanPmtMetdBascInfo
	dbPmtMetdBascInfo := db.Select(`
		sppmbi.sscrp_plan_pmt_metd_basc_reg_id,
		sppmbi.pmt_metd_nm,
		sppmbi.sscrp_plan_pmt_metd_no,
		sppmbi.pmt_typ_cd,
		sppmbi.blkchn_dv_cd,
		sppmbi.coin_tkn_cd,
		sppmbi.sscrp_plan_pmt_metd_st_cd
	`)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Table("sscrp_plan_pmt_metd_basc_info sppmbi")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan_pmt_metd_settp_info sppmsi ON sppmsi.sscrp_plan_pmt_metd_basc_reg_id = sppmbi.sscrp_plan_pmt_metd_basc_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Where("sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_st_cd = ? AND sppmbi.sscrp_plan_pmt_metd_no = ? AND sppmbi.pmt_typ_cd = ?", pCartSscrpPlanPintPch.SscrpPlanNo, bcnmafiassc.SscrpPlanPmtMetdStCdUse, pCartSscrpPlanPintPch.SscrpPlanPmtMetdNo, bcnmafiassc.PmtTypCdPint)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Take(&pmtMetdBascInfo)
	if err := dbPmtMetdBascInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbPmtMetdBascInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdSettpInfo dbmlmafiassc.SscrpPlanPmtMetdSettpInfo
	dbPmtMetdSettpInfo := db.Table("sscrp_plan_pmt_metd_settp_info")
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_pmt_metd_basc_reg_id = ?", pmtMetdBascInfo.SscrpPlanPmtMetdBascRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("cart_reg_id = ?", cartInfo.CartRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Take(&pmtMetdSettpInfo)
	if err := dbPmtMetdSettpInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbPmtMetdSettpInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 서버의 플랜 가격과 요청으로 들어온 플랜 가격 비교
	if sscrpPlanInfo.SscrpAmt != pCartSscrpPlanPintPch.SscrpPlanPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->compare sscrp plan price")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006)
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 포인트 정보 쿼리
	var pintInfo dbmlmafiapint.Pint
	dbPintInfo := db.Table("pint")
	dbPintInfo = dbPintInfo.Where("pint_st_cd = ? AND pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
	dbPintInfo = dbPintInfo.Take(&pintInfo)
	if err := dbPintInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbPintInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	srvrPlanPrice := sscrpPlanInfo.SscrpAmt / pintInfo.PintCvsAmt
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanPintPchReqInfo-->planPrice", pCartSscrpPlanPintPch.Pint)

	vat := srvrPlanPrice * 10 / 100
	withVatPrice := srvrPlanPrice + vat

	ok, errCd, errMsg, mmbHoldPintInfo := GetMmbHoldPintInfo(db, pMmbInfo, pMmbInfo.MmbRegId)
	if !ok {
		return ok, errCd, errMsg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanPintPchReqInfo-->planPrice", pCartSscrpPlanPintPch.Pint)

	// 서버에서 계산한 포인트와 요청으로 들어온 포인트 비교
	if pCartSscrpPlanPintPch.Pint != withVatPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->compare price", "client", pCartSscrpPlanPintPch.Pint, "server", srvrPlanPrice)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 판매 포인트 수 보다 보유 포인트 수가 작을 때
	if srvrPlanPrice > mmbHoldPintInfo.HoldPint {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->compare point")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800013, "보유: ", mmbHoldPintInfo.HoldPint, ", 총 가격: ", srvrPlanPrice)
		return false, bcnmafiacommon.E001800013, bcnmafiacommon.E001800013Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	legtVat := decimal.NewFromInt(sscrpPlanInfo.SscrpAmt).Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanPintPchReqInfo-->legtVat", "legtVat", legtVat.String())

	legtWithVat := decimal.NewFromInt(sscrpPlanInfo.SscrpAmt).Add(legtVat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanPintUpgrdReqInfo-->legtVat", "legtWithVat", legtWithVat.String())

	srvrTime, _ := utility.GetSrvrTime(db)
	enddt := srvrTime.AddDate(0, 0, 30)

	// 구독 게시판 찾음
	var cartBrdRegIDs []string
	dbCartBrdInfo := db.Select("cart_brd_reg_id")
	dbCartBrdInfo = dbCartBrdInfo.Table("cart_brd")
	dbCartBrdInfo = dbCartBrdInfo.Where("cart_reg_id = ? AND brd_typ_cd = ? AND brd_st_cd NOT IN (?, ?) AND rlse_yn = 'Y'", cartInfo.CartRegId, bcnmafiacart.CartBrdTypeSscrp, bcnmafiacart.CartBrdReg, bcnmafiacart.CartBrdDeleted)
	dbCartBrdInfo = dbCartBrdInfo.Scan(&cartBrdRegIDs)
	if err := dbCartBrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbCartBrdInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 구독게시판 즐겨찾기
	var mmbCartBrdMkmksInfo []dbmlmafiacart.MmbCartBrdBkmk
	for _, cartBrdRegID := range cartBrdRegIDs {
		// 해당 구독 게시판에 본 플랜과 관련된 게시물이 있는지 확인
		var isExistsPost bool
		dbPostSscrpPlanInfo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM post_sscrp_plan psp
				JOIN cart_post cp ON cp.cart_post_reg_id = psp.cart_post_reg_id
				WHERE psp.sscrp_plan_reg_id = ? AND cart_brd_reg_id = ?
			)
		`, sscrpPlanInfo.SscrpPlanRegId, cartBrdRegID).Take(&isExistsPost)
		if err := dbPostSscrpPlanInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbPostSscrpPlanInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
		}

		if isExistsPost {
			// 이미 북마크 되어있는지 확인
			var isExistsBkmk bool
			dbIsExistsBkmk := db.Raw(`
				SELECT EXISTS(
					SELECT 1
					FROM mmb_cart_brd_bkmk
					WHERE mmb_reg_id = ? AND cart_brd_reg_id = ?
				)
			`, pMmbInfo.MmbRegId, cartBrdRegID)
			dbIsExistsBkmk = dbIsExistsBkmk.Take(&isExistsBkmk)
			if err := dbIsExistsBkmk.Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbIsExistsBkmk.Take")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
				return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
			}

			if !isExistsBkmk {
				mmbCartBrdMkmksInfo = append(mmbCartBrdMkmksInfo, dbmlmafiacart.MmbCartBrdBkmk{
					MmbRegId:     pMmbInfo.MmbRegId,
					CartBrdRegId: cartBrdRegID,
					Regdt:        srvrTime,
					Regr:         pMmbInfo.MmbRegId,
				})
			}
		}
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회원 구독 플랜 데이터
	mmbSscrpPlanInfo := dbmlmafiassc.MmbSscrpPlan{
		MmbRegId:       pMmbInfo.MmbRegId,
		SscrpPlanRegId: sscrpPlanInfo.SscrpPlanRegId,
		MmbSscrpStCd:   bcnmafiassc.MmbSscrpStCdSscrp,
		Strdt:          srvrTime,
		Enddt:          enddt,
		Regdt:          srvrTime,
	}

	// 구독 결제 정보
	sscrpPmtRegID := utility.MakeBizID("SP", 4)
	sscrpPmtInfo := dbmlmafiassc.SscrpPmtInfo{
		SscrpPmtRegId:         sscrpPmtRegID,
		MmbRegId:              pMmbInfo.MmbRegId,
		SscrpPlanRegId:        sscrpPlanInfo.SscrpPlanRegId,
		SscrpPlanNm:           sscrpPlanInfo.SscrpPlanNm,
		SscrpPlanLvl:          sscrpPlanInfo.SscrpPlanLvl,
		SscrpMmsCnt:           1,
		SscrpAmt:              sscrpPlanInfo.SscrpAmt,
		SscrpStrdt:            srvrTime,
		SscrpEnddt:            enddt,
		PmtTypCd:              pmtMetdBascInfo.PmtTypCd,
		PmtNo:                 utility.MakeBizNumber("PM", 18),
		Pmtdt:                 srvrTime,
		PmtStCd:               bcnmafiassc.PmtStCdPayed,
		SscrpPlanPmtMetdRegId: pmtMetdSettpInfo.SscrpPlanPmtMetdRegId,
		BlkchnDvCd:            "",
		CoinTknCd:             "",
		CoinQnt:               decimal.Zero,
		PmtMetdRegId:          "",
		ItlmMmsCnt:            0,
		SllCoinMrkpAmt:        decimal.Zero,
		SllPmtAmt:             decimal.Zero,
		SllKy:                 "",
		SllStCd:               "",
		PintUseRegId:          "",
		PmtPint:               srvrPlanPrice,
		PmtAmt:                sscrpPlanInfo.SscrpAmt, // 코인토큰일 때는 어떻게?
		TotDcAmt:              0,
		DcApclPmtAmt:          sscrpPlanInfo.SscrpAmt,
		DcApclPmtAmtAdtx:      legtVat.BigInt().Int64(),
		LstPmtAmt:             sscrpPlanInfo.SscrpAmt, // 코인토큰일 때 최종 매도금액?
		SttlPmtAmt:            legtWithVat,
	}

	// 회원의 이전 구독 데이터가 있는지 확인
	var prevMmbSscrpInfo dbmlmafiassc.MmbSscrpPlan
	dbPrevMmbSscrpInfo := db.Table("mmb_sscrp_plan")
	dbPrevMmbSscrpInfo = dbPrevMmbSscrpInfo.Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ? AND DATE(enddt) <= CURDATE()", pMmbInfo.MmbRegId, sscrpPlanInfo.SscrpPlanRegId)
	dbPrevMmbSscrpInfo = dbPrevMmbSscrpInfo.Limit(1).Find(&prevMmbSscrpInfo)
	if err := dbPrevMmbSscrpInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbPrevMmbSscrpInfo.Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 신규
	if dbPrevMmbSscrpInfo.RowsAffected == 0 {
		var isExistsPrevSscrp bool
		dbIsExistsPrevSscrpInfo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM mmb_sscrp_plan
				JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id
				JOIN cart c ON c.cart_reg_id = sp.cart_reg_id
				WHERE msp.mmb_reg_id = ? AND msp.mmb_sscrp_st_cd = ? AND DATE(msp.enddt) >= CURDATE() AND c.cart_reg_id = ?
			)
		`, pMmbInfo.MmbRegId, bcnmafiassc.MmbSscrpStCdSscrp, cartInfo.CartRegId)
		dbIsExistsPrevSscrpInfo = dbIsExistsPrevSscrpInfo.Take(&isExistsPrevSscrp)
		if err := dbIsExistsPrevSscrpInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbIsExistsPrevSscrpInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
		}

		// 이미 구독중인 플랜이 있음
		if isExistsPrevSscrp {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->isExistsPrevSscrp")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800010)
			return false, bcnmafiacommon.E001800010, bcnmafiacommon.E001800010Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
		}

		mmbSscrpPlanInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdNew
		sscrpPmtInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdNew

		// 회원 구독 플랜 데이터 생성
		if err := tx.Create(&mmbSscrpPlanInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
		}
	} else {
		mmbSscrpPlanInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdResscrp
		sscrpPmtInfo.SscrpPlanChgCd = bcnmafiassc.SscrpPlanChgCdResscrp

		// 회원 구독 데이터 업데이트
		mmbSscrpPlanInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
		if err := tx.Table("mmb_sscrp_plan").Updates(&mmbSscrpPlanInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->tx.Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
		}

		// 이전 구독했던 플랜의 결제 정보를 기반으로 스냅샷
		var mmbSscrpPlanChgHist dbmlmafiassc.MmbSscrpPlanChgHist
		dbPrevSscrpAmt := db.Select(`
			mmb_reg_id,
			sscrp_plan_reg_id,
			sscrp_strdt,
			sscrp_enddt,
			sscrp_plan_chg_cd,
			sscrp_plan_nm,
			sscrp_plan_lvl,
			sscrp_mms_cnt,
			sscrp_amt
		`)
		dbPrevSscrpAmt = dbPrevSscrpAmt.Table("sscrp_pmt_info")
		dbPrevSscrpAmt = dbPrevSscrpAmt.Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, sscrpPlanInfo.SscrpPlanRegId)
		dbPrevSscrpAmt = dbPrevSscrpAmt.Order("pmtdt DESC")
		dbPrevSscrpAmt = dbPrevSscrpAmt.Take(&mmbSscrpPlanChgHist)
		if err := dbPrevSscrpAmt.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbPrevSscrpAmt.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
		}

		// 회원 구독 플랜 변경 이력
		mmbSscrpPlanChgHist.Chgdt = srvrTime
		mmbSscrpPlanChgHist.MmbSscrpStCd = mmbSscrpPlanInfo.MmbSscrpStCd
		mmbSscrpPlanChgHist.SscrpPlanNo = sscrpPlanInfo.SscrpPlanNo
		mmbSscrpPlanChgHist.Regdt = srvrTime

		// 회원 구독 플랜 변경 이력 데이터 생성
		if err := tx.Create(&mmbSscrpPlanChgHist).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->tx.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
		}
	}

	// 구독 결제정보 1차 생성
	if err := tx.Create(&sscrpPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 카르텔 개설자 쿼리
	var cartOwnerMmbRegID string
	dbCartOwnerInfo := db.Select("mmb_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Table("mmb_ntry_cart_info mnci")
	dbCartOwnerInfo = dbCartOwnerInfo.Joins("JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Where("cmg.cart_reg_id = ? AND cart_mmb_dv_cd = ?", cartInfo.CartRegId, bcnmafiacart.CartMmbDvMaster)
	dbCartOwnerInfo = dbCartOwnerInfo.Take(&cartOwnerMmbRegID)
	if err := dbCartOwnerInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbCartOwnerInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 카르텔 회원 정산 데이터 생성
	mmbSttlStat := dbmlmafiassc.CartMmbSttlStat{
		CartRegId:      cartInfo.CartRegId,
		MmbRegId:       cartOwnerMmbRegID,
		TotPmtAmt:      sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		TotSttlPmtAmt:  0,
		SttlSchePmtAmt: 0,
		UsttlPmtAmt:    sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		Regdt:          srvrTime,
	}

	upsert := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "cart_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"tot_pmt_amt":   gorm.Expr("tot_pmt_amt + ?", sscrpPmtInfo.SttlPmtAmt.String()),
			"usttl_pmt_amt": gorm.Expr("tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt)"),
		}),
	}).Create(&mmbSttlStat)

	if err := upsert.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->tx.Clauses")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	// 포인트 사용 처리
	ok, err := PintUseProcWithTx(tx, pMmbInfo, mmbHoldPintInfo.HoldPint, srvrPlanPrice, "PT00500001", sscrpPmtInfo.SscrpPmtRegId)
	if !ok {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->PintUseProcWithTx")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	if mmbCartBrdMkmksInfo != nil {
		// 구독 게시판을 즐겨찾기로 등록
		if err := tx.Create(&mmbCartBrdMkmksInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->dbPrevMmbSscrpInfo.Find")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
		}
	}

	if err := tx.Commit().Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintPchReqInfo-->tx.Commit", "sscrpPmtRegID", sscrpPmtRegID)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintPchReply{}
	}

	ret.CartNo = cartInfo.CartNo
	ret.CurSscrpPlanNo = sscrpPlanInfo.SscrpPlanNo
	ret.PmtMetdNm = pmtMetdBascInfo.PmtMetdNm
	ret.SscrpEnddt = enddt.Format("2006-01-02")
	ret.SscrpPlanDestn = sscrpPlanInfo.SscrpPlanDestn
	ret.SscrpPlanNm = sscrpPlanInfo.SscrpPlanNm
	ret.SscrpStrdt = srvrTime.Format("2006-01-02")
	ret.Pint = withVatPrice

	return true, "", "", ret
}

// CartSscrpPlanUpgrdInfoInqReqInfo : 카르텔 구독 플랜 업그레이드 정보 조회
// @Summary : 카르텔 구독 플랜 업그레이드 정보를 반환한다.
// @Description :
func CartSscrpPlanUpgrdInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanUpgrdInfoInq *bmlmafiassc.CartSscrpPlanUpgrdInfoInq) (bool, string, string, bmlmafiassc.CartSscrpPlanUpgrdInfoInqReply) {
	var ret bmlmafiassc.CartSscrpPlanUpgrdInfoInqReply

	// 업그레이드할 구독 플랜 존재여부 확인
	var isExists bool
	dbExistSscrpPlan := db.Raw(`
		SELECT EXISTS(
			SELECT 1 
			FROM sscrp_plan sp 
			JOIN cart c ON c.cart_reg_id = sp.cart_reg_id 
			WHERE sp.sscrp_plan_no = ? AND c.cart_no = ?
		)
	`, pCartSscrpPlanUpgrdInfoInq.UpgrdSscrpPlanNo, pCartSscrpPlanUpgrdInfoInq.CartNo)
	if err := dbExistSscrpPlan.Take(&isExists).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanUpgrdInfoInqReqInfo-->dbExistSscrpPlan.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanUpgrdInfoInqReply{}
	}

	if !isExists {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanUpgrdInfoInqReqInfo-->isExists")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, isExists)
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanUpgrdInfoInqReply{}
	}

	ret.CartNo = pCartSscrpPlanUpgrdInfoInq.CartNo

	// 현재 구독중인 플랜 정보 확인
	var sscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbCurSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_reg_id,
		sp.cart_reg_id,
		sp.sscrp_plan_lvl,
		sp.sscrp_amt,
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		DATE_FORMAT(msp.enddt, '%Y-%m-%d')
	`)
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Table("sscrp_plan sp")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanUpgrdInfoInq.CartNo)
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Joins("JOIN mmb_sscrp_plan msp ON msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbCurSscrpPlanInfo = dbCurSscrpPlanInfo.Where("cart_no = ? AND msp.mmb_reg_id = ? AND sp.sscrp_plan_no = ? AND msp.mmb_sscrp_st_cd = ? AND DATE(enddt) >= CURDATE()", pCartSscrpPlanUpgrdInfoInq.CartNo, pMmbInfo.MmbRegId, pCartSscrpPlanUpgrdInfoInq.CurSscrpPlanNo, bcnmafiassc.MmbSscrpStCdSscrp)
	row := dbCurSscrpPlanInfo.Row()
	if err := row.Scan(&sscrpPlanInfo.SscrpPlanRegId, &sscrpPlanInfo.CartRegId, &sscrpPlanInfo.SscrpPlanLvl, &sscrpPlanInfo.SscrpAmt, &ret.CurSscrpPlanNo, &ret.CurSscrpPlanNm, &ret.CurSscrpEnddt); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanUpgrdInfoInqReqInfo-->dbSscrpPlanInfo.Row")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanUpgrdInfoInqReply{}
	}

	// 업그레이드하려고 하는 플랜의 정보 확인
	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_destn,
		sp.sscrp_amt as sscrp_plan_price,
		sp.sscrp_plan_lvl,
		spi.img_logic_path as sscrp_plan_img_url
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanUpgrdInfoInq.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sp.sscrp_plan_st_cd")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ? AND sscrp_plan_no = ? AND sp.sscrp_plan_lvl < ?", pCartSscrpPlanUpgrdInfoInq.CartNo, pCartSscrpPlanUpgrdInfoInq.UpgrdSscrpPlanNo, sscrpPlanInfo.SscrpPlanLvl)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&ret)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanUpgrdInfoInqReqInfo-->dbSscrpPlanInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanUpgrdInfoInqReply{}
	}

	// 현재 구독중인 플랜의 남은 기간
	var enddt time.Time
	dbSscrpEnddtInfo := db.Select("enddt")
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Table("mmb_sscrp_plan")
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Where("mmb_reg_id = ? AND mmb_sscrp_st_cd = ? AND DATE(enddt) >= CURDATE() AND sscrp_plan_reg_id = ? ", pMmbInfo.MmbRegId, bcnmafiassc.MmbSscrpStCdSscrp, sscrpPlanInfo.SscrpPlanRegId)
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Take(&enddt)
	if err := dbSscrpEnddtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanUpgrdInfoInqReqInfo-->dbSscrpEnddtInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanUpgrdInfoInqReply{}
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 남은 일수 계산
	days := int(enddt.Sub(srvrTime).Hours() / 24)

	// 할인금액 = (구독중인 플랜 가격 / 30) * 남은 일수
	discountAmt := (sscrpPlanInfo.SscrpAmt / 30) * int64(days)

	// 업그레이드 금액 = 업그레이드할 플랜 가격 - 할인금액
	ret.UpgrdSscrpPlanPrice = roundTo100(ret.SscrpPlanPrice - discountAmt)

	ret.SscrpEnddt = srvrTime.AddDate(0, 0, 30).Format("2006-01-02")

	return true, "", "", ret
}

// 100의 자리수 올림
func roundTo100(num int64) int64 {
	remainder := num % 100
	if remainder > 0 {
		num += 100 - remainder
	}
	return num
}

// CartSscrpPlanSttrMnyUpgrdReqInfo : 카르텔 구독 플랜 법정 화폐 업그레이드
// @Summary : 카르텔 구독 플랜을 법정 화폐로 업그레이드한다
// @Description :
func CartSscrpPlanSttrMnyUpgrdReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanSttrMnyUpgrd *bmlmafiassc.CartSscrpPlanSttrMnyUpgrd) (bool, string, string, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply) {
	var ret bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply

	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartSscrpPlanSttrMnyUpgrd.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800007)
		return false, bcnmafiacommon.E001800007, bcnmafiacommon.E001800007Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 카르텔 번호 검증
	var cartInfo dbmlmafiacart.Cart
	dbCartInfo := db.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ? AND cart_st_cd = ?", pCartSscrpPlanSttrMnyUpgrd.CartNo, bcnmafiacart.CartUsing)
	dbCartInfo = dbCartInfo.Take(&cartInfo)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbCartInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 업그레이드하려고 하는 플랜의 정보 확인
	var sscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_reg_id,
		sp.cart_reg_id,
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_destn,
		sp.sscrp_plan_lvl,
		sp.sscrp_plan_st_cd,
		sp.sscrp_mms_cnt,
		sp.sscrp_amt
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanSttrMnyUpgrd.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ? AND sscrp_plan_no = ?", pCartSscrpPlanSttrMnyUpgrd.CartNo, pCartSscrpPlanSttrMnyUpgrd.UpgrdSscrpPlanNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&sscrpPlanInfo)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbSscrpPlanInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 현재 구독중인 플랜 가격 쿼리
	var curSscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbCurPlanInfo := db.Select("sp.sscrp_plan_reg_id, sp.sscrp_amt")
	dbCurPlanInfo = dbCurPlanInfo.Table("sscrp_plan sp")
	dbCurPlanInfo = dbCurPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanSttrMnyUpgrd.CartNo)
	dbCurPlanInfo = dbCurPlanInfo.Where("cart_no = ? AND sp.sscrp_plan_no = ?", pCartSscrpPlanSttrMnyUpgrd.CartNo, pCartSscrpPlanSttrMnyUpgrd.CurSscrpPlanNo)
	dbCurPlanInfo = dbCurPlanInfo.Take(&curSscrpPlanInfo)
	if err := dbCurPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanUpgrdInfoInqReqInfo-->dbCurPlanInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 현재 구독중인 플랜의 남은 기간
	var curMmbSscrpPlanInfo dbmlmafiassc.MmbSscrpPlan
	dbSscrpEnddtInfo := db.Select("strdt, enddt")
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Table("mmb_sscrp_plan")
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Where("mmb_reg_id = ? AND mmb_sscrp_st_cd = ? AND DATE(enddt) >= CURDATE() AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, bcnmafiassc.MmbSscrpStCdSscrp, curSscrpPlanInfo.SscrpPlanRegId)
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Take(&curMmbSscrpPlanInfo)
	if err := dbSscrpEnddtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanUpgrdInfoInqReqInfo-->dbSscrpEnddtInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 업그레이드 플랜 이미지 쿼리
	dbSscrpPlanImgInfo := db.Select("img_logic_path")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Table("sscrp_plan_img")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Limit(1).Find(&ret.SscrpPlanImgUrl)
	if err := dbSscrpPlanImgInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbSscrpPlanImgInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdBascInfo dbmlmafiassc.SscrpPlanPmtMetdBascInfo
	dbPmtMetdBascInfo := db.Select(`
		sppmbi.sscrp_plan_pmt_metd_basc_reg_id,
		sppmbi.pmt_metd_nm,
		sppmbi.sscrp_plan_pmt_metd_no,
		sppmbi.pmt_typ_cd,
		sppmbi.blkchn_dv_cd,
		sppmbi.coin_tkn_cd,
		sppmbi.sscrp_plan_pmt_metd_st_cd
	`)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Table("sscrp_plan_pmt_metd_basc_info sppmbi")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan_pmt_metd_settp_info sppmsi ON sppmsi.sscrp_plan_pmt_metd_basc_reg_id = sppmbi.sscrp_plan_pmt_metd_basc_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Where("sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_st_cd = ? AND sppmbi.sscrp_plan_pmt_metd_no = ? AND sppmbi.pmt_typ_cd = ?", pCartSscrpPlanSttrMnyUpgrd.UpgrdSscrpPlanNo, bcnmafiassc.SscrpPlanPmtMetdStCdUse, pCartSscrpPlanSttrMnyUpgrd.SscrpPlanPmtMetdNo, bcnmafiassc.PmtTypCdCreditCrd)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Take(&pmtMetdBascInfo)
	if err := dbPmtMetdBascInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbPmtMetdBascInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdSettpInfo dbmlmafiassc.SscrpPlanPmtMetdSettpInfo
	dbPmtMetdSettpInfo := db.Table("sscrp_plan_pmt_metd_settp_info")
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_pmt_metd_basc_reg_id = ?", pmtMetdBascInfo.SscrpPlanPmtMetdBascRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("cart_reg_id = ?", cartInfo.CartRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Take(&pmtMetdSettpInfo)
	if err := dbPmtMetdSettpInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbPmtMetdSettpInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 신용카드 정보 확인
	var mmbLegtPmtMetdInfo dbmlmafiapmt.MmbLegtPmtMetdInfo
	dbMmbLegtPmtMetdInfo := db.Table("mmb_legt_pmt_metd_info")
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Where("mmb_reg_id = ? AND pmt_metd_no = ?", pMmbInfo.MmbRegId, pCartSscrpPlanSttrMnyUpgrd.PmtMetdNo)
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Take(&mmbLegtPmtMetdInfo)
	if err := dbMmbLegtPmtMetdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbMmbLegtPmtMetdInfo.Take", "신용카드정보를 찾을 수 없음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// aws secrets manager에서 저장된 key-value쌍 데이터들을 가져옴
	var secrets utility.Secrets
	smClient, err := awssdk.NewSecretsManagerClient()
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->NewSecretsManagerClient")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	value, err := smClient.GetSecretValue(bmlcommon.GetConfig().PgSecretName)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->GetSecretValue")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}
	if err := json.Unmarshal([]byte(value), &secrets); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->Unmarshal")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// pg사의 계정정보로 로그인 후 토큰발급
	err, loginRes := utility.Login(secrets)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->Login err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	if loginRes.Status != http.StatusOK {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->Login response err", "loginRes.Status: ", loginRes.Status, "loginRes.Message: ", loginRes.Message)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	planPrice := pCartSscrpPlanSttrMnyUpgrd.SscrpPlanPrice
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanSttrMnyUpgrdReqInfo-->planPrice", planPrice)

	// 할인 미적용, VAT이 포함되지 않은 총 가격 비교
	srvrPlanPrice := sscrpPlanInfo.SscrpAmt
	if planPrice != srvrPlanPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->compare price", "client", planPrice, "server", srvrPlanPrice)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 업그레이드 플랜 가격
	upgrdPlanPrice := pCartSscrpPlanSttrMnyUpgrd.UpgrdSscrpPlanPrice
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanSttrMnyUpgrdReqInfo-->planPrice", upgrdPlanPrice)

	srvrTime, _ := utility.GetSrvrTime(db)
	enddt := srvrTime.AddDate(0, 0, 30)

	// 남은 일수 계산
	days := int64(curMmbSscrpPlanInfo.Enddt.Sub(srvrTime).Hours()/24) + 1

	// 할인금액 = (구독중인 플랜 가격 / 30) * 남은 일수
	discountAmt := (curSscrpPlanInfo.SscrpAmt / 31) * days

	srvrUpgrdPlanPrice := roundTo100(pCartSscrpPlanSttrMnyUpgrd.SscrpPlanPrice - discountAmt)
	if upgrdPlanPrice != srvrUpgrdPlanPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->compare price", "client", upgrdPlanPrice, "server", srvrUpgrdPlanPrice)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// VAT
	vat := decimal.NewFromInt(upgrdPlanPrice).Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanSttrMnyUpgrdReqInfo-->vat", "VAT", vat.String())

	// VAT포함 총 가격
	withVatPrice := decimal.NewFromInt(upgrdPlanPrice).Add(vat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanSttrMnyUpgrdReqInfo-->withVatPrice", "VAT포함 총 가격", withVatPrice.String())

	// VAT포함 총 가격 비교
	totVatPrice := decimal.NewFromInt(pCartSscrpPlanSttrMnyUpgrd.TotVatPrice)
	if withVatPrice.Cmp(totVatPrice) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->compare price", "client", totVatPrice.String(), "server", withVatPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	var regSeq int64
	dbSeqInfo := db.Clauses(dbresolver.Write).Raw("SELECT fn_get_sscrp_pmt_dc_seq()").Scan(&regSeq)
	if err := dbSeqInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->regSeq")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 구독 게시판 찾음
	var cartBrdRegIDs []string
	dbCartBrdInfo := db.Select("cart_brd_reg_id")
	dbCartBrdInfo = dbCartBrdInfo.Table("cart_brd")
	dbCartBrdInfo = dbCartBrdInfo.Where("cart_reg_id = ? AND brd_typ_cd = ? AND brd_st_cd NOT IN (?, ?) AND rlse_yn = 'Y'", cartInfo.CartRegId, bcnmafiacart.CartBrdTypeSscrp, bcnmafiacart.CartBrdReg, bcnmafiacart.CartBrdDeleted)
	dbCartBrdInfo = dbCartBrdInfo.Scan(&cartBrdRegIDs)
	if err := dbCartBrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbCartBrdInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 구독게시판 즐겨찾기
	var mmbCartBrdMkmksInfo []dbmlmafiacart.MmbCartBrdBkmk
	for _, cartBrdRegID := range cartBrdRegIDs {
		// 해당 구독 게시판에 본 플랜과 관련된 게시물이 있는지 확인
		var isExistsPost bool
		dbPostSscrpPlanInfo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM post_sscrp_plan psp
				JOIN cart_post cp ON cp.cart_post_reg_id = psp.cart_post_reg_id
				WHERE psp.sscrp_plan_reg_id = ? AND cart_brd_reg_id = ?
			)
		`, sscrpPlanInfo.SscrpPlanRegId, cartBrdRegID).Take(&isExistsPost)
		if err := dbPostSscrpPlanInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbPostSscrpPlanInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
		}

		if isExistsPost {
			// 이미 북마크 되어있는지 확인
			var isExistsBkmk bool
			dbIsExistsBkmk := db.Raw(`
				SELECT EXISTS(
					SELECT 1
					FROM mmb_cart_brd_bkmk
					WHERE mmb_reg_id = ? AND cart_brd_reg_id = ?
				)
			`, pMmbInfo.MmbRegId, cartBrdRegID)
			dbIsExistsBkmk = dbIsExistsBkmk.Take(&isExistsBkmk)
			if err := dbIsExistsBkmk.Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbIsExistsBkmk.Take")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
				return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
			}

			if !isExistsBkmk {
				mmbCartBrdMkmksInfo = append(mmbCartBrdMkmksInfo, dbmlmafiacart.MmbCartBrdBkmk{
					MmbRegId:     pMmbInfo.MmbRegId,
					CartBrdRegId: cartBrdRegID,
					Regdt:        srvrTime,
					Regr:         pMmbInfo.MmbRegId,
				})
			}
		}
	}

	var pmtCalcRegSeqs []int64
	for i := 0; i < 2; i++ {
		var pmtCalcRegSeq int64
		dbPmtCalcSeqInfo := db.Clauses(dbresolver.Write).Raw("SELECT fn_get_sscrp_plan_pmt_calc_seq()").Take(&pmtCalcRegSeq)
		if err := dbPmtCalcSeqInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->pmtCalcRegSeq")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
		}

		pmtCalcRegSeqs = append(pmtCalcRegSeqs, pmtCalcRegSeq)
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회원 구독 플랜 데이터
	mmbSscrpPlanInfo := dbmlmafiassc.MmbSscrpPlan{
		MmbRegId:       pMmbInfo.MmbRegId,
		SscrpPlanRegId: sscrpPlanInfo.SscrpPlanRegId,
		MmbSscrpStCd:   bcnmafiassc.MmbSscrpStCdSscrp,
		Strdt:          srvrTime,
		Enddt:          enddt,
		SscrpPlanChgCd: bcnmafiassc.SscrpPlanChgCdPlanUpgrd,
		Regdt:          srvrTime,
	}

	// 구독 결제 정보
	sscrpPmtRegID := utility.MakeBizID("SP", 4)
	sscrpPmtInfo := dbmlmafiassc.SscrpPmtInfo{
		SscrpPmtRegId:         sscrpPmtRegID,
		MmbRegId:              pMmbInfo.MmbRegId,
		SscrpPlanChgCd:        bcnmafiassc.SscrpPlanChgCdPlanUpgrd,
		SscrpPlanRegId:        sscrpPlanInfo.SscrpPlanRegId,
		SscrpPlanNm:           sscrpPlanInfo.SscrpPlanNm,
		SscrpPlanLvl:          sscrpPlanInfo.SscrpPlanLvl,
		SscrpMmsCnt:           1,
		SscrpAmt:              sscrpPlanInfo.SscrpAmt,
		SscrpStrdt:            srvrTime,
		SscrpEnddt:            enddt,
		PmtTypCd:              pmtMetdBascInfo.PmtTypCd,
		PmtNo:                 utility.MakeBizNumber("PM", 18),
		Pmtdt:                 srvrTime,
		PmtStCd:               bcnmafiassc.PmtStCdPaying,
		SscrpPlanPmtMetdRegId: pmtMetdSettpInfo.SscrpPlanPmtMetdRegId,
		BlkchnDvCd:            "",
		CoinTknCd:             "",
		CoinQnt:               decimal.Zero,
		PmtMetdRegId:          mmbLegtPmtMetdInfo.PmtMetdRegId,
		ItlmMmsCnt:            0,
		SllCoinMrkpAmt:        decimal.Zero,
		SllPmtAmt:             decimal.Zero,
		SllKy:                 "",
		SllStCd:               "",
		PintUseRegId:          "",
		PmtPint:               0,
		PmtAmt:                planPrice,
		TotDcAmt:              discountAmt,
		DcApclPmtAmt:          srvrUpgrdPlanPrice,
		DcApclPmtAmtAdtx:      vat.BigInt().Int64(),
		LstPmtAmt:             withVatPrice.BigInt().Int64(),
		SttlPmtAmt:            withVatPrice,
	}

	// 구독 결제 할인 정보
	sscrpPmtDcInfo := dbmlmafiassc.SscrpPmtDc{
		SscrpPmtRegId: sscrpPmtRegID,
		RegSeq:        regSeq,
		DcDvCd:        bcnmafiassc.DcDvCdDailyDeducationDc, // 일할차감할인
		DcMthdCd:      bcnmafiassc.DcMthdCdFlatDc,          // 정액
		DcTgtAmt:      planPrice,
		CotrtDcrt:     decimal.Zero,
		CotrtDcAmt:    0,
		FltrtDcAmt:    discountAmt,
		Regdt:         srvrTime,
	}

	sscrpPlanPmtCalcs := []dbmlmafiassc.SscrpPlanPmtCalc{
		{
			SscrpPmtRegId:   sscrpPmtRegID,
			RegSeq:          pmtCalcRegSeqs[0],
			SscrpPlanRegId:  curSscrpPlanInfo.SscrpPlanRegId,
			SscrpAmt:        curSscrpPlanInfo.SscrpAmt,
			SscrpdtCnt:      31,
			OpdycAmt:        decimal.NewFromInt(curSscrpPlanInfo.SscrpAmt).Div(decimal.NewFromInt(31)),
			RematSscrpdtCnt: days,
			RematSscrpAmt:   discountAmt,
			SscrpPmtAmt:     0,
			Regdt:           srvrTime,
			Regr:            "", // 등록자
		},
		{
			SscrpPmtRegId:   sscrpPmtRegID,
			RegSeq:          pmtCalcRegSeqs[1],
			SscrpPlanRegId:  sscrpPlanInfo.SscrpPlanRegId,
			SscrpAmt:        sscrpPlanInfo.SscrpAmt,
			SscrpdtCnt:      31,
			OpdycAmt:        decimal.NewFromInt(sscrpPlanInfo.SscrpAmt).Div(decimal.NewFromInt(31)),
			RematSscrpdtCnt: 30,
			RematSscrpAmt:   0,
			SscrpPmtAmt:     withVatPrice.BigInt().Int64(),
			Regdt:           srvrTime,
			Regr:            "", // 등록자
		},
	}

	// 회원 현재 구독 데이터 업데이트(구독 종료상태로)
	if err := tx.Table("mmb_sscrp_plan").Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, curSscrpPlanInfo.SscrpPlanRegId).Updates(map[string]interface{}{
		"mmb_sscrp_st_cd": bcnmafiassc.MmbSscrpStCdNotSscrp,
		"moddt":           srvrTime,
	}).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->tx.Updates")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 회원 업그레이드 구독 데이터 생성 혹은 업데이트
	mmbSscrpPlanInfoUpsert := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mmb_reg_id"}, {Name: "sscrp_plan_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"mmb_sscrp_st_cd": bcnmafiassc.MmbSscrpStCdSscrp,
			"strdt":           srvrTime,
			"enddt":           enddt,
			"moddt":           srvrTime,
		}),
	}).Create(&mmbSscrpPlanInfo)
	if err := mmbSscrpPlanInfoUpsert.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->tx.Clauses")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 이전 구독했던 플랜의 결제 정보를 기반으로 스냅샷
	var mmbSscrpPlanChgHist dbmlmafiassc.MmbSscrpPlanChgHist
	dbPrevSscrpAmt := db.Select(`
		mmb_reg_id,
		sscrp_plan_reg_id,
		sscrp_strdt,
		sscrp_enddt,
		sscrp_plan_chg_cd,
		sscrp_plan_nm,
		sscrp_plan_lvl,
		sscrp_mms_cnt,
		sscrp_amt
	`)
	dbPrevSscrpAmt = dbPrevSscrpAmt.Table("sscrp_pmt_info")
	dbPrevSscrpAmt = dbPrevSscrpAmt.Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, curSscrpPlanInfo.SscrpPlanRegId)
	dbPrevSscrpAmt = dbPrevSscrpAmt.Order("pmtdt DESC")
	dbPrevSscrpAmt = dbPrevSscrpAmt.Take(&mmbSscrpPlanChgHist)
	if err := dbPrevSscrpAmt.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbPrevSscrpAmt.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 회원 구독 플랜 변경 이력
	mmbSscrpPlanChgHist.Chgdt = srvrTime
	mmbSscrpPlanChgHist.MmbSscrpStCd = mmbSscrpPlanInfo.MmbSscrpStCd
	mmbSscrpPlanChgHist.SscrpPlanNo = pCartSscrpPlanSttrMnyUpgrd.CurSscrpPlanNo
	mmbSscrpPlanChgHist.Regdt = srvrTime

	// 회원 업그레이드 구독 플랜 변경 이력 데이터 생성
	if err := tx.Create(&mmbSscrpPlanChgHist).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 구독 결제정보 1차 생성
	if err := tx.Create(&sscrpPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 카르텔 개설자 쿼리
	var cartOwnerMmbRegID string
	dbCartOwnerInfo := db.Select("mmb_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Table("mmb_ntry_cart_info mnci")
	dbCartOwnerInfo = dbCartOwnerInfo.Joins("JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Where("cmg.cart_reg_id = ? AND cart_mmb_dv_cd = ?", cartInfo.CartRegId, bcnmafiacart.CartMmbDvMaster)
	dbCartOwnerInfo = dbCartOwnerInfo.Take(&cartOwnerMmbRegID)
	if err := dbCartOwnerInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbCartOwnerInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 카르텔 회원 정산 데이터 생성
	mmbSttlStat := dbmlmafiassc.CartMmbSttlStat{
		CartRegId:      cartInfo.CartRegId,
		MmbRegId:       cartOwnerMmbRegID,
		TotPmtAmt:      sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		TotSttlPmtAmt:  0,
		SttlSchePmtAmt: 0,
		UsttlPmtAmt:    sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		Regdt:          srvrTime,
	}

	upsert := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "cart_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"tot_pmt_amt":   gorm.Expr("tot_pmt_amt + ?", sscrpPmtInfo.SttlPmtAmt.String()),
			"usttl_pmt_amt": gorm.Expr("tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt)"),
		}),
	}).Create(&mmbSttlStat)

	if err := upsert.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->tx.Clauses")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	/*********************************신용카드결제*********************************/

	var cardCate string
	switch mmbLegtPmtMetdInfo.PmtMetdDvCd {
	case bcnmafiassc.PmtMetdDvCdPrvt:
		// 개인
		cardCate = "0"
	case bcnmafiassc.PmtMetdDvCdCorp:
		// 법인
		cardCate = "1"
	}

	// 빌키결제 요청
	payInfo := utility.BillKeyPayReq{
		BillingToken: mmbLegtPmtMetdInfo.PmtTkn,
		BuyerTel:     pMmbInfo.CphoneNo,
		CardCate:     cardCate,
		GoodsName:    sscrpPlanInfo.SscrpPlanNm,
		Installment:  "0",
		InterestFree: "",
		Payload:      sscrpPlanInfo.SscrpPlanRegId,
		ProductType:  1,
		TaxFlag:      "00",
		TestPay:      bmlcommon.GetConfig().PgTestYn,
		TotalAmount:  withVatPrice.String(),
		VatAmount:    vat.String(),
	}
	err, payRes := utility.BillKeyApiRequest(loginRes.Content.AccessToken, "billkeypay", payInfo)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->BillKeyApiRequest")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	if !utility.ResValidator(&payRes).ResValid() {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->BillKeyApiRequest response err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanSttrMnyUpgrdReqInfo-->payInfo", "approvalNumber", *payRes.Content.ApprovalNumber, "transeq", *payRes.Content.Transeq)

	// 망취소
	var isCompl bool
	defer func() {
		if !isCompl {
			tx.Rollback()
			if ok, payCancelRes := VoidTransaction(loginRes.Content.AccessToken, pMmbInfo, withVatPrice, payRes); ok {
				canclDt, _ := utility.GetSrvrTime(db)

				sscrpPmtInfo.PmtStCd = bcnmafiassc.PmtStCdPayFailed // 결제실패
				sscrpPmtInfo.PmtCancldt = sql.NullTime{Valid: true, Time: canclDt}
				sscrpPmtInfo.LegtCanTrsnNo = *payCancelRes.Content.TranSeq

				if err := db.Table("sscrp_pmt_info").Where("sscrp_pmt_reg_id = ?", sscrpPmtRegID).Updates(&sscrpPmtInfo).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->Cancel Trsc Create", "sscrpPmtRegID", sscrpPmtRegID)
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
				}
			}
		}
	}()

	sscrpPmtInfo.PmtStCd = bcnmafiassc.PmtStCdPayed // 결제완료
	sscrpPmtInfo.LegtPmtApvNo = *payRes.Content.ApprovalNumber
	sscrpPmtInfo.LegtTrsnNo = *payRes.Content.Transeq
	sscrpPmtInfo.PgTrscNo = *payRes.Content.ID
	sscrpPmtInfo.PgOrdrNo = *payRes.Content.OrderNo

	if err := tx.Table("sscrp_pmt_info").Where("sscrp_pmt_reg_id = ?", sscrpPmtRegID).Updates(&sscrpPmtInfo).Error; err != nil {
		isCompl = false
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->Updates", "sscrpPmtRegID", sscrpPmtRegID)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}
	if mmbCartBrdMkmksInfo != nil {
		// 구독 게시판을 즐겨찾기로 등록
		if err := tx.Create(&mmbCartBrdMkmksInfo).Error; err != nil {
			isCompl = false
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->dbPrevMmbSscrpInfo.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
		}
	}

	// 구독 결제 할인 정보 데이터 생성
	if err := tx.Create(&sscrpPmtDcInfo).Error; err != nil {
		isCompl = false
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->tx.create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	// 구독 플랜 결제 계산 정보들 생성
	if err := tx.Create(&sscrpPlanPmtCalcs).Error; err != nil {
		isCompl = false
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->sscrpPlanPmtCalcs.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	if err := tx.Commit().Error; err != nil {
		isCompl = false
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSttrMnyUpgrdReqInfo-->tx.Commit", "sscrpPmtRegID", sscrpPmtRegID)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanSttrMnyUpgrdReply{}
	}

	isCompl = true

	ret.CartNo = cartInfo.CartNo
	ret.CurSscrpPlanNo = sscrpPlanInfo.SscrpPlanNo
	ret.PmtMetdNm = pmtMetdBascInfo.PmtMetdNm
	ret.SscrpEnddt = enddt.Format("2006-01-02")
	ret.SscrpPlanDestn = sscrpPlanInfo.SscrpPlanDestn
	ret.SscrpPlanNm = sscrpPlanInfo.SscrpPlanNm
	ret.SscrpStrdt = srvrTime.Format("2006-01-02")
	ret.TotVatPrice = withVatPrice.BigInt().Int64()

	return true, "", "", ret
}

// CartSscrpPlanCoinTknUpgrdReqInfo : 카르텔 구독 플랜 코인 토큰 업그레이드
// @Summary : 카르텔 구독 플랜을 코인 토큰으로 업그레이드한다
// @Description :
func CartSscrpPlanCoinTknUpgrdReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanCoinTknUpgrd *bmlmafiassc.CartSscrpPlanCoinTknUpgrd) (bool, string, string, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply) {
	var ret bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply

	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartSscrpPlanCoinTknUpgrd.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800007)
		return false, bcnmafiacommon.E001800007, bcnmafiacommon.E001800007Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 카르텔 번호 검증
	var cartInfo dbmlmafiacart.Cart
	dbCartInfo := db.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ? AND cart_st_cd = ?", pCartSscrpPlanCoinTknUpgrd.CartNo, bcnmafiacart.CartUsing)
	dbCartInfo = dbCartInfo.Take(&cartInfo)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbCartInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 업그레이드하려고 하는 플랜의 정보 확인
	var sscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbSscrpPlanInfo := db.Select(`
        sp.sscrp_plan_reg_id,
        sp.cart_reg_id,
        sp.sscrp_plan_no,
        sp.sscrp_plan_nm,
        sp.sscrp_plan_destn,
        sp.sscrp_plan_lvl,
        sp.sscrp_plan_st_cd,
        sp.sscrp_mms_cnt,
        sp.sscrp_amt
    `)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanCoinTknUpgrd.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ? AND sscrp_plan_no = ?", pCartSscrpPlanCoinTknUpgrd.CartNo, pCartSscrpPlanCoinTknUpgrd.UpgrdSscrpPlanNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&sscrpPlanInfo)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbSscrpPlanInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 현재 구독중인 플랜 가격 쿼리
	var curSscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbCurPlanInfo := db.Select("sp.sscrp_plan_reg_id, sp.sscrp_amt")
	dbCurPlanInfo = dbCurPlanInfo.Table("sscrp_plan sp")
	dbCurPlanInfo = dbCurPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanCoinTknUpgrd.CartNo)
	dbCurPlanInfo = dbCurPlanInfo.Where("cart_no = ? AND sp.sscrp_plan_no = ?", pCartSscrpPlanCoinTknUpgrd.CartNo, pCartSscrpPlanCoinTknUpgrd.CurSscrpPlanNo)
	dbCurPlanInfo = dbCurPlanInfo.Take(&curSscrpPlanInfo)
	if err := dbCurPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbCurPlanInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 현재 구독중인 플랜의 남은 기간
	var curMmbSscrpPlanInfo dbmlmafiassc.MmbSscrpPlan
	dbSscrpEnddtInfo := db.Select("strdt, enddt")
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Table("mmb_sscrp_plan")
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Where("mmb_reg_id = ? AND mmb_sscrp_st_cd = ? AND DATE(enddt) >= CURDATE() AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, bcnmafiassc.MmbSscrpStCdSscrp, curSscrpPlanInfo.SscrpPlanRegId)
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Take(&curMmbSscrpPlanInfo)
	if err := dbSscrpEnddtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbSscrpEnddtInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 업그레이드 플랜 이미지 쿼리
	dbSscrpPlanImgInfo := db.Select("img_logic_path")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Table("sscrp_plan_img")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Limit(1).Find(&ret.SscrpPlanImgUrl)
	if err := dbSscrpPlanImgInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbSscrpPlanImgInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdBascInfo dbmlmafiassc.SscrpPlanPmtMetdBascInfo
	dbPmtMetdBascInfo := db.Select(`
        sppmbi.sscrp_plan_pmt_metd_basc_reg_id,
        sppmbi.pmt_metd_nm,
        sppmbi.sscrp_plan_pmt_metd_no,
        sppmbi.pmt_typ_cd,
        sppmbi.blkchn_dv_cd,
        sppmbi.coin_tkn_cd,
        sppmbi.sscrp_plan_pmt_metd_st_cd
    `)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Table("sscrp_plan_pmt_metd_basc_info sppmbi")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan_pmt_metd_settp_info sppmsi ON sppmsi.sscrp_plan_pmt_metd_basc_reg_id = sppmbi.sscrp_plan_pmt_metd_basc_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Where("sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_st_cd = ? AND sppmbi.sscrp_plan_pmt_metd_no = ? AND sppmbi.blkchn_dv_cd = ? AND sppmbi.coin_tkn_cd = ?", pCartSscrpPlanCoinTknUpgrd.UpgrdSscrpPlanNo, bcnmafiassc.SscrpPlanPmtMetdStCdUse, pCartSscrpPlanCoinTknUpgrd.SscrpPlanPmtMetdNo, pCartSscrpPlanCoinTknUpgrd.BlkchnDvCd, pCartSscrpPlanCoinTknUpgrd.CoinTknCd)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Take(&pmtMetdBascInfo)
	if err := dbPmtMetdBascInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbPmtMetdBascInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdSettpInfo dbmlmafiassc.SscrpPlanPmtMetdSettpInfo
	dbPmtMetdSettpInfo := db.Table("sscrp_plan_pmt_metd_settp_info")
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_pmt_metd_basc_reg_id = ?", pmtMetdBascInfo.SscrpPlanPmtMetdBascRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("cart_reg_id = ?", cartInfo.CartRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Take(&pmtMetdSettpInfo)
	if err := dbPmtMetdSettpInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbPmtMetdSettpInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 가격 계산
	coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(pCartSscrpPlanCoinTknUpgrd.CoinTknCd, bcnmafiassc.LegtPmtDvCdKRW)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->GetCoinLegtPriceRatio")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknUpgrdReqInfo-->coinBasePrice", "1달러당 코인 갯수", coinBasePrice.String())

	planPrice, err := decimal.NewFromString(pCartSscrpPlanCoinTknUpgrd.CoinTknQnt)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->NewFromString")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknUpgrdReqInfo-->planPrice", planPrice.String())

	// 할인 미적용, VAT이 포함되지 않은 총 가격 비교
	if sscrpPlanInfo.SscrpAmt != pCartSscrpPlanCoinTknUpgrd.SscrpPlanPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->compare sscrp plan price")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006)
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	/* 법정화폐관련 업그레이드 플랜 가격 검증*/
	upgrdPlanPrice := pCartSscrpPlanCoinTknUpgrd.UpgrdSscrpPlanPrice
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknUpgrdReqInfo-->planPrice", upgrdPlanPrice)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 남은 일수 계산
	days := int64(curMmbSscrpPlanInfo.Enddt.Sub(srvrTime).Hours()/24) + 1

	// 할인금액 = (구독중인 플랜 가격 / 30) * 남은 일수
	discountAmt := (curSscrpPlanInfo.SscrpAmt / 31) * days

	srvrUpgrdPlanPrice := roundTo100(pCartSscrpPlanCoinTknUpgrd.SscrpPlanPrice - discountAmt)
	if upgrdPlanPrice != srvrUpgrdPlanPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->compare price", "client", upgrdPlanPrice, "server", srvrUpgrdPlanPrice)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	legtVat := decimal.NewFromInt(srvrUpgrdPlanPrice).Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknUpgrdReqInfo-->legtVat", "legtVat", legtVat.String())

	legtWithVat := decimal.NewFromInt(srvrUpgrdPlanPrice).Add(legtVat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknUpgrdReqInfo-->legtVat", "legtWithVat", legtWithVat.String())

	if legtWithVat.BigInt().Int64() != pCartSscrpPlanCoinTknUpgrd.TotVatPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->compare totVatPrice", "client", pCartSscrpPlanCoinTknUpgrd.TotVatPrice, "server", legtWithVat.BigInt().Int64())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}
	/*************************************************************************************************/

	srvrPlanPrice := coinBasePrice.Mul(decimal.NewFromInt(srvrUpgrdPlanPrice))

	// MAF는 소수점 8자리까지만 사용하기 때문에 별도 처리
	if pCartSscrpPlanCoinTknUpgrd.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
		srvrPlanPrice = srvrPlanPrice.RoundCeil(8)
	}

	// VAT
	vat := srvrPlanPrice.Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))

	if pCartSscrpPlanCoinTknUpgrd.CoinTknCd == bcnmafiacommon.CoinTknKlayMafi {
		vat = vat.RoundCeil(8)
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknUpgrdReqInfo-->vat", "VAT", vat.String())

	// VAT포함 총 가격
	withVatPrice := srvrPlanPrice.Add(vat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknUpgrdReqInfo-->withVatPrice", "VAT포함 총 가격", withVatPrice.String())

	// 서버에서 계산한 코인토큰 개수과 요청으로 들어온 개수 비교
	if planPrice.Cmp(withVatPrice) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->compare price", "client", planPrice.String(), "server", srvrPlanPrice.String())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 회원 지갑 가져옴
	var wltInfo dbmlmafiawlt.MmbWlt
	dbMmbWltInfo := db.Select(`
        mmb_reg_id,
        wlt_addr,
        blkchn_dv_cd,
        coin_tkn_cd,
        wlt_nm,
        wlt_st_cd,
        prvkey_file_path,
        wlt_psw,
        hold_coin_qnt,
        biz_wlt_reg_id,
        wlt_reg_seq
    `)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND wlt_st_cd = ?", pMmbInfo.MmbRegId, pCartSscrpPlanCoinTknUpgrd.CoinTknCd, bcnmafiacommon.WltStatusUse)
	dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanCoinTknUpgrdReqInfo-->holdCoinQnt", "회원 보유 코인", wltInfo.HoldCoinQnt.String())

	// 플랜 업그레이드에 필요한 코인토큰 개수보다 보유량이 적을 때
	if withVatPrice.Cmp(wltInfo.HoldCoinQnt) > 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->balance Cmp")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800011, "보유: "+wltInfo.HoldCoinQnt.String()+", 총 가격: "+srvrPlanPrice.String())
		return false, bcnmafiacommon.E001800011, bcnmafiacommon.E001800011Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// srvrTime, _ := utility.GetSrvrTime(db)
	enddt := srvrTime.AddDate(0, 0, 30)

	// 구매자 회원 지갑 이력 생성
	mmbWltHist := dbmlmafiawlt.MmbWltHist{
		LogCredt:       srvrTime,
		MmbRegId:       pMmbInfo.MmbRegId,
		WltRegSeq:      wltInfo.WltRegSeq,
		BlkchnDvCd:     wltInfo.BlkchnDvCd,
		CoinTknCd:      wltInfo.CoinTknCd,
		WltNm:          wltInfo.WltNm,
		WltStCd:        wltInfo.WltStCd,
		PrvkeyFilePath: wltInfo.PrvkeyFilePath,
		WltAddr:        wltInfo.WltAddr,
		WltPsw:         wltInfo.WltPsw,
		HoldCoinQnt:    wltInfo.HoldCoinQnt,
		BizWltRegId:    wltInfo.BizWltRegId,
		WltHistDvCd:    bcnmafiawlt.WltHistDvCdPlanSscrp, // 플랜 구독
		Regdt:          srvrTime,
		Regr:           "",
	}

	if err := db.Create(&mmbWltHist).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->db.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	var regSeq int64
	dbSeqInfo := db.Clauses(dbresolver.Write).Raw("SELECT fn_get_sscrp_pmt_dc_seq()").Scan(&regSeq)
	if err := dbSeqInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->regSeq")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 구독 게시판 찾음
	var cartBrdRegIDs []string
	dbCartBrdInfo := db.Select("cart_brd_reg_id")
	dbCartBrdInfo = dbCartBrdInfo.Table("cart_brd")
	dbCartBrdInfo = dbCartBrdInfo.Where("cart_reg_id = ? AND brd_typ_cd = ? AND brd_st_cd NOT IN (?, ?) AND rlse_yn = 'Y'", cartInfo.CartRegId, bcnmafiacart.CartBrdTypeSscrp, bcnmafiacart.CartBrdReg, bcnmafiacart.CartBrdDeleted)
	dbCartBrdInfo = dbCartBrdInfo.Scan(&cartBrdRegIDs)
	if err := dbCartBrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbCartBrdInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 구독게시판 즐겨찾기
	var mmbCartBrdMkmksInfo []dbmlmafiacart.MmbCartBrdBkmk
	for _, cartBrdRegID := range cartBrdRegIDs {
		// 해당 구독 게시판에 본 플랜과 관련된 게시물이 있는지 확인
		var isExistsPost bool
		dbPostSscrpPlanInfo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM post_sscrp_plan psp
				JOIN cart_post cp ON cp.cart_post_reg_id = psp.cart_post_reg_id
				WHERE psp.sscrp_plan_reg_id = ? AND cart_brd_reg_id = ?
			)
		`, sscrpPlanInfo.SscrpPlanRegId, cartBrdRegID).Take(&isExistsPost)
		if err := dbPostSscrpPlanInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbPostSscrpPlanInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
		}

		if isExistsPost {
			// 이미 북마크 되어있는지 확인
			var isExistsBkmk bool
			dbIsExistsBkmk := db.Raw(`
				SELECT EXISTS(
					SELECT 1
					FROM mmb_cart_brd_bkmk
					WHERE mmb_reg_id = ? AND cart_brd_reg_id = ?
				)
			`, pMmbInfo.MmbRegId, cartBrdRegID)
			dbIsExistsBkmk = dbIsExistsBkmk.Take(&isExistsBkmk)
			if err := dbIsExistsBkmk.Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbIsExistsBkmk.Take")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
				return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
			}

			if !isExistsBkmk {
				mmbCartBrdMkmksInfo = append(mmbCartBrdMkmksInfo, dbmlmafiacart.MmbCartBrdBkmk{
					MmbRegId:     pMmbInfo.MmbRegId,
					CartBrdRegId: cartBrdRegID,
					Regdt:        srvrTime,
					Regr:         pMmbInfo.MmbRegId,
				})
			}
		}
	}

	var pmtCalcRegSeqs []int64
	for i := 0; i < 2; i++ {
		var pmtCalcRegSeq int64
		dbPmtCalcSeqInfo := db.Clauses(dbresolver.Write).Raw("SELECT fn_get_sscrp_plan_pmt_calc_seq()").Take(&pmtCalcRegSeq)
		if err := dbPmtCalcSeqInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->pmtCalcRegSeq")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
		}

		pmtCalcRegSeqs = append(pmtCalcRegSeqs, pmtCalcRegSeq)
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회원 구독 플랜 데이터
	mmbSscrpPlanInfo := dbmlmafiassc.MmbSscrpPlan{
		MmbRegId:       pMmbInfo.MmbRegId,
		SscrpPlanRegId: sscrpPlanInfo.SscrpPlanRegId,
		MmbSscrpStCd:   bcnmafiassc.MmbSscrpStCdSscrp,
		Strdt:          srvrTime,
		Enddt:          enddt,
		SscrpPlanChgCd: bcnmafiassc.SscrpPlanChgCdPlanUpgrd,
		Regdt:          srvrTime,
	}

	// 구독 결제 정보
	sscrpPmtRegID := utility.MakeBizID("SP", 4)
	sscrpPmtInfo := dbmlmafiassc.SscrpPmtInfo{
		SscrpPmtRegId:         sscrpPmtRegID,
		MmbRegId:              pMmbInfo.MmbRegId,
		SscrpPlanChgCd:        bcnmafiassc.SscrpPlanChgCdPlanUpgrd,
		SscrpPlanRegId:        sscrpPlanInfo.SscrpPlanRegId,
		SscrpPlanNm:           sscrpPlanInfo.SscrpPlanNm,
		SscrpPlanLvl:          sscrpPlanInfo.SscrpPlanLvl,
		SscrpMmsCnt:           1,
		SscrpAmt:              sscrpPlanInfo.SscrpAmt,
		SscrpStrdt:            srvrTime,
		SscrpEnddt:            enddt,
		PmtTypCd:              pmtMetdBascInfo.PmtTypCd,
		PmtNo:                 utility.MakeBizNumber("PM", 18),
		Pmtdt:                 srvrTime,
		PmtStCd:               bcnmafiassc.PmtStCdPayed,
		SscrpPlanPmtMetdRegId: pmtMetdSettpInfo.SscrpPlanPmtMetdRegId,
		BlkchnDvCd:            pCartSscrpPlanCoinTknUpgrd.BlkchnDvCd,
		CoinTknCd:             pCartSscrpPlanCoinTknUpgrd.CoinTknCd,
		CoinQnt:               withVatPrice,
		PmtMetdRegId:          "",
		ItlmMmsCnt:            0,
		SllCoinMrkpAmt:        decimal.Zero,
		SllPmtAmt:             decimal.Zero,
		SllKy:                 "",
		SllStCd:               "",
		PintUseRegId:          "",
		PmtPint:               0,
		PmtAmt:                sscrpPlanInfo.SscrpAmt,
		TotDcAmt:              discountAmt,
		DcApclPmtAmt:          srvrUpgrdPlanPrice,
		DcApclPmtAmtAdtx:      legtVat.BigInt().Int64(),
		LstPmtAmt:             legtWithVat.BigInt().Int64(),
		SttlPmtAmt:            legtWithVat,
	}

	// 구독 결제 할인 정보
	sscrpPmtDcInfo := dbmlmafiassc.SscrpPmtDc{
		SscrpPmtRegId: sscrpPmtRegID,
		RegSeq:        regSeq,
		DcDvCd:        bcnmafiassc.DcDvCdDailyDeducationDc, // 일할차감할인
		DcMthdCd:      bcnmafiassc.DcMthdCdFlatDc,          // 정액
		DcTgtAmt:      sscrpPlanInfo.SscrpAmt,
		CotrtDcrt:     decimal.Zero,
		CotrtDcAmt:    0,
		FltrtDcAmt:    discountAmt,
		Regdt:         srvrTime,
	}

	sscrpPlanPmtCalcs := []dbmlmafiassc.SscrpPlanPmtCalc{
		{
			SscrpPmtRegId:   sscrpPmtRegID,
			RegSeq:          pmtCalcRegSeqs[0],
			SscrpPlanRegId:  curSscrpPlanInfo.SscrpPlanRegId,
			SscrpAmt:        curSscrpPlanInfo.SscrpAmt,
			SscrpdtCnt:      31,
			OpdycAmt:        decimal.NewFromInt(curSscrpPlanInfo.SscrpAmt).Div(decimal.NewFromInt(31)),
			RematSscrpdtCnt: days,
			RematSscrpAmt:   discountAmt,
			SscrpPmtAmt:     0,
			Regdt:           srvrTime,
			Regr:            "", // 등록자
		},
		{
			SscrpPmtRegId:   sscrpPmtRegID,
			RegSeq:          pmtCalcRegSeqs[1],
			SscrpPlanRegId:  sscrpPlanInfo.SscrpPlanRegId,
			SscrpAmt:        sscrpPlanInfo.SscrpAmt,
			SscrpdtCnt:      31,
			OpdycAmt:        decimal.NewFromInt(sscrpPlanInfo.SscrpAmt).Div(decimal.NewFromInt(31)),
			RematSscrpdtCnt: 30,
			RematSscrpAmt:   0,
			SscrpPmtAmt:     legtWithVat.BigInt().Int64(),
			Regdt:           srvrTime,
			Regr:            "", // 등록자
		},
	}

	var trmsStCd string
	switch pCartSscrpPlanCoinTknUpgrd.CoinTknCd {
	case bcnmafiacommon.CoinTknKlay, bcnmafiacommon.CoinTknEth, bcnmafiacommon.CoinTknMatic:
		trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
	case bcnmafiacommon.CoinTknKlayMafi, bcnmafiacommon.CoinTknEthReap:
		trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
	}

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:     utility.MakeBizID("T", 5),
		BlkchnDvCd:    wltInfo.BlkchnDvCd,
		CoinTknCd:     pCartSscrpPlanCoinTknUpgrd.CoinTknCd,
		WltTrscDvCd:   bcnmafiawlt.WltTrscDvCdBuy,
		TrmsDvCd:      trmsStCd,
		TrmsStCd:      bcnmafiacommon.TxStatusS,
		WdrwMmbRegId:  pMmbInfo.MmbRegId,
		WdrwWltAddr:   wltInfo.WltAddr,
		RcvMmbRegId:   "",
		RcvWltAddr:    "",
		SmctrtAddr:    "",
		TrmsCoin:      withVatPrice,
		TrmsCoinComm:  decimal.Zero, // 테이블 거래는 수수료 0
		TrsnId:        "",
		MmbRegId:      pMmbInfo.MmbRegId,
		WltTrscNo:     utility.MakeBizNumber("W", 19),
		WltRegSeq:     wltInfo.WltRegSeq,
		InoutDvCd:     bcnmafiawlt.InoutDvCdIn,
		TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
		Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
		PlfrmTrmsComm: decimal.Zero,
	}

	// 회원 현재 구독 데이터 업데이트(구독 종료상태로)
	if err := tx.Table("mmb_sscrp_plan").Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, curSscrpPlanInfo.SscrpPlanRegId).Updates(map[string]interface{}{
		"mmb_sscrp_st_cd": bcnmafiassc.MmbSscrpStCdNotSscrp,
		"moddt":           srvrTime,
	}).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->tx.Updates")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 회원 업그레이드 구독 데이터 생성 혹은 업데이트
	mmbSscrpPlanInfoUpsert := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mmb_reg_id"}, {Name: "sscrp_plan_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"mmb_sscrp_st_cd": bcnmafiassc.MmbSscrpStCdSscrp,
			"strdt":           srvrTime,
			"enddt":           enddt,
			"moddt":           srvrTime,
		}),
	}).Create(&mmbSscrpPlanInfo)
	if err := mmbSscrpPlanInfoUpsert.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->tx.Clauses")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 이전 구독했던 플랜의 결제 정보를 기반으로 스냅샷
	var mmbSscrpPlanChgHist dbmlmafiassc.MmbSscrpPlanChgHist
	dbPrevSscrpAmt := db.Select(`
		mmb_reg_id,
		sscrp_plan_reg_id,
		sscrp_strdt,
		sscrp_enddt,
		sscrp_plan_chg_cd,
		sscrp_plan_nm,
		sscrp_plan_lvl,
		sscrp_mms_cnt,
		sscrp_amt
	`)
	dbPrevSscrpAmt = dbPrevSscrpAmt.Table("sscrp_pmt_info")
	dbPrevSscrpAmt = dbPrevSscrpAmt.Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, curSscrpPlanInfo.SscrpPlanRegId)
	dbPrevSscrpAmt = dbPrevSscrpAmt.Order("pmtdt DESC")
	dbPrevSscrpAmt = dbPrevSscrpAmt.Take(&mmbSscrpPlanChgHist)
	if err := dbPrevSscrpAmt.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbPrevSscrpAmt.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 회원 구독 플랜 변경 이력
	mmbSscrpPlanChgHist.Chgdt = srvrTime
	mmbSscrpPlanChgHist.MmbSscrpStCd = mmbSscrpPlanInfo.MmbSscrpStCd
	mmbSscrpPlanChgHist.SscrpPlanNo = pCartSscrpPlanCoinTknUpgrd.CurSscrpPlanNo
	mmbSscrpPlanChgHist.Regdt = srvrTime

	// 회원 업그레이드 구독 플랜 변경 이력 데이터 생성
	if err := tx.Create(&mmbSscrpPlanChgHist).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 회원 지갑 거래 정보 생성
	sscrpPmtInfo.WltPmtTrscRegId = wltTrscInfo.TrscRegId
	if err := tx.Create(&wltTrscInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 회원 보유 코인 토큰 업데이트
	dbMmbWltUpdate := tx.Exec(`
		UPDATE mmb_wlt
		SET hold_coin_qnt = hold_coin_qnt - ?
		WHERE mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ? AND hold_coin_qnt - ? >= 0
	`, srvrPlanPrice, pMmbInfo.MmbRegId, pCartSscrpPlanCoinTknUpgrd.BlkchnDvCd, pCartSscrpPlanCoinTknUpgrd.CoinTknCd, withVatPrice)
	if err := dbMmbWltUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->tx.Exec")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800011)
		return false, bcnmafiacommon.E001800011, bcnmafiacommon.E001800011Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	if dbMmbWltUpdate.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->tx.Exec result 0")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800011)
		return false, bcnmafiacommon.E001800011, bcnmafiacommon.E001800011Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 구독 결제정보 생성
	if err := tx.Create(&sscrpPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 카르텔 개설자 쿼리
	var cartOwnerMmbRegID string
	dbCartOwnerInfo := db.Select("mmb_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Table("mmb_ntry_cart_info mnci")
	dbCartOwnerInfo = dbCartOwnerInfo.Joins("JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Where("cmg.cart_reg_id = ? AND cart_mmb_dv_cd = ?", cartInfo.CartRegId, bcnmafiacart.CartMmbDvMaster)
	dbCartOwnerInfo = dbCartOwnerInfo.Take(&cartOwnerMmbRegID)
	if err := dbCartOwnerInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbCartOwnerInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 카르텔 회원 정산 데이터 생성
	mmbSttlStat := dbmlmafiassc.CartMmbSttlStat{
		CartRegId:      cartInfo.CartRegId,
		MmbRegId:       cartOwnerMmbRegID,
		TotPmtAmt:      sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		TotSttlPmtAmt:  0,
		SttlSchePmtAmt: 0,
		UsttlPmtAmt:    sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		Regdt:          srvrTime,
	}

	upsert := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "cart_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"tot_pmt_amt":   gorm.Expr("tot_pmt_amt + ?", sscrpPmtInfo.SttlPmtAmt.String()),
			"usttl_pmt_amt": gorm.Expr("tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt)"),
		}),
	}).Create(&mmbSttlStat)

	if err := upsert.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->tx.Clauses")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	if mmbCartBrdMkmksInfo != nil {
		// 구독 게시판을 즐겨찾기로 등록
		if err := tx.Create(&mmbCartBrdMkmksInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->dbPrevMmbSscrpInfo.Find")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
		}
	}

	// 구독 결제 할인 정보 데이터 생성
	if err := tx.Create(&sscrpPmtDcInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->tx.create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	// 구독 플랜 결제 계산 정보들 생성
	if err := tx.Create(&sscrpPlanPmtCalcs).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->sscrpPlanPmtCalcs.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	if err := tx.Commit().Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanCoinTknUpgrdReqInfo-->tx.Commit", "sscrpPmtRegID", sscrpPmtRegID)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanCoinTknUpgrdReply{}
	}

	ret.CartNo = cartInfo.CartNo
	ret.CurSscrpPlanNo = sscrpPlanInfo.SscrpPlanNo
	ret.PmtMetdNm = pmtMetdBascInfo.PmtMetdNm
	ret.SscrpEnddt = enddt.Format("2006-01-02")
	ret.SscrpPlanDestn = sscrpPlanInfo.SscrpPlanDestn
	ret.SscrpPlanNm = sscrpPlanInfo.SscrpPlanNm
	ret.SscrpStrdt = srvrTime.Format("2006-01-02")
	ret.CoinTknQnt = withVatPrice.String()

	return true, "", "", ret
}

// CartSscrpPlanPintUpgrdReqInfo : 카르텔 구독 플랜 포인트 업그레이드
// @Summary : 카르텔 구독 플랜을 포인트로 업그레이드한다
// @Description :
func CartSscrpPlanPintUpgrdReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartSscrpPlanPintUpgrd *bmlmafiassc.CartSscrpPlanPintUpgrd) (bool, string, string, bmlmafiassc.CartSscrpPlanPintUpgrdReply) {
	var ret bmlmafiassc.CartSscrpPlanPintUpgrdReply

	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartSscrpPlanPintUpgrd.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800007)
		return false, bcnmafiacommon.E001800007, bcnmafiacommon.E001800007Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 카르텔 번호 검증
	var cartInfo dbmlmafiacart.Cart
	dbCartInfo := db.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ? AND cart_st_cd = ?", pCartSscrpPlanPintUpgrd.CartNo, bcnmafiacart.CartUsing)
	dbCartInfo = dbCartInfo.Take(&cartInfo)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbCartInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 업그레이드하려고 하는 플랜의 정보 확인
	var sscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_reg_id,
		sp.cart_reg_id,
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_destn,
		sp.sscrp_plan_lvl,
		sp.sscrp_plan_st_cd,
		sp.sscrp_mms_cnt,
		sp.sscrp_amt
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanPintUpgrd.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ? AND sscrp_plan_no = ?", pCartSscrpPlanPintUpgrd.CartNo, pCartSscrpPlanPintUpgrd.UpgrdSscrpPlanNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&sscrpPlanInfo)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbSscrpPlanInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 현재 구독중인 플랜 가격 쿼리
	var curSscrpPlanInfo dbmlmafiassc.SscrpPlan
	dbCurPlanInfo := db.Select("sp.sscrp_plan_reg_id, sp.sscrp_amt")
	dbCurPlanInfo = dbCurPlanInfo.Table("sscrp_plan sp")
	dbCurPlanInfo = dbCurPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pCartSscrpPlanPintUpgrd.CartNo)
	dbCurPlanInfo = dbCurPlanInfo.Where("cart_no = ? AND sp.sscrp_plan_no = ?", pCartSscrpPlanPintUpgrd.CartNo, pCartSscrpPlanPintUpgrd.CurSscrpPlanNo)
	dbCurPlanInfo = dbCurPlanInfo.Take(&curSscrpPlanInfo)
	if err := dbCurPlanInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbCurPlanInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 현재 구독중인 플랜의 남은 기간
	var curMmbSscrpPlanInfo dbmlmafiassc.MmbSscrpPlan
	dbSscrpEnddtInfo := db.Select("strdt, enddt")
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Table("mmb_sscrp_plan")
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Where("mmb_reg_id = ? AND mmb_sscrp_st_cd = ? AND DATE(enddt) >= CURDATE() AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, bcnmafiassc.MmbSscrpStCdSscrp, curSscrpPlanInfo.SscrpPlanRegId)
	dbSscrpEnddtInfo = dbSscrpEnddtInfo.Take(&curMmbSscrpPlanInfo)
	if err := dbSscrpEnddtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbSscrpEnddtInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 구독 플랜 이미지 쿼리
	dbSscrpPlanImgInfo := db.Select("img_logic_path")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Table("sscrp_plan_img")
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbSscrpPlanImgInfo = dbSscrpPlanImgInfo.Limit(1).Find(&ret.SscrpPlanImgUrl)
	if err := dbSscrpPlanImgInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbSscrpPlanImgInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdBascInfo dbmlmafiassc.SscrpPlanPmtMetdBascInfo
	dbPmtMetdBascInfo := db.Select(`
		sppmbi.sscrp_plan_pmt_metd_basc_reg_id,
		sppmbi.pmt_metd_nm,
		sppmbi.sscrp_plan_pmt_metd_no,
		sppmbi.pmt_typ_cd,
		sppmbi.blkchn_dv_cd,
		sppmbi.coin_tkn_cd,
		sppmbi.sscrp_plan_pmt_metd_st_cd
	`)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Table("sscrp_plan_pmt_metd_basc_info sppmbi")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan_pmt_metd_settp_info sppmsi ON sppmsi.sscrp_plan_pmt_metd_basc_reg_id = sppmbi.sscrp_plan_pmt_metd_basc_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Joins("JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = sppmsi.sscrp_plan_reg_id")
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Where("sp.sscrp_plan_no = ? AND sppmbi.sscrp_plan_pmt_metd_st_cd = ? AND sppmbi.sscrp_plan_pmt_metd_no = ? AND sppmbi.pmt_typ_cd = ?", pCartSscrpPlanPintUpgrd.UpgrdSscrpPlanNo, bcnmafiassc.SscrpPlanPmtMetdStCdUse, pCartSscrpPlanPintUpgrd.SscrpPlanPmtMetdNo, bcnmafiassc.PmtTypCdPint)
	dbPmtMetdBascInfo = dbPmtMetdBascInfo.Take(&pmtMetdBascInfo)
	if err := dbPmtMetdBascInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbPmtMetdBascInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 결제 수단 정보 검증
	var pmtMetdSettpInfo dbmlmafiassc.SscrpPlanPmtMetdSettpInfo
	dbPmtMetdSettpInfo := db.Table("sscrp_plan_pmt_metd_settp_info")
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_pmt_metd_basc_reg_id = ?", pmtMetdBascInfo.SscrpPlanPmtMetdBascRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("cart_reg_id = ?", cartInfo.CartRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Where("sscrp_plan_reg_id = ?", sscrpPlanInfo.SscrpPlanRegId)
	dbPmtMetdSettpInfo = dbPmtMetdSettpInfo.Take(&pmtMetdSettpInfo)
	if err := dbPmtMetdSettpInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbPmtMetdSettpInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 서버의 플랜 가격과 요청으로 들어온 플랜 가격 비교
	if sscrpPlanInfo.SscrpAmt != pCartSscrpPlanPintUpgrd.SscrpPlanPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->compare sscrp plan price")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 포인트 정보 쿼리
	var pintInfo dbmlmafiapint.Pint
	dbPintInfo := db.Table("pint")
	dbPintInfo = dbPintInfo.Where("pint_st_cd = ? AND pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
	dbPintInfo = dbPintInfo.Take(&pintInfo)
	if err := dbPintInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbPintInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800006, err.Error())
		return false, bcnmafiacommon.E001800006, bcnmafiacommon.E001800006Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	/* 법정화폐관련 업그레이드 플랜 가격 검증 */
	srvrTime, _ := utility.GetSrvrTime(db)
	enddt := srvrTime.AddDate(0, 0, 30)

	// 남은 일수 계산
	days := int64(curMmbSscrpPlanInfo.Enddt.Sub(srvrTime).Hours()/24) + 1

	// 할인금액 = (구독중인 플랜 가격 / 30) * 남은 일수
	discountAmt := (curSscrpPlanInfo.SscrpAmt / 31) * days

	srvrUpgrdLegtPrice := roundTo100(pCartSscrpPlanPintUpgrd.SscrpPlanPrice - discountAmt)
	if pCartSscrpPlanPintUpgrd.UpgrdSscrpPlanPrice != srvrUpgrdLegtPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->compare price", "client", pCartSscrpPlanPintUpgrd.UpgrdSscrpPlanPrice, "server", srvrUpgrdLegtPrice)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	legtVat := decimal.NewFromInt(srvrUpgrdLegtPrice).Mul(decimal.NewFromInt(10)).Div(decimal.NewFromInt(100))
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanPintUpgrdReqInfo-->legtVat", "legtVat", legtVat.String())

	legtWithVat := decimal.NewFromInt(srvrUpgrdLegtPrice).Add(legtVat)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanPintUpgrdReqInfo-->legtVat", "legtWithVat", legtWithVat.String())

	if legtWithVat.BigInt().Int64() != pCartSscrpPlanPintUpgrd.TotVatPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->compare totVatPrice", "client", pCartSscrpPlanPintUpgrd.TotVatPrice, "server", legtWithVat.BigInt().Int64())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100013)
		return false, bcnmafiacommon.E001100013, bcnmafiacommon.E001100013Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}
	/*************************************************************************************************/

	withVatPrice := legtWithVat.BigInt().Int64() / pintInfo.PintCvsAmt
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartSscrpPlanPintUpgrdReqInfo-->planPrice", withVatPrice)

	if pCartSscrpPlanPintUpgrd.Pint != withVatPrice {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->compare point")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800013)
		return false, bcnmafiacommon.E001800013, bcnmafiacommon.E001800013Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	ok, errCd, errMsg, mmbHoldPintInfo := GetMmbHoldPintInfo(db, pMmbInfo, pMmbInfo.MmbRegId)
	if !ok {
		return ok, errCd, errMsg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 판매 포인트 수 보다 보유 포인트 수가 작을 때
	if withVatPrice > mmbHoldPintInfo.HoldPint {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->compare point")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800013, "보유: ", mmbHoldPintInfo.HoldPint, ", 총 가격: ", withVatPrice)
		return false, bcnmafiacommon.E001800013, bcnmafiacommon.E001800013Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	var regSeq int64
	dbSeqInfo := db.Clauses(dbresolver.Write).Raw("SELECT fn_get_sscrp_pmt_dc_seq()").Scan(&regSeq)
	if err := dbSeqInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->regSeq")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 구독 게시판 찾음
	var cartBrdRegIDs []string
	dbCartBrdInfo := db.Select("cart_brd_reg_id")
	dbCartBrdInfo = dbCartBrdInfo.Table("cart_brd")
	dbCartBrdInfo = dbCartBrdInfo.Where("cart_reg_id = ? AND brd_typ_cd = ? AND brd_st_cd NOT IN (?, ?) AND rlse_yn = 'Y'", cartInfo.CartRegId, bcnmafiacart.CartBrdTypeSscrp, bcnmafiacart.CartBrdReg, bcnmafiacart.CartBrdDeleted)
	dbCartBrdInfo = dbCartBrdInfo.Scan(&cartBrdRegIDs)
	if err := dbCartBrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbCartBrdInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 구독게시판 즐겨찾기
	var mmbCartBrdMkmksInfo []dbmlmafiacart.MmbCartBrdBkmk
	for _, cartBrdRegID := range cartBrdRegIDs {
		// 해당 구독 게시판에 본 플랜과 관련된 게시물이 있는지 확인
		var isExistsPost bool
		dbPostSscrpPlanInfo := db.Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM post_sscrp_plan psp
				JOIN cart_post cp ON cp.cart_post_reg_id = psp.cart_post_reg_id
				WHERE psp.sscrp_plan_reg_id = ? AND cart_brd_reg_id = ?
			)
		`, sscrpPlanInfo.SscrpPlanRegId, cartBrdRegID).Take(&isExistsPost)
		if err := dbPostSscrpPlanInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbPostSscrpPlanInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
		}

		if isExistsPost {
			// 이미 북마크 되어있는지 확인
			var isExistsBkmk bool
			dbIsExistsBkmk := db.Raw(`
				SELECT EXISTS(
					SELECT 1
					FROM mmb_cart_brd_bkmk
					WHERE mmb_reg_id = ? AND cart_brd_reg_id = ?
				)
			`, pMmbInfo.MmbRegId, cartBrdRegID)
			dbIsExistsBkmk = dbIsExistsBkmk.Take(&isExistsBkmk)
			if err := dbIsExistsBkmk.Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbIsExistsBkmk.Take")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
				return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
			}

			if !isExistsBkmk {
				mmbCartBrdMkmksInfo = append(mmbCartBrdMkmksInfo, dbmlmafiacart.MmbCartBrdBkmk{
					MmbRegId:     pMmbInfo.MmbRegId,
					CartBrdRegId: cartBrdRegID,
					Regdt:        srvrTime,
					Regr:         pMmbInfo.MmbRegId,
				})
			}
		}
	}

	var pmtCalcRegSeqs []int64
	for i := 0; i < 2; i++ {
		var pmtCalcRegSeq int64
		dbPmtCalcSeqInfo := db.Clauses(dbresolver.Write).Raw("SELECT fn_get_sscrp_plan_pmt_calc_seq()").Take(&pmtCalcRegSeq)
		if err := dbPmtCalcSeqInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->pmtCalcRegSeq")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
		}

		pmtCalcRegSeqs = append(pmtCalcRegSeqs, pmtCalcRegSeq)
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회원 구독 플랜 데이터
	mmbSscrpPlanInfo := dbmlmafiassc.MmbSscrpPlan{
		MmbRegId:       pMmbInfo.MmbRegId,
		SscrpPlanRegId: sscrpPlanInfo.SscrpPlanRegId,
		MmbSscrpStCd:   bcnmafiassc.MmbSscrpStCdSscrp,
		Strdt:          srvrTime,
		Enddt:          enddt,
		SscrpPlanChgCd: bcnmafiassc.SscrpPlanChgCdPlanUpgrd,
		Regdt:          srvrTime,
	}

	// 구독 결제 정보
	sscrpPmtRegID := utility.MakeBizID("SP", 4)
	sscrpPmtInfo := dbmlmafiassc.SscrpPmtInfo{
		SscrpPmtRegId:         sscrpPmtRegID,
		MmbRegId:              pMmbInfo.MmbRegId,
		SscrpPlanChgCd:        bcnmafiassc.SscrpPlanChgCdPlanUpgrd,
		SscrpPlanRegId:        sscrpPlanInfo.SscrpPlanRegId,
		SscrpPlanNm:           sscrpPlanInfo.SscrpPlanNm,
		SscrpPlanLvl:          sscrpPlanInfo.SscrpPlanLvl,
		SscrpMmsCnt:           1,
		SscrpAmt:              sscrpPlanInfo.SscrpAmt,
		SscrpStrdt:            srvrTime,
		SscrpEnddt:            enddt,
		PmtTypCd:              pmtMetdBascInfo.PmtTypCd,
		PmtNo:                 utility.MakeBizNumber("PM", 18),
		Pmtdt:                 srvrTime,
		PmtStCd:               bcnmafiassc.PmtStCdPayed,
		SscrpPlanPmtMetdRegId: pmtMetdSettpInfo.SscrpPlanPmtMetdRegId,
		BlkchnDvCd:            "",
		CoinTknCd:             "",
		CoinQnt:               decimal.Zero,
		PmtMetdRegId:          "",
		ItlmMmsCnt:            0,
		SllCoinMrkpAmt:        decimal.Zero,
		SllPmtAmt:             decimal.Zero,
		SllKy:                 "",
		SllStCd:               "",
		PintUseRegId:          "",
		PmtPint:               withVatPrice,
		PmtAmt:                sscrpPlanInfo.SscrpAmt,
		TotDcAmt:              discountAmt,
		DcApclPmtAmt:          srvrUpgrdLegtPrice,
		DcApclPmtAmtAdtx:      legtVat.BigInt().Int64(),
		LstPmtAmt:             legtWithVat.BigInt().Int64(),
		SttlPmtAmt:            legtWithVat,
	}

	// 구독 결제 할인 정보
	sscrpPmtDcInfo := dbmlmafiassc.SscrpPmtDc{
		SscrpPmtRegId: sscrpPmtRegID,
		RegSeq:        regSeq,
		DcDvCd:        bcnmafiassc.DcDvCdDailyDeducationDc, // 일할차감할인
		DcMthdCd:      bcnmafiassc.DcMthdCdFlatDc,          // 정액
		DcTgtAmt:      sscrpPlanInfo.SscrpAmt,
		CotrtDcrt:     decimal.Zero,
		CotrtDcAmt:    0,
		FltrtDcAmt:    discountAmt,
		Regdt:         srvrTime,
	}

	sscrpPlanPmtCalcs := []dbmlmafiassc.SscrpPlanPmtCalc{
		{
			SscrpPmtRegId:   sscrpPmtRegID,
			RegSeq:          pmtCalcRegSeqs[0],
			SscrpPlanRegId:  curSscrpPlanInfo.SscrpPlanRegId,
			SscrpAmt:        curSscrpPlanInfo.SscrpAmt,
			SscrpdtCnt:      31,
			OpdycAmt:        decimal.NewFromInt(curSscrpPlanInfo.SscrpAmt).Div(decimal.NewFromInt(31)),
			RematSscrpdtCnt: days,
			RematSscrpAmt:   discountAmt,
			SscrpPmtAmt:     0,
			Regdt:           srvrTime,
			Regr:            "", // 등록자
		},
		{
			SscrpPmtRegId:   sscrpPmtRegID,
			RegSeq:          pmtCalcRegSeqs[1],
			SscrpPlanRegId:  sscrpPlanInfo.SscrpPlanRegId,
			SscrpAmt:        sscrpPlanInfo.SscrpAmt,
			SscrpdtCnt:      31,
			OpdycAmt:        decimal.NewFromInt(sscrpPlanInfo.SscrpAmt).Div(decimal.NewFromInt(31)),
			RematSscrpdtCnt: 30,
			RematSscrpAmt:   0,
			SscrpPmtAmt:     legtWithVat.BigInt().Int64(),
			Regdt:           srvrTime,
			Regr:            "", // 등록자
		},
	}

	// 회원 현재 구독 데이터 업데이트(구독 종료상태로)
	if err := tx.Table("mmb_sscrp_plan").Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, curSscrpPlanInfo.SscrpPlanRegId).Updates(map[string]interface{}{
		"mmb_sscrp_st_cd": bcnmafiassc.MmbSscrpStCdNotSscrp,
		"moddt":           srvrTime,
	}).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->tx.Updates")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 회원 업그레이드 구독 데이터 생성 혹은 업데이트
	mmbSscrpPlanInfoUpsert := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mmb_reg_id"}, {Name: "sscrp_plan_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"mmb_sscrp_st_cd": bcnmafiassc.MmbSscrpStCdSscrp,
			"strdt":           srvrTime,
			"enddt":           enddt,
			"moddt":           srvrTime,
		}),
	}).Create(&mmbSscrpPlanInfo)
	if err := mmbSscrpPlanInfoUpsert.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->tx.Clauses")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 이전 구독했던 플랜의 결제 정보를 기반으로 스냅샷
	var mmbSscrpPlanChgHist dbmlmafiassc.MmbSscrpPlanChgHist
	dbPrevSscrpAmt := db.Select(`
		mmb_reg_id,
		sscrp_plan_reg_id,
		sscrp_strdt,
		sscrp_enddt,
		sscrp_plan_chg_cd,
		sscrp_plan_nm,
		sscrp_plan_lvl,
		sscrp_mms_cnt,
		sscrp_amt
	`)
	dbPrevSscrpAmt = dbPrevSscrpAmt.Table("sscrp_pmt_info")
	dbPrevSscrpAmt = dbPrevSscrpAmt.Where("mmb_reg_id = ? AND sscrp_plan_reg_id = ?", pMmbInfo.MmbRegId, curSscrpPlanInfo.SscrpPlanRegId)
	dbPrevSscrpAmt = dbPrevSscrpAmt.Order("pmtdt DESC")
	dbPrevSscrpAmt = dbPrevSscrpAmt.Take(&mmbSscrpPlanChgHist)
	if err := dbPrevSscrpAmt.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbPrevSscrpAmt.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 회원 구독 플랜 변경 이력
	mmbSscrpPlanChgHist.Chgdt = srvrTime
	mmbSscrpPlanChgHist.MmbSscrpStCd = mmbSscrpPlanInfo.MmbSscrpStCd
	mmbSscrpPlanChgHist.SscrpPlanNo = pCartSscrpPlanPintUpgrd.CurSscrpPlanNo
	mmbSscrpPlanChgHist.Regdt = srvrTime

	// 회원 업그레이드 구독 플랜 변경 이력 데이터 생성
	if err := tx.Create(&mmbSscrpPlanChgHist).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 구독 결제정보 1차 생성
	if err := tx.Create(&sscrpPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->tx.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 카르텔 개설자 쿼리
	var cartOwnerMmbRegID string
	dbCartOwnerInfo := db.Select("mmb_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Table("mmb_ntry_cart_info mnci")
	dbCartOwnerInfo = dbCartOwnerInfo.Joins("JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Where("cmg.cart_reg_id = ? AND cart_mmb_dv_cd = ?", cartInfo.CartRegId, bcnmafiacart.CartMmbDvMaster)
	dbCartOwnerInfo = dbCartOwnerInfo.Take(&cartOwnerMmbRegID)
	if err := dbCartOwnerInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbCartOwnerInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 카르텔 회원 정산 데이터 생성
	mmbSttlStat := dbmlmafiassc.CartMmbSttlStat{
		CartRegId:      cartInfo.CartRegId,
		MmbRegId:       cartOwnerMmbRegID,
		TotPmtAmt:      sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		TotSttlPmtAmt:  0,
		SttlSchePmtAmt: 0,
		UsttlPmtAmt:    sscrpPmtInfo.SttlPmtAmt.BigInt().Int64(),
		Regdt:          srvrTime,
	}

	upsert := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "cart_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"tot_pmt_amt":   gorm.Expr("tot_pmt_amt + ?", sscrpPmtInfo.SttlPmtAmt.String()),
			"usttl_pmt_amt": gorm.Expr("tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt)"),
		}),
	}).Create(&mmbSttlStat)

	if err := upsert.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->tx.Clauses")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 포인트 사용 처리
	ok, err := PintUseProcWithTx(tx, pMmbInfo, mmbHoldPintInfo.HoldPint, withVatPrice, "PT00500001", sscrpPmtInfo.SscrpPmtRegId)
	if !ok {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->PintUseProcWithTx")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	if mmbCartBrdMkmksInfo != nil {
		// 구독 게시판을 즐겨찾기로 등록
		if err := tx.Create(&mmbCartBrdMkmksInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->dbPrevMmbSscrpInfo.Find")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
			return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
		}
	}

	// 구독 결제 할인 정보 데이터 생성
	if err := tx.Create(&sscrpPmtDcInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->tx.create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	// 구독 플랜 결제 계산 정보들 생성
	if err := tx.Create(&sscrpPlanPmtCalcs).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->sscrpPlanPmtCalcs.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009)
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	if err := tx.Commit().Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanPintUpgrdReqInfo-->tx.Commit", "sscrpPmtRegID", sscrpPmtRegID)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800009, err.Error())
		return false, bcnmafiacommon.E001800009, bcnmafiacommon.E001800009Msg, bmlmafiassc.CartSscrpPlanPintUpgrdReply{}
	}

	ret.CartNo = cartInfo.CartNo
	ret.CurSscrpPlanNo = sscrpPlanInfo.SscrpPlanNo
	ret.PmtMetdNm = pmtMetdBascInfo.PmtMetdNm
	ret.SscrpEnddt = enddt.Format("2006-01-02")
	ret.SscrpPlanDestn = sscrpPlanInfo.SscrpPlanDestn
	ret.SscrpPlanNm = sscrpPlanInfo.SscrpPlanNm
	ret.SscrpStrdt = srvrTime.Format("2006-01-02")
	ret.Pint = withVatPrice

	return true, "", "", ret
}

// func getSscrpPlanInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, cartRegId string, sscrpPlanNo string) (bool, string, string, dbmlmafiassc.SscrpPlan) {
// 	// 구독하려고 하는 플랜의 정보 확인
// 	var sscrpPlanInfo dbmlmafiassc.SscrpPlan
// 	dbSscrpPlanInfo := db.Select(`
// 		sp.sscrp_plan_reg_id,
// 		sp.cart_reg_id,
// 		sp.sscrp_plan_no,
// 		sp.sscrp_plan_nm,
// 		sp.sscrp_plan_destn,
// 		sp.sscrp_plan_lvl,
// 		sp.sscrp_plan_st_cd,
// 		sp.sscrp_mms_cnt,
// 		sp.sscrp_amt
// 	`)
// 	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
// 	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN cart c ON c.cart_reg_id = sp.cart_reg_id")
// 	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_reg_id = ? AND sscrp_plan_no = ?", cartRegId, sscrpPlanNo)
// 	dbSscrpPlanInfo = dbSscrpPlanInfo.Take(&sscrpPlanInfo)
// 	if err := dbSscrpPlanInfo.Error; err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "getSscrpPlanInfo-->dbSscrpPlanInfo.Take")
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
// 		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, dbmlmafiassc.SscrpPlan{}
// 	}

// 	return true, "", "", sscrpPlanInfo
// }

// func getCartInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, cartNo string) (bool, string, string, dbmlmafiacart.Cart) {
// 	// 카르텔 번호 검증
// 	var cartInfo dbmlmafiacart.Cart
// 	dbCartInfo := db.Table("cart")
// 	dbCartInfo = dbCartInfo.Where("cart_no = ? AND cart_st_cd = ?", cartNo, bcnmafiacart.CartUsing)
// 	dbCartInfo = dbCartInfo.Take(&cartInfo)
// 	if err := dbCartInfo.Error; err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "getCartInfo-->dbCartInfo.Take")
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
// 		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, dbmlmafiacart.Cart{}
// 	}

// 	return true, "", "", cartInfo
// }

// checkCartAdmin : 카르텔 개설자인지 확인
// @Summary :
// @Description :
func checkCartAdmin(pMmbInfo bmlmafiamem.MmbInfo, db *gorm.DB, cartNo string) (bool, string, string) {

	if authInfo, err := cartAdminAuthInfo(db, cartNo, pMmbInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkCartAdmin-->err")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg
	} else {
		if strings.Compare(authInfo.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkCartAdmin-->카르텔 개설자 아님")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
			return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg
		}
	}

	return true, "", ""
}

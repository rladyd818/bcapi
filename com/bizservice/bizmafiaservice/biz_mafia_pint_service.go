package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiapint "bcapi/com/bizmodels/mafia/pint"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	dbmlmafiapmt "bcapi/database/dbmodels/mafia/pmt"
	"bcapi/lib/awssdk"
	"bcapi/lib/utility"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"

	as "github.com/awa/go-iap/appstore"
	asapi "github.com/awa/go-iap/appstore/api"
	"github.com/pkg/errors"

	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var systemModeToAppStoreEnv = map[string]as.Environment{
	bcncommon.SystemModeLocal: as.Sandbox,
	bcncommon.SystemModeDev:   as.Sandbox,
	bcncommon.SystemModeStage: as.Sandbox,
	bcncommon.SystemModeReal:  as.Production,
}

var systemModeToAppStoreApiEnv = map[string]asapi.Environment{
	bcncommon.SystemModeLocal: asapi.Sandbox,
	bcncommon.SystemModeDev:   asapi.Sandbox,
	bcncommon.SystemModeStage: asapi.Sandbox,
	bcncommon.SystemModeReal:  asapi.Production,
}

// MmbHoldPintInq PINT-01-001 회원 보유 포인트 조회 요청
// @Summary : 보유 포인트(불렛) 조회
// @Description : mmb_hold_pint의 보유량과 acml_pint, use_pint의 수량을 정산하여 비교함
func MmbHoldPintInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.MmbHoldPintInqReq) (bool, string, string, bmlmafiapint.MmbHoldPintInqReply) {

	var reply bmlmafiapint.MmbHoldPintInqReply

	// "SUM(적립포인트) - SUM(사용포인트) == 회원보유포인트" 검증
	ok, errCd, errMsg, mmbHoldPintInfo := GetMmbHoldPintInfo(db, pMmbInfo, pMmbInfo.MmbRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq->GetMmbHoldPintInfo", errCd, errMsg)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, bmlmafiapint.MmbHoldPintInqReply{}
	}

	// 본인이 개설한 카르텔등록ID 조회
	var myCartRegIdList []string
	dbCartRegIdList := db.Select("cmg.cart_reg_id")
	dbCartRegIdList = dbCartRegIdList.Table("mmb_ntry_cart_info mnci")
	dbCartRegIdList = dbCartRegIdList.Joins("JOIN cart_mmb_grd cmg ON mnci.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id")
	dbCartRegIdList = dbCartRegIdList.Where("mnci.mmb_reg_id = ? AND mnci.cart_ntry_st_cd = ? AND cmg.cart_mmb_dv_cd = ?", pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined, bcnmafiacart.CartMmbDvMaster)
	if err := dbCartRegIdList.Scan(&myCartRegIdList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq->GetCartMmbHoldSposPintInfo", errCd, errMsg)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, bmlmafiapint.MmbHoldPintInqReply{}
	}

	var totSposPint int64
	for _, cartRegId := range myCartRegIdList {
		ok, errCd, errMsg, cartMmbHoldSposPint := GetCartMmbHoldSposPintInfo(db, pMmbInfo, pMmbInfo.MmbRegId, cartRegId)
		if !ok {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq->GetCartMmbHoldSposPintInfo", errCd, errMsg)
			return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, bmlmafiapint.MmbHoldPintInqReply{}
		}
		totSposPint += cartMmbHoldSposPint.SposHoldPint
	}

	reply.PintNm = mmbHoldPintInfo.PintNm
	reply.HoldPint = strconv.FormatInt(mmbHoldPintInfo.HoldPint, 10)
	reply.HoldSposPint = strconv.FormatInt(totSposPint, 10)

	return true, "", "", reply
}

// PintUnfyUtlzPtclInq PINT-01-002 포인트 통합 이용 내역 조회 요청
// @Summary :
// @Description :
func PintUnfyUtlzPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintUnfyUtlzPtclInqReq) (bool, string, string, bmlmafiapint.PintUnfyUtlzPtclInqReply) {

	var reply bmlmafiapint.PintUnfyUtlzPtclInqReply

	// 적립내역조회
	dbPintAcmls := db.Select(`
		pa.pint_acml_no AS PintAcmlNo,
		cci.com_cd AS PintAcmlCd,
		cci.com_cd_nm AS PintAcmlCdNm,
		pa.acml_pint AS AcmlPint,
		DATE_FORMAT(pa.pint_acmldt, '%Y.%m.%d %T') AS PintAcmldt,
		CASE
			WHEN pa.pint_acml_cd = 'PT00300001' THEN (SELECT CONCAT(cci.com_cd_nm, '/', cci2.com_cd_nm))
			WHEN pa.pint_acml_cd = 'PT00300004' THEN (SELECT CONCAT(c.cart_nm, ' ', cci.com_cd_nm))
	   		ELSE cci.com_cd_nm
	    END AS PintAcmlDestn`)
	dbPintAcmls = dbPintAcmls.Table("pint_acml pa")
	dbPintAcmls = dbPintAcmls.Joins("JOIN pint p ON p.pint_reg_id = pa.pint_reg_id")
	dbPintAcmls = dbPintAcmls.Joins("JOIN (SELECT com_cd, com_cd_nm, refn_value_1 FROM com_cd_info WHERE use_yn = 'Y') cci ON cci.com_cd = pa.pint_acml_cd")
	dbPintAcmls = dbPintAcmls.Joins("LEFT OUTER JOIN cart c ON c.cart_reg_id = pa.cart_reg_id")
	dbPintAcmls = dbPintAcmls.Joins("LEFT OUTER JOIN pint_chag_pmt_info pcpi ON pa.reln_ky = pcpi.pint_chag_pmt_reg_id")
	dbPintAcmls = dbPintAcmls.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE use_yn = 'Y') cci2 ON cci2.com_cd = pcpi.pmt_typ_cd")
	dbPintAcmls = dbPintAcmls.Where("p.pint_st_cd = ?  AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy) // 불렛
	dbPintAcmls = dbPintAcmls.Where("pa.pint_acml_st_cd = ? AND pa.mmb_reg_id = ?", bcnmafiapint.PintAcmlStCdCplt, pMmbInfo.MmbRegId)
	dbPintAcmls = dbPintAcmls.Where("YEAR(pa.pint_acmldt) = IF(LENGTH(?) = 0, YEAR(CURRENT_DATE()), ?)", pRequest.SrchYr, pRequest.SrchYr) // 요청정보의 검색연도 없을 시 현재연도의 내역 조회
	dbPintAcmls = dbPintAcmls.Order("pa.pint_acmldt DESC")
	if err := dbPintAcmls.Scan(&reply.PintAcmlPtclList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintUnfyUtlzPtclInq->Scan", err.Error())
		return false, bcnmafiacommon.E001900004, bcnmafiacommon.E001900004Msg, reply
	}

	// 사용내역조회
	dbPintUses := db.Select(`
		pu.pint_use_no AS PintUseNo,
		cci.com_cd AS PintUseCd,
		cci.com_cd_nm AS PintUseCdNm,
		pu.use_pint AS UsePint,
		DATE_FORMAT(pu.pint_usedy, '%Y.%m.%d %T') AS PintUsedy,
		CASE
			WHEN pu.pint_use_cd = 'PT00500001' THEN (SELECT CONCAT(c.cart_nm, ' ', cci.com_cd_nm))
			WHEN pu.pint_use_cd = 'PT00500002' THEN (SELECT CONCAT(c.cart_nm, ' ', cci.com_cd_nm))
			WHEN pu.pint_use_cd = 'PT00500004' THEN cci.refn_value_1
			WHEN pu.pint_use_cd = 'PT00500005' THEN cci.refn_value_1
	   		ELSE cci.com_cd_nm
	    END AS PintUseDestn`)
	dbPintUses = dbPintUses.Table("pint_use pu")
	dbPintUses = dbPintUses.Joins("JOIN pint p ON p.pint_reg_id = pu.pint_reg_id")
	dbPintUses = dbPintUses.Joins("JOIN (SELECT com_cd, com_cd_nm, refn_value_1 FROM com_cd_info WHERE use_yn = 'Y') cci ON cci.com_cd = pu.pint_use_cd")
	dbPintUses = dbPintUses.Joins("LEFT OUTER JOIN spos s ON pu.reln_ky = s.spos_reg_id")
	dbPintUses = dbPintUses.Joins("LEFT OUTER JOIN cart c ON c.cart_reg_id = s.cart_reg_id")
	dbPintUses = dbPintUses.Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy) // 불렛
	dbPintUses = dbPintUses.Where("pu.pint_use_st_cd = ? AND pu.mmb_reg_id = ?", bcnmafiapint.PintUseStCdCplt, pMmbInfo.MmbRegId)
	dbPintUses = dbPintUses.Where("YEAR(pu.pint_usedy) = IF(LENGTH(?) = 0, YEAR(CURRENT_DATE()), ?)", pRequest.SrchYr, pRequest.SrchYr)
	dbPintUses = dbPintUses.Order("pu.pint_usedy DESC")
	if err := dbPintUses.Scan(&reply.PintUsePtclList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintUnfyUtlzPtclInq->Scan", err.Error())
		return false, bcnmafiacommon.E001900004, bcnmafiacommon.E001900004Msg, reply
	}

	if len(reply.PintAcmlPtclList) == 0 {
		reply.PintAcmlPtclList = make([]bmlmafiapint.PintAcmlPtcl, 0)
	}

	if len(reply.PintUsePtclList) == 0 {
		reply.PintUsePtclList = make([]bmlmafiapint.PintUsePtcl, 0)
	}

	return true, "", "", reply
}

// PintPmtPtclListInq PINT-01-003 포인트 결제 내역 목록 조회 요청
// @Summary :
// @Description : 결제완료, 결제취소 건에 대해서 결제요청일 역순으로 응답
func PintPmtPtclListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintPmtPtclListInqReq) (bool, string, string, bmlmafiapint.PintPmtPtclListInqReply) {

	var reply bmlmafiapint.PintPmtPtclListInqReply

	dbPintPmtPtcl := db.Select(`
		pcpi.chag_pmt_no AS ChagPmtNo,
		cci.com_cd AS PmtTypCd,
		cci.com_cd_nm AS PmtTypCdNm,
		pcpi.pmt_amt AS PmtAmt,
		pcpi.pmt_reqdt AS Pmtdt,
		cci2.com_cd AS PmtStCd,
		cci2.refn_value_1 AS PmtStCdNm`)
	dbPintPmtPtcl = dbPintPmtPtcl.Table("pint_chag_pmt_info pcpi")
	dbPintPmtPtcl = dbPintPmtPtcl.Joins("JOIN pint_chag_info pci ON pci.pint_chag_reg_id = pcpi.pint_chag_reg_id")
	dbPintPmtPtcl = dbPintPmtPtcl.Joins("JOIN pint p ON p.pint_reg_id = pci.pint_reg_id")
	dbPintPmtPtcl = dbPintPmtPtcl.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE use_yn = 'Y') cci ON cci.com_cd = pcpi.pmt_typ_cd")
	dbPintPmtPtcl = dbPintPmtPtcl.Joins("JOIN (SELECT com_cd, com_cd_nm, refn_value_1 FROM com_cd_info WHERE use_yn = 'Y') cci2 ON cci2.com_cd = pcpi.pmt_st_cd")
	dbPintPmtPtcl = dbPintPmtPtcl.Where("p.pint_st_cd = ? AND pcpi.mmb_reg_id = ? AND pcpi.pmt_st_cd IN (?) AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, pMmbInfo.MmbRegId, []string{bcnmafiacart.PmtStCompletePayment, bcnmafiacart.PmtStRefdReq, bcnmafiacart.PmtStRefdCplt}, bcnmafiapint.PintDvCdPy)
	dbPintPmtPtcl = dbPintPmtPtcl.Where("YEAR(pcpi.pmt_reqdt) = IF(LENGTH(?) = 0, YEAR(CURRENT_DATE()), ?)", pRequest.SrchYr, pRequest.SrchYr)
	dbPintPmtPtcl = dbPintPmtPtcl.Order("pcpi.pmt_reqdt DESC")
	if err := dbPintPmtPtcl.Scan(&reply.PintPmtPtclList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintPmtPtclListInq->Scan", err.Error())
		return false, bcnmafiacommon.E001900005, bcnmafiacommon.E001900005Msg, reply
	}

	if len(reply.PintPmtPtclList) == 0 {
		reply.PintPmtPtclList = make([]bmlmafiapint.PintPmtPtcl, 0)
	}

	return true, "", "", reply
}

// PintPmtDtlsPtclInq PINT-01-004 포인트 결제 상세 내역 조회 요청
// @Summary :
// @Description :
func PintPmtDtlsPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintPmtDtlsPtclInqReq) (bool, string, string, bmlmafiapint.PintPmtDtlsPtclInqReply) {

	var reply bmlmafiapint.PintPmtDtlsPtclInqReply

	dbPintPmtDtlsPtcl := db.Select(`
		p.pint_nm AS PintNm,
		pcpi.chag_pint AS ChagPint,
		pcpi.pmt_amt AS PmtAmt,
		mlpmi.pmt_metd_nm AS PmtMetdNm,
		mlpmi.pmt_metd_reg_no AS PmtMetdRegNo,
		cci.com_cd AS PmtStCd,
		cci.refn_value_1 AS PmtStCdNm,
		pcpi.legt_pmt_apv_no AS LegtPmtApvNo,
		pcpi.itlm_mms_cnt AS ItlmMmsCnt,
		pcpi.pmt_reqdt AS Pmtdt,
		pcpi.pmt_cancldt AS PmtCancldt`)
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Table("pint_chag_pmt_info pcpi")
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Joins("JOIN pint_chag_info pci ON pci.pint_chag_reg_id = pcpi.pint_chag_reg_id")
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Joins("JOIN pint p ON p.pint_reg_id = pci.pint_reg_id")
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Joins("JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = pcpi.pmt_metd_reg_id")
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Joins("JOIN (SELECT com_cd, com_cd_nm, refn_value_1 FROM com_cd_info WHERE use_yn = 'Y') cci ON cci.com_cd = pcpi.pmt_st_cd")
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Where("p.pint_st_cd = ? AND pcpi.mmb_reg_id = ? AND pcpi.chag_pmt_no = ? AND p.pint_dv_cd = ? ", bcnmafiapint.PintStUse, pMmbInfo.MmbRegId, pRequest.ChagPmtNo, bcnmafiapint.PintDvCdPy)
	if err := dbPintPmtDtlsPtcl.Take(&reply).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintPmtDtlsPtclInq->Take", err.Error())
		return false, bcnmafiacommon.E001900005, bcnmafiacommon.E001900005Msg, reply
	}

	return true, "", "", reply
}

// PintChagInfoListInq PINT-02-001 포인트 충전 정보 목록 조회 요청
// @Summary :
// @Description :
func PintChagInfoListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintChagInfoListInqReq) (bool, string, string, bmlmafiapint.PintChagInfoListInqReply) {

	/*
		-------포인트 결제 정책-------
		1. Web, Mobile Web -> 신용카드
		2. App
			a) Android -> 신용카드
			b) IOS -> 인앱
	*/

	var reply bmlmafiapint.PintChagInfoListInqReply

	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
	if err := dbPint.Find(&pint).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintChagInfoListInq->Take", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	if dbPint.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq", "pint is not unique, dbPint.RowsAffected: ", dbPint.RowsAffected)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	// 포인트 충전 정보 조회
	dbPintChagInfo := db.Select(`
		pci.pint_chag_no,
		pci.chag_pint,
		pci.chag_pmt_amt,
		pci.iap_price_id`)
	dbPintChagInfo = dbPintChagInfo.Table("pint_chag_info pci")

	// IOS 앱 심사계정에 한해 임시 포인트 충전 상품 제공 -> 심사 완료 후 사용되지 않음
	if strings.Compare(pMmbInfo.MmbNo, "M6707404029393204117") == 0 {
		dbPintChagInfo = dbPintChagInfo.Where("pci.pint_reg_id = ? AND pci.use_yn = 'N'", pint.PintRegId)
	} else {
		dbPintChagInfo = dbPintChagInfo.Where("pci.pint_reg_id = ? AND pci.use_yn = 'Y'", pint.PintRegId)
	}
	switch {
	case pMmbInfo.CntnDvCd == bcnmafiamem.CntnDvWeb:
		dbPintChagInfo = dbPintChagInfo.Where("pci.mble_os_cd IS NULL AND pci.pmt_typ_cd = ?", bcnmafiacart.PmtTypCreditCard) // 웹

	case pMmbInfo.CntnDvCd == bcnmafiamem.CntnDvMblWeb:
		dbPintChagInfo = dbPintChagInfo.Where("pci.mble_os_cd IS NULL AND pci.pmt_typ_cd = ?", bcnmafiacart.PmtTypCreditCard) // 모바일웹

	case pMmbInfo.CntnDvCd == bcnmafiamem.CntnDvApp && pMmbInfo.MbleOsCd == bcnmafiamem.MblOsAnd:
		dbPintChagInfo = dbPintChagInfo.Where("pci.mble_os_cd = ? AND pci.pmt_typ_cd = ?", bcnmafiamem.MblOsAnd, bcnmafiacart.PmtTypCreditCard) // Android

	case pMmbInfo.CntnDvCd == bcnmafiamem.CntnDvApp && pMmbInfo.MbleOsCd == bcnmafiamem.MblOsApl:
		dbPintChagInfo = dbPintChagInfo.Where("pci.mble_os_cd = ? AND pci.pmt_typ_cd = ?", bcnmafiamem.MblOsApl, bcnmafiacart.PmtTypInApp) // IOS

	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintChagInfoListInq", fmt.Sprintf("invalid CntnDvCd: %v, MbleOsCd: %v", pMmbInfo.CntnDvCd, pMmbInfo.MbleOsCd))
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	if err := dbPintChagInfo.Order("pci.chag_pint").Scan(&reply.PintChagInfoList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintChagInfoListInq->Scan", err.Error())
		return false, bcnmafiacommon.E001900006, bcnmafiacommon.E001900006Msg, reply
	}

	if dbPintChagInfo.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintChagInfoListInq", "dbPintChagInfo.RowsAffected == 0")
		return false, bcnmafiacommon.E001900006, bcnmafiacommon.E001900006Msg, reply
	}

	return true, "", "", reply
}

// PintLegtPch PINT-02-002 포인트 법정화폐 구매 요청
// @Summary :
// @Description :
func PintLegtPch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintLegtPchReq) (bool, string, string, bmlmafiapint.PintLegtPchReply) {

	var reply bmlmafiapint.PintLegtPchReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pRequest.Pin_No)
	if strings.Compare(pMmbInfo.PinNo, hashPinNo) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PintLegtPch", "incorrect pin number")
		return false, bcnmafiacommon.E001900007, bcnmafiacommon.E001900007Msg, bmlmafiapint.PintLegtPchReply{}
	}

	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
	if err := dbPint.Find(&pint).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintChagInfoListInq->Take", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	if dbPint.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq", "pint is not unique, dbPint.RowsAffected: ", dbPint.RowsAffected)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	var pintChagInfo dbmlmafiapint.PintChagInfo
	dbPintChagInfo := db.Table("pint_chag_info pci")
	dbPintChagInfo = dbPintChagInfo.Where("pci.pint_reg_id = ? AND pci.pint_chag_no = ? AND use_yn = 'Y'", pint.PintRegId, pRequest.PintChagNo)
	if err := dbPintChagInfo.Take(&pintChagInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Take(&pintChagInfo)", err.Error())
		return false, bcnmafiacommon.E001900003, bcnmafiacommon.E001900003Msg, reply
	}

	// 회원 법정화폐 결제수단 정보 조회
	var mmbLegtPmtMetdInfo dbmlmafiapmt.MmbLegtPmtMetdInfo
	dbMmbLegtPmtMetdInfo := db.Table("mmb_legt_pmt_metd_info mlpmi")
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Where("mlpmi.mmb_reg_id = ? AND mlpmi.pmt_metd_no = ? AND mlpmi.pmt_metd_st_cd = ?", pMmbInfo.MmbRegId, pRequest.PmtMetdNo, bcnmafiacommon.PmtMetdStCdUsing)
	if err := dbMmbLegtPmtMetdInfo.Take(&mmbLegtPmtMetdInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Take(&mmbLegtPmtMetdInfo)", err.Error())
		return false, bcnmafiacommon.E001900003, bcnmafiacommon.E001900003Msg, reply
	}

	// 요청정보와 DB의 충전정보의 '충전포인트', '충전결제금액' 이 일치하는지 확인
	if pRequest.ChagPint != pintChagInfo.ChagPint || pRequest.ChagPmtAmt != pintChagInfo.ChagPmtAmt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch", fmt.Sprintf("pRequest.ChagPint: %d, pintChagInfo.ChagPint: %d", pRequest.ChagPint, pintChagInfo.ChagPint))
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch", fmt.Sprintf("pRequest.ChagPmtAmt: %d, pintChagInfo.ChagPmtAmt: %d", pRequest.ChagPmtAmt, pintChagInfo.ChagPmtAmt))
		return false, bcnmafiacommon.E001900003, bcnmafiacommon.E001900003Msg, reply
	}

	/*
		1. 결제 시도 시 mmbHoldPint를 미리 조회
		2. 결제 성공 후 최종 UPDATE 쿼리에 ("WHERE hold_pint = ?", mmbHoldPint)를 추가
		3. 업데이트 이후 RowsAffected == 0 이면 부적절한 포인트 이용으로 판단
		4. 트랜잭션 롤백 및 망취소 실행
	*/
	ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPint(db, pMmbInfo.MmbRegId, pint.PintRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiacommon.E001900003, bcnmafiacommon.E001900003Msg, reply
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// '결제중' 상태의 충전결제정보 생성
	pintChagPmtInfo := dbmlmafiapint.PintChagPmtInfo{
		PintChagPmtRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintChagPmt, bcnmafiapint.SuffixRegId4),
		ChagPmtNo:        utility.MakeBizNumber(bcnmafiapint.PrefixNoPintChagPmt, bcnmafiapint.SuffixNo18),
		MmbRegId:         pMmbInfo.MmbRegId,
		PintChagRegId:    pintChagInfo.PintChagRegId,                                           // 충전정보의 등록 ID
		ChagPint:         pintChagInfo.ChagPint,                                                // 충전정보의 충전 포인트
		PmtAmt:           pintChagInfo.ChagPmtAmt,                                              // 충전정보의 충전 결제금액
		MbleOsCd:         pintChagInfo.MbleOsCd,                                                // 충전정보의 모바일 OS 코드
		PmtMetdRegId:     sql.NullString{String: mmbLegtPmtMetdInfo.PmtMetdRegId, Valid: true}, // 결제수단 등록 ID
		ItlmMmsCnt:       0,                                                                    // 할부 개월수
		PmtTypCd:         bcnmafiacart.PmtTypCreditCard,                                        // 신용카드
		PmtReqdt:         srvrTime,                                                             // 결제요청일
		PmtStCd:          bcnmafiacart.PmtStPaying,                                             // 결제중 -> 결제완료 or 결제실패 업데이트
		// PmtCpldt:         sql.NullTime{},           // 결제 성공 시 업데이트
		// LegtPmtApvNo:     sql.NullString{},         // 결제 성공 시 업데이트
		// PgTrscNo:         sql.NullString{},         // 결제 성공 시 업데이트
		// PgOrdrNo:         sql.NullString{},         // 결제 성공 시 업데이트
		// PmtCancldt:       sql.NullTime{},           // 결제 성공 AND 트랜잭션 실패 시 업데이트
		// LegtCanTrsnNo:    sql.NullString{},         // 결제 성공 AND 트랜잭션 실패 시 업데이트
	}

	if err := db.Table("pint_chag_pmt_info").Create(&pintChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Create(PintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900003, bcnmafiacommon.E001900003Msg, reply
	}

	// --------- 신용카드 결제 시작 ---------

	// PG 액세스 토큰 획득
	payAcsTkn, err := GetPGAcsTkn(pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->GetPGAcsTkn", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	var cardCate string
	switch mmbLegtPmtMetdInfo.PmtMetdDvCd {
	case bcnmafiacommon.PmtMetdDvPsnl: // 개인
		cardCate = "0"
	case bcnmafiacommon.PmtMetdDvCrpn: // 법인
		cardCate = "1"
	}

	withVatPrice := decimal.NewFromInt(pintChagInfo.ChagPmtAmt)
	vat := withVatPrice.Div(decimal.NewFromInt(11)).Floor() // VAT 소수점 버림

	// 빌키결제 요청정보 생성
	payInfo := utility.BillKeyPayReq{
		BillingToken: mmbLegtPmtMetdInfo.PmtTkn,        // 빌키
		BuyerTel:     pMmbInfo.CphoneNo,                // 휴대폰번호
		CardCate:     cardCate,                         // 개인 법인 구분
		GoodsName:    pintChagInfo.PintChagNm,          // 상품명 	 ex) 100 불렛
		Payload:      pintChagPmtInfo.PintChagPmtRegId, // 가맹점데이터 ex) PC20230102010203aBc1
		Installment:  "0",                              // 할부개월수
		ProductType:  1,                                // 1: 디지털컨텐츠
		TestPay:      bmlcommon.GetConfig().PgTestYn,   // Y인 경우 추후 결제 취소됨
		TaxFlag:      "00",                             // '00': 과세
		TotalAmount:  withVatPrice.String(),            // 결제금액
		VatAmount:    vat.String(),                     // VAT 금액
	}

	err, payRes := utility.BillKeyApiRequest(payAcsTkn, "billkeypay", payInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch-->BillKeyApiRequest", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	/*
		pseudo code
		if 결제실패 {
			pint_chag_pmt_info 			-> 상태코드[결제실패] 업데이트
			if update fail {
				팀즈 알림
			}
		}
		else 결제성공 {
			pint_chag_pmt_info 			-> PG응답 업데이트
			transaction {
				1. pint_acml 			-> 적립 데이터 생성
				2. pint_chag_pmt_info 	-> 상태코드[결제완료], 결제완료일 업데이트
				3. pint 				-> 충전 포인트, 적립 포인트 업데이트 (string Exec)
				4. mmb_hold_pint 		-> 보유 포인트 업데이트 (string Exec)
			}
			if commit failed {
				상태코드[결제실패], 결제취소일 업데이트
				망취소
				if 망취소 실패 {
					팀즈 알림
				}
			}
		}
	*/
	scssYn := utility.ResValidator(&payRes).ResValid()
	if !scssYn {
		pintChagPmtInfo.PmtStCd = bcnmafiacart.PmtStPmtFlr // 결제실패
		if err := db.Model(&pintChagPmtInfo).Updates(&pintChagPmtInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Updates", fmt.Sprintf("payment failed AND also failed to update PmtStCd to 'failure': %#v", pintChagPmtInfo))
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Updates", err.Error())
		}

		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch", fmt.Sprintf("payment failed, PintChagPmtRegId: %v", pintChagPmtInfo.PintChagPmtRegId))
		return false, bcnmafiacommon.E001900009, bcnmafiacommon.E001900009Msg, reply
	}

	// 결제성공 로그 transeq, ID로 승인 취소 가능
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "PintLegtPch->payInfo", fmt.Sprintf("payment success->PintChagPmtRegId: %v, approvalNumber: %v, transeq: %v, ID: %v", pintChagPmtInfo.PintChagPmtRegId, *payRes.Content.ApprovalNumber, *payRes.Content.Transeq, *payRes.Content.ID))

	// 결제성공 시 상태코드를 제외한 PG정보를 먼저 업데이트함
	pmtCplDt, _ := utility.GetSrvrTime(db)
	pintChagPmtInfo.PmtCpldt = sql.NullTime{Time: pmtCplDt, Valid: true}                               // 결제완료일
	pintChagPmtInfo.LegtPmtApvNo = sql.NullString{String: *payRes.Content.ApprovalNumber, Valid: true} // 법정화폐결제승인번호
	pintChagPmtInfo.PgOrdrNo = sql.NullString{String: *payRes.Content.OrderNo, Valid: true}            // PG주문번호
	pintChagPmtInfo.PgTrscNo = sql.NullString{String: *payRes.Content.ID, Valid: true}                 // PG트랜잭션번호
	pintChagPmtInfo.LegtTrsnNo = sql.NullString{String: *payRes.Content.Transeq, Valid: true}          // 법정화폐거래번호
	if err := db.Updates(&pintChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Updates(&pintChagPmtInfo)", fmt.Sprintf("payment success->PintChagPmtRegId: %v, approvalNumber: %v, transeq: %v, ID: %v", pintChagPmtInfo.PintChagPmtRegId, *payRes.Content.ApprovalNumber, *payRes.Content.Transeq, *payRes.Content.ID))
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Updates(&pintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	// 신용카드 결제 성공에 따른 트랜잭션 Start
	tx := db.Begin()
	var isCompl bool // 망취소 flag
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}

		// 결제에는 성공했지만 DB작업 간 오류 발생 시 망취소
		if !isCompl {

			// 망취소
			if ok, payCancelRes := VoidTransaction(payAcsTkn, pMmbInfo, decimal.NewFromInt(pintChagPmtInfo.PmtAmt), payRes); ok {
				canclDt, _ := utility.GetSrvrTime(db)
				pintChagPmtInfo.PmtCancldt = sql.NullTime{Time: canclDt, Valid: true}
				pintChagPmtInfo.LegtCanTrsnNo = sql.NullString{String: *payCancelRes.Content.TranSeq, Valid: true}
			}

			// 망취소 성공 여부에 무관하게 상태코드를 결제실패로 업데이트
			pintChagPmtInfo.PmtStCd = bcnmafiacart.PmtStPmtFlr
			if err := db.Updates(&pintChagPmtInfo).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Updates(&pintChagPmtInfo)", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Updates(&pintChagPmtInfo)", "failed to update pintChagPmtInfo about cancellation of ", pintChagPmtInfo.PintChagPmtRegId)
			}
		}
	}()

	// pintChagPmtInfo '결제완료' 업데이트, PG 정보는 결제성공 직후 업데이트됨
	pintChagPmtInfo.PmtStCd = bcnmafiacart.PmtStCompletePayment
	if err := tx.Updates(&pintChagPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Create(&pintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	if ok, err := PintAcmlProcWithTx(tx, pMmbInfo, mmbHoldPint.HoldPint, pintChagPmtInfo.ChagPint, bcnmafiapint.PintAcmlCdChag, pintChagPmtInfo.PintChagPmtRegId); !ok {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->PintAcmlProcWithTx", err.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	isCompl = true
	reply.ChagPint = strconv.Itoa(int(pintChagInfo.ChagPint))
	reply.ChagPmtAmt = strconv.Itoa(int(pintChagInfo.ChagPmtAmt))

	return true, "", "", reply
}

// PintIosIapPchStr PINT-02-003 포인트 IOS 인앱 구매 시작 요청
// @Summary :
// @Description :
func PintIosIapPchStr(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintIosIapPchStrReq) (bool, string, string, bmlmafiapint.PintIosIapPchStrReply) {

	var reply bmlmafiapint.PintIosIapPchStrReply

	if !(pMmbInfo.CntnDvCd == bcnmafiamem.CntnDvApp && pMmbInfo.MbleOsCd == bcnmafiamem.MblOsApl) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchStr->incorrect req for Apple IAP", fmt.Sprintf("CntnDvCd=%s, MbleOsCd=%s", pMmbInfo.CntnDvCd, pMmbInfo.MbleOsCd))
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
	if err := dbPint.Find(&pint).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchStr->Take", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	if dbPint.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchStr", "pint is not unique, dbPint.RowsAffected: ", dbPint.RowsAffected)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	// 미완료 IOS 인앱구매 건 조회
	var icmplIapPchList []IapPchInfo
	dbIcmplIapPchList := db.Select("pcpi.mmb_reg_id, pcpi.pint_chag_pmt_reg_id, pcpi.pmt_st_cd, pcpi.isd_pmt_st_cd, pcpi.pmt_reqdt")
	dbIcmplIapPchList = dbIcmplIapPchList.Table("pint_chag_pmt_info pcpi")
	dbIcmplIapPchList = dbIcmplIapPchList.Where("pcpi.pmt_typ_cd = ? AND pcpi.mble_os_cd = ? AND pcpi.pmt_st_cd = ?", bcnmafiacart.PmtTypInApp, bcnmafiamem.MblOsApl, bcnmafiacart.PmtStPaying)
	if err := dbIcmplIapPchList.Find(&icmplIapPchList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchStr->Find(&icmplIapPchList)", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	// 미완료 건 존재 -> 이전 인앱구매  트랜잭션 간 오류가 있음을 의미함
	if dbIcmplIapPchList.RowsAffected != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintIosIapPchStr", fmt.Sprintf("total [%d] incomplete IAPs exist", dbIcmplIapPchList.RowsAffected))
		for i, icmplIapPch := range icmplIapPchList {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchStr", fmt.Sprintf("[%d]incomplete IAP: %v", i+1, icmplIapPch))
		}
		// return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	var iapPriceId string
	dbIapPriceId := db.Select("pci.iap_price_id")
	dbIapPriceId = dbIapPriceId.Table("pint_chag_info pci")

	// IOS 앱 심사계정에 한해 임시 포인트 충전 상품 제공 -> 심사 완료 후 사용되지 않음
	if strings.Compare(pMmbInfo.MmbNo, "M6707404029393204117") == 0 {
		dbIapPriceId = dbIapPriceId.Where("pci.pint_reg_id = ? AND pci.pint_chag_no = ? AND pci.chag_pmt_amt = ? AND pci.chag_pint = ? AND use_yn = 'N'", pint.PintRegId, pRequest.PintChagNo, pRequest.ChagPmtAmt, pRequest.ChagPint)
	} else {
		dbIapPriceId = dbIapPriceId.Where("pci.pint_reg_id = ? AND pci.pint_chag_no = ? AND pci.chag_pmt_amt = ? AND pci.chag_pint = ? AND use_yn = 'Y'", pint.PintRegId, pRequest.PintChagNo, pRequest.ChagPmtAmt, pRequest.ChagPint)
	}
	if err := dbIapPriceId.Take(&iapPriceId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchStr->Take(&iapPriceId)", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	reply.IapPriceId = iapPriceId
	reply.ChagPmtAmt = strconv.FormatInt(pRequest.ChagPmtAmt, 10)

	return true, "", "", reply
}

// PintIosIapPchVrfc PINT-02-004 포인트 IOS 인앱 구매 검증 요청
// @Summary :
// @Description :
// 1. pint_chag_pmt_info 생성 - 결제중/결제중
// 2. appstore 검증
// 3. pint_chag_pmt_info 업데이트 - 결제중/인앱검증완료
func PintIosIapPchVrfc(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintIosIapPchVrfcReq) (bool, string, string, bmlmafiapint.PintIosIapPchVrfcReply) {

	var reply bmlmafiapint.PintIosIapPchVrfcReply

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "PintIosIapPchVrfc", fmt.Sprintf("Apple IAP occurs, mmbRegId=%s, purchaseID=%s", pMmbInfo.MmbRegId, pRequest.PchId))

	srvrTime, _ := utility.GetSrvrTime(db)

	// 요청정보로 포인트충전정보 조회
	var pintChagInfo dbmlmafiapint.PintChagInfo
	dbPintChagInfo := db.Table("pint_chag_info pci")

	// IOS 앱 심사계정에 한해 임시 포인트 충전 상품 제공 -> 심사 완료 후 사용되지 않음
	if strings.Compare(pMmbInfo.MmbNo, "M6707404029393204117") == 0 {
		dbPintChagInfo = dbPintChagInfo.Where("pci.pint_chag_no = ? AND pci.chag_pint = ? AND pci.chag_pmt_amt = ? AND pci.use_yn = 'N'", pRequest.PintChagNo, pRequest.ChagPint, pRequest.ChagPmtAmt)
	} else {
		dbPintChagInfo = dbPintChagInfo.Where("pci.pint_chag_no = ? AND pci.chag_pint = ? AND pci.chag_pmt_amt = ? AND pci.use_yn = 'Y'", pRequest.PintChagNo, pRequest.ChagPint, pRequest.ChagPmtAmt)
	}
	if err := dbPintChagInfo.Take(&pintChagInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchVrfc->Take(&pintChagInfo)", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	/*
		해당 API 요청정보 중 PurchaseID가 존재한다는 것은 클라이언트에서 이미 결제에 성공했음을 의미함
		문제 시 추적을 위해 충전결제정보를 생성(결제중/결제중)
	*/
	pintChagPmtInfo := dbmlmafiapint.PintChagPmtInfo{
		PintChagPmtRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintChagPmt, bcnmafiapint.SuffixRegId4),
		ChagPmtNo:        utility.MakeBizNumber(bcnmafiapint.PrefixNoPintChagPmt, bcnmafiapint.SuffixNo18),
		MmbRegId:         pMmbInfo.MmbRegId,
		PintChagRegId:    pintChagInfo.PintChagRegId,  // 충전정보의 등록 ID
		ChagPint:         pintChagInfo.ChagPint,       // 충전정보의 충전 포인트
		PmtAmt:           pintChagInfo.ChagPmtAmt,     // 충전정보의 충전 결제금액
		MbleOsCd:         pintChagInfo.MbleOsCd,       // 충전정보의 모바일 OS 코드
		PmtTypCd:         bcnmafiacart.PmtTypInApp,    // 인앱구매
		PmtReqdt:         srvrTime,                    // 결제요청일
		PmtStCd:          bcnmafiacart.PmtStPaying,    // 결제중
		IsdPmtStCd:       bcnmafiacart.IsdPmtStPaying, // 결제중
	}

	if err := db.Create(&pintChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchVrfc->Create(&pintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	// 인앱구매 검증
	transactionInfo, err := VrfcIapTrsc(pMmbInfo, pRequest.PchId, pintChagInfo.IapPriceId)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchVrfc->VrfcIapTrsc", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	// 검증에 성공한 인앱구매 로깅
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "PintIosIapPchVrfc->VrfcIapTrsc", fmt.Sprintf("app store verification pass: %#v", transactionInfo))

	// 인앱검증에 성공한 포인트충전 결제정보 업데이트
	pintChagPmtInfo.IsdPmtStCd = bcnmafiacart.IsdPmtStIapVrfcCplt
	pintChagPmtInfo.LegtPmtApvNo = sql.NullString{String: transactionInfo.TransactionID + transactionInfo.ProductID, Valid: true}
	if err := db.Updates(&pintChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchVrfc->Updates(&pintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	reply.ChagPmtNo = pintChagPmtInfo.ChagPmtNo

	return true, "", "", reply
}

// PintIosIapPchVrfcV110  - Deprecated API 사용 중
// @Summary : PINT-02-004 포인트 IOS 인앱 구매 검증 요청 V110
// @Description :
// 1. pint_chag_pmt_info 생성 - 결제중/결제중
// 2. /verifyReceipt 검증 ->
// 3. pint_chag_pmt_info 업데이트 - 결제중/인앱검증완료
func PintIosIapPchVrfcV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintIosIapPchVrfcReqV110) (bool, string, string, bmlmafiapint.PintIosIapPchVrfcReplyV110) {

	var reply bmlmafiapint.PintIosIapPchVrfcReplyV110

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "PintIosIapPchVrfcV110", fmt.Sprintf("mmbRegId=%s, purchaseID=%s", pMmbInfo.MmbRegId, pRequest.PchTkn))

	srvrTime, _ := utility.GetSrvrTime(db)

	// 요청정보로 포인트충전정보 조회
	var pintChagInfo dbmlmafiapint.PintChagInfo
	dbPintChagInfo := db.Table("pint_chag_info pci")

	// IOS 앱 심사계정에 한해 임시 포인트 충전 상품 제공 -> 심사 완료 후 사용되지 않음
	if strings.Compare(pMmbInfo.MmbNo, "M6707404029393204117") == 0 {
		dbPintChagInfo = dbPintChagInfo.Where("pci.pint_chag_no = ? AND pci.chag_pint = ? AND pci.chag_pmt_amt = ? AND pci.use_yn = 'N'", pRequest.PintChagNo, pRequest.ChagPint, pRequest.ChagPmtAmt)
	} else {
		dbPintChagInfo = dbPintChagInfo.Where("pci.pint_chag_no = ? AND pci.chag_pint = ? AND pci.chag_pmt_amt = ? AND pci.use_yn = 'Y'", pRequest.PintChagNo, pRequest.ChagPint, pRequest.ChagPmtAmt)
	}
	if err := dbPintChagInfo.Take(&pintChagInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchVrfcV110->Take(&pintChagInfo)", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	pintChagPmtInfo := dbmlmafiapint.PintChagPmtInfo{
		PintChagPmtRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintChagPmt, bcnmafiapint.SuffixRegId4),
		ChagPmtNo:        utility.MakeBizNumber(bcnmafiapint.PrefixNoPintChagPmt, bcnmafiapint.SuffixNo18),
		MmbRegId:         pMmbInfo.MmbRegId,
		PintChagRegId:    pintChagInfo.PintChagRegId,  // 충전정보의 등록 ID
		ChagPint:         pintChagInfo.ChagPint,       // 충전정보의 충전 포인트
		PmtAmt:           pintChagInfo.ChagPmtAmt,     // 충전정보의 충전 결제금액
		MbleOsCd:         pintChagInfo.MbleOsCd,       // 충전정보의 모바일 OS 코드
		PmtTypCd:         bcnmafiacart.PmtTypInApp,    // 인앱구매
		PmtReqdt:         srvrTime,                    // 결제요청일
		PmtStCd:          bcnmafiacart.PmtStPaying,    // 결제중
		IsdPmtStCd:       bcnmafiacart.IsdPmtStPaying, // 결제중
	}

	if err := db.Create(&pintChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchVrfcV110->Create(&pintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	// FIXME 인앱 구매 검증 방식
	//	 1. 기존 검증 방식(itunes) /verifyReceipt API Deprecated 됨 (2023/06/05, https://developer.apple.com/documentation/appstorereceipts/verifyreceipt)
	//	 2. 신규 검증 방식(appstore)이 앱 심사에 통과하지 못함에 따라 기존 방식 적용함, 관리 필요
	transactionID, err := VrfcRcpt(pMmbInfo, pRequest.PchTkn, pintChagInfo.IapPriceId)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchVrfcV110->VrfcRcpt", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	// 검증에 성공한 인앱구매 로깅
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "PintIosIapPchVrfcV110->VrfcRcpt", fmt.Sprintf("app store verification succeeded: %s, pint_chag_no: %s", transactionID, pRequest.PintChagNo))

	// 인앱검증에 성공한 포인트충전 결제정보 업데이트
	pintChagPmtInfo.IsdPmtStCd = bcnmafiacart.IsdPmtStIapVrfcCplt
	pintChagPmtInfo.LegtPmtApvNo = sql.NullString{String: transactionID + pintChagInfo.IapPriceId, Valid: true}
	if err := db.Updates(&pintChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchVrfcV110->Updates(&pintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	reply.ChagPmtNo = pintChagPmtInfo.ChagPmtNo

	return true, "", "", reply
}

// PintIosIapPchCplt PINT-02-005 포인트 IOS 인앱 구매 완료 요청
// @Summary :
// @Description :
func PintIosIapPchCplt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintIosIapPchCpltReq) (bool, string, string, bmlmafiapint.PintIosIapPchCpltReply) {
	var reply bmlmafiapint.PintIosIapPchCpltReply

	// "SUM(적립포인트) - SUM(사용포인트) == 회원보유포인트" 검증
	ok, errCd, errMsg, mmbHoldPintInfo := GetMmbHoldPintInfo(db, pMmbInfo, pMmbInfo.MmbRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchCplt->GetMmbHoldPintInfo", errCd, errMsg)
		return false, bcnmafiacommon.E001900013, bcnmafiacommon.E001900013Msg, reply
	}

	// '결제중/인앱검증완료' 상태의 충전결제건 조회
	var pintChagPmtInfo dbmlmafiapint.PintChagPmtInfo
	dbPintChagPmtInfo := db.Table("pint_chag_pmt_info pcpi")
	dbPintChagPmtInfo = dbPintChagPmtInfo.Where("pcpi.chag_pmt_no = ? AND pcpi.pmt_st_cd = ? AND pcpi.isd_pmt_st_cd = ?", pRequest.ChagPmtNo, bcnmafiacart.PmtStPaying, bcnmafiacart.IsdPmtStIapVrfcCplt)
	if err := dbPintChagPmtInfo.Find(&pintChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchCplt->Find(&pintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900013, bcnmafiacommon.E001900013Msg, reply
	}

	if dbPintChagPmtInfo.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintIosIapPchCplt", "pint_chag_pmt_info is not unique: ", dbPintChagPmtInfo.RowsAffected)
		return false, bcnmafiacommon.E001900013, bcnmafiacommon.E001900013Msg, reply
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. pint_chag_pmt_info 결제완료 업데이트
	pintChagPmtInfo.PmtStCd = bcnmafiacart.PmtStCompletePayment          // 결제완료
	pintChagPmtInfo.IsdPmtStCd = bcnmafiacart.IsdPmtStPmtCplt            // 결제완료
	pintChagPmtInfo.PmtCpldt = sql.NullTime{Time: srvrTime, Valid: true} // 결제완료일
	if err := tx.Updates(&pintChagPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintIosIapPchCplt->Create(&pintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900013, bcnmafiacommon.E001900013Msg, reply
	}

	// 2. 포인트 충전 처리
	if ok, err := PintAcmlProcWithTx(tx, pMmbInfo, mmbHoldPintInfo.HoldPint, pintChagPmtInfo.ChagPint, bcnmafiapint.PintAcmlCdChag, pintChagPmtInfo.PintChagPmtRegId); !ok {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintIosIapPchCplt->PintAcmlProcWithTx", err.Error())
		return false, bcnmafiacommon.E001900013, bcnmafiacommon.E001900013Msg, reply
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintIosIapPchCplt->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E001900013, bcnmafiacommon.E001900013Msg, reply
	}

	reply.ChagPint = strconv.FormatInt(pintChagPmtInfo.ChagPint, 10)
	reply.ChagPmtAmt = strconv.FormatInt(pintChagPmtInfo.PmtAmt, 10)

	return true, "", "", reply
}

// GetUsePintInfo
// @Summary : 사용완료 상태의 포인트사용정보를 반환
// @Description :
func GetUsePintInfo(db *gorm.DB, pMmbRegId string, pPintRegId string, pCartRegId string, pPintUseCdList []string) (bool, string, string, bmlmafiapint.PintUtlzRcrd) {

	var ret bmlmafiapint.PintUtlzRcrd
	suqQueryComCdList := db.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("com_cd_grp_id = ? AND com_cd IN (?) AND use_yn = 'Y'", bcnmafiapint.CdGrpPintUse, pPintUseCdList)
	dbUsePintInfo := db.Select(`
		cci.com_cd AS ComCd,
		cci.com_cd_nm AS ComCdNm,
		SUM(pu.use_pint) AS PintAmt`)
	dbUsePintInfo = dbUsePintInfo.Table("pint_use pu")
	dbUsePintInfo = dbUsePintInfo.Joins("JOIN (?) cci ON pu.pint_use_cd = cci.com_cd", suqQueryComCdList)
	dbUsePintInfo = dbUsePintInfo.Where("pu.pint_reg_id = ? AND pu.mmb_reg_id = ? AND pu.pint_use_st_cd = ?", pPintRegId, pMmbRegId, bcnmafiapint.PintUseStCdCplt)
	if len(pCartRegId) != 0 {
		dbUsePintInfo = dbUsePintInfo.Where("pu.cart_reg_id = ?", pCartRegId)
	}
	dbUsePintInfo = dbUsePintInfo.Group("cci.com_cd")
	if err := dbUsePintInfo.Scan(&ret.ComCdAndPintAmtList).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetUsePintInfo", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001, bmlmafiapint.PintUtlzRcrd{}
	}

	for _, usePintAmt := range ret.ComCdAndPintAmtList {
		ret.TotPintAmt += usePintAmt.PintAmt
	}

	if ret.ComCdAndPintAmtList == nil {
		ret.ComCdAndPintAmtList = make([]bmlmafiapint.ComCdAndPintAmt, 0)
	}

	return true, "", "", ret
}

// GetAcmlPintInfo
// @Summary : 적립완료 상태의 포인트적립정보를 반환
// @Description :
func GetAcmlPintInfo(db *gorm.DB, pMmbRegId string, pPintRegId string, pCartRegId string, pPintAcmlCdList []string) (bool, string, string, bmlmafiapint.PintUtlzRcrd) {

	var ret bmlmafiapint.PintUtlzRcrd
	suqQueryComCdList := db.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("com_cd_grp_id = ? AND com_cd IN (?) AND use_yn = 'Y'", bcnmafiapint.CdGrpPintAcml, pPintAcmlCdList)
	dbAcmlPintInfo := db.Select(`
		cci.com_cd AS ComCd,
		cci.com_cd_nm AS ComCdNm,
		SUM(pa.acml_pint) AS PintAmt`)
	dbAcmlPintInfo = dbAcmlPintInfo.Table("pint_acml pa")
	dbAcmlPintInfo = dbAcmlPintInfo.Joins("JOIN (?) cci ON pa.pint_acml_cd = cci.com_cd", suqQueryComCdList)
	dbAcmlPintInfo = dbAcmlPintInfo.Where("pa.pint_reg_id = ? AND pa.mmb_reg_id = ? AND pa.pint_acml_st_cd = ?", pPintRegId, pMmbRegId, bcnmafiapint.PintAcmlStCdCplt)
	if len(pCartRegId) != 0 {
		dbAcmlPintInfo = dbAcmlPintInfo.Where("pa.cart_reg_id = ?", pCartRegId)
	}
	dbAcmlPintInfo = dbAcmlPintInfo.Group("cci.com_cd")
	if err := dbAcmlPintInfo.Scan(&ret.ComCdAndPintAmtList).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetAcmlPintInfo", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001, bmlmafiapint.PintUtlzRcrd{}
	}

	for _, usePintAmt := range ret.ComCdAndPintAmtList {
		ret.TotPintAmt += usePintAmt.PintAmt
	}

	if ret.ComCdAndPintAmtList == nil {
		ret.ComCdAndPintAmtList = make([]bmlmafiapint.ComCdAndPintAmt, 0)
	}

	return true, "", "", ret
}

// GetMmbHoldPint 회원 보유 포인트 수량 조회
// @Summary : mmb_hold_table 에서 포인트 조회
// @Description :
func GetMmbHoldPint(db *gorm.DB, pMmbRegId string, pPintRegId string) (bool, string, string, bmlmafiapint.MmbHoldPintInfo) {

	// mmb_hold_pint 테이블에서 보유 포인트 조회
	var ret bmlmafiapint.MmbHoldPintInfo
	dbMmbHoldPint := db.Table("mmb_hold_pint mhp")
	dbMmbHoldPint = dbMmbHoldPint.Where("mhp.pint_reg_id = ? AND mhp.mmb_reg_id = ?", pPintRegId, pMmbRegId)
	if err := dbMmbHoldPint.Find(&ret).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "MmbHoldPintInq->Take", err.Error(), fmt.Sprintf("pint_reg_id: %s", pPintRegId))
		return false, bcnmafiacommon.E001900002, bcnmafiacommon.E001900002Msg, ret
	}

	if dbMmbHoldPint.RowsAffected == 0 {
		srvrTime, _ := utility.GetSrvrTime(db)
		mmbHoldPint := dbmlmafiapint.MmbHoldPint{
			MmbRegId:        pMmbRegId,
			PintRegId:       pPintRegId,
			HoldPint:        0,
			MmbHoldPintStCd: bcnmafiapint.MmbHoldPintStCdInProgress,
			Regdt:           srvrTime,
			Regr:            pMmbRegId,
		}
		if err := db.Create(&mmbHoldPint).Error; err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "MmbHoldPintInq->Create", err)
			return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, ret
		}
		ret.HoldPint = mmbHoldPint.HoldPint
		ret.MmbHoldPintStCd = mmbHoldPint.MmbHoldPintStCd
	}

	return true, "", "", ret
}

// GetCartMmbHoldSposPint 카르텔 회원 보유 후원 포인트 수량 조회
// @Summary : cart_mmb_hold_spos_pint 에서 포인트 조회
// @Description :
func GetCartMmbHoldSposPint(db *gorm.DB, pMmbRegId string, pPintRegId string, pCartRegId string) (bool, string, string, bmlmafiapint.CartMmbHoldSposPintInfo) {

	// mmb_hold_pint 테이블에서 보유 포인트 조회
	var ret bmlmafiapint.CartMmbHoldSposPintInfo
	dbCartMmbHoldSposPint := db.Table("cart_mmb_hold_spos_pint cmhsp")
	dbCartMmbHoldSposPint = dbCartMmbHoldSposPint.Where("cmhsp.pint_reg_id = ? AND cmhsp.mmb_reg_id = ? AND cmhsp.cart_reg_id = ?", pPintRegId, pMmbRegId, pCartRegId)
	if err := dbCartMmbHoldSposPint.Find(&ret).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetCartMmbHoldSposPint->Find", err.Error(), fmt.Sprintf("pint_reg_id: %s", pPintRegId))
		return false, bcnmafiacommon.E001900002, bcnmafiacommon.E001900002Msg, ret
	}

	if dbCartMmbHoldSposPint.RowsAffected == 0 {
		srvrTime, _ := utility.GetSrvrTime(db)
		cartMmbHoldSposPint := dbmlmafiapint.CartMmbHoldSposPint{
			MmbRegId:     pMmbRegId,
			PintRegId:    pPintRegId,
			CartRegId:    pCartRegId,
			SposHoldPint: 0,
			Regdt:        srvrTime,
			Regr:         pMmbRegId,
		}
		if err := db.Create(&cartMmbHoldSposPint).Error; err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "MmbHoldPintInq->Create", err)
			return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, ret
		}
		ret.SposHoldPint = cartMmbHoldSposPint.SposHoldPint
	}

	return true, "", "", ret
}

// CrdtcrdPmtCan : [테스트용] 포인트 법정화폐 결제 취소
// @Summary :
// @Description :
func CrdtcrdPmtCan(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.CrdtcrdPmtCanReq) (bool, string, string) {

	// 포인트 조회
	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
	if err := dbPint.Find(&pint).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan->Find", err.Error())
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	if dbPint.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan", "pint is not unique, dbPint.RowsAffected: ", dbPint.RowsAffected)
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	// 완료된 포인트 충전 결제 정보 조회
	var cpltChagPmtInfo dbmlmafiapint.PintChagPmtInfo
	dbPintChagPmtInfo := db.Table("pint_chag_pmt_info pcpi")
	dbPintChagPmtInfo = dbPintChagPmtInfo.Where("pcpi.chag_pmt_no = ? AND pmt_st_cd = ?", pRequest.ChagPmtNo, bcnmafiacart.PmtStCompletePayment)
	if err := dbPintChagPmtInfo.Take(&cpltChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan->Take", err)
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	var mmbLegtPmtMetdInfo dbmlmafiapmt.MmbLegtPmtMetdInfo
	dbMmbLegtPmtMetdInfo := db.Table("mmb_legt_pmt_metd_info mlpmi")
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Where("mlpmi.pmt_metd_reg_id = ? AND mlpmi.pmt_metd_st_cd = ?", cpltChagPmtInfo.PmtMetdRegId, bcnmafiacommon.PmtMetdStCdUsing)
	if err := dbMmbLegtPmtMetdInfo.Take(&mmbLegtPmtMetdInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan->Take", err)
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	// mmb_hold_pint 테이블의 보유 포인트 조회
	ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPintInfo(db, pMmbInfo, cpltChagPmtInfo.MmbRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq->GetMmbHoldPintInfo", errCd, errMsg)
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	if mmbHoldPint.HoldPint < cpltChagPmtInfo.ChagPint {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan", fmt.Sprintf("[insufficient point balance] mmbHoldPintAmt: %v < canPintAmt: %v", mmbHoldPint.HoldPint, cpltChagPmtInfo.ChagPint))
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 포인트 사용 처리
	ok, err := PintUseProcWithTx(tx, pMmbInfo, mmbHoldPint.HoldPint, cpltChagPmtInfo.ChagPint, bcnmafiapint.PintUseCdChagCan, cpltChagPmtInfo.PintChagPmtRegId)
	if !ok {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan->PintUseProcWithTx", err.Error())
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	payAcsTkn, err := GetPGAcsTkn(pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan->GetPGAcsTkn", err)
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	// 성공된 결제건을 바탕으로 결제취소 로직에 사용될 payResForCancel 생성
	payResForCancel := utility.BillKeycommonRes{
		Content: &utility.BillKeyCommonContent{
			ID:      &cpltChagPmtInfo.PgTrscNo.String,
			Transeq: &cpltChagPmtInfo.LegtTrsnNo.String,
		},
	}

	ok, payCancelRes := VoidTransaction(payAcsTkn, pMmbInfo, decimal.NewFromInt(cpltChagPmtInfo.PmtAmt), payResForCancel)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan->VoidTransaction", err)
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	canclDt, _ := utility.GetSrvrTime(tx)
	cpltChagPmtInfo.PmtStCd = bcnmafiacart.PmtStRefdCplt // 환불완료
	cpltChagPmtInfo.PmtCancldt = sql.NullTime{Time: canclDt, Valid: true}
	cpltChagPmtInfo.LegtCanTrsnNo = sql.NullString{String: *payCancelRes.Content.TranSeq, Valid: true}
	if err := db.Updates(&cpltChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001900010, err.Error())
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	return true, "", ""
}

// PintUseProcWithTx
// @Summary :  '포인트사용코드'에 따라 포인트 사용 처리
// @Description : 외부에서 db.Begin()을 통해 생성된 구조체를 받아서 동작함. 오류 발생 시 해당 함수를 호출한 함수에서 Rollback() 호출 필요
// 1. pint_use 			-> 사용 데이터 생성
// 2. pint 				-> 사용 포인트 증가 (string Exec)
// 3. mmb_hold_pint 	-> 보유 포인트 감소 (string Exec)
func PintUseProcWithTx(tx *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbHoldPint int64, pUsePint int64, pPintUseCd string, pRelnKy string) (bool, error) {

	if strings.Compare(pPintUseCd, bcnmafiapint.PintUseCdSpos) == 0 {
		return false, errors.New("this func is not for sponsorship")
	}

	// 파라미터로 받은 gorm.DB 객체가 db.Begin()을 통해 생성된 트랜잭션인지 확인
	if committer, ok := tx.Statement.ConnPool.(gorm.TxCommitter); !ok || committer == nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintUseProcWithTx")
		return false, errors.New("param DB is not a tx instance")
	}

	var pintRegId string
	dbPintRegId := tx.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy).Find(&pintRegId)
	if err := dbPintRegId.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Find", err.Error())
		return false, errors.New("failed to find pint")
	}

	if dbPintRegId.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintUseProcWithTx", "pint is not unique, dbPint.RowsAffected: ", dbPintRegId.RowsAffected)
		return false, errors.New("failed to find pint")
	}

	// 1. pint_use 생성
	useTime, _ := utility.GetSrvrTime(tx)
	pintUse := dbmlmafiapint.PintUse{
		PintUseRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintUse, bcnmafiapint.SuffixRegId4),
		PintUseNo:    utility.MakeBizNumber(bcnmafiapint.PrefixNoPintUse, bcnmafiapint.SuffixNo18),
		PintRegId:    pintRegId,
		MmbRegId:     pMmbInfo.MmbRegId,
		PintUseStCd:  bcnmafiapint.PintUseStCdCplt,
		PintUsedy:    useTime,
		UsePint:      pUsePint,   // 사용포인트
		PintUseCd:    pPintUseCd, // 포인트사용코드
		RelnKy:       pRelnKy,    // 관련키 - 포인트사용코드와 일치하는 정보의 등록ID
	}

	if err := tx.Create(&pintUse).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Create", err.Error())
		return false, errors.New("failed to create pint_use")
	}

	// 2. pint '사용 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint
		SET tot_use_pint = tot_use_pint + ?
		WHERE pint_reg_id = ?`, pUsePint, pintRegId)
	if err := txPintUpdate.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Exec", err.Error())
		return false, errors.New("failed to update pint")
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Exec", fmt.Sprintf("txPintUpdate.RowsAffected: %d", txPintUpdate.RowsAffected))
		return false, errors.New("failed to update pint")
	}

	// 3. mmb_hold_pint '보유 포인트' 업데이트
	txMmbHoldPintUpdate := tx.Exec(`
		UPDATE mmb_hold_pint
		SET hold_pint = hold_pint - ?,
		    moddt = NOW(),
		    modifr = ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND hold_pint = ?`, pUsePint, sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}, pMmbInfo.MmbRegId, pintRegId, pMmbHoldPint)
	if err := txMmbHoldPintUpdate.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Exec", err.Error())
		return false, errors.New("failed to update mmb_hold_pint")
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txMmbHoldPintUpdate.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintUseProcWithTx->Exec", fmt.Sprintf("txMmbHoldPintUpdate.RowsAffected: %d", txMmbHoldPintUpdate.RowsAffected))
		return false, errors.New("failed to update mmb_hold_pint")
	}

	return true, nil
}

// PintAcmlProcWithTx
// @Summary :  '포인트적립코드'에 따라 포인트 적립 처리
// @Description : 외부에서 db.Begin()을 통해 생성된 구조체를 받아서 동작함. 오류 발생 시 해당 함수를 호출한 함수에서 Rollback() 호출 필요
// 1. pint_acml 		-> 적립 데이터 생성
// 2. pint 				-> 적립 포인트 증가 (string Exec)
// 3. mmb_hold_pint 	-> 보유 포인트 증가 (string Exec)
func PintAcmlProcWithTx(tx *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbHoldPint int64, pAcmlPint int64, pPintAcmlCd string, pRelnKy string) (bool, error) {

	if strings.Compare(pPintAcmlCd, bcnmafiapint.PintAcmlCdSpos) == 0 {
		return false, errors.New("this func is not for sponsorship")
	}

	// 파라미터로 받은 gorm.DB 객체가 db.Begin()을 통해 생성된 트랜잭션인지 확인
	if committer, ok := tx.Statement.ConnPool.(gorm.TxCommitter); !ok || committer == nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx")
		return false, errors.New("param DB is not a tx instance")
	}

	var pintRegId string
	dbPintRegId := tx.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy).Find(&pintRegId)
	if err := dbPintRegId.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx->Find", err.Error())
		return false, errors.New("failed to find pint")
	}

	if dbPintRegId.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintAcmlProcWithTx", "pint is not unique, dbPint.RowsAffected: ", dbPintRegId.RowsAffected)
		return false, errors.New("failed to find pint")
	}

	acmlTime, _ := utility.GetSrvrTime(tx)
	// 1. pintAcml '적립완료' 생성
	pintAcml := dbmlmafiapint.PintAcml{
		PintAcmlRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintAcml, bcnmafiapint.SuffixRegId4),
		PintAcmlNo:    utility.MakeBizNumber(bcnmafiapint.PrefixNoPintAcml, bcnmafiapint.SuffixNo18),
		MmbRegId:      pMmbInfo.MmbRegId,
		PintRegId:     pintRegId,
		PintAcmlStCd:  bcnmafiapint.PintAcmlStCdCplt,
		PintAcmlCd:    pPintAcmlCd, // 포인트적립코드
		AcmlPint:      pAcmlPint,   // 적립포인트
		RelnKy:        pRelnKy,     // 관련키
		PintAcmldt:    acmlTime,
	}

	if err := tx.Create(&pintAcml).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintAcmlProcWithTx->Create(&pintAcml)", err.Error())
		return false, errors.New("failed to create pint_acml")
	}

	// 3. pint '충전 포인트, 적립 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint 
		SET tot_acml_pint = tot_acml_pint + ?,
		    tot_chag_pint = tot_chag_pint + ? 
		WHERE pint_reg_id = ?`, pAcmlPint, pAcmlPint, pintRegId)
	if err := txPintUpdate.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintAcmlProcWithTx->Exec", err.Error())
		return false, errors.New("failed to update pint")
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintAcmlProcWithTx->Exec", fmt.Sprintf("txPintUpdate.RowsAffected: %d", txPintUpdate.RowsAffected))
		return false, errors.New("failed to update pint")
	}

	// 4. mmb_hold_pint '보유 포인트' 업데이트
	txMmbHoldPintUpdate := tx.Exec(`
		UPDATE mmb_hold_pint 
		SET hold_pint = hold_pint + ?,
		    moddt = NOW(),
		    modifr = ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND hold_pint = ?`, pAcmlPint, sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}, pMmbInfo.MmbRegId, pintRegId, pMmbHoldPint)
	if err := txMmbHoldPintUpdate.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintAcmlProcWithTx->Exec", err.Error())
		return false, errors.New("failed to update mmb_hold_pint")
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txMmbHoldPintUpdate.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintAcmlProcWithTx->Exec", fmt.Sprintf("txMmbHoldPintUpdate.RowsAffected: %d", txMmbHoldPintUpdate.RowsAffected))
		return false, errors.New("failed to update mmb_hold_pint")
	}

	return true, nil
}

// GetMmbHoldPintInfo
// @Summary : pint_use, pint_acml테이블의 데이터를 계산하여 mmb_hold_pint 와 일치하는지 판단 후 반환
// @Description :
func GetMmbHoldPintInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pTrgtMmbRegId string) (bool, string, string, bmlmafiapint.MmbHoldPintInfo) {

	// 한 종류의 포인트(불렛)만 존재하는 것으로 가정함
	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id, p.pint_nm").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy).Find(&pint)
	if err := dbPint.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbHoldPintInfo->Take", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, bmlmafiapint.MmbHoldPintInfo{}
	}

	if dbPint.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbHoldPintInfo", "pint is not unique, dbPint.RowsAffected: ", dbPint.RowsAffected)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, bmlmafiapint.MmbHoldPintInfo{}
	}

	// mmb_hold_pint 테이블의 보유 포인트 조회
	ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPint(db, pTrgtMmbRegId, pint.PintRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbHoldPintInfo->GetMmbHoldPint", errCd, errMsg)
		return false, errCd, errMsg, bmlmafiapint.MmbHoldPintInfo{}
	}

	// pint_acml 테이블의 '적립완료' 포인트 조회(후원, 출금거부 제외)
	ok, errCd, errMsg, acmlPintInfo := GetAcmlPintInfo(db, pTrgtMmbRegId, pint.PintRegId, "", getPintAcmlCdForMmbHoldPint())
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbHoldPintInfo->GetAcmlPintInfo", errCd, errMsg)
		return false, errCd, errMsg, bmlmafiapint.MmbHoldPintInfo{}
	}

	// pint_use 테이블의 '사용완료' 포인트 조회(후원정산 제외)
	ok, errCd, errMsg, usePintInfo := GetUsePintInfo(db, pTrgtMmbRegId, pint.PintRegId, "", getPintUseCdForMmbHoldPint())
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbHoldPintInfo->GetUsePintInfo", errCd, errMsg)
		return false, errCd, errMsg, bmlmafiapint.MmbHoldPintInfo{}
	}

	// 회원의 보유 포인트 검증
	calcMmbHoldPintAmt := acmlPintInfo.TotPintAmt - usePintInfo.TotPintAmt
	if mmbHoldPint.HoldPint != calcMmbHoldPintAmt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbHoldPintInfo", "incorrect point balance-> mmbHoldPintAmt: ", mmbHoldPint.HoldPint, " , totAcmlPint - totUsePint: ", calcMmbHoldPintAmt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbHoldPintInfo", "totAcmlPint: ", acmlPintInfo.TotPintAmt, acmlPintInfo.ComCdAndPintAmtList)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GetMmbHoldPintInfo", "totUsePint: ", usePintInfo.TotPintAmt, usePintInfo.ComCdAndPintAmtList)
		return false, bcnmafiacommon.E001900002, bcnmafiacommon.E001900002Msg, bmlmafiapint.MmbHoldPintInfo{}
	}

	mmbHoldPintInfo := bmlmafiapint.MmbHoldPintInfo{
		HoldPint:        mmbHoldPint.HoldPint,
		MmbHoldPintStCd: mmbHoldPint.MmbHoldPintStCd,
		PintNm:          pint.PintNm,
	}

	return true, "", "", mmbHoldPintInfo
}

// getPintAcmlCdForMmbHoldPint
// @Summary : 회원 보유 포인트 조회 시 사용될 '포인트적립코드' 목록 반환
// @Description : '후원'에 의한 적립을 제외한 포인트만 보유 포인트에 반영(+)
func getPintAcmlCdForMmbHoldPint() []string {
	return []string{
		bcnmafiapint.PintAcmlCdChag,     // 충전
		bcnmafiapint.PintAcmlCdEvnt,     // 이벤트
		bcnmafiapint.PintAcmlCdRefd,     // 환불
		bcnmafiapint.PintAcmlCdPintExch, // 포인트교환
	}
}

// getPintUseCdForMmbHoldPint
// @Summary : 회원 보유 포인트 조회 시 사용될 '포인트사용코드' 목록 반환
// @Description : '후원포인트정산'에 의한 사용을 제외한 포인트만 보유 포인트에 반영(-)
func getPintUseCdForMmbHoldPint() []string {
	return []string{
		bcnmafiapint.PintUseCdSscrpPlanPmt, // 구독플랜결제
		bcnmafiapint.PintUseCdSpos,         // 후원
		bcnmafiapint.PintUseCdEvntPtcn,     // 이벤트참여
		bcnmafiapint.PintUseCdSysAdj,       // 시스템조정
		bcnmafiapint.PintUseCdChagCan,      // 충전취소
		bcnmafiapint.PintUseCdPintExch,     // 포인트교환
		bcnmafiapint.PintUseCdNftPch,       // NFT 구매
	}
}

func VrfcIapTrsc(pMmbInfo bmlmafiamem.MmbInfo, pPurchaseId string, pProductId string) (*asapi.JWSTransaction, error) {

	// aws secrets manager에서 IAP private key 조회
	var iapSecret bmlmafiapint.InAppPurchaseKeyInfo
	smClient, err := awssdk.NewSecretsManagerClient()
	if err != nil {
		return nil, errors.Wrap(err, "NewSecretsManagerClient error")
	}

	value, err := smClient.GetSecretValue(bmlcommon.GetConfig().AppStoreKeyInfo.SecretName)
	if err != nil {
		return nil, errors.Wrap(err, "GetSecretValue error")
	}

	if err := json.Unmarshal([]byte(value), &iapSecret); err != nil {
		errCtx := errors.Errorf("err= %v, secretValue= %s", err, value)
		return nil, errors.Wrap(errCtx, "IAP 관련 AWS Secrets Unmarshal 실패")
	}

	decodedPk, err := base64.StdEncoding.DecodeString(iapSecret.IapPrivateKey)
	if err != nil {
		return nil, errors.Wrap(err, "iap private key 디코딩 실패")
	}

	appStoreClient := asapi.NewStoreClient(&asapi.StoreConfig{
		KeyContent: decodedPk,          // 앱스토어에서 생성한 private key
		BundleID:   iapSecret.BundleId, // 앱 번들 ID
		KeyID:      iapSecret.KeyId,    // private key의 식별자
		Issuer:     iapSecret.Issuer,   // private key를 생성한 발급자 ID
		Sandbox:    false,              // true 인 경우 Sandbox 엔드포인트로 요청 -> 실제 결제가 이루어지지 않음
	})

	var resp *asapi.TransactionInfoResponse

	// iOS 인앱구매 검증 시 Production 환경 -> Sandbox 환경 순서로 검증 시도(앱 심사 정책 반영)
	resp, err = appStoreClient.GetTransactionInfo(context.Background(), pPurchaseId)
	if err != nil {
		errCtx := errors.Errorf("err: %v, purchaseID: %s", err, pPurchaseId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "VrfcIapTrsc->GetTransactionInfo", errors.Wrap(errCtx, "iOS IAP Production 트랜잭션 조회 실패"))

		// 운영 환경에서 Production 트랜잭션 조회 실패 시 리턴
		if strings.Compare(bmlcommon.GetConfig().SystemMode, bcncommon.SystemModeReal) == 0 {
			return nil, errors.New("iOS IAP 트랜잭션 조회 실패")
		}

		// Sandbox 환경에 재시도
		appStoreClient.Token.Sandbox = true
		respFromSandbox, err := appStoreClient.GetTransactionInfo(context.Background(), pPurchaseId)
		if err != nil {
			errCtx := errors.Errorf("err: %v, purchaseID: %s", err, pPurchaseId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "VrfcIapTrsc->GetTransactionInfo", errors.Wrap(errCtx, "iOS IAP Sandbox 트랜잭션 조회 실패"))
			return nil, errors.New("iOS IAP 트랜잭션 조회 실패")
		}

		resp = respFromSandbox
	}

	transactionInfo, err := appStoreClient.ParseSignedTransaction(resp.SignedTransactionInfo)
	if err != nil {
		errCtx := errors.Errorf("err: %v, SignedTransactionInfo: %s", err, resp.SignedTransactionInfo)
		return nil, errors.Wrap(errCtx, "ParseSignedTransaction 오류")
	}

	// 트랜잭션ID와 요청정보의 PurchaseID를 비교 -> go-iap/appstore 라이브러리에서 제시한 검증 절차임
	if strings.Compare(transactionInfo.TransactionID, pPurchaseId) != 0 {
		errCtx := errors.Errorf("purchaseID from tx: %s, purchaseID from req: %s", transactionInfo.TransactionID, pPurchaseId)
		return nil, errors.Wrap(errCtx, "purchaseID 불일치")
	}

	// 트랜잭션의 ProductID와 파라미터로 받은 ProductID 비교
	if strings.Compare(transactionInfo.ProductID, pProductId) != 0 {
		errCtx := errors.Errorf("productID from tx: %s, productID from req: %s", transactionInfo.ProductID, pProductId)
		return nil, errors.Wrap(errCtx, "productId 불일치")
	}

	if transactionInfo.Environment != systemModeToAppStoreApiEnv[bmlcommon.GetConfig().SystemMode] {
		errCtx := errors.Errorf("environment from tx: %s, environment from system mode: %s", transactionInfo.Environment, systemModeToAppStoreApiEnv[bmlcommon.GetConfig().SystemMode])
		return nil, errors.Wrap(errCtx, "environment 불일치")
	}

	return transactionInfo, nil
}

func VrfcRcpt(pMmbInfo bmlmafiamem.MmbInfo, pEncRcptData string, pIapPriceId string) (string, error) {

	req := as.IAPRequest{ReceiptData: pEncRcptData}
	resp := as.IAPResponse{}

	succ := false
	defer func() {
		if !succ {
			errCtx := errors.Errorf("mmb_no: %s, iap_price_id: %s, req: %+v, resp: %+v", pMmbInfo.MmbNo, pIapPriceId, req, resp)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "VrfcRcpt", errors.Wrap(errCtx, "인앱 서버검증 실패"))
		}
	}()

	client := as.New()
	if err := client.Verify(context.Background(), req, &resp); err != nil {
		errCtx := errors.Errorf("err: %v", err)
		return "", errors.Wrap(errCtx, "/verifyReceipt 요청 실패")
	}

	if resp.Status != 0 {
		errCtx := errors.Errorf("[1/4] expected: 0, resp.Status: %v", resp.Status)
		return "", errors.Wrap(errCtx, "응답 상태코드 불일치")
	}

	// // IOS 앱 심사용 계정은 환경 검증(Production, Sandbox) 생략
	// if strings.Compare(pMmbInfo.MmbNo, "M6707404029393204117") != 0 {
	// 	if resp.Environment != systemModeToAppStoreEnv[bmlcommon.GetConfig().SystemMode] {
	// 		errCtx := errors.Errorf("[2/4] expected: %v, resp.Environment: %v", systemModeToAppStoreEnv[bmlcommon.GetConfig().SystemMode], resp.Environment)
	// 		return "", errors.Wrap(errCtx, "App 환경 불일치")
	// 	}
	// }

	if len(resp.Receipt.InApp) != 1 {
		errCtx := errors.Errorf("[3/4] expected: 1, len(resp.Receipt.InApp): %v", len(resp.Receipt.InApp))
		return "", errors.Wrap(errCtx, "Receipt 조회 실패")
	}

	iapPchInfo := resp.Receipt.InApp[0]
	if strings.Compare(iapPchInfo.ProductID, pIapPriceId) != 0 {
		errCtx := errors.Errorf("[4/4] productID from receipt: %v, productID from req: %v", iapPchInfo.ProductID, pIapPriceId)
		return "", errors.Wrap(errCtx, "상품명 불일치")
	}

	succ = true

	return iapPchInfo.TransactionID, nil
}

// 미완료 결제 건 조회 및 로깅용 구조체
type IapPchInfo struct {
	PintChagPmtRegId string    `json:"point_charg_payment_reg_id"` // 포인트충전결제등록ID
	MmbRegId         string    `json:"member_reg_id"`              // 회원등록ID
	PmtStCd          string    `json:"payment_state_code"`         // 결제상태코드
	IsdPmtStCd       string    `json:"inside_payment_state_code"`  // 내부결제상태코드
	PmtReqdt         time.Time `json:"payment_requestdate"`        // 결제요청일
}

func (i IapPchInfo) String() string {
	return fmt.Sprintf("iapPchInfo: PintChagPmtRegId=%s, MmbRegId=%s, PmtStCd=%s, IsdPmtStCd=%s, PmtReqdt=%v",
		i.PintChagPmtRegId, i.MmbRegId, i.PmtReqdt, i.IsdPmtStCd, i.PmtReqdt.Format(bcncommon.TimeFormatHHMMSEC))
}

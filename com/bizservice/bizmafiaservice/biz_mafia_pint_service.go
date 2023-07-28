package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiapint "bcapi/com/bizmodels/mafia/pint"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	dbmlmafiapmt "bcapi/database/dbmodels/mafia/pmt"
	"bcapi/lib/utility"
	"database/sql"
	"fmt"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"strconv"
	"strings"
)

// MmbHoldPintInq PINT-01-001 회원 보유 포인트 조회 요청
// @Summary : 보유 포인트(하트) 조회
// @Description : mmb_hold_pint의 보유량과 acml_pint, use_pint의 수량을 정산하여 비교함
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.MmbHoldPintInqReq
// @Return bool, string, string, bmlmafiapint.MmbHoldPintInqReply
func MmbHoldPintInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.MmbHoldPintInqReq) (bool, string, string, bmlmafiapint.MmbHoldPintInqReply) {

	var reply bmlmafiapint.MmbHoldPintInqReply

	// 한 종류의 포인트(하트)만 존재하는 것으로 가정함
	var pint dbmlmafiapint.Pint
	if err := db.Table("pint p").Where("p.pint_st_cd = ?", bcnmafiapint.PintStUse).Limit(1).Take(&pint).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq->Take", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	// mmb_hold_pint 테이블의 보유 포인트 조회
	ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPint(db, pMmbInfo.MmbRegId, pint.PintRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq->GetMmbHoldPint", errCd, errMsg)
		return false, errCd, errMsg, reply
	}

	// acml_pint 테이블의 '적립완료' 포인트 조회
	ok, errCd, errMsg, acmlPintInfo := GetAcmlPintInfo(db, pMmbInfo.MmbRegId, pint.PintRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq->GetAcmlPintInfo", errCd, errMsg)
		return false, errCd, errMsg, reply
	}

	// use_pint 테이블의 '사용완료' 포인트 조회
	ok, errCd, errMsg, usePintInfo := GetUsePintInfo(db, pMmbInfo.MmbRegId, pint.PintRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq->GetUsePintInfo", errCd, errMsg)
		return false, errCd, errMsg, reply
	}

	// 회원의 보유 포인트 검증
	calcMmbHoldPintAmt := acmlPintInfo.TotPintAmt - usePintInfo.TotPintAmt
	if mmbHoldPint.HoldPint != calcMmbHoldPintAmt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq", "incorrect point balance-> mmbHoldPintAmt: ", mmbHoldPint.HoldPint, " , totAcmlPint - totUsePint: ", calcMmbHoldPintAmt)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq", "totAcmlPint: ", acmlPintInfo.TotPintAmt, acmlPintInfo.ComCdAndPintAmtList)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq", "totUsePint: ", usePintInfo.TotPintAmt, usePintInfo.ComCdAndPintAmtList)
		return false, bcnmafiacommon.E001900002, bcnmafiacommon.E001900002Msg, reply
	}

	reply.HoldPint = strconv.Itoa(int(mmbHoldPint.HoldPint))
	reply.PintNm = pint.PintNm
	reply.PintNo = pint.PintRegNo

	return true, "", "", reply
}

// PintUnfyUtlzPtclInq PINT-01-002 포인트 통합 이용 내역 조회 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintUnfyUtlzPtclInqReq
// @Return bool, string, string, bmlmafiapint.PintUnfyUtlzPtclInqReply
func PintUnfyUtlzPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintUnfyUtlzPtclInqReq) (bool, string, string, bmlmafiapint.PintUnfyUtlzPtclInqReply) {

	var reply bmlmafiapint.PintUnfyUtlzPtclInqReply

	// 적립내역조회
	dbPintAcmls := db.Select(`
		pa.pint_acml_no AS PintAcmlNo,
		cci.com_cd AS PintAcmlCd,
		cci.com_cd_nm AS PintAcmlCdNm,
		pa.acml_pint AS AcmlPint,
		pa.pint_acmldt AS PintAcmldt,
		CASE
			WHEN pa.pint_acml_cd = 'PT00300001' THEN (SELECT CONCAT(cci.com_cd_nm, '/', cci2.com_cd_nm))
			WHEN pa.pint_acml_cd = 'PT00300004' THEN (SELECT CONCAT(c.cart_nm, ' ', cci.refn_value_1))
	   		ELSE cci.com_cd_nm
	    END AS PintAcmlDestn`)
	dbPintAcmls = dbPintAcmls.Table("pint_acml pa")
	dbPintAcmls = dbPintAcmls.Joins("JOIN pint p ON p.pint_reg_id = pa.pint_reg_id")
	dbPintAcmls = dbPintAcmls.Joins("JOIN (SELECT com_cd, com_cd_nm, refn_value_1 FROM com_cd_info WHERE use_yn = 'Y') cci ON cci.com_cd = pa.pint_acml_cd")
	dbPintAcmls = dbPintAcmls.Joins("LEFT OUTER JOIN spos s ON pa.reln_ky = s.spos_reg_id")
	dbPintAcmls = dbPintAcmls.Joins("LEFT OUTER JOIN cart c ON c.cart_reg_id = s.cart_reg_id")
	dbPintAcmls = dbPintAcmls.Joins("LEFT OUTER JOIN pint_chag_pmt_info pcpi ON pa.reln_ky = pcpi.pint_chag_pmt_reg_id")
	dbPintAcmls = dbPintAcmls.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE use_yn = 'Y') cci2 ON cci2.com_cd = pcpi.pmt_typ_cd")
	dbPintAcmls = dbPintAcmls.Where("p.pint_st_cd = ? AND pa.pint_acml_st_cd = ? AND pa.mmb_reg_id = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintAcmlStCdCplt, pMmbInfo.MmbRegId)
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
		pu.pint_usedy AS PintUsedy,
		CASE
			WHEN pu.pint_use_cd = 'PT00500001' THEN (SELECT CONCAT(c.cart_nm, ' ', cci.com_cd_nm))
			WHEN pu.pint_use_cd = 'PT00500002' THEN (SELECT CONCAT(c.cart_nm, ' ', cci.refn_value_1))
			WHEN pu.pint_use_cd = 'PT00500004' THEN cci.refn_value_1
			WHEN pu.pint_use_cd = 'PT00500005' THEN cci.refn_value_1
	   		ELSE cci.com_cd_nm
	    END AS PintUseDestn`)
	dbPintUses = dbPintUses.Table("pint_use pu")
	dbPintUses = dbPintUses.Joins("JOIN pint p ON p.pint_reg_id = pu.pint_reg_id")
	dbPintUses = dbPintUses.Joins("JOIN (SELECT com_cd, com_cd_nm, refn_value_1 FROM com_cd_info WHERE use_yn = 'Y') cci ON cci.com_cd = pu.pint_use_cd")
	dbPintUses = dbPintUses.Joins("LEFT OUTER JOIN spos s ON pu.reln_ky = s.spos_reg_id")
	dbPintUses = dbPintUses.Joins("LEFT OUTER JOIN cart c ON c.cart_reg_id = s.cart_reg_id")
	dbPintUses = dbPintUses.Where("p.pint_st_cd = ? AND pu.pint_use_st_cd = ? AND pu.mmb_reg_id = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintUseStCdCplt, pMmbInfo.MmbRegId)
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
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintPmtPtclListInqReq
// @Return bool, string, string, bmlmafiapint.PintPmtPtclListInqReply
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
	dbPintPmtPtcl = dbPintPmtPtcl.Where("p.pint_st_cd = ? AND pcpi.mmb_reg_id = ? AND pcpi.pmt_st_cd IN (?)", bcnmafiapint.PintStUse, pMmbInfo.MmbRegId, []string{bcnmafiacart.PmtStCompletePayment, bcnmafiacart.PmtStRefdReq, bcnmafiacart.PmtStRefdCplt})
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
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintPmtDtlsPtclInqReq
// @Return bool, string, string, bmlmafiapint.PintPmtDtlsPtclInqReply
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
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Where("p.pint_st_cd = ? AND pcpi.mmb_reg_id = ? AND pcpi.chag_pmt_no = ?", bcnmafiapint.PintStUse, pMmbInfo.MmbRegId, pRequest.ChagPmtNo)
	if err := dbPintPmtDtlsPtcl.Take(&reply).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintPmtDtlsPtclInq->Take", err.Error())
		return false, bcnmafiacommon.E001900005, bcnmafiacommon.E001900005Msg, reply
	}

	return true, "", "", reply
}

// PintChagInfoListInq PINT-02-001 포인트 충전 정보 목록 조회 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintChagInfoListInqReq
// @Return bool, string, string, bmlmafiapint.PintChagInfoListInqReply
func PintChagInfoListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintChagInfoListInqReq) (bool, string, string, bmlmafiapint.PintChagInfoListInqReply) {

	/*
		-------포인트 결제 정책-------
		1. Web, Mobile Web -> 신용카드
		2. App
			a) Android -> 신용카드
			b) IOS -> 인앱
	*/

	var reply bmlmafiapint.PintChagInfoListInqReply

	// 한 종류의 포인트(하트)만 존재하는 것으로 가정함
	var pint dbmlmafiapint.Pint
	if err := db.Table("pint p").Where("p.pint_st_cd = ?", bcnmafiapint.PintStUse).Limit(1).Take(&pint).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintChagInfoListInq->Take", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	// 포인트 충전 정보 조회
	dbPintChagInfo := db.Select(`
		pci.pint_chag_no,
		pci.chag_pint,
		pci.chag_pmt_amt,
		pci.iap_price_id`)
	dbPintChagInfo = dbPintChagInfo.Table("pint_chag_info pci")
	dbPintChagInfo = dbPintChagInfo.Where("pci.pint_reg_id = ? AND pci.use_yn = 'Y'", pint.PintRegId)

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

	if err := dbPintChagInfo.Scan(&reply.PintChagInfoList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintChagInfoListInq->Scan", err.Error())
		return false, bcnmafiacommon.E001900006, bcnmafiacommon.E001900006Msg, reply
	}

	if dbPintChagInfo.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintChagInfoListInq", "dbPintChagInfo.RowsAffected == 0")
		return false, bcnmafiacommon.E001900006, bcnmafiacommon.E001900006Msg, reply
	}

	reply.PintNo = pint.PintRegNo

	return true, "", "", reply
}

// PintLegtPch PINT-02-002 포인트 법정화폐 구매 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintLegtPchReq
// @Return bool, string, string, bmlmafiapint.PintLegtPchReply
func PintLegtPch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.PintLegtPchReq) (bool, string, string, bmlmafiapint.PintLegtPchReply) {

	var reply bmlmafiapint.PintLegtPchReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pRequest.Pin_No)
	if strings.Compare(pMmbInfo.PinNo, hashPinNo) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PintLegtPch", "incorrect pin number")
		return false, bcnmafiacommon.E001900007, bcnmafiacommon.E001900007Msg, bmlmafiapint.PintLegtPchReply{}
	}

	// 한 종류의 포인트(하트)만 존재하는 것으로 가정함
	var pint dbmlmafiapint.Pint
	if err := db.Table("pint p").Where("p.pint_st_cd = ? AND p.apcl_strdt <= NOW() AND apcl_enddt >= NOW()", bcnmafiapint.PintStUse).Limit(1).Take(&pint).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Take(&pint)", err.Error())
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
		PintChagRegId:    pintChagInfo.PintChagRegId,      // 충전정보의 등록 ID
		ChagPint:         pintChagInfo.ChagPint,           // 충전정보의 충전 포인트
		PmtAmt:           pintChagInfo.ChagPmtAmt,         // 충전정보의 충전 결제금액
		MbleOsCd:         pintChagInfo.MbleOsCd,           // 충전정보의 모바일 OS 코드
		PmtMetdRegId:     mmbLegtPmtMetdInfo.PmtMetdRegId, // 결제수단 등록 ID
		ItlmMmsCnt:       0,                               // 할부 개월수
		PmtTypCd:         bcnmafiacart.PmtTypCreditCard,   // 신용카드
		PmtReqdt:         srvrTime,                        // 결제요청일
		PmtStCd:          bcnmafiacart.PmtStPaying,        // 결제중 -> 결제완료 or 결제실패 업데이트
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
		GoodsName:    pintChagInfo.PintChagNm,          // 상품명 	 ex) 100 하트
		Payload:      pintChagPmtInfo.PintChagPmtRegId, // 가맹점데이터 ex) PC20230102010203aBc1
		Installment:  "0",                              // 할부개월수
		ProductType:  1,                                // 1: 디지털컨텐츠
		TestPay:      useConfig.PgTestYn,               // Y인 경우 추후 결제 취소됨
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

	// 1. pintAcml '적립완료' 생성
	pintAcml := dbmlmafiapint.PintAcml{
		PintAcmlRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintAcml, bcnmafiapint.SuffixRegId4),
		PintAcmlNo:    utility.MakeBizNumber(bcnmafiapint.PrefixNoPintAcml, bcnmafiapint.SuffixNo18),
		MmbRegId:      pMmbInfo.MmbRegId,
		PintRegId:     pintChagInfo.PintRegId,
		PintAcmlCd:    bcnmafiapint.PintAcmlCdChag,   // 충전
		PintAcmlStCd:  bcnmafiapint.PintAcmlStCdCplt, // 적립완료
		AcmlPint:      pintChagInfo.ChagPint,
		PintAcmldt:    srvrTime,
		RelnKy:        pintChagPmtInfo.PintChagPmtRegId,
	}

	if err := tx.Create(&pintAcml).Error; err != nil {
		isCompl = false
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Create(&pintAcml)", err.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	// 2. pintChagPmtInfo '결제완료' 업데이트, PG 정보는 결제성공 직후 업데이트됨
	pintChagPmtInfo.PmtStCd = bcnmafiacart.PmtStCompletePayment
	if err := tx.Updates(&pintChagPmtInfo).Error; err != nil {
		isCompl = false
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Create(&pintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	// 3. pint '충전 포인트, 적립 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint 
		SET tot_acml_pint = tot_acml_pint + ?,
		    tot_chag_pint = tot_chag_pint + ? 
		WHERE pint_reg_id = ?`, pintChagPmtInfo.ChagPint, pintChagPmtInfo.ChagPint, pint.PintRegId)
	if err := txPintUpdate.Error; err != nil {
		isCompl = false
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Exec", err.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		isCompl = false
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Exec", "txPintUpdate.RowsAffected != 1")
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	// 4. mmb_hold_pint '보유 포인트' 업데이트
	txMmbHoldPintUpdate := tx.Exec(`
		UPDATE mmb_hold_pint 
		SET hold_pint = hold_pint + ?,
		    moddt = NOW(),
		    modifr = ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND hold_pint = ?`, pintChagPmtInfo.ChagPint, sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}, pMmbInfo.MmbRegId, pint.PintRegId, mmbHoldPint.HoldPint)
	if err := txMmbHoldPintUpdate.Error; err != nil {
		isCompl = false
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Exec", err.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txMmbHoldPintUpdate.RowsAffected != 1 {
		isCompl = false
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Exec", "txMmbHoldPintUpdate.RowsAffected != 1")
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		isCompl = false
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	isCompl = true
	reply.ChagPint = strconv.Itoa(int(pintChagInfo.ChagPint))
	reply.ChagPmtAmt = strconv.Itoa(int(pintChagInfo.ChagPmtAmt))

	return true, "", "", reply
}

// GetUsePintInfo
// @Summary : 사용완료 상태의 포인트사용정보를 반환
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pPintRegId string, pContainStCdInProgress bool
// @Return bool, string, string, bmlmafiapint.PintUtlzRcrd
func GetUsePintInfo(db *gorm.DB, pMmbRegId string, pPintRegId string) (bool, string, string, bmlmafiapint.PintUtlzRcrd) {

	var ret bmlmafiapint.PintUtlzRcrd

	suqQueryComCdList := db.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("com_cd_grp_id = ? AND use_yn = 'Y'", bcnmafiapint.CdGrpPintUse)
	dbUsePintInfo := db.Select(`
		cci.com_cd AS ComCd,
		cci.com_cd_nm AS ComCdNm,
		SUM(pu.use_pint) AS PintAmt`)
	dbUsePintInfo = dbUsePintInfo.Table("pint_use pu")
	dbUsePintInfo = dbUsePintInfo.Joins("JOIN (?) cci ON pu.pint_use_cd = cci.com_cd", suqQueryComCdList)
	dbUsePintInfo = dbUsePintInfo.Where("pu.pint_reg_id = ? AND pu.mmb_reg_id = ? AND pu.pint_use_st_cd = ?", pPintRegId, pMmbRegId, bcnmafiapint.PintUseStCdCplt)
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
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pPintRegId string, pContainStCdInProgress bool
// @Return bool, string, string, bmlmafiapint.PintUtlzRcrd
func GetAcmlPintInfo(db *gorm.DB, pMmbRegId string, pPintRegId string) (bool, string, string, bmlmafiapint.PintUtlzRcrd) {

	var ret bmlmafiapint.PintUtlzRcrd

	suqQueryComCdList := db.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("com_cd_grp_id = ? AND use_yn = 'Y'", bcnmafiapint.CdGrpPintAcml)
	dbUsePintInfo := db.Select(`
		cci.com_cd AS ComCd,
		cci.com_cd_nm AS ComCdNm,
		SUM(pa.acml_pint) AS PintAmt`)
	dbUsePintInfo = dbUsePintInfo.Table("pint_acml pa")
	dbUsePintInfo = dbUsePintInfo.Joins("JOIN (?) cci ON pa.pint_acml_cd = cci.com_cd", suqQueryComCdList)
	dbUsePintInfo = dbUsePintInfo.Where("pa.pint_reg_id = ? AND pa.mmb_reg_id = ? AND pa.pint_acml_st_cd = ?", pPintRegId, pMmbRegId, bcnmafiapint.PintAcmlStCdCplt)
	dbUsePintInfo = dbUsePintInfo.Group("cci.com_cd")
	if err := dbUsePintInfo.Scan(&ret.ComCdAndPintAmtList).Error; err != nil {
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
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pPintRegId string, pContainStCdInProgress bool
// @Return bool, string, string, bmlmafiapint.PintUtlzRcrd
func GetMmbHoldPint(db *gorm.DB, pMmbRegId string, pPintRegId string) (bool, string, string, bmlmafiapint.MmbHoldPint) {

	// mmb_hold_pint 테이블에서 보유 포인트 조회
	var ret bmlmafiapint.MmbHoldPint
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
		ret.MmbRegId = mmbHoldPint.MmbRegId
		ret.HoldPint = mmbHoldPint.HoldPint
		ret.MmbHoldPintStCd = mmbHoldPint.MmbHoldPintStCd
	}

	return true, "", "", ret
}

// CrdtcrdPmtCan : [테스트용] 포인트 법정화폐 결제 취소
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.CrdtcrdPmtCanReq
// @Return bool, string, string
func CrdtcrdPmtCan(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiapint.CrdtcrdPmtCanReq) (bool, string, string) {

	// 한 종류의 포인트(하트)만 존재하는 것으로 가정함
	var pint dbmlmafiapint.Pint
	if err := db.Table("pint p").Where("p.pint_st_cd = ?", bcnmafiapint.PintStUse).Limit(1).Take(&pint).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan->Take", err.Error())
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
	ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPint(db, cpltChagPmtInfo.MmbRegId, pint.PintRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbHoldPintInq->Take", errCd, errMsg)
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	if mmbHoldPint.HoldPint < cpltChagPmtInfo.ChagPint {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan", fmt.Sprintf("[insufficient point balance] mmbHoldPintAmt: %v < canPintAmt: %v", mmbHoldPint.HoldPint, cpltChagPmtInfo.ChagPint))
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

	/*
		1. pint_chag_pmt_info 	-> 상태코드[환불완료], PG응답 업데이트
		2. pint_use 			-> 사용 데이터 생성
		3. pint 				-> 사용 포인트 증가 (string Exec)
		4. mmb_hold_pint 		-> 보유 포인트 감소 (string Exec)
	*/
	ok, payCancelRes := VoidTransaction(payAcsTkn, pMmbInfo, decimal.NewFromInt(cpltChagPmtInfo.PmtAmt), payResForCancel)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CrdtcrdPmtCan->VoidTransaction", err)
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	canclDt, _ := utility.GetSrvrTime(db)
	cpltChagPmtInfo.PmtStCd = bcnmafiacart.PmtStRefdInProgress // 환불중
	cpltChagPmtInfo.PmtCancldt = sql.NullTime{Time: canclDt, Valid: true}
	cpltChagPmtInfo.LegtCanTrsnNo = sql.NullString{String: *payCancelRes.Content.TranSeq, Valid: true}
	if err := db.Updates(&cpltChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001900010, err.Error())
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. pint_chag_pmt_info '환불완료' 업데이트
	cpltChagPmtInfo.PmtStCd = bcnmafiacart.PmtStRefdCplt // 환불완료
	if err := tx.Updates(&cpltChagPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001900010, err.Error())
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	useTime, _ := utility.GetSrvrTime(db)

	// 2. pint_use '충전취소' 생성
	pintUse := dbmlmafiapint.PintUse{
		PintUseRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintUse, bcnmafiapint.SuffixRegId4),
		PintUseNo:    utility.MakeBizNumber(bcnmafiapint.PrefixNoPintUse, bcnmafiapint.SuffixNo18),
		PintRegId:    pint.PintRegId,
		MmbRegId:     cpltChagPmtInfo.MmbRegId,
		UsePint:      cpltChagPmtInfo.ChagPint,
		PintUseCd:    bcnmafiapint.PintUseCdChagCan,
		PintUseStCd:  bcnmafiapint.PintUseStCdCplt,
		PintUsedy:    useTime,
		RelnKy:       cpltChagPmtInfo.PintChagPmtRegId,
	}

	if err := tx.Create(&pintUse).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Create", err.Error())
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	// 3. pint '사용 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint
		SET tot_use_pint = tot_use_pint + ?
		WHERE pint_reg_id = ?`, cpltChagPmtInfo.ChagPint, pint.PintRegId)
	if err := txPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Exec", err.Error())
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Exec", "txPintUpdate.RowsAffected != 1")
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	// 4. mmb_hold_pint '보유 포인트' 업데이트
	txMmbHoldPintUpdate := tx.Exec(`
		UPDATE mmb_hold_pint
		SET hold_pint = hold_pint - ?,
		    moddt = NOW(),
		    modifr = ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND hold_pint = ?`, cpltChagPmtInfo.ChagPint, sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}, pMmbInfo.MmbRegId, pint.PintRegId, mmbHoldPint.HoldPint)
	if err := txMmbHoldPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Exec", err.Error())
		return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txMmbHoldPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Exec", "txMmbHoldPintUpdate.RowsAffected != 1")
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

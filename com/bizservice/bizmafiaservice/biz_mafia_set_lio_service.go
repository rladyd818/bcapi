package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiaset "bcapi/com/bizmodels/mafia/set"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	dbmlmafiaspo "bcapi/database/dbmodels/mafia/spo"
	"bcapi/lib/utility"
	"fmt"
	"math"
	"strings"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// SposSttlPtclListInq : 후원 정산 내역 목록 조회
// @Summary :
// @Description :
func SposSttlPtclListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaset.SposSttlPtclListInqReq) (bool, string, string, bmlmafiaset.SposSttlPtclListInqReply) {
	var reply bmlmafiaset.SposSttlPtclListInqReply

	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg(), reply
	}

	dbSposSttlPtcl := db.Select(`
		cmsra.pint_rcv_apc_no,
		cmsra.rcv_sche_amt,
		cmsra.rcv_apc_pint,
		DATE_FORMAT(cmsra.rcv_apcdt, '%Y.%m.%d %T') as rcv_apcdt,
		DATE_FORMAT(cmsra.rcv_cpldt, '%Y.%m.%d %T') as rcv_cpldt,
		cmsra.finco_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cmsra.finco_cd AND use_yn = 'Y') AS finco_nm,
		cmsra.fin_info,
		cmsra.fin_ownr_nm,
		cmsra.rcv_st_cd,
		CASE
			WHEN cmsra.rcv_st_cd = 'SE00600004' THEN (SELECT CONCAT(cci.com_cd_nm, '/', cci.refn_value_1))
	   		ELSE cci.com_cd_nm
	    END AS RcvStNm`)
	dbSposSttlPtcl = dbSposSttlPtcl.Table("cart_mmb_spos_rcv_apc cmsra")
	dbSposSttlPtcl = dbSposSttlPtcl.Joins("JOIN cart c ON c.cart_reg_id = cmsra.cart_reg_id")
	dbSposSttlPtcl = dbSposSttlPtcl.Joins("JOIN com_cd_info cci ON cci.com_cd = cmsra.rcv_st_cd")
	dbSposSttlPtcl = dbSposSttlPtcl.Where("cmsra.mmb_reg_id = ? AND YEAR(cmsra.rcv_apcdt) = ?", pMmbInfo.MmbRegId, pRequest.RcvApcYear)
	if len(pRequest.RcvStCd) != 0 {
		dbSposSttlPtcl = dbSposSttlPtcl.Where("cmsra.rcv_st_cd = ?", pRequest.RcvStCd)
	}

	dbSposSttlPtcl = dbSposSttlPtcl.Order("cmsra.rcv_apcdt DESC")
	if err := dbSposSttlPtcl.Scan(&reply.SposSttlPtclList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlPtclListInq->Scan(&reply.SposSttlPtclList)", err.Error())
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg, reply
	}

	if len(reply.SposSttlPtclList) == 0 {
		reply.SposSttlPtclList = make([]bmlmafiaset.SposSttlPtcl, 0)
	}

	return true, "", "", reply
}

// SposSttlDtlsInfoInq : 후원 정산 상세 정보 조회
// @Summary :
// @Description :
func SposSttlDtlsInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaset.SposSttlDtlsInfoInqReq) (bool, string, string, bmlmafiaset.SposSttlDtlsInfoInqReply) {
	var reply bmlmafiaset.SposSttlDtlsInfoInqReply

	cartNEntyV110, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg(), reply
	}

	dbSposSttlDtls := db.Select(`
		DATE_FORMAT(cmsra.rcv_apcdt, '%Y.%m.%d %T') as rcv_apcdt,
		DATE_FORMAT(cmsra.rcv_cpldt, '%Y.%m.%d %T') as rcv_cpldt,
		cmsra.finco_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cmsra.finco_cd AND use_yn = 'Y') AS finco_nm,
		cmsra.fin_info,
		cmsra.fin_ownr_nm,
		cmsra.rcv_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cmsra.rcv_st_cd AND use_yn = 'Y') AS rcv_st_nm,
		cmsra.rcv_apc_pint,
		cmsra.pint_cvs_amt,
		cmsra.spos_comm_rt,
		cmsra.spos_comm,
		cmsra.vat as adtx,
		cmsra.rcv_comm AS WdrwComm,
		cmsra.rcv_sche_amt`)
	dbSposSttlDtls = dbSposSttlDtls.Table("cart_mmb_spos_rcv_apc cmsra")
	dbSposSttlDtls = dbSposSttlDtls.Where("cmsra.mmb_reg_id = ? AND cmsra.pint_rcv_apc_no = ?", pMmbInfo.MmbRegId, pRequest.PintRcvApcNo)
	if err := dbSposSttlDtls.Take(&reply).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlDtlsInfoInq->Take(&reply)", err.Error())
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg, reply
	}

	reply.CartNm = cartNEntyV110.CartNm
	reply.AdtxRt = "3.3"

	return true, "", "", reply
}

// SposSttlApc : 후원 정산 신청
// @Summary :
// @Description :
func SposSttlApc(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaset.SposSttlApcReq) (bool, string, string, bmlmafiaset.SposSttlApcReply) {
	var reply bmlmafiaset.SposSttlApcReply

	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pRequest.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SposSttlApc --> db.Take", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100014)
		return false, bcnmafiacommon.E002100014, bcnmafiacommon.E002100014Msg, reply
	}

	cartNEntyV110, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg(), reply
	}

	/*
		후원 정산 신청 조건
		1. 본인인증 완료
		2. 금융정보 등록
		3. 최소수량 이상 신청(500개)
		4. 진행 중인 후원 정산 없음
	*/

	if strings.Compare(pMmbInfo.CphoneSefCertYn, "Y") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SposSttlApc", fmt.Sprintf("CphoneSefCertYn: %s", pMmbInfo.CphoneSefCertYn))
		return false, bcnmafiacommon.E002100504, bcnmafiacommon.E002100504Msg, reply
	}

	// 금융정보 검증
	var isCorrectFinInfo bool
	dbIsCorrectFinInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM mmb_sttl_fin_info
			WHERE mmb_reg_id = ? AND use_yn = 'Y' AND finco_cd = ? AND fin_info = ? AND fin_ownr_nm = ?
		)
	`, pMmbInfo.MmbRegId, pRequest.FincoCd, pRequest.FinInfo, pRequest.FinOwnrNm)
	dbIsCorrectFinInfo = dbIsCorrectFinInfo.Take(&isCorrectFinInfo)
	if err := dbIsCorrectFinInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc-->Take(&isCorrectFinInfo)")
		return false, bcnmafiacommon.E002100503, bcnmafiacommon.E002100503Msg, reply
	}

	// 요청으로 들어온 금융정보와 쿼리결과가 다를 때
	if !isCorrectFinInfo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc", fmt.Sprintf("isCorrectFinInfo: %s", isCorrectFinInfo))
		return false, bcnmafiacommon.E002100004, bcnmafiacommon.E002100004Msg, reply
	}

	if pRequest.SttlApcQnt < 500 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc", fmt.Sprintf("pRequest.SttlApcQnt(%d) < 500", pRequest.SttlApcQnt))
		return false, bcnmafiacommon.E002100505, bcnmafiacommon.E002100505Msg, reply
	}

	// 진행 중인 후원 정산 신청 건이 있는지 조회
	var cartSposRcvApcRegId string
	dbSposRcvApcInProgress := db.Select("cmsra.cart_spos_rcv_apc_reg_id")
	dbSposRcvApcInProgress = dbSposRcvApcInProgress.Table("cart_mmb_spos_rcv_apc cmsra")
	dbSposRcvApcInProgress = dbSposRcvApcInProgress.Where("cmsra.mmb_reg_id = ? AND cmsra.cart_reg_id = ?", pMmbInfo.MmbRegId, cartNEntyV110.CartRegId)
	dbSposRcvApcInProgress = dbSposRcvApcInProgress.Where("cmsra.rcv_st_cd IN (?)", []string{bcnmafiacart.RcdStCdInApc, bcnmafiacart.RcdStCdInProc})
	if err := dbSposRcvApcInProgress.Find(&cartSposRcvApcRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc->Find(&cartSposRcvApcRegId)", err.Error())
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg, reply
	}

	// 진행 중인 신청 건이 존재하는 경우 신청 불가능
	if dbSposRcvApcInProgress.RowsAffected != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SposSttlApc", fmt.Sprintf("sposRcvApc is already exist: %s", cartSposRcvApcRegId))
		return false, bcnmafiacommon.E002100502, bcnmafiacommon.E002100502Msg, reply
	}

	// 회원 보유 후원 포인트 조회
	ok, errCd, errMsg, cartMmbHoldSposPint := GetCartMmbHoldSposPintInfo(db, pMmbInfo, pMmbInfo.MmbRegId, cartNEntyV110.CartRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc->GetCartMmbHoldSposPintInfo", "failed to get spos pint")
		return false, errCd, errMsg, reply
	}

	if cartMmbHoldSposPint.SposHoldPint < pRequest.SttlApcQnt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "SposSttlApc", fmt.Sprintf("insufficient point balance, SposHoldPint: %d < SttlApcQnt: %d", cartMmbHoldSposPint.SposHoldPint, pRequest.SttlApcQnt))
		return false, errCd, errMsg, reply
	}

	// 포인트 조회
	var pint dbmlmafiapint.Pint
	dbPintCvsAmt := db.Select("p.pint_cvs_amt, p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy).Find(&pint)
	if err := dbPintCvsAmt.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc->Find(&pint)", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	if dbPintCvsAmt.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc", "pint is not unique, dbPintCvsAmt.RowsAffected: ", dbPintCvsAmt.RowsAffected)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	/*
		프론트에서 정산신청 수량에 따라 계산된 [정산신청 환산금액, 후원 수수료, 부가세, 출금수수료, 최종정산금액] 을 검증함
	*/

	var (
		vrfcInfo    = bmlmafiaset.SposSttlAmtVrfcInfo{}
		reqVrfcInfo = bmlmafiaset.SposSttlAmtVrfcInfo{}
	)

	_ = utility.RecastStruct(pRequest, &reqVrfcInfo) // 요청정보 recasting

	// 0. 정산신청 수량
	vrfcInfo.SttlApcQnt = pRequest.SttlApcQnt

	// 1. 정산신청 환산금액 = 신청 수량 * 포인트 환산금액
	vrfcInfo.SttlApcCvsAmt = vrfcInfo.SttlApcQnt * pint.PintCvsAmt

	// 2. 후원 수수료 = 환산 금액 * 카르텔 포인트 출금 수수료 율
	vrfcInfo.SposComm = vrfcInfo.SttlApcCvsAmt * cartNEntyV110.PintWdrwCommRt.BigInt().Int64() / 100

	// 3. 부가세 = 환산 금액 * 0.033
	vrfcInfo.Vat = int64(math.Floor(float64(vrfcInfo.SttlApcCvsAmt) * 0.033)) // 신청 단위가 100개이므로 소수점이 발생하지 않음

	// 4. 출금 수수료 = 1000
	vrfcInfo.WdrwComm = 1000

	// 5. 최종정산금액 = 정산신청 환산금액 - 후원 수수료 - 부가세 - 출금 수수료
	vrfcInfo.LstSttlAmt = vrfcInfo.SttlApcCvsAmt - vrfcInfo.SposComm - vrfcInfo.Vat - vrfcInfo.WdrwComm

	if vrfcInfo.LstSttlAmt != pRequest.LstSttlAmt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc->LstSttlAmt not equals", fmt.Sprintf("my verification: %#v || req verification %#v", vrfcInfo, reqVrfcInfo))
		return false, bcnmafiacommon.E002100503, bcnmafiacommon.E002100503Msg, reply
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. cart_mmb_spos_rcv_apc '카르텔 회원 후원 입금 신청' 생성
	srvrTime, _ := utility.GetSrvrTime(db)
	cartMmbSposRcvApc := dbmlmafiaspo.CartMmbSposRcvApc{
		CartSposRcvApcRegId: utility.MakeBizID(bcnmafiacart.PrefixRegIdCartSposRcvApc, bcnmafiacart.SuffixRegIdCartSposRcvApc),
		CartRegId:           cartNEntyV110.CartRegId,
		MmbRegId:            pMmbInfo.MmbRegId,
		PintRegId:           pint.PintRegId,
		PintRcvApcNo:        utility.MakeBizNumber(bcnmafiacart.PrefixPintRcvApc, bcnmafiacart.SuffixNo18),
		RcvStCd:             bcnmafiacart.RcdStCdInApc,
		RcvApcdt:            srvrTime,
		RcvApcPint:          pRequest.SttlApcQnt,
		PintCvsAmt:          pRequest.SttlApcCvsAmt,
		SposCommRt:          cartNEntyV110.PintWdrwCommRt,
		SposComm:            vrfcInfo.SposComm,
		SposCommExclAmt:     vrfcInfo.SttlApcCvsAmt - vrfcInfo.SposComm,
		VatRt:               decimal.NewFromFloat(3.3),
		Vat:                 vrfcInfo.Vat,
		RcvComm:             vrfcInfo.WdrwComm,
		RcvScheAmt:          vrfcInfo.LstSttlAmt,
		FincoCd:             pRequest.FincoCd,
		FinInfo:             pRequest.FinInfo,
		FinOwnrNm:           pRequest.FinOwnrNm,
		RcvAmt:              0, // 실제 입금 완료 후 업데이트됨
	}

	if err := tx.Create(&cartMmbSposRcvApc).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc->Commit Error", err.Error())
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg, reply
	}

	// 2. pint_use '후원 포인트 정산' 생성
	pintUse := dbmlmafiapint.PintUse{
		PintUseRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintUse, bcnmafiapint.SuffixRegId4),
		PintUseNo:    utility.MakeBizNumber(bcnmafiapint.PrefixNoPintUse, bcnmafiapint.SuffixNo18),
		PintRegId:    pint.PintRegId,
		MmbRegId:     pMmbInfo.MmbRegId, // 후원자
		UsePint:      pRequest.SttlApcQnt,
		PintUseCd:    bcnmafiapint.PintUseCdSposPintSttl, // 후원 포인트 정산
		PintUseStCd:  bcnmafiapint.PintUseStCdCplt,       // 사용완료
		CartRegId:    cartNEntyV110.CartRegId,
		PintUsedy:    srvrTime,
		RelnKy:       cartMmbSposRcvApc.CartSposRcvApcRegId,
	}

	if err := tx.Create(&pintUse).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc->Create(&pintUse)", err.Error())
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg, reply
	}

	// 3. pint '사용 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint 
		SET tot_use_pint = tot_use_pint + ? 
		WHERE pint_reg_id = ? AND pint_dv_cd = ?`, pRequest.SttlApcQnt, pint.PintRegId, bcnmafiapint.PintDvCdPy)
	if err := txPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc->Exec", err.Error())
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg, reply
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc", "txPintUpdate.RowsAffected != 1")
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg, reply
	}

	// 4. cart_mmb_hold_spos_pint '후원 포인트' 업데이트
	txCartMmbHoldSposPintUpdate := tx.Exec(`
		UPDATE cart_mmb_hold_spos_pint 
		SET spos_hold_pint = spos_hold_pint - ?
		WHERE spos_hold_pint >= ? AND mmb_reg_id = ? AND pint_reg_id = ? AND cart_reg_id = ? AND spos_hold_pint = ?`,
		pRequest.SttlApcQnt, pRequest.SttlApcQnt, pMmbInfo.MmbRegId, pint.PintRegId, cartNEntyV110.CartRegId, cartMmbHoldSposPint.SposHoldPint)
	if err := txCartMmbHoldSposPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc->Exec", err.Error())
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg, reply
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txCartMmbHoldSposPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc", "txCartMmbHoldSposPintUpdate.RowsAffected != 1")
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg, reply
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApc->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg, reply
	}

	reply.CartNm = cartNEntyV110.CartNm
	reply.SttlApcQnt = pRequest.SttlApcQnt
	reply.SttlApcCvsAmt = pRequest.SttlApcCvsAmt
	reply.SposComm = pRequest.SposComm
	reply.Vat = pRequest.Vat
	reply.WdrwComm = pRequest.WdrwComm
	reply.LstSttlAmt = pRequest.LstSttlAmt

	return true, "", "", reply
}

// SposSttlApcCan : 후원 정산 신청 취소
// @Summary :
// @Description :
func SposSttlApcCan(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaset.SposSttlApcCanReq) (bool, string, string) {

	cartNEntyV110, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	// 후원 입금 신청 건 조회
	var cartMmbSposRcvApc dbmlmafiaspo.CartMmbSposRcvApc
	dbSposRcvApc := db.Select(`cmsra.cart_spos_rcv_apc_reg_id, cmsra.rcv_apc_pint, cmsra.rcv_st_cd`)
	dbSposRcvApc = dbSposRcvApc.Table("cart_mmb_spos_rcv_apc cmsra")
	dbSposRcvApc = dbSposRcvApc.Where("cmsra.mmb_reg_id = ? AND cmsra.cart_reg_id = ? AND cmsra.pint_rcv_apc_no = ?", pMmbInfo.MmbRegId, cartNEntyV110.CartRegId, pRequest.PintRcvApcNo)
	if err := dbSposRcvApc.Find(&cartMmbSposRcvApc).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan->Find(&cartMmbSposRcvApc)", err.Error())
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg
	}

	// "입금 신청 중"인 경우 만 취소 가능
	if strings.Compare(cartMmbSposRcvApc.RcvStCd, bcnmafiacart.RcdStCdInApc) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan->Find(&cartSposRcvApcRegId)")
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg
	}

	// 포인트 조회
	var pint dbmlmafiapint.Pint
	dbPintCvsAmt := db.Select("p.pint_reg_id, p.pint_cvs_amt").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy).Find(&pint)
	if err := dbPintCvsAmt.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan->Find", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg
	}

	if dbPintCvsAmt.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan", "pint is not unique, dbPintCvsAmt.RowsAffected: ", dbPintCvsAmt.RowsAffected)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg
	}

	// 롤백용 회원 보유 후원 포인트 조회
	ok, errCd, errMsg, cartMmbHoldSposPint := GetCartMmbHoldSposPintInfo(db, pMmbInfo, pMmbInfo.MmbRegId, cartNEntyV110.CartRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan->GetCartMmbHoldSposPintInfo", "failed to get spos pint")
		return false, errCd, errMsg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. cart_mmb_spos_rcv_apc 취소 업데이트
	dbSttlRcvApcUpdate := tx.Exec(`
		UPDATE cart_mmb_spos_rcv_apc
		SET rcv_st_cd = 'SE00600004', rcv_rejdt = ?, rcv_rej_rsn = '후원 정산 신청 취소 요청', moddt = ?
		WHERE rcv_st_cd = 'SE00600001' AND cart_spos_rcv_apc_reg_id = ?
	`, srvrTime, srvrTime, cartMmbSposRcvApc.CartSposRcvApcRegId)
	if err := dbSttlRcvApcUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan->Find(&cartSposRcvApcRegId)")
		return false, bcnmafiacommon.E002100501, bcnmafiacommon.E002100501Msg
	}

	if dbSttlRcvApcUpdate.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan-->tx.Exec result 0")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100005)
		return false, bcnmafiacommon.E002100005, bcnmafiacommon.E002100005Msg
	}

	// 2. pint_acml '출금거부' 생성
	pintAcml := dbmlmafiapint.PintAcml{
		PintAcmlRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintAcml, bcnmafiapint.SuffixRegId4),
		PintAcmlNo:    utility.MakeBizNumber(bcnmafiapint.PrefixNoPintAcml, bcnmafiapint.SuffixNo18),
		MmbRegId:      pMmbInfo.MmbRegId,
		PintRegId:     pint.PintRegId,
		PintAcmlCd:    bcnmafiapint.PintAcmlCdWdrwRej, // 출금거부
		PintAcmlStCd:  bcnmafiapint.PintAcmlStCdCplt,
		PintAcmldt:    srvrTime,
		AcmlPint:      cartMmbSposRcvApc.RcvApcPint,
		CartRegId:     cartNEntyV110.CartRegId,
		RelnKy:        cartMmbSposRcvApc.CartSposRcvApcRegId, // 후원 입금 신청 등록 ID
	}

	if err := tx.Create(&pintAcml).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan->Create(&pintAcml)", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg
	}

	// 3. pint '적립 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint 
		SET tot_acml_pint = tot_acml_pint + ? 
		WHERE pint_reg_id = ? AND pint_dv_cd = ?`, cartMmbSposRcvApc.RcvApcPint, pint.PintRegId, bcnmafiapint.PintDvCdPy)
	if err := txPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan->Exec", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan", "txPintUpdate.RowsAffected != 1")
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg
	}

	// 4. cart_mmb_hold_spos_pint '후원 포인트' 업데이트
	txCartMmbHoldSposPintUpdate := tx.Exec(`
		UPDATE cart_mmb_hold_spos_pint 
		SET spos_hold_pint = spos_hold_pint + ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND cart_reg_id = ? AND spos_hold_pint = ?`,
		cartMmbSposRcvApc.RcvApcPint, pMmbInfo.MmbRegId, pint.PintRegId, cartNEntyV110.CartRegId, cartMmbHoldSposPint.SposHoldPint)
	if err := txCartMmbHoldSposPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan->Exec", err.Error())
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txCartMmbHoldSposPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan", "txCartMmbHoldSposPintUpdate.RowsAffected != 1")
		return false, bcnmafiacommon.E002000002, bcnmafiacommon.E002000002Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SposSttlApcCan->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E002100004, bcnmafiacommon.E002100004Msg
	}

	return true, "", ""
}

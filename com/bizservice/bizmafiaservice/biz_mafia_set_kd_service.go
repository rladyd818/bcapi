package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bcnmafiaset "bcapi/com/bizconst/mafia/set"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiaset "bcapi/com/bizmodels/mafia/set"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiaset "bcapi/database/dbmodels/mafia/set"
	"bcapi/lib/utility"
	"database/sql"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"gorm.io/gorm"
)

// SscrpSttlPtclListInqReqInfo : 구독 정산 내역 목록 조회
// @Summary : 구독 정산 내역 목록을 조회한다
// @Description :
func SscrpSttlPtclListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSscrpSttlPtclListInq *bmlmafiaset.SscrpSttlPtclListInq) (bool, string, string, bmlmafiaset.SscrpSttlPtclListInqReply) {
	var ret bmlmafiaset.SscrpSttlPtclListInqReply

	// 카르텔 회원 정산 입금 신청 내역 쿼리
	dbSttlRcvApc := db.Select(`
		cmsra.sttl_rcv_apc_no,
		cmsra.rcv_sche_amt,
		DATE_FORMAT(cmsra.rcv_apcdt, '%Y.%m.%d') as rcv_apcdt,
		DATE_FORMAT(cmsra.rcv_cpldt, '%Y.%m.%d') as rcv_cpldt,
		cmsra.finco_cd,
		cc1.com_cd_nm as finco_nm,
		cmsra.fin_info,
		cmsra.fin_ownr_nm,
		cmsra.rcv_st_cd,
		cc2.com_cd_nm as rcv_st_nm
	`)
	dbSttlRcvApc = dbSttlRcvApc.Table("cart_mmb_sttl_rcv_apc cmsra")
	dbSttlRcvApc = dbSttlRcvApc.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'FI001' AND use_yn = 'Y') cc1 ON cc1.com_cd = cmsra.finco_cd")
	dbSttlRcvApc = dbSttlRcvApc.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SE006' AND use_yn = 'Y') cc2 ON cc2.com_cd = cmsra.rcv_st_cd")
	dbSttlRcvApc = dbSttlRcvApc.Joins("JOIN cart c ON c.cart_reg_id = cmsra.cart_reg_id")
	dbSttlRcvApc = dbSttlRcvApc.Where("c.cart_no = ? AND cmsra.mmb_reg_id = ? AND YEAR(cmsra.rcv_apcdt) = ?", pSscrpSttlPtclListInq.CartNo, pMmbInfo.MmbRegId, pSscrpSttlPtclListInq.RcvApcYear)
	if strings.Compare(pSscrpSttlPtclListInq.RcvStCd, "") != 0 {
		dbSttlRcvApc = dbSttlRcvApc.Where("cmsra.rcv_st_cd = ?", pSscrpSttlPtclListInq.RcvStCd)
	}
	dbSttlRcvApc = dbSttlRcvApc.Order("cmsra.rcv_apcdt DESC")
	dbSttlRcvApc = dbSttlRcvApc.Scan(&ret.SscrpSttlPtclList)
	if err := dbSttlRcvApc.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlPtclListInqReqInfo-->dbSttlRcvApc.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100001)
		return false, bcnmafiacommon.E002100001, bcnmafiacommon.E002100001Msg, bmlmafiaset.SscrpSttlPtclListInqReply{}
	}
	ret.CartNo = pSscrpSttlPtclListInq.CartNo

	// null 방지 코드
	if ret.SscrpSttlPtclList == nil {
		ret.SscrpSttlPtclList = make([]bmlmafiaset.SscrpSttlPtc, 0)
	}

	return true, "", "", ret
}

// SscrpSttlDtlsInfoInqReqInfo : 구독 정산 상세 정보 조회
// @Summary : 구독 정산 내역의 상세 정보를 조회한다
// @Description :
func SscrpSttlDtlsInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSscrpSttlDtlsInfoInq *bmlmafiaset.SscrpSttlDtlsInfoInq) (bool, string, string, bmlmafiaset.SscrpSttlDtlsInfoInqReply) {
	var ret bmlmafiaset.SscrpSttlDtlsInfoInqReply

	// 카르텔 회원 정산 입금 신청 내역 쿼리
	dbSttlRcvApc := db.Select(`
		c.cart_nm,
		DATE_FORMAT(cmsra.rcv_apcdt, '%Y.%m.%d') as rcv_apcdt,
		DATE_FORMAT(cmsra.rcv_cpldt, '%Y.%m.%d') as rcv_cpldt,
		cmsra.finco_cd,
		cc1.com_cd_nm as finco_nm,
		cmsra.fin_info,
		cmsra.fin_ownr_nm,
		cmsra.rcv_st_cd,
		cc2.com_cd_nm as rcv_st_nm,
		cmsra.sttl_apc_pmt_amt as sttl_apc_amt,
		cmsra.plan_comm_rt as sscrp_plan_comm_rt,
		cmsra.plan_comm as sscrp_plan_comm,
		cmsra.vat as adtx,
		cmsra.rcv_sche_amt
	`)
	dbSttlRcvApc = dbSttlRcvApc.Table("cart_mmb_sttl_rcv_apc cmsra")
	dbSttlRcvApc = dbSttlRcvApc.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'FI001' AND use_yn = 'Y') cc1 ON cc1.com_cd = cmsra.finco_cd")
	dbSttlRcvApc = dbSttlRcvApc.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SE006' AND use_yn = 'Y') cc2 ON cc2.com_cd = cmsra.rcv_st_cd")
	dbSttlRcvApc = dbSttlRcvApc.Joins("JOIN cart c ON c.cart_reg_id = cmsra.cart_reg_id")
	dbSttlRcvApc = dbSttlRcvApc.Where("cmsra.sttl_rcv_apc_no = ? AND cmsra.mmb_reg_id = ?", pSscrpSttlDtlsInfoInq.SttlRcvApcNo, pMmbInfo.MmbRegId)
	dbSttlRcvApc = dbSttlRcvApc.Take(&ret)
	if err := dbSttlRcvApc.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlDtlsInfoInqReqInfo-->dbSttlRcvApc.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100002)
		return false, bcnmafiacommon.E002100002, bcnmafiacommon.E002100002Msg, bmlmafiaset.SscrpSttlDtlsInfoInqReply{}
	}
	ret.WdrwComm = 1000

	ret.AdtxRt = "3.3"

	return true, "", "", ret
}

// SscrpSttlApcReqInfo : 구독 정산 신청
// @Summary : 구독 정산을 신청한다
// @Description :
func SscrpSttlApcReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSscrpSttlApc *bmlmafiaset.SscrpSttlApc) (bool, string, string, bmlmafiaset.SscrpSttlApcReply) {
	var ret bmlmafiaset.SscrpSttlApcReply

	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pSscrpSttlApc.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->db.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100014, err.Error())
		return false, bcnmafiacommon.E002100014, bcnmafiacommon.E002100014Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 카르텔에 설정된 플랜 수수료 쿼리
	var cartInfo dbmlmafiacart.Cart
	dbCartInfo := db.Select("cart_reg_id, sscrp_plan_comm_rt, cart_nm")
	dbCartInfo = dbCartInfo.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ?", pSscrpSttlApc.CartNo)
	dbCartInfo = dbCartInfo.Take(&cartInfo)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->dbSttlRcvApc.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003, err.Error())
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 진행 중인 구독 정산 신청 건이 있는지 조회
	var isExistsSttlRcvApc bool
	dbIsExistsSttlRcvApcInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart_mmb_sttl_rcv_apc
			WHERE mmb_reg_id = ? AND cart_reg_id = ? AND rcv_st_cd IN (?)
		)
	`, pMmbInfo.MmbRegId, cartInfo.CartRegId, []string{bcnmafiaset.RcvStCdDepositRequesting, bcnmafiaset.RcvStCdDepositProcessing})
	dbIsExistsSttlRcvApcInfo = dbIsExistsSttlRcvApcInfo.Take(&isExistsSttlRcvApc)
	if err := dbIsExistsSttlRcvApcInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->dbIsExistsSttlRcvApcInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003, err.Error())
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 아직 처리되지 않은 정산 신청 내역이 있는 경우
	if isExistsSttlRcvApc {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->dbIsExistsSttlRcvApcInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003)
		return false, bcnmafiacommon.E002100017, bcnmafiacommon.E002100017Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 카르텔 회원 정산 현황 데이터가 있는지 확인
	var isExistSttlStat bool
	dbIsExistsSttlStat := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart_mmb_sttl_stat
			WHERE cart_reg_id = ? AND mmb_reg_id = ?
		)
	`, cartInfo.CartRegId, pMmbInfo.MmbRegId)
	dbIsExistsSttlStat = dbIsExistsSttlStat.Take(&isExistSttlStat)
	if err := dbIsExistsSttlStat.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->dbIsExistsSttlStat.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100006)
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100006Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	if !isExistSttlStat {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->dbIsExistsSttlStat.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100006)
		return false, bcnmafiacommon.E002100006, bcnmafiacommon.E002100006Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 백분율
	dec100 := decimal.NewFromInt(100)

	// 정산 신청 금액
	sttlApcAmtDec := decimal.NewFromInt(pSscrpSttlApc.SttlApcAmt)

	// 플랜 수수료 = (플랜 수수료율 / 100) * 정산 신청 금액
	sscrpPlanComm := cartInfo.SscrpPlanCommRt.Div(dec100).Mul(sttlApcAmtDec).Floor()
	if sscrpPlanComm.BigInt().Int64() != pSscrpSttlApc.SscrpPlanComm {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->compare sscrp_plan_comm")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003)
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 부가세 = (부가세율3.3고정 / 100) * 정산 신청 금액
	vat := decimal.NewFromFloat(3.3).Div(dec100).Mul(sttlApcAmtDec).Floor()
	if vat.BigInt().Int64() != pSscrpSttlApc.Vat {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->compare vat")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003)
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 총 수수료 = 플랜 수수료 + 부가세
	totalComm := sscrpPlanComm.Add(vat)

	// 최종 정산 금액(입금예정금액) = 정산 신청 금액 - 총 수수료 - 출금수수료
	rcvScheAmt := sttlApcAmtDec.Sub(totalComm).Sub(decimal.NewFromInt(1000))
	if rcvScheAmt.BigInt().Int64() != pSscrpSttlApc.RcvScheAmt {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->compare vat")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003)
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 카르텔 회원 등급 테이블에서 정산대상코드 쿼리
	var sttlTgtCd string
	dbCartMmbGrdInfo := db.Select("cc1.com_cd")
	dbCartMmbGrdInfo = dbCartMmbGrdInfo.Table("cart_mmb_grd cmg")
	dbCartMmbGrdInfo = dbCartMmbGrdInfo.Joins("JOIN mmb_ntry_cart_info mtci ON mtci.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id")
	dbCartMmbGrdInfo = dbCartMmbGrdInfo.Joins("JOIN (SELECT com_cd, com_cd_nm, prts_com_cd FROM com_cd_info WHERE com_cd_grp_id = 'SE001' AND use_yn = 'Y') cc1 ON cc1.prts_com_cd = cmg.cart_mmb_dv_cd")
	dbCartMmbGrdInfo = dbCartMmbGrdInfo.Where("mtci.cart_reg_id = ? AND mtci.mmb_reg_id = ?", cartInfo.CartRegId, pMmbInfo.MmbRegId)
	dbCartMmbGrdInfo = dbCartMmbGrdInfo.Take(&sttlTgtCd)
	if err := dbCartMmbGrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->dbCartMmbGrdInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003)
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	var hndwInfoValue int
	dbHndwInfo := db.Select("hndw_info_value")
	dbHndwInfo = dbHndwInfo.Table("hndw_info")
	dbHndwInfo = dbHndwInfo.Where("use_yn = 'Y'")
	dbHndwInfo = dbHndwInfo.Order("srt_seq")
	dbHndwInfo = dbHndwInfo.Take(&hndwInfoValue)
	if err := dbHndwInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->dbCartMmbGrdInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100015)
		return false, bcnmafiacommon.E002100015, bcnmafiacommon.E002100015Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	if today := srvrTime.Day(); today < hndwInfoValue {
		// 정산 가능한 날짜가 아님
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->srvrTime.Day()")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100015, "today: ", today)
		return false, bcnmafiacommon.E002100015, bcnmafiacommon.E002100015Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 카르텔 회원 정산 현황 데이터 쿼리
	var cartMmbSttlStat dbmlmafiaset.CartMmbSttlStat
	dbCartMmbSttlStatInfo := db.Select(`
		tot_pmt_amt,
		tot_sttl_pmt_amt,
		sttl_sche_pmt_amt + ? as sttl_sche_pmt_amt,
		tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt + ?) as usttl_pmt_amt
	`, pSscrpSttlApc.SttlApcAmt, pSscrpSttlApc.SttlApcAmt)
	dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Table("cart_mmb_sttl_stat")
	dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Where("cart_reg_id = ? AND mmb_reg_id = ?", cartInfo.CartRegId, pMmbInfo.MmbRegId)
	dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Take(&cartMmbSttlStat)
	if err := dbCartMmbSttlStatInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->dbCartMmbSttlStatInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003)
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 카르텔 회원 정산 현황 업데이트
	// 업데이트 가능 조건
	// 1. 미정산 결제 금액 계산 결과가 0보다 작으면 안됨
	// 2. 총 결제 금액은 총 정산 결제 금액, 정산 예정 결제 금액, 미정산 결제 금액을 모두 더한 값과 같아야함
	cartMmbSttlStatUpdate := db.Exec(`
		UPDATE cart_mmb_sttl_stat
		SET sttl_sche_pmt_amt = ?, usttl_pmt_amt = ?, moddt = ?
		WHERE 0 <= ? AND tot_pmt_amt = tot_sttl_pmt_amt + ? + ? AND cart_reg_id = ? AND mmb_reg_id = ?
	`, cartMmbSttlStat.SttlSchePmtAmt, cartMmbSttlStat.UsttlPmtAmt, srvrTime, cartMmbSttlStat.UsttlPmtAmt, cartMmbSttlStat.SttlSchePmtAmt, cartMmbSttlStat.UsttlPmtAmt, cartInfo.CartRegId, pMmbInfo.MmbRegId)
	if err := cartMmbSttlStatUpdate.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->cartMmbSttlStatUpdate.Exec")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003)
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	if cartMmbSttlStatUpdate.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->cartMmbSttlStatUpdate.Exec result 0")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003)
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	var isCorrectFinInfo bool
	dbIsCorrectFinInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM mmb_sttl_fin_info
			WHERE mmb_reg_id = ? AND use_yn = 'Y' AND finco_cd = ? AND fin_info = ? AND fin_ownr_nm = ?
		)
	`, pMmbInfo.MmbRegId, pSscrpSttlApc.FincoCd, pSscrpSttlApc.FinInfo, pSscrpSttlApc.FinOwnrNm)
	dbIsCorrectFinInfo = dbIsCorrectFinInfo.Take(&isCorrectFinInfo)
	if err := dbIsCorrectFinInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->dbIsCorrectFinInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003)
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	// 요청으로 들어온 금융정보와 쿼리결과가 다를 때
	if !isCorrectFinInfo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->dbIsCorrectFinInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100004)
		return false, bcnmafiacommon.E002100004, bcnmafiacommon.E002100004Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	cartSttlRcvApcRegId := utility.MakeBizID("CS", 4)
	sttlRcvApcInfo := dbmlmafiaset.CartMmbSttlRcvApc{
		CartRegId:           cartInfo.CartRegId,
		CartSttlRcvApcRegId: cartSttlRcvApcRegId,
		MmbRegId:            pMmbInfo.MmbRegId,
		SttlRcvApcNo:        utility.MakeBizNumber("SN", 18),
		SttlTgtCd:           sttlTgtCd,
		RcvStCd:             bcnmafiaset.RcvStCdDepositRequesting,
		RcvApcdt:            srvrTime,
		UsttlPmtAmt:         cartMmbSttlStat.UsttlPmtAmt,
		SttlApcPmtAmt:       pSscrpSttlApc.SttlApcAmt,
		PlanCommRt:          cartInfo.SscrpPlanCommRt,
		PlanComm:            sscrpPlanComm.BigInt().Int64(),
		PlanCommExclAmt:     sttlApcAmtDec.Sub(sscrpPlanComm).BigInt().Int64(),
		VatRt:               decimal.NewFromFloat(3.3),
		Vat:                 vat.BigInt().Int64(),
		RcvComm:             1000,
		RcvScheAmt:          rcvScheAmt.BigInt().Int64(),
		RcvCpldt:            sql.NullTime{},
		RcvRejdt:            sql.NullTime{},
		RcvRejRsn:           "",
		FincoCd:             pSscrpSttlApc.FincoCd,
		FinInfo:             pSscrpSttlApc.FinInfo,
		FinOwnrNm:           pSscrpSttlApc.FinOwnrNm,
		RcvAmt:              0,
		Moddt:               sql.NullTime{},
	}

	if err := db.Create(&sttlRcvApcInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcReqInfo-->db.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100003)
		return false, bcnmafiacommon.E002100003, bcnmafiacommon.E002100003Msg, bmlmafiaset.SscrpSttlApcReply{}
	}

	ret.CartNm = cartInfo.CartNm
	ret.RcvScheAmt = pSscrpSttlApc.RcvScheAmt
	ret.SscrpPlanComm = pSscrpSttlApc.SscrpPlanComm
	ret.SttlApcAmt = pSscrpSttlApc.SttlApcAmt
	ret.Vat = pSscrpSttlApc.Vat
	ret.WdrwComm = pSscrpSttlApc.WdrwComm

	return true, "", "", ret
}

// SscrpSttlApcReqInfo : 구독 정산 신청 취소
// @Summary : 구독 정산을 신청을 취소한다
// @Description :
func SscrpSttlApcCanReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSscrpSttlApcCan *bmlmafiaset.SscrpSttlApcCan) (bool, string, string) {

	// 카르텔에 설정된 플랜 수수료 쿼리
	var cartInfo dbmlmafiacart.Cart
	dbCartInfo := db.Select("cart_reg_id, sscrp_plan_comm_rt, cart_nm")
	dbCartInfo = dbCartInfo.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ?", pSscrpSttlApcCan.CartNo)
	dbCartInfo = dbCartInfo.Take(&cartInfo)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcCanReqInfo-->dbSttlRcvApc.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100005)
		return false, bcnmafiacommon.E002100005, bcnmafiacommon.E002100005Msg
	}

	// 회원 정산 입금 신청 데이터 쿼리
	var sttlRcvApcInfo dbmlmafiaset.CartMmbSttlRcvApc
	dbSttlRcvApcInfo := db.Select(`
		cart_sttl_rcv_apc_reg_id,
		sttl_apc_pmt_amt,
		plan_comm,
		vat,
		rcv_comm,
		rcv_sche_amt
	`)
	dbSttlRcvApcInfo = dbSttlRcvApcInfo.Table("cart_mmb_sttl_rcv_apc")
	dbSttlRcvApcInfo = dbSttlRcvApcInfo.Where("sttl_rcv_apc_no = ? AND rcv_st_cd = ? AND cart_reg_id = ? AND mmb_reg_id = ?", pSscrpSttlApcCan.SttlRcvApcNo, bcnmafiaset.RcvStCdDepositRequesting, cartInfo.CartRegId, pMmbInfo.MmbRegId)
	dbSttlRcvApcInfo = dbSttlRcvApcInfo.Take(&sttlRcvApcInfo)
	if err := dbSttlRcvApcInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcCanReqInfo-->dbSttlRcvApcInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100005)
		return false, bcnmafiacommon.E002100005, bcnmafiacommon.E002100005Msg
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	// 회원 정산 입금 신청 데이터를 취소상태로 업데이트
	dbSttlRcvApcUpdate := tx.Exec(`
		UPDATE cart_mmb_sttl_rcv_apc
		SET rcv_st_cd = ?, rcv_rejdt = ?, rcv_rej_rsn = '구독 정산 신청 취소 요청', moddt = ?
		WHERE rcv_st_cd = ? AND cart_sttl_rcv_apc_reg_id = ?
	`, bcnmafiaset.RcvStCdDepositCanceled, srvrTime, srvrTime, bcnmafiaset.RcvStCdDepositRequesting, sttlRcvApcInfo.CartSttlRcvApcRegId)
	if err := dbSttlRcvApcUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcCanReqInfo-->tx.Exec")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100005)
		return false, bcnmafiacommon.E002100005, bcnmafiacommon.E002100005Msg
	}

	if dbSttlRcvApcUpdate.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcCanReqInfo-->tx.Exec result 0")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100005)
		return false, bcnmafiacommon.E002100005, bcnmafiacommon.E002100005Msg
	}

	// 정산신청결제금액 = 플랜수수료 + 부가세 + 출금수수료 + 입금예정금액
	sttlApcPmtAmt := sttlRcvApcInfo.RcvComm + sttlRcvApcInfo.Vat + sttlRcvApcInfo.PlanComm + sttlRcvApcInfo.RcvScheAmt

	// 취소할 회원 정산 입금 신청 데이터를 역산
	if sttlRcvApcInfo.SttlApcPmtAmt != sttlApcPmtAmt {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcCanReqInfo-->compare sttl_apc_pmt_amt")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100005)
		return false, bcnmafiacommon.E002100005, bcnmafiacommon.E002100005Msg
	}

	// 카르텔 회원 정산 현황 데이터 쿼리
	var cartMmbSttlStat dbmlmafiaset.CartMmbSttlStat
	dbCartMmbSttlStatInfo := db.Select(`
		tot_pmt_amt,
		tot_sttl_pmt_amt,
		sttl_sche_pmt_amt - ? as sttl_sche_pmt_amt,
		tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt - ?) as usttl_pmt_amt
	`, sttlApcPmtAmt, sttlApcPmtAmt)
	dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Table("cart_mmb_sttl_stat")
	dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Where("cart_reg_id = ? AND mmb_reg_id = ?", cartInfo.CartRegId, pMmbInfo.MmbRegId)
	dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Take(&cartMmbSttlStat)
	if err := dbCartMmbSttlStatInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcCanReqInfo-->dbCartMmbSttlStatInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100005)
		return false, bcnmafiacommon.E002100005, bcnmafiacommon.E002100005Msg
	}

	// 카르텔 회원 정산 현황을 '회원 정산 입금 신청'데이터를 기반으로 롤백
	// 업데이트 가능 조건
	// 1. 미정산 결제 금액 계산 결과가 0보다 작으면 안됨
	// 2. 총 결제 금액은 총 정산 결제 금액, 미정산 결제 금액을 더한 값에 정산된 금액을 뺀 값과 같아야함
	dbMmbSttlStatUpdate := tx.Exec(`
		UPDATE cart_mmb_sttl_stat
		SET sttl_sche_pmt_amt = ?, usttl_pmt_amt = ?, moddt = ?
		WHERE 0 <= ? AND  tot_pmt_amt = tot_sttl_pmt_amt + ? + ? AND cart_reg_id = ? AND mmb_reg_id = ?
	`, cartMmbSttlStat.SttlSchePmtAmt, cartMmbSttlStat.UsttlPmtAmt, srvrTime, cartMmbSttlStat.SttlSchePmtAmt, cartMmbSttlStat.SttlSchePmtAmt, cartMmbSttlStat.UsttlPmtAmt, cartInfo.CartRegId, pMmbInfo.MmbRegId)
	if err := dbMmbSttlStatUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcCanReqInfo-->tx.Exec")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100005)
		return false, bcnmafiacommon.E002100005, bcnmafiacommon.E002100005Msg
	}

	if dbMmbSttlStatUpdate.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcCanReqInfo-->dbMmbSttlStatUpdate.Exec result 0")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100005)
		return false, bcnmafiacommon.E002100005, bcnmafiacommon.E002100005Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlApcCanReqInfo-->tx.Exec")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100005)
		return false, bcnmafiacommon.E002100005, bcnmafiacommon.E002100005Msg
	}

	return true, "", ""
}

// SttlFinInfoInqReqInfo : 정산 금융 정보 조회
// @Summary : 회원의 정산 금융 정보를 조회한다
// @Description :
func SttlFinInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSttlFinInfoInq *bmlmafiaset.SttlFinInfoInq) (bool, string, string, bmlmafiaset.SttlFinInfoInqReply) {
	var ret bmlmafiaset.SttlFinInfoInqReply

	dbSttlFinInfo := db.Select(`
		msfi.finco_cd,
		cc1.com_cd_nm as finco_nm,
		msfi.fin_info,
		msfi.fin_ownr_nm
	`)
	dbSttlFinInfo = dbSttlFinInfo.Table("mmb_sttl_fin_info msfi")
	dbSttlFinInfo = dbSttlFinInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'FI001' AND use_yn = 'Y') cc1 ON cc1.com_cd = msfi.finco_cd")
	dbSttlFinInfo = dbSttlFinInfo.Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbSttlFinInfo = dbSttlFinInfo.Limit(1).Find(&ret)
	if err := dbSttlFinInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlFinInfoInqReqInfo-->dbSttlFinInfo.Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100007)
		return false, bcnmafiacommon.E002100007, bcnmafiacommon.E002100007Msg, bmlmafiaset.SttlFinInfoInqReply{}
	}

	return true, "", "", ret
}

// SttlFincoListInqReqInfo : 정산 금융사 목록 조회
// @Summary : 정산 금융사 정보를 조회한다
// @Description :
func SttlFincoListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSttlFincoListInq *bmlmafiaset.SttlFincoListInq) (bool, string, string, bmlmafiaset.SttlFincoListInqReply) {
	var ret bmlmafiaset.SttlFincoListInqReply

	dbSttlFinInfo := db.Select(`
		com_cd as finco_cd,
		com_cd_nm as finco_nm
	`)
	dbSttlFinInfo = dbSttlFinInfo.Table("com_cd_info")
	dbSttlFinInfo = dbSttlFinInfo.Where("com_cd_grp_id = 'FI001' AND use_yn = 'Y'")
	dbSttlFinInfo = dbSttlFinInfo.Scan(&ret.FincoList)
	if err := dbSttlFinInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlFincoListInqReqInfo-->dbSttlFinInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100008)
		return false, bcnmafiacommon.E002100008, bcnmafiacommon.E002100008Msg, bmlmafiaset.SttlFincoListInqReply{}
	}

	if ret.FincoList == nil {
		ret.FincoList = make([]bmlmafiaset.Finco, 0)
	}

	return true, "", "", ret
}

// SttlFinInfoRegReqInfo : 정산 금융 정보 등록
// @Summary : 회원의 정산 금융 정보를 등록한다
// @Description :
func SttlFinInfoRegReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSttlFinInfoReg *bmlmafiaset.SttlFinInfoReg) (bool, string, string) {

	// 이전 금융정보가 있는지 확인
	var isExistsFinInfo bool
	dbIsExistsFinInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM mmb_sttl_fin_info
			WHERE mmb_reg_id = ? AND fin_dv_cd = ?
		)
	`, pMmbInfo.MmbRegId, bcnmafiaset.FinDvCdBank)
	dbIsExistsFinInfo = dbIsExistsFinInfo.Take(&isExistsFinInfo)
	if err := dbIsExistsFinInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlFinInfoRegReqInfo-->dbIsExistsFinInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100009)
		return false, bcnmafiacommon.E002100009, bcnmafiacommon.E002100009Msg
	}

	if isExistsFinInfo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlFinInfoRegReqInfo-->isExistsFinInfo check")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100010)
		return false, bcnmafiacommon.E002100010, bcnmafiacommon.E002100010Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	mmbSttlFinInfo := dbmlmafiaset.MmbSttlFinInfo{
		MmbRegId:  pMmbInfo.MmbRegId,
		FinDvCd:   bcnmafiaset.FinDvCdBank, // 은행
		FincoCd:   pSttlFinInfoReg.FincoCd,
		UseYn:     "Y",
		FinInfo:   pSttlFinInfoReg.FinInfo,
		FinOwnrNm: pSttlFinInfoReg.FinOwnrNm,
		Regdt:     srvrTime,
	}

	if err := db.Create(&mmbSttlFinInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlFinInfoRegReqInfo-->db.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100010)
		return false, bcnmafiacommon.E002100010, bcnmafiacommon.E002100010Msg
	}

	return true, "", ""
}

// SttlFinInfoChgReqInfo : 정산 금융 정보 수정
// @Summary : 회원의 정산 금융 정보를 수정한다
// @Description :
func SttlFinInfoChgReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSttlFinInfoChg *bmlmafiaset.SttlFinInfoChg) (bool, string, string) {

	// 이전 금융정보가 있는지 확인
	var isExistsFinInfo bool
	dbIsExistsFinInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM mmb_sttl_fin_info
			WHERE mmb_reg_id = ? AND fin_dv_cd = ?
		)
	`, pMmbInfo.MmbRegId, bcnmafiaset.FinDvCdBank)
	dbIsExistsFinInfo = dbIsExistsFinInfo.Take(&isExistsFinInfo)
	if err := dbIsExistsFinInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlFinInfoChgReqInfo-->dbIsExistsFinInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100009)
		return false, bcnmafiacommon.E002100009, bcnmafiacommon.E002100009Msg
	}

	if !isExistsFinInfo {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlFinInfoChgReqInfo-->isExistsFinInfo check")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100011)
		return false, bcnmafiacommon.E002100011, bcnmafiacommon.E002100011Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	mmbSttlFinInfo := dbmlmafiaset.MmbSttlFinInfo{
		FincoCd:   pSttlFinInfoChg.FincoCd,
		FinInfo:   pSttlFinInfoChg.FinInfo,
		FinOwnrNm: pSttlFinInfoChg.FinOwnrNm,
		Moddt:     sql.NullTime{Time: srvrTime, Valid: true},
	}

	dbSttlFinInfoUpdate := db.Table("mmb_sttl_fin_info")
	dbSttlFinInfoUpdate = dbSttlFinInfoUpdate.Where("mmb_reg_id = ? AND fin_dv_cd = ? AND use_yn = 'Y'", pMmbInfo.MmbRegId, bcnmafiaset.FinDvCdBank)
	dbSttlFinInfoUpdate = dbSttlFinInfoUpdate.Updates(&mmbSttlFinInfo)
	if err := dbSttlFinInfoUpdate.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlFinInfoChgReqInfo-->dbSttlFinInfoUpdate.Updates")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100010)
		return false, bcnmafiacommon.E002100010, bcnmafiacommon.E002100010Msg
	}

	return true, "", ""
}

// SttlEpctRvnInfoInqReqInfo : 정산 예상 수익 정보 조회
// @Summary : 회원의 정산 예상 수익 정보를 조회한다
// @Description :
func SttlEpctRvnInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSttlEpctRvnInfoInq *bmlmafiaset.SttlEpctRvnInfoInq) (bool, string, string, bmlmafiaset.SttlEpctRvnInfoInqReply) {
	var ret bmlmafiaset.SttlEpctRvnInfoInqReply

	// 카르텔 정보
	var cartInfo dbmlmafiacart.Cart
	dbCartInfo := db.Select("cart_reg_id")
	dbCartInfo = dbCartInfo.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ?", pSttlEpctRvnInfoInq.CartNo)
	dbCartInfo = dbCartInfo.Take(&cartInfo)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlEpctRvnInfoInqReqInfo-->dbCartInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100012)
		return false, bcnmafiacommon.E002100012, bcnmafiacommon.E002100012Msg, bmlmafiaset.SttlEpctRvnInfoInqReply{}
	}

	// 카르텔 개설자 쿼리
	var cartOwnerMmbRegID string
	dbCartOwnerInfo := db.Select("mmb_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Table("mmb_ntry_cart_info mnci")
	dbCartOwnerInfo = dbCartOwnerInfo.Joins("JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
	dbCartOwnerInfo = dbCartOwnerInfo.Where("cmg.cart_reg_id = ? AND cart_mmb_dv_cd = ?", cartInfo.CartRegId, bcnmafiacart.CartMmbDvMaster)
	dbCartOwnerInfo = dbCartOwnerInfo.Take(&cartOwnerMmbRegID)
	if err := dbCartOwnerInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlEpctRvnInfoInqReqInfo-->dbCartOwnerInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100012)
		return false, bcnmafiacommon.E002100012, bcnmafiacommon.E002100012Msg, bmlmafiaset.SttlEpctRvnInfoInqReply{}
	}

	// 구독 정산 금액(미정산결제금액)
	var sscrpEpctRvn int64
	dbMmbSttlStat := db.Select("cmss.usttl_pmt_amt")
	dbMmbSttlStat = dbMmbSttlStat.Table("cart_mmb_sttl_stat cmss")
	dbMmbSttlStat = dbMmbSttlStat.Joins("JOIN cart_mmb_grd cmg ON cmg.cart_reg_id = cmss.cart_reg_id")
	dbMmbSttlStat = dbMmbSttlStat.Joins("JOIN mmb_ntry_cart_info mnci ON mnci.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id")
	dbMmbSttlStat = dbMmbSttlStat.Where("cmss.cart_reg_id = ? AND cmss.mmb_reg_id = ?", cartInfo.CartRegId, pMmbInfo.MmbRegId)
	dbMmbSttlStat = dbMmbSttlStat.Take(&sscrpEpctRvn)
	if err := dbMmbSttlStat.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlEpctRvnInfoInqReqInfo-->dbMmbSttlStat.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100012)
		return false, bcnmafiacommon.E002100012, bcnmafiacommon.E002100012Msg, bmlmafiaset.SttlEpctRvnInfoInqReply{}
	}
	ret.SscrpEpctRvn = strconv.FormatInt(sscrpEpctRvn, 10)

	// 후원 정산 금액
	ok, _, _, cartMmbHoldSposPint := GetCartMmbHoldSposPintInfo(db, pMmbInfo, pMmbInfo.MmbRegId, cartInfo.CartRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlEpctRvnInfoInqReqInfo-->GetCartMmbHoldSposPintInfo")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100012)
		return false, bcnmafiacommon.E002100012, bcnmafiacommon.E002100012Msg, bmlmafiaset.SttlEpctRvnInfoInqReply{}
	}
	ret.SposEpctRvn = strconv.FormatInt(cartMmbHoldSposPint.SposHoldPint, 10)

	// 총 예상 수익 = 구독 정산 금액 + 후원 정산 금액
	ret.TotEpctRvn = strconv.FormatInt(sscrpEpctRvn+cartMmbHoldSposPint.SposHoldPint, 10)

	// 계산 일시
	srvrTime, _ := utility.GetSrvrTime(db)
	ret.CalcDtm = srvrTime.Format("2006.01.02 15:04:05")

	return true, "", "", ret
}

// SttlCommBascInfoInqReqInfo : 정산 수수료 기준 정보 조회
// @Summary : 정산 수수료 기준 정보를 조회한다
// @Description :
func SttlCommBascInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSttlCommBascInfoInq *bmlmafiaset.SttlCommBascInfoInq) (bool, string, string, bmlmafiaset.SttlCommBascInfoInqReply) {
	var ret bmlmafiaset.SttlCommBascInfoInqReply

	// 플랜 & 후원 정산 수수료 정보
	dbCartInfo := db.Select("sscrp_plan_comm_rt, pint_wdrw_comm_rt")
	dbCartInfo = dbCartInfo.Table("cart")
	dbCartInfo = dbCartInfo.Where("cart_no = ?", pSttlCommBascInfoInq.CartNo)
	dbCartInfo = dbCartInfo.Take(&ret)
	if err := dbCartInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlCommBascInfoInqReqInfo-->dbCartInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100013)
		return false, bcnmafiacommon.E002100013, bcnmafiacommon.E002100013Msg, bmlmafiaset.SttlCommBascInfoInqReply{}
	}

	ret.VatRt = decimal.NewFromFloat(bcnmafiaset.VatRt).BigFloat().String()
	ret.WdrwComm = bcnmafiaset.WdrwComm

	// 포인트 환산 금액 정보
	dbPintInfo := db.Select("pint_cvs_amt")
	dbPintInfo = dbPintInfo.Table("pint")
	dbPintInfo = dbPintInfo.Where("pint_dv_cd = ?", bcnmafiapint.PintDvCdPy)
	dbPintInfo = dbPintInfo.Take(&ret)
	if err := dbPintInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlCommBascInfoInqReqInfo-->dbPintInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100013)
		return false, bcnmafiacommon.E002100013, bcnmafiacommon.E002100013Msg, bmlmafiaset.SttlCommBascInfoInqReply{}
	}

	return true, "", "", ret
}

// SttlTgtCartListInq : 정산 대상 카르텔 목록 조회
// @Summary :
// @Description :
func SttlTgtCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiaset.SttlTgtCartListReq) (bool, string, string, bmlmafiaset.SttlTgtCartListReply) {
	var resp bmlmafiaset.SttlTgtCartListReply

	// 정산 대상 카르텔 목록 조회(개설자로 되있던 모든 카르텔)
	d1 := db.Select(`
		c.cart_no, 
		c.cart_nm
	 `).
		Table("(SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AS mi", pMmbInfo.MmbNo).
		Joins("INNER JOIN mmb_ntry_cart_info mnci ON mi.mmb_reg_id = mnci.mmb_reg_id").
		Joins("INNER JOIN cart c ON c.cart_reg_id = mnci.cart_reg_id").
		Joins("INNER JOIN cart_mmb_grd cmg ON mnci.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id AND cmg.cart_mmb_dv_cd = ?", bcnmafiacart.CartMmbDvMaster).
		Order("c.cart_credt DESC")

	if err := d1.Scan(&resp.SttlTgtCartList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SttlTgtCartListInq-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100016)
		return false, bcnmafiacommon.E002100016, bcnmafiacommon.E002100016Msg, resp
	}

	return true, "", "", resp
}

package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiaset "bcapi/com/bizmodels/mafia/set"
	"bcapi/lib/utility"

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
	dbSttlRcvApc = dbSttlRcvApc.Where("c.cart_no = ? AND cmsra.mmb_reg_id = ?", pSscrpSttlPtclListInq.CartNo, pMmbInfo.MmbRegId)
	dbSttlRcvApc = dbSttlRcvApc.Scan(&ret.SscrpSttlPtclList)
	if err := dbSttlRcvApc.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpSttlPtclListInqReqInfo-->dbSttlRcvApc.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002100001)
		return false, bcnmafiacommon.E002100001, bcnmafiacommon.E002100001Msg, bmlmafiaset.SscrpSttlPtclListInqReply{}
	}
	ret.CartNo = pSscrpSttlPtclListInq.CartNo

	return true, "", "", ret
}

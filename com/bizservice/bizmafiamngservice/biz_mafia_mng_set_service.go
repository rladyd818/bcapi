package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngset "bcapi/com/bizmodels/mafiamng/mngset"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"strings"

	"gorm.io/gorm"
)

func init() {
}

// SscrpRcvApcListInq : 구독입금신청목록조회
// @Summary :
// @Description :
func SscrpRcvApcListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngset.SscrpRcvApcListReq) (bool, string, string, bmlmafiamngset.SscrpRcvApcListReply) {
	var (
		resp bmlmafiamngset.SscrpRcvApcListReply

		escStr = bcnmafiacart.EscStr
	)

	// 구독 입금 신청 목록 조회
	d1 := db.Select(`
		cmsra.sttl_rcv_apc_no AS rcv_apc_no,
		c.cart_nm AS cart_nm,
		cmsra.rcv_apcdt AS rcv_apcdt,
		mi.nick AS nick,
		cc1.com_cd AS rcv_st,
		cmsra.usttl_pmt_amt AS usttl_pmt_amt,
		cmsra.sttl_apc_pmt_amt AS sttl_apc_pmt_amt,
		cmsra.rcv_sche_amt AS rcv_sche_pmt_amt,
		cmsra.rcv_cpldt AS rcv_cpldt,
		cmsra.rcv_amt AS rcv_amt
	`)
	d1 = d1.Table(`cart_mmb_sttl_rcv_apc cmsra`)
	d1 = d1.Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = cmsra.mmb_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart c ON c.cart_reg_id = cmsra.cart_reg_id`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd FROM com_cd_info WHERE com_cd_grp_id = 'SE006' AND use_yn = 'Y') cc1 ON cc1.com_cd = cmsra.rcv_st_cd`)
	d1 = d1.Order(`rcv_apcdt DESC`)

	// 닉네임
	if len(pRequest.Nick) > 0 {
		d1 = d1.Where(`mi.nick LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.Nick, escStr), escStr)
	}

	// 회원번호
	if len(pRequest.MmbNo) > 0 {
		d1 = d1.Where(`mi.mmb_no LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.MmbNo, escStr), escStr)
	}

	// 이메일
	if len(pRequest.Eml) > 0 {
		d1 = d1.Where(`mi.eml LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.Eml, escStr), escStr)
	}

	// 핸드폰 번호
	if len(pRequest.CphoneNo) > 0 {
		d1 = d1.Where(`mi.cphone_no LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.CphoneNo, escStr), escStr)
	}

	// 카르텔 명
	if len(pRequest.CartNm) > 0 {
		d1 = d1.Where(`c.cart_nm LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.CartNm, escStr), escStr)
	}

	//// 입금신청금액 - 시작금액이 끝금액보다 클수없음
	//if pRequest.StrRcvAmt > pRequest.EndRcvAmt {
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "sttl_apc_amt-->Compare")
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "")
	//	return false, bcnmafiamngcommon.ME000700001, "입금 신청 금액 입력 오류입니다. 다시 입력해주세요.", resp
	//}

	// 정산신청금액범위 조회
	if pRequest.StrRcvApcAmt > 0 && pRequest.EndRcvApcAmt == 0 {

		d1 = d1.Where(`cmsra.sttl_apc_pmt_amt >= ?`, pRequest.StrRcvApcAmt)

	} else if pRequest.StrRcvApcAmt > 0 && pRequest.EndRcvApcAmt > 0 {

		if pRequest.StrRcvApcAmt > pRequest.EndRcvApcAmt {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "sttl_apc_amt-->Compare")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200002)
			return false, bcnmafiamngcommon.ME002200002, bcnmafiamngcommon.ME002200002Msg, resp
		}

		d1 = d1.Where(`cmsra.sttl_apc_pmt_amt BETWEEN ? AND ?`, pRequest.StrRcvApcAmt, pRequest.EndRcvApcAmt)

	} else if pRequest.StrRcvApcAmt == 0 && pRequest.EndRcvApcAmt > 0 {

		d1 = d1.Where(`cmsra.sttl_apc_pmt_amt <= ?`, pRequest.EndRcvApcAmt)
	}
	//// 입금 금액 - 시작금액이 끝금액보다 클수없음
	//if pRequest.StrRcvAmt > pRequest.EndRcvAmt {
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "rcv_amt-->Compare")
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "")
	//	return false, bcnmafiamngcommon.ME000700001, "입금 금액 입력 오류입니다. 다시 입력해주세요.", resp
	//}

	// 입금한 금액 범위 조회
	if pRequest.StrRcvAmt > 0 && pRequest.EndRcvAmt == 0 {
		d1 = d1.Where(`cmsra.rcv_amt >= ?`, pRequest.StrRcvAmt)
	} else if pRequest.StrRcvAmt > 0 && pRequest.EndRcvAmt > 0 {
		if pRequest.StrRcvAmt > pRequest.EndRcvAmt {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "rcv_amt-->Compare")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200003)
			return false, bcnmafiamngcommon.ME002200003, bcnmafiamngcommon.ME002200002Msg, resp
		}
		d1 = d1.Where(`cmsra.rcv_amt BETWEEN ? AND ?`, pRequest.StrRcvAmt, pRequest.EndRcvAmt)
	} else if pRequest.StrRcvAmt == 0 && pRequest.EndRcvAmt > 0 {
		d1 = d1.Where(`cmsra.rcv_amt <= ?`, pRequest.EndRcvAmt)
	}

	if len(pRequest.RcvStCd) > 0 {
		// 입금상태조회
		switch pRequest.RcvStCd {
		case "SE00600001":
			d1 = d1.Where(`cmsra.rcv_st_cd = "SE00600001"`)
		case "SE00600002":
			d1 = d1.Where(`cmsra.rcv_st_cd = "SE00600002"`)
		case "SE00600003":
			d1 = d1.Where(`cmsra.rcv_st_cd = "SE00600003"`)
		case "SE00600004":
			d1 = d1.Where(`cmsra.rcv_st_cd = "SE00600004"`)
		}
	}

	if len(pRequest.RcvDaySrchDvCd) > 0 {
		// 입금일 검색 구분 조회
		switch pRequest.RcvDaySrchDvCd {
		case "SE00700001":
			d1 = d1.Where(`cmsra.rcv_apcdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
		case "SE00700002":
			d1 = d1.Where(`cmsra.rcv_cpldt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
		}
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.SscrpRcvApcList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcListInq-->SscrpRcvApcList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200001, err.Error())
		return false, bcnmafiamngcommon.ME002200001, bcnmafiamngcommon.ME002200001Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SscrpRcvApcList == nil {
		resp.SscrpRcvApcList = make([]bmlmafiamngset.SscrpRcvApcList, 0)
	}

	return true, "", "", resp
}

// SscrpRcvApcDtlsInfoInq : 구독입금신청상세정보조회
// @Summary :
// @Description :
func SscrpRcvApcDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngset.SscrpRcvApcDtlsReq) (bool, string, string, bmlmafiamngset.SscrpRcvApcDtlsReply) {
	var (
		resp bmlmafiamngset.SscrpRcvApcDtlsReply
	)

	// 구독 입금 신청 상세 조회
	d1 := db.Select(`
		cmsra.sttl_rcv_apc_no AS rcv_apc_no,
		c.cart_nm AS cart_nm,
		cmsra.rcv_st_cd AS rcv_st_cd,
		cmsra.rcv_apcdt AS rcv_apcdt,
		mi.nick AS nick,
		mi.mmb_no AS mmb_no,
		mi.eml AS eml,
		mi.cphone_no AS cphone_no,
		cmss.tot_pmt_amt AS tot_pmt_amt,
		cmss.tot_sttl_pmt_amt AS tot_sttl_pmt_amt,
		cmss.sttl_sche_pmt_amt AS sttl_sche_pmt_amt,
		cmss.usttl_pmt_amt AS usttl_pmt_amt,
		cmsra.usttl_pmt_amt AS apcdt_basc_usttl_pmt_amt,
		cmsra.sttl_apc_pmt_amt AS sttl_apc_pmt_amt,
		cmsra.plan_comm_rt AS plan_comm_rt,
		cmsra.plan_comm AS plan_comm,
		cmsra.vat_rt AS vat_rt,
		cmsra.vat AS vat,	
		cmsra.rcv_st_cd AS rcv_st,
		cmsra.rcv_comm AS rcv_comm,
		cmsra.rcv_sche_amt AS rcv_sche_amt,
		cmsra.rcv_cpldt AS rcv_cpldt,
		cmsra.rcv_amt AS rcv_amt,
		cmsra.finco_cd AS finco,
		cmsra.fin_info AS rcv_acct_no,
		cmsra.fin_ownr_nm AS rcptr_nm,
		cmsra.rcv_rejdt AS rcv_rejdt,
		cmsra.rcv_rej_rsn AS rcv_rej_rsn
	`)
	d1 = d1.Table(`(SELECT * FROM cart_mmb_sttl_rcv_apc WHERE sttl_rcv_apc_no = ?) AS cmsra`, pRequest.RcvApcNo)
	d1 = d1.Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = cmsra.mmb_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart c ON c.cart_reg_id = cmsra.cart_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart_mmb_sttl_stat cmss ON c.cart_reg_id = cmss.cart_reg_id AND mi.mmb_reg_id = cmss.mmb_reg_id`)

	err := d1.Find(&resp).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcDtlsInfoInq-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200004, err.Error())
		return false, bcnmafiamngcommon.ME002200004, bcnmafiamngcommon.ME002200004Msg, resp
	}

	return true, "", "", resp
}

// SscrpRcvApcSave : W-MNG-SET-01-003 구독 입금 신청 저장
// @Summary :
// @Description :
func SscrpRcvApcSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngset.SscrpRcvApcSaveReqInfo) (bool, string, string) {
	var (
		rcvSt string // 입금 상태
	)

	// 입금신청정보의 입금 상태 조회
	d1 := db.Select(`rcv_st_cd`).Table(`cart_mmb_sttl_rcv_apc`).Where(`sttl_rcv_apc_no = ?`, pRequest.RcvApcNo)
	err := d1.Find(&rcvSt).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcSave-->rcvSt-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200017, err.Error())
		return false, bcnmafiamngcommon.ME002200017, bcnmafiamngcommon.ME002200017Msg
	}

	// 입금요청상태가 입금 완료, 입금 거부 일 경우 저장 불가
	if strings.Compare(pRequest.RcvStCd, "SE00600003") == 0 || strings.Compare(pRequest.RcvStCd, "SE00600004") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcSave-->ReqSt Req.ReqSt: ", pRequest.RcvStCd)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200006)
		return false, bcnmafiamngcommon.ME002200006, bcnmafiamngcommon.ME002200006Msg
	}

	// 입금신청정보의 입금 상태가 불가, 완료 일 경우 저장 불가
	if strings.Compare(rcvSt, "SE00600003") == 0 || strings.Compare(rcvSt, "SE00600004") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartOpenReqSave-->cartOpenReqSt cartOpenReqSt: ", rcvSt)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200007)
		return false, bcnmafiamngcommon.ME002200007, bcnmafiamngcommon.ME002200007Msg
	}

	// 요청정보 확인
	if len(pRequest.RcvApcNo) > 0 && len(pRequest.RcvStCd) > 0 {
		// 입금상태 업데이트
		srvrTime, _ := utility.GetSrvrTime(db)
		d2 := db.Table("cart_mmb_sttl_rcv_apc").Where("sttl_rcv_apc_no = ?", pRequest.RcvApcNo)
		err = d2.Updates(map[string]interface{}{
			"rcv_st_cd": pRequest.RcvStCd,
			"moddt":     srvrTime,
			"modifr":    pAdmnInfo.AdmnRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcSave-->Update", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200005, err.Error())
			return false, bcnmafiamngcommon.ME002200005, bcnmafiamngcommon.ME002200005Msg
		}
	} else {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcSave-->Update-->RequstCheck")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200008)
		return false, bcnmafiamngcommon.ME002200008, bcnmafiamngcommon.ME002200008Msg
	}
	return true, "", ""
}

// SscrpRcvCpltProc : W-MNG-SET-01-004 구독 입금 완료 처리
// @Summary :
// @Description :
func SscrpRcvCpltProc(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngset.SscrpRcvCpltProcReqInfo) (bool, string, string) {
	var (
		sscrpRcvApcDBInfo bmlmafiamngset.SscrpRcvApcDBInfo // 구독입금신청DB정보
	)

	// 입금신청DB정보 조회
	d1 := db.Select(`
				cmsra.cart_reg_id AS cart_reg_id,
				cmsra.rcv_st_cd AS rcv_st_cd,
				cmsra.sttl_apc_pmt_amt AS sttl_apc_pmt_amt,
				cmsra.rcv_sche_amt AS rcv_sche_amt
			`).Table(`cart_mmb_sttl_rcv_apc cmsra`).
		Where(`cmsra.sttl_rcv_apc_no = ?`, pRequest.RcvApcNo)
	err := d1.Find(&sscrpRcvApcDBInfo).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcProc-->sscrpRcvApcDBInfo-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200009, err.Error())
		return false, bcnmafiamngcommon.ME002200009, bcnmafiamngcommon.ME002200009Msg
	}

	if d1.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcProc-->RowsAffected")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200010)
		return false, bcnmafiamngcommon.ME002200010, bcnmafiamngcommon.ME002200010Msg
	}

	// 입금완료, 입금거부 된 요청은 처리 불가
	if strings.Compare(sscrpRcvApcDBInfo.RcvStCd, "SE00600003") == 0 || strings.Compare(sscrpRcvApcDBInfo.RcvStCd, "SE00600004") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcProc-->RcvStCd-->Compare")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200011)
		return false, bcnmafiamngcommon.ME002200011, bcnmafiamngcommon.ME002200011Msg
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	// 구독입금신청 완료 처리
	d2 := tx.Table("cart_mmb_sttl_rcv_apc").Where("sttl_rcv_apc_no = ?", pRequest.RcvApcNo)
	err = d2.Updates(map[string]interface{}{
		"rcv_st_cd": "SE00600003", //입금완료코드
		"rcv_cpldt": srvrTime,
		"rcv_amt":   sscrpRcvApcDBInfo.RcvScheAmt,
		"moddt":     srvrTime,
		"modifr":    pAdmnInfo.AdmnRegId,
	}).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcProc-->CartMmbSttlRcvApc-->Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200012, err.Error())
		return false, bcnmafiamngcommon.ME002200012, bcnmafiamngcommon.ME002200012Msg
	}

	// 정산 현황 업데이트
	err = tx.Exec(`
				UPDATE cart_mmb_sttl_stat cmss
				SET
				cmss.tot_sttl_pmt_amt = cmss.tot_sttl_pmt_amt + cmss.sttl_sche_pmt_amt,
				cmss.sttl_sche_pmt_amt = 0,
				cmss.moddt = ?,
				cmss.modifr = ?
				WHERE cmss.cart_reg_id = ?
			`, srvrTime, pAdmnInfo.AdmnRegId, sscrpRcvApcDBInfo.CartRegId).Error

	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcProc-->CartMmbSttlStat-->Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200012, err.Error())
		return false, bcnmafiamngcommon.ME002200012, bcnmafiamngcommon.ME002200012Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "SscrpRcvApcProc-->Update->Commit Error")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200016, txErr.Error())
		return false, bcnmafiamngcommon.ME002200016, bcnmafiamngcommon.ME002200013Msg
	}

	return true, "", ""
}

// SscrpRcvRejProc : W-MNG-SET-01-005 구독 입금 거부 처리
// @Summary :
// @Description :
func SscrpRcvRejProc(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngset.SscrpRcvRejProcReqInfo) (bool, string, string) {
	var (
		sscrpRcvApcDBInfo bmlmafiamngset.SscrpRcvApcDBInfo // 구독입금신청DB정보
	)

	// 입금신청DB정보 조회
	d1 := db.Select(`
				cmsra.cart_reg_id AS cart_reg_id,
				cmsra.rcv_st_cd AS rcv_st_cd,
				cmsra.sttl_apc_pmt_amt AS sttl_apc_pmt_amt,
				cmsra.rcv_sche_amt AS rcv_sche_amt
			`).Table(`cart_mmb_sttl_rcv_apc cmsra`).
		Where(`cmsra.sttl_rcv_apc_no = ?`, pRequest.RcvApcNo)
	err := d1.Find(&sscrpRcvApcDBInfo).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcProc-->sscrpRcvApcDBInfo-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200009, err.Error())
		return false, bcnmafiamngcommon.ME002200009, bcnmafiamngcommon.ME002200009Msg
	}

	if d1.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcProc-->RowsAffected")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200010)
		return false, bcnmafiamngcommon.ME002200010, bcnmafiamngcommon.ME002200010Msg
	}

	// 입금완료, 입금거부 된 요청은 처리 불가
	if strings.Compare(sscrpRcvApcDBInfo.RcvStCd, "SE00600003") == 0 || strings.Compare(sscrpRcvApcDBInfo.RcvStCd, "SE00600004") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcProc-->RcvStCd-->Compare")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200011)
		return false, bcnmafiamngcommon.ME002200011, bcnmafiamngcommon.ME002200011Msg
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	// 구독 입금 신청 입금 거부 처리
	d2 := tx.Table("cart_mmb_sttl_rcv_apc").Where("sttl_rcv_apc_no = ?", pRequest.RcvApcNo)
	err = d2.Updates(map[string]interface{}{
		"rcv_st_cd":   "SE00600004",
		"rcv_rejdt":   srvrTime,
		"rcv_rej_rsn": pRequest.RcvRejRsn,
		"moddt":       srvrTime,
		"modifr":      pAdmnInfo.AdmnRegId,
	}).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcProc-->CartMmbSttlRcvApc-->Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200014, err.Error())
		return false, bcnmafiamngcommon.ME002200014, bcnmafiamngcommon.ME002200014Msg
	}

	// 정산 현황 업데이트
	err = tx.Exec(`
				UPDATE cart_mmb_sttl_stat cmss
				SET
				usttl_pmt_amt = usttl_pmt_amt + sttl_sche_pmt_amt,
				sttl_sche_pmt_amt = 0,
				cmss.moddt = ?,
				cmss.modifr = ?
				WHERE cmss.cart_reg_id = ?
			`, srvrTime, pAdmnInfo.AdmnRegId, sscrpRcvApcDBInfo.CartRegId).Error

	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpRcvApcProc-->CartMmbSttlStat-->Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200015, err.Error())
		return false, bcnmafiamngcommon.ME002200015, bcnmafiamngcommon.ME002200015Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "SscrpRcvRejProc->Commit Error")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200016, txErr.Error())
		return false, bcnmafiamngcommon.ME002200016, bcnmafiamngcommon.ME002200015Msg
	}

	return true, "", ""
}

// SposRcvApcListInq : 후원입금신청목록조회
// @Summary :
// @Description :
func SposRcvApcListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngset.SposRcvApcListReq) (bool, string, string, bmlmafiamngset.SposRcvApcListReply) {
	var (
		resp bmlmafiamngset.SposRcvApcListReply

		escStr = bcnmafiacart.EscStr
	)

	// 후원 입금 신청 목록 조회
	d1 := db.Select(`
		cmsra.pint_rcv_apc_no AS rcv_apc_no,
		c.cart_nm AS cart_nm,
		cmsra.rcv_apcdt AS rcv_apcdt,
		mi.nick AS nick,
		cc1.com_cd AS rcv_st,
		cmsra.rcv_apc_pint AS rcv_apc_pint,
		cmsra.pint_cvs_amt AS pint_cvs_amt,
		cmsra.rcv_sche_amt AS rcv_sche_amt,
		cmsra.rcv_cpldt AS rcv_cpldt,
		cmsra.rcv_amt AS rcv_amt
	`)
	d1 = d1.Table(`cart_mmb_spos_rcv_apc cmsra`)
	d1 = d1.Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = cmsra.mmb_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart c ON c.cart_reg_id = cmsra.cart_reg_id`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd FROM com_cd_info WHERE com_cd_grp_id = 'SE006' AND use_yn = 'Y') cc1 ON cc1.com_cd = cmsra.rcv_st_cd`)

	// 닉네임
	if len(pRequest.Nick) > 0 {
		d1 = d1.Where(`mi.nick LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.Nick, escStr), escStr)
	}

	// 회원번호
	if len(pRequest.MmbNo) > 0 {
		d1 = d1.Where(`mi.mmb_no LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.MmbNo, escStr), escStr)
	}

	// 이메일
	if len(pRequest.Eml) > 0 {
		d1 = d1.Where(`mi.eml LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.Eml, escStr), escStr)
	}

	// 핸드폰 번호
	if len(pRequest.CphoneNo) > 0 {
		d1 = d1.Where(`mi.cphone_no LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.CphoneNo, escStr), escStr)
	}

	// 카르텔 명
	if len(pRequest.CartNm) > 0 {
		d1 = d1.Where(`c.cart_nm LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.CartNm, escStr), escStr)
	}

	// 입금신청포인트범위 조회
	if pRequest.StrRcvApcPint > 0 && pRequest.EndRcvApcPint == 0 {

		d1 = d1.Where(`cmsra.rcv_apc_pint >= ?`, pRequest.StrRcvApcPint)

	} else if pRequest.StrRcvApcPint > 0 && pRequest.EndRcvApcPint > 0 {

		if pRequest.StrRcvApcPint > pRequest.EndRcvApcPint {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "rcv_apc_pint-->Compare")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200018)
			return false, bcnmafiamngcommon.ME002200018, bcnmafiamngcommon.ME002200018Msg, resp
		}

		d1 = d1.Where(`cmsra.rcv_apc_pint BETWEEN ? AND ?`, pRequest.StrRcvApcPint, pRequest.EndRcvApcPint)

	} else if pRequest.StrRcvApcPint == 0 && pRequest.EndRcvApcPint > 0 {

		d1 = d1.Where(`cmsra.rcv_apc_pint <= ?`, pRequest.EndRcvApcPint)
	}

	// 포인트 환산 금액 범위 조회
	if pRequest.StrPintCvsAmt > 0 && pRequest.EndPintCvsAmt == 0 {
		d1 = d1.Where(`cmsra.pint_cvs_amt >= ?`, pRequest.StrPintCvsAmt)
	} else if pRequest.StrPintCvsAmt > 0 && pRequest.EndPintCvsAmt > 0 {
		if pRequest.StrPintCvsAmt > pRequest.EndPintCvsAmt {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "pint_cvs_amt-->Compare")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200019)
			return false, bcnmafiamngcommon.ME002200019, bcnmafiamngcommon.ME002200019Msg, resp
		}
		d1 = d1.Where(`cmsra.pint_cvs_amt BETWEEN ? AND ?`, pRequest.StrPintCvsAmt, pRequest.EndPintCvsAmt)
	} else if pRequest.StrPintCvsAmt == 0 && pRequest.EndPintCvsAmt > 0 {
		d1 = d1.Where(`cmsra.pint_cvs_amt <= ?`, pRequest.EndPintCvsAmt)
	}

	// 입금 금액 범위 조회
	if pRequest.StrRcvAmt > 0 && pRequest.EndRcvAmt == 0 {
		d1 = d1.Where(`cmsra.rcv_amt > ?`, pRequest.StrRcvAmt)
	} else if pRequest.StrRcvAmt > 0 && pRequest.EndRcvAmt > 0 {
		if pRequest.StrRcvAmt > pRequest.EndRcvAmt {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "rcv_amt-->Compare")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200020)
			return false, bcnmafiamngcommon.ME002200020, bcnmafiamngcommon.ME002200020Msg, resp
		}
		d1 = d1.Where(`cmsra.rcv_amt BETWEEN ? AND ?`, pRequest.StrRcvAmt, pRequest.EndRcvAmt)
	} else if pRequest.StrRcvAmt == 0 && pRequest.EndRcvAmt > 0 {
		d1 = d1.Where(`cmsra.rcv_amt <= ?`, pRequest.EndRcvAmt)
	}

	if len(pRequest.RcvStCd) > 0 {
		// 입금상태조회
		switch pRequest.RcvStCd {
		case "SE00600001":
			d1 = d1.Where(`cmsra.rcv_st_cd = "SE00600001"`)
		case "SE00600002":
			d1 = d1.Where(`cmsra.rcv_st_cd = "SE00600002"`)
		case "SE00600003":
			d1 = d1.Where(`cmsra.rcv_st_cd = "SE00600003"`)
		case "SE00600004":
			d1 = d1.Where(`cmsra.rcv_st_cd = "SE00600004"`)
		}
	}

	// 입금일 검색 구분 조회
	if len(pRequest.RcvDaySrchDvCd) > 0 {
		switch pRequest.RcvDaySrchDvCd {
		case "SE00700001":
			d1 = d1.Where(`cmsra.rcv_apcdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
		case "SE00700002":
			d1 = d1.Where(`cmsra.rcv_cpldt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
		}
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.SposRcvApcList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvApcListInq-->SposRcvApcList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200021, err.Error())
		return false, bcnmafiamngcommon.ME002200021, bcnmafiamngcommon.ME002200021Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SposRcvApcList == nil {
		resp.SposRcvApcList = make([]bmlmafiamngset.SposRcvApcList, 0)
	}

	return true, "", "", resp
}

// SposRcvApcDtlsInfoInq : 후원입금신청상세정보조회
// @Summary :
// @Description :
func SposRcvApcDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngset.SposRcvApcDtlsReq) (bool, string, string, bmlmafiamngset.SposRcvApcDtlsRepl) {
	var (
		resp bmlmafiamngset.SposRcvApcDtlsRepl
	)

	// 구독 입금 신청 상세 조회
	d1 := db.Select(`
		cmsra.pint_rcv_apc_no AS rcv_apc_no,
		c.cart_nm AS cart_nm,
		cmsra.rcv_st_cd AS rcv_st_cd,
		cmsra.rcv_apcdt AS rcv_apcdt,
		mi.nick AS nick,
		mi.mmb_no AS mmb_no,
		mi.eml AS eml,
		mi.cphone_no AS cphone_no,
		cmsra.rcv_apc_pint AS rcv_apc_pint,
		cmsra.pint_cvs_amt AS pint_cvs_amt,
		cmsra.spos_comm_rt AS spos_comm_rt,
		cmsra.spos_comm AS spos_comm,
		cmsra.spos_comm_excl_amt AS spos_comm_excl_amt,
		cmsra.vat_rt AS vat_rt,
		cmsra.vat AS vat,
		cmsra.rcv_comm AS rcv_comm,
		cmsra.rcv_sche_amt AS rcv_sche_amt,
		cmsra.rcv_cpldt AS rcv_cpldt,
		cmsra.rcv_amt AS rcv_amt,
		cmsra.finco_cd AS finco,
		cmsra.fin_info AS rcv_acct_no,
		cmsra.fin_ownr_nm AS rcptr_nm,
		cmsra.rcv_rejdt AS rcv_rejdt,
		cmsra.rcv_rej_rsn AS rcv_rej_rsn
	`)
	d1 = d1.Table(`(SELECT * FROM cart_mmb_spos_rcv_apc WHERE pint_rcv_apc_no = ?) AS cmsra`, pRequest.RcvApcNo)
	d1 = d1.Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = cmsra.mmb_reg_id`)
	d1 = d1.Joins(`INNER JOIN cart c ON c.cart_reg_id = cmsra.cart_reg_id`)

	err := d1.Find(&resp).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvApcDtlsInfoInq-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200022, err.Error())
		return false, bcnmafiamngcommon.ME002200022, bcnmafiamngcommon.ME002200022Msg, resp
	}

	return true, "", "", resp
}

// SposRcvApcSave : 후원입금신청저장
// @Summary :
// @Description :
func SposRcvApcSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngset.SposRcvApcSaveReqInfo) (bool, string, string) {
	var (
		rcvSt string // 입금 상태
	)

	// 후원입금신청정보의 입금 상태 조회
	d1 := db.Select(`rcv_st_cd`).Table(`cart_mmb_spos_rcv_apc`).Where(`pint_rcv_apc_no = ?`, pRequest.RcvApcNo)
	err := d1.Find(&rcvSt).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvApcSave-->rcvSt-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200017, err.Error())
		return false, bcnmafiamngcommon.ME002200017, bcnmafiamngcommon.ME002200017Msg
	}

	// 입금요청상태가 입금 완료, 입금 거부 일 경우 업데이트 불가
	if strings.Compare(pRequest.RcvStCd, "SE00600003") == 0 || strings.Compare(pRequest.RcvStCd, "SE00600004") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvApcSave-->rcvSt Req.RcvSt: ", pRequest.RcvStCd)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200006)
		return false, bcnmafiamngcommon.ME002200006, bcnmafiamngcommon.ME002200006Msg
	}

	// 후원입금신청정보의 입금 상태가 거부, 완료 일 경우 업데이트 불가
	if strings.Compare(rcvSt, "SE00600003") == 0 || strings.Compare(rcvSt, "SE00600004") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvApcSave-->rcvSt rcvSt: ", rcvSt)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200007)
		return false, bcnmafiamngcommon.ME002200007, bcnmafiamngcommon.ME002200007Msg
	}

	// 요청정보 확인
	if len(pRequest.RcvApcNo) > 0 && len(pRequest.RcvStCd) > 0 {
		// 입금상태 업데이트
		srvrTime, _ := utility.GetSrvrTime(db)
		d2 := db.Table("cart_mmb_spos_rcv_apc").Where("pint_rcv_apc_no = ?", pRequest.RcvApcNo)
		err = d2.Updates(map[string]interface{}{
			"rcv_st_cd": pRequest.RcvStCd,
			"moddt":     srvrTime,
			"modifr":    pAdmnInfo.AdmnRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvApcSave-->Update", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200023, err.Error())
			return false, bcnmafiamngcommon.ME002200023, bcnmafiamngcommon.ME002200023Msg
		}
	} else {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvApcSave-->Update-->RequstCheck")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200008)
		return false, bcnmafiamngcommon.ME002200008, bcnmafiamngcommon.ME002200008Msg
	}
	return true, "", ""
}

// SposRcvCpltProc : 후원입금완료처리
// @Summary :
// @Description :
func SposRcvCpltProc(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngset.SposRcvCpltProcReqInfo) (bool, string, string) {
	var (
		sscrpRcvApcDBInfo bmlmafiamngset.SposRcvApcDBInfo // 후원입금신청DB정보
	)

	// 후원입금신청DB정보 조회
	d1 := db.Select(`
				cmsra.cart_reg_id AS cant_reg_id,
				cmsra.mmb_reg_id As mmb_reg_id,
				cmsra.rcv_st_cd AS rcv_st_cd,
				cmsra.rcv_apc_pint AS rcv_apc_pint,
				cmsra.rcv_sche_amt AS rcv_sche_amt
			`).Table(`cart_mmb_spos_rcv_apc cmsra`).
		Where(`cmsra.pint_rcv_apc_no = ?`, pRequest.RcvApcNo)
	err := d1.Find(&sscrpRcvApcDBInfo).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvCpltProc-->sscrpRcvApcDBInfo-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200024, err.Error())
		return false, bcnmafiamngcommon.ME002200024, bcnmafiamngcommon.ME002200024Msg
	}

	if d1.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvCpltProc-->RowsAffected")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200010)
		return false, bcnmafiamngcommon.ME002200010, bcnmafiamngcommon.ME002200010Msg
	}

	// 입금완료, 입금거부 된 요청은 처리 불가
	if strings.Compare(sscrpRcvApcDBInfo.RcvStCd, "SE00600003") == 0 || strings.Compare(sscrpRcvApcDBInfo.RcvStCd, "SE00600004") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvCpltProc-->RcvStCd-->Compare")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200011)
		return false, bcnmafiamngcommon.ME002200011, bcnmafiamngcommon.ME002200011Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 입금완료시 후원입금신청 업데이트
	d2 := db.Table("cart_mmb_spos_rcv_apc").Where("pint_rcv_apc_no = ?", pRequest.RcvApcNo)
	err = d2.Updates(map[string]interface{}{
		"rcv_st_cd": "SE00600003",
		"rcv_cpldt": srvrTime,
		"rcv_amt":   sscrpRcvApcDBInfo.RcvScheAmt,
		"moddt":     srvrTime,
		"modifr":    pAdmnInfo.AdmnRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvCpltProc-->Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200025, err.Error())
		return false, bcnmafiamngcommon.ME002200025, bcnmafiamngcommon.ME002200025Msg
	}

	return true, "", ""
}

// SposRcvRejProc : 후원입금거부처리
// @Summary :
// @Description :
func SposRcvRejProc(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngset.SposRcvRejProcReqInfo) (bool, string, string) {
	var (
		SposRcvApcDBInfo bmlmafiamngset.SposRcvApcDBInfo // 후원입금신청DB정보

		sposRcvApcMmbInfo bmlmafiamem.MmbInfo
	)

	// 후원입금신청DB정보 조회
	d1 := db.Select(`
				cmsra.cart_spos_rcv_apc_reg_id AS cart_spos_rcv_apc_reg_id,
				cmsra.cart_reg_id AS cart_reg_id,
				cmsra.mmb_reg_id AS mmb_reg_id,
				cmsra.rcv_st_cd AS rcv_st_cd,
				cmsra.rcv_apc_pint AS rcv_apc_pint,
				cmsra.rcv_sche_amt AS rcv_sche_amt
			`).Table(`cart_mmb_spos_rcv_apc cmsra`).
		Where(`cmsra.pint_rcv_apc_no = ?`, pRequest.RcvApcNo)
	err := d1.Find(&SposRcvApcDBInfo).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvRejProc-->SposRcvApcDBInfo-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200024, err.Error())
		return false, bcnmafiamngcommon.ME002200024, bcnmafiamngcommon.ME002200024Msg
	}

	if d1.RowsAffected != 1 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvRejProc-->RowsAffected")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200010)
		return false, bcnmafiamngcommon.ME002200010, bcnmafiamngcommon.ME002200010Msg
	}

	resultFlag, errCd, errMsg, sposRcvApcMmbInfo := GetMmbInfo(db, SposRcvApcDBInfo.MmbRegId, "")
	if !resultFlag {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvRejProc-->GetMmbInfo-->errCd", errCd)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvRejProc-->GetMmbInfo-->errMsg", errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 입금완료, 입금거부 된 요청은 처리 불가
	if strings.Compare(SposRcvApcDBInfo.RcvStCd, "SE00600003") == 0 || strings.Compare(SposRcvApcDBInfo.RcvStCd, "SE00600004") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvRejProc-->RcvStCd-->Compare")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200011)
		return false, bcnmafiamngcommon.ME002200011, bcnmafiamngcommon.ME002200011Msg
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	// 입금거부시 정신신청 업데이트
	d3 := tx.Table("cart_mmb_spos_rcv_apc").Where("pint_rcv_apc_no = ?", pRequest.RcvApcNo)
	err = d3.Updates(map[string]interface{}{
		"rcv_st_cd":   "SE00600004",
		"rcv_rejdt":   srvrTime,
		"rcv_rej_rsn": pRequest.RcvRejRsn,
		"moddt":       srvrTime,
		"modifr":      pAdmnInfo.AdmnRegId,
	}).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvRejProc-->Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200026, err.Error())
		return false, bcnmafiamngcommon.ME002200026, bcnmafiamngcommon.ME002200026Msg
	}

	// 카르텔회원보유후원포인트정보 검증
	ok, errCd, errMsg, orgStr := bizmafiaservice.GetCartMmbHoldSposPintInfo(db, sposRcvApcMmbInfo, SposRcvApcDBInfo.MmbRegId, SposRcvApcDBInfo.CartRegId)
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvRejProc-->GetCartMmbHoldSposPintInfo-->Validation", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, errCd, err.Error())
		tx.Rollback()
		return false, errCd, errMsg
	}

	// 포인트출금거부트랜젝션
	ok, err = PintWdrwRejWithTx(tx, pAdmnInfo, SposRcvApcDBInfo.MmbRegId, SposRcvApcDBInfo.CartRegId, SposRcvApcDBInfo.RcvScheAmt, orgStr.SposHoldPint, SposRcvApcDBInfo.CartSposRcvApcRegId)
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SposRcvRejProc-->PintWdrwRejWithTx", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "SposRcvRejProc->Commit Error")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200016, txErr.Error())
		return false, bcnmafiamngcommon.ME002200016, bcnmafiamngcommon.ME002200026Msg
	}

	return true, "", ""
}

package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngpint "bcapi/com/bizconst/mafiamng/mngpint"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngpint "bcapi/com/bizmodels/mafiamng/mngpint"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"database/sql"
	"fmt"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// PintChagPmtListInq : 포인트충전결제목록조회
// @Summary :
// @Description :
func PintChagPmtListInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngpint.PintChagPmtListReq) (bool, string, string, bmlmafiamngpint.PintChagPmtListReply) {
	var (
		resp bmlmafiamngpint.PintChagPmtListReply

		escStr = bcnmafiacart.EscStr
	)

	d1 := db.Select(`
		mi.mmb_no AS mmb_no,
		mi.nick AS nick,
		pcpi.chag_pmt_no AS chag_pmt_no,
		cc1.com_cd_nm AS pmt_typ,
		mlpmi.pmt_metd_nm AS pmt_metd_nm,
		pcpi.mble_os_cd AS mble_os,
		pcpi.chag_pint AS chag_pint,
		cc2.com_cd_nm AS pmt_st,
		pcpi.pmt_amt AS pmt_amt,
		pcpi.pmt_cpldt AS pmt_cpldt,
		pcpi.pmt_cancldt AS pmt_cancldt
				`).
		Table(`(SELECT chag_pmt_no, mmb_reg_id, pmt_typ_cd, mble_os_cd, chag_pint, pmt_st_cd, pmt_amt, pmt_cpldt, pmt_cancldt, pmt_metd_reg_id FROM pint_chag_pmt_info) AS pcpi`).
		Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = pcpi.mmb_reg_id`).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM003' AND use_yn = 'Y') cc1 ON cc1.com_cd = pcpi.pmt_typ_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM004' AND use_yn = 'Y') cc2 ON cc2.com_cd = pcpi.pmt_st_cd").
		Joins(`LEFT OUTER JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = pcpi.pmt_metd_reg_id`).Order(`pcpi.pmt_cpldt DESC`)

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

	// 결제 상태
	if len(pRequest.PmtStCd) > 0 {
		switch pRequest.PmtStCd {
		case "PM00400001":
			d1 = d1.Where(`pcpi.pmt_st_cd = "PM00400001"`)
		case "PM00400002":
			d1 = d1.Where(`pcpi.pmt_st_cd = "PM00400002"`)
		case "PM00400003":
			d1 = d1.Where(`pcpi.pmt_st_cd = "PM00400003"`)
		case "PM00400004":
			d1 = d1.Where(`pcpi.pmt_st_cd = "PM00400004"`)
		case "PM00400005":
			d1 = d1.Where(`pcpi.pmt_st_cd = "PM00400005"`)
		case "PM00400006":
			d1 = d1.Where(`pcpi.pmt_st_cd = "PM00400006"`)
		case "PM00400007":
			d1 = d1.Where(`pcpi.pmt_st_cd = "PM00400007"`)
		case "PM00400008":
			d1 = d1.Where(`pcpi.pmt_st_cd = "PM00400008"`)
		case "PM00400009":
			d1 = d1.Where(`pcpi.pmt_st_cd = "PM00400009"`)
		}
	}

	// 검색일 구분 기간 검색
	if len(pRequest.SrchTrmDvCd) > 0 {
		switch pRequest.SrchTrmDvCd {
		case "PM00800001":
			d1 = d1.Where(`pcpi.pmtdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.StrSrcdy, pRequest.EndSrcdy)
		case "PM00800002":
			d1 = d1.Where(`pcpi.pmt_cancldt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.StrSrcdy, pRequest.EndSrcdy)
		}
	}

	// 충전 포인트 범위 검색
	if pRequest.StrChagPint > 0 && pRequest.EndChagPint == 0 {
		d1 = d1.Where(`pcpi.chag_pint >= ?`, pRequest.StrChagPint)
	} else if pRequest.StrChagPint > 0 && pRequest.EndChagPint > 0 {
		if pRequest.StrChagPint > pRequest.EndChagPint {
			//utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "pmt_amt-->Compare")
			//utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500001)
			return false, bcnmafiamngcommon.ME002500001, bcnmafiamngcommon.ME002500001Msg, resp
		}
		d1 = d1.Where(`pcpi.chag_pint BETWEEN ? AND ?`, pRequest.StrChagPint, pRequest.EndChagPint)
	} else if pRequest.StrChagPint == 0 && pRequest.EndChagPint > 0 {
		d1 = d1.Where(`pcpi.chag_pint <= ?`, pRequest.EndChagPint)
	}

	// 결제 금액 범위 검색
	if pRequest.StrPmtAmt > 0 && pRequest.EndPmtAmt == 0 {
		d1 = d1.Where(`pcpi.pmt_amt >= ?`, pRequest.StrPmtAmt)
	} else if pRequest.StrPmtAmt > 0 && pRequest.EndPmtAmt > 0 {
		if pRequest.StrPmtAmt > pRequest.EndPmtAmt {
			//utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "pmt_amt-->Compare")
			//utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500001)
			return false, bcnmafiamngcommon.ME002500001, bcnmafiamngcommon.ME002500001Msg, resp
		}
		d1 = d1.Where(`pcpi.pmt_amt BETWEEN ? AND ?`, pRequest.StrPmtAmt, pRequest.EndPmtAmt)
	} else if pRequest.StrPmtAmt == 0 && pRequest.EndPmtAmt > 0 {
		d1 = d1.Where(`pcpi.pmt_amt <= ?`, pRequest.EndPmtAmt)
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.PintChagPmtList)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtListInq-->Scan", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500002, err.Error())
		return false, bcnmafiamngcommon.ME002500002, bcnmafiamngcommon.ME002500002Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.PintChagPmtList == nil {
		resp.PintChagPmtList = make([]bmlmafiamngpint.PintChagPmtList, 0)
	}

	return true, "", "", resp
}

// PintChagPmtDtlsInq : 포인트충전결제상세조회
// @Summary :
// @Description :
func PintChagPmtDtlsInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngpint.PintChagPmtDtlsReq) (bool, string, string, bmlmafiamngpint.PintChagPmtDtlsReply) {
	var resp bmlmafiamngpint.PintChagPmtDtlsReply

	// 결제 상세 정보
	d1 := db.Select(`
		pcpi.chag_pmt_no AS chag_pmt_no,
		mi.nick AS nick,
		mi.mmb_no AS mmb_no,
		cc1.com_cd_nm AS mmb_st,
		pcpi.mble_os_cd AS mble_os,
		p.pint_nm AS chag_pint_nm,
		cc2.com_cd_nm AS pmt_typ,
		pcpi.itlm_mms_cnt AS itlm_mms_cnt,
		pcpi.chag_pint AS chag_pint,
		mlpmi.pmt_metd_nm AS pmt_metd_nm,
		cc3.com_cd_nm AS pmt_st,
		cc4.com_cd_nm AS isd_pmt_st_cd,
		pcpi.pmt_reqdt AS pmt_reqdt,
		pcpi.pmt_cpldt AS pmt_cpldt,
		pcpi.pmt_amt AS pmt_amt,
		pcpi.legt_trsn_no AS tx_no,
		pcpi.legt_pmt_apv_no AS pmt_apv_no,
		pcpi.pg_trsc_no AS pg_trsc_no,
		pcpi.pg_ordr_no AS pg_ordr_no,
		pcpi.pmt_cancldt AS pmt_cancldt,
		pcpi.legt_can_trsn_no AS pmt_can_tx_no,
		pcpi.pmt_can_rsn AS pmt_can_rsn
				`).
		Table(`(SELECT
					mmb_reg_id,
					pint_chag_reg_id,
					pmt_typ_cd,
					chag_pmt_no,
					mble_os_cd,
					itlm_mms_cnt,
					chag_pint,
					pmt_metd_reg_id,
					pmt_st_cd,
					isd_pmt_st_cd,
					pmt_reqdt,
					pmt_cpldt,
					pmt_amt,
					legt_trsn_no,
					legt_pmt_apv_no,
					pg_trsc_no,
					pg_ordr_no,
					pmt_cancldt,
					legt_can_trsn_no,
					pmt_can_rsn
				FROM pint_chag_pmt_info WHERE chag_pmt_no = ? AND mmb_reg_id = (SELECT mi2.mmb_reg_id FROM mmb_info mi2 WHERE mi2.mmb_no = ?)) AS pcpi`, pRequest.ChagPmtNo, pRequest.MmbNo).
		Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = pcpi.mmb_reg_id`).
		Joins(`INNER JOIN pint_chag_info pci ON pci.pint_chag_reg_id = pcpi.pint_chag_reg_id`).
		Joins(`INNER JOIN pint p ON p.pint_reg_id = pci.pint_reg_id`).
		Joins(`LEFT OUTER JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = pcpi.pmt_metd_reg_id AND mlpmi.mmb_reg_id = pcpi.mmb_reg_id`).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM003' AND use_yn = 'Y') cc2 ON cc2.com_cd = pcpi.pmt_typ_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM004' AND use_yn = 'Y') cc3 ON cc3.com_cd = pcpi.pmt_st_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM009' AND use_yn = 'Y') cc4 ON cc4.com_cd = pcpi.isd_pmt_st_cd")

	if err := d1.Find(&resp).Error; err != nil {
		//utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtInfoInq-->PmtDtlsInfo-->Find")
		//utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500003, err.Error())
		return false, bcnmafiamngcommon.ME002500003, bcnmafiamngcommon.ME002500004Msg, resp
	}

	return true, "", "", resp
}

// PintChagPmtCan : 포인트충전결제취소
// @Summary :
// @Description :
func PintChagPmtCan(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngpint.PintChagPmtCanReqInfo) (bool, string, string) {

	var ()

	// 결제취소대상 회원정보 조회
	ok, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintChagPmtCan->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 유료 포인트 조회
	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiamngpint.PintStUse, bcnmafiamngpint.PintDvCdPy)
	if err := dbPint.Find(&pint).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintChagPmtCan->Find", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 포인트 충전 결제 정보 조회
	var pintChagPmtInfo dbmlmafiapint.PintChagPmtInfo
	d1 := db.Table("pint_chag_pmt_info")
	d1 = d1.Where("chag_pmt_no = ? AND pmt_st_cd = ? AND mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.ChagPmtNo, bcnmafiacart.PmtStCompletePayment, pRequest.MmbNo)
	if err := d1.Take(&pintChagPmtInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cpltSscrpPmtInfo->Take", err)
		return false, bcnmafiamngcommon.ME002500012, bcnmafiamngcommon.ME002500013Msg
	}

	// 결제 취소 대상 회원 보유 포인트 조회
	ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPint(db, pintChagPmtInfo.MmbRegId, pint.PintRegId)
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintChagPmtCan->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 보유 포인트 부족 시 리턴
	if mmbHoldPint.HoldPint < pintChagPmtInfo.ChagPint {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintChagPmtCan", fmt.Sprintf("[insufficient point balance] mmbHoldPintAmt: %v < canPintAmt: %v", mmbHoldPint.HoldPint, pintChagPmtInfo.ChagPint))
		return false, bcnmafiamngcommon.ME0003040007, bcnmafiamngcommon.ME0003040007Msg
	}

	/*
		1. pint_chag_pmt_info 	-> 상태코드[환불완료], PG응답 업데이트
		2. pint_use 			-> 사용 데이터 생성
		3. pint 				-> 사용 포인트 증가 (string Exec)
		4. mmb_hold_pint 		-> 보유 포인트 감소 (string Exec)
		5. PG 승인취소(외부API)
	*/
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. pint_chag_pmt_info '환불중' 업데이트
	pintChagPmtInfo.PmtStCd = bcnmafiacart.PmtStRefdInProgress // 환불중 -> 실제 승인취소 후 '환불완료'로 업데이트됨
	if err := tx.Updates(&pintChagPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintChagPmtCan->Updates(&cpltChagPmtInfo)", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 2. pint_use '충전취소' 생성
	pintUse := dbmlmafiapint.PintUse{
		PintUseRegId: utility.MakeBizID(bcnmafiamngpint.PrefixRegIdPintUse, bcnmafiamngpint.SuffixRegId4),
		PintUseNo:    utility.MakeBizNumber(bcnmafiamngpint.PrefixNoPintUse, bcnmafiamngpint.SuffixNo18),
		PintRegId:    pint.PintRegId,
		MmbRegId:     pintChagPmtInfo.MmbRegId,
		UsePint:      pintChagPmtInfo.ChagPint,
		PintUseCd:    bcnmafiamngpint.PintUseCdChagCan,
		PintUseStCd:  bcnmafiamngpint.PintUseStCdCplt,
		PintUsedy:    srvrTime,
		RelnKy:       pintChagPmtInfo.PintChagPmtRegId,
	}

	if err := tx.Create(&pintUse).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PintChagPmtCan->Create(&pintUse)", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 3. pint '사용 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint
		SET tot_use_pint = tot_use_pint + ?
		WHERE pint_reg_id = ?`, pintChagPmtInfo.ChagPint, pint.PintRegId)
	if err := txPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogHookMSTeams, "PintChagPmtCan->Exec", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogHookMSTeams, "PintChagPmtCan->Exec", "txPintUpdate.RowsAffected != 1")
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 4. mmb_hold_pint '보유 포인트' 업데이트
	txMmbHoldPintUpdate := tx.Exec(`
		UPDATE mmb_hold_pint
		SET hold_pint = hold_pint - ?,
		    moddt = NOW(),
		    modifr = ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND hold_pint = ?`, pintChagPmtInfo.ChagPint, sql.NullString{String: mmbInfo.MmbRegId, Valid: true}, mmbInfo.MmbRegId, pint.PintRegId, mmbHoldPint.HoldPint)
	if err := txMmbHoldPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogHookMSTeams, "PintChagPmtCan->Exec", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txMmbHoldPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogHookMSTeams, "PintChagPmtCan->Exec", "txMmbHoldPintUpdate.RowsAffected != 1")
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	payAcsTkn, err := GetPGAcsTkn(pAdmnInfo)
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan->GetPGAcsTkn", err)
		return false, bcnmafiamngcommon.ME002500020, bcnmafiamngcommon.ME002500013Msg
	}

	// 성공된 결제건을 바탕으로 결제취소 로직에 사용될 payResForCancel 생성
	payResForCancel := utility.BillKeycommonRes{
		Content: &utility.BillKeyCommonContent{
			ID:      &pintChagPmtInfo.PgTrscNo.String,
			Transeq: &pintChagPmtInfo.LegtTrsnNo.String,
		},
	}

	ok, payCancelRes := VoidTransaction(payAcsTkn, pAdmnInfo, decimal.NewFromInt(pintChagPmtInfo.PmtAmt), payResForCancel)
	if !ok {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->VoidTransaction", err)
		return false, bcnmafiamngcommon.ME002500013, bcnmafiamngcommon.ME002500013Msg
	}

	// 포인트충전결제정보 업데이트
	pintChagPmtInfo.PmtStCd = bcnmafiacart.PmtStPmtCan    // 결제취소
	pintChagPmtInfo.IsdPmtStCd = bcnmafiacart.PmtStPmtCan // 결제취소
	pintChagPmtInfo.PmtCancldt = sql.NullTime{Time: srvrTime, Valid: true}
	pintChagPmtInfo.LegtCanTrsnNo = sql.NullString{String: *payCancelRes.Content.TranSeq, Valid: true}
	pintChagPmtInfo.PmtCanRsn = sql.NullString{String: pRequest.PmtCanRsn, Valid: true}
	if err := tx.Updates(&pintChagPmtInfo).Error; err != nil {
		//utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500022, err.Error())
		return false, bcnmafiamngcommon.ME002500022, bcnmafiamngcommon.ME002500013Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->tx Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500021)
		return false, bcnmafiamngcommon.ME002500021, bcnmafiamngcommon.ME002500013Msg
	}

	return true, "", ""
}

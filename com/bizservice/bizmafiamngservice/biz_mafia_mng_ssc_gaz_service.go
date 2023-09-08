package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngssc "bcapi/com/bizmodels/mafiamng/mngssc"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"gorm.io/gorm"
)

// SscrpPmtListInq : 구독결제목록조회
// @Summary :
// @Description :
func SscrpPmtListInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngssc.SscrpPmtListReqInfo) (bool, string, string, bmlmafiamngssc.SscrpPmtListReply) {
	var (
		resp bmlmafiamngssc.SscrpPmtListReply

		escStr = bcnmafiacart.EscStr
	)

	d1 := db.Select(`
		c.cart_nm AS cart_nm,
		spi.sscrp_plan_nm AS plan_nm,제
		mi.nick AS nick,
		spi.pmtdt AS pmtdt,
		spi.pmt_no AS pmt_no,	
		CONCAT(DATE_FORMAT(spi.sscrp_strdt, '%Y-%m-%d'), '~', DATE_FORMAT(spi.sscrp_enddt, '%Y-%m-%d')) AS sscrp_trm,
		spi.sscrp_mms_cnt AS sscrp_mms_cnt,
		spi.sscrp_amt AS sscrp_amt,
		spi.lst_pmt_amt AS pmt_amt,
		cc1.com_cd_nm AS pmt_typ,
		cc2.com_cd_nm AS pmt_st_nm
				`).
		Table(`(SELECT mmb_reg_id, sscrp_plan_nm, pmtdt, pmt_no, sscrp_strdt, sscrp_enddt, sscrp_mms_cnt, sscrp_amt, lst_pmt_amt, pmt_typ_cd, pmt_st_cd FROM sscrp_pmt_info) spi`).
		Joins(`INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id`).
		Joins(`INNER JOIN cart c ON sp.cart_reg_id = c.cart_reg_id`).
		Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = spi.mmb_reg_id`).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM003' AND use_yn = 'Y') cc1 ON cc1.com_cd = spi.pmt_typ_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM004' AND use_yn = 'Y') cc2 ON cc2.com_cd = spi.pmt_st_cd")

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

	// 결제 유형
	if len(pRequest.PmtTypCd) > 0 {
		switch pRequest.PmtTypCd {
		case "PM00300001":
			d1 = d1.Where(`spi.pmt_typ_cd = "PM00300001"`)
		case "PM00300002":
			d1 = d1.Where(`spi.pmt_typ_cd = "PM00300002"`)
		case "PM00300003":
			d1 = d1.Where(`spi.pmt_typ_cd = "PM00300003"`)
		}
	}

	// 결제 상태
	if len(pRequest.PmtStCd) > 0 {
		switch pRequest.PmtStCd {
		case "PM00400001":
			d1 = d1.Where(`spi.pmt_st_cd = "PM00400001"`)
		case "PM00400002":
			d1 = d1.Where(`spi.pmt_st_cd = "PM00400002"`)
		case "PM00400003":
			d1 = d1.Where(`spi.pmt_st_cd = "PM00400003"`)
		case "PM00400004":
			d1 = d1.Where(`spi.pmt_st_cd = "PM00400004"`)
		case "PM00400005":
			d1 = d1.Where(`spi.pmt_st_cd = "PM00400005"`)
		case "PM00400006":
			d1 = d1.Where(`spi.pmt_st_cd = "PM00400006"`)
		case "PM00400007":
			d1 = d1.Where(`spi.pmt_st_cd = "PM00400007"`)
		case "PM00400008":
			d1 = d1.Where(`spi.pmt_st_cd = "PM00400008"`)
		}
	}

	// 구독 플랜 명
	if len(pRequest.SscrpPlanNm) > 0 {
		d1 = d1.Where(`c.cart_nm LIKE ? ESCAPE ?`, utility.GetLikeSearchSrchw(pRequest.CartNm, escStr), escStr)
	}

	// 결제 금액 범위 검색
	if pRequest.StrPmtAmt > 0 && pRequest.EndPmtAmt == 0 {
		d1 = d1.Where(`spi.pmt_amt >= ?`, pRequest.StrPmtAmt)
	} else if pRequest.StrPmtAmt > 0 && pRequest.EndPmtAmt > 0 {
		if pRequest.StrPmtAmt > pRequest.EndPmtAmt {
			//utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "rcv_amt-->Compare")
			//utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002200003)
			return false, bcnmafiamngcommon.ME002200003, bcnmafiamngcommon.ME002200002Msg, resp
		}
		d1 = d1.Where(`spi.pmt_amt BETWEEN ? AND ?`, pRequest.StrPmtAmt, pRequest.EndPmtAmt)
	} else if pRequest.StrPmtAmt == 0 && pRequest.EndPmtAmt > 0 {
		d1 = d1.Where(`spi.pmt_amt <= ?`, pRequest.EndPmtAmt)
	}

	// 검색일 구분 기간 검색
	if len(pRequest.SrchTrmDvCd) > 0 {
		switch pRequest.SrchTrmDvCd {
		case "PM00800001":
			d1 = d1.Where(`spi.pmtdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
		case "PM00800002":
			d1 = d1.Where(`spi.pmt_cancldt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
		}
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.SscrpPmtList)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "BosHoldCrdListInq-->Scan", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700004, err.Error())
		return false, bcnmafiamngcommon.ME000700004, bcnmafiamngcommon.ME000700004Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SscrpPmtList == nil {
		resp.SscrpPmtList = make([]bmlmafiamngssc.SscrpPmtList, 0)
	}

	return true, "", "", resp
}

// SscrpPmtInfoInq : 구독결제정보조회
// @Summary :
// @Description :
func SscrpPmtInfoInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngssc.SscrpPmtInfoReq) (bool, string, string, bmlmafiamngssc.SscrpPmtInfoReply) {
	var resp bmlmafiamngssc.SscrpPmtInfoReply

	// 결제 상세 정보
	d1 := db.Select(`
		c.cart_nm AS cart_nm,
		mi.nick AS nick,
		mi.mmb_no AS mmb_no,
		cc1.com_cd_nm AS mmb_st,
		DATE_FORMAT(spi.pmtdt, '%Y-%m-%d %T') AS pmtdt,
		spi.pmt_no AS pmt_no,
		CONCAT(DATE_FORMAT(spi.sscrp_strdt, '%Y-%m-%d'), '~', DATE_FORMAT(spi.sscrp_enddt, '%Y-%m-%d')) AS sscrp_trm,
		sp.sscrp_plan_nm AS sscrp_plan_nm,
		spi.sscrp_mms_cnt AS sscrp_mms_cnt,
		cc1.com_cd_nm AS pmt_typ,
		cc2.com_cd_nm AS sscrp_plan_chg_dv,
		cc3.com_cd_nm AS pmt_st,
		spi.pmt_amt AS pmt_amt,
		spi.tot_dc_amt AS tot_dc_amt,
		spi.dc_apcl_pmt_amt AS dc_af_pmt_amt,
		spi.dc_apcl_pmt_amt_adtx AS vat,
		spi.lst_pmt_amt AS lst_pmt_amt,
		spi.sttl_pmt_amt AS sttl_pmt_amt,
		spi.pmt_cancldt AS pmt_cancldt,
		spi.pmt_can_rsn AS pmt_can_rsn
				`).
		Table(`(SELECT 
					mmb_reg_id,
					sscrp_plan_reg_id,
					pmtdt,
					pmt_no,
					sscrp_strdt,
					sscrp_enddt,
					sscrp_plan_nm,
					sscrp_mms_cnt,
					pmt_typ_cd,
					sscrp_plan_chg_cd,
					pmt_st_cd,
					pmt_amt,
					tot_dc_amt,
					dc_apcl_pmt_amt,
					dc_apcl_pmt_amt_adtx,
					lst_pmt_amt,
					sttl_pmt_amt,
					pmt_cancldt,
					pmt_can_rsn
				FROM sscrp_pmt_info WHERE pmt_no = ?) spi`, pRequest.PmtNo).
		Joins(`INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id`).
		Joins(`INNER JOIN cart c ON c.cart_reg_id = sp.cart_reg_id`).
		Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = spi.mmb_reg_id`).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM003' AND use_yn = 'Y') cc2 ON cc2.com_cd = spi.pmt_typ_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS003' AND use_yn = 'Y') cc3 ON cc3.com_cd = spi.sscrp_plan_chg_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM004' AND use_yn = 'Y') cc4 ON cc4.com_cd = spi.pmt_st_cd")

	if err := d1.Find(&resp.PmtDtlsInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303005, err.Error())
		return false, bcnmafiamngcommon.ME000303005, bcnmafiamngcommon.ME000303005Msg, resp
	}

	// 결제 할인 정보
	d2 := db.Select(`
		cc1.com_cd_nm AS dc_dv,
		cc2.com_cd_nm AS dc_mthd,
		spd.dc_tgt_amt AS dc_tgt_amt,
		spd.cotrt_dcrt AS cotrt_dcrt,
		spd.cotrt_dc_amt AS cotrt_dc_amt,
		spd.fltrt_dc_amt AS fltrt_dc_amt,
		DATE_FORMAT(spd.regdt, '%Y-%m-%d %T') AS regdt,
		spi.tot_dc_amt AS tot_dc_amt
				`).
		Table(`(SELECT sscrp_pmt_reg_id, regdt, tot_dc_amt FROM sscrp_pmt_info WHERE pmt_no = ?) spi`).
		Joins(`INNER JOIN sscrp_pmt_dc spd ON spd.sscrp_pmt_reg_id = spi.sscrp_pmt_reg_id`).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM006' AND use_yn = 'Y') cc1 ON cc1.com_cd = spd.dc_dv_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM007' AND use_yn = 'Y') cc2 ON cc2.com_cd = spd.dc_mthd_cd")

	if err := d2.Find(&resp.PmtDcInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtDc-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303006, err.Error())
		return false, bcnmafiamngcommon.ME000303006, bcnmafiamngcommon.ME000303006Msg, resp
	}

	// 결제 계산 정보
	d3 := db.Select(`
		spi.sscrp_plan_nm AS sscrp_plan_nm,
		sppc.sscrp_amt AS sscrp_amt,
		sppc.sscrpdt_cnt AS sscrpdt_cnt,
		sppc.opdyc_amt AS opdyc_amt,
		sppc.remat_sscrpdt_cnt AS remat_sscrpdt_cnt,
		sppc.remat_sscrp_amt AS remat_sscrp_amt,
		sppc.sscrp_pmt_amt AS sscrp_pmt_amt,
		sppc.regdt AS regdt
				`).
		Table("(SELECT sscrp_pmt_reg_id, mmb_reg_id, sscrp_plan_nm FROM sscrp_pmt_info WHERE pmt_no = ?) spi ", pRequest.PmtNo).
		Joins("INNER JOIN sscrp_plan_pmt_calc sppc ON sppc.sscrp_pmt_reg_id = spi.sscrp_pmt_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)")

	if err := d3.Scan(&resp.PmtCalcInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtCalc-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303006, err.Error())
		return false, bcnmafiamngcommon.ME000303006, bcnmafiamngcommon.ME000303006Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.PmtCalcInfo == nil {
		resp.PmtCalcInfo = make([]bmlmafiamngssc.PmtCalcInfo, 0)
	}

	// 결제 정보
	d4 := db.Select(`
			spi.blkchn_dv_cd AS blkchn_dv_cd,
			spi.coin_tkn_cd AS coin_tkn_cd,
			spi.coin_qnt AS coin_qnt,
			spi.sll_coin_mrkp_amt AS sll_coin_mrkp_amt,
			spi.sll_pmt_amt AS sll_pmt_amt,
			spi.sll_ky AS sll_ky,
			spi.sll_st_cd AS sll_st,
			mlpmi.pmt_metd_no AS pmt_metd_no,
			mlpmi.pmt_metd_dv_cd AS pmt_metd_dv_cd,
			mlpmi.pmt_metd_nm AS pmt_metd_nm,
			mlpmi.pmt_metd_reg_no AS pmt_metd_reg_no,
			spi.legt_pmt_apv_no AS pmt_apv_no,
			spi.itlm_mms_cnt AS itlm_mms_cnt,
			spi.legt_trsn_no AS tx_no,
			spi.pg_trsc_no AS pg_trsc_no,
			spi.pg_ordr_no AS pg_ordr_no,
			spi.pmt_cancldt AS pmt_cancldt,
			spi.legt_can_trsn_no AS pmt_can_tx_no,
			p.pint_nm AS pint_nm,
			spi.pmt_pint AS pmt_pint,
			spi.pmt_pint * p.pint_cvs_amt AS legt_cvs_amt
			`).
		Table(`(SELECT 
					mmb_reg_id,
					pmt_metd_reg_id,
					pint_use_reg_id,
					blkchn_dv_cd,
					coin_tkn_cd,
					coin_qnt,
					sll_coin_mrkp_amt,
					sll_pmt_amt,
					sll_ky,
					sll_st_cd,
					legt_pmt_apv_no,
					itlm_mms_cnt,
					legt_trsn_no,
					pg_trsc_no,
					pg_ordr_no,
					pmt_cancldt,
					legt_can_trsn_no,
					pmt_pint
				FROM sscrp_pmt_info WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
		Joins(`LEFT OUTER JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = spi.pmt_metd_reg_id`).
		Joins(`LEFT OUTER JOIN pint_use pu ON pu.pint_use_reg_id = spi.pint_use_reg_id`).
		Joins(`LEFT OUTER JOIN pint p ON p.pint_reg_id = pu.pint_reg_id`).
		Where(`spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`)

	if err := d4.Find(&resp).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPlanCoinPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303007, err.Error())
		return false, bcnmafiamngcommon.ME000303007, bcnmafiamngcommon.ME000303007Msg, resp
	}
	return true, "", "", resp
}

//// SscrpPmtCan : 구독결제취소
//// @Summary :
//// @Description :
//func SscrpPmtCan(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngssc.SscrpPmtCanReqInfo) (bool, string, string) {
//
//	var (
//		pmtTypCd string //결제유형코드
//	)
//	// 결제 번호에 따른 결제 유형 조회
//	d1 := db.Select(`pmt_typ_cd`).Table(`sscrp_pmt_info`).Where(`pmt_no = ?`, pRequest.PmtNo)
//	if err := d1.Find(&pmtTypCd).Error; err != nil {
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtCan-->pmtTypCd-->Find")
//		//utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303007, err.Error())
//		return false, bcnmafiamngcommon.ME000303007, bcnmafiamngcommon.ME000303007Msg
//	}
//
//	// 유행 케이스 별 취소 진행
//	switch pmtTypCd {
//	//신용카드취소 = pg에 직접쏴야함 구독결제정보원장 업데이트
//	case bcnmafiacart.PmtTypCreditCard:
//	//코인취소 = 취소회원의 지갑에 결제했던 양만큼의 코인 다시 넣어주고, 지갑거래내역 생성, 구독결제정보 지갑결제취소거래등록ID생성
//	case bcnmafiacart.PmtTypCoin:
//	//포인트취소 = 결제정보에서 결제했던 포인트 만큼 다시 포인트 넣어주면되나?
//	case bcnmafiacart.PmtTypPoint:
//		//// 완료된 구독 플랜 포인트 결제 정보 조회
//		//var cpltChagPmtInfo dbmlmafiassc.SscrpPmtInfo
//		//dbPintChagPmtInfo := db.Table("sscrp_pmt_info spi")
//		//dbPintChagPmtInfo = dbPintChagPmtInfo.Where("pcpi.chag_pmt_no = ? AND pmt_st_cd = ?", pRequest.ChagPmtNo, bcnmafiacart.PmtStCompletePayment)
//		//if err := dbPintChagPmtInfo.Take(&cpltChagPmtInfo).Error; err != nil {
//		//	//utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303007, err.Error())
//		//	return false, bcnmafiacommon.E001900010, bcnmafiacommon.E001900010Msg
//		//}
//	}
//
//	return true, "", ""
//}

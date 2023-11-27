package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngssc "bcapi/com/bizmodels/mafiamng/mngssc"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	dbmlmafiaset "bcapi/database/dbmodels/mafia/set"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"database/sql"

	"github.com/shopspring/decimal"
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
		mi.mmb_no AS mmb_no,
		c.cart_no AS cart_no,
		c.cart_nm AS cart_nm,
		spi.sscrp_plan_nm AS plan_nm,
		mi.nick AS nick,
		spi.pmtdt AS pmtdt,
		spi.pmt_no AS pmt_no,	
		CONCAT(DATE_FORMAT(spi.sscrp_strdt, '%Y-%m-%d'), '~', DATE_FORMAT(spi.sscrp_enddt, '%Y-%m-%d')) AS sscrp_trm,
		spi.sscrp_mms_cnt AS sscrp_mms_cnt,
		spi.sscrp_amt AS sscrp_amt,
		spi.lst_pmt_amt AS pmt_amt,
		cc1.com_cd_nm AS pmt_typ,
		cc2.com_cd_nm AS pmt_st
				`).
		Table(`(SELECT mmb_reg_id, sscrp_plan_reg_id, sscrp_plan_nm, pmtdt, pmt_no, sscrp_strdt, sscrp_enddt, sscrp_mms_cnt, sscrp_amt, lst_pmt_amt, pmt_typ_cd, pmt_st_cd FROM sscrp_pmt_info) spi`).
		Joins(`INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id`).
		Joins(`INNER JOIN cart c ON sp.cart_reg_id = c.cart_reg_id`).
		Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = spi.mmb_reg_id`).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM003' AND use_yn = 'Y') cc1 ON cc1.com_cd = spi.pmt_typ_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM004' AND use_yn = 'Y') cc2 ON cc2.com_cd = spi.pmt_st_cd").Order("spi.pmtdt DESC")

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
			utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "pmt_amt-->Compare")
			utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500001)
			return false, bcnmafiamngcommon.ME002500001, bcnmafiamngcommon.ME002500001Msg, resp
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
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtListInq-->Scan", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500002, err.Error())
		return false, bcnmafiamngcommon.ME002500002, bcnmafiamngcommon.ME002500002Msg, resp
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
		c.cart_no AS cart_no,
		c.cart_nm AS cart_nm,
		mi.nick AS nick,
		mi.mmb_no AS mmb_no,
		cc1.com_cd_nm AS mmb_st,
		DATE_FORMAT(spi.pmtdt, '%Y-%m-%d %T') AS pmtdt,
		spi.pmt_no AS pmt_no,
		CONCAT(DATE_FORMAT(spi.sscrp_strdt, '%Y-%m-%d'), '~', DATE_FORMAT(spi.sscrp_enddt, '%Y-%m-%d')) AS sscrp_trm,
		sp.sscrp_plan_nm AS sscrp_plan_nm,
		spi.sscrp_mms_cnt AS sscrp_mms_cnt,
		cc2.com_cd_nm AS pmt_typ,
		cc3.com_cd_nm AS sscrp_plan_chg_dv,
		cc4.com_cd_nm AS pmt_st,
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
				FROM sscrp_pmt_info WHERE pmt_no = ? AND mmb_reg_id = (SELECT mi2.mmb_reg_id FROM mmb_info mi2 WHERE mi2.mmb_no = ?)) AS spi`, pRequest.PmtNo, pRequest.MmbNo).
		Joins(`INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id`).
		Joins(`INNER JOIN cart c ON c.cart_reg_id = sp.cart_reg_id`).
		Joins(`INNER JOIN mmb_info mi ON mi.mmb_reg_id = spi.mmb_reg_id`).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM003' AND use_yn = 'Y') cc2 ON cc2.com_cd = spi.pmt_typ_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS003' AND use_yn = 'Y') cc3 ON cc3.com_cd = spi.sscrp_plan_chg_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM004' AND use_yn = 'Y') cc4 ON cc4.com_cd = spi.pmt_st_cd")

	if err := d1.Find(&resp.PmtDtlsInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtInfoInq-->PmtDtlsInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500003, err.Error())
		return false, bcnmafiamngcommon.ME002500003, bcnmafiamngcommon.ME002500004Msg, resp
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
		Table(`(SELECT sscrp_pmt_reg_id, tot_dc_amt FROM sscrp_pmt_info WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
		Joins(`INNER JOIN sscrp_pmt_dc spd ON spd.sscrp_pmt_reg_id = spi.sscrp_pmt_reg_id`).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM006' AND use_yn = 'Y') cc1 ON cc1.com_cd = spd.dc_dv_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM007' AND use_yn = 'Y') cc2 ON cc2.com_cd = spd.dc_mthd_cd")

	if err := d2.Find(&resp.PmtDcInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtInfoInq-->PmtDcInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500005, err.Error())
		return false, bcnmafiamngcommon.ME002500005, bcnmafiamngcommon.ME002500004Msg, resp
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
		Joins("INNER JOIN sscrp_plan_pmt_calc sppc ON sppc.sscrp_pmt_reg_id = spi.sscrp_pmt_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo)

	if err := d3.Scan(&resp.PmtCalcInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtInfoInq-->PmtCalcInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500006, err.Error())
		return false, bcnmafiamngcommon.ME002500006, bcnmafiamngcommon.ME002500004Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.PmtCalcInfo == nil {
		resp.PmtCalcInfo = make([]bmlmafiamngssc.PmtCalcInfo, 0)
	}

	// 코인 결제 정보
	d4 := db.Select(`
				spi.blkchn_dv_cd AS blkchn_dv_cd,
				spi.coin_tkn_cd AS coin_tkn_cd,
				spi.coin_qnt AS coin_qnt,
				spi.sll_coin_mrkp_amt AS sll_coin_mrkp,
				spi.sll_pmt_amt AS sll_pmt_amt,
				spi.sll_ky AS sll_ky,
				cc3.com_cd_nm AS sll_st
				`).
		Table(`(SELECT * FROM sscrp_pmt_info WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM005' AND use_yn = 'Y') cc3 ON cc3.com_cd = spi.sll_st_cd").
		Where(`spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo)

	if err := d4.Find(&resp.CoinPmtInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtInfoInq-->CoinPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500007, err.Error())
		return false, bcnmafiamngcommon.ME002500007, bcnmafiamngcommon.ME002500004Msg, resp
	}

	// 코인 결제 지갑 거래 정보
	d9 := db.Select(`
				mwti.wlt_trsc_no AS wlt_trsc_no,
				cc1.com_cd_nm AS blkchn_dv,
				cc2.com_cd_nm AS coin_tkn_nm,
				mwti.trmsdt AS trmsdt,
				mw.wlt_nm AS wlt_nm, 
				cc3.com_cd_nm AS wlt_st,
				mw.wlt_addr AS wlt_addr,
				cc4.com_cd_nm AS wlt_trsc_dv,
				cc5.com_cd_nm AS trsc_st,
				mwti.trms_coin AS coin_qnt
				`).
		Table(`(SELECT * FROM sscrp_pmt_info WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
		Joins("INNER JOIN mmb_wlt_trsc_info mwti ON spi.wlt_pmt_trsc_reg_id = mwti.trsc_reg_id").
		Joins("INNER JOIN mmb_wlt mw ON mw.mmb_reg_id = mwti.wdrw_mmb_reg_id AND mwti.wdrw_wlt_addr = mw.wlt_addr").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc1 ON cc1.com_cd = mwti.blkchn_dv_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc2 ON cc2.com_cd = spi.coin_tkn_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL001' AND use_yn = 'Y') cc3 ON cc3.com_cd = mw.wlt_st_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL007' AND use_yn = 'Y') cc4 ON cc4.com_cd = mwti.wlt_trsc_dv_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL003' AND use_yn = 'Y') cc5 ON cc5.com_cd = mwti.trms_st_cd")

	if err := d9.Find(&resp.CoinPmtWltTrscInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtInfoInq-->CoinPmtWltTrscInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303017, err.Error())
		return false, bcnmafiamngcommon.ME000303017, bcnmafiamngcommon.ME000303007Msg, resp
	}

	// 법정화폐 결제 정보
	d5 := db.Select(`
				mlpmi.pmt_metd_no AS pmt_metd_no,
				cc1.com_cd_nm AS pmt_metd_dv,
				mlpmi.pmt_metd_nm AS pmt_metd_nm,
				mlpmi.pmt_metd_reg_no AS pmt_metd_reg_no,
				spi.legt_pmt_apv_no AS pmt_apv_no,
				spi.itlm_mms_cnt AS itlm_mms_cnt,
				spi.legt_trsn_no AS tx_no,
				spi.pg_trsc_no AS pg_trsc_no,
				spi.pg_ordr_no AS pg_ordr_no,
				spi.pmt_cancldt AS pmt_cancldt,
				spi.legt_can_trsn_no AS pmt_can_tx_no
				`).
		Table(`(SELECT * FROM sscrp_pmt_info WHERE pmt_no = ? AND mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)) AS spi`, pRequest.PmtNo, pRequest.MmbNo).
		Joins(`INNER JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = spi.pmt_metd_reg_id`).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM001' AND use_yn = 'Y') cc1 ON cc1.com_cd = mlpmi.pmt_metd_dv_cd")

	if err := d5.Find(&resp.LegtPmtInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtInfoInq-->LegtPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500008, err.Error())
		return false, bcnmafiamngcommon.ME002500008, bcnmafiamngcommon.ME002500004Msg, resp
	}

	// 포인트 결제 정보
	d6 := db.Select(`
				p.pint_nm AS pint_nm,
				spi.pmt_pint AS pmt_pint,
				spi.pmt_pint * p.pint_cvs_amt AS legt_cvs_amt
				`).
		Table(`(SELECT pint_use_reg_id, pmt_pint FROM sscrp_pmt_info WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
		Joins(`INNER JOIN pint_use pu ON pu.pint_use_reg_id = spi.pint_use_reg_id AND pu.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo).
		Joins(`INNER JOIN pint p ON p.pint_reg_id = pu.pint_reg_id`)

	if err := d6.Find(&resp.PintPmtInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtInfoInq-->PintPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500009, err.Error())
		return false, bcnmafiamngcommon.ME002500009, bcnmafiamngcommon.ME002500004Msg, resp
	}

	// 코인 결제 취소 지갑 거래 정보
	d7 := db.Select(`
				p.pint_nm AS pint_nm,
				spi.pmt_pint AS pmt_pint,
				spi.pmt_pint * p.pint_cvs_amt AS legt_cvs_amt
				`).
		Table(`(SELECT pint_use_reg_id, pmt_pint FROM sscrp_pmt_info WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
		Joins(`INNER JOIN pint_use pu ON pu.pint_use_reg_id = spi.pint_use_reg_id AND pu.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo).
		Joins(`INNER JOIN pint p ON p.pint_reg_id = pu.pint_reg_id`)

	if err := d7.Find(&resp.CoinPmtCanWltTrscInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtInfoInq-->CoinPmtCanWltTrscInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500010, err.Error())
		return false, bcnmafiamngcommon.ME002500010, bcnmafiamngcommon.ME002500004Msg, resp
	}

	// 포인트 결제 취소 적립 정보
	d8 := db.Select(`
				p.pint_nm AS pint_nm,
				spi.pmt_pint AS pmt_pint,
				spi.pmt_pint * p.pint_cvs_amt AS legt_cvs_amt
				`).
		Table(`(SELECT pint_use_reg_id, pmt_pint FROM sscrp_pmt_info WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
		Joins(`INNER JOIN pint_use pu ON pu.pint_use_reg_id = spi.pint_use_reg_id AND pu.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo).
		Joins(`INNER JOIN pint p ON p.pint_reg_id = pu.pint_reg_id`)

	if err := d8.Find(&resp.PintPmtCanAcmlInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPmtInfoInq-->PintPmtCanAcmlInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500011, err.Error())
		return false, bcnmafiamngcommon.ME002500011, bcnmafiamngcommon.ME002500004Msg, resp
	}

	return true, "", "", resp
}

// SscrpPmtCan : 구독결제취소
// @Summary :
// @Description :
func SscrpPmtCan(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngssc.SscrpPmtCanReqInfo) (bool, string, string) {

	var (
		cartRegId         string //카르텔등록ID
		cartOpenrMmbRegId string //카르텔개설자등록ID
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 완료된 구독 결제 정보 조회
	var cpltSscrpPmtInfo dbmlmafiassc.SscrpPmtInfo
	d1 := db.Table("sscrp_pmt_info spi")
	d1 = d1.Where("spi.pmt_no = ? AND pmt_st_cd = ? AND mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.PmtNo, bcnmafiacart.PmtStCompletePayment, pRequest.MmbNo)
	if err := d1.Take(&cpltSscrpPmtInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cpltSscrpPmtInfo->Take", err)
		return false, bcnmafiamngcommon.ME002500012, bcnmafiamngcommon.ME002500013Msg
	}

	// 결제된 구독 플랜 카르텔 ID 조회
	d2 := db.Select(`cart_reg_id`).Table(`cart`).Where(`cart_no = ?`, pRequest.CartNo)
	err := d2.Find(&cartRegId).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cartRegId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500014, err.Error())
		return false, bcnmafiamngcommon.ME002500014, bcnmafiamngcommon.ME002500013Msg
	}

	// 개설자등록ID조회
	d3 := db.Select(`mnci.mmb_reg_id`).Table(`mmb_ntry_cart_info mnci`).
		Joins(`INNER JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`).
		Where(`cmg.cart_reg_id = ? AND cmg.cart_mmb_dv_cd = 'CA02500001'`, cartRegId)
	err = d3.Find(&cartOpenrMmbRegId).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cartOpenrMmbRegId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500015, err.Error())
		return false, bcnmafiamngcommon.ME002500015, bcnmafiamngcommon.ME002500013Msg
	}

	// 대상 회원 조회
	ok, errCd, errMsg, InqMmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->GetMmbInfo", errCd, errMsg)
		return false, bcnmafiamngcommon.ME002500016, bcnmafiamngcommon.ME002500013Msg
	}

	// 결제 유형 케이스 별 취소 진행
	switch cpltSscrpPmtInfo.PmtTypCd {

	//신용카드취소
	case bcnmafiacart.PmtTypCreditCard:

		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 카르텔 회원 정산 현황 데이터 쿼리(업데이트할 데이터로 맞춤)
		var cartMmbSttlStat dbmlmafiaset.CartMmbSttlStat
		dbCartMmbSttlStatInfo := db.Select(`
		tot_pmt_amt - ? AS tot_pmt_amt,
		tot_sttl_pmt_amt,
		sttl_sche_pmt_amt,
		tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt + ?) as usttl_pmt_amt
	`, cpltSscrpPmtInfo.LstPmtAmt, cpltSscrpPmtInfo.LstPmtAmt)
		dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Table("cart_mmb_sttl_stat")
		dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Where("cart_reg_id = ? AND mmb_reg_id = ?", cartRegId, cartOpenrMmbRegId)
		dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Take(&cartMmbSttlStat)
		if err := dbCartMmbSttlStatInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cartMmbSttlStat.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500017)
			return false, bcnmafiamngcommon.ME002500017, bcnmafiamngcommon.ME002500013Msg
		}

		// 카르텔 회원 정산 현황 업데이트
		// 업데이트 가능 조건
		// 1. 미정산 결제 금액 계산, 총 결제 금액 결과가 0보다 작으면 안됨
		// 2. 총 결제 금액은 총 정산 결제 금액, 정산 예정 결제 금액, 미정산 결제 금액(현황쿼리 데이터), 최종 결제 금액을 모두 더한 값과 같아야함
		cartMmbSttlStatUpdate := tx.Exec(`
		UPDATE cart_mmb_sttl_stat
		SET tot_pmt_amt = ?, usttl_pmt_amt = ?, moddt = ?
		WHERE 0 <= ? AND 0 <= ? AND tot_pmt_amt = tot_sttl_pmt_amt + sttl_sche_pmt_amt + ? + ? AND cart_reg_id = ? AND mmb_reg_id = ?
		`, cartMmbSttlStat.TotPmtAmt, cartMmbSttlStat.UsttlPmtAmt, srvrTime, cartMmbSttlStat.TotPmtAmt, cartMmbSttlStat.UsttlPmtAmt, cpltSscrpPmtInfo.LstPmtAmt, cartMmbSttlStat.UsttlPmtAmt, cartRegId, cartOpenrMmbRegId)
		if err := cartMmbSttlStatUpdate.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cartMmbSttlStatUpdate.Exec")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500018)
			return false, bcnmafiamngcommon.ME002500018, bcnmafiamngcommon.ME002500013Msg
		}

		if cartMmbSttlStatUpdate.RowsAffected == 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cartMmbSttlStatUpdate.Exec result 0")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500019)
			return false, bcnmafiamngcommon.ME002500019, bcnmafiamngcommon.ME002500013Msg
		}

		//회원 구독 플랜 종료 업데이트
		mmbSscrpPlanUpdate := tx.Table("mmb_sscrp_plan").Where("mmb_reg_id = ?", cpltSscrpPmtInfo.MmbRegId).Where("sscrp_plan_reg_id = ?", cpltSscrpPmtInfo.SscrpPlanRegId)
		err = mmbSscrpPlanUpdate.Updates(map[string]interface{}{
			"mmb_sscrp_st_cd":   "SS00400002",        // 회원구독상태코드
			"enddt":             srvrTime,            // 종료일
			"sscrp_plan_chg_cd": "SS00300005",        // 구독플랜변경코드
			"moddt":             srvrTime,            // 수정일
			"modifr":            pAdmnInfo.AdmnRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->mmbSscrpPlan-->Updates", err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME002500024, bcnmafiamngcommon.ME002500013Msg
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
				ID:      &cpltSscrpPmtInfo.PgTrscNo,
				Transeq: &cpltSscrpPmtInfo.LegtTrsnNo,
			},
		}

		ok, payCancelRes := VoidTransaction(payAcsTkn, pAdmnInfo, decimal.NewFromInt(cpltSscrpPmtInfo.LstPmtAmt), payResForCancel)
		if !ok {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->VoidTransaction", err)
			return false, bcnmafiamngcommon.ME002500013, bcnmafiamngcommon.ME002500013Msg
		}

		// 구독결제정보 업데이트
		cpltSscrpPmtInfo.SscrpPlanChgCd = bcnmafiacart.SscrpPlanChgPaymentCancel
		cpltSscrpPmtInfo.PmtStCd = bcnmafiacart.PmtStPmtCan // 결제취소
		cpltSscrpPmtInfo.PmtCancldt = sql.NullTime{Time: srvrTime, Valid: true}
		cpltSscrpPmtInfo.LegtCanTrsnNo = *payCancelRes.Content.TranSeq
		cpltSscrpPmtInfo.PmtCanRsn = pRequest.PmtCanRsn
		if err := tx.Updates(&cpltSscrpPmtInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500022, err.Error())
			return false, bcnmafiamngcommon.ME002500022, bcnmafiamngcommon.ME002500013Msg
		}

		if err := tx.Commit().Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->tx Commit")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500021)
			return false, bcnmafiamngcommon.ME002500021, bcnmafiamngcommon.ME002500013Msg
		}

	//코인결제취소
	case bcnmafiacart.PmtTypCoin:
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 카르텔 회원 정산 현황 데이터 쿼리(업데이트할 데이터로 맞춤)
		var cartMmbSttlStat dbmlmafiaset.CartMmbSttlStat
		dbCartMmbSttlStatInfo := db.Select(`
		tot_pmt_amt - ? AS tot_pmt_amt,
		tot_sttl_pmt_amt,
		sttl_sche_pmt_amt,
		tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt + ?) as usttl_pmt_amt
	`, cpltSscrpPmtInfo.LstPmtAmt, cpltSscrpPmtInfo.LstPmtAmt)
		dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Table("cart_mmb_sttl_stat")
		dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Where("cart_reg_id = ? AND mmb_reg_id = ?", cartRegId, cartOpenrMmbRegId)
		dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Take(&cartMmbSttlStat)
		if err := dbCartMmbSttlStatInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->dbCartMmbSttlStatInfo.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500017)
			return false, bcnmafiamngcommon.ME002500017, bcnmafiamngcommon.ME002500023Msg
		}

		// 카르텔 회원 정산 현황 업데이트
		// 업데이트 가능 조건
		// 1. 미정산 결제 금액 계산, 총 결제 금액 결과가 0보다 작으면 안됨
		// 2. 총 결제 금액은 총 정산 결제 금액, 정산 예정 결제 금액, 미정산 결제 금액(현황쿼리 데이터), 최종 결제 금액을 모두 더한 값과 같아야함
		cartMmbSttlStatUpdate := tx.Exec(`
		UPDATE cart_mmb_sttl_stat
		SET tot_pmt_amt = ?, usttl_pmt_amt = ?, moddt = ?
		WHERE 0 <= ? AND 0 <= ? AND tot_pmt_amt = tot_sttl_pmt_amt + sttl_sche_pmt_amt + ? + ? AND cart_reg_id = ? AND mmb_reg_id = ?
		`, cartMmbSttlStat.TotPmtAmt, cartMmbSttlStat.UsttlPmtAmt, srvrTime, cartMmbSttlStat.TotPmtAmt, cartMmbSttlStat.UsttlPmtAmt, cpltSscrpPmtInfo.LstPmtAmt, cartMmbSttlStat.UsttlPmtAmt, cartRegId, cartOpenrMmbRegId)
		if err := cartMmbSttlStatUpdate.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cartMmbSttlStatUpdate.Exec")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500018)
			return false, bcnmafiamngcommon.ME002500018, bcnmafiamngcommon.ME002500023Msg
		}

		if cartMmbSttlStatUpdate.RowsAffected == 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cartMmbSttlStatUpdate.Exec result 0")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500019)
			return false, bcnmafiamngcommon.ME002500019, bcnmafiamngcommon.ME002500023Msg
		}

		//회원 구독 플랜 종료 업데이트
		mmbSscrpPlanUpdate := tx.Table("mmb_sscrp_plan").Where("mmb_reg_id = ?", cpltSscrpPmtInfo.MmbRegId).Where("sscrp_plan_reg_id = ?", cpltSscrpPmtInfo.SscrpPlanRegId)
		err = mmbSscrpPlanUpdate.Updates(map[string]interface{}{
			"mmb_sscrp_st_cd":   "SS00400002",        // 회원구독상태코드
			"enddt":             srvrTime,            // 종료일
			"sscrp_plan_chg_cd": "SS00300005",        // 구독플랜변경코드
			"moddt":             srvrTime,            // 수정일
			"modifr":            pAdmnInfo.AdmnRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->mmbSscrpPlan-->Updates", err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME002500024, bcnmafiamngcommon.ME002500023Msg
		}

		// 회원 지갑 조회
		var mmbWlt dbmlmafiawlt.MmbWlt
		dbMmbWltInfo := db.Select(`
		mw.mmb_reg_id,
		mw.wlt_addr,
		mw.blkchn_dv_cd,
		mw.wlt_nm,
		mw.wlt_st_cd,
		mw.prvkey_file_path,
		mw.wlt_psw,
		mw.hold_coin_qnt,
		mw.biz_wlt_reg_id,
		mw.wlt_reg_seq
	`)
		dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
		dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
		dbMmbWltInfo = dbMmbWltInfo.Where("mi.mmb_no = ? AND mi.mmb_st_cd = 'MB00500005' AND mw.coin_tkn_cd = ?", pRequest.MmbNo, cpltSscrpPmtInfo.CoinTknCd)
		dbMmbWltInfo = dbMmbWltInfo.Take(&mmbWlt)
		if err := dbMmbWltInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->dbMmbInfo.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500025, err.Error())
			return false, bcnmafiamngcommon.ME002500025, bcnmafiamngcommon.ME002500023Msg
		}

		// 회원 지갑 이력 생성
		mmbWltHist := dbmlmafiawlt.MmbWltHist{
			LogCredt:       srvrTime,
			MmbRegId:       cpltSscrpPmtInfo.MmbRegId,
			WltRegSeq:      mmbWlt.WltRegSeq,
			BlkchnDvCd:     mmbWlt.BlkchnDvCd,
			CoinTknCd:      mmbWlt.CoinTknCd,
			WltNm:          mmbWlt.WltNm,
			WltStCd:        mmbWlt.WltStCd,
			PrvkeyFilePath: mmbWlt.PrvkeyFilePath,
			WltAddr:        mmbWlt.WltAddr,
			WltPsw:         mmbWlt.WltPsw,
			HoldCoinQnt:    mmbWlt.HoldCoinQnt,
			BizWltRegId:    mmbWlt.BizWltRegId,
			WltHistDvCd:    "WL00800001",
			Regdt:          srvrTime,
			Regr:           "",
		}

		if err := tx.Create(&mmbWltHist).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->mmbWltHistd-->Create")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500026, err.Error())
			return false, bcnmafiamngcommon.ME002500026, bcnmafiamngcommon.ME002500023Msg
		}

		var trmsStCd string
		switch cpltSscrpPmtInfo.CoinTknCd {
		case bcnmafiacommon.CoinTknKlay, bcnmafiacommon.CoinTknEth, bcnmafiacommon.CoinTknMatic:
			trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
		case bcnmafiacommon.CoinTknKlayMafi, bcnmafiacommon.CoinTknEthReap:
			trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
		}

		// 취소거래등록ID
		canTrscRegId := utility.MakeBizID("T", 5)

		// 회원 지갑 거래 정보 생성
		wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:     canTrscRegId,
			BlkchnDvCd:    cpltSscrpPmtInfo.BlkchnDvCd,
			CoinTknCd:     cpltSscrpPmtInfo.CoinTknCd,
			WltTrscDvCd:   "WL00700005",
			TrmsDvCd:      trmsStCd,
			TrmsStCd:      bcnmafiacommon.TxStatusS,
			WdrwMmbRegId:  "",
			WdrwWltAddr:   "",
			RcvMmbRegId:   cpltSscrpPmtInfo.MmbRegId,
			RcvWltAddr:    mmbWlt.WltAddr,
			SmctrtAddr:    "",
			TrmsCoin:      cpltSscrpPmtInfo.CoinQnt,
			TrmsCoinComm:  decimal.Zero, // 테이블 거래는 수수료 0
			TrsnId:        "",
			MmbRegId:      cpltSscrpPmtInfo.MmbRegId,
			WltTrscNo:     utility.MakeBizNumber("W", 19),
			WltRegSeq:     mmbWlt.WltRegSeq,
			InoutDvCd:     "CM00600001",
			TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
			PlfrmTrmsComm: decimal.Zero,
		}

		// 지갑거래정보 테이블에 거래남김
		if err := tx.Create(&wltTrscInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->wltTrscInfo-->Create")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500027, err.Error())
			return false, bcnmafiamngcommon.ME002500027, bcnmafiamngcommon.ME002500023Msg
		}

		// 회원 지갑 코인 수량 업데이트
		dbMmbWltUpdate := tx.Exec(`
			UPDATE mmb_wlt
			SET hold_coin_qnt = hold_coin_qnt + ?
			WHERE mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?
		`, cpltSscrpPmtInfo.CoinQnt, cpltSscrpPmtInfo.MmbRegId, cpltSscrpPmtInfo.BlkchnDvCd, cpltSscrpPmtInfo.CoinTknCd)
		if err := dbMmbWltUpdate.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->dbMmbWltUpdate-->tx.Exec")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500028)
			return false, bcnmafiamngcommon.ME002500028, bcnmafiamngcommon.ME002500023Msg
		}

		// 구독결제정보 업데이트
		cpltSscrpPmtInfo.SscrpPlanChgCd = bcnmafiacart.SscrpPlanChgPaymentCancel // 변경구분 - 결제취소
		cpltSscrpPmtInfo.PmtStCd = bcnmafiacart.PmtStPmtCan                      // 결제취소
		cpltSscrpPmtInfo.PmtCancldt = sql.NullTime{Time: srvrTime, Valid: true}
		cpltSscrpPmtInfo.WltPmtCanTrscRegId = canTrscRegId
		cpltSscrpPmtInfo.PmtCanRsn = pRequest.PmtCanRsn
		if err := tx.Updates(&cpltSscrpPmtInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500022, err.Error())
			return false, bcnmafiamngcommon.ME002500022, bcnmafiamngcommon.ME002500023Msg
		}

		if err := tx.Commit().Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->Commit")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500021)
			return false, bcnmafiamngcommon.ME002500021, bcnmafiamngcommon.ME002500023Msg
		}

	//포인트결제취소
	case bcnmafiacart.PmtTypPoint:

		//포인트조회
		var pint dbmlmafiapint.Pint
		dbPint := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
		if err := dbPint.Find(&pint).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->dbPint-->Take", err.Error())
			return false, bcnmafiamngcommon.ME002500029, bcnmafiamngcommon.ME002500030Msg
		}

		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 카르텔 회원 정산 현황 데이터 쿼리(업데이트할 데이터로 맞춤)
		var cartMmbSttlStat dbmlmafiaset.CartMmbSttlStat
		dbCartMmbSttlStatInfo := db.Select(`
		tot_pmt_amt - ? AS tot_pmt_amt,
		tot_sttl_pmt_amt,
		sttl_sche_pmt_amt,
		tot_pmt_amt - (tot_sttl_pmt_amt + sttl_sche_pmt_amt + ?) as usttl_pmt_amt
	`, cpltSscrpPmtInfo.LstPmtAmt, cpltSscrpPmtInfo.LstPmtAmt)
		dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Table("cart_mmb_sttl_stat")
		dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Where("cart_reg_id = ? AND mmb_reg_id = ?", cartRegId, cartOpenrMmbRegId)
		dbCartMmbSttlStatInfo = dbCartMmbSttlStatInfo.Take(&cartMmbSttlStat)
		if err := dbCartMmbSttlStatInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->dbCartMmbSttlStatInfo.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500017)
			return false, bcnmafiamngcommon.ME002500017, bcnmafiamngcommon.ME002500030Msg
		}

		// 카르텔 회원 정산 현황 업데이트
		// 업데이트 가능 조건
		// 1. 미정산 결제 금액 계산, 총 결제 금액 결과가 0보다 작으면 안됨
		// 2. 총 결제 금액은 총 정산 결제 금액, 정산 예정 결제 금액, 미정산 결제 금액(현황쿼리 데이터), 최종 결제 금액을 모두 더한 값과 같아야함
		cartMmbSttlStatUpdate := tx.Exec(`
		UPDATE cart_mmb_sttl_stat
		SET tot_pmt_amt = ?, usttl_pmt_amt = ?, moddt = ?
		WHERE 0 <= ? AND 0 <= ? AND tot_pmt_amt = tot_sttl_pmt_amt + sttl_sche_pmt_amt + ? + ? AND cart_reg_id = ? AND mmb_reg_id = ?
		`, cartMmbSttlStat.TotPmtAmt, cartMmbSttlStat.UsttlPmtAmt, srvrTime, cartMmbSttlStat.TotPmtAmt, cartMmbSttlStat.UsttlPmtAmt, cpltSscrpPmtInfo.LstPmtAmt, cartMmbSttlStat.UsttlPmtAmt, cartRegId, cartOpenrMmbRegId)
		if err := cartMmbSttlStatUpdate.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cartMmbSttlStatUpdate.Exec")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500018)
			return false, bcnmafiamngcommon.ME002500018, bcnmafiamngcommon.ME002500030Msg
		}

		if cartMmbSttlStatUpdate.RowsAffected == 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->cartMmbSttlStatUpdate.Exec result 0")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500019)
			return false, bcnmafiamngcommon.ME002500019, bcnmafiamngcommon.ME002500030Msg
		}

		//회원 구독 플랜 종료 업데이트
		mmbSscrpPlanUpdate := tx.Table("mmb_sscrp_plan").Where("mmb_reg_id = ?", cpltSscrpPmtInfo.MmbRegId).Where("sscrp_plan_reg_id = ?", cpltSscrpPmtInfo.SscrpPlanRegId)
		err = mmbSscrpPlanUpdate.Updates(map[string]interface{}{
			"mmb_sscrp_st_cd":   "SS00400002",        // 회원구독상태코드
			"enddt":             srvrTime,            // 종료일
			"sscrp_plan_chg_cd": "SS00300005",        // 구독플랜변경코드
			"moddt":             srvrTime,            // 수정일
			"modifr":            pAdmnInfo.AdmnRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->mmbSscrpPlan-->Updates", err.Error())
			tx.Rollback()
			return false, bcnmafiamngcommon.ME002500024, bcnmafiamngcommon.ME002500030Msg
		}

		// 회원 보유 포인트 조회
		ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPint(db, InqMmbInfo.MmbRegId, pint.PintRegId)
		if !ok {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan->GetMmbHoldPint", errCd, errMsg)
			return false, bcnmafiamngcommon.ME002500031, bcnmafiamngcommon.ME002500030Msg
		}

		// 포인트 환불 적립
		if ok, err := PintAcmlProcWithTx(tx, pAdmnInfo, InqMmbInfo.MmbRegId, mmbHoldPint.HoldPint, cpltSscrpPmtInfo.PmtPint, bcnmafiapint.PintAcmlCdRefd, cpltSscrpPmtInfo.SscrpPmtRegId); !ok {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogHookMSTeams, "SscrpPmtCan->PintAcmlProcWithTx", err.Error())
			return false, bcnmafiamngcommon.ME002500032, bcnmafiamngcommon.ME002500030Msg
		}

		// 구독결제정보 업데이트
		cpltSscrpPmtInfo.SscrpPlanChgCd = bcnmafiacart.SscrpPlanChgPaymentCancel // 변경구분 - 결제취소
		cpltSscrpPmtInfo.PmtStCd = bcnmafiacart.PmtStPmtCan                      // 결제취소
		cpltSscrpPmtInfo.PmtCancldt = sql.NullTime{Time: srvrTime, Valid: true}
		cpltSscrpPmtInfo.PmtCanRsn = pRequest.PmtCanRsn
		if err := tx.Updates(&cpltSscrpPmtInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500022, err.Error())
			return false, bcnmafiamngcommon.ME002500022, bcnmafiamngcommon.ME002500030Msg
		}

		if err := tx.Commit().Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SscrpPmtCan-->tx.Commit")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002500021)
			return false, bcnmafiamngcommon.ME002500021, bcnmafiamngcommon.ME002500030Msg
		}
	}
	return true, "", ""
}

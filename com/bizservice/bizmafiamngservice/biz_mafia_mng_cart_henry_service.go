package bizmafiamngservice

import (
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamngcart "bcapi/com/bizmodels/mafiamng/mngcart"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"gorm.io/gorm"
)

// CartInq : W-MNG-CART-06-001	카르텔 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartInqReq
// @Return bmlmafiamngcart.CartInqReply, bool, string, string
func CartInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartInqReq) (bmlmafiamngcart.CartInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartInqReply
		carts []bmlmafiamngcart.CartListForCartInqReq

		cart    dbmlmafiacart.Cart
		mmbInfo dbmlmafiamem.MmbInfo

		crdValid, subCartQry, subMiQry *gorm.DB
		sp                             *page.SimplyPageInfo

		enc *utility.ErrNCode
		err error
	)

	if len(pRequest.Nick) > 0 {
		mmbInfo.Nick = pRequest.Nick
	}

	if len(pRequest.MmbNo) > 0 {
		mmbInfo.MmbNo = pRequest.MmbNo
	}

	if len(pRequest.Eml) > 0 {
		mmbInfo.Eml = pRequest.Eml
	}

	if len(pRequest.CphoneNo) > 0 {
		mmbInfo.CphoneNo = pRequest.CphoneNo
	}
	subMiQry = db.Find(&mmbInfo)

	if len(pRequest.CartNo) > 0 {
		cart.CartNo = pRequest.CartNo
	}

	if len(pRequest.CartNm) > 0 {
		cart.CartNm = pRequest.CartNm
	}

	if len(pRequest.CartStCd) > 0 {
		cart.CartStCd = pRequest.CartStCd
	}

	if len(pRequest.CartCncrnSphrCd) > 0 {
		cart.CncrnSphrCd = pRequest.CartCncrnSphrCd
	}

	if len(pRequest.NtryApvYn) > 0 {
		cart.NtryApvYn = pRequest.NtryApvYn
	}
	subCartQry = db.Find(&cart)

	// 카르텔 회원수 조건
	if pRequest.MmbCntSrchStr > 0 {
		// 회원수 마지막 값이 시작값보다 작은 수 인경우 임의로 동일값으로 처리
		if pRequest.MmbCntSrchEnd < pRequest.MmbCntSrchStr {
			pRequest.MmbCntSrchEnd = pRequest.MmbCntSrchStr
		}
		subCartQry = subCartQry.Where(`cur_mmb_cnt between ? and ?`, pRequest.MmbCntSrchStr, pRequest.MmbCntSrchEnd)
	}

	// TODO 시작, 끝 값이 정수인 경우 카르텔 레벨은 공통코드의 정렬순서와 동일한 것으로 간주하여 처리
	if pRequest.CartLvlSrchStr > 0 {
		if pRequest.CartLvlSrchEnd < pRequest.CartLvlSrchStr {
			pRequest.CartLvlSrchEnd = pRequest.CartLvlSrchStr
		}
		subCartQry = subCartQry.Where(`cart_lvl_cd in (select com_cd from com_cd_info where com_cd_grp_id = 'CA002' and (srt_seq > ? and srt_seq < ?))`,
			pRequest.CartLvlSrchStr, pRequest.CartLvlSrchEnd)
	}

	crdValid = db.Select(`c.cart_nm			CartNm
							, miadm.nick			CartOpenMmbNm
							, c.cart_st_cd
							, ccicsc.com_cd_nm		CartStNm
							, c.cur_mmb_cnt			MmbCnt
							, c.cncrn_sphr_cd
							, ccicspc.com_cd_nm		CartCncrnSphrNm
							, c.cart_lvl_cd
							, ccilvl.srt_seq		CartLvl
							, concat(c.ntry_apv_yn, '(', if(c.ntry_apv_yn = 'Y', '필요', '불필요'), ')')	NtryApvYn
							, date_format(c.regdt, '%Y-%m-%d')	Regdt
							`).
		Table(`(?) c`, subCartQry).
		Joins(`inner join mmb_ntry_cart_info mnci on mnci.cart_reg_id = c.cart_reg_id`).
		Joins(`inner join (?) mi on mi.mmb_reg_id = mnci.mmb_reg_id`, subMiQry).
		Joins(`inner join mmb_ntry_cart_info mnciadm on mnciadm.cart_reg_id = c.cart_reg_id`).
		Joins(`inner join cart_mmb_grd cmg on mnciadm.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id and cart_mmb_dv_cd = 'CA02500001'`).
		Joins(`inner join mmb_info miadm on miadm.mmb_reg_id = cmg.mmb_reg_id`).
		Joins(`inner join com_cd_info ccicsc on ccicsc.com_cd = c.cart_st_cd`).
		Joins(`inner join com_cd_info ccicspc on ccicspc.com_cd = c.cncrn_sphr_cd`).
		Joins(`inner join com_cd_info ccilvl on ccilvl.com_cd = c.cart_lvl_cd`).
		Order(`c.regdt desc`)

	err, sp = page.NewSimplyPageBySize(pRequest.PageNo, pRequest.Pagerecnum).SimplyMustNewPagination(crdValid, &carts)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCartBltnatclScorHist --> Scan(&wltTrsc)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.CartList = carts
	reply.PageInfo = sp

	if len(reply.CartList) < 1 || reply.CartList == nil {
		reply.CartList = make([]bmlmafiamngcart.CartListForCartInqReq, 0)
	}

	return reply, true, "", ""
}

// CartDtlsInfoInq : W-MNG-CART-06-002	카르텔 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoInqReq
// @Return bmlmafiamngcart.CartDtlsInfoInqReply, bool, string, string
func CartDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoInqReq) (bmlmafiamngcart.CartDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartDtlsInfoInqReply
	)

	return reply, true, "", ""
}

// CartDtlsInfoSave : W-MNG-CART-06-003	카르텔 상세 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoSaveReq
// @Return bmlmafiamngcart.CartDtlsInfoSaveReply, bool, string, string
func CartDtlsInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.CartDtlsInfoSaveReq) (bmlmafiamngcart.CartDtlsInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngcart.CartDtlsInfoSaveReply
	)

	return reply, true, "", ""
}

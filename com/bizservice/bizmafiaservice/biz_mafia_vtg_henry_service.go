package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiavtg "bcapi/com/bizmodels/mafia/vtg"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"errors"
	"gorm.io/gorm"
	"time"
)

func init() {
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회
func getCartNNtryNMmbGrd(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string) (
	cart dbmlmafiacart.Cart, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var (
		info     bmlmafiavtg.CartNNtryNMmbGrd
		crdValid *gorm.DB
		err      error
	)

	if encNew == nil {
		encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
		encNew.SetErr(errors.New("Error! enc is nil"))
		return
	}

	crdValid = db.Select(`
				c.cart_reg_id
				, c.cart_no
				, c.cart_nm
				, c.cart_st_cd
				, c.cart_credt
				, c.cur_mmb_cnt
				, c.cart_destn
				, c.cncrn_sphr_cd
				, c.cart_lvl_cd
				, c.ntry_apv_yn
				, c.nft_crd_reg_id
				, c.cart_open_req_reg_id
				, c.sscrp_plan_comm_rt
				, c.pint_wdrw_comm_rt

				, mnci.mmb_reg_id
				, mnci.cart_mmb_grd_reg_id
				, mnci.cart_ntry_st_cd
				, mnci.ntry_reqdt
				, mnci.ntry_aprdt
				, mnci.stop_strdt
				, mnci.stop_enddt
				, mnci.stop_reledt
				, mnci.wtddt 					CartWtddt
				, mnci.cart_acqs_scor
				, mnci.noti_notc_yn
				, mnci.coment_notc_yn
				, mnci.vist_tcnt
				, mnci.nrst_vistdt
				, mnci.mmb_grd_ag_calc_yn

				, mi.mmb_ntry_typ_cd
				, mi.mmb_st_cd
				, mi.mmb_no
				, mi.nick
				, mi.st_msg
				, mi.korn_nm
				, mi.eng_nm
				, mi.domfgr_dv_cd
				, mi.birthdt
				, mi.gndr_cd
				, mi.eml
				, mi.lgn_pwd
				, mi.cphone_cnty_no
				, mi.cphone_no
				, mi.ci
				, mi.pin_no
				, mi.mmb_grd_cd
				, mi.prof_nft_crd_reg_id
				, mi.act_info_rlse_yn
				, mi.sys_noti_notc_yn
				, mi.stk_notc_yn
				, mi.sms_cphone_cert_day
				, mi.sms_cphone_no
				, mi.ntrydt
				, mi.wtddt
				, mi.inactdt
				, mi.gogl_otimp_reg_yn
				, mi.gogl_otimp_ky
				, mi.chg_gogl_otimp_ky
				, mi.cphone_sef_cert_yn
				, mi.cphone_sef_certdt
				, mi.lgn_err_tcnt

				, micmg.cart_mmb_dv_cd
				, micmg.cart_mmb_grd_no
				, micmg.cart_mmb_grd_nm
				, micmg.use_yn
				, micmg.base_auth_yn
				, micmg.auth_seq
				, micmg.nft_hold_qnt
				, micmg.scor
				`).
		// 카르텔
		Table(`(select * from cart where cart_no) c`, pCartNo).
		// 멤버 가입 카르텔 정보
		Joins(`left join (select * from mmb_ntry_cart_info where and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 회원 정보
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, pMmbInfo.MmbNo).
		// 요청자의 카르텔 멤버 그룹
		Joins(`left join (select * from cart_mmb_grd where use_yn = ?) micmg
                    on micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
						and micmg.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY)
	crdValid = crdValid.Find(&info).Order(`micmg.cart_mmb_dv_cd desc`)
	err = crdValid.Limit(1).Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210001, bcnmafiacommon.E002210001Caus, bcnmafiacommon.E002210001Msg).
			SetErr(err).
			Logs(info)
		return
	}
	crdValid = nil

	_ = utility.RecastStruct(info, &cart)
	_ = utility.RecastStruct(info, &mmbNtryCartInfo)
	_ = utility.RecastStruct(info, &mmbInfo)
	_ = utility.RecastStruct(info, &cartMmbGrd)

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회 및 각 항목 체크
func getCartNNtryNMmbGrdWithCheckRead(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string) (
	cart dbmlmafiacart.Cart, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var enc *utility.ErrNCode

	cart, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getCartNNtryNMmbGrd(db, pMmbInfo, encNew, pCartNo)

	// 회원가입 상태 확인
	if enc = checkSignUpStepV110(db, mmbInfo.MmbStCd, bcnmafiamem.StepAllCompl, mmbInfo.Wtddt.Time, *pMmbInfo); enc != nil {
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 상태에 따른 오류 확인
	if enc = getErrorMsgForCartSt(*pMmbInfo, cart.CartStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartSt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 가입 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtrySt(db, *pMmbInfo, *mmbNtryCartInfo.Wtddt, mmbNtryCartInfo.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartNtrySt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회 및 각 항목 체크와 개설자 여부 확인
func getCartNNtryNMmbGrdWithCheckMaster(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string) (
	cart dbmlmafiacart.Cart, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var enc *utility.ErrNCode

	cart, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getCartNNtryNMmbGrd(db, pMmbInfo, encNew, pCartNo)

	// 회원가입 상태 확인
	if enc = checkSignUpStepV110(db, mmbInfo.MmbStCd, bcnmafiamem.StepAllCompl, mmbInfo.Wtddt.Time, *pMmbInfo); enc != nil {
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 상태에 따른 오류 확인
	if enc = getErrorMsgForCartSt(*pMmbInfo, cart.CartStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartSt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 가입 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtrySt(db, *pMmbInfo, *mmbNtryCartInfo.Wtddt, mmbNtryCartInfo.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartNtrySt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 개설자 여부 확인
	if !IsSame(cartMmbGrd.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster) {
		encNew.SetTag("getCartNNtryNMmbGrdWithCheckMaster --> !IsSame(cartMmbGrd.CartMmbDvCd, bcnmafiacart.CartMmbDvMaster)").
			SetErrCode(bcnmafiacommon.E002210006, bcnmafiacommon.E002210006Caus, bcnmafiacommon.E002210006Msg).
			Logfs("cartMmbGrd.CartMmbDvCd", cartMmbGrd.CartMmbDvCd)
		return
	}

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회
func getCartNVotBrdNNtryNBrdAuth(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartVotBrdNo string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var (
		info     bmlmafiavtg.CartNVotBrdNNtryNBrdAuth
		crdValid *gorm.DB
		err      error
	)

	if encNew == nil {
		encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
		encNew.SetErr(errors.New("Error! enc is nil"))
		return
	}

	crdValid = db.Select(`
				c.cart_reg_id
				, c.cart_no
				, c.cart_nm
				, c.cart_st_cd
				, c.cart_credt
				, c.cur_mmb_cnt
				, c.cart_destn
				, c.cncrn_sphr_cd
				, c.cart_lvl_cd
				, c.ntry_apv_yn
				, c.nft_crd_reg_id
				, c.cart_open_req_reg_id
				, c.sscrp_plan_comm_rt
				, c.pint_wdrw_comm_rt

				, cvb.cart_vot_brd_reg_id
				, cvb.cart_vot_brd_no
				, cvb.brd_nm
				, cvb.cart_vot_brd_st_cd
				, cvb.rlse_yn
				, cvb.srt_seq

				, mnci.mmb_reg_id
				, mnci.cart_mmb_grd_reg_id
				, mnci.cart_ntry_st_cd
				, mnci.ntry_reqdt
				, mnci.ntry_aprdt
				, mnci.stop_strdt
				, mnci.stop_enddt
				, mnci.stop_reledt
				, mnci.wtddt 					CartWtddt
				, mnci.cart_acqs_scor
				, mnci.noti_notc_yn
				, mnci.coment_notc_yn
				, mnci.vist_tcnt
				, mnci.nrst_vistdt
				, mnci.mmb_grd_ag_calc_yn

				, mi.mmb_ntry_typ_cd
				, mi.mmb_st_cd
				, mi.mmb_no
				, mi.nick
				, mi.st_msg
				, mi.korn_nm
				, mi.eng_nm
				, mi.domfgr_dv_cd
				, mi.birthdt
				, mi.gndr_cd
				, mi.eml
				, mi.lgn_pwd
				, mi.cphone_cnty_no
				, mi.cphone_no
				, mi.ci
				, mi.pin_no
				, mi.mmb_grd_cd
				, mi.prof_nft_crd_reg_id
				, mi.act_info_rlse_yn
				, mi.sys_noti_notc_yn
				, mi.stk_notc_yn
				, mi.sms_cphone_cert_day
				, mi.sms_cphone_no
				, mi.ntrydt
				, mi.wtddt
				, mi.inactdt
				, mi.gogl_otimp_reg_yn
				, mi.gogl_otimp_ky
				, mi.chg_gogl_otimp_ky
				, mi.cphone_sef_cert_yn
				, mi.cphone_sef_certdt
				, mi.lgn_err_tcnt

				, micmg.cart_mmb_dv_cd
				, micmg.cart_mmb_grd_no
				, micmg.cart_mmb_grd_nm
				, micmg.use_yn
				, micmg.base_auth_yn
				, micmg.auth_seq
				, micmg.nft_hold_qnt
				, micmg.scor
				`).
		// 카르텔
		Table(`(select * from cart where cart_no) c`, pCartNo).
		// 카르텔 투표 게시판
		Joins(`inner join (select * from cart_vot_brd where cart_brd_no = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, pCartVotBrdNo).
		// 멤버 가입 카르텔 정보
		Joins(`left join (select * from mmb_ntry_cart_info where and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 회원 정보
		Joins(`left join (select * from mmb_info where mmb_reg_id = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, pMmbInfo.MmbNo).
		// 요청자의 카르텔 멤버 그룹
		Joins(`left join (select * from cart_mmb_grd where use_yn = ?) micmg
                    on micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
						and micmg.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY).
		// 요청자의 카르텔 투표 게시판 관리 권한 - 테이블에 해당 등급이 존재한다면 권한이 있는 것
		Joins(`left join cart_vot_brd_auth cvba
                   on cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id
						and cvba.cart_mmb_dv_cd = micmg.cart_mmb_dv_cd`)
	crdValid = crdValid.Find(&info).Order(`micmg.cart_mmb_dv_cd desc`)
	err = crdValid.Limit(1).Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210001, bcnmafiacommon.E002210001Caus, bcnmafiacommon.E002210001Msg).
			SetErr(err).
			Logs(info)
		return
	}
	crdValid = nil

	_ = utility.RecastStruct(info, &cart)
	_ = utility.RecastStruct(info, &cartVotBrd)
	_ = utility.RecastStruct(info, &mmbNtryCartInfo)
	_ = utility.RecastStruct(info, &mmbInfo)
	_ = utility.RecastStruct(info, &cartMmbGrd)

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회 및 각 항목 체크
func getCartNVotBrdNNtryNBrdAuthWithCheckRead(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartBrdNo string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {
	var enc *utility.ErrNCode

	cart, cartVotBrd, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getCartNVotBrdNNtryNBrdAuth(db, pMmbInfo, encNew, pCartNo, pCartBrdNo)

	// 회원가입 상태 확인
	if enc = checkSignUpStepV110(db, mmbInfo.MmbStCd, bcnmafiamem.StepAllCompl, mmbInfo.Wtddt.Time, *pMmbInfo); enc != nil {
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 상태에 따른 오류 확인
	if enc = getErrorMsgForCartSt(*pMmbInfo, cart.CartStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartSt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	// 카르텔 투표 게시판 상태 확인
	if !IsSame(cartVotBrd.CartVotBrdStCd, bcnmafiacart.CartVotBrdStUse) {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210002, bcnmafiacommon.E002210002Caus, bcnmafiacommon.E002210002Msg).
			Logs(cart)
		return
	}

	// 카르텔 가입 상태에 따른 오류 확인
	enc = getErrorMsgForCartNtrySt(db, *pMmbInfo, *mmbNtryCartInfo.Wtddt, mmbNtryCartInfo.CartNtryStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckPostAuth --> getErrorMsgForCartNtrySt()", enc.Error())
		utility.EncConverter(enc, encNew)
		return
	}

	return
}

// 카르텔, 카르텔 투표 게시판, 카르텔 가입여부, 회원정보, 카르텔 등급, 게시판 관리 권한 등급 조회 및 각 항목 체크
func getCartNVotBrdNNtryNGrdNBrdAuthWithCheckBrdAuth(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartBrdNo string) (
	cart dbmlmafiacart.Cart, cartVotBrd dbmlmafiacart.CartVotBrd, mmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo, mmbInfo dbmlmafiamem.MmbInfo, cartMmbGrd dbmlmafiacart.CartMmbGrd) {

	cart, cartVotBrd, mmbNtryCartInfo, mmbInfo, cartMmbGrd = getCartNVotBrdNNtryNBrdAuth(db, pMmbInfo, encNew, pCartNo, pCartBrdNo)

	if !IsEmptyString(cartMmbGrd.CartMmbDvCd) {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210005, bcnmafiacommon.E002210005Caus, bcnmafiacommon.E002210005Msg).
			Logs(cart)
	}

	return
}

// CartVotBrdListInq : VTG-01-001 카르텔 투표 게시판 목록 조회
// @Summary :
// @Description :
func CartVotBrdListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdListInqReq) (
	reply bmlmafiavtg.CartVotBrdListInqReply, yn bool, errCd string, errMsg string) {
	var (
		myDbmlCart dbmlmafiacart.Cart

		cartVotBrd  dbmlmafiacart.CartVotBrd
		cartVotBrds []dbmlmafiacart.CartVotBrd

		list []bmlmafiavtg.MmbGrdCdNCartVotBrdList

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 투표 게시판 조회 권한을 확인
	myDbmlCart, _, _, _ = getCartNNtryNMmbGrdWithCheckRead(db, pMmbInfo, encNew, pRequest.CartNo)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	crdValid = db.Select(`cvb.cart_vot_brd_no                                  BrdNo
							 , cvb.brd_nm                                           BrdNm
							 , cvb.srt_seq                                          BrdSrtSeq
							 , if(isnull(nullif(cvba.cart_mmb_dv_cd, '')), ?, ?) AdminAuthSettpYn
							 , cvb.rlse_yn                                          VotRlseSettpYn
							 , micmg.cart_mmb_dv_cd                                   MmbGrdCd
							 , micmg.cart_mmb_grd_no
							 , micmg.cart_mmb_grd_nm`,
		// 관리자 권한 설정 여부
		bcnmafiacart.FlagN, bcnmafiacart.FlagY).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_st_cd = ?) c`, myDbmlCart.CartRegId, bcnmafiacart.CartUsing).
		// 카르텔 투표 게시판 : 사용중
		Joins(`inner join (select * from cart_vot_brd where cart_vot_brd_st_cd = ?) cvb
                    on cvb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartVotBrdStUse).
		// 요청자의 가입 카르텔 정보
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ? and cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
                    on mnci.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 요청자 회원정보
		Joins(`inner join (select * from mmb_info where mmb_reg_id = ? and mmb_st_cd = ? and mmb_no = ?) mi
                    on mi.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId, bcnmafiamem.StepAllCompl, pRequest.MmbNo).
		// 카르텔 멤버 등급 : 사용중
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) micmg
                    on micmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY).
		// 요청자 카르텔 멤버 등급 : 사용중, 운영자
		Joins(`left join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ? and cart_mmb_dv_cd = ?) admcmg
                    on admcmg.cart_reg_id = cvb.cart_reg_id`, myDbmlCart.CartRegId, bcnmafiacart.FlagY, bcnmafiacart.CartMmbDvAdmin).
		// 카르텔 투표 게시판 권한 : 투표게시판의 관리 권한 여부 확인
		Joins(`left join cart_vot_brd_auth cvba
					on cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id and cvba.cart_mmb_dv_cd = admcmg.cart_mmb_dv_cd`).
		Order(`cvb.srt_seq`)
	crdValid = crdValid.Find(&list)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210001, bcnmafiacommon.E002210001Caus, bcnmafiacommon.E002210001Msg).
			SetErr(err).
			Logs(cartVotBrd, cartVotBrds)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	reply.MmbGrdCd = list[0].MmbGrdCd
	_ = utility.RecastStruct(list, reply.CartVotBrdList)

	return
}

// CartVotBrdReg : VTG-01-002 카르텔 투표 게시판 등록
// @Summary :
// @Description :
func CartVotBrdReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdRegReq) (
	reply bmlmafiavtg.CartVotBrdRegReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart            dbmlmafiacart.Cart
		myDbmlMmbNtryCartInfo dbmlmafiacart.MmbNtryCartInfo
		mmbInfo               dbmlmafiamem.MmbInfo
		myDbmlCartMmbGrd      dbmlmafiacart.CartMmbGrd

		cartVotBrd      dbmlmafiacart.CartVotBrd
		cartVotBrds     []dbmlmafiacart.CartVotBrd
		cartVotBrdAuth  dbmlmafiacart.CartVotBrdAuth
		cartVotBrdAuths []dbmlmafiacart.CartVotBrdAuth

		srvrTime time.Time
		brdCnt   int64

		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error

		tx    *gorm.DB
		txErr error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 개설자 여부 확인
	myDbmlCart, myDbmlMmbNtryCartInfo, mmbInfo, myDbmlCartMmbGrd = getCartNNtryNMmbGrdWithCheckMaster(db, pMmbInfo, encNew, pRequest.CartNo)
	if encNew.ErrCode() != nil {
		return
	}

	encNew.Loggingf("myDbmlMmbNtryCartInfo", myDbmlMmbNtryCartInfo, "mmbInfo", mmbInfo, "myDbmlCartMmbGrd", myDbmlCartMmbGrd)

	cartVotBrd.CartRegId = myDbmlCart.CartRegId
	cartVotBrd.CartVotBrdStCd = bcnmafiacart.CartVotBrdStUse
	crdValid = db.Find(&cartVotBrds, cartVotBrd)
	err = crdValid.Count(&brdCnt).Error
	crdValid = nil
	if err != nil {
		encNew.SetTag("CartVotBrdReg --> Count(&brdCnt)").
			SetErrCode(bcnmafiacommon.E002210007, bcnmafiacommon.E002210007Caus, bcnmafiacommon.E002210007Msg).
			Logfs("cartVotBrd", cartVotBrd)
		return
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 투표 게시판 정보
	cartVotBrd.CartVotBrdRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdCartVotBrd, bcnmafiacart.SuffixRegIdCartVotBrd)
	cartVotBrd.CartRegId = myDbmlCart.CartRegId
	cartVotBrd.CartVotBrdNo = utility.MakeBizNumber(bcnmafiacart.PrefixCartVotBrd, bcnmafiacart.SuffixNo17)
	cartVotBrd.BrdNm = pRequest.CartVotBrdNm
	cartVotBrd.CartVotBrdStCd = bcnmafiacart.CartVotBrdStUse
	cartVotBrd.RlseYn = pRequest.VotRlseSettpYn
	cartVotBrd.SrtSeq = brdCnt + 1

	// 투표 게시판 개설자 권한
	cartVotBrdAuth.CartVotBrdRegId = cartVotBrd.CartVotBrdRegId
	cartVotBrdAuth.CartMmbDvCd = bcnmafiacart.CartMmbDvMaster
	cartVotBrdAuth.Regdt = srvrTime
	cartVotBrdAuth.CartMmbDvCd = pMmbInfo.MmbRegId
	cartVotBrdAuths = append(cartVotBrdAuths, cartVotBrdAuth)
	// 투표 게시판 운영자 권한
	if IsSame(pRequest.AdminAuthSettpYn, bcnmafiacart.FlagY) {
		cartVotBrdAuth.CartMmbDvCd = bcnmafiacart.CartMmbDvAdmin
		cartVotBrdAuths = append(cartVotBrdAuths, cartVotBrdAuth)
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	return
}

// CartVotBrdChg : VTG-01-003 카르텔 투표 게시판 수정
// @Summary :
// @Description :
func CartVotBrdChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdChgReq) (
	reply bmlmafiavtg.CartVotBrdChgReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdDel : VTG-01-004 카르텔 투표 게시판 삭제
// @Summary :
// @Description :
func CartVotBrdDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdDelReq) (
	reply bmlmafiavtg.CartVotBrdDelReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdListChg : VTG-01-005 카르텔 투표 게시판 목록 변경
// @Summary :
// @Description :
func CartVotBrdListChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdListChgReq) (
	reply bmlmafiavtg.CartVotBrdListChgReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdDtlsInq : VTG-01-006 카르텔 투표 게시판 상세 조회
// @Summary :
// @Description :
func CartVotBrdDtlsInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdDtlsInqReq) (
	reply bmlmafiavtg.CartVotBrdDtlsInqReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBaseInfoReg : VTG-02-001 카르텔 투표 기본 정보 임시 저장
// @Summary :
// @Description :
func CartVotBaseInfoReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBaseInfoRegReq) (
	reply bmlmafiavtg.CartVotBaseInfoRegReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotTmpSave : VTG-02-002 카르텔 투표 선택지 임시 저장
// @Summary :
// @Description :
func CartVotTmpSave(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotTmpSaveReq) (
	reply bmlmafiavtg.CartVotTmpSaveReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotReg : VTG-02-003 카르텔 투표 등록
// @Summary :
// @Description :
func CartVotReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotRegReq) (
	reply bmlmafiavtg.CartVotRegReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdPrgrListInq : VTG-03-001 카르텔 투표 게시판 진행 목록 조회
// @Summary :
// @Description :
func CartVotBrdPrgrListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdPrgrListInqReq) (
	reply bmlmafiavtg.CartVotBrdPrgrListInqReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotBrdEndListInq : VTG-03-002 카르텔 투표 게시판 종료 목록 조회
// @Summary :
// @Description :
func CartVotBrdEndListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotBrdEndListInqReq) (
	reply bmlmafiavtg.CartVotBrdEndListInqReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotInfoInq : VTG-03-003 카르텔 투표 정보 조회
// @Summary :
// @Description :
func CartVotInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotInfoInqReq) (
	reply bmlmafiavtg.CartVotInfoInqReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotOptoDtlsInfoInq : VTG-03-004 카르텔 투표 선택지 상세 정보 조회
// @Summary :
// @Description :
func CartVotOptoDtlsInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotOptoDtlsInfoInqReq) (
	reply bmlmafiavtg.CartVotOptoDtlsInfoInqReply, yn bool, errCd string, errMsg string) {

	return
}

// MmbCartVotOptoChoReg : VTG-03-005 회원 카르텔 투표 선택지 선택 등록
// @Summary :
// @Description :
func MmbCartVotOptoChoReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.MmbCartVotOptoChoRegReq) (
	reply bmlmafiavtg.MmbCartVotOptoChoRegReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotComentReg : VTG-03-006 카르텔 투표 댓글 등록
// @Summary :
// @Description :
func CartVotComentReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentRegReq) (
	reply bmlmafiavtg.CartVotComentRegReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotComentChg : VTG-03-007 카르텔 투표 댓글 수정
// @Summary :
// @Description :
func CartVotComentChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentChgReq) (
	reply bmlmafiavtg.CartVotComentChgReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotComentDel : VTG-03-008 카르텔 투표 댓글 삭제
// @Summary :
// @Description :
func CartVotComentDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentDelReq) (
	reply bmlmafiavtg.CartVotComentDelReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotComentDcl : VTG-03-009 카르텔 투표 댓글 신고
// @Summary :
// @Description :
func CartVotComentDcl(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotComentDclReq) (
	reply bmlmafiavtg.CartVotComentDclReply, yn bool, errCd string, errMsg string) {

	return
}

// CartVotMmbListSrtMenuInq : VTG-03-010 카르텔 투표 회원 목록 정렬 메뉴 조회
// @Summary :
// @Description :
func CartVotMmbListSrtMenuInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiavtg.CartVotMmbListSrtMenuInqReq) (
	reply bmlmafiavtg.CartVotMmbListSrtMenuInqReply, yn bool, errCd string, errMsg string) {

	return
}

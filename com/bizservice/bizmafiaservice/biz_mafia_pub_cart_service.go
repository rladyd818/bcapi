package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlpubmafiacart "bcapi/com/bizmodels/pubmafia/cart"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// RcmdCartListInq
// @Summary : CART-01-001 오픈 추천 카르텔 목록
// @Description :
func RcmdCartListInq(db *gorm.DB, pRequest *bmlpubmafiacart.RcmdCartListReqInfo) (bool, string, string, bmlmafiacart.RcmdCartListInqReplyV110) {

	var (
		resp bmlmafiacart.RcmdCartListInqReplyV110
	)

	// 추천카르텔 목록
	err := db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cart.cart_nm asc`)).
		Select(`cart.cart_no 						CartNo
					, cart_img.img_logic_path 				CartImgUrl
					, cart.cart_nm 							CartNm
					, count(cp.cart_post_reg_id)     AllAtclCnt
					, count(cp_new.cart_post_reg_id) NpotCnt
					`).
		// 카르텔상태 : 운영중
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.ImgSize60).
		Joins(`inner join rcmd_cart
					on rcmd_cart.cart_reg_id = cart.cart_reg_id`).
		// 게시판 상태 : 사용중,
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cb
					on cb.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 게시물 상태 : 게시중
		Joins(`left join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cp_new
					on cp_new.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Group(`cart.cart_no, cart_img.img_logic_path, cart.cart_nm, cart.ntry_apv_yn`).
		Order(`rcmd_cart.srt_seq asc`).
		Scan(&resp.RcmdCartList).Error
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "CartVotBaseInfoReg-->votBrdAuthCheck", err.Error())
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E002221012, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221003Msg, resp
	}

	if len(resp.RcmdCartList) < 1 || resp.RcmdCartList == nil {
		resp.RcmdCartList = make([]bmlmafiacart.RcmdCartForRcmdCartListInq, 0)
	}

	return true, "", "", resp
}

// AllCartSrch
// @Summary : CART-02-001 오픈 통합 카르텔 검색
// @Description :
func AllCartSrch(db *gorm.DB, pRequest *bmlpubmafiacart.AllCartListReqInfo) (bool, string, string, bmlmafiacart.UnfyCartSrchReply) {

	var (
		resp   bmlmafiacart.UnfyCartSrchReply
		err    error
		escStr = bcnmafiacart.EscStr
	)
	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 운영중인 카르텔만 조회
	err = db.Select(`cart.cart_reg_id
						, cart.cart_no                            CartNo
						, cart.cart_nm                            CartNm
						, cart_img.img_logic_path                 CartImgUrl
						, count(cp.cart_post_reg_id)       AllAtclCnt
						, count(cp_new.cart_post_reg_id)   NpotCnt
						`).
		Table(`(select * from cart where cart_st_cd = ? and cart_nm like ? escape ? and cncrn_sphr_cd like ? escape ?) cart`,
			bcnmafiacart.CartUsing, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr, utility.GetLikeSearchSrchw(pRequest.CartCncrnSphrCd, escStr), escStr).
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
					on cart_img.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.ImgResolSize60).
		// 사용중인 게시판
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cb
					on cb.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 카르텔 게시물 수를 위한 게시중인 게시물
		Joins(`left join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		//카르텔 신규 게시물 수를 위한 오늘 게시된 게시물
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cp_new
					on cp_new.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Group(`cart.cart_reg_id, cart.cart_no, cart.cart_nm, cart_img.img_logic_path`).
		Order(`NpotCnt desc, AllAtclCnt desc, cart.cur_mmb_cnt desc, cart.regdt desc`).
		Scan(&resp.CartSrchRslt).Error
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "CartVotBaseInfoReg-->votBrdAuthCheck", err.Error())
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E002221012, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221003Msg, resp
	}

	if len(resp.CartSrchRslt) < 1 || resp.CartSrchRslt == nil {
		resp.CartSrchRslt = make([]bmlmafiacart.CartSrchRsltForCartMainUnfySrch, 0)
	}

	return true, "", "", resp
}

// // 모든 카르텔의 스토리 게시물
// stryPostQ = db.Select(`c.cart_reg_id
//
//		, c.cart_no
//		, c.cart_nm
//		, cb.cart_brd_reg_id
//		, cb.brd_typ_cd
//		, cb.brd_no
//		, cb.brd_nm
//		, cp.cart_post_reg_id
//		, cp.bltn_no
//		, cp.ctt
//		, cp.file_apnd_yn
//		, cp.mmb_reg_id
//		, ''						cart_mmb_grd_reg_id
//		, cp.coment_tot_cnt
//		, cp.regdt
//		, cp.vot_yn
//		, ''						admn_auth_yn
//		, ''						sscrp_post_inq_yn
//		, ''						sscrp_coment_inq_yn
//		, ''						sscrp_plan_reg_id
//		, ''						AdminAuthYn
//		, '' 						MmbPostSscrpYn
//		, ''                        SscrpPlanNo
//		, ''                        SscrpPlanNm
//		, 0                         SscrpPlanLvl
//		, ''                        SscrpPlanStCd
//		, ''                        MmbSscrpStCd
//		, ?                         MmbSscrpStrdt
//		, ?                         MmbSscrpEnddt`,
//	// MmbSscrpStrdt, MmbSscrpEnddt
//	nil, nil).
//	// 카르텔 : 운영중
//	Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
//	// 게시판 상태 : 사용중, 스토리 게시판 유형
//	Joins(`left join (select * from cart_brd where brd_st_cd = ? and brd_typ_cd = ?) cb
//				on cb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeStory).
//	// 게시물 : 정상 게시
//	Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
//	                     on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting)

// PubCartSscrpPlan
// @Summary : CART-02-001 오픈 통합 카르텔 검색
//// @Description :
//func PubCartSscrpPlan(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pQueryParam bmlmafiacart.PubUnfyCartSrchReqInfo) (bool, string, string, bmlmafiacart.PubUnfyCartSrchReply) {
//
//	var (
//		resp   bmlmafiacart.PubUnfyCartSrchReply
//		err    error
//		escStr = bcnmafiacart.EscStr
//	)
//	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
//	if len(pQueryParam.Srchw) < 1 {
//		escStr = ""
//	}
//
//	// 운영중인 카르텔만 조회
//	err = db.Select(`cart.cart_reg_id
//						, cart.cart_no                            CartNo
//						, cart.cart_nm                            CartNm
//						, cart_img.img_logic_path                 CartImgUrl
//						, count(cp.cart_post_reg_id)       AllAtclCnt
//						, count(cp_new.cart_post_reg_id)   NpotCnt
//						`).
//		Table(`(select * from cart where cart_st_cd = ? and cart_nm like ? escape ? and cncrn_sphr_cd like ? escape ?) cart`,
//			bcnmafiacart.CartUsing, utility.GetLikeSearchSrchw(pQueryParam.Srchw, escStr), escStr, utility.GetLikeSearchSrchw(pQueryParam.CartCncrnSphrCd, escStr), escStr).
//		Joins(`left join (select * from cart_img where img_resol_cd = ?) cart_img
//					on cart_img.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.ImgResolSize60).
//		// 사용중인 게시판
//		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cb
//					on cb.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
//		// 카르텔 게시물 수를 위한 게시중인 게시물
//		Joins(`left join (select * from cart_post where post_st_cd = ?) cp
//					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
//		//카르텔 신규 게시물 수를 위한 오늘 게시된 게시물
//		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cp_new
//					on cp_new.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
//		Group(`cart.cart_reg_id, cart.cart_no, cart.cart_nm, cart_img.img_logic_path`).
//		Order(`NpotCnt desc, AllAtclCnt desc, cart.cur_mmb_cnt desc, cart.regdt desc`).
//		Scan(&resp.CartSrchRslt).Error
//	if err != nil {
//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg-->votBrdAuthCheck", err.Error())
//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221012, err.Error())
//		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221003Msg, resp
//	}
//
//	if len(resp.CartSrchRslt) < 1 || resp.CartSrchRslt == nil {
//		resp.CartSrchRslt = make([]bmlmafiacart.CartSrchRsltForCartMainUnfySrch, 0)
//	}
//
//	return true, "", "", resp
//}

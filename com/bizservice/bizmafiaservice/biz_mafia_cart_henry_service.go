package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"database/sql"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
	"time"
)

// TODO 게시물, 댓글, 공지사항 등 카르텔번호, 보드를 모두 조인해서 조회해야함. 게시물의 번호는 겹칠 수 있으므로…
// TODO 각종 하위 테이블 등록시 상위에 개수 등록

func init() {
}

var (
	// 회원등급코드와 카르텔등급코드의 매핑
	mmbGrdCdToCartGrdCd = map[string]string{
		bcnmafiamem.MmbGrdCapo:     bcnmafiacart.CartMmbLvCapo,     // capo
		bcnmafiamem.MmbGrdGangster: bcnmafiacart.CartMmbLvGangster, // gangster
		bcnmafiamem.MmbGrdCommon:   bcnmafiacart.CartMmbLvCommon,   // common citizen
	}
)

// getLikeSearchSrchw : like 검색어 만들기
func getLikeSearchSrchw(pSrchw string) string {
	return "%" + pSrchw + "%"
}

// getCartNBrdNEntryAfterCheckAuth
// @Summary : 게시물 관련 CRUD시 권한 확인 및 카르텔 가입정보 그리고 카르텔과 게시판 정보조회 후 반환
// @Description : 게시판 번호를 파라미터로 하기 때문에 게시판 번호를 요청으로 받는 곳에서 사용해야 함.
// @Param db *gorm.DB, pMmbRegId string, pMmbNo string, pCartNo string, pCartBrdNo string, pAction string
// @Return bmlmafiacart.CartNBrdNEnty, error
func getCartNBrdNEntryAfterCheckAuth(db *gorm.DB, pMmbRegId string, pMmbNo string, pCartNo string, pCartBrdNo string, pAction string) (bmlmafiacart.CartNBrdNEnty, error) {
	var (
		err       error
		actionMap map[string]string

		cartBrdAuth   dbmlmafiacart.CartBrdAuth
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
	)

	err = db.Select(`c.cart_reg_id, c.cart_no, c.cart_nm, c.cart_st_cd, c.cart_credt, c.cur_mmb_cnt, c.cart_destn, c.cncrn_sphr_cd, c.cart_lvl_cd, c.ntry_apv_yn
					, cb.cart_brd_reg_id, cb.brd_typ_cd, cb.brd_no, cb.brd_nm, cb.brd_st_cd, cb.apnd_img_file_cnt, cb.apnd_video_file_cnt, cb.srt_seq, cb.rlse_yn
					, mnc.mmb_reg_id, mnc.cart_ntry_st_cd, mnc.ntry_reqdt, mnc.ntry_aprdt, mnc.stop_strdt, mnc.stop_enddt, mnc.stop_reledt, mnc.wtddt, mnc.cart_acqs_scor, mnc.noti_notc_yn
					, mnc.coment_notc_yn, mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd, mnc.undbos_auth_regdt, mnc.undbos_auth_dtdissl, mnc.undbos_nft_crd_reg_id, mnc.vist_tcnt`).
		Table("(select * from mmb_info where mmb_reg_id = ? or mmb_no = ?) mi", pMmbRegId, pMmbNo).
		Joins("left join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id").
		Joins("left join (select * from cart where cart_no = ?) c on c.cart_reg_id = mnc.cart_reg_id", pCartNo).
		Joins("left join (select * from cart_brd where brd_no = ?) cb on cb.cart_reg_id = c.cart_reg_id", pCartBrdNo).
		Limit(1).Find(&cartNBrdNEnty).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckAuth cartNBrdNEnty", err.Error())
		return cartNBrdNEnty, err
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckAuth > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 카르텔 상태에 따른 오류 확인
	if _, err = getErrorMsgForCartState(cartNBrdNEnty.CartRegId, cartNBrdNEnty.CartStCd); err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckAuth cartNBrdNEnty", err.Error())
		return cartNBrdNEnty, err
	}

	// 카르텔 회원가입 정보의 상태에 따른 오류 확인
	if _, err = getErrorMsgForCartNtrySt(cartNBrdNEnty.CartRegId, cartNBrdNEnty.CartNtryStCd, cartNBrdNEnty.NtryApvYn); err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckAuth cartNBrdNEnty", err.Error())
		return cartNBrdNEnty, err
	}

	// 게시판 확인
	if len(cartNBrdNEnty.CartBrdRegId) < 1 {
		err = errors.New("해당 게시판이 존재하지 않습니다. 카르텔 관리자에게 문의 바랍니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckAuth cartNBrdNEnty", err.Error())
		return cartNBrdNEnty, err
	}

	// TODO 해당 게시판의 권한정보가 없을 경우에 아래 기본값으로 체크하지만, 현재 게시판 생성시 권한정보가 필수로 들어가므로 이 경우는 없음. 그러므로 게시판의 권한정보를 조회해서 체크해야 함.
	// 카르텔에서 설정한 해당 게시판의 권한 확인
	cartBrdAuth.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartBrdAuth.CartMmbGrdCd = cartNBrdNEnty.CartMmbGrdCd
	err = db.Limit(1).Find(&cartBrdAuth, &cartBrdAuth).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest cartBrdAuth", err.Error())
		return cartNBrdNEnty, err
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "getCartNBrdNEntryAfterCheckAuth > cartBrdAuth %+v", cartBrdAuth)
	// 행위에 따른 카르텔 설정 권한 값
	actionMap = map[string]string{
		bcnmafiacart.AuthTyReg: cartBrdAuth.Reg,
		bcnmafiacart.AuthTyInq: cartBrdAuth.Inq,
		bcnmafiacart.AuthTyChg: cartBrdAuth.Chg,
		bcnmafiacart.AuthTyDel: cartBrdAuth.Del,
		bcnmafiacart.AuthTyMvg: cartBrdAuth.Mvg,
		bcnmafiacart.AuthTyAdm: cartBrdAuth.AdmnAuthYn,
	}

	if strings.EqualFold(actionMap[pAction], bcnmafiacart.FlagN) {
		utility.PrintLog(bcncommon.SystemLogDebug, "actionMap", "권한없음")
		return cartNBrdNEnty, errors.New("권한이 없습니다. 카르텔 관리자에게 문의 바랍니다.")
	}

	// TODO 게시판의 권한정보가 요청에 없더라도 기본 권한테이블에서 꺼내어 설정

	return cartNBrdNEnty, err
}

// getCartNBrdNEntryAfterCheckAuth
// @Summary : 게시물 관련 CRUD시 권한 확인 및 카르텔 가입정보 그리고 카르텔과 게시판 정보조회 후 반환
// @Description : 게시판 번호를 파라미터로 하기 때문에 게시판 번호를 요청으로 받는 곳에서 사용해야 함.
// @Param db *gorm.DB, pMmbRegId string, pMmbNo string, pCartNo string, pCartBrdNo string, pAction string
// @Return bmlmafiacart.CartNBrdNEnty, error
func getCartNEntryWithCheckAdm(db *gorm.DB, pMmbRegId string, pMmbNo string, pCartNo string) (bmlmafiacart.CartNEnty, error) {
	var (
		err       error
		cartNEnty bmlmafiacart.CartNEnty
	)

	err = db.Select(`c.cart_reg_id, c.cart_no, c.cart_nm, c.cart_st_cd, c.cart_credt, c.cur_mmb_cnt, c.cart_destn, c.cncrn_sphr_cd, c.cart_lvl_cd, c.ntry_apv_yn
					, mnc.mmb_reg_id, mnc.cart_ntry_st_cd, mnc.ntry_reqdt, mnc.ntry_aprdt, mnc.stop_strdt, mnc.stop_enddt, mnc.stop_reledt, mnc.wtddt, mnc.cart_acqs_scor, mnc.noti_notc_yn
					, mnc.coment_notc_yn, mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd, mnc.undbos_auth_regdt, mnc.undbos_auth_dtdissl, mnc.undbos_nft_crd_reg_id, mnc.vist_tcnt`).
		Table("(select * from mmb_info where mmb_reg_id = ? or mmb_no = ?) mi", pMmbRegId, pMmbNo).
		Joins("left join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id").
		Joins("left join (select * from cart where cart_no = ?) c on c.cart_reg_id = mnc.cart_reg_id", pCartNo).
		Limit(1).Find(&cartNEnty).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getCartNEntryAfterCheckAuth cartNEnty", err.Error())
		return cartNEnty, err
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "getCartNEntryAfterCheckAuth > cartNEnty %+v", cartNEnty)

	// 카르텔 상태에 따른 오류 확인
	if _, err = getErrorMsgForCartState(cartNEnty.CartRegId, cartNEnty.CartStCd); err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getCartNEntryAfterCheckAuth cartNEnty", err.Error())
		return cartNEnty, err
	}

	// 카르텔 회원가입 정보의 상태에 따른 오류 확인
	if _, err = getErrorMsgForCartNtrySt(cartNEnty.CartRegId, cartNEnty.CartNtryStCd, cartNEnty.NtryApvYn); err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getCartNEntryAfterCheckAuth cartNEnty", err.Error())
		return cartNEnty, err
	}

	// 요청자가 권한자인지 확인
	if !((cartNEnty.CartMmbGrdCd == bcnmafiacart.CartMmbLvUnder) || (cartNEnty.CartMmbGrdCd == bcnmafiacart.CartMmbLvBoss)) {
		err = errors.New("카르텔 관리자가 아닙니다. 관리자에게 문의 바랍니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest cartNEnty.CartMmbGrdCd", cartNEnty.CartMmbGrdCd)
		return cartNEnty, err
	}

	return cartNEnty, err
}

// checkMmbCart
// @Summary : 카르텔 맴버 여부 확인
// @Description : 게시판 번호가 없기 때문에 게시판조회가 필요 없는 곳에서 사용
// @Param db *gorm.DB, pMmbRegId string, pMmbNo string, pCartNo string
// @Return bmlmafiacart.CartNEnty, error
func getCartNEntryAfterCheckMember(db *gorm.DB, pMmbRegId string, pMmbNo string, pCartNo string) (bmlmafiacart.CartNEnty, error) {
	var (
		err error

		cartNEnty bmlmafiacart.CartNEnty
	)

	err = db.Select(`c.cart_reg_id, c.cart_no, c.cart_nm, c.cart_st_cd, c.cart_credt, c.cur_mmb_cnt, c.cart_destn, c.cncrn_sphr_cd, c.cart_lvl_cd, c.ntry_apv_yn
					, mnc.mmb_reg_id, mnc.cart_ntry_st_cd, mnc.ntry_reqdt, mnc.ntry_aprdt, mnc.stop_strdt, mnc.stop_enddt, mnc.stop_reledt, mnc.wtddt, mnc.cart_acqs_scor, mnc.noti_notc_yn
					, mnc.coment_notc_yn, mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd, mnc.undbos_auth_regdt, mnc.undbos_auth_dtdissl, mnc.undbos_nft_crd_reg_id, mnc.vist_tcnt`).
		Table("(select * from mmb_info where mmb_reg_id = ? or mmb_no = ?) mi", pMmbRegId, pMmbNo).
		Joins("left join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id").
		Joins("left join (select * from cart where cart_no = ?) c on c.cart_reg_id = mnc.cart_reg_id", pCartNo).
		Limit(1).Find(&cartNEnty).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getCartNEntryAfterCheckMember cartNEnty", err.Error())
		return cartNEnty, err
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "getCartNEntryAfterCheckMember > cartNEnty %+v", cartNEnty)

	if _, err = getErrorMsgForCartState(cartNEnty.CartRegId, cartNEnty.CartStCd); err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getCartNEntryAfterCheckMember cartNEnty", err.Error())
		return cartNEnty, err
	}

	if _, err = getErrorMsgForCartNtrySt(cartNEnty.CartRegId, cartNEnty.CartNtryStCd, cartNEnty.NtryApvYn); err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "getCartNEntryAfterCheckMember cartNEnty", err.Error())
		return cartNEnty, err
	}

	return cartNEnty, err
}

// getErrorMsgForCartState
// @Summary : 카르텔의 상태에 따른 오류 메시지
// @Description :
// @Param cartRegId string, cartStCd string
// @Return error
func getErrorMsgForCartState(pCartRegId string, pCartStCd string) (string, error) {
	var (
		err     error
		errCode string
	)
	// 카르텔 존재여부
	if len(pCartRegId) < 1 {
		err = errors.New("가입하지 않은 카르텔입니다. 카르텔에 가입 후 이용 바랍니다.")
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
		return errCode, err
	}

	// 카르텔의 상태
	if pCartStCd == bcnmafiacart.CartUsing {
		switch pCartStCd {
		case bcnmafiacart.CartReg:
			err = errors.New("해당 카르텔은 등록 요청되었지만, 아직 승인 대기중입니다. 고객센터에 문의 바랍니다.")
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
			return errCode, err
		case bcnmafiacart.CartSuspend:
			err = errors.New("해당 카르텔은 운영 중지된 카르텔입니다. 다른 카르텔을 이용해주시기 바랍니다.")
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
			return errCode, err
		case bcnmafiacart.CartLockOut:
			err = errors.New("해당 카르텔은 폐쇄된 카르텔입니다. 다른 카르텔을 이용해주시기 바랍니다.")
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
			return errCode, err
		}
		return "", err
	}

	return "", err
}

// getErrorMsgForCartNtrySt
// @Summary : 카르텔 가입정보의 가입상태 및 승인여부에 따른 오류 메시지
// @Description :
// @Param cartRegId string, cartStCd string
// @Return error
func getErrorMsgForCartNtrySt(pCartRegId string, pCartNtryStCd string, pNtryApvYn string) (string, error) {
	var (
		err     error
		errCode string
	)

	// 카르텔 회원여부
	if len(pCartRegId) < 1 || len(pCartNtryStCd) < 1 {
		err = errors.New("가입하지 않은 카르텔입니다. 카르텔에 가입 후 이용 바랍니다.")
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
		return errCode, err
	}

	// 카르텔 가입상태코드
	switch pCartNtryStCd {
	case bcnmafiacart.CartNtryStJoinReq:
		err = errors.New("해당 카르텔에 가입신청이 접수 완료되었습니다. 가입심사 후 승인이 완료되면 이용 가능합니다.")
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
		return errCode, err
	case bcnmafiacart.CartNtryStJoinReview:
		err = errors.New("해당 카르텔에서 가입심사 중에 있습니다. 가입심사 후 승인이 완료되면 이용 가능합니다.")
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
		return errCode, err
	case bcnmafiacart.CartNtryStJoinReject:
		err = errors.New("해당 카르텔에 가입이 불가합니다. 강제탈퇴된 경우 재가입이 불가합니다. 강제탈퇴되지 않으셨다면 카르텔 관리자에게 문의 바랍니다.")
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
		return errCode, err
	case bcnmafiacart.CartNtryStSuspended:
		err = errors.New("카르텔 회원활동 정지 상태입니다. 정지를 해제 후 이용하시기 바랍니다.")
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
		return errCode, err
	case bcnmafiacart.CartNtryStWithdrawal:
		err = errors.New("카르텔에서 탈퇴하신 회원입니다. 재가입 후 이용하시기 바랍니다.")
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
		return errCode, err
	case bcnmafiacart.CartNtryStBanned:
		err = errors.New("카르텔에서 강제탈퇴하신 회원은 카르텔 이용 및 재가입이 불가합니다.")
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
		return errCode, err
	}

	// 가입승인여부
	if strings.EqualFold(pNtryApvYn, bcnmafiacart.FlagN) {
		err = errors.New("해당 카르텔에 가입승인이 완료되지 않았습니다. 카르텔 관리자에게 문의바랍니다.")
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", err)
		return errCode, err
	}

	return "", err
}

// CartlMainUnifySearch
// @Summary : CART-01-001	카르텔  메인  통합  검색
// @Description : 권한확인 필요 없음
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlMainUnifySearchReq
// @Return bmlmafiacart.CartlMainUnifySearchReply, bool, string, string
func CartlMainUnifySearch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlMainUnifySearchReq) (bmlmafiacart.CartlMainUnifySearchReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartlMainUnifySearchReply
		users []bmlmafiacart.UsrSrchRsltForCartlMainUnifySearch
		carts []bmlmafiacart.CartSrchRsltForCartlMainUnifySearch
		err   error
	)

	// 핀번호설정완료된 회원만 조회
	err = db.Select(`mmb_info.mmb_no MmbNo, mmb_info.nick Nick, nft_crd_img.img_logic_path ProfNftCrdImgUrl`).
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ?) mmb_info`, bcnmafiamem.Pinnumbersettupcompl, getLikeSearchSrchw(pRequest.Srchw)).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         		on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
                on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize2).
		Find(&users).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlMainUnifySearch mmbInfo search", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMainUnifySearch > mmbInfo %+v", users)

	reply.UsrSrchRslt = users
	if len(reply.UsrSrchRslt) < 1 || reply.UsrSrchRslt == nil {
		reply.UsrSrchRslt = []bmlmafiacart.UsrSrchRsltForCartlMainUnifySearch{}
	}

	// 운영중인 카르텔만 조회
	err = db.Select(`cart.cart_reg_id,
						   cart.cart_no                                     CartNo,
						   cart.cart_nm                                     CartNm,
						   cart_img.img_logic_path                          CartImgUrl,
						   count(distinct (cart_post.cart_post_reg_id))     AllAtclCnt,
						   count(distinct (cart_post_new.cart_post_reg_id)) NpotCnt,
						   mmb_ntry_cart.cart_ntry_st_cd					CartNtryStCd`).
		Table(`(select * from cart where cart_st_cd = ? and cart_nm like ?) cart`, bcnmafiacart.CartUsing, getLikeSearchSrchw(pRequest.Srchw)).
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mmb_ntry_cart on mmb_ntry_cart.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join cart_img on cart_img.cart_reg_id = cart.cart_reg_id`).
		Joins(`left join cart_brd on cart_brd.cart_reg_id = cart.cart_reg_id`).
		Joins(`left join cart_post on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`).
		Joins(`left join (select * from cart_post where date_format(regdt, '%Y-%m-%d') = curdate()) cart_post_new
				on cart_post_new.cart_brd_reg_id = cart_brd.cart_brd_reg_id`).
		Group(`cart.cart_reg_id, cart.cart_no, cart.cart_nm, cart_img.img_logic_path, mmb_ntry_cart.cart_ntry_st_cd`).
		Scan(&carts).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlMainUnifySearch carts search", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMainUnifySearch > carts %+v", carts)

	reply.CartSrchRslt = carts
	if len(reply.CartSrchRslt) < 1 || reply.CartSrchRslt == nil {
		reply.CartSrchRslt = make([]bmlmafiacart.CartSrchRsltForCartlMainUnifySearch, 0)
	}

	return reply, true, "", ""
}

// AllMemberListSearch
// @Summary : CART-01-002	전체  회원  목록  검색
// @Description : 권한확인 필요 없음
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllMemberListSearchReq
// @Return bmlmafiacart.AllMemberListSearchReply, bool, string, string
func AllMemberListSearch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllMemberListSearchReq) (bmlmafiacart.AllMemberListSearchReply, bool, string, string) {
	var (
		reply bmlmafiacart.AllMemberListSearchReply
		mmbs  []bmlmafiacart.MmbForAllMemberListSearch
		err   error
	)

	// 핀번호설정완료된 회원만 조회
	pageInfo := utility.Pagination{Offset: (pRequest.PageNo - 1) * pRequest.Pagerecnum, Page: pRequest.PageNo, PageSize: pRequest.Pagerecnum, Sort: "mmb_info.ntrydt desc"}
	db.Select(`mmb_info.mmb_no MmbNo, mmb_info.nick Nick, nft_crd_img.img_logic_path ProfNftCrdImgUrl`).
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ?) mmb_info`, bcnmafiamem.Pinnumbersettupcompl, getLikeSearchSrchw(pRequest.Srchw)).
		Count(&pageInfo.TotalRows)
	err = db.Scopes(utility.Paginate(&pageInfo)).Select(`mmb_info.mmb_no MmbNo, mmb_info.nick Nick, nft_crd_img.img_logic_path ProfNftCrdImgUrl`).
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ?) mmb_info`, bcnmafiamem.Pinnumbersettupcompl, getLikeSearchSrchw(pRequest.Srchw)).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
                on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize2).
		Order(`mmb_info.nick`).
		Find(&mmbs).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlMainUnifySearch mmbInfo search", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMainUnifySearch > mmbInfo %+v", mmbs)

	if err = pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->ReadyForReturn", err.Error())
		return reply, false, "", err.Error()
	}

	reply.PageInfo.BefPage = pageInfo.PrevPage
	reply.PageInfo.NextPage = pageInfo.NextPage
	reply.PageInfo.Page = pageInfo.Page
	reply.PageInfo.TotPageCnt = pageInfo.TotalPages
	reply.PageInfo.TotRecCnt = pageInfo.TotalRows

	reply.MmbList = mmbs
	if len(reply.MmbList) < 1 || reply.MmbList == nil {
		reply.MmbList = make([]bmlmafiacart.MmbForAllMemberListSearch, 0)
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "PostListInquiry > reply %+v", reply)

	return reply, true, "", ""
}

// AllCartlListInquiry
// @Summary : CART-01-003	전체  카르텔  목록  조회
// @Description : 권한확인 필요 없음
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllCartlListInquiryReq
// @Return bmlmafiacart.AllCartlListInquiryReply, bool, string, string
func AllCartlListInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.AllCartlListInquiryReq) (bmlmafiacart.AllCartlListInquiryReply, bool, string, string) {
	var (
		reply bmlmafiacart.AllCartlListInquiryReply
		carts []bmlmafiacart.CartForAllCartlListInquiry
		err   error
	)

	// 카르텔만 조회. 카르텔상태 : 운영중
	pageInfo := utility.Pagination{Offset: (pRequest.PageNo - 1) * pRequest.Pagerecnum, Page: pRequest.PageNo, PageSize: pRequest.Pagerecnum, Sort: "cart.regdt desc"}
	db.Select(`cart.cart_reg_id, cart.cart_no CartNo, cart.cart_nm CartNm, cart_img.img_logic_path CartImgUrl, cart.cart_ntry_st_cd CartNtryStCd,
       			count(distinct(cart_post.cart_post_reg_id)) AllAtclCnt, count(distinct(cart_post_new.cart_post_reg_id)) NpotCnt`).
		Table(`(select * from cart where cart_nm like ?) cart`, getLikeSearchSrchw(pRequest.Srchw)).
		Count(&pageInfo.TotalRows)
	err = db.Scopes(utility.Paginate(&pageInfo)).Select(`cart.cart_reg_id, cart.cart_no CartNo, cart.cart_nm CartNm, cart_img.img_logic_path CartImgUrl,
       			count(distinct(cart_post.cart_post_reg_id)) AllAtclCnt, count(distinct(cart_post_new.cart_post_reg_id)) NpotCnt`).
		Table(`(select * from cart where cart_st_cd = ? and cart_nm like ?) cart`, bcnmafiacart.CartUsing, getLikeSearchSrchw(pRequest.Srchw)).
		Joins(`left join cart_img on cart_img.cart_reg_id = cart.cart_reg_id`).
		Joins(`left join cart_brd on cart_brd.cart_reg_id = cart.cart_reg_id`).
		Joins(`left join cart_post on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`).
		Joins(`left join (select * from cart_post where date_format(regdt, '%Y-%m-%d') = curdate()) cart_post_new
				on cart_post_new.cart_brd_reg_id = cart_brd.cart_brd_reg_id`).
		Group(`cart.cart_reg_id, cart.cart_no, cart.cart_nm, cart_img.img_logic_path`).
		Scan(&carts).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlMainUnifySearch carts search", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMainUnifySearch > carts %+v", carts)

	reply.CartList = carts
	if len(reply.CartList) < 1 || reply.CartList == nil {
		reply.CartList = make([]bmlmafiacart.CartForAllCartlListInquiry, 0)
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "PostListInquiry > reply %+v", reply)

	if err = pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->ReadyForReturn", err.Error())
		return reply, false, "", err.Error()
	}

	reply.PageInfo.BefPage = pageInfo.PrevPage
	reply.PageInfo.NextPage = pageInfo.NextPage
	reply.PageInfo.Page = pageInfo.Page
	reply.PageInfo.TotPageCnt = pageInfo.TotalPages
	reply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return reply, true, "", ""
}

// CartlUnifySearch
// @Summary : CART-02-001	카르텔  통합  검색
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlUnifySearchReq
// @Return bmlmafiacart.CartlUnifySearchReply, bool, string, string
func CartlUnifySearch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlUnifySearchReq) (bmlmafiacart.CartlUnifySearchReply, bool, string, string) {
	var (
		reply       bmlmafiacart.CartlUnifySearchReply
		cartNEnty   bmlmafiacart.CartNEnty
		users       []bmlmafiacart.UsrSrchRsltForCartlUnifySearch
		postsNFiles []bmlmafiacart.CartPostNFileForCartlUnifySearch
		cartPost    dbmlmafiacart.CartPost
		err         error
		//countComment int64
		countSympty int64
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlUnifySearch getCartNEntryAfterCheckMember", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlUnifySearch > cartNEnty %+v", cartNEnty)

	// TODO 퀀한 체크 없이 권한에 따른 게시물을 조회해야 함. 각종 게시물 조회시 권한 테이블로 필터링

	// 카르텔 회원 검색. 회원의 상태 : 회원등록완료, 카르텔 가입상태 : 참여중, 카르텔 상태 : 운영중
	err = db.Select(`mmb_info.mmb_no MmbNo, mmb_info.nick Nick, nft_crd_img.img_logic_path ProfNftCrdImgUrl`).
		Table(`(select * from mmb_info where mmb_st_cd = ? and nick like ?) mmb_info`, bcnmafiamem.Pinnumbersettupcompl, getLikeSearchSrchw(pRequest.Srchw)).
		Joins(`inner join (select * from mmb_ntry_cart where cart_ntry_st_cd = ?) mmb_ntry_cart
					on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`, bcnmafiacart.CartNtryStJoined).
		Joins(`inner join (select * from cart where cart_st_cd = ? and cart.cart_no = ?) cart
         			on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, bcnmafiacart.CartUsing, pRequest.CartNo).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
                on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize2).
		Where(`mmb_info.nick like ?`, getLikeSearchSrchw(pRequest.Srchw)).
		Find(&users).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlUnifySearch mmbInfo search", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlUnifySearch > mmbInfo %+v", users)

	reply.UsrSrchRslt = users
	if len(reply.UsrSrchRslt) < 1 || reply.UsrSrchRslt == nil {
		reply.UsrSrchRslt = make([]bmlmafiacart.UsrSrchRsltForCartlUnifySearch, 0)
	}

	// 카르텔 게시물 검색. 카르텔 상태 : 운영중, 게시판 상태 : 사용중, 게시물을 게시한 사람의 상태는 체크하지 않음
	err = db.Select(`cart_post.cart_post_reg_id CartPostRegId, nft_crd_img.img_logic_path ProfNftCrdImgUrl, mmb_info.nick Nick, cart_post.bltn_no BltnNo, 
					cart_post.ctt Ctt, cart_post.coment_tot_cnt ComentCnt, cart_post.regdt Regdt, post_file.apnd_file_dv_cd ApndFileDvCd, post_file.file_logic_path FileUrl, mmb_blk.blkfrddt BlockDate
					,count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) as FileTotal
					,row_number() over (partition by cart_post.cart_post_reg_id order by cart_post.regdt) as FileSeq`).
		Table(`(select * from cart where cart_st_cd = ? and cart.cart_no = ?) cart`, bcnmafiacart.CartUsing, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cart_brd
					on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		Joins(`inner join (select * from cart_post where post_st_cd = ? and (cart_post.title like ? or cart_post.ctt like ?)) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`,
			bcnmafiacart.CartPosting, getLikeSearchSrchw(pRequest.Srchw), getLikeSearchSrchw(pRequest.Srchw)).
		Joins(`inner join (select * from mmb_info) mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize2).
		Joins(`left join post_file on post_file.cart_post_reg_id = cart_post.cart_post_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Scan(&postsNFiles).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlUnifySearch mmbInfo search", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlUnifySearch > postsNFiles %+v", postsNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var postNum int = 0
	for _, v := range postsNFiles {
		if v.FileSeq == 1 {
			// 댓글 수 조회
			//err = db.Model(&cartPost).
			//	Joins(`inner join post_coment on post_coment.cart_post_reg_id = cart_post.cart_post_reg_id`).
			//	Where(`cart_post.bltn_no = ?`, v.BltnNo).
			//	Count(&countComment).Error
			//if err != nil {
			//	utility.PrintLog(bcncommon.SystemLogDebug, "CartlUnifySearch countComment", err.Error())
			//	return reply, false, "", err.Error()
			//}
			// 공감 수 조회
			err = db.Model(&cartPost).
				Joins(`inner join mmb_post_sympty on mmb_post_sympty.cart_post_reg_id = cart_post.cart_post_reg_id`).
				Where(`cart_post.bltn_no = ?`, v.BltnNo).
				Count(&countSympty).Error
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "CartlUnifySearch countSympty", err.Error())
				return reply, false, "", err.Error()
			}
			// 파일 순번이 1 일때만 게시물을 추가
			reply.CartPostSrchRslt = append(reply.CartPostSrchRslt, bmlmafiacart.CartPostSrchRsltForCartlUnifySearch{
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				Nick:             v.Nick,
				BltnNo:           v.BltnNo,
				Ctt:              v.Ctt,
				ComentCnt:        v.ComentCnt,
				SymptyCnt:        countSympty,
				Regdt:            v.Regdt,
			})
			// 첨부파일
			reply.CartPostSrchRslt[postNum].PostFileList = append(reply.CartPostSrchRslt[postNum].PostFileList, bmlmafiacart.PostFileForCartlUnifySearch{
				ApndFileDvCd: v.ApndFileDvCd,
				FileUrl:      v.FileUrl,
			})
		} else {
			utility.PrintLog(bcncommon.SystemLogDebug, "reply.PostList len(reply.CartPostSrchRslt)", len(reply.CartPostSrchRslt))
			utility.PrintLog(bcncommon.SystemLogDebug, "reply.PostList postNum", postNum)
			reply.CartPostSrchRslt[postNum].PostFileList = append(reply.CartPostSrchRslt[postNum].PostFileList, bmlmafiacart.PostFileForCartlUnifySearch{
				ApndFileDvCd: v.ApndFileDvCd,
				FileUrl:      v.FileUrl,
			})
		}
		if len(reply.CartPostSrchRslt[postNum].PostFileList) == v.FileTotal {
			postNum++
		}
	}

	if len(reply.CartPostSrchRslt) < 1 || reply.CartPostSrchRslt == nil {
		reply.CartPostSrchRslt = make([]bmlmafiacart.CartPostSrchRsltForCartlUnifySearch, 0)
	}

	return reply, true, "", ""
}

// CartlMemberSearch
// @Summary : CART-02-002	카르텔  회원  검색
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlMemberSearchReq
// @Return bmlmafiacart.CartlMemberSearchReply, bool, string, string
func CartlMemberSearch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlMemberSearchReq) (bmlmafiacart.CartlMemberSearchReply, bool, string, string) {
	var (
		reply     bmlmafiacart.CartlMemberSearchReply
		cartNEnty bmlmafiacart.CartNEnty
		cartMmbs  []bmlmafiacart.MmbForCartlMemberSearch
		mmbInfo   dbmlmafiamem.MmbInfo
		err       error
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	pageInfo := utility.Pagination{Offset: (pRequest.PageNo - 1) * pRequest.Pagerecnum, Page: pRequest.PageNo, PageSize: pRequest.Pagerecnum, Sort: "mmb_ntry_cart.ntry_aprdt desc"}
	db.Select(`mmb_info.mmb_no MmbNo, mmb_info.nick Nick, nft_crd_img.img_logic_path ProfNftCrdImgUrl`).Model(&mmbInfo).
		Joins(`inner join (select * from mmb_ntry_cart where cart_ntry_st_cd = ?) mmb_ntry_cart on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`, bcnmafiacart.CartNtryStJoined).
		Joins(`inner join (select * from cart where cart.cart_no = ?) cart
	    			on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, pRequest.CartNo).
		Count(&pageInfo.TotalRows)
	// 카르텔 회원 검색. 카르텔가입상태 : 활동중
	err = db.Scopes(utility.Paginate(&pageInfo)).
		Select(`mmb_info.mmb_no MmbNo, mmb_info.nick Nick, nft_crd_img.img_logic_path ProfNftCrdImgUrl, com_cd_info.com_cd_nm CartMmbGrdNm`).Model(&mmbInfo).
		Joins(`inner join (select * from mmb_ntry_cart where cart_ntry_st_cd = ?) mmb_ntry_cart on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`, bcnmafiacart.CartNtryStJoined).
		Joins(`left join com_cd_info on com_cd_info.com_cd = mmb_ntry_cart.cart_mmb_grd_cd`).
		Joins(`inner join (select * from cart where cart.cart_no = ?) cart
	    			on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, pRequest.CartNo).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
	    			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
                on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize2).
		Where(`mmb_info.nick like ?`, getLikeSearchSrchw(pRequest.Srchw)).
		Scan(&cartMmbs).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlMainUnifySearch mmbInfo search", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMainUnifySearch > mmbInfo %+v", cartMmbs)

	reply.MmbList = cartMmbs
	if len(reply.MmbList) < 1 || reply.MmbList == nil {
		reply.MmbList = make([]bmlmafiacart.MmbForCartlMemberSearch, 0)
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "PostListInquiry > reply %+v", reply)

	if err = pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->ReadyForReturn", err.Error())
		return reply, false, "", err.Error()
	}

	reply.PageInfo.BefPage = pageInfo.PrevPage
	reply.PageInfo.NextPage = pageInfo.NextPage
	reply.PageInfo.Page = pageInfo.Page
	reply.PageInfo.TotPageCnt = pageInfo.TotalPages
	reply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return reply, true, "", ""
}

// CartlPostSearch
// @Summary : CART-02-003	카르텔  게시물  검색
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlPostSearchReq
// @Return bmlmafiacart.CartlPostSearchReply, bool, string, string
func CartlPostSearch(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlPostSearchReq) (bmlmafiacart.CartlPostSearchReply, bool, string, string) {
	var (
		reply       bmlmafiacart.CartlPostSearchReply
		cartNEnty   bmlmafiacart.CartNEnty
		postsNFiles []bmlmafiacart.PostNFileForCartlPostSearch
		cartPost    dbmlmafiacart.CartPost
		err         error
		//countComment int64
		countSympty int64
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	// TODO 퀀한 체크 없이 권한에 따른 게시물을 조회해야 함. 각종 게시물 조회시 권한 테이블로 필터링

	// 게시물 검색. 게시판상태 : 사용중, 게시물상태 : 게시중
	err = db.Select(`cart_post.cart_post_reg_id CartPostRegId, cart_post.bltn_no BltnNo, mmb_info.mmb_no MmbNo, nft_crd_img.img_logic_path ProfNftCrdImgUrl, mmb_info.nick Nick, 
					cart_post.ctt Ctt, cart_post.coment_tot_cnt ComentCnt, cart_post.regdt Regdt, post_file.apnd_file_dv_cd ApndFileDvCd, post_file.file_logic_path FileUrl, mmb_blk.blkfrddt BlockDate
					,count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) as FileTotal
					,row_number() over (partition by cart_post.cart_post_reg_id order by cart_post.regdt) as FileSeq`).
		Table(`(select cart_reg_id from cart where cart.cart_no = ?) cart`, pRequest.CartNo).
		Joins(`inner join (select cart_reg_id, cart_brd_reg_id from cart_brd where brd_st_cd = ?) cart_brd on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cart_post
					on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		Joins(`inner join (select * from mmb_info) mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join (select nft_crd_reg_id, img_resol_cd, img_logic_path from nft_crd_img where img_resol_cd = ?) nft_crd_img
					on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize2).
		Joins(`left join post_file on post_file.cart_post_reg_id = cart_post.cart_post_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Where(`cart_post.title like ? or cart_post.ctt like ? or mmb_info.nick like ?`,
			getLikeSearchSrchw(pRequest.Srchw), getLikeSearchSrchw(pRequest.Srchw), getLikeSearchSrchw(pRequest.Srchw)).
		Scan(&postsNFiles).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlPostSearch mmbInfo search", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlPostSearch > postsNFiles %+v", postsNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var postNum int = 0
	for _, v := range postsNFiles {
		if v.FileSeq == 1 {
			// 댓글 수 조회
			//err = db.Model(&cartPost).Joins(`inner join post_coment on post_coment.cart_post_reg_id = cart_post.cart_post_reg_id`).Where(`cart_post.bltn_no = ?`, v.BltnNo).Count(&countComment).Error
			//if err != nil {
			//	utility.PrintLog(bcncommon.SystemLogDebug, "CartlPostSearch countComment", err.Error())
			//	return reply, false, "", err.Error()
			//}
			// 공감 수 조회
			err = db.Model(&cartPost).Joins(`inner join mmb_post_sympty on mmb_post_sympty.cart_post_reg_id = cart_post.cart_post_reg_id`).Where(`cart_post.bltn_no = ?`, v.BltnNo).Count(&countSympty).Error
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "CartlPostSearch countSympty", err.Error())
				return reply, false, "", err.Error()
			}
			// 파일 순번이 1 일때만 게시물을 추가
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForCartlPostSearch{
				BltnNo:           v.BltnNo,
				MmbNo:            v.MmbNo,
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				Nick:             v.Nick,
				Ctt:              v.Ctt,
				SymptyCnt:        countSympty,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
			})
			// 첨부파일
			reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForCartlPostSearch{
				ApndFileDvCd: v.ApndFileDvCd,
				FileUrl:      v.FileUrl,
			})
		} else {
			utility.PrintLog(bcncommon.SystemLogDebug, "reply.PostList len(reply.CartPostSrchRslt)", len(reply.PostList))
			utility.PrintLog(bcncommon.SystemLogDebug, "reply.PostList postNum", postNum)
			reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForCartlPostSearch{
				ApndFileDvCd: v.ApndFileDvCd,
				FileUrl:      v.FileUrl,
			})
		}
		if len(reply.PostList[postNum].PostFileList) == v.FileTotal {
			postNum++
		}
	}
	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartlPostSearch, 0)
	}

	return reply, true, "", ""
}

// CartlMainInfoInquiry
// @Summary : CART-03-001	카르텔  메인  정보  조회
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlMainInfoInquiryReq
// @Return bmlmafiacart.CartlMainInfoInquiryReply, bool, string, string
func CartlMainInfoInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlMainInfoInquiryReq) (bmlmafiacart.CartlMainInfoInquiryReply, bool, string, string) {

	var (
		reply        bmlmafiacart.CartlMainInfoInquiryReply
		mmbCartLists []bmlmafiacart.MmbCartForCartlMainInfoInquiry
		rcmdCarts    []bmlmafiacart.RcmdCartForCartlMainInfoInquiry
		err          error
	)

	// 추천 카르텔 목록. 카르텔상태 : 운영중
	err = db.Select(`cart.cart_no CartNo, cart_img.img_logic_path CartImgUrl, cart.cart_nm CartNm`).
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		Joins(`left join cart_img cart_img on cart.cart_reg_id = cart_img.cart_reg_id`).
		Joins(`inner join rcmd_cart on rcmd_cart.cart_reg_id = cart.cart_reg_id`).
		Find(&rcmdCarts).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select mmbNtryCart", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMainInfoInquiry > rcmdCarts %+v", rcmdCarts)

	reply.RcmdCartList = rcmdCarts
	if len(reply.RcmdCartList) < 1 || reply.RcmdCartList == nil {
		reply.RcmdCartList = make([]bmlmafiacart.RcmdCartForCartlMainInfoInquiry, 0)
	}

	// 회원카르텔목록 - 내가 가입한 카르텔. 카르텔상태 : 운영중, 회원상태 : 회원등록완료, 상태정지, 상태휴면
	err = db.Select(`cart.cart_no CartNo, cart_img.img_logic_path CartImgUrl, cart.cart_nm CartNm, mmb_ntry_cart.cart_ntry_st_cd CartNtryStCd
		, (SELECT com_cd_nm FROM com_cd_info WHERE com_cd = mmb_ntry_cart.cart_ntry_st_cd) CartNtryStNm`).
		Table(`(select * from mmb_ntry_cart where mmb_reg_id = ?) mmb_ntry_cart`, pMmbInfo.MmbRegId).
		Joins(`inner join (SELECT * FROM mmb_info WHERE mmb_reg_id = ? and (mmb_st_cd = ? or mmb_st_cd = ? or mmb_st_cd = ?) and mmb_no = ?) mmb_info
				ON mmb_info.mmb_reg_id = mmb_ntry_cart.mmb_reg_id`,
			pMmbInfo.MmbRegId, bcnmafiamem.Pinnumbersettupcompl, bcnmafiamem.Memberstatestop, bcnmafiamem.Memberstateinatvt, pRequest.MmbNo).
		Joins(`inner join (select * from cart where cart_st_cd = ?) cart ON mmb_ntry_cart.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartUsing).
		Joins(`left join cart_img cart_img on cart.cart_reg_id = cart_img.cart_reg_id`).
		Scan(&mmbCartLists).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select mmbNtryCart", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMainInfoInquiry > mmbCartLists %+v", mmbCartLists)

	reply.MmbCartList = mmbCartLists
	if len(reply.MmbCartList) < 1 || reply.MmbCartList == nil {
		reply.MmbCartList = make([]bmlmafiacart.MmbCartForCartlMainInfoInquiry, 0)
	}

	return reply, true, "", ""
}

// RecomCartlListInquiry
// @Summary : CART-03-002	추천  카르텔  목록  조회
// @Description : rcmd_cart 테이블 조회 - 관리자가 지정한 카르텔
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.RecomCartlListInquiryReq
// @Return bmlmafiacart.RecomCartlListInquiryReply, bool, string, string
func RecomCartlListInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.RecomCartlListInquiryReq) (bmlmafiacart.RecomCartlListInquiryReply, bool, string, string) {
	var (
		reply     bmlmafiacart.RecomCartlListInquiryReply
		rcmdCarts []bmlmafiacart.RcmdCartForRecomCartlListInquiry
		err       error
	)

	// 추천카르텔. 카르텔상태 : 운영중
	pageInfo := utility.Pagination{Offset: (pRequest.PageNo - 1) * pRequest.Pagerecnum, Page: pRequest.PageNo, PageSize: pRequest.Pagerecnum, Sort: "cart.cart_nm asc"}
	db.Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		Joins(`inner join rcmd_cart on rcmd_cart.cart_reg_id = cart.cart_reg_id`).
		Count(&pageInfo.TotalRows)
	err = db.Scopes(utility.Paginate(&pageInfo)).Select(`cart.cart_no CartNo, cart_img.img_logic_path CartImgUrl, cart.cart_nm CartNm
				, count(distinct (cart_post.cart_post_reg_id))     AllAtclCnt
				, count(distinct (cart_post_new.cart_post_reg_id)) NpotCnt
				, cart.ntry_apv_yn NtryApvYn`).
		Table(`(select * from cart where cart_st_cd = ?) cart`, bcnmafiacart.CartUsing).
		Joins(`inner join cart_img cart_img on cart.cart_reg_id = cart_img.cart_reg_id`).
		Joins(`inner join rcmd_cart on rcmd_cart.cart_reg_id = cart.cart_reg_id`).
		Joins(`left join cart_brd on cart_brd.cart_reg_id = cart.cart_reg_id`).
		Joins(`left join cart_post on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`).
		Joins(`left join (select * from cart_post where date_format(regdt, '%Y-%m-%d') = curdate()) cart_post_new
				on cart_post_new.cart_brd_reg_id = cart_brd.cart_brd_reg_id`).
		Group(`cart.cart_no, cart_img.img_logic_path, cart.cart_nm, cart.ntry_apv_yn`).
		Scan(&rcmdCarts).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select mmbNtryCart", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMainInfoInquiry > rcmdCarts %+v", rcmdCarts)

	reply.RcmdCartList = rcmdCarts
	if len(reply.RcmdCartList) < 1 || reply.RcmdCartList == nil {
		reply.RcmdCartList = make([]bmlmafiacart.RcmdCartForRecomCartlListInquiry, 0)
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "PostListInquiry > reply %+v", reply)

	if err = pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->ReadyForReturn", err.Error())
		return reply, false, "", err.Error()
	}

	reply.PageInfo.BefPage = pageInfo.PrevPage
	reply.PageInfo.NextPage = pageInfo.NextPage
	reply.PageInfo.Page = pageInfo.Page
	reply.PageInfo.TotPageCnt = pageInfo.TotalPages
	reply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return reply, true, "", ""
}

// CartlEntryRequest : CART-03-003	카르텔  가입  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlEntryRequestReq
// @Return bmlmafiacart.CartlEntryRequestReply, bool, string, string
func CartlEntryRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlEntryRequestReq) (bmlmafiacart.CartlEntryRequestReply, bool, string, string) {
	var (
		reply       bmlmafiacart.CartlEntryRequestReply
		cartNEnty   bmlmafiacart.CartNEnty
		mmbNtryCart dbmlmafiacart.MmbNtryCart
		cart        dbmlmafiacart.Cart

		tx       *gorm.DB
		crdValid *gorm.DB

		err, txErr error
		errCode    string
		srvrTime   time.Time
	)

	// 카르텔에 가입된 맴버정보 조회. (가입되지 않았을 경우 맴버만 조회됨. 카르텔 및 가입정보는 조회되지 않음)
	err = db.Select(`cart.cart_reg_id, cart.cart_no, cart.cart_nm, cart.cart_st_cd, cart.cart_credt, cart.cur_mmb_cnt, cart.cart_destn, cart.cncrn_sphr_cd
			, cart.cart_lvl_cd, cart.ntry_apv_yn, mmb_ntry_cart.mmb_reg_id, mmb_ntry_cart.cart_ntry_st_cd
			, mmb_ntry_cart.ntry_reqdt, mmb_ntry_cart.ntry_aprdt, mmb_ntry_cart.stop_strdt, mmb_ntry_cart.stop_enddt, mmb_ntry_cart.stop_reledt, mmb_ntry_cart.wtddt
			, mmb_ntry_cart.cart_acqs_scor, mmb_ntry_cart.noti_notc_yn, mmb_ntry_cart.coment_notc_yn, mmb_ntry_cart.cart_mmb_grd_cd
			, mmb_ntry_cart.undbos_appott_st_cd, mmb_ntry_cart.undbos_auth_regdt, mmb_ntry_cart.undbos_auth_dtdissl, mmb_ntry_cart.vist_tcnt`).
		Table("(select * from mmb_info where mmb_reg_id = ? or mmb_no = ?) mmb_info", pMmbInfo.MmbRegId, pRequest.MmbNo).
		Joins("left join mmb_ntry_cart on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id").
		Joins("left join (select * from cart where cart_no = ?) cart on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id", pRequest.CartNo).
		Limit(1).Find(&cartNEnty).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlEntryRequest getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlEntryRequest > cartNEnty %+v", cartNEnty)

	// 카르텔가입상태코드가 없다면 아직 카르텔에 가입하지 않은 것으로 간주
	if len(cartNEnty.CartNtryStCd) < 1 {

		// 카르텔 정보 조회
		err = db.Model(&cart).Where("cart_no = ?", pRequest.CartNo).Limit(1).Find(&cart).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest cart select", err.Error())
			return reply, false, "", err.Error()
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "CartlEntryRequest > cart %+v", cart)

		if len(cart.CartRegId) < 1 {
			err = errors.New("서버 오류. 카르텔 조회 실패")
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest cart select", err.Error())
			return reply, false, "", err.Error()
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)

		// 카르텔에 가입되어 있지 않을 때
		// 카르텔 회원 등록 및 상태를 요청으로 설정
		mmbNtryCart.MmbRegId = pMmbInfo.MmbRegId // 회원 등록 ID
		mmbNtryCart.CartRegId = cart.CartRegId   // 카르텔 등록 ID
		// 카르텔 설정에 cart.ntry_apv_yn(가입승인여부)가 y이면 가입상태는 자동으로 CartNtryStJoined(참여중)
		if strings.EqualFold(cart.NtryApvYn, bcnmafiacart.FlagY) {
			mmbNtryCart.CartNtryStCd = bcnmafiacart.CartNtryStJoined // 카르텔 가입 상태 코드 - 참여중
			mmbNtryCart.NtryAprdt = sql.NullTime{Time: srvrTime, Valid: true}
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : mmbNtryCart.NtryAprdt 승인일", mmbNtryCart.NtryAprdt)
		} else {
			mmbNtryCart.CartNtryStCd = bcnmafiacart.CartNtryStJoinReq // 카르텔 가입 상태 코드 - 가입신청
		}
		mmbNtryCart.NtryReqdt = srvrTime                                  // 가입 요청일
		mmbNtryCart.CartAcqsScor = 0                                      // 카르텔 취득점수 TODO 값의 기준은?
		mmbNtryCart.NotiNotcYn = bcnmafiacart.FlagY                       // 공지글 알림 여부 TODO 값의 기준은?
		mmbNtryCart.ComentNotcYn = bcnmafiacart.FlagY                     // 댓글 알림 여부 TODO 값의 기준은?
		mmbNtryCart.CartMmbGrdCd = mmbGrdCdToCartGrdCd[pMmbInfo.MmbGrdCd] // 카르텔 회원 등급 코드 - 회우언테이블의 회원등급으로 일치시킴. 가입 이후 카르텔관리자가 조정

		tx = db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
			}
		}()

		if err = tx.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
			return reply, false, "", err.Error()
		}

		crdValid = tx.Create(&mmbNtryCart)
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (회원의 카르텔가입정보 등록 실패)"))
			return reply, false, "", err.Error()
		}
		err = crdValid.Error
		crdValid = nil
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest mmbNtryCart Create", err.Error())
			return reply, false, "", err.Error()
		}

		// 등록 직후의 승인은 아직 안된 상태임
		reply.NtryApvYn = bcnmafiacart.FlagN

		// 자동가입으로 인한 참여중상태라면 승인됨으로 변경
		utility.SprintfLog(bcncommon.SystemLogDebug, "CartlEntryRequest > cartNEnty.NtryApvYn %+v", cart.NtryApvYn, bcnmafiacart.CartNtryStJoined, strings.EqualFold(cart.NtryApvYn, bcnmafiacart.FlagY))
		if strings.EqualFold(cart.NtryApvYn, bcnmafiacart.FlagY) {
			// 카르텔회원가입 테이블에 업데이트는 상단 insert시에 처리되었음
			reply.NtryApvYn = bcnmafiacart.FlagY
			// 자동 승인됨에 따라 카르텔에 회원수를 증가시킴
			crdValid = tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "cart_reg_id"}},
				DoUpdates: clause.Assignments(map[string]interface{}{"cur_mmb_cnt": cart.CurMmbCnt + 1}),
			}).Create(&cart)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (회원의 카르텔가입에 따른 회원수 업데이트 실패)"))
				return reply, false, "", err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest cart update", err.Error())
				return reply, false, "", err.Error()
			}
		}

		// 트랜잭션 COMMIT and 오류시 Rollback
		txErr = tx.Commit().Error
		if txErr != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlEntryRequest Commit", txErr.Error())
			tx.Rollback()
			return reply, false, "", txErr.Error()
		}
	} else {
		// 카르텔에 가입요청했꺼나 이미 회원일 때 가입상태에 따른 오류 반환
		if cartNEnty.CartNtryStCd == bcnmafiacart.CartNtryStJoined {
			err = errors.New("이미 활동중인 회원입니다.")
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest cartNEnty.CartNtryStCd", err.Error())
			return reply, false, errCode, err.Error()
		} else {
			errCode, err = getErrorMsgForCartNtrySt(cartNEnty.CartRegId, cartNEnty.CartNtryStCd, cartNEnty.NtryApvYn)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest cartNEnty.CartNtryStCd", err.Error())
				return reply, false, errCode, err.Error()
			}
		}
	}

	return reply, true, "", ""
}

// CartlInfoInquiry : CART-04-001	카르텔  정보  조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlInfoInquiryReq
// @Return bmlmafiacart.CartlInfoInquiryReply, bool, string, string
func CartlInfoInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlInfoInquiryReq) (bmlmafiacart.CartlInfoInquiryReply, bool, string, string) {
	var (
		reply         bmlmafiacart.CartlInfoInquiryReply
		cartNEnty     bmlmafiacart.CartNEnty
		cartInfo      bmlmafiacart.CartInfoForCartlInfoInquiry
		notiMttrList  []bmlmafiacart.NotiMttrForCartlInfoInquiry
		postNFileList []bmlmafiacart.PostNFilesForCartlInfoInquiry
		cartPost      dbmlmafiacart.CartPost
		err           error
		postNum       int64 // 게시글번호
		countComment  int64 // 댓글수
		countSympty   int64 // 공감수
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	// TODO 퀀한 체크 없이 권한에 따른 게시물을 조회해야 함. 각종 게시물 조회시 권한 테이블로 필터링

	// 카르텔 정보조회
	err = db.Raw(`select cart.cart_nm as CartNm
				   ,mmb_ntry_cart.cart_ntry_st_nm as CartNtryStNm
				   ,cart.cart_lvl_nm as CartLvlNm
				   ,(select count(mmb_ntry_cart1.mmb_reg_id) from (select * from cart where cart_no = ?) cart1
				   inner join mmb_ntry_cart mmb_ntry_cart1 on cart1.cart_reg_id = mmb_ntry_cart1.cart_reg_id) as CurMmbCnt
				   ,cart.cncrn_sphr_cd as CartCncrnSphrCd
			from
				(select cart_reg_id, cart_nm, cncrn_sphr_cd, cart_lvl_cd, (select com_cd_nm from com_cd_info where com_cd = cart_lvl_cd) cart_lvl_nm
				  from cart
				  where cart_no = ?) cart
		 	left join
				(select cart_reg_id, cart_ntry_st_cd, (select com_cd_nm from com_cd_info where com_cd = cart_ntry_st_cd) cart_ntry_st_nm
				 from (select cart_reg_id, mmb_reg_id, cart_ntry_st_cd from mmb_ntry_cart) mmb_ntry_cart
			left join (select mmb_reg_id from mmb_info where mmb_no = ?) mmb_info
					 on mmb_info.mmb_reg_id = mmb_ntry_cart.mmb_reg_id) mmb_ntry_cart
				on mmb_ntry_cart.cart_reg_id = cart.cart_reg_id`, pRequest.CartNo, pRequest.CartNo, pRequest.MmbNo).
		Scan(&cartInfo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry cartInfo", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlInfoInquiry > cartInfo %+v", cartInfo)

	reply.CartInfoForCartlInfoInquiry.CartNm = cartInfo.CartNm
	reply.CartInfoForCartlInfoInquiry.CartNtryStNm = cartInfo.CartNtryStNm
	reply.CartInfoForCartlInfoInquiry.CartLvlNm = cartInfo.CartLvlNm
	reply.CartInfoForCartlInfoInquiry.CurMmbCnt = cartInfo.CurMmbCnt
	reply.CartInfoForCartlInfoInquiry.CartCncrnSphrCd = cartInfo.CartCncrnSphrCd

	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlInfoInquiry > reply %+v", reply)

	// 공지사항 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	err = db.Raw(`select cart_post.bltn_no BltnNo, cart_post.title PostTitle, null NewPostYn, cart_post.regdt NotiMttrRegdt, 
				(select nft_crd_img.img_logic_path from (select mmb_reg_id from mmb_info where mmb_no = ?) mmb_info
			 	inner join (select nft_crd_reg_id, cur_ownr_mmb_reg_id from nft_crd) nft_crd
					on nft_crd.cur_ownr_mmb_reg_id = mmb_info.mmb_reg_id
			 	inner join (select nft_crd_reg_id, img_resol_cd, img_logic_path from nft_crd_img where img_resol_cd = ?) nft_crd_img
					on nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id) MmbImgUrl
			from (select * from cart_post where post_st_cd = ?) cart_post
		 	inner join (select * from cart_brd where brd_st_cd = ? and brd_typ_cd = ?) cart_brd on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id
			order by cart_post.regdt`, pRequest.MmbNo, bcnmafiacart.ImgSize2, bcnmafiacart.CartPosting, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeNoticemttrs).
		Scan(&notiMttrList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry notiMttrList", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlInfoInquiry > notiMttrList %+v", notiMttrList)

	for _, v := range notiMttrList {
		reply.NotiMttrList = append(reply.NotiMttrList, bmlmafiacart.NotiMttrForCartlInfoInquiry{
			MmbImgUrl:     v.MmbImgUrl,
			BltnNo:        v.BltnNo,
			PostTitle:     v.PostTitle,
			NewPostYn:     v.NewPostYn, // TODO 신규 공지사항의 기준은?
			NotiMttrRegdt: v.NotiMttrRegdt,
		})
	}

	if len(reply.NotiMttrList) < 1 || reply.NotiMttrList == nil {
		reply.NotiMttrList = make([]bmlmafiacart.NotiMttrForCartlInfoInquiry, 0)
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlInfoInquiry > reply %+v", reply)

	// 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	err = db.Raw(`select cart_post.bltn_no BltnNo, cart_post.ctt Ctt, cart_post.regdt Regdt
						, post_file.apnd_file_dv_cd ApndFileDvCd, post_file.file_logic_path FileUrl
						,count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) as FileTotal
						,row_number() over (partition by cart_post.cart_post_reg_id order by cart_post.regdt) as FileSeq
				from (select * from cart where cart_no = ?) cart
			 	inner join (select * from cart_brd where brd_st_cd = ? and brd_typ_cd != ?) cart_brd on cart_brd.cart_reg_id = cart.cart_reg_id
			 	inner join (select * from cart_post where post_st_cd = ?) cart_post on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id
				left join post_file on post_file.cart_post_reg_id = cart_post.cart_post_reg_id
				order by cart_post.regdt`, pRequest.CartNo, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartPosting).
		Scan(&postNFileList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry postList", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlInfoInquiry > postList %+v", postNFileList)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	for _, v := range postNFileList {
		if v.FileSeq == 1 {
			err = db.Model(&cartPost).
				Joins(`inner join post_coment on post_coment.cart_post_reg_id = cart_post.cart_post_reg_id`).
				Where(`cart_post.bltn_no = ?`, v.BltnNo).
				Count(&countComment).Error
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry countComment", err.Error())
				return reply, false, "", err.Error()
			}
			err = db.Model(&cartPost).
				Joins(`inner join mmb_post_sympty on mmb_post_sympty.cart_post_reg_id = cart_post.cart_post_reg_id`).
				Where(`cart_post.bltn_no = ?`, v.BltnNo).
				Count(&countSympty).Error
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry countSympty", err.Error())
				return reply, false, "", err.Error()
			}
			// 파일 순번이 1 일때만 게시물을 추가
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForCartlInfoInquiry{
				BltnNo:    v.BltnNo,
				Ctt:       v.Ctt,
				ComentCnt: countComment,
				SymptyCnt: countSympty,
				Regdt:     v.Regdt,
			})
			reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForCartlInfoInquiry{
				ApndFileDvCd: v.ApndFileDvCd,
				FileUrl:      v.FileUrl,
			})
		} else {
			utility.PrintLog(bcncommon.SystemLogDebug, "reply.PostList len", len(reply.PostList))
			reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForCartlInfoInquiry{
				ApndFileDvCd: v.ApndFileDvCd,
				FileUrl:      v.FileUrl,
			})
		}
		if len(reply.PostList[postNum].PostFileList) == v.FileTotal {
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartlInfoInquiry, 0)
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlInfoInquiry > reply %+v", reply)

	return reply, true, "", ""
}

// PostListInquiry : CART-04-002	게시물  목록  조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostListInquiryReq
// @Return bmlmafiacart.PostListInquiryReply, bool, string, string
func PostListInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostListInquiryReq) (bmlmafiacart.PostListInquiryReply, bool, string, string) {
	var (
		reply        bmlmafiacart.PostListInquiryReply
		cartNEnty    bmlmafiacart.CartNEnty
		postList     []bmlmafiacart.PostInfoForPostListInquiry
		postFileList []bmlmafiacart.PostFileForPostListInquiry
		cart         dbmlmafiacart.Cart
		cartPost     dbmlmafiacart.CartPost
		postFile     dbmlmafiacart.PostFile
		postFiles    []dbmlmafiacart.PostFile
		err          error
		countComment int64 // 댓글수
		countSympty  int64 // 공감수
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	// TODO 퀀한 체크 없이 권한에 따른 게시물을 조회해야 함. 각종 게시물 조회시 권한 테이블로 필터링

	pageInfo := utility.Pagination{Offset: (pRequest.PageNo - 1) * pRequest.Pagerecnum, Page: pRequest.PageNo, PageSize: pRequest.Pagerecnum, Sort: "cart_post.regdt desc"}
	db.Model(&cartPost).
		Joins(`inner join cart_brd on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`).
		Joins(`inner join cart on cart.cart_reg_id = cart_brd.cart_reg_id`).
		Where("cart.cart_no", pRequest.CartNo).
		Count(&pageInfo.TotalRows)
	err = db.Scopes(utility.Paginate(&pageInfo)).Select(`cart_post.cart_post_reg_id PostRegId, cart_post.bltn_no BltnNo, cart_post.ctt Ctt, cart_post.regdt Regdt`).
		Model(&cart).
		Where("cart.cart_no", pRequest.CartNo).
		Joins(`inner join cart_brd on cart_brd.cart_reg_id = cart.cart_reg_id`).
		Joins(`inner join cart_post on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`).
		Scan(&postList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostListInquiry postList", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostListInquiry > postList %+v", postList)

	for _, v := range postList {
		// 첨부파일 구조체 초기화 - 이전 루프에서의 잔존하는 값을 초기화함.
		postFile.InitPostFile()
		postFileList = nil
		// 첨부파일목록 조회
		err = db.Model(&postFiles).Where("cart_post_reg_id", v.PostRegId).Scan(&postFiles).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "PostListInquiry postFiles", err.Error())
			return reply, false, "", err.Error()
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "PostListInquiry > postFiles %+v", postFiles)
		// 첨부파일 목록
		for _, v1 := range postFiles {
			postFileList = append(postFileList, bmlmafiacart.PostFileForPostListInquiry{
				ApndFileDvCd: v1.ApndFileDvCd,
				FileUrl:      v1.FileLogicPath,
			})
		}
		err = db.Model(&cartPost).
			Joins(`inner join post_coment on post_coment.cart_post_reg_id = cart_post.cart_post_reg_id`).
			Where(`cart_post.bltn_no = ?`, v.BltnNo).
			Count(&countComment).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry countComment", err.Error())
			return reply, false, "", err.Error()
		}
		err = db.Model(&cartPost).
			Joins(`inner join mmb_post_sympty on mmb_post_sympty.cart_post_reg_id = cart_post.cart_post_reg_id`).
			Where(`cart_post.bltn_no = ?`, v.BltnNo).
			Count(&countSympty).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry countSympty", err.Error())
			return reply, false, "", err.Error()
		}
		reply.PostList = append(reply.PostList, bmlmafiacart.PostForPostListInquiry{
			BltnNo:       v.BltnNo,
			Ctt:          v.Ctt,
			SymptyCnt:    countComment,
			ComentCnt:    countSympty,
			Regdt:        v.Regdt,
			PostFileList: postFileList,
		})
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForPostListInquiry, 0)
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostListInquiry > reply %+v", reply)

	if err = pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->ReadyForReturn", err.Error())
		return reply, false, "", err.Error()
	}

	reply.PageInfo.BefPage = pageInfo.PrevPage
	reply.PageInfo.NextPage = pageInfo.NextPage
	reply.PageInfo.Page = pageInfo.Page
	reply.PageInfo.TotPageCnt = pageInfo.TotalPages
	reply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return reply, true, "", ""
}

// CartlMenuInquiry : CART-04-003	카르텔  메뉴  조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlMenuInquiryReq
// @Return bmlmafiacart.CartlMenuInquiryReply, bool, string, string
func CartlMenuInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlMenuInquiryReq) (bmlmafiacart.CartlMenuInquiryReply, bool, string, string) {
	var (
		reply     bmlmafiacart.CartlMenuInquiryReply
		cartNEnty bmlmafiacart.CartNEnty
		profile   bmlmafiacart.ProfileForCartlMenuInquiry
		brds      []bmlmafiacart.BrdForCartlMenuInquiry
		mmbInfo   dbmlmafiamem.MmbInfo
		cartBrd   dbmlmafiacart.CartBrd
		err       error
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	err = db.Model(&mmbInfo).
		Where("mmb_no", pRequest.MmbNo).
		Joins(`inner join (select cart_reg_id, mmb_reg_id, cart_mmb_grd_cd from mmb_ntry_cart) mmb_ntry_cart
    		on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`inner join nft_crd
    		on nft_crd.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id
    		and nft_crd.cur_ownr_mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`inner join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
    		on nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id`, bcnmafiacart.ImgSize2).
		Scan(&profile).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuInquiry profile", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMenuInquiry > profile %+v", profile)

	reply.ProfNftCrdImgUrl = profile.ProfNftCrdImgUrl
	reply.Nick = profile.Nick
	reply.CartMmbGrdNm = profile.CartMmbGrdNm

	// 카르텔의 게시판 목록
	err = db.Table(cartBrd.TableName()).
		Joins(`inner join (select * from cart where cart_no = ?) cart
			on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo). // 카르텔 번호
		Joins(`left join (select if(mmb_cart_brd_bkmk.cart_brd_reg_id is null, 'N', 'Y') BrdBkmkYn, cart_brd_reg_id from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    		on mmb_cart_brd_bkmk.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Scan(&brds).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuInquiry cartBrd", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMenuInquiry > brds %+v", brds)

	bkmk := bcnmafiacart.FlagN
	for _, v := range brds {
		if len(v.BrdBkmkYn) > 0 {
			bkmk = bcnmafiacart.FlagY
		} else {
			bkmk = bcnmafiacart.FlagN
		}
		reply.BrdList = append(reply.BrdList, bmlmafiacart.BrdForCartlMenuInquiry{
			BrdNo:     v.BrdNo,
			BrdNm:     v.BrdNm,
			BrdBkmkYn: bkmk,
		})
	}

	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.BrdForCartlMenuInquiry, 0)
	}

	return reply, true, "", ""
}

// CartlMenuBookmarkRegReleaseRequest : CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청
// @Summary :
// @Description :
// @Paramdb *gorm.DB, pRequest *bmlmafiacart.CartlMenuBookmarkRegReleaseRequestReq
// @Return bmlmafiacart.CartlMenuBookmarkRegReleaseRequestReply, bool, string, string
func CartlMenuBookmarkRegReleaseRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CartlMenuBookmarkRegReleaseRequestReq) (bmlmafiacart.CartlMenuBookmarkRegReleaseRequestReply, bool, string, string) {
	var (
		reply          bmlmafiacart.CartlMenuBookmarkRegReleaseRequestReply
		cartNBrdNEnty  bmlmafiacart.CartNBrdNEnty
		mmbCartBrdBkmk dbmlmafiacart.MmbCartBrdBkmk
		err            error
		errCode        string
		crdValid       *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMenuBookmarkRegReleaseRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 해당 게시판 즐겨찾기 조회
	err = db.Model(&mmbCartBrdBkmk).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) mmb_info
			on mmb_info.mmb_reg_id = mmb_cart_brd_bkmk.mmb_reg_id`, pRequest.MmbNo).
		Joins(`inner join mmb_ntry_cart on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`inner join (select * from cart where cart_no = ?) cart
    		on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
			on cart_brd.cart_reg_id = cart.cart_reg_id`, pRequest.BrdNo).
		Find(&mmbCartBrdBkmk).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuBookmarkRegReleaseRequest Find mmbCartBrdBkmk", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMenuBookmarkRegReleaseRequest > mmbCartBrdBkmk %+v", mmbCartBrdBkmk)

	// 이전에 즐겨찾기 등록이 되어 있지 않았다면,
	if strings.EqualFold(pRequest.BrdBkmkYn, bcnmafiacart.FlagY) {
		if len(mmbCartBrdBkmk.CartBrdRegId) < 1 {
			err = db.Select(`mmb_info.mmb_reg_id MmbRegId, cart_brd.cart_brd_reg_id CartBrdRegId, now() Regdt, mmb_info.mmb_reg_id Regr`).
				Table(`(select * from mmb_info where mmb_no = ?) mmb_info`, pRequest.MmbNo).
				Joins(`inner join mmb_ntry_cart on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`).
				Joins(`inner join (select * from cart where cart_no = ?) cart
              		on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, pRequest.CartNo).
				Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
              		on cart_brd.cart_reg_id = cart.cart_reg_id`, pRequest.BrdNo).
				Find(&mmbCartBrdBkmk).Error
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuBookmarkRegReleaseRequest Find mmbCartBrdBkmk", err.Error())
				return reply, false, "", err.Error()
			}
			utility.SprintfLog(bcncommon.SystemLogDebug, "CartlMenuBookmarkRegReleaseRequest > mmbCartBrdBkmk %+v", mmbCartBrdBkmk)
			crdValid = db.Create(&mmbCartBrdBkmk)
			if crdValid.RowsAffected < 1 {
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (회원의 카르텔 메뉴 즐겨찾기 등록 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuBookmarkRegReleaseRequest Create mmbCartBrdBkmk", err.Error())
				return reply, false, "", err.Error()
			}
		} else {
			crdValid = db.Limit(1).Find(&mmbCartBrdBkmk, &mmbCartBrdBkmk).Delete(&mmbCartBrdBkmk, &mmbCartBrdBkmk)
			if crdValid.RowsAffected < 1 {
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (회원의 카르텔 메뉴 즐겨찾기 삭제 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuBookmarkRegReleaseRequest Delete mmbCartBrdBkmk", err.Error())
				return reply, false, "", err.Error()
			}
		}
	} else {
		// 이전에 즐겨찾기 등록이 이미 되어 있었다면,
		err = errors.New("이미 즐겨찾기 등롣이 되어 있습니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuBookmarkRegReleaseRequest early favorite mmbCartBrdBkmk", err.Error())
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

// CartlInvitationMemberListInquiry : CART-05-001	카르텔  초대  회원  목록  조회
// @Summary :
// @Description : 가입대기 인원은 목록 조회되지 않음.
// @Paramdb *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlInvitationMemberListInquiryReq
// @Return bmlmafiacart.CartlInvitationMemberListInquiryReply, bool, string, string
func CartlInvitationMemberListInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CartlInvitationMemberListInquiryReq) (bmlmafiacart.CartlInvitationMemberListInquiryReply, bool, string, string) {
	var (
		err             error
		mmbList         []bmlmafiacart.MmbForCartlInvitationMemberListInquiry
		reply           bmlmafiacart.CartlInvitationMemberListInquiryReply
		cartNEnty       bmlmafiacart.CartNEnty
		mmbCartFrndIvtn dbmlmafiacart.MmbCartFrndIvtn
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	pageInfo := utility.Pagination{Offset: (pRequest.PageNo - 1) * pRequest.Pagerecnum, Page: pRequest.PageNo, PageSize: pRequest.Pagerecnum, Sort: "mmb_cart_frnd_ivtn.nrst_invdt desc"}
	db.Model(&mmbCartFrndIvtn).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) mmb_info
    		on mmb_info.mmb_reg_id = mmb_cart_frnd_ivtn.mmb_reg_id`, pRequest.MmbNo).
		Joins(`inner join mmb_ntry_cart
    		on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`inner join (select * from cart where cart_no = ?) cart
    		on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, pRequest.CartNo).
		Count(&pageInfo.TotalRows)

	err = db.Scopes(utility.Paginate(&pageInfo)).Select(`mmb_info.mmb_reg_id MmbNo, nft_crd_img.img_logic_path ProfNftCrdImgUrl, mmb_info.Nick Nick
     , if (now() >= date_add((select nrst_invdt from mmb_cart_frnd_ivtn where mmb_reg_id = ?), interval 7 day), 'Y', 'N') IvtnPosbYn`, pMmbInfo.MmbRegId). // 초대자의회원등록번호
		Model(&mmbCartFrndIvtn).
		Joins(`inner join (select * from mmb_info where mmb_no = ?) mmb_info
    		on mmb_info.mmb_reg_id = mmb_cart_frnd_ivtn.mmb_reg_id`, pRequest.MmbNo).
		Joins(`inner join mmb_ntry_cart
    		on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`inner join (select * from cart where cart_no = ?) cart
    		on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, pRequest.CartNo).
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nft_crd_img
			on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize2).
		Scan(&mmbList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationMemberListInquiry mmbList", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlInvitationMemberListInquiry > mmbList %+v", mmbList)

	if err = pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->ReadyForReturn", err.Error())
		return reply, false, "", err.Error()
	}

	reply.MmbList = mmbList
	if len(reply.MmbList) < 1 || reply.MmbList == nil {
		reply.MmbList = make([]bmlmafiacart.MmbForCartlInvitationMemberListInquiry, 0)
	}

	reply.PageInfo.BefPage = pageInfo.PrevPage
	reply.PageInfo.NextPage = pageInfo.NextPage
	reply.PageInfo.Page = pageInfo.Page
	reply.PageInfo.TotPageCnt = pageInfo.TotalPages
	reply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return reply, true, "", ""
}

// CartlInvitationRequest : CART-05-002	카르텔  초대  요청
// @Summary :
// @Description : 1주일에 한번만 가능. 가입대기인 회원은 초대 안됨. 초대 후 알림으로 메시지 전달됨.
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlInvitationRequestReq
// @Return bmlmafiacart.CartlInvitationRequestReply, bool, string, string
func CartlInvitationRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CartlInvitationRequestReq) (bmlmafiacart.CartlInvitationRequestReply, bool, string, string) {
	var (
		reply     bmlmafiacart.CartlInvitationRequestReply
		cartNEnty bmlmafiacart.CartNEnty
		mmbInfo   dbmlmafiamem.MmbInfo // 초대 대상회원정보
		frndIvtn  dbmlmafiacart.MmbCartFrndIvtn
		err       error
		srvrTime  time.Time
	)

	// 초대 대상 회원정보 조회
	err = db.Limit(1).Find(&mmbInfo, dbmlmafiamem.MmbInfo{MmbNo: pRequest.IvtnMmbNo}).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationRequest CheckSignUpProcessStep", err.Error())
		return reply, false, "", err.Error()
	}
	// 초대 대상 회원의 가입상태 확인
	err = CheckSignUpProcessStep(db, mmbInfo.MmbStCd, bcnmafiamem.Pinnumbersettupcompl, mmbInfo.Wtddt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationRequest CheckSignUpProcessStep", err.Error())
		return reply, false, "", err.Error()
	}

	// 초대 요청자가 7일 이내 누군갈 초대 했는지 여부 확인. mmb_cart_frnd_ivtn 회원카르텔친구초대 테이블에 내가 마지막으로 초대한 날짜로 확인
	err = db.Limit(1).Find(&frndIvtn, dbmlmafiacart.MmbCartFrndIvtn{MmbRegId: pMmbInfo.MmbRegId}).Order("nrst_invdt desc").Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationRequest invite frndIvtn", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlInvitationRequest invite > frndIvtn %+v", frndIvtn)
	if !isAfterDate(db, frndIvtn.NrstInvdt, 7) {
		err = errors.New("초대 후 7일이 경과되지 않아 더이상 초대할 수 없습니다. 마지막 초대일에서 7일이 경과한 후 이용 바랍니다. 마지막 초대일 :" + frndIvtn.NrstInvdt.String())
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationRequest invite frndIvtn", err.Error())
		return reply, false, "", err.Error()
	}

	// 초대된 회원의 카르텔 참여중 여부 및 정보 확인
	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)
	if err != nil {
		// 참여중이 아님. 곧 초대가 가능함.
		// 초대 목록에 초대대상회원이 존재하는지 확인
		err = db.Model(&frndIvtn).
			Joins(`inner join (select * from mmb_info where mmb_no = ?) mmb_info
				on mmb_info.mmb_reg_id = mmb_cart_frnd_ivtn.mmb_reg_id`, pRequest.IvtnMmbNo).
			Scan(&frndIvtn).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationRequest frndIvtn MmbNo", err.Error())
			return reply, false, "", err.Error()
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "CartlInvitationRequest > frndIvtn %+v", frndIvtn)
		if len(frndIvtn.MmbRegId) > 0 {
			utility.PrintLog(bcncommon.SystemLogDebug, "초대 대기중인 회원", err.Error())
			return reply, false, "", "이미 초대되어 승인대기 중인 회원입니다."
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)

		// 초대 등록
		err = db.Exec(`insert into mmb_cart_frnd_ivtn
			select (select mmb_reg_id from mmb_info where mmb_no = ?) as mmb_reg_id,
					(select cart_reg_id from cart where cart_no = ?) as cart_reg_id,
					? as nrst_invdt`, pRequest.MmbNo, pRequest.CartNo, srvrTime).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationRequest Exec", err.Error())
			return reply, false, "", err.Error()
		}
	} else {
		// 초대 대상 회원이 이미 기존 회원임
		return reply, false, "", "초대 대상 회원이 이미 기존 회원이므로 초대할 수 없습니다."
	}

	return reply, true, "", ""
}

// CartlBoardListInquiry : CART-10-001 게시판 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlBoardListInquiryReq
// @Return bmlmafiacart.CartlBoardListInquiryReply, bool, string, string
func CartlBoardListInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CartlBoardListInquiryReq) (bmlmafiacart.CartlBoardListInquiryReply, bool, string, string) {
	var (
		reply       bmlmafiacart.CartlBoardListInquiryReply
		cartNEnty   bmlmafiacart.CartNEnty
		cartBrdList []bmlmafiacart.CartBrdForCartlBoardListInquiry
		cartBrd     dbmlmafiacart.CartBrd
		err         error
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	pageInfo := utility.Pagination{Offset: (pRequest.PageNo - 1) * pRequest.Pagerecnum, Page: pRequest.PageNo, PageSize: pRequest.Pagerecnum, Sort: "cart_brd.brd_nm ASC"}
	db.Scopes(utility.Paginate(&pageInfo)).Model(&cartBrd).
		Joins(`inner join (select * from cart where cart_no = ?) cart
			on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Count(&pageInfo.TotalRows)

	err = db.Scopes(utility.Paginate(&pageInfo)).Model(&cartBrd).
		Joins(`inner join (select * from cart where cart_no = ?) cart
			on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Find(&cartBrdList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardListInquiry cartBrdList", err.Error())
		return reply, false, "", err.Error()
	}

	if err = pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->ReadyForReturn", err.Error())
		return reply, false, "", err.Error()
	}

	reply.BrdList = cartBrdList
	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.CartBrdForCartlBoardListInquiry, 0)
	}

	reply.PageInfo.BefPage = pageInfo.PrevPage
	reply.PageInfo.NextPage = pageInfo.NextPage
	reply.PageInfo.Page = pageInfo.Page
	reply.PageInfo.TotPageCnt = pageInfo.TotalPages
	reply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return reply, true, "", ""
}

// CartlBoardRegRequest : CART-10-002 게시판 등록 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlBoardRegRequestReq
// @Return bmlmafiacart.CartlBoardRegRequestReply, bool, string, string
func CartlBoardRegRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CartlBoardRegRequestReq) (bmlmafiacart.CartlBoardRegRequestReply, bool, string, string) {
	var (
		reply            bmlmafiacart.CartlBoardRegRequestReply
		cartNEnty        bmlmafiacart.CartNEnty
		cart             dbmlmafiacart.Cart
		cartBrd          dbmlmafiacart.CartBrd
		cartBrdAuth      dbmlmafiacart.CartBrdAuth
		cartBrdAuths     []dbmlmafiacart.CartBrdAuth
		cartBaseBrdAuths []dbmlmafiacart.CartBaseBrdAuthSettp
		cartBaseBrd      dbmlmafiacart.CartBaseBrd

		tx       *gorm.DB
		crdValid *gorm.DB

		errCode    string
		err, txErr error
		brdCount   int64
	)

	// 카르텔 관리자(보스, 언더보스) 여부 확인
	cartNEnty, err = getCartNEntryWithCheckAdm(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	// 카르텔 번호로 등록아이디 찾기
	cart.CartNo = pRequest.CartNo
	err = db.Limit(1).Find(&cart, &cart).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest cart", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest > cart %+v", cart)

	// 카르텔의 게시판 개수
	err = db.Model(&cart).Count(&brdCount).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest brdCount", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest > brdCount %+v", brdCount)

	// 게시판 및 권한 등록
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return reply, false, "", err.Error()
	}

	// 기본 게시판 설정 정보
	err = db.Model(&cartBaseBrd).Limit(1).Find(&cartBaseBrd).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest cartBaseBrd", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest > cartBaseBrd %+v", cartBaseBrd)

	// 게시판 정보
	cartBrd.CartBrdRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdCarBrd, bcnmafiacart.SuffixRegIdCarBrd) //카르텔게시판등록ID
	cartBrd.CartRegId = cart.CartRegId                                                                       //카르텔등록ID
	cartBrd.BrdTypCd = bcnmafiacart.CartBrdTypeNormal                                                        //게시판유형코드
	cartBrd.BrdNm = pRequest.BrdNm                                                                           //게시판명
	cartBrd.BrdNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)              //게시판번호
	cartBrd.BrdStCd = bcnmafiacart.CartBrdReg                                                                //게시판상태코드
	cartBrd.ApndImgFileCnt = cartBaseBrd.ApndImgFileCnt                                                      //첨부이미지파일수
	cartBrd.ApndVideoFileCnt = cartBaseBrd.ApndVideoFileCnt                                                  //첨부동영상파일수
	cartBrd.SrtSeq = brdCount + 1                                                                            //정렬순서 - 해당 카르텔 게시판의 수를 1만큼 증가시켜 등록함
	cartBrd.RlseYn = pRequest.BrdRlseYn                                                                      //공개여부

	// 카르텔 보드 생성
	crdValid = tx.Model(&cartBrd).Create(&cartBrd)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (회원의 카르텔 메뉴 즐겨찾기 등록 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest insert cart", err.Error())
		return reply, false, "", err.Error()
	}

	// 개별권한 > 전체권한 > 기본권한 의 우선순위로 적용 - 풀어서 말하자면 개별권한이 있다면 개별권한이 가장 우선순위가 되어 적용됨. 개별, 전체 권한이 없으면 기본권한설정이 적용됨
	// 요청에 개별 권한이 있다면
	if len(pRequest.BrdAuth) > 0 {
		for _, brdAuth := range pRequest.BrdAuth {
			cartBrdAuth.InitCartBrdAuth()
			cartBrdAuth.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
			cartBrdAuth.CartMmbGrdCd = brdAuth.CartMmbGrdCd
			cartBrdAuth.Reg = brdAuth.RegYn             //등록
			cartBrdAuth.Inq = brdAuth.InqYn             //조회
			cartBrdAuth.Chg = brdAuth.ChgYn             //수정
			cartBrdAuth.Del = brdAuth.DelYn             //삭제
			cartBrdAuth.Mvg = brdAuth.MvgYn             //이동
			cartBrdAuth.AdmnAuthYn = brdAuth.AdmnAuthYn //관리자권한여부

			cartBrdAuths = append(cartBrdAuths, cartBrdAuth)
		}
	} else {
		// 기본 게시판 권한 설정 정보
		err = db.Model(&cartBaseBrdAuths).Scan(&cartBaseBrdAuths).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest cartBaseBrdAuths", err.Error())
			return reply, false, "", err.Error()
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest > cartBaseBrdAuths %+v", cartBaseBrdAuths)
		utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest > len(cartBaseBrdAuths) %+v", len(cartBaseBrdAuths))

		for _, cartBaseBrdAuth := range cartBaseBrdAuths {
			cartBrdAuth.InitCartBrdAuth()
			cartBrdAuth.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
			// 기본 권한 설정 후 하단에서 개별등급권한 또는 전체권한으로 덮어씌움
			cartBrdAuth.CartMmbGrdCd = cartBaseBrdAuth.CartMmbGrdCd
			cartBrdAuth.Reg = cartBaseBrdAuth.Reg               //등록
			cartBrdAuth.Inq = cartBaseBrdAuth.Inq               //조회
			cartBrdAuth.Chg = cartBaseBrdAuth.Chg               //수정
			cartBrdAuth.Del = cartBaseBrdAuth.Del               //삭제
			cartBrdAuth.Mvg = cartBaseBrdAuth.Mvg               //이동
			cartBrdAuth.AdmnAuthYn = cartBaseBrdAuth.AdmnAuthYn //관리자권한여부

			// 전체권한 적용
			if strings.EqualFold(pRequest.AllWritYn, bcnmafiacart.FlagY) {
				cartBrdAuth.Inq = bcnmafiacart.FlagY
				if pRequest.AllWritYn == bcnmafiacart.FlagY {
					cartBrdAuth.Reg = bcnmafiacart.FlagY
					cartBrdAuth.Chg = bcnmafiacart.FlagY
					cartBrdAuth.Del = bcnmafiacart.FlagY
				}
			}

			cartBrdAuths = append(cartBrdAuths, cartBrdAuth)
		}
	}

	// 게시판 권한 한번에 생성
	crdValid = tx.Model(&cartBrdAuths).Create(&cartBrdAuths)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시판의 권한 정책 등록 실패)"))
		return reply, false, "", err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest insert cart", err.Error())
		return reply, false, "", err.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return reply, false, "", txErr.Error()
	}

	return reply, true, "", ""
}

// CartlBoardChangeRequest : CART-10-003 게시판 수정 오청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlBoardChangeRequestReq
// @Return bmlmafiacart.CartlBoardChangeRequestReply, bool, string, string
func CartlBoardChangeRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CartlBoardChangeRequestReq) (bmlmafiacart.CartlBoardChangeRequestReply, bool, string, string) {
	var (
		reply            bmlmafiacart.CartlBoardChangeRequestReply
		cartNBrdNEnty    bmlmafiacart.CartNBrdNEnty
		cartBrd          dbmlmafiacart.CartBrd
		cartBrdAuth      dbmlmafiacart.CartBrdAuth
		cartBaseBrdAuths []dbmlmafiacart.CartBaseBrdAuthSettp

		tx       *gorm.DB
		crdValid *gorm.DB

		err, txErr error
		errCode    string
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyAdm)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// TODO: 게시판의 상태에 따라서 수정하지 못할 수 있는지 확인 필요

	// 게시판 및 권한 등록
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return reply, false, "", err.Error()
	}

	// 게시판 정보
	cartBrd.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartBrd.CartRegId = cartNBrdNEnty.CartRegId
	cartBrd.BrdTypCd = cartNBrdNEnty.BrdTypCd
	cartBrd.BrdNo = cartNBrdNEnty.BrdNo
	cartBrd.BrdNm = pRequest.BrdNm //게시판명
	cartBrd.BrdStCd = cartNBrdNEnty.BrdStCd
	cartBrd.ApndImgFileCnt = cartNBrdNEnty.ApndImgFileCnt
	cartBrd.ApndVideoFileCnt = cartNBrdNEnty.ApndVideoFileCnt
	cartBrd.SrtSeq = cartNBrdNEnty.SrtSeq
	cartBrd.RlseYn = pRequest.BrdRlseYn //공개여부

	// 카르텔 보드 업데이트
	crdValid = tx.Updates(&cartBrd)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시판 수정 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest Updates cartBrd", err.Error())
		return reply, false, "", err.Error()
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest > Updates cartBrd %+v", cartBrd)

	// 개별권한 > 전체권한 > 기본권한 의 우선순위로 적용 - 풀어서 말하자면 개별권한이 있다면 개별권한이 가장 우선순위가 되어 적용됨. 개별, 전체 권한이 없으면 기본권한설정이 적용됨
	// 요청에 개별 권한이 있다면
	if len(pRequest.BrdAuth) > 0 {
		for _, brdAuth := range pRequest.BrdAuth {
			cartBrdAuth.InitCartBrdAuth()
			cartBrdAuth.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
			cartBrdAuth.CartMmbGrdCd = brdAuth.CartMmbGrdCd
			cartBrdAuth.Reg = brdAuth.RegYn             //등록
			cartBrdAuth.Inq = brdAuth.InqYn             //조회
			cartBrdAuth.Chg = brdAuth.ChgYn             //수정
			cartBrdAuth.Del = brdAuth.DelYn             //삭제
			cartBrdAuth.Mvg = brdAuth.MvgYn             //이동
			cartBrdAuth.AdmnAuthYn = brdAuth.AdmnAuthYn //관리자권한여부

			// 게시판 권한 한번에 생성
			crdValid = tx.Model(&cartBrdAuth).Updates(&cartBrdAuth)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시판 수정시 요청정보의 권한정책 업데이트 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest insert cart", err.Error())
				return reply, false, "", err.Error()
			}
		}
	} else {
		// 기본 게시판 권한 설정 정보
		err = db.Model(&cartBaseBrdAuths).Scan(&cartBaseBrdAuths).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest cartBaseBrdAuths", err.Error())
			return reply, false, "", err.Error()
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest > cartBaseBrdAuths %+v", cartBaseBrdAuths)
		utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest > len(cartBaseBrdAuths) %+v", len(cartBaseBrdAuths))

		for _, cartBaseBrdAuth := range cartBaseBrdAuths {
			cartBrdAuth.InitCartBrdAuth()
			cartBrdAuth.CartBrdRegId = cartBrd.CartBrdRegId //카르텔게시판등록ID
			// 기본 권한 설정 후 하단에서 개별등급권한 또는 전체권한으로 덮어씌움
			cartBrdAuth.CartMmbGrdCd = cartBaseBrdAuth.CartMmbGrdCd
			cartBrdAuth.Reg = cartBaseBrdAuth.Reg               //등록
			cartBrdAuth.Inq = cartBaseBrdAuth.Inq               //조회
			cartBrdAuth.Chg = cartBaseBrdAuth.Chg               //수정
			cartBrdAuth.Del = cartBaseBrdAuth.Del               //삭제
			cartBrdAuth.Mvg = cartBaseBrdAuth.Mvg               //이동
			cartBrdAuth.AdmnAuthYn = cartBaseBrdAuth.AdmnAuthYn //관리자권한여부

			// 전체권한 적용
			if strings.EqualFold(pRequest.AllWritYn, bcnmafiacart.FlagY) {
				cartBrdAuth.Inq = bcnmafiacart.FlagY
				if pRequest.AllWritYn == bcnmafiacart.FlagY {
					cartBrdAuth.Reg = bcnmafiacart.FlagY
					cartBrdAuth.Chg = bcnmafiacart.FlagY
					cartBrdAuth.Del = bcnmafiacart.FlagY
				}
			}

			// 게시판 권한 한번에 생성
			err = tx.Model(&cartBrdAuth).Updates(&cartBrdAuth).Error
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시판 수정시 기본 권한정책 수정 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest insert cart", err.Error())
				return reply, false, "", err.Error()
			}
		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return reply, false, "", txErr.Error()
	}

	return reply, true, "", ""
}

// CartlBoardDeleteRequest : CART-10-004 게시판 삭제 오청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlBoardDeleteRequestReq
// @Return bmlmafiacart.CartlBoardDeleteRequestReply, bool, string, string
func CartlBoardDeleteRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CartlBoardDeleteRequestReq) (bmlmafiacart.CartlBoardDeleteRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.CartlBoardDeleteRequestReply
		cartBrd       dbmlmafiacart.CartBrd
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		err           error
		errCode       string

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardDeleteRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 게시물 조회
	cartBrd.CartRegId = cartNBrdNEnty.CartRegId
	cartBrd.BrdNo = pRequest.BrdNo
	err = db.Limit(1).Find(&cartBrd, &cartBrd).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardDeleteRequest cartBrd", "select 실패")
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardDeleteRequest > Select cartBrd %+v", cartBrd)

	if len(cartBrd.CartRegId) < 1 {
		err = errors.New("존재하지 않는 게시판 입니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardDeleteRequest cartBrd.CartRegId", err.Error()+cartBrd.CartRegId)
		return reply, false, "", err.Error()
	}

	if !(cartNBrdNEnty.CartMmbGrdCd == bcnmafiacart.CartMmbLvBoss || cartNBrdNEnty.CartMmbGrdCd == bcnmafiacart.CartMmbLvUnder) {
		err = errors.New("요청자가 관리자인 경우만 삭제 가능합니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardDeleteRequest cartNBrdNEnty.CartMmbGrdCd", err.Error()+cartNBrdNEnty.CartMmbGrdCd)
		return reply, false, "", err.Error()
	}

	// 게시판 스키마에 삭제코드 적용
	cartBrd.BrdStCd = bcnmafiacart.CartBrdUnused
	crdValid = db.Updates(&cartBrd)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시판 삭제 상태코드 업데이트 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardDeleteRequest cartBrd", "update 실패")
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

// CartlBoardauthoritypolicyinquiry : CART-10-005	게시판  권한  정책  조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlBoardauthoritypolicyinquiryReq
// @Return bmlmafiacart.CartlBoardauthoritypolicyinquiryReply, bool, string, string
func CartlBoardauthoritypolicyinquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CartlBoardauthoritypolicyinquiryReq) (bmlmafiacart.CartlBoardauthoritypolicyinquiryReply, bool, string, string) {
	var (
		reply         bmlmafiacart.CartlBoardauthoritypolicyinquiryReply
		brdsAuth      []bmlmafiacart.BrdAuthForCartlBoardauthoritypolicyinquiry
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartBrdAuth   dbmlmafiacart.CartBrdAuth
		err           error
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq) // TODO Adm 이어야 함
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardauthoritypolicyinquiry > cartNBrdNEnty %+v", cartNBrdNEnty)

	cartBrdAuth.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	err = db.Select(`cart_brd_auth.cart_mmb_grd_cd CartMmbGrdCd, cart_brd_auth.reg RegYn, cart_brd_auth.inq InqYn
				, cart_brd_auth.chg ChgYn, cart_brd_auth.del DelYn, cart_brd_auth.mvg MvgYn, cart_brd_auth.admn_auth_yn AdmnAuthYn`).
		Model(&cartBrdAuth).
		Scan(&brdsAuth).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardauthoritypolicyinquiry cartBrdAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardauthoritypolicyinquiry > cartBrdAuth %+v", cartBrdAuth)

	reply.BrdAuth = brdsAuth
	if len(reply.BrdAuth) < 1 || reply.BrdAuth == nil {
		reply.BrdAuth = make([]bmlmafiacart.BrdAuthForCartlBoardauthoritypolicyinquiry, 0)
	}

	return reply, true, "", ""
}

// CommentListInquiry : CART-15-001	댓글  목록  조회
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CommentListInquiryReq
// @Return bmlmafiacart.CommentListInquiryReply, bool, string, string
func CommentListInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CommentListInquiryReq) (bmlmafiacart.CommentListInquiryReply, bool, string, string) {
	var (
		reply      bmlmafiacart.CommentListInquiryReply
		comments   []bmlmafiacart.ComentForCommentListInquiry
		postComent dbmlmafiacart.PostComent
		err        error
	)

	pageInfo := utility.Pagination{Offset: (pRequest.PageNo - 1) * pRequest.Pagerecnum, Page: pRequest.PageNo, PageSize: pRequest.Pagerecnum, Sort: "cart_post.regdt desc"}
	db.Select(`post_coment.coment_no ComentNo, mmb_info.mmb_no ComentMmbNo, nft_crd_img.img_logic_path ComentMmbProfNftCrdImgUrl
			, post_coment.coment_lvl ComentLvl, post_coment.coment Coment, post_coment.regdt Regdt`).
		Model(&postComent).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 			on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
		Joins(`inner join cart_brd
    		on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`).
		Joins(`inner join (select * from cart where cart_no = ?) cart
			on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Count(&pageInfo.TotalRows)
	err = db.Scopes(utility.Paginate(&pageInfo)).Select(`post_coment.coment_no ComentNo, mmb_info.mmb_no ComentMmbNo, nft_crd_img.img_logic_path ComentMmbProfNftCrdImgUrl
			, post_coment.coment_lvl ComentLvl, post_coment.coment Coment, post_coment.regdt Regdt`).
		Model(&postComent).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 			on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
		Joins(`inner join cart_brd
    		on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`).
		Joins(`inner join (select * from cart where cart_no = ?) cart
			on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_ntry_cart on cart_brd.cart_reg_id = mmb_ntry_cart.cart_reg_id`).
		Joins(`inner join mmb_info on mmb_info.mmb_reg_id = mmb_ntry_cart.mmb_reg_id`).
		Joins(`inner join nft_crd_img on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Scan(&comments).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentListInquiry postComent", err.Error())
		return reply, false, "", err.Error()
	}

	reply.ComentList = comments
	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForCommentListInquiry, 0)
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "PostListInquiry > reply %+v", reply)

	if err = pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->ReadyForReturn", err.Error())
		return reply, false, "", err.Error()
	}

	reply.PageInfo.BefPage = pageInfo.PrevPage
	reply.PageInfo.NextPage = pageInfo.NextPage
	reply.PageInfo.Page = pageInfo.Page
	reply.PageInfo.TotPageCnt = pageInfo.TotalPages
	reply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return reply, true, "", ""
}

// CommentRegRequest : CART-15-002	댓글  등록  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CommentRegRequestReq
// @Return bmlmafiacart.CommentRegRequestReply, bool, string, string
func CommentRegRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CommentRegRequestReq) (bmlmafiacart.CommentRegRequestReply, bool, string, string) {
	var (
		reply      bmlmafiacart.CommentRegRequestReply
		comment    dbmlmafiacart.PostComent
		post       dbmlmafiacart.CartPost
		srvrTime   time.Time
		err, txErr error
		errCode    string

		crdValid *gorm.DB
		tx       *gorm.DB
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// TODO 나의 게시글에 차단된 회원이 댓글을 달려고 한다? 가능? 불가능?
	post.BltnNo = pRequest.BltnNo
	err = db.Limit(1).Find(&post, &post).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}
	if len(post.CartPostRegId) < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("존재하지 않는 게시물 입니다. 게시물 번호를 다시 확인 바랍니다."))
		return reply, false, errCode, err.Error()
	}
	// 상위댓글번호로 상위댓글등록아이디 조회
	comment.ComentNo = pRequest.UprComentNo
	err = db.Limit(1).Find(&comment, &comment).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}
	if len(comment.ComentRegId) < 1 {
		err = errors.New("존재하지 않는 상위 댓글입니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}

	// 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return reply, false, "", err.Error()
	}

	// insert할 댓글 초기화
	comment.InitPostComment()
	comment.CartPostRegId = post.CartPostRegId
	comment.Coment = pRequest.Coment
	comment.ComentImgUrl = pRequest.ComentImgUrl
	comment.ComentNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
	comment.ComentRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdComment, bcnmafiacart.SuffixRegIdComment)
	comment.MmbRegId = pMmbInfo.MmbRegId
	comment.DelYn = bcnmafiacart.FlagN
	comment.PrtsComentRegId = pRequest.UprComentNo
	comment.Regdt = srvrTime
	crdValid = tx.Create(&comment)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (댓글 등록 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}

	// cart_post에 댓글 수 증가
	post.ComentTotCnt = post.ComentTotCnt + 1
	crdValid = tx.Updates(&post)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (댓글 등록시 게시물의 총댓글 수 증가 업데이트 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest ComentTotCnt update", err.Error())
		return reply, false, "", err.Error()
	}

	// 트랜잭션 종료
	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return reply, false, "", txErr.Error()
	}

	reply.ComentNo = comment.ComentNo
	return reply, true, "", ""
}

// CommentChangeRequest : CART-15-003	댓글  수정  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CommentChangeRequestReq
// @Return bmlmafiacart.CommentChangeRequestReply, bool, string, string
func CommentChangeRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CommentChangeRequestReq) (bmlmafiacart.CommentChangeRequestReply, bool, string, string) {
	var (
		reply           bmlmafiacart.CommentChangeRequestReply
		comment         dbmlmafiacart.PostComent
		post            dbmlmafiacart.CartPost
		srvrTime        time.Time
		err             error
		errCode         string
		prtsComentRegId string

		crdValid *gorm.DB
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	post.BltnNo = pRequest.BltnNo
	err = db.Limit(1).Find(&post, &post).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}

	// update할 댓글 초기화
	comment.InitPostComment()

	comment.CartPostRegId = post.CartPostRegId
	comment.Coment = pRequest.Coment
	comment.ComentImgUrl = pRequest.ComentImgUrl
	comment.ComentNo = pRequest.ComentNo
	comment.MmbRegId = pMmbInfo.MmbRegId
	comment.PrtsComentRegId = prtsComentRegId
	comment.Regdt = srvrTime
	crdValid = db.Updates(&comment)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (댓글 수정 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

// CommentDeleteRequest : CART-15-004	댓글  삭제  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CommentDeleteRequestReq
// @Return bmlmafiacart.CommentDeleteRequestReply, bool, string, string
func CommentDeleteRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CommentDeleteRequestReq) (bmlmafiacart.CommentDeleteRequestReply, bool, string, string) {
	var (
		reply       bmlmafiacart.CommentDeleteRequestReply
		commentInfo bmlmafiacart.CommentInfoForCommentDeleteRequestReq
		postComment dbmlmafiacart.PostComent
		post        dbmlmafiacart.CartPost
		srvrTime    time.Time
		err, txErr  error
		errCode     string

		tx       *gorm.DB
		crdValid *gorm.DB
	)

	// 댓글 조회
	err = db.Select(`pc.coment_reg_id, pc.coment_no, pc.prts_coment_reg_id, pc.cart_post_reg_id, pc.coment_lvl, pc.mmb_reg_id
					, pc.coment, pc.del_yn, pc.regdt, pc.moddt, pc.coment_img_url, mnc.cart_mmb_grd_cd`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb on c.cart_reg_id = cb.cart_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cp on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, pRequest.BltnNo).
		Joins(`inner join (select * from post_coment where coment_no = ?) pc on pc.cart_post_reg_id = cp.cart_post_reg_id`, pRequest.ComentNo).
		Joins(`left join (select * from mmb_ntry_cart where mmb_reg_id = ?) mnc on mnc.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId). // 요청자의 회원등록아이디 - 관리자 권한 확인용
		Scan(&commentInfo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentDeleteRequest commentInfo", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CommentDeleteRequest > Select commentInfo %+v", commentInfo)

	if len(commentInfo.ComentRegId) < 1 {
		err = errors.New("존재하지 않는 댓글입니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "PostDeleteRequest commentInfo.ComentRegId", err.Error()+commentInfo.ComentRegId)
		return reply, false, "", err.Error()
	}

	if strings.EqualFold(commentInfo.DelYn, bcnmafiacart.FlagY) {
		err = errors.New("이미 삭제된 댓글입니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "PostDeleteRequest commentInfo.ComentRegId", err.Error()+commentInfo.ComentRegId)
		return reply, false, "", err.Error()
	}

	// 요청자 본인의 댓글이 아니거나 요청자의 카르텔 등급이 보스, 언더보스가 아니면 삭제 불가
	if !(commentInfo.MmbRegId == pMmbInfo.MmbRegId) ||
		!((commentInfo.ReqrCartMmbGrdCd == bcnmafiacart.CartMmbLvBoss) || (commentInfo.ReqrCartMmbGrdCd == bcnmafiacart.CartMmbLvUnder)) {
		err = errors.New("댓글 등록자와 삭제요청자가 동일한 회원이 아닙니다. 본인의 댓글 또는 요청자가 관리자인 경우만 삭제 가능합니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "PostDeleteRequest commentInfo.ComentRegId", err.Error()+commentInfo.ComentRegId)
		return reply, false, "", err.Error()
	}

	// 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 댓글 삭제
	postComment.ComentRegId = commentInfo.ComentRegId
	postComment.ComentNo = commentInfo.ComentNo
	postComment.PrtsComentRegId = commentInfo.PrtsComentRegId
	postComment.CartPostRegId = commentInfo.CartPostRegId
	postComment.ComentLvl = commentInfo.ComentLvl
	postComment.MmbRegId = commentInfo.MmbRegId
	postComment.Coment = commentInfo.Coment
	postComment.DelYn = bcnmafiacart.FlagY
	postComment.Regdt = commentInfo.Regdt
	postComment.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	postComment.ComentImgUrl = commentInfo.ComentImgUrl

	crdValid = tx.Updates(&postComment)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (댓글 삭제 상태코드 업데이트 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PostDeleteRequest postComment delete Failed!!!! postComment.ComentRegId", postComment.ComentRegId)
		return reply, false, "", err.Error()
	}

	// 게시물 조회
	post.CartPostRegId = commentInfo.CartPostRegId
	post.BltnNo = pRequest.BltnNo
	err = tx.Limit(1).Find(&post, &post).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}
	if len(post.CartPostRegId) < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("존재하지 않는 게시물 입니다. 게시물 번호를 다시 확인 바랍니다."))
		return reply, false, errCode, err.Error()
	}

	// cart_post에 댓글 수 증가
	post.CartPostRegId = commentInfo.CartPostRegId
	post.ComentTotCnt = post.ComentTotCnt - 1
	crdValid = tx.Updates(&post)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (댓글 등록시 게시물의 총댓글 수 증가 업데이트 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest ComentTotCnt update", err.Error())
		return reply, false, "", err.Error()
	}

	// 트랜잭션 종료
	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return reply, false, "", txErr.Error()
	}

	return reply, true, "", ""
}

// CommentDeclarationRequest : CART-15-005	댓글  신고  요청
// @Summary :
// @Description : 댓글 관련 API는 권한 확인하지 않음. 이미 게시물을 조회할 때 권한 체크가 되었기 때문. 게시물 조회 가능한 사용자는 댓글을 아무나 달 수 있음
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CommentDeclarationRequestReq
// @Return bmlmafiacart.CommentDeclarationRequestReply, bool, string, string
func CommentDeclarationRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.CommentDeclarationRequestReq) (bmlmafiacart.CommentDeclarationRequestReply, bool, string, string) {
	var (
		reply      bmlmafiacart.CommentDeclarationRequestReply
		commentDcl dbmlmafiacart.MmbPostComentDcl
		comment    dbmlmafiacart.PostComent
		srvrTime   time.Time
		err        error
		errCode    string

		crdValid *gorm.DB
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 댓글번호로 댓글등록아이디 가져오기
	comment.ComentNo = pRequest.ComentNo
	err = db.Limit(1).Find(&comment, &comment).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentDeclarationRequest Find", err.Error())
		return reply, false, "", err.Error()
	}
	if len(comment.ComentRegId) < 1 {
		err = errors.New("해당 댓글이 존재하지 않습니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentDeclarationRequest insert", err.Error())
		return reply, false, "", err.Error()
	}

	// 회원 게시물 댓글 신고 schema
	commentDcl.ComentRegId = comment.ComentRegId
	commentDcl.MmbRegId = pMmbInfo.MmbRegId
	commentDcl.ComentDclRsnCd = pRequest.ComentDclRsnCd
	commentDcl.Rptdt = srvrTime
	//err = db.Create(&commentDcl).Error
	// 댓글신고사유코드를 변경하여 신고할 경우를 대응하기 위한 upsert
	crdValid = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "coment_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"coment_dcl_rsn_cd"}),
	}).Create(&commentDcl)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (댓글신고 업데이트 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

// SympatyRegChangeRequest : CART-16-001	공감  등록/수정  요청
// @Summary :
// @Description : 댓글과 마찬가지로 권한체크하지 않음
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SympatyRegChangeRequestReq
// @Return bmlmafiacart.SympatyRegChangeRequestReply, bool, string, string
func SympatyRegChangeRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.SympatyRegChangeRequestReq) (bmlmafiacart.SympatyRegChangeRequestReply, bool, string, string) {
	var (
		reply    bmlmafiacart.SympatyRegChangeRequestReply
		post     dbmlmafiacart.CartPost
		sympty   dbmlmafiacart.MmbPostSympty
		srvrTime time.Time
		err      error
		errCode  string

		crdValid *gorm.DB
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시물번호로 게시물등록아이디 조회
	post.BltnNo = pRequest.BltnNo
	err = db.Limit(1).Find(&post, &post).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}

	// 등록할 테이블 스키마 데이터
	sympty.CartPostRegId = post.CartPostRegId
	sympty.MmbRegId = pMmbInfo.MmbRegId
	sympty.SymptyIconCd = pRequest.SymptyIconCd
	sympty.Regdt = srvrTime
	sympty.Regr = pMmbInfo.MmbRegId
	// upsert 공감아이콘
	crdValid = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "cart_post_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"sympty_icon_cd"}),
	}).Create(&sympty)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공감 등록 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

// SympatyListInquiry : CART-16-002	공감  목록  조회
// @Summary :
// @Description : 댓글과 마찬가지로 권한체크하지 않음
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SympatyListInquiryReq
// @Return bmlmafiacart.SympatyListInquiryReply, bool, string, string
func SympatyListInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.SympatyListInquiryReq) (bmlmafiacart.SympatyListInquiryReply, bool, string, string) {
	var (
		reply      bmlmafiacart.SympatyListInquiryReply
		symptyList []bmlmafiacart.SymptyForSympatyListInquiry
		err        error
	)

	err = db.Select(`mmb_info.mmb_no MmbNo, nft_crd_img.img_logic_path MmbProfNftCrdImgUrl, mmb_info.nick Nick, mmb_post_sympty.sympty_icon_cd SymptyIconCd`).
		Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		Joins(`inner join mmb_info on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`inner join nft_crd_img on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Joins(`inner join mmb_post_sympty on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Scan(&symptyList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "SympatyListInquiry Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "SympatyListInquiry > Select symptyList %+v", symptyList)

	reply.SymptyList = symptyList
	if len(reply.SymptyList) < 1 || reply.SymptyList == nil {
		reply.SymptyList = make([]bmlmafiacart.SymptyForSympatyListInquiry, 0)
	}

	return reply, true, "", ""
}

// RegExclusiveUseBoardListInquiry : CART-17-001	등록용  게시판  목록  조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.RegExclusiveUseBoardListInquiryReq
// @Return bmlmafiacart.RegExclusiveUseBoardListInquiryReply, bool, string, string
func RegExclusiveUseBoardListInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.RegExclusiveUseBoardListInquiryReq) (bmlmafiacart.RegExclusiveUseBoardListInquiryReply, bool, string, string) {
	var (
		reply     bmlmafiacart.RegExclusiveUseBoardListInquiryReply
		cartNEnty bmlmafiacart.CartNEnty
		brds      []bmlmafiacart.BrdForRegExclusiveUseBoardListInquiry
		err       error
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	// 게시판 상태코드가 '등록'인 게시판 목록을 조회
	err = db.Select(`cart_brd.brd_no BrdNo, cart_brd.brd_nm BrdNm`).
		Table(`(select * from cart_brd where brd_st_cd = ?) cart_brd`, bcnmafiacart.CartBrdReg).
		Joins(`inner join (select * from cart where cart_no = ?) cart
				on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Scan(&brds).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "RegExclusiveUseBoardListInquiry Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "RegExclusiveUseBoardListInquiry > Select brds %+v", brds)

	reply.BrdList = brds
	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.BrdForRegExclusiveUseBoardListInquiry, 0)
	}

	return reply, true, "", ""
}

// PostInfoInquiry : CART-17-002	게시물  정보  조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostInfoInquiryReq
// @Return bmlmafiacart.PostInfoInquiryReply, bool, string, string
func PostInfoInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostInfoInquiryReq) (bmlmafiacart.PostInfoInquiryReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostInfoInquiryReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		post          bmlmafiacart.PostInfoForPostInfoInquiry
		votsNItems    []bmlmafiacart.VotNItemForPostInfoInquiry
		symptyList    []bmlmafiacart.SymptyForPostInfoInquiry
		comments      []bmlmafiacart.ComentForPostInfoInquiry
		postFiles     []bmlmafiacart.PostFileForPostInfoInquiry
		postFile      dbmlmafiacart.PostFile
		err           error
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	err = db.Select(`cart_post.cart_post_reg_id, cart_post.bltn_no BltnNo, cart_post.ctt PostCtt, mmb_info.mmb_no PostMmbNo, nft_crd_img.img_logic_path PostMmbProfNftCrdImgUrl
				, mmb_info.nick PostMmbNick, cart_post.regdt PostRegdt, cart_post.file_apnd_yn FileApndYn, cart_post.vot_yn VotYn, cart_post.file_tot_cnt FileTotCnt
				, cart_post.coment_tot_cnt ComentTotCnt, cart_post.coment_wrtg_yn ComentWrtgYn, count(distinct mmb_post_vot_log.post_vot_reg_id) VotPtcnPpleCnt`).
		Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) cart on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_info on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join nft_crd_img on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Joins(`left join post_vot on post_vot.cart_post_reg_id = cart_post.cart_post_reg_id`).
		Joins(`left join mmb_post_vot_log on mmb_post_vot_log.post_vot_reg_id = post_vot.post_vot_reg_id`).
		Group(`mmb_post_vot_log.post_vot_reg_id, cart_post.coment_wrtg_yn, cart_post.coment_tot_cnt, cart_post.file_tot_cnt, cart_post.vot_yn
				, cart_post.file_apnd_yn, cart_post.regdt, mmb_info.nick, nft_crd_img.img_logic_path, mmb_info.mmb_no, cart_post.ctt, cart_post.bltn_no, cart_post.cart_post_reg_id`).
		Find(&post).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostInfoInquiry Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostInfoInquiry > Select post %+v", post)

	reply.BltnNo = post.BltnNo                                   //게시번호
	reply.PostCtt = post.PostCtt                                 //게시물내용
	reply.PostMmbNo = post.PostMmbNo                             //게시물회원번호
	reply.PostMmbProfNftCrdImgUrl = post.PostMmbProfNftCrdImgUrl //게시물회원프로필NFT카드이미지URL
	reply.PostMmbNick = post.PostMmbNick                         //게시물회원닉네임
	reply.PostRegdt = post.PostRegdt                             //게시물등록일
	reply.FileApndYn = post.FileApndYn                           //파일첨부여부
	reply.VotYn = post.VotYn                                     //투표여부
	reply.FileTotCnt = post.FileTotCnt                           //파일총수
	reply.ComentTotCnt = post.ComentTotCnt                       //댓글총수
	reply.ComentWrtgYn = post.ComentWrtgYn                       //댓글작성여부
	reply.VotPtcnPpleCnt = post.VotPtcnPpleCnt                   //투표참여인원수

	// 게시물 첨부파일목록
	postFile.CartPostRegId = post.CartPostRegId
	err = db.Select(`post_file.apnd_file_dv_cd PostApndFileDvCd, post_file.file_logic_path PostFileUrl, post_file.file_nm PostFileNm`).
		Model(&postFile).
		Scan(&postFiles).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostInfoInquiry postFiles Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostInfoInquiry > Select postFiles %+v", postFiles)

	reply.PostFileList = postFiles
	if len(reply.PostFileList) < 1 || reply.PostFileList == nil {
		reply.PostFileList = make([]bmlmafiacart.PostFileForPostInfoInquiry, 0)
	}

	// 투표정보와 항목목록 조회
	err = db.Select(`post_vot.post_vot_no PostVotNo, post_vot.vot_title VotTitle, post_vot.vot_strdt VotStrDtm, post_vot.vot_enddt VotEndDtm
				, post_vot.vot_typ_cd VotTypCd, post_vot_item.vot_item_no VotItemNo, post_vot_item.item_nm VotItemNm, post_vot_item.vot_cnt VotCnt
				, post_vot_item_file.file_logic_path VotImgUrl`).
		Table(`(select * from post_vot where cart_post_reg_id = ?) post_vot`, post.CartPostRegId).
		Joins(`inner join post_vot_item on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id`).
		Joins(`inner join post_vot_item_file on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`).
		Scan(&votsNItems).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostInfoInquiry votsNItems Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostInfoInquiry > Select votsNItems %+v", votsNItems)

	for i, v := range votsNItems {
		if i == 0 {
			reply.VotInfo.PostVotNo = v.PostVotNo
			reply.VotInfo.VotTitle = v.VotTitle
			reply.VotInfo.VotStrDtm = v.VotStrDtm
			reply.VotInfo.VotEndDtm = v.VotEndDtm
			reply.VotInfo.VotTypCd = v.VotTypCd
		}
		reply.VotList = append(reply.VotList, bmlmafiacart.VotItemForPostInfoInquiry{
			VotItemNo: v.VotItemNo,
			VotItemNm: v.VotItemNo,
			VotCnt:    v.VotCnt,
			VotImgUrl: v.VotImgUrl,
		})
	}
	if len(reply.VotList) < 1 || reply.VotList == nil {
		reply.VotList = make([]bmlmafiacart.VotItemForPostInfoInquiry, 0)
	}

	// 공감목록 조회
	err = db.Select(`mmb_info.mmb_no SymptyMmbNo, nft_crd_img.img_logic_path SymptyMmbProfNftCrdImgUrl, mmb_post_sympty.sympty_icon_cd SymptyIconCd`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, post.CartPostRegId). // 게시물등록아이디
		Joins(`inner join mmb_info on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join nft_crd_img on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Scan(&symptyList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostInfoInquiry symptyList Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostInfoInquiry > Select symptyList %+v", symptyList)

	reply.SymptyList = symptyList
	if len(reply.SymptyList) < 1 || reply.SymptyList == nil {
		reply.SymptyList = make([]bmlmafiacart.SymptyForPostInfoInquiry, 0)
	}

	// 댓글목록 조회
	err = db.Select(`post_coment.coment_no ComentNo, mmb_info.mmb_no ComentMmbNo, nft_crd_img.img_logic_path ComentMmbProfNftCrdImgUrl
     			, post_coment.coment_lvl ComentLvl, post_coment.coment Coment, post_coment.coment_img_url ComentImgUrl`).
		Table(`(select * from post_coment where cart_post_reg_id = ?) post_coment`, post.CartPostRegId). // 게시물등록아이디
		Joins(`inner join mmb_info on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
		Joins(`left join nft_crd_img on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Scan(&comments).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostInfoInquiry comments Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostInfoInquiry > Select comments %+v", comments)

	reply.ComentList = comments
	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForPostInfoInquiry, 0)
	}

	return reply, true, "", ""
}

// PostRegRequest : CART-17-003	게시물  등록  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, mmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostRegRequestReq
// @Return bmlmafiacart.PostRegRequestReply, bool, string, string
func PostRegRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.PostRegRequestReq) (bmlmafiacart.PostRegRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostRegRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr error
		errCode    string
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	//-- 게시물 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
	cartPost.Title = ""
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.

	crdValid = tx.Model(&cartPost).Create(&cartPost)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 등록 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest cartPost create", "게시물 생성 실패")
		return reply, false, "", err.Error()
	}
	if len(cartPost.CartPostRegId) < 1 {
		err = errors.New("서버오류. 게시물 등록에 실패했습니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest insert", err.Error())
		return reply, false, "", err.Error()
	}

	//-- 첨부파일 여부에 따른 첨부파일 등록
	if strings.EqualFold(pRequest.FileApndYn, bcnmafiacart.FlagY) {
		var postFile dbmlmafiacart.PostFile
		for i, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			postFile.FilePhycPath = ""
			postFile.FileLogicPath = v.PostFileUrl
			postFile.FileNm = ""
			postFile.FileSz = ""
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			// 게시물 첨부파일 등록
			crdValid = tx.Model(&postFile).Create(&postFile)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 등록시 첨부파일 등록 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postFile create", "파일리스트 등록 실패 v.FileUrl : ", v.PostFileUrl)
				return reply, false, "", err.Error()
			}
		}
	}

	//-- 투표여부에 따른 투표정보 등록
	if strings.EqualFold(pRequest.VotYn, bcnmafiacart.FlagY) {
		var (
			startDt, endDt  time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)
		// 투표시작시간
		startDt, err = time.Parse(bcnmafiacart.DateLayout, pRequest.VotInfo.VotStrdt)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest vot startDt", "투표시작시간 오류 : ", startDt)
			return reply, false, "", err.Error()
		}
		// 투표종료시간
		endDt, err = time.Parse(bcnmafiacart.DateLayout, pRequest.VotInfo.VotStrdt)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest vot endDt", "투표종료시간 오류 : ", endDt)
			return reply, false, "", err.Error()
		}

		// 투표정보
		postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
		postVot.CartPostRegId = cartPost.CartPostRegId
		postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
		postVot.VotTitle = pRequest.VotInfo.VotTitle
		postVot.VotStrdt = startDt
		postVot.VotEnddt = endDt
		postVot.VotTypCd = pRequest.VotInfo.VotTypCd
		postVot.VotStCd = bcnmafiacart.VotReg
		postVot.Regdt = srvrTime
		postVot.Regr = pMmbInfo.MmbRegId
		// 투표정보 등록
		crdValid = tx.Model(&postVot).Create(&postVot)
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 등록시 투표정보 등록 실패)"))
			return reply, false, errCode, err.Error()
		}
		err = crdValid.Error
		crdValid = nil
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVot create", err.Error())
			return reply, false, "", err.Error()
		}
		if len(postVot.PostVotRegId) < 1 {
			err = errors.New("서버오류. 투표항목 등록에 실패했습니다.")
			utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest insert", err.Error())
			return reply, false, "", err.Error()
		}

		//-- 투표항목
		for i, v := range pRequest.VotList {
			// 투표항목 정보
			postVotItem.InitPostVotItem()
			postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
			postVotItem.PostVotRegId = postVot.PostVotRegId
			postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
			postVotItem.ItemNm = v.VotItemNm
			postVotItem.SrtSeq = int64(i)
			postVotItem.Regdt = srvrTime
			// 투표항목 등록
			crdValid = tx.Model(&postVotItem).Create(&postVotItem)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 등록시 투표항목 등록 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVotItem create", err.Error())
				return reply, false, "", err.Error()
			}

			// 투표항목의 첨부파일
			postVotItemFile.InitPostVotItemFile()
			postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
			postVotItemFile.RegSeq = int64(i)
			postVotItemFile.FileNm = v.VotItemNm
			postVotItemFile.FileLogicPath = v.VotImgUrl
			postVotItemFile.Regdt = srvrTime
			postVotItemFile.Regr = pMmbInfo.MmbRegId
			// 투표항목의 첨부파일 등록
			crdValid = tx.Model(&postVotItemFile).Create(&postVotItemFile)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 등록시 투표항목의 첨부파일 등록 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVotItemFile create", err.Error())
				return reply, false, "", err.Error()
			}
		}
	}
	// 6. 트랜잭션 종료
	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return reply, false, "", txErr.Error()
	}

	reply.BltnNo = cartPost.BltnNo
	return reply, true, "", ""
}

// PostChangeRequest : CART-17-004	게시물  수정  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostChangeRequestReq
// @Return bmlmafiacart.PostChangeRequestReply, bool, string, string
func PostChangeRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.PostChangeRequestReq) (bmlmafiacart.PostChangeRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostChangeRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		postFile      dbmlmafiacart.PostFile

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr error
		errCode    string
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	err = db.Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
				on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) cart
				on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Find(&cartPost).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest cartPost Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostChangeRequest > Select cartPost %+v", cartPost)
	if len(cartPost.CartPostRegId) < 1 {
		err = errors.New("해당 게시물이 존재하지 않습니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest cartPost Select", err.Error())
		return reply, false, "", err.Error()
	}

	// 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	//-- 게시물 수정
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	//cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
	//cartPost.Title = ""
	cartPost.Ctt = pRequest.PostCtt
	//cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId}
	//cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 수단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.

	// upsert
	crdValid = tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "cart_post_reg_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"ctt", "file_apnd_yn", "vot_yn", "file_tot_cnt", "moddt", "modifr"}),
	}).Create(&cartPost)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 수정 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest cartPost upsert", "게시물 수정 실패")
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostChangeRequest > upsert cartPost %+v", cartPost)

	// 첨부파일 목록 삭제
	postFile.InitPostFile()
	postFile.CartPostRegId = cartPost.CartPostRegId
	crdValid = tx.Delete(&postFile, &postFile)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 수정시 첨부파일 목록 삭제 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest postFile Delete", "첨부파일 목록 삭제 실패")
		return reply, false, "", err.Error()
	}

	//-- 첨부파일 여부에 따른 첨부파일 등록
	if strings.EqualFold(pRequest.FileApndYn, bcnmafiacart.FlagY) {
		for i, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			postFile.FilePhycPath = ""
			postFile.FileLogicPath = v.PostFileUrl
			postFile.FileNm = ""
			postFile.FileSz = ""
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			// 게시물 첨부파일 등록
			crdValid = tx.Model(&postFile).Create(&postFile)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 수정시 첨부파일 등록 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest postFile create", "파일리스트 등록 실패 v.FileUrl : ", v.PostFileUrl)
				return reply, false, "", err.Error()
			}
		}
	}

	//-- 투표여부에 따른 투표정보 등록
	if strings.EqualFold(pRequest.VotYn, bcnmafiacart.FlagY) {
		// !!!!!!중요!!!!!!! 기존 투표정보만 요청파라미터의 투표번호로 조회 후 그 정보를 이용하여 upsert하고, 하위의 투표항목과 파일들은 모두 삭제 후 요청파라미터로 신규 등록한다.
		var (
			startDt, endDt  time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)

		// 기존 투표정보 조회
		postVot.CartPostRegId = cartPost.CartPostRegId
		err = tx.Limit(1).Find(&postVot, &postVot).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest cartPost select", err.Error())
			return reply, false, "", err.Error()
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "PostChangeRequest > select cartPost %+v", cartPost)

		// 투표가 등록상태가 아니라면 수정할 수 없음.
		if postVot.VotStCd != bcnmafiacart.VotReg {
			err = errors.New("투표가 진행중이므로 투표 정보는 수정되지 않았습니다.")
			utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest cartPost select", err.Error())
		} else {
			// TODO 과연 삭제하는 것이 맞는지 확인 필요
			// 투표정보는 제외하고(업데이트 해야하기 때문), 투표항목 및 파일 삭제
			err = tx.Exec(`delete from post_vot_item, post_vot_item_file
					using (select * from post_vot where cart_post_reg_id = ?) post_vot
					 	inner join post_vot_item on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id
						left join post_vot_item_file on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`, cartPost.CartPostRegId).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest Delete", "투표항목 및 파일 삭제 실패")
				return reply, false, "", err.Error()
			}

			// 투표시작시간
			startDt, err = time.Parse(bcnmafiacart.DateLayout, pRequest.VotInfo.VotStrdt)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest vot startDt", "투표시작시간 오류 : ", startDt)
				return reply, false, "", err.Error()
			}
			// 투표종료시간
			endDt, err = time.Parse(bcnmafiacart.DateLayout, pRequest.VotInfo.VotStrdt)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest vot endDt", "투표종료시간 오류 : ", endDt)
				return reply, false, "", err.Error()
			}

			// 투표정보
			if len(postVot.PostVotRegId) < 1 {
				// 기존정보가 없다면 신규생성
				postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
				postVot.Regdt = srvrTime
				postVot.Regr = pMmbInfo.MmbRegId
				postVot.CartPostRegId = cartPost.CartPostRegId
			} else {
				// 업데이트할 항목들
				postVot.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
				postVot.Modifr = sql.NullString{String: pMmbInfo.MmbRegId}
			}
			// 공통 업데이트 또는 생성항목들
			postVot.PostVotNo = pRequest.VotInfo.PostVotNo //postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber) - 생성이 아닌 요청파라미터로부터 받은 번호로 등록
			postVot.VotTitle = pRequest.VotInfo.VotTitle
			postVot.VotStrdt = startDt
			postVot.VotEnddt = endDt
			postVot.VotTypCd = pRequest.VotInfo.VotTypCd
			// upsert
			crdValid = tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "post_vot_reg_id"}},
				DoUpdates: clause.AssignmentColumns([]string{"post_vot_no", "vot_title", "vot_strdt", "vot_enddt", "vot_typ_cd", "moddt", "modifr"}),
			}).Create(&postVot)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 수정시 투표정보 업데이트 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest postVot create", err.Error())
				return reply, false, "", err.Error()
			}
			if len(postVot.PostVotRegId) < 1 {
				err = errors.New("서버오류. 투표항목 등록실패")
				utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest cartPost Select", err.Error())
				return reply, false, "", err.Error()
			}

			//-- 투표항목
			for i, v := range pRequest.VotList {
				// 투표항목 정보
				postVotItem.InitPostVotItem()
				postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
				postVotItem.PostVotRegId = postVot.PostVotRegId
				postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
				postVotItem.ItemNm = v.VotItemNm
				postVotItem.SrtSeq = int64(i)
				postVotItem.Regdt = srvrTime
				// 투표항목 등록
				crdValid = tx.Model(&postVotItem).Create(&postVotItem)
				if crdValid.RowsAffected < 1 {
					tx.Rollback()
					errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 수정시 투표항목 등록 실패)"))
					return reply, false, errCode, err.Error()
				}
				err = crdValid.Error
				crdValid = nil
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest postVotItem create", err.Error())
					return reply, false, "", err.Error()
				}

				// 투표항목의 첨부파일
				postVotItemFile.InitPostVotItemFile()
				postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
				postVotItemFile.RegSeq = int64(i)
				postVotItemFile.FileNm = v.VotItemNm
				postVotItemFile.FileLogicPath = v.VotImgUrl
				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Model(&postVotItemFile).Create(&postVotItemFile)
				if crdValid.RowsAffected < 1 {
					tx.Rollback()
					errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 수정시 투표항목의 첨부파일 등록 실패)"))
					return reply, false, errCode, err.Error()
				}
				err = crdValid.Error
				crdValid = nil
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest postVotItemFile create", err.Error())
					return reply, false, "", err.Error()
				}
			}
		}
	} else {
		// TODO 과연 삭제하는 것이 맞는지 확인 필요
		// 투표정보가 없다면 투표정보, 투표항목, 파일까지 모두 삭제
		err = tx.Exec(`delete from post_vot, post_vot_item, post_vot_item_file
				using (select * from post_vot where cart_post_reg_id = ?) post_vot
				 	inner join post_vot_item on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id
					left join post_vot_item_file on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`, cartPost.CartPostRegId).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest post_vot, post_vot_item, post_vot_item_file Delete", "게시물 투표 삭제 실패")
			return reply, false, "", err.Error()
		}
	}

	// 6. 트랜잭션 종료
	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest Commit", txErr.Error())
		tx.Rollback()
		return reply, false, "", txErr.Error()
	}

	reply.BltnNo = cartPost.BltnNo
	if err != nil {
		return reply, true, "", err.Error()
	} else {
		return reply, true, "", ""
	}
}

// PostDeleteRequest : CART-17-005	게시물  삭제  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostDeleteRequestReq
// @Return bmlmafiacart.PostDeleteRequestReply, bool, string, string
func PostDeleteRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.PostDeleteRequestReq) (bmlmafiacart.PostDeleteRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostDeleteRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		srvrTime      time.Time
		err           error
		errCode       string

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostDeleteRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 게시물 조회
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	err = db.Limit(1).Find(&cartPost, &cartPost).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostDeleteRequest cartPost", "게시물 select 실패")
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostDeleteRequest > Select cartPost %+v", cartPost)

	if len(cartPost.CartPostRegId) < 1 {
		err = errors.New("존재하지 않는 게시물 입니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "PostDeleteRequest cartPost.CartPostRegId", err.Error()+cartPost.CartPostRegId)
		return reply, false, "", err.Error()
	}

	if !(cartPost.Regr == pMmbInfo.MmbRegId) {
		err = errors.New("게시물 등록자와 삭제요청자가 동일한 회원이 아닙니다")
		utility.PrintLog(bcncommon.SystemLogDebug, "PostDeleteRequest cartPost.CartPostRegId", err.Error()+cartPost.CartPostRegId)
		return reply, false, "", err.Error()
	}
	if !((cartNBrdNEnty.CartMmbGrdCd == bcnmafiacart.CartMmbLvBoss) || (cartNBrdNEnty.CartMmbGrdCd == bcnmafiacart.CartMmbLvUnder)) {
		err = errors.New("요청자가 관리자인 경우만 삭제 가능합니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "PostDeleteRequest cartPost.CartPostRegId", err.Error()+cartPost.CartPostRegId)
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시물 스키마에 삭제코드 적용
	cartPost.PostStCd = bcnmafiacart.CartPostDeleted
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId}
	crdValid = db.Updates(&cartPost)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 삭제시 상태코드 업데이트 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostDeleteRequest cartPost", "게시물 update 실패")
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

// PostMovingRequest : CART-17-006	게시물  이동  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostMovingRequestReq
// @Return bmlmafiacart.PostMovingRequestReply, bool, string, string
func PostMovingRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.PostMovingRequestReq) (bmlmafiacart.PostMovingRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostMovingRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		post          *dbmlmafiacart.CartPost
		brdNm         string // 이동할 게시판종류명
		err, txErr    error
		errCode       string

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyMvg)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// RegIdsForPostMovingRequest 게시물 이동에 필요한 각종 등록아이디들
	type RegIdsForPostMovingRequest struct {
		CartRegId     string
		CartBrdRegId  string
		CartPostRegId string
		MvgBrdRegId   string
	}

	regIds := new(RegIdsForPostMovingRequest)

	// 현재 게시물의 각종 등록아이디와 이동할 게시판등록아이디 가져오기
	err = db.Select(`cart_brd.cart_brd_reg_id CartRegId, cb.cart_brd_reg_id CartBrdRegId, cart_post.cart_post_reg_id CartPostRegId
				, cb.cart_brd_reg_id MvgBrdRegId`).
		Table(`(select * from cart where cart_no = ?) cart`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
				on cart_brd.cart_reg_id = cart.cart_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
				on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`, pRequest.BltnNo).
		Joins(`left join (select * from cart_brd where brd_no = ?) cb
				on cb.cart_reg_id = cart.cart_reg_id`, pRequest.MvgBrdNo).
		Find(&regIds).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostMovingRequest Select regIds", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostMovingRequest > Select regIds %+v", regIds)

	if len(regIds.CartPostRegId) < 1 {
		err = errors.New("게시판이 조회되지 않습니다. 게시판 번호 오류")
		utility.PrintLog(bcncommon.SystemLogDebug, brdNm, err.Error())
		return reply, false, "", err.Error()
	}

	// 이동 대상 게시판이 한줄응원, 공지사항이면 안됨
	err = db.Select(`com_cd_info.com_cd_nm`).
		Table(`(select brd_typ_cd from cart_brd where brd_no = ?) cart_brd`, pRequest.BrdNo).
		Joins(`inner join (select * from com_cd_info where com_cd = ? or com_cd = ?) com_cd_info
				on com_cd_info.com_cd = cart_brd.brd_typ_cd`, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdTypeSingleLine).
		Find(&brdNm).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostMovingRequest Select brdNm", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "PostMovingRequest > Select brdNm %+v", brdNm)

	if len(brdNm) > 0 {
		err = errors.New("해당 게시판으로는 이동이 불가합니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, brdNm, err.Error())
		return reply, false, "", err.Error()
	}

	// 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시판 이동 업데이트
	//post.CartBrdRegId = regIds.MvgBrdRegId
	crdValid = tx.Model(&post).Where("cart_post_reg_id", regIds.CartPostRegId).UpdateColumns(dbmlmafiacart.CartPost{
		CartBrdRegId: regIds.MvgBrdRegId,
		Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:       sql.NullString{String: pMmbInfo.MmbRegId},
	})
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (게시물 이동시 게시물의 게시판 등록아이디 업데이트 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PostMovingRequest update post", err.Error())
		return reply, false, "", err.Error()
	}

	type replyRegIds struct {
		BrdNo  string
		BltnNo string
	}

	replyId := new(replyRegIds)

	err = tx.Select(`cart_brd.brd_no BrdNo, cart_post.bltn_no BltnNo`).
		Table(`(select * from cart_post where cart_post_reg_id = ?) cart_post`, regIds.CartPostRegId).
		Joins(`inner join cart_brd on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`).
		Find(&replyId).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PostMovingRequest Select post", err.Error())
		return reply, false, "", err.Error()
	}

	reply.MvgBrdNo = replyId.BrdNo
	reply.BltnNo = replyId.BltnNo

	// 6. 트랜잭션 종료
	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostChangeRequest Commit", txErr.Error())
		tx.Rollback()
		return reply, false, "", txErr.Error()
	}

	return reply, true, "", ""
}

// NoticemttrsListInquiry : CART-19-001	공지사항  목록  조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.NoticemttrsListInquiryReq
// @Return bmlmafiacart.NoticemttrsListInquiryReply, bool, string, string
func NoticemttrsListInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.NoticemttrsListInquiryReq) (bmlmafiacart.NoticemttrsListInquiryReply, bool, string, string) {
	var (
		reply        bmlmafiacart.NoticemttrsListInquiryReply
		cartNEnty    bmlmafiacart.CartNEnty
		postsNFiles  []bmlmafiacart.PostNFileForNoticemttrsListInquiry
		cartPost     dbmlmafiacart.CartPost
		err          error
		countComment int64
		countSympty  int64
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	pageInfo := utility.Pagination{Offset: (pRequest.PageNo - 1) * pRequest.Pagerecnum, Page: pRequest.PageNo, PageSize: pRequest.Pagerecnum, Sort: "cart_post.regdt desc"}
	db.Table(`(select * from cart where cart.cart_no = ?) cart`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_no = ?) cart_brd
				on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdTypeNoticemttrs, pRequest.BrdNo).
		Joins(`inner join cart_post on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`).
		Count(&pageInfo.TotalRows)

	// 공지사항 목록 조회
	err = db.Scopes(utility.Paginate(&pageInfo)).
		Select(`cart_post.cart_post_reg_id CartPostRegId, cart_post.bltn_no BltnNo, cart_post.title PostTitle, cart_post.ctt PostCtt
						, cart_post.regdt Regdt, post_file.apnd_file_dv_cd ApndFileDvCd, post_file.file_logic_path FileUrl
						,count(post_file.cart_post_reg_id) over (partition by post_file.cart_post_reg_id) as FileTotal
						,row_number() over (partition by cart_post.cart_post_reg_id order by cart_post.regdt) as FileSeq`).
		Table(`(select * from cart where cart.cart_no = ?) cart`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where cart_brd.brd_typ_cd = ? and brd_no = ?) cart_brd
				on cart_brd.cart_reg_id = cart.cart_reg_id`, bcnmafiacart.CartBrdTypeNoticemttrs, pRequest.BrdNo).
		Joins(`inner join cart_post on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id`).
		Joins(`inner join post_file on post_file.cart_post_reg_id = cart_post.cart_post_reg_id`).
		Scan(&postsNFiles).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsListInquiry notiMttrList", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsListInquiry > notiMttrList %+v", postsNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var postNum int = 0
	for _, v := range postsNFiles {
		if v.FileSeq == 1 {
			// 댓글 수 조회
			err = db.Model(&cartPost).
				Joins(`inner join post_coment on post_coment.cart_post_reg_id = cart_post.cart_post_reg_id`).
				Where(`cart_post.bltn_no = ?`, v.BltnNo).
				Count(&countComment).Error
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsListInquiry countComment", err.Error())
				return reply, false, "", err.Error()
			}
			// 공감 수 조회
			err = db.Model(&cartPost).
				Joins(`inner join mmb_post_sympty on mmb_post_sympty.cart_post_reg_id = cart_post.cart_post_reg_id`).
				Where(`cart_post.bltn_no = ?`, v.BltnNo).
				Count(&countSympty).Error
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsListInquiry countSympty", err.Error())
				return reply, false, "", err.Error()
			}
			// 파일 순번이 1 일때만 게시물을 추가
			reply.PostList = append(reply.PostList, bmlmafiacart.PostForNoticemttrsListInquiry{
				BltnNo:    v.BltnNo,
				PostCtt:   v.PostCtt,
				ComentCnt: countComment,
				SymptyCnt: countSympty,
				Regdt:     v.Regdt,
			})
		}
		// 첨부파일
		reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacart.PostFileForNoticemttrsListInquiry{
			ApndFileDvCd: v.ApndFileDvCd,
			FileUrl:      v.FileUrl,
		})

		if len(reply.PostList[postNum].PostFileList) == v.FileTotal {
			postNum++
		}
	}
	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForNoticemttrsListInquiry, 0)
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsListInquiry > reply %+v", reply)

	if err = pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NoticemttrsListInquiry-->ReadyForReturn", err.Error())
		return reply, false, "", err.Error()
	}

	reply.PageInfo.BefPage = pageInfo.PrevPage
	reply.PageInfo.NextPage = pageInfo.NextPage
	reply.PageInfo.Page = pageInfo.Page
	reply.PageInfo.TotPageCnt = pageInfo.TotalPages
	reply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return reply, true, "", ""
}

// NoticemttrsInfoInquiry : CART-19-002	공지사항  정보  조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.NoticemttrsInfoInquiryReq
// @Return bmlmafiacart.NoticemttrsInfoInquiryReply, bool, string, string
func NoticemttrsInfoInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.NoticemttrsInfoInquiryReq) (bmlmafiacart.NoticemttrsInfoInquiryReply, bool, string, string) {
	var (
		reply            bmlmafiacart.NoticemttrsInfoInquiryReply
		cartNBrdNEnty    bmlmafiacart.CartNBrdNEnty
		noticemttrs      bmlmafiacart.NoticemttrsInfoForNoticemttrsInfoInquiryReply
		votsNItems       []bmlmafiacart.VotNItemForNoticemttrsInfoInquiry
		symptyList       []bmlmafiacart.SymptyForNoticemttrsInfoInquiry
		comments         []bmlmafiacart.ComentForNoticemttrsInfoInquiry
		noticemttrsFiles []bmlmafiacart.PostFileForNoticemttrsInfoInquiry
		postFile         dbmlmafiacart.PostFile
		err              error
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	err = db.Select(`cart_post.cart_post_reg_id CartPostRegId, cart_post.bltn_no BltnNo, cart_post.title PostTitle
				, cart_post.ctt PostCtt, mmb_info.mmb_no PostMmbNo, nft_crd_img.img_logic_path PostMmbProfNftCrdImgUrl
				, mmb_info.nick PostMmbNick, cart_post.regdt PostRegdt, cart_post.styling PostStyling, post_file_apnd_yn FileApndYn
				, cart_post.vot_yn VotYn, cart_post.file_tot_cnt FileTotCnt, cart_post.coment_tot_cnt ComentTotCnt
				, cart_post.coment_wrtg_yn ComentWrtgYn, count(distinct mmb_post_vot_log.post_vot_reg_id) VotPtcnPpleCnt`).
		Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_brd.brd_typ_cd = ?) cart_brd
				on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo, bcnmafiacart.CartBrdTypeNoticemttrs).
		Joins(`inner join (select * from cart where cart_no = ?) cart
				on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_info on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join nft_crd_img on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Joins(`left join post_vot on post_vot.cart_post_reg_id = cart_post.cart_post_reg_id`).
		Joins(`left join mmb_post_vot_log on mmb_post_vot_log.post_vot_reg_id = post_vot.post_vot_reg_id`).
		Group(`mmb_post_vot_log.post_vot_reg_id, cart_post.coment_wrtg_yn, cart_post.coment_tot_cnt, cart_post.file_tot_cnt
				, cart_post.vot_yn, cart_post.file_apnd_yn, cart_post.regdt, mmb_info.nick, nft_crd_img.img_logic_path, mmb_info.mmb_no
				, cart_post.ctt, cart_post.bltn_no, cart_post.cart_post_reg_id`).
		Find(&noticemttrs).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsInfoInquiry Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsInfoInquiry > Select noticemttrs %+v", noticemttrs)

	reply.BltnNo = noticemttrs.BltnNo                                   //게시번호
	reply.PostCtt = noticemttrs.PostCtt                                 //게시물내용
	reply.PostMmbNo = noticemttrs.PostMmbNo                             //게시물회원번호
	reply.PostMmbProfNftCrdImgUrl = noticemttrs.PostMmbProfNftCrdImgUrl //게시물회원프로필NFT카드이미지URL
	reply.PostMmbNick = noticemttrs.PostMmbNick                         //게시물회원닉네임
	reply.PostRegdt = noticemttrs.PostRegdt                             //게시물등록일
	reply.FileApndYn = noticemttrs.FileApndYn                           //파일첨부여부
	reply.VotYn = noticemttrs.VotYn                                     //투표여부
	reply.FileTotCnt = noticemttrs.FileTotCnt                           //파일총수
	reply.ComentTotCnt = noticemttrs.ComentTotCnt                       //댓글총수
	reply.ComentWrtgYn = noticemttrs.ComentWrtgYn                       //댓글작성여부
	reply.VotPtcnPpleCnt = noticemttrs.VotPtcnPpleCnt                   //투표참여인원수

	// 게시물 첨부파일목록
	postFile.CartPostRegId = noticemttrs.CartPostRegId
	err = db.Select(`post_file.apnd_file_dv_cd PostApndFileDvCd, post_file.file_logic_path PostFileUrl, post_file.file_nm PostFileNm`).
		Model(&postFile).Scan(&noticemttrsFiles).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsInfoInquiry noticemttrsFiles Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsInfoInquiry > Select noticemttrsFiles %+v", noticemttrsFiles)

	reply.PostFileList = noticemttrsFiles
	if len(reply.PostFileList) < 1 || reply.PostFileList == nil {
		reply.PostFileList = make([]bmlmafiacart.PostFileForNoticemttrsInfoInquiry, 0)
	}

	// 투표정보와 항목목록 조회
	err = db.Select(`post_vot.post_vot_no PostVotNo, post_vot.vot_title VotTitle, post_vot.vot_strdt VotStrDtm
				, post_vot.vot_enddt VotEndDtm, post_vot.vot_typ_cd VotTypCd, post_vot_item.vot_item_no VotItemNo
				, post_vot_item.item_nm VotItemNm, post_vot_item.vot_cnt VotCnt, post_vot_item_file.file_logic_path VotImgUrl`).
		Table(`(select * from post_vot where cart_post_reg_id = ?) post_vot`, noticemttrs.CartPostRegId).
		Joins(`inner join post_vot_item on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id`).
		Joins(`inner join post_vot_item_file on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`).
		Scan(&votsNItems).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsInfoInquiry votsNItems Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsInfoInquiry > Select votsNItems %+v", votsNItems)

	for i, v := range votsNItems {
		if i == 0 {
			reply.VotInfo.PostVotNo = v.PostVotNo
			reply.VotInfo.VotTitle = v.VotTitle
			reply.VotInfo.VotStrDtm = v.VotStrDtm
			reply.VotInfo.VotEndDtm = v.VotEndDtm
			reply.VotInfo.VotTypCd = v.VotTypCd
		}
		reply.VotList = append(reply.VotList, bmlmafiacart.VotForNoticemttrsInfoInquiry{
			VotItemNo: v.VotItemNo,
			VotItemNm: v.VotItemNo,
			VotCnt:    v.VotCnt,
			VotImgUrl: v.VotImgUrl,
		})
	}
	if len(reply.VotList) < 1 || reply.VotList == nil {
		reply.VotList = make([]bmlmafiacart.VotForNoticemttrsInfoInquiry, 0)
	}

	// 공감목록 조회
	err = db.Select(`mmb_info.mmb_no SymptyMmbNo, nft_crd_img.img_logic_path SymptyMmbProfNftCrdImgUrl, mmb_post_sympty.sympty_icon_cd SymptyIconCd`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, noticemttrs.CartPostRegId).
		Joins(`inner join mmb_info on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join nft_crd_img on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Scan(&symptyList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsInfoInquiry symptyList Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsInfoInquiry > Select symptyList %+v", symptyList)

	reply.SymptyList = symptyList
	if len(reply.SymptyList) < 1 || reply.SymptyList == nil {
		reply.SymptyList = make([]bmlmafiacart.SymptyForNoticemttrsInfoInquiry, 0)
	}

	// 댓글목록 조회
	err = db.Select(`post_coment.coment_no ComentNo, mmb_info.mmb_no ComentMmbNo, nft_crd_img.img_logic_path ComentMmbProfNftCrdImgUrl
     			, post_coment.coment_lvl ComentLvl, post_coment.coment Coment, post_coment.coment_img_url ComentImgUrl`).
		Table(`(select * from post_coment where cart_post_reg_id = ?) post_coment`, noticemttrs.CartPostRegId).
		Joins(`inner join mmb_info on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
		Joins(`left join nft_crd_img on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Scan(&comments).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsInfoInquiry comments Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsInfoInquiry > Select comments %+v", comments)

	reply.ComentList = comments
	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForNoticemttrsInfoInquiry, 0)
	}

	return reply, true, "", ""
}

// NoticemttrsRegRequest : CART-19-003	공지사항  등록  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.NoticemttrsRegRequestReq
// @Return bmlmafiacart.NoticemttrsRegRequestReply, bool, string, string
func NoticemttrsRegRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.NoticemttrsRegRequestReq) (bmlmafiacart.NoticemttrsRegRequestReply, bool, string, string) {

	var (
		reply         bmlmafiacart.NoticemttrsRegRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr error
		errCode    string
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	//-- 공지사항 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdNoticemttrs, bcnmafiacart.SuffixRegIdNoticemttrs)
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	// TODO 레벨 기준 확인 필요
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
	cartPost.Title = pRequest.PostTitle
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = pRequest.ComentWrtgYn

	crdValid = tx.Model(&cartPost).Create(&cartPost)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 등록 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest cartPost create", "게시물 생성 실패")
		return reply, false, "", err.Error()
	}
	if len(cartPost.CartPostRegId) < 1 {
		err = errors.New("서버오류. 게시물 생성 실패")
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest cartPost Select", err.Error())
		return reply, false, "", err.Error()
	}

	//-- 첨부파일 여부에 따른 첨부파일 등록
	if strings.EqualFold(pRequest.FileApndYn, bcnmafiacart.FlagY) {
		var postFile dbmlmafiacart.PostFile
		for i, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			postFile.FilePhycPath = ""
			postFile.FileLogicPath = v.PostFileUrl
			postFile.FileNm = ""
			postFile.FileSz = ""
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			// 게시물 첨부파일 등록
			crdValid = tx.Model(&postFile).Create(&postFile)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 등록시 첨부파일 등록 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest postFile create", "파일리스트 등록 실패 v.FileUrl : ", v.PostFileUrl)
				return reply, false, "", err.Error()
			}
		}
	}

	//-- 투표여부에 따른 투표정보 등록
	if strings.EqualFold(pRequest.VotYn, bcnmafiacart.FlagY) {
		var (
			startDt, endDt  time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)
		// 투표시작시간
		startDt, err = time.Parse(bcnmafiacart.DateLayout, pRequest.VotInfo.VotStrdt)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest vot startDt", "투표시작시간 오류 : ", startDt)
			return reply, false, "", err.Error()
		}
		// 투표종료시간
		endDt, err = time.Parse(bcnmafiacart.DateLayout, pRequest.VotInfo.VotStrdt)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest vot endDt", "투표종료시간 오류 : ", endDt)
			return reply, false, "", err.Error()
		}

		// 투표정보
		postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
		postVot.CartPostRegId = cartPost.CartPostRegId
		postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
		postVot.VotTitle = pRequest.VotInfo.VotTitle
		postVot.VotStrdt = startDt
		postVot.VotEnddt = endDt
		postVot.VotTypCd = pRequest.VotInfo.VotTypCd
		postVot.VotStCd = bcnmafiacart.VotReg
		postVot.Regdt = srvrTime
		postVot.Regr = pMmbInfo.MmbRegId
		// 투표정보 등록
		crdValid = tx.Model(&postVot).Create(&postVot)
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 등록시 투표정보 등록 실패)"))
			return reply, false, errCode, err.Error()
		}
		err = crdValid.Error
		crdValid = nil
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest postVot create", err.Error())
			return reply, false, "", err.Error()
		}
		if len(postVot.PostVotRegId) < 1 {
			err = errors.New("서버오류. 투표정보 생성 실패")
			utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest cartPost Select", err.Error())
			return reply, false, "", err.Error()
		}

		//-- 투표항목
		for i, v := range pRequest.VotList {
			// 투표항목 정보
			postVotItem.InitPostVotItem()
			postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
			postVotItem.PostVotRegId = postVot.PostVotRegId
			postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
			postVotItem.ItemNm = v.VotItemNm
			postVotItem.SrtSeq = int64(i)
			postVotItem.Regdt = srvrTime
			// 투표항목 등록
			crdValid = tx.Model(&postVotItem).Create(&postVotItem)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 등록시 투표항목 등록 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest postVotItem create", err.Error())
				return reply, false, "", err.Error()
			}

			// 투표항목의 첨부파일
			postVotItemFile.InitPostVotItemFile()
			postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
			postVotItemFile.RegSeq = int64(i)
			postVotItemFile.FileNm = v.VotItemNm
			postVotItemFile.FileLogicPath = v.VotImgUrl
			postVotItemFile.Regdt = srvrTime
			postVotItemFile.Regr = pMmbInfo.MmbRegId
			// 투표항목의 첨부파일 등록
			crdValid = tx.Model(&postVotItemFile).Create(&postVotItemFile)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 등록시시 투표항목의 첨부파일 등록 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest postVotItemFile create", err.Error())
				return reply, false, "", err.Error()
			}
		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest Commit", txErr.Error())
		tx.Rollback()
		return reply, false, "", txErr.Error()
	}

	reply.BltnNo = cartPost.BltnNo

	return reply, true, "", ""
}

// NoticemttrsChangeRequest : CART-19-004	공지사항  수정  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.NoticemttrsChangeRequestReq
// @Return bmlmafiacart.NoticemttrsChangeRequestReply, bool, string, string
func NoticemttrsChangeRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.NoticemttrsChangeRequestReq) (bmlmafiacart.NoticemttrsChangeRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.NoticemttrsChangeRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		postFile      dbmlmafiacart.PostFile

		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		err, txErr error
		errCode    string
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	err = db.Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		Joins(`inner join (select * from (select * from cart_brd where cart_brd.brd_typ_cd = ?) cart_brd where brd_no = ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, bcnmafiacart.CartBrdTypeNoticemttrs, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) cart on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Find(&cartPost).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest cartPost Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest > Select cartPost %+v", cartPost)
	if len(cartPost.CartPostRegId) < 1 {
		err = errors.New("해당 게시물이 존재하지 않습니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest cartPost Select", err.Error())
		return reply, false, "", err.Error()
	}

	// 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	//-- 공지사항 등록
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdNoticemttrs, bcnmafiacart.SuffixRegIdNoticemttrs)
	//cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
	cartPost.Title = pRequest.PostTitle
	cartPost.Ctt = pRequest.PostCtt
	//cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.VotYn = pRequest.VotYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId}
	cartPost.ComentWrtgYn = pRequest.ComentWrtgYn

	// upsert
	crdValid = tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "cart_post_reg_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"ctt", "file_apnd_yn", "vot_yn", "file_tot_cnt", "moddt", "modifr"}),
	}).Create(&cartPost)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 업데이트 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest cartPost create", "게시물 수정 실패")
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest > upsert cartPost %+v", cartPost)
	if len(cartPost.CartPostRegId) < 1 {
		err = errors.New("서버오류. 공지사항 생성 실패")
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest cartPost Select", err.Error())
		return reply, false, "", err.Error()
	}

	// 첨부파일 목록 삭제
	postFile.InitPostFile()
	postFile.CartPostRegId = cartPost.CartPostRegId
	crdValid = tx.Delete(&postFile, &postFile)
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 수정시 첨부파일 목록 삭제 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest postFile Delete", "첨부파일 목록 삭제 실패")
		return reply, false, "", err.Error()
	}

	//-- 첨부파일 여부에 따른 첨부파일 등록
	if strings.EqualFold(pRequest.FileApndYn, bcnmafiacart.FlagY) {
		for i, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = int64(i)
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			postFile.FilePhycPath = ""
			postFile.FileLogicPath = v.PostFileUrl
			postFile.FileNm = ""
			postFile.FileSz = ""
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			// 게시물 첨부파일 등록
			crdValid = tx.Model(&postFile).Create(&postFile)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 수정시 첨부파일 등록 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest postFile create", "파일리스트 등록 실패 v.FileUrl : ", v.PostFileUrl)
				return reply, false, "", err.Error()
			}
		}
	}

	//-- 투표여부에 따른 투표정보 등록
	if strings.EqualFold(pRequest.VotYn, bcnmafiacart.FlagY) {
		// !!!!!!중요!!!!!!! 기존 투표정보만 요청파라미터의 투표번호로 조회 후 그 정보를 이용하여 upsert하고, 하위의 투표항목과 파일들은 모두 삭제 후 요청파라미터로 신규 등록한다.
		var (
			startDt, endDt  time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)

		// 기존 투표정보 조회
		postVot.CartPostRegId = cartPost.CartPostRegId
		err = tx.Limit(1).Find(&postVot, &postVot).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest cartPost select", err.Error())
			return reply, false, "", err.Error()
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest > select cartPost %+v", cartPost)

		// 투표가 등록상태가 아니라면 수정할 수 없음.
		if postVot.VotStCd != bcnmafiacart.VotReg {
			err = errors.New("투표가 진행중이므로 투표 정보는 수정되지 않았습니다.")
			utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest cartPost select", err.Error())
		} else {
			// TODO 과연 삭제하는 것이 맞는지 확인 필요
			// 투표정보는 제외하고(업데이트 해야하기 때문), 투표항목 및 파일 삭제
			err = tx.Exec(`delete from post_vot_item, post_vot_item_file
						using (select * from post_vot where cart_post_reg_id = ?) post_vot
						 	inner join post_vot_item on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id
							left join post_vot_item_file on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`, cartPost.CartPostRegId).
				Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest Delete", "투표항목 및 파일 삭제 실패")
				return reply, false, "", err.Error()
			}

			// 투표시작시간
			startDt, err = time.Parse(bcnmafiacart.DateLayout, pRequest.VotInfo.VotStrdt)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest vot startDt", "투표시작시간 오류 : ", startDt)
				return reply, false, "", err.Error()
			}
			// 투표종료시간
			endDt, err = time.Parse(bcnmafiacart.DateLayout, pRequest.VotInfo.VotStrdt)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest vot endDt", "투표종료시간 오류 : ", endDt)
				return reply, false, "", err.Error()
			}

			// 투표정보
			if len(postVot.PostVotRegId) < 1 {
				// 기존정보가 없다면 신규생성
				postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
				postVot.Regdt = srvrTime
				postVot.Regr = pMmbInfo.MmbRegId
				postVot.CartPostRegId = cartPost.CartPostRegId
			} else {
				// 업데이트할 항목들
				postVot.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
				postVot.Modifr = sql.NullString{String: pMmbInfo.MmbRegId}
			}
			// 공통 업데이트 또는 생성항목들
			postVot.PostVotNo = pRequest.VotInfo.PostVotNo //postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber) - 생성이 아닌 요청파라미터로부터 받은 번호로 등록
			postVot.VotTitle = pRequest.VotInfo.VotTitle
			postVot.VotStrdt = startDt
			postVot.VotEnddt = endDt
			postVot.VotTypCd = pRequest.VotInfo.VotTypCd
			postVot.Regdt = srvrTime
			postVot.Regr = pMmbInfo.MmbRegId
			// upsert
			crdValid = tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "post_vot_reg_id"}},
				DoUpdates: clause.AssignmentColumns([]string{"post_vot_no", "vot_title", "vot_strdt", "vot_enddt", "vot_typ_cd", "moddt", "modifr"}),
			}).Create(&postVot)
			if crdValid.RowsAffected < 1 {
				tx.Rollback()
				errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 수정시 투표항목 수정 실패)"))
				return reply, false, errCode, err.Error()
			}
			err = crdValid.Error
			crdValid = nil
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest postVot create", err.Error())
				return reply, false, "", err.Error()
			}
			if len(postVot.PostVotRegId) < 1 {
				err = errors.New("서버오류. 투표정보 생성 실패")
				utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsRegRequest cartPost Select", err.Error())
				return reply, false, "", err.Error()
			}

			//-- 투표항목
			for i, v := range pRequest.VotList {
				// 투표항목 정보
				postVotItem.InitPostVotItem()
				postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
				postVotItem.PostVotRegId = postVot.PostVotRegId
				postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
				postVotItem.ItemNm = v.VotItemNm
				postVotItem.SrtSeq = int64(i)
				postVotItem.Regdt = srvrTime
				// 투표항목 등록
				crdValid = tx.Model(&postVotItem).Create(&postVotItem)
				if crdValid.RowsAffected < 1 {
					tx.Rollback()
					errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 수정시 투표항목 등록 실패)"))
					return reply, false, errCode, err.Error()
				}
				err = crdValid.Error
				crdValid = nil
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest postVotItem create", err.Error())
					return reply, false, "", err.Error()
				}

				// 투표항목의 첨부파일
				postVotItemFile.InitPostVotItemFile()
				postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
				postVotItemFile.RegSeq = int64(i)
				postVotItemFile.FileNm = v.VotItemNm
				postVotItemFile.FileLogicPath = v.VotImgUrl
				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Model(&postVotItemFile).Create(&postVotItemFile)
				if crdValid.RowsAffected < 1 {
					tx.Rollback()
					errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 수정시 투표항목의 첨부파일 등록 실패)"))
					return reply, false, errCode, err.Error()
				}
				err = crdValid.Error
				crdValid = nil
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest postVotItemFile create", err.Error())
					return reply, false, "", err.Error()
				}
			}
		}
	} else {
		// TODO 과연 삭제하는 것이 맞는지 확인 필요
		// 투표정보가 없다면 투표정보, 투표항목, 파일까지 모두 삭제
		err = tx.Exec(`delete from post_vot, post_vot_item, post_vot_item_file
					using (select * from post_vot where cart_post_reg_id = ?) post_vot
					 	inner join post_vot_item on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id
						left join post_vot_item_file on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`, cartPost.CartPostRegId).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest post_vot, post_vot_item, post_vot_item_file Delete", "게시물 투표 삭제 실패")
			return reply, false, "", err.Error()
		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr = tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsChangeRequest Commit", txErr.Error())
		tx.Rollback()
		return reply, false, "", txErr.Error()
	}

	reply.BltnNo = cartPost.BltnNo
	if err != nil {
		return reply, true, "", err.Error()
	} else {
		return reply, true, "", ""
	}
}

// NoticemttrsDeleteRequest : CART-19-005	공지사항  삭제  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.NoticemttrsDeleteRequestReq
// @Return bmlmafiacart.NoticemttrsDeleteRequestReply, bool, string, string
func NoticemttrsDeleteRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.NoticemttrsDeleteRequestReq) (bmlmafiacart.NoticemttrsDeleteRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.NoticemttrsDeleteRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		srvrTime      time.Time
		err           error
		errCode       string

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsDeleteRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 게시물 조회
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	err = db.Limit(1).Find(&cartPost, &cartPost).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsDeleteRequest cartPost", "공지사항 select 실패")
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "NoticemttrsDeleteRequest > Select cartPost %+v", cartPost)

	if len(cartPost.CartPostRegId) < 1 {
		err = errors.New("존재하지 않는 게시물 입니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsDeleteRequest cartPost.CartPostRegId", err.Error()+cartPost.CartPostRegId)
		return reply, false, "", err.Error()
	}

	if !(cartPost.Regr == pMmbInfo.MmbRegId) {
		err = errors.New("게시물 등록자와 삭제요청자가 동일한 회원이 아닙니다")
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsDeleteRequest cartPost.CartPostRegId", err.Error()+cartPost.CartPostRegId)
		return reply, false, "", err.Error()
	}
	if !((cartNBrdNEnty.CartMmbGrdCd == bcnmafiacart.CartMmbLvBoss) || (cartNBrdNEnty.CartMmbGrdCd == bcnmafiacart.CartMmbLvUnder)) {
		err = errors.New("요청자가 관리자인 경우만 삭제 가능합니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsDeleteRequest cartPost.CartPostRegId", err.Error()+cartPost.CartPostRegId)
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시물 스키마에 삭제코드 적용
	cartPost.PostStCd = bcnmafiacart.CartPostDeleted
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId}
	crdValid = db.Updates(&cartPost)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (공지사항 삭제시 상태코드 업데이트 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "NoticemttrsDeleteRequest cartPost", "공지사항 update 실패")
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

// OnelincheerListInquiry : CART-20-001	한줄응원  목록  조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnelincheerListInquiryReq
// @Return bmlmafiacart.OnelincheerListInquiryReply, bool, string, string
func OnelincheerListInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.OnelincheerListInquiryReq) (bmlmafiacart.OnelincheerListInquiryReply, bool, string, string) {
	var (
		reply        bmlmafiacart.OnelincheerListInquiryReply
		cartNEnty    bmlmafiacart.CartNEnty
		posts        []bmlmafiacart.PostForOnelincheerListInquiry
		cartPost     dbmlmafiacart.CartPost
		err          error
		countComment int64
		countSympty  int64
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, err = getCartNEntryAfterCheckMember(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry getCartAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNEnty %+v", cartNEnty)

	pageInfo := utility.Pagination{Offset: (pRequest.PageNo - 1) * pRequest.Pagerecnum, Page: pRequest.PageNo, PageSize: pRequest.Pagerecnum, Sort: "cart_post.regdt desc"}
	db.Select(`cart_post.bltn_no BltnNo, cart_post.ctt PostCtt, cart_post.regdt Regdt`).
		Model(&cartPost).
		Joins(`inner join (select * from cart_brd where cart_brd.brd_typ_cd = ?) cart_brd
              on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, bcnmafiacart.CartBrdTypeSingleLine).
		Joins(`inner join (select * from cart where cart_no = ?) cart
              on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Count(&pageInfo.TotalRows)

	err = db.Scopes(utility.Paginate(&pageInfo)).
		Select(`cart_post.bltn_no BltnNo, cart_post.ctt PostCtt, cart_post.regdt Regdt`).
		Model(&cartPost).
		Joins(`inner join (select * from cart_brd where cart_brd.brd_typ_cd = ?) cart_brd
              on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, bcnmafiacart.CartBrdTypeSingleLine).
		Joins(`inner join (select * from cart where cart_no = ?) cart
              on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Scan(&posts).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerListInquiry posts select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "OnelincheerListInquiry > select posts %+v", posts)

	for _, v := range posts {
		// 댓글 수 조회
		err = db.Model(&cartPost).
			Joins(`inner join post_coment on post_coment.cart_post_reg_id = cart_post.cart_post_reg_id`).
			Where(`cart_post.bltn_no = ?`, v.BltnNo).Count(&countComment).
			Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerListInquiry countComment", err.Error())
			return reply, false, "", err.Error()
		}
		// 공감 수 조회
		err = db.Model(&cartPost).
			Joins(`inner join mmb_post_sympty on mmb_post_sympty.cart_post_reg_id = cart_post.cart_post_reg_id`).
			Where(`cart_post.bltn_no = ?`, v.BltnNo).Count(&countSympty).
			Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerListInquiry countSympty", err.Error())
			return reply, false, "", err.Error()
		}
		v.SymptyCnt = countSympty
		v.ComentCnt = countComment
	}

	reply.PostList = posts
	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForOnelincheerListInquiry, 0)
	}

	utility.SprintfLog(bcncommon.SystemLogDebug, "OnelincheerListInquiry > reply %+v", reply)

	if err = pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "OnelincheerListInquiry-->ReadyForReturn", err.Error())
		return reply, false, "", err.Error()
	}

	reply.PageInfo.BefPage = pageInfo.PrevPage
	reply.PageInfo.NextPage = pageInfo.NextPage
	reply.PageInfo.Page = pageInfo.Page
	reply.PageInfo.TotPageCnt = pageInfo.TotalPages
	reply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return reply, true, "", ""
}

// OnelincheerInfoInquiry : CART-20-002	한줄응원  정보  조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnelincheerInfoInquiryReq
// @Return bmlmafiacart.OnelincheerInfoInquiryReply, bool, string, string
func OnelincheerInfoInquiry(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.OnelincheerInfoInquiryReq) (bmlmafiacart.OnelincheerInfoInquiryReply, bool, string, string) {
	var (
		reply               bmlmafiacart.OnelincheerInfoInquiryReply
		cartNBrdNEnty       bmlmafiacart.CartNBrdNEnty
		onelincheerNComents []bmlmafiacart.OnelincheerNComentForOnelincheerInfoInquiry
		err                 error
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	err = db.Select(`cart_post.bltn_no BltnNo, cart_post.ctt PostCtt, mmb_info.mmb_no PostMmbNo
					, nft_crd_img.img_logic_path PostMmbProfNftCrdImgUrl, mmb_info.nick PostMmbNick
					, cart_post.regdt PostRegdt, cart_post.coment_tot_cnt ComentTotCnt, post_coment.coment_no ComentNo
					, mi.mmb_no ComentMmbNo, nci.img_logic_path ComentMmbProfNftCrdImgUrl, post_coment.coment_lvl ComentLvl
					, post_coment.coment Coment, post_coment.coment_img_url ComentImgUrl
     				, row_number() over (partition by cart_post.cart_post_reg_id order by post_coment.regdt) as CommentSeq`).
		Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_brd.brd_typ_cd = ?) cart_brd
				on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo, bcnmafiacart.CartBrdTypeSingleLine).
		Joins(`inner join (select * from cart where cart_no = ?) cart on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Joins(`left join post_coment on post_coment.cart_post_reg_id = cart_post.cart_post_reg_id`).
		Joins(`left join mmb_info on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join nft_crd_img on nft_crd_img.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id`).
		Joins(`left join mmb_info mi on mi.mmb_reg_id = post_coment.mmb_reg_id`).
		Joins(`left join nft_crd_img nci on nci.nft_crd_reg_id = mi.prof_nft_crd_reg_id`).
		Scan(&onelincheerNComents).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerInfoInquiry onelincheerNComents", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "OnelincheerInfoInquiry > onelincheerNComents %+v", reply)

	for i, v := range onelincheerNComents {
		if i == 0 {
			reply.BltnNo = v.BltnNo
			reply.PostCtt = v.PostCtt
			reply.PostMmbNo = v.PostMmbNo
			reply.PostMmbProfNftCrdImgUrl = v.PostMmbProfNftCrdImgUrl
			reply.PostMmbNick = v.PostMmbNick
			reply.PostRegdt = v.PostRegdt
			reply.ComentTotCnt = v.ComentTotCnt
		}
		reply.ComentList = append(reply.ComentList, bmlmafiacart.ComentForOnelincheerInfoInquiry{
			ComentNo:                  v.ComentNo,
			ComentMmbNo:               v.ComentMmbNo,
			ComentMmbProfNftCrdImgUrl: v.ComentMmbProfNftCrdImgUrl,
			ComentLvl:                 v.ComentLvl,
			Coment:                    v.Coment,
			ComentImgUrl:              v.ComentImgUrl,
		})
	}
	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiacart.ComentForOnelincheerInfoInquiry, 0)
	}

	return reply, true, "", ""
}

// OnelincheerRegRequest : CART-20-003	한줄응원  등록  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnelincheerRegRequestReq
// @Return bmlmafiacart.OnelincheerRegRequestReply, bool, string, string
func OnelincheerRegRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.OnelincheerRegRequestReq) (bmlmafiacart.OnelincheerRegRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.OnelincheerRegRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		srvrTime      time.Time
		err           error
		errCode       string

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 한줄응원 게시판여부 확인
	if cartNBrdNEnty.BrdTypCd != bcnmafiacart.CartBrdTypeSingleLine {
		err = errors.New("요청한 게시판은 한줄응원 게시판이 아닙니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerRegRequest getCartNBrdNEntryAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	//-- 한줄응원 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
	cartPost.Title = ""
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	// 한줄응원에는 다음 주석들의 내용이 포함되지 않음
	//cartPost.FileApndYn = pRequest.FileApndYn
	//cartPost.VotYn = pRequest.VotYn
	//cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 수단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.

	crdValid = db.Model(&cartPost).Create(&cartPost)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (한줄응원 등록 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest cartPost create", "게시물 생성 실패")
		return reply, false, "", err.Error()
	}

	reply.BltnNo = cartPost.BltnNo
	return reply, true, "", ""
}

// OnelincheerChangeRequest : CART-20-004	한줄응원  수정  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnelincheerChangeRequestReq
// @Return bmlmafiacart.OnelincheerChangeRequestReply, bool, string, string
func OnelincheerChangeRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.OnelincheerChangeRequestReq) (bmlmafiacart.OnelincheerChangeRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.OnelincheerChangeRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		srvrTime      time.Time
		err           error
		errCode       string

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "CartlBoardChangeRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 한줄응원 게시판여부 확인
	if cartNBrdNEnty.BrdTypCd != bcnmafiacart.CartBrdTypeSingleLine {
		err = errors.New("요청한 게시판은 한줄응원 게시판이 아닙니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerChangeRequest getCartNBrdNEntryAfterCheckAuth", err.Error())
		return reply, false, "", err.Error()
	}

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	err = db.Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		Joins(`inner join (select * from (select * from cart_brd where cart_brd.brd_typ_cd = ?) cart_brd where brd_no = ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, bcnmafiacart.CartBrdTypeSingleLine, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) cart on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Find(&cartPost).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerChangeRequest cartPost Select", err.Error())
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "OnelincheerChangeRequest > Select cartPost %+v", cartPost)
	if len(cartPost.CartPostRegId) < 1 {
		err = errors.New("존재하지 않는 한줄응원. 요청에 실패 하였습니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerChangeRequest cartPost Select", err.Error())
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	//-- 한줄응원 등록
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	//cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixNumber, bcnmafiacart.SuffixNumber)
	//cartPost.Title = ""
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	// 한줄응원에는 다음 주석들의 내용이 포함되지 않음
	//cartPost.FileApndYn = pRequest.FileApndYn
	//cartPost.VotYn = pRequest.VotYn
	//cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId}
	//cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 수단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.

	// upsert
	crdValid = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "cart_post_reg_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"ctt", "file_apnd_yn", "vot_yn", "file_tot_cnt", "moddt", "modifr"}),
	}).Create(&cartPost)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (한줄응원 수정 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerChangeRequest cartPost create", "한줄응원 수정 실패")
		return reply, false, "", err.Error()
	}

	reply.BltnNo = cartPost.BltnNo

	return reply, true, "", ""
}

// OnelincheerDeleteRequest : CART-20-005	한줄응원  삭제  요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.OnelincheerDeleteRequestReq
// @Return bmlmafiacart.OnelincheerDeleteRequestReply, bool, string, string
func OnelincheerDeleteRequest(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacart.OnelincheerDeleteRequestReq) (bmlmafiacart.OnelincheerDeleteRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.OnelincheerDeleteRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartPost      dbmlmafiacart.CartPost
		srvrTime      time.Time
		err           error
		errCode       string

		crdValid *gorm.DB
	)

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEnty, err = getCartNBrdNEntryAfterCheckAuth(db, pMmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel)
	if err != nil {
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "OnelincheerDeleteRequest > cartNBrdNEnty %+v", cartNBrdNEnty)

	// 게시물 조회
	cartPost.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	err = db.Limit(1).Find(&cartPost, &cartPost).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerDeleteRequest cartPost", "한줄응원 select 실패")
		return reply, false, "", err.Error()
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "OnelincheerDeleteRequest > Select cartPost %+v", cartPost)

	if len(cartPost.CartPostRegId) < 1 {
		err = errors.New("존재하지 않는 게시물 입니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerDeleteRequest cartPost.CartPostRegId", err.Error()+cartPost.CartPostRegId)
		return reply, false, "", err.Error()
	}

	if !(cartPost.Regr == pMmbInfo.MmbRegId) {
		err = errors.New("게시물 등록자와 삭제요청자가 동일한 회원이 아닙니다")
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerDeleteRequest cartPost.CartPostRegId", err.Error()+cartPost.CartPostRegId)
		return reply, false, "", err.Error()
	}
	if !((cartNBrdNEnty.CartMmbGrdCd == bcnmafiacart.CartMmbLvBoss) || (cartNBrdNEnty.CartMmbGrdCd == bcnmafiacart.CartMmbLvUnder)) {
		err = errors.New("요청자가 관리자인 경우만 삭제 가능합니다.")
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerDeleteRequest cartPost.CartPostRegId", err.Error()+cartPost.CartPostRegId)
		return reply, false, "", err.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 한줄응원 게시물 스키마에 삭제코드 적용
	cartPost.PostStCd = bcnmafiacart.CartPostDeleted
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId}
	crdValid = db.Updates(&cartPost)
	if crdValid.RowsAffected < 1 {
		errCode, err = utility.ErrWithPrintLog(bcncommon.SystemLogDebug, "", errors.New("서버 오류가 발생하였습니다. (한줄응원 상태 삭제 코드 업데이트 실패)"))
		return reply, false, errCode, err.Error()
	}
	err = crdValid.Error
	crdValid = nil
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "OnelincheerDeleteRequest cartPost", "한줄응원 update 실패")
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"errors"
	"gorm.io/gorm"
	"time"
)

func init() {
}

// CartlMainUnifySearch : CART-01-001	카르텔  메인  통합  검색
// @Summary :
// @Description :
// @Param
// @Return
func CartlMainUnifySearch(db *gorm.DB, pRequest *bmlmafiacart.CartlMainUnifySearchReq) (bmlmafiacart.CartlMainUnifySearchReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartlMainUnifySearchReply
	)
	reply = bmlmafiacart.CartlMainUnifySearchReply{}
	return reply, true, "", ""
}

// AllMemberListSearch : CART-01-002	전체  회원  목록  검색
// @Summary :
// @Description :
// @Param
// @Return
func AllMemberListSearch(db *gorm.DB, pRequest *bmlmafiacart.AllMemberListSearchReq) (bmlmafiacart.AllMemberListSearchReply, bool, string, string) {
	var (
		reply bmlmafiacart.AllMemberListSearchReply
	)
	reply = bmlmafiacart.AllMemberListSearchReply{}
	return reply, true, "", ""
}

// AllCartlListInquiry : CART-01-003	전체  카르텔  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func AllCartlListInquiry(db *gorm.DB, pRequest *bmlmafiacart.AllCartlListInquiryReq) (bmlmafiacart.AllCartlListInquiryReply, bool, string, string) {
	var (
		reply bmlmafiacart.AllCartlListInquiryReply
	)
	reply = bmlmafiacart.AllCartlListInquiryReply{}
	return reply, true, "", ""
}

// CartlUnifySearch : CART-02-001	카르텔  통합  검색
// @Summary :
// @Description :
// @Param
// @Return
func CartlUnifySearch(db *gorm.DB, pRequest *bmlmafiacart.CartlUnifySearchReq) (bmlmafiacart.CartlUnifySearchReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartlUnifySearchReply
	)
	reply = bmlmafiacart.CartlUnifySearchReply{}
	return reply, true, "", ""
}

// CartlMemberSearch : CART-02-002	카르텔  회원  검색
// @Summary :
// @Description :
// @Param
// @Return
func CartlMemberSearch(db *gorm.DB, pRequest *bmlmafiacart.CartlMemberSearchReq) (bmlmafiacart.CartlMemberSearchReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartlMemberSearchReply
	)
	reply = bmlmafiacart.CartlMemberSearchReply{}
	return reply, true, "", ""
}

// CartlPostSearch : CART-02-003	카르텔  게시물  검색
// @Summary :
// @Description :
// @Param
// @Return
func CartlPostSearch(db *gorm.DB, pRequest *bmlmafiacart.CartlPostSearchReq) (bmlmafiacart.CartlPostSearchReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartlPostSearchReply
	)
	reply = bmlmafiacart.CartlPostSearchReply{}
	return reply, true, "", ""
}

// CartlMainInfoInquiry : CART-03-001	카르텔  메인  정보  조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlMainInfoInquiry(db *gorm.DB, pRequest *bmlmafiacart.CartlMainInfoInquiryReq) (bmlmafiacart.CartlMainInfoInquiryReply, bool, string, string) {

	var (
		reply        bmlmafiacart.CartlMainInfoInquiryReply
		mmbNtryCart  dbmlmafiacart.MmbNtryCart
		mmbCartLists []bmlmafiacart.MmbCart
		err          error
	)

	// TODO 추천카르텔 목록 조회 - 추천카르텔 DB 조회방법 설계상 확인 필요
	// 회원카르텔 목록
	err = db.Select(`*, mmb_ntry_cart.cart_ntry_st_cd AS cartl_entry_state_code
		, (SELECT com_cd_nm FROM com_cd_info WHERE com_cd = mmb_ntry_cart.cart_ntry_st_cd) AS cart_ntry_st_nm`).
		Model(&mmbNtryCart).
		Joins(`JOIN (SELECT * FROM mmb_info WHERE mmb_no = ?) mmb_info
				ON mmb_info.mmb_reg_id = mmb_ntry_cart.mmb_reg_id`, pRequest.MmbNo).
		Joins(`JOIN cart
				ON mmb_ntry_cart.cart_reg_id = cart.cart_reg_id`).
		Scan(&mmbCartLists).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : select mmbNtryCart", err.Error())
		return reply, false, "", err.Error()
	}
	reply.MmbCartList = mmbCartLists

	return reply, true, "", ""
}

// RecomCartlListInquiry : CART-03-002	추천  카르텔  목록  조회
// @Summary :
// @Description : @휴버트(관리자에서 지정하거나 회원수 많은 카르텔 조건입니다. 지금은 회원수 많은 카르텔로 10개 조회해주세요
// @Param
// @Return
func RecomCartlListInquiry(db *gorm.DB, pRequest *bmlmafiacart.RecomCartlListInquiryReq) (bmlmafiacart.RecomCartlListInquiryReply, bool, string, string) {
	var (
		reply bmlmafiacart.RecomCartlListInquiryReply
	)
	// TODO 회원수 많은 카르텔로 10개 조회
	return reply, true, "", ""
}

// CartlEntryRequest : CART-03-003	카르텔  가입  요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlEntryRequest(db *gorm.DB, bmlmmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartlEntryRequestReq) (bmlmafiacart.CartlEntryRequestReply, bool, string, string) {
	var (
		reply       bmlmafiacart.CartlEntryRequestReply
		mmbNtryCart dbmlmafiacart.MmbNtryCart
		cart        dbmlmafiacart.Cart
		err         error
		srvrTime    time.Time
	)
	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 카르텔 번호로 카르텔 조회
	cart.CartNo = pRequest.CartNo
	err = db.Model(&cart).Find(&cart).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest cart select", err.Error())
		return reply, false, "", err.Error()
	}

	// 카르텔 회원가입 테이블에 해당 카르텔에 회원이 가입되어 있는지 확인과 함께 상태코드와 승인일 등을 확인
	mmbNtryCart.CartRegId = cart.CartRegId
	mmbNtryCart.MmbRegId = bmlmmbInfo.MmbRegId
	err = db.Model(&mmbNtryCart).Find(&mmbNtryCart).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest mmbNtryCart select", err.Error())
		return reply, false, "", err.Error()
	}

	if mmbNtryCart.CartNtryStCd != "" {
		// 카르텔 회원상태가 있다면 기존 회원임.
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest cart select", "이미 가입된 회원. 카르텔명 : "+cart.CartNm)
		//return utility.MakeHResultInfo("", "이미 가입된 회원입니다.")
		// 참고 : 강제탈퇴회원은 카르텔회원가입 요청이 불가
	} else {
		// 카르텔에 가입되어 있지 않을 때
		// 카르텔 회원 등록 및 상태를 요청으로 설정
		mmbNtryCart.MmbRegId = bmlmmbInfo.MmbRegId                // 회원 등록 ID
		mmbNtryCart.CartRegId = cart.CartRegId                    // 카르텔 등록 ID
		mmbNtryCart.CartNtryStCd = bcnmafiacart.CartNtryStJoinReq // 카르텔 가입 상태 코드
		mmbNtryCart.NtryReqdt = srvrTime                          // 가입 요청일
		mmbNtryCart.CartAcqsScor = string(0)                      // 카르텔 취득점수 TODO 값의 기준은?
		mmbNtryCart.ActInfoRlseYn = bcnmafiacart.FlagY            // 활동 정보 공개 여부 TODO 값의 기준은?
		mmbNtryCart.NotiNotcYn = bcnmafiacart.FlagY               // 공지글 알림 여부 TODO 값의 기준은?
		mmbNtryCart.ComentNotcYn = bcnmafiacart.FlagY             // 댓글 알림 여부 TODO 값의 기준은?
		mmbNtryCart.CartMmbGrdCd = bcnmafiacart.CartMmbLvCommon   // 카르텔 회원 등급 코드 TODO 판단 기준 로직 필요

		// TODO 날짜 컬럼에 nil 입력이 불가하여 모델을 사용하지 못함. 날쿼리로만 가능
		//err = db.Model(&mmbNtryCart).Create(&mmbNtryCart).Error
		err = db.Exec(`INSERT INTO mmb_ntry_cart (
							mmb_reg_id
							,cart_reg_id
							,cart_ntry_st_cd
							,ntry_reqdt
							/*,ntry_aprdt*/
							/*,stop_strdt*/
							/*,stop_enddt*/
							/*,stop_reledt*/
							/*,wtddt*/
							/*,cart_acqs_scor*/
							/*,act_info_rlse_yn*/
							/*,noti_notc_yn*/
							/*,coment_notc_yn*/
							,cart_mmb_grd_cd
							/*,undbos_appott_st_cd*/
							/*,undbos_auth_regdt*/
							/*,undbos_auth_dtdissl*/
							/*,vist_tcnt*/
							) VALUES (
							?,?,?,?,?/*,?,?,?,?,?
							,?,?,?,?,?,?,?,?*/)`,
			mmbNtryCart.MmbRegId,
			mmbNtryCart.CartRegId,
			mmbNtryCart.CartNtryStCd,
			mmbNtryCart.NtryReqdt,
			mmbNtryCart.CartMmbGrdCd,
		).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : CartlEntryRequest mmbNtryCart Create", err.Error())
			return reply, false, "", err.Error()
		}
	}

	// TODO 자동가입 기능이 있다면 이곳에 처리.
	// TODO 가입 승인 조건 확인 필요
	// 가입승인일이 있다면 반환
	reply.NtryApvYn = bcnmafiacart.FlagN
	if !mmbNtryCart.NtryAprdt.IsZero() {
		reply.NtryApvYn = bcnmafiacart.FlagY
	}

	return reply, true, "", ""
}

// CartlInfoInquiry : CART-04-001	카르텔  정보  조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlInfoInquiry(db *gorm.DB, pRequest *bmlmafiacart.CartlInfoInquiryReq) (bmlmafiacart.CartlInfoInquiryReply, bool, string, string) {
	var (
		reply                   bmlmafiacart.CartlInfoInquiryReply
		cartPost                dbmlmafiacart.CartPost
		notiAndPostWithFileList bmlmafiacart.NotiAndPostWithFileList
		err                     error
	)

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry checkUseAuthCartl", err.Error())
		return reply, false, "", err.Error()
	}

	err = db.Model(&cartPost).
		Joins(`join cart_brd on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id
    		and cart_brd.brd_typ_cd = ? or cart_brd.brd_typ_cd = ?`, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdTypeNormal).
		Joins(`join (select * from cart where cart_no = ?) cart
    		on cart_brd.cart_reg_id = cart.cart_reg_id`, pRequest.CartNo).
		Joins(`right outer join post_file on cart_post.cart_post_reg_id = post_file.cart_post_reg_id`).
		Scan(&notiAndPostWithFileList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry notiAndPostWithFileList", err.Error())
		return reply, false, "", err.Error()
	}

	// TODO 공지사항, 게시판 나누어서 reply에 매핑해줘야 함.
	return reply, true, "", ""
}

// checkUseAuthCartl 카르텔 이용 가능 여부 체크
func checkUseAuthCartl(db *gorm.DB, mmbNo string, cartNo string) error {
	var (
		err         error
		mmbNtryCart dbmlmafiacart.MmbNtryCart
	)

	// 맴버의 카르텔 잠여중 여부를 확인
	err = db.Model(&mmbNtryCart).
		Joins(`join cart on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id
			and cart.cart_no = ?`, cartNo).
		Joins(`join (select * from mmb_info where mmb_no = ?) mmb_info
			 on mmb_info.mmb_reg_id = mmb_ntry_cart.mmb_reg_id`, mmbNo).
		Find(&mmbNtryCart).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry mmbNtryCart", err.Error())
		return err
	}
	// 카르텔 가입 상태가 참여중인지 여부 확인
	checkMsgNtry := getMsgNoServiceOfCartNtrySt(mmbNtryCart.CartNtryStCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "checkMsgNtry", checkMsgNtry)
	if checkMsgNtry != "ok" {
		return errors.New(checkMsgNtry)
	}

	return err
}

// 카르텔 가입 상태에 따른 서비스 이용 불가 메시지
func getMsgNoServiceOfCartNtrySt(stCd string) string {
	var rtMsg string
	switch stCd {
	case bcnmafiacart.CartNtryStJoinReq: //가입신청
		rtMsg = "가입신청이 완료되었지만, 가입심사 후 이용 가능합니다. 가입심사를 기다려 주시기 바랍니다."
	case bcnmafiacart.CartNtryStJoinReview: //가입심사중
		rtMsg = "가입심사가 진행중입니다. 가입심사 완료 후 이용 가능합니다. 가입심사결과를 기다려 주시기 바랍니다."
	case bcnmafiacart.CartNtryStJoinReject: //가입불가
		rtMsg = "가입이 불가합니다. 가입을 원하시는 경우 고객센터에 문의 바랍니다."
	case bcnmafiacart.CartNtryStJoined: //참여중
		rtMsg = "ok"
	case bcnmafiacart.CartNtryStSuspended: //정지
		rtMsg = "카르텔 회원 활동이 정지된 상태입니다."
	case bcnmafiacart.CartNtryStWithdrawal: //탈퇴
		rtMsg = "탈퇴한 카르텔은 가입조건을 확인 후 재가입하여 이용하시기 바랍니다."
	case bcnmafiacart.CartNtryStBanned: //강제탈퇴
		rtMsg = "카르텔에서 강제탈퇴 되어 이용하실 수 없습니다."
	case "": // 미가입 카르텔
		rtMsg = "미가입 카르텔은 이용하실 수 없습니다."
	}
	return rtMsg
}

// PostListInquiry : CART-04-002	게시물  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func PostListInquiry(db *gorm.DB, pRequest *bmlmafiacart.PostListInquiryReq) (bmlmafiacart.PostListInquiryReply, bool, string, string) {
	var (
		reply                   bmlmafiacart.PostListInquiryReply
		cartPost                dbmlmafiacart.CartPost
		notiAndPostWithFileList bmlmafiacart.NotiAndPostWithFileList
		err                     error
	)

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry checkUseAuthCartl", err.Error())
		return reply, false, "", err.Error()
	}

	err = db.Model(&cartPost).
		Joins(`join cart_brd on cart_post.cart_brd_reg_id = cart_brd.cart_brd_reg_id
    		and cart_brd.brd_typ_cd = `, bcnmafiacart.CartBrdTypeNormal).
		Joins(`join (select * from cart where cart_no = ?) cart
    		on cart_brd.cart_reg_id = cart.cart_reg_id`, pRequest.CartNo).
		Joins(`right outer join post_file on cart_post.cart_post_reg_id = post_file.cart_post_reg_id`).
		Scan(&notiAndPostWithFileList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry notiAndPostWithFileList", err.Error())
		return reply, false, "", err.Error()
	}

	// TODO 공지사항, 게시판 나누어서 reply에 매핑해줘야 함.
	return reply, true, "", ""
}

// CartlMenuInquiry : CART-04-003	카르텔  메뉴  조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlMenuInquiry(db *gorm.DB, pRequest *bmlmafiacart.CartlMenuInquiryReq) (bmlmafiacart.CartlMenuInquiryReply, bool, string, string) {
	var (
		reply   bmlmafiacart.CartlMenuInquiryReply
		mmbInfo dbmlmafiamem.MmbInfo
		cartBrd dbmlmafiacart.CartBrd
		err     error
	)

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry checkUseAuthCartl", err.Error())
		return reply, false, "", err.Error()
	}

	// 회원의 카르텔 회원 등급, 닉네임, 프로필 카드 이미지
	err = db.Model(&mmbInfo).
		Where("mmb_no", pRequest.MmbNo).
		Joins(`join (select cart_reg_id, mmb_reg_id, cart_mmb_grd_cd from mmb_ntry_cart) mmb_ntry_cart
    		on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`join nft_crd
    		on nft_crd.nft_crd_reg_id = mmb_info.prof_nft_crd_reg_id
    		and nft_crd.cur_ownr_mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`join nft_crd_img
    		on nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id`).
		Scan(&reply).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuInquiry reply", err.Error())
		return reply, false, "", err.Error()
	}

	// 카르텔의 게시판 목록
	err = db.Model(&cartBrd).
		Joins(`join (select * from cart where cart_no = ?/*카르텔 번호*/) cart
			on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Scan(&cartBrd).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlMenuInquiry cartBrd", err.Error())
		return reply, false, "", err.Error()
	}
	//reply.Brd = bmlmafiacart.Brd(cartBrd)

	// TODO reply에 매핑해줘야 함.
	return reply, true, "", ""
}

// CartlMenuBookmarkRegReleaseRequest : CART-04-004	카르텔  메뉴  즐겨찾기  등록/해제 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlMenuBookmarkRegReleaseRequest(db *gorm.DB,
	pRequest *bmlmafiacart.CartlMenuBookmarkRegReleaseRequestReq) (bmlmafiacart.CartlMenuBookmarkRegReleaseRequestReply, bool, string, string) {
	var (
		reply          bmlmafiacart.CartlMenuBookmarkRegReleaseRequestReply
		mmbCartBrdBkmk dbmlmafiacart.MmbCartBrdBkmk
		err            error
	)

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry checkUseAuthCartl", err.Error())
		return reply, false, "", err.Error()
	}

	// 해당 게시판 즐겨찾기 조회
	db = db.Model(&mmbCartBrdBkmk).
		Joins(`join (select * from mmb_info where mmb_no = ?/*회원번호*/) mmb_info
			on mmb_info.mmb_reg_id = mmb_cart_brd_bkmk.mmb_reg_id`, pRequest.MmbNo).
		Joins(`join mmb_ntry_cart on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`join (select * from cart where cart_no = ?/*카르텔번호*/) cart
    		on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, pRequest.CartNo).
		Joins(`join (select * from cart_brd where brd_no = ?/*게시판번호*/) cart_brd
			on cart_brd.cart_reg_id = cart.cart_reg_id`, pRequest.BrdNo)
	//게시판즐겨찾기여부에 따라 삭제할지 추가할지 여부가 결정됨
	if pRequest.BrdBkmkYn != bcnmafiacart.FlagY {
		// 즐겨찾기 조회 삭제
		// TODO 조회한 것을 한 트랜젝션에 가능한지 확인 필요
		err = db.Find(&mmbCartBrdBkmk).Delete(&mmbCartBrdBkmk).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry Find mmbCartBrdBkmk", err.Error())
			return reply, false, "", err.Error()
		}
		// 즐겨찾기 삭제
		//err = db.Delete(&mmbCartBrdBkmk).Error
		//if err != nil {
		//	utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry Delete mmbCartBrdBkmk", err.Error())
		//	return reply, false, "", err.Error()
		//}
	} else {
		// 즐겨찾기 추가
		// TODO 조회한 것을 한 트랜젝션에 가능한지 확인 필요
		err = db.Find(&mmbCartBrdBkmk).Create(&mmbCartBrdBkmk).Error
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry Find mmbCartBrdBkmk", err.Error())
			return reply, false, "", err.Error()
		}
		// 즐겨찾기 추가
		//err = db.Create(&mmbCartBrdBkmk).Error
		//if err != nil {
		//	utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry Create mmbCartBrdBkmk", err.Error())
		//	return reply, false, "", err.Error()
		//}
	}
	// 카르텔 번호로 게시판을 찾고 게시판의 등록 아이디로 즐겨찾기에서 중복이 있는지 확인 후 있으면 동일한 등록아이디를 업데이트하고 없다면 생성

	// TODO reply에 매핑해줘야 함.
	return reply, true, "", ""
}

// CartlInvitationMemberListInquiry : CART-05-001	카르텔  초대  회원  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlInvitationMemberListInquiry(db *gorm.DB,
	pRequest *bmlmafiacart.CartlInvitationMemberListInquiryReq) (bmlmafiacart.CartlInvitationMemberListInquiryReply, bool, string, string) {
	var (
		err             error
		mmbList         []bmlmafiacart.Mmb
		reply           bmlmafiacart.CartlInvitationMemberListInquiryReply
		mmbCartFrndIvtn dbmlmafiacart.MmbCartFrndIvtn
	)

	err = db.Model(&mmbCartFrndIvtn).
		Joins(`join (select * from mmb_info where mmb_no = ?/*회원번호*/) mmb_info
    		on mmb_info.mmb_reg_id = mmb_cart_frnd_ivtn.mmb_reg_id`, pRequest.MmbNo).
		Joins(`join mmb_ntry_cart
    		on mmb_ntry_cart.mmb_reg_id = mmb_info.mmb_reg_id`).
		Joins(`join (select * from cart where cart_no = ?/*카르텔번호*/) cart
    		on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`, pRequest.CartNo).
		Scan(&mmbList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationMemberListInquiry mmbList", err.Error())
		return reply, false, "", err.Error()
	}

	// TODO reply에 매핑해줘야 함.
	reply.MmbList = mmbList
	return reply, true, "", ""
}

// CartlInvitationRequest : CART-05-002	카르텔  초대  요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlInvitationRequest(db *gorm.DB, pRequest *bmlmafiacart.CartlInvitationRequestReq) (bmlmafiacart.CartlInvitationRequestReply, bool, string, string) {
	var (
		reply    bmlmafiacart.CartlInvitationRequestReply
		err      error
		srvrTime time.Time
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// TODO 요청자가 카르텔 회원인지 확인
	// TODO 초대된 회원이 같은 카르텔에 기존에 이미 가입되었던 적이 있다면 충돌이 발생할 수 있음.
	// TODO - 초대 회원 목록 조회 무엇을 뜻하는가?
	//    - 초대 승인 대기중인?
	//    - 초대 되었던 지금까지의 모든 목록?
	//    - 내가 초대한??
	err = db.Exec(`insert into mmb_cart_frnd_ivtn
			select (select mmb_reg_id from mmb_info where mmb_no = "?"/*초대회원번호*/) as mmb_reg_id,
					(select cart_reg_id from cart where cart_no = "?"/*카르텔 등록번호*/) as cart_reg_id,
					? as nrst_invdt`, pRequest.MmbNo, pRequest.CartNo, srvrTime.String()).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInvitationRequest Exec", err.Error())
		return reply, false, "", err.Error()
	}

	return reply, true, "", ""
}

// CartlBoardListInquiry : CART-10-001 게시판 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardListInquiry(db *gorm.DB, pRequest *bmlmafiacart.CartlBoardListInquiryReq) (bmlmafiacart.CartlBoardListInquiryReply, bool, string, string) {
	var (
		reply       bmlmafiacart.CartlBoardListInquiryReply
		cartBrdList []bmlmafiacart.CartBrdList
		cartBrd     dbmlmafiacart.CartBrd
		err         error
	)

	err = db.Model(&cartBrd).
		Joins(`join (select * from cart where cart_no = ?/*카르텔번호*/) cart
			on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Scan(&cartBrdList).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardListInquiry cartBrdList", err.Error())
		return reply, false, "", err.Error()
	}

	reply.CartBrdList = cartBrdList
	return reply, true, "", ""
}

// CartlBoardRegRequest : CART-10-002 게시판 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardRegRequest(db *gorm.DB, pRequest *bmlmafiacart.CartlBoardRegRequestReq) (bmlmafiacart.CartlBoardRegRequestReply, bool, string, string) {
	var (
		reply       bmlmafiacart.CartlBoardRegRequestReply
		cart        dbmlmafiacart.Cart
		cartBrd     dbmlmafiacart.CartBrd
		cartBrdAuth dbmlmafiacart.CartBrdAuth

		err error
	)

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest checkUseAuthCartl", err.Error())
		return reply, false, "", err.Error()
	}

	// 카르텔 번호로 등록아이디 찾기
	err = db.Model(&cart).Where("cart_no", pRequest.CartNo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest cart", err.Error())
		return reply, false, "", err.Error()
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest cart", cart.CartNo, ", reg = ", cart.CartRegId)

	// 게시판 및 권한 등록
	tx := db.Begin()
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
	cartBrd.CartBrdRegId = utility.MakeBizID("CB", 4) //카르텔게시판등록ID
	cartBrd.CartRegId = cart.CartRegId                //카르텔등록ID
	cartBrd.BrdTypCd = bcnmafiacart.CartBrdTypeNormal //게시판유형코드
	cartBrd.BrdNm = pRequest.BrdNm                    //게시판명
	cartBrd.BrdNo = utility.MakeBizID("CBN", 3)       //게시판번호 TODO 번호 명명 규칙에 따른 수정 필요
	cartBrd.BrdStCd = bcnmafiacart.CartBrdReg         //게시판상태코드
	cartBrd.ApndImgFileCnt = 0                        //첨부이미지파일수
	cartBrd.ApndVideoFileCnt = 0                      //첨부동영상파일수
	cartBrd.SrtSeq = 0                                //정렬순서
	cartBrd.RlseYn = pRequest.BrdRlseYn               //공개여부

	// 카르텔 보드 생성
	err = tx.Model(&cartBrd).Create(&cartBrd).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest insert cart", err.Error())
		return reply, false, "", err.Error()
	}

	// 권한정보가 없을 경우 오류
	if len(pRequest.BrdAuth) == 0 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest 요청에 게시판 권한 정보가 누락", pRequest.BrdAuth)
		return reply, false, "", "요청에 게시판 권한 정보가 누락되었습니다."
	}

	//var reqBrdAuth bmlmafiacart.CartlBrdAuth
	for _, reqBrdAuth := range pRequest.BrdAuth {
		// 게시판 권한
		cartBrdAuth.InitCartBrdAuth()
		cartBrdAuth.CartBrdRegId = cartBrd.CartBrdRegId    //카르텔게시판등록ID
		cartBrdAuth.CartMmbGrdCd = reqBrdAuth.CartMmbGrdCd //카르텔회원등급코드
		cartBrdAuth.Reg = reqBrdAuth.WritYn                //등록
		cartBrdAuth.Inq = reqBrdAuth.RdYn                  //조회
		cartBrdAuth.Chg = reqBrdAuth.ChgYn                 //수정
		cartBrdAuth.Del = reqBrdAuth.DelYn                 //삭제
		cartBrdAuth.Mvg = reqBrdAuth.WritYn                //이동

		// 게시판 권한 생성
		err = tx.Model(&cartBrdAuth).Create(&cartBrdAuth).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "CartlBoardRegRequest insert cart", err.Error())
			return reply, false, "", err.Error()
		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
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
// @Param
// @Return
func CartlBoardChangeRequest(db *gorm.DB, pRequest *bmlmafiacart.CartlBoardChangeRequestReq) (bmlmafiacart.CartlBoardChangeRequestReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartlBoardChangeRequestReply
	)
	reply = bmlmafiacart.CartlBoardChangeRequestReply{}
	return reply, true, "", ""
}

// CartlBoardDeleteRequest : CART-10-004 게시판 삭제 오청
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardDeleteRequest(db *gorm.DB,
	pRequest *bmlmafiacart.CartlBoardDeleteRequestReq) (bmlmafiacart.CartlBoardDeleteRequestReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartlBoardDeleteRequestReply
	)
	reply = bmlmafiacart.CartlBoardDeleteRequestReply{}
	return reply, true, "", ""
}

// CartlBoardauthoritypolicyinquiry : CART-10-005	게시판  권한  정책  조회
// @Summary :
// @Description :
// @Param
// @Return
func CartlBoardauthoritypolicyinquiry(db *gorm.DB,
	pRequest *bmlmafiacart.CartlBoardauthoritypolicyinquiryReq) (bmlmafiacart.CartlBoardauthoritypolicyinquiryReply, bool, string, string) {
	var (
		reply bmlmafiacart.CartlBoardauthoritypolicyinquiryReply
	)
	reply = bmlmafiacart.CartlBoardauthoritypolicyinquiryReply{}
	return reply, true, "", ""
}

// CommentListInquiry : CART-15-001	댓글  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func CommentListInquiry(db *gorm.DB, pRequest *bmlmafiacart.CommentListInquiryReq) (bmlmafiacart.CommentListInquiryReply, bool, string, string) {
	var (
		reply      bmlmafiacart.CommentListInquiryReply
		postComent dbmlmafiacart.PostComent
		err        error
	)

	// 맴버의 카르텔 잠여중 여부를 확인
	err = checkUseAuthCartl(db, pRequest.MmbNo, pRequest.CartNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CartlInfoInquiry checkUseAuthCartl", err.Error())
		return reply, false, "", err.Error()
	}

	err = db.Model(&postComent).
		Joins(`join (select * from cart_post where bltn_no = ?/*게시번호*/) cart_post
 			on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
		Joins(`join cart_brd
    		on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`).
		Joins(`join (select * from cart where cart_no = ?/*카르텔 번호*/) cart
			on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Scan(&postComent).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CommentListInquiry postComent", err.Error())
		return reply, false, "", err.Error()
	}

	// TODO reply에 매핑해줘야 함.
	return reply, true, "", ""
}

// CommentRegRequest : CART-15-002	댓글  등록  요청
// @Summary :
// @Description :
// @Param
// @Return
func CommentRegRequest(db *gorm.DB, pRequest *bmlmafiacart.CommentRegRequestReq) (bmlmafiacart.CommentRegRequestReply, bool, string, string) {
	var (
		reply bmlmafiacart.CommentRegRequestReply
	)
	reply = bmlmafiacart.CommentRegRequestReply{}
	return reply, true, "", ""
}

// CommentChangeRequest : CART-15-003	댓글  수정  요청
// @Summary :
// @Description :
// @Param
// @Return
func CommentChangeRequest(db *gorm.DB, pRequest *bmlmafiacart.CommentChangeRequestReq) (bmlmafiacart.CommentChangeRequestReply, bool, string, string) {
	var (
		reply bmlmafiacart.CommentChangeRequestReply
	)
	reply = bmlmafiacart.CommentChangeRequestReply{}
	return reply, true, "", ""
}

// CommentDeleteRequest : CART-15-004	댓글  삭제  요청
// @Summary :
// @Description :
// @Param
// @Return
func CommentDeleteRequest(db *gorm.DB, pRequest *bmlmafiacart.CommentDeleteRequestReq) (bmlmafiacart.CommentDeleteRequestReply, bool, string, string) {
	var (
		reply bmlmafiacart.CommentDeleteRequestReply
	)
	reply = bmlmafiacart.CommentDeleteRequestReply{}
	return reply, true, "", ""
}

// CommentDeclarationRequest : CART-15-005	댓글  신고  요청
// @Summary :
// @Description :
// @Param
// @Return
func CommentDeclarationRequest(db *gorm.DB, pRequest *bmlmafiacart.CommentDeclarationRequestReq) (bmlmafiacart.CommentDeclarationRequestReply, bool, string, string) {
	var (
		reply bmlmafiacart.CommentDeclarationRequestReply
	)
	reply = bmlmafiacart.CommentDeclarationRequestReply{}
	return reply, true, "", ""
}

// SympatyRegChangeRequest : CART-16-001	공감  등록/수정  요청
// @Summary :
// @Description :
// @Param
// @Return
func SympatyRegChangeRequest(db *gorm.DB, pRequest *bmlmafiacart.SympatyRegChangeRequestReq) (bmlmafiacart.SympatyRegChangeRequestReply, bool, string, string) {
	var (
		reply bmlmafiacart.SympatyRegChangeRequestReply
	)
	reply = bmlmafiacart.SympatyRegChangeRequestReply{}
	return reply, true, "", ""
}

// SympatyListInquiry : CART-16-002	공감  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func SympatyListInquiry(db *gorm.DB, pRequest *bmlmafiacart.SympatyListInquiryReq) (bmlmafiacart.SympatyListInquiryReply, bool, string, string) {
	var (
		reply bmlmafiacart.SympatyListInquiryReply
	)
	reply = bmlmafiacart.SympatyListInquiryReply{}
	return reply, true, "", ""
}

// RegExclusiveUseBoardListInquiry : CART-17-001	등록용  게시판  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func RegExclusiveUseBoardListInquiry(db *gorm.DB, pRequest *bmlmafiacart.RegExclusiveUseBoardListInquiryReq) (bmlmafiacart.RegExclusiveUseBoardListInquiryReply, bool, string, string) {
	var (
		reply bmlmafiacart.RegExclusiveUseBoardListInquiryReply
	)
	reply = bmlmafiacart.RegExclusiveUseBoardListInquiryReply{}
	return reply, true, "", ""
}

// PostInfoInquiry : CART-17-002	게시물  정보  조회
// @Summary :
// @Description :
// @Param
// @Return
func PostInfoInquiry(db *gorm.DB, pRequest *bmlmafiacart.PostInfoInquiryReq) (bmlmafiacart.PostInfoInquiryReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostInfoInquiryReply
	)
	reply = bmlmafiacart.PostInfoInquiryReply{}
	return reply, true, "", ""
}

// PostRegRequest : CART-17-003	게시물  등록  요청
// @Summary :
// @Description :
// @Param
// @Return
func PostRegRequest(db *gorm.DB, mmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostRegRequestReq) (bmlmafiacart.PostRegRequestReply, bool, string, string) {
	var (
		reply         bmlmafiacart.PostRegRequestReply
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
		cartBrdAuth   dbmlmafiacart.CartBrdAuth
		err           error
	)

	// 1. 회원의 카르텔 맴버 확인 및 게시글 권한 확인
	cartNBrdNEnty, err = checkUseAuthCartlAndPostAuth(db, mmbInfo.MmbRegId, pRequest.MmbNo, pRequest.CartNo, pRequest.BrdNo)
	if err != nil {
		return reply, false, "", err.Error()
	}

	// 카르텔 맴버 확인
	if cartNBrdNEnty.CartRegId == "" {
		// 값이 없으면 맴버가 아님
		utility.PrintLog(bcncommon.SystemLogDebug, "회원이 카르텔 맴버가 아님")
		return reply, false, "", "카르텔 맴버가 아닙니다. 먼저 카르텔에 가입 후 게시판 작성이 가능합니다."
	}

	// 카르텔 가입 상태가 참여중인지 여부 확인
	msg := getMsgNoServiceOfCartNtrySt(cartNBrdNEnty.CartNtryStCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "checkMsgNtry", msg)
	if msg != "ok" {
		// 참여중이지 않음
		utility.PrintLog(bcncommon.SystemLogDebug, msg+" "+cartNBrdNEnty.CartNtryStCd)
		return reply, false, "", msg
	}

	// 해당 게시판의 권한 확인
	cartBrdAuth.CartBrdRegId = cartNBrdNEnty.CartBrdRegId
	cartBrdAuth.CartMmbGrdCd = cartNBrdNEnty.CartMmbGrdCd
	err = db.Model(&cartBrdAuth).Find(&cartBrdAuth).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest cartBrdAuth", err.Error())
		return reply, false, "", err.Error()
	}

	if cartBrdAuth.Reg == "N" {
		utility.PrintLog(bcncommon.SystemLogDebug, "cartBrdAuth.Reg", "게시판 등록 권한이 없음")
		return reply, false, "", "게시판에 게시물을 등록할 수 있는 권한이 없습니다."
	}

	// 2. 트랜잭션 시작
	tx := db.Begin()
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
	srvrTime, _ := utility.GetSrvrTime(db)

	// 3. 게시물 등록
	cartPost := dbmlmafiacart.CartPost{
		CartPostRegId:     utility.MakeBizID("CC", 4),
		CartBrdRegId:      cartNBrdNEnty.CartBrdRegId,
		PrtsCartPostRegId: "",
		PostLvl:           0,
		MmbRegId:          mmbInfo.MmbRegId,
		BltnNo:            0,
		Title:             "",
		Ctt:               pRequest.PostCtt,
		PostStCd:          "",
		FileApndYn:        pRequest.FileApndYn,
		VotYn:             pRequest.VotYn,
		FileTotCnt:        int64(len(pRequest.PostFileList)),
		ComentTotCnt:      0,
		Regdt:             srvrTime,
		Regr:              mmbInfo.MmbRegId,
		//ComentWrtgYn:      pRequest., // TODO 요청에 댓글 작성 여부가 누락된듯
	}
	err = tx.Model(&cartPost).Create(&cartPost).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest cartPost create", "게시물 생성 실패")
		return reply, false, "", err.Error()
	}

	// 4. 첨부파일 여부에 따른 첨부파일 등록
	if pRequest.FileApndYn == bcnmafiacart.FlagY {
		var regSeq int64
		for _, v := range pRequest.PostFileList {
			// 게시물 첨부파일 정보
			postFile := dbmlmafiacart.PostFile{
				CartPostRegId: cartPost.CartPostRegId,
				RegSeq:        0,
				ApndFileDvCd:  v.ApndFileDvCd,
				FilePhycPath:  "",
				FileLogicPath: v.FileUrl,
				FileNm:        "",
				FileSz:        "",
				Regdt:         srvrTime,
				Regr:          mmbInfo.MmbRegId,
			}
			// 게시물 번호 가장 큰 수 조회
			row := tx.Model(&postFile).Select("max(req_seq)").Row()
			err = row.Scan(&regSeq)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postFile req_seq", "파일리스트 등록 실패 v.FileUrl : ", v.FileUrl)
				return reply, false, "", err.Error()
			}
			// 게시물 첨부파일 순번 설정
			postFile.RegSeq = regSeq + 1
			// 게시물 첨부파일 등록
			err = tx.Model(&postFile).Create(&postFile).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postFile create", "파일리스트 등록 실패 v.FileUrl : ", v.FileUrl)
				return reply, false, "", err.Error()
			}
		}
	}

	// 5. 투표여부에 따른 투표정보 등록
	if pRequest.VotYn == bcnmafiacart.FlagY {
		var startDt, endDt time.Time
		// 투표시작시간
		startDt, err = time.Parse(time.RFC3339, pRequest.VotInfo.VotStrdt)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest vot startDt", "투표시작시간 오류 : ", startDt)
			return reply, false, "", err.Error()
		}
		// 투표종료시간
		endDt, err = time.Parse(time.RFC3339, pRequest.VotInfo.VotStrdt)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest vot endDt", "투표종료시간 오류 : ", endDt)
			return reply, false, "", err.Error()
		}
		// 투표정보
		postVot := dbmlmafiacart.PostVot{
			PostVotRegId:  utility.MakeBizID("V", 5),
			CartPostRegId: cartPost.CartPostRegId,
			VotTitle:      pRequest.VotInfo.VotTitle,
			VotStrdt:      startDt,
			VotEnddt:      endDt,
			VotTypCd:      pRequest.VotInfo.VotTypCd,
			Regdt:         srvrTime,
			Regr:          mmbInfo.MmbRegId,
		}
		// 투표정보 등록
		err = tx.Model(&postVot).Create(&postVot).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVot create", err.Error())
			return reply, false, "", err.Error()
		}
		// 투표항목
		var regSeq int64
		for i, v := range pRequest.VotList {
			postVotItem := dbmlmafiacart.PostVotItem{
				VotItemRegId: utility.MakeBizID("VC", 4),
				PostVotRegId: postVot.PostVotRegId,
				ItemNm:       v.VotItemNm,
				SrtSeq:       int64(i),
				Regdt:        srvrTime,
				VotItemNo:    string(i),
			}
			// 투표항목 등록
			err = tx.Model(&postVotItem).Create(&postVotItem).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVotItem create", err.Error())
				return reply, false, "", err.Error()
			}
			// 투표항목의 첨부파일
			postVotItemFile := dbmlmafiacart.PostVotItemFile{
				VotItemRegId: postVotItem.VotItemRegId,
				Regdt:        srvrTime,
				Regr:         mmbInfo.MmbRegId,
			}
			// 투표항목의 첨부파일 순번 최대값 조회
			row := tx.Model(&postVotItemFile).Select("max(req_seq)").Row()
			err = row.Scan(&regSeq)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVotItemFile req_seq", "투표항목의 첨부파일 등록 실패 v.FileUrl : ", postVotItemFile.VotItemRegId)
				return reply, false, "", err.Error()
			}
			// 투표항목의 첨부파일 등록
			err = tx.Model(&postVotItemFile).Create(&postVotItemFile).Error
			if err != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "PostRegRequest postVotItemFile create", err.Error())
				return reply, false, "", err.Error()
			}
		}
	}
	// 6. 트랜잭션 종료
	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return reply, false, "", txErr.Error()
	}

	// TODO reply에 매핑해줘야 함.
	reply = bmlmafiacart.PostRegRequestReply{}
	return reply, true, "", ""
}

// 회원의 카르텔 맴버 확인 및 게시판 조회
func checkUseAuthCartlAndPostAuth(db *gorm.DB, pMmbRegId string, pMmbNo string, pCartNo string, pCartBrdNo string) (bmlmafiacart.CartNBrdNEnty, error) {
	var (
		err           error
		mmbNtryCart   dbmlmafiacart.MmbNtryCart
		cartNBrdNEnty bmlmafiacart.CartNBrdNEnty
	)

	// 회원등록아이디 또는 회원번호로 카르텔가입 확인하기
	db = db.Model(&mmbNtryCart)
	if pMmbRegId != "" && pMmbNo == "" {
		db = db.Where("mmb_reg_id", pMmbRegId)
	} else if pMmbRegId == "" && pMmbNo != "" {
		db = db.Where("mmb_no", pMmbNo)
	} else if pMmbRegId != "" && pMmbNo != "" {
		db = db.Where("mmb_no", pMmbNo).Where("mmb_reg_id", pMmbRegId)
	} else {
		utility.PrintLog(bcncommon.SystemLogDebug, "checkUseAuthCartlAndPostAuth pMmbRegId, pMmbNo", "회원등록아이디와 회원번호가 없습니다.")
		return cartNBrdNEnty, errors.New("회원등록아이디와 회원번호가 없습니다")
	}
	if err = db.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "checkUseAuthCartlAndPostAuth mmbNtryCart", err.Error())
		return cartNBrdNEnty, err
	}

	// 카르텔과 카르텔게시판 조회하기
	err = db.Joins(`join (select * from cart where cart_no = "` + pCartNo + `"/*카르텔번호*/) cart
    		on cart.cart_reg_id = mmb_ntry_cart.cart_reg_id`).
		Joins(`join (select * from cart_brd where brd_no = "` + pCartBrdNo + `"/*카르텔게시판번호*/) cart_brd
    		on cart_brd.cart_reg_id = mmb_ntry_cart.cart_reg_id`).
		Find(&cartNBrdNEnty).Error
	if err = db.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "checkUseAuthCartlAndPostAuth cartNBrdNEnty", err.Error())
		return cartNBrdNEnty, err
	}

	return cartNBrdNEnty, err
}

// PostChangeRequest : CART-17-004	게시물  수정  요청
// @Summary :
// @Description :
// @Param
// @Return
func PostChangeRequest(db *gorm.DB, pRequest *bmlmafiacart.PostChangeRequestReq) (bmlmafiacart.PostChangeRequestReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostChangeRequestReply
	)
	reply = bmlmafiacart.PostChangeRequestReply{}
	return reply, true, "", ""
}

// PostDeleteRequest : CART-17-005	게시물  삭제  요청
// @Summary :
// @Description :
// @Param
// @Return
func PostDeleteRequest(db *gorm.DB, pRequest *bmlmafiacart.PostDeleteRequestReq) (bmlmafiacart.PostDeleteRequestReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostDeleteRequestReply
	)
	reply = bmlmafiacart.PostDeleteRequestReply{}
	return reply, true, "", ""
}

// PostMovingRequest : CART-17-006	게시물  이동  요청
// @Summary :
// @Description :
// @Param
// @Return
func PostMovingRequest(db *gorm.DB, pRequest *bmlmafiacart.PostMovingRequestReq) (bmlmafiacart.PostMovingRequestReply, bool, string, string) {
	var (
		reply bmlmafiacart.PostMovingRequestReply
	)
	reply = bmlmafiacart.PostMovingRequestReply{}
	return reply, true, "", ""
}

// NoticemttrsListInquiry : CART-19-001	공지사항  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsListInquiry(db *gorm.DB, pSocCertInfo *bmlmafiacart.NoticemttrsListInquiryReq) (bmlmafiacart.NoticemttrsListInquiryReply, bool, string, string) {
	var (
		reply bmlmafiacart.NoticemttrsListInquiryReply
	)
	reply = bmlmafiacart.NoticemttrsListInquiryReply{}
	return reply, true, "", ""
}

// NoticemttrsInfoInquiry : CART-19-002	공지사항  정보  조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsInfoInquiry(db *gorm.DB, pSocCertInfo *bmlmafiacart.NoticemttrsInfoInquiryReq) (bmlmafiacart.NoticemttrsInfoInquiryReply, bool, string, string) {
	var (
		reply bmlmafiacart.NoticemttrsInfoInquiryReply
	)
	reply = bmlmafiacart.NoticemttrsInfoInquiryReply{}
	return reply, true, "", ""
}

// NoticemttrsRegRequest : CART-19-003	공지사항  등록  요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsRegRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.NoticemttrsRegRequestReq) (bmlmafiacart.NoticemttrsRegRequestReply, bool, string, string) {

	var (
		reply bmlmafiacart.NoticemttrsRegRequestReply
	)
	reply = bmlmafiacart.NoticemttrsRegRequestReply{}
	return reply, true, "", ""
}

// NoticemttrsChangeRequest : CART-19-004	공지사항  수정  요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsChangeRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.NoticemttrsChangeRequestReq) (bmlmafiacart.NoticemttrsChangeRequestReply, bool, string, string) {

	var (
		reply bmlmafiacart.NoticemttrsChangeRequestReply
	)
	reply = bmlmafiacart.NoticemttrsChangeRequestReply{}
	return reply, true, "", ""
}

// NoticemttrsDeleteRequest : CART-19-005	공지사항  삭제  요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsDeleteRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.NoticemttrsDeleteRequestReq) (bmlmafiacart.NoticemttrsDeleteRequestReply, bool, string, string) {

	var (
		reply bmlmafiacart.NoticemttrsDeleteRequestReply
	)
	reply = bmlmafiacart.NoticemttrsDeleteRequestReply{}
	return reply, true, "", ""
}

// L1chrListInquiry : CART-20-001	한줄응원  목록  조회
// @Summary :
// @Description :
// @Param
// @Return
func L1chrListInquiry(db *gorm.DB, pSocCertInfo *bmlmafiacart.L1chrListInquiryReq) (bmlmafiacart.L1chrListInquiryReply, bool, string, string) {

	var (
		reply bmlmafiacart.L1chrListInquiryReply
	)
	reply = bmlmafiacart.L1chrListInquiryReply{}
	return reply, true, "", ""
}

// L1chrInfoInquiry : CART-20-002	한줄응원  정보  조회
// @Summary :
// @Description :
// @Param
// @Return
func L1chrInfoInquiry(db *gorm.DB, pSocCertInfo *bmlmafiacart.L1chrInfoInquiryReq) (bmlmafiacart.L1chrInfoInquiryReply, bool, string, string) {

	var (
		reply bmlmafiacart.L1chrInfoInquiryReply
	)
	reply = bmlmafiacart.L1chrInfoInquiryReply{}
	return reply, true, "", ""
}

// L1chrRegRequest : CART-20-003	한줄응원  등록  요청
// @Summary :
// @Description :
// @Param
// @Return
func L1chrRegRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.L1chrRegRequestReq) (bmlmafiacart.L1chrRegRequestReply, bool, string, string) {

	var (
		reply bmlmafiacart.L1chrRegRequestReply
	)
	reply = bmlmafiacart.L1chrRegRequestReply{}
	return reply, true, "", ""
}

// L1chrChangeRequest : CART-20-004	한줄응원  수정  요청
// @Summary :
// @Description :
// @Param
// @Return
func L1chrChangeRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.L1chrChangeRequestReq) (bmlmafiacart.L1chrChangeRequestReply, bool, string, string) {

	var (
		reply bmlmafiacart.L1chrChangeRequestReply
	)
	reply = bmlmafiacart.L1chrChangeRequestReply{}
	return reply, true, "", ""
}

// L1chrDeleteRequest : CART-20-005	한줄응원  삭제  요청
// @Summary :
// @Description :
// @Param
// @Return
func L1chrDeleteRequest(db *gorm.DB, pSocCertInfo *bmlmafiacart.L1chrDeleteRequestReq) (bmlmafiacart.L1chrDeleteRequestReply, bool, string, string) {

	var (
		reply bmlmafiacart.L1chrDeleteRequestReply
	)
	reply = bmlmafiacart.L1chrDeleteRequestReply{}
	return reply, true, "", ""
}

// ApvWatgMmbListInq : 승인대기회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ApvWatgMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pApvWatgMmbListReq *bmlmafiacart.ApvWatgMmbListReq) (bool, string, string, bmlmafiacart.ApvWatgMmbListReply) {

	var apvWatgMmbListReply bmlmafiacart.ApvWatgMmbListReply
	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pApvWatgMmbListReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 승인대기목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.ntry_reqdt ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as cc1", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND cc1.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+pApvWatgMmbListReq.Srchw+"%")
		dbApvWatgMmbList = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList)
		if dbApvWatgMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbListInq-->ReadyForReturn", dbApvWatgMmbList.Error.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbListInq-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiacart.ApvWatgCartMmbList, 0)
		}

		apvWatgMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		apvWatgMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		apvWatgMmbListReply.PageInfo.Page = pageInfo.Page
		apvWatgMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		apvWatgMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", apvWatgMmbListReply

		// 언더보스일 경우 승인대기목록 조회
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.ntry_reqdt ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as cc1", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND cc1.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+pApvWatgMmbListReq.Srchw+"%")
		dbApvWatgMmbList = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList)
		if dbApvWatgMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", dbApvWatgMmbList.Error.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiacart.ApvWatgCartMmbList, 0)
		}

		apvWatgMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		apvWatgMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		apvWatgMmbListReply.PageInfo.Page = pageInfo.Page
		apvWatgMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		apvWatgMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", apvWatgMmbListReply

	} else {

		return false, "", "권한이 없습니다.", apvWatgMmbListReply
	}
}

// CartMmbListInq : 카르텔회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiacart.CartMmbListReq) (bool, string, string, bmlmafiacart.CartMmbListReply) {

	var cartMmbListReply bmlmafiacart.CartMmbListReply
	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartMmbListReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 카르텔회원목록조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.cart_mmb_grd_cd ASC, ntry_aprdt DESC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, mnc.cart_mmb_grd_cd, cci.com_cd_nm")
		dbCartMmbList = dbCartMmbList.Table("(?) as cc1", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartMmbListReq.CartNo, "%"+pCartMmbListReq.Srchw+"%")
		dbCartMmbList = dbCartMmbList.Scan(&cartMmbListReply.CartMmbList)
		if dbCartMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", dbCartMmbList.Error.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartMmbList == nil {
			cartMmbListReply.CartMmbList = make([]bmlmafiacart.CartMmbList, 0)
		}

		cartMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartMmbListReply.PageInfo.Page = pageInfo.Page
		cartMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartMmbListReply

		// 언더보스이며 언더보스임명이 되있을 때 카르텔회원목록조회
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.cart_mmb_grd_cd ASC, ntry_aprdt DESC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, mnc.cart_mmb_grd_cd, cci.com_cd_nm")
		dbCartMmbList = dbCartMmbList.Table("(?) as cc1", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartMmbListReq.CartNo, "%"+pCartMmbListReq.Srchw+"%")
		dbCartMmbList = dbCartMmbList.Scan(&cartMmbListReply.CartMmbList)
		if dbCartMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", dbCartMmbList.Error.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartMmbList == nil {
			cartMmbListReply.CartMmbList = make([]bmlmafiacart.CartMmbList, 0)
		}

		cartMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartMmbListReply.PageInfo.Page = pageInfo.Page
		cartMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartMmbListReply

	} else {
		return false, "", "권한이 없습니다", cartMmbListReply
	}

}

// CartMmbApv : 카르텔회원승인
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbApv(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvInfoReq *bmlmafiacart.MmbApvInfoReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs
	now := time.Now()

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbApvInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스나 언더보스일 경우 승인대기목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ?
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = ?
		`, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo, now)

		if dbMmbApv.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_c	art mnc
		INNER mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ?
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = ?
		`, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo, now)

		if dbMmbApv.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", ""
	}
}

// CartMmbApvDel : 카르텔회원승인삭제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbApvDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvDelInfoReq *bmlmafiacart.MmbApvDelInfoReq) (bool, string, string) {

	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 승인대기회원 삭제
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		subQuery1 := db.Select("mi.mmb_reg_id").Table("mmb_info mi").Where("mmb_no = ?", pMmbApvDelInfoReq.ApvMmbNo)
		subQuery2 := db.Select("c.cart_reg_id").Table("cart c").Where("c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
		dbMmbApvDel := db.Where("mmb_reg_id = (?) AND cart_reg_id = (?) AND cart_ntry_st_cd = 'CA00300001'", subQuery1, subQuery2).Delete(dbmlmafiacart.MmbNtryCart{})

		//에러
		if dbMmbApvDel.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApvDel-->Delete", dbMmbApvDel.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		//	언더보스일 경우 승인대기회원 삭제
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		subQuery1 := db.Select("mi.mmb_reg_id").Table("mmb_info mi").Where("mmb_no = ?", pMmbApvDelInfoReq.ApvMmbNo)
		subQuery2 := db.Select("c.cart_reg_id").Table("cart c").Where("c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
		dbMmbApvDel := db.Where("mmb_reg_id = (?) AND cart_reg_id = (?) AND cart_ntry_st_cd = 'CA00300001'", subQuery1, subQuery2).Delete(dbmlmafiacart.MmbNtryCart{})

		//에러
		if dbMmbApvDel.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApvDel-->Delete", dbMmbApvDel.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}

// CartMmbStop : 카르텔회원정지
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbStop(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbStopInfoReq *bmlmafiacart.MmbStopInfoReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs
	now := time.Now()
	var endDt time.Time

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbStopInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 해당 회원정지
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		switch pMmbStopInfoReq.CartStopTrmCd {
		case "CA01600001":
			endDt = now.AddDate(0, 0, 7)
		case "CA01600002":
			endDt = now.AddDate(0, 0, 15)
		case "CA01600003":
			endDt = now.AddDate(0, 0, 30)
		}

		dbMmbStop := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ? AND mnc.cart_ntry_st_cd = 'CA00300004'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300005',
		mnc.stop_strdt = ?,
		mnc.stop_enddt = ?
		`, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo, now, endDt)

		if dbMmbStop.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbStop-->Exec", dbMmbStop.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 해당회원 정지
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		switch pMmbStopInfoReq.CartStopTrmCd {
		case "CA01600001":
			endDt = now.AddDate(0, 0, 7)
		case "CA01600002":
			endDt = now.AddDate(0, 0, 15)
		case "CA01600003":
			endDt = now.AddDate(0, 0, 30)
		}
		dbMmbStop := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ? AND mnc.cart_ntry_st_cd = 'CA00300004'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300005',
		mnc.stop_strdt = ?,
		mnc.stop_enddt = ?

		`, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo, now, endDt)

		if dbMmbStop.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbStop-->Exec", dbMmbStop.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권합이 없습니다"
	}
}

// CartMmbCmplsWtddt : 카르텔회원강제탈퇴
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbCmplsWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbCmplsWtddtInfoReq *bmlmafiacart.MmbCmplsWtddtInfoReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbCmplsWtddtInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 해당 회원강제탈퇴
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300007'
		WHERE mi.mmb_no = ?
		`, pMmbCmplsWtddtInfoReq.CartNo, pMmbCmplsWtddtInfoReq.WtddtMmbNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbCmplsWtddt-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 해당 회원강제탈퇴
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300007'
		WHERE mi.mmb_no = ?
		`, pMmbCmplsWtddtInfoReq.CartNo, pMmbCmplsWtddtInfoReq.WtddtMmbNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbCmplsWtddt-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}

// CartStopMmbListInq : 카르텔정지회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartStopMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartStopMmbListReq *bmlmafiacart.CartStopMmbListReq) (bool, string, string, bmlmafiacart.CartStopMmbListReply) {
	var cartStopMmbListReply bmlmafiacart.CartStopMmbListReply
	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartStopMmbListReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 정지회원목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		offset := (pCartStopMmbListReq.PageNo - 1) * pCartStopMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartStopMmbListReq.PageNo, PageSize: pCartStopMmbListReq.Pagerecnum, Sort: "d_day ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'").Where("c.cart_no = ?", pCartStopMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbStopMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbStopMmbList = dbStopMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm, DATEDIFF(mnc.stop_enddt, NOW()) AS d_day")
		dbStopMmbList = dbStopMmbList.Table("(?) as cc1", subQuery)
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartStopMmbListReq.CartNo, "%"+pCartStopMmbListReq.Srchw+"%")
		dbStopMmbList = dbStopMmbList.Scan(&cartStopMmbListReply.CartStopMmbList)
		if dbStopMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartStopMmbListInq-->ReadyForReturn", dbStopMmbList.Error.Error())
			return false, "", "", bmlmafiacart.CartStopMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartStopMmbListInq-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartStopMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartStopMmbListReply.CartStopMmbList == nil {
			cartStopMmbListReply.CartStopMmbList = make([]bmlmafiacart.CartStopMmbList, 0)
		}

		cartStopMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartStopMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartStopMmbListReply.PageInfo.Page = pageInfo.Page
		cartStopMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartStopMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartStopMmbListReply

	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		offset := (pCartStopMmbListReq.PageNo - 1) * pCartStopMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartStopMmbListReq.PageNo, PageSize: pCartStopMmbListReq.Pagerecnum, Sort: "d_day ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartStopMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbStopMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbStopMmbList = dbStopMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm, DATEDIFF(mnc.stop_enddt, NOW()) AS d_day")
		dbStopMmbList = dbStopMmbList.Table("(?) as cc1", subQuery)
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartStopMmbListReq.CartNo, "%"+pCartStopMmbListReq.Srchw+"%")
		dbStopMmbList = dbStopMmbList.Scan(&cartStopMmbListReply.CartStopMmbList)
		if dbStopMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartStopMmbListInq-->ReadyForReturn", dbStopMmbList.Error.Error())
			return false, "", "", bmlmafiacart.CartStopMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartStopMmbListInq-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartStopMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartStopMmbListReply.CartStopMmbList == nil {
			cartStopMmbListReply.CartStopMmbList = make([]bmlmafiacart.CartStopMmbList, 0)
		}

		cartStopMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartStopMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartStopMmbListReply.PageInfo.Page = pageInfo.Page
		cartStopMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartStopMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartStopMmbListReply

	} else {

		return false, "", "권한이 없습니다", cartStopMmbListReply
	}

}

// CartStopMmbRls : 카르텔정지회원해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartStopMmbRls(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbStopRlsReq *bmlmafiacart.CartMmbStopRlsReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs
	now := time.Now()

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartMmbStopRlsReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 해당 회원강제탈퇴
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.stop_reledt = ?
		WHERE mi.mmb_no = ?
		`, pCartMmbStopRlsReq.CartNo, now, pCartMmbStopRlsReq.RlsMmbNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "StopMmbRls-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 해당 회원강제탈퇴
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.stop_reledt = ?
		WHERE mi.mmb_no = ?
		`, pCartMmbStopRlsReq.CartNo, now, pCartMmbStopRlsReq.RlsMmbNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "StopMmbRls-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}

}

package bizpubmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiassc "bcapi/com/bizconst/mafia/ssc"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	bmlpubmafiacart "bcapi/com/bizmodels/pubmafia/cart"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// RcmdCartListInq
// @Summary : CART-03-002 추천 카르텔 목록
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
		utility.PrintLog(nil, bcncommon.SystemLogError, "RcmdCartListInq-->RcmdCartList-->Scan", err.Error())
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E001201029, err.Error())
		return false, bcnmafiacommon.E001201029, bcnmafiacommon.E001201029Msg, resp
	}

	if len(resp.RcmdCartList) < 1 || resp.RcmdCartList == nil {
		resp.RcmdCartList = make([]bmlmafiacart.RcmdCartForRcmdCartListInq, 0)
	}

	return true, "", "", resp
}

// AllCartListInq
// @Summary : CART-01-003 전체 카르텔 목록 조회
// @Description :
func AllCartListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.AllCartListReqInfo) (bool, string, string, bmlmafiacart.AllCartListInqReplyV200) {

	var (
		resp   bmlmafiacart.AllCartListInqReplyV200
		carts  []bmlmafiacart.CartsForCartMainUnfySrchV200
		escStr = bcnmafiacart.EscStr
	)
	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	crdValid := db.Select(`c.cart_reg_id
                    , c.cart_no
                    , c.cart_nm
                    , c.cncrn_sphr_cd
                    , c.cart_destn
                    , c.cur_mmb_cnt
                    , c.regdt
                    , ci.img_logic_path
					`).
		// 카르텔상태 : 운영중
		Table(`(select * from cart where cart_st_cd = ? and if(? <> '' and ? is not null, cart_nm like ? escape ?, 1=1) and if(? <> '' and ? is not null, cncrn_sphr_cd = ?, 1=1)) c`,
			bcnmafiacart.CartUsing,
			pRequest.Srchw, pRequest.Srchw, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr, // 검색어
			pRequest.CncrnSphrCd, pRequest.CncrnSphrCd, pRequest.CncrnSphrCd). // 관심분야
		Joins(`left join (select * from cart_img where img_resol_cd = ?) ci
                         on ci.cart_reg_id = c.cart_reg_id`, string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList]))
	err := crdValid.Count(&resp.CartCnt).Error
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "AllCartListInq-->Scan", err.Error())
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E001201027, err.Error())
		return false, bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Msg, resp
	}

	// db 인스언스 재사용을 위한 신규 세션 생성
	crdValid = crdValid.Session(&gorm.Session{})

	// 카르텔만 조회.
	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `AllAtclCnt + a.cur_mmb_cnt desc, AllAtclCnt desc, a.regdt asc`)).
		Select(`a.cart_reg_id
				, a.cart_no                                                                 CartNo
				, a.cart_nm                                                                 CartNm
				, a.cncrn_sphr_cd                                                           CartCncrnSphrCd
				, cci.com_cd_nm                                                             CartCncrnSphrNm
				, a.cart_destn                                                              CartDestn
				, a.img_logic_path                                                          CartImgUrl
				, a.cur_mmb_cnt                                                          	CurMmbCnt
				, a.regdt                                                          			Regdt
				, count(cp.cart_post_reg_id)                                                AllAtclCnt
				, count(cpn.cart_post_reg_id)                                               NpotCnt
				`).
		// 카르텔상태 : 운영중
		Table(`(?) a`, crdValid).
		// 카르텔 관심분야코드
		Joins(`inner join com_cd_info cci
					on cci.com_cd = a.cncrn_sphr_cd`).
		// 게시판 : 사용중
		Joins(`left join (select * from cart_brd where brd_st_cd = ?) cb
					on cb.cart_reg_id = a.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		// 게시물 : 게시중
		Joins(`left join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시중인 새글수
		Joins(`left join (select * from cart_post where post_st_cd = ? and date_format(regdt, '%Y-%m-%d') = curdate()) cpn
					on cpn.cart_brd_reg_id = cb.cart_brd_reg_id
					and cpn.cart_post_reg_id = cp.cart_post_reg_id`, bcnmafiacart.CartPosting).
		Group(`a.cart_reg_id, a.cart_no, a.cart_nm`).
		Scan(&carts).Error
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "AllCartListInq-->Scan", err.Error())
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E001201027, err.Error())
		return false, bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Msg, resp
	}

	_ = utility.RecastStruct(carts, &resp.CartList)

	if len(resp.CartList) < 1 || resp.CartList == nil {
		resp.CartList = make([]bmlmafiacart.CartForAllCartListInqV200, 0)
	}

	return true, "", "", resp
}

// CartSscrpPosbPlanListInq
// @Summary : CART-06-003 카르텔 구독 가능 플랜 목록 조회
// @Description :
func CartSscrpPosbPlanListInq(db *gorm.DB, pRequest *bmlpubmafiacart.CartSscrpPosbPlanListInq) (bool, string, string, bmlpubmafiacart.CartSscrpPosbPlanListInqReply) {

	var (
		resp bmlpubmafiacart.CartSscrpPosbPlanListInqReply
	)

	// 카르텔 번호 검증
	var isExistsCartNo bool
	dbIsExistsCartNo := db.Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM cart
			WHERE cart_no = ? AND cart_st_cd = ?
		)
	`, pRequest.CartNo, bcnmafiacart.CartUsing)
	if err := dbIsExistsCartNo.Take(&isExistsCartNo).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "CartSscrpPosbPlanListInqReqInfo-->dbIsExistsCartNo.Take")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, resp
	}

	if !isExistsCartNo {
		utility.PrintLog(nil, bcncommon.SystemLogError, "CartSscrpPosbPlanListInqReqInfo-->isExistsCartNo")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E001800005, isExistsCartNo)
		return false, bcnmafiacommon.E001800005, bcnmafiacommon.E001800005Msg, resp
	}

	resp.CartNo = pRequest.CartNo

	// 목록으로 보여줄 구독 플랜 쿼리
	dbSscrpPlanInfo := db.Select(`
		sp.sscrp_plan_no,
		sp.sscrp_plan_nm,
		sp.sscrp_plan_st_cd,
		cc1.com_cd_nm as sscrp_plan_st_nm,
		sp.sscrp_plan_lvl,
		spi.img_logic_path as img_phyc_path,
		sp.sscrp_plan_destn,
		sp.sscrp_amt
	`)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Table("sscrp_plan sp")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT cart_reg_id, cart_no FROM cart WHERE cart_no = ?) c ON c.cart_reg_id = sp.cart_reg_id", pRequest.CartNo)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS002' AND use_yn = 'Y') cc1 ON cc1.com_cd = sp.sscrp_plan_st_cd")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Where("cart_no = ? AND sscrp_plan_st_cd = ?", pRequest.CartNo, bcnmafiassc.SscrpPlanStCdSale)
	dbSscrpPlanInfo = dbSscrpPlanInfo.Order("sscrp_plan_lvl ASC")
	dbSscrpPlanInfo = dbSscrpPlanInfo.Scan(&resp.SscrpPlanList)
	if err := dbSscrpPlanInfo.Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "dbSscrpPlanInfo-->dbSscrpPlanInfo.Scan")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E001800001, err.Error())
		return false, bcnmafiacommon.E001800001, bcnmafiacommon.E001800001Msg, resp
	}

	// null 방지 코드
	if resp.SscrpPlanList == nil {
		resp.SscrpPlanList = make([]bmlmafiassc.CartSscrpPosbPlan, 0)
	}

	return true, "", "", resp
}

// ShtplPostListInq
// @Summary : CART-03-004 숏플 게시물 목록 조회
// @Description :
func ShtplPostListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.ShtplPostListInq) (yn bool, errCd string, errMsg string, reply bmlmafiacart.ShtplBltnAtclListInqReplyV110) {

	var (
		postList  []bmlmafiacart.PostNFile4ShtplBltnAtclListInqReplyV110
		postFiles []bmlmafiacart.PostFileForPostInfoInqV120

		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		Select(`cp.cart_post_reg_id
           , c.cart_reg_id
           , c.cart_no
           , c.cart_nm
           , cp.cart_brd_reg_id
           , cb.brd_no
           , cb.brd_typ_cd
           , cp.bltn_no
           , cp.ctt
           , cp.coment_tot_cnt
           , cp.mmb_reg_id
           , cp.regdt
           , cp.vot_yn
           , cp.file_apnd_yn`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_st_cd = ? and if(isnull(nullif(?, '')), 1=1, cart_no = ?)) c`,
			bcnmafiacart.CartUsing, pRequest.CartNo, pRequest.CartNo).
		// 게시판 종류 : 숏플
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			bcnmafiacart.CartBrdTypeShortPle, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting)

	crdValid = db.
		Select(`a.cart_post_reg_id                                           CartPostRegId
					 , a.cart_no                                                    CartNo
					 , a.cart_nm                                                    CartNm
					 , a.brd_no                                                     BrdNo
					 , a.brd_typ_cd                                                 BrdTypCd
					 , a.bltn_no                                                    BltnNo
					 , mmb_info.mmb_no                                              PostMmbNo
					 , mmb_info.mmb_st_cd                                           PostMmbStCd
					 , mmb_info.nick                                                PostMmbNick
					, nci.file_logic_path                                           ProfNftCrdImgUrl
					 , a.ctt    Ctt
					 , mmb_info.mmb_no                                              PostMmbNo
					 , mmb_info.mmb_st_cd                                           PostMmbStCd
					 , mmb_info.nick                                                PostMmbNick
					 , mps.sympty_icon_cd                                           SymptyIconCd
					 , mps_post.cnt                                                 SymptyCnt
					 , a.coment_tot_cnt                                             ComentCnt
					 , a.regdt                                                      Regdt
					 , a.file_apnd_yn                                               FileApndYn
					`,
		).
		Table(`(?) a`, subQ).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물의 게시자 : 탈퇴하였더라도 조회되어야 함.
		Joins(`inner join (select * from mmb_info) mmb_info
						on mmb_info.mmb_reg_id = a.mmb_reg_id`).
		// 이미지 사이즈
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
					on nci.mmb_reg_id = mmb_info.mmb_reg_id`,
			"CM00300001").
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, "").
		Order(`a.regdt desc`)
	err = crdValid.Scan(&postList).Error
	if err != nil {
		enc = enc.NewTxSuccess(nil, "BltnAtclListInq --> Scan(&postList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return false, enc.Code(), enc.Msg(), reply
	}
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "BltnAtclListInq --> Scan(&postList)", postList)

	_ = utility.RecastStruct(postList, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postList {
		if bizmafiaservice.IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = bizmafiaservice.PostFilesInquiryForOpenCartPost(db, pMmbInfo, encNew,
					v.CartPostRegId,                          // 게시물등록아이디
					"CM00300375",                             // 이미지 해상도 코드
					bizmafiaservice.IsTrueString(v.BlkMmbYn), // 차단회원여부
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if bizmafiaservice.IsSameString(v.BltnNo, w.BltnNo) {
						reply.PostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostList4ShtplBltnAtclListInqReplyV110, 0)
	}

	return true, "", "", reply
}

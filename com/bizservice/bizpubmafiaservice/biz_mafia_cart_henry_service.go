package bizpubmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlpubmafiacart "bcapi/com/bizmodels/pubmafia/cart"
	"bcapi/com/bizservice/bizmafiaservice"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/utility"

	"gorm.io/gorm"
)

// AllCartPostListInq
// @Summary : CART-01-004 전체 카르텔 게시물 목록 조회
// @Description : 모든 카르텔의 스토리 게시판이 목록에 추가됨
func AllCartPostListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.AllCartPostListInqReq) (bmlmafiacart.AllCartPostListInqReqReply, bool, string, string) {

	var (
		reply      bmlmafiacart.AllCartPostListInqReqReply
		postNPlans []bmlmafiacart.NtryCartNrstPostV120
		postFiles  []bmlmafiacart.PostFileForPostInfoInqV120

		err    error
		enc    *utility.ErrNCode
		escStr = bcnmafiacart.EscStr

		crdValid, subQ *gorm.DB
		stryPostQ      *gorm.DB
	)

	// 모든 카르텔의 스토리 게시물
	stryPostQ = db.Select(`c.cart_reg_id
			, c.cart_no
			, c.cart_nm
			, cb.cart_brd_reg_id
			, cb.brd_typ_cd
			, cb.brd_no
			, cb.brd_nm
			, cp.cart_post_reg_id
			, cp.bltn_no
			, cp.ctt
			, cp.file_apnd_yn
			, cp.mmb_reg_id
			, ''						cart_mmb_grd_reg_id
			, cp.coment_tot_cnt
			, cp.regdt
			, cp.vot_yn
			, ''						admn_auth_yn
			, ''						sscrp_post_inq_yn
			, ''						sscrp_coment_inq_yn
			, ''						sscrp_plan_reg_id
			, ''						AdminAuthYn
			, '' 						MmbPostSscrpYn
			, ''                        SscrpPlanNo
			, ''                        SscrpPlanNm
			, 0                         SscrpPlanLvl
			, ''                        SscrpPlanStCd
			, ''                        MmbSscrpStCd
			, ?                         MmbSscrpStrdt
			, ?                         MmbSscrpEnddt`,
		// MmbSscrpStrdt, MmbSscrpEnddt
		nil, nil).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 게시판 상태 : 사용중, 스토리 게시판 유형
		Joins(`left join (select * from cart_brd where brd_st_cd = ? and brd_typ_cd = ?) cb
					on cb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeStory).
		// 게시물 : 정상 게시
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
		                     on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting)

	// 북마크 게시물 + 스토리 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `x.regdt desc`)).
		Select(`x.cart_reg_id
			, x.cart_no
			, x.cart_nm
			, x.cart_brd_reg_id
			, x.brd_typ_cd
			, x.brd_no
			, x.brd_nm
			, x.cart_post_reg_id
			, x.bltn_no
			, x.ctt
			, x.file_apnd_yn
			, x.mmb_reg_id
			, x.cart_mmb_grd_reg_id
			, x.coment_tot_cnt
			, x.regdt
			, x.vot_yn
			, x.admn_auth_yn
			, x.sscrp_post_inq_yn
			, x.sscrp_coment_inq_yn
			, x.sscrp_plan_reg_id
			, x.AdminAuthYn
			, x.MmbPostSscrpYn
			, x.SscrpPlanNo
			, x.SscrpPlanNm
			, x.SscrpPlanLvl
			, x.SscrpPlanStCd
			, x.MmbSscrpStCd
			, x.MmbSscrpStrdt
			, x.MmbSscrpEnddt`,
		).
		Table(`(?) x`, stryPostQ)

	crdValid = db.
		Select(`a.cart_reg_id                                                        CartRegId
					 , a.cart_no                                                            CartNo
					 , a.cart_nm                                                            CartNm
					 , a.cart_brd_reg_id                                                    CartBrdRegId
					 , a.brd_typ_cd                                                         BrdTypCd
					 , a.brd_no                                                             BrdNo
					 , a.brd_nm                                                             BrdNm
					 , a.cart_post_reg_id                                                   CartPostRegId
					 , a.bltn_no                                                            BltnNo
					 , micp.mmb_no                                                          MmbNo
					 , micp.mmb_st_cd                                                       MmbStCd
					 , 'N'                  													BlkMmbYn
					 , nci.file_logic_path                                                  ProfNftCrdImgUrl
					 , micp.nick                                                            Nick
					 , ?                                                          			BlockDate
					 , a.ctt                                                                Ctt
					 , a.file_apnd_yn                                                       FileApndYn
					 , ''                                                   				SymptyIconCd
					 , mps_post.cnt                                                         SymptyCnt
					 , a.coment_tot_cnt                                                     ComentCnt
					 , a.regdt                                                              Regdt
					 , a.vot_yn                                                             VotYn
					 , ''      																MmbVotStCd
					 , ''             														MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd) 		VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm
				     , a.sscrp_post_inq_yn 	BdyRlseYn
				     , a.sscrp_coment_inq_yn 	ComentRlseYn
					 , a.AdminAuthYn
					 , a.MmbPostSscrpYn MmbPostSscrpYn
					 , a.SscrpPlanNo SscrpPlanNo
					 , a.SscrpPlanNm SscrpPlanNm
					 , a.SscrpPlanLvl SscrpPlanLvl
					 , a.SscrpPlanStCd SscrpPlanStCd
					 , a.MmbSscrpStCd MmbSscrpStCd
					 , a.MmbSscrpStrdt MmbSscrpStrdt
					 , a.MmbSscrpEnddt MmbSscrpEnddt
			`,
			nil,
			// 투표상태코드
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			// 투표상태코드명
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		).
		Table(`(?) a`, subQ).
		// 게시물 투표
		Joins(`left join (select * from post_vot) pv
		                    on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 투표상태코드
		Joins(`left join com_cd_info ccivsc
		                    on pv.vot_st_cd = ccivsc.com_cd`).
		// 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		                    on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`inner join mmb_info micp
		                     on micp.mmb_reg_id = a.mmb_reg_id`).
		// 게시자 프로필 이미지
		Joins(`left join (select mmb_reg_id, img_resol_cd, file_logic_path from mmb_prof_img where img_resol_cd = ?) nci
		                    on nci.mmb_reg_id = micp.mmb_reg_id`,
			string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`a.ctt like ? escape ? or micp.nick like ? escape ?`,
			// 내용 검색
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			// 닉네임 검색
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Order(`a.regdt desc`)

	err = crdValid.Find(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201148, bcnmafiacommon.E001201148Caus, bcnmafiacommon.E001201148Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMainInfoInq --> Find(&ntryCartNrstPosts)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.NtryCartNrstPostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if bizmafiaservice.IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = bizmafiaservice.PostFilesInquiryForOpenCartPost(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					bizmafiaservice.IsTrueString(v.BlkMmbYn), // 차단회원여부
				)
				for i, w := range reply.NtryCartNrstPostList {
					if reply.NtryCartNrstPostList[i].PostFileList == nil {
						reply.NtryCartNrstPostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if bizmafiaservice.IsSameString(v.BltnNo, w.BltnNo) {
						reply.NtryCartNrstPostList[i].PostFileList = postFiles
						continue
					}
				}
			} else {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
	}

	if len(reply.NtryCartNrstPostList) < 1 || reply.NtryCartNrstPostList == nil {
		reply.NtryCartNrstPostList = make([]bmlmafiacart.NtryCartNrstPostForCartMainInfoInqV120, 0)
	}

	return reply, true, "", ""
}

// CartInfoInq : CART-04-001	카르텔  정보  조회
// @Summary : 응답에 신규등록 공지사항/게시물 여부와 갯수 추가
// @Description : 가입되지 않은 마피아 회원(시민)도 조회 가능해야 함.
func CartInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.CartInfoInqReq) (bmlmafiacart.CartInfoInqReplyV122, bool, string, string) {
	var (
		reply bmlmafiacart.CartInfoInqReplyV122
		//cartNEntyV110          bmlmafiacart.CartNEntyV110
		cartInfo               bmlmafiacart.CartInfoForCartInfoInqV110
		cartChatRoom           bmlmafiacart.CartChatRoom
		cartInfoPlanNChatRooms []bmlmafiacart.CartInfoForCartInfoNPlanNChatRoomInqV120
		postNPlans             []bmlmafiacart.NtryMmbCartNrstPostV122
		postFiles              []bmlmafiacart.PostFileForPostInfoInqV120
		// cart               dbmlmafiacart.Cart
		err    error
		enc    *utility.ErrNCode
		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, sscrpQ, postQ *gorm.DB
		mspQ, mmspQ, pspQ       *gorm.DB
	)

	//// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
	//cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	//if enc != nil {
	//	return reply, false, enc.Code(), enc.Msg()
	//}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

	// 회원이 가입한 카르텔 구독 플랜
	sscrpQ = db.Select(`msp.sscrp_plan_reg_id
							, msp.mmb_reg_id
							, sp.cart_reg_id
							, sp.sscrp_plan_no
							, sp.sscrp_plan_nm
							, sp.sscrp_plan_lvl
							, sp.sscrp_plan_st_cd
							, msp.mmb_sscrp_st_cd
							, msp.strdt
							, msp.enddt`).
		Table(`(select * from sscrp_plan where sscrp_plan_st_cd = ?) sp`, bcnmafiacart.SscrpPlanStSale).
		Joins(`inner join (select *
                                         from mmb_sscrp_plan
                                         where mmb_reg_id = ?
                                           and mmb_sscrp_st_cd = ?
                                           and (date_format(strdt, ?) <
                                                date_format(now(), ?) and
                                                date_format(enddt, ?) >
                                                date_format(now(), ?))) msp
                                        on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id
						`, pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat)

	// 카르텔의 정보
	// 가입상태가 탈퇴, 강제탈퇴인 경우는 가입을 할 수 있도록 상태코드를 빈값으로 반환하도록 예외처리함
	err = db.Select(`c.cart_nm 			CartNm
						, c.cart_destn 			CartDestn
						, '' 	CartNtryStCd
						, '' 	CartNtryStNm
						, c.cart_lvl_cd
						, ccilvl.com_cd_nm 		CartLvlNm
						, c.cur_mmb_cnt 		CurMmbCnt
						, c.cncrn_sphr_cd 		CartCncrnSphrCd
						, ciw.img_logic_path 	CartWebImgUrl
						, cim.img_logic_path 	CartMbleImgUrl
						, cip.img_logic_path 	CartProfImgUrl
						, c.ntry_apv_yn 		NtryApvYn
						, cc.cart_chat_room_no  CartChatRoomNo
						, 'Y' CartSscrpPlanNtryPosbYn
						, 'N' MmbCartSscrpYn
						, 0 MmbCartSscrpRmndDayCnt
						, ''                           SscrpPlanNo
						, ''                           SscrpPlanNm
						, 0                          SscrpPlanLvl
						, ''                        SscrpPlanStCd
						, ''                         MmbSscrpStCd
						, ?                                   MmbSscrpStrdt
						, ?                                  MmbSscrpEnddt
						`, nil, nil).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 카르텔 채팅방 : 오픈 채팅방, 카르텔 채팅방 상태 사용중
		Joins(`left join (select * from cart_chat where cart_chat_room_dv_cd = ? and cart_chat_room_st_cd = ?) cc
					on cc.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartChatDvCdOpen, bcnmafiacart.CartChatUsing).
		// 카르텔 백그라운드 이미지 : 웹
		Joins(`left join (select * from cart_img where img_resol_cd = ?) ciw
					on ciw.cart_reg_id = c.cart_reg_id`,
			string(bizmafiaservice.ImgSizeMapV120[bcnmafiamem.CntnDvWeb][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeTopBackgroundAtCartHome])).
		// 카르텔 백그라운드 이미지 : 모바일
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cim
					on cim.cart_reg_id = c.cart_reg_id`,
			string(bizmafiaservice.ImgSizeMapV120[bcnmafiamem.CntnDvApp][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeTopBackgroundAtCartHome])).
		// 카르텔 프로필 이미지 : 공통
		Joins(`left join (select * from cart_img where img_resol_cd = ?) cip
					on cip.cart_reg_id = c.cart_reg_id`,
			string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeCartNtryList])).
		// 카르텔 등급명
		Joins(`left join com_cd_info ccilvl
					on ccilvl.com_cd = c.cart_lvl_cd`).
		// 카르텔의 구독플랜 : 판매중, 조회할 카르텔 레벨 1(해당 카르텔의 구독플랜이 있는지만 확인하기 위한 용도)
		Joins(`left join (select * from sscrp_plan where sscrp_plan_st_cd = ? and sscrp_plan_lvl = ?) sp
					on c.cart_reg_id = sp.cart_reg_id`, bcnmafiacart.SscrpPlanStSale, 1).
		Order(`cc.srt_seq asc`).
		Find(&cartInfoPlanNChatRooms).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Find(&cartInfo)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Find(&cartInfo)", cartInfo)

	if len(cartInfoPlanNChatRooms) < 1 {
		return reply, true, "", ""
	}

	for i, u := range cartInfoPlanNChatRooms {
		if i == 0 {
			_ = utility.RecastStruct(u, &reply)
		}
		cartChatRoom.CartChatRoomNo = u.CartChatRoomNo
		reply.CartChatRoomList = append(reply.CartChatRoomList, cartChatRoom)
	}

	// 공지사항 활성 여부 - 기본값 비활성
	reply.NotiMttrActvYn = bcnmafiacart.FlagN

	// 공지사항 조회하지 않음
	if len(reply.NotiMttrList) < 1 || reply.NotiMttrList == nil {
		reply.NotiMttrList = make([]bmlmafiacart.NotiMttrForCartInfoInqV122, 0)
	}

	postQ = db.
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중 - 게시판이 공개가 아닌 경우 비회원은 조회할 수 없음
		Joins(`inner join (select * from cart_brd where (brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ?) and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			// 한줄응원, 일반, 스토리, 구독
			bcnmafiacart.CartBrdTypesSingleLine, bcnmafiacart.CartBrdTypesNormal, bcnmafiacart.CartBrdTypesStory, bcnmafiacart.CartBrdTypesSscrp,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting)

	// 회원구독플랜목록
	mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
		// 구독상태 : 구독중
		Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
		// 구독 시작 및 종료일 이내
		Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
		Model(&mmbSscrpPlan)

	// 회원구독플랜정보목록
	mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
		Table(`(?) msp`, mmspQ).
		// 구독 플랜
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale)

	// 게시물의 하위플랜을 포함하는 멤버플랜
	sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
		Table(`(?) msp`, mspQ).
		// 플랜 레벨 하위 포함
		Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	crdValid = postQ.
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = cp.cart_post_reg_id`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cp.cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`left join mmb_info mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 이미지 사이즈
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
					on mpi.mmb_reg_id = mi.mmb_reg_id`,
			string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시판 권한 : 시민 - 가입하지 않은 사용자도 조회할 수 있기 때문
		//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cba
		//			on cba.cart_brd_reg_id = cb.cart_brd_reg_id
		//			and cba.cart_mmb_grd_cd = ?`, bcnmafiacart.FlagY, bcnmafiacart.CartMmbLvCommon).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = c.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ)

	crdValid = crdValid.Select(`cb.brd_typ_cd                                                                    BrdTypCd
						, c.cart_reg_id 																CartRegId
						, c.cart_no 																		CartNo
						, c.cart_nm 																		CartNm
						, cb.cart_brd_reg_id 																CartBrdRegId
						, cb.brd_nm 																		BrdNm
						, cp.cart_post_reg_id 																CartPostRegId
						, cb.brd_no                                                                         BrdNo
						, cp.bltn_no                                                                       BltnNo
						, ?																					NewBltnYn
						, mpi.file_logic_path                                                               ProfNftCrdImgUrl
						, mi.mmb_no                                                                        PostMmbNo
						, mi.mmb_st_cd                                                                     PostMmbStCd
						, mi.nick                                                                          PostMmbNick
						, ''                  																BlkMmbYn
						, ''                                                          						BlockDate
						, cp.ctt																			Ctt 
						, ''                                                               					SymptyIconCd
						, 0                                                                     			SymptyCnt
						, cp.coment_tot_cnt                                                                ComentCnt
						, cp.regdt								                                           Regdt
						, cp.vot_yn								                                           VotYn
						, ''							MmbVotStCd
						, ''							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, cp.file_apnd_yn                                                                  FileApndYn
					   , cp.sscrp_post_inq_yn 	BdyRlseYn
					   , cp.sscrp_coment_inq_yn 	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`,
		// 신규등록여부 - 카르텔 미가입자이므로 항상 N
		bcnmafiacart.FlagN,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		// 회원게시물구독여부
		bcnmafiacart.FlagN,
		// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
		nil, nil,
	)

	// 페이지 정보가 있으면 적용
	crdValid = crdValid.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`))
	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		if bizmafiaservice.IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			// 비공개 게시물이어도 첨부파일이 나와야 한다고 하ㅕ 수정함
			if !( /*IsSame(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||*/
			bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = bizmafiaservice.PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					bizmafiaservice.IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                                  // 게시판구분코드
					bizmafiaservice.IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					bizmafiaservice.IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,                            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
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
		reply.PostList = make([]bmlmafiacart.PostForCartInfoInqV122, 0)
	}

	return reply, true, "", ""
}

// PostInfoInq : CART-17-002	게시물  정보  조회
// @Summary :
// @Description :
func PostInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.PostInfoInqReq) (bmlmafiacart.PostInfoInqReplyV120, bool, string, string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		reply bmlmafiacart.PostInfoInqReplyV120

		post      bmlmafiacart.PostInfoForPostInfoInqV120
		postFiles []bmlmafiacart.PostFileForPostInfoInqV120
		sympties  []bmlmafiacart.SymptyForPostInfoInq
		coments   []bmlmafiacart.ComentForPostInfoInq
		// postSscrpPlans []bmlmafiassc.PostSscrpPlanList4SscrpPostInfoInqReply
		votInfo bmlmafiacart.VotInfoForPostInfoInq
		vots    []bmlmafiacart.VotItemForPostInfoInq

		req bmlmafiacart.PostInfoInqReq

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	_ = utility.RecastStruct(pRequest, &req)

	post, postFiles, sympties, coments, _, votInfo, vots = bizmafiaservice.PostInquiry4Pub(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, req, bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
	// encNew.Logging("InqPostInfo()", postFiles, sympties, coments, postSscrpPlans, vots)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(post, &reply)
	reply.PostFileList = postFiles
	reply.SymptyList = sympties
	reply.ComentList = coments
	reply.VotInfo = votInfo
	reply.VotList = vots

	return reply, true, "", ""
}

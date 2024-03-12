package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// MmbNtryCartPostListInq : COM-02-007	회원 가입 카르텔 게시물 목록 조회
// @Summary :
// @Description : 회원이 등록한 모든 게시물을 확인할 수 있는 API
func MmbNtryCartPostListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacommon.MmbNtryCartPostListInqReq) (bmlmafiacommon.MmbNtryCartPostListInqReply, bool, string, string) {
	var (
		reply bmlmafiacommon.MmbNtryCartPostListInqReply
	)

	return reply, true, "", ""
}

// MmbNtryCartPostListInqV110 : COM-02-007	회원 가입 카르텔 게시물 목록 조회
// @Summary :
// @Description : 회원이 등록한 모든 게시물을 확인할 수 있는 API
func MmbNtryCartPostListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacommon.MmbNtryCartPostListInqReq) (bmlmafiacommon.MmbNtryCartPostListInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiacommon.MmbNtryCartPostListInqReplyV110
	)

	return reply, true, "", ""
}

// MmbNtryCartPostListInqV120 : COM-02-007	회원 가입 카르텔 게시물 목록 조회
// @Summary :
// @Description : 회원이 등록한 모든 게시물을 확인할 수 있는 API
func MmbNtryCartPostListInqV120(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacommon.MmbNtryCartPostListInqReq) (bmlmafiacommon.MmbNtryCartPostListInqReplyV120, bool, string, string) {
	var (
		reply               bmlmafiacommon.MmbNtryCartPostListInqReplyV120
		inqMmbCartNEntyV110 bmlmafiacart.CartNEntyV110
		cartNEntyV110       bmlmafiacart.CartNEntyV110
		postList            []bmlmafiacart.PostNFileForBltnAtclListInqV120
		postFiles           []bmlmafiacart.PostFileForPostInfoInqV120

		inqMmbInfo bmlmafiamem.MmbInfo

		err    error
		enc    *utility.ErrNCode
		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ      *gorm.DB
	)

	// 조회 대상자 확인
	inqMmbInfo.MmbStCd = bcnmafiamem.Nicknameregcompl
	inqMmbInfo.MmbNo = pRequest.InqMmbNo
	crdValid = db.Find(&inqMmbInfo, inqMmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BltnAtclListInq --> Find(&inqMmbInfo, &inqMmbInfo)", bcnmafiacommon.E001201167, bcnmafiacommon.E001201167Caus, bcnmafiacommon.E001201167Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 대상자의 카르텔 가입정보 조회
	inqMmbCartNEntyV110, enc = getCartNEntryV110(db, &inqMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> getCartNEntry()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우
	if !isJoinedCart(inqMmbCartNEntyV110.CartNtryStCd) {
		enc = enc.NewTxSuccess(pMmbInfo, "BltnAtclListInq --> Find(&inqMmbInfo, &inqMmbInfo)", bcnmafiacommon.E001201166, bcnmafiacommon.E001201166Caus, bcnmafiacommon.E001201166Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> inqMmbCartNEntyV110", inqMmbCartNEntyV110)

	// 요청자의 카르텔 가입정보 조회
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> getCartNEntry()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdChg --> cartNEntyV110", cartNEntyV110)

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
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ? and cart_reg_id = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale, inqMmbCartNEntyV110.CartRegId)

	// 게시물플랜
	pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
		Table(`post_sscrp_plan psp`).
		Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ? and cart_reg_id = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
			// 판매중
			bcnmafiacart.SscrpPlanStSale, inqMmbCartNEntyV110.CartRegId)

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
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		Select(`cp.cart_post_reg_id
				   , c.cart_reg_id
				   , cp.cart_brd_reg_id
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(cb.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(cp.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, cp.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, cp.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt 
				   , cp.coment_tot_cnt
				   , cp.mmb_reg_id
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
           			, ? admn_auth_yn
				   , cp.sscrp_post_inq_yn
				   , cp.sscrp_coment_inq_yn
					, ? MmbPostSscrpYn
					, '' SscrpPlanNo
					, '' SscrpPlanNm
					, 0 SscrpPlanLvl
					, '' SscrpPlanStCd
					, '' MmbSscrpStCd
					, ? MmbSscrpStrdt
					, ? MmbSscrpEnddt`,
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 관리권한여부
			bcnmafiacart.FlagN,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, inqMmbCartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd != ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			inqMmbCartNEntyV110.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ? and mmb_reg_id = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting, inqMmbInfo.MmbRegId).
		// 게시물의 게시자
		Joins(`inner join mmb_info mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
					on mpi.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = cp.mmb_reg_id`, pMmbInfo.MmbRegId)
	if isJoinedCart(cartNEntyV110.CartNtryStCd) {
		// 대상자의 카르텔 가입상태 참여중
		subQ = subQ.
			Select(`cp.cart_post_reg_id
				   , c.cart_reg_id
				   , cp.cart_brd_reg_id
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(cb.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, cp.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(cp.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, cp.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, cp.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, cp.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
				   , mi.mmb_reg_id
				   , mi.nick
				   , mi.mmb_no
				   , mpi.file_logic_path
				   , mi.mmb_st_cd
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
           			, cbai.admn_auth_yn
				   , cp.sscrp_post_inq_yn
				   , cp.sscrp_coment_inq_yn
					, cbai.admn_auth_yn																	AdminAuthYn
					, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
					, pp.sscrp_plan_no                           SscrpPlanNo
					, pp.sscrp_plan_nm                           SscrpPlanNm
					, pp.sscrp_plan_lvl                          SscrpPlanLvl
					, pp.sscrp_plan_st_cd                        SscrpPlanStCd
					, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
					, pp.strdt                                   MmbSscrpStrdt
					, pp.enddt                                   MmbSscrpEnddt`,
				bcnmafiacart.FlagN, bcnmafiacart.FlagY,
				// 구독게시판
				bcnmafiacart.CartBrdTypeSscrp,
				// 구독게시글 내용 공개
				bcnmafiacart.FlagY,
				// 요청자가 운영자, 개설자 인지 여부
				bcnmafiacart.FlagY,
				// 플랜구독자가 아니면 구독멘트
				bcnmafiacart.SscrpPostNeedJoinPlan,
				// 차단된 게시물 안내
				bcnmafiacart.BlkPost,
				// 구독게시판이 아니면 항상 빈값
				bcnmafiacart.CartBrdTypeSscrp,
				// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
				bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, inqMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			//Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
			//		on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
			//		and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, inqMmbCartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
			// 게시물에 대한 나의 구독
			Joins(`left join (?) pp
					on pp.cart_reg_id = c.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ)
	}

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               CartPostRegId
					 , a.brd_no                                                                         BrdNo
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.bltn_no                                                                        BltnNo
					 , a.BlkMmbYn
					 , a.Ctt
					 , a.mmb_no                                                                  PostMmbNo
					 , a.mmb_st_cd                                                               PostMmbStCd
					 , a.nick                                                                    PostMmbNick
					 , mps.sympty_icon_cd                                                               SymptyIconCd
					 , mps_post.cnt                                                                     SymptyCnt
					 , a.coment_tot_cnt                                                                 ComentCnt
					 , a.regdt                                                                          Regdt
					 , a.vot_yn                                                                         VotYn
					 , if(a.vot_yn = ?, '', ifnull(mpv.mmb_vot_st_cd, ?))                 				MmbVotStCd
					 , if(a.vot_yn = ?, '', ifnull(ccimvsc.com_cd_nm, ?))                         		MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)		VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm
					 , a.file_apnd_yn                                                                   FileApndYn
					, a.sscrp_post_inq_yn 	BdyRlseYn
					, a.sscrp_coment_inq_yn 	ComentRlseYn
					, a.admn_auth_yn																	AdminAuthYn
					, a.MmbPostSscrpYn MmbPostSscrpYn
					, a.SscrpPlanNo SscrpPlanNo
					, a.SscrpPlanNm SscrpPlanNm
					, a.SscrpPlanLvl SscrpPlanLvl
					, a.SscrpPlanStCd SscrpPlanStCd
					, a.MmbSscrpStCd MmbSscrpStCd
					, a.MmbSscrpStrdt MmbSscrpStrdt
					, a.MmbSscrpEnddt MmbSscrpEnddt`,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태코드
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			// 투표상태코드명
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		).
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
						on mpv.cart_reg_id = a.cart_reg_id
						and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cartNEntyV110.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
		     			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		Order(`a.regdt desc`)
	err = crdValid.Scan(&postList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BltnAtclListInq --> Scan(&postList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BltnAtclListInq --> Scan(&postList)", postList)

	// 게시물
	_ = utility.RecastStruct(postList, &reply.PostList)

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postList {
		if IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
					IsTrueString(v.BlkMmbYn),    // 차단회원여부
					v.BrdTypCd,                  // 게시판구분코드
					IsTrueString(v.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
					IsTrueString(v.AdminAuthYn), // 운영자 여부
					v.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
				)
				for i, w := range reply.PostList {
					if reply.PostList[i].PostFileList == nil {
						reply.PostList[i].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
					if IsSameString(v.BltnNo, w.BltnNo) {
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
		reply.PostList = make([]bmlmafiacart.PostForBltnAtclListInqV120, 0)
	}

	return reply, true, "", ""
}

// SysImgListInq : COM-05-012 시스템 이미지 목록 조회
// @Summary :
// @Description : 카르텔 투표의 소셜 아이콘 목록 조회 API
func SysImgListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacommon.SysImgListInqReq) (reply bmlmafiacommon.SysImgListInqReply, yn bool, errCd string, errMsg string) {

	var (
		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	crdValid = db.Select(`sii.sys_img_no      SysImgNo
							 , sii.sys_img_nm      SysImgNm
							 , sit.file_logic_path ThumnImgUrl
							 , sit.file_nm         FileNm
							 , sit.file_sz         FileSz
							 , sit.reg_seq         RegIdx`).
		Table(`(select * from sys_img_info where sys_img_cd = ?) sii`, pRequest.SysImgCd).
		Joins(`inner join (select * from sys_img_thumn where img_resol_cd = ?) sit
                    on sii.sys_img_reg_id = sit.sys_img_reg_id`, pRequest.ImgResolCd)
	crdValid = crdValid.Find(&reply.SysImgList)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210001, bcnmafiacommon.E002210001Caus, bcnmafiacommon.E002210001Msg).
			SetErr(err).
			Logfs("reply.SysImgList", reply.SysImgList)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	if len(reply.SysImgList) < 1 || reply.SysImgList == nil {
		reply.SysImgList = make([]bmlmafiacommon.SysImg, 0)
	}

	return reply, true, "", ""
}

package bizmafiaservice

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiamtv "bcapi/com/bizmodels/mafia/mtv"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/utility"
	"database/sql"
	"gorm.io/gorm"
	"time"
)

// VideoSersInfoListInq : MTV-01-001 동영상 시리즈 정보 목록 조회
// @Summary :
// @Description :
func VideoSersInfoListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoSersInfoListInqReq) (bmlmafiamtv.VideoSersInfoListInqReply, bool, string, string) {
	var (
		reply         bmlmafiamtv.VideoSersInfoListInqReply
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		postNPlans    []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles     []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ       *gorm.DB
		mspQ, mmspQ, pspQ, sersPostQ *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	{ // 요청정보 체크
		// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
		if len(pRequest.Srchw) < 1 {
			escStr = ""
		}

		// 기본 페이지정보
		if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
			pRequest.PageNo = 1
			pRequest.Pagerecnum = 10
		}

		// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
		cartNEntyV110, enc = getCartOrEntry(db, pMmbInfo, pRequest.CartNo)
		if enc != nil {
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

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

	sersPostQ = db.Select(`cp.bltn_no
								, cp.cart_brd_reg_id
								, cp.cart_post_reg_id
								, cp.coment_tot_cnt
								, cp.coment_wrtg_yn
								, cp.ctt
								, cp.file_apnd_yn
								, cp.file_tot_cnt
								, cp.inq_cnt
								, cp.mmb_reg_id
								, cp.moddt
								, cp.modifr
								, cp.post_lvl
								, cp.post_rps_ctgr_cd
								, cp.post_st_cd
								, cp.prts_cart_post_reg_id
								, cp.regdt
								, cp.regr
								, cp.srt_seq
								, cp.sscrp_coment_inq_yn
								, cp.sscrp_post_inq_yn
								, cp.title
								, cp.vot_yn
								`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cartNEntyV110.CartRegId,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		Joins(`inner join (select * from cart_post where post_st_cd = ? and post_rps_ctgr_cd = ? and post_lvl = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting, bcnmafiacart.PostCatgyMTVSers, 1).
		Joins(`inner join (select * from cart_post where post_st_cd = ? and post_rps_ctgr_cd = ? and post_lvl = ?) cps
						on cps.prts_cart_post_reg_id = cp.cart_post_reg_id
							and cps.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting, bcnmafiacart.PostCatgyMTVSers, 2).
		Group(`cp.prts_cart_post_reg_id, cp.title`)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cp.regdt desc")).
		Select(`cb.brd_typ_cd
						, c.cart_reg_id
						, c.cart_no
						, c.cart_nm
						, cb.cart_brd_reg_id
						, cb.brd_nm
						, cp.cart_post_reg_id
						, cb.brd_no
						, cp.bltn_no
						, nci.file_logic_path
						, mi.mmb_reg_id
						, mi.mmb_no
						, mi.mmb_st_cd
						, mi.nick
						, cp.title
						, cp.ctt
						, cp.inq_cnt
						, cp.file_apnd_yn
					   , cp.sscrp_post_inq_yn
					   , cp.sscrp_coment_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						, cp.post_lvl
						, cp.post_rps_ctgr_cd
						, cp.srt_seq
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cartNEntyV110.CartRegId,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중, 시리즈, 레빌1
		Joins(`inner join (?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, sersPostQ).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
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
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

	// 미가입 맴버이면 구독 확인 안함
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
						, a.post_lvl																	PostLvl
						, a.post_rps_ctgr_cd															CtgrCd
						, a.srt_seq																		SrtSeq
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil,
		)
	} else {
		// 카르텔 맴버이면 권한 및 구독 조회
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.title
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.title
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.title
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.title
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Title
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
						, a.post_lvl																	PostLvl
						, a.post_rps_ctgr_cd															CtgrCd
						, a.srt_seq																		SrtSeq
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, cbai.admn_auth_yn																	AdminAuthYn
						, if(a.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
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
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = a.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = a.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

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
		reply.PostList = make([]bmlmafiamtv.PostListForVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

// VideoShrtEpsodListInq : MTV-01-002 동영상 단편 에피소드 목록 조회
// @Summary :
// @Description :
func VideoShrtEpsodListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoShrtEpsodListInqReq) (bmlmafiamtv.VideoShrtEpsodListInqReply, bool, string, string) {
	var (
		reply         bmlmafiamtv.VideoShrtEpsodListInqReply
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		postNPlans    []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles     []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ      *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	{ // 요청정보 체크
		// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
		if len(pRequest.Srchw) < 1 {
			escStr = ""
		}

		// 기본 페이지정보
		if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
			pRequest.PageNo = 1
			pRequest.Pagerecnum = 10
		}

		// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
		cartNEntyV110, enc = getCartOrEntry(db, pMmbInfo, pRequest.CartNo)
		if enc != nil {
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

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
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cp.regdt desc")).
		Select(`cb.brd_typ_cd
						, c.cart_reg_id
						, c.cart_no
						, c.cart_nm
						, cb.cart_brd_reg_id
						, cb.brd_nm
						, cp.cart_post_reg_id
						, cb.brd_no
						, cp.bltn_no
						, prtscp.bltn_no			PrtsPostNo
						, nci.file_logic_path
						, mi.mmb_reg_id
						, mi.mmb_no
						, mi.mmb_st_cd
						, mi.nick
						, cp.title
						, cp.ctt
						, cp.inq_cnt
						, cp.file_apnd_yn
					   , cp.sscrp_post_inq_yn
					   , cp.sscrp_coment_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						, cp.post_lvl
						, cp.post_rps_ctgr_cd
						, cp.srt_seq
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cartNEntyV110.CartRegId,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중, (시리즈, 레빌2) 또는 단편
		Joins(`inner join (select * from cart_post where post_st_cd = ? and ((post_rps_ctgr_cd = ? and post_lvl = ?) or post_rps_ctgr_cd = ?)) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting, bcnmafiacart.PostCatgyMTVSers, 2, bcnmafiacart.PostCatgyMTVShrt).
		// 부모게시물
		Joins(`left join cart_post prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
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
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

	// 미가입 맴버이면 구독 확인 안함
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.PrtsPostNo 																	PrtsPostNo
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
						, a.post_lvl																	PostLvl
						, a.post_rps_ctgr_cd															CtgrCd
						, a.srt_seq																		SrtSeq
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil,
		)
	} else {
		// 카르텔 맴버이면 권한 및 구독 조회
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.bltn_no 																	PrtsPostNo
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.title
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.title
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.title
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.title
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Title
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
						, a.post_lvl																	PostLvl
						, a.post_rps_ctgr_cd															CtgrCd
						, a.srt_seq																		SrtSeq
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, cbai.admn_auth_yn																	AdminAuthYn
						, if(a.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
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
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = a.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = a.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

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
		reply.PostList = make([]bmlmafiamtv.PostListForVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

// VideoSersInfoEpsodListInq : MTV-01-003 동영상 시리즈 정보 에피소드 목록 조회
// @Summary :
// @Description :
func VideoSersInfoEpsodListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoSersInfoEpsodListInqReq) (bmlmafiamtv.VideoSersInfoEpsodListInqReply, bool, string, string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		reply bmlmafiamtv.VideoSersInfoEpsodListInqReply

		cartNEntyV110 bmlmafiacart.CartNEntyV110
		postNPlans    []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles     []bmlmafiacart.PostFileForPostInfoInqV120

		post bmlmafiacart.PostInfoForPostInfoInqV120
		req  bmlmafiacart.PostInfoInqReq

		err         error
		enc, encNew *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ      *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	{ // 요청정보 체크
		// 기본 페이지정보
		if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
			pRequest.PageNo = 1
			pRequest.Pagerecnum = 10
		}

		// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
		cartNEntyV110, enc = getCartOrEntry(db, pMmbInfo, pRequest.CartNo)
		if enc != nil {
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

	_ = utility.RecastStruct(pRequest, &req)

	// 조회할 시나리오
	req.BltnNo = pRequest.PrtsPostNo

	// 시리즈 정보 조회
	post, reply.PrtsPostInfo.PostFileList, _, _, _, _, _ = PostInquiry(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeVideo, req, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
	//encNew.Logging("InqPostInfo()", postFiles, sympties, coments, postSscrpPlans, vots)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(post, &reply.PrtsPostInfo)
	reply.PrtsPostInfo.Ctt = post.PostCtt
	reply.PrtsPostInfo.Title = post.PostTitle
	reply.PrtsPostInfo.ProfNftCrdImgUrl = post.PostMmbProfNftCrdImgUrl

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
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cp.srt_seq asc")).
		Select(`cb.brd_typ_cd
							, c.cart_reg_id
							, c.cart_no
							, c.cart_nm
							, cb.cart_brd_reg_id
							, cb.brd_nm
							, cp.cart_post_reg_id
							, cb.brd_no
							, cp.bltn_no
							, prtscp.bltn_no			PrtsPostNo
							, nci.file_logic_path
							, mi.mmb_reg_id
							, mi.mmb_no
							, mi.mmb_st_cd
							, mi.nick
							, cp.title
							, cp.ctt
							, cp.inq_cnt
							, cp.file_apnd_yn
						   , cp.sscrp_post_inq_yn
						   , cp.sscrp_coment_inq_yn
							, cp.coment_tot_cnt
							, cp.regdt
							, cp.vot_yn
							, cp.post_lvl
							, cp.post_rps_ctgr_cd
							, cp.srt_seq
							`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
							on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cartNEntyV110.CartRegId,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중, 시리즈, 레빌2
		Joins(`inner join (select * from cart_post where post_st_cd = ? and post_rps_ctgr_cd = ? and post_lvl = ?) cp
							on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting, bcnmafiacart.PostCatgyMTVSers, 2).
		// 부모게시물
		Joins(`inner join (select * from cart_post where bltn_no = ?) prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`, pRequest.PrtsPostNo).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
							on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
							on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))

	crdValid = db.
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
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
			    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
						on pp.cart_reg_id = a.cart_reg_id
							and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

	// 미가입 맴버이면 구독 확인 안함
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
							, a.cart_reg_id 																CartRegId
							, a.cart_no 																		CartNo
							, a.cart_nm 																		CartNm
							, a.cart_brd_reg_id 																CartBrdRegId
							, a.brd_nm 																		BrdNm
							, a.cart_post_reg_id 																CartPostRegId
							, a.brd_no                                                                         BrdNo
							, a.bltn_no                                                                       BltnNo
							, a.PrtsPostNo 																	PrtsPostNo
							, a.file_logic_path                                                               ProfNftCrdImgUrl
							, a.mmb_no                                                                        PostMmbNo
							, a.mmb_st_cd                                                                     PostMmbStCd
							, a.nick                                                                          PostMmbNick
						 , mb.blk_mmb_reg_id
						 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
						 , mb.blkfrddt                                                          				BlockDate
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 게시자가 차단회원이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd = ?
									-- 구독게시판이면
									,
										-- 게시물 공개인지 확인
										if(a.sscrp_post_inq_yn = ?
											-- 공개일 경우 내용 조회
											, a.title
											-- 비공개일 경우 카르텔 가입 후 구독 멘트
											, ?
										)
									-- 구독게시판이 아니면 컨텐츠 조회
									, a.title
								)
							-- 차단회원의 게시물 안내
							, ?
						)																					Title
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 게시자가 차단회원이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd = ?
									-- 구독게시판이면
									,
										-- 게시물 공개인지 확인
										if(a.sscrp_post_inq_yn = ?
											-- 공개일 경우 내용 조회
											, a.ctt
											-- 비공개일 경우 카르텔 가입 후 구독 멘트
											, ?
										)
									-- 구독게시판이 아니면 컨텐츠 조회
									, a.ctt
								)
							-- 차단회원의 게시물 안내
							, ?
						)																					Ctt
						, a.inq_cnt																			InqCnt
							, mps.sympty_icon_cd                                                               SymptyIconCd
							, mps_post.cnt                                                                     SymptyCnt
							, a.coment_tot_cnt                                                                ComentCnt
							, a.regdt								                                           Regdt
							, a.vot_yn								                                           VotYn
							, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
							, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
							, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
							, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
							, a.file_apnd_yn                                                                  FileApndYn
							, a.post_lvl																	PostLvl
							, a.post_rps_ctgr_cd															CtgrCd
							, a.srt_seq																		SrtSeq
						   , a.sscrp_post_inq_yn	BdyRlseYn
						   , a.sscrp_coment_inq_yn	ComentRlseYn
							, ? MmbPostSscrpYn
							, '' SscrpPlanNo
							, '' SscrpPlanNm
							, 0 SscrpPlanLvl
							, '' SscrpPlanStCd
							, '' MmbSscrpStCd
							, ? MmbSscrpStrdt
							, ? MmbSscrpEnddt
				`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil,
		)
	} else {
		// 카르텔 맴버이면 권한 및 구독 조회
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
							, a.cart_reg_id 																CartRegId
							, a.cart_no 																		CartNo
							, a.cart_nm 																		CartNm
							, a.cart_brd_reg_id 																CartBrdRegId
							, a.brd_nm 																		BrdNm
							, a.cart_post_reg_id 																CartPostRegId
							, a.brd_no                                                                         BrdNo
							, a.bltn_no                                                                       BltnNo
							, a.PrtsPostNo 																	PrtsPostNo
							, a.file_logic_path                                                               ProfNftCrdImgUrl
							, a.mmb_no                                                                        PostMmbNo
							, a.mmb_st_cd                                                                     PostMmbStCd
							, a.nick                                                                          PostMmbNick
							, mb.blk_mmb_reg_id
							, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
						 , mb.blkfrddt                                                          				BlockDate
							-- 게시자가 요청자의 차단회원인지 확인
							, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
								-- 차단회원의 게시물이 아니면
								,
									-- 구독게시판 여부 확인
									if(a.brd_typ_cd != ?
										-- 구독게시판이 아니면 컨첸츠 조회
										, a.title
										-- 구독게시판이면
										,
											-- 구독게시글 내용 공개여부 확인
											if(a.sscrp_post_inq_yn = ?
												-- 내용 공개이면 구독중이던 아니던 내용 공개
												, a.title
												-- 내용 공개 아니면
												,
													-- 요청자가 운영자, 개설자 인지 여부 확인
													if(cbai.admn_auth_yn = ?
														-- 운영, 개설자면 컨텐츠 조회
														, a.title
														-- 운영, 개설자가 아니면
														,
															-- 플랜 구독자여부 확인
															if(isnull(pp.sscrp_plan_reg_id)
																-- 플랜구독자가 아니면 구독멘트
																, ?
																-- 플랜구독자면 컨텐츠 조회
																, a.title
															)
													)
											)
									)
								-- 차단회원이면 차단된 게시물 안내
								,?
							)                                                                                   Title
							-- 게시자가 요청자의 차단회원인지 확인
							, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
								-- 차단회원의 게시물이 아니면
								,
									-- 구독게시판 여부 확인
									if(a.brd_typ_cd != ?
										-- 구독게시판이 아니면 컨첸츠 조회
										, a.ctt
										-- 구독게시판이면
										,
											-- 구독게시글 내용 공개여부 확인
											if(a.sscrp_post_inq_yn = ?
												-- 내용 공개이면 구독중이던 아니던 내용 공개
												, a.ctt
												-- 내용 공개 아니면
												,
													-- 요청자가 운영자, 개설자 인지 여부 확인
													if(cbai.admn_auth_yn = ?
														-- 운영, 개설자면 컨텐츠 조회
														, a.ctt
														-- 운영, 개설자가 아니면
														,
															-- 플랜 구독자여부 확인
															if(isnull(pp.sscrp_plan_reg_id)
																-- 플랜구독자가 아니면 구독멘트
																, ?
																-- 플랜구독자면 컨텐츠 조회
																, a.ctt
															)
													)
											)
									)
								-- 차단회원이면 차단된 게시물 안내
								,?
							)                                                                                   Ctt
						, a.inq_cnt																			InqCnt
							, mps.sympty_icon_cd                                                               SymptyIconCd
							, mps_post.cnt                                                                     SymptyCnt
							, a.coment_tot_cnt                                                                ComentCnt
							, a.regdt								                                           Regdt
							, a.vot_yn								                                           VotYn
							, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
							, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
							, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
							, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
							, a.file_apnd_yn                                                                  FileApndYn
							, a.post_lvl																	PostLvl
							, a.post_rps_ctgr_cd															CtgrCd
							, a.srt_seq																		SrtSeq
						   , a.sscrp_post_inq_yn	BdyRlseYn
						   , a.sscrp_coment_inq_yn	ComentRlseYn
							, cbai.admn_auth_yn																	AdminAuthYn
							, if(a.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
							, pp.sscrp_plan_no                           SscrpPlanNo
							, pp.sscrp_plan_nm                           SscrpPlanNm
							, pp.sscrp_plan_lvl                          SscrpPlanLvl
							, pp.sscrp_plan_st_cd                        SscrpPlanStCd
							, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
							, pp.strdt                                   MmbSscrpStrdt
							, pp.enddt                                   MmbSscrpEnddt
				`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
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
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
						on mnci.cart_reg_id = a.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
						on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
						and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
						on cbai.cart_brd_reg_id = a.cart_brd_reg_id
						and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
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
		reply.PostList = make([]bmlmafiamtv.PostListForVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

// VideoEpsodSeqChg : MTV-01-004 동영상 에피소드 순서변경
// @Summary :
// @Description :
func VideoEpsodSeqChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoEpsodSeqChgReq) (bmlmafiamtv.VideoEpsodSeqChgReply, bool, string, string) {
	var (
		reply bmlmafiamtv.VideoEpsodSeqChgReply

		cartPost  dbmlmafiacart.CartPost
		cartPosts []dbmlmafiacart.CartPost

		crdValid, tx *gorm.DB
		err, txErr   error
		encNew       *utility.ErrNCode
	)

	// 기본 페이지정보
	if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
		pRequest.PageNo = 1
		pRequest.Pagerecnum = 10
	}

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 부모게시물 조회
	crdValid = db.
		Model(&cartPost).
		// 부모게시물 번호
		Where(`bltn_no = ?`, pRequest.PrtsPostNo).
		// 삭제 게시물을 제외하고 조회
		Where(`post_st_cd != ?`, bcnmafiacart.CartPostDeleted).
		Find(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("VideoEpsodSeqChg --> Find(&cartPosts)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("VideoEpsodSeqChg --> Find(&cartPosts)").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 하위 게시물 모두 조회
	crdValid = db.Model(&cartPost).
		Where(`prts_cart_post_reg_id = ?`, cartPost.CartPostRegId). // 부모게시물이 같은 게시물들 조회
		Find(&cartPosts).
		Order(`post_lvl asc`) // 레벨순으로 정렬
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("VideoEpsodSeqChg --> Find(&cartPosts)").
			SetErrCode(bcnmafiacommon.E002500009, bcnmafiacommon.E002500009Caus, bcnmafiacommon.E002500009Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("VideoEpsodSeqChg --> Find(&cartPosts)").
			SetErrCode(bcnmafiacommon.E002500010, bcnmafiacommon.E002500010Caus, bcnmafiacommon.E002500010Msg).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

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

	var (
		targetPost               dbmlmafiacart.CartPost   // 변경하고자 하는 게시물
		chgSrtSeqBiggerThanPosts []dbmlmafiacart.CartPost // 변경하고자 하는 게시물을 제거한 목록에서 변경될 순번을 포함하여 큰 순번의 게시물 목록
		updatePosts              []dbmlmafiacart.CartPost // 최종 순번 적용된 모든 게시물
	)

	// 순번 변경 대상 게시물을 구하고, 대상 게시물을 제외한 목록 구하기
	for _, post := range cartPosts {
		// 순번 변경 대상 게시물을 구하기
		if IsSameString(post.BltnNo, pRequest.BltnNo) {
			// 순번검사
			if post.SrtSeq != pRequest.CurSrtSeq {
				encNew.SetTag("VideoEpsodSeqChg --> Updates(post)").
					SetErrCode(bcnmafiacommon.E002500013, bcnmafiacommon.E002500013Caus, bcnmafiacommon.E002500013Msg).
					Logs("post", post)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			// 순번 변경
			post.SrtSeq = pRequest.ChgSrtSeq
			targetPost = post
		} else { // 대상 게시물 외의 게시물 목록 구하기
			// 변경할 순번 포함 큰 순번들의 게시물들의 순번이 1개씩 증가처리를 위해 배열로 적재
			if post.SrtSeq >= pRequest.ChgSrtSeq {
				chgSrtSeqBiggerThanPosts = append(chgSrtSeqBiggerThanPosts, post)
			}
		}
	}

	// 현재순번이 변경하고자 하는 순번보다 작을 경우 - 3 -> 1로 변경할 때 1부터 하위로 정렬
	// 순번 변경할 게시물 목록에 대상 게시물을 앞에 추가하고, 그 뒤로 순번 정렬
	var offset int64 = 0 // 대상 게시물로 인해 증가될 순번
	for i := 1; i <= len(chgSrtSeqBiggerThanPosts); i++ {
		// 대상 게시물
		if targetPost.SrtSeq == int64(i) {
			updatePosts = append(updatePosts, targetPost)
			// 대상 게시물 추가로 인한 offset 설정
			offset = 1
		}
		// 대상 게시물 추가로 인한 offset 반영
		chgSrtSeqBiggerThanPosts[i].SrtSeq = int64(i) + offset
		updatePosts = append(updatePosts, chgSrtSeqBiggerThanPosts[i])
	}

	for _, p := range updatePosts {
		// 순번 갱신된 모든 게시물 업데이트
		crdValid = tx.Updates(p)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("VideoEpsodSeqChg --> Updates(p)").
				SetErrCode(bcnmafiacommon.E002500014, bcnmafiacommon.E002500014Caus, bcnmafiacommon.E002500014Msg).
				SetErr(err).
				Logs("targetPost", targetPost)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("VideoEpsodSeqChg --> Updates(p)").
				SetErrCode(bcnmafiacommon.E002500015, bcnmafiacommon.E002500015Caus, bcnmafiacommon.E002500015Msg).
				Logs("targetPost", targetPost)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	// 게시물 목록 조회해서 결과 반환
	var req bmlmafiamtv.VideoSersEpsodShrtListInqReq
	req.MmbNo = pRequest.MmbNo
	req.CartNo = pRequest.CartNo
	req.BrdNo = pRequest.BrdNo
	req.BltnNo = pRequest.PrtsPostNo
	req.CtgrCd = cartPost.PostRpsCtgrCd
	req.PostLvl = 2
	postInfos, _, _, _ := VideoSersEpsodShrtListInq(tx, pMmbInfo, &req)

	// 응답정보에 바인딩
	_ = utility.RecastStruct(postInfos, reply.PostList)

	return reply, true, "", ""
}

// VideoEpsodSeqChg : MTV-01-004 동영상 에피소드 순서변경
// @Summary :
// @Description :
func VideoEpsodSeqChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoEpsodSeqChgReqV110) (bmlmafiamtv.VideoEpsodSeqChgReply, bool, string, string) {
	var (
		reply bmlmafiamtv.VideoEpsodSeqChgReply

		cartPost        dbmlmafiacart.CartPost
		cartPosts       []dbmlmafiacart.CartPost
		updateCartPosts []dbmlmafiacart.CartPost

		crdValid, tx *gorm.DB
		err, txErr   error
		encNew       *utility.ErrNCode
	)

	// 기본 페이지정보
	if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
		pRequest.PageNo = 1
		pRequest.Pagerecnum = 10
	}

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 부모게시물 조회
	crdValid = db.
		Model(&cartPost).
		// 부모게시물 번호
		Where(`bltn_no = ?`, pRequest.PrtsPostNo).
		// 삭제 게시물을 제외하고 조회
		Where(`post_st_cd != ?`, bcnmafiacart.CartPostDeleted).
		Find(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("VideoEpsodSeqChg --> Find(&cartPosts)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("VideoEpsodSeqChg --> Find(&cartPosts)").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 하위 게시물 모두 조회
	crdValid = db.Model(&cartPost).
		Where(`prts_cart_post_reg_id = ?`, cartPost.CartPostRegId). // 부모게시물이 같은 게시물들 조회
		// 삭제 게시물을 제외하고 조회
		Where(`post_st_cd != ?`, bcnmafiacart.CartPostDeleted).
		Find(&cartPosts).
		Order(`post_lvl asc`) // 레벨순으로 정렬
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("VideoEpsodSeqChg --> Find(&cartPosts)").
			SetErrCode(bcnmafiacommon.E002500009, bcnmafiacommon.E002500009Caus, bcnmafiacommon.E002500009Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("VideoEpsodSeqChg --> Find(&cartPosts)").
			SetErrCode(bcnmafiacommon.E002500010, bcnmafiacommon.E002500010Caus, bcnmafiacommon.E002500010Msg).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 요청정보의 순번 적용
	var (
		ok bool // 순번이 정상처리되었는지의 여부 - 변경할 순번이 기존에 존재하는지 확인하고, 그 게시물이 요청정보에 존재하는지 확인하기 위한 용도
	)
	for _, pl := range pRequest.PostList {
		ok = false
		// 에피소드 목록에서 일치하는 게시물의 순번 확인
		for _, cp := range cartPosts {
			// 변경할 대상 게시물
			if IsSameString(pl.BltnNo, cp.BltnNo) {
				if pl.SrtSeq != cp.SrtSeq {
					// 변경할 순번이 기존 게시물 중 어떤 게시물인지 찾기
					for _, cpTmp := range cartPosts {
						// 순번에 해당하는 게시물 번호
						if IsSame(pl.SrtSeq, cpTmp.SrtSeq) {
							// 이 게시물 번호가 요청정보에 있어야만하는데, 있는지 확인
							for _, plTmp := range pRequest.PostList {
								if IsSameString(cpTmp.BltnNo, plTmp.BltnNo) {
									ok = true
								}
							}
						}
					}

					// ok 여부와 관계 없이 수행
					// 요청 순번으로 변경
					cp.SrtSeq = pl.SrtSeq
					// 업데이트할 게시물 목록에 추가
					updateCartPosts = append(updateCartPosts, cp)
				} else {
					// 순번 변경이 없으므로 처리 내용 없
					ok = true
				}
			}
		}
		if !ok {
			encNew.SetTag("VideoEpsodSeqChg --> Find(&cartPosts)").
				SetErrCode(bcnmafiacommon.E002500019, bcnmafiacommon.E002500019Caus, bcnmafiacommon.E002500019Msg).
				Logs("pl", pl, "updateCartPosts", updateCartPosts)
			return reply, false, encNew.Code(), encNew.Msg()
		}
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

	for _, p := range updateCartPosts {
		// 순번 갱신된 모든 게시물 업데이트
		crdValid = tx.Updates(p)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("VideoEpsodSeqChg --> Updates(p)").
				SetErrCode(bcnmafiacommon.E002500014, bcnmafiacommon.E002500014Caus, bcnmafiacommon.E002500014Msg).
				SetErr(err).
				Logs("updateCartPosts", updateCartPosts)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("VideoEpsodSeqChg --> Updates(p)").
				SetErrCode(bcnmafiacommon.E002500015, bcnmafiacommon.E002500015Caus, bcnmafiacommon.E002500015Msg).
				Logs("updateCartPosts", updateCartPosts)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	// 게시물 목록 조회해서 결과 반환
	var req bmlmafiamtv.VideoSersEpsodShrtListInqReq
	req.MmbNo = pRequest.MmbNo
	req.CartNo = pRequest.CartNo
	req.BrdNo = pRequest.BrdNo
	req.BltnNo = pRequest.PrtsPostNo
	req.CtgrCd = cartPosts[0].PostRpsCtgrCd
	req.PostLvl = 1
	req.PageNo = pRequest.PageNo
	req.Pagerecnum = pRequest.Pagerecnum
	videoSersEpsodShrtListInqReply, _, _, _ := VideoSersEpsodShrtListInq(tx, pMmbInfo, &req)

	// 응답정보에 바인딩
	reply.PostList = videoSersEpsodShrtListInqReply.PostList[0].PostList

	return reply, true, "", ""
}

// VideoSersEpsodShrtListInq : MTV-01-005 동영상 시리즈 에피소드 단편 목록 조회
// @Summary :
// @Description :
func VideoSersEpsodShrtListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoSersEpsodShrtListInqReq) (bmlmafiamtv.VideoSersEpsodShrtListInqReply, bool, string, string) {
	var (
		reply         bmlmafiamtv.VideoSersEpsodShrtListInqReply
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		postNPlans    []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles     []bmlmafiacart.PostFileForPostInfoInqV120

		err         error
		enc, encNew *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ      *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	{ // 요청정보 체크
		// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
		if len(pRequest.Srchw) < 1 {
			escStr = ""
		}

		// 기본 페이지정보
		if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
			pRequest.PageNo = 1
			pRequest.Pagerecnum = 10
		}

		// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
		cartNEntyV110, enc = getCartOrEntry(db, pMmbInfo, pRequest.CartNo)
		if enc != nil {
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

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
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cp.regdt desc")).
		Select(`cb.brd_typ_cd
						, c.cart_reg_id
						, c.cart_no
						, c.cart_nm
						, cb.cart_brd_reg_id
						, cb.brd_nm
						, cp.cart_post_reg_id
						, cb.brd_no
						, cp.bltn_no
						, prtscp.bltn_no		PrtsPostNo
						, nci.file_logic_path
						, mi.mmb_reg_id
						, mi.mmb_no
						, mi.mmb_st_cd
						, mi.nick
						, cp.title
						, cp.ctt
						, cp.inq_cnt
						, cp.file_apnd_yn
					   , cp.sscrp_post_inq_yn
					   , cp.sscrp_coment_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						, cp.post_lvl
						, cp.post_rps_ctgr_cd
						, cp.srt_seq
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cartNEntyV110.CartRegId,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 부모게시물 번호, 상태 게시중, 시리즈, 레빌1, 작성자 본인
		Joins(`inner join (select * from cart_post where if(? = '' or ? is null, 1=1, bltn_no = ?) and post_st_cd = ? and post_rps_ctgr_cd = ? and if(? = '' or ? is null, 1=1, post_lvl = ?)) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`,
			pRequest.BltnNo, pRequest.BltnNo, pRequest.BltnNo,
			bcnmafiacart.CartPosting,
			pRequest.CtgrCd,
			pRequest.PostLvl, pRequest.PostLvl, pRequest.PostLvl).
		// 자식게시물
		Joins(`left join cart_post prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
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
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

	// 미가입 맴버이면 구독 확인 안함
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.PrtsPostNo 											PrtsPostNo
						, a.title	 												PostTitle
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, a.post_lvl 												PostLvl
						, a.post_rps_ctgr_cd 										CtgrCd
						, a.srt_seq 												SrtSeq
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil,
		)
	} else {
		// 카르텔 맴버이면 권한 및 구독 조회
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.PrtsPostNo 											PrtsPostNo
						, a.title	 												PostTitle
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.title
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.title
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.title
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.title
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Title
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, a.post_lvl 												PostLvl
						, a.post_rps_ctgr_cd 										CtgrCd
						, a.srt_seq 												SrtSeq
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, cbai.admn_auth_yn																	AdminAuthYn
						, if(a.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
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
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = a.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = a.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	for _, v := range postNPlans {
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
		reply.PostList = make([]bmlmafiamtv.PrtsPostNPost, 0)
	}

	subQ = nil
	crdValid = nil
	postNPlans = make([]bmlmafiamtv.PostForVideoSersInfoListInqReply, 0)

	if len(reply.PostList) > 0 {

		for j, p := range reply.PostList {
			// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
			subQ = db.
				Select(`cb.brd_typ_cd
						, c.cart_reg_id
						, c.cart_no
						, c.cart_nm
						, cb.cart_brd_reg_id
						, cb.brd_nm
						, cp.cart_post_reg_id
						, cb.brd_no
						, cp.bltn_no
						, prtscp.bltn_no		PrtsPostNo
						, nci.file_logic_path
						, mi.mmb_reg_id
						, mi.mmb_no
						, mi.mmb_st_cd
						, mi.nick
						, cp.title
						, cp.ctt
						, cp.inq_cnt
						, cp.file_apnd_yn
					   , cp.sscrp_post_inq_yn
					   , cp.sscrp_coment_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						, cp.post_lvl
						, cp.post_rps_ctgr_cd
						, cp.srt_seq
						`).
				// 카르텔 상태 운영중
				Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
				// 게시판 종류 공지사항이 아닌 게시판
				Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
					pRequest.BrdNo, cartNEntyV110.CartRegId,
					// 동영상
					bcnmafiacart.CartBrdTypesVideo,
					bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
				// 게시물 부모게시물 번호, 상태 게시중, 시리즈, 레빌1, 작성자 본인
				Joins(`inner join (select * from cart_post where post_st_cd = ? and post_rps_ctgr_cd = ? and post_lvl = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting, p.CtgrCd, p.PostLvl+1).
				// 자식게시물
				Joins(`left join cart_post prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`).
				// 게시물의 게시자
				Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
				// 게시자의 프로필 이미지
				Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
					string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
				Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
					utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
					utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
				Order(`cp.srt_seq asc`)

			crdValid = db.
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
				// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
				Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
				// 게시물에 대한 나의 구독
				Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

			// 미가입 맴버이면 구독 확인 안함
			if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
				crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.PrtsPostNo 											PrtsPostNo
						, a.title	 												PostTitle
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, a.post_lvl 												PostLvl
						, a.post_rps_ctgr_cd 										CtgrCd
						, a.srt_seq 												SrtSeq
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
					// 구독게시판
					bcnmafiacart.CartBrdTypeSscrp,
					// 구독 게시물 공개인지 확인
					bcnmafiacart.FlagY,
					// 카르텔 가입 후 구독 멘트
					bcnmafiacart.SscrpPostNeedJoinPlanNCart,
					// 차단회원의 게시물 안내
					bcnmafiacart.BlkPost,
					// 구독게시판
					bcnmafiacart.CartBrdTypeSscrp,
					// 구독 게시물 공개인지 확인
					bcnmafiacart.FlagY,
					// 카르텔 가입 후 구독 멘트
					bcnmafiacart.SscrpPostNeedJoinPlanNCart,
					// 차단회원의 게시물 안내
					bcnmafiacart.BlkPost,
					// 회원투표상태코드 : 투표전
					bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
					bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
					// 투표상태 : 종료
					bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
					bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
					// 회원게시물구독여부
					bcnmafiacart.FlagN,
					// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
					nil, nil,
				)
			} else {
				// 카르텔 맴버이면 권한 및 구독 조회
				crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.PrtsPostNo 											PrtsPostNo
						, a.title	 												PostTitle
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.title
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.title
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.title
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.title
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Title
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, a.post_lvl 												PostLvl
						, a.post_rps_ctgr_cd 										CtgrCd
						, a.srt_seq 												SrtSeq
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, cbai.admn_auth_yn																	AdminAuthYn
						, if(a.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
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
					// 회원투표상태코드 : 투표전
					bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
					bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
					// 투표상태 : 종료
					bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
					bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
					// 구독게시판이 아니면 항상 빈값
					bcnmafiacart.CartBrdTypeSscrp,
					// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
					bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
				).
					Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
							on mnci.cart_reg_id = a.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
					Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
							on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
							and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
					// 카르텔 게시판 권한 정보 : 조회권한
					Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
							on cbai.cart_brd_reg_id = a.cart_brd_reg_id
							and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
			}

			err = crdValid.Scan(&postNPlans).Error
			if err != nil {
				enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}

			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

			// 게시물
			_ = utility.RecastStruct(postNPlans, &reply.PostList[j].PostList)

			// 게시물 첨부파일
			for _, v := range postNPlans {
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
						for k, w := range reply.PostList[j].PostList {
							if reply.PostList[j].PostList[k].PostFileList == nil {
								reply.PostList[j].PostList[k].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
							}
							if IsSameString(v.BltnNo, w.BltnNo) {
								reply.PostList[j].PostList[k].PostFileList = postFiles
								continue
							}
						}
					} else {
						postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
					}
				}
			}

			if len(reply.PostList[j].PostList) < 1 || reply.PostList[j].PostList == nil {
				reply.PostList[j].PostList = make([]bmlmafiamtv.PostListForVideoSersInfoListInqReply, 0)
			}
		}
	}

	return reply, true, "", ""
}

// VideoPostInfoInq : MTV-01-006 동영상 게시물 정보 조회
// @Summary :
// @Description :
func VideoPostInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoPostInfoInqReq) (bmlmafiamtv.VideoPostInfoInqReply, bool, string, string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		reply bmlmafiamtv.VideoPostInfoInqReply

		cartPost dbmlmafiacart.CartPost

		post      bmlmafiacart.PostInfoForPostInfoInqV120
		postFiles []bmlmafiacart.PostFileForPostInfoInqV120
		sympties  []bmlmafiacart.SymptyForPostInfoInq
		coments   []bmlmafiacart.ComentForPostInfoInq

		req bmlmafiacart.PostInfoInqReq

		encNew *utility.ErrNCode

		srvrTime     time.Time
		err          error
		crdValid, tx *gorm.DB
		txErr        error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	_ = utility.RecastStruct(pRequest, &req)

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

	// 게시물 조회
	cartPost.BltnNo = pRequest.BltnNo
	crdValid = tx.Find(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201086, bcnmafiacommon.E001201086Caus, bcnmafiacommon.E001201086Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201087, bcnmafiacommon.E001201087Caus, bcnmafiacommon.E001201087Msg).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 조회수 증가
	cartPost.InqCnt = cartPost.InqCnt + 1
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Updates(&cartPost)", cartPost)
	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201086, bcnmafiacommon.E001201086Caus, bcnmafiacommon.E001201086Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201087, bcnmafiacommon.E001201087Caus, bcnmafiacommon.E001201087Msg).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	post, postFiles, sympties, coments, _, _, _ = PostInquiry(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeVideo, req, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
	//encNew.Logging("InqPostInfo()", postFiles, sympties, coments, _, _)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(post, &reply)
	reply.PostFileList = postFiles
	reply.SymptyList = sympties
	reply.ComentList = coments

	return reply, true, "", ""
}

// VideoPostReg : MTV-01-007 동영상 게시물 등록
// @Summary :
// @Description :
func VideoPostReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoPostRegReq) (bmlmafiamtv.VideoPostRegReply, bool, string, string) {

	var (
		reply         bmlmafiamtv.VideoPostRegReply
		commonReq     bmlmafiassc.PostRegistrationReqV130
		commonReqV100 bmlmafiassc.PostRegistrationReq
		commonReply   bmlmafiassc.PostRegistrationForStreamingReply
		encNew        *utility.ErrNCode

		pushMsgData      bmlmafiacommon.PushMsgAL00100002
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string

		err   error
		tx    *gorm.DB
		txErr error

		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 동영상 게시물의 요청정보 검증 (동일검증 로직 : MTV-01-012 관리 동영상 목록 조회)
	if len(pRequest.PrtsPostNo) > 0 || pRequest.PostLvl > 0 {

		// 부모 게시물이 있을 때
		if len(pRequest.PrtsPostNo) > 0 {
			// 시리즈가 아니면 오류
			if !IsSameString(pRequest.CtgrCd, bcnmafiacart.PostCatgyMTVSers) {
				if len(pRequest.PrtsPostNo) < 1 {
					encNew.SetTag("MgntVideoListInq --> len(pRequest.PrtsPostNo) > 0").
						SetErrCode(bcnmafiacommon.E002500006, bcnmafiacommon.E002500006Caus, bcnmafiacommon.E002500006Msg).Log()
					return reply, false, encNew.Code(), encNew.Msg()
				}
			}

			// 게시물 레벨이 없다면 오류
			if pRequest.PostLvl < 1 {
				if len(pRequest.PrtsPostNo) < 1 {
					encNew.SetTag("MgntVideoListInq --> len(pRequest.PrtsPostNo) > 0").
						SetErrCode(bcnmafiacommon.E002500007, bcnmafiacommon.E002500007Caus, bcnmafiacommon.E002500007Msg).Log()
					return reply, false, encNew.Code(), encNew.Msg()
				}
			}
		}

		// 게시물 레벨은 게시물 대표 카테고리 코드가 시리즈인 경우만 값이 있으므로 검사
		if pRequest.PostLvl > 1 {
			// 부모게시물이 없다면 오류
			if len(pRequest.PrtsPostNo) < 1 {
				encNew.SetTag("MgntVideoListInq --> pRequest.PostLvl > 1").
					SetErrCode(bcnmafiacommon.E002500004, bcnmafiacommon.E002500004Caus, bcnmafiacommon.E002500004Msg).Log()
				return reply, false, encNew.Code(), encNew.Msg()
			}
		} else {
			// 게시물 레벨이 0 또는 1인 경우는 상위 게시물이 존재할 수 없음
			if len(pRequest.PrtsPostNo) > 0 {
				encNew.SetTag("MgntVideoListInq --> pRequest.PostLvl < 2").
					SetErrCode(bcnmafiacommon.E002500005, bcnmafiacommon.E002500005Caus, bcnmafiacommon.E002500005Msg).Log()
				return reply, false, encNew.Code(), encNew.Msg()
			}
		}
	}

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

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

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostRegistrationForStreaming(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		_ = utility.RecastStruct(commonReq, &commonReqV100)
		err = DeletePostTempFile(s3Info, commonReqV100.PostFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	// 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.FrndNick = pMmbInfo.Nick
	pushMsgData.CartNm = commonReply.DbmlCart.CartNm
	pushMsgData.BrdNm = commonReply.DbmlCartBrd.BrdNm
	pushMsgData.BltnatclTitle = getPushTitle(commonReply.DbmlCartPost.Title.String, commonReply.DbmlCartPost.Ctt)
	pushMsgData.CartNo = commonReply.DbmlCart.CartNo
	pushMsgData.BrdNo = commonReply.BrdNo
	pushMsgData.BrdTypCd = commonReply.BrdTypCd
	pushMsgData.BltnNo = commonReply.BltnNo

	// 새글 등록자의 친구목록 조회
	err = db.Select(`receiver_mi.mmb_reg_id 	MmbRegId
							, sender_mi.mmb_reg_id 	SndgMmbRegId
     						, receiver_md.push_id   PushId
							`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) sender_mi`, pMmbInfo.MmbRegId).
		// 나를 친구로 등록하고 알림 받기를 설정한 회원조회
		Joins(`inner join (select * from mmb_frnd where mmb_frnd_reg_id = ? and notc_yn = ?) receiver_mf
					on sender_mi.mmb_reg_id = receiver_mf.mmb_frnd_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.FlagY).
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ?) receiver_mi
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.MmbStJoined).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Scan(&pushMsgTrmsInfos)").
			SetErrCode(bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg).
			SetTxCommitYn(true).
			SetErr(err).Log()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg -> Scan(&pushMsgTrmsInfos)", pushMsgTrmsInfos)

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 대량 발송
	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdFrnd, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostReg --> MsgMassTrms", errCd, errMsg)
	}

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo
	reply.PrtsPostNo = commonReply.PrtsPostNo
	reply.PostLvl = commonReply.PostLvl
	reply.CtgrCd = commonReply.CtgrCd
	reply.SrtSeq = commonReply.SrtSeq
	reply.StrmVideoFileList = commonReply.StrmVideoFileList

	return reply, true, "", ""
}

// VideoPostChg : MTV-01-008 동영상 게시물 수정
// @Summary :
// @Description :
func VideoPostChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoPostChgReq) (bmlmafiamtv.VideoPostChgReply, bool, string, string) {
	var (
		reply bmlmafiamtv.VideoPostChgReply

		commonReq   bmlmafiassc.PostEditReqV130
		commonReply bmlmafiassc.PostEditForStreamingReply
		encNew      *utility.ErrNCode

		err    error
		tx     *gorm.DB
		txErr  error
		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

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

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEditForStreaming(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeNormal, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		var postFileList []bmlmafiacart.PostFileForPostRegV120
		_ = utility.RecastStruct(commonReq.PostFileList, &postFileList)
		err = DeletePostTempFile(s3Info, postFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo
	reply.PrtsPostNo = commonReply.PrtsPostNo
	reply.PostLvl = commonReply.PostLvl
	reply.CtgrCd = commonReply.CtgrCd
	reply.SrtSeq = commonReply.SrtSeq
	reply.StrmVideoFileList = commonReply.StrmVideoFileList

	return reply, true, "", ""
}

// VideoEpsodSersMvg : MTV-01-009 동영상 에피소드 시리즈 이동
// @Summary :
// @Description :
func VideoEpsodSersMvg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoEpsodSersMvgReq) (bmlmafiamtv.VideoEpsodSersMvgReply, bool, string, string) {
	var (
		reply             bmlmafiamtv.VideoEpsodSersMvgReply
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110

		prtsCartPost dbmlmafiacart.CartPost
		cartPost     dbmlmafiacart.CartPost

		srvrTime time.Time

		err         error
		enc, encNew *utility.ErrNCode
		crdValid    *gorm.DB
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyMvg)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시물 조회
	cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	crdValid = db.Limit(1).Find(&cartPost, &cartPost).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where del = ?) cbai
					on cbai.cart_brd_reg_id = cp.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Find(&cartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Find(&cartPost)", bcnmafiacommon.E001201066, bcnmafiacommon.E001201066Caus, bcnmafiacommon.E001201066Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 부모 게시물 조회
	prtsCartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	prtsCartPost.BltnNo = pRequest.ChgPrtsPostNo
	crdValid = db.Limit(1).Find(&prtsCartPost, &prtsCartPost).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where del = ?) cbai
					on cbai.cart_brd_reg_id = cp.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Find(&prtsCartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Find(&prtsCartPost)", bcnmafiacommon.E001201066, bcnmafiacommon.E001201066Caus, bcnmafiacommon.E001201066Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Find(&prtsCartPost)", prtsCartPost)
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, prtsCartPost.CartPostRegId, prtsCartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 이동할 부모게시물의 레벨과의 비교
	if prtsCartPost.PostLvl-1 != cartPost.PostLvl {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002500018, bcnmafiacommon.E002500018Caus, bcnmafiacommon.E002500018Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시물 스키마에 삭제코드 적용
	cartPost.PrtsCartPostRegId = prtsCartPost.CartPostRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Updates(&cartPost)", cartPost)
	crdValid = db.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002500016, bcnmafiacommon.E002500016Caus, bcnmafiacommon.E002500016Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002500017, bcnmafiacommon.E002500017Caus, bcnmafiacommon.E002500017Msg).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	reply.BrdNo = pRequest.BrdNo
	reply.BrdTypCd = cartNBrdNEntyV110.BrdTypCd
	reply.BltnNo = cartPost.BltnNo
	reply.PrtsPostNo = prtsCartPost.BltnNo
	reply.PostLvl = cartPost.PostLvl
	reply.CtgrCd = cartPost.PostRpsCtgrCd
	reply.SrtSeq = cartPost.SrtSeq

	return reply, true, "", ""
}

// VideoPostDel : MTV-01-010 동영상 게시물 삭제
// @Summary :
// @Description :
func VideoPostDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.VideoPostDelReq) (bmlmafiamtv.VideoPostDelReply, bool, string, string) {
	var (
		reply       bmlmafiamtv.VideoPostDelReply
		cartPost    dbmlmafiacart.CartPost
		cartPosts   []dbmlmafiacart.CartPost
		srvrTime    time.Time
		err, txErr  error
		enc, encNew *utility.ErrNCode

		tx, crdValid *gorm.DB
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물 조회
	crdValid = db.Select(`cp.cart_post_reg_id,
						   cp.cart_brd_reg_id,
						   cp.prts_cart_post_reg_id,
						   cp.post_lvl,
						   cp.mmb_reg_id,
						   cp.bltn_no,
						   cp.title,
						   cp.ctt,
						   cp.post_st_cd,
						   cp.file_apnd_yn,
						   cp.vot_yn,
						   cp.file_tot_cnt,
						   cp.coment_tot_cnt,
						   cp.coment_wrtg_yn,
						   cp.sscrp_post_inq_yn,
						   cp.sscrp_coment_inq_yn,
						   cp.post_rps_ctgr_cd,
						   cp.srt_seq,
						   cp.inq_cnt,
						   cp.regdt,
						   cp.regr,
						   cp.moddt,
						   cp.modifr`).
		Table(`(select * from cart_post where bltn_no = ?) cp`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = (select cart_reg_id from cart where cart_no = ?) and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pRequest.CartNo, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where del = ?) cbai
					on cbai.cart_brd_reg_id = cp.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Find(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Find(&cartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Find(&cartPost)", bcnmafiacommon.E001201066, bcnmafiacommon.E001201066Caus, bcnmafiacommon.E001201066Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Find(&cartPost)", cartPost)

	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostSt(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getErrorMsgForCartPostSt()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// 자신의 글이 아닌 경우
	if !IsSameString(cartPost.MmbRegId, pMmbInfo.MmbRegId) {
		// 게시판 권한 확인
		_, enc = getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyBrdCre)
		if enc != nil {
			return reply, false, enc.Code(), enc.Msg()
		}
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

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시물 스키마에 삭제코드 적용
	cartPost.PostStCd = bcnmafiacart.CartPostDeleted
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Updates(&cartPost)", cartPost)
	crdValid = db.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201086, bcnmafiacommon.E001201086Caus, bcnmafiacommon.E001201086Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201087, bcnmafiacommon.E001201087Caus, bcnmafiacommon.E001201087Msg).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	{ // 시리즈의 에피소드인 경우는 다른 에피소드의 정렬 순번 수정
		// 시리즈이고, 레벨이 1보다 큰 경우
		if IsSameString(cartPost.PostRpsCtgrCd, bcnmafiacart.PostCatgyMTVSers) && cartPost.PostLvl > 1 {
			// 하위 게시물 모두 조회
			crdValid = tx.Model(&cartPost).
				Where(`prts_cart_post_reg_id = ?`, cartPost.PrtsCartPostRegId). // 부모게시물이 같은 게시물들 조회
				Find(&cartPosts).
				Order(`post_lvl asc`) // 레벨순으로 정렬
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostDel --> Find(&cartPosts)").
					SetErrCode(bcnmafiacommon.E002500009, bcnmafiacommon.E002500009Caus, bcnmafiacommon.E002500009Msg).
					SetErr(err).
					Logs("cartPost", cartPost)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("PostDel --> Find(&cartPosts)").
					SetErrCode(bcnmafiacommon.E002500010, bcnmafiacommon.E002500010Caus, bcnmafiacommon.E002500010Msg).
					Logs("cartPost", cartPost)
				return reply, false, encNew.Code(), encNew.Msg()
			}
			crdValid = nil

			// 순번갱신
			for i, post := range cartPosts {
				// 기존 게시물의 순번과 갱신할 순번이 다른 경우에만 업데이트 수행
				if post.PostLvl != int64(i) {
					post.PostLvl = int64(i)
					// 변경된 순번 업데이트
					crdValid = tx.Updates(post)
					err = crdValid.Error
					if err != nil {
						encNew.SetTag("PostDel --> Updates(post)").
							SetErrCode(bcnmafiacommon.E002500011, bcnmafiacommon.E002500011Caus, bcnmafiacommon.E002500011Msg).
							SetErr(err).
							Logs("post", post)
						return reply, false, encNew.Code(), encNew.Msg()
					}
					if crdValid.RowsAffected < 1 {
						encNew.SetTag("PostDel --> Updates(post)").
							SetErrCode(bcnmafiacommon.E002500012, bcnmafiacommon.E002500012Caus, bcnmafiacommon.E002500012Msg).
							Logs("post", post)
						return reply, false, encNew.Code(), encNew.Msg()
					}
					crdValid = nil
				}
			}
		}
	}

	return reply, true, "", ""
}

// MgntVideoListInq : MTV-01-012 관리 동영상 목록 조회
// @Summary :
// @Description :
func MgntVideoListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiamtv.MgntVideoListInqReq) (bmlmafiamtv.MgntVideoListInqReply, bool, string, string) {
	var (
		reply         bmlmafiamtv.MgntVideoListInqReply
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		postNPlans    []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles     []bmlmafiacart.PostFileForPostInfoInqV120

		cartPost dbmlmafiacart.CartPost

		err         error
		enc, encNew *utility.ErrNCode

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		crdValid, subQ, sscrpQ *gorm.DB
		mspQ, mmspQ, pspQ      *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	{ // 요청정보 체크
		// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
		if len(pRequest.Srchw) < 1 {
			escStr = ""
		}

		// 기본 페이지정보
		if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
			pRequest.PageNo = 1
			pRequest.Pagerecnum = 10
		}

		// 카르텔 및 회원의 카르텔가입정보를 조회 - 비회원은 가입정보가 없을 수 있음
		cartNEntyV110, enc = getCartOrEntry(db, pMmbInfo, pRequest.CartNo)
		if enc != nil {
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		rlseYn = bcnmafiacart.FlagY
	}

	// 동영상 게시물의 요청정보 검증 (동일검증 로직 : MTV-01-007 동영상 게시물 등록)
	if len(pRequest.PrtsPostNo) > 0 || pRequest.PostLvl > 0 {

		// 부모 게시물이 있을 때
		if len(pRequest.PrtsPostNo) > 0 {
			// 시리즈가 아니면 오류
			if !IsSameString(pRequest.CtgrCd, bcnmafiacart.PostCatgyMTVSers) {
				if len(pRequest.PrtsPostNo) < 1 {
					encNew.SetTag("MgntVideoListInq --> len(pRequest.PrtsPostNo) > 0").
						SetErrCode(bcnmafiacommon.E002500006, bcnmafiacommon.E002500006Caus, bcnmafiacommon.E002500006Msg).Log()
					return reply, false, encNew.Code(), encNew.Msg()
				}
			}

			// 게시물 레벨이 없다면 오류
			if pRequest.PostLvl < 1 {
				if len(pRequest.PrtsPostNo) < 1 {
					encNew.SetTag("MgntVideoListInq --> len(pRequest.PrtsPostNo) > 0").
						SetErrCode(bcnmafiacommon.E002500007, bcnmafiacommon.E002500007Caus, bcnmafiacommon.E002500007Msg).Log()
					return reply, false, encNew.Code(), encNew.Msg()
				}
			}
		}

		// 게시물 레벨은 게시물 대표 카테고리 코드가 시리즈인 경우만 값이 있으므로 검사
		if pRequest.PostLvl > 1 {
			// 부모게시물이 없다면 오류
			if len(pRequest.PrtsPostNo) < 1 {
				encNew.SetTag("MgntVideoListInq --> pRequest.PostLvl > 1").
					SetErrCode(bcnmafiacommon.E002500004, bcnmafiacommon.E002500004Caus, bcnmafiacommon.E002500004Msg).Log()
				return reply, false, encNew.Code(), encNew.Msg()
			}
		} else {
			// 게시물 레벨이 0 또는 1인 경우는 상위 게시물이 존재할 수 없음
			if len(pRequest.PrtsPostNo) > 0 {
				encNew.SetTag("MgntVideoListInq --> pRequest.PostLvl < 2").
					SetErrCode(bcnmafiacommon.E002500005, bcnmafiacommon.E002500005Caus, bcnmafiacommon.E002500005Msg).Log()
				return reply, false, encNew.Code(), encNew.Msg()
			}
		}

		// 시리즈인 경우에만 검증
		if IsSameString(pRequest.CtgrCd, bcnmafiacart.PostCatgyMTVSers) {
			// 부모 게시물의 등록아이디 구하기
			if len(pRequest.PrtsPostNo) > 0 {
				cartPost.BltnNo = pRequest.PrtsPostNo
				crdValid = db.Find(&cartPost, cartPost)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("MgntVideoListInq --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500001, bcnmafiacommon.E002500001Caus, bcnmafiacommon.E002500001Msg).
						SetErr(err).
						Logs("cartPost", cartPost)
					return reply, false, encNew.Code(), encNew.Msg()
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("MgntVideoListInq --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500002, bcnmafiacommon.E002500002Caus, bcnmafiacommon.E002500002Msg).
						Logs("cartPost", cartPost)
					return reply, false, encNew.Code(), encNew.Msg()
				}
				crdValid = nil

				// 삭제된 게시물에 하위 게시물 추가 시도
				if IsSameString(cartPost.PostStCd, bcnmafiacart.CartPostDeleted) {
					encNew.SetTag("MgntVideoListInq --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500008, bcnmafiacommon.E002500008Caus, bcnmafiacommon.E002500008Msg).
						Logs("cartPost", cartPost)
					return reply, false, encNew.Code(), encNew.Msg()
				}
			}
		}
	}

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
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cp.regdt desc")).
		Select(`cb.brd_typ_cd
						, c.cart_reg_id
						, c.cart_no
						, c.cart_nm
						, cb.cart_brd_reg_id
						, cb.brd_nm
						, cp.cart_post_reg_id
						, cb.brd_no
						, cp.bltn_no
						, prtscp.bltn_no		PrtsPostNo
						, nci.file_logic_path
						, mi.mmb_reg_id
						, mi.mmb_no
						, mi.mmb_st_cd
						, mi.nick
						, cp.title
						, cp.ctt
						, cp.inq_cnt
						, cp.file_apnd_yn
					   , cp.sscrp_post_inq_yn
					   , cp.sscrp_coment_inq_yn
						, cp.coment_tot_cnt
						, cp.regdt
						, cp.vot_yn
						, cp.post_lvl
						, cp.post_rps_ctgr_cd
						, cp.srt_seq
						`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cartNEntyV110.CartRegId,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 부모게시물 번호, 상태 게시중, 시리즈, 레빌1, 작성자 본인
		Joins(`inner join (select * from cart_post where if(? = '' or ? is null, 1=1, prts_cart_post_reg_id = ?) and post_st_cd = ? and post_rps_ctgr_cd = ? and post_lvl = ? and regr = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, pRequest.PrtsPostNo, pRequest.PrtsPostNo, cartPost.CartPostRegId, bcnmafiacart.CartPosting, pRequest.CtgrCd, pRequest.PostLvl, pMmbInfo.MmbRegId).
		// 부모게시물
		Joins(`left join cart_post prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`).
		// 게시물의 게시자
		Joins(`left join (select * from mmb_info) mi
						on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
						on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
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
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
		    			on mb.blk_mmb_reg_id = a.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = a.cart_reg_id
						and pp.cart_post_reg_id = a.cart_post_reg_id`, sscrpQ)

	// 미가입 맴버이면 구독 확인 안함
	if !isJoinedCart(cartNEntyV110.CartNtryStCd) {
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.PrtsPostNo 											PrtsPostNo
						, a.title	 												PostTitle
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
					 , mb.blk_mmb_reg_id
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                  					BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.title
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.title
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Title
					, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
						-- 게시자가 차단회원이 아니면
						,
							-- 구독게시판 여부 확인
							if(a.brd_typ_cd = ?
								-- 구독게시판이면
								,
									-- 게시물 공개인지 확인
									if(a.sscrp_post_inq_yn = ?
										-- 공개일 경우 내용 조회
										, a.ctt
										-- 비공개일 경우 카르텔 가입 후 구독 멘트
										, ?
									)
								-- 구독게시판이 아니면 컨텐츠 조회
								, a.ctt
							)
						-- 차단회원의 게시물 안내
						, ?
					)																					Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, a.post_lvl 												PostLvl
						, a.post_rps_ctgr_cd 										CtgrCd
						, a.srt_seq 												SrtSeq
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 구독게시판
			bcnmafiacart.CartBrdTypeSscrp,
			// 구독 게시물 공개인지 확인
			bcnmafiacart.FlagY,
			// 카르텔 가입 후 구독 멘트
			bcnmafiacart.SscrpPostNeedJoinPlanNCart,
			// 차단회원의 게시물 안내
			bcnmafiacart.BlkPost,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil,
		)
	} else {
		// 카르텔 맴버이면 권한 및 구독 조회
		crdValid = crdValid.Select(`a.brd_typ_cd                                                                    BrdTypCd
						, a.cart_reg_id 																CartRegId
						, a.cart_no 																		CartNo
						, a.cart_nm 																		CartNm
						, a.cart_brd_reg_id 																CartBrdRegId
						, a.brd_nm 																		BrdNm
						, a.cart_post_reg_id 																CartPostRegId
						, a.brd_no                                                                         BrdNo
						, a.bltn_no                                                                       BltnNo
						, a.PrtsPostNo 											PrtsPostNo
						, a.title	 												PostTitle
						, a.file_logic_path                                                               ProfNftCrdImgUrl
						, a.mmb_no                                                                        PostMmbNo
						, a.mmb_st_cd                                                                     PostMmbStCd
						, a.nick                                                                          PostMmbNick
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.title
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.title
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.title
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.title
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Title
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(a.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, a.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(a.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, a.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, a.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, a.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   Ctt
						, a.inq_cnt																			InqCnt
						, mps.sympty_icon_cd                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, a.post_lvl 												PostLvl
						, a.post_rps_ctgr_cd 										CtgrCd
						, a.srt_seq 												SrtSeq
						, if(a.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))							MmbVotStCd
						, if(a.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))							MmbVotStNm
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)			VotStCd
						, if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)		VotStNm
						, a.file_apnd_yn                                                                  FileApndYn
					   , a.sscrp_post_inq_yn	BdyRlseYn
					   , a.sscrp_coment_inq_yn	ComentRlseYn
						, cbai.admn_auth_yn																	AdminAuthYn
						, if(a.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
			`, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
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
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
			// 구독게시판이 아니면 항상 빈값
			bcnmafiacart.CartBrdTypeSscrp,
			// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
			bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
			Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = a.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
			// 카르텔 게시판 권한 정보 : 조회권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = a.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

	err = crdValid.Scan(&postNPlans).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNPlans)

	// 게시물
	_ = utility.RecastStruct(postNPlans, &reply.PostList)

	// 게시물 첨부파일
	for _, v := range postNPlans {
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
		reply.PostList = make([]bmlmafiamtv.PostListForVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

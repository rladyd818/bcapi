package bizpubmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiamtv "bcapi/com/bizmodels/mafia/mtv"
	bmlpubmafiamtv "bcapi/com/bizmodels/pubmafia/mtv"
	"bcapi/com/bizservice/bizmafiaservice"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"
	"database/sql"
	"gorm.io/gorm"
	"time"
)

// VideoSersInfoListInq : MTV-01-001 동영상 시리즈 정보 목록 조회
// @Summary :
// @Description :
func VideoSersInfoListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiamtv.VideoSersInfoListInqReq) (bmlmafiamtv.VideoSersInfoListInqReply, bool, string, string) {
	var (
		reply      bmlmafiamtv.VideoSersInfoListInqReply
		postNPlans []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles  []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		crdValid, subQ, sersPostQ *gorm.DB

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
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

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
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo,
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
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo,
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
			string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`)

	// 미가입 맴버이면 구독 확인 안함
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
						, 'N'                  														BlkMmbYn
						, ?                                                          				BlockDate
						, a.ctt																					Ctt
						, a.inq_cnt																			InqCnt
						, ''                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, ''							MmbVotStCd
						, ''							MmbVotStNm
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
			`, nil,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		// 회원게시물구독여부
		bcnmafiacart.FlagN,
		// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
		nil, nil,
	)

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
			if !(bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = bizmafiaservice.PostFilesInquiryForOpenCartPost(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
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
		reply.PostList = make([]bmlmafiamtv.PostListForVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

// VideoShrtEpsodListInq : MTV-01-002 동영상 단편 에피소드 목록 조회
// @Summary :
// @Description :
func VideoShrtEpsodListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiamtv.VideoShrtEpsodListInqReq) (bmlmafiamtv.VideoShrtEpsodListInqReply, bool, string, string) {
	var (
		reply      bmlmafiamtv.VideoShrtEpsodListInqReply
		postNPlans []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles  []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		crdValid, subQ *gorm.DB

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
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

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
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo,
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
			string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`)

	// 미가입 맴버이면 구독 확인 안함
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
						, 'N'                  														BlkMmbYn
						, ?                                                          				BlockDate
						, a.title																		Title
						, a.ctt																		Ctt
						, a.inq_cnt																			InqCnt
						, ''                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, ''							MmbVotStCd
						, ''							MmbVotStNm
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
			`, nil,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		// 회원게시물구독여부
		bcnmafiacart.FlagN,
		// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
		nil, nil,
	)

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
			if !(bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = bizmafiaservice.PostFilesInquiryForOpenCartPost(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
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
		reply.PostList = make([]bmlmafiamtv.PostListForVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

// VideoSersInfoEpsodListInq : MTV-01-003 동영상 시리즈 정보 에피소드 목록 조회
// @Summary :
// @Description :
func VideoSersInfoEpsodListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiamtv.VideoSersInfoEpsodListInqReq) (bmlmafiamtv.VideoSersInfoEpsodListInqReply, bool, string, string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		reply bmlmafiamtv.VideoSersInfoEpsodListInqReply

		postNPlans []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles  []bmlmafiacart.PostFileForPostInfoInqV120

		post bmlmafiacart.PostInfoForPostInfoInqV120
		req  bmlmafiacart.PostInfoInqReq

		err         error
		enc, encNew *utility.ErrNCode

		crdValid, subQ *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	{ // 요청정보 체크
		// 기본 페이지정보
		if pRequest.PageNo == 0 || pRequest.Pagerecnum == 0 {
			pRequest.PageNo = 1
			pRequest.Pagerecnum = 10
		}
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

	_ = utility.RecastStruct(pRequest, &req)

	// 조회할 시나리오
	req.BltnNo = pRequest.PrtsPostNo

	// 시리즈 정보 조회
	post, reply.PrtsPostInfo.PostFileList, _, _, _, _, _ = bizmafiaservice.PostInquiry4Pub(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeVideo, req, bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
	//encNew.Logging("InqPostInfo()", postFiles, sympties, coments, postSscrpPlans, vots)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(post, &reply.PrtsPostInfo)
	reply.PrtsPostInfo.Ctt = post.PostCtt
	reply.PrtsPostInfo.Title = post.PostTitle
	reply.PrtsPostInfo.ProfNftCrdImgUrl = post.PostMmbProfNftCrdImgUrl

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
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
							on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo,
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
			string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))

	crdValid = db.
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
							on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
			     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
			       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`)

	// 미가입 맴버이면 구독 확인 안함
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
							, 'N'                  													BlkMmbYn
							, ?                                                          				BlockDate
							, a.title															Title
							, a.ctt																Ctt
							, a.inq_cnt																			InqCnt
							, ''                                                               SymptyIconCd
							, mps_post.cnt                                                                     SymptyCnt
							, a.coment_tot_cnt                                                                ComentCnt
							, a.regdt								                                           Regdt
							, a.vot_yn								                                           VotYn
							, ''							MmbVotStCd
							, ''							MmbVotStNm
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
				`, nil,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		// 회원게시물구독여부
		bcnmafiacart.FlagN,
		// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
		nil, nil,
	)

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
		if bizmafiaservice.IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = bizmafiaservice.PostFilesInquiryForOpenCartPost(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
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
		reply.PostList = make([]bmlmafiamtv.PostListForVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

// VideoSersEpsodShrtListInq : MTV-01-005 동영상 시리즈 에피소드 단편 목록 조회
// @Summary :
// @Description :
func VideoSersEpsodShrtListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiamtv.VideoSersEpsodShrtListInqReq) (bmlmafiamtv.VideoSersEpsodShrtListInqReply, bool, string, string) {
	var (
		reply      bmlmafiamtv.VideoSersEpsodShrtListInqReply
		postNPlans []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles  []bmlmafiacart.PostFileForPostInfoInqV120

		err         error
		enc, encNew *utility.ErrNCode

		crdValid, subQ *gorm.DB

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
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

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
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 부모게시물 번호, 상태 게시중, 시리즈, 레빌1, 작성자 본인
		Joins(`inner join (select * from cart_post where if(? = '' or ? is null, 1=1, bltn_no = ?)
														and post_st_cd = ?
														and if(? = ? or ? = '' or ? is null, 1=1, post_rps_ctgr_cd = ?)
														and if(? = '' or ? is null, 1=1, post_lvl = ?)) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`,
			pRequest.BltnNo, pRequest.BltnNo, pRequest.BltnNo,
			bcnmafiacart.CartPosting,
			pRequest.CtgrCd, bcnmafiacart.PostCatgyMTV, pRequest.CtgrCd, pRequest.CtgrCd, pRequest.CtgrCd,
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
			string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)

	crdValid = db.
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`)

	// 미가입 맴버이면 구독 확인 안함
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
						, 'N'                  										BlkMmbYn
						, ?                                                          				BlockDate
						, a.title														Title
						, a.ctt																	Ctt
						, a.inq_cnt																			InqCnt
						, ''                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, a.post_lvl 												PostLvl
						, a.post_rps_ctgr_cd 										CtgrCd
						, a.srt_seq 												SrtSeq
						, ''							MmbVotStCd
						, ''							MmbVotStNm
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
			`, nil,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		// 회원게시물구독여부
		bcnmafiacart.FlagN,
		// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
		nil, nil,
	)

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
		if bizmafiaservice.IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
			// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
			if !(bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
				bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
				postFiles = bizmafiaservice.PostFilesInquiryForOpenCartPost(db, pMmbInfo, encNew,
					v.CartPostRegId, // 게시물등록아이디
					bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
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
				Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
				// 게시판 종류 공지사항이 아닌 게시판
				Joins(`inner join (select * from cart_brd where brd_no = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
					pRequest.BrdNo,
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
					string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
				Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
					utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
					utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
				Order(`cp.srt_seq asc`)

			crdValid = db.
				Table(`(?) a`, subQ).
				// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
				Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
				// 투표 상태
				Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
				// 게시물의 공감수
				Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`)

			// 미가입 맴버이면 구독 확인 안함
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
						, 'N'                  					BlkMmbYn
						, ?                                                          				BlockDate
						, a.title															Title
						, a.ctt 															Ctt
						, a.inq_cnt																			InqCnt
						, ''                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, a.post_lvl 												PostLvl
						, a.post_rps_ctgr_cd 										CtgrCd
						, a.srt_seq 												SrtSeq
						, ''							MmbVotStCd
						, ''							MmbVotStNm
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
			`, nil,
				// 투표상태 : 종료
				bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
				bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
				// 회원게시물구독여부
				bcnmafiacart.FlagN,
				// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
				nil, nil,
			)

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
				if bizmafiaservice.IsSameString(v.FileApndYn, bcnmafiacart.FlagY) {
					// 게시물 내용이 비공개 안내 멘트(비공개 게시물)이거나, 내용이 없으면(차단회원의 글) 첨부파일 처리하지 않음
					if !(bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.SscrpPostNeedJoinPlan) ||
						bizmafiaservice.IsSameString(v.Ctt, bcnmafiacart.BlkPost)) {
						postFiles = bizmafiaservice.PostFilesInquiryForOpenCartPost(db, pMmbInfo, encNew,
							v.CartPostRegId, // 게시물등록아이디
							bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
							bizmafiaservice.IsTrueString(v.BlkMmbYn), // 차단회원여부
						)
						for k, w := range reply.PostList[j].PostList {
							if reply.PostList[j].PostList[k].PostFileList == nil {
								reply.PostList[j].PostList[k].PostFileList = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
							}
							if bizmafiaservice.IsSameString(v.BltnNo, w.BltnNo) {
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
func VideoPostInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiamtv.VideoPostInfoInqReq) (bmlmafiamtv.VideoPostInfoInqReply, bool, string, string) {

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

	post, postFiles, sympties, coments, _, _, _ = bizmafiaservice.PostInquiry4Pub(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeVideo, req, bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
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

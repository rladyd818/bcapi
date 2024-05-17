package bizpubmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiamtv "bcapi/com/bizmodels/mafia/mtv"
	bmlpubmafiacart "bcapi/com/bizmodels/pubmafia/cart"
	"bcapi/com/bizservice/bizmafiaservice"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"
	"fmt"
	"gorm.io/gorm"
	"strings"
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
		Joins(`left join (select * from cart_brd where brd_st_cd = ? and brd_typ_cd = ? and rlse_yn = 'Y') cb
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
					 , 'N'                  												BlkMmbYn
					 , nci.file_logic_path                                                  ProfNftCrdImgUrl
					 , micp.nick                                                            Nick
					 , ?                                                          			BlockDate
					 , a.ctt                                                                Ctt
					 , a.file_apnd_yn                                                       FileApndYn
					 , ''                                                   				SymptyIconCd
					 , 0                                                         			SymptyCnt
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

// MainVideoSersInfoListInq : CART-03-005 메인 동영상 시리즈 정보 목록 조회
// @Summary :
// @Description :
func MainVideoSersInfoListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.MainVideoSersInfoListInqReq) (bmlmafiacart.MainVideoSersInfoListInqReply, bool, string, string) {
	var (
		reply      bmlmafiacart.MainVideoSersInfoListInqReply
		postNPlans []bmlmafiamtv.PostForVideoSersInfoListInqReply
		postFiles  []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		crdValid, subQ *gorm.DB
		sersPostQ      *gorm.DB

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
		Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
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
		Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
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
						, 'N'                  					BlkMmbYn
						, ?                                                          				BlockDate
						, a.title														Title
						, a.ctt														Ctt
						, a.inq_cnt																			InqCnt
						, ''                                                               SymptyIconCd
						, 0                                                                     SymptyCnt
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
		reply.PostList = make([]bmlmafiacart.PostListForMainVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

// MainVideoShrtEpsodListInq : CART-03-006 메인 동영상 단편 에피소드 목록 조회
// @Summary :
// @Description :
func MainVideoShrtEpsodListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.MainVideoSersInfoListInqReq) (
	bmlmafiacart.MainVideoSersInfoListInqReply, bool, string, string) {
	var (
		reply      bmlmafiacart.MainVideoSersInfoListInqReply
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
		Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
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
						, 'N'                  					BlkMmbYn
						, ?                                                          				BlockDate
						, a.title														Title
						, a.ctt 														Ctt
						, a.inq_cnt																			InqCnt
						, ''                                                               SymptyIconCd
						, 0                                                                     SymptyCnt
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
		reply.PostList = make([]bmlmafiacart.PostListForMainVideoSersInfoListInqReply, 0)
	}

	return reply, true, "", ""
}

// MainVideoEpsodShrtListInq : CART-03-007 메인 동영상 에피소드 단편 목록 조회
// @Summary :
// @Description :
func MainVideoEpsodShrtListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.MainVideoEpsodShrtListInqReq) (
	bmlmafiacart.MainVideoEpsodShrtListInqReply, bool, string, string) {
	var (
		reply      bmlmafiacart.MainVideoEpsodShrtListInqReply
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
		Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			// 동영상
			bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 부모게시물 번호, 상태 게시중, 시리즈, 레빌1, 작성자 본인
		Joins(`inner join (select * from cart_post where post_st_cd = ?
														and if(? = ? or ? = '' or ? is null, 1=1, post_rps_ctgr_cd = ?)
														and if(? = '' or ? is null, 1=1, post_lvl = ?)) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`,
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
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`)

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
						, 'N'                  																BlkMmbYn
						, ?                                      					                    	BlockDate
						, a.title 																			Title
						, a.ctt																				Ctt
						, a.inq_cnt																			InqCnt
						, ''                                                               SymptyIconCd
						, 0                                                                     SymptyCnt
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
		reply.PostList = make([]bmlmafiacart.PrtsPostNPost, 0)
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
				Table(`(select * from cart where cart_st_cd = ?) c`, bcnmafiacart.CartUsing).
				// 게시판 종류 공지사항이 아닌 게시판
				Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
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
				// 게시물의 공감수
				Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
				// 투표 상태
				Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`)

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
						, a.title														Title
						, a.ctt														Ctt
						, a.inq_cnt																			InqCnt
						, ''                                                               SymptyIconCd
						, 0                                                                     SymptyCnt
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
						, ? MmbSscrpEnddt`,
				nil,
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
				reply.PostList[j].PostList = make([]bmlmafiacart.PostListForMainVideoSersInfoListInqReply, 0)
			}
		}
	}

	return reply, true, "", ""
}

// CartInfoInq : CART-04-001	카르텔  정보  조회
// @Summary : 응답에 신규등록 공지사항/게시물 여부와 갯수 추가
// @Description : 가입되지 않은 마피아 회원(시민)도 조회 가능해야 함.
func CartInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.CartInfoInqReq) (bmlmafiacart.CartInfoInqReplyV122, bool, string, string) {
	var (
		reply                  bmlmafiacart.CartInfoInqReplyV122
		cartInfo               bmlmafiacart.CartInfoForCartInfoInqV110
		cartChatRoom           bmlmafiacart.CartChatRoom
		cartInfoPlanNChatRooms []bmlmafiacart.CartInfoForCartInfoNPlanNChatRoomInqV120
		postNPlans             []bmlmafiacart.NtryMmbCartNrstPostV122
		postFiles              []bmlmafiacart.PostFileForPostInfoInqV120
		// cart               dbmlmafiacart.Cart
		err    error
		enc    *utility.ErrNCode
		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능

		crdValid, postQ *gorm.DB
	)

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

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
			string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))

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
						, 'N'                  																BlkMmbYn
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
		reply.PostList = make([]bmlmafiacart.PostForCartInfoInqV122, 0)
	}

	return reply, true, "", ""
}

// BltnAtclListInq : CART-04-002	게시물  목록  조회
// @Summary :
// @Description :
func BltnAtclListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.BltnAtclListInqReq) (bmlmafiacart.BltnAtclListInqReplyV120, bool, string, string) {
	var (
		reply     bmlmafiacart.BltnAtclListInqReplyV120
		postList  []bmlmafiacart.PostNFileForBltnAtclListInqV120
		postFiles []bmlmafiacart.PostFileForPostInfoInqV120
		err       error
		enc       *utility.ErrNCode

		crdValid, subQ *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		Select(`cp.cart_post_reg_id
				   , c.cart_reg_id
				   , cp.cart_brd_reg_id
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
					, ?																					NewBltnYn
					, 'N'                  					BlkMmbYn
					, ?                                                          				BlockDate
					, cp.title														Title 
					, cp.ctt														Ctt 
				   , mi.mmb_reg_id
				   , mi.nick
				   , mi.mmb_no
				   , mpi.file_logic_path
				   , mi.mmb_st_cd
				   , cp.coment_tot_cnt
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
				   , cp.sscrp_post_inq_yn
				   , cp.sscrp_coment_inq_yn
					, ? admn_auth_yn
					, ? MmbPostSscrpYn
					, '' SscrpPlanNo
					, '' SscrpPlanNm
					, 0 SscrpPlanLvl
					, '' SscrpPlanStCd
					, '' MmbSscrpStCd
					, ? MmbSscrpStrdt
					, ? MmbSscrpEnddt`,
			// 신규등록여부 - 카르텔 미가입자이므로 항상 N
			bcnmafiacart.FlagN,
			nil,
			// 관리권한여부
			bcnmafiacart.FlagN,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where (brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ?) and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			// 한줄응원, 일반, 스토리, 구독
			bcnmafiacart.CartBrdTypesSingleLine, bcnmafiacart.CartBrdTypesNormal, bcnmafiacart.CartBrdTypesStory, bcnmafiacart.CartBrdTypesSscrp, bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join mmb_info mi
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
					on mpi.mmb_reg_id = mi.mmb_reg_id`,
			string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               CartPostRegId
					 , a.brd_no                                                                         BrdNo
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.bltn_no                                                                        BltnNo
					 , a.NewBltnYn                                                                		NewBltnYn
					 , a.file_logic_path                                                                ProfNftCrdImgUrl
					 , a.BlkMmbYn
					 , a.Title
					 , a.Ctt
					 , a.mmb_no                                                                  PostMmbNo
					 , a.mmb_st_cd                                                               PostMmbStCd
					 , a.nick                                                                    PostMmbNick
					 , ''                                                               SymptyIconCd
					 , 0                                                                     SymptyCnt
					 , a.coment_tot_cnt                                                                 ComentCnt
					 , a.regdt                                                                          Regdt
					 , a.vot_yn                                                                         VotYn
					 , ''                 				MmbVotStCd
					 , ''                         		MmbVotStNm
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)		VotStCd
					 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm
					 , a.file_apnd_yn                                                                   FileApndYn
					, a.sscrp_post_inq_yn BdyRlseYn
					, a.sscrp_coment_inq_yn ComentRlseYn
						, a.admn_auth_yn																	AdminAuthYn
					, a.MmbPostSscrpYn
					, a.SscrpPlanNo
					, a.SscrpPlanNm
					, a.SscrpPlanLvl
					, a.SscrpPlanStCd
					, a.MmbSscrpStCd
					, a.MmbSscrpStrdt
					, a.MmbSscrpEnddt`,
			// 투표상태코드
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
			// 투표상태코드명
			bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm,
		).
		Table(`(?) a`, subQ).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
						on pv.cart_post_reg_id = a.cart_post_reg_id`).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
		       		on mps_post.cart_post_reg_id = a.cart_post_reg_id`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
		     			on pv.vot_st_cd = ccivsc.com_cd`).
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
		reply.PostList = make([]bmlmafiacart.PostForBltnAtclListInqV120, 0)
	}

	return reply, true, "", ""
}

// CartMenuInq : CART-04-003	카르텔  메뉴  조회
// @Summary :
// @Description : 회원 맞춤형 메뉴 조회. 응답에 게시판 공개여부가 추가됨. 숏플 게시판 제거함
func CartMenuInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.CartMenuInqReq) (bmlmafiacart.CartMenuInqReplyV120, bool, string, string) {
	var (
		reply    bmlmafiacart.CartMenuInqReplyV120
		brdInfos []bmlmafiacart.BrdInfoForCartMenuInqV120
		// brdNAuths     []bmlmafiacart.BrdNAuthForCartMenuInqV120
		err error
		enc *utility.ErrNCode
	)

	// 카르텔의 게시판 목록
	err = db.Select(`cb.brd_no 				BrdNo
						, cb.srt_seq 				BrdSrtSeq
						, cb.brd_typ_cd 			BrdTypCd
						, com_cd_info.com_cd_nm 	BrdTypNm
						, cb.brd_st_cd 				BrdStCd
						, cb.brd_nm 				BrdNm
						, cb.rlse_yn 				BrdRlseYn
						, 'N' 	BrdBkmkYn
						, '' 	CartMmbGrdRegId
						, '' 		CartMmbGrdNo
						, '' 		CartMmbGrdNm
						, 'N'					RegYn
						, 'Y'		 			InqYn
						, 'N'		 			ChgYn
						, 'N'	 				DelYn
						, 'N'	 				MvgYn
						, 'N'	 		AdmnAuthYn
						`).
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`,
			pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`inner join (select * from cart_brd where brd_st_cd = ? and brd_typ_cd != ? and rlse_yn = 'Y') cb
					on cb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeShortPle). // 카르텔 번호
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cb.brd_typ_cd`).
		Order(`cb.srt_seq`).
		Scan(&brdInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&brds)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&brdInfos)", brdInfos)

	_ = utility.RecastStruct(brdInfos, &reply.BrdList)

	for i, v := range brdInfos {
		_ = utility.RecastStruct(v, &reply.BrdList[i].BrdAuth)
	}

	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForCartMenuInqV120, 0)
	}

	return reply, true, "", ""
}

// BrdTypCbyCartMenuInq : CART-04-005 게시판 유형별 카르텔 메뉴 조회
// @Summary :
// @Description : 회원 맞춤형 메뉴 조회. 응답에 게시판 공개여부가 추가됨
func BrdTypCbyCartMenuInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.BrdTypCbyCartMenuInqReq) (bmlmafiacart.CartMenuInqReplyV120, bool, string, string) {
	var (
		cart dbmlmafiacart.Cart

		reply    bmlmafiacart.CartMenuInqReplyV120
		brdInfos []bmlmafiacart.BrdInfoForCartMenuInqV120
		// brdNAuths     []bmlmafiacart.BrdNAuthForCartMenuInqV120

		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		brdQStrs       []string // 게시판 쿼리
	)

	cart.CartNo = pRequest.CartNo
	crdValid = db.Find(&cart, cart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdTypCbyCartMenuInq --> Find(&cart, cart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdTypCbyCartMenuInq --> Find(&cart, cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 게시판 유형별 union 서브 쿼리 생성
	if len(pRequest.BrdTypCdList) > 0 {
		for _, v := range pRequest.BrdTypCdList {
			if v.InqLim == 0 {
				v.InqLim = 1
			}
			if len(v.SrtTrcn) == 0 || !(bizmafiaservice.IsSameString(strings.ToLower(v.SrtTrcn), "desc") || bizmafiaservice.IsSameString(strings.ToLower(v.SrtTrcn), "asc")) {
				v.SrtTrcn = "desc"
			}
			brdQStrs = append(brdQStrs, fmt.Sprintf("(select * from cart_brd where cart_reg_id = '%s' and brd_st_cd = '%s' and brd_typ_cd = '%s' order by srt_seq %s limit %d)",
				cart.CartRegId, bcnmafiacart.CartBrdUsing, v.BrdTypCd, v.SrtTrcn, v.InqLim))
		}
		subQ = db.Raw(strings.Join(brdQStrs, " union "))
	} else {
		// 게시판 유형 코드 목록이 없으면 모두 조회
		subQ = db.Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) a`, cart.CartRegId, bcnmafiacart.CartBrdUsing)
	}

	// 카르텔의 게시판 목록
	err = db.Select(`cb.brd_no 				BrdNo
						, cb.srt_seq 				BrdSrtSeq
						, cb.brd_typ_cd 			BrdTypCd
						, com_cd_info.com_cd_nm 	BrdTypNm
						, cb.brd_st_cd 				BrdStCd
						, cb.brd_nm 				BrdNm
						, cb.rlse_yn 				BrdRlseYn
						, 'N' 	BrdBkmkYn
						, '' 	CartMmbGrdRegId
						, '' 		CartMmbGrdNo
						, '' 		CartMmbGrdNm
						, 'N'					RegYn
						, 'Y'		 			InqYn
						, 'N'		 			ChgYn
						, 'N'	 				DelYn
						, 'N'	 				MvgYn
						, 'N'	 		AdmnAuthYn
						`).
		Table(`(?) cb`, subQ).
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing). // 카르텔 번호
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cb.brd_typ_cd`).
		Scan(&brdInfos).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq --> Scan(&brds)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMenuInq --> Scan(&brdInfos)", brdInfos)

	_ = utility.RecastStruct(brdInfos, &reply.BrdList)

	for i, v := range brdInfos {
		_ = utility.RecastStruct(v, &reply.BrdList[i].BrdAuth)
	}

	if len(reply.BrdList) < 1 || reply.BrdList == nil {
		reply.BrdList = make([]bmlmafiacart.BrdNAuthForCartMenuInqV120, 0)
	}

	return reply, true, "", ""
}

// CartMmbGrdListInq : CART-09-006	카르텔 회원 등급 목록 조회 요청
// @Summary : MAF_076
// @Description : 개별카르텔에서의 알림(댓글, 공지) 확인
func CartMmbGrdListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.CartMmbGrdListReq) (bool, string, string, bmlmafiacart.CartMmbGrdListReply) {

	var (
		resp bmlmafiacart.CartMmbGrdListReply
	)

	d1 := db.Select(`
				cart_mmb_dv_cd,
				cart_mmb_grd_no,
				cart_mmb_grd_nm,
				use_yn,
				base_auth_yn,
				nft_hold_qnt,
				scor
			`)
	d1 = d1.Table(`cart_mmb_grd`)
	d1 = d1.Where(`cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?) AND use_yn = 'Y' ORDER BY cart_mmb_dv_cd ASC, auth_seq DESC, nft_hold_qnt DESC, scor DESC`, pRequest.CartNo)
	if err := d1.Scan(&resp.CartMmbGrdList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdListInq-->CartMmbGrdList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205024, err.Error())
		return false, bcnmafiacommon.E001205024, bcnmafiacommon.E001205024Msg, bmlmafiacart.CartMmbGrdListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartMmbGrdList == nil {
		resp.CartMmbGrdList = make([]bmlmafiacart.CartMmbGrdList, 0)
	}

	return true, "", "", resp
}

// BrdAuthPlcyInq : CART-10-005	게시판  권한  정책  조회
// @Summary :
// @Description :
func BrdAuthPlcyInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.BrdAuthPlcyInqReq) (bmlmafiacart.BrdAuthPlcyInqReplyV110, bool, string, string) {
	var (
		reply    bmlmafiacart.BrdAuthPlcyInqReplyV110
		brdAuths []bmlmafiacart.BrdAuthForBrdAuthPlcyInqV110

		cart            dbmlmafiacart.Cart
		cartBrdAuthInfo dbmlmafiacart.CartBrdAuthInfo

		err      error
		enc      *utility.ErrNCode
		crdValid *gorm.DB
	)

	cart.CartNo = pRequest.CartNo
	crdValid = db.Find(&cart, cart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdAuthPlcyInq --> Find(&cart, cart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdAuthPlcyInq --> Find(&cart, cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	crdValid = db.Select(`cmg.cart_mmb_dv_cd CartMmbDvCd
						, cmg.cart_mmb_grd_no CartMmbGrdNo
						, cmg.cart_mmb_grd_nm 	CartMmbGrdNm
						, cmg.base_auth_yn 		BaseAuthYn
						, if(cmg.auth_seq = 3, (select max(auth_seq) + 1 from cart_mmb_grd where cart_reg_id = ?), cmg.auth_seq) auth_seq
						, cbai.reg 				RegYn
						, cbai.inq 				InqYn
						, cbai.chg 				ChgYn
						, cbai.del 				DelYn
						, cbai.mvg 				MvgYn
						, cbai.admn_auth_yn 	AdmnAuthYn
						`, cart.CartRegId).
		Table(`(select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg`, cart.CartRegId, bcnmafiacart.FlagY).
		Joins(`left join (select * from cart_brd where cart_reg_id = ? and brd_no = ?) cb
						on cb.cart_reg_id = cmg.cart_reg_id`, cart.CartRegId, pRequest.BrdNo).
		Joins(`inner join cart_brd_auth_info cbai
						on cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id
							and cbai.cart_brd_reg_id = cb.cart_brd_reg_id`).
		// 등급 순번 정렬 - 등급 3은 최하위 등급으로 강제 설정
		Order(`auth_seq asc`)

	// 강제설정으로 인하여 3번이 빠진 1, 2, 4, 5.... 로 반환되는 것을 3이 포함된 순차번호로 반환하기 위해 번호를 다시 부여
	crdValid = db.Select(`a.CartMmbDvCd
							, a.CartMmbGrdNo
							, a.CartMmbGrdNm
							, a.BaseAuthYn
							, row_number() over (order by a.auth_seq) 	RowNum
							, a.RegYn
							, a.InqYn
							, a.ChgYn
							, a.DelYn
							, a.MvgYn
							, a.AdmnAuthYn
							`).
		Table(`(?) a`, crdValid)
	err = crdValid.Find(&brdAuths).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdAuthPlcyInq --> Scan(&brdAuths)", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdAuthPlcyInq --> Scan(&brdAuths) cartBrdAuthInfo", cartBrdAuthInfo)

	reply.BrdAuths = brdAuths

	if len(reply.BrdAuths) < 1 || reply.BrdAuths == nil {
		reply.BrdAuths = make([]bmlmafiacart.BrdAuthForBrdAuthPlcyInqV110, 0)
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

// BrdInfoInq : CART-17-007 게시판 정보 조회
// @Summary : 해당 맴버의 등급의 권한정보만을 반환. 권한정보는 배열이 아닌 해당 등급의 단건만 반환
// @Description : 비회원 조회 가능
func BrdInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.BrdInfoInqReq) (bmlmafiacart.BrdInfoInqReplyV110, bool, string, string) {
	var (
		reply   bmlmafiacart.BrdInfoInqReplyV110
		brdInfo bmlmafiacart.BrdForBrdInfoInq

		cart                     dbmlmafiacart.Cart
		cardBrd                  dbmlmafiacart.CartBrd
		cartBaseBrdAuthSettpInfo dbmlmafiacart.CartBaseBrdAuthSettpInfo

		crdValid *gorm.DB
		enc      *utility.ErrNCode
		err      error
		rlseYn   = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
	)

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

	cart.CartNo = pRequest.CartNo
	crdValid = db.Find(&cart, cart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdPostListInq --> Find(&cart, cart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdPostListInq --> Find(&cart, cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 게시물이 조회되지 않은 경우 게시판 공개여부 확인 확인
	cardBrd.CartRegId = cart.CartRegId
	cardBrd.BrdNo = pRequest.BrdNo
	crdValid = db.Find(&cardBrd, &cardBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Find(&cardBrd)", bcnmafiacommon.E001201013, bcnmafiacommon.E001201013Caus, bcnmafiacommon.E001201013Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 공개되지 않은 게시판이라면 오류메시지 반환
	if strings.Compare(cardBrd.RlseYn, bcnmafiacart.FlagN) == 0 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostInfoInq --> Compare(cardBrd.RlseYn, bcnmafiacart.FlagN)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	crdValid = db.Select(`cb.brd_typ_cd 	BrdTypCd
						, ccityp.com_cd_nm 	BrdTypNm
						, cb.brd_nm 		BrdNm
						, cb.brd_st_cd 		BrdStCd
						, ccist.com_cd_nm 	BrdStNm
						, cb.rlse_yn 		RlseYn
						`).
		Table(`(select * from cart_brd where cart_brd_reg_id = ? and rlse_yn like ?) cb`,
			cardBrd.CartBrdRegId, utility.GetLikeSearchSrchw(rlseYn, "")).
		Joins(`left join com_cd_info ccityp
					on ccityp.com_cd = cb.brd_typ_cd`).
		Joins(`left join com_cd_info ccist
					on ccist.com_cd = cb.brd_st_cd`).
		Find(&brdInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdInfoInq --> Find(&brdInfo) cartNBrdNEntyV110.CartBrdRegId", cardBrd.CartBrdRegId)
		enc = enc.NewTxSuccess(pMmbInfo, "BrdInfoInq --> Find(&brdInfo)", bcnmafiacommon.E001201001, bcnmafiacommon.E001201001Caus, bcnmafiacommon.E001201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdInfoInq --> Find(&brdInfo)", bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	reply.BrdTypCd = brdInfo.BrdTypCd
	reply.BrdTypNm = brdInfo.BrdTypNm
	reply.BrdNm = brdInfo.BrdNm
	reply.BrdStCd = brdInfo.BrdStCd
	reply.BrdStNm = brdInfo.BrdStNm
	reply.RlseYn = brdInfo.RlseYn

	// 카르텔 미가입자이면 공개일 때 시민권한 반환하고, 비공개일 때는 접근 불가
	if strings.Compare(reply.RlseYn, bcnmafiacart.FlagY) == 0 {
		// 일반 회원등급의 기본권한정보를 조회
		err = db.Select(`CartMmbGrdNo
							, RegYn
							, InqYn
							, ChgYn
							, DelYn
							, MvgYn
							, AdmnAuthYn
							`).
			Model(&cartBaseBrdAuthSettpInfo).
			Where(`brd_typ_cd = ? and cart_mmb_dv_cd = ?`, brdInfo.BrdTypCd, bcnmafiacart.CartMmbDvCommon).Error
		// Table(`(select * from cart_base_brd_auth_settp_info where brd_typ_cd = ? and cart_mmb_dv_cd = ?) cbbasi`,
		//	brdInfo.BrdTypCd, bcnmafiacart.CartMmbDvCommon).Error
	} else {
		// 모두 권한 없음으로 설정
		reply.BrdAuth.CartMmbGrdNo = ""
		reply.BrdAuth.RegYn = bcnmafiacart.FlagN
		reply.BrdAuth.InqYn = bcnmafiacart.FlagN
		reply.BrdAuth.ChgYn = bcnmafiacart.FlagN
		reply.BrdAuth.DelYn = bcnmafiacart.FlagN
		reply.BrdAuth.MvgYn = bcnmafiacart.FlagN
		reply.BrdAuth.AdmnAuthYn = bcnmafiacart.FlagN

		enc = enc.NewTxSuccess(pMmbInfo, "CartMenuInq -> RlseYn=N", bcnmafiacommon.E001201153, bcnmafiacommon.E001201153Caus, bcnmafiacommon.E001201153Msg, nil)
		// TODO 에러로 처리하고 싶은데 프론트의 확인이 필요함.
		// return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// BrdPostListInq : CART-17-008 게시판 게시물 목록 조회
// @Summary :
// @Description :
func BrdPostListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.BrdPostListInqReq) (bmlmafiacart.BrdPostListInqReplyV120, bool, string, string) {
	var (
		reply      bmlmafiacart.BrdPostListInqReplyV120
		postNPlans []bmlmafiacart.NtryMmbCartNrstPostV120
		postFiles  []bmlmafiacart.PostFileForPostInfoInqV120

		err error
		enc *utility.ErrNCode

		cart dbmlmafiacart.Cart

		crdValid, subQ *gorm.DB

		rlseYn = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

	cart.CartNo = pRequest.CartNo
	crdValid = db.Find(&cart, cart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdPostListInq --> Find(&cart, cart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdPostListInq --> Find(&cart, cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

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
					, cp.file_apnd_yn
					, cp.sscrp_post_inq_yn
					, cp.sscrp_coment_inq_yn
					, cp.coment_tot_cnt
					, cp.regdt
					, cp.vot_yn
					`).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cart.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 공지사항이 아닌 게시판
		Joins(`inner join (select * from cart_brd where brd_no = ? and cart_reg_id = ? and (brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ? or brd_typ_cd = ?) and brd_st_cd = ? and rlse_yn like ?) cb
						on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo, cart.CartRegId,
			// 한줄응원, 일반, 스토리, 구독, 숏플
			bcnmafiacart.CartBrdTypesSingleLine, bcnmafiacart.CartBrdTypesNormal, bcnmafiacart.CartBrdTypesStory, bcnmafiacart.CartBrdTypesSscrp, bcnmafiacart.CartBrdTypesShortPle, bcnmafiacart.CartBrdTypesVideo,
			bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
						on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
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
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
						on mpv.cart_reg_id = a.cart_reg_id
						and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cart.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
		     			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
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
						, 'N'  										        	        					BlkMmbYn
						, ?                                         		                 				BlockDate
						, a.title																			Title
						, a.ctt																				Ctt
						, ''				                                                               SymptyIconCd
						, mps_post.cnt                                                                     SymptyCnt
						, a.coment_tot_cnt                                                                ComentCnt
						, a.regdt								                                           Regdt
						, a.vot_yn								                                           VotYn
						, ''																				MmbVotStCd
						, ''																				MmbVotStNm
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
		reply.PostList = make([]bmlmafiacart.PostForCartInfoInqV120, 0)
	}

	return reply, true, "", ""
}

// CartNotiMttrListInq : CART-19-001	공지사항  목록  조회
// @Summary :
// @Description :
func CartNotiMttrListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.CartNotiMttrListInqReq) (bmlmafiacart.CartNotiMttrListInqReplyV120, bool, string, string) {
	var (
		reply       bmlmafiacart.CartNotiMttrListInqReplyV120
		postFiles   []bmlmafiacart.PostFileForPostInfoInqV120
		postsNFiles []bmlmafiacart.PostNFileForCartNotiMttrListInqV120

		cart dbmlmafiacart.Cart

		err            error
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		selectQ        string
		rlseYn         = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr         = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

	cart.CartNo = pRequest.CartNo
	crdValid = db.Find(&cart, cart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdPostListInq --> Find(&cart, cart)", bcnmafiacommon.E001201031, bcnmafiacommon.E001201031Caus, bcnmafiacommon.E001201031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdPostListInq --> Find(&cart, cart)", bcnmafiacommon.E001201032, bcnmafiacommon.E001201032Caus, bcnmafiacommon.E001201032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 공지사항 목록 조회
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		// 카르텔 상태 운영중
		Table(`(select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cart.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_reg_id = c.cart_reg_id`,
			cart.CartRegId, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 게시물 상태 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id`, bcnmafiacart.CartPosting).
		// 게시물의 게시자
		Joins(`inner join (select * from mmb_info) mi
					on mi.mmb_reg_id = cp.mmb_reg_id`)

	// 회원이 아닌 경우 권한 정보가 없음
	subQ = subQ.
		Select(`c.cart_reg_id
					   , cp.cart_post_reg_id
					   , cb.brd_no
					   , cb.brd_typ_cd
					   , cp.bltn_no
					   , mi.mmb_no
					   , cp.title
					   , cp.ctt
					   , cp.file_apnd_yn
					   , cp.coment_tot_cnt
					   , cp.regdt
					   , cp.vot_yn`)

	subQ = subQ.Where(`cp.title like ? escape ? or cp.ctt like ? escape ? or mi.nick like ? escape ?`,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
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
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, cart.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`)

	// 회원이 아닌 경우 권한 정보가 없음
	selectQ = `a.cart_post_reg_id                                                    			CartPostRegId
				 , a.brd_no                                                                         BrdNo
				 , a.brd_typ_cd                                                                     BrdTypCd
				 , a.bltn_no                                                                        BltnNo
				 , a.mmb_no                                                                         PostMmbNo
				 , a.title                                                                          PostTitle
				 , a.ctt                                                                            PostCtt
				 , a.file_apnd_yn                                                                   FileApndYn
				 , a.coment_tot_cnt                                                                 ComentCnt
				 , a.regdt                                                                          Regdt
				 , a.vot_yn                                                                         VotYn
				 , ''                  																MmbVotStCd
				 , ''												                         		MmbVotStNm
				 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, pv.vot_st_cd)		VotStCd
				 , if(date_format(pv.vot_enddt, ?) < date_format(now(), ?), ?, ccivsc.com_cd_nm)	VotStNm`

	crdValid = crdValid.Select(selectQ,
		// 투표상태 : 종료
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEnded,
		bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.VotEndedNm)

	err = crdValid.Scan(&postsNFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartNotiMttrInfoInq --> Scan(&postsNFiles)", bcnmafiacommon.E001201094, bcnmafiacommon.E001201094Caus, bcnmafiacommon.E001201094Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrListInq --> Scan(&postsNFiles)", postsNFiles)

	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postsNFiles {
		if bizmafiaservice.IsTrueString(v.FileApndYn) {
			postFiles = bizmafiaservice.PostFilesInquiryForOpenCartPost(db, pMmbInfo, encNew,
				v.CartPostRegId, // 게시물등록아이디
				bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile], // 이미지 해상도 코드
				false, // 차단회원여부
			)

			if len(postFiles) < 1 || postFiles == nil {
				postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
			}
		}
		reply.PostList = append(reply.PostList, bmlmafiacart.PostForCartNotiMttrListInqV120{
			BrdNo:     v.BrdNo,
			BrdTypCd:  v.BrdTypCd,
			BltnNo:    v.BltnNo,
			PostMmbNo: v.PostMmbNo,
			PostTitle: v.PostTitle,
			PostCtt:   v.PostCtt,
			ComentCnt: v.ComentCnt,
			Regdt:     v.Regdt,
			PostListVotInfo: bmlmafiacart.PostListVotInfo{
				VotYn:      v.VotYn,
				MmbVotStCd: v.MmbVotStCd,
				MmbVotStNm: v.MmbVotStNm,
				VotStCd:    v.VotStCd,
				VotStNm:    v.VotStNm,
			},
			PostFileList: postFiles,
			BrdAuth: bmlmafiacart.BrdAuthForCartNotiMttrListInqV110{
				CartMmbGrdNo: v.CartMmbGrdNo,
				CartMmbGrdNm: v.CartMmbGrdNm,
				RegYn:        v.RegYn,
				InqYn:        v.InqYn,
				ChgYn:        v.ChgYn,
				DelYn:        v.DelYn,
				MvgYn:        v.MvgYn,
				AdmnAuthYn:   v.AdmnAuthYn,
			},
		})
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForCartNotiMttrListInqV120, 0)
	}

	return reply, true, "", ""
}

// OnlneCherListInq : CART-20-001	한줄응원  목록  조회
// @Summary :
// @Description :
func OnlneCherListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacart.OnlneCherListInqReq) (bmlmafiacart.OnlneCherListInqReplyV110, bool, string, string) {
	var (
		reply    bmlmafiacart.OnlneCherListInqReplyV110
		posts    []bmlmafiacart.PostForOnlneCherListInq
		err      error
		enc      *utility.ErrNCode
		crdValid *gorm.DB
		rlseYn   = "" // 기본값은 빈값(가입회원)으로 모든 게시물이 조회됨. Y이면 게시판이 공개인 게시물만 조회됨 - 회원이 아닌 경우 공개게시판만 조회 가능
		escStr   = bcnmafiacart.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 카르텔 가입회원이 아닌 경우 공개인 게시판의 게시물만 조회할 수 있음 - Y이면 게시판이 공개인 게시물만 조회됨
	rlseYn = bcnmafiacart.FlagY

	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `Regdt desc`)).
		Select(`cb.brd_no 			BrdNo
					, cb.brd_typ_cd 		BrdTypCd
					, cp.bltn_no 			BltnNo
					, mi.mmb_no 			PostMmbNo
					, mi.mmb_st_cd 			PostMmbStCd
					, mi.nick 				PostMmbNick
					, '' 					BlkMmbYn
					, cp.ctt				PostCtt
					, cp.coment_tot_cnt 	ComentCnt
					, nci.file_logic_path 	PostMmbProfNftCrdImgUrl
					, ''				 	SymptyIconCd
					, mps_post.cnt			SymptyCnt
					, cp.regdt				Regdt
					`).
		// 게시물 상태 : 게시중
		Table(`(select * from cart_post where post_st_cd = ?) cp`, bcnmafiacart.CartPosting).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cp.cart_post_reg_id`).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_typ_cd = ? and brd_st_cd = ? and rlse_yn like ?) cb
              		on cb.cart_brd_reg_id = cp.cart_brd_reg_id`,
			bcnmafiacart.CartBrdTypeSingleLine, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(rlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
              		on cart.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시물의 게시자
		Joins(`inner join (select * from mmb_info) mi 
					on mi.mmb_reg_id = cp.mmb_reg_id`).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci
					on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(bizmafiaservice.ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList]))

	crdValid = crdValid.Where(`cp.ctt like ? escape ? or mi.nick like ? escape ?`,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
		utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	err = crdValid.Scan(&posts).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "OnlneCherInfoInq --> Scan(&posts)", bcnmafiacommon.E001201102, bcnmafiacommon.E001201102Caus, bcnmafiacommon.E001201102Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "OnlneCherListInq --> Scan(&posts)", posts)

	reply.PostList = posts

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForOnlneCherListInq, 0)
	}

	return reply, true, "", ""
}

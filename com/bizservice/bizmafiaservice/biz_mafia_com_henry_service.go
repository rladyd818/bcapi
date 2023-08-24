package bizmafiaservice

import (
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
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
		reply      bmlmafiacommon.MmbNtryCartPostListInqReply
		postNFiles []bmlmafiacommon.PostNFilesForMmbNtryCartPostListInqReq
		cartNEnty  bmlmafiacart.CartNEnty
		err        error
		enc        *utility.ErrNCode
	)

	// 카르텔 맴버 여부 확인
	cartNEnty, enc = getCartNEntry(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> getCartNEntry()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> getCartNEntry()", cartNEnty)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc, pf.reg_seq desc`)).
		Select(`cb.brd_typ_cd 						BrdTypCd
					, c.cart_no
					, cb.brd_no 								BrdNo
					, cp.bltn_no 								BltnNo
					, nci.img_logic_path 						ProfNftCrdImgUrl
					, mi.mmb_no 								MmbNo
					, mi.nick 									Nick
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 		BlkMmbYn
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cp.ctt, '') 	Ctt
					, mps.sympty_icon_cd 						SymptyIconCd
					, mps_post.cnt								SymptyCnt
					, cp.coment_tot_cnt 						ComentCnt
					, cp.regdt 									Regdt
					, cp.file_apnd_yn 							FileApndYn
					, pf.apnd_file_dv_cd 						ApndFileDvCd
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), pf.file_logic_path, '') 	FileUrl
					, count(pf.cart_post_reg_id) over (partition by pf.cart_post_reg_id) 		FileTotal
					, row_number() over (partition by cp.cart_post_reg_id order by cp.regdt) 	FileSeq
					`).
		// 회원의 상태는 상관없음
		Table(`(select * from mmb_info where mmb_no = ?) mi`, pRequest.InqMmbNo).
		// 회원의 카르텔가입상태는 상관없음
		Joins(`inner join (select * from mmb_ntry_cart where cart_reg_id = ?) mnc
					on mnc.cart_reg_id = ?
					and mnc.mmb_reg_id = mi.mmb_reg_id`, cartNEnty.CartRegId, cartNEnty.CartRegId).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEnty.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) cb
					on cb.cart_reg_id = c.cart_reg_id`, cartNEnty.CartRegId, bcnmafiacart.CartBrdUsing).
		// 게시물 상태 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id
						and cp.mmb_reg_id = mi.mmb_reg_id`, bcnmafiacart.CartPosting).
		// 게시물에 대한 나의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cp.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cp.cart_post_reg_id`).
		// 게시자에 대하여 내가 차단 했는지 여부
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 이미지 사이즈
		Joins(`left join (select * from nft_crd_img where img_resol_cd = ?) nci on nci.nft_crd_reg_id = mi.prof_nft_crd_reg_id`, bcnmafiacart.ImgSize1).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth where inq = ?) cba
					on cba.cart_brd_reg_id = cb.cart_brd_reg_id and cba.cart_mmb_grd_cd = mnc.cart_mmb_grd_cd`, bcnmafiacart.FlagY).
		// 해당 게시물의 첨부파일
		Joins(`left join post_file pf on pf.cart_post_reg_id = cp.cart_post_reg_id`).
		Scan(&postNFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)
	for _, v := range postNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			// 파일 순번이 1 일때만 게시물을 추가
			reply.PostList = append(reply.PostList, bmlmafiacommon.PostListForMmbNtryCartPostListInqReq{
				BrdTypCd:         v.BrdTypCd,
				BrdNo:            v.BrdNo,
				BltnNo:           v.BltnNo,
				MmbNo:            v.MmbNo,
				Nick:             v.Nick,
				BlkMmbYn:         v.BlkMmbYn,
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				Ctt:              v.Ctt,
				FileApndYn:       v.FileApndYn,
				SymptyIconCd:     v.SymptyIconCd,
				SymptyCnt:        v.SymptyCnt,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}

		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacommon.PostFileListForMmbNtryCartPostListInqReq{
					ApndFileDvCd: v.ApndFileDvCd,
					FileUrl:      v.FileUrl,
				})
				fileNum--
			}
			// 첨부파일이 모두 등록되면 게시물 번호를 증가
			if fileNum == 0 {
				postNum++
			}
		} else {
			// 첨부파일이 존재하지 않을 경우 첨부파일 목록을 비우고 게시물 번호 증가
			reply.PostList[postNum].PostFileList = make([]bmlmafiacommon.PostFileListForMmbNtryCartPostListInqReq, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacommon.PostListForMmbNtryCartPostListInqReq, 0)
	}

	return reply, true, "", ""
}

// MmbNtryCartPostListInqV110 : COM-02-007	회원 가입 카르텔 게시물 목록 조회
// @Summary :
// @Description : 회원이 등록한 모든 게시물을 확인할 수 있는 API
func MmbNtryCartPostListInqV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiacommon.MmbNtryCartPostListInqReq) (bmlmafiacommon.MmbNtryCartPostListInqReplyV110, bool, string, string) {
	var (
		reply         bmlmafiacommon.MmbNtryCartPostListInqReplyV110
		postNFiles    []bmlmafiacommon.PostNFilesForMmbNtryCartPostListInqReq
		cartNEntyV110 bmlmafiacart.CartNEntyV110
		err           error
		enc           *utility.ErrNCode
	)

	// 카르텔 맴버 여부 확인
	cartNEntyV110, enc = getCartNEntryV110(db, pMmbInfo, pRequest.CartNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> getCartNEntry()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartUnfySrch --> getCartNEntry()", cartNEntyV110)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	err = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc, pf.reg_seq asc`)).
		Select(`cb.brd_typ_cd 						BrdTypCd
					, c.cart_no
					, cb.brd_no 								BrdNo
					, cp.bltn_no 								BltnNo
					, nci.file_logic_path 						ProfNftCrdImgUrl
					, mi.mmb_no 								MmbNo
					, mi.nick 									Nick
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 		BlkMmbYn
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cp.ctt, '') 	Ctt
					, mps.sympty_icon_cd 						SymptyIconCd
					, mps_post.cnt								SymptyCnt
					, cp.coment_tot_cnt 						ComentCnt
					, cp.regdt 									Regdt
					, cp.file_apnd_yn 							FileApndYn
					, pf.apnd_file_dv_cd 						ApndFileDvCd
					, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), pf.file_logic_path, '') 	FileUrl
					, count(pf.cart_post_reg_id) over (partition by pf.cart_post_reg_id) 		FileTotal
					, row_number() over (partition by cp.cart_post_reg_id order by cp.regdt) 	FileSeq
					`).
		// 회원의 상태는 상관없음
		Table(`(select * from mmb_info where mmb_no = ?) mi`, pRequest.InqMmbNo).
		// 회원의 카르텔가입상태는 상관없음
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_reg_id = ?) mnci
					on mnci.cart_reg_id = ?
					and mnci.mmb_reg_id = mi.mmb_reg_id`, cartNEntyV110.CartRegId, cartNEntyV110.CartRegId).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_reg_id = ? and cart_no = ? and cart_st_cd = ?) c`, cartNEntyV110.CartRegId, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시판 종류 : 공지사항이 아닌 게시판, 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and brd_st_cd = ?) cb
					on cb.cart_reg_id = c.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.CartBrdUsing).
		// 게시물 상태 : 게시중
		Joins(`inner join (select * from cart_post where post_st_cd = ?) cp
					on cp.cart_brd_reg_id = cb.cart_brd_reg_id
						and cp.mmb_reg_id = mi.mmb_reg_id`, bcnmafiacart.CartPosting).
		// 게시물에 대한 나의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
					on mps.cart_post_reg_id = cp.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 공감수
		Joins(`left join (select distinct count(*) over (partition by cart_post_reg_id) cnt, cart_post_reg_id from mmb_post_sympty) mps_post
            		on mps_post.cart_post_reg_id = cp.cart_post_reg_id`).
		// 게시자에 대하여 내가 차단 했는지 여부
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mi.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 이미지 사이즈
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) nci on nci.mmb_reg_id = mi.mmb_reg_id`,
			string(ImgSizeMap[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and use_yn = ?) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id
					and cmg.cart_reg_id = mnci.cart_reg_id`, cartNEntyV110.CartRegId, bcnmafiacart.FlagY).
		Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		// 해당 게시물의 첨부파일
		Joins(`left join post_file pf on pf.cart_post_reg_id = cp.cart_post_reg_id`).
		Scan(&postNFiles).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "CartInfoInq --> Scan(&postNFiles)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartInfoInq --> Scan(&postNFiles)", postNFiles)

	// 각 게시물당 첨부파일의 개수만큼 조회되었기 때문에 조회된 목록의 전체 개수는 곧 첨부파일의 개수임
	var (
		postNum int    = 0  // 게시물의 번호
		fileNum int         // 각 게시물의 첨부파일 번호 - 게시물 append 시 총개수로 초기화되며, 첨부파일이 append 될 때마다 감소하여 0이 되면 게시물의 번호가 증가됨.
		bltnNo  string = "" // 게시물이 변경되는 기준이 되는 게시물 번호
	)
	for _, v := range postNFiles {
		if strings.Compare(bltnNo, v.BltnNo) != 0 {
			// 파일 순번이 1 일때만 게시물을 추가
			reply.PostList = append(reply.PostList, bmlmafiacommon.PostListForMmbNtryCartPostListInqReq{
				BrdTypCd:         v.BrdTypCd,
				BrdNo:            v.BrdNo,
				BltnNo:           v.BltnNo,
				MmbNo:            v.MmbNo,
				Nick:             v.Nick,
				BlkMmbYn:         v.BlkMmbYn,
				ProfNftCrdImgUrl: v.ProfNftCrdImgUrl,
				Ctt:              v.Ctt,
				FileApndYn:       v.FileApndYn,
				SymptyIconCd:     v.SymptyIconCd,
				SymptyCnt:        v.SymptyCnt,
				ComentCnt:        v.ComentCnt,
				Regdt:            v.Regdt,
			})
			bltnNo = v.BltnNo
			fileNum = v.FileTotal
		}

		// 첨부파일여부가 Y이고, 첨부파일 수가 0보다 클 경우 첨부파일이 존재
		if strings.Compare(v.FileApndYn, bcnmafiacart.FlagY) == 0 && v.FileTotal > 0 {
			if strings.Compare(bltnNo, v.BltnNo) == 0 {
				reply.PostList[postNum].PostFileList = append(reply.PostList[postNum].PostFileList, bmlmafiacommon.PostFileListForMmbNtryCartPostListInqReq{
					ApndFileDvCd: v.ApndFileDvCd,
					FileUrl:      v.FileUrl,
				})
				fileNum--
			}
			// 첨부파일이 모두 등록되면 게시물 번호를 증가
			if fileNum == 0 {
				postNum++
			}
		} else {
			// 첨부파일이 존재하지 않을 경우 첨부파일 목록을 비우고 게시물 번호 증가
			reply.PostList[postNum].PostFileList = make([]bmlmafiacommon.PostFileListForMmbNtryCartPostListInqReq, 0)
			postNum++
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacommon.PostListForMmbNtryCartPostListInqReq, 0)
	}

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
		postNPlan           bmlmafiacart.NtryCartNrstPostV120
		postNPlans          []bmlmafiacart.NtryCartNrstPostV120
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
	inqMmbInfo.MmbStCd = bcnmafiamem.StepAllCompl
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
	if !getJoinedYNCart(inqMmbCartNEntyV110.CartNtryStCd) {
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
	if !getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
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
                        and msp.sscrp_plan_lvl >= psp.sscrp_plan_lvl`, pspQ)

	// 공지사항 이외의 게시물 목록 조회. 게시판 상태 : 사용중, 게시물 상태 : 게시중, 공지사항 외의 게시물
	subQ = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `cp.regdt desc`)).
		Select(`cp.cart_post_reg_id
				   , c.cart_reg_id
				   , cp.cart_brd_reg_id
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
				   , cp.ctt
				   , cp.coment_tot_cnt
				   , cp.mmb_reg_id
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
           			, '' admn_auth_yn
				   , cp.sscrp_post_inq_yn
				   , cp.sscrp_coment_inq_yn
					, '' MmbPostSscrpYn
					, '' SscrpPlanNo
					, '' SscrpPlanNm
					, 0 SscrpPlanLvl
					, '' SscrpPlanStCd
					, '' MmbSscrpStCd
					, ? MmbSscrpStrdt
					, ? MmbSscrpEnddt`,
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
		// 게시물에 대한 나의 구독
		Joins(`left join (?) pp
					on pp.cart_reg_id = c.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ)
	if getJoinedYNCart(cartNEntyV110.CartNtryStCd) {
		// 대상자의 카르텔 가입상태 참여중
		subQ = subQ.
			Select(`cp.cart_post_reg_id
				   , c.cart_reg_id
				   , cp.cart_brd_reg_id
				   , cb.brd_no
				   , cb.brd_typ_cd
				   , cp.bltn_no
				   , cp.ctt
				   , cp.coment_tot_cnt
				   , cp.mmb_reg_id
				   , cp.regdt
				   , cp.vot_yn
				   , cp.file_apnd_yn
           			, cbai.admn_auth_yn
				   , cp.sscrp_post_inq_yn
				   , cp.sscrp_coment_inq_yn
					, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
					, pp.sscrp_plan_no                           SscrpPlanNo
					, pp.sscrp_plan_nm                           SscrpPlanNm
					, pp.sscrp_plan_lvl                          SscrpPlanLvl
					, pp.sscrp_plan_st_cd                        SscrpPlanStCd
					, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
					, pp.strdt                                   MmbSscrpStrdt
					, pp.enddt                                   MmbSscrpEnddt`,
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
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
	}

	crdValid = db.
		Select(`a.cart_post_reg_id                                                               PostRegId
					 , a.brd_no                                                                         BrdNo
					 , a.brd_typ_cd                                                                     BrdTypCd
					 , a.bltn_no                                                                        BltnNo
					 , mmb_info.mmb_no                                                                  PostMmbNo
					 , mmb_info.mmb_st_cd                                                               PostMmbStCd
					 , mmb_info.nick                                                                    PostMmbNick
					 , mmb_blk.blk_mmb_reg_id
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?)                         	BlkMmbYn
					 , if(a.sscrp_post_inq_yn = ?,
							if(a.MmbPostSscrpYn = ? and a.admn_auth_yn = ?,
								if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), a.ctt, ''),
								?),
							if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')),
								a.ctt,
								'')
							)														        Ctt
					 , mmb_info.mmb_no                                                                  PostMmbNo
					 , mmb_info.mmb_st_cd                                                               PostMmbStCd
					 , mmb_info.nick                                                                    PostMmbNick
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
					, a.MmbPostSscrpYn MmbPostSscrpYn
					, a.SscrpPlanNo SscrpPlanNo
					, a.SscrpPlanNm SscrpPlanNm
					, a.SscrpPlanLvl SscrpPlanLvl
					, a.SscrpPlanStCd SscrpPlanStCd
					, a.MmbSscrpStCd MmbSscrpStCd
					, a.MmbSscrpStrdt MmbSscrpStrdt
					, a.MmbSscrpEnddt MmbSscrpEnddt`,
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 구독 게시물 공개 여부가 노이면 플랜 가입여부에 따라 공개 또는 비공개.
			bcnmafiacart.FlagN,
			// 구독 플랜 가입자이면
			bcnmafiacart.FlagY,
			// 관리자 권한을 가지고 있다면 (개설자 또는 운영자에 해당)
			bcnmafiacart.FlagY,
			// 비공개 게시물의 멘트
			bcnmafiacart.SscrpPostNeedJoinPlan,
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
		// 게시물의 게시자 : 탈퇴하였더라도 조회되어야 함.
		Joins(`inner join (select * from mmb_info) mmb_info
						on mmb_info.mmb_reg_id = a.mmb_reg_id`).
		// 게시물에 대한 요청자의 공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mps
						on mps.cart_post_reg_id = a.cart_post_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 게시자가 요청자의 차단된 사용자인지 조회
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
		    			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Order(`a.regdt desc`)
	err = crdValid.Scan(&postList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BltnAtclListInq --> Scan(&postList)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BltnAtclListInq --> Scan(&postList)", postList)

	// 게시물
	_ = utility.RecastStruct(postList, &reply.PostList)
	// 조회된 정보가 달라 수동 컨버팅
	for _, pl := range postList {
		postNPlan.CartPostRegId = pl.PostRegId
		postNPlan.BrdNo = pl.BrdNo
		postNPlan.BltnNo = pl.BltnNo
		postNPlans = append(postNPlans, postNPlan)
	}

	// 게시물 첨부파일
	encNew := utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
	for _, v := range postNPlans {
		postFiles = PostFilesInquiry(db, pMmbInfo, encNew, bmlmafiacart.PostInfoInqReq{
			MmbNo:  pRequest.MmbNo,
			CartNo: pRequest.CartNo,
			BrdNo:  v.BrdNo,
			BltnNo: v.BltnNo,
		}, v.CartPostRegId, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostListFile])
		for i, w := range reply.PostList {
			if IsSame(v.BltnNo, w.BltnNo) {
				reply.PostList[i].PostFileList = postFiles
			}
		}
	}

	if len(reply.PostList) < 1 || reply.PostList == nil {
		reply.PostList = make([]bmlmafiacart.PostForBltnAtclListInqV120, 0)
	}

	return reply, true, "", ""
}

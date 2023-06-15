package bizmafiaservice

import (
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
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacommon.MmbNtryCartPostListInqReq
// @Return bmlmafiacommon.MmbNtryCartPostListInqReply, bool, string, string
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
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacommon.MmbNtryCartPostListInqReq
// @Return bmlmafiacommon.MmbNtryCartPostListInqReply, bool, string, string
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

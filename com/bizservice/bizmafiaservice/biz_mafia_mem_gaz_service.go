package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// function name :
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
//func memfunctionname(db *gorm.DB) (bool, string, string) {
//
//	return true, "", ""
//}

// MpagMainInfoInqReq : 마이페이지 메인 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MpagMainInfoInq(db *gorm.DB, pMpagMainReq bmlmafiamem.MpagMainInfoReq) (bool, string, string, bmlmafiamem.MpagMainInfoReply) {

	var mpagMainInfoReply bmlmafiamem.MpagMainInfoReply
	//var AppCount int64
	//db.Table("app_ver_info avi").Where("avi.mble_os_cd = 'AP00100001' AND avi.app_ver_st_cd = 'AP00200002 AND avi.app_ver > '?'", pMpagMainReq.AppVer).Count(&AppCount)

	//if AppCount == 0 {
	subQuery1 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
	subQuery2 := db.Select("CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN 'Y' ELSE 'N' END AS set_fg, CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd, case WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url").Table("(?) as cc", subQuery1)
	subQuery2 = subQuery2.Joins("LEFT OUTER JOIN mmb_cncrn_sphr mcs ON cc.com_cd = mcs.cncrn_sphr_cd")
	subQuery3 := db.Select("max(avi.app_ver)").Table("app_ver_info avi").Where("avi.mble_os_cd = 'AP00100001' and app_ver_st_cd = 'AP00200002'")
	dbMpagMainInfo := db.Select("distinct nci.img_logic_path, mi.nick, mi.st_msg, img_url, (?)", subQuery3)
	dbMpagMainInfo = dbMpagMainInfo.Table("(?) as cc2", subQuery2)
	dbMpagMainInfo = dbMpagMainInfo.Joins("LEFT OUTER JOIN mmb_cncrn_sphr mcs2 ON mcs2.cncrn_sphr_cd = cc2.cncrn_sphr_cd")
	dbMpagMainInfo = dbMpagMainInfo.Joins("LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = mcs2.mmb_reg_id")
	dbMpagMainInfo = dbMpagMainInfo.Joins("LEFT OUTER JOIN nft_crd nc ON mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id")
	dbMpagMainInfo = dbMpagMainInfo.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	dbMpagMainInfo = dbMpagMainInfo.Where("mi.mmb_no = ?", pMpagMainReq.MmbNo)

	if err := dbMpagMainInfo.Find(&mpagMainInfoReply).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "mpagMainInfoInq --> select", err.Error())
		return false, "CM00000001", bcncommon.E000100001Msg, mpagMainInfoReply
		//}
	}

	//subQuery1 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
	//subQuery2 := db.Select("CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN 'Y' ELSE 'N' END AS set_fg, CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd, case WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url").Table("(?) as cc", subQuery1)
	//subQuery2 = subQuery2.Joins("LEFT OUTER JOIN mmb_cncrn_sphr mcs ON cc.com_cd = mcs.cncrn_sphr_cd")
	//dbMpagMainInfo := db.Select("nci.img_logic_path, mi.nick, mi.st_msg, cc2.cncrn_sphr_cd, set_fg, img_url, mi.prof_nft_crd_reg_id")
	//dbMpagMainInfo = dbMpagMainInfo.Table("(?) as cc2", subQuery2)
	//dbMpagMainInfo = dbMpagMainInfo.Joins("LEFT OUTER JOIN mmb_cncrn_sphr mcs2 ON mcs2.cncrn_sphr_cd = cc2.cncrn_sphr_cd")
	//dbMpagMainInfo = dbMpagMainInfo.Joins("LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = mcs2.mmb_reg_id")
	//dbMpagMainInfo = dbMpagMainInfo.Joins("LEFT OUTER JOIN nft_crd nc ON mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id")
	//dbMpagMainInfo = dbMpagMainInfo.Joins("LEFT OUTER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	//dbMpagMainInfo = dbMpagMainInfo.Where("mi.mmb_no = ?", pMpagMainReq.MmbNo)
	//
	//if err := dbMpagMainInfo.Find(&mpagMainInfoReply).Error; err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "mpagMainInfoInq --> select", err.Error())
	//	return false, "CM00000001", bcncommon.E000100001Msg, mpagMainInfoReply
	//}

	return true, "", "", mpagMainInfoReply
}

// MmbInfoInq : 회원 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbInfoInq(db *gorm.DB, pMmbInfoInq bmlmafiamem.MmbInfoReq) (bool, string, string, bmlmafiamem.MmbInfoReply) {

	var mmbInfoReply bmlmafiamem.MmbInfoReply

	// 회원 프로필이미지, 닉네임, 상태메시지 정보
	mmbInfo := db.Select(`
	nci.img_logic_path,
	mi.nick, 
	mi.st_msg
	`)
	mmbInfo = mmbInfo.Table("mmb_info mi")
	mmbInfo = mmbInfo.Joins("LEFT JOIN nft_crd_img nci on mi.prof_nft_crd_reg_id = nci.nft_crd_reg_id")
	mmbInfo = mmbInfo.Where("mi.mmb_no = ?", pMmbInfoInq.MmbNo)
	rows, errMmbInfo := mmbInfo.Rows()
	if errMmbInfo != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errMmbInfo.Error())
		return false, "", "", bmlmafiamem.MmbInfoReply{}
	}

	for rows.Next() {
		err := rows.Scan(&mmbInfoReply.ProfNftCrdImgUrl, &mmbInfoReply.Nick, &mmbInfoReply.StMsg)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
			return false, "", "", bmlmafiamem.MmbInfoReply{}
		}
	}
	//if err := mmbInfo.Find(&mmbInfoReply).Error; err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "mmbInfoInq --> Scan", err.Error())
	//	return false, "CM00000001", bcncommon.E000100001Msg, bizmafiamem.MmbInfoReply{}
	//}

	// 관심분야 목록
	var cncrnSphrList bmlmafiamem.CncrnSphrList

	CncrnSphr := db.Select(`
	mcs.cncrn_sphr_cd
	`)
	CncrnSphr = CncrnSphr.Table("mmb_info mi")
	CncrnSphr = CncrnSphr.Joins("LEFT JOIN mmb_cncrn_sphr mcs on mi.mmb_reg_id = mcs.mmb_reg_id")
	CncrnSphr = CncrnSphr.Where("mi.mmb_no = ?", pMmbInfoInq.MmbNo)
	rows, errCncrnSphrInfo := CncrnSphr.Rows()
	if errCncrnSphrInfo != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errCncrnSphrInfo.Error())
		return false, "", "", bmlmafiamem.MmbInfoReply{}
	}

	for rows.Next() {
		err := rows.Scan(&cncrnSphrList.CncrnSphrCd)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
			return false, "", "", bmlmafiamem.MmbInfoReply{}
		}
		mmbInfoReply.CncrnSphrList = append(mmbInfoReply.CncrnSphrList, cncrnSphrList)
	}

	if mmbInfoReply.CncrnSphrList == nil {
		mmbInfoReply.CncrnSphrList = make([]bmlmafiamem.CncrnSphrList, 0)
	}

	return true, "", "", mmbInfoReply
}

// NftCrdListInq : NFT카드 목록 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NftCrdListInq(db *gorm.DB, pNftCrdListReq *bmlmafiamem.NftCrdListReq) (bool, string, string, bmlmafiamem.NftCrdListReply) {

	var nftCrdListReply bmlmafiamem.NftCrdListReply

	offset := (pNftCrdListReq.PageNo - 1) * pNftCrdListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pNftCrdListReq.PageNo, PageSize: pNftCrdListReq.Pagerecnum, Sort: "nc.nft_crd_grd_cd ASC"}
	db.Select("nc.nft_crd_no").Table("nft_crd nc").Joins("INNER JOIN mmb_info mi ON nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id").Where("mmb_no = ? AND nc.nft_crd_st_cd = 'NF00300004' AND nc.nft_crd_dv_cd = 'NF00100001'", pNftCrdListReq.MmbNo).Count(&pageInfo.TotalRows) // 회원보유의 nft카드 카운팅

	dbNftCrdList := db.Scopes(utility.Paginate(&pageInfo))
	dbNftCrdList = dbNftCrdList.Select("nc.nft_crd_no, nci.img_logic_path").Table("nft_crd nc")
	dbNftCrdList = dbNftCrdList.Joins("INNER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	dbNftCrdList = dbNftCrdList.Joins("INNER JOIN mmb_info mi ON nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
	dbNftCrdList = dbNftCrdList.Where("mi.mmb_no = ? AND nc.nft_crd_st_cd = 'NF00300004' AND nc.nft_crd_dv_cd = 'NF00100001'", pNftCrdListReq.MmbNo)
	dbNftCrdList = dbNftCrdList.Scan(&nftCrdListReply.NftCrdList)

	if dbNftCrdList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->ReadyForReturn", dbNftCrdList.Error.Error())
		return false, "", "", bmlmafiamem.NftCrdListReply{}
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiamem.NftCrdListReply{}
	}

	nftCrdListReply.PageInfo.BefPage = pageInfo.PrevPage
	nftCrdListReply.PageInfo.NextPage = pageInfo.NextPage
	nftCrdListReply.PageInfo.Page = pageInfo.Page
	nftCrdListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
	nftCrdListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return true, "", "", nftCrdListReply
}

// ProfInfoSave : 프로필정보저장
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ProfInfoSave(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// FrndListInq : 친구목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FrndListInq(db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pFrndListReq *bmlmafiamem.FrndListReq) (bool, string, string, bmlmafiamem.FrndListReply) {

	var frndListReply bmlmafiamem.FrndListReply

	// 회원 정보 조회
	resultFlag, errCd, errMsg, mmbInfo := GetMmbInfo(db, pWebAppTokenInfo.TokenMmbRegID, pFrndListReq.MmbNo)
	utility.PrintLog(bcncommon.SystemLogDebug, "errCd=", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "errMsg=", errMsg)

	// 회원 정보가 있으면 친구 검색
	if resultFlag && len(mmbInfo.MmbRegId) > 0 {
		offset := (pFrndListReq.PageNo - 1) * pFrndListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pFrndListReq.PageNo, PageSize: pFrndListReq.Pagerecnum, Sort: "mf.mmb_frnd_reg_id ASC"}
		db.Select("mf.mmb_frnd_reg_id").Table("mmb_frnd mf").Joins("INNER JOIN mmb_info mi ON mf.mmb_reg_id = mi.mmb_reg_id").Where("mmb_no = ?", pFrndListReq.MmbNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbFrndList := db.Scopes(utility.Paginate(&pageInfo))
		dbFrndList = dbFrndList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg, mf.notc_yn")
		dbFrndList = dbFrndList.Table("(?) as cc1", subQuery)
		dbFrndList = dbFrndList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbFrndList = dbFrndList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbFrndList = dbFrndList.Joins("LEFT OUTER JOIN mmb_frnd mf ON mf.mmb_frnd_reg_id = cc1.mmb_reg_id AND mf.mmb_reg_id = ?", pWebAppTokenInfo.TokenMmbRegID)
		dbFrndList = dbFrndList.Joins("INNER JOIN mmb_info mi2 ON mi2.mmb_reg_id = mf.mmb_reg_id AND mi2.mmb_no = ? AND mi2.mmb_st_cd = 'MB00500005'", pFrndListReq.MmbNo)
		dbFrndList = dbFrndList.Scan(&frndListReply.FrndList)
		if dbFrndList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "Frndlistinquiry-->ReadyForReturn", dbFrndList.Error.Error())
			return false, "", "", bmlmafiamem.FrndListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "Frndlistinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiamem.FrndListReply{}
		}

		frndListReply.PageInfo.BefPage = pageInfo.PrevPage
		frndListReply.PageInfo.NextPage = pageInfo.NextPage
		frndListReply.PageInfo.Page = pageInfo.Page
		frndListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		frndListReply.PageInfo.TotRecCnt = pageInfo.TotalRows
	}
	return true, "", "", frndListReply
}

// NotiMttrNotcSettp : 공지사항알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiMttrNotcSettp(db *gorm.DB, pNotiMttrNotcReq *bmlmafiamem.NotiMttrNotcReq) (bool, string, string) {

	dbNotiSett := db.Table("mmb_info mi").Where("mi.mmb_no = ?", pNotiMttrNotcReq.MmbNo).Update("mi.sys_noti_notc_yn", pNotiMttrNotcReq.NotiNotcYn)

	// 에러
	if dbNotiSett.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NotiMttrNotcSettp-->Update", dbNotiSett.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// StkPtclNotcSettp : 스테이킹내역알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func StkPtclNotcSettp(db *gorm.DB, pStkPtclNotcReq *bmlmafiamem.StkPtclNotcReq) (bool, string, string) {

	dbStkSett := db.Table("mmb_info mi").Where("mi.mmb_no = ?", pStkPtclNotcReq.MmbNo).Update("mi.stk_notc_yn", pStkPtclNotcReq.StkNotcYn)

	// 에러
	if dbStkSett.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "StkPtclNotcSettp-->Update", dbStkSett.Error.Error())
		return false, "", ""
	}
	return true, "", ""
}

// NotiNotcCartListInq : 공지글알림카르텔목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiNotcCartListInq(db *gorm.DB, pNotiNotcCartListReq *bmlmafiamem.NotiNotcCartListReq) (bool, string, string, bmlmafiamem.NotiNotcCartListReply) {

	var notiNotcCartListReply bmlmafiamem.NotiNotcCartListReply

	dbNotiNotcCartList := db.Select(`
	c.cart_no, c.cart_nm, mnc.noti_notc_yn	
	`)
	dbNotiNotcCartList = dbNotiNotcCartList.Table(`mmb_ntry_cart mnc`)
	dbNotiNotcCartList = dbNotiNotcCartList.Joins(`LEFT OUTER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id`)
	dbNotiNotcCartList = dbNotiNotcCartList.Joins(`LEFT OUTER JOIN mmb_info mi ON mnc.mmb_reg_id = mi.mmb_reg_id`)
	dbNotiNotcCartList = dbNotiNotcCartList.Where(`mi.mmb_no = ? and mnc.cart_ntry_st_cd = 'CA00300004'`, pNotiNotcCartListReq.MmbNo)
	dbNotiNotcCartList = dbNotiNotcCartList.Scan(&notiNotcCartListReply.CartList)
	if dbNotiNotcCartList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NotiNotcCartList-->ReadyForReturn", dbNotiNotcCartList.Error.Error())
		return false, "", "", bmlmafiamem.NotiNotcCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if notiNotcCartListReply.CartList == nil {
		notiNotcCartListReply.CartList = make([]bmlmafiamem.CartList, 0)
	}

	return true, "", "", notiNotcCartListReply
}

// NotiAtclNotcSettp : 공지글알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiAtclNotcSettp(db *gorm.DB, pNotiNtcCartListInqReq *bmlmafiamem.NotiAtclNotcReq) (bool, string, string) {

	dbNotiAtclNotc := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id
		LEFT OUTER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id
		SET mnc.noti_notc_yn = ?
		WHERE mi.mmb_no = ? AND c.cart_no = ?
		`, pNotiNtcCartListInqReq.NotiNotcYn, pNotiNtcCartListInqReq.MmbNo, pNotiNtcCartListInqReq.CartNo)

	if dbNotiAtclNotc.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NotiAtclNotcSettp-->Exec", dbNotiAtclNotc.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// ComentNotcSettp : 댓글알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ComentNotcSettp(db *gorm.DB, pComentNotcReq *bmlmafiamem.ComentNotcReq) (bool, string, string) {

	dbComentNotc := db.Table("mmb_info mi").Where("mi.mmb_no = ?", pComentNotcReq.MmbNo).Update("mi.all_coment_notc_yn", pComentNotcReq.AllComentNotcYn)

	// 에러
	if dbComentNotc.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ComentNotcSettp-->Exec", dbComentNotc.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// ActInfoRlseSettp : 활동정보공개설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ActInfoRlseSettp(db *gorm.DB, pActInfoRlseReq *bmlmafiamem.ActInfoRlseReq) (bool, string, string) {

	dbActInfoRlse := db.Table("mmb_info mi").Where("mi.mmb_no = ?", pActInfoRlseReq.MmbNo).Update("mi.act_info_rlse_yn", pActInfoRlseReq.ActInfoRlseYn)

	// 에러
	if dbActInfoRlse.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ActInfoRlseSettp-->Update", dbActInfoRlse.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// BlkMmbListInq : 차단회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func BlkMmbListInq(db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pBlkMmbListReq *bmlmafiamem.BlkMmbListReq) (bool, string, string, bmlmafiamem.BlkMmbListReply) {

	var blkMmbListReply bmlmafiamem.BlkMmbListReply

	offset := (pBlkMmbListReq.PageNo - 1) * pBlkMmbListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pBlkMmbListReq.PageNo, PageSize: pBlkMmbListReq.Pagerecnum, Sort: "mb.blk_mmb_reg_id ASC"}
	db.Select("mb.blk_mmb_reg_id").Table("mmb_blk mb").Joins("INNER JOIN mmb_info mi ON mb.mmb_reg_id = mi.mmb_reg_id").Where("mmb_no = ?", pBlkMmbListReq.MmbNo).Count(&pageInfo.TotalRows)

	subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
	dbNblkMmbList := db.Scopes(utility.Paginate(&pageInfo))
	dbNblkMmbList = dbNblkMmbList.Select("cc1.mmb_no, cc1.nick, cc1.st_msg, nci.img_logic_path")
	dbNblkMmbList = dbNblkMmbList.Table("(?) as cc1", subQuery)
	dbNblkMmbList = dbNblkMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
	dbNblkMmbList = dbNblkMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
	dbNblkMmbList = dbNblkMmbList.Joins("LEFT OUTER JOIN mmb_blk mb ON mb.blk_mmb_reg_id = cc1.mmb_reg_id AND mb.mmb_reg_id = ?", pWebAppTokenInfo.TokenMmbRegID) //AND 이후는 토큰에서 따올거임)
	dbNblkMmbList = dbNblkMmbList.Joins("INNER JOIN mmb_info mi2 ON mi2.mmb_reg_id = mb.mmb_reg_id AND mi2.mmb_no = ? AND mi2.mmb_st_cd = 'MB00500005'", pBlkMmbListReq.MmbNo)
	dbNblkMmbList = dbNblkMmbList.Scan(&blkMmbListReply.BlkMmbList)
	if dbNblkMmbList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "BlkMmbList-->ReadyForReturn", dbNblkMmbList.Error.Error())
		return false, "", "", bmlmafiamem.BlkMmbListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if blkMmbListReply.BlkMmbList == nil {
		blkMmbListReply.BlkMmbList = make([]bmlmafiamem.BlkMmbList, 0)
	}

	blkMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
	blkMmbListReply.PageInfo.NextPage = pageInfo.NextPage
	blkMmbListReply.PageInfo.Page = pageInfo.Page
	blkMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
	blkMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return true, "", "", blkMmbListReply
}

// BlkMmbSettp : 차단회원설정
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func BlkMmbSettp(db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pNotiNotcCartListReq *bmlmafiamem.BlkMmbSettpReq) (bool, string, string) {

	subQuery1 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pNotiNotcCartListReq.MmbNo)
	subQuery2 := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pNotiNotcCartListReq.BlkMmbNo)
	dbBlkMmb := db.Where("mmb_reg_id = (?) AND blk_mmb_reg_id = (?)", subQuery1, subQuery2).Delete(mem.MmbBlk{})

	//에러
	if dbBlkMmb.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "BlkMmbSettp-->Update", dbBlkMmb.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// NotiMttrListInq : 공지사항목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiMttrListInq(db *gorm.DB, pNotiMttrListReq *bmlmafiamem.NotiMttrListReq) (bool, string, string, bmlmafiamem.NotiMttrListReply) {

	var notiMttrListReply bmlmafiamem.NotiMttrListReply

	offset := (pNotiMttrListReq.PageNo - 1) * pNotiMttrListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pNotiMttrListReq.PageNo, PageSize: pNotiMttrListReq.Pagerecnum, Sort: "noti_no ASC"}
	db.Table("noti_mttr nm").Count(&pageInfo.TotalRows)

	dbNotiMttrList := db.Scopes(utility.Paginate(&pageInfo))
	dbNotiMttrList = dbNotiMttrList.Select("nm.noti_no, nm.noti_ctt, regdt").Table("noti_mttr nm").Order("nm.noti_no asc")
	dbNotiMttrList = dbNotiMttrList.Scan(&notiMttrListReply.NotiMttrList)
	if dbNotiMttrList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbNotiMttrList-->ReadyForReturn", dbNotiMttrList.Error.Error())
		return false, "", "", bmlmafiamem.NotiMttrListReply{}
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbNotiMttrList-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiamem.NotiMttrListReply{}
	}

	notiMttrListReply.PageInfo.BefPage = pageInfo.PrevPage
	notiMttrListReply.PageInfo.NextPage = pageInfo.NextPage
	notiMttrListReply.PageInfo.Page = pageInfo.Page
	notiMttrListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
	notiMttrListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

	return true, "", "", notiMttrListReply
}

// NotiMttrInfoInq : 공지사항정보조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiMttrInfoInq(db *gorm.DB, pNotiMttrInfoReq *bmlmafiamem.NotiMttrInfoReq) (bool, string, string, bmlmafiamem.NotiMttrInfoReply) {

	var notiMttrInfoReply bmlmafiamem.NotiMttrInfoReply

	dbNotiMttrInfo := db.Select("nm.noti_ctt").Table("noti_mttr nm").Where("nm.noti_no = ?", pNotiMttrInfoReq.NotiNo)
	dbNotiMttrInfo = dbNotiMttrInfo.Scan(&notiMttrInfoReply.NotiCtt)

	if dbNotiMttrInfo.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbNotiMttrInfo-->ReadyForReturn", dbNotiMttrInfo.Error.Error())
		return false, "", "", bmlmafiamem.NotiMttrInfoReply{}
	}
	return true, "", "", notiMttrInfoReply
}

// CtgrListInq : 카테고리목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CtgrListInq(db *gorm.DB) (bool, string, string, bmlmafiamem.CtgrListReply) {

	var ctgrListReply bmlmafiamem.CtgrListReply

	dbCtgrList := db.Select("fi.faq_no, fi.title").Table("faq_info fi").Where("fi.faq_dv_cd = 'CR00100001'").Order("fi.srt_seq asc")
	dbCtgrList = dbCtgrList.Scan(&ctgrListReply.FaqCtgrList)

	if dbCtgrList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbCtgrList-->ReadyForReturn", dbCtgrList.Error.Error())
		return false, "", "", bmlmafiamem.CtgrListReply{}
	}

	return true, "", "", ctgrListReply
}

// FaqCtgrListInq : 카테고리별FAQ목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FaqCtgrListInq(db *gorm.DB, pFaqCtgrListReq *bmlmafiamem.FaqCtgrListReq) (bool, string, string, bmlmafiamem.FaqCtgrListReply) {

	var faqCtgrListReply bmlmafiamem.FaqCtgrListReply

	dbFaqCtgrList := db.Select("fi.faq_no, fi.title").Table("faq_info fi")
	dbFaqCtgrList = dbFaqCtgrList.Where("fi.prts_faq_reg_id = (SELECT faq_reg_id FROM faq_info WHERE faq_no = ?) AND fi.faq_dv_cd = 'CR00100002'", pFaqCtgrListReq.FaqNo).Order("fi.srt_seq asc")
	dbFaqCtgrList = dbFaqCtgrList.Scan(&faqCtgrListReply.FaqList)

	if dbFaqCtgrList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbFaqCtgrList-->ReadyForReturn", dbFaqCtgrList.Error.Error())
		return false, "", "", bmlmafiamem.FaqCtgrListReply{}
	}

	return true, "", "", faqCtgrListReply
}

// FaqCtgrInfoInq : 카테고리별FAQ정보조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FaqCtgrInfoInq(db *gorm.DB, pFaqCtgrInfoIReq *bmlmafiamem.FaqCtgrInfoReq) (bool, string, string, bmlmafiamem.FaqCtgrInfoReply) {

	var faqCtgrInfoReply bmlmafiamem.FaqCtgrInfoReply

	dbFaqCtgrInfo := db.Select("fi.ctt").Table("faq_info fi").Where("faq_no = ?", pFaqCtgrInfoIReq.FaqNo)
	dbFaqCtgrInfo = dbFaqCtgrInfo.Scan(&faqCtgrInfoReply.FaqCtt)

	if dbFaqCtgrInfo.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbFaqCtgrInfo-->ReadyForReturn", dbFaqCtgrInfo.Error.Error())
		return false, "", "", bmlmafiamem.FaqCtgrInfoReply{}
	}

	return true, "", "", faqCtgrInfoReply
}

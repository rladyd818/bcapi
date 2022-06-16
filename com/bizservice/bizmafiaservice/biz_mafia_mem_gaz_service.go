package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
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

	d1 := db.Select(`
	nci.img_logic_path,
	mi.nick,
	mi.st_msg,
	mcs.cncrn_sphr_cd
	`)
	d1 = d1.Table("mmb_info mi")
	d1 = d1.Joins("LEFT JOIN mmb_cncrn_sphr mcs on mi.mmb_reg_id = mcs.mmb_reg_id")
	d1 = d1.Joins("LEFT JOIN nft_crd nc on mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id")
	d1 = d1.Joins("LEFT JOIN nft_crd_img nci on nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	d1 = d1.Where("mi.mmb_no = ?", pMpagMainReq.MmbNo)

	if err := d1.Find(&mpagMainInfoReply).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "mpagMainInfoInq --> first", err.Error())
		return false, "CM00000001", bcncommon.E000100001Msg, mpagMainInfoReply
	}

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

// NftCrdListInfoInqReq : NFT카드 목록 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NftCrdListInfoInq(db *gorm.DB) (bool, string, string) {

	return true, "", ""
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

	var ret bmlmafiamem.FrndListReply

	offset := (pFrndListReq.PageNo - 1) * pFrndListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pFrndListReq.PageNo, PageSize: pFrndListReq.Pagerecnum, Sort: "mmb_reg_id ASC"}
	db.Select("mf.mmb_frnd_reg_id").Table("mmb_frnd mf").Joins("INNER JOIN mmb_info mi ON mf.mmb_reg_id = mi.mmb_reg_id").Where("mmb_no = ?", pFrndListReq.MmbNo).Count(&pageInfo.TotalRows)

	subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
	dbFrndList := db.Scopes(utility.Paginate(&pageInfo))
	dbFrndList = db.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg, mf.notc_yn")
	dbFrndList = dbFrndList.Table("(?) as cc1", subQuery)
	dbFrndList = dbFrndList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
	dbFrndList = dbFrndList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
	dbFrndList = dbFrndList.Joins("LEFT OUTER JOIN mmb_frnd mf ON mf.mmb_frnd_reg_id = cc1.mmb_reg_id AND mf.mmb_reg_id = '001'")
	dbFrndList = dbFrndList.Joins("LEFT OUTER JOIN mmb_info mi2 ON mi2.mmb_reg_id = mf.mmb_reg_id AND mi2.mmb_no = ? AND mi2.mmb_st_cd = 'MB00500005'", pFrndListReq.MmbNo)
	dbFrndList = dbFrndList.Scan(&ret.FrndList)
	if dbFrndList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Frndlistinquiry-->ReadyForReturn", dbFrndList.Error.Error())
		return false, "", "", bmlmafiamem.FrndListReply{}
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Frndlistinquiry-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiamem.FrndListReply{}
	}

	ret.PageInfo.PageInfoDtls.BefPage = pageInfo.PrevPage
	ret.PageInfo.PageInfoDtls.NextPage = pageInfo.NextPage
	ret.PageInfo.PageInfoDtls.Page = pageInfo.Page
	ret.PageInfo.PageInfoDtls.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.PageInfoDtls.TotRecCnt = pageInfo.TotalRows

	return true, "", "", ret
}

// NotiMttrNotcSettp : 공지사항알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiMttrNotcSettp(db *gorm.DB, pNotiMttrNotcReq *bmlmafiamem.NotiMttrNotcReq) (bool, string, string) {

	dbNotiSett := db.Exec(`
		UPDATE mmb_info mi
		SET mi.sys_noti_notc_yn = ?
		WHERE mi.mmb_no = ?
		`, pNotiMttrNotcReq.NotiNotcYn, pNotiMttrNotcReq.MmbNo)

	// 에러
	if dbNotiSett.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NotiMttrNotcSettp-->Exec", dbNotiSett.Error.Error())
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

	dbStkSett := db.Exec(`
		UPDATE mmb_info mi
		SET mi.stk_notc_yn = ?
		WHERE mi.mmb_no = ?
		`, pStkPtclNotcReq.StkNotcYn, pStkPtclNotcReq.MmbNo)

	// 에러
	if dbStkSett.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NotiMttrNotcSettpReq-->Exec", dbStkSett.Error.Error())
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

	// 에러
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

	dbComentNotc := db.Exec(`
		UPDATE mmb_info mi
		SET mi.all_coment_notc_yn = ?
		WHERE mi.mmb_no = ?
		`, pComentNotcReq.AllComentNotcYn, pComentNotcReq.MmbNo)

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
func ActInfoRlseSettp(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

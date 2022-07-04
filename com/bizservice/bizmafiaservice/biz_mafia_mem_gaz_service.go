package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"time"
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
func MpagMainInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMpagMainReq *bmlmafiamem.MpagMainInfoReq) (bool, string, string, bmlmafiamem.MpagMainInfoReply) {

	var mpagMainInfoReply bmlmafiamem.MpagMainInfoReply

	//// 회원 정보 조회
	//resultFlag, errCd, errMsg, mmbInfo := GetMmbInfo(db, pWebAppTokenInfo.TokenMmbRegID, pMpagMainReq.MmbNo)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errCd=", errCd)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errMsg=", errMsg)
	//
	//// 회원 정보가 있으면 마이페이지 조회
	//if resultFlag && len(mmbInfo.MmbRegId) > 0 {
	//var AppCount int64
	//db.Table("app_ver_info avi").Where("avi.mble_os_cd = 'AP00100001' AND avi.app_ver_st_cd = 'AP00200002 AND avi.app_ver > '?'", pMpagMainReq.AppVer).Count(&AppCount)

	//if AppCount == 0 {
	// 회원 프로필이미지, 닉네임, 상태메시지 정보
	dbMmbInfo := db.Select(`
						nci.img_logic_path,
						mi.nick, 
						mi.st_msg
					`)
	dbMmbInfo = dbMmbInfo.Table("mmb_info mi")
	dbMmbInfo = dbMmbInfo.Joins("LEFT JOIN nft_crd_img nci on mi.prof_nft_crd_reg_id = nci.nft_crd_reg_id")
	dbMmbInfo = dbMmbInfo.Where("mi.mmb_no = ?", pMpagMainReq.MmbNo)
	rows, errMmbInfo := dbMmbInfo.Rows()
	if errMmbInfo != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errMmbInfo.Error())
		return false, "", "", bmlmafiamem.MpagMainInfoReply{}
	}

	for rows.Next() {
		err := rows.Scan(&mpagMainInfoReply.ProfNftCrdImgUrl, &mpagMainInfoReply.Nick, &mpagMainInfoReply.StMsg)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
			return false, "", "", bmlmafiamem.MpagMainInfoReply{}
		}
	}

	// 관심분야 목록 - 선택한 것만
	var myCncrnSphrList bmlmafiamem.MyCncrnSphrList

	subQuery1 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
	dbMyCncrnSphr := db.Select(`
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
	dbMyCncrnSphr = dbMyCncrnSphr.Table("(?) as cc", subQuery1)
	dbMyCncrnSphr = dbMyCncrnSphr.Joins("LEFT OUTER JOIN mmb_cncrn_sphr mcs ON cc.com_cd = mcs.cncrn_sphr_cd and mcs.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbMyCncrnSphr = dbMyCncrnSphr.Joins("LEFT OUTER JOIN mmb_info mi ON mcs.mmb_reg_id = mi.mmb_reg_id")
	dbMyCncrnSphr = dbMyCncrnSphr.Where("mi.mmb_no = ?", pMpagMainReq.MmbNo)
	rows, errdbCncrnSphrInfo := dbMyCncrnSphr.Rows()
	if errdbCncrnSphrInfo != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errdbCncrnSphrInfo.Error())
		return false, "", "", bmlmafiamem.MpagMainInfoReply{}
	}

	for rows.Next() {
		err := rows.Scan(&myCncrnSphrList.CncrnSphrImgUrl)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
			return false, "", "", bmlmafiamem.MpagMainInfoReply{}
		}
		mpagMainInfoReply.MyCncrnSphrList = append(mpagMainInfoReply.MyCncrnSphrList, myCncrnSphrList)
	}

	//}
	return true, "", "", mpagMainInfoReply
}

// MmbInfoInq : 회원 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbInfoInq(db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbInfoInq *bmlmafiamem.MmbInfoReq) (bool, string, string, bmlmafiamem.MmbInfoReply) {

	var mmbInfoReply bmlmafiamem.MmbInfoReply

	// 회원 정보 조회
	resultFlag, errCd, errMsg, mmbInfo := GetMmbInfo(db, pWebAppTokenInfo.TokenMmbRegID, pMmbInfoInq.MmbNo)
	utility.PrintLog(bcncommon.SystemLogDebug, "errCd=", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "errMsg=", errMsg)

	// 회원 정보가 있으면 회원정보 탐색
	if resultFlag && len(mmbInfo.MmbRegId) > 0 {

		// 회원 프로필이미지, 닉네임, 상태메시지, 공지알림, 스테이킹알림, 댓글알림, 활동정보 알림
		dbMmbInfo := db.Select(`
			nci.img_logic_path,
			mi.nick, 
			mi.st_msg,
			mi.sys_noti_notc_yn,
			mi.stk_notc_yn,
			mi.all_coment_notc_yn,
			mi.act_info_rlse_yn 
		`)
		dbMmbInfo = dbMmbInfo.Table("mmb_info mi")
		dbMmbInfo = dbMmbInfo.Joins("LEFT JOIN nft_crd_img nci ON mi.prof_nft_crd_reg_id = nci.nft_crd_reg_id")
		dbMmbInfo = dbMmbInfo.Where("mi.mmb_no = ?", pMmbInfoInq.MmbNo)
		rows, errMmbInfo := dbMmbInfo.Rows()
		if errMmbInfo != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errMmbInfo.Error())
			return false, "", "", bmlmafiamem.MmbInfoReply{}
		}

		for rows.Next() {
			err := rows.Scan(&mmbInfoReply.ProfNftCrdImgUrl, &mmbInfoReply.Nick, &mmbInfoReply.StMsg, &mmbInfoReply.NotiNotcYn, &mmbInfoReply.StkNotcYn, &mmbInfoReply.AllComentNotcYn, &mmbInfoReply.ActInfoRlseYn)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
				return false, "", "", bmlmafiamem.MmbInfoReply{}
			}
		}

		// 관심분야 목록 - 선택한 것, 선택하지 않은 것 별개 이미지
		var cncrnSphrList bmlmafiamem.CncrnSphrList

		subQuery1 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
		dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
		dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery1)
		dbCncrnSphr = dbCncrnSphr.Joins("LEFT OUTER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = ?", pWebAppTokenInfo.TokenMmbRegID)
		rows, errCncrnSphrInfo := dbCncrnSphr.Rows()
		if errCncrnSphrInfo != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errCncrnSphrInfo.Error())
			return false, "", "", bmlmafiamem.MmbInfoReply{}
		}

		for rows.Next() {
			err := rows.Scan(&cncrnSphrList.CncrnSphrNm, &cncrnSphrList.CncrnSphrCd, &cncrnSphrList.CncrnSphrImgUrl)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
				return false, "", "", bmlmafiamem.MmbInfoReply{}
			}
			mmbInfoReply.CncrnSphrList = append(mmbInfoReply.CncrnSphrList, cncrnSphrList)
		}

		if mmbInfoReply.CncrnSphrList == nil {
			mmbInfoReply.CncrnSphrList = make([]bmlmafiamem.CncrnSphrList, 0)
		}

	}
	return true, "", "", mmbInfoReply
}

// NftCrdListInq : NFT카드 목록 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NftCrdListInq(db *gorm.DB, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pNftCrdListReq *bmlmafiamem.NftCrdListReq) (bool, string, string, bmlmafiamem.NftCrdListReply) {

	var nftCrdListReply bmlmafiamem.NftCrdListReply

	// 회원 정보 조회
	resultFlag, errCd, errMsg, mmbInfo := GetMmbInfo(db, pWebAppTokenInfo.TokenMmbRegID, pNftCrdListReq.MmbNo)
	utility.PrintLog(bcncommon.SystemLogDebug, "errCd=", errCd)
	utility.PrintLog(bcncommon.SystemLogDebug, "errMsg=", errMsg)

	// 회원 정보가 있으면 보유한 NFT카드목록 조회
	if resultFlag && len(mmbInfo.MmbRegId) > 0 {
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

	}
	return true, "", "", nftCrdListReply
}

// ProfInfoSave : 프로필정보저장
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ProfInfoSave(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pProfInfoSaveReq *bmlmafiamem.ProfInfoSaveReq) (bool, string, string) {

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 프로필nft카드 img, 닉네임, 상태메시지 변경
	dbProfUpdt := tx.Exec(`
			UPDATE mmb_info mi
			SET 
			mi.prof_nft_crd_reg_id = (SELECT nc2.nft_crd_reg_id FROM nft_crd nc2 WHERE nc2.nft_crd_no = ? AND nc2.cur_ownr_mmb_reg_id = ? AND nc2.nft_crd_dv_cd = 'NF00100001' AND nc2.nft_crd_st_cd = 'NF00300004'),
			mi.nick = ?,
			mi.st_msg = ?
			WHERE mi.mmb_no = ?
			`, pProfInfoSaveReq.NftCrdNo, pMmbInfo.MmbRegId, pProfInfoSaveReq.Nick, pProfInfoSaveReq.StMsg, pProfInfoSaveReq.MmbNo)
	if dbProfUpdt.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ProfInfoSave-->Exec", dbProfUpdt.Error.Error())
		return false, "", ""
	}

	// 관심분야 초기화
	dbCncrnDel := tx.Where("mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?)", pProfInfoSaveReq.MmbNo)
	dbCncrnDel = dbCncrnDel.Delete(dbmlmafiamem.MmbCncrnSphr{})

	//에러
	if dbCncrnDel.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CncrnDel-->Delete", dbCncrnDel.Error.Error())
		return false, "", ""
	}

	var mmbCncrnSphr []dbmlmafiamem.MmbCncrnSphr
	now := time.Now()
	mmbCncrnSphr = make([]dbmlmafiamem.MmbCncrnSphr, len(pProfInfoSaveReq.PrCncrnSphrList))
	for idx, value := range pProfInfoSaveReq.PrCncrnSphrList {
		mmbCncrnSphr[idx].MmbRegId = pMmbInfo.MmbRegId
		mmbCncrnSphr[idx].CncrnSphrCd = value.CncrnSphrCd
		mmbCncrnSphr[idx].Regdt = now
	}

	// 관심분야 재설정
	dbCncrnUpdt := tx.Create(&mmbCncrnSphr)
	if dbCncrnUpdt.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CncrnSphr-->Create", dbCncrnUpdt.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// FrndListInq : 친구목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FrndListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndListReq *bmlmafiamem.FrndListReq) (bool, string, string, bmlmafiamem.FrndListReply) {

	var frndListReply bmlmafiamem.FrndListReply

	offset := (pFrndListReq.PageNo - 1) * pFrndListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pFrndListReq.PageNo, PageSize: pFrndListReq.Pagerecnum, Sort: "mf.mmb_frnd_reg_id ASC"}
	db.Select("mf.mmb_frnd_reg_id").Table("mmb_frnd mf").Joins("INNER JOIN mmb_info mi ON mf.mmb_reg_id = mi.mmb_reg_id").Where("mmb_no = ?", pFrndListReq.MmbNo).Count(&pageInfo.TotalRows)

	subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
	dbFrndList := db.Scopes(utility.Paginate(&pageInfo))
	dbFrndList = dbFrndList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg, mf.notc_yn")
	dbFrndList = dbFrndList.Table("(?) as cc1", subQuery)
	dbFrndList = dbFrndList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
	dbFrndList = dbFrndList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
	dbFrndList = dbFrndList.Joins("LEFT OUTER JOIN mmb_frnd mf ON mf.mmb_frnd_reg_id = cc1.mmb_reg_id AND mf.mmb_reg_id = ?", pMmbInfo.MmbRegId)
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

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if frndListReply.FrndList == nil {
		frndListReply.FrndList = make([]bmlmafiamem.FrndList, 0)
	}

	frndListReply.PageInfo.BefPage = pageInfo.PrevPage
	frndListReply.PageInfo.NextPage = pageInfo.NextPage
	frndListReply.PageInfo.Page = pageInfo.Page
	frndListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
	frndListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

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

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Frndlistinquiry-->ReadyForReturn", err.Error())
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
	dbBlkMmb := db.Where("mmb_reg_id = (?) AND blk_mmb_reg_id = (?)", subQuery1, subQuery2).Delete(dbmlmafiamem.MmbBlk{})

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

	pageInfo := utility.Pagination{Offset: offset, Page: pNotiMttrListReq.PageNo, PageSize: pNotiMttrListReq.Pagerecnum, Sort: "nm.regdt DESC"}
	db.Table("noti_mttr nm").Count(&pageInfo.TotalRows)

	dbNotiMttrList := db.Scopes(utility.Paginate(&pageInfo))
	dbNotiMttrList = dbNotiMttrList.Select("nm.noti_no, nm.noti_ctt, nm.regdt, IF(DATEDIFF(NOW(), nm.regdt) <= 3, 'Y', 'N') as 'newNoti'").Table("noti_mttr nm")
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

// SmsSefCertInfo : SMS본인인증정보
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
//func SmsSefCertInfo(db *gorm.DB) (bool, string, string) {

//	return true, "", ""
//}

// SmsSefCertRsltCnfm : SMS본인인증결과확인
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
//func SmsSefCertRsltCnfm(db *gorm.DB) (bool, string, string) {
//
//	return true, "", ""
//}

// PinNoSave : 핀번호저장
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
//func PinNoSave(db *gorm.DB) (bool, string, string) {
//
//return true, "", ""
//}

// ApvWatgMmbListInq : 승인대기회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ApvWatgMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pApvWatgMmbListReq *bmlmafiamem.ApvWatgMmbListReq) (bool, string, string, bmlmafiamem.ApvWatgMmbListReply) {

	var apvWatgMmbListReply bmlmafiamem.ApvWatgMmbListReply
	var bsUbsCd bmlmafiamem.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pApvWatgMmbListReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스나 언더보스일 경우 승인대기목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.mmb_reg_id ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as cc1", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND cc1.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+pApvWatgMmbListReq.Srchw+"%")
		dbApvWatgMmbList = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList)
		if dbApvWatgMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", dbApvWatgMmbList.Error.Error())
			return false, "", "", bmlmafiamem.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiamem.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiamem.ApvWatgCartMmbList, 0)
		}

		apvWatgMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		apvWatgMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		apvWatgMmbListReply.PageInfo.Page = pageInfo.Page
		apvWatgMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		apvWatgMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", apvWatgMmbListReply

	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.mmb_reg_id ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as cc1", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND cc1.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+pApvWatgMmbListReq.Srchw+"%")
		dbApvWatgMmbList = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList)
		if dbApvWatgMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", dbApvWatgMmbList.Error.Error())
			return false, "", "", bmlmafiamem.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiamem.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiamem.ApvWatgCartMmbList, 0)
		}

		apvWatgMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		apvWatgMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		apvWatgMmbListReply.PageInfo.Page = pageInfo.Page
		apvWatgMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		apvWatgMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", apvWatgMmbListReply

	} else {

		return false, "", "권한이 없습니다.", apvWatgMmbListReply
	}
}

// CartMmbListInq : 카르텔회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiamem.CartMmbListReq) (bool, string, string, bmlmafiamem.CartMmbListReply) {

	var cartMmbListReply bmlmafiamem.CartMmbListReply
	var bsUbsCd bmlmafiamem.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartMmbListReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스나 언더보스일 경우 승인대기목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.mmb_reg_id ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg, mnc.cart_ntry_st_cd")
		dbCartMmbList = dbCartMmbList.Table("(?) as cc1", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartMmbListReq.CartNo, "%"+pCartMmbListReq.Srchw+"%")
		dbCartMmbList = dbCartMmbList.Scan(&cartMmbListReply.CartMmbList)
		if dbCartMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", dbCartMmbList.Error.Error())
			return false, "", "", bmlmafiamem.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiamem.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartMmbList == nil {
			cartMmbListReply.CartMmbList = make([]bmlmafiamem.CartMmblist, 0)
		}

		cartMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartMmbListReply.PageInfo.Page = pageInfo.Page
		cartMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartMmbListReply

	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.mmb_reg_id ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id, mnc.cart_ntry_st_cd").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg")
		dbCartMmbList = dbCartMmbList.Table("(?) as cc1", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartMmbListReq.CartNo)
		dbCartMmbList = dbCartMmbList.Where("LIKE '%?%'", pCartMmbListReq.Srchw)
		dbCartMmbList = dbCartMmbList.Scan(&cartMmbListReply.CartMmbList)
		if dbCartMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", dbCartMmbList.Error.Error())
			return false, "", "", bmlmafiamem.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiamem.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartMmbList == nil {
			cartMmbListReply.CartMmbList = make([]bmlmafiamem.CartMmblist, 0)
		}

		cartMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartMmbListReply.PageInfo.Page = pageInfo.Page
		cartMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartMmbListReply

	} else {
		return false, "", "권한이 없습니다", cartMmbListReply
	}

}

// MmbApv : 회원승인
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbApv(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiamem.MmbApvInfoReq) (bool, string, string) {

	dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id
		LEFT outer JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = NOW()
		WHERE mi.mmb_no = ?
		`, pCartMmbListReq.CartNo, pCartMmbListReq.ApvMmbNo)

	if dbMmbApv.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
		return false, "", ""
	}
	return true, "", ""
}

// MmbApvDel : 회원승인삭제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbApvDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiamem.MmbApvDelInfoReq) (bool, string, string) {

	return true, "", ""
}

// MmbStop : 회원정지
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbStop(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiamem.MmbStopInfoReq) (bool, string, string) {

	return true, "", ""
}

// MmbCmplsWtddt : 회원강제탈퇴
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MmbCmplsWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiamem.MmbCmplsWtddtInfoReq) (bool, string, string) {

	return true, "", ""
}

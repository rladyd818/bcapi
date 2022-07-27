package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strings"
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

// MpagMainInfoInq : 마이페이지 메인 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MpagMainInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMpagMainReq *bmlmafiamem.MpagMainInfoReq) (bool, string, string, bmlmafiamem.MpagMainInfoReply) {

	var mpagMainInfoReply bmlmafiamem.MpagMainInfoReply

	// 회원 프로필이미지, 닉네임, 상태메시지 정보
	dbMainInfo := db.Select(`
						IFNULL(nci.img_logic_path, ''),
						mi.nick,
						IFNULL(mi.st_msg, '')
					`)
	dbMainInfo = dbMainInfo.Table("mmb_info mi")
	dbMainInfo = dbMainInfo.Joins("LEFT OUTER JOIN nft_crd_img nci ON mi.prof_nft_crd_reg_id = nci.nft_crd_reg_id")
	dbMainInfo = dbMainInfo.Where("mi.mmb_no = ?", pMpagMainReq.MmbNo)

	//if err := dbMainInfo.Find(&mpagMainInfoReply).Error; err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", dbMainInfo.Error.Error())
	//	return false, "", "", bmlmafiamem.MpagMainInfoReply{}
	//}
	row := dbMainInfo.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfoInq-->Row", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiamem.MpagMainInfoReply{}
	}

	err := row.Scan(&mpagMainInfoReply.ProfNftCrdImgUrl, &mpagMainInfoReply.Nick, &mpagMainInfoReply.StMsg)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfoInq-->Scan", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiamem.MpagMainInfoReply{}
	}

	// 관심분야 목록 - 선택한 것만
	subQuery1 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
	dbMyCncrnSphr := db.Select(`CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
	dbMyCncrnSphr = dbMyCncrnSphr.Table("(?) as cc", subQuery1)
	dbMyCncrnSphr = dbMyCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON cc.com_cd = mcs.cncrn_sphr_cd and mcs.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbMyCncrnSphr = dbMyCncrnSphr.Joins("INNER JOIN mmb_info mi ON mcs.mmb_reg_id = mi.mmb_reg_id")
	dbMyCncrnSphr = dbMyCncrnSphr.Where("mi.mmb_no = ?", pMpagMainReq.MmbNo)
	dbMyCncrnSphr = dbMyCncrnSphr.Scan(&mpagMainInfoReply.MyCncrnSphrList)
	if dbMyCncrnSphr.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfo-->Select", dbMyCncrnSphr.Error.Error())
		return false, "", "", bmlmafiamem.MpagMainInfoReply{}
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if mpagMainInfoReply.MyCncrnSphrList == nil {
		mpagMainInfoReply.MyCncrnSphrList = make([]bmlmafiamem.MyCncrnSphrList, 0)
	}

	return true, "", "", mpagMainInfoReply
}

// MpagMmbInfoInq : 마이페이지 회원 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func MpagMmbInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbInfoInq *bmlmafiamem.MpagMmbInfoReq) (bool, string, string, bmlmafiamem.MpagMmbInfoReply) {

	var mpagMmbInfoReply bmlmafiamem.MpagMmbInfoReply

	// 회원 프로필이미지, 닉네임, 상태메시지, 공지알림, 스테이킹알림, 댓글알림, 활동정보 알림
	dbMmbInfo := db.Select(`
			IFNULL(nci.img_logic_path, ''),
			mi.nick,
			IFNULL(mi.st_msg, ''),
			mi.sys_noti_notc_yn,
			mi.stk_notc_yn,
			mi.act_info_rlse_yn
		`)
	dbMmbInfo = dbMmbInfo.Table("mmb_info mi")
	dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN nft_crd_img nci ON mi.prof_nft_crd_reg_id = nci.nft_crd_reg_id")
	dbMmbInfo = dbMmbInfo.Where("mi.mmb_no = ?", pMmbInfoInq.MmbNo)
	row := dbMmbInfo.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfoInq-->Row", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiamem.MpagMmbInfoReply{}
	}

	err := row.Scan(&mpagMmbInfoReply.ProfNftCrdImgUrl, &mpagMmbInfoReply.Nick, &mpagMmbInfoReply.StMsg, &mpagMmbInfoReply.NotiNotcYn, &mpagMmbInfoReply.StkNotcYn, &mpagMmbInfoReply.ActInfoRlseYn)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfoInq-->Scan", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiamem.MpagMmbInfoReply{}
	}

	// 관심분야 목록 - 선택한 것, 선택하지 않은 것 별개 이미지
	subQuery := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
	dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
	dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery)
	dbCncrnSphr = dbCncrnSphr.Joins("LEFT OUTER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbCncrnSphr = dbCncrnSphr.Scan(&mpagMmbInfoReply.CncrnSphrList)
	if dbCncrnSphr.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfo-->Select", dbCncrnSphr.Error.Error())
		return false, "", "", bmlmafiamem.MpagMmbInfoReply{}
	}

	if mpagMmbInfoReply.CncrnSphrList == nil {
		mpagMmbInfoReply.CncrnSphrList = make([]bmlmafiamem.CncrnSphrList, 0)
	}

	return true, "", "", mpagMmbInfoReply
}

// NftCrdListInq : NFT카드 목록 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NftCrdListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNftCrdListReq *bmlmafiamem.NftCrdListReq) (bool, string, string, bmlmafiamem.NftCrdListReply) {

	var nftCrdListReply bmlmafiamem.NftCrdListReply

	offset := (pNftCrdListReq.PageNo - 1) * pNftCrdListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pNftCrdListReq.PageNo, PageSize: pNftCrdListReq.Pagerecnum, Sort: "nc.nft_crd_grd_cd ASC"}
	db.Select("nc.nft_crd_no").Table("nft_crd nc").Joins("INNER JOIN mmb_info mi ON nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id").Where("mmb_no = ? AND nc.nft_crd_st_cd = 'NF00300004' AND nc.nft_crd_dv_cd = 'NF00100001'", pNftCrdListReq.MmbNo).Count(&pageInfo.TotalRows) // 회원보유의 nft카드 카운팅

	dbNftCrdList := db.Scopes(utility.Paginate(&pageInfo))
	dbNftCrdList = dbNftCrdList.Select("nc.nft_crd_no, nci.img_logic_path").Table("nft_crd nc")
	dbNftCrdList = dbNftCrdList.Joins("INNER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	dbNftCrdList = dbNftCrdList.Joins("INNER JOIN mmb_info mi ON nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id AND mi.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbNftCrdList = dbNftCrdList.Where("nc.nft_crd_st_cd = 'NF00300004' AND nc.nft_crd_dv_cd = 'NF00100001'")
	dbNftCrdList = dbNftCrdList.Scan(&nftCrdListReply.NftCrdList)

	if dbNftCrdList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdList-->Select", dbNftCrdList.Error.Error())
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
func ProfInfoSave(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pProfInfoSaveReq *bmlmafiamem.ProfInfoSaveReq) (bool, string, string) {

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "ProfInfoSave-->GetSrvrTime")
		return false, "", ""
	}

	//// 프로필nft카드 img, 닉네임, 상태메시지 변경
	subquery := db.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd = 'NF00100001' AND nft_crd_st_cd = 'NF00300004'", pProfInfoSaveReq.NftCrdNo, pMmbInfo.MmbRegId)
	dbProfUpdt := tx.Table("mmb_info").Where("mmb_no = ?", pProfInfoSaveReq.MmbNo)
	dbProfUpdt = dbProfUpdt.Updates(map[string]interface{}{
		"prof_nft_crd_reg_id": subquery,
		"nick":                pProfInfoSaveReq.Nick,
		"st_msg":              pProfInfoSaveReq.StMsg,
		"moddt":               srvrTime,
		"modifr":              pMmbInfo.MmbRegId,
	})
	// 에러
	if dbProfUpdt.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ProfInfoSave-->Update", dbProfUpdt.Error.Error())
		return false, "", ""
	}

	// 관심분야 초기화
	dbCncrnDel := tx.Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbCncrnDel = dbCncrnDel.Delete(dbmlmafiamem.MmbCncrnSphr{})

	// 에러
	if dbCncrnDel.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CncrnDel-->Delete", dbCncrnDel.Error.Error())
		return false, "", ""
	}

	//
	var mmbCncrnSphr []dbmlmafiamem.MmbCncrnSphr
	mmbCncrnSphr = make([]dbmlmafiamem.MmbCncrnSphr, len(pProfInfoSaveReq.PrCncrnSphrList))
	for idx, value := range pProfInfoSaveReq.PrCncrnSphrList {
		mmbCncrnSphr[idx].MmbRegId = pMmbInfo.MmbRegId
		mmbCncrnSphr[idx].CncrnSphrCd = value.CncrnSphrCd
		mmbCncrnSphr[idx].Regdt = srvrTime
	}

	// 관심분야 재설정
	dbCncrnUpdt := tx.Create(&mmbCncrnSphr)
	if dbCncrnUpdt.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CncrnSphr-->Create", dbCncrnUpdt.Error.Error())
		return false, "", ""
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

// FrndListInq : 친구목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, bmlmafiamem.FrndListReply
func FrndListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndListReq *bmlmafiamem.FrndListReq) (bool, string, string, bmlmafiamem.FrndListReply) {

	var frndListReply bmlmafiamem.FrndListReply

	offset := (pFrndListReq.PageNo - 1) * pFrndListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pFrndListReq.PageNo, PageSize: pFrndListReq.Pagerecnum, Sort: "mf.regdt ASC"}
	db.Select("mf.mmb_frnd_reg_id").Table("mmb_frnd mf").Joins("INNER JOIN mmb_info mi ON mf.mmb_reg_id = mi.mmb_reg_id").Where("mmb_no = ?", pFrndListReq.MmbNo).Count(&pageInfo.TotalRows)

	subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
	dbFrndList := db.Scopes(utility.Paginate(&pageInfo))
	dbFrndList = dbFrndList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cc1.st_msg, mf.notc_yn")
	dbFrndList = dbFrndList.Table("(?) as cc1", subQuery)
	dbFrndList = dbFrndList.Joins("LEFT OUTER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
	dbFrndList = dbFrndList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
	dbFrndList = dbFrndList.Joins("INNER JOIN mmb_frnd mf ON mf.mmb_frnd_reg_id = cc1.mmb_reg_id AND mf.mmb_reg_id = ?", pMmbInfo.MmbRegId)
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
func NotiMttrNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiMttrNotcReq *bmlmafiamem.NotiMttrNotcReq) (bool, string, string) {

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "ProfInfoSave-->GetSrvrTime")
		return false, "", ""
	}

	// 요청으로 들어온 등록해제여부 값 체크
	if len(strings.TrimSpace(pNotiMttrNotcReq.NotiNotcYn)) == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "NotiMttrNotcSettp-->Update", "'NotiNotcYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다."
	}

	dbNotiSett := db.Table("mmb_info").Where("mmb_no = ?", pNotiMttrNotcReq.MmbNo)
	dbNotiSett = dbNotiSett.Updates(map[string]interface{}{
		"sys_noti_notc_yn": strings.ToUpper(pNotiMttrNotcReq.NotiNotcYn),
		"moddt":            srvrTime,
		"modifr":           pMmbInfo.MmbRegId,
	})

	//dbNotiSett := db.Table("mmb_info").Where("mmb_no = ? AND mmb_reg_id = ?", pNotiMttrNotcReq.MmbNo, pMmbInfo.MmbRegId)
	//dbNotiSett = dbNotiSett.Update("sys_noti_notc_yn", strings.ToUpper(pNotiMttrNotcReq.NotiNotcYn))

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
func StkPtclNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pStkPtclNotcReq *bmlmafiamem.StkPtclNotcReq) (bool, string, string) {

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "ProfInfoSave-->GetSrvrTime")
		return false, "", ""
	}

	// 요청으로 들어온 등록해제여부 값 체크
	if len(strings.TrimSpace(pStkPtclNotcReq.StkNotcYn)) == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "StkPtclNotcSettp-->Update", "'StkNotcYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다."
	}

	dbStkSett := db.Table("mmb_info").Where("mmb_no = ?", pStkPtclNotcReq.MmbNo)
	dbStkSett = dbStkSett.Updates(map[string]interface{}{
		"sys_noti_notc_yn": strings.ToUpper(pStkPtclNotcReq.StkNotcYn),
		"moddt":            srvrTime,
		"modifr":           pMmbInfo.MmbRegId,
	})

	//dbStkSett := db.Table("mmb_info").Where("mmb_no = ? AND mmb_reg_id = ?", pStkPtclNotcReq.MmbNo, pMmbInfo.MmbRegId)
	//dbStkSett = dbStkSett.Update("stk_notc_yn", strings.ToUpper(pStkPtclNotcReq.StkNotcYn))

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
// @Return bool, string, string, bmlmafiamem.NotiNotcCartListReply
func NotiNotcCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiNotcCartListReq *bmlmafiamem.NotiNotcCartListReq) (bool, string, string, bmlmafiamem.NotiNotcCartListReply) {

	var notiNotcCartListReply bmlmafiamem.NotiNotcCartListReply
	//공지글알림카르텔목록
	dbNotiNotcCartList := db.Select(`
	c.cart_no, c.cart_nm, mnc.noti_notc_yn
	`)
	dbNotiNotcCartList = dbNotiNotcCartList.Table(`cart c`)
	dbNotiNotcCartList = dbNotiNotcCartList.Joins(`INNER JOIN mmb_ntry_cart ON c.cart_reg_id = mnc.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'`)
	dbNotiNotcCartList = dbNotiNotcCartList.Joins(`INNER JOIN mmb_info mi ON mnc.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_reg_id = ?`, pMmbInfo.MmbRegId)
	dbNotiNotcCartList = dbNotiNotcCartList.Where(`mi.mmb_no = ? and mnc.cart_ntry_st_cd = 'CA00300004'`, pNotiNotcCartListReq.MmbNo)
	dbNotiNotcCartList = dbNotiNotcCartList.Scan(&notiNotcCartListReply.NotiCartList)
	if dbNotiNotcCartList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NotiNotcCartList-->ReadyForReturn", dbNotiNotcCartList.Error.Error())
		return false, "", "", bmlmafiamem.NotiNotcCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if notiNotcCartListReply.NotiCartList == nil {
		notiNotcCartListReply.NotiCartList = make([]bmlmafiamem.NotiCartList, 0)
	}

	return true, "", "", notiNotcCartListReply
}

// NotiAtclNotcSettp : 공지글알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiAtclNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiAtclNotcReq *bmlmafiamem.NotiAtclNotcReq) (bool, string, string) {

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "ProfInfoSave-->GetSrvrTime")
		return false, "", ""
	}

	// 요청으로 들어온 등록해제여부 값 체크
	if len(strings.TrimSpace(pNotiAtclNotcReq.NotiNotcYn)) == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "NotiAtclNotcSettp-->Update", "'NotiNotcYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다."
	}
	// 공지글알림설정
	subquery := db.Select("cart_reg_id").Table("cart").Where("cart_no = ?", pNotiAtclNotcReq.CartNo)
	dbNotiAtclNotc := db.Table("mmb_ntry_cart")
	dbNotiAtclNotc = dbNotiAtclNotc.Where("mmb_reg_id = ? AND cart_reg_id = (?)", pMmbInfo.MmbRegId, subquery)
	dbNotiAtclNotc = dbNotiAtclNotc.Updates(map[string]interface{}{
		"noti_notc_yn": strings.ToUpper(pNotiAtclNotcReq.NotiNotcYn),
		"moddt":        srvrTime,
		"modifr":       pMmbInfo.MmbRegId,
	})
	//dbNotiAtclNotc = dbNotiAtclNotc.Update("noti_notc_yn", strings.ToUpper(pNotiAtclNotcReq.NotiNotcYn))
	if dbNotiAtclNotc.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NotiAtclNotcSettp-->Update", dbNotiAtclNotc.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// ComentNotcCartListInq : 댓글알림카르텔목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, bmlmafiamem.ComentNotcCartListReply
func ComentNotcCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComentNotcCartListReq *bmlmafiamem.ComentNotcCartListReq) (bool, string, string, bmlmafiamem.ComentNotcCartListReply) {

	var comentNotcCartListReply bmlmafiamem.ComentNotcCartListReply
	// 댓글알림카르텔목록
	dbCmtNotcCartList := db.Select(`
	c.cart_no, c.cart_nm, mnc.coment_notc_yn
	`)
	dbCmtNotcCartList = dbCmtNotcCartList.Table(`cart c`)
	dbCmtNotcCartList = dbCmtNotcCartList.Joins(`INNER JOIN mmb_ntry_cart ON c.cart_reg_id = mnc.cart_reg_id`)
	dbCmtNotcCartList = dbCmtNotcCartList.Joins(`INNER JOIN mmb_info mi ON mnc.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_reg_id = ?`, pMmbInfo.MmbRegId)
	dbCmtNotcCartList = dbCmtNotcCartList.Where(`mi.mmb_no = ? and mnc.cart_ntry_st_cd = 'CA00300004'`, pComentNotcCartListReq.MmbNo)
	dbCmtNotcCartList = dbCmtNotcCartList.Scan(&comentNotcCartListReply.ComentCartList)
	if dbCmtNotcCartList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ComentNotcCartListInq-->ReadyForReturn", dbCmtNotcCartList.Error.Error())
		return false, "", "", bmlmafiamem.ComentNotcCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if comentNotcCartListReply.ComentCartList == nil {
		comentNotcCartListReply.ComentCartList = make([]bmlmafiamem.ComentCartList, 0)
	}

	return true, "", "", comentNotcCartListReply
}

// ComentNotcSettp : 댓글알림설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ComentNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComentNotcReq *bmlmafiamem.ComentNotcReq) (bool, string, string) {

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "ProfInfoSave-->GetSrvrTime")
		return false, "", ""
	}

	// 요청으로 들어온 등록해제여부 값 체크
	if len(strings.TrimSpace(pComentNotcReq.ComentNotcYn)) == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "ComentNotcSettp-->Update", "'ComentNotcYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다."
	}

	// 댓글알림설정
	subquery := db.Select("cart_reg_id").Table("cart").Where("cart_no = ?", pComentNotcReq.CartNo)
	dbComentNotc := db.Table("mmb_ntry_cart")
	dbComentNotc = dbComentNotc.Where("mmb_reg_id = ? AND cart_reg_id = (?)", pMmbInfo.MmbRegId, subquery)
	dbComentNotc = dbComentNotc.Updates(map[string]interface{}{
		"noti_notc_yn": strings.ToUpper(pComentNotcReq.ComentNotcYn),
		"moddt":        srvrTime,
		"modifr":       pMmbInfo.MmbRegId,
	})
	//dbComentNotc = dbComentNotc.Update("coment_notc_yn", strings.ToUpper(pComentNotcReq.ComentNotcYn))
	// 에러
	if dbComentNotc.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ComentNotcSettp-->Update", dbComentNotc.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// ActInfoRlseSettp : 활동정보공개설정/해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ActInfoRlseSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pActInfoRlseReq *bmlmafiamem.ActInfoRlseReq) (bool, string, string) {

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "ProfInfoSave-->GetSrvrTime")
		return false, "", ""
	}

	// 요청으로 들어온 등록해제여부 값 체크
	if len(strings.TrimSpace(pActInfoRlseReq.ActInfoRlseYn)) == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "ActInfoRlseSettp-->Update", "'ActInfoRlseYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다."
	}

	dbActInfoRlse := db.Table("mmb_info mi")
	dbActInfoRlse = dbActInfoRlse.Where("mi.mmb_no = ?", pActInfoRlseReq.MmbNo)
	dbActInfoRlse = dbActInfoRlse.Updates(map[string]interface{}{
		"noti_notc_yn": strings.ToUpper(pActInfoRlseReq.ActInfoRlseYn),
		"moddt":        srvrTime,
		"modifr":       pMmbInfo.MmbRegId,
	})
	//dbActInfoRlse = dbActInfoRlse.Update("mi.act_info_rlse_yn", strings.ToUpper(pActInfoRlseReq.ActInfoRlseYn))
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
func BlkMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pBlkMmbListReq *bmlmafiamem.BlkMmbListReq) (bool, string, string, bmlmafiamem.BlkMmbListReply) {

	var blkMmbListReply bmlmafiamem.BlkMmbListReply

	offset := (pBlkMmbListReq.PageNo - 1) * pBlkMmbListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pBlkMmbListReq.PageNo, PageSize: pBlkMmbListReq.Pagerecnum, Sort: "mb.blkfrddt ASC"}
	db.Select("mb.blk_mmb_reg_id").Table("mmb_blk mb").Joins("INNER JOIN mmb_info mi ON mb.mmb_reg_id = mi.mmb_reg_id").Where("mmb_no = ?", pBlkMmbListReq.MmbNo).Count(&pageInfo.TotalRows)

	subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.st_msg, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
	dbNblkMmbList := db.Scopes(utility.Paginate(&pageInfo))
	dbNblkMmbList = dbNblkMmbList.Select("cc1.mmb_no, cc1.nick, cc1.st_msg, nci.img_logic_path")
	dbNblkMmbList = dbNblkMmbList.Table("(?) as cc1", subQuery)
	dbNblkMmbList = dbNblkMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
	dbNblkMmbList = dbNblkMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
	dbNblkMmbList = dbNblkMmbList.Joins("INNER JOIN mmb_blk mb ON mb.blk_mmb_reg_id = cc1.mmb_reg_id AND mb.mmb_reg_id = ?", pMmbInfo.MmbRegId)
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

// BlkMmbSettp : 차단회원설정(해제)
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func BlkMmbSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiNotcCartListReq *bmlmafiamem.BlkMmbSettpReq) (bool, string, string) {

	subQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pNotiNotcCartListReq.BlkMmbNo)
	dbBlkMmb := db.Where("mmb_reg_id = ? AND blk_mmb_reg_id = (?)", pMmbInfo.MmbRegId, subQuery).Delete(dbmlmafiamem.MmbBlk{})

	//에러
	if dbBlkMmb.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "BlkMmbSettp-->Delete", dbBlkMmb.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// NotiMttrListInq : 공지사항목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func NotiMttrListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiMttrListReq *bmlmafiamem.NotiMttrListReq) (bool, string, string, bmlmafiamem.NotiMttrListReply) {

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "ProfInfoSave-->GetSrvrTime")
		return false, "", "", bmlmafiamem.NotiMttrListReply{}
	}

	var notiMttrListReply bmlmafiamem.NotiMttrListReply

	offset := (pNotiMttrListReq.PageNo - 1) * pNotiMttrListReq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pNotiMttrListReq.PageNo, PageSize: pNotiMttrListReq.Pagerecnum, Sort: "nm.regdt DESC"}
	db.Table("noti_mttr nm").Count(&pageInfo.TotalRows)

	dbNotiMttrList := db.Scopes(utility.Paginate(&pageInfo))
	dbNotiMttrList = dbNotiMttrList.Select("nm.noti_no, nm.noti_ctt, nm.regdt, IF(DATEDIFF(?, nm.regdt) <= 3, 'Y', 'N') as 'newNoti'", srvrTime).Table("noti_mttr nm")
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
func NotiMttrInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiMttrInfoReq *bmlmafiamem.NotiMttrInfoReq) (bool, string, string, bmlmafiamem.NotiMttrInfoReply) {

	var notiMttrInfoReply bmlmafiamem.NotiMttrInfoReply

	dbNotiMttrInfo := db.Select("nm.noti_ctt").Table("noti_mttr nm").Where("nm.noti_no = ?", pNotiMttrInfoReq.NotiNo)
	dbNotiMttrInfo = dbNotiMttrInfo.Scan(&notiMttrInfoReply.NotiCtt)
	row := dbNotiMttrInfo.Row()

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfoInq-->Row", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiamem.NotiMttrInfoReply{}
	}

	err := row.Scan(&notiMttrInfoReply.NotiCtt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfoInq-->Scan", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiamem.NotiMttrInfoReply{}
	}

	return true, "", "", notiMttrInfoReply
}

// FaqCtgrListInq : 카테고리목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FaqCtgrListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCtgrListReq *bmlmafiamem.CtgrListReq) (bool, string, string, bmlmafiamem.CtgrListReply) {

	var ctgrListReply bmlmafiamem.CtgrListReply

	dbCtgrList := db.Select("fi.faq_no, fi.title").Table("faq_info fi").Where("fi.faq_dv_cd = 'CR00100001'").Order("fi.srt_seq asc")
	dbCtgrList = dbCtgrList.Scan(&ctgrListReply.FaqCtgrList)

	if dbCtgrList.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbCtgrList-->ReadyForReturn", dbCtgrList.Error.Error())
		return false, "", "", bmlmafiamem.CtgrListReply{}
	}

	return true, "", "", ctgrListReply
}

// FaqListInq : 카테고리별FAQ목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FaqListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFaqCtgrListReq *bmlmafiamem.FaqCtgrListReq) (bool, string, string, bmlmafiamem.FaqCtgrListReply) {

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

// FaqInfoInq : FAQ정보조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func FaqInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFaqCtgrInfoIReq *bmlmafiamem.FaqCtgrInfoReq) (bool, string, string, bmlmafiamem.FaqCtgrInfoReply) {

	var faqCtgrInfoReply bmlmafiamem.FaqCtgrInfoReply

	dbFaqCtgrInfo := db.Select("fi.ctt").Table("faq_info fi").Where("faq_no = ?", pFaqCtgrInfoIReq.FaqNo)
	row := dbFaqCtgrInfo.Row()

	if dbFaqCtgrInfo.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbFaqCtgrInfo-->ReadyForReturn", dbFaqCtgrInfo.Error.Error())
		return false, "", "", bmlmafiamem.FaqCtgrInfoReply{}
	}

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "FaqCtgrInfoInq-->Row", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, "", "", bmlmafiamem.FaqCtgrInfoReply{}
	}

	err := row.Scan(&faqCtgrInfoReply.FaqCtt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MpagMainInfoInq-->Scan", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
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

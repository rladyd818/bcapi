package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"time"
)

func init() {
}

func bosUnbos(db *gorm.DB, cartNo, mmbNo string) {
	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", mmbNo)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", cartNo)

	if err := dbBsUdBs.Find(&bsUbsCd).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbListInq-->ReadyForReturn", dbBsUdBs.Error.Error())
	}
}

// ApvWatgMmbListInq : 승인대기회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ApvWatgMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pApvWatgMmbListReq *bmlmafiacart.ApvWatgMmbListReq) (bool, string, string, bmlmafiacart.ApvWatgMmbListReply) {

	var apvWatgMmbListReply bmlmafiacart.ApvWatgMmbListReply
	var bsUbsCd bmlmafiacart.BsUnBs

	bosUnbos(db, pApvWatgMmbListReq.CartNo, pApvWatgMmbListReq.MmbNo)
	//dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	//dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	//dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pApvWatgMmbListReq.CartNo)
	//if err := dbBsUdBs.Find(&bsUbsCd).Error; err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbListInq-->ReadyForReturn", dbBsUdBs.Error.Error())
	//	return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
	//}

	// 보스일 경우 승인대기목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.ntry_reqdt ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as cc1", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND cc1.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+pApvWatgMmbListReq.Srchw+"%")
		dbApvWatgMmbList = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList)
		if dbApvWatgMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbListInq-->ReadyForReturn", dbApvWatgMmbList.Error.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbListInq-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiacart.ApvWatgCartMmbList, 0)
		}

		apvWatgMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		apvWatgMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		apvWatgMmbListReply.PageInfo.Page = pageInfo.Page
		apvWatgMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		apvWatgMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", apvWatgMmbListReply

		// 언더보스일 경우 승인대기목록 조회
	} else if bsUbsCd.UnbsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.ntry_reqdt ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as cc1", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND cc1.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+pApvWatgMmbListReq.Srchw+"%")
		dbApvWatgMmbList = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList)
		if dbApvWatgMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", dbApvWatgMmbList.Error.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ApvWatgMmbList-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if apvWatgMmbListReply.ApvWatgCartMmbList == nil {
			apvWatgMmbListReply.ApvWatgCartMmbList = make([]bmlmafiacart.ApvWatgCartMmbList, 0)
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
func CartMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbListReq *bmlmafiacart.CartMmbListReq) (bool, string, string, bmlmafiacart.CartMmbListReply) {

	var cartMmbListReply bmlmafiacart.CartMmbListReply
	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartMmbListReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 카르텔회원목록조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.cart_mmb_grd_cd ASC, ntry_aprdt DESC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, mnc.cart_mmb_grd_cd, cci.com_cd_nm")
		dbCartMmbList = dbCartMmbList.Table("(?) as cc1", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartMmbListReq.CartNo, "%"+pCartMmbListReq.Srchw+"%")
		dbCartMmbList = dbCartMmbList.Scan(&cartMmbListReply.CartMmbList)
		if dbCartMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", dbCartMmbList.Error.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartMmbList == nil {
			cartMmbListReply.CartMmbList = make([]bmlmafiacart.CartMmbList, 0)
		}

		cartMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartMmbListReply.PageInfo.Page = pageInfo.Page
		cartMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartMmbListReply

		// 언더보스이며 언더보스임명이 되있을 때 카르텔회원목록조회
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.cart_mmb_grd_cd ASC, ntry_aprdt DESC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, mnc.cart_mmb_grd_cd, cci.com_cd_nm")
		dbCartMmbList = dbCartMmbList.Table("(?) as cc1", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbCartMmbList = dbCartMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartMmbListReq.CartNo, "%"+pCartMmbListReq.Srchw+"%")
		dbCartMmbList = dbCartMmbList.Scan(&cartMmbListReply.CartMmbList)
		if dbCartMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", dbCartMmbList.Error.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbListinquiry-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartMmbListReply.CartMmbList == nil {
			cartMmbListReply.CartMmbList = make([]bmlmafiacart.CartMmbList, 0)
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

// CartMmbApv : 카르텔회원승인
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbApv(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvInfoReq *bmlmafiacart.MmbApvInfoReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs
	now := time.Now()

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbApvInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스나 언더보스일 경우 승인대기목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ?
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = ?,
		c.cur_mmb_cnt = cur_mmb_cnt + 1
		`, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo, now)

		if dbMmbApv.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_c	art mnc
		INNER mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ?
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = ?,
		c.cur_mmb_cnt = cur_mmb_cnt + 1
		`, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo, now)

		if dbMmbApv.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", ""
	}
}

// CartMmbApvDel : 카르텔회원승인삭제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbApvDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvDelInfoReq *bmlmafiacart.MmbApvDelInfoReq) (bool, string, string) {

	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 승인대기회원 삭제
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		subQuery1 := db.Select("mi.mmb_reg_id").Table("mmb_info mi").Where("mmb_no = ?", pMmbApvDelInfoReq.ApvMmbNo)
		subQuery2 := db.Select("c.cart_reg_id").Table("cart c").Where("c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
		dbMmbApvDel := db.Where("mmb_reg_id = (?) AND cart_reg_id = (?) AND cart_ntry_st_cd = 'CA00300001'", subQuery1, subQuery2).Delete(dbmlmafiacart.MmbNtryCart{})

		//에러
		if dbMmbApvDel.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApvDel-->Delete", dbMmbApvDel.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		//	언더보스일 경우 승인대기회원 삭제
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		subQuery1 := db.Select("mi.mmb_reg_id").Table("mmb_info mi").Where("mmb_no = ?", pMmbApvDelInfoReq.ApvMmbNo)
		subQuery2 := db.Select("c.cart_reg_id").Table("cart c").Where("c.cart_no = ?", pMmbApvDelInfoReq.CartNo)
		dbMmbApvDel := db.Where("mmb_reg_id = (?) AND cart_reg_id = (?) AND cart_ntry_st_cd = 'CA00300001'", subQuery1, subQuery2).Delete(dbmlmafiacart.MmbNtryCart{})

		//에러
		if dbMmbApvDel.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApvDel-->Delete", dbMmbApvDel.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}

// CartMmbStop : 카르텔회원정지
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbStop(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbStopInfoReq *bmlmafiacart.MmbStopInfoReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs
	now := time.Now()
	var endDt time.Time

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbStopInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 해당 회원정지
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		switch pMmbStopInfoReq.CartStopTrmCd {
		case "CA01600001":
			endDt = now.AddDate(0, 0, 7)
		case "CA01600002":
			endDt = now.AddDate(0, 0, 15)
		case "CA01600003":
			endDt = now.AddDate(0, 0, 30)
		}

		dbMmbStop := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ? AND mnc.cart_ntry_st_cd = 'CA00300004'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300005',
		mnc.stop_strdt = ?,
		mnc.stop_enddt = ?
		`, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo, now, endDt)

		if dbMmbStop.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbStop-->Exec", dbMmbStop.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 해당회원 정지
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		switch pMmbStopInfoReq.CartStopTrmCd {
		case "CA01600001":
			endDt = now.AddDate(0, 0, 7)
		case "CA01600002":
			endDt = now.AddDate(0, 0, 15)
		case "CA01600003":
			endDt = now.AddDate(0, 0, 30)
		}
		dbMmbStop := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ? AND mnc.cart_ntry_st_cd = 'CA00300004'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300005',
		mnc.stop_strdt = ?,
		mnc.stop_enddt = ?

		`, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo, now, endDt)

		if dbMmbStop.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbStop-->Exec", dbMmbStop.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권합이 없습니다"
	}
}

// CartMmbCmplsWtddt : 카르텔회원강제탈퇴
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbCmplsWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbCmplsWtddtInfoReq *bmlmafiacart.MmbCmplsWtddtInfoReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pMmbCmplsWtddtInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 해당 회원강제탈퇴
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300007',
		c.cur_mmb_cnt = cur_mmb_cnt - 1
		WHERE mi.mmb_no = ?
		`, pMmbCmplsWtddtInfoReq.CartNo, pMmbCmplsWtddtInfoReq.WtddtMmbNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbCmplsWtddt-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 해당 회원강제탈퇴
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300007',
		c.cur_mmb_cnt = cur_mmb_cnt - 1
		WHERE mi.mmb_no = ?
		`, pMmbCmplsWtddtInfoReq.CartNo, pMmbCmplsWtddtInfoReq.WtddtMmbNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbCmplsWtddt-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}

// CartStopMmbListInq : 카르텔정지회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartStopMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartStopMmbListReq *bmlmafiacart.CartStopMmbListReq) (bool, string, string, bmlmafiacart.CartStopMmbListReply) {
	var cartStopMmbListReply bmlmafiacart.CartStopMmbListReply
	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartStopMmbListReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 정지회원목록 조회
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		offset := (pCartStopMmbListReq.PageNo - 1) * pCartStopMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartStopMmbListReq.PageNo, PageSize: pCartStopMmbListReq.Pagerecnum, Sort: "d_day ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'").Where("c.cart_no = ?", pCartStopMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbStopMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbStopMmbList = dbStopMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm, DATEDIFF(mnc.stop_enddt, NOW()) AS d_day")
		dbStopMmbList = dbStopMmbList.Table("(?) as cc1", subQuery)
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartStopMmbListReq.CartNo, "%"+pCartStopMmbListReq.Srchw+"%")
		dbStopMmbList = dbStopMmbList.Scan(&cartStopMmbListReply.CartStopMmbList)
		if dbStopMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartStopMmbListInq-->ReadyForReturn", dbStopMmbList.Error.Error())
			return false, "", "", bmlmafiacart.CartStopMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartStopMmbListInq-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartStopMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartStopMmbListReply.CartStopMmbList == nil {
			cartStopMmbListReply.CartStopMmbList = make([]bmlmafiacart.CartStopMmbList, 0)
		}

		cartStopMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartStopMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartStopMmbListReply.PageInfo.Page = pageInfo.Page
		cartStopMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartStopMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartStopMmbListReply

	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		offset := (pCartStopMmbListReq.PageNo - 1) * pCartStopMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartStopMmbListReq.PageNo, PageSize: pCartStopMmbListReq.Pagerecnum, Sort: "d_day ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartStopMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbStopMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbStopMmbList = dbStopMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm, DATEDIFF(mnc.stop_enddt, NOW()) AS d_day")
		dbStopMmbList = dbStopMmbList.Table("(?) as cc1", subQuery)
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbStopMmbList = dbStopMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ? AND cc1.nick LIKE ?", pCartStopMmbListReq.CartNo, "%"+pCartStopMmbListReq.Srchw+"%")
		dbStopMmbList = dbStopMmbList.Scan(&cartStopMmbListReply.CartStopMmbList)
		if dbStopMmbList.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartStopMmbListInq-->ReadyForReturn", dbStopMmbList.Error.Error())
			return false, "", "", bmlmafiacart.CartStopMmbListReply{}
		}

		if err := pageInfo.ReadyForReturn(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartStopMmbListInq-->ReadyForReturn", err.Error())
			return false, "", "", bmlmafiacart.CartStopMmbListReply{}
		}

		// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
		if cartStopMmbListReply.CartStopMmbList == nil {
			cartStopMmbListReply.CartStopMmbList = make([]bmlmafiacart.CartStopMmbList, 0)
		}

		cartStopMmbListReply.PageInfo.BefPage = pageInfo.PrevPage
		cartStopMmbListReply.PageInfo.NextPage = pageInfo.NextPage
		cartStopMmbListReply.PageInfo.Page = pageInfo.Page
		cartStopMmbListReply.PageInfo.TotPageCnt = pageInfo.TotalPages
		cartStopMmbListReply.PageInfo.TotRecCnt = pageInfo.TotalRows

		return true, "", "", cartStopMmbListReply

	} else {

		return false, "", "권한이 없습니다", cartStopMmbListReply
	}

}

// CartStopMmbRls : 카르텔정지회원해제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartStopMmbRls(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartMmbStopRlsReq *bmlmafiacart.CartMmbStopRlsReq) (bool, string, string) {
	var bsUbsCd bmlmafiacart.BsUnBs
	now := time.Now()

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartMmbStopRlsReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우 정지해제
	if bsUbsCd.BsUnBsSt == "CA00400001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.stop_reledt = ?
		WHERE mi.mmb_no = ?
		`, pCartMmbStopRlsReq.CartNo, now, pCartMmbStopRlsReq.RlsMmbNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "StopMmbRls-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 정지해제
	} else if bsUbsCd.BsUnBsSt == "CA00400002" && bsUbsCd.UnbsSt == "CA00500001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'
		INNER JOIN cart c on c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.stop_reledt = ?
		WHERE mi.mmb_no = ?
		`, pCartMmbStopRlsReq.CartNo, now, pCartMmbStopRlsReq.RlsMmbNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "StopMmbRls-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}

//// CartComentNotcSettp : 카르텔댓글알림설정/해제   일단 냅두기
//// @Summary :
//// @Description :
//// @Param db *gorm.DB,
//// @Return bool, string, string
//func CartComentNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartComentNotcReq *bmlmafiacart.CartComentNotcReq) (bool, string, string) {
//
//	// 요청으로 들어온 등록해제여부 값 체크
//	regRlsYn := strings.ToUpper(pCartComentNotcReq.ComentNotcYn)
//	switch regRlsYn {
//	case "Y", "N":
//	default:
//		utility.PrintLog(bcncommon.SystemLogError, "CartComentNotcSettp-->Update", "'ComentNotcYn' is not Y or N")
//		return false, "", "요청이 올바르지 않습니다."
//	}
//
//	dbCartComentNotcSettp := db.Exec(`
//		UPDATE mmb_ntry_cart mnc
//		INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
//		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ?
//		SET
//		mnc.coment_notc_yn = ?
//		where mi.mmb_no = ? AND mnc.cart_ntry_st_cd = 'CA00300004'
//		`, pCartComentNotcReq.CartNo, pCartComentNotcReq.MmbNo, pCartComentNotcReq.ComentNotcYn, pMmbInfo.MmbNo)
//
//	if dbCartComentNotcSettp.Error != nil {
//		utility.PrintLog(bcncommon.SystemLogError, "CartComentNotcSettp-->Exec", dbCartComentNotcSettp.Error.Error())
//		return false, "", ""
//	}
//
//	return true, "", ""
//}

// CartWtddt : 카르텔탈퇴
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartWtddtInfoReq *bmlmafiacart.CartWtddtInfoReq) (bool, string, string) {
	now := time.Now()

	dbCartWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?
		INNER JOIN mmb_info mi ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_no = ?
		SET
		mnc.cart_ntry_st_cd = 'CA00300006',
		c.cur_mmb_cnt = cur_mmb_cnt - 1
		mnc.wtddt = ?
		WHERE mi.mmb_no = ? AND mnc.cart_ntry_st_cd = 'CA00300004'
		`, pCartWtddtInfoReq.CartNo, pCartWtddtInfoReq.MmbNo, now, pMmbInfo.MmbNo)

	if dbCartWtddt.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CartWtddt-->Exec", dbCartWtddt.Error.Error())
		return false, "", "요청이 올바르지 않습니다"
	}

	return true, "", ""
}

// CartClse : 카르텔폐쇄
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartClse(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartClseInfoReq *bmlmafiacart.CartClseInfoReq) (bool, string, string) {

	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", pMmbInfo.MmbRegId)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", pCartClseInfoReq.CartNo)
	dbBsUdBs = dbBsUdBs.Scan(&bsUbsCd)

	// 보스일 경우만 카르텔 폐쇄
	if bsUbsCd.BsUnBsSt == "CA00400001" {
		var mmbCount int64

		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?", pCartClseInfoReq.CartNo).Count(&mmbCount)

		if mmbCount == 1 {
			dbCartClse := db.Exec(`
			UPDATE cart c
			INNER JOIN mmb_ntry_cart mnc ON mnc.cart_reg_id = c.cart_reg_id
			INNER JOIN mmb_info mi ON mnc.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_no = ?
			SET c.cart_st_cd = 'CA00100004'
			WHERE c.cart_no = ? AND c.cart_st_cd = 'CA00100002' AND c.cur_mmb_cnt = 1
		`, pCartClseInfoReq.MmbNo, pCartClseInfoReq.CartNo)

			if dbCartClse.Error != nil {
				utility.PrintLog(bcncommon.SystemLogError, "CartClse-->Exec", dbCartClse.Error.Error())
				return false, "", ""
			}
			return true, "", ""

		} else if mmbCount > 1 {

			return false, "", "카르텔 내 멤버가 존재합니다"
		}
	}
	return false, "", "권한이 없습니다."
}

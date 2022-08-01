package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strings"
	"time"
)

func init() {
}

// 보스/언더보스 코드 + (언더보스임명상태)
func bosUnbos(db *gorm.DB, cartNo, mmbNo string) (bmlmafiacart.BsUnBs, error) {
	var bsUbsCd bmlmafiacart.BsUnBs

	dbBsUdBs := db.Select("mnc.cart_mmb_grd_cd, mnc.undbos_appott_st_cd").Table("mmb_info mi")
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN mmb_ntry_cart mnc ON mi.mmb_reg_id = mnc.mmb_reg_id AND mi.mmb_reg_id = ? AND mnc.cart_ntry_st_cd = 'CA00300004'", mmbNo)
	dbBsUdBs = dbBsUdBs.Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002' AND c.cart_no = ?", cartNo)

	if err := dbBsUdBs.Find(&bsUbsCd).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", dbBsUdBs.Error.Error())
		return bsUbsCd, err
	}

	return bsUbsCd, nil
}

// 카르텔 회원관리 여부
func mmbMgntYn(db *gorm.DB, cartNo string) (bmlmafiacart.MmbMgnt, error) {
	var mmbMgnt bmlmafiacart.MmbMgnt

	subQuery := db.Select("cart_reg_id").Table("cart").Where("cart_no = ?", cartNo)
	dbMmbMgnt := db.Select("mmb_mgnt_yn").Table("cart_auth_info").Where("cart_reg_id = (?)", subQuery)

	if err := dbMmbMgnt.Find(&mmbMgnt).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "mmbMgntYn-->ReadyForReturn", dbMmbMgnt.Error.Error())
		return mmbMgnt, err
	}

	return mmbMgnt, nil
}

// ApvWatgMmbListInq : 승인대기회원목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func ApvWatgMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pApvWatgMmbListReq *bmlmafiacart.ApvWatgMmbListReq) (bool, string, string, bmlmafiacart.ApvWatgMmbListReply) {

	var apvWatgMmbListReply bmlmafiacart.ApvWatgMmbListReply

	resp, err := bosUnbos(db, pApvWatgMmbListReq.CartNo, pApvWatgMmbListReq.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiacart.ApvWatgMmbListReply{}
	}

	// 보스일 경우 승인대기목록 조회
	if resp.BsUnBsSt == "CA00400001" {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.ntry_reqdt ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as cc1", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nci.img_resol_cd = '001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN mmb_ntry_cart mnc ON cc1.mmb_reg_id = mnc.mmb_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN com_cd_info cci ON cci.com_cd = mnc.cart_mmb_grd_cd")
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("INNER JOIN cart c ON mnc.cart_reg_id = c.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
		dbApvWatgMmbList = dbApvWatgMmbList.Where("c.cart_no = ? AND cc1.nick LIKE ?", pApvWatgMmbListReq.CartNo, "%"+pApvWatgMmbListReq.Srchw+"%")
		dbApvWatgMmbList = dbApvWatgMmbList.Scan(&apvWatgMmbListReply.ApvWatgCartMmbList)
		// 이것도 에러처리가 확실한지 확인이 필요함
		if err := dbApvWatgMmbList.Error; err != nil {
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
	} else if resp.BsUnBsSt == "CA00400002" && resp.UnbsSt == "CA00500001" {

		offset := (pApvWatgMmbListReq.PageNo - 1) * pApvWatgMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pApvWatgMmbListReq.PageNo, PageSize: pApvWatgMmbListReq.Pagerecnum, Sort: "mnc.ntry_reqdt ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300001'").Where("c.cart_no = ?", pApvWatgMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbApvWatgMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbApvWatgMmbList = dbApvWatgMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm")
		dbApvWatgMmbList = dbApvWatgMmbList.Table("(?) as cc1", subQuery)
		dbApvWatgMmbList = dbApvWatgMmbList.Joins("LEFT OUTER nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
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

	resp, err := bosUnbos(db, pCartMmbListReq.CartNo, pCartMmbListReq.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiacart.CartMmbListReply{}
	}

	// 보스일 경우 카르텔회원목록조회
	if resp.BsUnBsSt == "CA00400001" {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.cart_mmb_grd_cd ASC, ntry_aprdt DESC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, mnc.cart_mmb_grd_cd, cci.com_cd_nm")
		dbCartMmbList = dbCartMmbList.Table("(?) as cc1", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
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
	} else if resp.BsUnBsSt == "CA00400002" && resp.UnbsSt == "CA00500001" {

		offset := (pCartMmbListReq.PageNo - 1) * pCartMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartMmbListReq.PageNo, PageSize: pCartMmbListReq.Pagerecnum, Sort: "mnc.cart_mmb_grd_cd ASC, ntry_aprdt DESC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("LEFT OUTER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbCartMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbCartMmbList = dbCartMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, mnc.cart_mmb_grd_cd, cci.com_cd_nm")
		dbCartMmbList = dbCartMmbList.Table("(?) as cc1", subQuery)
		dbCartMmbList = dbCartMmbList.Joins("LEFT OUTER nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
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

	var (
		MmbGrdCd string
	)

	// 현재 회원등급코드
	dbMmbGrdCd := db.Select("mmb_grd_cd").Table("mmb_info").Where("mmb_no = ?", pMmbApvInfoReq.ApvMmbNo).Find(&MmbGrdCd)
	if dbMmbGrdCd.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbMmbGrdCd-->Select", dbMmbGrdCd.Error.Error())
		return false, "", ""
	}

	resp, err := bosUnbos(db, pMmbApvInfoReq.CartNo, pMmbApvInfoReq.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스일경우 회원승인
	if resp.BsUnBsSt == "CA00400001" {

		dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = NOW(),
		mnc.cart_mmb_grd_cd = ?
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, MmbGrdCd, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo)

		if dbMmbApv.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
			return false, "", ""
		}

		dbCartMmbCnt := db.Exec(`
		UPDATE cart c
		SET
		c.cur_mmb_cnt = c.cur_mmb_cnt + 1
		WHERE c.cart_no = ?
		`, pMmbApvInfoReq.CartNo)

		if dbCartMmbCnt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbCnt-->Exec", dbCartMmbCnt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 회원승인
	} else if resp.BsUnBsSt == "CA00400002" && resp.UnbsSt == "CA00500001" {

		dbMmbApv := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.ntry_aprdt = NOW(),
		mnc.cart_mmb_grd_cd = ?
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, MmbGrdCd, pMmbApvInfoReq.ApvMmbNo, pMmbApvInfoReq.CartNo)

		if dbMmbApv.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->Exec", dbMmbApv.Error.Error())
			return false, "", ""
		}

		dbCartMmbCnt := db.Exec(`
		UPDATE cart c
		SET
		c.cur_mmb_cnt = cur_mmb_cnt + 1
		WHERE c.cart_no = ?
		`, pMmbApvInfoReq.CartNo)

		if dbCartMmbCnt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbCnt-->Exec", dbCartMmbCnt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}

// CartMmbApvDel : 카르텔회원승인삭제
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartMmbApvDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbApvDelInfoReq *bmlmafiacart.MmbApvDelInfoReq) (bool, string, string) {

	resp, err := bosUnbos(db, pMmbApvDelInfoReq.CartNo, pMmbApvDelInfoReq.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스일 경우 승인대기회원 삭제
	if resp.BsUnBsSt == "CA00400001" {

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
	} else if resp.BsUnBsSt == "CA00400002" && resp.UnbsSt == "CA00500001" {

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

	var (
		endDt  time.Time
		dayNum int = 0
	)

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "MmbApv-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011)
		return false, "", bcnmafiacommon.E000800011Msg
	}

	// 정지 기간
	switch pMmbStopInfoReq.CartStopTrmCd {
	case "CA01600001":
		dayNum = 7
	case "CA01600002":
		dayNum = 15
	case "CA01600003":
		dayNum = 30
	default:
		return false, "", ""
	}

	// 정지 만료일
	endDt = srvrTime.AddDate(0, 0, dayNum)

	resp, err := bosUnbos(db, pMmbStopInfoReq.CartNo, pMmbStopInfoReq.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스일 경우 해당 회원정지
	if resp.BsUnBsSt == "CA00400001" {

		dbMmbStop := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300005',
		mnc.stop_strdt = ?,
		mnc.stop_enddt = ?
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, srvrTime, endDt, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo)

		if dbMmbStop.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbStop-->Exec", dbMmbStop.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 해당회원 정지
	} else if resp.BsUnBsSt == "CA00400002" && resp.UnbsSt == "CA00500001" {

		dbMmbStop := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300005',
		mnc.stop_strdt = ?,
		mnc.stop_enddt = ?
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, srvrTime, endDt, pMmbStopInfoReq.StopMmbNo, pMmbStopInfoReq.CartNo)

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

	resp, err := bosUnbos(db, pMmbCmplsWtddtInfoReq.CartNo, pMmbCmplsWtddtInfoReq.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스일 경우 해당 회원강제탈퇴
	if resp.BsUnBsSt == "CA00400001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300007'
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, pMmbCmplsWtddtInfoReq.WtddtMmbNo, pMmbCmplsWtddtInfoReq.CartNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbCmplsWtddt-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		dbCartMmbCnt := db.Exec(`
		UPDATE cart c
		SET
		c.cur_mmb_cnt = cur_mmb_cnt - 1
		WHERE c.cart_no = ?
		`, pMmbCmplsWtddtInfoReq.CartNo)

		if dbCartMmbCnt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbCnt-->Exec", dbCartMmbCnt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 해당 회원강제탈퇴
	} else if resp.BsUnBsSt == "CA00400002" && resp.UnbsSt == "CA00500001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300007'
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, pMmbCmplsWtddtInfoReq.WtddtMmbNo, pMmbCmplsWtddtInfoReq.CartNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbCmplsWtddt-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		dbCartMmbCnt := db.Exec(`
		UPDATE cart c
		SET
		c.cur_mmb_cnt = cur_mmb_cnt - 1
		WHERE c.cart_no = ?
		`, pMmbCmplsWtddtInfoReq.CartNo)

		if dbCartMmbCnt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartMmbCnt-->Exec", dbCartMmbCnt.Error.Error())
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

	resp, err := bosUnbos(db, pCartStopMmbListReq.CartNo, pCartStopMmbListReq.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiacart.CartStopMmbListReply{}
	}

	// 보스일 경우 정지회원목록 조회
	if resp.BsUnBsSt == "CA00400001" {

		offset := (pCartStopMmbListReq.PageNo - 1) * pCartStopMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartStopMmbListReq.PageNo, PageSize: pCartStopMmbListReq.Pagerecnum, Sort: "d_day ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300005'").Where("c.cart_no = ?", pCartStopMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbStopMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbStopMmbList = dbStopMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm, DATEDIFF(mnc.stop_enddt, NOW()) AS d_day")
		dbStopMmbList = dbStopMmbList.Table("(?) as cc1", subQuery)
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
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

	} else if resp.BsUnBsSt == "CA00400002" && resp.UnbsSt == "CA00500001" {

		offset := (pCartStopMmbListReq.PageNo - 1) * pCartStopMmbListReq.Pagerecnum

		pageInfo := utility.Pagination{Offset: offset, Page: pCartStopMmbListReq.PageNo, PageSize: pCartStopMmbListReq.Pagerecnum, Sort: "d_day ASC"}
		db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON mnc.mmb_reg_id = c.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'").Where("c.cart_no = ?", pCartStopMmbListReq.CartNo).Count(&pageInfo.TotalRows)

		subQuery := db.Select("mi.mmb_reg_id, mi.mmb_no, mi.nick, mi.prof_nft_crd_reg_id").Table("mmb_info mi").Where("mi.mmb_st_cd = 'MB00500005'")
		dbStopMmbList := db.Scopes(utility.Paginate(&pageInfo))
		dbStopMmbList = dbStopMmbList.Select("cc1.mmb_no, nci.img_logic_path, cc1.nick, cci.com_cd_nm, DATEDIFF(mnc.stop_enddt, NOW()) AS d_day")
		dbStopMmbList = dbStopMmbList.Table("(?) as cc1", subQuery)
		dbStopMmbList = dbStopMmbList.Joins("LEFT OUTER JOIN nft_crd nc ON cc1.prof_nft_crd_reg_id = nc.nft_crd_reg_id AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005') AND nc.nft_crd_dv_cd = 'NF00100001'")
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

	resp, err := bosUnbos(db, pCartMmbStopRlsReq.CartNo, pCartMmbStopRlsReq.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스일 경우 정지해제
	if resp.BsUnBsSt == "CA00400001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.stop_reledt = NOW()
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, pCartMmbStopRlsReq.RlsMmbNo, pCartMmbStopRlsReq.CartNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "StopMmbRls-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

		// 언더보스일 경우 정지해제
	} else if resp.BsUnBsSt == "CA00400002" && resp.UnbsSt == "CA00500001" {

		dbMmbCmplsWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300004',
		mnc.stop_reledt = NOW()
		WHERE mnc.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)
		`, pCartMmbStopRlsReq.RlsMmbNo, pCartMmbStopRlsReq.CartNo)

		if dbMmbCmplsWtddt.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "StopMmbRls-->Exec", dbMmbCmplsWtddt.Error.Error())
			return false, "", ""
		}

		return true, "", ""

	} else {

		return false, "", "권한이 없습니다"
	}
}

// CartWtddt : 카르텔탈퇴
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartWtddt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartWtddtInfoReq *bmlmafiacart.CartWtddtInfoReq) (bool, string, string) {

	dbCartWtddt := db.Exec(`
		UPDATE mmb_ntry_cart mnc
		SET
		mnc.cart_ntry_st_cd = 'CA00300006',
		mnc.wtddt = NOW()
		WHERE mnc.mmb_reg_id = ? AND mnc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?) AND mnc.cart_ntry_st_cd = 'CA00300004'
		`, pMmbInfo.MmbRegId, pCartWtddtInfoReq.CartNo)

	if dbCartWtddt.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CartWtddt-->Exec", dbCartWtddt.Error.Error())
		return false, "", "요청이 올바르지 않습니다"
	}

	dbCartMmbCnt := db.Exec(`
		UPDATE cart c
		SET
		c.cur_mmb_cnt = cur_mmb_cnt - 1
		WHERE c.cart_no = ?
		`, pCartWtddtInfoReq.CartNo)

	if dbCartMmbCnt.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CartMmbCnt-->Exec", dbCartMmbCnt.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// CartClse : 카르텔폐쇄
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartClse(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartClseInfoReq *bmlmafiacart.CartClseInfoReq) (bool, string, string) {

	resp, err := bosUnbos(db, pCartClseInfoReq.CartNo, pCartClseInfoReq.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	// 보스일 경우만 카르텔 폐쇄
	if resp.BsUnBsSt == "CA00400001" {
		var mmbCount int64

		//db.Select("mnc.mmb_reg_id").Table("mmb_ntry_cart mnc").Joins("INNER JOIN cart c ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ?", pCartClseInfoReq.CartNo).Count(&mmbCount)
		db.Select("cur_mmb_cnt").Table("cart").Where("cart_no = ?", pCartClseInfoReq.CartNo).Find(&mmbCount)

		if mmbCount == 1 {
			dbCartClse := db.Exec(`
			UPDATE cart c
			SET c.cart_st_cd = 'CA00100004'
			WHERE c.cart_no = ? AND c.cart_st_cd = 'CA00100002'
		`, pCartClseInfoReq.CartNo)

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

// CartChg : 카르텔수정
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartChgInfoReq *bmlmafiacart.CartChgInfoReq) (bool, string, string) {

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "CartChg-->GetSrvrTime")
		return false, "", ""
	}

	// 알림여부
	ntryApvYn := strings.ToUpper(strings.TrimSpace(pCartChgInfoReq.NtryApvYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(ntryApvYn, "Y") != 0 && strings.Compare(ntryApvYn, "N") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "CartChg-->Update", "'ntryApvYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다."
	}

	resp, err := bosUnbos(db, pCartChgInfoReq.CartNo, pCartChgInfoReq.MmbNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bosUnbos-->ReadyForReturn", err.Error())
		return false, "", ""
	}

	if resp.BsUnBsSt == "CA00400001" {

		// 카르텔이름, 카르텔설명, 가입승인여부, 수정일, 수정자 업데이트
		//subquery := db.Select("ci.img_logic_path").Table("cart c").Joins("INNER JOIN cart_img ci ON c.cart_reg_id = ci.cart_reg_id AND c.cart_no = ?").Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd = 'NF00100001' AND nft_crd_st_cd = 'NF00300004'", pProfInfoSaveReq.NftCrdNo, pMmbInfo.MmbRegId)
		dbCartChg := tx.Table("cart").Where("cart_no = ?", pCartChgInfoReq.CartNo)
		dbCartChg = dbCartChg.Updates(map[string]interface{}{
			"cart_nm":       pCartChgInfoReq.CartNm,
			"cart_destn":    pCartChgInfoReq.CartDestn,
			"ntry_apv_yn":   pCartChgInfoReq.NtryApvYn,
			"cncrn_sphr_cd": pCartChgInfoReq.CncrnSphrCd,
			"moddt":         srvrTime,
			"modifr":        pMmbInfo.Nick,
		})
		// 에러
		if dbCartChg.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CartChg-->Update", dbCartChg.Error.Error())
			return false, "", ""
		}

		// 카르텔 이미지 업데이트
		subQuery2 := db.Select("cart_reg_id").Table("cart").Where("cart_no = ?", pCartChgInfoReq.CartNo)
		dbCrtImgSett := tx.Table("cart_img").Where("cart_reg_id = (?)", subQuery2).Update("img_logic_path", pCartChgInfoReq.CartImgUrl)

		// 에러
		if dbCrtImgSett.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "CrtImgSett-->Update", dbCrtImgSett.Error.Error())
			return false, "", ""
		}

	} else {

		return false, "", "권한이 없습니다"
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

// CartNtryApvCnfm : 카르텔가입승인확인
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func CartNtryApvCnfm(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNtryApvInfoReq *bmlmafiacart.CartNtryApvInfoReq) (bool, string, string, bmlmafiacart.CartNtryApvInfoReply) {
	var (
		cartNtryApvInfoReply bmlmafiacart.CartNtryApvInfoReply
		cntApvWatgMmb        int64
		ntryApvYn            string
	)

	// 요청으로 들어온 등록해제여부 값 체크
	if len(strings.TrimSpace(pCartNtryApvInfoReq.NtryApvYn)) == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "CartNtryApvCnfm-->Update", "'StkNotcYn' is not Y or N")
		return false, "", "요청이 올바르지 않습니다.", bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 가입대기인원 cnt - cntApvWatgMmb
	dbCntApvWatgMmb := db.Select("mnc.mmb_reg_id").Table("cart c").Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_no = ? AND mnc.cart_ntry_st_cd = 'CA00300001'", pCartNtryApvInfoReq.CartNo).Count(&cntApvWatgMmb)

	if dbCntApvWatgMmb.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbCntApvWatgMmb-->Select", dbCntApvWatgMmb.Error.Error())
		return false, "", "", bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 카르텔 현재 가입승인여부 - ntryApvYn
	dbNtryApvYn := db.Select("ntry_apv_yn").Table("cart").Where("cart_no = ?", pCartNtryApvInfoReq.CartNo).Find(&ntryApvYn)

	if dbNtryApvYn.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "dbNtryApvYn-->Select", dbNtryApvYn.Error.Error())
		return false, "", "", bmlmafiacart.CartNtryApvInfoReply{}
	}

	// 현재가입승인여부에 따른 결과
	switch ntryApvYn {
	case "Y":
		// 가입대기인원이 없을 때
		if cntApvWatgMmb == 0 {

			res := bmlmafiacart.CartNtryApvInfoReply{
				NtryApvChgYn:      pCartNtryApvInfoReq.NtryApvYn,
				NtryApvChgCnfmMsg: "",
			}

			return true, "", "", res

			// 가입대기인원이 있을 때
		} else if cntApvWatgMmb > 0 {
			if pCartNtryApvInfoReq.NtryApvYn == "Y" {

				res := bmlmafiacart.CartNtryApvInfoReply{
					NtryApvChgYn:      "Y",
					NtryApvChgCnfmMsg: "가입대기중인 회원이 없습니다",
				}

				return true, "", "", res

			} else if pCartNtryApvInfoReq.NtryApvYn == "N" {

				res := bmlmafiacart.CartNtryApvInfoReply{
					NtryApvChgYn:      "Y",
					NtryApvChgCnfmMsg: "가입대기중인 회원이 있습니다",
				}

				return true, "", "", res
			}
		}
	case "N":

		res := bmlmafiacart.CartNtryApvInfoReply{
			NtryApvChgYn:      pCartNtryApvInfoReq.NtryApvYn,
			NtryApvChgCnfmMsg: "",
		}

		return true, "", "", res

	}
	return true, "", "", cartNtryApvInfoReply
}

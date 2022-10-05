package bizmafiamngservice

import (
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngmem "bcapi/com/bizmodels/mafiamng/mngmem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strings"
)

func init() {
}

// MmbMgntMmbFrndListInq : W-MNG-MEM-07-001 회원 관리 회원 친구 목록 조회 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbFrndListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntMmbFrndListReply
func MmbMgntMmbFrndListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbFrndListReq) (bool, string, string, bmlmafiamngmem.MmbMgntMmbFrndListReply) {
	var (
		resp bmlmafiamngmem.MmbMgntMmbFrndListReply
	)

	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	d1 := db.Select(`
		mi.mmb_no,
		mi.nick,
		cc1.com_cd_nm AS mmb_st_nm,
		cc2.com_cd_nm AS mmb_grd_nm,
		mf.notc_yn,
		mi.ntrydt,
		mi.wtddt
	`)
	d1 = d1.Table("mmb_info mi")
	d1 = d1.Joins("INNER JOIN mmb_frnd mf ON mf.mmb_frnd_reg_id = mi.mmb_reg_id AND mf.mmb_reg_id = (SELECT mi2.mmb_reg_id FROM mmb_info mi2 WHERE mi2.mmb_no = ?)", pRequest.MmbNo)
	d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
	d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' and use_yn = 'Y') cc2 ON cc2.com_cd = mi.mmb_grd_cd")
	d1 = d1.Where(" mi.ntrydt > DATE(IF(? = '', '2022-09-01', ?)) AND mi.ntrydt <= DATE(IF(? = '', ?, ?)) AND mi.nick LIKE ?", pRequest.NtrydtSrchStrdt, pRequest.NtrydtSrchStrdt, pRequest.NtrydtSrchEnddt, srvrTime, pRequest.NtrydtSrchEnddt, "%"+strings.TrimSpace(pRequest.MmbNm)+"%")

	err := d1.Scan(&resp.MmbFrndList).Error
	if err != nil {
		//utility.PrintLog(bcncommon.SystemLogError, "BosListInq-->bosList-->Scan", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, "", err.Error())
		return false, "", "", bmlmafiamngmem.MmbMgntMmbFrndListReply{}
	}

	return true, "", "", resp
}

// MmbMgntBlkFrndListInq : W-MNG-MEM-07-002 회원 관리 차단 친구 목록 조회 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBlkFrndListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntBlkFrndListReply
func MmbMgntBlkFrndListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBlkFrndListReq) (bool, string, string, bmlmafiamngmem.MmbMgntBlkFrndListReply) {
	var (
		resp bmlmafiamngmem.MmbMgntBlkFrndListReply
	)

	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	d1 := db.Select(`
		mi.mmb_no,
		mi.nick,
		cc1.com_cd_nm AS mmb_st_nm,
		cc2.com_cd_nm AS mmb_grd_nm,
		mi.act_info_rlse_yn,
		mb.blkfrddt,
		mi.ntrydt,
		mi.wtddt
	`)
	d1 = d1.Table("mmb_info mi")
	d1 = d1.Joins("INNER JOIN mmb_blk mb oN mb.blk_mmb_reg_id = mi.mmb_reg_id AND mb.mmb_reg_id = (SELECT mi2.mmb_reg_id FROM mmb_info mi2 WHERE mi2.mmb_no = ?)", pRequest.MmbNo)
	d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
	d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.mmb_grd_cd")
	d1 = d1.Where("mb.blkfrddt > DATE(IF(? = '', '2022-09-01', ?)) AND mb.blkfrddt <= DATE(IF(? = '', ?, ?)) AND mi.nick LIKE ?", pRequest.BlkfrddtSrchStrdt, pRequest.BlkfrddtSrchStrdt, pRequest.BlkfrddtSrchEnddt, srvrTime, pRequest.BlkfrddtSrchEnddt, "%"+strings.TrimSpace(pRequest.MmbNm)+"%")

	err := d1.Scan(&resp.MmbBlkFrndList).Error
	if err != nil {
		//utility.PrintLog(bcncommon.SystemLogError, "BosListInq-->bosList-->Scan", err.Error())
		//utility.PrintLog(bcncommon.SystemLogError, "", err.Error())
		return false, "", "", bmlmafiamngmem.MmbMgntBlkFrndListReply{}
	}

	return true, "", "", resp
}

// MmbMgntCartFrndIvtnListInq : W-MNG-MEM-07-003 회원 관리 카르텔 친구 초대 목록 조회 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosListReq
// @Return bool, string, string, bmlmafiamngcart.BosListReply
func MmbMgntCartFrndIvtnListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartFrndIvtnListReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartFrndIvtnListReply) {
	var (
		resp bmlmafiamngmem.MmbMgntCartFrndIvtnListReply
	)

	//// 보스 목록 조회(보유 카드 갯수)
	//d1 := db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "mi.ntrydt ASC"))
	//d1 = db.Select(`
	//	mi.mmb_no as mmb_no,
	//	mi.nick as nick,
	//	cc1.com_cd_nm AS mmb_st_cd,
	//	mi.ntrydt as ntrydt,
	//	COUNT(CASE WHEN nc.nft_crd_dv_cd = 'NF00100001' THEN 0 ELSE null END) AS s_crd_cnt,
	//	COUNT(CASE WHEN nc.nft_crd_dv_cd = 'NF00100002' THEN 0 ELSE null END) AS a_crd_cnt
	//`)
	//d1 = d1.Table(`mmb_info mi`)
	//d1 = d1.Joins(`LEFT OUTER JOIN nft_crd nc ON mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id`)
	//d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd`)
	//d1 = d1.Where(`mi.ntrydt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY) AND mi.nick LIKE ?`, pRequest.NtryTrmStrdt, pRequest.NtryTrmEnddt, "%"+strings.TrimSpace(pRequest.MmbNm)+"%")
	//d1 = d1.Group(`mi.mmb_no, mi.nick, cc1.com_cd_nm, mi.ntrydt`)
	//
	//err := d1.Scan(&resp.BosList).Error
	//if err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "BosListInq-->bosList-->Scan", err.Error())
	//	utility.PrintLog(bcncommon.SystemLogError, "", err.Error())
	//	return false, "", "", bmlmafiamngcart.BosListReply{}
	//}

	return true, "", "", resp
}

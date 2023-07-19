package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngmem "bcapi/com/bizmodels/mafiamng/mngmem"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"strings"

	"gorm.io/gorm"
)

func init() {
}

// MmbMgntMmbFrndListInq : W-MNG-MEM-07-001 회원 관리 회원 친구 목록 조회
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

	// 회원친구조회
	d1 := db.Select(`
		mi.mmb_no,
		mi.nick,
		cc1.com_cd_nm AS mmb_st_nm,
		cc2.com_cd_nm AS mmb_grd_nm,
		mf.notc_yn,
		mf.regdt,
		mi.ntrydt,
		mi.wtddt
	`)
	d1 = d1.Table("mmb_info mi")
	d1 = d1.Joins("INNER JOIN mmb_frnd mf ON mf.mmb_frnd_reg_id = mi.mmb_reg_id AND mf.mmb_reg_id = (SELECT mi2.mmb_reg_id FROM mmb_info mi2 WHERE mi2.mmb_no = ?)", pRequest.MmbNo)
	d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
	d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' and use_yn = 'Y') cc2 ON cc2.com_cd = mi.mmb_grd_cd")
	d1 = d1.Where(`mi.nick LIKE ?`, "%"+strings.TrimSpace(pRequest.Nick)+"%")

	if len(pRequest.RegdtSrchStrdt) > 0 && len(pRequest.RegdtSrchEnddt) < 1 {
		d1 = d1.Where(`mf.regdt BETWEEN DATE(?) AND ?`, pRequest.RegdtSrchStrdt, srvrTime)
	} else if len(pRequest.RegdtSrchStrdt) > 0 && len(pRequest.RegdtSrchEnddt) > 0 {
		d1 = d1.Where(`mf.regdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.RegdtSrchStrdt, pRequest.RegdtSrchEnddt)
	}
	d1 = d1.Order(`mi.ntrydt ASC`)

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.MmbFrndList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntMmbFrndListInq-->MmbMgntMmbFrndList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300001, err.Error())
		return false, bcnmafiamngcommon.ME000300001, bcnmafiamngcommon.ME000300001Msg, bmlmafiamngmem.MmbMgntMmbFrndListReply{}
	}

	resp.PageInfo = sp

	// null반환 방지 코드
	if resp.MmbFrndList == nil {
		resp.MmbFrndList = make([]bmlmafiamngmem.MmbFrndList, 0)
	}

	return true, "", "", resp
}

// MmbMgntBlkFrndListInq : W-MNG-MEM-07-002 회원 관리 차단 친구 목록 조회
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

	// 회원차단친구조회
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
	d1 = d1.Where(`mi.nick LIKE ?`, "%"+strings.TrimSpace(pRequest.Nick)+"%")
	d1 = d1.Order(`mb.blkfrddt ASC`)

	if len(pRequest.BlkfrddtSrchStrdt) > 0 && len(pRequest.BlkfrddtSrchEnddt) < 1 {
		d1 = d1.Where(`mb.blkfrddt BETWEEN ? AND ?`, pRequest.BlkfrddtSrchStrdt, srvrTime)
	} else if len(pRequest.BlkfrddtSrchStrdt) > 0 && len(pRequest.BlkfrddtSrchEnddt) > 0 {
		d1 = d1.Where(`mb.blkfrddt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.BlkfrddtSrchStrdt, pRequest.BlkfrddtSrchEnddt)
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.MmbBlkFrndList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntBlkFrndListInq-->MmbMgntBlkFrndList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300002, err.Error())
		return false, bcnmafiamngcommon.ME000300002, bcnmafiamngcommon.ME000300002Msg, bmlmafiamngmem.MmbMgntBlkFrndListReply{}
	}

	resp.PageInfo = sp

	// null반환 방지 코드
	if resp.MmbBlkFrndList == nil {
		resp.MmbBlkFrndList = make([]bmlmafiamngmem.MmbBlkFrndList, 0)
	}

	return true, "", "", resp
}

// MmbMgntCartFrndIvtnListInq : W-MNG-MEM-07-003 회원 관리 카르텔 친구 초대 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartFrndIvtnListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntCartFrndIvtnListReply
func MmbMgntCartFrndIvtnListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartFrndIvtnListReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartFrndIvtnListReply) {
	var (
		resp bmlmafiamngmem.MmbMgntCartFrndIvtnListReply
	)

	// 서버시간
	srvrTime, _ := utility.GetSrvrTime(db)

	// 카르텔 친구 초대 목록 조회
	d1 := db.Select(`
		c.cart_nm,
		mi.mmb_no,
		mi.nick,
		cc1.com_cd_nm AS mmb_st_nm,
		cc2.com_cd_nm AS mmb_grd_nm,
		mi.act_info_rlse_yn,
		mcfi.nrst_invdt,
		mi.ntrydt,
		mi.wtddt
	`)
	d1 = d1.Table(`mmb_info mi`)
	d1 = d1.Joins(`INNER JOIN mmb_cart_frnd_ivtn mcfi ON mcfi.mmb_reg_id = mi.mmb_reg_id AND mcfi.ivtn_reg_mmb_reg_id = (SELECT mi2.mmb_reg_id FROM mmb_info mi2 WHERE mi2.mmb_no = ?)`, pRequest.MmbNo)
	d1 = d1.Joins(`INNER JOIN cart c ON mcfi.cart_reg_id = c.cart_reg_id`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.mmb_grd_cd`)
	d1 = d1.Where(`mi.nick LIKE ?`, "%"+strings.TrimSpace(pRequest.Nick)+"%")
	d1 = d1.Order(`mcfi.nrst_invdt ASC`)

	if len(pRequest.InvdtSrchStrdt) > 0 && len(pRequest.InvdtSrchEnddt) < 1 {
		d1 = d1.Where(`mcfi.nrst_invdt BETWEEN ? AND ?`, pRequest.InvdtSrchStrdt, srvrTime)
	} else if len(pRequest.InvdtSrchStrdt) > 0 && len(pRequest.InvdtSrchEnddt) > 0 {
		d1 = d1.Where(`mcfi.nrst_invdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.InvdtSrchStrdt, pRequest.InvdtSrchEnddt)
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.CartFrndIvtnList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "BosListInq-->bosList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300003, err.Error())
		return false, bcnmafiamngcommon.ME000300003, bcnmafiamngcommon.ME000300003Msg, bmlmafiamngmem.MmbMgntCartFrndIvtnListReply{}
	}

	resp.PageInfo = sp

	// null반환 방지 코드
	if resp.CartFrndIvtnList == nil {
		resp.CartFrndIvtnList = make([]bmlmafiamngmem.CartFrndIvtnList, 0)
	}

	return true, "", "", resp
}

// MmbMgntCntnMchryListInq : W-MNG-MEM-08-001 회원 관리 접속 기기 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCntnMchryListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntCntnMchryListReply
func MmbMgntCntnMchryListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCntnMchryListReq) (bool, string, string, bmlmafiamngmem.MmbMgntCntnMchryListReply) {
	var (
		resp bmlmafiamngmem.MmbMgntCntnMchryListReply
	)

	// 회원 접속 기기 목록 조회
	d1 := db.Select(`
		md.udid,
		cc1.com_cd_nm AS mble_os_nm,
		md.os_ver,
		cc2.com_cd_nm AS dvic_st_nm,
		md.app_ver,
		md.push_id,
		md.regdt,
		md.moddt
	`)
	d1 = d1.Table(`mmb_dvic md`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'AP001' AND use_yn = 'Y') cc1 ON cc1.com_cd = md.mble_os_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'AP004' AND use_yn = 'Y') cc2 ON cc2.com_cd = md.dvic_st_cd`)
	d1 = d1.Where(`md.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo)
	d1 = d1.Order(`md.regdt ASC`)

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.MmbCntnMchryList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntCntnMchryListInq-->MmbMgntCntnMchryList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300004, err.Error())
		return false, bcnmafiamngcommon.ME000300004, bcnmafiamngcommon.ME000300004Msg, bmlmafiamngmem.MmbMgntCntnMchryListReply{}
	}

	resp.PageInfo = sp

	// null반환 방지 코드
	if resp.MmbCntnMchryList == nil {
		resp.MmbCntnMchryList = make([]bmlmafiamngmem.MmbCntnMchryList, 0)
	}

	return true, "", "", resp
}

// MmbMgntCntnMchryDtlsInfoInq : W-MNG-MEM-07-003 회원 관리 접속 기기 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCntnMchryDtlsInfoReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntCntnMchryDtlsInfoReply
func MmbMgntCntnMchryDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCntnMchryDtlsInfoReq) (bool, string, string, bmlmafiamngmem.MmbMgntCntnMchryDtlsInfoReply) {
	var (
		resp bmlmafiamngmem.MmbMgntCntnMchryDtlsInfoReply
	)

	// 회원 접속 기기 상세 조회
	d1 := db.Select(`
		md.udid,
		cc1.com_cd_nm AS mble_os_nm,
		md.os_ver,
		cc2.com_cd_nm AS dvic_st_nm,
		md.app_ver,
		md.push_id,
		md.regdt,
		md.moddt
	`)
	d1 = d1.Table(`mmb_dvic md`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'AP001' AND use_yn = 'Y') cc1 ON cc1.com_cd = md.mble_os_cd`)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'AP004' AND use_yn = 'Y') cc2 ON cc2.com_cd = md.dvic_st_cd`)
	d1 = d1.Where(`md.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?) AND md.udid = ?`, pRequest.MmbNo, pRequest.Udid)

	err := d1.Find(&resp).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntCntnMchryDtlsInfoInq-->MmbMgntCntnMchryDtlsInfo-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300005, err.Error())
		return false, bcnmafiamngcommon.ME000300005, bcnmafiamngcommon.ME000300005Msg, bmlmafiamngmem.MmbMgntCntnMchryDtlsInfoReply{}
	}

	return true, "", "", resp
}

// MmbMgntCntnMchryDtlsInfoSave : W-MNG-MEM-07-003 회원 관리 접속 기기 상세 정보 저장 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCntnMchryInfoSaveReq
// @Return bool, string, string
func MmbMgntCntnMchryDtlsInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCntnMchryInfoSaveReq) (bool, string, string) {
	var ()

	// 증여로 인한 카드상태 업데이트
	srvrTime, _ := utility.GetSrvrTime(db)
	dNftCrd := db.Table("mmb_dvic").Where(`mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?) AND udid = ?`, pRequest.MmbNo, pRequest.Udid)
	err := dNftCrd.Updates(map[string]interface{}{
		"dvic_st_cd": pRequest.DvicStCd,
		"moddt":      srvrTime,
	}).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntCntnMchryDtlsInfoSave-->Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300006, err.Error())
		return false, bcnmafiamngcommon.ME000300006, bcnmafiamngcommon.ME000300006Msg
	}

	return true, "", ""
}

// MmbMgntStplAgrmListInq : W-MNG-MEM-09-001 회원 관리 약관 동의 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCntnMchryDtlsInfoReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntCntnMchryDtlsInfoReply
func MmbMgntStplAgrmListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntStplAgrmListReq) (bool, string, string, bmlmafiamngmem.MmbMgntStplAgrmListReply) {
	var (
		resp bmlmafiamngmem.MmbMgntStplAgrmListReply
	)

	// 회원 약관 동의 목록 조회
	d1 := db.Select(`
		msa.agrm_dtm,
		msa.dagrm_dtm,
		msa.agrm_yn,
		si.stpl_no,
		si.stpl_ver,
		si.mdty_yn, cc1.com_cd_nm as stpl_st_nm
	`)
	d1 = d1.Table(`mmb_stpl_agrm msa`)
	d1 = d1.Joins(`INNER JOIN stpl_info si ON si.stpl_reg_id = msa.stpl_reg_id`)
	d1 = d1.Joins(`INNER JOIN mmb_info mi ON msa.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_reg_id = (SELECT mi2.mmb_reg_id FROM mmb_info mi2 WHERE mi2.mmb_no = ?)`, pRequest.MmbNo)
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CO003' AND use_yn = 'Y') cc1 ON cc1.com_cd = si.stpl_st_cd`)
	d1 = d1.Order(`msa.agrm_dtm ASC`)

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.MmbStplAgrmList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntStplAgrmListInq-->MmbMgntStplAgrmList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300007, err.Error())
		return false, bcnmafiamngcommon.ME000300007, bcnmafiamngcommon.ME000300007Msg, bmlmafiamngmem.MmbMgntStplAgrmListReply{}
	}

	resp.PageInfo = sp

	return true, "", "", resp
}

// LegtPmtMetdListInqReqInfo : 법정화폐 결제 수단 목록 조회 요청 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.LegtPmtMetdListInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtMetdListInqReply
func LegtPmtMetdListInqReqInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdListInq *bmlmafiamngmem.LegtPmtMetdListInq) (bool, string, string, bmlmafiamngmem.LegtPmtMetdListInqReply) {
	var ret bmlmafiamngmem.LegtPmtMetdListInqReply

	dbLegtPmtInfo := db.Select(`
		mlpmi.pmt_metd_no,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = mlpmi.pmt_metd_dv_cd) as pmt_metd_dv_nm,
		mlpmi.pmt_metd_nm,
		mlpmi.pmt_metd_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = mlpmi.pmt_metd_st_cd) as pmt_metd_st_nm,
		mlpmi.pmt_metd_reg_no,
		mlpmi.rps_pmt_metd_yn,
		DATE_FORMAT(mlpmi.regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(mlpmi.moddt, '%Y-%m-%d') as moddt
	`)
	dbLegtPmtInfo = dbLegtPmtInfo.Table("mmb_legt_pmt_metd_info mlpmi")
	dbLegtPmtInfo = dbLegtPmtInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mlpmi.mmb_reg_id")
	dbLegtPmtInfo = dbLegtPmtInfo.Where("mi.mmb_no = ?", pLegtPmtMetdListInq.MmbNo)
	dbLegtPmtInfo = dbLegtPmtInfo.Order("mlpmi.regdt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbLegtPmtInfo, pLegtPmtMetdListInq.PageNo, pLegtPmtMetdListInq.Pagerecnum, &ret.LegtPmtMetdList)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "LegtPmtMetdListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, bmlmafiamngmem.LegtPmtMetdListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.LegtPmtMetdList == nil {
		ret.LegtPmtMetdList = make([]bmlmafiamngmem.LegtPmtMetd, 0)
	}

	return true, "", "", ret
}

// LegtPmtMetdDtlsInfoInqReqInfo : 법정화폐 결제 수단 상세 정보 조회 요청 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply
func LegtPmtMetdDtlsInfoInqReqInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq) (bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply) {
	var ret bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply

	dbLegtPmtInfo := db.Select(`
		pmt_metd_no,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_dv_cd) as pmt_metd_dv_nm,
		pmt_metd_nm,
		pmt_metd_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_st_cd) as pmt_metd_st_nm,
		pmt_metd_reg_no,
		rps_pmt_metd_yn,
		srt_seq,
		DATE_FORMAT(regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(moddt, '%Y-%m-%d') as moddt
	`)
	dbLegtPmtInfo = dbLegtPmtInfo.Table("mmb_legt_pmt_metd_info")
	dbLegtPmtInfo = dbLegtPmtInfo.Where("pmt_metd_no = ?", pLegtPmtMetdDtlsInfoInq.PmtMetdNo)
	dbLegtPmtInfo = dbLegtPmtInfo.Take(&ret)
	if err := dbLegtPmtInfo.Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "LegtPmtMetdDtlsInfoInqReqInfo-->dbLegtPmtInfo.Take")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// LegtPmtPtclListInqReqInfo : 법정화폐 결제 내역 목록 조회 요청 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtPtclListInq *bmlmafiamngmem.LegtPmtPtclListInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtPtclListInqReply
func LegtPmtPtclListInqReqInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtPtclListInq *bmlmafiamngmem.LegtPmtPtclListInq) (bool, string, string, bmlmafiamngmem.LegtPmtPtclListInqReply) {
	var ret bmlmafiamngmem.LegtPmtPtclListInqReply

	// PchCancldt   string `json:"purchase_canceldate"`             //구매취소일
	// 구매취소일 현재 없음
	dbCartNftTrscInfo := db.Select(`
		DATE_FORMAT(cnti.trddy, '%Y-%m-%d %T') as pmtdt,
		c.cart_nm,
		cn.cart_nft_no,
		cn.cart_nft_nm,
		cnti.nft_tkn_id,
		cnti.nft_trsc_no,
		cnti.trsc_amt,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cnti.nft_trsc_st_cd) as nft_trsc_st_nm,
		cnti.legt_pmt_apv_no,
		cnti.itlm_mms_cnt,
		cnti.legt_trsn_no,
		cnti.pg_trsc_no,
		cnti.pg_ordr_no
	`)
	dbCartNftTrscInfo = dbCartNftTrscInfo.Table("cart_nft_trsc_info cnti")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN cart_nft cn ON cn.cart_nft_reg_id = cnti.cart_nft_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN cart c ON c.cart_reg_id = cn.cart_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = cnti.pmt_metd_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Where("mlpmi.pmt_metd_no = ? AND cnti.trddy BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pLegtPmtPtclListInq.PmtMetdNo, pLegtPmtPtclListInq.PmtTrmStrDay, pLegtPmtPtclListInq.PmtTrmEndDay)

	// 카르텔 명 확인
	if strings.Compare(pLegtPmtPtclListInq.CartNm, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("c.cart_nm LIKE ?", "%"+pLegtPmtPtclListInq.CartNm+"%")
	}

	// 카르텔 NFT 번호 확인
	if strings.Compare(pLegtPmtPtclListInq.CartNftNo, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cn.cart_nft_no LIKE ?", "%"+pLegtPmtPtclListInq.CartNftNo+"%")
	}

	// 카르텔 NFT 명
	if strings.Compare(pLegtPmtPtclListInq.CartNftNm, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cn.cart_nft_nm LIKE ?", "%"+pLegtPmtPtclListInq.CartNftNm+"%")
	}

	// NFT 토큰 ID 확인
	if strings.Compare(pLegtPmtPtclListInq.NftTknId, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cnti.nft_tkn_id LIKE ?", "%"+pLegtPmtPtclListInq.NftTknId+"%")
	}

	// NFT 거래 번호 확인
	if strings.Compare(pLegtPmtPtclListInq.NftTrscNo, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cnti.nft_trsc_no LIKE ?", "%"+pLegtPmtPtclListInq.NftTrscNo+"%")
	}

	// PG 주문 번호 확인
	if strings.Compare(pLegtPmtPtclListInq.PgOrdrNo, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cnti.pg_ordr_no LIKE ?", "%"+pLegtPmtPtclListInq.PgOrdrNo+"%")
	}

	// 법정화폐 트랜잭션 번호 확인
	if strings.Compare(pLegtPmtPtclListInq.LegtTrsnNo, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cnti.legt_trsn_no LIKE ?", "%"+pLegtPmtPtclListInq.LegtTrsnNo+"%")
	}

	// NFT 거래 상태 코드 확인
	if strings.Compare(pLegtPmtPtclListInq.NftTrscStCd, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cnti.nft_trsc_st_cd = ?", pLegtPmtPtclListInq.NftTrscStCd)
	}
	dbCartNftTrscInfo = dbCartNftTrscInfo.Order("cnti.trddy DESC")

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbCartNftTrscInfo, pLegtPmtPtclListInq.PageNo, pLegtPmtPtclListInq.Pagerecnum, &ret.LegtPmtPtclList)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "LegtPmtPtclListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302002, err.Error())
		return false, bcnmafiamngcommon.ME000302002, bcnmafiamngcommon.ME000302002Msg, bmlmafiamngmem.LegtPmtPtclListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.LegtPmtPtclList == nil {
		ret.LegtPmtPtclList = make([]bmlmafiamngmem.LegtPmtPtcl, 0)
	}

	return true, "", "", ret
}

// MmbMgntCartSscrpPlanListInq : 회원 관리 카르텔 구독 플랜 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply
func MmbMgntCartSscrpPlanListInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq) (bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply) {
	var ret bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply

	dbLegtPmtInfo := db.Select(`
		pmt_metd_no,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_dv_cd) as pmt_metd_dv_nm,
		pmt_metd_nm,
		pmt_metd_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_st_cd) as pmt_metd_st_nm,
		pmt_metd_reg_no,
		rps_pmt_metd_yn,
		srt_seq,
		DATE_FORMAT(regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(moddt, '%Y-%m-%d') as moddt
	`)
	dbLegtPmtInfo = dbLegtPmtInfo.Table("mmb_legt_pmt_metd_info")
	dbLegtPmtInfo = dbLegtPmtInfo.Where("pmt_metd_no = ?", pLegtPmtMetdDtlsInfoInq.PmtMetdNo)
	dbLegtPmtInfo = dbLegtPmtInfo.Take(&ret)
	if err := dbLegtPmtInfo.Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "LegtPmtMetdDtlsInfoInqReqInfo-->dbLegtPmtInfo.Take")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// MmbMgntCartSscrpPlanDtlsInq : 회원 관리 카르텔 구독 플랜 상세 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply
func MmbMgntCartSscrpPlanDtlsInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq) (bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply) {
	var ret bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply

	dbLegtPmtInfo := db.Select(`
		pmt_metd_no,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_dv_cd) as pmt_metd_dv_nm,
		pmt_metd_nm,
		pmt_metd_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_st_cd) as pmt_metd_st_nm,
		pmt_metd_reg_no,
		rps_pmt_metd_yn,
		srt_seq,
		DATE_FORMAT(regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(moddt, '%Y-%m-%d') as moddt
	`)
	dbLegtPmtInfo = dbLegtPmtInfo.Table("mmb_legt_pmt_metd_info")
	dbLegtPmtInfo = dbLegtPmtInfo.Where("pmt_metd_no = ?", pLegtPmtMetdDtlsInfoInq.PmtMetdNo)
	dbLegtPmtInfo = dbLegtPmtInfo.Take(&ret)
	if err := dbLegtPmtInfo.Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "LegtPmtMetdDtlsInfoInqReqInfo-->dbLegtPmtInfo.Take")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// MmbMgntCartSscrpPlanSave : 회원 관리 카르텔 구독 플랜 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply
func MmbMgntCartSscrpPlanSave(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq) (bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply) {
	var ret bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply

	dbLegtPmtInfo := db.Select(`
		pmt_metd_no,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_dv_cd) as pmt_metd_dv_nm,
		pmt_metd_nm,
		pmt_metd_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_st_cd) as pmt_metd_st_nm,
		pmt_metd_reg_no,
		rps_pmt_metd_yn,
		srt_seq,
		DATE_FORMAT(regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(moddt, '%Y-%m-%d') as moddt
	`)
	dbLegtPmtInfo = dbLegtPmtInfo.Table("mmb_legt_pmt_metd_info")
	dbLegtPmtInfo = dbLegtPmtInfo.Where("pmt_metd_no = ?", pLegtPmtMetdDtlsInfoInq.PmtMetdNo)
	dbLegtPmtInfo = dbLegtPmtInfo.Take(&ret)
	if err := dbLegtPmtInfo.Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "LegtPmtMetdDtlsInfoInqReqInfo-->dbLegtPmtInfo.Take")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// MmbMgntCartSscrpPlanPmtPtcl : 회원 관리 카르텔 구독 플랜 결제 내역
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply
func MmbMgntCartSscrpPlanPmtPtcl(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq) (bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply) {
	var ret bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply

	dbLegtPmtInfo := db.Select(`
		pmt_metd_no,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_dv_cd) as pmt_metd_dv_nm,
		pmt_metd_nm,
		pmt_metd_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_st_cd) as pmt_metd_st_nm,
		pmt_metd_reg_no,
		rps_pmt_metd_yn,
		srt_seq,
		DATE_FORMAT(regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(moddt, '%Y-%m-%d') as moddt
	`)
	dbLegtPmtInfo = dbLegtPmtInfo.Table("mmb_legt_pmt_metd_info")
	dbLegtPmtInfo = dbLegtPmtInfo.Where("pmt_metd_no = ?", pLegtPmtMetdDtlsInfoInq.PmtMetdNo)
	dbLegtPmtInfo = dbLegtPmtInfo.Take(&ret)
	if err := dbLegtPmtInfo.Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "LegtPmtMetdDtlsInfoInqReqInfo-->dbLegtPmtInfo.Take")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// MmbMgntCartSscrpPlanPmtInfo : 회원 관리 카르텔 구독 플랜 결제 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply
func MmbMgntCartSscrpPlanPmtInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq) (bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply) {
	var ret bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply

	dbLegtPmtInfo := db.Select(`
		pmt_metd_no,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_dv_cd) as pmt_metd_dv_nm,
		pmt_metd_nm,
		pmt_metd_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_st_cd) as pmt_metd_st_nm,
		pmt_metd_reg_no,
		rps_pmt_metd_yn,
		srt_seq,
		DATE_FORMAT(regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(moddt, '%Y-%m-%d') as moddt
	`)
	dbLegtPmtInfo = dbLegtPmtInfo.Table("mmb_legt_pmt_metd_info")
	dbLegtPmtInfo = dbLegtPmtInfo.Where("pmt_metd_no = ?", pLegtPmtMetdDtlsInfoInq.PmtMetdNo)
	dbLegtPmtInfo = dbLegtPmtInfo.Take(&ret)
	if err := dbLegtPmtInfo.Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "LegtPmtMetdDtlsInfoInqReqInfo-->dbLegtPmtInfo.Take")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// MmbMgntCartSscrpPlanPmtDc : 회원 관리 카르텔 구독 플랜 결제 할인
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply
func MmbMgntCartSscrpPlanPmtDc(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq) (bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply) {
	var ret bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply

	dbLegtPmtInfo := db.Select(`
		pmt_metd_no,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_dv_cd) as pmt_metd_dv_nm,
		pmt_metd_nm,
		pmt_metd_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_st_cd) as pmt_metd_st_nm,
		pmt_metd_reg_no,
		rps_pmt_metd_yn,
		srt_seq,
		DATE_FORMAT(regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(moddt, '%Y-%m-%d') as moddt
	`)
	dbLegtPmtInfo = dbLegtPmtInfo.Table("mmb_legt_pmt_metd_info")
	dbLegtPmtInfo = dbLegtPmtInfo.Where("pmt_metd_no = ?", pLegtPmtMetdDtlsInfoInq.PmtMetdNo)
	dbLegtPmtInfo = dbLegtPmtInfo.Take(&ret)
	if err := dbLegtPmtInfo.Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "LegtPmtMetdDtlsInfoInqReqInfo-->dbLegtPmtInfo.Take")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// MmbMgntCartSscrpPlanPmtCalc : 회원 관리 카르텔 구독 플랜 결제 계산
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply
func MmbMgntCartSscrpPlanPmtCalc(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq) (bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply) {
	var ret bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply

	dbLegtPmtInfo := db.Select(`
		pmt_metd_no,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_dv_cd) as pmt_metd_dv_nm,
		pmt_metd_nm,
		pmt_metd_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = pmt_metd_st_cd) as pmt_metd_st_nm,
		pmt_metd_reg_no,
		rps_pmt_metd_yn,
		srt_seq,
		DATE_FORMAT(regdt, '%Y-%m-%d') as regdt,
		DATE_FORMAT(moddt, '%Y-%m-%d') as moddt
	`)
	dbLegtPmtInfo = dbLegtPmtInfo.Table("mmb_legt_pmt_metd_info")
	dbLegtPmtInfo = dbLegtPmtInfo.Where("pmt_metd_no = ?", pLegtPmtMetdDtlsInfoInq.PmtMetdNo)
	dbLegtPmtInfo = dbLegtPmtInfo.Take(&ret)
	if err := dbLegtPmtInfo.Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "LegtPmtMetdDtlsInfoInqReqInfo-->dbLegtPmtInfo.Take")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

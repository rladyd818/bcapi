package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngpint "bcapi/com/bizconst/mafiamng/mngpint"
	bmlmafiapint "bcapi/com/bizmodels/mafia/pint"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngmem "bcapi/com/bizmodels/mafiamng/mngmem"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	dbmlmafiapmt "bcapi/database/dbmodels/mafia/pmt"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"database/sql"
	"fmt"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"strconv"
	"strings"
)

func init() {
}

// MmbMgntMmbFrndListInq : W-MNG-MEM-07-001 회원 관리 회원 친구 목록 조회
// @Summary :
// @Description :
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
func MmbMgntCartSscrpPlanListInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanListReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanListReply) {
	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanListReply

	d1 := db.Select(`
		c.cart_nm AS cart_nm,
		sp.sscrp_plan_no AS sscrp_plan_no,
		sp.sscrp_plan_nm AS sscrp_plan_nm,
		sp.sscrp_mms_cnt AS sscrp_mms_cnt,
		CONCAT(msp.strdt, '~', msp.enddt) AS sscrp_trm,
		cc1.com_cd_nm AS sscrp_st_nm,
		cc2.com_cd_nm AS sscrp_plan_chg_dv,
		DATE_FORMAT(msp.regdt, '%Y-%m-%d %T') AS regdt
				`).
		Table("(SELECT * FROM mmb_sscrp_plan WHERE mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)) AS msp", pRequest.MmbNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id").
		Joins("INNER JOIN cart c ON c.cart_reg_id = sp.cart_reg_id AND c.cart_no = ?", pRequest.CartNo).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS004' AND use_yn = 'Y') cc1 ON cc1.com_cd = msp.mmb_sscrp_st_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS003' AND use_yn = 'Y') cc2 ON cc2.com_cd = msp.sscrp_plan_chg_cd").
		Order("sp.sscrp_plan_lvl ASC")

	if err := d1.Scan(&resp.MmbMgntCartSscrpPlanList).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanListInq-->MmbMgntCartSscrpPlanList-->Scan")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303001, err.Error())
		return false, bcnmafiamngcommon.ME000303001, bcnmafiamngcommon.ME000303001Msg, resp
	}

	return true, "", "", resp
}

// MmbMgntCartSscrpPlanDtlsInq : 회원 관리 카르텔 구독 플랜 상세 조회
// @Summary :
// @Description :
func MmbMgntCartSscrpPlanDtlsInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanDtlsReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanDtlsReply) {
	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanDtlsReply

	d1 := db.Select(`
		sp.sscrp_plan_no AS sscrp_plan_no,
		c.cart_nm AS cart_nm,
		sp.sscrp_plan_nm AS sscrp_plan_nm,
		sp.sscrp_mms_cnt AS sscrp_mms_cnt,
		CONCAT(DATE_FORMAT(msp.strdt, '%Y-%m-%d'), '~', DATE_FORMAT(msp.enddt, '%Y-%m-%d')) AS sscrp_trm,
		spi.lst_pmt_amt AS sscrp_pmt_amt,
		msp.mmb_sscrp_st_cd AS sscrp_st_cd,
		cc1.com_cd_nm AS sscrp_plan_chg_dv,
		sp.sscrp_plan_lvl AS sscrp_plan_lvl,
		DATE_FORMAT(msp.regdt, '%Y-%m-%d %T') AS regdt,
		DATE_FORMAT(msp.moddt, '%Y-%m-%d %T') AS moddt
				`).
		Table("(SELECT * FROM mmb_sscrp_plan WHERE mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)) AS msp", pRequest.MmbNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id AND sp.sscrp_plan_no = ?", pRequest.SscrpPlanNo).
		Joins("INNER JOIN cart c ON c.cart_reg_id = sp.cart_reg_id AND c.cart_no = ?", pRequest.CartNo).
		Joins("INNER JOIN sscrp_pmt_info spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS003' AND use_yn = 'Y') cc1 ON cc1.com_cd = msp.sscrp_plan_chg_cd").
		Order("spi.pmtdt DESC").Limit(1)

	if err := d1.Find(&resp).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanDtlsInq-->MmbMgntCartSscrpPlanDtls-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303002, err.Error())
		return false, bcnmafiamngcommon.ME000303002, bcnmafiamngcommon.ME000303002Msg, resp
	}

	return true, "", "", resp
}

// MmbMgntCartSscrpPlanSave : 회원 관리 카르텔 구독 플랜 저장
// @Summary :
// @Description :
func MmbMgntCartSscrpPlanSave(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanSaveReq) (bool, string, string) {

	var (
		planChgBefMmbSscrpStCd string                       //플랜수정전회원구독상태코드
		sscrpPmtDBInfo         bmlmafiamngmem.SscrpPmtBInfo //구독결제DB정보
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 수정전 플랜구독상태코드 조회
	d2 := db.Select(`
			msp.mmb_sscrp_st_cd AS mmb_sscrp_st_cd
		`).
		Table(`(SELECT mmb_sscrp_st_cd
						FROM mmb_sscrp_plan 
						WHERE sscrp_plan_reg_id = (SELECT sp.sscrp_plan_reg_id FROM sscrp_plan sp WHERE sp.sscrp_plan_no = ?) AND mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)) AS msp`, pRequest.SscrpPlanNo, pRequest.MmbNo)

	if err := d2.Find(&planChgBefMmbSscrpStCd).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanSave-->planChgBefMmbSscrpStCd-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303010, err.Error())
		return false, bcnmafiamngcommon.ME000303010, bcnmafiamngcommon.ME000303003Msg
	}

	// 결제 당시 플랜 명, 레벨 가격, 개월수 조회(결제쪽에서 가져옴 - 변경당시 개설자가 플랜가격, 이름 변동시 문제됨)
	d3 := db.Select(`
			spi.mmb_reg_id AS mmb_reg_id,
			spi.sscrp_plan_chg_cd AS sscrp_plan_chg_cd,
			spi.sscrp_plan_reg_id AS sscrp_plan_reg_id,
			spi.sscrp_plan_nm AS sscrp_plan_nm,
			spi.sscrp_plan_lvl AS sscrp_plan_lvl,
			spi.sscrp_mms_cnt AS sscrp_mms_cnt,
			spi.sscrp_amt AS sscrp_amt,
			spi.sscrp_strdt AS sscrp_strdt,
			spi.sscrp_enddt AS sscrp_enddt
		`).
		Table(`(SELECT sscrp_plan_reg_id FROM sscrp_plan WHERE sscrp_plan_no = ?) AS sp`, pRequest.SscrpPlanNo).
		Joins(`INNER JOIN sscrp_pmt_info spi ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo).
		Order(`pmtdt DESC`)
	if err := d3.Take(&sscrpPmtDBInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanSave-->sscrpPmtDBInfo-->Take")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303011, err.Error())
		return false, bcnmafiamngcommon.ME000303011, bcnmafiamngcommon.ME000303003Msg
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회원 구독 플랜 변경 이력 생성
	mmbSscrpPlanChgHist := dbmlmafiassc.MmbSscrpPlanChgHist{
		Chgdt:              srvrTime,
		MmbRegId:           sscrpPmtDBInfo.MmbRegId,
		SscrpPlanRegId:     sscrpPmtDBInfo.SscrpPlanRegId,
		SscrpPlanChgHistNo: utility.MakeBizNumber("SC", 18),
		MmbSscrpStCd:       planChgBefMmbSscrpStCd,
		Strdt:              sscrpPmtDBInfo.SscrpStrdt,
		Enddt:              sscrpPmtDBInfo.SscrpEnddt,
		SscrpPlanChgCd:     sscrpPmtDBInfo.SscrpPlanChgCd,
		SscrpPlanNo:        pRequest.SscrpPlanNo,
		SscrpPlanNm:        sscrpPmtDBInfo.SscrpPlanNm,
		SscrpPlanLvl:       sscrpPmtDBInfo.SscrpPlanLvl,
		SscrpMmsCnt:        sscrpPmtDBInfo.SscrpMmsCnt,
		SscrpAmt:           sscrpPmtDBInfo.SscrpAmt,
		Regdt:              srvrTime,
		Regr:               pAdminInfo.AdmnRegId,
	}

	// 회원 업그레이드 구독 플랜 변경 이력 데이터 생성
	if err := tx.Create(&mmbSscrpPlanChgHist).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanSave-->mmbSscrpPlanChgHist-->Create", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303012, err.Error())
		return false, bcnmafiamngcommon.ME000303012, bcnmafiamngcommon.ME000303003Msg
	}

	d1 := db.Table("mmb_sscrp_plan").
		Where("sscrp_plan_reg_id = (SELECT sp.sscrp_plan_reg_id FROM sscrp_plan sp WHERE sp.sscrp_plan_no = ?) AND mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.SscrpPlanNo, pRequest.MmbNo)
	err := d1.Updates(map[string]interface{}{
		"mmb_sscrp_st_cd":   pRequest.SscrpStCd,
		"strdt":             pRequest.SscrpStrDay,
		"enddt":             pRequest.SscrpEndDay,
		"sscrp_plan_chg_cd": "SS00300005",
		"moddt":             srvrTime,
		"modifr":            pAdminInfo.AdmnRegId,
	}).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanSave-->mmbSscrpPlan-->Update", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303013, err.Error())
		return false, bcnmafiamngcommon.ME000303013, bcnmafiamngcommon.ME000303003Msg
	}

	// 커밋
	if err := tx.Commit().Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanSave-->Commit", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303014, err.Error())
		return false, bcnmafiamngcommon.ME000303014, bcnmafiamngcommon.ME000303014Msg
	}

	return true, "", ""
}

// MmbMgntCartSscrpPlanPmtPtcl : 회원 관리 카르텔 구독 플랜 결제 내역
// @Summary :
// @Description :
func MmbMgntCartSscrpPlanPmtPtcl(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtPtclReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtPtclReply) {
	var (
		resp bmlmafiamngmem.MmbMgntCartSscrpPlanPmtPtclReply
	)

	d1 := db.Select(`
			COUNT(spi.sscrp_pmt_reg_id) AS all_numcas
				`).
		Table(`(SELECT cart_reg_id FROM cart WHERE cart_no = ?) c`, pRequest.CartNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.cart_reg_id = c.cart_reg_id AND sp.sscrp_plan_no = ?", pRequest.SscrpPlanNo).
		Joins("INNER JOIN sscrp_pmt_info spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM004' AND use_yn = 'Y') cc2 ON cc2.com_cd = spi.pmt_st_cd")

	if err := d1.Find(&resp.CountInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303004, err.Error())
		return false, bcnmafiamngcommon.ME000303004, bcnmafiamngcommon.ME000303004Msg, resp
	}

	d2 := db.Select(`
		DATE_FORMAT(spi.pmtdt, '%Y-%m-%d %T') AS pmtdt,
		spi.pmt_no AS pmt_no,
		CONCAT(DATE_FORMAT(spi.sscrp_strdt, '%Y-%m-%d'), '~', DATE_FORMAT(spi.sscrp_enddt, '%Y-%m-%d')) AS sscrp_trm,
		spi.sscrp_mms_cnt AS sscrp_mms_cnt,
		spi.sscrp_amt AS sscrp_amt,
		spi.tot_dc_amt AS tot_dc_amt,
		spi.lst_pmt_amt AS pmt_amt,
		spi.pmt_typ_cd AS pmt_typ_cd,
		cc2.com_cd_nm AS pmt_st_nm
				`).
		Table("(SELECT cart_reg_id FROM cart WHERE cart_no = ?) c", pRequest.CartNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.cart_reg_id = c.cart_reg_id AND sp.sscrp_plan_no = ?", pRequest.SscrpPlanNo).
		Joins("INNER JOIN sscrp_pmt_info spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM004' AND use_yn = 'Y') cc2 ON cc2.com_cd = spi.pmt_st_cd")

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d2, pRequest.PageNo, pRequest.Pagerecnum, &resp.CartSscrpPlanPmtPtclList)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "BosHoldCrdListInq-->Scan", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700004, err.Error())
		return false, bcnmafiamngcommon.ME000700004, bcnmafiamngcommon.ME000700004Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartSscrpPlanPmtPtclList == nil {
		resp.CartSscrpPlanPmtPtclList = make([]bmlmafiamngmem.CartSscrpPlanPmtPtclList, 0)
	}

	return true, "", "", resp
}

// MmbMgntCartSscrpPlanPmtInfo : 회원 관리 카르텔 구독 플랜 결제 정보
// @Summary :
// @Description :
func MmbMgntCartSscrpPlanPmtInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtInfoReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtInfoReply) {
	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanPmtInfoReply

	// 결제 상세 정보
	d1 := db.Select(`
		DATE_FORMAT(spi.pmtdt, '%Y-%m-%d %T') AS pmtdt,
		spi.pmt_no AS pmt_no,
		CONCAT(DATE_FORMAT(spi.sscrp_strdt, '%Y-%m-%d'), '~', DATE_FORMAT(spi.sscrp_enddt, '%Y-%m-%d')) AS sscrp_trm,
		sp.sscrp_plan_nm AS sscrp_plan_nm,
		spi.sscrp_mms_cnt AS sscrp_mms_cnt,
		cc1.com_cd_nm AS pmt_typ,
		cc2.com_cd_nm AS sscrp_plan_chg_dv,
		cc3.com_cd_nm AS pmt_st_nm,
		spi.sscrp_amt AS sscrp_amt,
		spi.tot_dc_amt AS tot_dc_amt,
		spi.dc_apcl_pmt_amt AS dc_af_pmt_amt,
		spi.dc_apcl_pmt_amt_adtx AS vat,
		spi.lst_pmt_amt AS lst_pmt_amt,
		spi.sttl_pmt_amt AS sttl_pmt_amt
				`).
		Table("(SELECT * FROM cart WHERE cart_no = ?) c", pRequest.CartNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.cart_reg_id = c.cart_reg_id").
		Joins("INNER JOIN sscrp_pmt_info spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id AND spi.pmt_no = ? AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.PmtNo, pRequest.MmbNo).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM003' AND use_yn = 'Y') cc1 ON cc1.com_cd = spi.pmt_typ_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS003' AND use_yn = 'Y') cc2 ON cc2.com_cd = spi.sscrp_plan_chg_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM004' AND use_yn = 'Y') cc3 ON cc3.com_cd = spi.pmt_st_cd")

	if err := d1.Find(&resp.PmtDtlsInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303005, err.Error())
		return false, bcnmafiamngcommon.ME000303005, bcnmafiamngcommon.ME000303005Msg, resp
	}

	// 결제 할인 정보
	d2 := db.Select(`
		cc1.com_cd_nm AS dc_dv_cd_nm,
		cc2.com_cd_nm AS dc_mthd_cd_nm,
		spd.dc_tgt_amt AS dc_tgt_amt,
		spd.cotrt_dcrt AS cotrt_dcrt,
		spd.cotrt_dc_amt AS cotrt_dc_amt,
		spd.fltrt_dc_amt AS fltrt_dc_amt,
		DATE_FORMAT(spd.regdt, '%Y-%m-%d %T') AS regdt,
		spi.tot_dc_amt AS tot_dc_amt
				`).
		Table("(SELECT * FROM sscrp_pmt_info WHERE pmt_no = ?) spi ", pRequest.PmtNo).
		Joins("INNER JOIN sscrp_pmt_dc spd ON spd.sscrp_pmt_reg_id = spi.sscrp_pmt_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM006' AND use_yn = 'Y') cc1 ON cc1.com_cd = spd.dc_dv_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM007' AND use_yn = 'Y') cc2 ON cc2.com_cd = spd.dc_mthd_cd")

	if err := d2.Find(&resp.PmtDcInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtDc-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303006, err.Error())
		return false, bcnmafiamngcommon.ME000303006, bcnmafiamngcommon.ME000303006Msg, resp
	}

	// 결제 계산 정보
	d3 := db.Select(`
		spi.sscrp_plan_nm AS sscrp_plan_nm,
		sppc.sscrp_amt AS sscrp_amt,
		sppc.sscrpdt_cnt AS sscrpdt_cnt,
		sppc.opdyc_amt AS opdyc_amt,
		sppc.remat_sscrpdt_cnt AS remat_sscrpdt_cnt,
		sppc.remat_sscrp_amt ASremat_sscrp_amt,
		sppc.sscrp_pmt_amt AS sscrp_pmt_amt,
		sppc.regdt AS regdt
				`).
		Table("(SELECT sscrp_pmt_reg_id, mmb_reg_id, sscrp_plan_nm FROM sscrp_pmt_info WHERE pmt_no = ?) spi ", pRequest.PmtNo).
		Joins("INNER JOIN sscrp_plan_pmt_calc sppc ON sppc.sscrp_pmt_reg_id = spi.sscrp_pmt_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo)

	if err := d3.Scan(&resp.PmtCalcInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtCalc-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303006, err.Error())
		return false, bcnmafiamngcommon.ME000303006, bcnmafiamngcommon.ME000303006Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.PmtCalcInfo == nil {
		resp.PmtCalcInfo = make([]bmlmafiamngmem.PmtCalcInfoList, 0)
	}

	// 결제 정보
	d4 := db.Select(`
			spi.blkchn_dv_cd AS blkchn_dv_cd,
			spi.coin_tkn_cd AS coin_tkn_cd,
			spi.coin_qnt AS coin_qnt,
			spi.sll_coin_mrkp_amt AS sll_coin_mrkp_amt,
			spi.sll_pmt_amt AS sll_pmt_amt,
			spi.sll_ky AS sll_ky,
			spi.sll_st_cd AS sll_st,
			mlpmi.pmt_metd_no AS pmt_metd_no,
			mlpmi.pmt_metd_dv_cd AS pmt_metd_dv_cd,
			mlpmi.pmt_metd_nm AS pmt_metd_nm,
			mlpmi.pmt_metd_reg_no AS pmt_metd_reg_no,
			spi.legt_pmt_apv_no AS pmt_apv_no,
			spi.itlm_mms_cnt AS itlm_mms_cnt,
			spi.legt_trsn_no AS tx_no,
			spi.pg_trsc_no AS pg_trsc_no,
			spi.pg_ordr_no AS pg_ordr_no,
			spi.pmt_cancldt AS pmt_cancldt,
			spi.legt_can_trsn_no AS pmt_can_tx_no,
			p.pint_nm AS pint_nm,
			spi.pmt_pint AS pmt_pint,
			spi.pmt_pint * p.pint_cvs_amt AS legt_cvs_amt
			`).
		Table(`(SELECT 
					mmb_reg_id,
					pmt_metd_reg_id,
					pint_use_reg_id,
					blkchn_dv_cd,
					coin_tkn_cd,
					coin_qnt,
					sll_coin_mrkp_amt,
					sll_pmt_amt,
					sll_ky,
					sll_st_cd,
					legt_pmt_apv_no,
					itlm_mms_cnt,
					legt_trsn_no,
					pg_trsc_no,
					pg_ordr_no,
					pmt_cancldt,
					legt_can_trsn_no,
					pmt_pint
				FROM sscrp_pmt_info WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
		Joins(`LEFT OUTER JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = spi.pmt_metd_reg_id`).
		Joins(`LEFT OUTER JOIN pint_use pu ON pu.pint_use_reg_id = spi.pint_use_reg_id`).
		Joins(`LEFT OUTER JOIN pint p ON p.pint_reg_id = pu.pint_reg_id`).
		Where(`spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo)

	if err := d4.Find(&resp.PmtInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPlanCoinPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303007, err.Error())
		return false, bcnmafiamngcommon.ME000303007, bcnmafiamngcommon.ME000303007Msg, resp
	}
	return true, "", "", resp
}

//// MmbMgntCartSscrpPlanPmtDc : 회원 관리 카르텔 구독 플랜 결제 할인
//// @Summary :
//// @Description :
//func MmbMgntCartSscrpPlanPmtDc(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtDcReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtDcReply) {
//	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanPmtDcReply
//
//	d1 := db.Select(`
//		cc1.com_cd_nm AS dc_dv_cd_nm,
//		cc2.com_cd_nm AS dc_mthd_cd_nm,
//		spd.dc_tgt_amt AS dc_tgt_amt,
//		spd.cotrt_dcrt AS cotrt_dcrt,
//		spd.cotrt_dc_amt AS cotrt_dc_amt,
//		spd.fltrt_dc_amt AS fltrt_dc_amt,
//		DATE_FORMAT(spd.regdt, '%Y-%m-%d %T') AS regdt,
//		spi.tot_dc_amt AS tot_dc_amt
//				`).
//		Table("(SELECT * FROM sscrp_pmt_info WHERE pmt_no = ?) spi ", pRequest.PmtNo).
//		Joins("INNER JOIN sscrp_pmt_dc spd ON spd.sscrp_pmt_reg_id = spi.sscrp_pmt_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo).
//		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM006' AND use_yn = 'Y') cc1 ON cc1.com_cd = spd.dc_dv_cd").
//		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'PM007' AND use_yn = 'Y') cc2 ON cc2.com_cd = spd.dc_mthd_cd")
//
//	if err := d1.Find(&resp).Error; err != nil {
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtDc-->Find")
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303006, err.Error())
//		return false, bcnmafiamngcommon.ME000303006, bcnmafiamngcommon.ME000303006Msg, resp
//	}
//
//	return true, "", "", resp
//}
//
//// MmbMgntCartSscrpPlanPmtCalc : 회원 관리 카르텔 구독 플랜 결제 계산
//// @Summary :
//// @Description :
//func MmbMgntCartSscrpPlanPmtCalc(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtCalcReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtCalcReply) {
//	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanPmtCalcReply
//
//	d1 := db.Select(`
//		spi.sscrp_plan_nm AS sscrp_plan_nm,
//		sppc.sscrp_amt AS sscrp_amt,
//		sppc.sscrpdt_cnt AS sscrpdt_cnt,
//		sppc.opdyc_amt AS opdyc_amt,
//		sppc.remat_sscrpdt_cnt AS remat_sscrpdt_cnt,
//		sppc.remat_sscrp_amt ASremat_sscrp_amt,
//		sppc.sscrp_pmt_amt AS sscrp_pmt_amt,
//		sppc.regdt AS regdt
//				`).
//		Table("(SELECT sscrp_pmt_reg_id, mmb_reg_id, sscrp_plan_nm FROM sscrp_pmt_info WHERE pmt_no = ?) spi ", pRequest.PmtNo).
//		Joins("INNER JOIN sscrp_plan_pmt_calc sppc ON sppc.sscrp_pmt_reg_id = spi.sscrp_pmt_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo)
//
//	if err := d1.Scan(&resp.CartSscrpPlanPmtCalcList).Error; err != nil {
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtCalc-->Find")
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303006, err.Error())
//		return false, bcnmafiamngcommon.ME000303006, bcnmafiamngcommon.ME000303006Msg, resp
//	}
//
//	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
//	if resp.CartSscrpPlanPmtCalcList == nil {
//		resp.CartSscrpPlanPmtCalcList = make([]bmlmafiamngmem.CartSscrpPlanPmtCalcList, 0)
//	}
//
//	return true, "", "", resp
//}

//// SscrpPlanCoinPmtInfo : 구독 플랜 코인 결제 정보
//// @Summary :
//// @Description :
//func SscrpPlanCoinPmtInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.SscrpPlanCoinPmtReq) (bool, string, string, bmlmafiamngmem.SscrpPlanCoinPmtReply) {
//	var resp bmlmafiamngmem.SscrpPlanCoinPmtReply
//
//	d2 := db.Select(`
//			spi.blkchn_dv_cd,
//			spi.coin_tkn_cd,
//			spi.coin_qnt,
//			spi.sll_coin_mrkp_amt,
//			spi.sll_pmt_amt,
//			spi.sll_ky,
//			spi.sll_st_cd
//			`).
//		Table(`(SELECT * FROM sscrp_pmt_info WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
//		Where(`spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo)
//
//	if err := d2.Find(&resp).Error; err != nil {
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPlanCoinPmtInfo-->Find")
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303007, err.Error())
//		return false, bcnmafiamngcommon.ME000303007, bcnmafiamngcommon.ME000303007Msg, resp
//	}
//
//	return true, "", "", resp
//}
//
//// SscrpPlanLegtPmtInfo : 구독 플랜 법정화폐 결제 정보
//// @Summary :
//// @Description :
//func SscrpPlanLegtPmtInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.SscrpPlanLegtPmtReq) (bool, string, string, bmlmafiamngmem.SscrpPlanLegtPmtReply) {
//	var resp bmlmafiamngmem.SscrpPlanLegtPmtReply
//
//	d1 := db.Select(`
//			mlpmi.pmt_metd_no AS pmt_metd_no,
//			mlpmi.pmt_metd_dv_cd AS pmt_metd_dv_cd,
//			mlpmi.pmt_metd_nm AS pmt_metd_nm,
//			mlpmi.pmt_metd_reg_no AS pmt_metd_reg_no,
//			spi.legt_pmt_apv_no AS pmt_apv_no,
//			spi.itlm_mms_cnt AS itlm_mms_cnt,
//			spi.legt_trsn_no AS tx_no,
//			spi.pg_trsc_no AS pg_trsc_no,
//			spi.pg_ordr_no AS pg_ordr_no,
//			spi.pmt_cancldt AS pmt_cancldt,
//			spi.legt_can_trsn_no AS pmt_can_tx_no
//			`).
//		Table(`(SELECT * FROM sscrp_pmt_info WHERE pmt_no = ? AND mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)) AS spi`, pRequest.PmtNo, pRequest.MmbNo).
//		Joins(`INNER JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = spi.pmt_metd_reg_id`)
//
//	if err := d1.Find(&resp).Error; err != nil {
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPlanLegtPmtInfo-->Find")
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303008, err.Error())
//		return false, bcnmafiamngcommon.ME000303008, bcnmafiamngcommon.ME000303008Msg, resp
//	}
//
//	return true, "", "", resp
//}
//
//// SscrpPlanPintPmtInfo : 구독 플랜 포인트 결제 정보
//// @Summary :
//// @Description :
//func SscrpPlanPintPmtInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.SscrpPlanPintPmtReq) (bool, string, string, bmlmafiamngmem.SscrpPlanPintPmtReply) {
//	var resp bmlmafiamngmem.SscrpPlanPintPmtReply
//
//	d3 := db.Select(`
//			p.pint_nm AS pint_nm,
//			spi.pmt_pint AS pmt_pint,
//			spi.pmt_pint * p.pint_cvs_amt AS legt_cvs_amt
//			`).
//		Table(`(SELECT pint_use_reg_id, pmt_pint FROM sscrp_pmt_info WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
//		Joins(`INNER JOIN pint_use pu ON pu.pint_use_reg_id = spi.pint_use_reg_id AND pu.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo).
//		Joins(`INNER JOIN pint p ON p.pint_reg_id = pu.pint_reg_id`)
//
//	if err := d3.Find(&resp).Error; err != nil {
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPlanPintPmtInfo-->Find")
//		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303009, err.Error())
//		return false, bcnmafiamngcommon.ME000303009, bcnmafiamngcommon.ME000303009Msg, resp
//	}
//
//	return true, "", "", resp
//}

// MmbMgntCartSscrpPlanChgPtcl : 회원 관리 카르텔 구독 플랜 변경 내역
// @Summary :
// @Description :
func MmbMgntCartSscrpPlanChgPtcl(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanChgPtclReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanChgPtclReply) {
	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanChgPtclReply

	d1 := db.Select(`
		mspch.sscrp_plan_chg_hist_no AS sscrp_plan_chg_hist_no,
		c.cart_nm AS cart_nm,
		mspch.sscrp_plan_nm AS sscrp_plan_nm,
		mspch.sscrp_mms_cnt AS sscrp_mms_cnt,
		CONCAT(DATE_FORMAT(mspch.strdt, '%Y-%m-%d'), ' ~ ', DATE_FORMAT(mspch.enddt, '%Y-%m-%d')) AS sscrp_trm,
		mspch.sscrp_amt AS sscrp_amt,
		mspch.mmb_sscrp_st_cd AS sscrp_st,
		mspch.sscrp_plan_chg_cd AS sscrp_paln_chg_dv,
		DATE_FORMAT(mspch.regdt, '%Y-%m-%d %T') AS regdt
				`).
		Table("(SELECT cart_reg_id, cart_nm FROM cart WHERE cart_no = ?) c", pRequest.CartNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.cart_reg_id = c.cart_reg_id AND sp.sscrp_plan_no = ?", pRequest.SscrpPlanNo).
		Joins("INNER JOIN mmb_sscrp_plan_chg_hist mspch ON mspch.sscrp_plan_reg_id = sp.sscrp_plan_reg_id AND mspch.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo).
		Order("mspch.regdt DESC")

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.CartSscrpPlanChgPtclList)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanChgPtcl-->Scan", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303015, err.Error())
		return false, bcnmafiamngcommon.ME000303015, bcnmafiamngcommon.ME000303015Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartSscrpPlanChgPtclList == nil {
		resp.CartSscrpPlanChgPtclList = make([]bmlmafiamngmem.CartSscrpPlanChgPtclList, 0)
	}

	return true, "", "", resp
}

// MmbMgntCartSscrpPlanChgInfo : 회원 관리 카르텔 구독 플랜 변경 정보
// @Summary :
// @Description :
func MmbMgntCartSscrpPlanChgInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanChgInfoReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanChgInfoReply) {
	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanChgInfoReply

	d1 := db.Select(`
		sp.sscrp_plan_no AS sscrp_plan_no,
		c.cart_nm AS cart_nm,
		mspch.sscrp_plan_nm AS sscrp_plan_nm,
		mspch.sscrp_mms_cnt AS sscrp_mms_cnt,
		CONCAT(DATE_FORMAT(mspch.strdt, '%Y-%m-%d'), ' ~ ', DATE_FORMAT(mspch.enddt, '%Y-%m-%d')) AS sscrp_trm,
		mspch.sscrp_amt AS sscrp_amt,
		mspch.mmb_sscrp_st_cd AS sscrp_st,
		mspch.sscrp_plan_chg_cd AS sscrp_plan_chg_dv,
		mspch.sscrp_plan_lvl AS sscrp_plan_lvl
				`).
		Table("(SELECT cart_reg_id, cart_nm FROM cart WHERE cart_no = ?) c", pRequest.CartNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.cart_reg_id = c.cart_reg_id").
		Joins("INNER JOIN mmb_sscrp_plan_chg_hist mspch ON mspch.sscrp_plan_reg_id = sp.sscrp_plan_reg_id AND mspch.sscrp_plan_chg_hist_no = ? AND mspch.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.SscrpPlanChgHistNo, pRequest.MmbNo)

	if err := d1.Find(&resp).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanChgInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000303016, err.Error())
		return false, bcnmafiamngcommon.ME000303016, bcnmafiamngcommon.ME000303016Msg, resp
	}

	return true, "", "", resp
}

// MmbPintInfoInq : 회원 포인트 정보 조회 요청
// @Summary :
// @Description :
func MmbPintInfoInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbPintInfoInqReq) (bool, string, string, bmlmafiamngmem.MmbPintInfoInqReply) {
	var reply bmlmafiamngmem.MmbPintInfoInqReply

	// 포인트 조회
	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id, p.pint_nm").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiamngpint.PintStUse, bcnmafiamngpint.PintDvCdPy)
	if err := dbPint.Find(&pint).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq->Find", err.Error())
		return false, bcnmafiamngcommon.ME0003040002, bcnmafiamngcommon.ME0003040002Msg, reply
	}

	if dbPint.RowsAffected != 1 {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq", "pint is not unique, dbPint.RowsAffected: ", dbPint.RowsAffected)
		return false, bcnmafiamngcommon.ME0003040002, bcnmafiamngcommon.ME0003040002Msg, reply
	}

	ok, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040002, bcnmafiamngcommon.ME0003040002Msg, reply
	}

	// mmb_hold_pint 테이블의 보유 포인트 조회
	ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPint(db, mmbInfo.MmbRegId, pint.PintRegId)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq->GetMmbHoldPint", errCd, errMsg)
		return false, errCd, errMsg, reply
	}

	var acmlCdList []string
	if err := db.Select("com_cd").Table("com_cd_info").Where("com_cd_grp_id = 'PT003' AND use_yn = 'Y'").Scan(&acmlCdList).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040002, bcnmafiamngcommon.ME0003040002Msg, reply
	}

	// acml_pint 테이블의 '적립완료' 포인트 조회
	ok, errCd, errMsg, acmlPintInfo := GetAcmlPintInfo(db, mmbInfo.MmbRegId, pint.PintRegId, acmlCdList)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq->GetAcmlPintInfo", errCd, errMsg)
		return false, errCd, errMsg, reply
	}

	var useCdList []string
	if err := db.Select("com_cd").Table("com_cd_info").Where("com_cd_grp_id = 'PT005' AND use_yn = 'Y'").Scan(&useCdList).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040002, bcnmafiamngcommon.ME0003040002Msg, reply
	}

	// use_pint 테이블의 '사용완료' 포인트 조회
	ok, errCd, errMsg, usePintInfo := GetUsePintInfo(db, mmbInfo.MmbRegId, pint.PintRegId, useCdList)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq->GetUsePintInfo", errCd, errMsg)
		return false, errCd, errMsg, reply
	}

	// 회원의 보유 포인트 검증
	calcMmbHoldPintAmt := acmlPintInfo.TotPintAmt - usePintInfo.TotPintAmt
	if mmbHoldPint.HoldPint != calcMmbHoldPintAmt {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq", "incorrect point balance-> mmbHoldPintAmt: ", mmbHoldPint.HoldPint, " , totAcmlPint - totUsePint: ", calcMmbHoldPintAmt)
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq", "totAcmlPint: ", acmlPintInfo.TotPintAmt, acmlPintInfo.ComCdAndPintAmtList)
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintInfoInq", "totUsePint: ", usePintInfo.TotPintAmt, usePintInfo.ComCdAndPintAmtList)
		return false, bcnmafiamngcommon.ME0003040002, bcnmafiamngcommon.ME0003040002Msg, reply
	}

	reply.PintNm = pint.PintNm
	reply.HoldPint = strconv.FormatInt(mmbHoldPint.HoldPint, 10)
	reply.HoldPintStCd = mmbHoldPint.MmbHoldPintStCd

	return true, "", "", reply
}

// MmbPintChg : 회원 포인트 수정 요청
// @Summary :
// @Description :
func MmbPintChg(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbPintChgReq) (bool, string, string) {

	ok, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintChg->GetMmbInfo", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040003, bcnmafiamngcommon.ME0003040003Msg
	}

	// 포인트 조회
	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiamngpint.PintStUse, bcnmafiamngpint.PintDvCdPy)
	if err := dbPint.Find(&pint).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintChg->Find", err.Error())
		return false, bcnmafiamngcommon.ME0003040003, bcnmafiamngcommon.ME0003040003Msg
	}

	if dbPint.RowsAffected != 1 {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintChg", "pint is not unique, dbPint.RowsAffected: ", dbPint.RowsAffected)
		return false, bcnmafiamngcommon.ME0003040003, bcnmafiamngcommon.ME0003040003Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	dbMmbPintUpd := db.Table("mmb_hold_pint mhp")
	dbMmbPintUpd = dbMmbPintUpd.Where("mhp.mmb_reg_id = ? AND mhp.pint_reg_id = ? AND 1=(SELECT COUNT(*) FROM com_cd_info WHERE com_cd = ? AND use_yn = 'Y')", mmbInfo.MmbRegId, pint.PintRegId, pRequest.HoldPintStCd)
	if err := dbMmbPintUpd.UpdateColumns(map[string]interface{}{
		"mmb_hold_pint_st_cd": pRequest.HoldPintStCd,
		"moddt":               sql.NullTime{Time: srvrTime, Valid: true},
		"modifr":              sql.NullString{String: pAdminInfo.AdmnRegId, Valid: true},
	}).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintChg->UpdateColumns", err.Error())
		return false, bcnmafiamngcommon.ME0003040003, bcnmafiamngcommon.ME0003040003Msg
	}

	if dbMmbPintUpd.RowsAffected != 1 {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintChg", "dbMmbPintUpd.RowsAffected != 1")
		return false, bcnmafiamngcommon.ME0003040003, bcnmafiamngcommon.ME0003040003Msg
	}

	return true, "", ""
}

// PintChagPmtPtclListInq : 포인트 충전 결제 내역 목록 조회 요청
// @Summary :
// @Description :
func PintChagPmtPtclListInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.PintChagPmtPtclListInqReq) (bool, string, string, bmlmafiamngmem.PintChagPmtPtclListInqReply) {
	var reply bmlmafiamngmem.PintChagPmtPtclListInqReply

	ok, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtPtclListInq->GetMmbInfo", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040004, bcnmafiamngcommon.ME0003040004Msg, reply
	}

	dbPintPmtPtcl := db.Select(`
		pcpi.chag_pmt_no AS ChagPmtNo,
		cci.com_cd AS PmtTypCd,
		CONCAT(mlpmi.pmt_metd_nm, '(', mlpmi.pmt_metd_reg_no, ')') AS PmtMetdNm,
		pcpi.mble_os_cd AS MbleOsCd,
		p.pint_nm AS PintNm,
		pcpi.chag_pint AS ChagPint,
		pcpi.pmt_amt AS PmtAmt,
		pcpi.pmt_st_cd AS PmtStCd,
		pcpi.pmt_cpldt AS PmtCpldt,
		pcpi.pmt_cancldt AS PmtCancldt`)
	dbPintPmtPtcl = dbPintPmtPtcl.Table("pint_chag_pmt_info pcpi")
	dbPintPmtPtcl = dbPintPmtPtcl.Joins("JOIN pint_chag_info pci ON pci.pint_chag_reg_id = pcpi.pint_chag_reg_id")
	dbPintPmtPtcl = dbPintPmtPtcl.Joins("JOIN pint p ON p.pint_reg_id = pci.pint_reg_id")
	dbPintPmtPtcl = dbPintPmtPtcl.Joins("JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = pcpi.pmt_metd_reg_id")
	dbPintPmtPtcl = dbPintPmtPtcl.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE use_yn = 'Y') cci ON cci.com_cd = pcpi.pmt_typ_cd")
	dbPintPmtPtcl = dbPintPmtPtcl.Where("p.pint_st_cd = ? AND pcpi.mmb_reg_id = ?", bcnmafiamngpint.PintStUse, mmbInfo.MmbRegId)
	dbPintPmtPtcl = dbPintPmtPtcl.Order("pcpi.pmt_reqdt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbPintPmtPtcl, pRequest.PageNo, pRequest.Pagerecnum, &reply.ChagPmtPtclList)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtPtclListInq->SimplyPagination", err.Error())
		return false, bcnmafiamngcommon.ME0003040004, bcnmafiamngcommon.ME0003040004Msg, reply
	}

	reply.PageInfo = sp

	if len(reply.ChagPmtPtclList) == 0 {
		reply.ChagPmtPtclList = make([]bmlmafiamngmem.ChagPmtPtcl, 0)
	}

	return true, "", "", reply
}

// PintChagPmtDtlsPtclInq : 포인트 충전 결제 상세 내역 조회 요청
// @Summary :
// @Description :
func PintChagPmtDtlsPtclInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.PintChagPmtDtlsPtclInqReq) (bool, string, string, bmlmafiamngmem.PintChagPmtDtlsPtclInqReply) {
	var reply bmlmafiamngmem.PintChagPmtDtlsPtclInqReply

	ok, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtDtlsPtclInq->GetMmbInfo", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040005, bcnmafiamngcommon.ME0003040005Msg, reply
	}

	dbPintPmtDtlsPtcl := db.Select(`
		pcpi.chag_pmt_no AS ChagPmtNo,
		pcpi.mble_os_cd AS MbleOsCd,
		p.pint_nm AS PintNm,
		pci.pmt_typ_cd AS PmtTypCd,
		pcpi.itlm_mms_cnt AS ItlmMmsCnt,
		pcpi.chag_pint AS ChagPint,
		CONCAT(mlpmi.pmt_metd_nm, '(', mlpmi.pmt_metd_reg_no, ')') AS PmtMetdNm,
		pcpi.pmt_st_cd AS PmtStCd,
		pcpi.pmt_amt AS PmtAmt,
		pcpi.pmt_reqdt AS PmtReqdt,
		pcpi.pmt_cpldt AS PmtCpldt,
		pcpi.legt_pmt_apv_no AS PmtApvNo,
		pcpi.legt_trsn_no AS TrsnNo,
		pcpi.pg_trsc_no AS PgTrscNo,
		pcpi.pg_ordr_no AS PgOrdrNo,
		pcpi.pmt_cancldt AS PmtCancldt,
		pcpi.legt_can_trsn_no AS PmtCanTrsnNo`)
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Table("pint_chag_pmt_info pcpi")
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Joins("JOIN pint_chag_info pci ON pcpi.pint_chag_reg_id = pci.pint_chag_reg_id")
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Joins("JOIN pint p ON p.pint_reg_id = pci.pint_reg_id")
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Joins("JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = pcpi.pmt_metd_reg_id")
	dbPintPmtDtlsPtcl = dbPintPmtDtlsPtcl.Where("pcpi.mmb_reg_id = ? AND pcpi.chag_pmt_no = ?", mmbInfo.MmbRegId, pRequest.ChagPmtNo)
	if err := dbPintPmtDtlsPtcl.Take(&reply).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtDtlsPtclInq->Take", err.Error())
		return false, bcnmafiamngcommon.ME0003040005, bcnmafiamngcommon.ME0003040005Msg, reply
	}

	return true, "", "", reply
}

// PintChagPmtCan : 포인트 충전 결제 취소 요청
// @Summary :
// @Description :
func PintChagPmtCan(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.PintChagPmtCanReq) (bool, string, string) {

	ok, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 포인트 조회
	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiamngpint.PintStUse, bcnmafiamngpint.PintDvCdPy)
	if err := dbPint.Find(&pint).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan->Find", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	if dbPint.RowsAffected != 1 {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan", "pint is not unique, dbPint.RowsAffected: ", dbPint.RowsAffected)
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 완료된 포인트 충전 결제 정보 조회
	var cpltChagPmtInfo dbmlmafiapint.PintChagPmtInfo
	dbPintChagPmtInfo := db.Table("pint_chag_pmt_info pcpi")
	dbPintChagPmtInfo = dbPintChagPmtInfo.Where("pcpi.chag_pmt_no = ? AND pmt_st_cd = ?", pRequest.ChagPmtNo, bcnmafiacart.PmtStCompletePayment)
	if err := dbPintChagPmtInfo.Take(&cpltChagPmtInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan->Take(&cpltChagPmtInfo)", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 결제건에 사용된 결제수단 조회
	var mmbLegtPmtMetdInfo dbmlmafiapmt.MmbLegtPmtMetdInfo
	dbMmbLegtPmtMetdInfo := db.Table("mmb_legt_pmt_metd_info mlpmi")
	dbMmbLegtPmtMetdInfo = dbMmbLegtPmtMetdInfo.Where("mlpmi.pmt_metd_reg_id = ? AND mlpmi.pmt_metd_st_cd = ?", cpltChagPmtInfo.PmtMetdRegId, bcnmafiacommon.PmtMetdStCdUsing)
	if err := dbMmbLegtPmtMetdInfo.Take(&mmbLegtPmtMetdInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan->Take(&mmbLegtPmtMetdInfo)", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// mmb_hold_pint 테이블의 보유 포인트 조회
	ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPint(db, cpltChagPmtInfo.MmbRegId, pint.PintRegId)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 보유 포인트 부족 시 리턴
	if mmbHoldPint.HoldPint < cpltChagPmtInfo.ChagPint {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan", fmt.Sprintf("[insufficient point balance] mmbHoldPintAmt: %v < canPintAmt: %v", mmbHoldPint.HoldPint, cpltChagPmtInfo.ChagPint))
		return false, bcnmafiamngcommon.ME0003040007, bcnmafiamngcommon.ME0003040007Msg
	}

	/*
		1. pint_chag_pmt_info 	-> 상태코드[환불완료], PG응답 업데이트
		2. pint_use 			-> 사용 데이터 생성
		3. pint 				-> 사용 포인트 증가 (string Exec)
		4. mmb_hold_pint 		-> 보유 포인트 감소 (string Exec)
		5. PG 승인취소(외부API)
	*/
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. pint_chag_pmt_info '환불중' 업데이트
	cpltChagPmtInfo.PmtStCd = bcnmafiacart.PmtStRefdInProgress // 환불중 -> 실제 승인취소 후 '환불완료'로 업데이트됨
	if err := tx.Updates(&cpltChagPmtInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan->Updates(&cpltChagPmtInfo)", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	useTime, _ := utility.GetSrvrTime(db)

	// 2. pint_use '충전취소' 생성
	pintUse := dbmlmafiapint.PintUse{
		PintUseRegId: utility.MakeBizID(bcnmafiamngpint.PrefixRegIdPintUse, bcnmafiamngpint.SuffixRegId4),
		PintUseNo:    utility.MakeBizNumber(bcnmafiamngpint.PrefixNoPintUse, bcnmafiamngpint.SuffixNo18),
		PintRegId:    pint.PintRegId,
		MmbRegId:     cpltChagPmtInfo.MmbRegId,
		UsePint:      cpltChagPmtInfo.ChagPint,
		PintUseCd:    bcnmafiamngpint.PintUseCdChagCan,
		PintUseStCd:  bcnmafiamngpint.PintUseStCdCplt,
		PintUsedy:    useTime,
		RelnKy:       cpltChagPmtInfo.PintChagPmtRegId,
	}

	if err := tx.Create(&pintUse).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan->Create(&pintUse)", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 3. pint '사용 포인트' 업데이트
	txPintUpdate := tx.Exec(`
		UPDATE pint
		SET tot_use_pint = tot_use_pint + ?
		WHERE pint_reg_id = ?`, cpltChagPmtInfo.ChagPint, pint.PintRegId)
	if err := txPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogHookMSTeams, "PintChagPmtCan->Exec", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogHookMSTeams, "PintChagPmtCan->Exec", "txPintUpdate.RowsAffected != 1")
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 4. mmb_hold_pint '보유 포인트' 업데이트
	txMmbHoldPintUpdate := tx.Exec(`
		UPDATE mmb_hold_pint
		SET hold_pint = hold_pint - ?,
		    moddt = NOW(),
		    modifr = ?
		WHERE mmb_reg_id = ? AND pint_reg_id = ? AND hold_pint = ?`, cpltChagPmtInfo.ChagPint, sql.NullString{String: mmbInfo.MmbRegId, Valid: true}, mmbInfo.MmbRegId, pint.PintRegId, mmbHoldPint.HoldPint)
	if err := txMmbHoldPintUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogHookMSTeams, "PintChagPmtCan->Exec", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 업데이트된 데이터가 존재하지 않는 경우 오류 반환
	if txMmbHoldPintUpdate.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogHookMSTeams, "PintChagPmtCan->Exec", "txMmbHoldPintUpdate.RowsAffected != 1")
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	payAcsTkn, err := GetPGAcsTkn(pAdminInfo)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan->GetPGAcsTkn", err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 성공된 결제건을 바탕으로 결제취소 로직에 사용될 payResForCancel 생성
	payResForCancel := utility.BillKeycommonRes{
		Content: &utility.BillKeyCommonContent{
			ID:      &cpltChagPmtInfo.PgTrscNo.String,
			Transeq: &cpltChagPmtInfo.LegtTrsnNo.String,
		},
	}

	ok, payCancelRes := VoidTransaction(payAcsTkn, pAdminInfo, decimal.NewFromInt(cpltChagPmtInfo.PmtAmt), payResForCancel)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan->VoidTransaction", fmt.Sprintf("failed to cancel, [request]: %#v, [respose]: %#v", *payResForCancel.Content, *payCancelRes.Content))
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	utility.PrintLog(pAdminInfo, bcncommon.SystemLogInfo, "PintChagPmtCan", "succeeded to cancel, LegtCanTrsnNo: ", *payCancelRes.Content.TranSeq)

	canclDt, _ := utility.GetSrvrTime(db)
	cpltChagPmtInfo.PmtStCd = bcnmafiacart.PmtStRefdCplt // 환불중
	cpltChagPmtInfo.PmtCancldt = sql.NullTime{Time: canclDt, Valid: true}
	cpltChagPmtInfo.LegtCanTrsnNo = sql.NullString{String: *payCancelRes.Content.TranSeq, Valid: true}
	if err := tx.Updates(&cpltChagPmtInfo).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogHookMSTeams, bcnmafiamngcommon.ME0003040006, err.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintChagPmtCan->Commit Error", txErr.Error())
		return false, bcnmafiamngcommon.ME0003040006, bcnmafiamngcommon.ME0003040006Msg
	}

	return true, "", ""
}

// MmbPintAcmlPtclListInq : 회원 포인트 적립 내역 목록 조회
// @Summary :
// @Description :
func MmbPintAcmlPtclListInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbPintAcmlPtclListInqReq) (bool, string, string, bmlmafiamngmem.MmbPintAcmlPtclListInqReply) {
	var reply bmlmafiamngmem.MmbPintAcmlPtclListInqReply

	ok, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintAcmlPtclListInq->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiamngcommon.ME0003040008, bcnmafiamngcommon.ME0003040008Msg, reply
	}

	dbPintAcmlList := db.Select(`
		pa.pint_acml_no AS PintAcmlNo, 
		pa.pint_acml_cd AS PintAcmlCd,
		pa.pint_acmldt AS PintAcmldt, 
		pa.acml_pint AS AcmlPint,
		pa.pint_acml_st_cd AS PintAcmlStCd,  
		pa.reln_ky AS RelnKy`)
	dbPintAcmlList = dbPintAcmlList.Table("pint_acml pa")
	dbPintAcmlList = dbPintAcmlList.Where("pa.mmb_reg_id = ?", mmbInfo.MmbRegId)
	dbPintAcmlList = dbPintAcmlList.Order("pint_acmldt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbPintAcmlList, pRequest.PageNo, pRequest.Pagerecnum, &reply.PintAcmlPtclList)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntMmbFrndListInq-->MmbMgntMmbFrndList-->Scan", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300001, err.Error())
		return false, bcnmafiamngcommon.ME0003040008, bcnmafiamngcommon.ME0003040008Msg, reply
	}

	reply.PageInfo = sp

	if len(reply.PintAcmlPtclList) == 0 {
		reply.PintAcmlPtclList = make([]bmlmafiamngmem.PintAcmlPtcl, 0)
	}

	return true, "", "", reply
}

// PintAcmlDtlsInfoInq : 포인트 적립 상세 정보 조회 요청
// @Summary :
// @Description :
func PintAcmlDtlsInfoInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.PintAcmlDtlsInfoInqReq) (bool, string, string, bmlmafiamngmem.PintAcmlDtlsInfoInqReply) {
	var reply bmlmafiamngmem.PintAcmlDtlsInfoInqReply

	ok, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintAcmlDtlsInfoInq->GetMmbHoldPint", errCd, errMsg)
		return false, errCd, errMsg, reply
	}

	switch pRequest.PintAcmlCd {
	case bcnmafiamngpint.PintAcmlCdChag:
		dbPintAcmlChag := db.Select(`
			pcpi.chag_pmt_no AS ChagPmtNo,
			pcpi.mble_os_cd AS MbleOsCd,
			p.pint_nm AS PintNm,
			pcpi.pmt_typ_cd AS PmtTypCd,
			pcpi.itlm_mms_cnt AS ItlmMmsCnt,
			pcpi.chag_pint AS ChagPint,
			CONCAT(mlpmi.pmt_metd_nm, '(', mlpmi.pmt_metd_reg_no, ')') AS PmtMetdNm,
			pcpi.pmt_st_cd AS PmtStCd,
			pcpi.pmt_amt AS PmtAmt,
			pcpi.pmt_reqdt AS PmtReqdt,
			pcpi.pmt_cpldt AS PmtCpldt,
			pcpi.legt_pmt_apv_no AS PmtApvNo,
			pcpi.legt_trsn_no AS TrsnNo,
			pcpi.pg_trsc_no AS PgTrscNo,
			pcpi.pg_ordr_no AS PgOrdrNo,
			pcpi.pmt_cancldt AS PmtCancldt,
			pcpi.legt_can_trsn_no AS PmtCanTrsnNo`)
		dbPintAcmlChag = dbPintAcmlChag.Table("pint_acml pa")
		dbPintAcmlChag = dbPintAcmlChag.Joins("JOIN pint_chag_pmt_info pcpi ON pcpi.pint_chag_pmt_reg_id = pa.reln_ky")
		dbPintAcmlChag = dbPintAcmlChag.Joins("JOIN pint p ON p.pint_reg_id = pa.pint_reg_id")
		dbPintAcmlChag = dbPintAcmlChag.Joins("JOIN mmb_legt_pmt_metd_info mlpmi ON pcpi.pmt_metd_reg_id = mlpmi.pmt_metd_reg_id")
		dbPintAcmlChag = dbPintAcmlChag.Where("pa.mmb_reg_id = ? AND pa.pint_acml_no = ?", mmbInfo.MmbRegId, pRequest.PintAcmlNo)
		if err := dbPintAcmlChag.Take(&reply.ChagPmtDtlsInfo).Error; err != nil {
			utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintAcmlDtlsInfoInq->GetMmbHoldPint", errCd, errMsg)
			return false, bcnmafiamngcommon.ME0003040009, bcnmafiamngcommon.ME0003040009Msg, reply
		}

	case bcnmafiamngpint.PintAcmlCdSpos:
		dbPintAcmlSpos := db.Select(`
			s.spos_no AS SposNo, 
			s.sposdy AS SposDay, 
			c.cart_nm AS CartNm, 
			p.pint_nm AS PintNm,
			s.spos_pint AS SposPint,
			s.spos_msg AS SposMsg,
			mi.nick AS CartOpenMmbNick`)
		dbPintAcmlSpos = dbPintAcmlSpos.Table("pint_acml pa")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN spos s ON s.spos_reg_id = pa.reln_ky")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN pint p ON p.pint_reg_id = pa.pint_reg_id")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN cart c ON s.cart_reg_id = c.cart_reg_id")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN cart_mmb_grd cmg ON cmg.cart_reg_id = c.cart_reg_id")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN mmb_ntry_cart_info mnci ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN mmb_info mi ON mnci.mmb_reg_id = mi.mmb_reg_id")
		dbPintAcmlSpos = dbPintAcmlSpos.Where("cmg.cart_reg_id = s.cart_reg_id AND cmg.cart_mmb_dv_cd = 'CA02500001'")
		dbPintAcmlSpos = dbPintAcmlSpos.Where("pa.mmb_reg_id = ? AND pa.pint_acml_no = ?", mmbInfo.MmbRegId, pRequest.PintAcmlNo)
		dbPintAcmlSpos = dbPintAcmlSpos.Group("c.cart_reg_id")
		if err := dbPintAcmlSpos.Take(&reply.SposDtlsInfo).Error; err != nil {
			utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintAcmlDtlsInfoInq->GetMmbHoldPint", errCd, errMsg)
			return false, bcnmafiamngcommon.ME0003040009, bcnmafiamngcommon.ME0003040009Msg, reply
		}
	default:
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintAcmlDtlsInfoInq->GetMmbHoldPint", fmt.Sprintf("invalid PintAcmlCd: %s", pRequest.PintAcmlCd))
		return false, bcnmafiamngcommon.ME0003040010, bcnmafiamngcommon.ME0003040010Msg, reply
	}

	return true, "", "", reply
}

// MmbPintUsePtclListInq : 회원 포인트 사용 내역 목록 조회 요청
// @Summary :
// @Description :
func MmbPintUsePtclListInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbPintUsePtclListInqReq) (bool, string, string, bmlmafiamngmem.MmbPintUsePtclListInqReply) {
	var reply bmlmafiamngmem.MmbPintUsePtclListInqReply

	ok, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbPintUsePtclListInq->GetMmbHoldPint", errCd, errMsg)
		return false, errCd, errMsg, reply
	}

	dbPintUseList := db.Select(`
		pu.pint_use_no AS PintUseNo,
		pu.pint_use_cd AS PintUseCd,
		pu.pint_usedy AS PintUsedy,
		pu.use_pint AS UsePint,
		pu.pint_use_st_cd AS PintUseStCd,
		pu.reln_ky AS RelnKy`)
	dbPintUseList = dbPintUseList.Table("pint_use pu")
	dbPintUseList = dbPintUseList.Where("pu.mmb_reg_id = ?", mmbInfo.MmbRegId)
	dbPintUseList = dbPintUseList.Order("pint_usedy DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbPintUseList, pRequest.PageNo, pRequest.Pagerecnum, &reply.PintUsePtclList)
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntMmbFrndListInq-->MmbMgntMmbFrndList-->Scan", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300001, err.Error())
		return false, bcnmafiamngcommon.ME0003040001, bcnmafiamngcommon.ME0003040001Msg, reply
	}
	reply.PageInfo = sp

	if len(reply.PintUsePtclList) == 0 {
		reply.PintUsePtclList = make([]bmlmafiamngmem.PintUsePtcl, 0)
	}

	return true, "", "", reply
}

// PintUseDtlsInfoInq : 포인트 사용 상세 정보 조회 요청
// @Summary :
// @Description :
func PintUseDtlsInfoInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.PintUseDtlsInfoInqReq) (bool, string, string, bmlmafiamngmem.PintUseDtlsInfoInqReply) {
	var reply bmlmafiamngmem.PintUseDtlsInfoInqReply

	ok, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintUseDtlsInfoInq->GetMmbHoldPint", errCd, errMsg)
		return false, errCd, errMsg, reply
	}

	switch pRequest.PintUseCd {
	case bcnmafiamngpint.PintUseCdChagCan:
		dbPintAcmlChag := db.Select(`
			pcpi.chag_pmt_no AS ChagPmtNo,
			pcpi.mble_os_cd AS MbleOsCd,
			p.pint_nm AS PintNm,
			pcpi.pmt_typ_cd AS PmtTypCd,
			pcpi.itlm_mms_cnt AS ItlmMmsCnt,
			pcpi.chag_pint AS ChagPint,
			CONCAT(mlpmi.pmt_metd_nm, '(', mlpmi.pmt_metd_reg_no, ')') AS PmtMetdNm,
			pcpi.pmt_st_cd AS PmtStCd,
			pcpi.pmt_amt AS PmtAmt,
			pcpi.pmt_reqdt AS PmtReqdt,
			pcpi.pmt_cpldt AS PmtCpldt,
			pcpi.legt_pmt_apv_no AS PmtApvNo,
			pcpi.legt_trsn_no AS TrsnNo,
			pcpi.pg_trsc_no AS PgTrscNo,
			pcpi.pg_ordr_no AS PgOrdrNo,
			pcpi.pmt_cancldt AS PmtCancldt,
			pcpi.legt_can_trsn_no AS PmtCanTrsnNo`)
		dbPintAcmlChag = dbPintAcmlChag.Table("pint_use pu")
		dbPintAcmlChag = dbPintAcmlChag.Joins("JOIN pint_chag_pmt_info pcpi ON pcpi.pint_chag_pmt_reg_id = pu.reln_ky")
		dbPintAcmlChag = dbPintAcmlChag.Joins("JOIN pint p ON p.pint_reg_id = pu.pint_reg_id")
		dbPintAcmlChag = dbPintAcmlChag.Joins("JOIN mmb_legt_pmt_metd_info mlpmi ON pcpi.pmt_metd_reg_id = mlpmi.pmt_metd_reg_id")
		dbPintAcmlChag = dbPintAcmlChag.Where("pu.mmb_reg_id = ? AND pu.pint_use_no = ?", mmbInfo.MmbRegId, pRequest.PintUseNo)
		if err := dbPintAcmlChag.Take(&reply.ChagPmtDtlsInfo).Error; err != nil {
			utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintUseDtlsInfoInq->Take(&reply.ChagPmtDtlsInfo)")
			return false, bcnmafiamngcommon.ME0003040001, bcnmafiamngcommon.ME0003040001Msg, reply
		}

	case bcnmafiamngpint.PintUseCdSpos:
		dbPintAcmlSpos := db.Select(`
			s.spos_no AS SposNo, 
			s.sposdy AS SposDay, 
			c.cart_nm AS CartNm, 
			p.pint_nm AS PintNm,
			s.spos_pint AS SposPint,
			s.spos_msg AS SposMsg,
			mi.nick AS CartOpenMmbNick`)
		dbPintAcmlSpos = dbPintAcmlSpos.Table("pint_use pu")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN spos s ON s.spos_reg_id = pu.reln_ky")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN pint p ON p.pint_reg_id = pu.pint_reg_id")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN cart c ON s.cart_reg_id = c.cart_reg_id")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN cart_mmb_grd cmg ON cmg.cart_reg_id = c.cart_reg_id")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN mmb_ntry_cart_info mnci ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
		dbPintAcmlSpos = dbPintAcmlSpos.Joins("JOIN mmb_info mi ON mnci.mmb_reg_id = mi.mmb_reg_id")
		dbPintAcmlSpos = dbPintAcmlSpos.Where("cmg.cart_reg_id = s.cart_reg_id AND cmg.cart_mmb_dv_cd = 'CA02500001'")
		dbPintAcmlSpos = dbPintAcmlSpos.Where("pu.mmb_reg_id = ? AND pu.pint_use_no = ?", mmbInfo.MmbRegId, pRequest.PintUseNo)
		dbPintAcmlSpos = dbPintAcmlSpos.Group("c.cart_reg_id")
		if err := dbPintAcmlSpos.Take(&reply.SposDtlsInfo).Error; err != nil {
			utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintUseDtlsInfoInq->Take(&reply.SposDtlsInfo)", errCd, errMsg)
			return false, bcnmafiamngcommon.ME0003040001, bcnmafiamngcommon.ME0003040001Msg, reply
		}

	case bcnmafiamngpint.PintUseCdSscrpPlanPmt:
		dbPintAcmlSscrpPlanPmt := db.Select(`
			spi.pmtdt AS SscrpPlanPmtdt,
			spi.pmt_no AS PmtNo,
			concat(DATE(spi.sscrp_strdt), '~', DATE(spi.sscrp_enddt)) AS SscrpTrm,
			spi.sscrp_plan_nm AS SscrpPlanNm,
			spi.sscrp_mms_cnt AS SscrpMmsCnt,
			spi.pmt_typ_cd AS SscrpPlanPmtTyp,
			spi.sscrp_plan_chg_cd AS SscrpPlanChgCd,
			spi.pmt_st_cd AS PmtStCd,
			spi.pmt_amt AS PmtAmt,
			spi.tot_dc_amt AS TotDcAmt,
			spi.dc_apcl_pmt_amt AS DcAfPmtAmt,
			spi.dc_apcl_pmt_amt_adtx AS Vat,
			spi.lst_pmt_amt AS LstPmtAmt,
			spi.sttl_pmt_amt AS SttlPmtAmt,
			spi.sscrp_plan_comm_rt AS SscrpPlanCommRt,
			spi.sys_sttl_amt AS SysSttlAmt,
			spi.cart_sttl_amt AS CartSttlAmt,
			pu.use_pint AS PmtPint,
			p.pint_cvs_amt*pu.use_pint AS CvsAmt`)
		dbPintAcmlSscrpPlanPmt = dbPintAcmlSscrpPlanPmt.Table("pint_use pu")
		dbPintAcmlSscrpPlanPmt = dbPintAcmlSscrpPlanPmt.Joins("JOIN sscrp_pmt_info spi ON spi.sscrp_pmt_reg_id = pu.reln_ky")
		dbPintAcmlSscrpPlanPmt = dbPintAcmlSscrpPlanPmt.Joins("JOIN pint p ON p.pint_reg_id = pu.pint_reg_id")
		dbPintAcmlSscrpPlanPmt = dbPintAcmlSscrpPlanPmt.Where("pu.mmb_reg_id = ? AND pu.pint_use_no = ?", mmbInfo.MmbRegId, pRequest.PintUseNo)
		if err := dbPintAcmlSscrpPlanPmt.Take(&reply.SscrpPlanPmtDtlsInfo).Error; err != nil {
			utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintUseDtlsInfoInq->Take(&reply.SscrpPlanPmtDtlsInfo)", errCd, errMsg)
			return false, bcnmafiamngcommon.ME0003040001, bcnmafiamngcommon.ME0003040001Msg, reply
		}

	default:
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "PintUseDtlsInfoInq->GetMmbHoldPint")
		return false, bcnmafiamngcommon.ME0003040001, bcnmafiamngcommon.ME0003040001Msg, reply
	}

	return true, "", "", reply
}

// GetMmbHoldPint 회원 보유 포인트 수량 조회
// @Summary : mmb_hold_table 에서 포인트 조회
// @Description :
func GetMmbHoldPint(db *gorm.DB, pMmbRegId string, pPintRegId string) (bool, string, string, bmlmafiapint.MmbHoldPintInfo) {

	// mmb_hold_pint 테이블에서 보유 포인트 조회
	var ret bmlmafiapint.MmbHoldPintInfo
	dbMmbHoldPint := db.Table("mmb_hold_pint mhp")
	dbMmbHoldPint = dbMmbHoldPint.Where("mhp.pint_reg_id = ? AND mhp.mmb_reg_id = ?", pPintRegId, pMmbRegId)
	if err := dbMmbHoldPint.Find(&ret).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "GetMmbHoldPint->Take", err.Error(), fmt.Sprintf("pint_reg_id: %s", pPintRegId))
		return false, bcnmafiamngcommon.ME0003040001, bcnmafiamngcommon.ME0003040001Msg, bmlmafiapint.MmbHoldPintInfo{}
	}

	if dbMmbHoldPint.RowsAffected == 0 {
		srvrTime, _ := utility.GetSrvrTime(db)
		mmbHoldPint := dbmlmafiapint.MmbHoldPint{
			MmbRegId:        pMmbRegId,
			PintRegId:       pPintRegId,
			HoldPint:        0,
			MmbHoldPintStCd: bcnmafiamngpint.MmbHoldPintStCdInProgress,
			Regdt:           srvrTime,
			Regr:            pMmbRegId,
		}
		if err := db.Create(&mmbHoldPint).Error; err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "GetMmbHoldPint->Create", err)
			return false, bcnmafiamngcommon.ME0003040001, bcnmafiamngcommon.ME0003040001Msg, bmlmafiapint.MmbHoldPintInfo{}
		}
		ret.HoldPint = mmbHoldPint.HoldPint
		ret.MmbHoldPintStCd = mmbHoldPint.MmbHoldPintStCd
	}

	return true, "", "", ret
}

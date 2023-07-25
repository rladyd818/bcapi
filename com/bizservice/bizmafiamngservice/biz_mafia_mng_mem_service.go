package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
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
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanListReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanListReply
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
		msp.regdt AS regdt
				`).
		Table("(SELECT * FROM mmb_sscrp_plan WHERE mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)) AS msp", pRequest.MmbNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id").
		Joins("INNER JOIN cart c ON c.cart_reg_id = sp.cart_reg_id AND c.cart_no = ?", pRequest.CartNo).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS004' AND use_yn = 'Y') cc1 ON cc1.com_cd = msp.mmb_sscrp_st_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS003' AND use_yn = 'Y') cc1 ON cc2.com_cd = msp.sscrp_plan_chg_cd")

	if err := d1.Scan(&resp.MmbMgntCartSscrpPlanList).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanListInq-->MmbMgntCartSscrpPlanList-->Scan")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, resp
	}

	return true, "", "", resp
}

// MmbMgntCartSscrpPlanDtlsInq : 회원 관리 카르텔 구독 플랜 상세 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.LegtPmtMetdDtlsInfoInq
// @Return bool, string, string, bmlmafiamngmem.LegtPmtMetdDtlsInfoInqReply
func MmbMgntCartSscrpPlanDtlsInq(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanDtlsReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanDtlsReply) {
	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanDtlsReply

	d1 := db.Select(`
		sp.sscrp_plan_no AS sscrp_plan_no,
		c.cart_nm AS cart_nm,
		sp.sscrp_plan_nm AS sscrp_plan_nm,
		sp.sscrp_mms_cnt AS sscrp_mms_cnt,
		CONCAT(msp.strdt, '~', msp.enddt) AS sscrp_trm,
		spi.lst_pmt_amt AS sscrp_pmt_amt,
		msp.mmb_sscrp_st_cd AS sscrp_st_cd,
		cc1.com_cd_nm AS sscrp_plan_chg_dv,
		sp.sscrp_plan_lvl AS sscrp_plan_lvl,
		msp.regdt AS regdt,
		msp.moddt AS moddt
				`).
		Table("(SELECT * FROM mmb_sscrp_plan WHERE mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)) AS msp", pRequest.MmbNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id AND sp.sscrp_plan_no = ?", pRequest.SscrpPlanNo).
		Joins("INNER JOIN cart c ON c.cart_reg_id = sp.cart_reg_id AND c.cart_no = ?", pRequest.CartNo).
		Joins("INNER JOIN sscrp_pmt_info spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'SS003' AND use_yn = 'Y') cc1 ON cc1.com_cd = msp.sscrp_plan_chg_cd").
		Order("spi.pmtdt DESC").Limit(1)

	if err := d1.Find(&resp).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanDtlsInq-->MmbMgntCartSscrpPlanDtls-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, resp
	}

	return true, "", "", resp
}

// MmbMgntCartSscrpPlanSave : 회원 관리 카르텔 구독 플랜 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.MmbMgntCartSscrpPlanSaveReq
// @Return bool, string, string
func MmbMgntCartSscrpPlanSave(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanSaveReq) (bool, string, string) {

	srvrTime, _ := utility.GetSrvrTime(db)

	d1 := db.Table("mmb_sscrp_plan").
		Where("sscrp_plan_reg_id = (SELECT sp.sscrp_plan_reg_id FROM sscrp_plan sp WHERE sp.sscrp_plan_no = ?) AND mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.SscrpPlanNo, pRequest.MmbNo)
	err := d1.Updates(map[string]interface{}{
		"mmb_sscrp_st_cd": pRequest.SscrpStCd,
		"strdt":           pRequest.SscrpStrDay,
		"enddt":           pRequest.SscrpEndDay,
		"moddt":           srvrTime,
		"modifr":          pAdminInfo.ReqId,
	}).Error
	if err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanSave-->Update", err.Error())
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	return true, "", ""
}

// MmbMgntCartSscrpPlanPmtPtcl : 회원 관리 카르텔 구독 플랜 결제 내역
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtPtclReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtPtclReply
func MmbMgntCartSscrpPlanPmtPtcl(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtPtclReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtPtclReply) {
	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanPmtPtclReply

	d1 := db.Select(`
		spi.pmtdt AS pmtdt,
		spi.pmt_no AS pmt_no,
		CONCAT(spi.sscrp_strdt, '~', spi.sscrp_enddt) AS sscrp_trm,
		spi.sscrp_mms_cnt AS sscrp_mms_cnt,
		spi.sscrp_amt AS sscrp_amt,
		spi.tot_dc_amt AS dc_amt,
		spi.lst_pmt_amt AS pmt_amt,
		spi.pmt_typ_cd AS pmt_typ_cd,
		cc2.com_cd_nm AS pmt_st_nm
				`).
		Table("(SELECT * FROM cart WHERE cart_no = ?) c", pRequest.CartNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.cart_reg_id = c.cart_reg_id").
		Joins("INNER JOIN sscrp_pmt_info spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp = 'PM004' AND use_yn = 'Y') cc2 ON cc2.com_cd = spi.pmt_st_cd")

	if err := d1.Scan(&resp.CartSscrpPlanPmtPtclList).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtPtcl-->CartSscrpPlanPmtPtclList-->Scan")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, resp
	}

	return true, "", "", resp
}

// MmbMgntCartSscrpPlanPmtInfo : 회원 관리 카르텔 구독 플랜 결제 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pLegtPmtMetdDtlsInfoInq *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtInfoReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtInfoReply
func MmbMgntCartSscrpPlanPmtInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtInfoReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtInfoReply) {
	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanPmtInfoReply

	d1 := db.Select(`
		spi.pmtdt AS pmtdt,
		spi.pmt_no AS pmt_no,
		CONCAT(spi.sscrp_strdt, '~', spi.sscrp_enddt) AS sscrp_trm,
		sp.sscrp_plan_nm AS sscrp_plan_nm,
		spi.sscrp_mms_cnt AS sscrp_mms_cnt,
		cc1.com_cd_nm AS pmt_typ,
		cc2.com_cd_nm AS sscrp_plan_chg_dv,
		cc3.com_cd_nm AS pmt_st_nm,
		spi.sscrp_amt AS sscrp_amt,
		spi.tot_dc_amt AS tot_dc_amt,
		spi.dc_apcl_pmt_amt AS dc_af_pmt_amt,
		spi.dc_apcl_pmt_amt_adtx AS vat,
		spi.lst_pmt_amt AS pmt_amt,
		spi.lst_pmt_amt AS lst_pmt_amt,
		spi.sttl_pmt_amt AS sttl_pmt_amt,
		spi.sscrp_plan_comm_rt AS sscrp_plan_comm_rt,
		spi.sys_stll_amt AS sys_stll_amt,
		spi.cart_sttl_amt AS cart_sttl_amt
				`).
		Table("(SELECT * FROM cart WHERE cart_no = ?) c", pRequest.CartNo).
		Joins("INNER JOIN sscrp_plan sp ON sp.cart_reg_id = c.cart_reg_id").
		Joins("INNER JOIN sscrp_pmt_info spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id AND spi.pmt_no = ? AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.PmtNo, pRequest.MmbNo).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp = 'PM003' AND use_yn = 'Y') cc1 ON cc1.com_cd = spi.pmt_typ_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp = 'SS003' AND use_yn = 'Y') cc2 ON cc2.com_cd = spi.sscrp_plan_chg_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp = 'PM004' AND use_yn = 'Y') cc3 ON cc3.com_cd = spi.pmt_st_cd")

	if err := d1.Find(&resp).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, resp
	}

	return true, "", "", resp
}

// MmbMgntCartSscrpPlanPmtDc : 회원 관리 카르텔 구독 플랜 결제 할인
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtDcReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtDcReply
func MmbMgntCartSscrpPlanPmtDc(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtDcReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtDcReply) {
	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanPmtDcReply

	d1 := db.Select(`
		cc1.com_cd_nm AS dc_dv_cd_nm,
		cc2.com_cd_nm AS dc_mthd,
		spd.dc_tgt_amt AS dc_tgt_amt,
		spd.cotrt_dcrt AS cotrt_dcrt,
		spd.fltrt_dc_amt AS fltrt_dc_amt,
		spd.dc_amt AS dc_amt,
		spd.regdt AS regdt
		spi.tot_dc_amt AS tot_dc_amt
				`).
		Table("(SELECT * FROM sscrp_pmt_info WHERE pmt_no = ?) spi ", pRequest.PmtNo).
		Joins("INNER JOIN sscrp_pmt_dc spd ON spd.sscrp_pmt_reg_id = spi.sscrp_pmt_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo).
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp = 'PM006' AND use_yn = 'Y') cc1 ON cc1.com_cd = spd.dc_dv_cd").
		Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp = 'PM007' AND use_yn = 'Y') cc2 ON cc2.com_cd = spd.dv_mthd_cd")

	if err := d1.Find(&resp).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtDc-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, resp
	}

	return true, "", "", resp
}

// MmbMgntCartSscrpPlanPmtCalc : 회원 관리 카르텔 구독 플랜 결제 계산
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtCalcReq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtCalcReply
func MmbMgntCartSscrpPlanPmtCalc(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartSscrpPlanPmtCalcReq) (bool, string, string, bmlmafiamngmem.MmbMgntCartSscrpPlanPmtCalcReply) {
	var resp bmlmafiamngmem.MmbMgntCartSscrpPlanPmtCalcReply

	d1 := db.Select(`
		sp.sscrp_plan_nm AS sscrp_plan_nm,
		sppc.sscrp_amt AS sscrp_amt,
		sppc.sscrpdt_cnt AS sscrpdt_cnt,
		sppc_opdyc_amt AS opdyc_amt,
		sppc.remat_sscrpdt_cnt AS remat_sscrpdt_cnt,
		sppc.remat_sscrp_amt ASremat_sscrp_amt,
		sppc.sscrp_pmt_amt AS sscrp_pmt_amt,
		sppc.regdt AS regdt
				`).
		Table("(SELECT * FROM sscrp_pmt_info WHERE pmt_no = ?) spi ", pRequest.PmtNo).
		Joins("INNER JOIN sscrp_plan_pmt_calc sppc spd ON sppc.sscrp_pmt_reg_id = spi.sscrp_pmt_reg_id AND spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)", pRequest.MmbNo)

	if err := d1.Scan(&resp.CartSscrpPlanPmtCalcList).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "MmbMgntCartSscrpPlanPmtCalc-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, resp
	}

	return true, "", "", resp
}

// SscrpPlanCoinPmtInfo : 구독 플랜 코인 결제 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.SscrpPlanCoinPmtReq
// @Return bool, string, string, bmlmafiamngmem.SscrpPlanCoinPmtReply
func SscrpPlanCoinPmtInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.SscrpPlanCoinPmtReq) (bool, string, string, bmlmafiamngmem.SscrpPlanCoinPmtReply) {
	var resp bmlmafiamngmem.SscrpPlanCoinPmtReply

	d2 := db.Select(`
			spi.blkchn_dv_cd ,
			spi.coin_tkn_ck,
			spi.coin_qnt,
			spi.sll_coin_mrkp_amt,
			spi.sll_pmt_amt,
			spi.sll_key,
			spi.sll_st_cd
			`).
		Table(`(SELECT * FROM sscrp_pmt_imfo WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
		Where(`spi.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo)

	if err := d2.Find(&resp).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPlanCoinPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, resp
	}

	return true, "", "", resp
}

// SscrpPlanLegtPmtInfo : 구독 플랜 법정화폐 결제 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.SscrpPlanLegtPmtReq
// @Return bool, string, string, bmlmafiamngmem.SscrpPlanLegtPmtReply
func SscrpPlanLegtPmtInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.SscrpPlanLegtPmtReq) (bool, string, string, bmlmafiamngmem.SscrpPlanLegtPmtReply) {
	var resp bmlmafiamngmem.SscrpPlanLegtPmtReply

	d1 := db.Select(`
			mlpmi.pmt_metd_no,
			mlpmi.pmt_metd_dv_cd,
			mlpmi.pmt_metd_nm,
			mlpmi.pmt_metd_reg_no,
			spi.legt_pmt_apv_no,
			spi.itlm_mms_cnt,
			spi.legt_trsn_no,
			spi.pg_trsn_no,
			spi.pg_ordr_no,
			spi.pmt_cancldt,
			spi.legt_can_trsn_no,
			`).
		Table(`(SELECT * FROM sscrp_pmt_imfo WHERE pmt_no = ? AND mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)) AS spi`, pRequest.PmtNo, pRequest.MmbNo).
		Joins(`INNER JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = spi.pmt_metd_reg_id`, pRequest.MmbNo)

	if err := d1.Find(&resp).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPlanLegtPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, resp
	}

	return true, "", "", resp
}

// SscrpPlanPintPmtInfo : 구독 플랜 포인트 결제 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.SscrpPlanPintPmtReq
// @Return bool, string, string, bmlmafiamngmem.SscrpPlanPintPmtReply
func SscrpPlanPintPmtInfo(db *gorm.DB, pAdminInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.SscrpPlanPintPmtReq) (bool, string, string, bmlmafiamngmem.SscrpPlanPintPmtReply) {
	var resp bmlmafiamngmem.SscrpPlanPintPmtReply

	d3 := db.Select(`
			p.pint_nm,
			spi.pmt_pint
			spi.pmt_pint * p.pint_cvs_amt
			`).
		Table(`(SELECT * FROM sscrp_pmt_imfo WHERE pmt_no = ?) AS spi`, pRequest.PmtNo).
		Joins(`INNER JOIN pint_use pu ON pu.pint_use_reg_id = spi.pint_user_reg_id AND pu.mmb_reg_id = (SELECT mi.mmb_reg_id FROM mmb_info mi WHERE mi.mmb_no = ?)`, pRequest.MmbNo).
		Joins(`INNER JOIN pint p ON p.pint_reg_id = pu.pint_user_reg_id`)

	if err := d3.Find(&resp).Error; err != nil {
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, "SscrpPlanPintPmtInfo-->Find")
		utility.PrintLog(pAdminInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000302001, err.Error())
		return false, bcnmafiamngcommon.ME000302001, bcnmafiamngcommon.ME000302001Msg, resp
	}

	return true, "", "", resp
}

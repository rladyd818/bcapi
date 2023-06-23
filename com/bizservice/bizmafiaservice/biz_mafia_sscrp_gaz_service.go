package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strings"
)

// SscrpPlanSscrpMmbListInq : 구독 플랜 구독 멤버 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func SscrpPlanSscrpMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SscrpPlanSscrpMmbListReq) (bool, string, string, bmlmafiacart.SscrpPlanSscrpMmbListReply) {
	var resp bmlmafiacart.SscrpPlanSscrpMmbListReply

	srvrTime, _ := utility.GetSrvrTime(db)

	// 구독중인원 Cnt
	d1 := db.Select("spi.mmb_reg_id").Table("sscrp_pmt_info spi")
	d1 = d1.Where("spi.sscrp_strdt =< ? AND api.sscrp_enddt > ? AND mi.nick LIKE ?", srvrTime, "%"+strings.TrimSpace(pRequest.Nick)+"%")
	err := d1.Count(&resp.TotSscrpMmbCnt).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->apvWatgMmbCnt", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
		return false, bcnmafiacommon.E001205001, bcnmafiacommon.E001205001Msg, resp
	}

	// 현재 구독 중 회원목록
	d2 := db.Select(`
				mi.mmb_no,
				mi.nick,
				sp.sscrp_plan_nm,
				spi.sscrp_enddt ,
				mpi.img_logic_path
					`)
	d2 = d2.Table("mmb_info mi")
	d2 = d2.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id")
	d2 = d2.Joins("INNER JOIN sscrp_pmt_info spi ON spi.mmb_reg_id = mi.mmb_reg_id")
	d2 = d2.Joins("INNER JOIN sscrp_plan sp ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id AND sp.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pRequest.CartNo)
	d2 = d2.Where("sscrp_pmt_info.sscrp_strdt <= ? AND sscrp_pmt_info.sscrp_enddt >= ?", srvrTime, srvrTime)

	if len(pRequest.SscrpPlanNo) > 0 {
		d2 = d2.Where("sp.sscrp_plan_no = ?", pRequest.SscrpPlanNo)
	}

	if len(pRequest.Nick) > 0 {
		d2 = d2.Where("mi.nick LIKE ?", "%"+strings.TrimSpace(pRequest.Nick)+"%")
	}

	err = d2.Scan(&resp.SscrpMmbList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PmtMetdListInqReqInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001, err.Error())
		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SscrpMmbList == nil {
		resp.SscrpMmbList = make([]bmlmafiacart.SscrpMmbList, 0)
	}

	return true, "", "", resp
}

// SscrpPlanSscrpEndMmbListInq : 구독 플랜 구독 종료 멤버 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func SscrpPlanSscrpEndMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SscrpPlanSscrpEndMmbListReq) (bool, string, string, bmlmafiacart.SscrpPlanSscrpEndMmbListReply) {
	var resp bmlmafiacart.SscrpPlanSscrpEndMmbListReply

	srvrTime, _ := utility.GetSrvrTime(db)

	// 구독종료인원 Cnt
	d1 := db.Select("spi.mmb_reg_id").Table("sscrp_pmt_info spi")
	d1 = d1.Where("mi.nick LIKE ?", "%"+strings.TrimSpace(pRequest.Nick)+"%")
	d1 = d1.Group("spi.mmb_reg_id")
	d1 = d1.Having("MAX(spi.sscrp_enddt) < ?", srvrTime)
	err := d1.Count(&resp.TotSscrpMmbCnt).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->apvWatgMmbCnt", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
		return false, bcnmafiacommon.E001205001, bcnmafiacommon.E001205001Msg, resp
	}

	// 구독 서비스 비이용자 목록
	d2 := db.Select(`
				mi.mmb_no,
				mi.nick,
				sp.sscrp_plan_no,
				sp.sscrp_plan_nm,
				MAX(spi.sscrp_enddt) AS latest_end_date,
				mpi.file_logic_path
					`)
	d2 = d2.Table("sscrp_plan sp")
	d2 = d2.Joins("INNER JOIN sscrp_pmt_info spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	d2 = d2.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = spi.mmb_reg_id")
	d2 = d2.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id")
	d2 = d2.Where("spi.sscrp_enddt < ? AND mi.nick LIKE ?", srvrTime, "%"+strings.TrimSpace(pRequest.Nick)+"%")
	d2 = d2.Group("mi.mmb_no").Order("spi.sscrp_enddt DESC")
	err = d2.Scan(&resp.SscrpEndMmbList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PmtMetdListInqReqInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001, err.Error())
		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SscrpEndMmbList == nil {
		resp.SscrpEndMmbList = make([]bmlmafiacart.SscrpEndMmbList, 0)
	}

	return true, "", "", resp
}

//// SscrpPlanPmtPtclListInq : 구독 플랜 결제 내역 목록 조회
//// @Summary :
//// @Description :
//// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
//// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
//func SscrpPlanPmtPtclListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SscrpPlanPmtPtclListReq) (bool, string, string, bmlmafiacart.SscrpPlanPmtPtclListReply) {
//	var resp bmlmafiacart.SscrpPlanPmtPtclListReply
//
//	srvrTime, _ := utility.GetSrvrTime(db)
//
//	// 구독종료인원 Cnt
//	d1 := db.Select("spi.mmb_reg_id").Table("sscrp_pmt_info spi")
//	d1 = d1.Where("mi.nick LIKE ?", "%"+strings.TrimSpace(pRequest.Nick)+"%")
//	d1 = d1.Group("spi.mmb_reg_id")
//	d1 = d1.Having("MAX(spi.sscrp_enddt) < ?", srvrTime)
//	err := d1.Count(&resp.TotSscrpMmbCnt).Error
//	if err != nil {
//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->apvWatgMmbCnt", err.Error())
//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
//		return false, bcnmafiacommon.E001205001, bcnmafiacommon.E001205001Msg, resp
//	}
//
//	// 구독 서비스 비이용자 목록
//	d2 := db.Select(`
//				mi.mmb_no,
//				mi.nick,
//				sp.sscrp_plan_no,
//				sp.sscrp_plan_nm,
//				MAX(spi.sscrp_enddt) AS latest_end_date,
//				mpi.file_logic_path
//					`)
//	d2 = d2.Table("sscrp_plan sp")
//	d2 = d2.Joins("INNER JOIN sscrp_pmt_info spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
//	d2 = d2.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = spi.mmb_reg_id")
//	d2 = d2.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id")
//	d2 = d2.Where("spi.sscrp_enddt < ? AND mi.nick LIKE ?", srvrTime, "%"+strings.TrimSpace(pRequest.Nick)+"%")
//	d2 = d2.Group("mi.mmb_no").Order("spi.sscrp_enddt DESC")
//	err = d2.Scan(&resp.SscrpEndMmbList).Error
//	if err != nil {
//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PmtMetdListInqReqInfo-->Scan")
//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001, err.Error())
//		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
//	}
//
//	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
//	if resp.SscrpEndMmbList == nil {
//		resp.SscrpEndMmbList = make([]bmlmafiacart.SscrpEndMmbList, 0)
//	}
//
//	return true, "", "", resp
//}
//
//// SscrpPlanPmtDtlsPtclInq : 구독 플랜 결제 상세 내역 조회
//// @Summary :
//// @Description :
//// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
//// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
//func SscrpPlanPmtDtlsPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SscrpPlanPmtDtlsPtclReq) (bool, string, string, bmlmafiacart.SscrpPlanPmtDtlsPtclReply) {
//	var resp bmlmafiacart.SscrpPlanPmtDtlsPtclReply
//
//	srvrTime, _ := utility.GetSrvrTime(db)
//
//	// 구독종료인원 Cnt
//	d1 := db.Select("spi.mmb_reg_id").Table("sscrp_pmt_info spi")
//	d1 = d1.Where("mi.nick LIKE ?", "%"+strings.TrimSpace(pRequest.Nick)+"%")
//	d1 = d1.Group("spi.mmb_reg_id")
//	d1 = d1.Having("MAX(spi.sscrp_enddt) < ?", srvrTime)
//	err := d1.Count(&resp.TotSscrpMmbCnt).Error
//	if err != nil {
//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ApvWatgMmbListInq-->apvWatgMmbCnt", err.Error())
//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
//		return false, bcnmafiacommon.E001205001, bcnmafiacommon.E001205001Msg, resp
//	}
//
//	// 구독 서비스 비이용자 목록
//	d2 := db.Select(`
//				mi.mmb_no,
//				mi.nick,
//				sp.sscrp_plan_no,
//				sp.sscrp_plan_nm,
//				MAX(spi.sscrp_enddt) AS latest_end_date,
//				mpi.file_logic_path
//					`)
//	d2 = d2.Table("sscrp_plan sp")
//	d2 = d2.Joins("INNER JOIN sscrp_pmt_info spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
//	d2 = d2.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = spi.mmb_reg_id")
//	d2 = d2.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id")
//	d2 = d2.Where("spi.sscrp_enddt < ? AND mi.nick LIKE ?", srvrTime, "%"+strings.TrimSpace(pRequest.Nick)+"%")
//	d2 = d2.Group("mi.mmb_no").Order("spi.sscrp_enddt DESC")
//	err = d2.Scan(&resp.SscrpEndMmbList).Error
//	if err != nil {
//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PmtMetdListInqReqInfo-->Scan")
//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001, err.Error())
//		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
//	}
//
//	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
//	if resp.SscrpEndMmbList == nil {
//		resp.SscrpEndMmbList = make([]bmlmafiacart.SscrpEndMmbList, 0)
//	}
//
//	return true, "", "", resp
//}

// CartSscrpPtclInq : 카르텔 구독 내역 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func CartSscrpPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartSscrpPtclReqInfo) (bool, string, string, bmlmafiacart.CartSscrpPtclReply) {
	var (
		cartNtryStCd string // 카르텔가입상태코드

		resp bmlmafiacart.CartSscrpPtclReply // 회신정보
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	d1 := db.Select("mnci.cart_ntry_st_cd").Table("mmb_ntry_cart_info").
		Where("mnci.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?) AND mnci.mmb_reg_id = ?", pRequest.CartNo, pMmbInfo.MmbRegId)
	err := d1.Find(&cartNtryStCd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PmtMetdListInqReqInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001, err.Error())
		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
	}

	if strings.Compare(cartNtryStCd, bcnmafiacart.CartNtryStJoined) != 0 {
		// 카르텔활동상태가 옳지않아 안됨
		//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "")
		//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001)
		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
	}

	// 현재 구독 중 플랜
	d2 := db.Select(`
				sp.sscrp_plan_no AS pmt_sscrp_plan_no, 
				sp.sscrp_plan_nm AS pmt_sscrp_plan_nm,
				sp.sscrp_amt AS pmt_sscrp_plan_price, 
				sscrp_pmt_info.sscrp_enddt AS pmt_sscrp_enddt, 
				sscrp_plan_img.img_logic_path AS pmt_sscrp_plan_img_url
					`)
	d2 = d2.Table("sscrp_plan sp")
	d2 = d2.Joins("LEFT OUTER JOIN sscrp_plan_img sscrp_plan_img ON sp.sscrp_plan_reg_id = sscrp_plan_img.sscrp_plan_reg_id")
	d2 = d2.Joins("INNER JOIN sscrp_pmt_info sscrp_pmt_info ON sscrp_pmt_info.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	d2 = d2.Where("sscrp_pmt_info.mmb_reg_id = ? AND sp.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pMmbInfo.MmbRegId, pRequest.CartNo)
	d2 = d2.Where("sscrp_pmt_info.sscrp_strdt <= ? AND sscrp_pmt_info.sscrp_enddt >= ?", srvrTime, srvrTime)
	err = d2.Find(&resp.CurSscrpPlan).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PmtMetdListInqReqInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001, err.Error())
		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
	}

	// 현재 카르텔 모든 구독 플랜
	d3 := db.Select(`
				sp.sscrp_plan_no,
				sscrp_plan_img.img_logic_path,
				sp.sscrp_plan_st_cd,
				sp.sscrp_amt, 
				sp.sscrp_plan_nm,
				CASE WHEN ISNULL(sscrp_pmt_info.sscrp_pmt_reg_id) = 0 THEN 'Y' else 'N' END AS sscrp_ptc_yn 
					`)
	d3 = d3.Table("sscrp_plan sp")
	d3 = d3.Joins("LEFT OUTER JOIN sscrp_plan_img sscrp_plan_img ON sp.sscrp_plan_reg_id = sscrp_plan_img.sscrp_plan_reg_id")
	d3 = d3.Joins("INNER JOIN sscrp_pmt_info sscrp_pmt_info ON sscrp_pmt_info.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	d3 = d3.Where("sscrp_pmt_info.mmb_reg_id = ? AND sp.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pMmbInfo.MmbRegId, pRequest.CartNo)
	err = d3.Scan(&resp.CartMmbSscrpPlanList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PmtMetdListInqReqInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001, err.Error())
		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartMmbSscrpPlanList == nil {
		resp.CartMmbSscrpPlanList = make([]bmlmafiacart.CartMmbSscrpPlanList, 0)
	}

	return true, "", "", resp
}

// CartSscrpPlanSscrpPtclInq : 카르텔 구독 플랜 구독 내역 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func CartSscrpPlanSscrpPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SscrpPtclReqInfo) (bool, string, string, bmlmafiacart.SscrpPtclReply) {
	var (
		resp         bmlmafiacart.SscrpPtclReply //회신정보
		cartNtryStCd string                      //카르텔가입상태코드
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	d1 := db.Select("mnci.cart_ntry_st_cd").Table("mmb_ntry_cart_info").
		Where("mnci.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?) AND mnci.mmb_reg_id = ?", pRequest.CartNo, pMmbInfo.MmbRegId)
	err := d1.Find(&cartNtryStCd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PmtMetdListInqReqInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001, err.Error())
		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
	}

	if strings.Compare(cartNtryStCd, bcnmafiacart.CartNtryStJoined) != 0 {
		// 카르텔활동상태가 옳지않아 안됨
		//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "")
		//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001)
		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
	}

	// 현재 카르텔 모든 구독 플랜
	d2 := db.Select(`
				spi.sscrp_plan_nm,
				sppmbi.pmt_metd_nm,
				spi.coin_qnt,
				spi.pmt_amt,
				spi.pmtdt
					`)
	d2 = d2.Table("sscrp_pmt_info spi")
	d2 = d2.Joins("INNER JOIN sscrp_plan_pmt_metd_settp_info sppmsi ON sppmsi.sscrp_plan_pmt_metd_reg_id = spi.sscrp_plan_pmt_metd_reg_id")
	d2 = d2.Joins("INNER JOIN sscrp_plan_pmt_metd_basc_info sppmbi ON sppmbi.sscrp_plan_pmt_metd_basc_reg_id = sppmsi.sscrp_plan_pmt_metd_basc_reg_id")
	d2 = d2.Joins("INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id")
	d2 = d2.Where("sp.sscrp_plan_no = ? AND spi.mmb_reg_id = ? AND sppmsi.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pRequest.SscrpPlanNo, pMmbInfo.MmbRegId, pRequest.CartNo)
	err = d2.Scan(&resp.SscrpPlanSscrpPtclList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PmtMetdListInqReqInfo-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001600001, err.Error())
		return false, bcnmafiacommon.E001600001, bcnmafiacommon.E001600001Msg, resp
	}

	// 기간 검색
	if len(pRequest.SrchYr) > 0 {
		d2 = d2.Where(`spi.pmtdt BETWEEN CONCAT(?, '-01-01') AND CONCAT(? + 1, '01-01')`, pRequest.SrchYr, pRequest.SrchYr)
	} else if len(pRequest.SrchYr) == 0 {
		currentYear := srvrTime.Year()
		d2 = d2.Where(`spi.pmtdt BETWEEN CONCAT(?, '-01-01') AND CONCAT(? + 1, '01-01')`, currentYear, currentYear)
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SscrpPlanSscrpPtclList == nil {
		resp.SscrpPlanSscrpPtclList = make([]bmlmafiacart.SscrpPlanSscrpPtclList, 0)
	}

	return true, "", "", resp
}

package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strconv"
	"strings"
)

// SscrpPlanSscrpMmbListInq : 구독 플랜 구독 멤버 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func SscrpPlanSscrpMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SscrpPlanSscrpMmbListReq) (bool, string, string, bmlmafiacart.SscrpPlanSscrpMmbListReply) {
	var resp bmlmafiacart.SscrpPlanSscrpMmbListReply

	// 페이징 필요?
	//dbApvWatgMmbList := db.Scopes(utility.MblePaginate(int(pApvWatgMmbListReq.PageNo), int(pApvWatgMmbListReq.Pagerecnum), "mnc.cart_mmb_grd_cd ASC, mnc.ntry_reqdt ASC"))
	// 구독중인원 Cnt
	d1 := db.Select("msp.mmb_reg_id").Table("(SELECT * FROM sscrp_plan WHERE cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) sp", pRequest.CartNo).
		Joins("INNER JOIN mmb_sscrp_plan msp ON msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id").
		Joins("INNER JOIN mmb_info mi ON msp.mmb_reg_id = mi.mmb_reg_id")
	d1 = d1.Where("msp.mmb_sscrp_st_cd = ? AND mi.nick LIKE ?", bcnmafiacart.SscrpStSubscribing, "%"+strings.TrimSpace(pRequest.Nick)+"%")
	err := d1.Count(&resp.TotSscrpMmbCnt).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanSscrpMmbListInq-->TotSscrpMmbCnt-->Count", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700001, err.Error())
		return false, bcnmafiacommon.E001700001, bcnmafiacommon.E001700002Msg, resp
	}

	// 현재 구독 중 회원목록
	d2 := db.Select(`
				mi.mmb_no AS sscrp_mmb_no,
				mi.nick AS nick,
				sp.sscrp_plan_nm AS sscrp_plan_nm,
				msp.enddt AS sscrp_enddt,
				mpi.file_logic_path AS prof_img_file_path
					`)
	d2 = d2.Table("(SELECT * FROM sscrp_plan WHERE cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) sp", pRequest.CartNo)
	d2 = d2.Joins("INNER JOIN mmb_sscrp_plan msp ON msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	d2 = d2.Joins("INNER JOIN mmb_info mi ON msp.mmb_reg_id = mi.mmb_reg_id")
	d2 = d2.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id")
	d2 = d2.Where("msp.mmb_sscrp_st_cd = ?", bcnmafiacart.SscrpStSubscribing).Order("msp.enddt DESC")

	if len(pRequest.SscrpPlanNo) > 0 {
		d2 = d2.Where("sp.sscrp_plan_no = ?", pRequest.SscrpPlanNo)
	}

	if len(pRequest.Nick) > 0 {
		d2 = d2.Where("mi.nick LIKE ?", "%"+strings.TrimSpace(pRequest.Nick)+"%")
	}

	err = d2.Scan(&resp.SscrpMmbList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanSscrpMmbListInq-->SscrpMmbList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700002, err.Error())
		return false, bcnmafiacommon.E001700002, bcnmafiacommon.E001700002Msg, resp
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

	// 페이징 필요?
	//dbApvWatgMmbList := db.Scopes(utility.MblePaginate(int(pApvWatgMmbListReq.PageNo), int(pApvWatgMmbListReq.Pagerecnum), "mnc.cart_mmb_grd_cd ASC, mnc.ntry_reqdt ASC"))
	// 구독종료인원 Cnt
	d1 := db.Select("msp.mmb_reg_id").Table("(SELECT * FROM sscrp_plan WHERE cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) sp", pRequest.CartNo)
	d1 = d1.Joins("INNER JOIN mmb_sscrp_plan msp ON msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	d1 = d1.Joins("INNER JOIN mmb_info mi ON msp.mmb_reg_id = mi.mmb_reg_id")
	d1 = d1.Where("NOT EXISTS (SELECT 1 FROM mmb_sscrp_plan WHERE mmb_reg_id = msp.mmb_reg_id AND mmb_sscrp_st_cd = ?)", bcnmafiacart.SscrpStSubscribing)
	d1 = d1.Where("mi.nick LIKE ?", "%"+strings.TrimSpace(pRequest.Nick)+"%")
	d1 = d1.Group("msp.mmb_reg_id")
	err := d1.Count(&resp.TotSscrpEndMmbCnt).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanSscrpEndMmbListInq-->TotSscrpEndMmbCnt-->Count", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700003, err.Error())
		return false, bcnmafiacommon.E001700003, bcnmafiacommon.E001700004Msg, resp
	}

	// 구독 서비스 비이용자 목록
	d2 := db.Select(`
				mi.mmb_no AS sscrp_mmb_no,
				mi.nick AS nick,
				sp.sscrp_plan_nm AS sscrp_plan_nm,
				MAX(msp.enddt) AS sscrp_enddt,
				mpi.file_logic_path AS prof_img_file_path
					`)
	d2 = d2.Table("(SELECT * FROM sscrp_plan WHERE cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) sp", pRequest.CartNo)
	d2 = d2.Joins("INNER JOIN mmb_sscrp_plan msp ON msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	d2 = d2.Joins("INNER JOIN mmb_info mi ON mi.mmb_reg_id = msp.mmb_reg_id")
	d2 = d2.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id")
	d2 = d2.Where("NOT EXISTS (SELECT 1 FROM mmb_sscrp_plan WHERE mmb_reg_id = msp.mmb_reg_id AND mmb_sscrp_st_cd = ?)", bcnmafiacart.SscrpStSubscribing)
	d2 = d2.Where("mi.nick LIKE ?", "%"+strings.TrimSpace(pRequest.Nick)+"%")
	d2 = d2.Group("msp.mmb_reg_id")
	err = d2.Scan(&resp.SscrpEndMmbList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanSscrpEndMmbListInq-->SscrpEndMmbList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700004, err.Error())
		return false, bcnmafiacommon.E001700004, bcnmafiacommon.E001700004Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SscrpEndMmbList == nil {
		resp.SscrpEndMmbList = make([]bmlmafiacart.SscrpEndMmbList, 0)
	}

	return true, "", "", resp
}

// SscrpPlanPmtPtclListInq : 구독 플랜 결제 내역 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func SscrpPlanPmtPtclListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SscrpPlanPmtPtclListReq) (bool, string, string, bmlmafiacart.SscrpPlanPmtPtclListReply) {
	var resp bmlmafiacart.SscrpPlanPmtPtclListReply

	srvrTime, _ := utility.GetSrvrTime(db)

	// 페이징 필요?
	//dbApvWatgMmbList := db.Scopes(utility.MblePaginate(int(pApvWatgMmbListReq.PageNo), int(pApvWatgMmbListReq.Pagerecnum), "mnc.cart_mmb_grd_cd ASC, mnc.ntry_reqdt ASC"))
	// 구독 플랜 결제 내역 목록 조회
	d1 := db.Select(`
				mi.nick AS nick,
				spi.pmt_no AS pmt_no,
				spi.sscrp_plan_nm AS sscrp_plan_nm,
				sppmbi.pmt_metd_nm AS pmt_metd_nm,
				spi.coin_qnt AS pmt_coin_qnt,
				spi.lst_pmt_amt AS pmt_amt,
				spi.pmtdt AS pmtdt
					`)
	d1 = d1.Table("(SELECT * FROM mmb_info WHERE mmb_no = ?) mi", pRequest.SscrpMmbNo)
	d1 = d1.Joins("INNER JOIN sscrp_pmt_info spi ON mi.mmb_reg_id = spi.mmb_reg_id")
	d1 = d1.Joins("INNER JOIN sscrp_plan_pmt_metd_settp_info sppmsi ON sppmsi.sscrp_plan_pmt_metd_reg_id = spi.sscrp_plan_pmt_metd_reg_id AND sppmsi.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)", pRequest.CartNo)
	d1 = d1.Joins("INNER JOIN sscrp_plan_pmt_metd_basc_info sppmbi ON sppmbi.sscrp_plan_pmt_metd_basc_reg_id = sppmsi.sscrp_plan_pmt_metd_basc_reg_id").Order("spi.pmtdt DESC")

	// 기간 검색
	if len(pRequest.SscrpYr) > 0 {
		d1 = d1.Where(`spi.pmtdt BETWEEN CONCAT(?, '-01-01') AND CONCAT(? + 1, '-01-01')`, pRequest.SscrpYr, pRequest.SscrpYr)
	} else if len(pRequest.SscrpYr) == 0 {
		currentYear := srvrTime.Year()
		d1 = d1.Where(`spi.pmtdt BETWEEN CONCAT(?, '-01-01') AND CONCAT(? + 1, '-01-01')`, currentYear, currentYear)
	}

	err := d1.Scan(&resp.PmtPtclList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanPmtPtclListInq-->PmtPtclList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700005, err.Error())
		return false, bcnmafiacommon.E001700005, bcnmafiacommon.E001700005Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.PmtPtclList == nil {
		resp.PmtPtclList = make([]bmlmafiacart.PmtPtclList, 0)
	}

	return true, "", "", resp
}

// SscrpPlanPmtDtlsPtclInq : 구독 플랜 결제 상세 내역 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func SscrpPlanPmtDtlsPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SscrpPlanPmtDtlsPtclReq) (bool, string, string, bmlmafiacart.SscrpPlanPmtDtlsPtclReply) {
	var resp bmlmafiacart.SscrpPlanPmtDtlsPtclReply

	// 구독 플랜 결제 상세 내역 조회
	d1 := db.Select(`
				mi.nick AS nick,
				spi.sscrp_plan_nm AS sscrp_plan_nm,
				spi.pmt_no AS pmt_no,
				CASE WHEN spi.pmt_typ_cd = 'PM00300001' THEN mlpmi.pmt_metd_nm ELSE sppmbi.pmt_metd_nm END AS pmt_metd_nm,
				CASE WHEN spi.pmt_typ_cd = 'PM00300001' THEN SUBSTRING(mlpmi.pmt_metd_reg_no, 1, 4) ELSE '' END AS pmt_metd_reg_no,
				spi.legt_pmt_apv_no AS pmt_apv_no,
				spi.itlm_mms_cnt AS itlm_mms_cnt,
				spi.coin_tkn_cd AS coin_tkn_cd,
				spi.coin_qnt AS pmt_coin_qnt,
				spi.lst_pmt_amt AS lst_pmt_amt,
				spi.pmtdt AS pmtdt
					`)
	d1 = d1.Table("(SELECT * FROM mmb_info WHERE mmb_no = ?) mi", pRequest.SscrpMmbNo)
	d1 = d1.Joins("INNER JOIN sscrp_pmt_info spi ON mi.mmb_reg_id = spi.mmb_reg_id")
	d1 = d1.Joins("INNER JOIN sscrp_plan_pmt_metd_settp_info sppmsi ON sppmsi.sscrp_plan_pmt_metd_reg_id = spi.sscrp_plan_pmt_metd_reg_id")
	d1 = d1.Joins("INNER JOIN sscrp_plan_pmt_metd_basc_info sppmbi ON sppmbi.sscrp_plan_pmt_metd_basc_reg_id = sppmsi.sscrp_plan_pmt_metd_basc_reg_id")
	d1 = d1.Joins("INNER JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = spi.pmt_metd_reg_id AND mlpmi.mmb_reg_id = spi.mmb_reg_id")
	d1 = d1.Where("spi.pmt_no = ?", pRequest.PmtNo)
	err := d1.Find(&resp).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanPmtDtlsPtclInq-->SscrpPlanPmtDtlsPtcl-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700006, err.Error())
		return false, bcnmafiacommon.E001700006, bcnmafiacommon.E001700006Msg, resp
	}

	return true, "", "", resp
}

// CartSscrpSttcInq : 카르텔구독통계조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func CartSscrpSttcInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartSscrpSttcReqInfo) (bool, string, string, bmlmafiacart.CartSscrpSttcReply) {
	var (
		resp bmlmafiacart.CartSscrpSttcReply // 회신정보

		basePlanSttcList []bmlmafiacart.SscrpPlanSttcList // 베이스플랜통계
		zeroPlanSttcList []bmlmafiacart.SscrpPlanSttcList // 제로플랜통계
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 플랜 누적 결제 건수 조회
	d1 := db.Select(`
						t1.cmlt_sscrp_plan_pmt_cnt AS cmlt_sscrp_plan_pmt_cnt,
						DATE_FORMAT(?, '%Y-%m') AS cur_yy_mm,
						t2.cur_mm_pmt_cnt AS cur_mm_pmt_cnt
					`, pRequest.SrchYyMm+"-1").
		Table(`
				(SELECT COUNT(spi.sscrp_pmt_reg_id) AS cmlt_sscrp_plan_pmt_cnt
				FROM sscrp_pmt_info spi 
				INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id AND sp.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE cart_no = ?)
				WHERE sp.sscrp_plan_no LIKE ? AND DATE_FORMAT(spi.pmtdt, '%Y-%m') <= DATE_FORMAT(?, '%Y-%m')) t1,
				(SELECT COUNT(spi.sscrp_pmt_reg_id) AS cur_mm_pmt_cnt
				FROM sscrp_pmt_info spi
				INNER JOIN sscrp_plan sp ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id AND sp.cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE cart_no = ?)
				WHERE sp.sscrp_plan_no LIKE ? AND DATE_FORMAT(spi.pmtdt, '%Y-%m') = DATE_FORMAT(?, '%Y-%m')) t2
				`, pRequest.CartNo, "%"+pRequest.SscrpPlanNo+"%", srvrTime, pRequest.CartNo, "%"+pRequest.SscrpPlanNo+"%", pRequest.SrchYyMm+"-01")

	err := d1.Find(&resp.CmltSscrpPlanPmtInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpSttcInq-->CmltSscrpPlanPmtInfo-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700016, err.Error())
		return false, bcnmafiacommon.E001700016, bcnmafiacommon.E001700015Msg, resp
	}

	// 플랜 월별 통계
	d2 := db.Select(`
				YEAR(spi.pmtdt) AS pmt_yr,
				MONTH(spi.pmtdt) AS pmt_mm,
				COUNT(*) AS mm_pmt_cnt
					`)
	d2 = d2.Table("(SELECT * FROM sscrp_plan WHERE cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) sp", pRequest.CartNo)
	d2 = d2.Joins("INNER JOIN sscrp_pmt_info spi ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id")
	d2 = d2.Group("DATE_FORMAT(spi.pmtdt, '%Y-%m')")
	d2 = d2.Order("DATE_FORMAT(spi.pmtdt, '%Y-%m')")

	if len(pRequest.SrchYyMm) > 0 {
		d2 = d2.Where("DATE_FORMAT(spi.pmtdt, '%Y-%m') BETWEEN DATE_FORMAT(DATE_SUB(? , INTERVAL 7 MONTH), '%Y-%m') AND DATE_FORMAT(?, '%Y-%m')", pRequest.SrchYyMm+"-01", pRequest.SrchYyMm+"-01")
	} else {
		d2 = d2.Where("DATE_FORMAT(spi.pmtdt, '%Y-%m') BETWEEN DATE_FORMAT(DATE_SUB(? , INTERVAL 7 MONTH), '%Y-%m') AND DATE_FORMAT(?, '%Y-%m')", srvrTime, srvrTime)
	}

	err = d2.Scan(&basePlanSttcList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpSttcInq-->basePlanSttcList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700017, err.Error())
		return false, bcnmafiacommon.E001700017, bcnmafiacommon.E001700015Msg, resp
	}

	split := strings.Split(pRequest.SrchYyMm, "-")
	curYear, _ := strconv.ParseInt(split[0], 10, 64)
	curMonth, _ := strconv.ParseInt(split[1], 10, 64)

	startYear := curYear       // 시작년도
	startMonth := curMonth - 7 // 시작월(요청월보다 7개월전부터)

	// 시작월이 0보다 적을경우
	if startMonth <= 0 {
		startYear -= 1
		startMonth += 12
	}

	// 요청한 연월을 기준으로 7개월전부터 결제건수 0 생성
	for year := startYear; year <= curYear; year++ {
		start := int64(1)
		if year == startYear {
			start = startMonth
		}
		end := int64(12)
		if year == curYear {
			end = curMonth
		}

		for month := start; month <= end; month++ {
			payment := bmlmafiacart.SscrpPlanSttcList{
				PmtYr:    year,
				PmtMm:    month,
				MmPmtCnt: int64(0),
			}
			zeroPlanSttcList = append(zeroPlanSttcList, payment)
		}
	}

	// 결제건이 있던 연월과 비교하여 없는 월에는 해당월과 함께 0건 삽입
	for _, baseSttcData := range basePlanSttcList {
		pmtYear := baseSttcData.PmtYr
		pmtMonth := baseSttcData.PmtMm
		pmtCount := baseSttcData.MmPmtCnt

		for i, zeroSttcDate := range zeroPlanSttcList {
			if zeroSttcDate.PmtYr == pmtYear && zeroSttcDate.PmtMm == pmtMonth {
				zeroPlanSttcList[i].MmPmtCnt = pmtCount

				resp.SscrpPlanSttcList = zeroPlanSttcList
			}
		}
	}

	return true, "", "", resp
}

// CartSscrpPtclInq : 카르텔 구독 내역 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func CartSscrpPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartSscrpPtclReqInfo) (bool, string, string, bmlmafiacart.CartSscrpPtclReply) {
	var (
		cartNtryStCd string                          // 카르텔가입상태코드
		resp         bmlmafiacart.CartSscrpPtclReply // 회신정보
	)

	// 카르텔 가입 상태 코드 조회
	d1 := db.Select("mnci.cart_ntry_st_cd").Table("(SELECT * FROM cart WHERE cart_no = ?) c", pRequest.CartNo).
		Joins("INNER JOIN mmb_ntry_cart_info mnci ON mnci.cart_reg_id = c.cart_reg_id").
		Where("mnci.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	err := d1.Find(&cartNtryStCd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPtclInq-->cartNtryStCd-->Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700007, err.Error())
		return false, bcnmafiacommon.E001700007, bcnmafiacommon.E001700008Msg, resp
	}
	// 가입상태 체크
	if strings.Compare(cartNtryStCd, bcnmafiacart.CartNtryStJoined) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPtclInq-->cartNtryStCd-->compare")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700009)
		return false, bcnmafiacommon.E001700009, bcnmafiacommon.E001700009Msg, resp
	}

	// 현재 구독 중 플랜
	d2 := db.Select(`
				sp.sscrp_plan_nm AS pmt_sscrp_plan_nm,
				sp.sscrp_amt AS pmt_sscrp_plan_price,
				msp.enddt AS pmt_sscrp_enddt,
				spi.img_logic_path AS pmt_sscrp_plan_img_url
					`)
	d2 = d2.Table("(SELECT * FROM sscrp_plan WHERE cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) sp", pRequest.CartNo)
	d2 = d2.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id")
	d2 = d2.Joins("INNER JOIN mmb_sscrp_plan msp ON msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id AND msp.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	d2 = d2.Where("msp.mmb_sscrp_st_cd = ?", bcnmafiacart.SscrpStSubscribing)
	err = d2.Find(&resp.CurSscrpPlan).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPtclInq-->CurSscrpPlan-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700010, err.Error())
		return false, bcnmafiacommon.E001700010, bcnmafiacommon.E001700008Msg, resp
	}

	// 현재 카르텔 모든 구독 플랜
	d3 := db.Select(`
				sp.sscrp_plan_no AS sscrp_plan_no,
				spi.img_logic_path AS sscrp_plan_img_url,
				sp.sscrp_plan_st_cd AS sscrp_plan_st_cd,
				sp.sscrp_amt AS sscrp_plan_price,
				sp.sscrp_plan_nm AS sscrp_plan_nm,
				CASE WHEN (SELECT COUNT(sscrp_pmt_reg_id) FROM sscrp_pmt_info WHERE mmb_reg_id = ? AND sscrp_plan_reg_id = sp.sscrp_plan_reg_id) > 0 THEN 'Y' else 'N' END AS sscrp_ptcl_yn
					`, pMmbInfo.MmbRegId)
	d3 = d3.Table("(SELECT * FROM sscrp_plan WHERE cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) sp", pRequest.CartNo)
	d3 = d3.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id")
	d3 = d3.Joins("LEFT OUTER JOIN mmb_sscrp_plan msp ON msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	d3 = d3.Group("sscrp_plan_no")
	err = d3.Scan(&resp.CartMmbSscrpPlanList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPtclInq-->CartMmbSscrpPlanList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700011, err.Error())
		return false, bcnmafiacommon.E001700011, bcnmafiacommon.E001700008Msg, resp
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
func CartSscrpPlanSscrpPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartSscrpPlanSscrpPtclReqInfo) (bool, string, string, bmlmafiacart.CartSscrpPlanSscrpPtclReply) {
	var (
		resp         bmlmafiacart.CartSscrpPlanSscrpPtclReply //회신정보
		cartNtryStCd string                                   //카르텔가입상태코드
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	d1 := db.Select("mnci.cart_ntry_st_cd").Table("(SELECT * FROM cart WHERE cart_no = ?) c", pRequest.CartNo).
		Joins("INNER JOIN mmb_ntry_cart_info mnci ON mnci.cart_reg_id = c.cart_reg_id").
		Where("mnci.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	err := d1.Find(&cartNtryStCd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSscrpPtclInq-->cartNtryStCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700007, err.Error())
		return false, bcnmafiacommon.E001700007, bcnmafiacommon.E001700012Msg, resp
	}
	// 가입상태 체크
	if strings.Compare(cartNtryStCd, bcnmafiacart.CartNtryStJoined) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSscrpPtclInq-->cartNtryStCd-->compare")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700009)
		return false, bcnmafiacommon.E001700009, bcnmafiacommon.E001700009Msg, resp
	}

	// 페이징 필요?
	//dbApvWatgMmbList := db.Scopes(utility.MblePaginate(int(pApvWatgMmbListReq.PageNo), int(pApvWatgMmbListReq.Pagerecnum), "mnc.cart_mmb_grd_cd ASC, mnc.ntry_reqdt ASC"))
	// 플랜별 구독 내역
	d2 := db.Select(`
				spi.sscrp_plan_nm AS sscrp_plan_nm,
				sppmbi.pmt_metd_nm AS pmt_metd_nm,
				spi.coin_qnt AS pmt_coin_qnt,
				spi.pmt_amt AS pmt_amt,
				spi.pmtdt AS pmtdt
					`)
	d2 = d2.Table("(SELECT * FROM sscrp_plan WHERE cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) sp", pRequest.CartNo)
	d2 = d2.Joins("INNER JOIN sscrp_pmt_info spi ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id AND sp.sscrp_plan_no = ? AND spi.mmb_reg_id = ?", pRequest.SscrpPlanNo, pMmbInfo.MmbRegId)
	d2 = d2.Joins("INNER JOIN sscrp_plan_pmt_metd_settp_info sppmsi ON sppmsi.sscrp_plan_pmt_metd_reg_id = spi.sscrp_plan_pmt_metd_reg_id")
	d2 = d2.Joins("INNER JOIN sscrp_plan_pmt_metd_basc_info sppmbi ON sppmbi.sscrp_plan_pmt_metd_basc_reg_id = sppmsi.sscrp_plan_pmt_metd_basc_reg_id")
	d2 = d2.Order("spi.pmtdt DESC")

	if len(pRequest.SrchYr) > 0 {
		d2 = d2.Where(`spi.pmtdt BETWEEN CONCAT(?, '-01-01') AND CONCAT(? + 1, '-01-01')`, pRequest.SrchYr, pRequest.SrchYr)
	} else if len(pRequest.SrchYr) == 0 {
		currentYear := srvrTime.Year()
		d2 = d2.Where(`spi.pmtdt BETWEEN CONCAT(?, '-01-01') AND CONCAT(? + 1, '-01-01')`, currentYear, currentYear)
	}

	// 기간 검색
	err = d2.Scan(&resp.SscrpPlanSscrpPtclList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSscrpPlanSscrpPtclInq-->SscrpPlanSscrpPtclList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700012, err.Error())
		return false, bcnmafiacommon.E001700012, bcnmafiacommon.E001700012Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SscrpPlanSscrpPtclList == nil {
		resp.SscrpPlanSscrpPtclList = make([]bmlmafiacart.SscrpPlanSscrpPtclList, 0)
	}

	return true, "", "", resp
}

// SscrpUnfySscrpPtclInq : 구독통합구독내역요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func SscrpUnfySscrpPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SscrpUnfySscrpPtclReqInfo) (bool, string, string, bmlmafiacart.SscrpUnfySscrpPtclReply) {
	var (
		resp bmlmafiacart.SscrpUnfySscrpPtclReply //회신정보
	)

	// 페이징 필요?
	//dbApvWatgMmbList := db.Scopes(utility.MblePaginate(int(pApvWatgMmbListReq.PageNo), int(pApvWatgMmbListReq.Pagerecnum), "mnc.cart_mmb_grd_cd ASC, mnc.ntry_reqdt ASC"))
	// 통합 구독 목록 조회
	d2 := db.Select(`
				spi.img_logic_path AS sscrp_plan_img_url,
				c.cart_no AS cart_no,
				c.cart_nm AS cart_nm,
				sp.sscrp_plan_nm AS sscrp_plan_nm,
				msp.enddt AS sscrp_enddt
					`)
	d2 = d2.Table("(SELECT * FROM mmb.sscrp_plan WHERE mmb_reg_id = ? AND mmb_sscrp_st_cd = ?) msp", pMmbInfo.MmbRegId, bcnmafiacart.SscrpStSubscribing)
	d2 = d2.Joins("INNER JOIN sscrp_plan sp spi ON sp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id")
	d2 = d2.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	d2 = d2.Order("msp.enddt DESC")
	err := d2.Scan(&resp.SscrpUnfySscrpPtclList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpUnfySscrpPtclInq-->SscrpUnfySscrpPtclList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700013, err.Error())
		return false, bcnmafiacommon.E001700013, bcnmafiacommon.E001700013Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SscrpUnfySscrpPtclList == nil {
		resp.SscrpUnfySscrpPtclList = make([]bmlmafiacart.SscrpUnfySscrpPtclList, 0)
	}

	return true, "", "", resp
}

// SscrpUnfySscrpEndPtclInq : 구독통항구독종료내역요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pPmtMetdListInq *bmlmafiapmt.PmtMetdListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiapmt.PmtMetdListInqReply
func SscrpUnfySscrpEndPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.SscrpUnfySscrpEndPtclReqInfo) (bool, string, string, bmlmafiacart.SscrpUnfySscrpEndPtclReply) {
	var (
		resp bmlmafiacart.SscrpUnfySscrpEndPtclReply //회신정보
	)

	// 페이징 필요?
	//dbApvWatgMmbList := db.Scopes(utility.MblePaginate(int(pApvWatgMmbListReq.PageNo), int(pApvWatgMmbListReq.Pagerecnum), "mnc.cart_mmb_grd_cd ASC, mnc.ntry_reqdt ASC"))
	// 통합 구독 종료 목록 조회
	d2 := db.Select(`
				spi.img_logic_path AS sscrp_plan_img_url,
				c.cart_no AS cart_no,
				c.cart_nm AS cart_nm,
				sp.sscrp_plan_nm AS sscrp_plan_nm,
				msp.enddt AS sscrp_enddt
					`)
	d2 = d2.Table("(SELECT * FROM mmb.sscrp_plan WHERE mmb_reg_id = ? AND mmb_sscrp_st_cd = ?) msp", pMmbInfo.MmbRegId, bcnmafiacart.SscrpStPitchEnd)
	d2 = d2.Joins("INNER JOIN sscrp_plan sp spi ON sp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id")
	d2 = d2.Joins("LEFT OUTER JOIN sscrp_plan_img spi ON spi.sscrp_plan_reg_id = sp.sscrp_plan_reg_id")
	d2 = d2.Order("c.cart_no DESC, msp.enddt DESC")
	err := d2.Scan(&resp.SscrpUnfySscrpEndPtclList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpUnfySscrpEndPtclInq-->SscrpUnfySscrpEndPtclList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700014, err.Error())
		return false, bcnmafiacommon.E001700014, bcnmafiacommon.E001700014Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SscrpUnfySscrpEndPtclList == nil {
		resp.SscrpUnfySscrpEndPtclList = make([]bmlmafiacart.SscrpUnfySscrpEndPtclList, 0)
	}

	return true, "", "", resp
}

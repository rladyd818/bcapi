package biznftservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlnft "bcapi/com/bizmodels/nft"
	dbmlnft "bcapi/database/dbmodels/nft"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

// 패키지 로드시 초기화
func init() {
}

// FaqReg : FAQ 등록
// @Summary FAQ table data 등록
// @Description FAQ table 등록 쿼리 실행
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqReg(db *gorm.DB, pFaqRegReq bmlnft.FaqRegReq, pWebAppTokenInfo bmlcommon.WebAppTokenInfo) (bool, string, string) {

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 등록ID 생성
	faqRegID := utility.MakeBizID("FQ", 4)
	utility.PrintLog(bcncommon.SystemLogDebug, "faqRegID=", faqRegID)

	// Max FAQ 번호 조회
	var maxNoInfo dbmlnft.MaxFaqNoInfo
	if err := db.Select("IFNULL(MAX(faq_no)+1,1) as faq_no").Table("faq_info").First(&maxNoInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "FaqReg->faq_info", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// FAQ 등록
	faqInfo := dbmlnft.FaqInfo{
		FaqRegID: faqRegID,           // faq등록ID
		FaqNo:    maxNoInfo.MaxNo,    // faq번호
		Title:    pFaqRegReq.Title,   // 제목
		Ctt:      pFaqRegReq.Ctt,     // 내용
		FaqDvCd:  pFaqRegReq.FaqDvCd, // faq구분코드
		Regr:     "",                 // 등록자
	}

	if err := tx.Create(&faqInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "", err.Error())
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	//if err := tx.Where(dbmlnft.FaqInfo{FaqRegID: faqRegID}).Attrs(dbmlnft.FaqInfo{FaqNo: maxNoInfo.MaxNo, Title: pFaqRegReq.Title, Ctt: pFaqRegReq.Ctt, Regr: ""}).FirstOrCreate(&faqInfo).Error; err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "", err.Error())
	//	tx.Rollback()
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
	//}

	//if err := tx.Where(dbmlnft.FaqInfo{FaqRegID: faqRegID}).Assign(dbmlnft.FaqInfo{FaqNo: maxNoInfo.MaxNo, Title: pFaqRegReq.Title, Ctt: pFaqRegReq.Ctt, Regr: ""}).FirstOrCreate(&faqInfo).Error; err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "", err.Error())
	//	tx.Rollback()
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
	//}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

// FaqChg : FAQ 수정
// @Summary FAQ table data 수정
// @Description FAQ table 수정 쿼리 실행
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqChg(db *gorm.DB, pFaqRegReq bmlnft.FaqChgReq, pWebAppTokenInfo bmlcommon.WebAppTokenInfo) (bool, string, string) {

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	dtw := tx.Table("faq_info").Where("faq_no = ?", pFaqRegReq.FaqNo)
	err := dtw.Updates(map[string]interface{}{
		"title":     pFaqRegReq.Title,   // 제목
		"ctt":       pFaqRegReq.Ctt,     // 내용
		"faq_dv_cd": pFaqRegReq.FaqDvCd, // faq구분코드
		"moddt":     srvrTime,           // 수정일
		"modifr":    "",                 // 수정자
	}).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "FaqChg-->Updates", err.Error())
		return false, "CM00000001", bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

// FaqDel : FAQ 삭제
// @Summary FAQ table data 삭제
// @Description FAQ table 삭제 쿼리 실행
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqDel(db *gorm.DB, pFaqRegReq bmlnft.FaqDelReq, pWebAppTokenInfo bmlcommon.WebAppTokenInfo) (bool, string, string) {

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	err := tx.Table("faq_info").Where("faq_no = ?", pFaqRegReq.FaqNo).Delete(&dbmlnft.FaqInfo{}).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "FaqDel-->Delete", err)
		return false, "CM00000001", bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

// FaqInfoInq : FAQ 정보 조회
// @Summary FAQ table data 정보 조회
// @Description FAQ table 정보 조회 쿼리 실행
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqInfoInq(db *gorm.DB, pFaqInqReq bmlnft.FaqInqReq, pWebAppTokenInfo bmlcommon.WebAppTokenInfo) (dbmlnft.FaqInqInfo, bool, string, string) {

	var faqInqInfo dbmlnft.FaqInqInfo

	d1 := db.Select(`
	fi.faq_reg_id,
	fi.faq_no,
	fi.title,
	fi.ctt,
	fi.faq_dv_cd,
	cc1.com_cd_nm as faq_dv_nm
	`)
	d1 = d1.Table("faq_info fi")
	d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CM001' AND use_yn = 'Y') cc1 ON cc1.com_cd = fi.faq_dv_cd")
	d1 = d1.Where("faq_no = ?", pFaqInqReq.FaqNo)

	// 정보 검색
	if err := d1.Find(&faqInqInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "FaqInfoInq-->First", err.Error())
		return faqInqInfo, false, "CM00000001", bcncommon.E000100001Msg
	}

	return faqInqInfo, true, "", ""
}

// FaqListInq : FAQ 목록 조회
// @Summary FAQ table data 목록 조회
// @Description FAQ table 목록 조회 쿼리 실행
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqListInq(db *gorm.DB, pFaqListInqReq bmlnft.FaqListInqReq, pWebAppTokenInfo bmlcommon.WebAppTokenInfo) ([]dbmlnft.FaqInqInfo, bool, string, string) {

	var faqInfoList []dbmlnft.FaqInqInfo

	d1 := db.Select(`
	fi.faq_reg_id,
	fi.faq_no,
	fi.title,
	fi.ctt,
	fi.faq_dv_cd,
	cc1.com_cd_nm as menu_nm
	`)
	d1 = d1.Table("faq_info fi")
	d1 = d1.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CM001' AND use_yn = 'Y') cc1 ON cc1.com_cd = fi.faq_dv_cd")

	// 제목 검색
	if len(pFaqListInqReq.Title) > 0 {
		d1 = d1.Where("fi.title like ?", "%"+pFaqListInqReq.Title+"%")
	}

	// 내용 검색
	if len(pFaqListInqReq.Ctt) > 0 {
		d1 = d1.Where("fi.ctt like ?", "%"+pFaqListInqReq.Ctt+"%")
	}

	// 정렬 순서
	d1 = d1.Order("fi.faq_no")

	// 목록 검색
	if err := d1.Scan(&faqInfoList).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "FaqListInq-->Scan", err.Error())
		return faqInfoList, false, "CM00000001", bcncommon.E000100001Msg
	}

	return faqInfoList, true, "", ""
}

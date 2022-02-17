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

	// Max FAQ 번호 조회
	var commMaxNoInfo bmlcommon.CommMaxNoInfo
	if err := db.Select("IFNULL(MAX(faq_no)+1,1) as faq_no").Table("faq_info").First(&commMaxNoInfo).Error; err != nil {
		commMaxNoInfo.MaxNo = 1
	}

	// FAQ 등록
	faqInfo := dbmlnft.FaqInfo{
		FaqRegID: faqRegID,            // faq등록ID
		FaqNo:    commMaxNoInfo.MaxNo, // faq번호
		Title:    pFaqRegReq.Title,    // 제목
		Ctt:      pFaqRegReq.Ctt,      // 내용
		Regr:     "",                  // 등록자
	}

	if err := db.Create(&faqInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "", err.Error())
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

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
func FaqChg(db *gorm.DB, pFaqRegReq bmlnft.FaqChgReq, pWebAppTokenInfo bmlcommon.WebAppTokenInfo) (string, bool, string, string) {
	return "", true, "", ""
}

// FaqDel : FAQ 삭제
// @Summary FAQ table data 삭제
// @Description FAQ table 삭제 쿼리 실행
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqDel(db *gorm.DB, pFaqRegReq bmlnft.FaqDelReq, pWebAppTokenInfo bmlcommon.WebAppTokenInfo) (string, bool, string, string) {
	return "", true, "", ""
}

// FaqInfoInq : FAQ 정보 조회
// @Summary FAQ table data 정보 조회
// @Description FAQ table 정보 조회 쿼리 실행
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqInfoInq(db *gorm.DB, pFaqRegReq bmlnft.FaqRegReq, pWebAppTokenInfo bmlcommon.WebAppTokenInfo) (string, bool, string, string) {
	return "", true, "", ""
}

// FaqListInq : FAQ 목록 조회
// @Summary FAQ table data 목록 조회
// @Description FAQ table 목록 조회 쿼리 실행
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqListInq(db *gorm.DB, pFaqRegReq bmlnft.FaqRegReq, pWebAppTokenInfo bmlcommon.WebAppTokenInfo) (string, bool, string, string) {
	return "", true, "", ""
}

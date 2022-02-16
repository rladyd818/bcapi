package bizsampleservice

import (
	bmlnft "bcapi/com/bizmodels/nft"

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
func FaqReg(db *gorm.DB, pFaqRegReq bmlnft.FaqRegReq) (string, bool, string, string) {
	return "", true, "", ""
}

// FaqChg : FAQ 수정
// @Summary FAQ table data 수정
// @Description FAQ table 수정 쿼리 실행
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqChg(db *gorm.DB, pFaqRegReq bmlnft.FaqChgReq) (string, bool, string, string) {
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
func FaqDel(db *gorm.DB, pFaqRegReq bmlnft.FaqDelReq) (string, bool, string, string) {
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
func FaqInfoInq(db *gorm.DB, pFaqRegReq bmlnft.FaqRegReq) (string, bool, string, string) {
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
func FaqListInq(db *gorm.DB, pFaqRegReq bmlnft.FaqRegReq) (string, bool, string, string) {
	return "", true, "", ""
}

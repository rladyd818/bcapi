package bizsampleservice

import (
	bmlnft "bcapi/com/bizmodels/nft"

	"gorm.io/gorm"
)

// 패키지 로드시 초기화
func init() {
}

// FaqReg : FAQ 등록
// @Summary table 조회
// @Description sample test용 table db query 방법 예제
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqReg(db *gorm.DB, pFaqRegReq bmlnft.FaqRegReq) (string, bool, string, string) {
	return "", true, "", ""
}

// FaqChg : FAQ 수정
// @Summary table 조회
// @Description sample test용 table db query 방법 예제
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqChg(db *gorm.DB, pFaqRegReq bmlnft.FaqChgReq) (string, bool, string, string) {
	return "", true, "", ""
}

// FaqDel : FAQ 삭제
// @Summary table 조회
// @Description sample test용 table db query 방법 예제
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqDel(db *gorm.DB, pFaqRegReq bmlnft.FaqDelReq) (string, bool, string, string) {
	return "", true, "", ""
}

// FaqInfoInq : FAQ 정보 조회
// @Summary table 조회
// @Description sample test용 table db query 방법 예제
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqInfoInq(db *gorm.DB, pFaqRegReq bmlnft.FaqRegReq) (string, bool, string, string) {
	return "", true, "", ""
}

// FaqListInq : FAQ 목록 조회
// @Summary table 조회
// @Description sample test용 table db query 방법 예제
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FaqListInq(db *gorm.DB, pFaqRegReq bmlnft.FaqRegReq) (string, bool, string, string) {
	return "", true, "", ""
}

package biznftservice

import "gorm.io/gorm"

// 패키지 로드시 초기화
func init() {
}

// Test : FAQ 등록
// @Summary FAQ table data 등록
// @Description FAQ table 등록 쿼리 실행
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func Test(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

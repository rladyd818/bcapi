package nftwebapi

import (
	"github.com/gin-gonic/gin"

	bcncommon "bcapi/com/bizconst/common"
)

// 패키지 로드시 초기화
func init() {

}

// FaqRegReq : FAQ 등록 요청
// @Summary FAQ 등록
// @Description FAQ table db data 등록
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func FaqRegReq(c *gin.Context) {

	// db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// FaqChgReq : FAQ 수정 요청
// @Summary FAQ 수정 요청
// @Description FAQ table db data 수정 요청
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func FaqChgReq(c *gin.Context) {
}

// FaqDelReq : FAQ 삭제 요청
// @Summary FAQ 삭제 요청
// @Description FAQ table db data 삭제 요청
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func FaqDelReq(c *gin.Context) {
}

// FaqInfoInqReq : FAQ 정보 조회 요청
// @Summary FAQ 정보 조회 요청
// @Description FAQ table db data 조회 요청
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func FaqInfoInqReq(c *gin.Context) {
}

// FaqListInqReq : FAQ 목록 조회 요청
// @Summary FAQ 목록 조회 요청
// @Description FAQ table db data 목록 조회 요청
// @Accept  json
// @Produce  json
// @Param c *gin.Context
// @Success 200 {object}
// @Failure 400 {string}
func FaqListInqReq(c *gin.Context) {
}

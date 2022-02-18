package nftwebapi

import (
	bmlcommon "bcapi/com/bizmodels/common"
	dbmlnft "bcapi/database/dbmodels/nft"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"

	bcncommon "bcapi/com/bizconst/common"
	bmlnft "bcapi/com/bizmodels/nft"
	biznftservice "bcapi/com/bizservice/biznftservice"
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

	db := c.MustGet("db").(*gorm.DB) // db 연결

	//// 토큰 체크
	var webAppTokenInfo bmlcommon.WebAppTokenInfo
	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA))
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		var faqRegReq bmlnft.FaqRegReq // 요청정보

		// json 요청정보 바인딩
		if err := c.BindJSON(&faqRegReq); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// FAQ 등록 정보 체크
		if len(faqRegReq.Title) > 0 {

			// FAQ 등록
			resultFlag, errCd, errMsg := biznftservice.FaqReg(db, faqRegReq, webAppTokenInfo)

			// 정상 처리 및 오류 정보 회신
			if resultFlag {
				// 정상 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				})
				return
			} else {
				// 오류 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				})
				return
			}

		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100001, bcncommon.E000100001Msg),
			})
			return
		}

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

	db := c.MustGet("db").(*gorm.DB) // db 연결

	//// 토큰 체크
	var webAppTokenInfo bmlcommon.WebAppTokenInfo
	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA))
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		var faqChgReq bmlnft.FaqChgReq // 요청정보

		// json 요청정보 바인딩
		if err := c.BindJSON(&faqChgReq); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// FAQ 등록 정보 체크
		if len(faqChgReq.Title) > 0 {

			// FAQ 등록
			resultFlag, errCd, errMsg := biznftservice.FaqChg(db, faqChgReq, webAppTokenInfo)

			// 정상 처리 및 오류 정보 회신
			if resultFlag {
				// 정상 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				})
				return
			} else {
				// 오류 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				})
				return
			}

		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100001, bcncommon.E000100001Msg),
			})
			return
		}

	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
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

	db := c.MustGet("db").(*gorm.DB) // db 연결

	//// 토큰 체크
	var webAppTokenInfo bmlcommon.WebAppTokenInfo
	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA))
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		var faqDelReq bmlnft.FaqDelReq // 요청정보

		// json 요청정보 바인딩
		if err := c.BindJSON(&faqDelReq); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// FAQ 등록 정보 체크
		if faqDelReq.FaqNo > 0 {

			// FAQ 등록
			resultFlag, errCd, errMsg := biznftservice.FaqDel(db, faqDelReq, webAppTokenInfo)

			// 정상 처리 및 오류 정보 회신
			if resultFlag {
				// 정상 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				})
				return
			} else {
				// 오류 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				})
				return
			}

		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100001, bcncommon.E000100001Msg),
			})
			return
		}

	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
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

	db := c.MustGet("db").(*gorm.DB) // db 연결

	//// 토큰 체크
	var webAppTokenInfo bmlcommon.WebAppTokenInfo
	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA))
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		var faqInqReq bmlnft.FaqInqReq // 요청정보

		// json 요청정보 바인딩
		if err := c.BindJSON(&faqInqReq); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// FAQ 등록 정보 체크
		if faqInqReq.FaqNo > 0 {

			// FAQ 등록
			faqInfo, resultFlag, errCd, errMsg := biznftservice.FaqInfoInq(db, faqInqReq, webAppTokenInfo)

			// info json 생성
			type faqInfoType struct {
				FaqInqInfo dbmlnft.FaqInqInfo `json:"info"`
			}

			faqInfoData := faqInfoType{
				FaqInqInfo: faqInfo,
			}

			// 정상 처리 및 오류 정보 회신
			if resultFlag {
				// 정상 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
					bcncommon.CommonResultD:   faqInfoData,
				})
				return
			} else {
				// 오류 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				})
				return
			}

		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100001, bcncommon.E000100001Msg),
			})
			return
		}

	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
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

	db := c.MustGet("db").(*gorm.DB) // db 연결

	//// 토큰 체크
	var webAppTokenInfo bmlcommon.WebAppTokenInfo
	//tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA))
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenInfo", tokenInfo)
	//utility.PrintLog(bcncommon.SystemLogDebug, "tokenCheck", tokenCheck)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errCd", errCd)
	//utility.PrintLog(bcncommon.SystemLogDebug, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		var faqListInqReq bmlnft.FaqListInqReq // 요청정보

		// json 요청정보 바인딩
		if err := c.BindJSON(&faqListInqReq); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// FAQ 등록 정보 체크
		if len(faqListInqReq.Title) > 0 {

			// FAQ 등록
			faqListInfo, resultFlag, errCd, errMsg := biznftservice.FaqListInq(db, faqListInqReq, webAppTokenInfo)

			// info json 생성
			type faqListInfoType struct {
				FaqInqInfo []dbmlnft.FaqInqInfo `json:"list"`
			}

			faqListInfoData := faqListInfoType{
				FaqInqInfo: faqListInfo,
			}

			// 정상 처리 및 오류 정보 회신
			if resultFlag {
				// 정상 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
					bcncommon.CommonResultD:   faqListInfoData,
				})
				return
			} else {
				// 오류 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				})
				return
			}

		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100001, bcncommon.E000100001Msg),
			})
			return
		}

	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

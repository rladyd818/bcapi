package openapi

import (
	"bcapi/com/bizservice/bizopenservice"
	"net/http"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/utility"

	"github.com/gin-gonic/gin"
)

func init() {
}

// socStart : MEM-28-003 회원 숏플 상세목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func socStart(c *gin.Context) {
	//db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch strings.TrimSpace(c.Param("version")) {
	case bcncommon.V100:

		bizopenservice.SocStart(c.Writer)

		// 정상 처리 및 오류 정보 회신
		if false {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// socLgn : MEM-28-003 회원 숏플 상세목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func socLgn(c *gin.Context) {
	//db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch strings.TrimSpace(c.Param("version")) {
	case bcncommon.V100:

		bizopenservice.SocLgn()

		// 정상 처리 및 오류 정보 회신
		if false {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// socJn : MEM-28-003 회원 숏플 상세목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func socJn(c *gin.Context) {
	//db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch strings.TrimSpace(c.Param("version")) {
	case bcncommon.V100:

		bizopenservice.SocJn(c)
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// socLgot : MEM-28-003 회원 숏플 상세목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func socLgot(c *gin.Context) {
	//db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch strings.TrimSpace(c.Param("version")) {
	case bcncommon.V100:

		bizopenservice.SocLgot(c)

		// 정상 처리 및 오류 정보 회신
		if false {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

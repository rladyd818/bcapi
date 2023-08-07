package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiaevt "bcapi/com/bizmodels/mafia/evt"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {
}

// EvntInfoInqReq : 이벤트 정보 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func EvntInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		evntInqReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaevt.EvntInqReqInfo)}
		if err := c.BindJSON(&evntInqReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 이벤트 정보 조회
		evntInqReplyInfo, resultFlag, errCd, errMsg := bizmafiaservice.EvntInq(db, mmbInfo, evntInqReqInfo.D.(*bmlmafiaevt.EvntInqReqInfo))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   evntInqReplyInfo,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// EvntVotProcReq : 이벤트 투표 처리 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func EvntVotProcReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		votEvntProcReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaevt.VotEvntProcReqInfo)}
		if err := c.BindJSON(&votEvntProcReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 이벤트 투표 처리
		resultFlag, errCd, errMsg := bizmafiaservice.VotEvntProc(db, mmbInfo, votEvntProcReqInfo.D.(*bmlmafiaevt.VotEvntProcReqInfo))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// ExtnEvntInfoInqReq : 외부 이벤트 정보 조회 요청 onus용
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ExtnEvntInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		evntInqReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaevt.ExtnEvntInqReqInfo)}
		if err := c.BindJSON(&evntInqReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 이벤트 정보 조회
		evntInqReplyInfo, resultFlag, errCd, errMsg := bizmafiaservice.ExtnEvntInq(db, mmbInfo, evntInqReqInfo.D.(*bmlmafiaevt.ExtnEvntInqReqInfo))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   evntInqReplyInfo,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// ExtnEvntVotProcReq : 외부 이벤트 투표 처리 요청 onus용
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ExtnEvntVotProcReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		votEvntProcReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiaevt.ExtnVotEvntProcReqInfo)}
		if err := c.BindJSON(&votEvntProcReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 이벤트 투표 처리
		resultFlag, errCd, errMsg := bizmafiaservice.ExtnVotEvntProc(db, mmbInfo, votEvntProcReqInfo.D.(*bmlmafiaevt.ExtnVotEvntProcReqInfo))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

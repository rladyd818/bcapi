package pubmafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlpubmafiaevt "bcapi/com/bizmodels/pubmafia/evt"
	"bcapi/com/bizservice/bizpubmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

func init() {
}

// EvntInfoInqReq : COM-05-007 이벤트 정보 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func EvntInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		evntInqReqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiaevt.EvntInqReqInfo)}
		if err := c.BindJSON(&evntInqReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 이벤트 정보 조회
		evntInqReplyInfo, resultFlag, errCd, errMsg := bizpubmafiaservice.EvntInq(db, mmbInfo, evntInqReqInfo.D.(*bmlpubmafiaevt.EvntInqReqInfo))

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

// ExtnEvntInfoInqReq : COM-05-010 외부 이벤트 정보 조회 onus용
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ExtnEvntInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		evntInqReqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiaevt.ExtnEvntInqReqInfo)}
		if err := c.BindJSON(&evntInqReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 이벤트 정보 조회
		evntInqReplyInfo, resultFlag, errCd, errMsg := bizpubmafiaservice.ExtnEvntInq(db, mmbInfo, evntInqReqInfo.D.(*bmlpubmafiaevt.ExtnEvntInqReqInfo))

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

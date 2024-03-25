package pubmafiaapi

import (
	"bcapi/app"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlpubmafiacommon "bcapi/com/bizmodels/pubmafia/common"
	"bcapi/com/bizservice/bizpubcomservice"
	"bcapi/com/bizservice/bizpubmafiaservice"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"bcapi/lib/utility"
)

// 비로그인용 mmbInfo 생성
func makePubMmbInfo(c *gin.Context) (mmbInfo bmlmafiamem.MmbInfo) {
	mmbInfo.ReqPathTail = utility.GetTail(c.FullPath(), "/")
	mmbInfo.ReqId = ""
	mmbInfo.SessionToken = ""
	mmbInfo.CntnDvCd = bcnmafiamem.CntnDvMblWeb
	mmbInfo.MbleOsCd = bcnmafiamem.MblOsAnd
	return
}

// ComCdInqReq : COM-05-001 공통코드조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ComCdInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		comCdInqReq := bmlcommon.WrapRequestD{D: new(bmlcommon.ComCdInqReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&comCdInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 공통코드 조회
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizpubcomservice.GetComCdList(db, mmbInfo, comCdInqReq.D.(*bmlcommon.ComCdInqReq).ComCdGrpId)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   appSessTknReplyInfo,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// AppVerInfoInqReq : COM-05-006 앱버전 정보조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func AppVerInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiacommon.AppVerInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 공통코드 조회
		resultFlag, errCd, errMsg, resp := bizpubmafiaservice.AppVerInq(db, mmbInfo, reqInfo.D.(*bmlpubmafiacommon.AppVerInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// LgnMainPoupInfoInqReq : COM-05-009 로그인 메인 팝업 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func LgnMainPoupInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		// 공지사항정보조회
		lgnMainPoupInfoReplyInfo, resultFlag, errCd, errMsg := bizpubmafiaservice.LgnMainPoupInfoInq(db, mmbInfo)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   lgnMainPoupInfoReplyInfo,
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

// SysImgListInq : COM-05-012 시스템 이미지 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SysImgListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := makePubMmbInfo(c)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlpubmafiacommon.SysImgListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(app.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizpubmafiaservice.SysImgListInq(db, &mmbInfo, reqInfo.D.(*bmlpubmafiacommon.SysImgListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   reply,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

package mafiaapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	"bcapi/com/bizservice/bizcomservice"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"

	"github.com/gochain/web3"
)

func init() {
}

// AppSessTknCreReq : 앱 세션 토큰 생성 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func AppSessTknCreReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		appSessTknReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.AppSessTknReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&appSessTknReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, memNum := utility.GetMemScrtNoCre(db, 5)
		utility.PrintLog(bcncommon.SystemLogDebug, "AppSessTknCre-->memNum", memNum)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizmafiaservice.AppSessTknCre(db, appSessTknReqInfo.D.(*bmlmafiacommon.AppSessTknReqInfo))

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

// ComCdInqReq : 공통코드 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func ComCdInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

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
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizcomservice.GetComCdList(db, comCdInqReq.D.(*bmlcommon.ComCdInqReq).ComCdGrpId)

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

// MmbInfoReq : 회원정보요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func MmbInfoReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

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
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizcomservice.GetComCdList(db, comCdInqReq.D.(*bmlcommon.ComCdInqReq).ComCdGrpId)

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

// MmbNtryCartListReq : 회원가입카르텔목록요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func MmbNtryCartListReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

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
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizcomservice.GetComCdList(db, comCdInqReq.D.(*bmlcommon.ComCdInqReq).ComCdGrpId)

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

// FrndAddReq : 친구추가요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FrndAddReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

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
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizcomservice.GetComCdList(db, comCdInqReq.D.(*bmlcommon.ComCdInqReq).ComCdGrpId)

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

// FrndDelReq : 친구삭제요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FrndDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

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
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizcomservice.GetComCdList(db, comCdInqReq.D.(*bmlcommon.ComCdInqReq).ComCdGrpId)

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

// MmbBlkReq : 회원차단요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func MmbBlkReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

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
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizcomservice.GetComCdList(db, comCdInqReq.D.(*bmlcommon.ComCdInqReq).ComCdGrpId)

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

// FrndNpotNotcSettpReq : 친구새글알림설정요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func FrndNpotNotcSettpReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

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
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizcomservice.GetComCdList(db, comCdInqReq.D.(*bmlcommon.ComCdInqReq).ComCdGrpId)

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

// ApndFileRegUrlReq : 첨부 파일 등록 URL 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func ApndFileRegUrlReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		apndFileRegUrlReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.ApndFileRegUrlReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&apndFileRegUrlReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 첨부파일등록URL생성
		apndFileRegUrlReplyInfo, resultFlag, errCd, errMsg := bizmafiaservice.ApndFileRegUrl(db, apndFileRegUrlReqInfo.D.(*bmlmafiacommon.ApndFileRegUrlReqInfo))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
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

// function name : TrsnTrmsCommInqReq
// @Summary : 트랜잭션 전송 수수료 조회
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func TrsnTrmsCommInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.TrsnTrmsCommInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		clients := c.MustGet("client").([]web3.Client)
		client := clients[0]

		resultFlag, errCd, errMsg, ret := bizmafiaservice.TrsnTrmsCommInqReqInfo(db, reqInfo.D.(*bmlmafiacommon.TrsnTrmsCommInq), client)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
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

package mafiamngapi

import (
	"net/http"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gin-gonic/gin"
	"github.com/gochain/web3"

	// "github.com/gochain/web3"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"

	// bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	// bmlmafiamngnft "bcapi/com/bizmodels/mafiamng/mngnft"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngwlt "bcapi/com/bizmodels/mafiamng/mngwlt"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"
)

func init() {
}

// MmbWltListInqReq : 회원 지갑 목록 조회 요청
// @Summary : 회원 지갑 목록 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MmbWltListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngwlt.MmbWltListInq))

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

	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltListInq_v2)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MmbWltListInqReqInfo_v2(db, admnInfo, reqInfo.D.(*bmlmafiamngwlt.MmbWltListInq_v2))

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

// MmbWltDtlsInfoInqReq : 회원 지갑 상세 정보 조회 요청
// @Summary : 회원 지갑 상세 정보 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltDtlsInfoInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MmbWltDtlsInfoInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngwlt.MmbWltDtlsInfoInq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltDtlsInfoInq_v2)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MmbWltDtlsInfoInqReqInfo_v2(db, admnInfo, reqInfo.D.(*bmlmafiamngwlt.MmbWltDtlsInfoInq_v2))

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

// MmbWltInfoSaveReq : 회원 지갑 정보 저장 요청
// @Summary : 회원 지갑 정보 저장
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltInfoSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltInfoSave)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.MmbWltInfoSaveReqJob(db, reqInfo.D.(*bmlmafiamngwlt.MmbWltInfoSave), adminInfo)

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

// MmbWltTrscListInqReq : 회원 지갑 거래 목록 조회 요청
// @Summary : 회원 지갑 거래 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltTrscListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltTrscListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MmbWltTrscListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngwlt.MmbWltTrscListInq))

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

// MmbWltExtnWdrwWltListInqReq : 회원 지갑 외부 출금 지갑 목록 조회
// @Summary : 회원 지갑 외부 출금 지갑 목록 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltExtnWdrwWltListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltExtnWdrwWltListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MmbWltExtnWdrwWltListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngwlt.MmbWltExtnWdrwWltListInq))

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

// MmbWltTrscListInqReq : 회원 지갑 입출금 목록 조회 요청
// @Summary : 회원 지갑 입출금 목록 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltDptwdlListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltDptwdlListInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MmbWltDptwdlListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngwlt.MmbWltDptwdlListInq))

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

// MmbWltDptwdlDtlsInfoInqReq : 회원 지갑 입출금 상세 정보 조회 요청
// @Summary : 회원 지갑 입출금 상세 정보 조회 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltDptwdlDtlsInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MmbWltDptwdlDtlsInfoInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInq))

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

// MmbWltDptwdlWdrwProcReq : 회원 지갑 입출금 출금 처리 요청
// @Summary : 회원 지갑 입출금 출금 처리 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltDptwdlWdrwProcReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltDptwdlWdrwProc)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		client := c.MustGet("client").(web3.Client)
		ethsdk := c.MustGet("ethsdk").(*ethclient.Client)
		polygon := c.MustGet("polygon").(web3.Client)

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.MmbWltDptwdlWdrwProcReqJob(db, reqInfo.D.(*bmlmafiamngwlt.MmbWltDptwdlWdrwProc), adminInfo, client, ethsdk, polygon)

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

// MmbWltDptwdlWdrwCanReq : 회원 지갑 입출금 출금 취소 요청
// @Summary : 회원 지갑 입출금 출금 취소 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbWltDptwdlWdrwCanReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngwlt.MmbWltDptwdlWdrwCan)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.MmbWltDptwdlWdrwCanReqJob(db, reqInfo.D.(*bmlmafiamngwlt.MmbWltDptwdlWdrwCan), adminInfo)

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

// MmbWltDptwdlWdrwCanReq : Reap 지갑 일괄 생성 요청
// @Summary : 회원 지갑 입출금 출금 취소 요청
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ReapWltBatchCreateReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.ReapWltBatchCreateReqJob(db, adminInfo)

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

// PolygonWltBatchCreateReq : Polygon 지갑 일괄 생성 요청
// @Summary : Klaytn지갑이 생성된 회원에 한해서 Polygon지갑을 일괄 생성한다.
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PolygonWltBatchCreateReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.PolygonWltBatchCreateReqJob(db, adminInfo)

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

// PolygonWltPswVrfcVerReq : Polygon 지갑 암호 검증 버전
// @Summary : Polygon 지갑의 암호 검증 버전을 Klaytn지갑과 일치하도록 변경한다.
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PolygonWltPswVrfcVerReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.PolygonWltPswVrfcVerReqJob(db, adminInfo)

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

// WltUnfyReq : 지갑 통합 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func WltUnfyReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		resultFlag, errCd, errMsg := bizmafiamngservice.WltUnfyReqJob(db, adminInfo)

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

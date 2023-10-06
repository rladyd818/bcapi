package mafiaapi

import (
	"net/http"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiavtg "bcapi/com/bizmodels/mafia/vtg"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// cartVotBrdListInqReq : VTG-01-001 카르텔 투표 게시판 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotBrdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBrdListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotBrdListInq(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotBrdListInqReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotBrdRegReq : VTG-01-002 카르텔 투표 게시판 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotBrdRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBrdRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotBrdReg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotBrdRegReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotBrdChgReq : VTG-01-003 카르텔 투표 게시판 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotBrdChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBrdChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotBrdChg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotBrdChgReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotBrdDelReq : VTG-01-004 카르텔 투표 게시판 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotBrdDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBrdDelReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotBrdDel(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotBrdDelReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotBrdListChgReq : VTG-01-005 카르텔 투표 게시판 목록 변경 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotBrdListChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBrdListChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotBrdListChg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotBrdListChgReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotBrdDtlsInq : VTG-01-006 카르텔 투표 게시판 상세 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotBrdDtlsInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBrdDtlsInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotBrdDtlsInq(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotBrdDtlsInqReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotBaseInfoTmpSaveReq : VTG-02-001 카르텔 투표 기본 정보 임시 저장 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotBaseInfoTmpSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBaseInfoTmpSaveReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotBaseInfoTmpSave(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotBaseInfoTmpSaveReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotOptoTmpSaveReq : VTG-02-002 카르텔 투표 선택지 임시 저장 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotOptoTmpSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotOptoTmpSaveReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotOptoTmpSave(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotOptoTmpSaveReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotRegReq : VTG-02-003 카르텔 투표 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotReg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotRegReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotBrdPrgrListInq : VTG-03-001 카르텔 투표 게시판 진행 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotBrdPrgrListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBrdPrgrListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotBrdPrgrListInq(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotBrdPrgrListInqReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotBrdEndListInq : VTG-03-002 카르텔 투표 게시판 종료 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotBrdEndListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBrdEndListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotBrdEndListInq(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotBrdEndListInqReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotInfoInq : VTG-03-003 카르텔 투표 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotInfoInqReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotOptoDtlsInfoInq : VTG-03-004 카르텔 투표 선택지 상세 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotOptoDtlsInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotOptoDtlsInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotOptoDtlsInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotOptoDtlsInfoInqReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// mmbCartVotOptoChoRegReq : VTG-03-005 회원 카르텔 투표 선택지 선택 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbCartVotOptoChoRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.MmbCartVotOptoChoRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.MmbCartVotOptoChoReg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.MmbCartVotOptoChoRegReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotComentRegReq : VTG-03-006 카르텔 투표 댓글 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotComentRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotComentRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotComentReg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotComentRegReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotComentChgReq : VTG-03-007 카르텔 투표 댓글 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotComentChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotComentChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotComentChg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotComentChgReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotComentDelReq : VTG-03-008 카르텔 투표 댓글 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotComentDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotComentDelReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotComentDel(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotComentDelReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotComentDclReq : VTG-03-009 카르텔 투표 댓글 신고 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotComentDclReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotComentDclReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotComentDcl(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotComentDclReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartVotMmbListSrtMenuInq : VTG-03-010 카르텔 투표 회원 목록 정렬 메뉴 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartVotMmbListSrtMenuInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotMmbListSrtMenuInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartVotMmbListSrtMenuInq(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotMmbListSrtMenuInqReq))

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
		}

		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100035, bcncommon.E000100035Msg),
		})
		return
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

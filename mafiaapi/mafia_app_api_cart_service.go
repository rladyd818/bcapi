package mafiaapi

import (
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	"net/http"
	"strings"

	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
)

func init() {
}

// RefreshCartMmbGrdAndMakeResponseMap 회원의 카르텔 등급 갱신한 후 응답메시지에 추가 - 카르텔의 모든 서비스 실행 후 등급반영하여 프론트에 반환하는 함수
// 서비스의 응답과 등급을 합치고, 맵으로 반환
func RefreshCartMmbGrdAndMakeResponseMap(c *gin.Context) {
	db := c.MustGet(bcnmafiacommon.CtxKyDB).(*gorm.DB)
	mmbInfo := c.MustGet(bcnmafiacommon.CtxKyMmbInfo).(bmlmafiamem.MmbInfo)
	cartCommonResponse := c.MustGet(bcnmafiacommon.CtxKyCartCommonResponse).(*bmlmafiacart.CartCommonResponse)

	defer func() {
		// 서비스의 응답구조체 지움
		cartCommonResponse.Reply = nil
	}()

	// 카르텔 번호가 없다면
	if len(cartCommonResponse.CartNo) < 0 {
		// 서비스에서 반환된 응답구조체를 gin.H로 감싸고 응답키 'd'에 담아줌
		cartCommonResponse.ResponseD = gin.H{bcncommon.CommonResultD: cartCommonResponse.Reply}
		// 컨텍스트에 업데이트
		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, cartCommonResponse)
		return
	}

	// 등급 갱신
	cartMmbGrdChgInfo, ok, _, _ := bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
		MmbNo:  mmbInfo.MmbNo,
		CartNo: cartCommonResponse.CartNo,
	})

	// 등급 갱신 처리가 안되었다면
	if !ok {
		// 서비스에서 반환된 응답구조체를 gin.H로 감싸고 응답키 'd'에 담아줌
		cartCommonResponse.ResponseD = gin.H{bcncommon.CommonResultD: cartCommonResponse.Reply}
		// 컨텍스트에 업데이트
		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, cartCommonResponse)
		return
	}

	// 서비스의 응답과 등급갱신 응답을 병합
	rtnMap, _ := utility.MergeStructsToField(cartCommonResponse.Reply, &utility.TargetStruct{
		FieldName: "cartl_member_grade_chg_info", // d 안에 생성될 키
		Struct:    cartMmbGrdChgInfo,             // 생성된 키에 저장될 구조체
	})

	// 서비스에서 반환된 응답구조체를 gin.H로 감싸고 응답키 'd'에 담아줌
	cartCommonResponse.ResponseD = gin.H{bcncommon.CommonResultD: rtnMap}
	// 컨텍스트에 업데이트
	c.Set(bcnmafiacommon.CtxKyCartCommonResponse, cartCommonResponse)
}

func MakeResponse(c *gin.Context) {
	cartCommonResponse := c.MustGet(bcnmafiacommon.CtxKyCartCommonResponse).(*bmlmafiacart.CartCommonResponse)

	defer func() {
		// 응답 구조체 지움
		cartCommonResponse.Init()
		cartCommonResponse = nil
	}()

	// D 유뮤 확인
	_, ok := cartCommonResponse.ResponseD[bcncommon.CommonResultD]

	var d, result gin.H

	// d 가 존재한다면
	if ok {
		d = cartCommonResponse.ResponseD
	}

	// 결과
	if cartCommonResponse.ResultFlag {
		// 정상처리
		result = utility.MakeHResultInfo("", "")
	} else {
		// 오류처리
		result = utility.MakeHResultCustomInfo(bcncommon.CommonResultTypeError,
			cartCommonResponse.ErrorCode, cartCommonResponse.ErrorMessage)
	}

	response := utility.AppendD(result, d)
	delete(response, "d")

	// 결과 + d 를 반환
	c.JSON(cartCommonResponse.ResponseHttpCode, response)

}

// CartRegReq : CART-21-003 카르텔 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		cartRegReq := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartRegReq)}
		if err := c.BindJSON(&cartRegReq); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		// 카르텔 등록
		cartRegReply, resultFlag, errCd, errMsg := bizmafiaservice.CartReg(db, mmbInfo, cartRegReq.D.(*bmlmafiacart.CartRegReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   cartRegReply,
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

// cartMainUnfySrchReq : CART-01-001	카르텔  메인  통합  검색
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartMainUnfySrchReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMainUnfySrchReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMainUnfySrch(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMainUnfySrchReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMainUnfySrchReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMainUnfySrchV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMainUnfySrchReq))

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMainUnfySrchReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMainUnfySrchV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMainUnfySrchReq))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// allMmbListSrchReq : // CART-01-002	전체  회원  목록  검색
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func allMmbListSrchReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.AllMmbListSrchReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.AllMmbListSrch(db, mmbInfo, reqInfo.D.(*bmlmafiacart.AllMmbListSrchReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.AllMmbListSrchReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.AllMmbListSrchV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.AllMmbListSrchReq))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// allCartListInqReq : CART-01-003	전체  카르텔  목록  조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func allCartListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.AllCartListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.AllCartListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.AllCartListInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.AllCartListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.AllCartListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.AllCartListInqReq))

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.AllCartListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.AllCartListInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.AllCartListInqReq))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartUnfySrchReq : CART-02-001	카르텔  통합  검색
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartUnfySrchReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUnfySrchReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartUnfySrch(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartUnfySrchReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUnfySrchReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartUnfySrchV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartUnfySrchReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.CartUnfySrchReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartUnfySrchReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartUnfySrchV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartUnfySrchReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartUnfySrchReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartMmbSrchReq : CART-02-002	카르텔  회원  검색
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartMmbSrchReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbSrchReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMmbSrch(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMmbSrchReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbSrchReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMmbSrchV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMmbSrchReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartMmbSrchReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartPostSrchReq : CART-02-003	카르텔  게시물  검색
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartPostSrchReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartPostSrchReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartPostSrch(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartPostSrchReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartPostSrchReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartPostSrchV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartPostSrchReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.CartPostSrchReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartPostSrchReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartPostSrchV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartPostSrchReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartPostSrchReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartMainInfoInqReq : CART-03-001 카르텔 메인 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartMainInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMainInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMainInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMainInfoInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMainInfoInqReqV110)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMainInfoInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMainInfoInqReqV110))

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMainInfoInqReqV110)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMainInfoInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMainInfoInqReqV110))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// rcmdCartListInqReq : CART-03-002 추천 카르텔 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func rcmdCartListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.RcmdCartListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.RcmdCartListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.RcmdCartListInqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.RcmdCartListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.RcmdCartListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.RcmdCartListInqReq))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartNtryReqReq : CART-03-003 카르텔 가입 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartNtryReqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNtryReqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNtryReq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartNtryReqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNtryReqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNtryReqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNtryReqReq))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// shtplBltnAtclListInq : CART-03-004 숏플 게시물 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func shtplBltnAtclListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ShtplBltnAtclListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.ShtplBltnAtclListInq(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.ShtplBltnAtclListInqReq))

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
	case bcncommon.V110:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ShtplBltnAtclListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.ShtplBltnAtclListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.ShtplBltnAtclListInqReq))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// shtplBltnAtclListInq : CART-03-005 동영상 게시물 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func videoPostListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.VideoPostListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.VideoPostListInq(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.VideoPostListInqReq))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartInfoInqReq :  CART-04-001 카르텔 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartInfoInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartInfoInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartInfoInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.CartInfoInqReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartInfoInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartInfoInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.CartInfoInqReq).CartNo,
				})
			}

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
	case bcncommon.V121:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartInfoInqReqV121)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartInfoInqV121(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartInfoInqReqV121))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartInfoInqReqV121).CartNo,
			})
		}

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
	case bcncommon.V122:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartInfoInqReqV121)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartInfoInqV122(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartInfoInqReqV121))

		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
			CartNo:       reqInfo.D.(*bmlmafiacart.CartInfoInqReqV121).CartNo,
			Reply:        reply,
			ResultFlag:   resultFlag,
			ErrorCode:    errCd,
			ErrorMessage: errMsg,
		})
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// bltnAtclListInqReq : CART-04-002 게시글 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func bltnAtclListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BltnAtclListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BltnAtclListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.BltnAtclListInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BltnAtclListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BltnAtclListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BltnAtclListInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.BltnAtclListInqReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BltnAtclListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.BltnAtclListInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BltnAtclListInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.BltnAtclListInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartMenuInqReq : CART-04-003 카르텔 메뉴 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartMenuInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMenuInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMenuInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMenuInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMenuInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMenuInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMenuInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.CartMenuInqReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMenuInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMenuInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMenuInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartMenuInqReq).CartNo,
			})
		}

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
	case bcncommon.V121:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMenuInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMenuInqV121(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMenuInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartMenuInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartMenuBkmkRegReq : CART-04-004 카르텔 메뉴 즐겨찾기 등록/해제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartMenuBkmkRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMenuBkmkRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMenuBkmkReg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMenuBkmkRegReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMenuBkmkRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMenuBkmkRegV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMenuBkmkRegReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartMenuBkmkRegReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartMenuBkmkRegReq : CART-04-005 게시판 유형별 카르텔 메뉴 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func brdTypCbyCartMenuInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		// 구조체에 JSON 배열을 문자열로 변환하려는 시도 때문에 발생하는 것으로 보입니다. 바인딩 시 board_type_code_list 필드에 JSON 배열을 직접 매핑하려 하기 때문입니다.
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdTypCbyCartMenuInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdTypCbyCartMenuInq(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdTypCbyCartMenuInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.BrdTypCbyCartMenuInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartIvtnMmbListInqReq :  CART-05-001 카르텔 초대 회원 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartIvtnMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartIvtnMmbListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartIvtnMmbListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartIvtnMmbListInqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartIvtnMmbListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartIvtnMmbListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartIvtnMmbListInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartIvtnMmbListInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartIvtnReqReq : CART-05-002 카르텔 초대 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartIvtnReqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartIvtnReqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartIvtnReq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartIvtnReqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartIvtnReqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartIvtnReqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartIvtnReqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartIvtnReqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// brdListInqReq : CART-10-001 게시판 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func brdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.BrdListInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdListInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.BrdListInqReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdListInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdListInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.BrdListInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// brdRegReq : CART-10-002 게시판 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func brdRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdReg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.BrdRegReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdRegReqV110)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdRegV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdRegReqV110))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.BrdRegReqV110).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// brdChgReq : CART-10-003 게시판 수정 오청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func brdChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdChg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.BrdChgReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdChgReqV110)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdChgV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdChgReqV110))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.BrdChgReqV110).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdChgReqV110)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdChgV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdChgReqV110))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.BrdChgReqV110).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// brdDelReq : CART-10-004 게시판 삭제 오청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func brdDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdDelReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdDel(db, mmbInfo, reqInfo.D.(*bmlmafiacart.BrdDelReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdDelV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdDelReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.BrdDelReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// brdAuthPlcyInqReq : CART-10-005 게시판 권한 정책 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func brdAuthPlcyInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdAuthPlcyInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdAuthPlcyInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.BrdAuthPlcyInqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdAuthPlcyInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdAuthPlcyInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdAuthPlcyInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.BrdAuthPlcyInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// brdListIdxChgReq : CART-10-006 게시판	목록	순번	수정	요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func brdListIdxChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdListIdxChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdListIdxChg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.BrdListIdxChgReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdListIdxChgReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdListIdxChgV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdListIdxChgReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.BrdListIdxChgReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// BrdActvStSettpReq : 게시판활성상태설정
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func BrdActvStSettpReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdActvStSettpReqInfo)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		resultFlag, errCd, errMsg := bizmafiaservice.BrdActvStSettp(db, mmbInfo, reqInfo.D.(*bmlmafiacart.BrdActvStSettpReqInfo))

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

// postComentListInqReq : CART-15-001	댓글  목록  조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postComentListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentListInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentListInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.PostComentListInqReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentListInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentListInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostComentListInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postComentRegReq : CART-15-002	댓글  등록  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postComentRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentReg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentRegReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentRegV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentRegReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostComentRegReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postComentChgReq : CART-15-003	댓글  수정  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postComentChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentChg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentChgReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentChgReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentChgV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentChgReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostComentChgReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postComentDelReq : CART-15-004	댓글  삭제  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postComentDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentDelReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentDel(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentDelReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentDelV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentDelReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostComentDelReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postComentDclReq : CART-15-005	댓글  신고  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postComentDclReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentDclReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentDcl(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentDclReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentDclReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentDclV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentDclReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostComentDclReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postComentInfoInqReq : CART-15-006	댓글 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postComentInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentInfoInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentInfoInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentInfoInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.PostComentInfoInqReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostComentInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostComentInfoInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostComentInfoInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostComentInfoInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postSymptyRegChgReq : CART-16-001	공감  등록/수정  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postSymptyRegChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostSymptyRegChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostSymptyRegChg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostSymptyRegChgReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostSymptyRegChgReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostSymptyRegChgV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostSymptyRegChgReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostSymptyRegChgReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postSymptyInqReq : CART-16-002	공감  목록  조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postSymptyInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostSymptyInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostSymptyInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostSymptyInqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostSymptyInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostSymptyInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostSymptyInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostSymptyInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// regBrdInqReq : CART-17-001	등록용  게시판  목록  조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func regBrdInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.RegBrdInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.RegBrdInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.RegBrdInqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.RegBrdInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.RegBrdInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.RegBrdInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.RegBrdInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postInfoInqReq : CART-17-002	게시물  정보  조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostInfoInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostInfoInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostInfoInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.PostInfoInqReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostInfoInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostInfoInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostInfoInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postRegReq : CART-17-003	게시물  등록  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostReg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostRegReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostRegV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostRegReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.PostRegReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostRegReqV120)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostRegV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostRegReqV120))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostRegReqV120).CartNo,
			})
		}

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
	case bcncommon.V130:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostRegReqV130)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostRegV130(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostRegReqV130))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostRegReqV130).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postChgReq : CART-17-004	게시물  수정  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostChg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostChgReq))

			// 정상 처리 및 오류 정보 회신
			if resultFlag {
				// 정상 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", errMsg),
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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostChgV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostChgReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.PostChgReq).CartNo,
				})
			}

			// 정상 처리 및 오류 정보 회신
			if resultFlag {
				// 정상 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", errMsg),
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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostChgReqV120)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostChgV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostChgReqV120))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostChgReqV120).CartNo,
			})
		}

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", errMsg),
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
	case bcncommon.V130:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostChgReqV130)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostChgV130(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostChgReqV130))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostChgReqV130).CartNo,
			})
		}

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", errMsg),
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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postDelReq : CART-17-005	게시물  삭제  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostDelReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostDel(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostDelReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostDelV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostDelReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostDelReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postMvgReq : CART-17-006	게시물  이동  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postMvgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostMvgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostMvg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostMvgReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostMvgReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostMvgV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostMvgReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostMvgReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// brdInfoInqReq : CART-17-007 게시판 정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func brdInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.BrdInfoInqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdInfoInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdInfoInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.BrdInfoInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// brdPostListInqReq : CART-17-008 게시판 게시물 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func brdPostListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdPostListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdPostListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.BrdPostListInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdPostListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdPostListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdPostListInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.BrdPostListInqReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.BrdPostListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.BrdPostListInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.BrdPostListInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.BrdPostListInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postDclReq : CART-17-009	게시물 신고 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postDclReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostDclReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.PostDcl(db, mmbInfo, reqInfo.D.(*bmlmafiacart.PostDclReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostDclReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.PostDclV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.PostDclReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.PostDclReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// postApndFileDelReq : // CART-17-010 게시물 첨부파일 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func postApndFileDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.PostApndFileDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		var (
			reply         bmlmafiacart.PostInfoInqReplyV120
			err, txErr    error
			tx            *gorm.DB
			encNew        *utility.ErrNCode
			resultFlag    bool
			errCd, errMsg string
			res           bmlmafiacart.PostInfoInqReq
		)

		encNew = utility.NewEnc(mmbInfo, bcncommon.SystemLogDebug)

		// DB 트랜잭션 시작
		tx = db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
			}

			if !resultFlag {
				tx.Rollback()
				return
			}

			if encNew.ErrCode() != nil {
				utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
				if !encNew.TxSucess() {
					tx.Rollback()
					return
				}
			}

			txErr = tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.NewEnc(mmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
					SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
					Logs(txErr)
				return
			}
		}()

		if err = tx.Error; err != nil {
			encNew.SetTag("tx.Error").
				SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
				SetErr(err).Log()
			return
		}

		res, resultFlag, errCd, errMsg = bizmafiaservice.PostApndFileDel(tx, mmbInfo, reqInfo.D.(*bmlmafiacart.PostApndFileDelReq), encNew)
		if resultFlag && len(errCd) < 1 {
			reply, resultFlag, errCd, errMsg = bizmafiaservice.PostInfoInqV120(tx, &mmbInfo, &res)
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(tx, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: res.CartNo,
				})
			}
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartNotiMttrListInqReq : CART-19-001	공지사항  목록  조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartNotiMttrListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrListInqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrListInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrListInqReq).CartNo,
			})
		}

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

	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrListInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrListInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrListInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartNotiMttrInfoInqReq : CART-19-002	공지사항  정보  조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartNotiMttrInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrInfoInqReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrInfoInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrInfoInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrInfoInqReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrInfoInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrInfoInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrInfoInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartNotiMttrRegReq : CART-19-003	공지사항  등록  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartNotiMttrRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrReg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrRegReq))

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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrRegV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrRegReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrRegReq).CartNo,
				})
			}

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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrRegReqV120)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrRegV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrRegReqV120))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrRegReqV120).CartNo,
			})
		}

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
	case bcncommon.V130:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrRegReqV130)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrRegV130(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrRegReqV130))

		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrRegReqV130).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartNotiMttrChgReq : CART-19-004	공지사항  수정  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartNotiMttrChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrChg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrChgReq))

			// 정상 처리 및 오류 정보 회신
			if resultFlag {
				// 정상 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", errMsg),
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
	case bcncommon.V110:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrChgV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrChgReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrChgReq).CartNo,
				})
			}

			// 정상 처리 및 오류 정보 회신
			if resultFlag {
				// 정상 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", errMsg),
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
	case bcncommon.V120:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrChgReqV120)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrChgV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrChgReqV120))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrChgReqV120).CartNo,
			})
		}

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", errMsg),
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
	case bcncommon.V130:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrChgReqV130)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrChgV130(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrChgReqV130))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrChgReqV130).CartNo,
			})
		}

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", errMsg),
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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// cartNotiMttrDelReq : CART-19-005	공지사항  삭제  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func cartNotiMttrDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrDelReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrDel(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrDelReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotiMttrDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartNotiMttrDelV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotiMttrDelReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartNotiMttrDelReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// notiMttrApndFileDelReq : // CART-19-006 공지사항 첨부파일 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func notiMttrApndFileDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.NotiMttrApndFileDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		var (
			reply         bmlmafiacart.CartNotiMttrInfoInqReplyV120
			err, txErr    error
			tx            *gorm.DB
			encNew        *utility.ErrNCode
			resultFlag    bool
			errCd, errMsg string
			res           bmlmafiacart.CartNotiMttrInfoInqReq
		)

		encNew = utility.NewEnc(mmbInfo, bcncommon.SystemLogDebug)

		// DB 트랜잭션 시작
		tx = db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
			}

			if !resultFlag {
				tx.Rollback()
				return
			}

			if encNew.ErrCode() != nil {
				utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
				if !encNew.TxSucess() {
					tx.Rollback()
					return
				}
			}

			txErr = tx.Commit().Error
			if txErr != nil {
				tx.Rollback()
				utility.NewEnc(mmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
					SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
					Logs(txErr)
				return
			}
		}()

		if err = tx.Error; err != nil {
			encNew.SetTag("tx.Error").
				SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
				SetErr(err).Log()
			return
		}

		res, resultFlag, errCd, errMsg = bizmafiaservice.NotiMttrApndFileDel(tx, mmbInfo, reqInfo.D.(*bmlmafiacart.PostApndFileDelReq), encNew)
		if resultFlag && len(errCd) < 1 {
			reply, resultFlag, errCd, errMsg = bizmafiaservice.CartNotiMttrInfoInqV120(tx, &mmbInfo, &res)
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(tx, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: res.CartNo,
				})
			}
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// onlneCherListInqReq : CART-20-001	한줄응원  목록  조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func onlneCherListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.OnlneCherListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.OnlneCherListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.OnlneCherListInqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.OnlneCherListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.OnlneCherListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.OnlneCherListInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.OnlneCherListInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// onlneCherInfoInqReq : CART-20-002	한줄응원  정보  조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func onlneCherInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.OnlneCherInfoInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.OnlneCherInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.OnlneCherInfoInqReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.OnlneCherInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.OnlneCherInfoInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.OnlneCherInfoInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.OnlneCherInfoInqReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// onlneCherRegReq : CART-20-003	한줄응원  등록  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func onlneCherRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.OnlneCherRegReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.OnlneCherReg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.OnlneCherRegReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.OnlneCherRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.OnlneCherRegV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.OnlneCherRegReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.OnlneCherRegReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// onlneCherChgReq : CART-20-004	한줄응원  수정  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func onlneCherChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.OnlneCherChgReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.OnlneCherChg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.OnlneCherChgReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.OnlneCherChgReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.OnlneCherChgV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.OnlneCherChgReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.OnlneCherChgReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// onlneCherDelReq : CART-20-005	한줄응원  삭제  요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func onlneCherDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.OnlneCherDelReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.OnlneCherDel(db, mmbInfo, reqInfo.D.(*bmlmafiacart.OnlneCherDelReq))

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
	case bcncommon.V110:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.OnlneCherDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.OnlneCherDelV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.OnlneCherDelReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.OnlneCherDelReq).CartNo,
			})
		}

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// ApvWatgMmbListInqReq : 승인대기회원목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ApvWatgMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ApvWatgMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.ApvWatgMmbListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.ApvWatgMmbListReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:
		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.ApvWatgMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.ApvWatgMmbListInqV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.ApvWatgMmbListReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.ApvWatgMmbListReq).CartNo,
			})
		}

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

// CartMmbListInqReq : 카르텔회원목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartMmbListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMmbListReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartMmbListInqV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMmbListReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartMmbListReq).CartNo,
			})
		}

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

// CartMmbApvReq : 카르텔회원승인요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartMmbApvReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.MmbApvInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.CartMmbApv(db, mmbInfo, reqInfo.D.(*bmlmafiacart.MmbApvInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.MmbApvInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartMmbApvV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.MmbApvInfoReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.MmbApvInfoReq).CartNo,
			})
		}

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

// CartMmbApvDelReq : 카르텔회원승인삭제요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartMmbApvDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.MmbApvDelInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.CartMmbApvDel(db, mmbInfo, reqInfo.D.(*bmlmafiacart.MmbApvDelInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.MmbApvDelInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartMmbApvDelV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.MmbApvDelInfoReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.MmbApvDelInfoReq).CartNo,
			})
		}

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

// CartMmbStopReq : 카르텔회원정지요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartMmbStopReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.MmbStopInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.CartMmbStop(db, mmbInfo, reqInfo.D.(*bmlmafiacart.MmbStopInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.MmbStopInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartMmbStopV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.MmbStopInfoReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.MmbStopInfoReq).CartNo,
			})
		}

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

// CartMmbCmplsWtddtReq : 카르텔회원강제탈퇴요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartMmbCmplsWtddtReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.MmbCmplsWtddtInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.CartMmbCmplsWtddt(db, mmbInfo, reqInfo.D.(*bmlmafiacart.MmbCmplsWtddtInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.MmbCmplsWtddtInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartMmbCmplsWtddtV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.MmbCmplsWtddtInfoReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.MmbCmplsWtddtInfoReq).CartNo,
			})
		}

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

// CartStopMmbListInqReq : 카르텔정지회원목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartStopMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartStopMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartStopMmbListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartStopMmbListReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartStopMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartStopMmbListInqV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartStopMmbListReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartStopMmbListReq).CartNo,
			})
		}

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

// CartStopMmbRlsReq : 카르텔정지회원해제요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartStopMmbRlsReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbStopRlsReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.CartStopMmbRls(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMmbStopRlsReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbStopRlsReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartStopMmbRlsV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMmbStopRlsReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartMmbStopRlsReq).CartNo,
			})
		}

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

// CartWtddtReq : 카르텔탈퇴요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartWtddtReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartWtddtInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.CartWtddt(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartWtddtInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartWtddtInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.CartWtddtV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartWtddtInfoReq))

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

// CartClseReq : 카르텔폐쇄요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartClseReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartClseInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.CartClse(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartClseInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartClseInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.CartClseV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartClseInfoReq))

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

// CartChgReq : 카르텔수정요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartChgInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 마이페이지 메인 정보 조회
		resultFlag, errCd, errMsg := bizmafiaservice.CartChg(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartChgInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartChgInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 카르텔 수정
		resultFlag, errCd, errMsg := bizmafiaservice.CartChgV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartChgInfoReq))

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

// CartNtryApvCnfmReq : 카르텔가입승인확인요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNtryApvCnfmReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNtryApvInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 마이페이지 메인 정보 조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartNtryApvCnfm(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartNtryApvInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNtryApvInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 마이페이지 메인 정보 조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartNtryApvCnfmV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartNtryApvInfoReq))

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

// CartSettpInfoInqReq : 카르텔설정정보조회
// @Summary : MAF_074
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSettpInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartSettpInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔본인회원정보조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartSettpInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartSettpInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartSettpInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔본인회원정보조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartSettpInfoInqV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartSettpInfoReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartSettpInfoReq).CartNo,
			})
		}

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

// CartAllMmbSrchReq : 카르텔전체회원검색요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartAllMmbSrchReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartAllMmbSrchInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartAllMmbSrch(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartAllMmbSrchInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartAllMmbSrchInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartAllMmbSrchV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartAllMmbSrchInfoReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartAllMmbSrchInfoReq).CartNo,
			})
		}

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

// CartMmbGrdInfoInqReq : CART-25-002	카르텔 회원 등급정보 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartMmbGrdInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V110:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbGrdInfoInqReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 등급 갱신
		reply, resultFlag, errCd, errMsg := bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMmbGrdInfoInqReq))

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
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// CartNotcInqReq : 카르텔알림조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartNotcInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotcInqInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartNotcInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotcInqInfoReq))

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

	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartNotcInqInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartNotcInqV110(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartNotcInqInfoReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartNotcInqInfoReq).CartNo,
			})
		}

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

// CartMmbGrdListInqReq : 카르텔회원등급목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartMmbGrdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbGrdListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartMmbGrdListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMmbGrdListReq))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartMmbGrdListReq).CartNo,
			})
		}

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

// CartMmbGrdSaveReq : 카르텔회원등급저장요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartMmbGrdSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbGrdSaveReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartMmbGrdSave(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMmbGrdSaveReqInfo))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartMmbGrdSaveReqInfo).CartNo,
			})
		}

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

// CartMmbGrdDelReq : 카르텔회원등급삭제요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartMmbGrdDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbGrdDelReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartMmbGrdDel(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartMmbGrdDelReqInfo))

		// 등급 갱신
		if resultFlag {
			resp.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacart.CartMmbGrdDelReqInfo).CartNo,
			})
		}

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

// SscrpPlanSscrpMmbListInqReq : 구독플랜구독멤버목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SscrpPlanSscrpMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.SscrpPlanSscrpMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.SscrpPlanSscrpMmbListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.SscrpPlanSscrpMmbListReq))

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

// SscrpPlanSscrpEndMmbListInqReq : 구독플랜구독종료멤버목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SscrpPlanSscrpEndMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.SscrpPlanSscrpEndMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.SscrpPlanSscrpEndMmbListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.SscrpPlanSscrpEndMmbListReq))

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

// SscrpPlanPmtPtclListInqReq : 구독플랜결제내역목록조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SscrpPlanPmtPtclListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.SscrpPlanPmtPtclListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.SscrpPlanPmtPtclListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.SscrpPlanPmtPtclListReq))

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

// SscrpPlanPmtDtlsPtclInqReq : 구독플랜결제상세내역조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SscrpPlanPmtDtlsPtclInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.SscrpPlanPmtDtlsPtclReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.SscrpPlanPmtDtlsPtclInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.SscrpPlanPmtDtlsPtclReq))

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

// CartSscrpSttcInqReq : 카르텔 구독 통계 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSscrpSttcInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartSscrpSttcReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartSscrpSttcInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartSscrpSttcReqInfo))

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

// CartSscrpPtclInqReq : 카르텔구독내역조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSscrpPtclInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartSscrpPtclReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartSscrpPtclInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartSscrpPtclReqInfo))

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

// CartSscrpPlanSscrpPtclInqReq : 카르텔구독플랜구독내역조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSscrpPlanSscrpPtclInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartSscrpPlanSscrpPtclReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔전체회원검색
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartSscrpPlanSscrpPtclInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.CartSscrpPlanSscrpPtclReqInfo))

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

// SscrpUnfySscrpPtclInqReq : 구독 통합 구독 내역 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SscrpUnfySscrpPtclInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.SscrpUnfySscrpPtclReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 회원알림조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.SscrpUnfySscrpPtclInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.SscrpUnfySscrpPtclReqInfo))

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

//// ResizeImageReq : 리사이징 테스트
//// @Summary :
//// @Description
//// @Accept  json
//// @Produce  json
//// @Param mmb_no body string  true "mafia member number"
//// @Success 200 {object} object "응답"
//// @Failure 400 {string} string "http status 400"
//func ResizeImageReq(c *gin.Context) {
//	db := c.MustGet("db").(*gorm.DB)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// 요쳥정보
//		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMmbGrdDelReqInfo)}
//
//		// json 요청정보 바인딩
//		if err := c.BindJSON(&reqInfo); err != nil {
//			// 회신
//			c.AbortWithStatus(400)
//			return
//		}
//
//		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
//
//		// 카르텔전체회원검색
//		resultFlag, errCd, errMsg := bizmafiaservice.ResizeImage(db, mmbInfo)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//			})
//			return
//		} else {
//			// 오류 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
//			})
//			return
//		}
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//	}
//}

// SscrpUnfySscrpEndPtclInqReq : 구독 통합 구독 종료 내역 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SscrpUnfySscrpEndPtclInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.SscrpUnfySscrpEndPtclReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 회원알림조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.SscrpUnfySscrpEndPtclInq(db, mmbInfo, reqInfo.D.(*bmlmafiacart.SscrpUnfySscrpEndPtclReqInfo))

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

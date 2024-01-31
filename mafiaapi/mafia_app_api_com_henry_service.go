package mafiaapi

import (
	_ "bcapi/app"
	"net/http"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// mmbNtryCartPostListInqReq : COM-02-007	회원 가입 카르텔 게시물 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func mmbNtryCartPostListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		if false {
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.MmbNtryCartPostListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.MmbNtryCartPostListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.MmbNtryCartPostListInqReq))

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
			reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.MmbNtryCartPostListInqReq)}
			if err := c.BindJSON(&reqInfo); err != nil {
				if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
					c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
				} else {
					c.AbortWithStatus(400)
				}
				return
			}

			reply, resultFlag, errCd, errMsg := bizmafiaservice.MmbNtryCartPostListInqV110(db, &mmbInfo, reqInfo.D.(*bmlmafiacommon.MmbNtryCartPostListInqReq))
			// 등급 갱신
			if resultFlag {
				reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
					MmbNo:  mmbInfo.MmbNo,
					CartNo: reqInfo.D.(*bmlmafiacommon.MmbNtryCartPostListInqReq).CartNo,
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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.MmbNtryCartPostListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.MmbNtryCartPostListInqV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacommon.MmbNtryCartPostListInqReq))
		// 등급 갱신
		if resultFlag {
			reply.CartMmbGrdChgInfo, _, _, _ = bizmafiaservice.CartMmbGrdInfoInq(db, &mmbInfo, &bmlmafiacart.CartMmbGrdInfoInqReq{
				MmbNo:  mmbInfo.MmbNo,
				CartNo: reqInfo.D.(*bmlmafiacommon.MmbNtryCartPostListInqReq).CartNo,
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

// sysImgListInq : COM-05-012 시스템 이미지 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sysImgListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.SysImgListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SysImgListInq(db, &mmbInfo, reqInfo.D.(*bmlmafiacommon.SysImgListInqReq))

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

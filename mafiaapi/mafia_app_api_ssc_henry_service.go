package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

// sscrpBrdReg : SSC-01-001 구독 게시판 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpBrdReg(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpBrdRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpBrdReg(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpBrdRegReq))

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

// sscrpBrdChg : SSC-01-002 구독 게시판 수정 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpBrdChg(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpBrdChgReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpBrdChg(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpBrdChgReq))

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

// sscrpBrdDel : SSC-01-003 구독 게시판 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpBrdDel(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpBrdDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpBrdDel(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpBrdDelReq))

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

// sscrpPostInfoInq : "SSC-02-001	구독 게시물 정보 조회"
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpPostInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpPostInfoInq(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostInfoInqReq))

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

// sscrpPostReg : "SSC-02-002	구독 게시물 등록 요청"
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpPostReg(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpPostReg(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostRegReq))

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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostRegReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		var (
			reply                 bmlmafiassc.SscrpPostInfoInqReply4SscrpPostRegReplyV110
			postRegResult         bmlmafiassc.SscrpPostRegReplyV110
			sscrpPostInfoInqReply bmlmafiassc.SscrpPostInfoInqReply
			resultFlag            bool
			errCd, errMsg         string
		)
		postRegResult, resultFlag, errCd, errMsg = bizmafiaservice.SscrpPostRegV110(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostRegReq))
		reply.StrmVideoFileList = postRegResult.StrmVideoFileList

		if resultFlag {
			var pRequest bmlmafiassc.SscrpPostInfoInqReq
			pRequest.MmbNo = reqInfo.D.(*bmlmafiassc.SscrpPostRegReq).MmbNo
			pRequest.CartNo = reqInfo.D.(*bmlmafiassc.SscrpPostRegReq).CartNo
			pRequest.BrdNo = reqInfo.D.(*bmlmafiassc.SscrpPostRegReq).BrdNo
			pRequest.BltnNo = postRegResult.BltnNo
			sscrpPostInfoInqReply, resultFlag, errCd, errMsg = bizmafiaservice.SscrpPostInfoInq(db, &mmbInfo, &pRequest)
			_ = utility.RecastStruct(sscrpPostInfoInqReply, &reply)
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

// sscrpPostChg : "SSC-02-003	구독 게시물 수정 요청"
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpPostChg(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostChgReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpPostChg(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostChgReq))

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

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostChgReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		var (
			reply                 bmlmafiacart.CartNotiMttrInfoInqReply4CartNotiMttrRegV130
			sscrpPostChgReply     bmlmafiassc.SscrpPostChgReplyV110
			sscrpPostInfoInqReply bmlmafiassc.SscrpPostInfoInqReply
			resultFlag            bool
			errCd, errMsg         string
		)

		sscrpPostChgReply, resultFlag, errCd, errMsg = bizmafiaservice.SscrpPostChgV110(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostChgReq))
		reply.StrmVideoFileList = sscrpPostChgReply.StrmVideoFileList

		if resultFlag {
			var pRequest bmlmafiassc.SscrpPostInfoInqReq
			pRequest.MmbNo = reqInfo.D.(*bmlmafiassc.SscrpPostRegReq).MmbNo
			pRequest.CartNo = reqInfo.D.(*bmlmafiassc.SscrpPostRegReq).CartNo
			pRequest.BrdNo = reqInfo.D.(*bmlmafiassc.SscrpPostRegReq).BrdNo
			pRequest.BltnNo = sscrpPostChgReply.BltnNo
			sscrpPostInfoInqReply, resultFlag, errCd, errMsg = bizmafiaservice.SscrpPostInfoInq(db, &mmbInfo, &pRequest)
			_ = utility.RecastStruct(sscrpPostInfoInqReply, &reply)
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

// sscrpPostDel : "SSC-02-004	구독 게시물 삭제 요청"
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpPostDel(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpPostDel(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostDelReq))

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

// sscrpPostMvg : "SSC-02-005	구독 게시물 이동 요청"
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpPostMvg(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostMvgReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpPostMvg(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostMvgReq))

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

// sscrpPostApndFileDelReq : SSC-02-006 구독 게시물 첨부파일 삭제 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpPostApndFileDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostApndFileDelReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		var (
			reply         bmlmafiassc.SscrpPostInfoInqReply
			err, txErr    error
			tx            *gorm.DB
			encNew        *utility.ErrNCode
			resultFlag    bool
			errCd, errMsg string
			res           bmlmafiassc.SscrpPostInfoInqReq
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

		res, resultFlag, errCd, errMsg = bizmafiaservice.SscrpPostApndFileDel(tx, mmbInfo, reqInfo.D.(*bmlmafiacart.PostApndFileDelReq), encNew)
		if resultFlag && len(errCd) < 1 {
			reply, resultFlag, errCd, errMsg = bizmafiaservice.SscrpPostInfoInq(tx, &mmbInfo, &res)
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

// sscrpPostApndFileDnld : "SSC-02-006	구독 게시물 첨부파일 다운로드 - 파일 스트림"
// @Summary :
// @Description
func sscrpPostApndFileDnld(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		var (
			req *bmlmafiassc.SscrpPostApndFileDnldReq
			//fileKey string
			result *s3.GetObjectOutput
			encNew *utility.ErrNCode
		)

		// 요청 파라미터를 구조체에 매핑
		if err := c.ShouldBindQuery(&req); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		result, _, encNew = bizmafiaservice.SscrpPostApndFileDnld(db, req)

		// 정상 처리 및 오류 정보 회신
		if encNew.ErrCode() != nil {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, encNew.Code(), encNew.Msg()),
			})
			return
		} else {
			// DataFromReader() 에서 누락되고 있어서 추가함. 버그??
			c.Writer.Header().Set("Content-Type", *result.ContentType)
			// 파일 다운로드 응답 설정
			c.DataFromReader(200, result.ContentLength, *result.ContentType, result.Body, nil)
			defer result.Body.Close()
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// sscrpBltnatclMvgSscrpBrdListInq : SSC-02-007 구독 게시글 이동 구독 게시판 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpBltnatclMvgSscrpBrdListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpBltnatclMvgSscrpBrdListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpBltnatclMvgSscrpBrdListInq(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpBltnatclMvgSscrpBrdListInqReq))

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

// sscrpPostCpySscrpBrdListInq : SSC-02-008 구독 게시물 복사 구독 게시판 목록 조회
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpPostCpySscrpBrdListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostCpySscrpBrdListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpPostCpySscrpBrdListInq(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostCpySscrpBrdListInqReq))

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

// sscrpPostApndFileUrlDnld : "SSC-02-009	구독 게시물 첨부파일 Url 다운로드 - 파일 스트림"
// @Summary :
// @Description
func sscrpPostApndFileUrlDnld(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		var (
			req *bmlmafiassc.SscrpPostApndFileUrlDnldReq
			//fileKey string
			result *s3.GetObjectOutput
			encNew *utility.ErrNCode
		)

		// 요청 파라미터를 구조체에 매핑
		if err := c.ShouldBindQuery(&req); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		result, encNew = bizmafiaservice.SscrpPostApndFileUrlDnld(db, req)

		// 정상 처리 및 오류 정보 회신
		if encNew.ErrCode() != nil {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, encNew.Code(), encNew.Msg()),
			})
			return
		} else {
			// DataFromReader() 에서 누락되고 있어서 추가함. 버그??
			c.Writer.Header().Set("Content-Type", *result.ContentType)
			// 파일 다운로드 응답 설정
			c.DataFromReader(http.StatusOK, result.ContentLength, *result.ContentType, result.Body, nil)
			defer result.Body.Close()
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// sscrpPostApndFileUrlDnldBlb : "SSC-02-010	구독 게시물 첨부파일 Url 다운로드 - blob"
// @Summary :
// @Description
func sscrpPostApndFileUrlDnldBlb(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:
		var (
			req *bmlmafiassc.SscrpPostApndFileUrlDnldReq
			//result      *s3.GetObjectOutput
			encNew      *utility.ErrNCode
			blobData    []byte
			filenameExt string
		)

		// 요청 파라미터를 구조체에 매핑
		if err := c.ShouldBindQuery(&req); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		blobData, filenameExt, encNew = bizmafiaservice.SscrpPostApndFileUrlDnldBlb(db, req)

		// 정상 처리 및 오류 정보 회신
		if encNew.ErrCode() != nil {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, encNew.Code(), encNew.Msg()),
			})
			return
		} else {
			// DataFromReader() 에서 누락되고 있어서 추가함. 버그??
			//c.Writer.Header().Set("Content-Type", *result.ContentType)
			// 파일 다운로드 응답 설정
			//c.DataFromReader(http.StatusOK, result.ContentLength, *result.ContentType, result.Body, nil)

			// 응답 헤더 설정
			c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filenameExt))
			c.Header("Content-Type", "application/octet-stream")
			c.Header("Content-Length", fmt.Sprintf("%d", len(blobData)))

			// 바이트 슬라이스를 응답 바디로 쓰기
			c.Writer.WriteHeader(http.StatusOK)
			c.Writer.Write(blobData)

			//defer result.Body.Close()
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// sscrpPostComentListInq : "SSC-03-001	구독 게시물 댓글 목록 조회"
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string true "회원번호"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func sscrpPostComentListInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostComentListInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpPostComentListInq(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostComentListInqReq))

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

// SSC-03-002 구독 게시물 댓글 정보 조회
// @Summary :
// @Description :
// @Accept  json
// @Produce  json
// @Success 200 {string} ok
// @Failure 200 {string} ERR
// @Router /ssc/subscrppostcommentinfoinquiry [post]
// @Param v header string true "Version (e.g., 1.0.0)" default "1.0.0"
// @Param a header string false "Token"
// @Security ApiKeyAuth
// @Security OAuth2Implicit[write, read]
// @Header 200 {string} v "1.0.0"
func sscrpPostComentInfoInq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiassc.SscrpPostComentInfoInqReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
			} else {
				c.AbortWithStatus(400)
			}
			return
		}

		reply, resultFlag, errCd, errMsg := bizmafiaservice.SscrpPostComentInfoInq(db, &mmbInfo, reqInfo.D.(*bmlmafiassc.SscrpPostComentInfoInqReq))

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

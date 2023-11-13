package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiavtg "bcapi/com/bizmodels/mafia/vtg"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

// CartVotBaseInfoRegReq : 카르텔투표기본정보등록요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotBaseInfoRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBaseInfoRegReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔투표기본정보등록
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartVotBaseInfoReg(db, &mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotBaseInfoRegReqInfo))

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

// CartVotBaseInfoInqReq : 카르텔투표기본정보조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotBaseInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotBaseInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		// 카르텔투표기본정보조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartVotBaseInfoInq(db, mmbInfo, appTokenInfo, reqInfo.D.(*bmlmafiavtg.CartVotBaseInfoReq))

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

// PrgrCartVotBaseInfoChgReq : 진행카르텔투표기본정보수정요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PrgrCartVotBaseInfoChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.PrgrCartVotChgReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 회원알림조회
		resultFlag, errCd, errMsg := bizmafiaservice.PrgrCartVotBaseInfoChg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.PrgrCartVotChgReqInfo))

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

// TmpRsvCartVotBaseInfoChgReq : 예약임시카르텔투표기본정보수정요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func TmpRsvCartVotBaseInfoChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.TmpRsvCartVotChgReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 회원알림조회
		resultFlag, errCd, errMsg := bizmafiaservice.TmpRsvCartVotBaseInfoChg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.TmpRsvCartVotChgReqInfo))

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

// CartVotOptoRegReq : 카르텔투표선택지등록요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotOptoRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotOptoRegReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 회원알림조회
		resultFlag, errCd, errMsg := bizmafiaservice.CartVotOptoReg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotOptoRegReqInfo))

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

// CartVotOptoListInqReq : 카르텔투표선택지목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotOptoListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotOptoListReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		// 회원알림조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartVotOptoListInq(db, mmbInfo, appTokenInfo, reqInfo.D.(*bmlmafiavtg.CartVotOptoListReqInfo))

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

// CartVotOptoInfoInqReq : 카르텔투표선택지정보조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotOptoInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotOptoInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		// 회원알림조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartVotOptoInfoInq(db, mmbInfo, appTokenInfo, reqInfo.D.(*bmlmafiavtg.CartVotOptoInfoReq))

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

// PrgrCartVotOptoChgReq : 진행카르텔투표선택지수정요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PrgrCartVotOptoChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.PrgrCartVotOptoChgReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 회원알림조회
		resultFlag, errCd, errMsg := bizmafiaservice.PrgrCartVotOptoChg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.PrgrCartVotOptoChgReqInfo))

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

// TmpRsvCartVotOptoChgReq : 임시예약카르텔투표선택지수정요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func TmpRsvCartVotOptoChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.TmpRsvCartVotOptoChgReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 회원알림조회
		resultFlag, errCd, errMsg := bizmafiaservice.TmpRsvCartVotOptoChg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.TmpRsvCartVotOptoChgReqInfo))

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

// CartVotOptoDelReq : 카르텔투표선택지삭제요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotOptoDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotOptoDelReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 회원알림조회
		resultFlag, errCd, errMsg := bizmafiaservice.CartVotOptoDel(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotOptoDelReqInfo))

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

// CartVotTmpSaveRegReq : 카르텔투표임시저장등록요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotTmpSaveRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotTmpSaveRegReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 회원알림조회
		resultFlag, errCd, errMsg := bizmafiaservice.CartVotTmpSaveReg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotTmpSaveRegReqInfo))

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

// CartVotMgntPrgrListInqReq : 카르텔투표관리진행목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotMgntPrgrListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotMgntPrgrListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		// 회원알림조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartVotMgntPrgrListInq(db, mmbInfo, appTokenInfo, reqInfo.D.(*bmlmafiavtg.CartVotMgntPrgrListReq))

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

// CartVotMgntRsvListInqReq : 카르텔투표관리예약목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotMgntRsvListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotMgntRsvListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		// 카르텔투표관리예약목록조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartVotMgntRsvListInq(db, mmbInfo, appTokenInfo, reqInfo.D.(*bmlmafiavtg.CartVotMgntRsvListReq))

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

// CartVotMgntEndListInqReq : 카르텔투표관리종료목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotMgntEndListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotMgntEndListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		// 카르텔투표관리종료목록조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartVotMgntEndListInq(db, mmbInfo, appTokenInfo, reqInfo.D.(*bmlmafiavtg.CartVotMgntEndListReq))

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

// CartVotMgntTmpListInqReq : 카르텔투표관리임시목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotMgntTmpListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotMgntTmpListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// tokenInfo 존재 유무 확인
		var appTokenInfo bmlmafiacommon.WebAppTokenInfo
		val, ok := c.Get("tokenInfo")
		if !ok || val == nil || val == "" {
			utility.PrintLog(mmbInfo, bcncommon.SystemLogInfo, "AddMmbInfoForContext - Header(token) 회원 정보 누락", "앱세션토큰 tokenInfo가 없습니다. 소셜인증 필요")
		} else {
			// tokenInfo 가져오기
			appTokenInfo = c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)
		}

		// 카르텔투표관리임시목록조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.CartVotMgntTmpListInq(db, mmbInfo, appTokenInfo, reqInfo.D.(*bmlmafiavtg.CartVotMgntTmpListReq))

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

// CartVotEndReq : 카르텔투표종료요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotEndReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotEndReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔투표종료
		resultFlag, errCd, errMsg := bizmafiaservice.CartVotEnd(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotEndReqInfo))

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

// CartVotDelReq : 카르텔투표삭제요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotDelReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔투표삭제
		resultFlag, errCd, errMsg := bizmafiaservice.CartVotDel(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotDelReqInfo))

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

// CartVotXpsHidSettpReq : 카르텔투표노출숨김설정
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotXpsHidSettpReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotXpsHidSettpReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔투표노출숨김설정
		resultFlag, errCd, errMsg := bizmafiaservice.CartVotXpsHidSettp(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotXpsHidSettpReqInfo))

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

// CartVotOptoIdxChgReq : 카르텔투표선택지순번수정요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartVotOptoIdxChgReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiavtg.CartVotOptoIdxChgReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 카르텔투표선택지순번수정
		resultFlag, errCd, errMsg := bizmafiaservice.CartVotOptoIdxChg(db, mmbInfo, reqInfo.D.(*bmlmafiavtg.CartVotOptoIdxChgReqInfo))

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

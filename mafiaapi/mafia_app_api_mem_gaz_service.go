package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {
}

// function name :
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
//func memfunctionname(c *gin.Context) {
//	db := c.MustGet("db").(*gorm.DB)
//
//	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
//	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
//	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
//	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
//	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// 앱세션토큰 생성
//		resultFlag, errCd, errMsg := bizmafiaservice.DummyFunction(db)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				bcncommon.CommonResultD:   "",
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

// MpagMainInfoInqReq : 마이페이지 메인 정보 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func MpagMainInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.MpagMainInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, mpagMain := bizmafiaservice.MpagMainInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiamem.MpagMainInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   mpagMain,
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

// MmbInfoInqReq : 회원 정보 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func MmbInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.MmbInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, mmbInfo := bizmafiaservice.MmbInfoInq(db, tokenInfo, reqInfo.D.(*bmlmafiamem.MmbInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   mmbInfo,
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

//NftCrdListInqReq : NFT카드목록조회요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func NftCrdListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.NftCrdListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, nftCardList := bizmafiaservice.NftCrdListInq(db, tokenInfo, reqInfo.D.(*bmlmafiamem.NftCrdListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   nftCardList,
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

//ProfInfoSaveReq : 프로필정보저장요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func ProfInfoSaveReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.ProfInfoSaveReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.ProfInfoSave(db, mmbInfo, reqInfo.D.(*bmlmafiamem.ProfInfoSaveReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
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

//FrndListInqReq : 친구목록조회요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func FrndListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.FrndListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, frndList := bizmafiaservice.FrndListInq(db, mmbInfo, reqInfo.D.(*bmlmafiamem.FrndListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   frndList,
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

//NotiMttrNotcSettpReq : 공지사항알림설정/해제 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func NotiMttrNotcSettpReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.NotiMttrNotcReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.NotiMttrNotcSettp(db, reqInfo.D.(*bmlmafiamem.NotiMttrNotcReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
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

//StkPtclNotcSettpReq : 스테이킹내역알림설정/해제 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func StkPtclNotcSettpReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.StkPtclNotcReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.StkPtclNotcSettp(db, reqInfo.D.(*bmlmafiamem.StkPtclNotcReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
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

//NotiNotcCartListInqReq : 공지글알림카르텔목록조회 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func NotiNotcCartListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.NotiNotcCartListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, notiNotcCartList := bizmafiaservice.NotiNotcCartListInq(db, reqInfo.D.(*bmlmafiamem.NotiNotcCartListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   notiNotcCartList,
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

//NotiAtclNotcSettpReq : 공지글알림설정/해제 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func NotiAtclNotcSettpReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.NotiAtclNotcReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.NotiAtclNotcSettp(db, reqInfo.D.(*bmlmafiamem.NotiAtclNotcReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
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

//ComentNotcSettpReq : 댓글알림설정/해제 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func ComentNotcSettpReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.ComentNotcReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.ComentNotcSettp(db, reqInfo.D.(*bmlmafiamem.ComentNotcReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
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

//ActInfoRlseSettpReq : 활동정보공개설정/해제 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func ActInfoRlseSettpReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.ActInfoRlseReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg := bizmafiaservice.ActInfoRlseSettp(db, reqInfo.D.(*bmlmafiamem.ActInfoRlseReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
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

//BlkMmbListInqReq : 차단회원목록조회요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func BlkMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.BlkMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, blkMmbList := bizmafiaservice.BlkMmbListInq(db, tokenInfo, reqInfo.D.(*bmlmafiamem.BlkMmbListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   blkMmbList,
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

//BlkMmbSettpReq : 차단회원설정/해제 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func BlkMmbSettpReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.BlkMmbSettpReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		tokenInfo.TokenMmbNo = "001"
		resultFlag, errCd, errMsg := bizmafiaservice.BlkMmbSettp(db, tokenInfo, reqInfo.D.(*bmlmafiamem.BlkMmbSettpReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   "",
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

//NotiMttrListInqReq : 공지사항목록조회 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func NotiMttrListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.NotiMttrListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, notiMttrList := bizmafiaservice.NotiMttrListInq(db, reqInfo.D.(*bmlmafiamem.NotiMttrListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   notiMttrList,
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

//NotiMttrInfoInqReq : 공지사항정보조회 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func NotiMttrInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.NotiMttrInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, notiMttrInfo := bizmafiaservice.NotiMttrInfoInq(db, reqInfo.D.(*bmlmafiamem.NotiMttrInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   notiMttrInfo,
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

//CtgrListInqReq : 카테고리목록조회 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func CtgrListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, ctgrList := bizmafiaservice.CtgrListInq(db)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ctgrList,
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

//FaqCtgrListInqReq : 카테고리별FAQ목록조회 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func FaqCtgrListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.FaqCtgrListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, faqCtgrList := bizmafiaservice.FaqCtgrListInq(db, reqInfo.D.(*bmlmafiamem.FaqCtgrListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   faqCtgrList,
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

//FaqCtgrInfoInqReq : 카테고리별FAQ정보조회 요청
//@Summary :
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func FaqCtgrInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.FaqCtgrInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, faqCtgrInfo := bizmafiaservice.FaqCtgrInfoInq(db, reqInfo.D.(*bmlmafiamem.FaqCtgrInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   faqCtgrInfo,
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

//// SmsSefCertInfoReq : SMS본인인증정보요청
//// @Summary :
//// @Description
//// @Accept  json
//// @Produce  json
//// @Param db *gorm.DB,
//// @Success 200 {object}
//// @Failure 400 {string}
//func SmsSefCertInfoReq(c *gin.Context) {
//	db := c.MustGet("db").(*gorm.DB)
//
//	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
//	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
//	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
//	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
//	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// 앱세션토큰 생성
//		resultFlag, errCd, errMsg := bizmafiaservice.SmsSefCertInfo(db)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				bcncommon.CommonResultD:   "",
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

//// SmsSefCertRsltCnfmReq : SMS본인인증결과확인요청
//// @Summary :
//// @Description
//// @Accept  json
//// @Produce  json
//// @Param db *gorm.DB,
//// @Success 200 {object}
//// @Failure 400 {string}
//func SmsSefCertRsltCnfmReq(c *gin.Context) {
//	db := c.MustGet("db").(*gorm.DB)
//
//	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
//	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
//	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
//	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
//	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// 앱세션토큰 생성
//		resultFlag, errCd, errMsg := bizmafiaservice.SmsSefCertRsltCnfm(db)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				bcncommon.CommonResultD:   "",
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
//
//// PinNoSaveReq : 핀번호저장요청
//// @Summary :
//// @Description
//// @Accept  json
//// @Produce  json
//// @Param db *gorm.DB,
//// @Success 200 {object}
//// @Failure 400 {string}
//func PinNoSaveReq(c *gin.Context) {
//	db := c.MustGet("db").(*gorm.DB)
//
//	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
//	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
//	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
//	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
//	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// 앱세션토큰 생성
//		resultFlag, errCd, errMsg := bizmafiaservice.PinNoSave(db)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				bcncommon.CommonResultD:   "",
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

// ApvWatgMmbListInqReq : 승인대기회원목록조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func ApvWatgMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.ApvWatgMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, apvWatgMmbList := bizmafiaservice.ApvWatgMmbListInq(db, mmbInfo, reqInfo.D.(*bmlmafiamem.ApvWatgMmbListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   apvWatgMmbList,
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
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func CartMmbListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청 정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamem.CartMmbListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, cartMmbList := bizmafiaservice.CartMmbListInq(db, mmbInfo, reqInfo.D.(*bmlmafiamem.CartMmbListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   cartMmbList,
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

// function name :
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
//func memfunctionname(c *gin.Context) {
//	db := c.MustGet("db").(*gorm.DB)
//
//	tokenInfo, tokenCheck, errCd, errMsg := utility.WebAppTokenCheck(db, c.Request.Header.Get(bcncommon.HeaderA)) // 토큰 체크
//	utility.PrintLog(bcncommon.SystemLogInfo, "tokenInfo", tokenInfo)
//	utility.PrintLog(bcncommon.SystemLogInfo, "tokenCheck", tokenCheck)
//	utility.PrintLog(bcncommon.SystemLogInfo, "errCd", errCd)
//	utility.PrintLog(bcncommon.SystemLogInfo, "errMsg", errMsg)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// 앱세션토큰 생성
//		resultFlag, errCd, errMsg := bizmafiaservice.DummyFunction(db)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				bcncommon.CommonResultD:   "",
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

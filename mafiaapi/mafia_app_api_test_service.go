package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TestAppSessTknCreReq : 테스트용 앱 세션 토큰 생성 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func TestAppSessTknCreReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		appSessTknReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.TestAppSessTknReqInfo)}
		if err := c.BindJSON(&appSessTknReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 테스트용 토큰 발행
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizmafiaservice.TestAppSessTknCre(db, appSessTknReqInfo.D.(*bmlmafiacommon.TestAppSessTknReqInfo))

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

// PushTest : 푸쉬 테스트
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func PushTest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var mmbNo string = "202206022"
	var mmbRegId string = "M20210525010203aBc2d"
	//var pushId string = "ccen6eabTP6zwm31n21aSk:APA91bH-qzqlvg1_WAn8tJE6TEEUQHgn6f_W5JjLYl7Z_cew-2-IhnPDqcjRC3wqWBy2CD6zN69VgmT1iCfwWgxa-pjRrFE-GGJ2pqKzHTf9mR0gFIOcJcCg5x4f_ZRqc6WXa0Pu1dSw"

	// 마피아 공지 알림 전송 정보 생성
	pushAL00100001 := bmlmafiacommon.PushMsgAL00100001{
		NotcTitle: "테스트",        //알림제목
		NotcCtt:   "메시지내용테스트",   //알림내용
		NotiNo:    "CM00200002", //공지번호
	}

	// Push Data 생성
	resultFlag, errPushMsg, pushMsgData := utility.ConvertStructToMap(pushAL00100001)
	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "PushTest->ConvertStructToMap", errPushMsg)
	}

	// Push 발송
	resultFlag, errCd, errMsg := utility.PushFirebase(db, mmbNo, mmbRegId, "", "테스트", "테스트 내용", pushMsgData)
	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "PushTest->utility.PushFirebase", errCd)
		utility.PrintLog(bcncommon.SystemLogError, "PushTest->utility.PushFirebase", errMsg)
	}
}

// PushModuleTest : 푸쉬 테스트
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func PushModuleTest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var notcTypCd string = "AL00100001"
	var mmbNo string = "202206022"
	var mmbRegId string = "M20210525010203aBc2d"

	// 마피아 공지 알림 전송 정보 생성
	pushAL00100001 := bmlmafiacommon.PushMsgAL00100001{
		NotcTitle: "테스트",        //알림제목
		NotcCtt:   "메시지내용테스트",   //알림내용
		NotiNo:    "CM00200002", //공지번호
	}

	resultFlag, errPushMsg, pushMsgReqInfo := utility.ConvertStructToMap(pushAL00100001)
	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "PushModuleTest->ConvertStructToMap", errPushMsg)
	}

	// Push 발송
	resultFlag, errCd, errMsg := utility.AppMsgTrms(db, notcTypCd, mmbNo, mmbRegId, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "PushModuleTest->utility.PushFirebase", errCd)
		utility.PrintLog(bcncommon.SystemLogError, "PushModuleTest->utility.PushFirebase", errMsg)
	}
}

//
//func PSUpLoad(c *gin.Context) {
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		var psInfo bmlcommon.PSFileInfo
//
//		if err := c.BindJSON(&psInfo); err != nil {
//			// 회신
//			c.AbortWithStatus(400)
//			return
//		}
//
//		// 필수데이터 누락시 abort
//		if psInfo.FileName == "" || psInfo.UserName == "" {
//			c.AbortWithStatus(400)
//			return
//		}
//
//		_, fileName := filepath.Split(psInfo.FileName)
//		key := psInfo.UserName + "/" + fileName
//
//		// COIN 등록
//		resultFlag, errCd, errMsg, url := bizmafiaservice.PSUpLoadFile(s3Info, psInfo, key)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, fileName, ""),
//				bcncommon.CommonResultD:   url,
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
//
//	}
//}
//
//func PSDownLoad(c *gin.Context) {
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		var psInfo bmlcommon.PSFileInfo
//
//		if err := c.BindJSON(&psInfo); err != nil {
//			// 회신
//			c.AbortWithStatus(400)
//			return
//		}
//
//		// 필수데이터 누락시 abort
//		if psInfo.FileName == "" || psInfo.UserName == "" {
//			c.AbortWithStatus(400)
//			return
//		}
//
//		_, fileName := filepath.Split(psInfo.FileName)
//		key := psInfo.UserName + "/" + fileName
//
//		// COIN 등록
//		resultFlag, errCd, errMsg, url := bizmafiaservice.PSDownLoadFile(s3Info, psInfo, key)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				bcncommon.CommonResultD:   url,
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
//
//	}
//}
//
//func UpLoad(c *gin.Context) {
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// COIN 등록
//		resultFlag, errCd, errMsg := bizmafiaservice.AWSUpLoad(s3Info, c)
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
//
//	}
//}
//
//func DownLoad(c *gin.Context) {
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		var psInfo bmlcommon.PSFileInfo
//
//		if err := c.BindJSON(&psInfo); err != nil {
//			// 회신
//			c.AbortWithStatus(400)
//			return
//		}
//
//		// 필수데이터 누락시 abort
//		if psInfo.FileName == "" || psInfo.UserName == "" {
//			c.AbortWithStatus(400)
//			return
//		}
//
//		_, fileName := filepath.Split(psInfo.FileName)
//		s3Path := path.Join(psInfo.UserName, fileName)
//
//		// COIN 등록
//		resultFlag, errCd, errMsg, fileData := bizmafiaservice.AWSDownLoad(s3Info, s3Path)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.Writer.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", psInfo.FileName))
//			c.Writer.Write(fileData)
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
//
//	}
//}
//
//// CoinPrice : 코인 가격 확인
//func CoinPrice(c *gin.Context) {
//
//	db := c.MustGet("db").(*gorm.DB) // db 연결
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// COIN 등록
//		resultFlag, errCd, errMsg := bizmafiaservice.CoinReg(db)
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
//
//	}
//}

// BizWltCreReq : 업무 지갑 생성
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func BizWltCreReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.BizWltCre)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 테스트용 토큰 발행
		resultFlag, errCd, errMsg := bizmafiaservice.BizWltCreReqInfo(db, reqInfo.D.(*bmlmafiacommon.BizWltCre))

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

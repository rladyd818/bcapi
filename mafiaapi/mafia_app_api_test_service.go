package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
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
	var unMarshVal map[string]string // struct to map 변환용

	// 마피아 공지 알림 전송 정보 생성
	pushCM00900001 := bmlmafiacommon.PushCM00900001{
		PushMsgCd: "1", //push메시지코드
		LnkScrnCd: "2", //링크화면코드
		NotiNo:    "3", //공지번호
	}

	// struct to byte
	bMarshVal, err := json.Marshal(&pushCM00900001)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PushTest->json.Marshal(&pushCM00900001)", err.Error())
	}

	// byte to map
	err = json.Unmarshal(bMarshVal, &unMarshVal)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "PushTest->json.Unmarshal(b, &m)", err.Error())
	}

	utility.PushFirebase("", "", unMarshVal)
	//utility.PushFirebaseTopic("test", "tesstddfsfsddfsdfdsfsfd", "111111")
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

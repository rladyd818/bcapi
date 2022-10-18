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
	var cntnDvCd string = "CM00500001"
	var notcTypCd string = "AL00100001"
	var mmbNo string = "M1748206799241988172"
	var mmbRegId string = "M20221011002643RAsgc"
	var pushIdList []string
	pushIdList = []string{"eldImuQwTYyLcdLCMah31t:APA91bEyhUT5nvI87ZW7hTwzLqcA14oIWn0IKZXLah0Mx8gKHFq50JG8IJu_q9PFR_RR2J7spYN37tYoF6z8VNB22u6-M5_rSlqIJMjCdBWjY5EyrhvtWoF20AvUdkuMHhHn6rAz_Fl7",
		"3844dc74-aa8b-4b42-841d-6772808fc492",
		"fee4hZKYRmGkYWafIwJk5t:APA91bEzrlhEArEQNllog9aqMYMLpWh9xRkBandI9PfvCbly1naX2_Zqk70gxfS4Ciw1KqNCg1Vdow1C4LYZo0btvUpCMor0lt9hURLimJH6p0g3GzvMVBr4tmixk6o2fTYWYk32QWaH",
		"dfPPl_9GRv-2YCDevLud7Q:APA91bFUsCW4hSTbnF9wN4BMFjsZzzG2EAYqpsL5-7MsjrtrPMH8QZoj2dePmOuPt1gGaJm_-gwPLWtSe3ze0DvSvj7mRCkn1RsSMEmu2DwcIPKXY9guEvakc55hpI_Ik9tkKVzoADe4",
		"eldImuQwTYyLcdLCMah31t:APA91bEyhUT5nvI87ZW7hTwzLqcA14oIWn0IKZXLah0Mx8gKHFq50JG8IJu_q9PFR_RR2J7spYN37tYoF6z8VNB22u6-M5_rSlqIJMjCdBWjY5EyrhvtWoF20AvUdkuMHhHn6rAz_Fl7",
		"eldImuQwTYyLcdLCMah31t:APA91bEyhUT5nvI87ZW7hTwzLqcA14oIWn0IKZXLah0Mx8gKHFq50JG8IJu_q9PFR_RR2J7spYN37tYoF6z8VNB22u6-M5_rSlqIJMjCdBWjY5EyrhvtWoF20AvUdkuMHhHn6rAz_Fl7",
		"eJx1NKhuRqmHR5FaV-Rln4:APA91bFAHSoq8gI6YEYWWMCRIUSBjx6QxiHccWsFchsZ5TzmI_IffRJBQnRXVmzyUL2El6c9OTsmBqbIQlv0-CD0prGe6fO-UIt4821Kfie4Twd04_0RYj5t_K3bTnfUE2wetCvbZRo8",
		"en0Md_1oQdOGJwiN2xJ0vf:APA91bF5uxsn06aWZbHTEYCeRw-l-WNfw6I5SVk12XY6VkBIXLwBKxpl9Q3d1odedSjbqykVfwOWCUCV1Szgza_xK0Pd9QNbSseD9tuDeW91TV15eYCPaWd9AqyfwimaP6A1LdVyTIbO",
		"73975822-e0c5-4973-99cc-7dc2c061d0b7",
		"eeEE5dO5TrOMkxh0W2pg83:APA91bFOBgjYcjEMhy7_an8sReSoC03urf0cBQGTd0sb0HXbTBwsGFSkEyu32nMW8TQJDQVH2oD-O66aCB4r7f04S1baWG4_47_Iz4Ek3fUW8-A1str_bUPWmO002oHqka8JPFVNMNRt",
		"cnWtx4l0RXySI5dZcwdbSO:APA91bHu4P2ivWI3iAgXovB5MUuwpelzxWnuo8Md5wpBCq3c5aNEK80A52Ux65MFeNUAWGOchbDq2nBeeJ_5RVe3TCw1iqlaQxG1JiplPPD-J0DbAIZr1dfCF6fUrAgh41xHIh33FlyT",
		"co7nMiaLRJa6EVaAlWf5Qi:APA91bGHDKV43pH2fmVLVnvpQeNNGXBL82vdZXZdfyAFEkP6oecPJQYKQmJ0Ha-zQ35sJTkA7C_Le1RIBC0EH-LnsXmOONODEhhlRukLYg7L6M6BusN_PP8SNCefFOJ9R_37T6T1TwNI",
		"ea25ZUhFT9yoqLXNEb2t3s:APA91bEWO_Btq4u_tQVaCjDoneg2H-MoyM08L6oLjlGc2d32LBbZVQiGhBOmcd6zKEA3Zg5WGllnVdz-ysmcS1NCQYZC7_OXAljf4TxEnLy5GP_Edw4h11ONGb32djf5YghOsUnYYaa4"}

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
	resultFlag, errCd, errMsg := utility.AppMsgTrms(db, cntnDvCd, notcTypCd, mmbNo, mmbRegId, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgTrms", resultFlag)
		utility.PrintLog(bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgTrms", errCd)
		utility.PrintLog(bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgTrms", errMsg)
	}

	// Push 발송
	resultFlag, errCd, errMsg = utility.AppMsgMassTrms(db, cntnDvCd, notcTypCd, pushIdList, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgMassTrms", resultFlag)
		utility.PrintLog(bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgMassTrms", errCd)
		utility.PrintLog(bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgMassTrms", errMsg)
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

package mafiaapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TestAppSessTknCreReq : 테스트용 앱 세션 토큰 생성 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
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
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PushTest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var mmbNo string = "202206022"
	var mmbRegId string = "M20210525010203aBc2d"
	// var pushId string = "ccen6eabTP6zwm31n21aSk:APA91bH-qzqlvg1_WAn8tJE6TEEUQHgn6f_W5JjLYl7Z_cew-2-IhnPDqcjRC3wqWBy2CD6zN69VgmT1iCfwWgxa-pjRrFE-GGJ2pqKzHTf9mR0gFIOcJcCg5x4f_ZRqc6WXa0Pu1dSw"

	// 마피아 공지 알림 전송 정보 생성
	pushAL00100001 := bmlmafiacommon.PushMsgAL00100001{
		NotcTitle: "테스트",        // 알림제목
		NotcCtt:   "메시지내용테스트",   // 알림내용
		NotiNo:    "CM00200002", // 공지번호
	}

	// Push Data 생성
	resultFlag, errPushMsg, pushMsgData := utility.ConvertStructToMap(pushAL00100001)
	if !resultFlag {
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushTest->ConvertStructToMap", errPushMsg)
	}

	// Push 발송
	resultFlag, errCd, errMsg := utility.PushFirebase(db, mmbNo, mmbRegId, "", "테스트", "테스트 내용", pushMsgData)
	if !resultFlag {
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushTest->utility.PushFirebase", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushTest->utility.PushFirebase", errMsg)
	}
}

// PushModuleTest : 푸쉬 테스트
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PushModuleTest(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var notcTypCd string = "AL00100002"
	var mmbNo string = "M1748206799241988172"
	var sndgMmbRegId string = "M20221011002643RAsgc"
	var mmbRegId string = "M20221011002643RAsgc"
	// var pushIdList []string
	// pushIdList = []string{
	//	"3844dc74-aa8b-4b42-841d-6772808fc492",
	//	"fee4hZKYRmGkYWafIwJk5t:APA91bEzrlhEArEQNllog9aqMYMLpWh9xRkBandI9PfvCbly1naX2_Zqk70gxfS4Ciw1KqNCg1Vdow1C4LYZo0btvUpCMor0lt9hURLimJH6p0g3GzvMVBr4tmixk6o2fTYWYk32QWaH",
	//	"dfPPl_9GRv-2YCDevLud7Q:APA91bFUsCW4hSTbnF9wN4BMFjsZzzG2EAYqpsL5-7MsjrtrPMH8QZoj2dePmOuPt1gGaJm_-gwPLWtSe3ze0DvSvj7mRCkn1RsSMEmu2DwcIPKXY9guEvakc55hpI_Ik9tkKVzoADe4",
	//	"eJx1NKhuRqmHR5FaV-Rln4:APA91bFAHSoq8gI6YEYWWMCRIUSBjx6QxiHccWsFchsZ5TzmI_IffRJBQnRXVmzyUL2El6c9OTsmBqbIQlv0-CD0prGe6fO-UIt4821Kfie4Twd04_0RYj5t_K3bTnfUE2wetCvbZRo8",
	//	"en0Md_1oQdOGJwiN2xJ0vf:APA91bF5uxsn06aWZbHTEYCeRw-l-WNfw6I5SVk12XY6VkBIXLwBKxpl9Q3d1odedSjbqykVfwOWCUCV1Szgza_xK0Pd9QNbSseD9tuDeW91TV15eYCPaWd9AqyfwimaP6A1LdVyTIbO",
	//	"73975822-e0c5-4973-99cc-7dc2c061d0b7",
	//	"eeEE5dO5TrOMkxh0W2pg83:APA91bFOBgjYcjEMhy7_an8sReSoC03urf0cBQGTd0sb0HXbTBwsGFSkEyu32nMW8TQJDQVH2oD-O66aCB4r7f04S1baWG4_47_Iz4Ek3fUW8-A1str_bUPWmO002oHqka8JPFVNMNRt",
	//	"cnWtx4l0RXySI5dZcwdbSO:APA91bHu4P2ivWI3iAgXovB5MUuwpelzxWnuo8Md5wpBCq3c5aNEK80A52Ux65MFeNUAWGOchbDq2nBeeJ_5RVe3TCw1iqlaQxG1JiplPPD-J0DbAIZr1dfCF6fUrAgh41xHIh33FlyT",
	//	"co7nMiaLRJa6EVaAlWf5Qi:APA91bGHDKV43pH2fmVLVnvpQeNNGXBL82vdZXZdfyAFEkP6oecPJQYKQmJ0Ha-zQ35sJTkA7C_Le1RIBC0EH-LnsXmOONODEhhlRukLYg7L6M6BusN_PP8SNCefFOJ9R_37T6T1TwNI",
	//	"ea25ZUhFT9yoqLXNEb2t3s:APA91bEWO_Btq4u_tQVaCjDoneg2H-MoyM08L6oLjlGc2d32LBbZVQiGhBOmcd6zKEA3Zg5WGllnVdz-ysmcS1NCQYZC7_OXAljf4TxEnLy5GP_Edw4h11ONGb32djf5YghOsUnYYaa4",
	//	"f9jH1IONQyacyHKghC5q67:APA91bE5zaz2T_Et5ZWkACbwgbcei0vUTpvCLvEj4HTWnCNXS7feHMML-n28nsqi2fHfQIvD7ChRc6J_dyIL1W7ZbRkztIE_b2y-36pC5rI1EghKENV9Hzm-mppU4UOOLMfGtiaj-blH",
	//	"0d18c4f2-e057-475c-b1f6-14016cad1c0e",
	//	"ecIw3pF-QD6DtGDILIeu9e:APA91bFICE93sJgruLV_IEg1oHZMiyae6WLEB7MByY2is97TzyMudvwVk5_BgG_U1ADaBVohfLOI_WO52iwAQ624WDSwwgR4u2X0A2Ev0MFYPyNy71PVptr4DgWColHvPSVMHp4NcJ52",
	//	"czO7B3oaT4GLYDjG1r1gVx:APA91bEISoUwKoGgrAyQi8Twq8NFom4-zVv7ESO8V-Q9__v5ipq76tVhQ1SgZ6e29ITyC6gfugBWb_fKhs5mhRExCQ59m7E0u3VRPrxQFbkMp6r-fhuPtiiR0jdpalEGwyz8BtVkIWPc",
	//	"fvsGS_txTvmFZD3QSu3reX:APA91bEyZybvpx7hcB3qcnRzvERNtuaEoN6V30LOZs8AxJbxvsU83aW789B3wMVpGovbu6y8nHTEsa1W6mqodAXbz3fGCJFMOECbBvwTFpgV-A9JFESuwO77t509ouMWAWaLCi0GTf3G",
	//	"f4zPNQe_SwSgysMKzW-xp3:APA91bESlCKxBvAnr8gFuhmHpYa2IB10PaOYTna27x8_jvztrsQBDtqZikjzQ_nED2pIHH8hZcZAsvKotrpBHl056Fgr4hj40oeiQRUkgJeaEdSdTg9EOr46sZ_YDYTSnG3ZhJ6nIfPR",
	//	"e-lPYUogGkf1pEDJkv9-Wa:APA91bGzyFjDLS9Pmhpwgc5Tc6dhsFgrGqe3V8m09NjTIjV-hMws-UMfOIsuXURVaB0kXMI1Vo_NyIjRUc0DbGoVbYFuKulA1VewUgtruGXTrmvumS9ue7JBNEs2C92ANvUHhCxd3D-Q",
	//	"cQAgwuQ8Reexbl0OtXzQbM:APA91bE1tLgfFLCjsQh4Uo1ULKH76F7_EvpH7wI-ZaBp4c-SWTSYujjSwPNEai6_JXPUfmRvSXGUNj12l9fBxny0IFnjNr-idRs0-yxIoRAkaXl1FwadwyD7JJ9LIvRIGZ5w3e9hRWLY",
	//	"cz3_E19h3UN3kzfnt5inNt:APA91bGalwdCc_s7XjOPjEk5hMy7WgG7UGshftrrMhJqSQJqq_CMcUMsrCLYS1uhBz_rsCe2v9pENm_8o-P50Fbf7eB9WMwMNnTo-VGgh6rjKp3E93dxglkDx54ETWbxo5FUvBX9NiCo",
	//	"84add2e8-ad5b-4a66-846d-46ca9b343f2e",
	//	"c7gTI6jGT1uy6SPGzHiw7S:APA91bEshtj-jGkcitWjMUJS7bu1mSYNCmfLq6Q8F_6QPi1mtXqVtKoYgKWyAMiJKAhdJ0RD6BQD8WLZu239uMkiFIiSI4uAONd4ykGE9UmuuwcO8xf5KX8h50AWpUSoZCXU62HFYurv",
	//	"cPPM6CacQNqBPp8M5ljLNy:APA91bGqQ9NhDWbJHuak2RtU0k3R-UlB4LoWBCfuMZxpspI4s3bK9x1MHpg1AxIvDB9tXr5S6kKsLpB6KSOHxIX2frPGY9QN-jGn6HodqcSZVQ8kJbmc3U4zEMX341RbtlKIjVYeqMoU",
	//	"e-lPYUogGkf1pEDJkv9-Wa:APA91bGzyFjDLS9Pmhpwgc5Tc6dhsFgrGqe3V8m09NjTIjV-hMws-UMfOIsuXURVaB0kXMI1Vo_NyIjRUc0DbGoVbYFuKulA1VewUgtruGXTrmvumS9ue7JBNEs2C92ANvUHhCxd3D-Q",
	//	"ezMItzFxSAOhIKLU5mQeVh:APA91bHXslsLwxFQHmE-G9XYJHyZwaHrICPl6V3y_Rcid2UcaSzjsZcYBYDJv5GMCzc5KCWjARKrgNWMiccj56YqebgihxCNOFxnGjUDsf0rXGbrq6ErzIQ-Sacn0utPZKg8PWxuOgjQ",
	//	"cz3_E19h3UN3kzfnt5inNt:APA91bGalwdCc_s7XjOPjEk5hMy7WgG7UGshftrrMhJqSQJqq_CMcUMsrCLYS1uhBz_rsCe2v9pENm_8o-P50Fbf7eB9WMwMNnTo-VGgh6rjKp3E93dxglkDx54ETWbxo5FUvBX9NiCo",
	//	"dbnVVd1MCkCvvI8n0Z46R2:APA91bGjZAbcmxhDd7Ta2vFmZZ41I1rXSyYlSuiNhIf-Lt5giQRu9i068owld1eRqtIVdIGQXN4NIf4vUPoDV4bJWlQJNs4UJ2fCrc0Xx12aMSwimf9BWGKoy7s-gcmWpufttMNVsKcj",
	//	"fmf4TvuZRe-n37ikDON2xl:APA91bGUFacjLPhCeofugmKEJOrXLwMKI0rAlLzb0PSeM753wOICDFydMSLD7AfzSslpFpOz0yN-XQxfGJ0xzEXcXGSy0ZlSPSUfFMa0u20A6Cb5CMzRVWOQw_0SgkM2Taf6IRH9dMYp",
	//	"fKMVAB6OSTKCu0Kmn09uO7:APA91bHMxARJpt145fRSo_tgRiffL68Uz1XHifD5nKjZsUcOzHRYhjqWa6fsuN8soxkmqG0OcFyBxgB-GgrZnJ0nnElNeJ7fbde3lukd5LF4PuYPPp__ZocR7d9sq_PtwEIpHEATfe8s",
	//	"fKMVAB6OSTKCu0Kmn09uO7:APA91bHMxARJpt145fRSo_tgRiffL68Uz1XHifD5nKjZsUcOzHRYhjqWa6fsuN8soxkmqG0OcFyBxgB-GgrZnJ0nnElNeJ7fbde3lukd5LF4PuYPPp__ZocR7d9sq_PtwEIpHEATfe8s",
	//	"fKMVAB6OSTKCu0Kmn09uO7:APA91bHMxARJpt145fRSo_tgRiffL68Uz1XHifD5nKjZsUcOzHRYhjqWa6fsuN8soxkmqG0OcFyBxgB-GgrZnJ0nnElNeJ7fbde3lukd5LF4PuYPPp__ZocR7d9sq_PtwEIpHEATfe8s",
	//	"eJDLcuQ_RJ-73yjAx52mSB:APA91bEHhsEqkTmPGu9nxh0ijtltOJIoE8nHBn8NRXOzq29Njui-BYNhfCEPgdDMisOyuirAwtbmxhab970EeLqWUwA0orEd5vYeiP-tIixdYxfi3T_QWRG-NGx_phiFc0KkR7jqJiKm",
	//	"f1cuL3WpQTOHqbYU5BIwlR:APA91bG16numF4px0wqbPh0pH3_hjVPXnaPBzVLPlQfz3ZsAOiYDwH8LUDMa_SztYqBixQYif8O7zglOJSXqDzzE6S2_ij8dh3NgdizvC4sBnv80NGmf3eRyyM-XGBaDivvV2eOhKmX5",
	//	"fKMVAB6OSTKCu0Kmn09uO7:APA91bHMxARJpt145fRSo_tgRiffL68Uz1XHifD5nKjZsUcOzHRYhjqWa6fsuN8soxkmqG0OcFyBxgB-GgrZnJ0nnElNeJ7fbde3lukd5LF4PuYPPp__ZocR7d9sq_PtwEIpHEATfe8s",
	//	"emDcAteWQSqgLniQL8teEF:APA91bF77EwkkR6mSE5ZT78L-Xa_Rgky-I-N_JwKR0IvoEjJMHvrx4NITLlf1T7BxQaf8Tm-lP0mkiuirZK0eaP7wtKHjkyGW8pzyMEyLbhKfHhVxwntAFEojHsOFvfWJdlDMEuGIoQk",
	//	"fmf4TvuZRe-n37ikDON2xl:APA91bGUFacjLPhCeofugmKEJOrXLwMKI0rAlLzb0PSeM753wOICDFydMSLD7AfzSslpFpOz0yN-XQxfGJ0xzEXcXGSy0ZlSPSUfFMa0u20A6Cb5CMzRVWOQw_0SgkM2Taf6IRH9dMYp",
	//	"fmf4TvuZRe-n37ikDON2xl:APA91bGUFacjLPhCeofugmKEJOrXLwMKI0rAlLzb0PSeM753wOICDFydMSLD7AfzSslpFpOz0yN-XQxfGJ0xzEXcXGSy0ZlSPSUfFMa0u20A6Cb5CMzRVWOQw_0SgkM2Taf6IRH9dMYp",
	//	"fuMYyv2-QViLQVSXaXgjax:APA91bFDD7KhviDRDE1j51iqArC-24ufNlOkj-9hXsCsCtzosNb_IASC-GzKEEYClPE558vqk00Fzn4j3f3yldBfT-T3spNVwpD7UkO6l9Kvb506joDhDDiOOpaMwoRKH61XbxY-Lm_3",
	//	"eldImuQwTYyLcdLCMah31t:APA91bEyhUT5nvI87ZW7hTwzLqcA14oIWn0IKZXLah0Mx8gKHFq50JG8IJu_q9PFR_RR2J7spYN37tYoF6z8VNB22u6-M5_rSlqIJMjCdBWjY5EyrhvtWoF20AvUdkuMHhHn6rAz_Fl7",
	//	"eldImuQwTYyLcdLCMah31t:APA91bEyhUT5nvI87ZW7hTwzLqcA14oIWn0IKZXLah0Mx8gKHFq50JG8IJu_q9PFR_RR2J7spYN37tYoF6z8VNB22u6-M5_rSlqIJMjCdBWjY5EyrhvtWoF20AvUdkuMHhHn6rAz_Fl7",
	//	"eldImuQwTYyLcdLCMah31t:APA91bEyhUT5nvI87ZW7hTwzLqcA14oIWn0IKZXLah0Mx8gKHFq50JG8IJu_q9PFR_RR2J7spYN37tYoF6z8VNB22u6-M5_rSlqIJMjCdBWjY5EyrhvtWoF20AvUdkuMHhHn6rAz_Fl7",
	//	"ejr9LiWnEkBXs2wY-2H0Mu:APA91bEuOc4DBC6cZJ9UcqCdDeXmjmJpusaoBJH152cJPkrIMoSQ2l3pmZ4YOnipLzR12xhaAsoR6nFrTbE_TbgnbNCd6YL5Oz_ZFCIrSj9mLowllQOKakBT6pY9I8Kqt6BeUJb-X9Ys",
	//	"c3SO1BzI9kjPrrz3Up-Szb:APA91bE_RnfAI6NadOjlWyY34R71uuZ-l7k1tFK20ZbxN_xSwhpVs7G6ZhkNOEcWslzKg75pMU2cSu9osUg10KBv-RluAn-QVwMI8xxZDQFhg0BfIV3zbgRzkX_T7FkTVzhGDriVLvhw",
	//	"fzDzOOkq-EONngLWY4vAav:APA91bGduap4Qxz2RkhRkH98jS21EkBaEBhfPS-oAEPfhVodzpTXsghCc0_9ZWfHfCKu7k6d71HPVF7--iE2RaMbpEw-YxuaxSbrxwl1O7tdE3uuSKWanbsT9XMPDYMzCO2ixv608Xdy",
	//	"ej8GYzhy2UOWq0TY7XVfA3:APA91bFEKec1imp5z6SMVZirsgfYiBAEBGlbcNuTbgwqZKfDnLkWGtbKi7D1gvXwOGOSPdHsWKSMEVqLLwCDvV_APCGtxD9JiLSwtLOrhLsgMKC4cIe7YauzR0PNfcOs_5nlx-9_sh-Z",
	//	"fhqXcuG0QOmDPBYPJxpnOw:APA91bEMym9Sv2a4ONQ4EzZHrcbi8EoCqzI7i_NwNSxwhNMqaO9kEdFb0EaawnAD4NToedHioK7KMsF9zRQLHSm7EqN5HhgH2f2trQt5xi4EQra969u8RvfpVoFC2LwzfK73Bivd5d2f",
	//	"daxBRYp0RTiSimp6Mv_bfF:APA91bEppcc9KF9vQaU2QQ82viHNd4eLEPhMK4opcyM-J7bfXs8dzsbVQUfawbMldICQ8Pn0hzdSpVfaH4X_KATkuYVzfkpEu4ohwbz-ISnePdKrd6cSKuGxPdDttLsG1bMf-jrp1gyC"}

	// 마피아 공지 알림 전송 정보 생성
	// pushAL00100001 := bmlmafiacommon.PushMsgAL00100001{
	//	NotcTitle: "전체 푸시 테스트",  //알림제목
	//	NotcCtt:   "메시지내용테스트",   //알림내용
	//	NotiNo:    "CM00200002", //공지번호
	// }

	pushAL00100002 := bmlmafiacommon.PushMsgAL00100002{
		FrndNick:      "테스트가재",                // 친구닉네임
		CartNm:        "구글 카르텔",               // 카르텔명
		BrdNm:         "공지사항",                 // 게시판명
		BltnatclTitle: "테스트용",                 // 게시글제목
		CartNo:        "31238667920b24d",      // 카르텔번호
		BrdNo:         "7006576074aad76",      // 게시판번호
		BltnNo:        "83614014483697016814", // 게시번호
	}

	resultFlag, errPushMsg, pushMsgReqInfo := utility.ConvertStructToMap(pushAL00100002)
	if !resultFlag {
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushModuleTest->ConvertStructToMap", errPushMsg)
	}

	// Push 발송
	resultFlag, errCd, errMsg := utility.MsgTrms(db, notcTypCd, sndgMmbRegId, mmbNo, mmbRegId, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgTrms", resultFlag)
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgTrms", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgTrms", errMsg)
	}

	// Push 대량 발송
	var msgTrmsList []bmlmafiacommon.MsgTrmsInfo
	d1 := db.Select(`
		mi.mmb_reg_id,
		mi.mmb_reg_id as sndg_mmb_reg_id,
		md.push_id
	`)
	d1 = d1.Table("mmb_info mi")
	d1 = d1.Joins("inner join mmb_dvic md on mi.mmb_reg_id = md.mmb_reg_id and mi.mmb_st_cd = 'MB00500005' and md.dvic_st_cd = 'AP00400002'")

	if err := d1.Scan(&msgTrmsList).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushModuleTest->MsgTrmsInfo scan", err)
	}

	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, notcTypCd, msgTrmsList, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgMassTrms", resultFlag)
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgMassTrms", errCd)
		utility.PrintLog(nil, bcncommon.SystemLogError, "PushModuleTest->utility.AppMsgMassTrms", errMsg)
	}
}

//
// func EvntInq(c *gin.Context) {
//
//	db := c.MustGet("db").(*gorm.DB)
//
//	evntInqReqInfoTmp := bmlcommon.WrapRequestD{D: new(bmlmafiaevt.EvntInqReqInfo)}
//	if err := c.BindJSON(&evntInqReqInfoTmp); err != nil {
//		c.AbortWithStatus(400)
//		return
//	}
//
//	test := evntInqReqInfoTmp.D.(*bmlmafiaevt.EvntInqReqInfo)
//
//	// 마피아 공지 알림 전송 정보 생성
//	evntInqReqInfo := bmlmafiaevt.EvntInqReqInfo{
//		MmbRegId:  test.MmbRegId,  //회원등록ID
//		EvntCd:    test.EvntCd,    //이벤트코드
//		LnkScrnCd: test.LnkScrnCd, //링크화면코드
//	}
//
//	// 이벤트 조회 호출
//	evntInqReplyInfo, resultFlag, errCd, errMsg := bizmafiaservice.EvntInq(db, evntInqReqInfo)
//
//	// 정상 처리 및 오류 정보 회신
//	if resultFlag {
//		// 정상 회신
//		c.JSON(http.StatusOK, gin.H{
//			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//			bcncommon.CommonResultD:   evntInqReplyInfo,
//		})
//		return
//	} else {
//		// 오류 회신
//		c.JSON(http.StatusOK, gin.H{
//			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
//			bcncommon.CommonResultD:   "",
//		})
//		return
//	}
// }

//
// func PSUpLoad(c *gin.Context) {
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
// }
//
// func PSDownLoad(c *gin.Context) {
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
// }
//
// func UpLoad(c *gin.Context) {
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
// }
//
// func DownLoad(c *gin.Context) {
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
// }
//
// // CoinPrice : 코인 가격 확인
// func CoinPrice(c *gin.Context) {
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
// }

// BizWltCreReq : 업무 지갑 생성
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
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

// PintChagProc : 포인트 충전 처리
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PintChagProc(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.PintChagProcReq)}
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 테스트용 토큰 발행
		resultFlag, errCd, errMsg, resp := bizmafiaservice.PintChagProc(db, reqInfo.D.(*bmlmafiacommon.PintChagProcReq))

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

// AwsDefaultConfig
// @Summary : LoadDefaultConfig 동작 테스트
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func AwsDefaultConfig(c *gin.Context) {
	var err error

	defer func() {
		if err == nil {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", err.Error()),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	}()

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Printf("LoadDefaultConfig: %v\n", err)
		return
	}

	smClient := secretsmanager.NewFromConfig(cfg)

	getSecretValueInput := &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(bmlcommon.GetConfig().AppStoreKeyInfo.SecretName),
		VersionStage: aws.String("AWSCURRENT"),
	}

	_, err = smClient.GetSecretValue(context.Background(), getSecretValueInput)
	if err != nil {
		log.Printf("GetSecretValue: %v\n", err)
		return
	}
}

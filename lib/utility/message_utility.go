package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	"encoding/json"
	"gorm.io/gorm"
)

//
//// SendMessage :
//func SendMessage(pServerConnectHost string, pServerConnectPath string, pMessage string) (bool, string, error) {
//
//	fmt.Println("SendMessage Start")
//
//	u := url.URL{Scheme: "ws", Host: pServerConnectHost, Path: pServerConnectPath}
//	log.Printf("connecting to %s", u.String())
//
//	sws, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
//	if err != nil {
//		return false, "", err
//	}
//	defer func(sws *websocket2.Conn) {
//		err := sws.Close()
//		if err != nil {
//
//		}
//	}(sws)
//
//	err = sws.WriteMessage(websocket.TextMessage, []byte(pMessage))
//	defer func(sws *websocket2.Conn) {
//		err := sws.Close()
//		if err != nil {
//		}
//	}(sws)
//	if err != nil {
//		return false, "", err
//	}
//
//	return true, "", nil
//
//}

// AppMsgTrms : 앱 메시지 전송
// @Summary :
// @Description :
// @Param db *gorm.DB, pNotcTypCd(알림유형코드) string, pMmbNo(회원번호, option) string, pMmbRegId(회원등록ID) string, pPushMsgReqInfo(PUSH요청정보) ...interface{}
// @Return bool, string, string
func AppMsgTrms(db *gorm.DB, pNotcTypCd string, pMmbNo string, pMmbRegId string, pPushMsgReqInfo ...interface{}) (bool, string, string) {
	var msgTitle string               // 제목
	var msgCtt string                 // 내용
	var resultFlag bool               // struct to map 변환 결과
	var errPushMsg string             // struct to map 변환 오류메시지
	var pushMsgData map[string]string // struct to map 변환용

	// struct to byte
	bMarshVal, err := json.Marshal(&pPushMsgReqInfo[0])
	if err != nil {
	}

	// 알림 템플릿 조회
	var notcTmpl dbmlmafiacommon.NotcTmpl
	if err := db.Table("notc_tmpl").Where("notc_typ_cd = ?", pNotcTypCd).Where("notc_st_cd = 'NF00100001'").First(&notcTmpl).Error; err != nil {
	}

	switch pNotcTypCd {
	case "AL00100001":
		var pushMsgAL00100001 bmlmafiacommon.PushMsgAL00100001 // struct to map 변환용

		// byte to struct
		err = json.Unmarshal(bMarshVal, &pushMsgAL00100001)
		if err != nil {
		}

		// 알림 템플릿 정보 설정
		//msgTitle = strings.Replace(msgTitle, "{NOTICE_TITLE}", msgTmplMmbSalePrdInfo.NtryCustNm, -1)   //알림제목
		//msgCtt = strings.Replace(msgCtt, "{NOTICE_CONTENTS}", msgTmplMmbSalePrdInfo.NtryCustNm, -1)   //알림내용

		// 마피아 공지 알림 전송 정보 생성
		pushMsgDataAL00100001 := bmlmafiacommon.PushMsgDataAL00100001{
			NotcTypCd: "",                       //알림유형코드
			LnkScrnCd: "",                       //링크화면코드
			NotiNo:    pushMsgAL00100001.NotiNo, //공지번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100001)
		if !resultFlag {
			PrintLog(bcncommon.SystemLogError, "AppMsgTrms->ConvertStructToMap", errPushMsg)
		}
	default:

	}

	// Push 발송
	resultFlag, errCd, errMsg := PushFirebase(db, pMmbNo, pMmbRegId, "", msgTitle, msgCtt, pushMsgData)
	if !resultFlag {
		PrintLog(bcncommon.SystemLogError, "AppMsgTrms->utility.PushFirebase", errCd)
		PrintLog(bcncommon.SystemLogError, "AppMsgTrms->utility.PushFirebase", errMsg)
	}

	return true, "", ""

}

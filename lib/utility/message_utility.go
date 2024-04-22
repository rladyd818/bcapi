package utility

import (
	"encoding/json"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"

	"gorm.io/gorm"
)

//
// // SendMessage :
// func SendMessage(pServerConnectHost string, pServerConnectPath string, pMessage string) (bool, string, error) {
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
// }

// MsgTrms : 앱 메시지 전송
// @Summary :
// @Description :
func MsgTrms(db *gorm.DB, pNotcTypCd string, pSndgMmbRegId string, pMmbNo string, pMmbRegId string, pPushMsgReqInfo ...interface{}) (bool, string, string) {

	// struct to byte
	bMarshVal, err := json.Marshal(&pPushMsgReqInfo[0])
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgTrms->Marshal", "json.Marshal error")
		return false, "json.Marshal error", "MsgTrms->Marshal Error"
	}

	// 알림 템플릿 조회
	var notcTmpl dbmlmafiacommon.NotcTmpl
	if err := db.Table("notc_tmpl").Where("notc_typ_cd = ?", pNotcTypCd).Where("notc_tmpl_st_cd = 'AL00200002'").First(&notcTmpl).Error; err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgTrms->notc_tmpl->select", "get info error")
		return false, "db error", "get Info error"
	}

	// 알림유형 별 제목, 내용, 메시지데이터 생성
	resultFlag, errCd, errMsg, msgTitle, msgCtt, pushMsgData := MsgDataTrnf(pNotcTypCd, notcTmpl, bMarshVal)
	if !resultFlag {
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgTrms->MsgDataTrnf", errCd)
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgTrms->uMsgDataTrnf", errMsg)
		return false, "MsgDataTrnf error", errMsg
	}

	msgData, err := json.Marshal(pushMsgData)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgTrms->pushMsgData jsonMarshal", errCd)
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgTrms->pushMsgData jsonMarshal", errMsg)
		return false, "PushFirebase error", errMsg
	}

	notcRegId := MakeBizID("NT", 4)

	// 알림 메시지 데이터 등록
	// DB 시간 조회
	srvrTime, _ := GetSrvrTime(db)
	mmbNotc := dbmlmafiacommon.MmbNotc{
		MmbRegId:     pMmbRegId,       // 회원등록ID
		NotcRegId:    notcRegId,       // 알림등록ID
		NotcTypCd:    pNotcTypCd,      // 알림유형코드
		NotcTitle:    msgTitle,        // 알림제목
		NotcCtt:      msgCtt,          // 알림내용
		RelayInfo:    string(msgData), // 전달정보
		Sndgdt:       srvrTime,        // 발송일
		SndgMmbRegId: pSndgMmbRegId,   // 발송회원등록ID
	}

	if err := db.Create(&mmbNotc).Error; err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgTrms->mmbNotc", err.Error())
		return false, "PushFirebase error", err.Error()
	}

	// Push 발송
	resultFlag, errCd, errMsg = PushFirebase(db, pMmbNo, pMmbRegId, "", msgTitle, msgCtt, pushMsgData)
	if !resultFlag {
		return false, "PushFirebase error", errMsg
	}

	return true, "", ""

}

// MsgMassTrms : 앱 메시지 대량 전송
// @Summary :
// @Description : 메시지목록에 웹 사용자까지 모두 받아야 메시지 히스토리가 저장됨에 유의. 웹 사용자의 경우 디바이스 정보가 없기 때문에 메시지 전송 전 조회쿼리에서 디바이스 조인시 left join 으로 디바이스 없이 알림목록에 포함되어야 히스토리 저장함. 물론 push id가 없는 것을 필터링하여 최종 메시지를 전달함.
func MsgMassTrms(db *gorm.DB, pNotcTypCd string, pMsgTrmsList []bmlmafiacommon.MsgTrmsInfo, pPushMsgReqInfo ...interface{}) (bool, string, string) {
	var (
		pushIdList   []string                               // PUSH ID 목록
		pushNotcPool = map[string]dbmlmafiacommon.MmbNotc{} // 푸시 알림목록 중복 방지를 위한 풀
	)

	// struct to byte
	bMarshVal, err := json.Marshal(&pPushMsgReqInfo[0])
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgMassTrms->Marshal", "json.Marshal error")
		return false, "json.Marshal error", "MsgMassTrms->Marshal Error"
	}

	// 알림 템플릿 조회
	var notcTmpl dbmlmafiacommon.NotcTmpl
	if err := db.Table("notc_tmpl").Where("notc_typ_cd = ?", pNotcTypCd).Where("notc_tmpl_st_cd = 'AL00200002'").First(&notcTmpl).Error; err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgMassTrms->notc_tmpl->select", "get info error")
		return false, "db error", "get Info error"
	}

	// 알림유형 별 제목, 내용, 메시지데이터 생성
	resultFlag, errCd, errMsg, msgTitle, msgCtt, pushMsgData := MsgDataTrnf(pNotcTypCd, notcTmpl, bMarshVal)
	if !resultFlag {
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgMassTrms->MsgDataTrnf", errCd)
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgMassTrms->uMsgDataTrnf", errMsg)
		return false, "MsgDataTrnf error", errMsg
	}

	// PUSH ID 목록 생성 및 회원 알림 정보 등록
	var mmbNotcs []dbmlmafiacommon.MmbNotc
	// DB 시간 조회
	srvrTime, _ := GetSrvrTime(db)
	for _, element := range pMsgTrmsList {
		// 웹 사용자의 경우 디바이스가 없어 pushId를 체크
		if len(element.PushId) > 0 {
			pushIdList = append(pushIdList, element.PushId)
		}

		// 받는 회원에게 중복 메시지가 전달되지 않도록 map에 받는 회원등록아이디를 키로 하여 메시지는 저장
		if _, present := pushNotcPool[element.MmbRegId]; !present {
			msgData, err := json.Marshal(pushMsgData)
			if err != nil {
				PrintLog(nil, bcncommon.SystemLogDebug, "MsgMassTrms->pushMsgData jsonMarshal", errCd)
				PrintLog(nil, bcncommon.SystemLogDebug, "MsgMassTrms->pushMsgData jsonMarshal", errMsg)
				return false, "PushFirebase error", errMsg
			}

			notcRegId := MakeBizID("NT", 4)

			// 알림 메시지 데이터 등록
			mmbNotc := dbmlmafiacommon.MmbNotc{
				MmbRegId:     element.MmbRegId,     // 회원등록ID
				NotcRegId:    notcRegId,            // 알림등록ID
				NotcTypCd:    pNotcTypCd,           // 알림유형코드
				NotcTitle:    msgTitle,             // 알림제목
				NotcCtt:      msgCtt,               // 알림내용
				RelayInfo:    string(msgData),      // 전달정보
				Sndgdt:       srvrTime,             // 발송일
				SndgMmbRegId: element.SndgMmbRegId, // 발송회원등록ID
			}

			pushNotcPool[mmbNotc.MmbRegId] = mmbNotc
			mmbNotcs = append(mmbNotcs, mmbNotc)
		}
	}

	if len(mmbNotcs) > 0 {
		if err := db.Create(&mmbNotcs).Error; err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgMassTrms->mmbNotc", err.Error())
			return false, "MsgMassTrms error", err.Error()
		}
	}

	// Push 발송
	resultFlag, errCd, errMsg, flrCnt := PushFirebaseBatchResponse(pushIdList, msgTitle, msgCtt, pushMsgData)
	if !resultFlag {
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgMassTrms->utility.PushFirebaseBatchResponse", errCd)
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgMassTrms->utility.PushFirebaseBatchResponse", errMsg)
		PrintLog(nil, bcncommon.SystemLogDebug, "MsgMassTrms->utility.PushFirebaseBatchResponse", flrCnt)
		return false, "MsgMassTrms error", errMsg
	}

	return true, "", ""

}

// MsgDataTrnf : 메시지 데이터 변환
// @Summary :
// @Description :
func MsgDataTrnf(pNotcTypCd string, pNotcTmpl dbmlmafiacommon.NotcTmpl, pMarshVal []byte) (bool, string, string, string, string, map[string]string) {
	var msgTitle string               // 제목
	var msgCtt string                 // 내용
	var resultFlag bool               // struct to map 변환 결과
	var errPushMsg string             // struct to map 변환 오류메시지
	var pushMsgData map[string]string // struct to map 변환용

	switch pNotcTypCd {
	case "AL00100001":
		var pushMsgAL00100001 bmlmafiacommon.PushMsgAL00100001 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100001)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100001->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgDataAL00100001->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{NOTICE_TITLE}", pushMsgAL00100001.NotcTitle, -1) // 알림제목
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{NOTICE_CONTENTS}", pushMsgAL00100001.NotcCtt, -1)    // 알림내용

		// 메시지 데이터 생성
		pushMsgDataAL00100001 := bmlmafiacommon.PushMsgDataAL00100001{
			NotcTypCd: pNotcTmpl.NotcTypCd,      // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,      // 링크화면코드
			NotiNo:    pushMsgAL00100001.NotiNo, // 공지번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100001)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100001->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100001->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100002":
		var pushMsgAL00100002 bmlmafiacommon.PushMsgAL00100002 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100002)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100002->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgDataAL00100002->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// // PushMsgAL00100002 : 친구 알림
		// type PushMsgAL00100002 struct {
		//	FrndNick      string `json:"friend_nickname"`        //친구닉네임
		//	CartNm        string `json:"cartl_name"`             //카르텔명
		//	BrdNm         string `json:"board_name"`             //게시판명
		//	BltnatclTitle string `json:"bulletinarticles_title"` //게시글제목
		//	CartNo        string `json:"cartl_number"`           //카르텔번호
		//	BrdNo         string `json:"board_number"`           //게시판번호
		//	BltnNo        string `json:"bulletin_number"`        //게시번호
		// }
		//
		// // PushMsgDataAL00100002 : 친구 알림 메시지 데이터
		// type PushMsgDataAL00100002 struct {
		//	NotcTypCd string `json:"note_type_code"`  //알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
		//	CartNo    string `json:"cartl_number"`    //카르텔번호
		//	BrdNo     string `json:"board_number"`    //게시판번호
		//	BltnNo    string `json:"bulletin_number"` //게시번호
		// }
		// {FRIEND_NICKNAME}님의 새로운 게시글 알림
		// {FRIEND_NICKNAME}님이 {CARTL_NAME} > {BOARD_NAME} > {BULLETINARTICLES_TITLE}으로 글을 작성하였습니다
		// {"note_type_code": "$NOTE_TYPE_CODE$", "lnk_screen_code": "$LNK_SCREEN_CODE$", "cartl_number": "$CARTL_NUMBER$", "board_number": "$BOARD_NUMBER$", "bulletin_number": "$BULLETIN_NUMBER$"}

		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{FRIEND_NICKNAME}", pushMsgAL00100002.FrndNick, -1)         // 친구닉네임
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{FRIEND_NICKNAME}", pushMsgAL00100002.FrndNick, -1)  // 친구닉네임
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{CARTL_NAME}", pushMsgAL00100002.CartNm, -1)         // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{BOARD_NAME}", pushMsgAL00100002.BrdNm, -1)          // 게시판명
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{BULLETINARTICLES_TITLE}", pushMsgAL00100002.BltnatclTitle, -1) // 게시글제목

		// 메시지 데이터 생성
		pushMsgDataAL00100002 := bmlmafiacommon.PushMsgDataAL00100002{
			NotcTypCd: pNotcTmpl.NotcTypCd,        // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,        // 링크화면코드
			CartNo:    pushMsgAL00100002.CartNo,   // 카르텔번호
			BrdNo:     pushMsgAL00100002.BrdNo,    // 게시판번호
			BrdTypCd:  pushMsgAL00100002.BrdTypCd, // 게시판유형코드
			BltnNo:    pushMsgAL00100002.BltnNo,   // 게시번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100002)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100002->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100002->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100003":
		var pushMsgAL00100003 bmlmafiacommon.PushMsgAL00100003 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100003)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100003->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgDataAL00100003->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// PushMsgAL00100003 : 마피아 스테이킹 보상 지급 알림
		// type PushMsgAL00100003 struct {
		//	RwrdQnt string `json:"reward_quantity"` //보상수량
		// }
		//
		// // PushMsgDataAL00100003 : 마피아 스테이킹 보상 지급 알림 메시지 데이터
		// type PushMsgDataAL00100003 struct {
		//	NotcTypCd string `json:"note_type_code"`  //알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
		// }
		// 마피아 스테이킹 보상 지급
		// 마피아로부터 {REWARD_QUANTITY} mafi 스테이킹 보상 지급이 완료되었습니다
		msgTitle = pNotcTmpl.NotcTitle
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{REWARD_QUANTITY}", pushMsgAL00100003.RwrdQnt, -1) // 보상수량

		// 메시지 데이터 생성
		pushMsgDataAL00100003 := bmlmafiacommon.PushMsgDataAL00100003{
			NotcTypCd: pNotcTmpl.NotcTypCd, // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd, // 링크화면코드
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100003)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100003->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100003->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100004":
		var pushMsgAL00100004 bmlmafiacommon.PushMsgAL00100004 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100004)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100004->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgDataAL00100004->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// PushMsgAL00100004 : 카르텔 회원 초대 알림
		// type PushMsgAL00100004 struct {
		//	CartNm      string `json:"cartl_name"`                 //카르텔명
		//	IvtnMmbNick string `json:"invitation_member_nickname"` //초대회원닉네임
		// }
		//
		// // PushMsgDataAL00100004 : 카르텔 회원 초대 알림 메시지 데이터
		// type PushMsgDataAL00100004 struct {
		//	NotcTypCd string `json:"note_type_code"`  //알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
		// }
		// {CARTL_NAME} 회원 초대 알림
		// {CARTL_NAME}에서 {INVITATION_MEMBER_NICKNAME}님을 초대하였습니다
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{CARTL_NAME}", pushMsgAL00100004.CartNm, -1)                  // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{CARTL_NAME}", pushMsgAL00100004.CartNm, -1)           // 카르텔명
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{INVITATION_MEMBER_NICKNAME}", pushMsgAL00100004.IvtnMmbNick, -1) // 초대회원닉네임

		// 메시지 데이터 생성
		pushMsgDataAL00100004 := bmlmafiacommon.PushMsgDataAL00100004{
			NotcTypCd: pNotcTmpl.NotcTypCd,      // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,      // 링크화면코드
			CartNo:    pushMsgAL00100004.CartNo, // 카르텔번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100004)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100004->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100004->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100005":
		var pushMsgAL00100005 bmlmafiacommon.PushMsgAL00100005 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100005)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100005->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgDataAL00100005->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// PushMsgAL00100005 : 카르텔 회원 가입 승인 알림
		// type PushMsgAL00100005 struct {
		//	CartNm string `json:"cartl_name"` //카르텔명
		// }
		//
		// // PushMsgDataAL00100005 : 카르텔 회원 가입 승인 알림 메시지 데이터
		// type PushMsgDataAL00100005 struct {
		//	NotcTypCd string `json:"note_type_code"`  //알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
		// }
		// {CARTL_NAME} 회원 가입 승인 알림
		// {CARTL_NAME}에 회원 가입 요청이 승인되었습니다
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{CARTL_NAME}", pushMsgAL00100005.CartNm, -1) // 카르텔명
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{CARTL_NAME}", pushMsgAL00100005.CartNm, -1)     // 카르텔명

		// 메시지 데이터 생성
		pushMsgDataAL00100005 := bmlmafiacommon.PushMsgDataAL00100005{
			NotcTypCd: pNotcTmpl.NotcTypCd,      // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,      // 링크화면코드
			CartNo:    pushMsgAL00100005.CartNo, // 카르텔번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100005)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100005->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100005->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100006":
		var pushMsgAL00100006 bmlmafiacommon.PushMsgAL00100006 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100006)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100006->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgDataAL00100006->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// // PushMsgAL00100006 : 카르텔 공지 알림
		// type PushMsgAL00100006 struct {
		//	CartNm    string `json:"cartl_name"`      //카르텔명
		//	NotiTitle string `json:"notice_title"`    //공지제목
		//	Regdt     string `json:"registdate"`      //등록일
		//	CartNo    string `json:"cartl_number"`    //카르텔번호
		//	BrdNo     string `json:"board_number"`    //게시판번호
		//	BltnNo    string `json:"bulletin_number"` //게시번호
		// }
		//
		// // PushMsgDataAL00100006 : 카르텔 공지 알림 메시지 데이터
		// type PushMsgDataAL00100006 struct {
		//	NotcTypCd string `json:"note_type_code"`  //알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
		//	CartNo    string `json:"cartl_number"`    //카르텔번호
		//	BrdNo     string `json:"board_number"`    //게시판번호
		//	BltnNo    string `json:"bulletin_number"` //게시번호
		// }
		// {CARTL_NAME} 공지 알림
		// {CARTL_NAME}에서 공지가 도착했습니다 {NOTICE_TITLE} {REGISTDATE}
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{CARTL_NAME}", pushMsgAL00100006.CartNm, -1)             // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{CARTL_NAME}", pushMsgAL00100006.CartNm, -1)      // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{NOTICE_TITLE}", pushMsgAL00100006.NotiTitle, -1) // 공지제목
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{REGISTDATE}", pushMsgAL00100006.Regdt, -1)                  // 등록일

		// 메시지 데이터 생성
		pushMsgDataAL00100006 := bmlmafiacommon.PushMsgDataAL00100006{
			NotcTypCd: pNotcTmpl.NotcTypCd,        // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,        // 링크화면코드
			CartNo:    pushMsgAL00100006.CartNo,   // 카르텔번호
			BrdNo:     pushMsgAL00100006.BrdNo,    // 게시판번호
			BrdTypCd:  pushMsgAL00100006.BrdTypCd, // 게시판유형코드
			BltnNo:    pushMsgAL00100006.BltnNo,   // 게시번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100006)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100006->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100006->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100007":
		var pushMsgAL00100007 bmlmafiacommon.PushMsgAL00100007 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100007)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100007->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgDataAL00100007->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// // PushMsgAL00100007 : 카르텔 게시글 댓글 알림
		// type PushMsgAL00100007 struct {
		//	CartNm        string `json:"cartl_name"`             //카르텔명
		//	BrdNm         string `json:"board_name"`             //게시판명
		//	BltnatclTitle string `json:"bulletinarticles_title"` //게시글제목
		//	WrtrNick      string `json:"writer_nickname"`        //작성자닉네임
		//	CartNo        string `json:"cartl_number"`           //카르텔번호
		//	BrdNo         string `json:"board_number"`           //게시판번호
		//	BltnNo        string `json:"bulletin_number"`        //게시번호
		// }
		//
		// // PushMsgDataAL00100007 : 카르텔 게시글 댓글 알림 메시지 데이터
		// type PushMsgDataAL00100007 struct {
		//	NotcTypCd string `json:"note_type_code"`  //알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
		//	CartNo    string `json:"cartl_number"`    //카르텔번호
		//	BrdNo     string `json:"board_number"`    //게시판번호
		//	BltnNo    string `json:"bulletin_number"` //게시번호
		// }
		// {CARTL_NAME} 게시글 댓글 알림
		// {WRITING_NICKNAME}님이 {CARTL_NAME} > {BOARD_NAME} > {BULLETINARTICLES_TITLE}에 댓글을 남겼습니다
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{CARTL_NAME}", pushMsgAL00100007.CartNm, -1)                // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{WRITING_NICKNAME}", pushMsgAL00100007.WrtrNick, -1) // 작성자닉네임
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{CARTL_NAME}", pushMsgAL00100007.CartNm, -1)         // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{BOARD_NAME}", pushMsgAL00100007.BrdNm, -1)          // 게시판명
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{BULLETINARTICLES_TITLE}", pushMsgAL00100007.BltnatclTitle, -1) // 게시글제목

		// 메시지 데이터 생성
		pushMsgDataAL00100007 := bmlmafiacommon.PushMsgDataAL00100007{
			NotcTypCd: pNotcTmpl.NotcTypCd,        // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,        // 링크화면코드
			CartNo:    pushMsgAL00100007.CartNo,   // 카르텔번호
			BrdNo:     pushMsgAL00100007.BrdNo,    // 게시판번호
			BrdTypCd:  pushMsgAL00100007.BrdTypCd, // 게시판유형코드
			BltnNo:    pushMsgAL00100007.BltnNo,   // 게시번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100007)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100007->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100007->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100008":
		var pushMsgAL00100008 bmlmafiacommon.PushMsgAL00100008 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100008)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100008->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgDataAL00100008->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// // PushMsgAL00100008 : 카르텔 게시글 감정 표현 알림
		// type PushMsgAL00100008 struct {
		//	CartNm        string `json:"cartl_name"`             //카르텔명
		//	BrdNm         string `json:"board_name"`             //게시판명
		//	BltnatclTitle string `json:"bulletinarticles_title"` //게시글제목
		//	WrtrNick      string `json:"writer_nickname"`        //작성자닉네임
		//	CartNo        string `json:"cartl_number"`           //카르텔번호
		//	BrdNo         string `json:"board_number"`           //게시판번호
		//	BltnNo        string `json:"bulletin_number"`        //게시번호
		// }
		//
		// // PushMsgDataAL00100008 : 카르텔 게시글 감정 표현 알림 메시지 데이터
		// type PushMsgDataAL00100008 struct {
		//	NotcTypCd string `json:"note_type_code"`  //알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
		//	CartNo    string `json:"cartl_number"`    //카르텔번호
		//	BrdNo     string `json:"board_number"`    //게시판번호
		//	BltnNo    string `json:"bulletin_number"` //게시번호
		// }
		// {CARTL_NAME} 게시글 감정 표현 알림
		// {WRITING_NICKNAME}님이 {CARTL_NAME} > {BOARD_NAME} > {BULLETINARTICLES_TITLE}에 감정을 표현했습니다
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{CARTL_NAME}", pushMsgAL00100008.CartNm, -1)                // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{WRITING_NICKNAME}", pushMsgAL00100008.WrtrNick, -1) // 작성자닉네임
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{CARTL_NAME}", pushMsgAL00100008.CartNm, -1)         // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{BOARD_NAME}", pushMsgAL00100008.BrdNm, -1)          // 게시판명
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{BULLETINARTICLES_TITLE}", pushMsgAL00100008.BltnatclTitle, -1) // 게시글제목

		// 메시지 데이터 생성
		pushMsgDataAL00100008 := bmlmafiacommon.PushMsgDataAL00100008{
			NotcTypCd: pNotcTmpl.NotcTypCd,        // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,        // 링크화면코드
			CartNo:    pushMsgAL00100008.CartNo,   // 카르텔번호
			BrdNo:     pushMsgAL00100008.BrdNo,    // 게시판번호
			BrdTypCd:  pushMsgAL00100008.BrdTypCd, // 게시판유형코드
			BltnNo:    pushMsgAL00100008.BltnNo,   // 게시번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100008)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100008->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100008->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100009":
		var pushMsgAL00100009 bmlmafiacommon.PushMsgAL00100009 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100009)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100009->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgDataAL00100009->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// // PushMsgAL00100009 : 카르텔 회원 정지 알림
		// type PushMsgAL00100009 struct {
		// CartNm     string `json:"cartl_name"`     //카르텔명
		// Nick       string `json:"nickname"`       //닉네임
		// StopDayCnt string `json:"stop_day_count"` //정지일수
		// }
		//
		// // PushMsgDataAL00100009 : 카르텔 회원 정지 알림 메시지 데이터
		// type PushMsgDataAL00100009 struct {
		//	NotcTypCd string `json:"note_type_code"`  //알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
		// }
		// {CARTL_NAME} 회원 정지 알림
		// {NICKNAME}님은 {CARTL_NAME}에 {STOP_DAY_COUNT} 일 동안 정지되었습니다
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{CARTL_NAME}", pushMsgAL00100009.CartNm, -1)        // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{NICKNAME}", pushMsgAL00100009.Nick, -1)     // 닉네임
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{CARTL_NAME}", pushMsgAL00100009.CartNm, -1) // 카르텔명
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{STOP_DAY_COUNT}", pushMsgAL00100009.StopDayCnt, -1)    // 정지일수

		// 메시지 데이터 생성
		pushMsgDataAL00100009 := bmlmafiacommon.PushMsgDataAL00100009{
			NotcTypCd: pNotcTmpl.NotcTypCd,      // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,      // 링크화면코드
			CartNo:    pushMsgAL00100009.CartNo, // 카르텔번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100009)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100009->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100009->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100010":
		var pushMsgAL00100010 bmlmafiacommon.PushMsgAL00100010 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100010)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgAL00100010->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgAL00100010->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// // PushMsgAL00100010 : 카르텔 권한 변경 알림
		// type PushMsgAL00100010 struct {
		//CartNo    string `json:"cartl_number"`          // 카르텔번호
		//CartNm    string `json:"cartl_name"`            // 카르텔명
		//Nick      string `json:"nickname"`              // 닉네임
		//BefAuthNm string `json:"before_authority_name"` // 전권한명
		//AfAuthNm  string `json:"after_authority_name"`  // 후권한명
		// }
		//
		// // PushMsgDataAL00100010 : 카르텔 권한 변경 알림 메시지 데이터
		// type PushMsgDataAL00100010 struct {
		//	NotcTypCd string `json:"note_type_code"`  //알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
		//  CartNo:    pushMsgAL00100009.CartNo, //카르텔번호
		// }
		// {CARTL_NAME} 회원 권한 변경 알림
		// {NICKNAME}님 {CARTL_NAME} 권한이 {BEFORE_AUTHORITY_NAME}에서 {AFTER_AUTHORITY_NAME}으로 변경되었습니다
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{CARTL_NAME}", pushMsgAL00100010.CartNm, -1)                      // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{NICKNAME}", pushMsgAL00100010.Nick, -1)                   // 닉네임
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{CARTL_NAME}", pushMsgAL00100010.CartNm, -1)               // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{BEFORE_AUTHORITY_NAME}", pushMsgAL00100010.BefAuthNm, -1) // 전권한명
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{AFTER_AUTHORITY_NAME}", pushMsgAL00100010.AfAuthNm, -1)              // 후권한명

		// 메시지 데이터 생성
		pushMsgDataAL00100010 := bmlmafiacommon.PushMsgDataAL00100010{
			NotcTypCd: pNotcTmpl.NotcTypCd,      // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,      // 링크화면코드
			CartNo:    pushMsgAL00100010.CartNo, // 카르텔번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100010)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgAL00100010->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgAL00100010->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100011":
		var pushMsgAL00100011 bmlmafiacommon.PushMsgAL00100011 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100011)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgAL00100011->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgAL00100011->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// // PushMsgAL00100010 : 카르텔 권한 변경 알림
		// type PushMsgAL00100010 struct {
		// CartNm     string `json:"cartl_name"`     //카르텔명
		// BefAuthNm string `json:"before_authority_name"` //전권한명
		// AfAuthNm string `json:"after_authority_name"` //후권한명
		// }
		//
		// // PushMsgDataAL00100009 : 카르텔 회원 정지 알림 메시지 데이터
		// type PushMsgDataAL00100010 struct {
		//	NotcTypCd string `json:"note_type_code"`  //알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` //링크화면코드
		//  CartNo:    pushMsgAL00100009.CartNo, //카르텔번호
		// }
		// {CARTL_NAME} 회원 정지 알림
		// {NICKNAME}님은 {CARTL_NAME}에 {STOP_DAY_COUNT} 일 동안 정지되었습니다
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{CARTL_NAME}", pushMsgAL00100011.CartNm, -1)        // 카르텔명
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{NICKNAME}", pushMsgAL00100011.Nick, -1)     // 닉네임
		pNotcTmpl.NotcCtt = strings.Replace(pNotcTmpl.NotcCtt, "{CARTL_NAME}", pushMsgAL00100011.CartNm, -1) // 카르텔명
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{REQUEST_STATE_NAME}", pushMsgAL00100011.ReqStNm, -1)   // 요청상태명

		// 메시지 데이터 생성
		pushMsgDataAL00100011 := bmlmafiacommon.PushMsgDataAL00100011{
			NotcTypCd: pNotcTmpl.NotcTypCd,      // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,      // 링크화면코드
			CartNo:    pushMsgAL00100011.CartNo, // 카르텔번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100011)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgAL00100011->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgAL00100011->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100012":
		var pushMsgAL00100012 bmlmafiacommon.PushMsgAL00100012 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100012)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgAL00100012->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgAL00100012->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// PushMsgAL00100012 : 후원 알림
		// type PushMsgAL00100012 struct {
		//	CartNo string `json:"cartl_number"`              // 카르텔번호
		//	Pint   string `json:"point" gorm:"column:pint"`  //포인트
		//	Msg    string `json:"message" gorm:"column:msg"` //메시지
		// }
		//
		// // PushMsgDataAL00100012 : 카르텔 개설 신청 결과 알림 메시지 데이터
		// type PushMsgDataAL00100012 struct {
		//	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
		//	CartNo    string `json:"cartl_number"`    // 카르텔번호
		// }
		// [후원] {HART} 불렛을 후원 받았습니다
		// {SPOS_MSG}
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{HART}", pushMsgAL00100012.SposPint, -1) // 포인트
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{SPOS_MSG}", pushMsgAL00100012.SposMsg, -1)  // 응원메시지

		// 메시지 데이터 생성
		pushMsgDataAL00100012 := bmlmafiacommon.PushMsgDataAL00100012{
			NotcTypCd: pNotcTmpl.NotcTypCd,      // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,      // 링크화면코드
			CartNo:    pushMsgAL00100012.CartNo, // 카르텔번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100012)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100012->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100012->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100013":
		var pushMsgAL00100013 bmlmafiacommon.PushMsgAL00100013 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100013)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgAL00100013->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgAL00100013->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// PushMsgAL00100013 : 런치패드 판매 시작 알림
		// type PushMsgAL00100013 struct {
		//	NftSaleNm string `json:"nft_sl_name"` //NFT판매명
		// }
		//
		// // PushMsgDataAL00100013 : 런치패드 판매 시작 알림
		// type PushMsgDataAL00100013 struct {
		//	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
		// }
		// {런치패드} 판매시작
		// {NFT_SALE_NAME}이 판매 시작하였습니다
		msgTitle = pNotcTmpl.NotcTitle
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{NFT_SALE_NAME}", pushMsgAL00100013.NftSaleNm, -1) // NFT 판매명

		// 메시지 데이터 생성
		pushMsgDataAL00100013 := bmlmafiacommon.PushMsgDataAL00100013{
			NotcTypCd: pNotcTmpl.NotcTypCd, // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd, // 링크화면코드
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100013)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100013->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100013->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100014":
		var pushMsgAL00100014 bmlmafiacommon.PushMsgAL00100014 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100014)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgAL00100014->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgAL00100014->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// PushMsgAL00100014 : 런치패드 판매 종료 알림
		// type PushMsgAL00100014 struct {
		//	NftSaleNm string `json:"nft_sl_name"` //NFT판매명
		// }
		//
		// // PushMsgDataAL00100014 : 런치패드 판매 종료 알림
		// type PushMsgDataAL00100014 struct {
		//	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
		// }
		// {런치패드} 판매종료
		// {NFT_SALE_NAME}이 판매 종료되었습니다
		msgTitle = pNotcTmpl.NotcTitle
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{NFT_SALE_NAME}", pushMsgAL00100014.NftSaleNm, -1) // NFT 판매명

		// 메시지 데이터 생성
		pushMsgDataAL00100014 := bmlmafiacommon.PushMsgDataAL00100014{
			NotcTypCd: pNotcTmpl.NotcTypCd, // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd, // 링크화면코드
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100014)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100014->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100014->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100015":
		var pushMsgAL00100015 bmlmafiacommon.PushMsgAL00100015 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100015)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgAL00100015->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgAL00100015->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// PushMsgAL00100015 : 런치패드 판매 예정 알림
		// type PushMsgAL00100015 struct {
		// 	NftSaleNm string `json:"nft_sl_name"` //NFT판매명
		// 	SaleStrdt string `json:"sl_startdt"`  //판매시작일
		// }
		//
		// // PushMsgDataAL00100015 : 런치패드 판매 예정 알림
		// type PushMsgDataAL00100015 struct {
		//	NotcTypCd string `json:"note_type_code"`  // 알림유형코드
		//	LnkScrnCd string `json:"lnk_screen_code"` // 링크화면코드
		// }
		// {런치패드} 판매예정
		// {NFT_SALE_NAME}이 {SALE_STRDT} 판매될 예정입니다
		msgTitle = pNotcTmpl.NotcTitle
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{NFT_SALE_NAME}", pushMsgAL00100015.NftSaleNm, -1) // NFT 판매명
		msgCtt = strings.Replace(msgCtt, "{SALE_STRDT}", pushMsgAL00100015.SaleStrdt, -1)               // 판매시작날짜

		// 메시지 데이터 생성
		pushMsgDataAL00100015 := bmlmafiacommon.PushMsgDataAL00100015{
			NotcTypCd: pNotcTmpl.NotcTypCd, // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd, // 링크화면코드
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100015)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100015->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100015->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100016":
		var pushMsgAL00100016 bmlmafiacommon.PushMsgAL00100016 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100016)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgAL00100016->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgAL00100016->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// PushMsgAL00100016 : 카르텔 투표 진행(신규) 상태 변경
		// type PushMsgAL00100016 struct {
		// 	CartNm   string `json:"cartl_name"`        //카르텔명
		// 	CartNo   string `json:"cartl_number"`      //카르텔번호
		// 	VotTitle string `json:"vote_title"`        //투표제목
		// 	VotBrdNo string `json:"vote_board_number"` //투표게시판번호
		// 	VotNo    string `json:"vote_number"`       //투표번호
		// }
		//
		// // PushMsgDataAL00100016 : 카르텔 투표 진행(신규) 상태 변경
		// type PushMsgDataAL00100016 struct {
		// 	NotcTypCd string `json:"note_type_code"`    //알림유형코드
		// 	LnkScrnCd string `json:"lnk_screen_code"`   //링크화면코드
		// 	CartNo    string `json:"cartl_number"`      //카르텔번호
		// 	VotBrdNo  string `json:"vote_board_number"` //투표게시판번호
		// 	VotNo     string `json:"vote_number"`       //투표번호
		// }
		// {CARTL_NAME} 보팅 시작
		// {VOT_TITLE}의 보팅이 시작되었습니다
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{CARTL_NAME}", pushMsgAL00100016.CartNm, -1) // 카르텔명
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{VOT_TITLE}", pushMsgAL00100016.VotTitle, -1)    // 투표제목

		// 메시지 데이터 생성
		pushMsgDataAL00100016 := bmlmafiacommon.PushMsgDataAL00100016{
			NotcTypCd: pNotcTmpl.NotcTypCd,        // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,        // 링크화면코드
			CartNo:    pushMsgAL00100016.CartNo,   // 카르텔번호
			VotBrdNo:  pushMsgAL00100016.VotBrdNo, // 카르텔게시판번호
			VotNo:     pushMsgAL00100016.VotNo,    // 투표번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100016)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100016->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100016->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	case "AL00100017":
		var pushMsgAL00100017 bmlmafiacommon.PushMsgAL00100017 // struct to map 변환용

		// byte to struct
		err := json.Unmarshal(pMarshVal, &pushMsgAL00100017)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgAL00100017->Unmarshal", "json.Unmarshal error")
			return false, "json.Unmarshal error", "MsgDataTrnf->pushMsgAL00100017->Unmarshal Error", msgTitle, msgCtt, pushMsgData
		}

		// 알림 템플릿 정보 설정
		// PushMsgAL00100017 : 참여한 카르텔 투표 종료 상태 변경
		// type PushMsgAL00100017 struct {
		// 	CartNm   string `json:"cartl_name"`        //카르텔명
		// 	CartNo   string `json:"cartl_number"`      //카르텔번호
		// 	VotTitle string `json:"vote_title"`        //투표제목
		// 	VotBrdNo string `json:"vote_board_number"` //투표게시판번호
		// 	VotNo    string `json:"vote_number"`       //투표번호
		// }
		//
		// // PushMsgDataAL00100017 : 참여한 카르텔 투표 종료 상태 변경
		// type PushMsgDataAL00100017 struct {
		// 	NotcTypCd string `json:"note_type_code"`    // 알림유형코드
		// 	LnkScrnCd string `json:"lnk_screen_code"`   // 링크화면코드
		// 	CartNo    string `json:"cartl_number"`      //카르텔번호
		// 	VotBrdNo  string `json:"vote_board_number"` //투표게시판번호
		// 	VotNo     string `json:"vote_number"`       //투표번호
		// }
		// {CARTL_NAME} 보팅 종료
		// {VOT_TITLE}의 보팅이 종료되었습니다. 보팅결과를 확인하세요
		msgTitle = strings.Replace(pNotcTmpl.NotcTitle, "{CARTL_NAME}", pushMsgAL00100017.CartNm, -1) // 카르텔명
		msgCtt = strings.Replace(pNotcTmpl.NotcCtt, "{VOT_TITLE}", pushMsgAL00100017.VotTitle, -1)    // 투표제목

		// 메시지 데이터 생성
		pushMsgDataAL00100017 := bmlmafiacommon.PushMsgDataAL00100017{
			NotcTypCd: pNotcTmpl.NotcTypCd,        // 알림유형코드
			LnkScrnCd: pNotcTmpl.LnkScrnCd,        // 링크화면코드
			CartNo:    pushMsgAL00100017.CartNo,   // 카르텔번호
			VotBrdNo:  pushMsgAL00100017.VotBrdNo, // 투표게시판번호
			VotNo:     pushMsgAL00100017.VotNo,    // 투표번호
		}

		// Push Data 생성
		resultFlag, errPushMsg, pushMsgData = ConvertStructToMap(pushMsgDataAL00100017)
		if !resultFlag {
			PrintLog(nil, bcncommon.SystemLogDebug, "MsgDataTrnf->pushMsgDataAL00100017->ConvertStructToMap", "ConvertStructToMap error("+errPushMsg+")")
			return false, "ConvertStructToMap error", "MsgDataTrnf->pushMsgDataAL00100017->ConvertStructToMap Error", msgTitle, msgCtt, pushMsgData
		}
	default:

	}

	return true, "", "", msgTitle, msgCtt, pushMsgData

}

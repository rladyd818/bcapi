package utility

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlcommon "bcapi/com/bizmodels/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"context"

	firebase "firebase.google.com/go"
	"firebase.google.com/go/auth"
	"firebase.google.com/go/messaging"
	"google.golang.org/api/option"
	"gorm.io/gorm"
)

// 패키지 로드시 초기화
func init() {
}

// PushFirebase :
func PushFirebase(db *gorm.DB, pMmbNo string, pMmbRegId string, pPushId string, pTitle string, pCtt string, pTrmsMsgData map[string]string) (bool, string, string) {

	PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->pMmbNo", pMmbNo)
	PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->pMmbRegId", pMmbRegId)
	PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->pPushId", pPushId)
	PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->pTitle", pTitle)
	PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->pCtt", pCtt)
	PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->pTrmsMsgData", pTrmsMsgData)

	var (
		mmbDvic    dbmlmafiamem.MmbDvic
		isPushFlag bool = false
	)

	if len(pPushId) > 0 {
		isPushFlag = true
	} else if len(pMmbNo) > 0 || len(pMmbRegId) > 0 {

		dMmbInfo := db.Select(`
			md.mmb_reg_id,
			md.udid,
			md.mble_os_cd,
			md.os_ver,
			md.dvic_st_cd,
			md.push_id,
			md.regdt,
			md.moddt
		`)
		dMmbInfo = dMmbInfo.Table("mmb_info mi")
		dMmbInfo = dMmbInfo.Joins("INNER JOIN mmb_dvic md ON md.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd = 'MB00500005' AND md.dvic_st_cd = 'AP00400002'")

		if len(pMmbRegId) > 0 {
			dMmbInfo = dMmbInfo.Where("mi.mmb_reg_id = ?", pMmbRegId)
		}

		if len(pMmbNo) > 0 {
			dMmbInfo = dMmbInfo.Where("mi.mmb_no = ?", pMmbNo)
		}

		// 회원 정보 검색
		if err := dMmbInfo.Find(&mmbDvic).Error; err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase-->mmbInfo", err.Error())
			return false, bcnmafiacommon.E001300001, bcnmafiacommon.E001300001Msg
		}

		if len(mmbDvic.PushId) > 0 {
			pPushId = mmbDvic.PushId
			isPushFlag = true
		} else {
			PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase-->len(mmbDvic.PushId) > 0", "")
			return false, bcnmafiacommon.E001300003, bcnmafiacommon.E001300003Msg
		}
	}

	if isPushFlag {
		ctx := context.Background()
		opt := option.WithCredentialsFile(bmlcommon.GetConfig().KeyFileFirebaseServiceAuthKey)
		app, err := firebase.NewApp(ctx, nil, opt)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->firebase.NewApp(ctx, nil, opt)", err)
			return false, bcnmafiacommon.E001300002, bcnmafiacommon.E001300002Msg
		}

		// "exactly one of token, topic or condition must be specified" 에러가 발생하고 있어 토큰을 체크함.
		token, err := isValidToken(app, ctx, pPushId)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->isValidToken(app, ctx, pPushId)", err)
			return false, bcnmafiacommon.E001300002, bcnmafiacommon.E001300002Msg
		}
		NewEnc(nil, bcncommon.SystemLogDebug).SetTag("PushFirebase->isValidToken(app, ctx, pPushId)").Loggingf("token", token)

		client, err := app.Messaging(ctx)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->app.Messaging(ctx)", err)
			return false, bcnmafiacommon.E001300002, bcnmafiacommon.E001300002Msg
		}

		message := &messaging.Message{
			Notification: &messaging.Notification{Title: pTitle, Body: pCtt},
			Data:         pTrmsMsgData,
			Token:        pPushId,
		}

		response, err := client.Send(ctx, message)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogError, "PushFirebase->client.Send(ctx, message)", err, "message", message)
			return false, bcnmafiacommon.E001300002, bcnmafiacommon.E001300002Msg
		}
		PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->response", response)

		return true, "", ""
	} else {
		PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebase->isPushFlag)", isPushFlag)
		return false, bcnmafiacommon.E001300002, bcnmafiacommon.E001300002Msg
	}
}

// PushFirebaseTopic :
func PushFirebaseTopic(pTitle string, pMessage string, pActionCd string) (bool, string, string) {

	// The topic name can be optionally prefixed with "/topics/".
	topic := "notice"

	// Obtain a messaging.Client from the App.
	ctx := context.Background()

	// // OAuth 2.0 갱신 토큰 사용
	// https://firebase.google.com/docs/admin/setup#using_an_oauth_20_refresh_token
	opt := option.WithCredentialsFile(bmlcommon.GetConfig().KeyFileFirebaseServiceAuthKey)
	config := &firebase.Config{ProjectID: bmlcommon.GetConfig().FirebaseInfoProjectID}
	app, err := firebase.NewApp(ctx, config, opt)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebaseTopic->firebase.NewApp(ctx, config, opt)", err)
		return false, "", err.Error()
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebaseTopic->app.Messaging(ctx)", err)
		return false, "", err.Error()
	}

	// See documentation on defining a message payload.
	message := &messaging.Message{
		Notification: &messaging.Notification{Title: pTitle, Body: pMessage},
		Data: map[string]string{
			// "title":     pTitle,
			// "contents":  pMessage,
			"action_cd": pActionCd,
		},
		Topic: topic,
	}

	// Send a message to the devices subscribed to the provided topic.
	response, err := client.Send(ctx, message)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "PushFirebaseTopic->client.Send(ctx, message)", err, "message", message)
		return false, "", err.Error()
	}
	// Response is a message ID string.
	PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebaseTopic->response", response)
	return true, "", ""
}

// PushFirebaseBatchResponse :
func PushFirebaseBatchResponse(pPushIdList []string, pTitle string, pCtt string, pTrmsMsgData map[string]string) (bool, string, string, int) {
	// 푸쉬 분할 발송(전체 / 500(firebase에서 허용된 요청 1회당 최대 메시지 개수))
	loopCnt := len(pPushIdList) / 500
	divRemain := len(pPushIdList) % 500
	if divRemain > 0 {
		loopCnt += 1
	}

	var flrCnt int = 0

	// Obtain a messaging.Client from the App.
	ctx := context.Background()

	// // OAuth 2.0 갱신 토큰 사용
	// https://firebase.google.com/docs/admin/setup#using_an_oauth_20_refresh_token
	opt := option.WithCredentialsFile(bmlcommon.GetConfig().KeyFileFirebaseServiceAuthKey)
	config := &firebase.Config{ProjectID: bmlcommon.GetConfig().FirebaseInfoProjectID}
	app, err := firebase.NewApp(ctx, config, opt)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebaseBatchResponse->firebase.NewApp(ctx, config, opt)", err)
		return false, "", err.Error(), flrCnt
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebaseBatchResponse->app.Messaging(ctx)", err)
		return false, "", err.Error(), flrCnt
	}

	for i := 0; i < loopCnt; i++ {
		startIdx := i * 500
		endIdx := 0

		// 나머지가 있고 반복문의 마지막일 때
		if divRemain > 0 && i == loopCnt-1 {
			endIdx = (i * 500) + divRemain
		} else {
			endIdx = (i + 1) * 500
		}

		message := &messaging.MulticastMessage{
			Notification: &messaging.Notification{Title: pTitle, Body: pCtt},
			Data:         pTrmsMsgData,
			Tokens:       pPushIdList[startIdx:endIdx],
		}

		br, err := client.SendMulticast(context.Background(), message)
		if err != nil {
			PrintLog(nil, bcncommon.SystemLogError, "PushFirebaseBatchResponse->client.SendMulticast(context.Background(), message)", err)
			return false, "", err.Error(), flrCnt
		}

		if br.FailureCount > 0 {
			var failedTokens []string
			for idx, resp := range br.Responses {
				if !resp.Success {
					// The order of responses corresponds to the order of the registration tokens.
					failedTokens = append(failedTokens, pPushIdList[idx])
				}
			}

			PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebaseBatchResponse->failedTokens", failedTokens)
			flrCnt = br.FailureCount
		}
	}

	return true, "", "", flrCnt
}

// FCM 토큰 유효성 확인
func isValidToken(app *firebase.App, ctx context.Context, idToken string) (*auth.Token, error) {
	client, err := app.Auth(ctx)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebaseBatchResponse->isValidToken", "error getting Auth client", err, "ctx", ctx)
		return nil, err
	}

	token, err := client.VerifyIDToken(ctx, idToken)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebaseBatchResponse->isValidToken", "error verifying ID token", err, "idToken", idToken)
		return nil, err
	}

	PrintLog(nil, bcncommon.SystemLogDebug, "PushFirebaseBatchResponse->isValidToken", "Verified ID token", token)
	return token, nil
}

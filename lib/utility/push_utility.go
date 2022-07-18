package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"context"
	firebase "firebase.google.com/go"
	"firebase.google.com/go/messaging"

	"google.golang.org/api/option"
)

// 패키지 로드시 초기화
func init() {
}

// PushFirebase :
func PushFirebase(pTitle string, pCtt string, pTrmsMsgData map[string]string) (bool, string, string) {
	ctx := context.Background()
	opt := option.WithCredentialsFile(useConfig.KeyFileFirebaseServiceAuthKey)
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "PushFirebase->firebase.NewApp(ctx, nil, opt)", err)
		return false, "", err.Error()
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "PushFirebase->app.Messaging(ctx)", err)
		return false, "", err.Error()
	}

	message := &messaging.Message{
		Notification: &messaging.Notification{Title: pTitle, Body: pCtt},
		Data:         pTrmsMsgData,
		Token:        "ccen6eabTP6zwm31n21aSk:APA91bH-qzqlvg1_WAn8tJE6TEEUQHgn6f_W5JjLYl7Z_cew-2-IhnPDqcjRC3wqWBy2CD6zN69VgmT1iCfwWgxa-pjRrFE-GGJ2pqKzHTf9mR0gFIOcJcCg5x4f_ZRqc6WXa0Pu1dSw",
	}

	response, err := client.Send(ctx, message)
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "PushFirebase->client.Send(ctx, message)", err)
		return false, "", err.Error()
	}
	PrintLog(bcncommon.SystemLogDebug, "PushFirebase->response", response)

	return true, "", ""
}

// PushFirebaseTopic :
func PushFirebaseTopic(pTitle string, pMessage string, pActionCd string) (bool, string, string) {

	// The topic name can be optionally prefixed with "/topics/".
	topic := "notice"

	// Obtain a messaging.Client from the App.
	ctx := context.Background()

	// // OAuth 2.0 갱신 토큰 사용
	// https://firebase.google.com/docs/admin/setup#using_an_oauth_20_refresh_token
	opt := option.WithCredentialsFile(useConfig.KeyFileFirebaseServiceAuthKey)
	config := &firebase.Config{ProjectID: useConfig.FirebaseInfoProjectID}
	app, err := firebase.NewApp(ctx, config, opt)
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "PushFirebaseTopic->firebase.NewApp(ctx, config, opt)", err)
		return false, "", err.Error()
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "PushFirebaseTopic->app.Messaging(ctx)", err)
		return false, "", err.Error()
	}

	// See documentation on defining a message payload.
	message := &messaging.Message{
		Notification: &messaging.Notification{Title: pTitle, Body: pMessage},
		Data: map[string]string{
			//"title":     pTitle,
			//"contents":  pMessage,
			"action_cd": pActionCd,
		},
		Topic: topic,
	}

	// Send a message to the devices subscribed to the provided topic.
	response, err := client.Send(ctx, message)
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "PushFirebaseTopic->client.Send(ctx, message)", err)
		return false, "", err.Error()
	}
	// Response is a message ID string.
	PrintLog(bcncommon.SystemLogDebug, "PushFirebaseTopic->response", response)
	return true, "", ""
}

// PushFirebaseBatchResponse :
func PushFirebaseBatchResponse(pList []string, pTitle string, pMessage string, pActionCd string) (bool, string, string) {

	// Obtain a messaging.Client from the App.
	ctx := context.Background()

	// // OAuth 2.0 갱신 토큰 사용
	// https://firebase.google.com/docs/admin/setup#using_an_oauth_20_refresh_token
	opt := option.WithCredentialsFile(useConfig.KeyFileFirebaseServiceAuthKey)
	config := &firebase.Config{ProjectID: useConfig.FirebaseInfoProjectID}
	app, err := firebase.NewApp(ctx, config, opt)
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "PushFirebaseBatchResponse->firebase.NewApp(ctx, config, opt)", err)
		return false, "", err.Error()
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "PushFirebaseBatchResponse->app.Messaging(ctx)", err)
		return false, "", err.Error()
	}

	message := &messaging.MulticastMessage{
		Notification: &messaging.Notification{Title: pTitle, Body: pMessage},
		Data: map[string]string{
			//"title":     pTitle,
			//"contents":  pMessage,
			"action_cd": pActionCd,
		},
		Tokens: pList,
	}

	br, err := client.SendMulticast(context.Background(), message)
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "PushFirebaseBatchResponse->client.SendMulticast(context.Background(), message)", err)
		return false, "", err.Error()
	}

	if br.FailureCount > 0 {
		var failedTokens []string
		for idx, resp := range br.Responses {
			if !resp.Success {
				// The order of responses corresponds to the order of the registration tokens.
				failedTokens = append(failedTokens, pList[idx])
			}
		}

		PrintLog(bcncommon.SystemLogDebug, "PushFirebaseBatchResponse->failedTokens", failedTokens)
	}
	return true, "", ""
}

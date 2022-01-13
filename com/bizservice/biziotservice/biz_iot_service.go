package biziotservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmliot "bcapi/com/bizmodels/iot"
	hlfbmlcommon "bcapi/lib/hyperledgersdk/bizmodels/common"
	hlfsdkservice "bcapi/lib/hyperledgersdk/hlfsdkservice"
	bmlhyperledgerproto "bcapi/lib/hyperledgersdk/proto/iot"
	"bcapi/lib/utility"
	"encoding/json"
	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
	"strings"
)

var cc *channel.Client             // Hyperledger Chaincode 채널 클라이언트
var reqPeers channel.RequestOption // Hyperledger Chaincode 채널 요청옵션

// 패키지 로드시 초기화
func init() {
}

// SenrListInq : IoT 센서 목록 조회
// @Summary
// @Description 센서 목록 쿼리
// @Param pStartDeviceId string, pEndDeviceId string
// @Success string(resultFlagVal.Payload), true, "", ""
// @Failure string(resultFlagVal.Payload), false, error code, error message
func SenrListInq(pStartDeviceId string, pEndDeviceId string) (string, bool, string, string) {

	// Request 정보
	sendArgTmp := [][]byte{[]byte(pStartDeviceId), []byte(pEndDeviceId)}

	// HLF Chaincode 전송 정보 설정
	hlfSendInfo := hlfbmlcommon.HLFSendInfo{
		ChannelNm:  "fabiot",        // Chaincode invoke 함수 지정
		CallFnctNm: "GetAllDevices", // Chaincode 실행 함수 지정
		TrmsInfo:   sendArgTmp,      // Chaincode 실행 함수 전달 파라미터
	}

	// HLF Chaincode 정보 조회 호출
	resultFlagVal, resultFlag, errCd, errMsg := hlfsdkservice.ChainCdInq(hlfSendInfo)
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->hlfSendInfo : ", hlfSendInfo)
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->resultFlagVal : ", resultFlagVal)
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->resultFlagVal.Payload : ", len(resultFlagVal.Payload))
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->resultFlag : ", resultFlag)
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->errCd : ", errCd)
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->errMsg : ", errMsg)

	return string(resultFlagVal.Payload), resultFlag, errCd, errMsg
}

// SenrInfoInq : IoT 센서 정보 조회
// @Summary
// @Description 센서 정보 쿼리
// @Param pDeviceId string
// @Success string(resultFlagVal.Payload), true, "", ""
// @Failure string(resultFlagVal.Payload), false, error code, error message
func SenrInfoInq(pDeviceId string) (string, bool, string, string) {

	// Request 정보
	sendArgTmp := [][]byte{[]byte(pDeviceId)}

	// HLF Chaincode 전송 정보 설정
	hlfSendInfo := hlfbmlcommon.HLFSendInfo{
		ChannelNm:  "fabiot",        // Chaincode invoke 함수 지정
		CallFnctNm: "GetDeviceInfo", // Chaincode 실행 함수 지정
		TrmsInfo:   sendArgTmp,      // Chaincode 실행 함수 전달 파라미터
	}

	// HLF Chaincode 정보 조회 호출
	resultFlagVal, resultFlag, errCd, errMsg := hlfsdkservice.ChainCdInq(hlfSendInfo)
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->hlfSendInfo : ", hlfSendInfo)
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->resultFlagVal : ", resultFlagVal)
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->resultFlagVal.Payload : ", len(resultFlagVal.Payload))
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->resultFlag : ", resultFlag)
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->errCd : ", errCd)
	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->errMsg : ", errMsg)
	return string(resultFlagVal.Payload), resultFlag, errCd, errMsg
}

// SenrInfoSave : IoT 센서 정보 저장
// @Summary
// @Description 체인코드 실행
// @Param pDevice bmlhyperledgerproto.DeviceRequest
// @Success bmliot.TxResult, true, "", ""
// @Failure bmliot.TxResult, false, error code, error message
func SenrInfoSave(pDevice bmlhyperledgerproto.SensorLogInfo) (bmliot.TxResult, bool, string, string) {

	var txResult bmliot.TxResult

	// Request 정보
	sendArgTmp := [][]byte{[]byte(pDevice.ID), []byte(pDevice.LogHash), []byte(pDevice.LogVal)}

	// HLF Chaincode 전송 정보 설정
	hlfSendInfo := hlfbmlcommon.HLFSendInfo{
		ChannelNm:  "fabiot",     // Chaincode invoke 함수 지정
		CallFnctNm: "SaveDevice", // Chaincode 실행 함수 지정
		TrmsInfo:   sendArgTmp,   // Chaincode 실행 함수 전달 파라미터
	}

	// HLF Chaincode 정보 저장 호출
	resultVal, errCd, errMsg := hlfsdkservice.ChainCdExec(hlfSendInfo)
	if errCd != "" {
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->hlfsdkservice.ChainCdExec(hlfSendInfo)-->err : ", errMsg)
		return txResult, false, errCd, errMsg
	}

	if err := json.Unmarshal(resultVal.Payload, &txResult); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->json.Unmarshal(response.Payload, txResult)-->err : ", err)
		return txResult, false, bcncommon.E000100001, err.Error()
	}

	if strings.Compare("00", txResult.ResultCD) != 0 {
		errCd = txResult.ResultCD
		errMsg = txResult.ResultMsg
		return txResult, false, errCd, errMsg
	}

	return txResult, true, errCd, errMsg
}

// SenrInfoChg : IoT 센서 정보 수정 저장
// @Summary
// @Description 체인코드 실행
// @Param pDeviceID string
// @Success bmliot.TxResult, true, "", ""
// @Failure bmliot.TxResult, false, error code, error message
func SenrInfoChg(pDevice bmlhyperledgerproto.SensorLogInfo) (bmliot.TxResult, bool, string, string) {

	var txResult bmliot.TxResult

	// Request 정보
	sendArgTmp := [][]byte{[]byte(pDevice.ID), []byte(pDevice.LogHash), []byte(pDevice.LogVal)}

	// HLF Chaincode 전송 정보 설정
	hlfSendInfo := hlfbmlcommon.HLFSendInfo{
		ChannelNm:  "fabiot",    // Chaincode invoke 함수 지정
		CallFnctNm: "ChgDevice", // Chaincode 실행 함수 지정
		TrmsInfo:   sendArgTmp,  // Chaincode 실행 함수 전달 파라미터
	}

	// HLF Chaincode 정보 저장 호출
	resultVal, errCd, errMsg := hlfsdkservice.ChainCdExec(hlfSendInfo)
	if errCd != "" {
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->hlfsdkservice.ChainCdExec(hlfSendInfo)-->err : ", errMsg)
		return txResult, false, errCd, errMsg
	}

	if err := json.Unmarshal(resultVal.Payload, &txResult); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->json.Unmarshal(response.Payload, txResult)-->err : ", err)
		return txResult, false, bcncommon.E000100001, err.Error()
	}

	return txResult, true, errCd, errMsg
}

// SenrInfoDel : IoT 센서 정보 삭제
// @Summary
// @Description 체인코드 실행
// @Param pDeviceID string
// @Success bmliot.TxResult, true, "", ""
// @Failure bmliot.TxResult, false, error code, error message
func SenrInfoDel(pDeviceID string) (bmliot.TxResult, bool, string, string) {

	var txResult bmliot.TxResult

	// Request 정보 json Marshal
	//argTmp, _ := json.Marshal(pDevice)

	sendArgTmp := [][]byte{[]byte(pDeviceID)}

	// HLF Chaincode 전송 정보 설정
	hlfSendInfo := hlfbmlcommon.HLFSendInfo{
		ChannelNm:  "fabiot",       // Chaincode invoke 함수 지정
		CallFnctNm: "DeleteDevice", // Chaincode 실행 함수 지정
		TrmsInfo:   sendArgTmp,     // Chaincode 실행 함수 전달 파라미터
	}

	// HLF Chaincode 정보 저장 호출
	resultVal, errCd, errMsg := hlfsdkservice.ChainCdExec(hlfSendInfo)
	if errCd != "" {
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->hlfsdkservice.ChainCdExec(hlfSendInfo)-->err : ", errMsg)
		return txResult, false, errCd, errMsg
	}

	if err := json.Unmarshal(resultVal.Payload, &txResult); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->json.Unmarshal(response.Payload, txResult)-->err : ", err)
		return txResult, false, bcncommon.E000100001, err.Error()
	}

	return txResult, true, errCd, errMsg
}

////디바이스 목록 정보 생성
//var queryResult []bmliot.QueryResult
//
////if err := json.Unmarshal(resultFlagVal.Payload, &queryResult); err != nil {
////	utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->SenrInfoInq->json.Unmarshal(resultFlagVal.Payload, &queryResult)-->err : ", err)
////	return queryResult, false, bcncommon.E000100001, err.Error()
////}
//
//for _, row := range resultFlagVal.Payload {
//	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->row : ", string(row))
//	//var queryResultTmp bmliot.QueryResult
//	//err := json.Unmarshal(row, &queryResultTmp)
//	//if err != nil {
//	//	utility.PrintLog(bcncommon.SystemLogError, "SenrInfoInq->SenrInfoInq-->err : ", err)
//	//	return queryResult, false, bcncommon.E000100001, err.Error()
//	//}
//	//queryResult = append(queryResult, queryResultTmp)
//}

//var tmpText bytes.Buffer
//for _, row := range resultFlagVal.Payload {
//	utility.PrintLog(bcncommon.SystemLogDebug, "SenrInfoInq->SenrInfoInq-->row : ", string(row))
//	tmpText.WriteString(string(row))
//}

//var data interface{}
//err := json.Unmarshal(resultFlagVal.Payload, &data)
//if err != nil {
//}

package hlfsdkservice

import (
	bmlcommon "bcapi/com/bizmodels/common"
	"path/filepath"

	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
	"github.com/hyperledger/fabric-sdk-go/pkg/client/event"
	"github.com/hyperledger/fabric-sdk-go/pkg/core/config"
	"github.com/hyperledger/fabric-sdk-go/pkg/fabsdk"

	bcncommon "bcapi/com/bizconst/common"
	hlfbmlcommon "bcapi/lib/hyperledgersdk/bizmodels/common"
	"bcapi/lib/utility"
)

var cc *channel.Client             // Hyperledger Chaincode 채널 클라이언트
var reqPeers channel.RequestOption // Hyperledger Chaincode 채널 요청옵션

// 환경설정
var useConfig bmlcommon.SysUseConfig

// 패키지 로드시 초기화
func init() {

	// 개발/운영모드 환경설정 가져오기
	useConfig = utility.GetConfig()

	hlfConfigPath := useConfig.HlfEnvrFilePath

	utility.PrintLog(bcncommon.SystemLogInfo, "nit() > hlfConfigPath", hlfConfigPath)

	sdk, err := fabsdk.New(config.FromFile(filepath.Clean(hlfConfigPath)))
	//defer sdk.Close()

	utility.PrintLog(bcncommon.SystemLogInfo, "hlfsdkservice->init-->sdk", sdk)
	utility.PrintLog(bcncommon.SystemLogInfo, "hlfsdkservice->init-->err : ", err)

	ctx := sdk.Context(fabsdk.WithOrg("Org1"), fabsdk.WithUser("User1"))
	utility.PrintLog(bcncommon.SystemLogInfo, "hlfsdkservice->init-->ctx : ", ctx)

	ccp := sdk.ChannelContext("fabiotchannel", fabsdk.WithUser("User1"))
	utility.PrintLog(bcncommon.SystemLogInfo, "hlfsdkservice->init-->ccp : ", ccp)

	cc, err = channel.New(ccp)
	utility.PrintLog(bcncommon.SystemLogInfo, "hlfsdkservice->init-->cc : ", cc)
	utility.PrintLog(bcncommon.SystemLogInfo, "hlfsdkservice->init-->err : ", err)

	ce, err := event.New(ccp)
	utility.PrintLog(bcncommon.SystemLogInfo, "hlfsdkservice->init-->ce : ", ce)
	utility.PrintLog(bcncommon.SystemLogInfo, "hlfsdkservice->init-->err : ", err)

	reqPeers = channel.WithTargetEndpoints("peer0.org1.fabric.reappay.net")
	utility.PrintLog(bcncommon.SystemLogInfo, "hlfsdkservice->init-->reqPeers : ", reqPeers)
}

// ChainCdExec : 체인코드 정보 저장
// @Summary
// @Description 체인코드 쿼리
// @Param bmlcommon.HLFSendInfo
// @Success true, "", ""
// @Failure false, error code, error message
func ChainCdExec(pHLFSendInfo hlfbmlcommon.HLFSendInfo) (channel.Response, string, string) {

	// 요청 임시 정보 생성
	transientDataMap := make(map[string][]byte)
	transientDataMap["result"] = []byte("Transient data in function invoke")

	// Hyperledger Chaincode 함수 실행
	response, err := cc.Execute(channel.Request{ChaincodeID: pHLFSendInfo.ChannelNm, Fcn: pHLFSendInfo.CallFnctNm, Args: pHLFSendInfo.TrmsInfo, TransientMap: transientDataMap}, reqPeers)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdExec-->response : ", response)
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdExec-->err : ", err)
		return response, "", ""
	}
	return response, "", ""
}

// ChainCdInq : 체인코드 쿼리 실행
// @Summary
// @Description 체인코드 쿼리
// @Param bmlcommon.HLFSendInfo
// @Success []byte, true, "", ""
// @Failure []byte, false, error code, error message
func ChainCdInq(pHLFSendInfo hlfbmlcommon.HLFSendInfo) (channel.Response, bool, string, string) {

	// 연결 PEER 설정
	reqPeers := channel.WithTargetEndpoints("peer0.org1.fabric.reappay.net")
	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->reqPeers : ", reqPeers)

	// 체인코드 쿼리
	returnVal, err := cc.Query(channel.Request{ChaincodeID: pHLFSendInfo.ChannelNm, Fcn: pHLFSendInfo.CallFnctNm, Args: pHLFSendInfo.TrmsInfo}, reqPeers)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdInq-->Query-->returnVal : ", returnVal)
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdInq-->Query-->err : ", err)
		return returnVal, false, "", err.Error()
	}
	utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdInq-->Query-->returnVal : ", returnVal)
	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->Query-->string(returnVal.Payload) : ", string(returnVal.Payload))
	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->Query-->err : ", err)

	return returnVal, true, "", ""
}

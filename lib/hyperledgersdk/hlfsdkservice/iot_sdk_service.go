package hlfsdkservice

import (
	bmlcommon "bcapi/com/bizmodels/common"
	"github.com/hyperledger/fabric-sdk-go/pkg/client/event"
	"path/filepath"

	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
	"github.com/hyperledger/fabric-sdk-go/pkg/core/config"
	"github.com/hyperledger/fabric-sdk-go/pkg/fabsdk"

	bcncommon "bcapi/com/bizconst/common"
	hlfbmlcommon "bcapi/lib/hyperledgersdk/bizmodels/common"
	"bcapi/lib/utility"
)

// 환경설정
var useConfig bmlcommon.SysUseConfig

// HLF SDK List
var ComHlfNdSDKList []hlfbmlcommon.ComHlfNdSDKInfo

// 패키지 로드시 초기화
func init() {

	// 개발/운영모드 환경설정 가져오기
	useConfig = utility.GetConfig()

	// Redis Client 생성
	rClient := utility.RedisInit()
	defer rClient.Close()

	// HLF 노드 정보 생성
	var comHlfNdInfo hlfbmlcommon.ComHlfNdInfo
	var comHlfNdList []hlfbmlcommon.ComHlfNdInfo

	err := rClient.GetKey("HNF", &comHlfNdList)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->comHlfNdList : ", comHlfNdList)
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->err : ", err)
	}

	utility.PrintLog(bcncommon.SystemLogDebug, "comHlfNdList", comHlfNdList)

	if len(comHlfNdList) == 0 {
		comHlfNdInfo.OrgID = "Org1"
		comHlfNdInfo.OrgUsrID = "User1"
		comHlfNdInfo.GoalNdDmn = "peer0.org1.fabric.reappay.net"
		comHlfNdList = append(comHlfNdList, comHlfNdInfo)

		comHlfNdInfo.OrgID = "Org2"
		comHlfNdInfo.OrgUsrID = "User1"
		comHlfNdInfo.GoalNdDmn = "peer0.org2.fabric.reappay.net"
		comHlfNdList = append(comHlfNdList, comHlfNdInfo)

		comHlfNdInfo.OrgID = "Org3"
		comHlfNdInfo.OrgUsrID = "User1"
		comHlfNdInfo.GoalNdDmn = "peer0.org3.fabric.reappay.net"
		comHlfNdList = append(comHlfNdList, comHlfNdInfo)

		err = rClient.SetKey("HNF", &comHlfNdList, 0)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->comHlfNdList : ", comHlfNdList)
			utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->err : ", err)
		}
	}

	// hlf sdk list 생성
	for key, val := range comHlfNdList {
		utility.PrintLog(bcncommon.SystemLogDebug, "key=", key)
		utility.PrintLog(bcncommon.SystemLogDebug, "val=", val)

		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init--> useConfig.HlfEnvrFilePath", useConfig.HlfEnvrFilePath)

		sdk, err := fabsdk.New(config.FromFile(filepath.Clean(useConfig.HlfEnvrFilePath))) // HLF 환경 설정 yaml 파일 경로
		//defer sdk.Close()

		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->sdk", sdk)
		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->err : ", err)

		ctx := sdk.Context(fabsdk.WithOrg(val.OrgID), fabsdk.WithUser(val.OrgUsrID))
		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->ctx : ", ctx)

		ccp := sdk.ChannelContext("fabiotchannel", fabsdk.WithUser(val.OrgUsrID))
		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->ccp : ", ccp)

		cc, err := channel.New(ccp)
		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->cc : ", cc)
		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->err : ", err)

		ce, err := event.New(ccp)
		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->ce : ", ce)
		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->err : ", err)

		reqPeers := channel.WithTargetEndpoints("peer0.org1.fabric.reappay.net")

		var comHlfNdSDKInfo hlfbmlcommon.ComHlfNdSDKInfo
		comHlfNdSDKInfo.HlfSDK = sdk
		comHlfNdSDKInfo.HlfCtx = ctx
		comHlfNdSDKInfo.HlfCcp = ccp
		comHlfNdSDKInfo.HlfCc = cc
		comHlfNdSDKInfo.HlfCe = ce
		comHlfNdSDKInfo.HlfReqOpt = reqPeers

		ComHlfNdSDKList = append(ComHlfNdSDKList, comHlfNdSDKInfo)
	}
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

	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->reqPeers : ", ComHlfNdSDKList[0].HlfReqOpt)

	// Hyperledger Chaincode 함수 실행
	response, err := ComHlfNdSDKList[0].HlfCc.Execute(channel.Request{ChaincodeID: pHLFSendInfo.ChannelNm, Fcn: pHLFSendInfo.CallFnctNm, Args: pHLFSendInfo.TrmsInfo, TransientMap: transientDataMap}, ComHlfNdSDKList[0].HlfReqOpt)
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
	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->reqPeers : ", ComHlfNdSDKList[0].HlfReqOpt)

	// 체인코드 쿼리
	returnVal, err := ComHlfNdSDKList[0].HlfCc.Query(channel.Request{ChaincodeID: pHLFSendInfo.ChannelNm, Fcn: pHLFSendInfo.CallFnctNm, Args: pHLFSendInfo.TrmsInfo}, ComHlfNdSDKList[0].HlfReqOpt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdInq-->Query-->returnVal : ", returnVal)
		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdInq-->Query-->err : ", err)
		return returnVal, false, "", err.Error()
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->Query-->returnVal : ", returnVal)
	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->Query-->string(returnVal.Payload) : ", string(returnVal.Payload))
	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->Query-->err : ", err)

	return returnVal, true, "", ""
}

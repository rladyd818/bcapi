package hlfsdkservice

//
// import (
// 	bmlcommon "bcapi/com/bizmodels/common"
// 	"github.com/hyperledger/fabric-sdk-go/pkg/client/event"
// 	"github.com/hyperledger/fabric-sdk-go/pkg/core/config"
// 	"github.com/hyperledger/fabric-sdk-go/pkg/fabsdk"
// 	"path/filepath"
// 	"strings"
// 	"time"
//
// 	bcncommon "bcapi/com/bizconst/common"
// 	hlfbmlcommon "bcapi/lib/hyperledgersdk/bizmodels/common"
// 	"bcapi/lib/utility"
// 	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
// )
//
// // HLF SDK List
// var comHlfNdSDKList []hlfbmlcommon.ComHlfNdSDKInfo
//
// var comHlfNdLodbalInfo hlfbmlcommon.ComHlfNdLodbalInfo
//
// // 패키지 로드시 초기화
// func init() {
// 	if strings.Compare(bmlcommon.GetConfig().HlfUseYn, "Y") == 0 {
// 		createSDK()
// 		qs := newHlfNodeInfoSync()
// 		go qs.run()
// 	}
// }
//
// // Blockchain SDK 생성
// func createSDK() {
//
// 	// Redis Client 생성
// 	rClient := utility.RedisInit()
// 	defer rClient.Close()
//
// 	// HLF 노드 정보 생성
// 	var comHlfNdInfo hlfbmlcommon.ComHlfNdInfo
// 	var comHlfNdList []hlfbmlcommon.ComHlfNdInfo
//
// 	err := rClient.GetKey("HNF", &comHlfNdList)
// 	if err != nil {
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->comHlfNdList : ", comHlfNdList)
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->err : ", err)
// 	}
//
// 	utility.PrintLog(bcncommon.SystemLogDebug, "comHlfNdList", comHlfNdList)
//
// 	if len(comHlfNdList) == 0 {
//
// 		// comHlfNdInfo.OrgID = "Org1"
// 		// comHlfNdInfo.OrgUsrID = "User1"
// 		// comHlfNdInfo.GoalNdDmn = "peer0.org1.fabric.reappay.net"
// 		// comHlfNdList = append(comHlfNdList, comHlfNdInfo)
// 		//
// 		// comHlfNdInfo.OrgID = "Org2"
// 		// comHlfNdInfo.OrgUsrID = "Admin"
// 		// comHlfNdInfo.GoalNdDmn = "peer0.org2.fabric.reappay.net"
// 		// comHlfNdList = append(comHlfNdList, comHlfNdInfo)
// 		//
// 		// comHlfNdInfo.OrgID = "Org3"
// 		// comHlfNdInfo.OrgUsrID = "Admin"
// 		// comHlfNdInfo.GoalNdDmn = "peer0.org3.fabric.reappay.net"
// 		// comHlfNdList = append(comHlfNdList, comHlfNdInfo)
//
// 		for index, elm := range bmlcommon.GetConfig().HlfChnlNm {
// 			utility.PrintLog(bcncommon.SystemLogDebug, "index", index)
// 			utility.PrintLog(bcncommon.SystemLogDebug, "uelm", elm)
// 			utility.PrintLog(bcncommon.SystemLogDebug, "bmlcommon.GetConfig().HlfMspOrg", bmlcommon.GetConfig().HlfMspOrg[index])
// 			utility.PrintLog(bcncommon.SystemLogDebug, "bmlcommon.GetConfig().HlfMspUsr", bmlcommon.GetConfig().HlfMspUsr[index])
// 			utility.PrintLog(bcncommon.SystemLogDebug, "bmlcommon.GetConfig().HlfCntnPeer", bmlcommon.GetConfig().HlfCntnPeer[index])
//
// 			comHlfNdInfo.OrgID = bmlcommon.GetConfig().HlfMspOrg[index]
// 			comHlfNdInfo.OrgUsrID = bmlcommon.GetConfig().HlfMspUsr[index]
// 			comHlfNdInfo.GoalNdDmn = bmlcommon.GetConfig().HlfCntnPeer[index]
// 			comHlfNdList = append(comHlfNdList, comHlfNdInfo)
// 		}
//
// 		err = rClient.SetKey("HNF", &comHlfNdList, 0)
// 		if err != nil {
// 			utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->comHlfNdList : ", comHlfNdList)
// 			utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->err : ", err)
// 		}
// 	}
//
// 	err = rClient.GetKey("LB", &comHlfNdLodbalInfo)
// 	if err != nil {
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->comHlfNdList : ", comHlfNdList)
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->err : ", err)
// 	}
//
// 	utility.PrintLog(bcncommon.SystemLogDebug, "comHlfNdList", comHlfNdList)
//
// 	// 로드 밸런스 정보 없으면 초기 정보 설정
// 	if comHlfNdLodbalInfo.CurNo == 0 {
//
// 		var ndCntnStatInfo hlfbmlcommon.NdCntnStatInfo
// 		var ndCntnStatList []hlfbmlcommon.NdCntnStatInfo
//
// 		ndCntnStatInfo.LodbalSeq = 0
// 		ndCntnStatInfo.CurCntnCnt = 0
// 		ndCntnStatList = append(ndCntnStatList, ndCntnStatInfo)
//
// 		ndCntnStatInfo.LodbalSeq = 1
// 		ndCntnStatInfo.CurCntnCnt = 0
// 		ndCntnStatList = append(ndCntnStatList, ndCntnStatInfo)
//
// 		ndCntnStatInfo.LodbalSeq = 2
// 		ndCntnStatInfo.CurCntnCnt = 0
// 		ndCntnStatList = append(ndCntnStatList, ndCntnStatInfo)
//
// 		comHlfNdLodbalInfo.LodbalSeq = 0
// 		comHlfNdLodbalInfo.CurNo = 1
// 		comHlfNdLodbalInfo.TotNdCnt = 3
// 		comHlfNdLodbalInfo.NdCntnStat = ndCntnStatList
//
// 		err = rClient.SetKey("LB", &comHlfNdLodbalInfo, 0)
// 		if err != nil {
// 			utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->comHlfNdLodbalInfo : ", comHlfNdLodbalInfo)
// 			utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->err : ", err)
// 		}
// 	}
//
// 	// hlf sdk list 생성
// 	for key, val := range comHlfNdList {
// 		utility.PrintLog(bcncommon.SystemLogDebug, "key=", key)
// 		utility.PrintLog(bcncommon.SystemLogDebug, "val=", val)
//
// 		tmpHlfEnvrFilePath := bmlcommon.GetConfig().HlfEnvrFilePath + "-" + strings.ToLower(val.OrgID) + ".yaml"
//
// 		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init--> bmlcommon.GetConfig().HlfEnvrFilePath", bmlcommon.GetConfig().HlfEnvrFilePath)
// 		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init--> tmpHlfEnvrFilePath", tmpHlfEnvrFilePath)
//
// 		sdk, err := fabsdk.New(config.FromFile(filepath.Clean(tmpHlfEnvrFilePath))) // HLF 환경 설정 yaml 파일 경로
// 		// defer sdk.Close()
//
// 		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->sdk", sdk)
// 		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->err : ", err)
//
// 		ctx := sdk.Context(fabsdk.WithOrg(val.OrgID), fabsdk.WithUser(val.OrgUsrID))
// 		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->ctx : ", ctx)
//
// 		ccp := sdk.ChannelContext("fabiotchannel", fabsdk.WithUser(val.OrgUsrID))
// 		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->ccp : ", ccp)
//
// 		cc, err := channel.New(ccp)
// 		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->cc : ", cc)
// 		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->err : ", err)
//
// 		ce, err := event.New(ccp)
// 		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->ce : ", ce)
// 		utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->err : ", err)
//
// 		reqPeers := channel.WithTargetEndpoints(val.GoalNdDmn)
//
// 		utility.PrintLog(bcncommon.SystemLogDebug, "val.OrgID=", val.OrgID)
// 		utility.PrintLog(bcncommon.SystemLogDebug, "val.OrgUsrID=", val.OrgUsrID)
// 		utility.PrintLog(bcncommon.SystemLogDebug, "val.GoalNdDmn=", val.GoalNdDmn)
//
// 		var comHlfNdSDKInfo hlfbmlcommon.ComHlfNdSDKInfo
// 		comHlfNdSDKInfo.HlfSDK = sdk
// 		comHlfNdSDKInfo.HlfCtx = ctx
// 		comHlfNdSDKInfo.HlfCcp = ccp
// 		comHlfNdSDKInfo.HlfCc = cc
// 		comHlfNdSDKInfo.HlfCe = ce
// 		comHlfNdSDKInfo.HlfReqOpt = reqPeers
//
// 		comHlfNdSDKList = append(comHlfNdSDKList, comHlfNdSDKInfo)
//
// 		// time.Sleep(time.Second * 10)
// 	}
// }
//
// // HlfNodeInfoSync :
// type HlfNodeInfoSync struct {
// 	syncToHlf chan hlfbmlcommon.ComHlfNdInfo
// }
//
// // newHlfNodeInfoSync  :
// func newHlfNodeInfoSync() *HlfNodeInfoSync {
// 	return &HlfNodeInfoSync{
// 		syncToHlf: make(chan hlfbmlcommon.ComHlfNdInfo),
// 	}
// }
//
// // (hlfsyn *HlfNodeInfoSync) Run() :
// func (hlfsyn *HlfNodeInfoSync) run() {
// 	ticker := time.NewTicker(3 * time.Second)
//
// 	// Redis Client 생성
// 	rClient := utility.RedisInit()
// 	defer rClient.Close()
//
// 	for {
// 		select {
// 		case <-ticker.C:
// 			utility.PrintLog(bcncommon.SystemLogDebug, "(hlfsyn *HlfNodeInfoSync) run() : ", "")
//
// 			err := rClient.GetKey("LB", &comHlfNdLodbalInfo)
// 			if err != nil {
// 				utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->comHlfNdList : ", comHlfNdLodbalInfo)
// 				utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->init()-->err : ", err)
// 			}
// 		}
// 	}
// }
//
// // lbGetSet : load balance 정보 조회/다음 설정
// // @Summary
// // @Description load balance 정보 조회/다음 설정
// func lbGetSet() int {
// 	var tmpData hlfbmlcommon.ComHlfNdLodbalInfo
// 	var retNum int
//
// 	// Redis Client 생성
// 	rClient := utility.RedisInit()
// 	defer rClient.Close()
//
// 	err := rClient.GetKey("LB", &tmpData)
// 	if err != nil {
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->lbGetSet()-->tmpData : ", tmpData)
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->lbGetSet()-->err : ", err)
// 	}
//
// 	tmpData.LodbalSeq = tmpData.LodbalSeq + 1
//
// 	if tmpData.LodbalSeq >= tmpData.TotNdCnt {
// 		tmpData.LodbalSeq = 0
// 	}
//
// 	retNum = tmpData.LodbalSeq
//
// 	if tmpData.CurNo > 9999999 {
// 		tmpData.CurNo = 1
// 	} else {
// 		tmpData.CurNo = tmpData.CurNo + 1
// 	}
//
// 	err = rClient.SetKey("LB", &tmpData, 0)
// 	if err != nil {
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->lbGetSet()-->tmpData : ", tmpData)
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->lbGetSet()-->err : ", err)
// 	}
//
// 	return retNum
// }
//
// // ChainCdExec : 체인코드 정보 저장
// // @Summary
// // @Description 체인코드 쿼리
// func ChainCdExec(pHLFSendInfo hlfbmlcommon.HLFSendInfo) (channel.Response, string, string) {
//
// 	lbCurNo := lbGetSet()
// 	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->lbCurNo : ", lbCurNo)
//
// 	// 요청 임시 정보 생성
// 	transientDataMap := make(map[string][]byte)
// 	transientDataMap["result"] = []byte("Transient data in function invoke")
//
// 	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->init-->reqPeers : ", comHlfNdSDKList[lbCurNo].HlfReqOpt)
//
// 	// Hyperledger Chaincode 함수 실행
// 	response, err := comHlfNdSDKList[lbCurNo].HlfCc.Execute(channel.Request{ChaincodeID: pHLFSendInfo.ChannelNm, Fcn: pHLFSendInfo.CallFnctNm, Args: pHLFSendInfo.TrmsInfo, TransientMap: transientDataMap}, comHlfNdSDKList[lbCurNo].HlfReqOpt)
// 	if err != nil {
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdExec-->response : ", response)
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdExec-->err : ", err)
// 		return response, "", ""
// 	}
// 	return response, "", ""
// }
//
// // ChainCdInq : 체인코드 쿼리 실행
// // @Summary
// // @Description 체인코드 쿼리
// func ChainCdInq(pHLFSendInfo hlfbmlcommon.HLFSendInfo) (channel.Response, bool, string, string) {
//
// 	lbCurNo := lbGetSet()
// 	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->lbCurNo : ", lbCurNo)
//
// 	// 연결 PEER 설정
// 	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->reqPeers : ", comHlfNdSDKList[lbCurNo].HlfReqOpt)
//
// 	// 체인코드 쿼리
// 	returnVal, err := comHlfNdSDKList[lbCurNo].HlfCc.Query(channel.Request{ChaincodeID: pHLFSendInfo.ChannelNm, Fcn: pHLFSendInfo.CallFnctNm, Args: pHLFSendInfo.TrmsInfo}, comHlfNdSDKList[lbCurNo].HlfReqOpt)
// 	if err != nil {
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdInq-->Query-->returnVal : ", returnVal)
// 		utility.PrintLog(bcncommon.SystemLogError, "hlfsdkservice->ChainCdInq-->Query-->err : ", err)
// 		return returnVal, false, "", err.Error()
// 	}
// 	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->Query-->returnVal : ", returnVal)
// 	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->Query-->string(returnVal.Payload) : ", string(returnVal.Payload))
// 	utility.PrintLog(bcncommon.SystemLogDebug, "hlfsdkservice->ChainCdInq-->Query-->err : ", err)
//
// 	return returnVal, true, "", ""
// }

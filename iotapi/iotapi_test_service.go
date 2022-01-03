package iotapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"bcapi/lib/utility"
	"net/http"

	"github.com/gin-gonic/gin"
)

func FCMTest(c *gin.Context) {

	var pushTestRequest bmlcommon.PushTestRequest // 요청정보
	// json 요청정보 바인딩
	if err := c.BindJSON(&pushTestRequest); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	resultFlag, errCd, errMsg := utility.PushFirebase(pushTestRequest)
	utility.PrintLog(bcncommon.SystemLogInfo, "PushTest-->resultFlag", resultFlag)
	utility.PrintLog(bcncommon.SystemLogInfo, "PushTest-->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "PushTest-->errMsg", errMsg)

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
		})
		return
	}
}

//
//var cc *channel.Client
//var reqPeers channel.RequestOption
//
//// 패키지 로드시 초기화
//func init() {
//	sdk, err := fabsdk.New(config.FromFile(filepath.Clean("D:/developmentsource/golang/application/go/src/bcapi/hlfconfig.yaml")))
//	//defer sdk.Close()
//
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->sdk", sdk)
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->err", err)
//
//	ctx := sdk.Context(fabsdk.WithOrg("Org1"), fabsdk.WithUser("User1"))
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->ctx", ctx)
//
//	ccp := sdk.ChannelContext("fabiotchannel", fabsdk.WithUser("User1"))
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->ccp", ccp)
//
//	cc, err = channel.New(ccp)
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->cc", cc)
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->err", err)
//
//	ce, err := event.New(ccp)
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->ce", ce)
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->err", err)
//
//	reqPeers = channel.WithTargetEndpoints("peer0.org1.fabric.reappay.net")
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->reqPeers", reqPeers)
//}
//
//const (
//	mspID1        = "Org1MSP"
//	cryptoPathOrg   = "D:/developmentsource/golang/application/go/src/bcapi/lib/hyperledgersdk/msp/peerOrganizations/org1.fabric.reappay.net/msp"
//	cryptoPath1   = "D:/developmentsource/golang/application/go/src/bcapi/lib/hyperledgersdk/msp/peerOrganizations/org1.fabric.reappay.net"
//	certPath1     = cryptoPath1 + "/users/Admin@org1.fabric.reappay.net/msp/signcerts/Admin@org1.fabric.reappay.net-cert.pem"
//	keyPath1      = cryptoPath1 + "/users/Admin@org1.fabric.reappay.net/msp/keystore/priv_sk"
//	connectionFilePath1      = cryptoPath1 + "/connection-org1.yaml"
//	mspPath1     = cryptoPath1 + "/users/Admin@org1.fabric.reappay.net/msp"
//
//	//tlsCertPath1  = cryptoPath1 + "/peers/peer0.org1.fabric.reappay.net/tls/ca.crt"
//
//	//tlsCertPath1  = cryptoPath1 + "/tlsca/tlsca.org1.fabric.reappay.net-cert.pem"
//
//	peerEndpoint1 = "peer0.org1.fabric.reappay.net:7051"
//)
//
////D:\developmentsource\golang\application\go\src\bcapi\lib\hyperledgersdk\msp\peerOrganizations\org1.fabric.reappay.net\peers\peer0.org1.fabric.reappay.net\tls
////D:\developmentsource\golang\application\go\src\bcapi\lib\hyperledgersdk\msp\peerOrganizations\org1.fabric.reappay.net\tlsca
////D:\developmentsource\golang\application\go\src\bcapi\lib\hyperledgersdk\msp\peerOrganizations\org1.fabric.reappay.net\peers\peer0.org1.fabric.reappay.net\msp\tlscacerts
////D:\developmentsource\golang\application\go\src\bcapi\lib\hyperledgersdk\msp\peerOrganizations\org1.fabric.reappay.net\users\Admin@org1.fabric.reappay.net\tls\ca.crt
////D:\developmentsource\golang\application\go\src\bcapi\lib\hyperledgersdk\msp\peerOrganizations\org1.fabric.reappay.net\users\Admin@org1.fabric.reappay.net\msp\tlscacerts
//
//func HlfTest(c *gin.Context) {
//
//	os.Setenv("DISCOVERY_AS_LOCALHOST", "false")
//	wallet, err := gateway.NewFileSystemWallet("wallet")
//	if err != nil {
//		fmt.Printf("Failed to create wallet: %s\n", err)
//		os.Exit(1)
//	}
//
//	if !wallet.Exists("appUser") {
//		err = populateWallet(wallet)
//		if err != nil {
//			fmt.Printf("Failed to populate wallet contents: %s\n", err)
//			os.Exit(1)
//		}
//	}
//
//	//ccpPath := filepath.Join(
//	//	"..",
//	//	"..",
//	//	"test-network",
//	//	"organizations",
//	//	"peerOrganizations",
//	//	"org1.example.com",
//	//	"connection-org1.yaml",
//	//)
//
//	gw, err := gateway.Connect(
//		gateway.WithConfig(config.FromFile(filepath.Clean("D:/developmentsource/golang/application/go/src/bcapi/hlfconfig.yaml"))),
//		gateway.WithIdentity(wallet, "appUser"),
//	)
//	if err != nil {
//		fmt.Printf("Failed to connect to gateway: %s\n", err)
//		os.Exit(1)
//	}
//	defer gw.Close()
//
//	network, err := gw.GetNetwork("fabvotechannel")
//	if err != nil {
//		fmt.Printf("Failed to get network: %s\n", err)
//		os.Exit(1)
//	}
//
//	contract := network.GetContract("fabvote")
//
//	result, err := contract.EvaluateTransaction("listVotes")
//	if err != nil {
//		fmt.Printf("Failed to evaluate transaction: %s\n", err)
//		os.Exit(1)
//	}
//	fmt.Println(string(result))
//	//
//	//result, err = contract.SubmitTransaction("createCar", "CAR10", "VW", "Polo", "Grey", "Mary")
//	//if err != nil {
//	//	fmt.Printf("Failed to submit transaction: %s\n", err)
//	//	os.Exit(1)
//	//}
//	//fmt.Println(string(result))
//	//
//	//result, err = contract.EvaluateTransaction("queryCar", "CAR10")
//	//if err != nil {
//	//	fmt.Printf("Failed to evaluate transaction: %s\n", err)
//	//	os.Exit(1)
//	//}
//	//fmt.Println(string(result))
//	//
//	//_, err = contract.SubmitTransaction("changeCarOwner", "CAR10", "Archie")
//	//if err != nil {
//	//	fmt.Printf("Failed to submit transaction: %s\n", err)
//	//	os.Exit(1)
//	//}
//	//
//	//result, err = contract.EvaluateTransaction("queryCar", "CAR10")
//	//if err != nil {
//	//	fmt.Printf("Failed to evaluate transaction: %s\n", err)
//	//	os.Exit(1)
//	//}
//	//fmt.Println(string(result))
//}
//
//func populateWallet(wallet *gateway.Wallet) error {
//	//credPath := filepath.Join(
//	//	"..",
//	//	"..",
//	//	"test-network",
//	//	"organizations",
//	//	"peerOrganizations",
//	//	"org1.example.com",
//	//	"users",
//	//	"User1@org1.example.com",
//	//	"msp",
//	//)
//
//	//certPath := filepath.Join(credPath, "signcerts", "cert.pem")
//	// read the certificate pem
//	cert, err := ioutil.ReadFile(filepath.Clean(certPath1))
//	if err != nil {
//		return err
//	}
//
//	//keyDir := filepath.Join(credPath, "keystore")
//	// there's a single file in this dir containing the private key
//	//files, err := ioutil.ReadDir(keyDir)
//	//if err != nil {
//	//	return err
//	//}
//	//if len(files) != 1 {
//	//	return errors.New("keystore folder should have contain one file")
//	//}
//	//keyPath := filepath.Join(keyDir, files[0].Name())
//
//	key, err := ioutil.ReadFile(filepath.Clean(keyPath1))
//	if err != nil {
//		return err
//	}
//
//	identity := gateway.NewX509Identity("Org1MSP", string(cert), string(key))
//
//	err = wallet.Put("appUser", identity)
//	if err != nil {
//		return err
//	}
//	return nil
//}
//

//func HlfDiscoveryTest(c *gin.Context) {
//	sdk, err := fabsdk.New(config.FromFile(filepath.Clean("D:/developmentsource/golang/application/go/src/bcapi/hlfconfig.yaml")))
//	defer sdk.Close()
//
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->sdk", sdk)
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->err", err)
//
//	ctx := sdk.Context(fabsdk.WithOrg("Org1"), fabsdk.WithUser("User1"))
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->ctx", ctx)
//
//	ccp := sdk.ChannelContext("fabvotechannel", fabsdk.WithUser("User1"))
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->ccp", ccp)
//
//	cc, err := channel.New(ccp)
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->cc", cc)
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->err", err)
//
//	//args := packArgs([]string{"a", "b", "10"})
//	req := channel.Request{
//		ChaincodeID: "fabvote",
//		Fcn: "listVotes",
//		Args: nil,
//	}
//
//	reqPeers := channel.WithTargetEndpoints("peer0.org1.fabric.reappay.net")
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->reqPeers", reqPeers)
//
//	resp, err := cc.Query(req, reqPeers)
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->resp", string(resp.Payload))
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->err", err)
//
//	var tmpReq bmlhyperledgerproto.IoTDeviceRegRequest
//	//var tmpReq bmlhyperledgerproto.CreateVoteRequest
//
//	// json 요청정보 바인딩
//	if err := c.BindJSON(&tmpReq); err != nil {
//		// 회신
//		c.AbortWithStatus(400)
//		return
//	}
//
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->tmpReq", tmpReq)
//
//	//argTmp, _ := json.Marshal(tmpReq)
//	//
//	//queryArgs = [][]byte{argTmp}
//	//
//	//req2 := channel.Request{
//	//	ChaincodeID: "fabvote",
//	//	Fcn: "listVotes",
//	//	Args: queryArgs,
//	//}
//	//resp2, err := cc.Execute(req2, reqPeers)
//	//utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->resp", string(resp2.Payload))
//	//utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTest-->err", err)
//
//}
//
//func HlfDiscoveryTxTest(c *gin.Context) {
//
//	eventID := utility.MakeID("TST") //"eventInvoke"
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->eventID", eventID)
//
//	//reg, notifier, err := ce.RegisterChaincodeEvent("fabiot", eventID)
//	//if err != nil {
//	//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->reg", reg)
//	//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->notifier", notifier)
//	//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->err", err)
//	//}
//	//defer ce.Unregister(reg)
//	//
//	//utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->reg", reg)
//	//utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->notifier", notifier)
//	//utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->err", err)
//
//	var tmpReq bmlhyperledgerproto.IoTDeviceRegRequest
//	//var hlfSendInfoReq bmlcommon.HLFSendInfo
//
//	// json 요청정보 바인딩
//	if err := c.BindJSON(&tmpReq); err != nil {
//		// 회신
//		c.AbortWithStatus(400)
//		return
//	}
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->tmpReq", tmpReq)
//	argTmp, _ := json.Marshal(tmpReq)
//
//	hlfSendInfo := bmlcommon.HLFSendInfo{
//		ChainCdFnctNm: "invoke",
//		CallFnctNm: "test2",
//		TrmsInfo: argTmp,
//	}
//
//	hlfSendInfoTmp, err := json.Marshal(hlfSendInfo)
//	if err != nil {
//		fmt.Println(err)
//		return
//	}
//
//	//var args []string
//	//args = append(args, "invoke")
//	//args = append(args, "test1")
//	//args = append(args, eventID)
//	//args = append(args, eventID)
//	//args = append(args, "data:"+utility.RandomString(2, 10))
//	//args := packArgs([]string{"invoke", "test1", eventID, eventID, "data:"+utility.RandomString(2, 10)})
//
//	byteParm := packByteArgs([][]byte{[]byte(string(hlfSendInfoTmp))})
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->byteParm : ", byteParm)
//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->byteParm : ", string(byteParm[0]))
//
//	transientDataMap := make(map[string][]byte)
//	transientDataMap["result"] = []byte("Transient data in hello invoke")
//
//	response, err := cc.Execute(channel.Request{ChaincodeID: "fabiot", Fcn: "invoke", Args: byteParm, TransientMap: transientDataMap}, reqPeers)
//	if err != nil {
//		utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->response", response)
//		utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->err", err)
//	}
//
//	//// Wait for the result of the submission
//	//select {
//	//case ccEvent := <-notifier:
//	//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->Received CC event : ", ccEvent)
//	//case <-time.After(time.Second * 20):
//	//	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->time.After(time.Second * 20) did NOT receive CC event for eventId : ", eventID)
//	//}
//	//
//	//utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->string(response.TransactionID) : ", string(response.TransactionID))
//	///////////////////////////////////////////////////////////////////////////////////////////////////////////
//}
//
//func packArgs(paras []string) [][]byte{
//	var args [][]byte
//	for _,k := range paras {
//		args = append(args,[]byte(k))
//	}
//	return args
//}
//
//func packByteArgs(paras [][]byte) [][]byte{
//	var args [][]byte
//	for _,k := range paras {
//		args = append(args,k)
//	}
//	return args
//}

//hlfSendInfo := new(HLFSendInfo)
//err := json.Unmarshal([]byte(strings.Join(args,"")), &hlfSendInfo)
//if err != nil {
//return shim.Error("json.Unmarshal Error")
//}

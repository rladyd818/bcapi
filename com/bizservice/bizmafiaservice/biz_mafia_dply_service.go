package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiadply "bcapi/com/bizmodels/mafia/dply"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	"bcapi/lib/ethereumsdk/ethsdkutility"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/polygonsdk/polygonsdkservice"
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"os"
	"strings"

	ethcommon "github.com/ethereum/go-ethereum/common"

	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/utility"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gochain/web3"
	"gorm.io/gorm"
)

func init() {
}

func DplyTestReqInfo(db *gorm.DB, pDplyTestReq *bmlmafiadply.DplyTestReq, pMmbInfo bmlmafiamem.MmbInfo, klaytnClient web3.Client, ethClient *ethclient.Client, polygonClient web3.Client) (bool, string, string) {

	var coinTknCd string
	switch pDplyTestReq.BlkchnDvCd {
	case bcnmafiacommon.ChainKlaytn:
		coinTknCd = bcnmafiacommon.CoinTknKlay
	case bcnmafiacommon.ChainEthereum:
		coinTknCd = bcnmafiacommon.CoinTknEth
	case bcnmafiacommon.ChainPolygon:
		coinTknCd = bcnmafiacommon.CoinTknMatic
	}

	// 출금자 정보 조회
	var wdrwWltInfo dbmlmafiawlt.MmbWlt
	dbWltInfo := db.Select(`
		mw.wlt_addr,
		mw.blkchn_dv_cd,
		mw.wlt_nm,
		mw.wlt_st_cd,
		mw.prvkey_file_path,
		mw.wlt_psw,
		mw.hold_coin_qnt,
		mw.biz_wlt_reg_id,
		mw.wlt_reg_seq
	`)
	dbWltInfo = dbWltInfo.Table("mmb_wlt mw")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mi.mmb_no = ? AND mw.coin_tkn_cd = ?", pDplyTestReq.MmbNo, bcnmafiacommon.CoinTknKlay)
	dbWltInfo = dbWltInfo.Take(&wdrwWltInfo)
	if err := dbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "DplyTestReqInfo-->dbWltInfo.Take", "member_number", pDplyTestReq.MmbNo, "coin_token_code", coinTknCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	if strings.Compare(wdrwWltInfo.WltStCd, bcnmafiacommon.WltStatusNotUse) == 0 || strings.Compare(wdrwWltInfo.WltStCd, bcnmafiacommon.WltStatusBlocked) == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "DplyTestReqInfo-->wlt_st_cd check", wdrwWltInfo.WltStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900005)
		return false, bcnmafiacommon.E000900005, bcnmafiacommon.E000900005Msg
	}

	wdrwWltInfo.WltAddr = "0x" + wdrwWltInfo.WltAddr

	// srvrTime, errMsg := utility.GetSrvrTime(db)
	// if strings.Compare(errMsg, "") != 0 {
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "DplyTestReqInfo-->GetSrvrTime")
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900010, errMsg)
	// 	return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg
	// }

	// 업무지갑 가져옴
	var bizWlt dbmlmafiacommon.BizWlt
	ok, errCd, errMsg, keyPath, password := getBizWltInfo(db, pMmbInfo, wdrwWltInfo, &bizWlt)
	if !ok {
		return ok, errCd, errMsg
	}

	bizWltAddr := "0x" + bizWlt.WltAddr

	execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
		Account:  bizWltAddr,
		RegID:    pMmbInfo.MmbRegId,
		Path:     keyPath,
		Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
		Password: password,
	}

	return DplyContract(pMmbInfo, pDplyTestReq.BlkchnDvCd, coinTknCd, execTxInfo, klaytnClient, ethClient, polygonClient, pDplyTestReq.Name, pDplyTestReq.Symbol)

	// return true, "", ""
}

func DplyContract(pMmbInfo bmlmafiamem.MmbInfo, blkchnDvCd string, coinTknCd string, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, klaytnClient web3.Client, ethClient *ethclient.Client, polygonClient web3.Client, name string, symbol string) (bool, string, string) {

	abiByte, err := os.ReadFile("/Users/reappay/go/src/bcapi/lib/smctrt/test721.abi")
	if err != nil {
		// error
		return false, err.Error(), ""
	}

	contractBin, err := os.ReadFile("/Users/reappay/go/src/bcapi/lib/smctrt/test721.bin")
	if err != nil {
		// error
		return false, err.Error(), ""
	}

	switch blkchnDvCd {
	case bcnmafiacommon.ChainKlaytn:
		// running to klaytn codes
		tx, errMsg := klaytnsdkservice.DeployContract(execTxInfo, string(abiByte), contractBin, klaytnClient, name, symbol)
		if strings.Compare(errMsg, "") != 0 {
			return false, errMsg, ""
		}

		fmt.Println(tx.Hash.String())

	case bcnmafiacommon.ChainEthereum:
		// running to ethereum codes
		keystoreKey, err := ethsdkutility.GetKey(execTxInfo.Path, execTxInfo.Bucket, execTxInfo.Password)
		if err != nil {
			// error
			return false, err.Error(), ""
		}

		privateKey, err := ethsdkutility.GetPrivateKeyEth(keystoreKey)
		if err != nil {
			// error
			return false, err.Error(), ""
		}

		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			// error
			return false, "publicKey assertion error", ""
		}

		fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
		nonce, err := ethClient.PendingNonceAt(context.TODO(), fromAddress)
		if err != nil {
			// error
			return false, err.Error(), ""
		}

		gasPrice, err := ethClient.SuggestGasPrice(context.TODO())
		if err != nil {
			// error
			return false, err.Error(), ""
		}

		chainID, err := ethClient.ChainID(context.TODO())
		if err != nil {
			// error
			return false, err.Error(), ""
		}

		auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
		if err != nil {
			// error
			return false, err.Error(), ""
		}

		auth.Nonce = big.NewInt(int64(nonce))
		auth.Value = big.NewInt(0)
		auth.GasLimit = uint64(8000000)
		auth.GasPrice = gasPrice

		parsed, err := abi.JSON(strings.NewReader(string(abiByte)))
		if err != nil {
			// error
			return false, err.Error(), ""
		}

		address, tx, instance, err := bind.DeployContract(auth, parsed, ethcommon.FromHex("0x"+string(contractBin)), ethClient, name, symbol)
		if err != nil {
			// error
			return false, err.Error(), ""
		}

		fmt.Println(address.Hex())
		fmt.Println(tx.Hash().Hex())

		_ = instance

	case bcnmafiacommon.ChainPolygon:
		// running to ploygon codes

		tx, errMsg := polygonsdkservice.DeployContract(execTxInfo, string(abiByte), contractBin, klaytnClient, name, symbol)
		if strings.Compare(errMsg, "") != 0 {
			return false, errMsg, ""
		}

		fmt.Println(tx.Hash.String())
	}

	return true, "", ""
}

// // KlayWdrw : 지갑 출금 요청 - Klay(코인)
// // @Summary : 회원 지갑의 Klay(코인) 출금처리를 한다
// // @Description :
// func KlayWdrw(db *gorm.DB, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiawlt.WltWdrwReqReply) {
// 	var ret bmlmafiawlt.WltWdrwReqReply

// 	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pWltWdrwReq.Pin_No)

// 	// 입금지갑 주소가 0x로 시작하는지 확인
// 	if !strings.HasPrefix(pWltWdrwReq.RcvWltAddr, "0x") {
// 		pWltWdrwReq.RcvWltAddr = "0x" + pWltWdrwReq.RcvWltAddr
// 	}

// 	// 본인이 본인 지갑으로 전송하는지 확인
// 	isDiff, errCd, errMsg := checkDestWlt(db, pMmbInfo.MmbRegId, pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
// 	if !isDiff {
// 		return isDiff, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 	}

// 	// 핀번호 확인
// 	checkOk, errCd, errMsg := checkPinNo(db, pMmbInfo, hashPinNo)
// 	if !checkOk {
// 		return checkOk, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 	}

// 	// 입금대상자 정보 조회
// 	var targetInfo dbmlmafiawlt.MmbWlt
// 	dbRcvWltInfo := db.Select(`
// 		mw.mmb_reg_id,
// 		mw.wlt_addr,
// 		mw.blkchn_dv_cd,
// 		mw.coin_tkn_cd,
// 		mw.wlt_nm,
// 		mw.wlt_st_cd,
// 		mw.prvkey_file_path,
// 		mw.wlt_psw,
// 		mw.hold_coin_qnt,
// 		mw.biz_wlt_reg_id,
// 		mw.wlt_reg_seq
// 	`)
// 	dbRcvWltInfo = dbRcvWltInfo.Table("mmb_wlt mw")
// 	dbRcvWltInfo = dbRcvWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
// 	dbRcvWltInfo = dbRcvWltInfo.Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
// 	dbRcvWltInfo = dbRcvWltInfo.Find(&targetInfo)
// 	if err := dbRcvWltInfo.Error; err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->dbRcvWltInfo.Find", "rcv_wlt_addr", pWltWdrwReq.RcvWltAddr[2:], "coin_token_code", pWltWdrwReq.CoinTknCd)
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
// 	}

// 	// 출금자 정보 조회
// 	var wdrwWltInfo dbmlmafiawlt.MmbWlt
// 	dbWltInfo := db.Select(`
// 		mw.wlt_addr,
// 		mw.blkchn_dv_cd,
// 		mw.wlt_nm,
// 		mw.wlt_st_cd,
// 		mw.prvkey_file_path,
// 		mw.wlt_psw,
// 		mw.hold_coin_qnt,
// 		mw.biz_wlt_reg_id,
// 		mw.wlt_reg_seq
// 	`)
// 	dbWltInfo = dbWltInfo.Table("mmb_wlt mw")
// 	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
// 	dbWltInfo = dbWltInfo.Where("mi.mmb_no = ? AND mw.coin_tkn_cd = ?", pWltWdrwReq.MmbNo, pWltWdrwReq.CoinTknCd)
// 	dbWltInfo = dbWltInfo.Take(&wdrwWltInfo)
// 	if err := dbWltInfo.Error; err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->dbWltInfo.Take", "member_number", pWltWdrwReq.MmbNo, "coin_token_code", pWltWdrwReq.CoinTknCd)
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
// 	}

// 	if strings.Compare(wdrwWltInfo.WltStCd, bcnmafiacommon.WltStatusNotUse) == 0 || strings.Compare(wdrwWltInfo.WltStCd, bcnmafiacommon.WltStatusBlocked) == 0 {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->wlt_st_cd check", wdrwWltInfo.WltStCd)
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900005)
// 		return false, bcnmafiacommon.E000900005, bcnmafiacommon.E000900005Msg, bmlmafiawlt.WltWdrwReqReply{}
// 	}

// 	wdrwWltInfo.WltAddr = "0x" + wdrwWltInfo.WltAddr

// 	srvrTime, errMsg := utility.GetSrvrTime(db)
// 	if strings.Compare(errMsg, "") != 0 {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->GetSrvrTime")
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900010, errMsg)
// 		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
// 	}

// 	// 전송하고자 하는 밸런스
// 	rcvCoinQnt, err := decimal.NewFromString(pWltWdrwReq.RcvCoinQnt)
// 	if err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->NewFromString", "receive_coin_quantity", pWltWdrwReq.RcvCoinQnt)
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 	}

// 	// otp체크
// 	isOtpOk, errCd, errMsg := checkOtp(pMmbInfo, pWltWdrwReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
// 	if !isOtpOk {
// 		return isOtpOk, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 	}

// 	// 출금자 회원 지갑 이력 생성
// 	mmbWltHist := dbmlmafiawlt.MmbWltHist{
// 		LogCredt:       srvrTime,
// 		MmbRegId:       pMmbInfo.MmbRegId,
// 		WltRegSeq:      wdrwWltInfo.WltRegSeq,
// 		BlkchnDvCd:     wdrwWltInfo.BlkchnDvCd,
// 		CoinTknCd:      pWltWdrwReq.CoinTknCd,
// 		WltNm:          wdrwWltInfo.WltNm,
// 		WltStCd:        wdrwWltInfo.WltStCd,
// 		PrvkeyFilePath: wdrwWltInfo.PrvkeyFilePath,
// 		WltAddr:        wdrwWltInfo.WltAddr[2:],
// 		WltPsw:         wdrwWltInfo.WltPsw,
// 		HoldCoinQnt:    wdrwWltInfo.HoldCoinQnt,
// 		BizWltRegId:    wdrwWltInfo.BizWltRegId,
// 		WltHistDvCd:    bcnmafiawlt.WltHistDvCdCoinTknSend,
// 		Regdt:          srvrTime,
// 		Regr:           "",
// 	}

// 	if err := db.Create(&mmbWltHist).Error; err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->db.Create")
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 	}

// 	var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo
// 	if strings.Compare(targetInfo.MmbRegId, "") != 0 {

// 		// 수령주소가 회원이 가진 다른 메인넷의 지갑 주소인지 확인
// 		targetWltOk, errCd, errMsg := checkRcvWlt(db, pMmbInfo, pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
// 		if !targetWltOk {
// 			return targetWltOk, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 		}

// 		// 회원이 전송할 코인토큰수량 이상을 보유하고 있는지 확인
// 		totalCoinAmount := wdrwWltInfo.HoldCoinQnt.Sub(rcvCoinQnt).Sub(decimal.NewFromInt(0))
// 		if totalCoinAmount.Cmp(decimal.Zero) < 0 {
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->coin balance cmp")
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+wdrwWltInfo.HoldCoinQnt.String()+", fee: 0")
// 			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, bmlmafiawlt.WltWdrwReqReply{}
// 		}

// 		// 입금자 회원 지갑 이력 생성
// 		mmbWltHist := dbmlmafiawlt.MmbWltHist{
// 			LogCredt:       srvrTime,
// 			MmbRegId:       targetInfo.MmbRegId,
// 			WltRegSeq:      targetInfo.WltRegSeq,
// 			BlkchnDvCd:     targetInfo.BlkchnDvCd,
// 			CoinTknCd:      targetInfo.CoinTknCd,
// 			WltNm:          targetInfo.WltNm,
// 			WltStCd:        targetInfo.WltStCd,
// 			PrvkeyFilePath: targetInfo.PrvkeyFilePath,
// 			WltAddr:        targetInfo.WltAddr,
// 			WltPsw:         targetInfo.WltPsw,
// 			HoldCoinQnt:    targetInfo.HoldCoinQnt,
// 			BizWltRegId:    targetInfo.BizWltRegId,
// 			WltHistDvCd:    bcnmafiawlt.WltHistDvCdCoinTknSend,
// 			Regdt:          srvrTime,
// 			Regr:           "",
// 		}

// 		if err := db.Create(&mmbWltHist).Error; err != nil {
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->db.Create")
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 		}

// 		// 내부 회원간 전송
// 		ok, errCd, errMsg := transferCoinToMember(db, srvrTime, pMmbInfo, pWltWdrwReq, &wltTrscInfo, wdrwWltInfo, pMmbInfo, targetInfo, rcvCoinQnt)
// 		if !ok {
// 			return ok, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 		}

// 	} else {
// 		// 외부로 전송일 때

// 		// 외부 출금 지갑 주소 테이블 조회
// 		var extnWltInfo dbmlmafiawlt.ExtnWdrwWltAddr
// 		dbExtnWltInfo := db.Table("extn_wdrw_wlt_addr")
// 		dbExtnWltInfo = dbExtnWltInfo.Where("mmb_reg_id = ? AND wdrw_wlt_addr = ? AND wlt_reg_seq = ?", pMmbInfo.MmbRegId, pWltWdrwReq.RcvWltAddr[2:], wdrwWltInfo.WltRegSeq)
// 		dbExtnWltInfo = dbExtnWltInfo.Limit(1).Find(&extnWltInfo)
// 		if err := dbExtnWltInfo.Error; err != nil {
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->dbExtnWltInfo.Find", "wdrw_wlt_addr: ", pWltWdrwReq.RcvWltAddr)
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 		}

// 		// 입금자 지갑으로의 전송이 처음일 때
// 		if dbExtnWltInfo.RowsAffected == 0 {
// 			extnWlt := dbmlmafiawlt.ExtnWdrwWltAddr{
// 				MmbRegId:         pMmbInfo.MmbRegId,
// 				WltRegSeq:        wdrwWltInfo.WltRegSeq,
// 				WdrwWltAddr:      pWltWdrwReq.RcvWltAddr[2:],
// 				ExtnWdrwProcStCd: bcnmafiawlt.ExtnWdrwProcStCdSafeWdrw,
// 				ExtnWdrwTcnt:     0,
// 				Regdt:            srvrTime,
// 				Regr:             "",
// 			}

// 			if err := db.Create(&extnWlt).Error; err != nil {
// 				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->db.Create")
// 				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 			}

// 			extnWltInfo = extnWlt
// 		}

// 		// 외부 출금 지갑 확인
// 		isValid, errCd, errMsg := checkWdrwPolicy(db, pMmbInfo, &extnWltInfo, wdrwWltInfo.BlkchnDvCd, pWltWdrwReq.CoinTknCd, rcvCoinQnt)
// 		if !isValid {
// 			return isValid, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 		}

// 		// 수수료 확인
// 		var fixedFee decimal.Decimal
// 		dbFixedFeeInfo := db.Select("refn_value_1").Table("com_cd_info").Where("com_cd = ?", pWltWdrwReq.CoinTknCd).Take(&fixedFee)
// 		if err := dbFixedFeeInfo.Error; err != nil {
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->dbFixedFeeInfo.Take")
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900012, err.Error())
// 			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, bmlmafiawlt.WltWdrwReqReply{}
// 		}

// 		// 임시로 수수료 1klay이상 미보유시 거절
// 		totalCoinAmount := wdrwWltInfo.HoldCoinQnt.Sub(rcvCoinQnt).Sub(fixedFee)
// 		if totalCoinAmount.Cmp(decimal.Zero) < 0 {
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->coin balance cmp")
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+wdrwWltInfo.HoldCoinQnt.String()+", fee: "+fixedFee.String())
// 			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, bmlmafiawlt.WltWdrwReqReply{}
// 		}

// 		// 실제 수수료 예측
// 		trsnTrmsCommInq := bmlmafiacommon.TrsnTrmsCommInq{
// 			BlkchnDvCd: wdrwWltInfo.BlkchnDvCd,
// 			CoinTknCd:  pWltWdrwReq.CoinTknCd,
// 			RcvWltAddr: pWltWdrwReq.RcvWltAddr[2:],
// 		}
// 		ok, errCd, errMsg, trmsCommRet := TrsnTrmsCommInqReq(db, &trsnTrmsCommInq, pMmbInfo, client, nil)
// 		if !ok {
// 			return ok, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 		}

// 		// 트랜잭션 수수료
// 		transferFee, err := decimal.NewFromString(trmsCommRet.TrmsComm)
// 		if err != nil {
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
// 			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 		}

// 		// 회원의 외부 출금 처리 상태 코드 확인
// 		switch extnWltInfo.ExtnWdrwProcStCd {
// 		case bcnmafiawlt.ExtnWdrwProcStCdSafeWdrw:
// 			// 안전출금 - 관리자 승인시 출금
// 			ok, errCd, errMsg := safeTransferCoinToOutsider(db, srvrTime, pMmbInfo, pWltWdrwReq, &wltTrscInfo, wdrwWltInfo, pMmbInfo, targetInfo, rcvCoinQnt, fixedFee, transferFee)
// 			if !ok {
// 				return ok, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 			}

// 		case bcnmafiawlt.ExtnWdrwProcStCdDirectWdrw:

// 			// 업무지갑 가져옴
// 			var bizWlt dbmlmafiacommon.BizWlt
// 			ok, errCd, errMsg, keyPath, password := getBizWltInfo(db, pMmbInfo, wdrwWltInfo, &bizWlt)
// 			if !ok {
// 				return ok, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 			}

// 			bizWltAddr := "0x" + bizWlt.WltAddr

// 			sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{
// 				Account:  bizWltAddr,
// 				To:       pWltWdrwReq.RcvWltAddr,
// 				RegID:    pMmbInfo.MmbRegId,
// 				Path:     keyPath,
// 				Value:    pWltWdrwReq.RcvCoinQnt,
// 				Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
// 				Password: password,
// 			}

// 			// 코인전송
// 			transKlayOk, errCd, errMsg, tx, coin := transferKlay(pMmbInfo, rcvCoinQnt, transferFee, bizWlt.HoldCoinQnt, sendCoinInfo, client)
// 			if !transKlayOk {
// 				return false, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 			}

// 			// 트랜잭션 상태 확인
// 			var (
// 				txStatus = bcnmafiacommon.TxStatusP
// 				receipt  *klaytnsdkbmlcommon.ReceiptNew
// 				hashStr  string
// 			)

// 			for i := 0; i < 3; i++ {
// 				time.Sleep(1 * time.Second)

// 				_, receipt, hashStr = blockchainsdkservice.CheckTxStatus(tx, client, &txStatus)

// 				// 성공 혹은 실패일 때는 루프 탈출
// 				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
// 					break
// 				}
// 			}

// 			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
// 				TrscRegId:     utility.MakeBizID("T", 5),
// 				BlkchnDvCd:    wdrwWltInfo.BlkchnDvCd,
// 				CoinTknCd:     pWltWdrwReq.CoinTknCd,
// 				WltTrscDvCd:   bcnmafiawlt.WltTrscDvCdTransfer,
// 				TrmsDvCd:      bcnmafiacommon.SendTypeCoin,
// 				TrmsStCd:      txStatus,
// 				WdrwMmbRegId:  pMmbInfo.MmbRegId,
// 				WdrwWltAddr:   wdrwWltInfo.WltAddr[2:],
// 				RcvMmbRegId:   targetInfo.MmbRegId,
// 				RcvWltAddr:    pWltWdrwReq.RcvWltAddr[2:],
// 				SmctrtAddr:    "",
// 				TrmsCoin:      coin,
// 				TrmsCoinComm:  transferFee,
// 				TrsnId:        hashStr[2:],
// 				MmbRegId:      pMmbInfo.MmbRegId,
// 				WltTrscNo:     utility.MakeBizNumber("W", 19),
// 				WltRegSeq:     wdrwWltInfo.WltRegSeq,
// 				InoutDvCd:     bcnmafiawlt.InoutDvCdIn,
// 				TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
// 				Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
// 				PlfrmTrmsComm: fixedFee,
// 			}

// 			// 전송자의 지갑에 업데이트할 코인혹은 토큰 보유수량
// 			updateSenderCoin := wdrwWltInfo.HoldCoinQnt.Sub(rcvCoinQnt)

// 			switch txStatus {
// 			case bcnmafiacommon.TxStatusP:
// 				// 전송중일 때, 고정 수수료만큼 임시 차감
// 				updateSenderCoin = updateSenderCoin.Sub(fixedFee)

// 				passToBatch(pMmbInfo, hashStr, wdrwWltInfo.WltRegSeq, "coinTransfer", "K")

// 			case bcnmafiacommon.TxStatusS:
// 				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
// 				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
// 				trmsCoinComm, err := decimal.NewFromString(realTxFee)
// 				if err != nil {
// 					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
// 					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 				}

// 				wltTrscInfo.TrmsCoinComm = trmsCoinComm

// 				// 회원 지갑에서 실제 수수료 + 전송 수량만큼 차감
// 				updateSenderCoin = updateSenderCoin.Sub(fixedFee)

// 				// 회원 지갑의 외부 출금 정책 업데이트
// 				ok, errCd, errMsg := updateWltExtn(db, pMmbInfo, srvrTime, wdrwWltInfo.BlkchnDvCd, pWltWdrwReq.CoinTknCd, pWltWdrwReq.RcvWltAddr[2:], wdrwWltInfo.WltRegSeq)
// 				if !ok {
// 					return ok, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
// 				}

// 			case bcnmafiacommon.TxStatusF:
// 				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
// 				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
// 				trmsCoinComm, err := decimal.NewFromString(realTxFee)
// 				if err != nil {
// 					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
// 					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 				}

// 				wltTrscInfo.TrmsCoinComm = trmsCoinComm

// 				// 회원 지갑에서 실제 수수료 + 전송 수량만큼 차감
// 				updateSenderCoin = wdrwWltInfo.HoldCoinQnt
// 			}

// 			// 혹시라도 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
// 			if updateSenderCoin.Cmp(decimal.Zero) == -1 {
// 				updateSenderCoin = decimal.Zero
// 			}

// 			// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
// 			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
// 				"hold_coin_qnt": updateSenderCoin,
// 				"moddt":         srvrTime,
// 			})

// 			if err := dbWltInfoUpdateTransfer.Error; err != nil {
// 				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
// 				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 			}

// 			// 체인상 코인 가져와서 업무 지갑에 보유코인수량 변경 반영
// 			balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
// 			if err != nil {
// 				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->GetBalance", "bizWltAddr: ", bizWltAddr)
// 				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 			}

// 			holdBalance := decimal.NewFromBigInt(balance, -18)
// 			dbWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, wdrwWltInfo.BlkchnDvCd).UpdateColumns(map[string]interface{}{
// 				"hold_coin_qnt": holdBalance,
// 				"moddt":         srvrTime,
// 			})
// 			if err := dbWltInfoUpdateReceiver.Error; err != nil {
// 				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->dbWltInfoUpdateReceiver UpdateColumns", "hold_coin_qnt: ", holdBalance)
// 				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
// 				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
// 			}
// 		}
// 	}

// 	// 회원 지갑 거래 정보 생성
// 	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->Create", "wltTrscInfo: ", wltTrscInfo)
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
// 		return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.WltWdrwReqReply{}
// 	}

// 	dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
// 	cdInfoRow := dbCdInfo.Take(&ret.TrmsStNm)
// 	if err := cdInfoRow.Error; err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayWdrw-->cdInfoRow")
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
// 		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
// 	}
// 	ret.TrmsStCd = wltTrscInfo.TrmsStCd

// 	return true, "", "", ret
// }

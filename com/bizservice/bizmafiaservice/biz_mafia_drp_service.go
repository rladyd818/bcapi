package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiawlt "bcapi/com/bizconst/mafia/wlt"
	bmlmafiadrp "bcapi/com/bizmodels/mafia/drp"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/utility"
	"context"
	"strconv"
	"time"

	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func init() {
}

// function name :
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func drpfunctionname(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// function name : MafNftCrdSaleInfoInqReqInfo
// @Summary : Drops에서 판매하는 마피아 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, mMafNftCrdSaleInfoInq *bmlmafiawlt.MafNftCrdSaleInfoInq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.MafNftCrdSaleInfoInqReply
func MafNftCrdSaleInfoInqReqInfo(db *gorm.DB, mMafNftCrdSaleInfoInq *bmlmafiadrp.MafNftCrdSaleInfoInq, client web3.Client) (bool, string, string, bmlmafiadrp.MafNftCrdSaleInfoInqReply) {
	var ret bmlmafiadrp.MafNftCrdSaleInfoInqReply

	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'")
	dbWltInfo := db.Select("mmb_wlt.mmb_reg_id, wlt_addr, coin_tkn_cd, (?)", smctrtSubQuery)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ?", mMafNftCrdSaleInfoInq.MmbNo)
	rows, err := dbWltInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Rows", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
		return false, "", bcnmafiacommon.E001100003Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
	}
	defer rows.Close()

	for rows.Next() {
		var wltAddr, smctrtAddr, regId, coinTknCd string
		err := rows.Scan(&regId, &wltAddr, &coinTknCd, &smctrtAddr)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Scan", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
			return false, "", bcnmafiacommon.E001100003Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
		}

		wltAddr = "0x" + wltAddr

		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: wltAddr,
			To:      smctrtAddr,
		}

		// var coinTknBalance *big.Float
		var coinTknBalance string

		switch coinTknCd {
		case "BC00200002":
			balance, err := client.GetBalance(context.Background(), wltAddr, nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->GetBalance", err.Error())
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100004, err.Error())
				return false, "", bcnmafiacommon.E001100004Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
			}

			balanceStr := balance.String()
			base := balanceStr[:len(balanceStr)-18]
			back := balanceStr[len(base):]

			coinTknBalance = base + "." + back
			// combined, ok := new(big.Float).SetString(base + "." + back)
			// if !ok {
			// 	utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->SetString", "balance 변환 실패")
			// 	return false, "", "", bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
			// }

			// coinTknBalance = combined

			// balance2 := new(big.Float)
			// balance2.SetString(balance.String())
			// balance2.Mul(balance2, big.NewFloat(0.000000000000000001))

			// coinTknBalance = balance2

		case "BC00200003":
			// Mafi
			holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "ERC20", client)
			if errMsg != "" {
				utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->BalanceOf", errMsg)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100004, errMsg)
				return false, "", bcnmafiacommon.E001100004Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
			}

			// balance := new(big.Float)
			// balance.SetInt64(holdTkn)

			coinTknBalance = strconv.FormatInt(holdTkn, 10)
		}

		// 추후 정책이 나오면 nft_crd테이블에 해당 컬럼들의 값을 가져와서 쓸 것인지 아니면 다른테이블(가격테이블)을 참고해서 가져와서 보여줄 것인지 보고 구현을 마무리해야함
		// dbNftCrdInfo := db.Select("sale_coin_qnt, sale_comm_coin_qnt")
		// dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
		// dbNftCrdInfo = dbNftCrdInfo.Where("")

		ret.TrscInfoList = append(ret.TrscInfoList, bmlmafiadrp.TrscInfoList{
			CoinTknCd:       coinTknCd,
			HoldCoinTknQnt:  coinTknBalance,
			TrscCoinQnt:     1, // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
			TrscCommCoinQnt: 1, // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
		})
	}

	return true, "", "", ret
}

// function name : MafNftCrdSaleInfoInqReqJob
// @Summary : Drops에서 판매하는 카드에 대한 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiadrp.KlytMafNftCrdPchReq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.MafNftCrdSaleInfoInqReply
func MafNftCrdSaleInfoInqReqJob(db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiadrp.KlytMafNftCrdPchReq, client web3.Client) (bool, string, string, bmlmafiadrp.KlytMafNftCrdPchReqReply) {
	var ret bmlmafiadrp.KlytMafNftCrdPchReqReply

	var regId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", mKlytMafNftCrdPchReq.MmbNo).Scan(&regId)
	if dbMmbInfo.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan", dbMmbInfo.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbMmbInfo.Error.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	pinNo := strconv.FormatInt(mKlytMafNftCrdPchReq.Pin_No, 10)
	hashPinNo := utility.MakeHashForSignup(regId, pinNo)

	var wltAddr, smctrtAddr, blkchnDvCd string
	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'")
	dbMmbWltInfo := db.Select("wlt_addr, blkchn_dv_cd, (?)", smctrtSubQuery)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ? AND pin_no = ?", mKlytMafNftCrdPchReq.CoinTknCd, hashPinNo)
	row := dbMmbWltInfo.Row()

	// 여기서 에러 발생시 핀번호가 틀렸을 가능성이 매우 높음
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Row", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100002, err.Error())
		return false, "", bcnmafiacommon.E001100002Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	err := row.Scan(&wltAddr, &blkchnDvCd, &smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}
	wltAddr = "0x" + wltAddr

	// 아직 마스터계정이 없어서 임시로 사용
	masterAccount := bcnmafiawlt.MasterAccounts[0]

	var nftCrdRegId string
	var nftTknId int64
	// NFT카드상태코드가 판매인 것을 찾음
	dbNftCrdInfo := db.Select("nft_crd.nft_crd_reg_id, nft_crd_no, nft_crd_nm, nft_crd_destn, img_phyc_path, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN nft_crd_img ON nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd = 'NF00300003' AND nft_crd_dv_cd = 'NF00100001'")
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(1)
	crdInfoRow := dbNftCrdInfo.Row()
	if err := crdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Rows", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	crdInfoRowErr := crdInfoRow.Scan(&nftCrdRegId, &ret.MafNftCrdNo, &ret.MafNftCrdNm, &ret.MafNftCrdDestn, &ret.MafNftCrdImgUrl, &ret.MafNftCrdDvCd, &ret.MafNftCrdGrdCd, &ret.MafNftCrdAfltCd, &nftTknId)
	if crdInfoRowErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan", crdInfoRowErr.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, crdInfoRowErr.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	// 코인 혹은 토큰을 마스터 계정으로 송금
	// 코인인지 토큰인지에 따라서 작업 분기
	var tx *web3.Transaction
	var coin decimal.Decimal
	var trmsDvCd, sendCoinTknErrMsg string
	switch mKlytMafNftCrdPchReq.CoinTknCd {
	case "BC00200002":
		trmsDvCd = "WL00200001"
		smctrtAddr = ""
		sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{Account: wltAddr, To: masterAccount, RegID: regId, Value: mKlytMafNftCrdPchReq.TrscCoinQnt}
		tx, coin, sendCoinTknErrMsg = SendCoin(sendCoinInfo, client)
		if sendCoinTknErrMsg != "" {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->SendCoin", sendCoinTknErrMsg)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100004, sendCoinTknErrMsg)
			return false, "", bcnmafiacommon.E001100004Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
		}

	case "BC00200003":
		// Mafi
		trmsDvCd = "WL00200002"
		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      wltAddr,
			To:           masterAccount,
			RegID:        regId,
			FuncName:     "transfer",
			ContractType: "ERC20",
		}

		tx, coin, sendCoinTknErrMsg = SendToken(execTxInfo, smctrtAddr, mKlytMafNftCrdPchReq.TrscCoinQnt, client)
		if sendCoinTknErrMsg != "" {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->SendToken", sendCoinTknErrMsg)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100004, sendCoinTknErrMsg)
			return false, "", bcnmafiacommon.E001100004Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
		}
	}

	// 트랜잭션 상태 확인
	txStatus := CheckTxStatus(tx, client)

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:    utility.MakeBizID("T", 5),
		BlkchnDvCd:   blkchnDvCd,
		CoinTknCd:    mKlytMafNftCrdPchReq.CoinTknCd,
		TrmsDvCd:     trmsDvCd,
		TrmsStCd:     txStatus,
		WdrwMmbRegId: regId,
		WdrwWltAddr:  wltAddr[2:],
		RcvWltAddr:   masterAccount[2:],
		SmctrtAddr:   smctrtAddr,
		TrmsCoin:     coin,
		TrmsCoinComm: decimal.NewFromFloat(0.00525),
		TrsnId:       tx.Hash.Hex()[2:],
		InoutDvCd:    "CM00600001",
		Trmsdt:       time.Now(),
	}

	// 지갑거래정보 테이블에 거래남김
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	// nft_crd테이블에 카드 소유주 변경
	dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": regId, "nft_crd_st_cd": "NF00300004", "moddt": time.Now()})
	if err := dbGiftReqTx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Updates", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	if dbGiftReqTx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    utility.MakeBizID("N", 5),
		NftCrdRegId:     nftCrdRegId,
		InoutDvCd:       "CM00600001",
		TnsfMmbRegId:    "",
		TnsfWltAddr:     masterAccount[2:],
		UdtkMmbRegId:    regId,
		UdtkWltAddr:     wltAddr[2:],
		Trddy:           time.Now(),
		TrscBlkchnDvCd:  blkchnDvCd,
		TrscCoinTknCd:   mKlytMafNftCrdPchReq.CoinTknCd,
		TrscCoinQnt:     coin,                          // 코인혹은 토큰
		TrscCommCoinQnt: decimal.NewFromFloat(0.00525), // 고정
		TrscAmt:         0,
		NftTknId:        int(nftTknId),
		PchTrsnId:       "",
	}

	switch txStatus {
	case "WL00300001":
		// pending상태일 때 redis로 코인 혹은 토큰 거래에 대한 transaction hash를 남김
		crdTrscData.NftTrscStCd = "NF00700004" // 구매처리중 : 블록체인 처리 중
		hashString := tx.Hash.Hex()
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytWltWdrwReqJob-->pending job", hashString+" is pending")

		rClient := utility.RedisInit()
		defer rClient.Close()

		if err := rClient.SetKey("K"+hashString, time.Now().String(), 0); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", err.Error())
		}

	case "WL00300002":
		crdTrscData.NftTrscStCd = "NF00700006" // 보유중 : 블록체인까지 처리 완료
		crdTrscData.TrscCpldt = time.Now()     // 거래완료일

	case "WL00300003":
		crdTrscData.NftTrscStCd = "NF00700005" // 구매실패 : 블록체인 처리 실패
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if tx := db.Create(&crdTrscData); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	return true, "", "", ret
}

// function name : UtltyNftCrdSaleInfoInqReqInfo
// @Summary : Drops에서 판매하는 유틸리티 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, mUtltyNftCrdSaleInfoInq *bmlmafiadrp.UtltyNftCrdSaleInfoInq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply
func UtltyNftCrdSaleInfoInqReqInfo(db *gorm.DB, mUtltyNftCrdSaleInfoInq *bmlmafiadrp.UtltyNftCrdSaleInfoInq, client web3.Client) (bool, string, string, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply) {
	var ret bmlmafiadrp.UtltyNftCrdSaleInfoInqReply

	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'")
	dbWltInfo := db.Select("mmb_wlt.mmb_reg_id, wlt_addr, coin_tkn_cd, (?)", smctrtSubQuery)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ?", mUtltyNftCrdSaleInfoInq.MmbNo)
	rows, err := dbWltInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Rows", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
		return false, "", bcnmafiacommon.E001100003Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
	}
	defer rows.Close()

	for rows.Next() {
		var wltAddr, smctrtAddr, regId, coinTknCd string
		err := rows.Scan(&regId, &wltAddr, &coinTknCd, &smctrtAddr)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Scan", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
			return false, "", bcnmafiacommon.E001100003Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
		}

		wltAddr = "0x" + wltAddr

		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: wltAddr,
			To:      smctrtAddr,
		}

		var coinTknBalance string

		switch coinTknCd {
		case "BC00200002":
			balance, err := client.GetBalance(context.Background(), wltAddr, nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->GetBalance", err.Error())
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100004, err.Error())
				return false, "", bcnmafiacommon.E001100004Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
			}

			balanceStr := balance.String()
			base := balanceStr[:len(balanceStr)-18]
			back := balanceStr[len(base):]

			coinTknBalance = base + "." + back

		case "BC00200003":
			// Mafi
			holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "ERC20", client)
			if errMsg != "" {
				utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->BalanceOf", errMsg)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100004, errMsg)
				return false, "", bcnmafiacommon.E001100004Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
			}

			coinTknBalance = strconv.FormatInt(holdTkn, 10)
		}

		// 추후 정책이 나오면 nft_crd테이블에 해당 컬럼들의 값을 가져와서 쓸 것인지 아니면 다른테이블(가격테이블)을 참고해서 가져와서 보여줄 것인지 보고 구현을 마무리해야함
		// dbNftCrdInfo := db.Select("sale_coin_qnt, sale_comm_coin_qnt")
		// dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
		// dbNftCrdInfo = dbNftCrdInfo.Where("")

		ret.TrscInfoList = append(ret.TrscInfoList, bmlmafiadrp.TrscInfoList{
			CoinTknCd:       coinTknCd,
			HoldCoinTknQnt:  coinTknBalance,
			TrscCoinQnt:     1, // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
			TrscCommCoinQnt: 1, // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
		})
	}

	return true, "", "", ret
}

// function name : KlytUtltyNftCrdPchReqInfo
// @Summary : Drops에서 판매하는 유틸리티 카드에 대한 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiadrp.KlytUtltyNftCrdPchReq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.KlytUtltyNftCrdPchReqReply
func KlytUtltyNftCrdPchReqInfo(db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiadrp.KlytUtltyNftCrdPchReq, client web3.Client) (bool, string, string, bmlmafiadrp.KlytUtltyNftCrdPchReqReply) {
	var ret bmlmafiadrp.KlytUtltyNftCrdPchReqReply

	var regId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", mKlytMafNftCrdPchReq.MmbNo).Scan(&regId)
	if dbMmbInfo.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Scan", dbMmbInfo.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbMmbInfo.Error.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	pinNo := strconv.FormatInt(mKlytMafNftCrdPchReq.Pin_No, 10)
	hashPinNo := utility.MakeHashForSignup(regId, pinNo)

	var wltAddr, smctrtAddr, blkchnDvCd string
	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'")
	dbMmbWltInfo := db.Select("wlt_addr, blkchn_dv_cd, (?)", smctrtSubQuery)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ? AND pin_no = ?", mKlytMafNftCrdPchReq.CoinTknCd, hashPinNo)
	row := dbMmbWltInfo.Row()

	// 여기서 에러 발생시 핀번호가 틀렸을 가능성이 매우 높음
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Row", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100002, err.Error())
		return false, "", bcnmafiacommon.E001100002Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	err := row.Scan(&wltAddr, &blkchnDvCd, &smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}
	wltAddr = "0x" + wltAddr

	// 아직 마스터계정이 없어서 임시로 사용
	masterAccount := bcnmafiawlt.MasterAccounts[0]

	var nftCrdRegId string
	var nftTknId int64
	// NFT카드상태코드가 판매인 것을 찾음
	dbNftCrdInfo := db.Select("nft_crd.nft_crd_reg_id, nft_crd_no, nft_crd_nm, nft_crd_destn, img_phyc_path, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN nft_crd_img ON nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd = 'NF00300003' AND nft_crd_dv_cd = 'NF00100002'")
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(1)
	crdInfoRow := dbNftCrdInfo.Row()
	if err := crdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Rows", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	crdInfoRowErr := crdInfoRow.Scan(&nftCrdRegId, &ret.UtltyNftCrdNo, &ret.UtltyNftCrdNm, &ret.UtltyNftCrdDestn, &ret.UtltyNftCrdImgUrl, &ret.UtltyNftCrdDvCd, &ret.UtltyNftCrdGrdCd, &ret.UtltyNftCrdAfltCd, &nftTknId)
	if crdInfoRowErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Scan", crdInfoRowErr.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 코인 혹은 토큰을 마스터 계정으로 송금
	// 코인인지 토큰인지에 따라서 작업 분기
	var tx *web3.Transaction
	var coin decimal.Decimal
	var trmsDvCd, sendCoinTknErrMsg string
	switch mKlytMafNftCrdPchReq.CoinTknCd {
	case "BC00200002":
		trmsDvCd = "WL00200001"
		smctrtAddr = ""
		sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{Account: wltAddr, To: masterAccount, RegID: regId, Value: mKlytMafNftCrdPchReq.TrscCoinQnt}
		tx, coin, sendCoinTknErrMsg = SendCoin(sendCoinInfo, client)
		if sendCoinTknErrMsg != "" {
			utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->SendCoin", sendCoinTknErrMsg)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100004, sendCoinTknErrMsg)
			return false, "", bcnmafiacommon.E001100004Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
		}

	case "BC00200003":
		// Mafi
		trmsDvCd = "WL00200002"
		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      wltAddr,
			To:           masterAccount,
			RegID:        regId,
			FuncName:     "transfer",
			ContractType: "ERC20",
		}

		tx, coin, sendCoinTknErrMsg = SendToken(execTxInfo, smctrtAddr, mKlytMafNftCrdPchReq.TrscCoinQnt, client)
		if sendCoinTknErrMsg != "" {
			utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->SendToken", sendCoinTknErrMsg)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100004, sendCoinTknErrMsg)
			return false, "", bcnmafiacommon.E001100004Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
		}
	}

	// 트랜잭션 상태 확인
	txStatus := CheckTxStatus(tx, client)

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:    utility.MakeBizID("T", 5),
		BlkchnDvCd:   blkchnDvCd,
		CoinTknCd:    mKlytMafNftCrdPchReq.CoinTknCd,
		TrmsDvCd:     trmsDvCd,
		TrmsStCd:     txStatus,
		WdrwMmbRegId: regId,
		WdrwWltAddr:  wltAddr[2:],
		RcvWltAddr:   masterAccount[2:],
		SmctrtAddr:   smctrtAddr,
		TrmsCoin:     coin,
		TrmsCoinComm: decimal.NewFromFloat(0.00525),
		TrsnId:       tx.Hash.Hex()[2:],
		InoutDvCd:    "CM00600001",
		Trmsdt:       time.Now(),
	}

	// 지갑거래정보 테이블에 거래남김
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Create", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// nft_crd테이블에 카드 소유주 변경
	dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": regId, "nft_crd_st_cd": "NF00300004", "moddt": time.Now()})
	if err := dbGiftReqTx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Updates", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	if dbGiftReqTx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    utility.MakeBizID("N", 5),
		NftCrdRegId:     nftCrdRegId,
		InoutDvCd:       "CM00600001",
		TnsfMmbRegId:    "",
		TnsfWltAddr:     masterAccount[2:],
		UdtkMmbRegId:    regId,
		UdtkWltAddr:     wltAddr[2:],
		Trddy:           time.Now(),
		TrscBlkchnDvCd:  blkchnDvCd,
		TrscCoinTknCd:   mKlytMafNftCrdPchReq.CoinTknCd,
		TrscCoinQnt:     coin,                          // 코인혹은 토큰
		TrscCommCoinQnt: decimal.NewFromFloat(0.00525), // 고정
		TrscAmt:         0,
		NftTknId:        int(nftTknId),
		PchTrsnId:       "",
	}

	switch txStatus {
	case "WL00300001":
		// pending상태일 때 redis로 코인 혹은 토큰 거래에 대한 transaction hash를 남김
		crdTrscData.NftTrscStCd = "NF00700004" // 구매처리중 : 블록체인 처리 중
		hashString := tx.Hash.Hex()
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytUtltyNftCrdPchReqInfo-->pending job", hashString+" is pending")

		rClient := utility.RedisInit()
		defer rClient.Close()

		if err := rClient.SetKey("K"+hashString, time.Now().String(), 0); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->SetKey", "transaction '"+hashString+"' setKey error")
			utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->SetKey", err.Error())
		}

	case "WL00300002":
		crdTrscData.NftTrscStCd = "NF00700006" // 보유중 : 블록체인까지 처리 완료
		crdTrscData.TrscCpldt = time.Now()     // 거래완료일

	case "WL00300003":
		crdTrscData.NftTrscStCd = "NF00700005" // 구매실패 : 블록체인 처리 실패
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if tx := db.Create(&crdTrscData); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Create", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, "", bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	return true, "", "", ret
}

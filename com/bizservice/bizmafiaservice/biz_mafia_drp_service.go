package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiadrp "bcapi/com/bizmodels/mafia/drp"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/utility"
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"github.com/gochain/web3"
	"github.com/pquerna/otp/totp"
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

// MafNftCrdSaleInfoInqReqInfo : 마피아 NFT 카드 판매 정보 조회
// @Summary : Drops에서 판매하는 마피아 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, mMafNftCrdSaleInfoInq *bmlmafiawlt.MafNftCrdSaleInfoInq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.MafNftCrdSaleInfoInqReply
func MafNftCrdSaleInfoInqReqInfo(db *gorm.DB, mMafNftCrdSaleInfoInq *bmlmafiadrp.MafNftCrdSaleInfoInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.MafNftCrdSaleInfoInqReply) {
	var ret bmlmafiadrp.MafNftCrdSaleInfoInqReply

	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'").Order("moddt DESC").Limit(1)
	dbWltInfo := db.Select("wlt_addr, coin_tkn_cd, hold_coin_qnt, (?)", smctrtSubQuery)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mi.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	rows, err := dbWltInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Rows", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
		return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
	}
	defer rows.Close()

	for rows.Next() {
		var (
			wltAddr, smctrtAddr, coinTknCd string
			holdCoinQnt                    decimal.Decimal
		)
		err := rows.Scan(&wltAddr, &coinTknCd, &holdCoinQnt, &smctrtAddr)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Scan")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
			return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
		}

		wltAddr = "0x" + wltAddr

		// var coinTknBalance *big.Float
		var coinTknBalance string
		switch coinTknCd {
		case bcnmafiacommon.CoinTknKlay:
			balance, err := client.GetBalance(context.Background(), wltAddr, nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->GetBalance", "wlt_addr", wltAddr)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100004, err.Error())
				return false, bcnmafiacommon.E001100004, bcnmafiacommon.E001100004Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
			}

			balanceStr := balance.String()
			if strings.Compare(balanceStr, "0") == 0 {
				coinTknBalance = "0.0"
			} else {
				base := balanceStr[:len(balanceStr)-18]
				back := balanceStr[len(base):]

				coinTknBalance = base + "." + back
			}

		case bcnmafiacommon.CoinTknMafi:
			// Mafi
			coinTknBalance = holdCoinQnt.String()
		}

		// 추후 정책이 나오면 nft_crd테이블에 해당 컬럼들의 값을 가져와서 쓸 것인지 아니면 다른테이블(가격테이블)을 참고해서 가져와서 보여줄 것인지 보고 구현을 마무리해야함
		var saleCoinQntDec decimal.Decimal
		dbCrdPrice := db.Select("sale_coin_qnt")
		dbCrdPrice = dbCrdPrice.Table("nft_crd_price_info")
		dbCrdPrice = dbCrdPrice.Where("nft_crd_dv_cd = ? AND sale_coin_tkn_cd = ?", bcnmafiacommon.CardN, coinTknCd) // 임시로 고정
		dbCrdPrice = dbCrdPrice.Take(&saleCoinQntDec)
		if err := dbCrdPrice.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->dbCrdPrice.Scan", "coin_token_code", coinTknCd)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
			return false, bcnmafiacommon.E001100004, bcnmafiacommon.E001100003Msg, bmlmafiadrp.MafNftCrdSaleInfoInqReply{}
		}

		saleCoinQnt := saleCoinQntDec.String()

		ret.TrscInfoList = append(ret.TrscInfoList, bmlmafiadrp.TrscInfoList{
			CoinTknCd:       coinTknCd,
			HoldCoinTknQnt:  coinTknBalance,
			TrscCoinQnt:     saleCoinQnt,
			TrscCommCoinQnt: "0",
		})
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.TrscInfoList == nil {
		ret.TrscInfoList = make([]bmlmafiadrp.TrscInfoList, 0)
	}

	return true, "", "", ret
}

// MafNftCrdSaleInfoInqReqJob : Klaytn 마피아 NFT 카드 구매 요청
// @Summary : Drops에서 판매하는 카드에 대한 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiadrp.KlytMafNftCrdPchReq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.MafNftCrdSaleInfoInqReply
func MafNftCrdSaleInfoInqReqJob(db *gorm.DB, pKlytMafNftCrdPchReq *bmlmafiadrp.KlytMafNftCrdPchReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.KlytMafNftCrdPchReqReply) {
	var ret bmlmafiadrp.KlytMafNftCrdPchReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pKlytMafNftCrdPchReq.Pin_No)

	var (
		wltAddr, smctrtAddr, blkchnDvCd string
		holdCoinQnt                     decimal.Decimal
	)
	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'").Order("moddt DESC").Limit(1)
	dbMmbWltInfo := db.Select("wlt_addr, hold_coin_qnt, blkchn_dv_cd, (?)", smctrtSubQuery)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ? AND pin_no = ?", pKlytMafNftCrdPchReq.CoinTknCd, hashPinNo)
	row := dbMmbWltInfo.Row()

	// 여기서 에러 발생시 핀번호가 틀렸을 가능성이 매우 높음
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Row", "coin_token_code", pKlytMafNftCrdPchReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100002, err.Error())
		return false, bcnmafiacommon.E001100002, bcnmafiacommon.E001100002Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	err := row.Scan(&wltAddr, &holdCoinQnt, &blkchnDvCd, &smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}
	wltAddr = "0x" + wltAddr

	// otp체크
	valid := totp.Validate(pKlytMafNftCrdPchReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Validate", "OTP Invalid passcode!")
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	// NFT카드 가격 테이블에서 가격정보 가져옴
	var crdPrice dbmlmafianft.NftCrdPriceInfo
	dbCrdPriceInfo := db.Select("sale_coin_qnt")
	dbCrdPriceInfo = dbCrdPriceInfo.Table("nft_crd_price_info")
	dbCrdPriceInfo = dbCrdPriceInfo.Where("blkchn_dv_cd = ? AND sale_coin_tkn_cd = ? AND nft_crd_dv_cd = ?", blkchnDvCd, pKlytMafNftCrdPchReq.CoinTknCd, bcnmafiacommon.CardN)
	dbCrdPriceInfo = dbCrdPriceInfo.Take(&crdPrice)
	if err := dbCrdPriceInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbCrdPriceInfo.Take", "blockchain_div_code", blkchnDvCd, "coin_token_code", pKlytMafNftCrdPchReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	// 가격 정보가 없으면 에러로 간주
	if dbCrdPriceInfo.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbCrdPriceInfo.Take result")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbCrdPriceInfo.RowsAffected)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	// 카드 판매 가격보다 보유 밸런스가 작을 때
	if crdPrice.SaleCoinQnt.Cmp(holdCoinQnt) > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->balance Cmp")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, "보유: "+holdCoinQnt.String()+", 가격: "+crdPrice.SaleCoinQnt.String())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	var nftCrdRegId string
	var nftTknId int64
	// NFT카드상태코드가 판매인 것을 찾음
	dbNftCrdInfo := db.Select("nft_crd.nft_crd_reg_id, nft_crd_no, nft_crd_nm, nft_crd_destn, img_logic_path, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN nft_crd_img ON nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd = 'NF00300003' AND nft_crd_dv_cd IN (?, ?)", bcnmafiacommon.CardA, bcnmafiacommon.CardN)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(1)
	crdInfoRow := dbNftCrdInfo.Row()
	if err := crdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Rows")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	crdInfoRowErr := crdInfoRow.Scan(&nftCrdRegId, &ret.MafNftCrdNo, &ret.MafNftCrdNm, &ret.MafNftCrdDestn, &ret.MafNftCrdImgUrl, &ret.MafNftCrdDvCd, &ret.MafNftCrdGrdCd, &ret.MafNftCrdAfltCd, &nftTknId)
	if crdInfoRowErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, crdInfoRowErr.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	// 구매후 갱신되어야할 회원 밸런스값 (보유밸런스 - 판매가격)
	afterBuyQnt := holdCoinQnt.Sub(crdPrice.SaleCoinQnt)

	dbWltInfoUpdate := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pKlytMafNftCrdPchReq.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterBuyQnt,
		"moddt":         srvrTime,
	})

	if err := dbWltInfoUpdate.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbWltInfoUpdate.UpdateColumns", "mmb_reg_id", pMmbInfo.MmbRegId, "coin_token_code", pKlytMafNftCrdPchReq.CoinTknCd, "afterBuyQnt", afterBuyQnt.String())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	// 업데이트 대상이 없는 경우 에러로 간주
	if dbWltInfoUpdate.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbWltInfoUpdate.UpdateColumns result", dbWltInfoUpdate.RowsAffected)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbWltInfoUpdate.RowsAffected)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	var trmsStCd string
	if strings.Compare(pKlytMafNftCrdPchReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 {
		trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
	} else if strings.Compare(pKlytMafNftCrdPchReq.CoinTknCd, bcnmafiacommon.CoinTknMafi) == 0 {
		trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
	}

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:    utility.MakeBizID("T", 5),
		BlkchnDvCd:   blkchnDvCd,
		CoinTknCd:    pKlytMafNftCrdPchReq.CoinTknCd,
		TrmsDvCd:     trmsStCd,
		TrmsStCd:     bcnmafiacommon.TxStatusS,
		WdrwMmbRegId: pMmbInfo.MmbRegId,
		WdrwWltAddr:  wltAddr[2:],
		RcvMmbRegId:  "",
		RcvWltAddr:   "",
		SmctrtAddr:   "",
		TrmsCoin:     crdPrice.SaleCoinQnt,
		TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
		TrsnId:       "",
		InoutDvCd:    "CM00600001",
		TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
		Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
	}

	// 지갑거래정보 테이블에 거래남김
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
	dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "nft_crd_st_cd": "NF00300004", "nft_crd_hold_dv_cd": "NF00900001", "moddt": srvrTime})
	if err := dbGiftReqTx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Updates", "nft_crd_reg_id", nftCrdRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	if dbGiftReqTx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    utility.MakeBizID("N", 5),
		NftCrdRegId:     nftCrdRegId,
		InoutDvCd:       "CM00600001",
		TnsfMmbRegId:    "",
		TnsfWltAddr:     "",
		UdtkMmbRegId:    pMmbInfo.MmbRegId,
		UdtkWltAddr:     wltAddr[2:],
		Trddy:           srvrTime,
		TrscBlkchnDvCd:  blkchnDvCd,
		TrscCoinTknCd:   pKlytMafNftCrdPchReq.CoinTknCd,
		TrscCoinQnt:     crdPrice.SaleCoinQnt,    // 코인혹은 토큰
		TrscCommCoinQnt: decimal.NewFromFloat(0), // 내부거래이므로 수수료 0으로 고정
		TrscCpldt:       srvrTime,
		TrscDvCd:        "NF00800001",
		NftTrscStCd:     "NF00700006",
		TrscAmt:         0,
		NftTknId:        nftTknId,
		PchTrsnId:       "",
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if tx := db.Create(&crdTrscData); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	// 회원등급 및 카르텔등급 업데이트
	resultFlag, _, errMsg := MmbGrdRnw(db, &pMmbInfo)

	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->MmbGrdRnw")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, errMsg)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytMafNftCrdPchReqReply{}
	}

	return true, "", "", ret
}

// UtltyNftCrdSaleInfoInqReqInfo : 유틸리티 NFT 카드 판매 정보 조회
// @Summary : Drops에서 판매하는 유틸리티 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, mUtltyNftCrdSaleInfoInq *bmlmafiadrp.UtltyNftCrdSaleInfoInq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply
func UtltyNftCrdSaleInfoInqReqInfo(db *gorm.DB, mUtltyNftCrdSaleInfoInq *bmlmafiadrp.UtltyNftCrdSaleInfoInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply) {
	var ret bmlmafiadrp.UtltyNftCrdSaleInfoInqReply

	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'").Order("moddt DESC").Limit(1)
	dbWltInfo := db.Select("wlt_addr, coin_tkn_cd, hold_coin_qnt, (?)", smctrtSubQuery)
	dbWltInfo = dbWltInfo.Table("mmb_wlt mw")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mi.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	rows, err := dbWltInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Rows", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
		return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
	}
	defer rows.Close()

	for rows.Next() {
		var (
			wltAddr, smctrtAddr, coinTknCd string
			holdCoinQnt                    decimal.Decimal
		)
		err := rows.Scan(&wltAddr, &coinTknCd, &holdCoinQnt, &smctrtAddr)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Scan")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
			return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
		}

		wltAddr = "0x" + wltAddr

		var coinTknBalance string
		switch coinTknCd {
		case bcnmafiacommon.CoinTknKlay:
			balance, err := client.GetBalance(context.Background(), wltAddr, nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->GetBalance", "wlt_addr", wltAddr)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100004, err.Error())
				return false, bcnmafiacommon.E001100004, bcnmafiacommon.E001100004Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
			}

			balanceStr := balance.String()
			if strings.Compare(balanceStr, "0") == 0 {
				coinTknBalance = "0.0"
			} else {
				base := balanceStr[:len(balanceStr)-18]
				back := balanceStr[len(base):]

				coinTknBalance = base + "." + back
			}

		case bcnmafiacommon.CoinTknMafi:
			// Mafi
			coinTknBalance = holdCoinQnt.String()
		}

		// 추후 정책이 나오면 nft_crd테이블에 해당 컬럼들의 값을 가져와서 쓸 것인지 아니면 다른테이블(가격테이블)을 참고해서 가져와서 보여줄 것인지 보고 구현을 마무리해야함
		var saleCoinQntDec decimal.Decimal
		dbCrdPrice := db.Select("sale_coin_qnt")
		dbCrdPrice = dbCrdPrice.Table("nft_crd_price_info")
		dbCrdPrice = dbCrdPrice.Where("nft_crd_dv_cd = ? AND sale_coin_tkn_cd = ?", bcnmafiacommon.CardN, coinTknCd) // 임시로 고정
		dbCrdPrice = dbCrdPrice.Take(&saleCoinQntDec)
		if err := dbCrdPrice.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->dbCrdPrice.Scan", "coin_token_code", coinTknCd)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100003, err.Error())
			return false, bcnmafiacommon.E001100003, bcnmafiacommon.E001100003Msg, bmlmafiadrp.UtltyNftCrdSaleInfoInqReply{}
		}

		saleCoinQnt := saleCoinQntDec.String()

		ret.TrscInfoList = append(ret.TrscInfoList, bmlmafiadrp.TrscInfoList{
			CoinTknCd:       coinTknCd,
			HoldCoinTknQnt:  coinTknBalance,
			TrscCoinQnt:     saleCoinQnt, // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
			TrscCommCoinQnt: "0",         // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
		})
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.TrscInfoList == nil {
		ret.TrscInfoList = make([]bmlmafiadrp.TrscInfoList, 0)
	}

	return true, "", "", ret
}

// KlytUtltyNftCrdPchReqInfo : Klaytn 유틸리티 NFT 카드 구매 요청
// @Summary : Drops에서 판매하는 유틸리티 카드에 대한 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiadrp.KlytUtltyNftCrdPchReq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.KlytUtltyNftCrdPchReqReply
func KlytUtltyNftCrdPchReqInfo(db *gorm.DB, pKlytMafNftCrdPchReq *bmlmafiadrp.KlytUtltyNftCrdPchReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.KlytUtltyNftCrdPchReqReply) {
	var ret bmlmafiadrp.KlytUtltyNftCrdPchReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pKlytMafNftCrdPchReq.Pin_No)

	var (
		wltAddr, smctrtAddr, blkchnDvCd string
		holdCoinQnt                     decimal.Decimal
	)
	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'").Order("moddt DESC").Limit(1)
	dbMmbWltInfo := db.Select("wlt_addr, hold_coin_qnt, blkchn_dv_cd, (?)", smctrtSubQuery)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ? AND pin_no = ?", pKlytMafNftCrdPchReq.CoinTknCd, hashPinNo)
	row := dbMmbWltInfo.Row()

	// 여기서 에러 발생시 핀번호가 틀렸을 가능성이 매우 높음
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Row", "coin_token_code", pKlytMafNftCrdPchReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100002, err.Error())
		return false, bcnmafiacommon.E001100002, bcnmafiacommon.E001100002Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	err := row.Scan(&wltAddr, &holdCoinQnt, &blkchnDvCd, &smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}
	wltAddr = "0x" + wltAddr

	// otp체크
	valid := totp.Validate(pKlytMafNftCrdPchReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Validate", "OTP Invalid passcode!")
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// NFT카드 가격 테이블에서 가격정보 가져옴
	var crdPrice dbmlmafianft.NftCrdPriceInfo
	dbCrdPriceInfo := db.Select("sale_coin_qnt")
	dbCrdPriceInfo = dbCrdPriceInfo.Table("nft_crd_price_info")
	dbCrdPriceInfo = dbCrdPriceInfo.Where("blkchn_dv_cd = ? AND sale_coin_tkn_cd = ? AND nft_crd_dv_cd = ?", blkchnDvCd, pKlytMafNftCrdPchReq.CoinTknCd, bcnmafiacommon.CardUt)
	dbCrdPriceInfo = dbCrdPriceInfo.Take(&crdPrice)
	if err := dbCrdPriceInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->dbCrdPriceInfo.Take", "blockchain_div_code", blkchnDvCd, "coin_token_code", pKlytMafNftCrdPchReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 가격 정보가 없으면 에러로 간주
	if dbCrdPriceInfo.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->dbCrdPriceInfo.Take result")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbCrdPriceInfo.RowsAffected)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 카드 판매 가격보다 보유 밸런스가 작을 때
	if crdPrice.SaleCoinQnt.Cmp(holdCoinQnt) > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->balance Cmp")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, "보유: "+holdCoinQnt.String()+", 가격: "+crdPrice.SaleCoinQnt.String())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	var nftCrdRegId string
	var nftTknId int64
	// NFT카드상태코드가 판매인 것을 찾음
	dbNftCrdInfo := db.Select("nft_crd.nft_crd_reg_id, nft_crd_no, nft_crd_nm, nft_crd_destn, img_logic_path, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN nft_crd_img ON nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd = 'NF00300003' AND nft_crd_dv_cd = ?", bcnmafiacommon.CardUt)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(1)
	crdInfoRow := dbNftCrdInfo.Row()
	if err := crdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Rows")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	crdInfoRowErr := crdInfoRow.Scan(&nftCrdRegId, &ret.UtltyNftCrdNo, &ret.UtltyNftCrdNm, &ret.UtltyNftCrdDestn, &ret.UtltyNftCrdImgUrl, &ret.UtltyNftCrdDvCd, &ret.UtltyNftCrdGrdCd, &ret.UtltyNftCrdAfltCd, &nftTknId)
	if crdInfoRowErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, crdInfoRowErr.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 구매후 갱신되어야할 회원 밸런스값 (보유밸런스 - 판매가격)
	afterBuyQnt := holdCoinQnt.Sub(crdPrice.SaleCoinQnt)

	dbWltInfoUpdate := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pKlytMafNftCrdPchReq.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterBuyQnt,
		"moddt":         srvrTime,
	})

	if err := dbWltInfoUpdate.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->dbWltInfoUpdate.UpdateColumns", "mmb_reg_id", pMmbInfo.MmbRegId, "coin_token_code", pKlytMafNftCrdPchReq.CoinTknCd, "afterBuyQnt", afterBuyQnt.String())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 업데이트 대상이 없는 경우 에러로 간주
	if dbWltInfoUpdate.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->dbWltInfoUpdate.UpdateColumns result")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbWltInfoUpdate.RowsAffected)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	var trmsStCd string
	if strings.Compare(pKlytMafNftCrdPchReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 {
		trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
	} else if strings.Compare(pKlytMafNftCrdPchReq.CoinTknCd, bcnmafiacommon.CoinTknMafi) == 0 {
		trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
	}

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:    utility.MakeBizID("T", 5),
		BlkchnDvCd:   blkchnDvCd,
		CoinTknCd:    pKlytMafNftCrdPchReq.CoinTknCd,
		TrmsDvCd:     trmsStCd,
		TrmsStCd:     bcnmafiacommon.TxStatusS,
		WdrwMmbRegId: pMmbInfo.MmbRegId,
		WdrwWltAddr:  wltAddr[2:],
		RcvMmbRegId:  "",
		RcvWltAddr:   "",
		SmctrtAddr:   "",
		TrmsCoin:     crdPrice.SaleCoinQnt,
		TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
		TrsnId:       "",
		InoutDvCd:    "CM00600001",
		TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
		Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
	}

	// 지갑거래정보 테이블에 거래남김
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Create")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// nft_crd테이블에 카드 소유주 변경
	dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "nft_crd_st_cd": "NF00300004", "nft_crd_hold_dv_cd": "NF00900001", "moddt": srvrTime})
	if err := dbGiftReqTx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Updates", "nft_crd_reg_id", nftCrdRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	if dbGiftReqTx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    utility.MakeBizID("N", 5),
		NftCrdRegId:     nftCrdRegId,
		InoutDvCd:       "CM00600001",
		TnsfMmbRegId:    "",
		TnsfWltAddr:     "",
		UdtkMmbRegId:    pMmbInfo.MmbRegId,
		UdtkWltAddr:     wltAddr[2:],
		Trddy:           srvrTime,
		TrscBlkchnDvCd:  blkchnDvCd,
		TrscCoinTknCd:   pKlytMafNftCrdPchReq.CoinTknCd,
		TrscCoinQnt:     crdPrice.SaleCoinQnt,    // 코인혹은 토큰
		TrscCommCoinQnt: decimal.NewFromFloat(0), // 고정
		TrscCpldt:       srvrTime,
		TrscDvCd:        "NF00800001",
		NftTrscStCd:     "NF00700006",
		TrscAmt:         0,
		NftTknId:        nftTknId,
		PchTrsnId:       "",
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if tx := db.Create(&crdTrscData); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Create")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	// 회원등급 및 카르텔등급 업데이트
	resultFlag, _, errMsg := MmbGrdRnw(db, &pMmbInfo)

	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->MmbGrdRnw")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, errMsg)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytUtltyNftCrdPchReqReply{}
	}

	return true, "", "", ret
}

// SaleNftCrdListInqReqJob : 판매 NFT 카드 목록 조회 요청 작업
// @Summary : 판매중엔 NFT 카드를 조회한다.
// @Description :
// @Param db *gorm.DB, pSaleNftCrdListInq *bmlmafiadrp.SaleNftCrdListInq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.SaleNftCrdListInqReply
func SaleNftCrdListInqReqJob(db *gorm.DB, pSaleNftCrdListInq *bmlmafiadrp.SaleNftCrdListInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.SaleNftCrdListInqReply) {
	var ret bmlmafiadrp.SaleNftCrdListInqReply

	dbSaleNftCrdInfo := db.Select(`
		nft_sale_no,
		nft_crd_dv_cd,
		CASE nft_crd_dv_cd
			WHEN 'NF00100001' THEN 'S카드'
			WHEN 'NF00100002' THEN 'A카드'
			WHEN 'NF00100003' THEN '일반 카드'
			WHEN 'NF00100004' THEN '유틸리티 카드'
			WHEN 'NF00100005' THEN '유니온 카드'
			WHEN 'NF00100006' THEN 'NFT 카드'
			ELSE ''
		END as nft_crd_dv_nm,
		nft_crd_grd_cd,
		CASE nft_crd_grd_cd
			WHEN 'NF00200001' THEN '등급없음'
			WHEN 'NF00200002' THEN 'S등급 카드'
			WHEN 'NF00200011' THEN 'A등급 카드'
			WHEN 'NF00200021' THEN 'Music'
			WHEN 'NF00200022' THEN 'Art'
			WHEN 'NF00200023' THEN 'Fashion'
			WHEN 'NF00200024' THEN 'Influence'
			WHEN 'NF00200031' THEN '부스트 카드'
			WHEN 'NF00200032' THEN '업그레이드 카드'
			WHEN 'NF00200033' THEN '재조합 카드'
			WHEN 'NF00200041' THEN '콘실리에르 카드'
			WHEN 'NF00200042' THEN '회계사 카드'
			WHEN 'NF00200043' THEN '마담 카드'
			WHEN 'NF00200044' THEN '스파이 카드'
			ELSE ''
		END as nft_crd_grd_nm,
		sale_qnt,
		sale_cplt_qnt,
		nft_nm,
		nft_destn,
		sale_st_cd,
		CASE sale_st_cd
			WHEN 'NF01500001' THEN '등록'
			WHEN 'NF01500002' THEN '민팅중'
			WHEN 'NF01500003' THEN '민팅완료'
			WHEN 'NF01500004' THEN '판매중'
			WHEN 'NF01500005' THEN '판매중단'
			WHEN 'NF01500006' THEN '판매종료'
			WHEN 'NF01500007' THEN '판매완료'
			WHEN 'NF01500008' THEN '판매취소'
			WHEN 'NF01500009' THEN '판매예약대기'
			WHEN 'NF01500010' THEN '판매예약중'
			ELSE ''
		END as sale_st_nm,
		sale_coin_tkn_cd,
		CASE sale_coin_tkn_cd
			WHEN 'BC00200001' THEN 'ETH'
			WHEN 'BC00200002' THEN 'Klaytn'
			WHEN 'BC00200003' THEN 'Mafi'
			ELSE ''
		END as sale_coin_tkn_nm,
		sale_coin_tkn_qnt,
		sale_legt_dv_cd,
		sale_legt_price,
		sale_img_url
	`)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Table("sale_nft_crd")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Where("sale_st_cd = 'NF01500004'")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Scan(&ret.NftCrdSaleList)
	if err := dbSaleNftCrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SaleNftCrdListInqReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.SaleNftCrdListInqReply{}
	}

	for idx, saleInfo := range ret.NftCrdSaleList {
		coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(saleInfo.SaleCoinTknCd, saleInfo.SaleLegtDvCd)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SaleNftCrdListInqReqJob-->GetCoinLegtPriceRatio")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
			return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.SaleNftCrdListInqReply{}
		}

		ret.NftCrdSaleList[idx].SaleCoinTknQnt = coinBasePrice.Mul(decimal.NewFromInt(saleInfo.SaleLegtPrice)).Ceil().String()
	}

	return true, "", "", ret
}

// SaleNftCrdInfoInqReqJob : 판매 NFT 카드 정보 조회 요청 작업
// @Summary : 판매 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, pSaleNftCrdInfoInq *bmlmafiadrp.SaleNftCrdInfoInq, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.SaleNftCrdInfoInqReply
func SaleNftCrdInfoInqReqJob(db *gorm.DB, pSaleNftCrdInfoInq *bmlmafiadrp.SaleNftCrdInfoInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.SaleNftCrdInfoInqReply) {
	var ret bmlmafiadrp.SaleNftCrdInfoInqReply

	dbSaleNftCrdInfo := db.Select(`
		nft_crd_dv_cd,
		CASE nft_crd_dv_cd
			WHEN 'NF00100001' THEN 'S카드'
			WHEN 'NF00100002' THEN 'A카드'
			WHEN 'NF00100003' THEN '일반 카드'
			WHEN 'NF00100004' THEN '유틸리티 카드'
			WHEN 'NF00100005' THEN '유니온 카드'
			WHEN 'NF00100006' THEN 'NFT 카드'
			ELSE ''
		END as nft_crd_dv_nm,
		nft_crd_grd_cd,
		CASE nft_crd_grd_cd
			WHEN 'NF00200001' THEN '등급없음'
			WHEN 'NF00200002' THEN 'S등급 카드'
			WHEN 'NF00200011' THEN 'A등급 카드'
			WHEN 'NF00200021' THEN 'Music'
			WHEN 'NF00200022' THEN 'Art'
			WHEN 'NF00200023' THEN 'Fashion'
			WHEN 'NF00200024' THEN 'Influence'
			WHEN 'NF00200031' THEN '부스트 카드'
			WHEN 'NF00200032' THEN '업그레이드 카드'
			WHEN 'NF00200033' THEN '재조합 카드'
			WHEN 'NF00200041' THEN '콘실리에르 카드'
			WHEN 'NF00200042' THEN '회계사 카드'
			WHEN 'NF00200043' THEN '마담 카드'
			WHEN 'NF00200044' THEN '스파이 카드'
			ELSE ''
		END as nft_crd_grd_nm,
		sale_qnt,
		sale_cplt_qnt,
		nft_nm,
		nft_destn,
		sale_st_cd,
		CASE sale_st_cd
			WHEN 'NF01500001' THEN '등록'
			WHEN 'NF01500002' THEN '민팅중'
			WHEN 'NF01500003' THEN '민팅완료'
			WHEN 'NF01500004' THEN '판매중'
			WHEN 'NF01500005' THEN '판매중단'
			WHEN 'NF01500006' THEN '판매종료'
			WHEN 'NF01500007' THEN '판매완료'
			WHEN 'NF01500008' THEN '판매취소'
			WHEN 'NF01500009' THEN '판매예약대기'
			WHEN 'NF01500010' THEN '판매예약중'
			ELSE ''
		END as sale_st_nm,
		sale_coin_tkn_cd,
		CASE sale_coin_tkn_cd
			WHEN 'BC00200001' THEN 'ETH'
			WHEN 'BC00200002' THEN 'Klaytn'
			WHEN 'BC00200003' THEN 'Mafi'
			ELSE ''
		END as sale_coin_tkn_nm,
		sale_coin_tkn_qnt,
		sale_legt_dv_cd,
		sale_legt_price,
		sale_img_url
	`)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Table("sale_nft_crd")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Where("sale_st_cd = 'NF01500004' AND nft_sale_no = ?", pSaleNftCrdInfoInq.NftSaleNo)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Scan(&ret)
	if err := dbSaleNftCrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SaleNftCrdInfoInqReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.SaleNftCrdInfoInqReply{}
	}

	coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(ret.SaleCoinTknCd, ret.SaleLegtDvCd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SaleNftCrdInfoInqReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100006, err.Error())
		return false, bcnmafiacommon.E001100006, bcnmafiacommon.E001100006Msg, bmlmafiadrp.SaleNftCrdInfoInqReply{}
	}

	ret.SaleCoinTknQnt = coinBasePrice.Mul(decimal.NewFromInt(ret.SaleLegtPrice)).Ceil().String()

	return true, "", "", ret
}

// KlytSaleNftCrdPchReqJob : Klaytn	판매 NFT 카드 구매 요청 작업
// @Summary : 판매 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, pKlytSaleNftCrdPch *bmlmafiadrp.KlytSaleNftCrdPch, client web3.Client
// @Return bool, string, string, string, bmlmafiadrp.KlytSaleNftCrdPchReply
func KlytSaleNftCrdPchReqJob(db *gorm.DB, pKlytSaleNftCrdPch *bmlmafiadrp.KlytSaleNftCrdPch, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiadrp.KlytSaleNftCrdPchReply) {
	var ret bmlmafiadrp.KlytSaleNftCrdPchReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pKlytSaleNftCrdPch.Pin_No)

	// pin체크
	var mmbRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_reg_id = ? AND pin_no = ?", pMmbInfo.MmbRegId, hashPinNo).Take(&mmbRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->dbMmbInfo.Take")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100007, err.Error())
		return false, bcnmafiacommon.E001100007, bcnmafiacommon.E001100007Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// otp 동작 확인용 코드
	code, err := totp.GenerateCode(pMmbInfo.GoglOtimpKy, time.Now().UTC())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->GenerateCode", "otp GenerateCode error")
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// otp체크
	valid := totp.Validate(pKlytSaleNftCrdPch.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->Validate", "OTP Invalid passcode!")
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->OTP code compare", "Generated otp code: ", code, "request otp code: ", pKlytSaleNftCrdPch.GoglOtimpCertNo)
		return false, bcnmafiacommon.E001100005, bcnmafiacommon.E001100005Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// 가격정보를 만들기 위해 조회
	var SaleNftCrd bmlmafiadrp.KlytSaleNftCrdPchQuery
	dbSaleNftCrdInfo := db.Select(`
		nft_crd_dv_cd,
		CASE nft_crd_dv_cd
			WHEN 'NF00100001' THEN 'S카드'
			WHEN 'NF00100002' THEN 'A카드'
			WHEN 'NF00100003' THEN '일반 카드'
			WHEN 'NF00100004' THEN '유틸리티 카드'
			WHEN 'NF00100005' THEN '유니온 카드'
			WHEN 'NF00100006' THEN 'NFT 카드'
			ELSE ''
		END as nft_crd_dv_nm,
		nft_crd_grd_cd,
		CASE nft_crd_grd_cd
			WHEN 'NF00200001' THEN '등급없음'
			WHEN 'NF00200002' THEN 'S등급 카드'
			WHEN 'NF00200011' THEN 'A등급 카드'
			WHEN 'NF00200021' THEN 'Music'
			WHEN 'NF00200022' THEN 'Art'
			WHEN 'NF00200023' THEN 'Fashion'
			WHEN 'NF00200024' THEN 'Influence'
			WHEN 'NF00200031' THEN '부스트 카드'
			WHEN 'NF00200032' THEN '업그레이드 카드'
			WHEN 'NF00200033' THEN '재조합 카드'
			WHEN 'NF00200041' THEN '콘실리에르 카드'
			WHEN 'NF00200042' THEN '회계사 카드'
			WHEN 'NF00200043' THEN '마담 카드'
			WHEN 'NF00200044' THEN '스파이 카드'
			ELSE ''
		END as nft_crd_grd_nm,
		nft_nm,
		nft_destn,
		sale_st_cd,
		CASE sale_st_cd
			WHEN 'NF01500001' THEN '등록'
			WHEN 'NF01500002' THEN '민팅중'
			WHEN 'NF01500003' THEN '민팅완료'
			WHEN 'NF01500004' THEN '판매중'
			WHEN 'NF01500005' THEN '판매중단'
			WHEN 'NF01500006' THEN '판매종료'
			WHEN 'NF01500007' THEN '판매완료'
			WHEN 'NF01500008' THEN '판매취소'
			WHEN 'NF01500009' THEN '판매예약대기'
			WHEN 'NF01500010' THEN '판매예약중'
			ELSE ''
		END as sale_st_nm,
		sale_coin_tkn_cd,
		CASE sale_coin_tkn_cd
			WHEN 'BC00200001' THEN 'ETH'
			WHEN 'BC00200002' THEN 'Klaytn'
			WHEN 'BC00200003' THEN 'Mafi'
			ELSE ''
		END as sale_coin_tkn_nm,
		sale_qnt,
		sale_cplt_qnt,
		sale_blkchn_dv_cd,
		sale_coin_tkn_qnt,
		sale_legt_dv_cd,
		sale_legt_price,
		sale_img_url
	`)
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Table("sale_nft_crd")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Where("sale_st_cd = 'NF01500004'")
	dbSaleNftCrdInfo = dbSaleNftCrdInfo.Take(&SaleNftCrd)
	if err := dbSaleNftCrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// 가격 계산
	coinBasePrice, _, err := utility.GetCoinLegtPriceRatio(SaleNftCrd.SaleCoinTknCd, SaleNftCrd.SaleLegtDvCd)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->GetCoinLegtPriceRatio")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}
	utility.PrintLog(bcncommon.SystemLogInfo, "KlytSaleNftCrdPchReqJob-->coinBasePrice", "1달러당 코인 갯수", coinBasePrice.String())

	pchQnt, err := strconv.ParseInt(pKlytSaleNftCrdPch.PchQnt, 10, 64)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->ParseInt", "pchQnt", pKlytSaleNftCrdPch.PchQnt)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// 현재 남은 카드 개수가 구매요청으로 들어온 개수를 감당가능한지 확인
	// 판매 수량 - 판매 완료 수량 + 구매개수 >= 0
	pchQntNew := SaleNftCrd.SaleQnt - SaleNftCrd.SaleCpltQnt + pchQnt
	if pchQntNew < 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->pchQntNew", "pchQntNew", pchQntNew)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, "not enough cards for sale")
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// 판매법정화폐가격
	SaleLegtPriceDecimal := decimal.NewFromInt(SaleNftCrd.SaleLegtPrice)
	// 구매개수
	pchQntDecimal, err := decimal.NewFromString(pKlytSaleNftCrdPch.PchQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->NewFromString", "pchQnt", pKlytSaleNftCrdPch.PchQnt)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// 1달러당 코인개수 * 법정화폐가격 = 카드 1개의 가격
	crdPrice := coinBasePrice.Ceil().Mul(SaleLegtPriceDecimal)

	// 카드 1개의 가격 * 구매개수 = 총 가격
	totalPrice := crdPrice.Mul(pchQntDecimal)
	if strings.Compare(totalPrice.String(), pKlytSaleNftCrdPch.CoinTknQnt) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->compare price", "client", pKlytSaleNftCrdPch.CoinTknQnt, "server", totalPrice.String())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}
	utility.PrintLog(bcncommon.SystemLogInfo, "KlytSaleNftCrdPchReqJob-->crdPrice", "1개당 가격", crdPrice.String())
	utility.PrintLog(bcncommon.SystemLogInfo, "KlytSaleNftCrdPchReqJob-->totalPrice", "토탈 가격", totalPrice.String())

	// 회원 지갑 가져옴
	var wltInfo dbmlmafiawlt.MmbWlt
	dbMmbWltInfo := db.Select("wlt_addr, hold_coin_qnt, wlt_reg_seq").Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, SaleNftCrd.SaleBlkchnDvCd, SaleNftCrd.SaleCoinTknCd).Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->dbMmbWltInfo.Take")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}
	utility.PrintLog(bcncommon.SystemLogInfo, "KlytSaleNftCrdPchReqJob-->totalPrice", "회원 보유 코인", wltInfo.HoldCoinQnt.String())

	// 카드 판매 가격보다 보유 밸런스가 작을 때
	if totalPrice.Cmp(wltInfo.HoldCoinQnt) > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->balance Cmp")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, "보유: "+wltInfo.HoldCoinQnt.String()+", 총 가격: "+totalPrice.String())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	var trmsStCd string
	if strings.Compare(SaleNftCrd.SaleCoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 {
		trmsStCd = bcnmafiacommon.SendTypeCoin // Coin
	} else if strings.Compare(SaleNftCrd.SaleCoinTknCd, bcnmafiacommon.CoinTknMafi) == 0 {
		trmsStCd = bcnmafiacommon.SendTypeToken // ERC20
	}

	// 판매가능한 카드 갯수가 충분한지 확인
	var crdCnt int64
	dbCrdCheck := db.Select("nft_crd_reg_id, nft_crd_no, nft_tkn_id").Table("nft_crd").Where("nft_crd_st_cd = 'NF00300009' AND nft_crd_dv_cd = ? AND nft_crd_grd_cd = ?", SaleNftCrd.NftCrdDvCd, SaleNftCrd.NftCrdGrdCd).Count(&crdCnt)
	if err := dbCrdCheck.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->dbCrdCheck.Count")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	if crdCnt < pchQnt {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->compare crdCnt and pchQnt", "판매가능갯수", crdCnt, "구매요청갯수", pchQnt)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// NFT카드상태코드가 판매인 유니온카드 랜덤으로 뽑음
	var nftCrdRegId string
	var nftTknId int64
	dbNftCrdInfo := db.Select("nft_crd_reg_id, nft_crd_no, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd = 'NF00300009' AND nft_crd_dv_cd = ? AND nft_crd_grd_cd = ?", SaleNftCrd.NftCrdDvCd, SaleNftCrd.NftCrdGrdCd)
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(int(pchQnt))
	rows, err := dbNftCrdInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->Rows")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	var wltTrscInfos []dbmlmafiawlt.MmbWltTrscInfo
	var crdTrscDatas []dbmlmafianft.NftCrdTrscInfo
	for rows.Next() {
		var nftCrdNo string
		crdInfoRowErr := rows.Scan(&nftCrdRegId, &nftCrdNo, &nftTknId)
		if crdInfoRowErr != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->Scan")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, crdInfoRowErr.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
		}

		wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:    utility.MakeBizID("T", 5),
			BlkchnDvCd:   SaleNftCrd.SaleBlkchnDvCd,
			CoinTknCd:    SaleNftCrd.SaleCoinTknCd,
			TrmsDvCd:     trmsStCd,
			TrmsStCd:     bcnmafiacommon.TxStatusS,
			WdrwMmbRegId: pMmbInfo.MmbRegId,
			WdrwWltAddr:  wltInfo.WltAddr,
			RcvMmbRegId:  "",
			RcvWltAddr:   "",
			SmctrtAddr:   "",
			TrmsCoin:     crdPrice,
			TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
			TrsnId:       "",
			MmbRegId:     pMmbInfo.MmbRegId,
			WltTrscNo:    utility.MakeBizNumber("W", 19),
			WltRegSeq:    wltInfo.WltRegSeq,
			InoutDvCd:    "CM00600001",
			TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
		}

		// nft_crd테이블에 카드 소유주 변경 및 보유구분코드를 NFT카드구매로 변경
		dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ? AND cur_ownr_mmb_reg_id = ''", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": pMmbInfo.MmbRegId, "nft_crd_st_cd": "NF00300004", "nft_crd_hold_dv_cd": "NF00900001", "moddt": srvrTime})
		if err := dbGiftReqTx.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->Updates", "nft_crd_reg_id", nftCrdRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
		}

		if dbGiftReqTx.RowsAffected == 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
			return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
		}

		crdTrscData := dbmlmafianft.NftCrdTrscInfo{
			NftTrscRegId:    utility.MakeBizID("N", 5),
			NftCrdRegId:     nftCrdRegId,
			InoutDvCd:       "CM00600001",
			TnsfMmbRegId:    "",
			TnsfWltAddr:     "",
			UdtkMmbRegId:    pMmbInfo.MmbRegId,
			UdtkWltAddr:     wltInfo.WltAddr,
			Trddy:           srvrTime,
			TrscBlkchnDvCd:  SaleNftCrd.SaleBlkchnDvCd,
			TrscCoinTknCd:   SaleNftCrd.SaleCoinTknCd,
			TrscCoinQnt:     crdPrice,                // 코인혹은 토큰
			TrscCommCoinQnt: decimal.NewFromFloat(0), // 내부거래이므로 수수료 0으로 고정
			TrscCpldt:       srvrTime,
			TrscDvCd:        "NF00800001",
			NftTrscStCd:     "NF00700006",
			TrscAmt:         0,
			NftTknId:        nftTknId,
			PchTrsnId:       "",
		}

		crdTrscDatas = append(crdTrscDatas, crdTrscData)
		wltTrscInfos = append(wltTrscInfos, wltTrscInfo)
	}

	// 트랜잭션 생성
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 판매 NFT 카드 테이블에 판매완료된 수량 업데이트
	dbSaleNftCrdUpdates := tx.Table("sale_nft_crd")
	dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Where("nft_crd_dv_cd = ? AND nft_crd_grd_cd = ? AND sale_blkchn_dv_cd = ? AND sale_coin_tkn_cd = ?", SaleNftCrd.NftCrdDvCd, SaleNftCrd.NftCrdGrdCd, SaleNftCrd.SaleBlkchnDvCd, SaleNftCrd.SaleCoinTknCd)
	dbSaleNftCrdUpdates = dbSaleNftCrdUpdates.Updates(map[string]interface{}{
		"sale_cplt_qnt": SaleNftCrd.SaleCpltQnt + pchQnt,
		"moddt":         srvrTime,
	})

	// 지갑거래정보 테이블에 거래남김
	if tx := tx.Create(&wltTrscInfos); tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->Create")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if tx := tx.Create(&crdTrscDatas); tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "KlytSaleNftCrdPchReqJob-->Create")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// 구매후 갱신되어야할 회원 밸런스값 (보유밸런스 - 판매가격)
	afterBuyQnt := wltInfo.HoldCoinQnt.Sub(totalPrice)

	dbWltInfoUpdate := tx.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, SaleNftCrd.SaleCoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterBuyQnt,
		"moddt":         srvrTime,
	})

	if err := dbWltInfoUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbWltInfoUpdate.UpdateColumns", "mmb_reg_id", pMmbInfo.MmbRegId, "coin_token_code", SaleNftCrd.SaleCoinTknCd, "afterBuyQnt", afterBuyQnt.String())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// 업데이트 대상이 없는 경우 에러로 간주
	if dbWltInfoUpdate.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->dbWltInfoUpdate.UpdateColumns result", dbWltInfoUpdate.RowsAffected)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, dbWltInfoUpdate.RowsAffected)
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	// 모두 문제 없을 시 커밋
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->tx.Commit")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001100001, err.Error())
		return false, bcnmafiacommon.E001100001, bcnmafiacommon.E001100001Msg, bmlmafiadrp.KlytSaleNftCrdPchReply{}
	}

	ret.CoinTknCd = pKlytSaleNftCrdPch.CoinTknCd
	ret.CoinTknQnt = pKlytSaleNftCrdPch.CoinTknQnt
	ret.NftCrdDvCd = SaleNftCrd.NftCrdDvCd
	ret.NftCrdDvNm = SaleNftCrd.NftCrdDvNm
	ret.NftCrdGrdCd = SaleNftCrd.NftCrdGrdCd
	ret.NftCrdGrdNm = SaleNftCrd.NftCrdGrdNm
	ret.NftDestn = SaleNftCrd.NftDestn
	ret.NftNm = SaleNftCrd.NftNm
	ret.PchQnt = pKlytSaleNftCrdPch.PchQnt
	ret.SaleCoinTknCd = SaleNftCrd.SaleCoinTknCd
	ret.SaleCoinTknNm = SaleNftCrd.SaleCoinTknNm
	ret.SaleCoinTknQnt = crdPrice.String()
	ret.SaleImgUrl = SaleNftCrd.SaleImgUrl
	ret.SaleLegtDvCd = SaleNftCrd.SaleLegtDvCd
	ret.SaleLegtPrice = SaleNftCrd.SaleLegtPrice
	ret.SaleStCd = SaleNftCrd.SaleStCd
	ret.SaleStNm = SaleNftCrd.SaleStNm

	return true, "", "", ret
}

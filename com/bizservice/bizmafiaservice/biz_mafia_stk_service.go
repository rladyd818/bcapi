package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiastk "bcapi/com/bizmodels/mafia/stk"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	"bcapi/lib/utility"
	"time"

	"github.com/gochain/web3"
	"gorm.io/gorm"
)

func init() {
}

// function name :
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func stkfunctionname(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// function name : KlytNftTrscReqJob
// @Summary : 카드번호에 해당하는 카드를 스테이킹한다.
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.KlytStkReq
// @Return bool, string, string, string
func KlytStkReqJob(db *gorm.DB, pKlytGftReq *bmlmafiastk.KlytStkReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string) {

	var nftCrd dbmlmafianft.NftCrd
	dbNftCrdInfo := db.Select("nft_crd_reg_id, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_no = ?", pKlytGftReq.NftCrdNo)
	dbNftCrdInfo = dbNftCrdInfo.Scan(&nftCrd)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytStkReqJob-->Scan", err.Error())
		return false, "", ""
	}

	// 스테이킹관련 컨트랙트가 나오면 이쪽에 작업 추가되어야함

	// execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
	// 	Account:      wltAddr,
	// 	To:           smctrtAddr,
	// 	RegID:        pMmbInfo.MmbRegId,
	// 	FuncName:     "safeTransferFrom",
	// 	ContractType: "ERC1155",
	// }

	nowTime := time.Now()
	stkHist := dbmlmafiastk.MmbNftCrdStkHist{
		MmbRegId:      pMmbInfo.MmbRegId,
		NftCrdRegId:   nftCrd.NftCrdRegId,
		RegSeq:        "2",
		NftCrdStkStCd: "NF00400001",
		StkRegdt:      nowTime,
		RegTrsnId:     "",
		RlsTrsnId:     "",
		Regdt:         nowTime,
		Regr:          "KD",
	}
	dbStkHistInfo := db.Omit("stk_reledt, moddt").Create(&stkHist)
	if err := dbStkHistInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytStkReqJob-->Create", err.Error())
		return false, "", ""
	}

	return true, "", ""
}

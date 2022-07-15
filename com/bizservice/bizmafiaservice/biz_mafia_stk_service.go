package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiastk "bcapi/com/bizmodels/mafia/stk"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	"bcapi/lib/utility"
	"database/sql"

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

// function name : KlytStkReqJob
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
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	// 스테이킹관련 컨트랙트가 나오면 이쪽에 작업 추가되어야함

	// execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
	// 	Account:      wltAddr,
	// 	To:           smctrtAddr,
	// 	RegID:        pMmbInfo.MmbRegId,
	// 	FuncName:     "safeTransferFrom",
	// 	ContractType: "ERC1155",
	// }

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "KlytStkReqJob-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000001)
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	stkHist := dbmlmafiastk.MmbNftCrdStkHist{
		MmbRegId:      pMmbInfo.MmbRegId,
		NftCrdRegId:   nftCrd.NftCrdRegId,
		RegSeq:        "2",
		NftCrdStkStCd: "NF00400001",
		StkRegdt:      srvrTime,
		Regdt:         srvrTime,
		Regr:          "KD",
	}
	dbStkHistInfo := db.Omit("stk_reledt, moddt").Create(&stkHist)
	if err := dbStkHistInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytStkReqJob-->Create", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	return true, "", ""
}

// function name : KlytStkRlsReqInfo
// @Summary : 카드번호에 해당하는 카드를 스테이킹 해제한다.
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.KlytStkRls
// @Return bool, string, string, string
func KlytStkRlsReqInfo(db *gorm.DB, pKlytGftReq *bmlmafiastk.KlytStkRls, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string) {

	var nftCrd dbmlmafianft.NftCrd
	dbNftCrdInfo := db.Select("nft_crd_reg_id, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_no = ?", pKlytGftReq.NftCrdNo)
	dbNftCrdInfo = dbNftCrdInfo.Scan(&nftCrd)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytStkRlsReqInfo-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000004, err.Error())
		return false, bcnmafiacommon.E001000004, bcnmafiacommon.E001000004Msg
	}

	// 스테이킹관련 컨트랙트가 나오면 이쪽에 작업 추가되어야함

	// execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
	// 	Account:      wltAddr,
	// 	To:           smctrtAddr,
	// 	RegID:        pMmbInfo.MmbRegId,
	// 	FuncName:     "safeTransferFrom",
	// 	ContractType: "ERC1155",
	// }

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "KlytStkReqJob-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000002)
		return false, bcnmafiacommon.E001000002, bcnmafiacommon.E001000002Msg
	}

	nullTime := sql.NullTime{Time: srvrTime, Valid: true}

	stkHist := dbmlmafiastk.MmbNftCrdStkHist{
		NftCrdStkStCd: "NF00400002",
		StkReledt:     srvrTime,
		Moddt:         nullTime,
		//Modifr:        "KD",
	}

	dbStkHistInfo := db.Model(dbmlmafiastk.MmbNftCrdStkHist{}).Where("nft_crd_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", nftCrd.NftCrdRegId, pMmbInfo.MmbRegId).Updates(&stkHist)
	if err := dbStkHistInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytStkRlsReqInfo-->Updates", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000002, err.Error())
		return false, bcnmafiacommon.E001000002, bcnmafiacommon.E001000002Msg
	}

	if dbStkHistInfo.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytStkRlsReqInfo-->Updates result", "업데이트 할 데이터가 존재하지 않습니다")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000002, dbStkHistInfo.RowsAffected)
		return false, bcnmafiacommon.E001000002, bcnmafiacommon.E001000002Msg
	}

	return true, "", ""
}

// function name : StkMainInfoInqReqInfo
// @Summary : 카드번호에 해당하는 스테이킹중인 카드의 스테이킹관련 정보를 반환한다
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkMainInfoInq
// @Return bool, string, string, string, bmlmafiastk.StkMainInfoInqReply
func StkMainInfoInqReqInfo(db *gorm.DB, pStkMainInfoInq *bmlmafiastk.StkMainInfoInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiastk.StkMainInfoInqReply) {
	var ret bmlmafiastk.StkMainInfoInqReply

	todayRwrdSubQuery := db.Select("SUM(rwrd_coin_qnt)").Table("mmb_nft_crd_stk_rwrd").Where(`DATE_FORMAT(regdt, "%Y-%m-%d") = CURDATE()`)
	row := db.Select("SUM(rwrd_coin_qnt), (?)", todayRwrdSubQuery).Table("mmb_nft_crd_stk_rwrd").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "StkMainInfoInqReqInfo-->Row", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkMainInfoInqReply{}
	}

	err := row.Scan(&ret.TotRwrdTknQnt, &ret.TodyRwrdTknQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "StkMainInfoInqReqInfo-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkMainInfoInqReply{}
	}

	cntSubQuery := db.Select("nft_crd_reg_id").Table("mmb_nft_crd_stk_hist").Where("mmb_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400002'", pMmbInfo.MmbRegId).Group("nft_crd_reg_id")
	dbStkHist := db.Select("COUNT(nft_crd_reg_id) as cnt")
	dbStkHist = dbStkHist.Table("(?) as cc", cntSubQuery)
	dbStkHist = dbStkHist.Scan(&ret.StkCoinCnt)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "StkMainInfoInqReqInfo-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkMainInfoInqReply{}
	}

	return true, "", "", ret
}

// function name : StkNftListInqInfo
// @Summary : 회원이 가진 카드중에 스테이킹중인 카드 목록을 반환한다
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkNftListInq
// @Return bool, string, string, string, bmlmafiastk.StkNftListInqReply
func StkNftListInqReqInfo(db *gorm.DB, pStkNftListInq *bmlmafiastk.StkNftListInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiastk.StkNftListInqReply) {
	var ret bmlmafiastk.StkNftListInqReply

	offset := (pStkNftListInq.PageNo - 1) * pStkNftListInq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pStkNftListInq.PageNo, PageSize: pStkNftListInq.Pagerecnum, Sort: "stk_regdt ASC"}
	db.Table("mmb_nft_crd_stk_hist mncsh").Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = mncsh.nft_crd_reg_id").Joins("JOIN nft_crd_img nci ON nci.nft_crd_reg_id = mncsh.nft_crd_reg_id").Where("mmb_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001'", pMmbInfo.MmbRegId).Count(&pageInfo.TotalRows) // 조건에 부합하는 레코드 총 개수 카운팅

	dbStkHist := db.Scopes(utility.Paginate(&pageInfo))
	dbStkHist = dbStkHist.Select("nc.nft_crd_no, nci.img_phyc_path")
	dbStkHist = dbStkHist.Table("mmb_nft_crd_stk_hist mncsh")
	dbStkHist = dbStkHist.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mncsh.nft_crd_reg_id")
	dbStkHist = dbStkHist.Joins("JOIN nft_crd_img nci ON nci.nft_crd_reg_id = mncsh.nft_crd_reg_id")
	dbStkHist = dbStkHist.Where("mmb_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001'", pMmbInfo.MmbRegId)
	dbStkHist = dbStkHist.Scan(&ret.StkNftCrdList)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "StkNftListInqInfo-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000004, err.Error())
		return false, bcnmafiacommon.E001000004, bcnmafiacommon.E001000004Msg, bmlmafiastk.StkNftListInqReply{}
	}

	// null반환 방지 코드
	if ret.StkNftCrdList == nil {
		ret.StkNftCrdList = make([]bmlmafiastk.StkNftCrdList, 0)
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "StkNftListInqInfo-->ReadyForReturn", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000005, err.Error())
		return false, bcnmafiacommon.E001000005, bcnmafiacommon.E001000005Msg, bmlmafiastk.StkNftListInqReply{}
	}

	ret.PageInfo.PageInfoDtls.BefPage = pageInfo.PrevPage
	ret.PageInfo.PageInfoDtls.NextPage = pageInfo.NextPage
	ret.PageInfo.PageInfoDtls.Page = pageInfo.Page
	ret.PageInfo.PageInfoDtls.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.PageInfoDtls.TotRecCnt = pageInfo.TotalRows

	return true, "", "", ret
}

// function name : StkHistListInqReqInfo
// @Summary : 회원의 스테이킹 내역을 반환한다
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkNftListInq
// @Return bool, string, string, string, bmlmafiastk.StkHistListInqReply
func StkHistListInqReqInfo(db *gorm.DB, pStkHistListInq *bmlmafiastk.StkHistListInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiastk.StkHistListInqReply) {
	var ret bmlmafiastk.StkHistListInqReply

	offset := (pStkHistListInq.PageNo - 1) * pStkHistListInq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pStkHistListInq.PageNo, PageSize: pStkHistListInq.Pagerecnum, Sort: "regdt ASC"}
	db.Table("mmb_nft_crd_stk_rwrd mncsr").Joins("JOIN nft_crd nc ON  nc.nft_crd_reg_id = mncsr.nft_crd_reg_id").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Count(&pageInfo.TotalRows) // 조건에 부합하는 레코드 총 개수 카운팅

	dbStkHist := db.Scopes(utility.Paginate(&pageInfo))
	dbStkHist = dbStkHist.Select("mncsr.regdt, mncsr.rwrd_coin_qnt")
	dbStkHist = dbStkHist.Table("mmb_nft_crd_stk_rwrd mncsr")
	dbStkHist = dbStkHist.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mncsr.nft_crd_reg_id")
	dbStkHist = dbStkHist.Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbStkHist = dbStkHist.Scan(&ret.StkNftCrdRwrdList)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "StkHistListInqReqInfo-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000006, err.Error())
		return false, bcnmafiacommon.E001000006, bcnmafiacommon.E001000006Msg, bmlmafiastk.StkHistListInqReply{}
	}

	// null반환 방지 코드
	if ret.StkNftCrdRwrdList == nil {
		ret.StkNftCrdRwrdList = make([]bmlmafiastk.StkNftCrdRwrdList, 0)
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "StkHistListInqReqInfo-->ReadyForReturn", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E001000005, err.Error())
		return false, bcnmafiacommon.E001000005, bcnmafiacommon.E001000005Msg, bmlmafiastk.StkHistListInqReply{}
	}

	ret.PageInfo.PageInfoDtls.BefPage = pageInfo.PrevPage
	ret.PageInfo.PageInfoDtls.NextPage = pageInfo.NextPage
	ret.PageInfo.PageInfoDtls.Page = pageInfo.Page
	ret.PageInfo.PageInfoDtls.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.PageInfoDtls.TotRecCnt = pageInfo.TotalRows

	return true, "", "", ret
}

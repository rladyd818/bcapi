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
	"strings"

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
func stkfunctionname(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// KlytStkReqJob : Klaytn 스테이킹 요청
// @Summary : 카드번호에 해당하는 카드를 스테이킹한다.
// @Description :
// @Param db *gorm.DB, pKlytStkReq *bmlmafiastk.KlytStkReq
// @Return bool, string, string, string
func KlytStkReqJob(db *gorm.DB, pKlytStkReq *bmlmafiastk.KlytStkReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string) {

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var nftCrd dbmlmafianft.NftCrd
	dbNftCrdInfo := db.Select("nft_crd_reg_id, nft_tkn_id, blkchn_dv_cd")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_no = ? AND nft_crd_dv_cd = ?", pKlytStkReq.NftCrdNo, bcnmafiacommon.CardUn)
	dbNftCrdInfo = dbNftCrdInfo.Take(&nftCrd)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkReqJob-->Scan", "nft_crd_no", pKlytStkReq.NftCrdNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	// 해당 카드가 이미 스테이킹중인지 확인
	var isStk bool
	dbStkHist := db.Select("CASE COUNT(reg_seq) WHEN 0 THEN false ELSE true END as is_stk").Table("mmb_nft_crd_stk_hist").Where("nft_crd_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", nftCrd.NftCrdRegId, pMmbInfo.MmbRegId).Scan(&isStk)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkReqJob-->Scan", "nft_crd_no", pKlytStkReq.NftCrdNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	// 스테이킹중인 카드일 때
	if isStk {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkReqJob-->isStk", isStk)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001)
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	var rwrdDataCnt int64
	dbCheckRwrdHoldStat := db.Select("COUNT(*)")
	dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Table("mmb_stk_rwrd_hold_stat")
	dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknKlayMafi, nftCrd.BlkchnDvCd)
	dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Limit(1).Find(&rwrdDataCnt)
	if err := dbCheckRwrdHoldStat.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkReqJob-->dbCheckRwrdHoldStat.Find(1)")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001)
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	// 회원스테이킹보상보유현황 데이터가 없으면 생성
	if rwrdDataCnt == 0 {
		rwrdHoldStatInfo := dbmlmafiastk.MmbStkRwrdHoldStat{
			MmbRegId:    pMmbInfo.MmbRegId,
			BlkchnDvCd:  nftCrd.BlkchnDvCd,
			CoinTknCd:   bcnmafiacommon.CoinTknKlayMafi,
			TotRwrdQnt:  decimal.Zero,
			TotWitdrQnt: decimal.Zero,
			Regdt:       srvrTime,
		}

		if err := tx.Create(&rwrdHoldStatInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkReqJob-->Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001)
			return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
		}
	}

	var regSeq int64
	dbSeqInfo := db.Raw("SELECT fn_get_mmb_nft_crd_stk_hist_seq()").Scan(&regSeq)
	if err := dbSeqInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkReqJob-->dbSeqInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001)
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	stkHist := dbmlmafiastk.MmbNftCrdStkHist{
		MmbRegId:      pMmbInfo.MmbRegId,
		NftCrdRegId:   nftCrd.NftCrdRegId,
		RegSeq:        regSeq,
		NftCrdStkStCd: "NF00400001",
		StkRegdt:      srvrTime,
		Regdt:         srvrTime,
	}

	dbStkHistInfo := tx.Omit("stk_reledt, moddt").Create(&stkHist)
	if err := dbStkHistInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkReqJob-->Commit")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	return true, "", ""
}

// KlytStkRlsReqInfo : Klaytn 스테이킹 해제
// @Summary : 카드번호에 해당하는 카드를 스테이킹 해제한다.
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.KlytStkRls
// @Return bool, string, string, string
func KlytStkRlsReqInfo(db *gorm.DB, pKlytGftReq *bmlmafiastk.KlytStkRls, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string) {

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pKlytGftReq.Pin_No)
	dbMmbInfo := db.Table("mmb_info").Where("pin_no = ?", hashPinNo).Take(&bmlmafiamem.MmbInfo{})
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkRlsReqInfo-->Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000004, err.Error())
		return false, bcnmafiacommon.E001000004, bcnmafiacommon.E001000004Msg
	}

	var nftCrd dbmlmafianft.NftCrd
	dbNftCrdInfo := db.Select("nft_crd_reg_id, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_no = ?", pKlytGftReq.NftCrdNo)
	dbNftCrdInfo = dbNftCrdInfo.Take(&nftCrd)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkRlsReqInfo-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000004, err.Error())
		return false, bcnmafiacommon.E001000004, bcnmafiacommon.E001000004Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000002)
		return false, bcnmafiacommon.E001000002, bcnmafiacommon.E001000002Msg
	}

	nullTime := sql.NullTime{Time: srvrTime, Valid: true}

	stkHist := dbmlmafiastk.MmbNftCrdStkHist{
		NftCrdStkStCd: "NF00400002",
		StkReledt:     srvrTime,
		Moddt:         nullTime,
	}

	dbStkHistInfo := db.Model(dbmlmafiastk.MmbNftCrdStkHist{}).Where("nft_crd_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", nftCrd.NftCrdRegId, pMmbInfo.MmbRegId).Updates(&stkHist)
	if err := dbStkHistInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkRlsReqInfo-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000002, err.Error())
		return false, bcnmafiacommon.E001000002, bcnmafiacommon.E001000002Msg
	}

	if dbStkHistInfo.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytStkRlsReqInfo-->Updates result", "업데이트 할 데이터가 존재하지 않습니다")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000002, dbStkHistInfo.RowsAffected)
		return false, bcnmafiacommon.E001000002, bcnmafiacommon.E001000002Msg
	}

	return true, "", ""
}

// StkMainInfoInqReqInfo : 스테이킹 메인 정보 조회
// @Summary : 카드번호에 해당하는 스테이킹중인 카드의 스테이킹관련 정보를 반환한다
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkMainInfoInq
// @Return bool, string, string, string, bmlmafiastk.StkMainInfoInqReply
func StkMainInfoInqReqInfo(db *gorm.DB, pStkMainInfoInq *bmlmafiastk.StkMainInfoInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiastk.StkMainInfoInqReply) {
	var ret bmlmafiastk.StkMainInfoInqReply

	todayRwrdSubQuery := db.Select("SUM(rwrd_coin_qnt)").Table("mmb_nft_crd_stk_rwrd").Where(`DATE_FORMAT(regdt, "%Y-%m-%d") = CURDATE()`).Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	row := db.Select("IFNULL(SUM(rwrd_coin_qnt), '0'), IFNULL((?), '0')", todayRwrdSubQuery).Table("mmb_nft_crd_stk_rwrd").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkMainInfoInqReqInfo-->Row", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkMainInfoInqReply{}
	}

	err := row.Scan(&ret.TotRwrdTknQnt, &ret.TodyRwrdTknQnt)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkMainInfoInqReqInfo-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkMainInfoInqReply{}
	}

	cntSubQuery := db.Select("nft_crd_reg_id").Table("mmb_nft_crd_stk_hist").Where("mmb_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001'", pMmbInfo.MmbRegId).Group("nft_crd_reg_id")
	dbStkHist := db.Select("COUNT(nft_crd_reg_id) as cnt")
	dbStkHist = dbStkHist.Table("(?) as cc", cntSubQuery)
	dbStkHist = dbStkHist.Find(&ret.StkCoinCnt)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkMainInfoInqReqInfo-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkMainInfoInqReply{}
	}

	return true, "", "", ret
}

// StkNftListInqInfo : 스테이킹 NFT 목록 조회
// @Summary : 회원이 가진 카드중에 스테이킹중인 카드 목록을 반환한다
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkNftListInq
// @Return bool, string, string, string, bmlmafiastk.StkNftListInqReply
func StkNftListInqReqInfo(db *gorm.DB, pStkNftListInq *bmlmafiastk.StkNftListInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiastk.StkNftListInqReply) {
	var ret bmlmafiastk.StkNftListInqReply

	dbStkHist := db.Select("nc.nft_crd_no, nci.img_logic_path")
	dbStkHist = dbStkHist.Table("mmb_nft_crd_stk_hist mncsh")
	dbStkHist = dbStkHist.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mncsh.nft_crd_reg_id")
	dbStkHist = dbStkHist.Joins("JOIN nft_crd_img nci ON nci.nft_crd_reg_id = mncsh.nft_crd_reg_id")
	dbStkHist = dbStkHist.Where("mmb_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001'", pMmbInfo.MmbRegId)
	dbStkHist = dbStkHist.Scopes(utility.MblePaginate(int(pStkNftListInq.PageNo), int(pStkNftListInq.Pagerecnum), "stk_regdt"))
	dbStkHist = dbStkHist.Scan(&ret.StkNftCrdList)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkNftListInqInfo-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000004, err.Error())
		return false, bcnmafiacommon.E001000004, bcnmafiacommon.E001000004Msg, bmlmafiastk.StkNftListInqReply{}
	}

	// null반환 방지 코드
	if ret.StkNftCrdList == nil {
		ret.StkNftCrdList = make([]bmlmafiastk.StkNftCrdList, 0)
	}

	return true, "", "", ret
}

// StkHistListInqReqInfo : 스테이킹 이력 목록 조회
// @Summary : 회원의 스테이킹 내역을 반환한다
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkNftListInq
// @Return bool, string, string, string, bmlmafiastk.StkHistListInqReply
func StkHistListInqReqInfo(db *gorm.DB, pStkHistListInq *bmlmafiastk.StkHistListInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiastk.StkHistListInqReply) {
	var ret bmlmafiastk.StkHistListInqReply

	dbStkHist := db.Select("DATE_FORMAT(mncsr.regdt, '%Y.%m.%d') as regdt, mncsr.rwrd_coin_qnt")
	dbStkHist = dbStkHist.Table("mmb_nft_crd_stk_rwrd mncsr")
	dbStkHist = dbStkHist.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mncsr.nft_crd_reg_id")
	dbStkHist = dbStkHist.Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbStkHist = dbStkHist.Scopes(utility.MblePaginate(int(pStkHistListInq.PageNo), int(pStkHistListInq.Pagerecnum), "regdt DESC"))
	dbStkHist = dbStkHist.Scan(&ret.StkNftCrdRwrdList)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkHistListInqReqInfo-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkHistListInqReply{}
	}

	// null반환 방지 코드
	if ret.StkNftCrdRwrdList == nil {
		ret.StkNftCrdRwrdList = make([]bmlmafiastk.StkNftCrdRwrdList, 0)
	}

	return true, "", "", ret
}

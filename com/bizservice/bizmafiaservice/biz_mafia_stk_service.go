package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiastk "bcapi/com/bizmodels/mafia/stk"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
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

// StkMainInfoInqReqInfo_v2 : 스테이킹 메인 정보 조회 v110
// @Summary : 카드번호에 해당하는 스테이킹중인 카드의 스테이킹관련 정보를 반환한다
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkMainInfoInq
// @Return bool, string, string, string, bmlmafiastk.StkMainInfoInqReply
func StkMainInfoInqReqInfo_v2(db *gorm.DB, pStkMainInfoInq *bmlmafiastk.StkMainInfoInq_v2, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiastk.StkMainInfoInqReply_v2) {
	var ret bmlmafiastk.StkMainInfoInqReply_v2

	todayRwrdSubQuery := db.Select("SUM(rwrd_coin_qnt)").Table("mmb_nft_crd_stk_rwrd").Where(`DATE_FORMAT(regdt, "%Y-%m-%d") = CURDATE()`).Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	row := db.Select("IFNULL(SUM(rwrd_coin_qnt), '0'), IFNULL((?), '0')", todayRwrdSubQuery).Table("mmb_nft_crd_stk_rwrd").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkMainInfoInqReqInfo_v2-->Row")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkMainInfoInqReply_v2{}
	}

	err := row.Scan(&ret.TotRwrdTknQnt, &ret.TodyRwrdTknQnt)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkMainInfoInqReqInfo_v2-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkMainInfoInqReply_v2{}
	}

	cntSubQuery := db.Select("nft_crd_reg_id").Table("mmb_nft_crd_stk_hist").Where("mmb_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001'", pMmbInfo.MmbRegId).Group("nft_crd_reg_id")
	dbStkHist := db.Select("COUNT(nft_crd_reg_id) as cnt")
	dbStkHist = dbStkHist.Table("(?) as cc", cntSubQuery)
	dbStkHist = dbStkHist.Find(&ret.StkCoinCnt)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkMainInfoInqReqInfo_v2-->Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkMainInfoInqReply_v2{}
	}

	dbStkList := db.Select("nc.nft_crd_no, nci.img_logic_path")
	dbStkList = dbStkList.Table("mmb_nft_crd_stk_hist mncsh")
	dbStkList = dbStkList.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mncsh.nft_crd_reg_id")
	dbStkList = dbStkList.Joins("JOIN nft_crd_img nci ON nci.nft_crd_reg_id = mncsh.nft_crd_reg_id")
	dbStkList = dbStkList.Where("mmb_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001'", pMmbInfo.MmbRegId)
	dbStkList = dbStkList.Scopes(utility.MblePaginate(int(pStkMainInfoInq.PageNo), int(pStkMainInfoInq.Pagerecnum), "stk_regdt"))
	dbStkList = dbStkList.Scan(&ret.StkNftCrdList)
	if err := dbStkList.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkMainInfoInqReqInfo_v2-->dbStkList.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000004, err.Error())
		return false, bcnmafiacommon.E001000004, bcnmafiacommon.E001000004Msg, bmlmafiastk.StkMainInfoInqReply_v2{}
	}

	// null반환 방지 코드
	if ret.StkNftCrdList == nil {
		ret.StkNftCrdList = make([]bmlmafiastk.StkNftCrdList, 0)
	}

	dbCartStkList := db.Select(`
		cn.cart_nft_no,
		cn.cart_nft_nm,
		cni.file_logic_path as cart_nft_img_url,
		cnk.nft_kind_nm as cart_nft_kind_nm,
		cnkif.file_phyc_path as cart_nft_kind_img_url,
		cnc.nft_ctgr_nm as cart_nft_ctgr_nm,
		cncif.file_phyc_path as cart_nft_ctgr_img_url
	`)
	dbCartStkList = dbCartStkList.Table("mmb_cart_nft_stk_hist mcnsh")
	dbCartStkList = dbCartStkList.Joins("JOIN cart_nft cn ON cn.cart_nft_reg_id = mcnsh.cart_nft_reg_id")
	dbCartStkList = dbCartStkList.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartStkList = dbCartStkList.Joins("JOIN cart_nft_ctgr cnc ON cnc.cart_reg_id = cn.cart_reg_id")
	dbCartStkList = dbCartStkList.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartStkList = dbCartStkList.Joins("LEFT OUTER JOIN cart_nft_ctgr_img_file cncif ON cncif.cart_nft_ctgr_reg_id = cnc.cart_nft_ctgr_reg_id")
	dbCartStkList = dbCartStkList.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbCartStkList = dbCartStkList.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbCartStkList = dbCartStkList.Where("mmb_reg_id = ? AND nft_stk_st_cd = 'NF00400001' AND cncm.cart_nft_reg_id = cn.cart_nft_reg_id AND cncm.cart_nft_ctgr_reg_id = cnc.cart_nft_ctgr_reg_id", pMmbInfo.MmbRegId)
	dbCartStkList = dbCartStkList.Scopes(utility.MblePaginate(int(pStkMainInfoInq.PageNo), int(pStkMainInfoInq.Pagerecnum), "stk_regdt"))
	dbCartStkList = dbCartStkList.Scan(&ret.StkCartNftList)
	if err := dbCartStkList.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkMainInfoInqReqInfo_v2-->dbCartStkList.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000004, err.Error())
		return false, bcnmafiacommon.E001000004, bcnmafiacommon.E001000004Msg, bmlmafiastk.StkMainInfoInqReply_v2{}
	}

	// null반환 방지 코드
	if ret.StkCartNftList == nil {
		ret.StkCartNftList = make([]bmlmafiastk.StkCartNft, 0)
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

// StkRwrdWitdrInfoInq : 스테이킹 보상 인출 정보 조회(스테이킹 보상 인출 가능 수량)
// @Summary : Mafia_019-2
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkNftListInq
// @Return bool, string, string, string, bmlmafiastk.StkHistListInqReply
func StkRwrdWitdrInfoInq(db *gorm.DB, pRequest *bmlmafiastk.StkRwrdWitdrInfoReq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiastk.StkRwrdWitdrInfoReply) {
	var (
		resp bmlmafiastk.StkRwrdWitdrInfoReply // 회신정보

		rwrdQntSum  decimal.Decimal // 보상수량합계
		witdrQntSum decimal.Decimal // 인출수량합계
		totRwrdQnt  decimal.Decimal // 총 보상 수량
		totWitdrQnt decimal.Decimal // 총 인출 수량

		witdrPosbQnt decimal.Decimal // 인출 가능 수량
	)

	// 보상 합계
	d1 := db.Select("IFNULL(SUM(rwrd_coin_qnt), '0')").Table("mmb_nft_crd_stk_rwrd").Where("mmb_reg_id = ? AND stk_rwrd_st_cd = ? AND rwrd_blkchn_dv_cd = ? AND rwrd_coin_tkn_cd = ?", pMmbInfo.MmbRegId, "NF01200001", "BC00100001", "BC00200003")
	if err := d1.Find(&rwrdQntSum).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdrInfoInq-->rwrdQntSum-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000006, err.Error())
		return false, bcnmafiacommon.E001000005, bcnmafiacommon.E001000005Msg, bmlmafiastk.StkRwrdWitdrInfoReply{}
	}

	// 인출 합계
	d2 := db.Select("IFNULL(SUM(witdr_coin_tkn_qnt), '0')").Table("mmb_stk_rwrd_witdr").Where("mmb_reg_id = ? AND stk_rwrd_witdr_st_cd = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, "NF02100004", "BC00100001", "BC00200003")
	if err := d2.Find(&witdrQntSum).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdrInfoInq-->witdrQntSum-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000007, err.Error())
		return false, bcnmafiacommon.E001000005, bcnmafiacommon.E001000005Msg, bmlmafiastk.StkRwrdWitdrInfoReply{}
	}

	// 총 보상 수량
	d3 := db.Select("IFNULL(tot_rwrd_qnt, '0')").Table("mmb_stk_rwrd_hold_stat").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, "BC00100001", "BC00200003")
	if err := d3.Find(&totRwrdQnt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdrInfoInq-->totRwrdQnt-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000008, err.Error())
		return false, bcnmafiacommon.E001000005, bcnmafiacommon.E001000005Msg, bmlmafiastk.StkRwrdWitdrInfoReply{}
	}

	// 총 인출 수량
	d4 := db.Select("IFNULL(tot_witdr_qnt, '0')").Table("mmb_stk_rwrd_hold_stat").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, "BC00100001", "BC00200003")
	if err := d4.Find(&totWitdrQnt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdrInfoInq-->totWitdrQnt-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000009, err.Error())
		return false, bcnmafiacommon.E001000005, bcnmafiacommon.E001000005Msg, bmlmafiastk.StkRwrdWitdrInfoReply{}
	}

	// 합계 == 총 수량이 같을 때 '총보상수량 - 총인출수량'
	if (totRwrdQnt.Cmp(rwrdQntSum) == 0) && (totWitdrQnt.Cmp(witdrQntSum) == 0) {
		witdrPosbQnt = totRwrdQnt.Sub(totWitdrQnt)

		resp.WitdrPosbCoinTknQnt = witdrPosbQnt
	} else {

		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdrInfoInq-->tot != Sum")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000010)
		return false, bcnmafiacommon.E001000005, bcnmafiacommon.E001000005Msg, bmlmafiastk.StkRwrdWitdrInfoReply{}
	}

	return true, "", "", resp
}

// StkRwrdWitdr : 스테이킹 보상 인출
// @Summary : Mafia_019-2
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkNftListInq
// @Return bool, string, string, string, bmlmafiastk.StkHistListInqReply
func StkRwrdWitdr(db *gorm.DB, pRequest *bmlmafiastk.StkRwrdWitdrReqInfo, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {

	var (
		maxSeq       int64
		totRwrdQnt   decimal.Decimal // 총 보상 수량
		totWitdrQnt  decimal.Decimal // 총 지급 수량
		witdrPosbQnt decimal.Decimal // 인출 가능 수량
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// pin_no 체크
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pRequest.Pin_No)

	// pin체크
	var mmbRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_reg_id = ? AND pin_no = ?", pMmbInfo.MmbRegId, hashPinNo).Take(&mmbRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001100007, err.Error())
		return false, bcnmafiacommon.E001100007, bcnmafiacommon.E001100007Msg
	}

	// 마지막 인출 시퀀스 정보
	d3 := db.Select(`IFNULL(MAX(rwrd_witdr_seq), 0)`).Table(`mmb_stk_rwrd_witdr`).Where(`mmb_reg_id = ? AND stk_rwrd_witdr_st_cd = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?`, pMmbInfo.MmbRegId, "NF02100004", "BC00100001", "BC00200003")
	if err := d3.Find(&maxSeq).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->Find-->maxSeq", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000012, err.Error())
		return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
	}

	// 총 보상 수량
	d4 := db.Select("tot_rwrd_qnt").Table("mmb_stk_rwrd_hold_stat").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, "BC00100001", "BC00200003")
	if err := d4.Find(&totRwrdQnt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->totRwrdQnt-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000008, err.Error())
		return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
	}

	// 총 인출 수량
	d5 := db.Select("tot_witdr_qnt").Table("mmb_stk_rwrd_hold_stat").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, "BC00100001", "BC00200003")
	if err := d5.Find(&totWitdrQnt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->totWitdrQnt-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000009, err.Error())
		return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
	}

	// 인출요청코인토큰수량 파싱
	witdrReqCoinTknQnt, err := decimal.NewFromString(pRequest.WitdrReqCoinTknQnt)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->totWitdrQnt-->Parse", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000021, err.Error())
		return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
	}

	// 인출가능토큰수량
	witdrPosbQnt = totRwrdQnt.Sub(totWitdrQnt)

	// 인출가능토큰수량 >= 인출요청코인토큰수량 인 경우에만 인출가능
	if (witdrPosbQnt.Cmp(witdrReqCoinTknQnt) == 0) || (witdrPosbQnt.Cmp(witdrReqCoinTknQnt) == 1) {

		var wltInfo dbmlmafiawlt.MmbWlt
		dbMmbWltInfo := db.Select(`
			wlt_addr,
			blkchn_dv_cd,
			coin_tkn_cd,
			wlt_nm,
			wlt_st_cd,
			prvkey_file_path,
			wlt_psw,
			hold_coin_qnt,
			biz_wlt_reg_id,
			wlt_reg_seq
		`)
		dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
		dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ? AND mmb_reg_id = ? AND wlt_st_cd = ?", bcnmafiacommon.CoinTknKlayMafi, pMmbInfo.MmbRegId, bcnmafiacommon.WltStatusUse)
		dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
		if err := dbMmbWltInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->dbMmbWltInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000021, err.Error())
			return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
		}

		// 인출자 회원 지갑 이력 생성
		mmbWltHist := dbmlmafiawlt.MmbWltHist{
			LogCredt:       srvrTime,
			MmbRegId:       pMmbInfo.MmbRegId,
			WltRegSeq:      wltInfo.WltRegSeq,
			BlkchnDvCd:     wltInfo.BlkchnDvCd,
			CoinTknCd:      wltInfo.CoinTknCd,
			WltNm:          wltInfo.WltNm,
			WltStCd:        wltInfo.WltStCd,
			PrvkeyFilePath: wltInfo.PrvkeyFilePath,
			WltAddr:        wltInfo.WltAddr,
			WltPsw:         wltInfo.WltPsw,
			HoldCoinQnt:    wltInfo.HoldCoinQnt,
			BizWltRegId:    wltInfo.BizWltRegId,
			WltHistDvCd:    "WL00800005",
			Regdt:          srvrTime,
			Regr:           "",
		}

		if err := db.Create(&mmbWltHist).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->db.Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000021, err.Error())
			return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
		}

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		srvrTime2, _ := utility.GetSrvrTime(db)
		// 회원 스테이킹 보상 인출 정보 생성
		d1 := dbmlmafiastk.MmbStkRwrdWitdr{
			MmbRegId:         pMmbInfo.MmbRegId,
			RwrdWitdrSeq:     maxSeq + 1,
			StkRwrdWitdrStCd: "NF02100004",
			BlkchnDvCd:       bcnmafiacommon.ChainKlaytn,
			CoinTknCd:        "BC00200003",
			WitdrCoinTknQnt:  witdrReqCoinTknQnt,
			WitdrReqdt:       srvrTime,
			WitdrCpldt:       srvrTime2,
		}

		if err := tx.Create(&d1).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->Create-->MmbStkRwrdWitdrInfo", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000013, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
		}

		// 기존 총인출수량에서 새로인출한 수량만큼 더해서 업데이트
		d2 := tx.Table("mmb_stk_rwrd_hold_stat").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, "BC00100001", "BC00200003")
		err := d2.Updates(map[string]interface{}{
			"tot_witdr_qnt": totWitdrQnt.Add(witdrReqCoinTknQnt),
			"moddt":         srvrTime,          // 수정일
			"modifr":        pMmbInfo.MmbRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->mmbstkRwrdHoldStat-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000014, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
		}

		// 마지막으로 지갑에 있던 토큰 수량
		var mmbWlt dbmlmafiawlt.MmbWlt

		d3 := tx.Select("hold_coin_qnt, wlt_reg_seq, blkchn_dv_cd, coin_tkn_cd, wlt_addr").Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ? AND wlt_st_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.ChainKlaytn, bcnmafiacommon.CoinTknKlayMafi, bcnmafiacommon.WltStatusUse)
		if err = d3.Take(&mmbWlt).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->baseTknQnt-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000018, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
		}

		// 지갑에 있던 토큰갯수에 인출한 수량을 더함
		d4 = tx.Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, mmbWlt.BlkchnDvCd, mmbWlt.CoinTknCd)
		err = d4.Updates(map[string]interface{}{
			"hold_coin_qnt": mmbWlt.HoldCoinQnt.Add(witdrReqCoinTknQnt),
			"moddt":         srvrTime,          // 수정일
			"modifr":        pMmbInfo.MmbRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->mmbWltTokenQnt-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000019, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
		}

		// 스마트컨트랙트 주소
		var smctrtAddr string
		dbSmctrtAddr := tx.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300006' AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = ?", bcnmafiacommon.ChainKlaytn).Take(&smctrtAddr)
		if err := dbSmctrtAddr.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlayMafiWdrw-->dbSmctrtAddr.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
		}

		// 회원 스테이킹 보상 인출 정보 생성
		d5 := dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:     utility.MakeBizID("T", 5),
			InoutDvCd:     "CM00600001",
			BlkchnDvCd:    mmbWlt.BlkchnDvCd,
			CoinTknCd:     mmbWlt.CoinTknCd,
			WltTrscDvCd:   "WL00700003",
			TrmsDvCd:      bcnmafiacommon.SendTypeToken,
			TrmsStCd:      bcnmafiacommon.TxStatusS,
			WdrwMmbRegId:  "",
			WdrwWltAddr:   "",
			RcvMmbRegId:   pMmbInfo.MmbRegId,
			RcvWltAddr:    mmbWlt.WltAddr,
			SmctrtAddr:    smctrtAddr,
			TrmsCoin:      witdrReqCoinTknQnt,
			TrmsCoinComm:  decimal.Zero,
			TrsnId:        "",
			TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
			WltTrscNo:     utility.MakeBizNumber("W", 19),
			MmbRegId:      pMmbInfo.MmbRegId,
			WltRegSeq:     mmbWlt.WltRegSeq,
			PlfrmTrmsComm: decimal.Zero,
		}

		if err := tx.Create(&d5).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->MmbWltTrscInfo-->Create", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000013, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr->Commit Error", txErr.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdr-->witdrPosbQnt < witdrReqCoinTknQnt")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000015)
		return false, bcnmafiacommon.E001000015, bcnmafiacommon.E001000015Msg
	}

	return true, "", ""
}

// StkRwrdWitdrPtclInq : 스테이킹 보상 인출 내역 조회
// @Summary : Mafia_019-1
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkNftListInq
// @Return bool, string, string, string, bmlmafiastk.StkHistListInqReply
func StkRwrdWitdrPtclInq(db *gorm.DB, pRequest *bmlmafiastk.StkRwrdWitdrPtclReq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiastk.StkRwrdWitdrPtclReply) {
	var resp bmlmafiastk.StkRwrdWitdrPtclReply

	d1 := db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "rwrd_witdr_seq DESC"))
	d1 = d1.Select("witdr_reqdt, witdr_cpldt, witdr_coin_tkn_qnt")
	d1 = d1.Table("mmb_stk_rwrd_witdr")
	d1 = d1.Where("mmb_reg_id = ? AND stk_rwrd_witdr_st_cd = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, "NF02100004", "BC00100001", "BC00200003")
	if err := d1.Scan(&resp.RwrdWitdrPtclList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkRwrdWitdrPtclInq-->RwrdWitdrPtclList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000016, err.Error())
		return false, bcnmafiacommon.E001000016, bcnmafiacommon.E001000016Msg, resp
	}

	// null반환 방지 코드
	if resp.RwrdWitdrPtclList == nil {
		resp.RwrdWitdrPtclList = make([]bmlmafiastk.RwrdWitdrPtclList, 0)
	}

	return true, "", "", resp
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

// StkHistListInqReqInfo_v2 : 스테이킹 이력 목록 조회 v110
// @Summary : 회원의 스테이킹 내역을 반환한다
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafiastk.StkNftListInq
// @Return bool, string, string, string, bmlmafiastk.StkHistListInqReply
func StkHistListInqReqInfo_v2(db *gorm.DB, pStkHistListInq *bmlmafiastk.StkHistListInq_v2, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiastk.StkHistListInqReply_v2) {
	var ret bmlmafiastk.StkHistListInqReply_v2

	// 카드 정보
	nftCrdTx := db.Select(`
		nc.nft_crd_nm,
		nc.nft_crd_destn,
		nci.img_logic_path as nft_crd_img_url,
		nc.nft_crd_dv_cd,
		nc.nft_crd_grd_cd,
		nc.nft_crd_aflt_cd
	`)
	nftCrdTx = nftCrdTx.Table("nft_crd nc")
	nftCrdTx = nftCrdTx.Joins("JOIN mmb_info mi ON nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	nftCrdTx = nftCrdTx.Where("nft_crd_no = ? AND mmb_reg_id = ?", pStkHistListInq.NftCrdNo, pMmbInfo.MmbRegId)
	nftCrdTx = nftCrdTx.Limit(1).Find(&ret)
	if err := nftCrdTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkHistListInqReqInfo_v2-->nftCrdTx.Find", "card_number", pStkHistListInq.NftCrdNo, "member_number", pStkHistListInq.MmbNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafiastk.StkHistListInqReply_v2{}
	}

	// 해당 카드의 스테이킹 이력
	dbStkHist := db.Select("DATE_FORMAT(mncsr.regdt, '%Y.%m.%d') as regdt, mncsr.rwrd_coin_qnt")
	dbStkHist = dbStkHist.Table("mmb_nft_crd_stk_rwrd mncsr")
	dbStkHist = dbStkHist.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mncsr.nft_crd_reg_id")
	dbStkHist = dbStkHist.Where("mmb_reg_id = ? AND nc.nft_crd_no = ?", pMmbInfo.MmbRegId, pStkHistListInq.NftCrdNo)
	dbStkHist = dbStkHist.Scopes(utility.MblePaginate(int(pStkHistListInq.PageNo), int(pStkHistListInq.Pagerecnum), "regdt DESC"))
	dbStkHist = dbStkHist.Scan(&ret.StkNftCrdRwrdList)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkHistListInqReqInfo_v2-->dbStkHist.Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.StkHistListInqReply_v2{}
	}

	// null반환 방지 코드
	if ret.StkNftCrdRwrdList == nil {
		ret.StkNftCrdRwrdList = make([]bmlmafiastk.StkNftCrdRwrdList, 0)
	}

	return true, "", "", ret
}

// CartNftStkReqJob : 카르텔 NFT 스테이킹 요청 작업
// @Summary : 카르텔 NFT 스테이킹 요청 작업
// @Description :
// @Param db *gorm.DB, pCartNftStkReq *bmlmafiastk.CartNftStkReq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, string
func CartNftStkReqJob(db *gorm.DB, pCartNftStkReq *bmlmafiastk.CartNftStkReq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var cartNft dbmlmafiacart.CartNft
	dbCartNftInfo := db.Select("cart_nft_reg_id, nft_tkn_id, blkchn_dv_cd")
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft")
	dbCartNftInfo = dbCartNftInfo.Where("cart_nft_no = ?", pCartNftStkReq.CartNftNo)
	dbCartNftInfo = dbCartNftInfo.Take(&cartNft)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkReqJob-->dbCartNftInfo.Take", "cart_nft_no", pCartNftStkReq.CartNftNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	// 해당 카드가 이미 스테이킹중인지 확인
	var isStk bool
	dbStkHist := db.Select("CASE COUNT(reg_seq) WHEN 0 THEN false ELSE true END as is_stk").Table("mmb_cart_nft_stk_hist").Where("cart_nft_reg_id = ? AND nft_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", cartNft.CartNftRegId, pMmbInfo.MmbRegId).Scan(&isStk)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkReqJob-->dbStkHist.Scan", "cart_nft_no", pCartNftStkReq.CartNftNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	// 스테이킹중인 카드일 때
	if isStk {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkReqJob-->isStk", isStk)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001)
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	var rwrdDataCnt int64
	dbCheckRwrdHoldStat := db.Select("COUNT(*)")
	dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Table("mmb_stk_rwrd_hold_stat")
	dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknKlayMafi, cartNft.BlkchnDvCd)
	dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Limit(1).Find(&rwrdDataCnt)
	if err := dbCheckRwrdHoldStat.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkReqJob-->dbCheckRwrdHoldStat.Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, errMsg)
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	// 회원스테이킹보상보유현황 데이터가 없으면 생성
	if rwrdDataCnt == 0 {
		rwrdHoldStatInfo := dbmlmafiastk.MmbStkRwrdHoldStat{
			MmbRegId:    pMmbInfo.MmbRegId,
			BlkchnDvCd:  cartNft.BlkchnDvCd,
			CoinTknCd:   bcnmafiacommon.CoinTknKlayMafi,
			TotRwrdQnt:  decimal.Zero,
			TotWitdrQnt: decimal.Zero,
			Regdt:       srvrTime,
		}

		if err := tx.Create(&rwrdHoldStatInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkReqJob-->Create")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001)
			return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
		}
	}

	// 이 부분 db procedures 함수 추가 필요함
	var regSeq int64
	dbSeqInfo := db.Raw("SELECT fn_get_mmb_cart_nft_stk_hist_seq()").Scan(&regSeq)
	if err := dbSeqInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkReqJob-->dbSeqInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001)
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	stkHist := dbmlmafiastk.MmbCartNftStkHist{
		MmbRegId:     pMmbInfo.MmbRegId,
		CartNftRegId: cartNft.CartNftRegId,
		RegSeq:       regSeq,
		NftStkStCd:   "NF00400001",
		StkRegdt:     srvrTime,
		Regdt:        srvrTime,
	}

	dbStkHistInfo := tx.Omit("stk_reledt, moddt").Create(&stkHist)
	if err := dbStkHistInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkReqJob-->Commit")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000001, err.Error())
		return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
	}

	return true, "", ""
}

// CartNftStkRlsReqInfo : 카르텔 NFT 스테이킹 해제 요청 정보
// @Summary : 카르텔 NFT 스테이킹 해제 요청 정보
// @Description :
// @Param db *gorm.DB, pCartNftStkRls *bmlmafiastk.CartNftStkRls, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, string
func CartNftStkRlsReqInfo(db *gorm.DB, pCartNftStkRls *bmlmafiastk.CartNftStkRls, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartNftStkRls.Pin_No)
	dbMmbInfo := db.Table("mmb_info").Where("pin_no = ?", hashPinNo).Take(&bmlmafiamem.MmbInfo{})
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkRlsReqInfo-->dbMmbInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000004, err.Error())
		return false, bcnmafiacommon.E001000004, bcnmafiacommon.E001000004Msg
	}

	var cartNft dbmlmafiacart.CartNft
	dbCartNftInfo := db.Select("cart_nft_reg_id, nft_tkn_id")
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft")
	dbCartNftInfo = dbCartNftInfo.Where("cart_nft_no = ?", pCartNftStkRls.CartNftNo)
	dbCartNftInfo = dbCartNftInfo.Take(&cartNft)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkRlsReqInfo-->dbCartNftInfo.Take", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000004, err.Error())
		return false, bcnmafiacommon.E001000004, bcnmafiacommon.E001000004Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkRlsReqInfo-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000002)
		return false, bcnmafiacommon.E001000002, bcnmafiacommon.E001000002Msg
	}

	stkHist := dbmlmafiastk.MmbCartNftStkHist{
		NftStkStCd: "NF00400002",
		StkReledt:  srvrTime,
		Moddt:      sql.NullTime{Time: srvrTime, Valid: true},
	}

	dbStkHistInfo := db.Model(dbmlmafiastk.MmbCartNftStkHist{}).Where("cart_nft_reg_id = ? AND nft_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", cartNft.CartNftRegId, pMmbInfo.MmbRegId).Updates(&stkHist)
	if err := dbStkHistInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkRlsReqInfo-->Updates")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000002, err.Error())
		return false, bcnmafiacommon.E001000002, bcnmafiacommon.E001000002Msg
	}

	if dbStkHistInfo.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkRlsReqInfo-->Updates result", "업데이트 할 데이터가 존재하지 않습니다")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000002, dbStkHistInfo.RowsAffected)
		return false, bcnmafiacommon.E001000002, bcnmafiacommon.E001000002Msg
	}

	return true, "", ""
}

// CartNftStkHistListInqReqInfo : 카르텔 NFT 스테이킹 내역 목록 조회
// @Summary : 회원의 카르텔 NFT 스테이킹 내역을 반환한다
// @Description :
// @Param db *gorm.DB, pCartNftStkPtclListInq *bmlmafiastk.CartNftStkPtclListInq, pMmbInfo bmlmafiamem.MmbInfo
// @Return bool, string, string, bmlmafiastk.CartNftStkPtclListInqReply
func CartNftStkHistListInqReqInfo(db *gorm.DB, pCartNftStkPtclListInq *bmlmafiastk.CartNftStkPtclListInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiastk.CartNftStkPtclListInqReply) {
	var ret bmlmafiastk.CartNftStkPtclListInqReply

	// 카르텔 NFT 정보
	dbCartNftInfo := db.Select(`
		cn.cart_nft_no,
		cn.cart_nft_nm,
		cni.file_logic_path as cart_nft_img_url,
		cn.cart_nft_destn,
		cnk.nft_kind_nm as cart_nft_kind_nm,
		cnkif.file_phyc_path as cart_nft_kind_img_url,
		cnc.nft_ctgr_nm as cart_nft_ctgr_nm,
		cncif.file_phyc_path as cart_nft_ctgr_img_url
	`)
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft cn")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_ctgr cnc ON cnc.cart_reg_id = cn.cart_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_img_file cncif ON cncif.cart_nft_ctgr_reg_id = cnc.cart_nft_ctgr_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Where("cn.cur_ownr_mmb_reg_id = ? AND cncm.cart_nft_reg_id = cn.cart_nft_reg_id AND cncm.cart_nft_ctgr_reg_id = cnc.cart_nft_ctgr_reg_id", pMmbInfo.MmbRegId)
	dbCartNftInfo = dbCartNftInfo.Where("cart_nft_no = ?", pCartNftStkPtclListInq.CartNftNo)
	dbCartNftInfo = dbCartNftInfo.Take(&ret)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkHistListInqReqInfo-->dbCartNftInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.CartNftStkPtclListInqReply{}
	}

	// 해당 NFT의 스테이킹 보상 내역
	dbStkRwrdInfo := db.Select("DATE_FORMAT(mcnsr.regdt, '%Y.%m.%d') as rwrd_dtm, mcnsr.rwrd_coin_qnt as rwrd_tkn_qnt")
	dbStkRwrdInfo = dbStkRwrdInfo.Table("mmb_cart_nft_stk_rwrd mcnsr")
	dbStkRwrdInfo = dbStkRwrdInfo.Joins("JOIN cart_nft cn ON cn.cart_nft_reg_id = mcnsr.cart_nft_reg_id")
	dbStkRwrdInfo = dbStkRwrdInfo.Where("mmb_reg_id = ? AND cn.cart_nft_no = ?", pMmbInfo.MmbRegId, pCartNftStkPtclListInq.CartNftNo)
	dbStkRwrdInfo = dbStkRwrdInfo.Scopes(utility.MblePaginate(int(pCartNftStkPtclListInq.PageNo), int(pCartNftStkPtclListInq.Pagerecnum), "mcnsr.regdt DESC"))
	dbStkRwrdInfo = dbStkRwrdInfo.Scan(&ret.StkCartNftRwrdList)
	if err := dbStkRwrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkHistListInqReqInfo-->dbStkRwrdInfo.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.CartNftStkPtclListInqReply{}
	}

	// null반환 방지 코드
	if ret.StkCartNftRwrdList == nil {
		ret.StkCartNftRwrdList = make([]bmlmafiastk.StkCartNftRwrd, 0)
	}

	return true, "", "", ret
}

// // CartNftStkMainInfoInqReqInfo : 카르텔 NFT 스테이킹 메인 정보 조회
// // @Summary : 카드번호에 해당하는 스테이킹중인 카드의 스테이킹관련 정보를 반환한다
// // @Description :
// // @Param db *gorm.DB, pCartNftStkMainInfoInq *bmlmafiastk.CartNftStkMainInfoInq
// // @Return bool, string, string, string, bmlmafiastk.StkMainInfoInqReply
// func CartNftStkMainInfoInqReqInfo(db *gorm.DB, pCartNftStkMainInfoInq *bmlmafiastk.CartNftStkMainInfoInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafiastk.CartNftStkMainInfoInqReply) {
// 	var ret bmlmafiastk.CartNftStkMainInfoInqReply

// 	todayRwrdSubQuery := db.Select("SUM(rwrd_coin_qnt)").Table("mmb_nft_crd_stk_rwrd").Where(`DATE_FORMAT(regdt, "%Y-%m-%d") = CURDATE()`).Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
// 	row := db.Select("IFNULL(SUM(rwrd_coin_qnt), '0'), IFNULL((?), '0')", todayRwrdSubQuery).Table("mmb_nft_crd_stk_rwrd").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Row()
// 	if err := row.Err(); err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkMainInfoInqReqInfo-->Row")
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
// 		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.CartNftStkMainInfoInqReply{}
// 	}

// 	err := row.Scan(&ret.TotRwrdTknQnt, &ret.TodyRwrdTknQnt)
// 	if err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkMainInfoInqReqInfo-->Scan")
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
// 		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.CartNftStkMainInfoInqReply{}
// 	}

// 	cntSubQuery := db.Select("cart_nft_reg_id").Table("mmb_cart_nft_stk_hist").Where("mmb_reg_id = ? AND nft_stk_st_cd = 'NF00400001'", pMmbInfo.MmbRegId).Group("cart_nft_reg_id")
// 	dbStkHist := db.Select("COUNT(cart_nft_reg_id) as cnt")
// 	dbStkHist = dbStkHist.Table("(?) as cc", cntSubQuery)
// 	dbStkHist = dbStkHist.Find(&ret.StkCoinCnt)
// 	if err := dbStkHist.Error; err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftStkMainInfoInqReqInfo-->Scan")
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000003, err.Error())
// 		return false, bcnmafiacommon.E001000003, bcnmafiacommon.E001000003Msg, bmlmafiastk.CartNftStkMainInfoInqReply{}
// 	}

// 	dbStkList := db.Select(`
// 		cn.cart_nft_no,
// 		cn.cart_nft_nm,
// 		cni.file_logic_path as cart_nft_img_url,
// 		cnk.nft_kind_nm as cart_nft_kind_nm,
// 		cnkif.file_phyc_path as cart_nft_kind_img_url,
// 		cnc.nft_ctgr_nm as cart_nft_ctgr_nm,
// 		cncif.file_phyc_path as cart_nft_ctgr_img_url
// 	`)
// 	dbStkList = dbStkList.Table("mmb_cart_nft_stk_hist mcnsh")
// 	dbStkList = dbStkList.Joins("JOIN cart_nft cn ON cn.cart_nft_reg_id = mcnsh.cart_nft_reg_id")
// 	dbStkList = dbStkList.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
// 	dbStkList = dbStkList.Joins("JOIN cart_nft_ctgr cnc ON cnc.cart_reg_id = cn.cart_reg_id")
// 	dbStkList = dbStkList.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
// 	dbStkList = dbStkList.Joins("LEFT OUTER JOIN cart_nft_ctgr_img_file cncif ON cncif.cart_nft_ctgr_reg_id = cnc.cart_nft_ctgr_reg_id")
// 	dbStkList = dbStkList.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
// 	dbStkList = dbStkList.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
// 	dbStkList = dbStkList.Where("mmb_reg_id = ? AND nft_stk_st_cd = 'NF00400001' AND cncm.cart_nft_reg_id = cn.cart_nft_reg_id AND cncm.cart_nft_ctgr_reg_id = cnc.cart_nft_ctgr_reg_id", pMmbInfo.MmbRegId)
// 	dbStkList = dbStkList.Scopes(utility.MblePaginate(int(pCartNftStkMainInfoInq.PageNo), int(pCartNftStkMainInfoInq.Pagerecnum), "stk_regdt"))
// 	dbStkList = dbStkList.Scan(&ret.StkCartNftList)
// 	if err := dbStkList.Error; err != nil {
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkMainInfoInqReqInfo_v2-->Scan")
// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000004, err.Error())
// 		return false, bcnmafiacommon.E001000004, bcnmafiacommon.E001000004Msg, bmlmafiastk.CartNftStkMainInfoInqReply{}
// 	}

// 	// null반환 방지 코드
// 	if ret.StkCartNftList == nil {
// 		ret.StkCartNftList = make([]bmlmafiastk.StkCartNft, 0)
// 	}

// 	return true, "", "", ret
// }

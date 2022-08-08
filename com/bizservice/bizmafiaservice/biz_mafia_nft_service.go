package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafianft "bcapi/com/bizmodels/mafia/nft"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"context"
	"fmt"
	"math/big"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func init() {
}

// function name :
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func nftfunctionname(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// KlytAddrInfoInqReqInfo : Klaytn 주소 정보 조회
// @Summary : db에서 회원등록id에 해당하는 지갑주소를 가져온다.
// @Description :
// @Param db *gorm.DB, pKlytAddrInfoInq *bmlmafiawlt.KlytAddrInfoInq
// @Return bool, string, string, string, bmlmafiawlt.KlytAddrInfoInqReply
func KlytAddrInfoInqReqInfo(db *gorm.DB, pKlytAddrInfoInq *bmlmafianft.KlytAddrInfoInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafianft.KlytAddrInfoInqReply) {

	var ret bmlmafianft.KlytAddrInfoInqReply
	dbWltAddrtx := db.Select("wlt_addr")
	dbWltAddrtx = dbWltAddrtx.Table("mmb_wlt")
	dbWltAddrtx = dbWltAddrtx.Where(`mmb_reg_id = ? AND blkchn_dv_cd = ? AND wlt_st_cd = ?`, pMmbInfo.MmbRegId, pKlytAddrInfoInq.BlkchnDvCd, "WL00100001")
	if tx := dbWltAddrtx.Find(&ret); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytAddrInfoInqReqInfo-->Find", tx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, tx.Error.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafianft.KlytAddrInfoInqReply{}
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytAddrInfoInqReqInfo-->Find result", "cannot found wlt_addr")
		return true, "", "", bmlmafianft.KlytAddrInfoInqReply{}
	}

	ret.WltAddr = "0x" + ret.WltAddr

	return true, "", "", ret
}

// KlytMafNftDtlsInfoInqReqInfo : Klaytn 마피아 NFT 상세 정보 조회
// @Summary : db에서 NFT카드번호에 해당하는 상세정보 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bmlmafianft.KlytMafNftDtlsInfoInqReply
func KlytMafNftDtlsInfoInqReqInfo(db *gorm.DB, pKlytMafNftDtlsInfo *bmlmafianft.KlytMafNftDtlsInfo) (bool, string, string, bmlmafianft.KlytMafNftDtlsInfoInqReply) {
	var ret bmlmafianft.KlytMafNftDtlsInfoInqReply

	// 카드 정보
	nftCrdTx := db.Select("nft_crd.nft_crd_nm, nft_crd.nft_crd_destn, smctrt_info.smctrt_addr, nft_crd.nft_tkn_id, mmb_info.nick as ownr_nick")
	nftCrdTx = nftCrdTx.Table("nft_crd")
	nftCrdTx = nftCrdTx.Joins("JOIN mmb_info ON nft_crd.cur_ownr_mmb_reg_id = mmb_info.mmb_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN smctrt_info ON nft_crd.smctrt_reg_id = smctrt_info.smctrt_reg_id")
	nftCrdTx = nftCrdTx.Where("nft_crd_no = ? AND mmb_no = ?", pKlytMafNftDtlsInfo.NftCrdNo, pKlytMafNftDtlsInfo.MmbNo)
	nftCrdTx = nftCrdTx.Find(&ret.KlytMafNftCrdInfo)
	if nftCrdTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytMafNftDtlsInfoInqReqInfo-->Select", nftCrdTx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800001, nftCrdTx.Error.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.KlytMafNftDtlsInfoInqReply{}
	}

	// 선물 내역
	giftTnsfNickSubQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = tnsf_mmb_reg_id")
	giftUdtkNickSubQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id")
	giftTx := db.Order("gft_trddy ASC")
	giftTx = giftTx.Select("gft_trddy, (?) as nick, (?) as nick, gft_trsc_st_cd", giftTnsfNickSubQuery, giftUdtkNickSubQuery)
	giftTx = giftTx.Table("nft_crd_gft_trsc_info")
	giftTx = giftTx.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_gft_trsc_info.nft_crd_reg_id")
	giftTx = giftTx.Where("nft_crd_no = ?", pKlytMafNftDtlsInfo.NftCrdNo).Limit(3)
	giftTx = giftTx.Scan(&ret.NftCrdGftTrscList)
	if giftTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytMafNftDtlsInfoInqReqInfo-->Select", giftTx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800002, giftTx.Error.Error())
		return false, bcnmafiacommon.E000800002, bcnmafiacommon.E000800002Msg, bmlmafianft.KlytMafNftDtlsInfoInqReply{}
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdGftTrscList == nil {
		ret.NftCrdGftTrscList = make([]bmlmafianft.NftCrdGftTrscList, 0)
	}

	// 입출금 내역
	crdUdtkNickSubQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id")
	crdTrscTx := db.Order("trddy asc")
	crdTrscTx = crdTrscTx.Select("trddy, (?) as nick, nft_trsc_st_cd", crdUdtkNickSubQuery)
	crdTrscTx = crdTrscTx.Table("nft_crd_trsc_info")
	crdTrscTx = crdTrscTx.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_trsc_info.nft_crd_reg_id")
	crdTrscTx = crdTrscTx.Where("nft_crd_no = ?", pKlytMafNftDtlsInfo.NftCrdNo).Limit(3)
	crdTrscTx = crdTrscTx.Scan(&ret.NftCrdTrscList)
	if crdTrscTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytMafNftDtlsInfoInqReqInfo-->Select", crdTrscTx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800003, crdTrscTx.Error.Error())
		return false, bcnmafiacommon.E000800003, bcnmafiacommon.E000800003Msg, bmlmafianft.KlytMafNftDtlsInfoInqReply{}
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdTrscList == nil {
		ret.NftCrdTrscList = make([]bmlmafianft.NftCrdTrscList, 0)
	}

	return true, "", "", ret
}

// GftListInqReqInfo : 선물 목록 조회
// @Summary : db에서 NFT카드번호에 해당하는 선물목록 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bmlmafianft.GftListInqReqInfoReply
func GftListInqReqInfo(db *gorm.DB, pGftListInq *bmlmafianft.GftListInq) (bool, string, string, bmlmafianft.GftListInqReqInfoReply) {
	var ret bmlmafianft.GftListInqReqInfoReply

	offset := (pGftListInq.PageNo - 1) * pGftListInq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pGftListInq.PageNo, PageSize: pGftListInq.Pagerecnum, Sort: "gft_trddy ASC"}
	db.Table("nft_crd_gft_trsc_info").Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_gft_trsc_info.nft_crd_reg_id").Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id").Where("nft_crd_no = ? AND mmb_no = ?", pGftListInq.NftCrdNo, pGftListInq.MmbNo).Count(&pageInfo.TotalRows) // 조건에 부합하는 레코드 총 개수 카운팅

	subQuery1 := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = tnsf_mmb_reg_id")
	subQuery2 := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id")
	giftTx := db.Scopes(utility.Paginate(&pageInfo))
	giftTx = giftTx.Select("gft_trddy, (?) as nick, (?) as nick, gft_trsc_st_cd", subQuery1, subQuery2)
	giftTx = giftTx.Table("nft_crd_gft_trsc_info")
	giftTx = giftTx.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_gft_trsc_info.nft_crd_reg_id")
	giftTx = giftTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	giftTx = giftTx.Where("nft_crd_no = ? AND mmb_no = ?", pGftListInq.NftCrdNo, pGftListInq.MmbNo)
	giftTx = giftTx.Scan(&ret.NftCrdGftTrscList)
	if giftTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GftListInqReqInfo-->ReadyForReturn", giftTx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800002, giftTx.Error.Error())
		return false, bcnmafiacommon.E000800002, bcnmafiacommon.E000800002Msg, bmlmafianft.GftListInqReqInfoReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdGftTrscList == nil {
		ret.NftCrdGftTrscList = make([]bmlmafianft.NftCrdGftTrscList, 0)
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GftListInqReqInfo-->ReadyForReturn", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800004, err.Error())
		return false, bcnmafiacommon.E000800004, bcnmafiacommon.E000800004Msg, bmlmafianft.GftListInqReqInfoReply{}
	}

	ret.PageInfo.PageInfoDtls.BefPage = pageInfo.PrevPage
	ret.PageInfo.PageInfoDtls.NextPage = pageInfo.NextPage
	ret.PageInfo.PageInfoDtls.Page = pageInfo.Page
	ret.PageInfo.PageInfoDtls.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.PageInfoDtls.TotRecCnt = pageInfo.TotalRows

	return true, "", "", ret
}

// NftTrscListInqReqInfo : NFT 거래 목록 조회
// @Summary : db에서 NFT카드번호에 해당하는 카드거래목록 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bmlmafianft.NftTrscListInqReply
func NftTrscListInqReqInfo(db *gorm.DB, pNftTrscListInq *bmlmafianft.NftTrscListInq) (bool, string, string, bmlmafianft.NftTrscListInqReply) {
	var ret bmlmafianft.NftTrscListInqReply

	offset := (pNftTrscListInq.PageNo - 1) * pNftTrscListInq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pNftTrscListInq.PageNo, PageSize: pNftTrscListInq.Pagerecnum, Sort: "trddy ASC"}
	db.Table("nft_crd_trsc_info").Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_trsc_info.nft_crd_reg_id").Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id").Where("nft_crd_no = ? AND mmb_no = ?", pNftTrscListInq.NftCrdNo, pNftTrscListInq.MmbNo).Count(&pageInfo.TotalRows) // 조건에 부합하는 레코드 총 개수 카운팅

	subQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id") // 양수인 회원등록ID
	crdTrscTx := db.Scopes(utility.Paginate(&pageInfo))
	crdTrscTx = crdTrscTx.Select("trddy, pch_trsn_id, (?) as nick, nft_trsc_st_cd", subQuery)
	crdTrscTx = crdTrscTx.Table("nft_crd_trsc_info")
	crdTrscTx = crdTrscTx.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_trsc_info.nft_crd_reg_id")
	crdTrscTx = crdTrscTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	crdTrscTx = crdTrscTx.Where("nft_crd_no = ? AND mmb_no = ?", pNftTrscListInq.NftCrdNo, pNftTrscListInq.MmbNo)
	crdTrscTx = crdTrscTx.Scan(&ret.NftCrdTrscList)
	if crdTrscTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftTrscListInqReqInfo-->ReadyForReturn", crdTrscTx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800003, crdTrscTx.Error.Error())
		return false, bcnmafiacommon.E000800003, bcnmafiacommon.E000800003Msg, bmlmafianft.NftTrscListInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdTrscList == nil {
		ret.NftCrdTrscList = make([]bmlmafianft.NftCrdTrscList, 0)
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftTrscListInqReqInfo-->ReadyForReturn", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800004, err.Error())
		return false, bcnmafiacommon.E000800004, bcnmafiacommon.E000800004Msg, bmlmafianft.NftTrscListInqReply{}
	}

	ret.PageInfo.PageInfoDtls.BefPage = pageInfo.PrevPage
	ret.PageInfo.PageInfoDtls.NextPage = pageInfo.NextPage
	ret.PageInfo.PageInfoDtls.Page = pageInfo.Page
	ret.PageInfo.PageInfoDtls.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.PageInfoDtls.TotRecCnt = pageInfo.TotalRows

	return true, "", "", ret
}

// KlytUtltyNftDtlsInfoInqReqInfo : Klaytn 유틸리티 NFT 상세 정보 조회
// @Summary : db에서 NFT카드번호와 회원번호에 해당하는 유틸리티카드 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bmlmafianft.KlytUtltyNftDtlsInfoInqReply
func KlytUtltyNftDtlsInfoInqReqInfo(db *gorm.DB, pKlytUtltyNftDtlsInfoInq *bmlmafianft.KlytUtltyNftDtlsInfoInq) (bool, string, string, bmlmafianft.KlytUtltyNftDtlsInfoInqReply) {
	var ret bmlmafianft.KlytUtltyNftDtlsInfoInqReply

	nftCrdTx := db.Select("nft_crd.nft_crd_nm, nft_crd.nft_crd_destn, mmb_info.nick, smctrt_info.smctrt_addr, nft_crd.nft_tkn_id")
	nftCrdTx = nftCrdTx.Table("nft_crd")
	nftCrdTx = nftCrdTx.Joins("JOIN mmb_info ON nft_crd.cur_ownr_mmb_reg_id = mmb_info.mmb_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN smctrt_info ON nft_crd.smctrt_reg_id = smctrt_info.smctrt_reg_id")
	nftCrdTx = nftCrdTx.Where("mmb_no = ? AND nft_crd_no = ? AND nft_crd_dv_cd = ?", pKlytUtltyNftDtlsInfoInq.MmbNo, pKlytUtltyNftDtlsInfoInq.NftCrdNo, "NF00100004")
	nftCrdTx = nftCrdTx.Find(&ret)
	if nftCrdTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftDtlsInfoInqReqInfo-->Select", nftCrdTx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800001, nftCrdTx.Error.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.KlytUtltyNftDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// NftMainInfoInqReqInfo : NFT 메인 정보 조회
// @Summary : db에서 회원번호에 해당하는 NFT메인정보관련 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bmlmafianft.NftMainInfoInqReply
func NftMainInfoInqReqInfo(db *gorm.DB, pKlytUtltyNftDtlsInfoInq *bmlmafianft.NftMainInfoInq) (bool, string, string, bmlmafianft.NftMainInfoInqReply) {
	var ret bmlmafianft.NftMainInfoInqReply

	// 프로필로 사용한 NFT카드 정보
	profileCrdTx := db.Select("nft_crd.nft_crd_no, nft_crd.nft_crd_nm, nft_crd_img.img_logic_path, nft_crd.nft_crd_dv_cd, nft_crd.nft_crd_grd_cd, nft_crd.nft_crd_aflt_cd")
	profileCrdTx = profileCrdTx.Table("nft_crd")
	profileCrdTx = profileCrdTx.Joins("JOIN mmb_info ON mmb_info.prof_nft_crd_reg_id = nft_crd.nft_crd_reg_id AND mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	profileCrdTx = profileCrdTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	profileCrdTx = profileCrdTx.Where("mmb_no = ? AND nft_crd_dv_cd = ?", pKlytUtltyNftDtlsInfoInq.MmbNo, "NF00100001") // 카드구분코드가 "NFT 마피아 카드"이어야 함
	profileCrdTx = profileCrdTx.Find(&ret.MafCrdInfo)
	if profileCrdTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->Select", profileCrdTx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800001, profileCrdTx.Error.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.NftMainInfoInqReply{}
	}

	// 유틸리티 카드 정보
	utilityInfoTx := db.Select("nft_crd.nft_crd_no, nft_crd_img.img_logic_path")
	utilityInfoTx = utilityInfoTx.Table("nft_crd")
	utilityInfoTx = utilityInfoTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	utilityInfoTx = utilityInfoTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	utilityInfoTx = utilityInfoTx.Where("mmb_no = ? AND nft_crd_dv_cd = ?", pKlytUtltyNftDtlsInfoInq.MmbNo, "NF00100002") // 카드구분코드가 "NFT 마피아 유틸리티 카드"이어야 함
	utilityInfoTx = utilityInfoTx.Scan(&ret.UtltyCrdList)
	if utilityInfoTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->Select", utilityInfoTx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800001, utilityInfoTx.Error.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.NftMainInfoInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.UtltyCrdList == nil {
		ret.UtltyCrdList = make([]bmlmafianft.UtltyCrdList, 0)
	}

	// 마피아 카드 정보
	mafCrdInfoTx := db.Select(`
		nft_crd.nft_crd_no,
		nft_crd.nft_crd_nm,
		nft_crd_img.img_logic_path,
		nft_crd.nft_crd_dv_cd,
		nft_crd.nft_crd_grd_cd,
		nft_crd.nft_crd_aflt_cd,
		(CASE nft_crd.nft_crd_st_cd
			WHEN 'NF00300001' THEN '등록'
			WHEN 'NF00300002' THEN '발행'
			WHEN 'NF00300003' THEN '판매'
		 	WHEN 'NF00300004' THEN '보유중'
		 	WHEN 'NF00300005' THEN '스테이킹중'
			WHEN 'NF00300006' THEN '폐기'
			WHEN 'NF00300007' THEN '거래중지'
			ELSE '상태누락'
		END) AS nft_crd_st_cd`)
	mafCrdInfoTx = mafCrdInfoTx.Table("nft_crd")
	mafCrdInfoTx = mafCrdInfoTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	mafCrdInfoTx = mafCrdInfoTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	mafCrdInfoTx = mafCrdInfoTx.Where("mmb_no = ? AND nft_crd.nft_crd_no != ?", pKlytUtltyNftDtlsInfoInq.MmbNo, ret.MafNftCrdNo) // 카드구분코드가 "NFT 마피아 유틸리티 카드"이어야 함
	mafCrdInfoTx = mafCrdInfoTx.Find(&ret.HoldMafCrdList)
	if mafCrdInfoTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->Select", mafCrdInfoTx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800001, mafCrdInfoTx.Error.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.NftMainInfoInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.HoldMafCrdList == nil {
		ret.HoldMafCrdList = make([]bmlmafianft.HoldMafCrdList, 0)
	}

	return true, "", "", ret
}

// MmbUtltyNftCrdListInqInfo : 회원 유틸리티 NFT 카드 목록 조회
// @Summary : db에서 회원번호에 해당하는 유틸리티 NFT 카드목록 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bmlmafianft.MmbUtltyNftCrdListInqReply
func MmbUtltyNftCrdListInqInfo(db *gorm.DB, pMmbUtltyNftCrdListInq *bmlmafianft.MmbUtltyNftCrdListInq) (bool, string, string, bmlmafianft.MmbUtltyNftCrdListInqReply) {
	var ret bmlmafianft.MmbUtltyNftCrdListInqReply

	offset := (pMmbUtltyNftCrdListInq.PageNo - 1) * pMmbUtltyNftCrdListInq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pMmbUtltyNftCrdListInq.PageNo, PageSize: pMmbUtltyNftCrdListInq.Pagerecnum, Sort: "nft_tkn_id ASC"}
	db.Table("nft_crd").Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id").Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id").Where("mmb_no = ? AND nft_crd_dv_cd = ?", pMmbUtltyNftCrdListInq.MmbNo, "NF00100002").Count(&pageInfo.TotalRows) // 조건에 부합하는 레코드 총 개수 카운팅

	// 회원이 가진 유틸리티 NFT카드 목록
	utilCrdInfoTx := db.Scopes(utility.Paginate(&pageInfo))
	utilCrdInfoTx = utilCrdInfoTx.Select(`
		nft_crd.nft_crd_no,
		nft_crd.nft_crd_nm,
		nft_crd_img.img_logic_path,
		nft_crd.nft_crd_dv_cd,
		nft_crd.nft_crd_grd_cd,
		nft_crd.nft_crd_aflt_cd,
		(CASE nft_crd.nft_crd_st_cd
			WHEN 'NF00300001' THEN '등록'
			WHEN 'NF00300002' THEN '발행'
			WHEN 'NF00300003' THEN '판매'
		 	WHEN 'NF00300004' THEN '보유중'
		 	WHEN 'NF00300005' THEN '스테이킹중'
			WHEN 'NF00300006' THEN '폐기'
			WHEN 'NF00300007' THEN '거래중지'
			ELSE '상태누락'
		END) AS stk_yn`)
	utilCrdInfoTx = utilCrdInfoTx.Table("nft_crd")
	utilCrdInfoTx = utilCrdInfoTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	utilCrdInfoTx = utilCrdInfoTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	utilCrdInfoTx = utilCrdInfoTx.Where("mmb_no = ? AND nft_crd_dv_cd = ?", pMmbUtltyNftCrdListInq.MmbNo, "NF00100004")
	utilCrdInfoTx = utilCrdInfoTx.Scan(&ret.UtltyNftCrdList)
	if utilCrdInfoTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdListInqInfo-->Select", utilCrdInfoTx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800001, utilCrdInfoTx.Error.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.MmbUtltyNftCrdListInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.UtltyNftCrdList == nil {
		ret.UtltyNftCrdList = make([]bmlmafianft.UtltyNftCrdList, 0)
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdListInqInfo-->ReadyForReturn", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800004, err.Error())
		return false, bcnmafiacommon.E000800004, bcnmafiacommon.E000800004Msg, bmlmafianft.MmbUtltyNftCrdListInqReply{}
	}

	ret.PageInfo.PageInfoDtls.BefPage = pageInfo.PrevPage
	ret.PageInfo.PageInfoDtls.NextPage = pageInfo.NextPage
	ret.PageInfo.PageInfoDtls.Page = pageInfo.Page
	ret.PageInfo.PageInfoDtls.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.PageInfoDtls.TotRecCnt = pageInfo.TotalRows

	return true, "", "", ret
}

// function name : UpsertExample
// @Summary : 유틸리티 NFT 카드를 요청받은 회원번호로 장착한다(UpsertExample)
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string
func UpsertExample(db *gorm.DB, pMmbUtltyNftCrdRegInq *bmlmafianft.MmbUtltyNftCrdRegInq) (bool, string, string) {

	var nftCrdModel map[string]interface{}
	// insert를 위한 유틸리티 카드정보 가져옴
	utilCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ?", pMmbUtltyNftCrdRegInq.UtltyNftCrdNo, pMmbUtltyNftCrdRegInq.MmbNo)
	utilCrdInfo = utilCrdInfo.Find(&nftCrdModel)
	if utilCrdInfo.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Find", utilCrdInfo.Error.Error())
		return false, "", ""
	}

	crdRegId, ok := nftCrdModel["nft_crd_reg_id"].(string)
	if !ok {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Find", "interface to string type assertion error")
		return false, "", ""
	}

	nftUtltyCrdSettpInfo := dbmlmafianft.NftUtltyCrdSettpInfo{
		NftUtltyCrdRegId: crdRegId,
		NftCrdRegId:      crdRegId,
		Regdt:            time.Now(),
		Regr:             "KD",
	}

	// 회원이 가진 유틸리티 NFT카드를 장착
	// nft_utlty_crd_settp_info테이블에 insert할 nft_utlty_crd_reg_id가 이미 존재하면 update
	// 존재하지 않으면 insert
	utilCrdReg := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "nft_utlty_crd_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{"regr": "KD_1"}),
	}).Create(&nftUtltyCrdSettpInfo)

	if utilCrdReg.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Find", utilCrdReg.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// MmbUtltyNftCrdRegReqJob : 회원 유틸리티 NFT 카드 등록
// @Summary : 유틸리티 NFT 카드를 요청받은 회원번호로 장착한다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string
func MmbUtltyNftCrdRegReqJob(db *gorm.DB, pMmbUtltyNftCrdRegInq *bmlmafianft.MmbUtltyNftCrdRegInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {

	// 요청으로 들어온 등록해제여부 값 체크
	regRlsYn := strings.ToUpper(pMmbUtltyNftCrdRegInq.RegRlsYn)
	switch regRlsYn {
	case "Y", "N":
	default:
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Exec", "'reg_release_fg' is not Y or N")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800005, regRlsYn)
		return false, bcnmafiacommon.E000800005, bcnmafiacommon.E000800005Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800006)
		return false, bcnmafiacommon.E000800006, bcnmafiacommon.E000800006Msg
	}

	var nftCrd dbmlmafianft.NftCrd
	dbNftCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd = 'NF00100004' AND nft_crd_no = ?", pMmbInfo.MmbRegId, pMmbUtltyNftCrdRegInq.UtltyNftCrdNo).Take(&nftCrd)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->dbNftCrdInfo.Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800006)
		return false, bcnmafiacommon.E000800006, bcnmafiacommon.E000800006Msg
	}

	// update할 컬럼들
	targetColumns := map[string]interface{}{
		"utlty_crd_mont_yn": regRlsYn,
		"moddt":             srvrTime,
	}
	if regRlsYn == "Y" {
		targetColumns["utlty_crd_istdt"] = srvrTime
	} else {
		targetColumns["utlty_crd_mont_reledt"] = srvrTime
	}

	dbUtilCard := db.Table("nft_crd").Where("nft_crd_reg_id = ?", nftCrd.NftCrdRegId).Updates(targetColumns)
	// 에러
	if dbUtilCard.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Exec", dbUtilCard.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800006, dbUtilCard.Error.Error())
		return false, bcnmafiacommon.E000800006, bcnmafiacommon.E000800006Msg
	}

	// 업데이트 조건에 부합하는 데이터가 존재하지 않을 시
	if dbUtilCard.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogInfo, "MmbUtltyNftCrdRegReqJob-->Exec result", "업데이트 조건에 부합하는 데이터 없음")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800007, dbUtilCard.RowsAffected)
		return false, bcnmafiacommon.E000800007, bcnmafiacommon.E000800007Msg
	}

	return true, "", ""
}

// KlytGftReqJob : Klaytn 선물 요청
// @Summary : 다른 이용자에게 NFT를 선물한다.
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string
func KlytGftReqJob(db *gorm.DB, pKlytGftReq *bmlmafianft.KlytGftReq) (bool, string, string) {

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytGftReqJob-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800008)
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	var (
		nftCrdRegId, mmbRegId, giftMmbRegId string
		nftTknId                            int64
		nowTime                             = srvrTime
	)

	// 선물하려는 카드를 가지고 있는 회원이 db상에서 실제로 카드를 가지고 있는지 확인 후 업데이트
	// gorm에서 update와 join을 함께 사용할 수 있는 방법이 Exec이나 Raw밖에 없는 듯...
	dbGiftReqTx := db.Begin()
	nftCrdUpdateQuery := fmt.Sprintf(`
		UPDATE nft_crd
		JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id
		SET nft_crd.cur_ownr_mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = '%s'), nft_crd.moddt = '%s'
		WHERE nft_crd_no = '%s' AND mmb_no = '%s' AND utlty_crd_mont_yn = 'N' AND prof_nft_crd_reg_id != nft_crd_reg_id
	`, pKlytGftReq.GftMmbNo, nowTime.Format("2006-01-02 15:04:05.000"), pKlytGftReq.NftCrdNo, pKlytGftReq.MmbNo)

	// 에러 여부 및 조건에 부합하는 데이터가 실제 업데이트 되었는지 확인
	if tx := dbGiftReqTx.Exec(nftCrdUpdateQuery); tx.Error != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(bcncommon.SystemLogError, "KlytGftReqJob-->Exec", tx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800008, tx.Error.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytGftReqJob-->Exec result", "업데이트 조건에 부합하는 데이터 없음")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800009, tx.RowsAffected)
		return false, bcnmafiacommon.E000800009, bcnmafiacommon.E000800009Msg
	}

	// 위에서 해당 카드의 원래 소유주를 변경했으므로 선물받을 등록번호로 nft를 찾음
	mmbRegIdQuery := dbGiftReqTx.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pKlytGftReq.MmbNo)
	giftMmbRegIdQuery := dbGiftReqTx.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pKlytGftReq.GftMmbNo)
	giftChainingTx := dbGiftReqTx.Select("nft_crd_reg_id, nft_tkn_id, (?), (?)", mmbRegIdQuery, giftMmbRegIdQuery)
	giftChainingTx.Table("nft_crd")
	giftChainingTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	giftChainingTx.Where("nft_crd_no = ? AND mmb_no = ?", pKlytGftReq.NftCrdNo, pKlytGftReq.GftMmbNo)

	row := giftChainingTx.Row()
	if err := row.Err(); err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytGftReqJob-->Row", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	err := row.Scan(&nftCrdRegId, &nftTknId, &mmbRegId, &giftMmbRegId)
	if err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytGftReqJob-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// nft_crd_gft_trsc_info테이블에 선물거래정보 데이터 삽입
	giftTrscData := dbmlmafianft.NftCrdGftTrscInfo{
		GftTrscRegId: utility.MakeBizID("G", 5),
		NftCrdRegId:  nftCrdRegId,
		TnsfMmbRegId: mmbRegId,
		UdtkMmbRegId: giftMmbRegId,
		GftTrddy:     nowTime,
		GftTrscStCd:  "완료",
		NftTknId:     nftTknId,
		GftTrscNo:    utility.MakeBizNumber("P", 19),
	}

	if tx := dbGiftReqTx.Create(&giftTrscData); tx.Error != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytGftReqJob-->Create", tx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800010, tx.Error.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800010Msg
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := dbGiftReqTx.Commit().Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytGftReqJob-->Commit", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	return true, "", ""
}

// KlytNftTrscReqJob : Klaytn NFT 거래 요청
// @Summary : 다른 지갑으로 NFT를 출금한다
// @Description :
// @Param db *gorm.DB, pKlytGftReq *bmlmafianft.KlytNftTrscReq
// @Return bool, string, string, string, bmlmafianft.KlytNftTrscReqReply
func KlytNftTrscReqJob(db *gorm.DB, pKlytGftReq *bmlmafianft.KlytNftTrscReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafianft.KlytNftTrscReqReply) {
	var ret bmlmafianft.KlytNftTrscReqReply

	pinNo := strconv.FormatInt(pKlytGftReq.Pin_No, 10)
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pinNo)

	var (
		wltAddr, smctrtAddr, blkchnDvCd, targetRegId string
		holdCoinQnt                                  decimal.Decimal
	)
	dbMmbInfo := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd AND coin_tkn_cd = 'BC00200002'", pKlytGftReq.WltAddr).Find(&targetRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
	}
	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300003' AND smctrt_st_cd = 'BC00400001' AND smctrt_nm = 'Mafia1155'")
	dbMmbWltInfo := db.Select("wlt_addr, hold_coin_qnt, blkchn_dv_cd, (?)", smctrtSubQuery)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = 'BC00200002' AND pin_no = ?", hashPinNo)
	row := dbMmbWltInfo.Row()

	err := row.Scan(&wltAddr, &holdCoinQnt, &blkchnDvCd, &smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
	}
	wltAddr = "0x" + wltAddr
	targetWltAddr := "0x" + pKlytGftReq.WltAddr

	// 출금하려는 카드 정보 가져옴
	// 해당 카드가 프로필로 사용중인지, 유틸리티카드라면 장착중인지 확인
	var nftCrdInfo dbmlmafianft.NftCrd
	dbCrdInfo := db.Select("nft_crd_reg_id, nft_tkn_id, biz_wlt_reg_id")
	dbCrdInfo = dbCrdInfo.Table("nft_crd")
	dbCrdInfo = dbCrdInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	dbCrdInfo = dbCrdInfo.Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ? AND prof_nft_crd_reg_id != nft_crd.nft_crd_reg_id AND (utlty_crd_mont_yn = 'N' OR utlty_crd_mont_yn IS NULL)", pKlytGftReq.NftCrdNo, pMmbInfo.MmbRegId)
	dbCrdInfo = dbCrdInfo.Take(&nftCrdInfo)
	if err := dbCrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
	}

	// 스테이킹중인지 확인 - 해당 카드의 스테이킹 이력이 아예 없는 경우도 있으므로 따로 뺌
	var targetCrdStkCnt int64
	dbStkHistInfo := db.Model(dbmlmafiastk.MmbNftCrdStkHist{}).Where("nft_crd_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", nftCrdInfo.NftCrdRegId, pMmbInfo.MmbRegId).Count(&targetCrdStkCnt)
	if err := dbStkHistInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->Count", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800012, err.Error())
		return false, bcnmafiacommon.E000800012, bcnmafiacommon.E000800012Msg, bmlmafianft.KlytNftTrscReqReply{}
	}

	// targetCrdStkCnt가 0보다 크면 스테이킹중
	if targetCrdStkCnt > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->targetCrdStkCnt", "카드번호 '"+pKlytGftReq.NftCrdNo+"'는 스테이킹중인 카드입니다.")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800013, pKlytGftReq.NftCrdNo)
		return false, bcnmafiacommon.E000800013, bcnmafiacommon.E000800013Msg, bmlmafianft.KlytNftTrscReqReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011)
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
	}

	// nft_crd테이블에 카드 소유주 변경
	dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdInfo.NftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": targetRegId, "nft_crd_st_cd": "NF00300004", "moddt": srvrTime})
	if err := dbGiftReqTx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->Updates", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
	}

	if dbGiftReqTx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, dbGiftReqTx.RowsAffected)
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
	}

	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    utility.MakeBizID("N", 5),
		NftCrdRegId:     nftCrdInfo.NftCrdRegId,
		InoutDvCd:       "CM00600001",
		TnsfMmbRegId:    pMmbInfo.MmbRegId,
		UdtkMmbRegId:    targetRegId,
		UdtkWltAddr:     targetWltAddr[2:],
		Trddy:           srvrTime,
		TrscBlkchnDvCd:  blkchnDvCd,
		TrscCoinTknCd:   "BC00200002",
		TrscCoinQnt:     decimal.Decimal{},       // 코인혹은 토큰
		TrscCommCoinQnt: decimal.NewFromFloat(0), // 고정
		TrscAmt:         0,
		NftTknId:        nftCrdInfo.NftTknId,
		PchTrsnId:       "",
	}

	if strings.Compare(targetRegId, "") != 0 {
		// 내부 -> 내부
		crdTrscData.NftTrscStCd = "NF00700006" // 보유중
		crdTrscData.TrscCpldt = srvrTime       // 거래완료일
		crdTrscData.TnsfWltAddr = wltAddr[2:]
	} else {
		// 내부 -> 외부

		// 업무지갑 가져옴 (현재는 임의로 첫 번째 업무지갑 가져옴)
		var bizWlt dbmlmafiacommon.BizWlt
		dbBizWltInfo := db.Select("wlt_addr, wlt_psw, hold_coin_qnt, hold_tkn_qnt").Table("biz_wlt").Where("blkchn_dv_cd = 'BC00100001' AND biz_wlt_reg_id = ?", nftCrdInfo.BizWltRegId).Scan(&bizWlt)
		if err := dbBizWltInfo.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->dbBizWltInfo.Scan", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		// 업무지갑을 찾을 수 없는 경우도 오류로 간주
		if dbBizWltInfo.RowsAffected == 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, dbBizWltInfo.RowsAffected)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		crdTrscData.TnsfWltAddr = bizWlt.WltAddr

		bizWltAddr := "0x" + bizWlt.WltAddr
		keyPath := filepath.Join(blkchnDvCd, bizWltAddr, bizWltAddr+".json")

		// password 복호화
		password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetPassword", errMsg)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, errMsg)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		/*
			가스비 측정 프로세스
		*/
		var (
			value = hexutil.EncodeUint64(0)
			data  = string(make([]byte, 0))
			to    common.Address
		)

		// from
		from := common.HexToAddress(bizWltAddr)

		var smctrtInfo map[string]interface{}
		dbSmctrtInfo := db.Select("smctrt_addr, refn_value_1")
		dbSmctrtInfo = dbSmctrtInfo.Table("smctrt_info si")
		dbSmctrtInfo = dbSmctrtInfo.Joins("JOIN com_cd_info ccm ON si.smctrt_cd = ccm.com_cd")
		dbSmctrtInfo = dbSmctrtInfo.Where("smctrt_cd = 'BC00300003' AND smctrt_st_cd = 'BC00400001'")
		dbSmctrtInfo = dbSmctrtInfo.Take(&smctrtInfo)
		if err := dbSmctrtInfo.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbSmctrtInfo.Scan", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		smctrtAddr, ok := smctrtInfo["smctrt_addr"].(string)
		if !ok {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->smctrtAddr", "'smctrt_addr' interface타입을 string으로 변환에 실패했습니다.")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, ok)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		abiName, ok := smctrtInfo["refn_value_1"].(string)
		if !ok {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->refn_value_1", "'refn_value_1' interface타입을 string으로 변환에 실패했습니다.")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, ok)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		abiPath := filepath.Join(smctrtAddr, abiName)
		abi, err := klaytnsdkutility.GetAbi(abiPath)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetAbi", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		input, errMsg := klaytnsdkutility.GetInputData(abi, "safeTransferFrom", common.HexToAddress(bizWltAddr), common.HexToAddress(targetWltAddr), big.NewInt(int64(nftCrdInfo.NftTknId)), big.NewInt(1), []byte{})
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetInputData", errMsg)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, errMsg)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		data = hexutil.Encode(input)

		// 컨트랙트의 함수를 호출해야하므로 to는 스마트 컨트랙트 주소로 설정
		to = common.HexToAddress(smctrtAddr)

		msg := map[string]interface{}{
			"From":  from,
			"To":    to,
			"Value": value,
			"Data":  data,
		}

		out, err := klaytnsdkservice.GetEstimateGas(msg, client)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetEstimateGas", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		// 카드 거래 정보 테이블에 수수료 입력
		trscCommCoinQnt, err := decimal.NewFromString(out)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}
		crdTrscData.TrscCommCoinQnt = trscCommCoinQnt

		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:  bizWltAddr,
			To:       smctrtAddr,
			RegID:    pMmbInfo.MmbRegId,
			FuncName: "safeTransferFrom",
			Path:     keyPath,
			Abi:      abi,
			Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
			Password: password,
		}

		// 업무지갑에서 보유한 밸런스
		BizHoldCoinQntFloat := bizWlt.HoldCoinQnt.BigFloat()

		// 트랜잭션 수수료
		transferFee := new(big.Float)
		transferFee.SetString(out)

		// 체인에 트랜잭션 수수료로 지불할 실제 밸런스 보유 확인
		isOkRealBalance := IsEnoughRealCoins(bizWltAddr, transferFee, client)
		if !isOkRealBalance {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", isOkRealBalance)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, isOkRealBalance)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		// 업무 지갑 테이블에 밸런스 확인
		isOkTable := IsEnoughCoinTkn(BizHoldCoinQntFloat, transferFee, client)
		if !isOkTable {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", isOkTable)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, isOkTable)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		// NFT 전송
		tx, errMsg := klaytnsdkservice.ExecTx(execTxInfo, client, common.HexToAddress(bizWltAddr), common.HexToAddress(wltAddr), big.NewInt(int64(nftCrdInfo.NftTknId)), big.NewInt(1), []byte{})
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->ExecTx", errMsg)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800014, errMsg)
			return false, bcnmafiacommon.E000800014, bcnmafiacommon.E000800014Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		// 트랜잭션 상태 확인
		txStatus := CheckTxStatus(tx, client)

		switch txStatus {
		case "WL00300001":
			// pending상태일 때 redis로 코인 혹은 토큰 거래에 대한 transaction hash를 남김
			crdTrscData.NftTrscStCd = "NF00700004" // 구매처리중 : 블록체인 처리 중
			hashString := tx.Hash.Hex()
			utility.PrintLog(bcncommon.SystemLogInfo, "KlytNftTrscReqJob-->pending job", hashString+" is pending")

			rClient := utility.RedisInit()
			defer rClient.Close()

			if err := rClient.SetKey("K"+hashString, srvrTime.String(), 0); err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
				utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->SetKey", err.Error())
			}

		case "WL00300002":
			crdTrscData.NftTrscStCd = "NF00700006" // 보유중 : 블록체인까지 처리 완료
			crdTrscData.TrscCpldt = srvrTime       // 거래완료일

		case "WL00300003":
			crdTrscData.NftTrscStCd = "NF00700005" // 구매실패 : 블록체인 처리 실패
		}

		balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		balanceStr := balance.String()
		base := balanceStr[:len(balanceStr)-18]
		back := balanceStr[len(base):]

		coinTknBalance := base + "." + back

		// 체인상 실제 보유 밸런스
		holdBalance, err := decimal.NewFromString(coinTknBalance)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}

		// 업무 지갑에 보유코인수량 변경 반영
		dbBizWltUpdateTransfer := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = 'BC00100001'", bizWlt.BizWltRegId).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": holdBalance,
			"moddt":         srvrTime,
			"modifr":        "KD",
		})

		if err := dbBizWltUpdateTransfer.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "dbBizWltUpdateTransfer-->dbBizWltUpdateTransfer UpdateColumns", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
		}
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if tx := db.Create(&crdTrscData); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->Create", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
	}

	// 회원등급 및 카르텔등급 업데이트
	resultFlag, _, errMsg := MmbGrdRnw(db, &pMmbInfo)

	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "KlytNftTrscReqJob-->MmbGrdRnw", errMsg)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000800011, errMsg)
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.KlytNftTrscReqReply{}
	}

	return true, "", "", ret
}

// NftCrdMing : KNFT카드민팅
// @Summary :
// @Description :
// @Param db *gorm.DB, pNftCrdMingReq *bmlmafianft.NftCrdMingReq
// @Return bmlmafianft.NftCrdMingReply, bool, string, string
func NftCrdMing(db *gorm.DB, pNftCrdMingReq *bmlmafianft.NftCrdMingReq) (bmlmafianft.NftCrdMingReply, bool, string, string) {
	var (
		nftCrdMingReply bmlmafianft.NftCrdMingReply
	)

	// 업무지갑 계정으로 민팅

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 등록ID 생성
	nftCrdRegId := utility.MakeBizID("NC", 4)
	utility.PrintLog(bcncommon.SystemLogDebug, "nftCrdRegId=", nftCrdRegId)

	// NFT카드번호 생성
	var newNoInfo bmlmafiacommon.NewNoInfo
	if err := db.Select("cnft.fn_get_biz_no(999999999) as new_no").Table("dummy").Find(&newNoInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdMing->bmlmafiacommon.NewNoInfo", err.Error())
		return nftCrdMingReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// NFT토큰ID 생성
	var newNftTknIdInfo bmlmafianft.NewNftTknIdInfo
	if err := db.Select("cnft.fn_get_nft_token_seq_no() as nft_tkn_id").Table("dummy").Find(&newNftTknIdInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdMing->bmlmafianft.NewNftTknIdInfo", err.Error())
		return nftCrdMingReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// NFT카드 생성
	cart := dbmlmafianft.NftCrd{
		NftCrdRegId:    nftCrdRegId,                   //NFT카드등록ID
		NftCrdNo:       newNoInfo.NewNo,               //NFT카드번호
		NftCrdDvCd:     pNftCrdMingReq.NftCrdDvCd,     //NFT카드구분코드
		NftCrdGrdCd:    pNftCrdMingReq.NftCrdGrdCd,    //NFT카드등급코드
		NftCrdAfltCd:   pNftCrdMingReq.NftCrdAfltCd,   //NFT카드계열코드
		NftCrdNm:       pNftCrdMingReq.NftCrdNm,       //NFT카드명
		NftCrdDestn:    pNftCrdMingReq.NftCrdDestn,    //NFT카드설명
		NftCrdStCd:     pNftCrdMingReq.NftCrdStCd,     //NFT카드상태코드
		BlkchnDvCd:     pNftCrdMingReq.BlkchnDvCd,     //블록체인구분코드
		SmctrtRegId:    pNftCrdMingReq.SmctrtRegId,    //스마트컨트랙트등록ID
		TrsnId:         pNftCrdMingReq.TrsnId,         //트랜잭션ID
		NftTknId:       newNftTknIdInfo.NftTknId,      //NFT토큰ID
		UtltyCrdMontYn: pNftCrdMingReq.UtltyCrdMontYn, //유틸리티카드장착여부
		Regdt:          srvrTime,                      //등록일
		Regr:           "",                            //등록자
	}

	if err := tx.Create(&cart).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdMing->dbmlmafianft.NftCrd", err.Error())
		tx.Rollback()
		return nftCrdMingReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// NFT카드 이미지 정보 생성
	cartImg := dbmlmafianft.NftCrdImg{
		NftCrdRegId:  nftCrdRegId,                 //카르텔등록ID
		ImgResolCd:   "CM00300001",                //이미지해상도코드
		ImgPhycPath:  "",                          //이미지물리경로
		ImgLogicPath: pNftCrdMingReq.NftCrdImgUrl, //이미지논리경로
		Regdt:        srvrTime,                    //등록일
		Regr:         "",                          //등록자
	}

	if err := tx.Create(&cartImg).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdMing->ddbmlmafianft.NftCrdImg", err.Error())
		tx.Rollback()
		return nftCrdMingReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "NftCrdMing->Commit Error", txErr.Error())
		return nftCrdMingReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 회신 정보 생성
	nftCrdMingReply.NftCrdNo = newNoInfo.NewNo
	nftCrdMingReply.NftTknId = newNftTknIdInfo.NftTknId
	nftCrdMingReply.TrsnId = pNftCrdMingReq.TrsnId

	return nftCrdMingReply, true, "", ""
}

// klaytnsdkservice.ExecTx를 이용한 스마트컨트랙트 함수 호출 예제
// func GetRemainTokenExample(db *gorm.DB, client web3.Client) (bool, string, string) {

// 	var smctrtAddr string
// 	// staking컨트랙트 주소 찾음
// 	dbSmctrtInfo := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300004'").Scan(&smctrtAddr)
// 	if err := dbSmctrtInfo.Error; err != nil {
// 		utility.PrintLog(bcncommon.SystemLogError, "GetRemainTokenExample-->Scan", err.Error())
// 		utility.PrintLog(bcncommon.SystemLogError, "", err.Error())
// 		return false, "", "일일 스테이킹 토큰을 가져오는 중에 오류가 발생했습니다."
// 	}

// 	keyPath := filepath.Join("BC00100001", "Italy", bcnmafiawlt.MasterAccounts[0]+".json")

// 	// 트랜잭션에 사용할 데이터들을 담음
// 	execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
// 		Account:  bcnmafiawlt.MasterAccounts[0], // 마스터 지갑
// 		To:       smctrtAddr,                    // 컨트랙트 주소
// 		RegID:    "Italy",                       // 마스터 회원등록ID <-- 임시로 사용
// 		FuncName: "remain",                      // 호출할 함수 이름
// 		Path:     keyPath,
// 		// ContractType: "Staking", // 컨트랙트 타입 <-- klaytnsdkutility.GetInputData에서 abi를 읽을 때 사용함
// 	}

// 	tx, errMsg := klaytnsdkservice.ExecTx(execTxInfo, client)
// 	if strings.Compare(errMsg, "") != 0 {
// 		utility.PrintLog(bcncommon.SystemLogError, "GetRemainTokenExample-->Scan", errMsg)
// 		utility.PrintLog(bcncommon.SystemLogError, "", errMsg)
// 		return false, "", "일일 스테이킹 토큰을 가져오는 중에 오류가 발생했습니다."
// 	}

// 	// 트랜잭션 상태 확인
// 	// WL00300001:전송중, WL00300002:성공, WL00300003:실패
// 	// 3초동안만 확인하고 그 안에 성공처리가 되지 않았을 경우엔 전송중으로 반환함
// 	txStatus := CheckTxStatus(tx, client)

// 	switch txStatus {
// 	case "WL00300001":
// 		/*
// 			트랜잭션 pending중일 때 처리
// 			Do something...
// 		*/
// 		return false, "", "트랜잭션이 아직 처리되지 않았습니다."

// 	case "WL00300003":
// 		/*
// 			트랜잭션 실패일 때 처리
// 			Do something...
// 		*/
// 		return false, "", "트랜잭션 처리중에 오류가 발생했습니다."
// 	}

// 	balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
// 		Account: bcnmafiawlt.MasterAccounts[0], // 마스터 지갑
// 		To:      smctrtAddr,                    // 컨트랙트 주소
// 	}

// 	// 마스터 계정의 토큰 보유량 확인
// 	holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, execTxInfo.ContractType, client)
// 	if strings.Compare(errMsg, "") != 0 {
// 		utility.PrintLog(bcncommon.SystemLogError, "GetRemainTokenExample-->BalanceOf", errMsg)
// 		return false, "", "토큰을 변환하는 중에 오류가 발생했습니다."
// 	}

// 	utility.PrintLog(bcncommon.SystemLogInfo, "GetRemainTokenExample-->holdTkn", holdTkn)

// 	/*
// 		현재까지의 스탭
// 			1. remain함수의 호출이 후에 트랜잭션 처리확인
// 			2. 마스터 계정의 토큰 보유량 확인

// 		해당 작업들이 모두 문제가 없을 때 이후 처리 코드 추가하여서 사용하시면 될 것 같습니다.
// 	*/

// 	return true, "", ""

// }

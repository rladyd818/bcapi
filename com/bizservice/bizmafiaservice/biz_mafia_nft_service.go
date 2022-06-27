package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafianft "bcapi/com/bizmodels/mafia/nft"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	"bcapi/lib/utility"
	"fmt"
	"strings"
	"time"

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

// function name : KlytMafNftDtlsInfoInqReqInfo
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
	nftCrdTx = nftCrdTx.Scan(&ret.KlytMafNftCrdInfo)
	if nftCrdTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytMafNftDtlsInfoInqReqInfo-->Select", nftCrdTx.Error.Error())
		return false, "", "", bmlmafianft.KlytMafNftDtlsInfoInqReply{}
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
		return false, "", "", bmlmafianft.KlytMafNftDtlsInfoInqReply{}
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
		return false, "", "", bmlmafianft.KlytMafNftDtlsInfoInqReply{}
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdTrscList == nil {
		ret.NftCrdTrscList = make([]bmlmafianft.NftCrdTrscList, 0)
	}

	return true, "", "", ret
}

// function name : GftListInqReqInfo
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
		return false, "", "", bmlmafianft.GftListInqReqInfoReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdGftTrscList == nil {
		ret.NftCrdGftTrscList = make([]bmlmafianft.NftCrdGftTrscList, 0)
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GftListInqReqInfo-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafianft.GftListInqReqInfoReply{}
	}

	ret.PageInfo.BefPage = pageInfo.PrevPage
	ret.PageInfo.NextPage = pageInfo.NextPage
	ret.PageInfo.Page = pageInfo.Page
	ret.PageInfo.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.TotRecCnt = pageInfo.TotalRows

	return true, "", "", ret
}

// function name : NftTrscListInqReqInfo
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
		return false, "", "", bmlmafianft.NftTrscListInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdTrscList == nil {
		ret.NftCrdTrscList = make([]bmlmafianft.NftCrdTrscList, 0)
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftTrscListInqReqInfo-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafianft.NftTrscListInqReply{}
	}

	ret.PageInfo.BefPage = pageInfo.PrevPage
	ret.PageInfo.NextPage = pageInfo.NextPage
	ret.PageInfo.Page = pageInfo.Page
	ret.PageInfo.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.TotRecCnt = pageInfo.TotalRows

	return true, "", "", ret
}

// function name : KlytUtltyNftDtlsInfoInqReqInfo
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
	nftCrdTx = nftCrdTx.Where("mmb_no = ? AND nft_crd_no = ? AND nft_crd_dv_cd = ?", pKlytUtltyNftDtlsInfoInq.MmbNo, pKlytUtltyNftDtlsInfoInq.NftCrdNo, "NF00100002")
	nftCrdTx = nftCrdTx.Scan(&ret)
	if nftCrdTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftDtlsInfoInqReqInfo-->Select", nftCrdTx.Error.Error())
		return false, "", "", bmlmafianft.KlytUtltyNftDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// function name : NftMainInfoInqReqInfo
// @Summary : db에서 회원번호에 해당하는 NFT메인정보관련 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bmlmafianft.NftMainInfoInqReply
func NftMainInfoInqReqInfo(db *gorm.DB, pKlytUtltyNftDtlsInfoInq *bmlmafianft.NftMainInfoInq) (bool, string, string, bmlmafianft.NftMainInfoInqReply) {
	var ret bmlmafianft.NftMainInfoInqReply

	// 프로필로 사용한 NFT카드 정보
	profileCrdTx := db.Select("nft_crd.nft_crd_no, nft_crd.nft_crd_nm, nft_crd_img.img_phyc_path, nft_crd.nft_crd_dv_cd, nft_crd.nft_crd_grd_cd, nft_crd.nft_crd_aflt_cd")
	profileCrdTx = profileCrdTx.Table("nft_crd")
	profileCrdTx = profileCrdTx.Joins("JOIN mmb_info ON mmb_info.prof_nft_crd_reg_id = nft_crd.nft_crd_reg_id AND mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	profileCrdTx = profileCrdTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	profileCrdTx = profileCrdTx.Where("mmb_no = ? AND nft_crd_dv_cd = ?", pKlytUtltyNftDtlsInfoInq.MmbNo, "NF00100001") // 카드구분코드가 "NFT 마피아 카드"이어야 함
	profileCrdTx = profileCrdTx.Scan(&ret.MafCrdInfo)
	if profileCrdTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->Select", profileCrdTx.Error.Error())
		return false, "", "", bmlmafianft.NftMainInfoInqReply{}
	}

	// 유틸리티 카드 정보
	utilityInfoTx := db.Select("nft_crd.nft_crd_no, nft_crd_img.img_phyc_path")
	utilityInfoTx = utilityInfoTx.Table("nft_crd")
	utilityInfoTx = utilityInfoTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	utilityInfoTx = utilityInfoTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	utilityInfoTx = utilityInfoTx.Where("mmb_no = ? AND nft_crd_dv_cd = ?", pKlytUtltyNftDtlsInfoInq.MmbNo, "NF00100002") // 카드구분코드가 "NFT 마피아 유틸리티 카드"이어야 함
	utilityInfoTx = utilityInfoTx.Scan(&ret.UtltyCrdList)
	if utilityInfoTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->Select", utilityInfoTx.Error.Error())
		return false, "", "", bmlmafianft.NftMainInfoInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.UtltyCrdList == nil {
		ret.UtltyCrdList = make([]bmlmafianft.UtltyCrdList, 0)
	}

	// 마피아 카드 정보
	mafCrdInfoTx := db.Select(`
		nft_crd.nft_crd_no, 
		nft_crd.nft_crd_nm, 
		nft_crd_img.img_phyc_path, 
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
	mafCrdInfoTx = mafCrdInfoTx.Scan(&ret.HoldMafCrdList)
	if mafCrdInfoTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->Select", mafCrdInfoTx.Error.Error())
		return false, "", "", bmlmafianft.NftMainInfoInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.HoldMafCrdList == nil {
		ret.HoldMafCrdList = make([]bmlmafianft.HoldMafCrdList, 0)
	}

	return true, "", "", ret
}

// function name : MmbUtltyNftCrdListInqInfo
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
		nft_crd_img.img_phyc_path,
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
	utilCrdInfoTx = utilCrdInfoTx.Where("mmb_no = ? AND nft_crd_dv_cd = ?", pMmbUtltyNftCrdListInq.MmbNo, "NF00100002")
	utilCrdInfoTx = utilCrdInfoTx.Scan(&ret.UtltyNftCrdList)
	if utilCrdInfoTx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdListInqInfo-->Select", utilCrdInfoTx.Error.Error())
		return false, "", "", bmlmafianft.MmbUtltyNftCrdListInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.UtltyNftCrdList == nil {
		ret.UtltyNftCrdList = make([]bmlmafianft.UtltyNftCrdList, 0)
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdListInqInfo-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafianft.MmbUtltyNftCrdListInqReply{}
	}

	ret.PageInfo.BefPage = pageInfo.PrevPage
	ret.PageInfo.NextPage = pageInfo.NextPage
	ret.PageInfo.Page = pageInfo.Page
	ret.PageInfo.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.TotRecCnt = pageInfo.TotalRows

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

// function name : MmbUtltyNftCrdRegReqJob
// @Summary : 유틸리티 NFT 카드를 요청받은 회원번호로 장착한다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string
func MmbUtltyNftCrdRegReqJob(db *gorm.DB, pMmbUtltyNftCrdRegInq *bmlmafianft.MmbUtltyNftCrdRegInq) (bool, string, string) {

	// 요청으로 들어온 등록해제여부 값 체크
	regRlsYn := strings.ToUpper(pMmbUtltyNftCrdRegInq.RegRlsYn)
	switch regRlsYn {
	case "Y", "N":
	default:
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Exec", "'reg_release_fg' is not Y or N")
		return false, "", ""
	}

	// nft_crd 카드구분코드가 유틸리티에 해당하는 것만 상태 변경
	// gorm에서 update와 join을 함께 사용할 수 있는 방법이 Exec이나 Raw밖에 없는 듯...
	utilCrdReg := db.Exec(`
		UPDATE nft_crd
		JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id
		SET utlty_crd_mont_yn = ?, nft_crd.moddt = ?
		WHERE nft_crd_no = ? AND mmb_info.mmb_no = ? AND nft_crd_dv_cd = ?
	`, regRlsYn, time.Now(), pMmbUtltyNftCrdRegInq.UtltyNftCrdNo, pMmbUtltyNftCrdRegInq.MmbNo, "NF00100002")

	// 에러
	if utilCrdReg.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Exec", utilCrdReg.Error.Error())
		return false, "", ""
	}

	// 업데이트 조건에 부합하는 데이터가 존재하지 않을 시
	if utilCrdReg.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogInfo, "MmbUtltyNftCrdRegReqJob-->Exec result", "업데이트 조건에 부합하는 데이터 없음")
		return false, "", ""
	}

	return true, "", ""
}

// function name : KlytGftReqJob
// @Summary : 다른 이용자에게 NFT를 선물한다.
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string
func KlytGftReqJob(db *gorm.DB, pKlytGftReq *bmlmafianft.KlytGftReq) (bool, string, string) {

	var (
		nftCrdRegId, mmbRegId, giftMmbRegId string
		nftTknId                            int
		nowTime                             = time.Now()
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
		return false, "", ""
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytGftReqJob-->Exec result", "업데이트 조건에 부합하는 데이터 없음")
		return false, "", ""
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
		return false, "", ""
	}

	err := row.Scan(&nftCrdRegId, &nftTknId, &mmbRegId, &giftMmbRegId)
	if err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytGftReqJob-->Scan", err.Error())
		return false, "", ""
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
		return false, "", ""
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := dbGiftReqTx.Commit().Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytGftReqJob-->Commit", err.Error())
		return false, "", ""
	}

	return true, "", ""
}

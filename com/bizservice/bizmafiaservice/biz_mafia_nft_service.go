package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bizmafianft "bcapi/com/bizmodels/mafia/nft"
	"bcapi/database/dbmodels/mafia/nft"
	"bcapi/lib/utility"
	"fmt"
	"strconv"

	"gorm.io/gorm"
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

// function name : KlaytnmafinftdetilinfoinquiryInfo
// @Summary : db에서 NFT카드번호에 해당하는 상세정보 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bizmafianft.Klaytnmafinftdetilinfoinquiryres
func KlaytnmafinftdetilinfoinquiryInfo(db *gorm.DB, m bizmafianft.Klaytnmafinftdetilinfoinquiry) (bool, string, string, bizmafianft.Klaytnmafinftdetilinfoinquiryres) {
	var nftCrd nft.NftCrd

	// 카드 정보
	nftCrdTx := db.Select("nft_crd.nft_crd_nm, nft_crd.nft_crd_destn, smctrt_info.smctrt_addr, nft_crd.nft_tkn_id, mmb_info.nick")
	nftCrdTx = nftCrdTx.Table("nft_crd")
	nftCrdTx = nftCrdTx.Joins("JOIN mmb_info ON nft_crd.cur_ownr_mmb_reg_id = mmb_info.mmb_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN smctrt_info ON nft_crd.smctrt_reg_id = smctrt_info.smctrt_reg_id")
	nftCrdTx = nftCrdTx.Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ?", m.NftCrdNo, m.MmbNo)
	rows, errCrd := nftCrdTx.Scan(&nftCrd).Rows()
	if errCrd != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Klaytnmafinftdetilinfoinquiry-->Select", errCrd.Error())
		return false, "", "", bizmafianft.Klaytnmafinftdetilinfoinquiryres{}
	}

	var ret bizmafianft.Klaytnmafinftdetilinfoinquiryres
	for rows.Next() {
		err := rows.Scan(&ret.NftCrdNm, &ret.NftCrdDestn, &ret.SmctrtAddr, &ret.NftTknId, &ret.OwnrNick)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "Klaytnmafinftdetilinfoinquiry-->Scan", err.Error())
			return false, "", "", bizmafianft.Klaytnmafinftdetilinfoinquiryres{}
		}

		fmt.Println("nftnft_crd_nmCrd: " + ret.NftCrdNm + "\nnft_crd_destn: " + ret.NftCrdDestn + "\nsmctrt_reg_id: " + ret.SmctrtAddr + "\nnft_tkn_id: " + ret.NftTknId + "\ncur_ownr_mmb_reg_id: " + ret.OwnrNick)
	}

	// 선물 내역
	var giftTrscInfo nft.NftCrdGftTrscInfo
	giftTx := db.Order("gft_trddy ASC").Select("gft_trddy, udtk_mmb_reg_id, tnsf_mmb_reg_id, gft_trsc_st_cd").Table("nft_crd_gft_trsc_info").Where("nft_crd_reg_id = ?", m.NftCrdNo).Limit(3)
	rows, errGft := giftTx.Scan(&giftTrscInfo).Rows()
	if errGft != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Klaytnmafinftdetilinfoinquiry-->Select", errGft.Error())
		return false, "", "", bizmafianft.Klaytnmafinftdetilinfoinquiryres{}
	}

	for rows.Next() {
		var nftCrdGft bizmafianft.Intogiftquiry
		err := rows.Scan(&nftCrdGft.GftDtm, &nftCrdGft.FromNick, &nftCrdGft.ToNick, &nftCrdGft.StNm)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "Klaytnmafinftdetilinfoinquiry-->Scan", err.Error())
			return false, "", "", bizmafianft.Klaytnmafinftdetilinfoinquiryres{}
		}

		ret.NftCrdGftTrscList = append(ret.NftCrdGftTrscList, nftCrdGft)
	}

	// 입출금 내역
	var crdTrscInfo nft.NftCrdTrscInfo
	crdTrscTx := db.Order("trddy asc").Select("trddy, udtk_mmb_reg_id, nft_trsc_st_cd").Table("nft_crd_trsc_info").Where("nft_crd_reg_id = ?", m.NftCrdNo).Limit(3)
	rows, errCrdTrsc := crdTrscTx.Scan(&crdTrscInfo).Rows()
	if errGft != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Klaytnmafinftdetilinfoinquiry-->Select", errCrdTrsc.Error())
		return false, "", "", bizmafianft.Klaytnmafinftdetilinfoinquiryres{}
	}

	for rows.Next() {
		var nftCrdTrsc bizmafianft.IntoNftquiry
		err := rows.Scan(&nftCrdTrsc)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "Klaytnmafinftdetilinfoinquiry-->Scan", err.Error())
			return false, "", "", bizmafianft.Klaytnmafinftdetilinfoinquiryres{}
		}

		ret.NftCrdTrscList = append(ret.NftCrdTrscList, nftCrdTrsc)
	}

	return true, "", "", ret
}

// function name : GiftlistinquiryInfo
// @Summary : db에서 NFT카드번호에 해당하는 선물목록 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bizmafianft.Giftlistinquiryres
func GiftlistinquiryInfo(db *gorm.DB, m bizmafianft.Giftlistinquiry) (bool, string, string, bizmafianft.Giftlistinquiryres) {
	var giftInfo nft.NftCrdGftTrscInfo

	pageRecNum, err := strconv.Atoi(m.Pagerecnum)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Giftlistinquiry-->Atoi", err.Error())
		return false, "", "", bizmafianft.Giftlistinquiryres{}
	}

	pageNo, err := strconv.Atoi(m.PageNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Giftlistinquiry-->Atoi", err.Error())
		return false, "", "", bizmafianft.Giftlistinquiryres{}
	}

	offset := (pageNo - 1) * pageRecNum

	pageInfo := utility.Pagination{Offset: offset, Page: pageNo, PageSize: pageRecNum, Sort: "gft_trddy ASC"}
	db.Table("nft_crd_gft_trsc_info").Where("nft_crd_reg_id = ?", m.NftCrdNo).Count(&pageInfo.TotalRows) // 조건에 부합하는 레코드 총 개수 카운팅

	subQuery1 := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = tnsf_mmb_reg_id")
	subQuery2 := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id")
	giftTx := db.Scopes(utility.Paginate(&pageInfo))
	giftTx = giftTx.Select("gft_trddy, (?), (?), gft_trsc_st_cd", subQuery1, subQuery2)
	giftTx = giftTx.Table("nft_crd_gft_trsc_info")
	giftTx = giftTx.Where("nft_crd_reg_id = ?", m.NftCrdNo)
	rows, errGft := giftTx.Scan(&giftInfo).Rows()
	if errGft != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Giftlistinquiry-->Select", errGft.Error())
		return false, "", "", bizmafianft.Giftlistinquiryres{}
	}

	var ret bizmafianft.Giftlistinquiryres
	for rows.Next() {
		var nftCrdGft bizmafianft.Intogiftquiry
		err := rows.Scan(&nftCrdGft.GftDtm, &nftCrdGft.FromNick, &nftCrdGft.ToNick, &nftCrdGft.StNm)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "Giftlistinquiry-->Scan", err.Error())
			return false, "", "", bizmafianft.Giftlistinquiryres{}
		}

		ret.NftCrdGftTrscList = append(ret.NftCrdGftTrscList, nftCrdGft)
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Giftlistinquiry-->ReadyForReturn", err.Error())
		return false, "", "", bizmafianft.Giftlistinquiryres{}
	}

	ret.BefPage = strconv.Itoa(pageInfo.PrevPage)
	ret.NextPage = strconv.Itoa(pageInfo.NextPage)
	ret.Page = strconv.Itoa(pageInfo.Page)
	ret.TotPageCnt = strconv.Itoa(pageInfo.TotalPages)
	ret.TotRecCnt = strconv.Itoa(int(pageInfo.TotalRows))

	return true, "", "", ret
}

// function name : NfttransactionlistinquiryInfo
// @Summary : db에서 NFT카드번호에 해당하는 카드거래목록 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bizmafianft.Nfttransactionlistinquiryres
func NfttransactionlistinquiryInfo(db *gorm.DB, m bizmafianft.Nfttransactionlistinquiry) (bool, string, string, bizmafianft.Nfttransactionlistinquiryres) {
	var trscInfo nft.NftCrdTrscInfo

	pageRecNum, err := strconv.Atoi(m.Pagerecnum)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Nfttransactionlistinquiry-->Atoi", err.Error())
		return false, "", "", bizmafianft.Nfttransactionlistinquiryres{}
	}

	pageNo, err := strconv.Atoi(m.PageNo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Nfttransactionlistinquiry-->Atoi", err.Error())
		return false, "", "", bizmafianft.Nfttransactionlistinquiryres{}
	}

	offset := (pageNo - 1) * pageRecNum

	pageInfo := utility.Pagination{Offset: offset, Page: pageNo, PageSize: pageRecNum, Sort: "trddy ASC"}
	db.Table("nft_crd_trsc_info").Where("nft_crd_reg_id = ?", m.NftCrdNo).Count(&pageInfo.TotalRows) // 조건에 부합하는 레코드 총 개수 카운팅

	subQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id") // 양수인 회원등록ID
	giftTx := db.Scopes(utility.Paginate(&pageInfo))
	giftTx = giftTx.Select("trddy, trsn_id, (?), nft_trsc_st_cd", subQuery)
	giftTx = giftTx.Table("nft_crd_trsc_info")
	giftTx = giftTx.Where("nft_crd_reg_id = ?", m.NftCrdNo)
	rows, errGft := giftTx.Scan(&trscInfo).Rows()
	if errGft != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Nfttransactionlistinquiry-->Select", errGft.Error())
		return false, "", "", bizmafianft.Nfttransactionlistinquiryres{}
	}

	var ret bizmafianft.Nfttransactionlistinquiryres
	for rows.Next() {
		var crdTrscInfo bizmafianft.IntoNftquiry
		err := rows.Scan(&crdTrscInfo.DptwdlDtm, &crdTrscInfo.TrscId, &crdTrscInfo.ToNick, &crdTrscInfo.StNm)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "Nfttransactionlistinquiry-->Scan", err.Error())
			return false, "", "", bizmafianft.Nfttransactionlistinquiryres{}
		}

		ret.NftCrdTrscList = append(ret.NftCrdTrscList, crdTrscInfo)
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Nfttransactionlistinquiry-->ReadyForReturn", err.Error())
		return false, "", "", bizmafianft.Nfttransactionlistinquiryres{}
	}

	ret.BefPage = strconv.Itoa(pageInfo.PrevPage)
	ret.NextPage = strconv.Itoa(pageInfo.NextPage)
	ret.Page = strconv.Itoa(pageInfo.Page)
	ret.TotPageCnt = strconv.Itoa(pageInfo.TotalPages)
	ret.TotRecCnt = strconv.Itoa(int(pageInfo.TotalRows))

	return true, "", "", ret
}

// function name : NfttransactionlistinquiryInfo
// @Summary : db에서 NFT카드번호에 해당하는 카드거래목록 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bizmafianft.Nfttransactionlistinquiryres
func KlaytnutiltynftinfoinquiryInfo(db *gorm.DB, m bizmafianft.Klaytnutiltynftinfoinquiry) (bool, string, string, bizmafianft.Klaytnutiltynftinfoinquiryres) {
	var nftCrd nft.NftCrd

	nftCrdTx := db.Select("nft_crd.nft_crd_nm, nft_crd.nft_crd_destn, mmb_info.nick, smctrt_info.smctrt_addr, nft_crd.nft_tkn_id")
	nftCrdTx = nftCrdTx.Table("nft_crd")
	nftCrdTx = nftCrdTx.Joins("JOIN mmb_info ON nft_crd.cur_ownr_mmb_reg_id = mmb_info.mmb_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN smctrt_info ON nft_crd.smctrt_reg_id = smctrt_info.smctrt_reg_id")
	nftCrdTx = nftCrdTx.Where("cur_ownr_mmb_reg_id = ? AND nft_crd_no = ?", m.MmbNo, m.NftCrdNo)
	rows, errGft := nftCrdTx.Scan(&nftCrd).Rows()
	if errGft != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlaytnutiltynftinfoinquiryInfo-->Select", errGft.Error())
		return false, "", "", bizmafianft.Klaytnutiltynftinfoinquiryres{}
	}

	var ret bizmafianft.Klaytnutiltynftinfoinquiryres
	for rows.Next() {
		err := rows.Scan(&ret.NftCrdNm, &ret.NftCrdDestn, &ret.OwnrNick, &ret.SmctrtAddr, &ret.NftTknId)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlaytnutiltynftinfoinquiryInfo-->Scan", err.Error())
			return false, "", "", bizmafianft.Klaytnutiltynftinfoinquiryres{}
		}
	}

	return true, "", "", ret
}

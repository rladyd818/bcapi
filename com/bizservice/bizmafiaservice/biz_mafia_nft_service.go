package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bizmafianft "bcapi/com/bizmodels/mafia/nft"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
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
	var nftCrd dbmlmafianft.NftCrd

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
	var giftTrscInfo dbmlmafianft.NftCrdGftTrscInfo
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
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdGftTrscList == nil {
		ret.NftCrdGftTrscList = make([]bizmafianft.Intogiftquiry, 0)
	}

	// 입출금 내역
	var crdTrscInfo dbmlmafianft.NftCrdTrscInfo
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
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdTrscList == nil {
		ret.NftCrdTrscList = make([]bizmafianft.IntoNftquiry, 0)
	}

	return true, "", "", ret
}

// function name : GiftlistinquiryInfo
// @Summary : db에서 NFT카드번호에 해당하는 선물목록 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bizmafianft.Giftlistinquiryres
func GiftlistinquiryInfo(db *gorm.DB, m bizmafianft.Giftlistinquiry) (bool, string, string, bizmafianft.Giftlistinquiryres) {
	var giftInfo dbmlmafianft.NftCrdGftTrscInfo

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
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdGftTrscList == nil {
		ret.NftCrdGftTrscList = make([]bizmafianft.Intogiftquiry, 0)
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
	var trscInfo dbmlmafianft.NftCrdTrscInfo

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
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdTrscList == nil {
		ret.NftCrdTrscList = make([]bizmafianft.IntoNftquiry, 0)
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
	var nftCrd dbmlmafianft.NftCrd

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

// function name : NftmaininfoinquiryReq
// @Summary : db에서 회원번호에 해당하는 NFT메인정보관련 데이터를 가져온다
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, bizmafianft.NftMainInfoInqReply
func NftmaininfoinquiryInfo(db *gorm.DB, m bizmafianft.NftMainInfoInqReq) (bool, string, string, bizmafianft.NftMainInfoInqReply) {
	var ret bizmafianft.NftMainInfoInqReply

	// 프로필로 사용한 NFT카드 정보
	profileCrdTx := db.Select("nft_crd.nft_crd_no, nft_crd.nft_crd_nm, nft_crd_img.img_phyc_path, nft_crd.nft_crd_dv_cd, nft_crd.nft_crd_grd_cd, nft_crd.nft_crd_aflt_cd, nft_crd.nft_crd_reg_id")
	profileCrdTx = profileCrdTx.Table("nft_crd")
	profileCrdTx = profileCrdTx.Joins("JOIN mmb_info ON mmb_info.prof_nft_crd_reg_id = nft_crd.nft_crd_reg_id AND mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	profileCrdTx = profileCrdTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	profileCrdTx = profileCrdTx.Where("cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd = ?", m.MmbNo, "NF00100001") // 카드구분코드가 "NFT 마피아 카드"이어야 함
	rows, errProfileCrdTx := profileCrdTx.Rows()
	if errProfileCrdTx != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errProfileCrdTx.Error())
		return false, "", "", bizmafianft.NftMainInfoInqReply{}
	}

	var profileCrdRegID string // 마피아 카드 정보를 가져올 때 프로필로 등록한 카드는 제외하고 가져오기 위해서 사용
	var mafCrdInfo bizmafianft.MafCrdInfo
	for rows.Next() {
		err := rows.Scan(&mafCrdInfo.MafNftCrdNo, &mafCrdInfo.MafNftCrdNm, &mafCrdInfo.MafNftCrdImgUrl, &mafCrdInfo.MafNftCrdDvCd, &mafCrdInfo.MafNftCrdGrdCd, &mafCrdInfo.MafNftCrdAfltCd, &profileCrdRegID)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
			return false, "", "", bizmafianft.NftMainInfoInqReply{}
		}
		ret.MafCrdInfo = mafCrdInfo
	}

	// 유틸리티 카드 정보
	utilityInfoTx := db.Select("nft_crd.nft_crd_no, nft_crd_img.img_phyc_path")
	utilityInfoTx = utilityInfoTx.Table("nft_crd")
	utilityInfoTx = utilityInfoTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	utilityInfoTx = utilityInfoTx.Where("cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd = ?", m.MmbNo, "NF00100002") // 카드구분코드가 "NFT 마피아 유틸리티 카드"이어야 함
	rows, errUtilityInfo := utilityInfoTx.Rows()
	if errUtilityInfo != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errUtilityInfo.Error())
		return false, "", "", bizmafianft.NftMainInfoInqReply{}
	}

	var utilityInfo bizmafianft.UtltyCrdList
	for rows.Next() {
		err := rows.Scan(&utilityInfo.UtltyNftCrdNo, &utilityInfo.UtltyNftCrdImgUrl)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
			return false, "", "", bizmafianft.NftMainInfoInqReply{}
		}
		ret.UtltyCrdList = append(ret.UtltyCrdList, utilityInfo)
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.UtltyCrdList == nil {
		ret.UtltyCrdList = make([]bizmafianft.UtltyCrdList, 0)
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
			WHEN 'NF00300004' THEN '보유중' 
			WHEN 'NF00300005' THEN '스테이킹중' 
		END) AS nft_crd_st_cd`)
	mafCrdInfoTx = mafCrdInfoTx.Table("nft_crd")
	mafCrdInfoTx = mafCrdInfoTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	mafCrdInfoTx = mafCrdInfoTx.Where("cur_ownr_mmb_reg_id = ? AND nft_crd.nft_crd_reg_id != ?", m.MmbNo, profileCrdRegID) // 카드구분코드가 "NFT 마피아 유틸리티 카드"이어야 함
	rows, errGft := mafCrdInfoTx.Rows()
	if errGft != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Select", errGft.Error())
		return false, "", "", bizmafianft.NftMainInfoInqReply{}
	}

	var holdMafCrd bizmafianft.HoldMafCrdList
	for rows.Next() {
		err := rows.Scan(&holdMafCrd.NftCrdNo, &holdMafCrd.NftCrdNm, &holdMafCrd.NftCrdImgUrl, &holdMafCrd.NftCrdDvCd, &holdMafCrd.NftCrdGrdCd, &holdMafCrd.NftCrdAfltCd, &holdMafCrd.StkYn)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "NftmaininfoinquiryReq-->Scan", err.Error())
			return false, "", "", bizmafianft.NftMainInfoInqReply{}
		}
		ret.HoldMafCrdList = append(ret.HoldMafCrdList, holdMafCrd)
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.HoldMafCrdList == nil {
		ret.HoldMafCrdList = make([]bizmafianft.HoldMafCrdList, 0)
	}

	return true, "", "", ret
}

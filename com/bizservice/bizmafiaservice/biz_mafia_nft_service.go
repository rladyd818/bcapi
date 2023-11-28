package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafianft "bcapi/com/bizmodels/mafia/nft"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/polygonsdk/polygonsdkservice"
	"bcapi/lib/utility"
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"github.com/pquerna/otp/totp"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func init() {
}

// function name :
// @Summary :
// @Description :
func nftfunctionname(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// KlytAddrInfoInqReqInfo : Klaytn 주소 정보 조회
// @Summary : db에서 회원등록id에 해당하는 지갑주소를 가져온다.
// @Description :
func KlytAddrInfoInqReqInfo(db *gorm.DB, pKlytAddrInfoInq *bmlmafianft.KlytAddrInfoInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafianft.KlytAddrInfoInqReply) {
	var ret bmlmafianft.KlytAddrInfoInqReply

	var wltsInfo []dbmlmafiawlt.MmbWlt
	dbWltAddrtx := db.Select("wlt_addr, wlt_st_cd")
	dbWltAddrtx = dbWltAddrtx.Table("mmb_wlt")
	dbWltAddrtx = dbWltAddrtx.Where(`mmb_reg_id = ? AND blkchn_dv_cd = ?`, pMmbInfo.MmbRegId, pKlytAddrInfoInq.BlkchnDvCd)
	dbWltAddrtx = dbWltAddrtx.Find(&wltsInfo)
	if err := dbWltAddrtx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytAddrInfoInqReqInfo-->Find")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafianft.KlytAddrInfoInqReply{}
	}

	// 지갑을 못 찾았을 때
	if dbWltAddrtx.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytAddrInfoInqReqInfo-->Find result 0")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900009, dbWltAddrtx.RowsAffected)
		return false, bcnmafiacommon.E000900009, bcnmafiacommon.E000900009Msg, bmlmafianft.KlytAddrInfoInqReply{}
	}

	// 지갑 상태 코드에 따른 분기
	var (
		resultFlag    = true
		errCd, errMsg string
	)

	for _, wltInfo := range wltsInfo {
		switch wltInfo.WltStCd {
		case bcnmafiacommon.WltStatusUse:
			ret.WltAddr = "0x" + wltInfo.WltAddr

		case bcnmafiacommon.WltStatusNotUse, bcnmafiacommon.WltStatusBlocked:
			resultFlag = false
			errCd = bcnmafiacommon.E000900005
			errMsg = bcnmafiacommon.E000900005Msg
		}
	}

	return resultFlag, errCd, errMsg, ret
}

// AddrInfoInqReqInfo : 주소 정보 조회 요청 정보
// @Summary : db에서 회원등록id에 해당하는 지갑주소를 가져온다.
// @Description :
func AddrInfoInqReqInfo(db *gorm.DB, pAddrInfoInq *bmlmafianft.AddrInfoInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafianft.AddrInfoInqReply) {

	var ret bmlmafianft.AddrInfoInqReply
	dbWltAddrtx := db.Select("wlt_addr")
	dbWltAddrtx = dbWltAddrtx.Table("mmb_wlt")
	dbWltAddrtx = dbWltAddrtx.Where(`mmb_reg_id = ? AND blkchn_dv_cd = ? AND wlt_st_cd = ?`, pMmbInfo.MmbRegId, pAddrInfoInq.BlkchnDvCd, bcnmafiacommon.WltStatusUse)
	if tx := dbWltAddrtx.Find(&ret); tx.Error != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AddrInfoInqReqInfo-->Find", tx.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, tx.Error.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafianft.AddrInfoInqReply{}
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "AddrInfoInqReqInfo-->Find result", "cannot found wlt_addr")
		return true, "", "", bmlmafianft.AddrInfoInqReply{}
	}

	ret.WltAddr = "0x" + ret.WltAddr

	return true, "", "", ret
}

// KlytMafNftDtlsInfoInqReqInfo : Klaytn 마피아 NFT 상세 정보 조회
// @Summary : db에서 NFT카드번호에 해당하는 상세정보 데이터를 가져온다
// @Description :
func KlytMafNftDtlsInfoInqReqInfo(db *gorm.DB, pKlytMafNftDtlsInfo *bmlmafianft.KlytMafNftDtlsInfo, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafianft.KlytMafNftDtlsInfoInqReply) {
	var ret bmlmafianft.KlytMafNftDtlsInfoInqReply

	// 카드 정보
	nftCrdTx := db.Select("nc.nft_crd_nm, nc.nft_crd_destn, nci.img_logic_path as nft_crd_img_url, nc.nft_crd_dv_cd, nc.nft_crd_grd_cd, nc.nft_crd_aflt_cd, si.smctrt_addr, nc.nft_tkn_id, mi.nick as ownr_nick, CASE WHEN mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id THEN 'Y' ELSE 'N' END as main_crd_yn")
	nftCrdTx = nftCrdTx.Table("nft_crd nc")
	nftCrdTx = nftCrdTx.Joins("JOIN mmb_info mi ON nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN smctrt_info si ON nc.smctrt_reg_id = si.smctrt_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	nftCrdTx = nftCrdTx.Where("nft_crd_no = ? AND mmb_reg_id = ?", pKlytMafNftDtlsInfo.NftCrdNo, pMmbInfo.MmbRegId)
	nftCrdTx = nftCrdTx.Find(&ret.KlytMafNftCrdInfo)
	if err := nftCrdTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytMafNftDtlsInfoInqReqInfo-->Select", "card_number", pKlytMafNftDtlsInfo.NftCrdNo, "member_number", pKlytMafNftDtlsInfo.MmbNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.KlytMafNftDtlsInfoInqReply{}
	}

	if strings.Compare(ret.KlytMafNftCrdInfo.NftCrdDvCd, "NF00100004") == 0 {
		ret.KlytMafNftCrdInfo.SmctrtAddr = ""
	} else {
		// 스테이킹여부
		// 스테이킹중인지 확인 - 해당 카드의 스테이킹 이력이 아예 없는 경우도 있으므로 따로 뺌
		var targetCrdStkCnt int64
		dbStkHistInfo := db.Model(dbmlmafiastk.MmbNftCrdStkHist{}).Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mmb_nft_crd_stk_hist.nft_crd_reg_id").Where("nc.nft_crd_no = ? AND nft_crd_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", pKlytMafNftDtlsInfo.NftCrdNo, pMmbInfo.MmbRegId).Count(&targetCrdStkCnt)
		if err := dbStkHistInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytNftTrscReqJob-->Count", "nft_crd_no", pKlytMafNftDtlsInfo.NftCrdNo, "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
			return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.KlytMafNftDtlsInfoInqReply{}
		}

		if targetCrdStkCnt > 0 {
			ret.KlytMafNftCrdInfo.StkYn = "Y"
		} else {
			ret.KlytMafNftCrdInfo.StkYn = "N"
		}
	}

	// 선물 내역
	giftTnsfNickSubQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = tnsf_mmb_reg_id")
	giftUdtkNickSubQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id")
	giftTx := db.Order("gft_trddy DESC")
	giftTx = giftTx.Select(`
		DATE_FORMAT(gft_trddy, '%Y.%m.%d %T') as gft_trddy,
		(?) as nick,
		(?) as nick,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = gft_trsc_st_cd) as gft_trsc_st_cd`, giftTnsfNickSubQuery, giftUdtkNickSubQuery)
	giftTx = giftTx.Table("nft_crd_gft_trsc_info")
	giftTx = giftTx.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_gft_trsc_info.nft_crd_reg_id")
	giftTx = giftTx.Where("nft_crd_no = ?", pKlytMafNftDtlsInfo.NftCrdNo)
	giftTx = giftTx.Scan(&ret.NftCrdGftTrscList)
	if err := giftTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytMafNftDtlsInfoInqReqInfo-->Select", "card_number", pKlytMafNftDtlsInfo.NftCrdNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800002, err.Error())
		return false, bcnmafiacommon.E000800002, bcnmafiacommon.E000800002Msg, bmlmafianft.KlytMafNftDtlsInfoInqReply{}
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdGftTrscList == nil {
		ret.NftCrdGftTrscList = make([]bmlmafianft.NftCrdGftTrscList, 0)
	}

	// 입출금 내역
	crdUdtkNickSubQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id")
	crdTrscTx := db.Order("trddy DESC")
	crdTrscTx = crdTrscTx.Select(`
		DATE_FORMAT(trddy, '%Y.%m.%d %T') as trddy,
		(?) as nick,
		IFNULL((SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_trsc_st_cd), "") as nft_trsc_st_cd,
		pch_trsn_id`, crdUdtkNickSubQuery)
	crdTrscTx = crdTrscTx.Table("nft_crd_trsc_info")
	crdTrscTx = crdTrscTx.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_trsc_info.nft_crd_reg_id")
	crdTrscTx = crdTrscTx.Where("nft_crd_no = ?", pKlytMafNftDtlsInfo.NftCrdNo)
	crdTrscTx = crdTrscTx.Scan(&ret.NftCrdTrscList)
	if err := crdTrscTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytMafNftDtlsInfoInqReqInfo-->Select", "card_number", pKlytMafNftDtlsInfo.NftCrdNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800003, err.Error())
		return false, bcnmafiacommon.E000800003, bcnmafiacommon.E000800003Msg, bmlmafianft.KlytMafNftDtlsInfoInqReply{}
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdTrscList == nil {
		ret.NftCrdTrscList = make([]bmlmafianft.NftCrdTrscList, 0)
	}

	return true, "", "", ret
}

// MafNftDtlsInfoInqReqInfo : 마피아 NFT 상세 정보 조회
// @Summary : db에서 NFT카드번호에 해당하는 상세정보 데이터를 가져온다
// @Description :
func MafNftDtlsInfoInqReqInfo(db *gorm.DB, pMafNftDtlsInfo *bmlmafianft.MafNftDtlsInfo, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafianft.MafNftDtlsInfoInqReply) {
	var ret bmlmafianft.MafNftDtlsInfoInqReply

	// 카드 정보
	nftCrdTx := db.Select("nc.nft_crd_nm, nc.nft_crd_destn, nci.img_logic_path as nft_crd_img_url, nc.nft_crd_dv_cd, nc.nft_crd_grd_cd, nc.nft_crd_aflt_cd, si.smctrt_addr, nc.nft_tkn_id, mi.nick as ownr_nick, CASE WHEN mi.prof_nft_crd_reg_id = nc.nft_crd_reg_id THEN 'Y' ELSE 'N' END as main_crd_yn")
	nftCrdTx = nftCrdTx.Table("nft_crd nc")
	nftCrdTx = nftCrdTx.Joins("JOIN mmb_info mi ON nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN smctrt_info si ON nc.smctrt_reg_id = si.smctrt_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	nftCrdTx = nftCrdTx.Where("nft_crd_no = ? AND mmb_reg_id = ?", pMafNftDtlsInfo.NftCrdNo, pMmbInfo.MmbRegId)
	nftCrdTx = nftCrdTx.Find(&ret.MafNftCrdInfo)
	if err := nftCrdTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftDtlsInfoInqReqInfo-->Select", "card_number", pMafNftDtlsInfo.NftCrdNo, "member_number", pMafNftDtlsInfo.MmbNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.MafNftDtlsInfoInqReply{}
	}

	if strings.Compare(ret.MafNftCrdInfo.NftCrdDvCd, "NF00100004") == 0 {
		ret.MafNftCrdInfo.SmctrtAddr = ""
	} else {
		// 스테이킹여부
		// 스테이킹중인지 확인 - 해당 카드의 스테이킹 이력이 아예 없는 경우도 있으므로 따로 뺌
		var targetCrdStkCnt int64
		dbStkHistInfo := db.Model(dbmlmafiastk.MmbNftCrdStkHist{}).Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mmb_nft_crd_stk_hist.nft_crd_reg_id").Where("nc.nft_crd_no = ? AND nft_crd_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", pMafNftDtlsInfo.NftCrdNo, pMmbInfo.MmbRegId).Count(&targetCrdStkCnt)
		if err := dbStkHistInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftDtlsInfoInqReqInfo-->Count", "nft_crd_no", pMafNftDtlsInfo.NftCrdNo, "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
			return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.MafNftDtlsInfoInqReply{}
		}

		if targetCrdStkCnt > 0 {
			ret.MafNftCrdInfo.StkYn = "Y"
		} else {
			ret.MafNftCrdInfo.StkYn = "N"
		}
	}

	// 선물 내역
	giftTnsfNickSubQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = tnsf_mmb_reg_id")
	giftUdtkNickSubQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id")
	giftTx := db.Order("gft_trddy DESC")
	giftTx = giftTx.Select(`
		DATE_FORMAT(gft_trddy, '%Y.%m.%d %T') as gft_trddy,
		(?) as nick,
		(?) as nick,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = gft_trsc_st_cd) as gft_trsc_st_cd`, giftTnsfNickSubQuery, giftUdtkNickSubQuery)
	giftTx = giftTx.Table("nft_crd_gft_trsc_info")
	giftTx = giftTx.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_gft_trsc_info.nft_crd_reg_id")
	giftTx = giftTx.Where("nft_crd_no = ?", pMafNftDtlsInfo.NftCrdNo)
	giftTx = giftTx.Scan(&ret.NftCrdGftTrscList)
	if err := giftTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftDtlsInfoInqReqInfo-->Select", "card_number", pMafNftDtlsInfo.NftCrdNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800002, err.Error())
		return false, bcnmafiacommon.E000800002, bcnmafiacommon.E000800002Msg, bmlmafianft.MafNftDtlsInfoInqReply{}
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdGftTrscList == nil {
		ret.NftCrdGftTrscList = make([]bmlmafianft.NftCrdGftTrscList, 0)
	}

	// 입출금 내역
	crdUdtkNickSubQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id")
	crdTrscTx := db.Order("trddy DESC")
	crdTrscTx = crdTrscTx.Select(`
		DATE_FORMAT(trddy, '%Y.%m.%d %T') as trddy,
		(?) as nick,
		IFNULL((SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_trsc_st_cd), "") as nft_trsc_st_cd,
		pch_trsn_id`, crdUdtkNickSubQuery)
	crdTrscTx = crdTrscTx.Table("nft_crd_trsc_info")
	crdTrscTx = crdTrscTx.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_trsc_info.nft_crd_reg_id")
	crdTrscTx = crdTrscTx.Where("nft_crd_no = ?", pMafNftDtlsInfo.NftCrdNo)
	crdTrscTx = crdTrscTx.Scan(&ret.NftCrdTrscList)
	if err := crdTrscTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftDtlsInfoInqReqInfo-->Select", "card_number", pMafNftDtlsInfo.NftCrdNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800003, err.Error())
		return false, bcnmafiacommon.E000800003, bcnmafiacommon.E000800003Msg, bmlmafianft.MafNftDtlsInfoInqReply{}
	}
	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdTrscList == nil {
		ret.NftCrdTrscList = make([]bmlmafianft.NftCrdTrscList, 0)
	}

	return true, "", "", ret
}

// CartNftDtlsInfoInqReqInfo : 카르텔 NFT 상세 정보 조회
// @Summary : db에서 카르텔 NFT카드번호에 해당하는 상세정보 데이터를 가져온다
// @Description :
func CartNftDtlsInfoInqReqInfo(db *gorm.DB, pCartNftDtlsInfoInq *bmlmafianft.CartNftDtlsInfoInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafianft.CartNftDtlsInfoInqReply) {
	var ret bmlmafianft.CartNftDtlsInfoInqReply

	dbCartNftInfo := db.Select(`
		cn.cart_nft_no,
		IFNULL(cni.file_logic_path, "") as cart_nft_img_url,
		cn.cart_nft_nm,
		cn.cart_nft_destn,
		cnk.nft_kind_nm as cart_nft_kind_nm,
		IFNULL(cnkif.file_logic_path, "") as cart_nft_kind_img_url,
		(SELECT nft_ctgr_nm FROM cart_nft_ctgr cnc WHERE cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id) as cart_nft_ctgr_nm,
		IFNULL((SELECT file_logic_path FROM cart_nft_ctgr_img_file cncif WHERE cncif.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id), "") as cart_nft_ctgr_img_url,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = cn.cur_ownr_mmb_reg_id) as ownr_nick,
		(SELECT smctrt_addr FROM cart_smctrt_info WHERE smctrt_reg_id = cn.smctrt_reg_id) as smctrt_addr,
		cn.nft_tkn_id,
		cn.nft_swp_yn,
		cn.blkchn_dv_cd,
		cc1.com_cd as coin_tkn_cd,
		cc1.com_cd_nm as coin_tkn_nm
	`)
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft cn")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN (SELECT com_cd, com_cd_nm, prts_com_cd, srt_seq FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc1 ON cc1.prts_com_cd = cn.blkchn_dv_cd")
	dbCartNftInfo = dbCartNftInfo.Where("cn.cart_nft_no = ?", pCartNftDtlsInfoInq.CartNftNo)
	dbCartNftInfo = dbCartNftInfo.Order("cc1.srt_seq")
	dbCartNftInfo = dbCartNftInfo.Take(&ret.CartNftInfo)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftDtlsInfoInqReqInfo-->dbCartNftInfo.Take", "cart_nft_no", pCartNftDtlsInfoInq.CartNftNo, "member_number", pCartNftDtlsInfoInq.MmbNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.CartNftDtlsInfoInqReply{}
	}

	// 입출금 내역
	dbCartNftTrscInfo := db.Select(`
		DATE_FORMAT(trddy, '%Y.%m.%d %T') as dptwdl_dtm,
		pch_trsn_id as trsc_id,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = udtk_mmb_reg_id) as to_nick,
		IFNULL((SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_trsc_st_cd), "") as st_nm
	`)
	dbCartNftTrscInfo = dbCartNftTrscInfo.Table("cart_nft_trsc_info")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN cart_nft ON cart_nft.cart_nft_reg_id = cart_nft_trsc_info.cart_nft_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cart_nft_no = ?", pCartNftDtlsInfoInq.CartNftNo)
	dbCartNftTrscInfo = dbCartNftTrscInfo.Order("trddy DESC")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Scan(&ret.CartNftTrscList)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftDtlsInfoInqReqInfo-->Select", "cart_nft_no", pCartNftDtlsInfoInq.CartNftNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800003, err.Error())
		return false, bcnmafiacommon.E000800003, bcnmafiacommon.E000800003Msg, bmlmafianft.CartNftDtlsInfoInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.CartNftTrscList == nil {
		ret.CartNftTrscList = make([]bmlmafianft.CartNftTrscList, 0)
	}

	// 선물거래 내역
	dbCartNftGftTrscInfo := db.Select(`
		DATE_FORMAT(gft_trddy, '%Y.%m.%d %T') as gft_dtm,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = tnsf_mmb_reg_id) as from_nick,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = udtk_mmb_reg_id) as to_nick,
		IFNULL((SELECT com_cd_nm FROM com_cd_info WHERE com_cd = gft_trsc_st_cd), "") as st_nm
	`)
	dbCartNftGftTrscInfo = dbCartNftGftTrscInfo.Table("cart_nft_gft_trsc_info")
	dbCartNftGftTrscInfo = dbCartNftGftTrscInfo.Joins("JOIN cart_nft ON cart_nft.cart_nft_reg_id = cart_nft_gft_trsc_info.cart_nft_reg_id")
	dbCartNftGftTrscInfo = dbCartNftGftTrscInfo.Where("cart_nft_no = ?", pCartNftDtlsInfoInq.CartNftNo)
	dbCartNftGftTrscInfo = dbCartNftGftTrscInfo.Order("gft_trddy DESC")
	dbCartNftGftTrscInfo = dbCartNftGftTrscInfo.Scan(&ret.CartNftGftTrscList)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftDtlsInfoInqReqInfo-->dbCartNftGftTrscInfo.Scan", "cart_nft_no", pCartNftDtlsInfoInq.CartNftNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800003, err.Error())
		return false, bcnmafiacommon.E000800003, bcnmafiacommon.E000800003Msg, bmlmafianft.CartNftDtlsInfoInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.CartNftGftTrscList == nil {
		ret.CartNftGftTrscList = make([]bmlmafianft.CartNftGftTrscList, 0)
	}

	return true, "", "", ret
}

// GftListInqReqInfo : 선물 목록 조회
// @Summary : db에서 NFT카드번호에 해당하는 선물목록 데이터를 가져온다
// @Description :
func GftListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pGftListInq *bmlmafianft.GftListInq) (bool, string, string, bmlmafianft.GftListInqReqInfoReply) {
	var ret bmlmafianft.GftListInqReqInfoReply

	subQuery1 := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = tnsf_mmb_reg_id")
	subQuery2 := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id")
	giftTx := db.Select(`
		DATE_FORMAT(gft_trddy, '%Y.%m.%d %T') as gft_trddy, 
		(?) as nick, 
		(?) as nick, 
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = gft_trsc_st_cd) as gft_trsc_st_cd
	`, subQuery1, subQuery2)
	giftTx = giftTx.Table("nft_crd_gft_trsc_info")
	giftTx = giftTx.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_gft_trsc_info.nft_crd_reg_id")
	giftTx = giftTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	giftTx = giftTx.Where("nft_crd_no = ? AND mmb_no = ?", pGftListInq.NftCrdNo, pGftListInq.MmbNo)
	giftTx = giftTx.Scopes(utility.MblePaginate(int(pGftListInq.PageNo), int(pGftListInq.Pagerecnum), "gft_trddy DESC"))
	giftTx = giftTx.Scan(&ret.NftCrdGftTrscList)
	if err := giftTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftListInqReqInfo-->ReadyForReturn", "card_number", pGftListInq.NftCrdNo, "member_number", pGftListInq.MmbNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800002, err.Error())
		return false, bcnmafiacommon.E000800002, bcnmafiacommon.E000800002Msg, bmlmafianft.GftListInqReqInfoReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdGftTrscList == nil {
		ret.NftCrdGftTrscList = make([]bmlmafianft.NftCrdGftTrscList, 0)
	}

	return true, "", "", ret
}

// NftTrscListInqReqInfo : NFT 거래 목록 조회
// @Summary : db에서 NFT카드번호에 해당하는 카드거래목록 데이터를 가져온다
// @Description :
func NftTrscListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNftTrscListInq *bmlmafianft.NftTrscListInq) (bool, string, string, bmlmafianft.NftTrscListInqReply) {
	var ret bmlmafianft.NftTrscListInqReply

	subQuery := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = udtk_mmb_reg_id") // 양수인 회원등록ID
	crdTrscTx := db.Select(`
		DATE_FORMAT(trddy, '%Y.%m.%d %T') as trddy, 
		pch_trsn_id, 
		(?) as nick, 
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_trsc_st_cd) as nft_trsc_st_cd
	`, subQuery)
	crdTrscTx = crdTrscTx.Table("nft_crd_trsc_info")
	crdTrscTx = crdTrscTx.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = nft_crd_trsc_info.nft_crd_reg_id")
	crdTrscTx = crdTrscTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	crdTrscTx = crdTrscTx.Where("nft_crd_no = ? AND mmb_no = ?", pNftTrscListInq.NftCrdNo, pNftTrscListInq.MmbNo)
	crdTrscTx = crdTrscTx.Scopes(utility.MblePaginate(int(pNftTrscListInq.PageNo), int(pNftTrscListInq.Pagerecnum), "trddy DESC"))
	crdTrscTx = crdTrscTx.Scan(&ret.NftCrdTrscList)
	if err := crdTrscTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscListInqReqInfo-->ReadyForReturn", "card_number", pNftTrscListInq.NftCrdNo, "member_number", pNftTrscListInq.MmbNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800003, err.Error())
		return false, bcnmafiacommon.E000800003, bcnmafiacommon.E000800003Msg, bmlmafianft.NftTrscListInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.NftCrdTrscList == nil {
		ret.NftCrdTrscList = make([]bmlmafianft.NftCrdTrscList, 0)
	}

	return true, "", "", ret
}

// CartNftGftListInqReqInfo : 카르텔 NFT 선물 목록 조회
// @Summary : db에서 카르텔NFT번호에 해당하는 선물목록 데이터를 가져온다
// @Description :
func CartNftGftListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNftGftListInq *bmlmafianft.CartNftGftListInq) (bool, string, string, bmlmafianft.CartNftGftListInqReply) {
	var ret bmlmafianft.CartNftGftListInqReply

	// 선물거래 내역
	dbCartNftGftTrscInfo := db.Select(`
		DATE_FORMAT(gft_trddy, '%Y.%m.%d %T') as gft_dtm,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = tnsf_mmb_reg_id) as from_nick,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = udtk_mmb_reg_id) as to_nick,
		IFNULL((SELECT com_cd_nm FROM com_cd_info WHERE com_cd = gft_trsc_st_cd), "") as st_nm
	`)
	dbCartNftGftTrscInfo = dbCartNftGftTrscInfo.Table("cart_nft_gft_trsc_info")
	dbCartNftGftTrscInfo = dbCartNftGftTrscInfo.Joins("JOIN cart_nft ON cart_nft.cart_nft_reg_id = cart_nft_gft_trsc_info.cart_nft_reg_id")
	dbCartNftGftTrscInfo = dbCartNftGftTrscInfo.Where("cart_nft_no = ?", pCartNftGftListInq.CartNftNo)
	dbCartNftGftTrscInfo = dbCartNftGftTrscInfo.Scopes(utility.MblePaginate(int(pCartNftGftListInq.PageNo), int(pCartNftGftListInq.Pagerecnum), "gft_trddy DESC"))
	dbCartNftGftTrscInfo = dbCartNftGftTrscInfo.Scan(&ret.CartNftGftTrscList)
	if err := dbCartNftGftTrscInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftListInqReqInfo-->dbCartNftGftTrscInfo.Scan", "cart_nft_no", pCartNftGftListInq.CartNftNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800003, err.Error())
		return false, bcnmafiacommon.E000800003, bcnmafiacommon.E000800003Msg, bmlmafianft.CartNftGftListInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.CartNftGftTrscList == nil {
		ret.CartNftGftTrscList = make([]bmlmafianft.CartNftGftTrscList, 0)
	}

	return true, "", "", ret
}

// CartNftTrscListInqReqInfo : 카르텔 NFT 거래 목록 조회
// @Summary : db에서 카르텔NFT번호에 해당하는 카드거래목록 데이터를 가져온다
// @Description :
func CartNftTrscListInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartNftTrscListInq *bmlmafianft.CartNftTrscListInq) (bool, string, string, bmlmafianft.CartNftTrscListInqReply) {
	var ret bmlmafianft.CartNftTrscListInqReply

	// 입출금 내역
	dbCartNftTrscInfo := db.Select(`
		DATE_FORMAT(trddy, '%Y.%m.%d %T') as dptwdl_dtm,
		pch_trsn_id as trsc_id,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = udtk_mmb_reg_id) as to_nick,
		IFNULL((SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_trsc_st_cd), "") as st_nm
	`)
	dbCartNftTrscInfo = dbCartNftTrscInfo.Table("cart_nft_trsc_info")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN cart_nft ON cart_nft.cart_nft_reg_id = cart_nft_trsc_info.cart_nft_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cart_nft_no = ?", pCartNftTrscListInq.CartNftNo)
	dbCartNftTrscInfo = dbCartNftTrscInfo.Scopes(utility.MblePaginate(int(pCartNftTrscListInq.PageNo), int(pCartNftTrscListInq.Pagerecnum), "trddy DESC"))
	dbCartNftTrscInfo = dbCartNftTrscInfo.Scan(&ret.CartNftTrscList)
	if err := dbCartNftTrscInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MafNftDtlsInfoInqReqInfo-->Select", "cart_nft_no", pCartNftTrscListInq.CartNftNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800003, err.Error())
		return false, bcnmafiacommon.E000800003, bcnmafiacommon.E000800003Msg, bmlmafianft.CartNftTrscListInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.CartNftTrscList == nil {
		ret.CartNftTrscList = make([]bmlmafianft.CartNftTrscList, 0)
	}

	return true, "", "", ret
}

// KlytUtltyNftDtlsInfoInqReqInfo : Klaytn 유틸리티 NFT 상세 정보 조회
// @Summary : db에서 NFT카드번호와 회원번호에 해당하는 유틸리티카드 데이터를 가져온다
// @Description :
func KlytUtltyNftDtlsInfoInqReqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pKlytUtltyNftDtlsInfoInq *bmlmafianft.KlytUtltyNftDtlsInfoInq) (bool, string, string, bmlmafianft.KlytUtltyNftDtlsInfoInqReply) {
	var ret bmlmafianft.KlytUtltyNftDtlsInfoInqReply

	nftCrdTx := db.Select("nc.nft_crd_nm, nc.nft_crd_destn, nci.img_logic_path as nft_crd_img_url, nc.utlty_crd_mont_yn, mi.nick as ownr_nick, si.smctrt_addr, nc.nft_tkn_id")
	nftCrdTx = nftCrdTx.Table("nft_crd nc")
	nftCrdTx = nftCrdTx.Joins("JOIN mmb_info mi ON nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN smctrt_info si ON nc.smctrt_reg_id = si.smctrt_reg_id")
	nftCrdTx = nftCrdTx.Joins("JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	nftCrdTx = nftCrdTx.Where("mmb_no = ? AND nft_crd_no = ? AND nft_crd_dv_cd = ?", pKlytUtltyNftDtlsInfoInq.MmbNo, pKlytUtltyNftDtlsInfoInq.NftCrdNo, bcnmafiacommon.CardUt)
	nftCrdTx = nftCrdTx.Find(&ret)
	if err := nftCrdTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytUtltyNftDtlsInfoInqReqInfo-->Select", "card_number", pKlytUtltyNftDtlsInfoInq.NftCrdNo, "member_number", pKlytUtltyNftDtlsInfoInq.MmbNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.KlytUtltyNftDtlsInfoInqReply{}
	}

	// 유틸리티카드의 컨트랙트주소는 공백으로 재할당
	ret.SmctrtAddr = ""

	return true, "", "", ret
}

// NftMainInfoInqReqInfo : NFT 메인 정보 조회
// @Summary : db에서 회원번호에 해당하는 NFT메인정보관련 데이터를 가져온다
// @Description :
func NftMainInfoInqReqInfo(db *gorm.DB, pKlytUtltyNftDtlsInfoInq *bmlmafianft.NftMainInfoInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string, bmlmafianft.NftMainInfoInqReply) {
	var ret bmlmafianft.NftMainInfoInqReply

	// 프로필로 사용한 NFT카드 정보
	profileCrdTx := db.Select("nft_crd.nft_crd_no, nft_crd.nft_crd_nm, nft_crd_img.img_logic_path, nft_crd.nft_crd_dv_cd, nft_crd.nft_crd_grd_cd, nft_crd.nft_crd_aflt_cd")
	profileCrdTx = profileCrdTx.Table("nft_crd")
	profileCrdTx = profileCrdTx.Joins("JOIN mmb_info ON mmb_info.prof_nft_crd_reg_id = nft_crd.nft_crd_reg_id AND mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	profileCrdTx = profileCrdTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	profileCrdTx = profileCrdTx.Where("mmb_reg_id = ?", pMmbInfo.MmbRegId) // 카드구분코드가 "NFT 마피아 카드"이어야 함
	profileCrdTx = profileCrdTx.Find(&ret.MafCrdInfo)
	if err := profileCrdTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->Select", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.NftMainInfoInqReply{}
	}

	// 유틸리티 카드 정보
	utilityInfoTx := db.Select("nft_crd.nft_crd_no, nft_crd_img.img_logic_path")
	utilityInfoTx = utilityInfoTx.Table("nft_crd")
	utilityInfoTx = utilityInfoTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	utilityInfoTx = utilityInfoTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	utilityInfoTx = utilityInfoTx.Where("mmb_reg_id = ? AND nft_crd_dv_cd = ? AND utlty_crd_mont_yn = 'Y'", pMmbInfo.MmbRegId, bcnmafiacommon.CardUt) // 카드구분코드가 "NFT 마피아 유틸리티 카드"이어야 함
	utilityInfoTx = utilityInfoTx.Limit(3).Scan(&ret.UtltyCrdList)
	if err := utilityInfoTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->Select", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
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
		CASE prof_nft_crd_reg_id = nft_crd.nft_crd_reg_id WHEN true THEN 'Y' ELSE 'N' END as prof_settp_yn,
		CASE (SELECT count(*) FROM mmb_nft_crd_stk_hist WHERE nft_crd_reg_id = nft_crd.nft_crd_reg_id AND nft_crd_stk_st_cd = 'NF00400001' AND mmb_nft_crd_stk_hist.mmb_reg_id = mmb_info.mmb_reg_id) WHEN 0 THEN 'N' ELSE 'Y' END as stk_yn`)
	mafCrdInfoTx = mafCrdInfoTx.Table("nft_crd")
	mafCrdInfoTx = mafCrdInfoTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	mafCrdInfoTx = mafCrdInfoTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	mafCrdInfoTx = mafCrdInfoTx.Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	mafCrdInfoTx = mafCrdInfoTx.Find(&ret.HoldMafCrdList)
	if err := mafCrdInfoTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->Select", "card_number", ret.MafNftCrdNo, "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.NftMainInfoInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.HoldMafCrdList == nil {
		ret.HoldMafCrdList = make([]bmlmafianft.HoldMafCrdList, 0)
	}

	// 보유 카르텔 NFT 목록
	dbCartNftInfo := db.Select(`
		cn.cart_nft_no,
		IFNULL(cni.file_logic_path, "") as cart_nft_img_url,
		cn.cart_nft_nm,
		cnk.nft_kind_nm as cart_nft_kind_nm,
		IFNULL(cnkif.file_phyc_path, "") as cart_nft_kind_img_url,
		(SELECT nft_ctgr_nm FROM cart_nft_ctgr cnc WHERE cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id) as cart_nft_ctgr_nm,
		IFNULL((SELECT file_phyc_path FROM cart_nft_ctgr_img_file cncif WHERE cncif.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id), "") as cart_nft_ctgr_img_url
	`)
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft cn")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Where("cn.cur_ownr_mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbCartNftInfo = dbCartNftInfo.Scan(&ret.HoldCartNftList)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->dbCartNftInfo.Scan", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.NftMainInfoInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.HoldCartNftList == nil {
		ret.HoldCartNftList = make([]bmlmafianft.HoldCartNftList, 0)
	}

	return true, "", "", ret
}

// MmbUtltyNftCrdListInqInfo : 회원 유틸리티 NFT 카드 목록 조회
// @Summary : db에서 회원번호에 해당하는 유틸리티 NFT 카드목록 데이터를 가져온다
// @Description :
func MmbUtltyNftCrdListInqInfo(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbUtltyNftCrdListInq *bmlmafianft.MmbUtltyNftCrdListInq) (bool, string, string, bmlmafianft.MmbUtltyNftCrdListInqReply) {
	var ret bmlmafianft.MmbUtltyNftCrdListInqReply

	// 회원이 가진 유틸리티 NFT카드 목록
	utilCrdInfoTx := db.Select(`
		nft_crd.nft_crd_no,
		nft_crd.nft_crd_nm,
		nft_crd_img.img_logic_path,
		nft_crd.nft_crd_dv_cd,
		nft_crd.nft_crd_grd_cd,
		nft_crd.nft_crd_aflt_cd,
		utlty_crd_mont_yn`)
	utilCrdInfoTx = utilCrdInfoTx.Table("nft_crd")
	utilCrdInfoTx = utilCrdInfoTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	utilCrdInfoTx = utilCrdInfoTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	utilCrdInfoTx = utilCrdInfoTx.Where("mmb_no = ? AND nft_crd_dv_cd = ?", pMmbUtltyNftCrdListInq.MmbNo, bcnmafiacommon.CardUt)
	utilCrdInfoTx = utilCrdInfoTx.Scopes(utility.MblePaginate(int(pMmbUtltyNftCrdListInq.PageNo), int(pMmbUtltyNftCrdListInq.Pagerecnum), "nft_tkn_id"))
	utilCrdInfoTx = utilCrdInfoTx.Scan(&ret.UtltyNftCrdList)
	if err := utilCrdInfoTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbUtltyNftCrdListInqInfo-->Select", "member_number", pMmbUtltyNftCrdListInq.MmbNo, "page_number", pMmbUtltyNftCrdListInq.PageNo, "pagerecnum", pMmbUtltyNftCrdListInq.Pagerecnum)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, bmlmafianft.MmbUtltyNftCrdListInqReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if ret.UtltyNftCrdList == nil {
		ret.UtltyNftCrdList = make([]bmlmafianft.UtltyNftCrdList, 0)
	}

	return true, "", "", ret
}

// function name : UpsertExample
// @Summary : 유틸리티 NFT 카드를 요청받은 회원번호로 장착한다(UpsertExample)
// @Description :
func UpsertExample(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbUtltyNftCrdRegInq *bmlmafianft.MmbUtltyNftCrdRegInq) (bool, string, string) {

	var nftCrdModel map[string]interface{}
	// insert를 위한 유틸리티 카드정보 가져옴
	utilCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ?", pMmbUtltyNftCrdRegInq.UtltyNftCrdNo, pMmbUtltyNftCrdRegInq.MmbNo)
	utilCrdInfo = utilCrdInfo.Find(&nftCrdModel)
	if utilCrdInfo.Error != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Find", utilCrdInfo.Error.Error())
		return false, "", ""
	}

	crdRegId, ok := nftCrdModel["nft_crd_reg_id"].(string)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Find", "interface to string type assertion error")
		return false, "", ""
	}

	nftUtltyCrdSettpInfo := dbmlmafianft.NftUtltyCrdSettpInfo{
		NftUtltyCrdRegId: crdRegId,
		NftCrdRegId:      crdRegId,
		Regdt:            time.Now(),
	}

	// 회원이 가진 유틸리티 NFT카드를 장착
	// nft_utlty_crd_settp_info테이블에 insert할 nft_utlty_crd_reg_id가 이미 존재하면 update
	// 존재하지 않으면 insert
	utilCrdReg := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "nft_utlty_crd_reg_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{"regr": "KD_1"}),
	}).Create(&nftUtltyCrdSettpInfo)

	if utilCrdReg.Error != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Find", utilCrdReg.Error.Error())
		return false, "", ""
	}

	return true, "", ""
}

// MmbUtltyNftCrdRegReqJob : 회원 유틸리티 NFT 카드 등록
// @Summary : 유틸리티 NFT 카드를 요청받은 회원번호로 장착한다
// @Description :
func MmbUtltyNftCrdRegReqJob(db *gorm.DB, pMmbUtltyNftCrdRegInq *bmlmafianft.MmbUtltyNftCrdRegInq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {

	// 요청으로 들어온 등록해제여부 값 체크
	regRlsYn := strings.ToUpper(pMmbUtltyNftCrdRegInq.RegRlsYn)
	switch regRlsYn {
	case "Y", "N":
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Exec", "'reg_release_fg' is not Y or N")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800005, regRlsYn)
		return false, bcnmafiacommon.E000800005, bcnmafiacommon.E000800005Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800006)
		return false, bcnmafiacommon.E000800006, bcnmafiacommon.E000800006Msg
	}

	var nftCrd dbmlmafianft.NftCrd
	dbNftCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd = ? AND nft_crd_no = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CardUt, pMmbUtltyNftCrdRegInq.UtltyNftCrdNo).Take(&nftCrd)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->dbNftCrdInfo.Scan", "mmb_reg_id", pMmbInfo.MmbRegId, "utility_nft_card_no", pMmbUtltyNftCrdRegInq.UtltyNftCrdNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800006, err.Error())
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
	if err := dbUtilCard.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbUtltyNftCrdRegReqJob-->Exec")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800006, err.Error())
		return false, bcnmafiacommon.E000800006, bcnmafiacommon.E000800006Msg
	}

	// 업데이트 조건에 부합하는 데이터가 존재하지 않을 시
	if dbUtilCard.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "MmbUtltyNftCrdRegReqJob-->Exec result", "업데이트 조건에 부합하는 데이터 없음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800007, dbUtilCard.RowsAffected)
		return false, bcnmafiacommon.E000800007, bcnmafiacommon.E000800007Msg
	}

	return true, "", ""
}

// GftReqJob : 선물 요청
// @Summary : 다른 이용자에게 NFT를 선물한다.
// @Description :
func GftReqJob(db *gorm.DB, pGftReq *bmlmafianft.GftReq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {
	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pGftReq.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800017)
		return false, bcnmafiacommon.E000800017, bcnmafiacommon.E000800017Msg
	}

	// otp 동작 확인용 코드
	code, err := totp.GenerateCode(pMmbInfo.GoglOtimpKy, time.Now().UTC())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob-->GenerateCode", "otp GenerateCode error")
		return false, bcnmafiacommon.E000800016, bcnmafiacommon.E000800016Msg
	}

	// otp체크
	valid := totp.Validate(pGftReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob-->Validate", "OTP Invalid passcode!")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob-->OTP code compare", "Generated otp code: ", code, "request otp code: ", pGftReq.GoglOtimpCertNo)
		return false, bcnmafiacommon.E000800016, bcnmafiacommon.E000800016Msg
	}

	var blkchnDvCd string
	dbNftCrdInfo := db.Select("blkchn_dv_cd")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_no = ?", pGftReq.NftCrdNo)
	dbNftCrdInfo = dbNftCrdInfo.Take(&blkchnDvCd)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob-->dbNftCrdInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// 회원 지갑이 '사용' 상태인지 확인
	var isOk bool
	dbMmbWltInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1 
			FROM mmb_wlt 
			WHERE wlt_st_cd = 'WL00100001' AND mmb_reg_id = ? AND blkchn_dv_cd = ?
		) as is_ok
	`, pMmbInfo.MmbRegId, blkchnDvCd)
	dbMmbWltInfo = dbMmbWltInfo.Take(&isOk)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	if !isOk {
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008)
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	var (
		nftCrdRegId, mmbRegId, giftMmbRegId string
		nftTknId                            int64
		nowTime                             = srvrTime
	)

	// 스테이킹중인지 확인
	var isStk bool
	dbStkHist := db.Select("CASE COUNT(reg_seq) WHEN 0 THEN false ELSE true END as is_stk")
	dbStkHist = dbStkHist.Table("mmb_nft_crd_stk_hist")
	dbStkHist = dbStkHist.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = mmb_nft_crd_stk_hist.nft_crd_reg_id")
	dbStkHist = dbStkHist.Where("nft_crd_no = ? AND nft_crd_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", pGftReq.NftCrdNo, pMmbInfo.MmbRegId)
	dbStkHist = dbStkHist.Scan(&isStk)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob-->dbStkHist.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// 스테이킹중인 카드일 때
	if isStk {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob-->isStk", isStk)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008)
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// 선물하려는 카드를 가지고 있는 회원이 db상에서 실제로 카드를 가지고 있는지 확인 후 업데이트
	// gorm에서 update와 join을 함께 사용할 수 있는 방법이 Exec이나 Raw밖에 없는 듯...
	dbGiftReqTx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			dbGiftReqTx.Rollback()
		}
	}()

	nftCrdUpdateQuery := fmt.Sprintf(`
		UPDATE nft_crd
		JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id
		SET nft_crd.cur_ownr_mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = '%s'), nft_crd_hold_dv_cd = 'NF00900002', nft_crd.moddt = '%s'
		WHERE nft_crd_no = '%s' AND mmb_no = '%s' AND utlty_crd_mont_yn = 'N' AND IFNULL(prof_nft_crd_reg_id, '') != nft_crd_reg_id
	`, pGftReq.GftMmbNo, nowTime.Format("2006-01-02 15:04:05.000"), pGftReq.NftCrdNo, pGftReq.MmbNo)

	// 에러 여부 및 조건에 부합하는 데이터가 실제 업데이트 되었는지 확인
	if tx := dbGiftReqTx.Exec(nftCrdUpdateQuery); tx.Error != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob-->Exec", tx.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, tx.Error.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	} else if tx.RowsAffected == 0 {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GftReqJob-->Exec result", "업데이트 조건에 부합하는 데이터 없음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800009, tx.RowsAffected)
		return false, bcnmafiacommon.E000800009, bcnmafiacommon.E000800009Msg
	}

	// 위에서 해당 카드의 원래 소유주를 변경했으므로 선물받을 등록번호로 nft를 찾음
	mmbRegIdQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pGftReq.MmbNo)
	giftMmbRegIdQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pGftReq.GftMmbNo)
	giftChainingTx := dbGiftReqTx.Select("nft_crd_reg_id, nft_tkn_id, (?), (?)", mmbRegIdQuery, giftMmbRegIdQuery)
	giftChainingTx.Table("nft_crd")
	giftChainingTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	giftChainingTx.Where("nft_crd_no = ? AND mmb_no = ?", pGftReq.NftCrdNo, pGftReq.GftMmbNo)

	row := giftChainingTx.Row()
	if err := row.Err(); err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GftReqJob-->Row", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	err = row.Scan(&nftCrdRegId, &nftTknId, &mmbRegId, &giftMmbRegId)
	if err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GftReqJob-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// nft_crd_gft_trsc_info테이블에 선물거래정보 데이터 삽입
	giftTrscData := dbmlmafianft.NftCrdGftTrscInfo{
		GftTrscRegId: utility.MakeBizID("G", 5),
		NftCrdRegId:  nftCrdRegId,
		TnsfMmbRegId: mmbRegId,
		UdtkMmbRegId: giftMmbRegId,
		GftTrddy:     nowTime,
		GftTrscStCd:  "NF00600002",
		NftTknId:     nftTknId,
		GftTrscNo:    utility.MakeBizNumber("P", 19),
	}

	if tx := dbGiftReqTx.Create(&giftTrscData); tx.Error != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GftReqJob-->Create", tx.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800010, tx.Error.Error())
		return false, bcnmafiacommon.E000800010Msg, bcnmafiacommon.E000800010Msg
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := dbGiftReqTx.Commit().Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GftReqJob-->Commit", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	return true, "", ""
}

// GftReqJob_v2 : 선물 요청 v110
// @Summary : 다른 이용자에게 NFT를 선물한다.
// @Description :
func GftReqJob_v2(db *gorm.DB, pGftReq *bmlmafianft.GftReq_v2, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {
	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pGftReq.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob_v2-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800017)
		return false, bcnmafiacommon.E000800017, bcnmafiacommon.E000800017Msg
	}

	var blkchnDvCd string
	dbNftCrdInfo := db.Select("blkchn_dv_cd")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_no = ?", pGftReq.NftCrdNo)
	dbNftCrdInfo = dbNftCrdInfo.Take(&blkchnDvCd)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob_v2-->dbNftCrdInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// 회원 지갑이 '사용' 상태인지 확인
	var isOk bool
	dbMmbWltInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1 
			FROM mmb_wlt 
			WHERE wlt_st_cd = 'WL00100001' AND mmb_reg_id = ? AND blkchn_dv_cd = ?
		) as is_ok
	`, pMmbInfo.MmbRegId, blkchnDvCd)
	dbMmbWltInfo = dbMmbWltInfo.Take(&isOk)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob_v2-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	if !isOk {
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob_v2-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008)
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	var (
		nftCrdRegId, mmbRegId, giftMmbRegId string
		nftTknId                            int64
		nowTime                             = srvrTime
	)

	// 스테이킹중인지 확인
	var isStk bool
	dbStkHist := db.Select("CASE COUNT(reg_seq) WHEN 0 THEN false ELSE true END as is_stk")
	dbStkHist = dbStkHist.Table("mmb_nft_crd_stk_hist")
	dbStkHist = dbStkHist.Joins("JOIN nft_crd ON nft_crd.nft_crd_reg_id = mmb_nft_crd_stk_hist.nft_crd_reg_id")
	dbStkHist = dbStkHist.Where("nft_crd_no = ? AND nft_crd_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", pGftReq.NftCrdNo, pMmbInfo.MmbRegId)
	dbStkHist = dbStkHist.Scan(&isStk)
	if err := dbStkHist.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob_v2-->dbStkHist.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// 스테이킹중인 카드일 때
	if isStk {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob_v2-->isStk", isStk)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008)
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// 선물하려는 카드를 가지고 있는 회원이 db상에서 실제로 카드를 가지고 있는지 확인 후 업데이트
	// gorm에서 update와 join을 함께 사용할 수 있는 방법이 Exec이나 Raw밖에 없는 듯...
	dbGiftReqTx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			dbGiftReqTx.Rollback()
		}
	}()

	nftCrdUpdateQuery := fmt.Sprintf(`
		UPDATE nft_crd
		JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id
		SET nft_crd.cur_ownr_mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = '%s'), nft_crd_hold_dv_cd = 'NF00900002', nft_crd.moddt = '%s'
		WHERE nft_crd_no = '%s' AND mmb_no = '%s' AND utlty_crd_mont_yn = 'N' AND IFNULL(prof_nft_crd_reg_id, '') != nft_crd_reg_id
	`, pGftReq.GftMmbNo, nowTime.Format("2006-01-02 15:04:05.000"), pGftReq.NftCrdNo, pGftReq.MmbNo)

	// 에러 여부 및 조건에 부합하는 데이터가 실제 업데이트 되었는지 확인
	if tx := dbGiftReqTx.Exec(nftCrdUpdateQuery); tx.Error != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "GftReqJob_v2-->Exec", tx.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, tx.Error.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	} else if tx.RowsAffected == 0 {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GftReqJob_v2-->Exec result", "업데이트 조건에 부합하는 데이터 없음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800009, tx.RowsAffected)
		return false, bcnmafiacommon.E000800009, bcnmafiacommon.E000800009Msg
	}

	// 위에서 해당 카드의 원래 소유주를 변경했으므로 선물받을 등록번호로 nft를 찾음
	mmbRegIdQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pGftReq.MmbNo)
	giftMmbRegIdQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pGftReq.GftMmbNo)
	giftChainingTx := dbGiftReqTx.Select("nft_crd_reg_id, nft_tkn_id, (?), (?)", mmbRegIdQuery, giftMmbRegIdQuery)
	giftChainingTx.Table("nft_crd")
	giftChainingTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	giftChainingTx.Where("nft_crd_no = ? AND mmb_no = ?", pGftReq.NftCrdNo, pGftReq.GftMmbNo)

	row := giftChainingTx.Row()
	if err := row.Err(); err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GftReqJob_v2-->Row", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	err := row.Scan(&nftCrdRegId, &nftTknId, &mmbRegId, &giftMmbRegId)
	if err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GftReqJob_v2-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// nft_crd_gft_trsc_info테이블에 선물거래정보 데이터 삽입
	giftTrscData := dbmlmafianft.NftCrdGftTrscInfo{
		GftTrscRegId: utility.MakeBizID("G", 5),
		NftCrdRegId:  nftCrdRegId,
		TnsfMmbRegId: mmbRegId,
		UdtkMmbRegId: giftMmbRegId,
		GftTrddy:     nowTime,
		GftTrscStCd:  "NF00600002",
		NftTknId:     nftTknId,
		GftTrscNo:    utility.MakeBizNumber("P", 19),
	}

	if tx := dbGiftReqTx.Create(&giftTrscData); tx.Error != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GftReqJob_v2-->Create", tx.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800010, tx.Error.Error())
		return false, bcnmafiacommon.E000800010Msg, bcnmafiacommon.E000800010Msg
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := dbGiftReqTx.Commit().Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "GftReqJob_v2-->Commit", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	return true, "", ""
}

// NftTrscReqJob : NFT 거래 요청
// @Summary : 다른 지갑으로 NFT를 출금한다
// @Description :
func NftTrscReqJob(db *gorm.DB, pNftTrscReq *bmlmafianft.NftTrscReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafianft.NftTrscReqReply) {
	var ret bmlmafianft.NftTrscReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pNftTrscReq.Pin_No)

	targetWltAddr := pNftTrscReq.WltAddr
	if !strings.HasPrefix(pNftTrscReq.WltAddr, "0x") {
		targetWltAddr = "0x" + pNftTrscReq.WltAddr
	}

	// 출금하려는 카드 정보 가져옴
	// 해당 카드가 프로필로 사용중인지, 유틸리티카드라면 장착중인지 확인
	var nftCrdInfo dbmlmafianft.NftCrd
	dbCrdInfo := db.Select("nft_crd_reg_id, nft_tkn_id, biz_wlt_reg_id, smctrt_reg_id")
	dbCrdInfo = dbCrdInfo.Table("nft_crd")
	dbCrdInfo = dbCrdInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	dbCrdInfo = dbCrdInfo.Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ? AND IFNULL(prof_nft_crd_reg_id, '') != nft_crd.nft_crd_reg_id AND (utlty_crd_mont_yn = 'N' OR utlty_crd_mont_yn IS NULL)", pNftTrscReq.NftCrdNo, pMmbInfo.MmbRegId)
	dbCrdInfo = dbCrdInfo.Take(&nftCrdInfo)
	if err := dbCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Scan", "card_number", pNftTrscReq.NftCrdNo, "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800012, err.Error())
		return false, bcnmafiacommon.E000800012, bcnmafiacommon.E000800012Msg, bmlmafianft.NftTrscReqReply{}
	}

	var targetRegId string
	dbMmbInfo := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd AND coin_tkn_cd = ?", targetWltAddr[2:], bcnmafiacommon.CoinTknKlay).Find(&targetRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Scan", "wallet_address", targetWltAddr[2:])
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
	}

	// 수령주소가 회원이 가진 다른 메인넷의 지갑 주소인지 확인
	ok, errCd, errMsg := checkRcvWlt(db, pMmbInfo, targetWltAddr[2:], bcnmafiacommon.CoinTknKlay)
	if !ok {
		return ok, errCd, errMsg, bmlmafianft.NftTrscReqReply{}
	}

	var smctrtAddr string
	dbSmctrtInfo := db.Select("smctrt_addr")
	dbSmctrtInfo = dbSmctrtInfo.Table("smctrt_info")
	dbSmctrtInfo = dbSmctrtInfo.Where("smctrt_reg_id = ? AND smctrt_st_cd = 'BC00400001'", nftCrdInfo.SmctrtRegId)
	dbSmctrtInfo = dbSmctrtInfo.Take(&smctrtAddr)
	if err := dbSmctrtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->dbSmctrtInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
	}

	var wltInfo dbmlmafiawlt.MmbWlt
	dbMmbWltInfo := db.Select(`
		mw.mmb_reg_id,
		mw.wlt_addr,
		mw.blkchn_dv_cd,
		mw.coin_tkn_cd,
		mw.wlt_nm,
		mw.wlt_st_cd,
		mw.prvkey_file_path,
		wlt_psw,
		mw.hold_coin_qnt,
		mw.biz_wlt_reg_id,
		mw.wlt_reg_seq
	`)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("mw.coin_tkn_cd = ? AND mi.pin_no = ? AND mi.mmb_no = ? AND mw.wlt_st_cd = 'WL00100001'", bcnmafiacommon.CoinTknKlay, hashPinNo, pMmbInfo.MmbNo)
	dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
	}
	wltAddr := "0x" + wltInfo.WltAddr

	// otp체크
	valid := totp.Validate(pNftTrscReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Validate", "OTP Invalid passcode!")
		return false, bcnmafiacommon.E000800016, bcnmafiacommon.E000800016Msg, bmlmafianft.NftTrscReqReply{}
	}

	// 스테이킹중인지 확인 - 해당 카드의 스테이킹 이력이 아예 없는 경우도 있으므로 따로 뺌
	var targetCrdStkCnt int64
	dbStkHistInfo := db.Model(dbmlmafiastk.MmbNftCrdStkHist{}).Where("nft_crd_reg_id = ? AND nft_crd_stk_st_cd = 'NF00400001' AND mmb_reg_id = ?", nftCrdInfo.NftCrdRegId, pMmbInfo.MmbRegId).Count(&targetCrdStkCnt)
	if err := dbStkHistInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Count", "nft_crd_reg_id", nftCrdInfo.NftCrdRegId, "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800012, err.Error())
		return false, bcnmafiacommon.E000800012, bcnmafiacommon.E000800012Msg, bmlmafianft.NftTrscReqReply{}
	}

	// targetCrdStkCnt가 0보다 크면 스테이킹중
	if targetCrdStkCnt > 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->targetCrdStkCnt", "카드번호 '"+pNftTrscReq.NftCrdNo+"'는 스테이킹중인 카드입니다.")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800013, pNftTrscReq.NftCrdNo)
		return false, bcnmafiacommon.E000800013, bcnmafiacommon.E000800013Msg, bmlmafianft.NftTrscReqReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011)
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
	}

	// 출금자 회원 지갑 이력 생성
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
		WltHistDvCd:    "WL00800004",
		Regdt:          srvrTime,
		Regr:           "",
	}

	if err := db.Create(&mmbWltHist).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->db.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
	}

	bizID := utility.MakeBizID("N", 5)
	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    bizID,
		NftCrdRegId:     nftCrdInfo.NftCrdRegId,
		InoutDvCd:       "CM00600001",
		TrscDvCd:        "NF00800002",
		TnsfMmbRegId:    pMmbInfo.MmbRegId,
		UdtkMmbRegId:    targetRegId,
		UdtkWltAddr:     targetWltAddr[2:],
		Trddy:           srvrTime,
		TrscBlkchnDvCd:  wltInfo.BlkchnDvCd,
		TrscCoinTknCd:   bcnmafiacommon.CoinTknKlay,
		TrscCoinQnt:     decimal.Zero, // 코인혹은 토큰
		TrscCommCoinQnt: decimal.Zero, // 고정
		TrscAmt:         0,
		NftTknId:        nftCrdInfo.NftTknId,
		PchTrsnId:       "",
	}

	// 트랜잭션 Start
	dbTx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			dbTx.Rollback()
		}
	}()

	// 회원->회원 거래 / 회원->외부 거래 2가지 케이스에서 공통으로 사용하는 거래내역을 먼저 생성
	if err := dbTx.Create(&crdTrscData).Error; err != nil {
		dbTx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011)
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
	}

	var nftCrdStCd string
	if strings.Compare(targetRegId, "") != 0 {
		// 내부 -> 내부
		crdTrscData.NftTrscStCd = "NF00700008"                            // 보유중
		nftCrdStCd = "NF00300004"                                         // 출금완료
		crdTrscData.TrscCpldt = sql.NullTime{Time: srvrTime, Valid: true} // 거래완료일
		crdTrscData.TnsfWltAddr = wltAddr[2:]
		crdTrscData.PlfrmTrmsComm = decimal.Zero

		if err := dbTx.Commit().Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Create commit")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		// nft_crd테이블에 카드 소유주 변경
		dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdInfo.NftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": targetRegId, "nft_crd_st_cd": nftCrdStCd, "moddt": srvrTime})
		if err := dbGiftReqTx.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Updates", "nft_crd_reg_id", nftCrdInfo.NftCrdRegId, "cur_owner_mmb_reg_id", targetRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		if dbGiftReqTx.RowsAffected == 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, dbGiftReqTx.RowsAffected)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		// nft 거래 정보 업데이트
		if err := db.Table("nft_crd_trsc_info").Where("nft_trsc_reg_id = ?", bizID).Updates(crdTrscData).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Updates", "nft_crd_reg_id", nftCrdInfo.NftCrdRegId, "cur_owner_mmb_reg_id", targetRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}
	} else {
		// 내부 -> 외부

		var fixedFee decimal.Decimal
		dbFixedFeeInfo := db.Select("refn_value_1").Table("com_cd_info").Where("com_cd = ?", bcnmafiacommon.CoinTknKlay).Take(&fixedFee)
		if err := dbFixedFeeInfo.Error; err != nil {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->dbFixedFeeInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		// 수수료 1klay이상 미보유시 거절
		if fixedFee.Cmp(wltInfo.HoldCoinQnt) > 0 {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->coin balance cmp")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+wltInfo.HoldCoinQnt.String())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, bmlmafianft.NftTrscReqReply{}
		}
		crdTrscData.PlfrmTrmsComm = fixedFee

		// NFT카드에 지정된 업무지갑 가져옴
		var bizWlt dbmlmafiacommon.BizWlt
		dbBizWltInfo := db.Select("wlt_addr, wlt_psw, hold_coin_qnt, hold_tkn_qnt").Table("biz_wlt").Where("blkchn_dv_cd = ? AND biz_wlt_reg_id = ?", bcnmafiacommon.ChainKlaytn, nftCrdInfo.BizWltRegId).Scan(&bizWlt)
		if err := dbBizWltInfo.Error; err != nil {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->dbBizWltInfo.Scan", "biz_wlt_reg_id", nftCrdInfo.BizWltRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		// 업무지갑을 찾을 수 없는 경우도 오류로 간주
		if dbBizWltInfo.RowsAffected == 0 {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, dbBizWltInfo.RowsAffected)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		crdTrscData.TnsfWltAddr = bizWlt.WltAddr

		bizWltAddr := "0x" + bizWlt.WltAddr
		keyPath := filepath.Join(wltInfo.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")

		// password 복호화
		password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->GetPassword")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, errMsg)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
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

		abiMap := klaytnsdkservice.GetAbiMap()

		input, errMsg := klaytnsdkutility.GetInputData(abiMap["BC00300003"], "safeTransferFrom", common.HexToAddress(bizWltAddr), common.HexToAddress(targetWltAddr), big.NewInt(int64(nftCrdInfo.NftTknId)), big.NewInt(1), []byte{})
		if strings.Compare(errMsg, "") != 0 {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->GetInputData", "from", bizWltAddr, "to", targetWltAddr, "id", nftCrdInfo.NftTknId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, errMsg)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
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

		out, _, _, err := klaytnsdkservice.GetEstimateGas(msg, client)
		if err != nil {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->GetEstimateGas", "from", from.String(), "to", to.String(), "value", value, "data", data)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		// 위쪽 GetEstimateGas에서 업무지갑의 카드보유유무, 밸런스체크까지 완료된 후 nft 거래 정보 테이블 생성
		if err := dbTx.Commit().Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Create commit")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		// 카드 거래 정보 테이블에 수수료 입력
		trscCommCoinQnt, err := decimal.NewFromString(out)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->NewFromString", "out", out)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}
		crdTrscData.TrscCommCoinQnt = trscCommCoinQnt

		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      bizWltAddr,
			To:           smctrtAddr,
			RegID:        pMmbInfo.MmbRegId,
			FuncName:     "safeTransferFrom",
			Path:         keyPath,
			ContractType: "BC00300003",
			Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
			Password:     password,
		}

		// 트랜잭션 수수료
		transferFee := new(big.Float)
		transferFee.SetString(out)

		// NFT 전송
		tx, errMsg := klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(bizWltAddr), common.HexToAddress(targetWltAddr), big.NewInt(int64(nftCrdInfo.NftTknId)), big.NewInt(1), []byte{})
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->ExecNewTx", "execTxInfo", execTxInfo, "from", bizWltAddr, "to", wltAddr, "id", nftCrdInfo.NftTknId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800014, errMsg)
			return false, bcnmafiacommon.E000800014, bcnmafiacommon.E000800014Msg, bmlmafianft.NftTrscReqReply{}
		}
		crdTrscData.PchTrsnId = tx.Hash.String()[2:]

		// 업데이트1 - 위에서 생성했던 nft 거래 정보에 트랜잭션ID 업데이트
		if err := db.Table("nft_crd_trsc_info").Where("nft_trsc_reg_id = ?", bizID).Updates(&crdTrscData).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		// 트랜잭션 상태 확인
		var (
			txStatus = bcnmafiacommon.TxStatusP
			receipt  *klaytnsdkbmlcommon.ReceiptNew
		)

		for i := 0; i < 3; i++ {
			time.Sleep(1 * time.Second)

			isChecked, _ := klaytnsdkservice.CheckTxHash(tx, client)
			if isChecked {
				receipt, err = klaytnsdkservice.GetTransactionReceiptNew(tx.Hash)
				txStatus = klaytnsdkservice.CheckReceiptStatus(tx.Hash.String(), receipt, err)

			}

			// 성공 혹은 실패일 때는 루프 탈출
			if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
				break
			}
		}

		// 회원 지갑밸런스
		mmbCoinBalance := wltInfo.HoldCoinQnt.Sub(fixedFee)

		switch txStatus {
		case bcnmafiacommon.TxStatusP:
			// pending상태일 때 redis로 코인 혹은 토큰 거래에 대한 transaction hash를 남김
			crdTrscData.NftTrscStCd = "NF00700007" // 소유권이전중 : 양수자 결재 및 구매 처리
			nftCrdStCd = "NF00300011"              // 출금중
			hashString := tx.Hash.Hex()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "NftTrscReqJob-->pending job", hashString+" is pending")

			rClient := utility.RedisInit()
			defer rClient.Close()

			redisValue := klaytnsdkbmlcommon.ValuesForBatch{
				NftCrdRegId: nftCrdInfo.NftCrdRegId,
				Function:    "safeTransferFrom",
			}
			if err := rClient.SetKey("K"+hashString, redisValue, 0); err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->SetKey", err.Error())
			}

			// nft_crd테이블에 카드 소유주 변경
			dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdInfo.NftCrdRegId).Updates(map[string]interface{}{"nft_crd_st_cd": nftCrdStCd, "moddt": srvrTime})
			if err := dbGiftReqTx.Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Updates", "nft_crd_reg_id", nftCrdInfo.NftCrdRegId)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
				return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
			}

		case bcnmafiacommon.TxStatusS:
			// 카드 거래 정보 테이블에 실제사용된 수수료 입력
			realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
			trscCommCoinQnt, err := decimal.NewFromString(realTxFee)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
				return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
			}

			crdTrscData.TrscCommCoinQnt = trscCommCoinQnt
			crdTrscData.NftTrscStCd = "NF00700008"                            // 소유권이전완료 : 양수자 보유중시 완료
			nftCrdStCd = "NF00300012"                                         // 출금완료
			crdTrscData.TrscCpldt = sql.NullTime{Time: srvrTime, Valid: true} // 거래완료일

			// nft_crd테이블에 카드 소유주 변경
			dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdInfo.NftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": targetRegId, "nft_crd_st_cd": nftCrdStCd, "moddt": srvrTime})
			if err := dbGiftReqTx.Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Updates", "nft_crd_reg_id", nftCrdInfo.NftCrdRegId)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
				return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
			}

		case bcnmafiacommon.TxStatusF:
			// 카드 거래 정보 테이블에 실제사용된 수수료 입력
			realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
			trscCommCoinQnt, err := decimal.NewFromString(realTxFee)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
				return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
			}

			// 실패시 고정수수료 + 전송액 다시 반환
			mmbCoinBalance = wltInfo.HoldCoinQnt

			crdTrscData.TrscCommCoinQnt = trscCommCoinQnt
			crdTrscData.NftTrscStCd = "NF00700012" // 구매실패 : 블록체인 처리 실패
		}

		// 업데이트2 - 위에서 생성했던 nft 거래 정보에 트랜잭션처리상태에 따라 "거래상태코드", "거래코인수수료" 등 업데이트
		if err := db.Table("nft_crd_trsc_info").Where("nft_trsc_reg_id = ?", bizID).Updates(&crdTrscData).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		// 회원지갑 밸런스 업데이트
		if err := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, crdTrscData.TrscCoinTknCd).Updates(map[string]interface{}{"hold_coin_qnt": mmbCoinBalance}).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->GetBalance", "biz_wlt_addr", bizWltAddr)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}

		// 업무 지갑에 보유코인수량 변경 반영
		holdBalance := decimal.NewFromBigInt(balance, -18)
		dbBizWltUpdateTransfer := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, bcnmafiacommon.ChainKlaytn).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": holdBalance,
			"moddt":         srvrTime,
		})

		if err := dbBizWltUpdateTransfer.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->dbBizWltUpdateTransfer UpdateColumns", "biz_wlt_reg_id", bizWlt.BizWltRegId, "hold_coin_qnt", holdBalance.String())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.NftTrscReqReply{}
		}
	}

	ret.NftTknId = strconv.FormatInt(nftCrdInfo.NftTknId, 10)
	ret.NftCrdNo = pNftTrscReq.NftCrdNo
	ret.TrsnId = crdTrscData.PchTrsnId

	return true, "", "", ret
}

// NftCrdMing : NFT카드민팅
// @Summary :
// @Description :
func NftCrdMing(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNftCrdMingReq *bmlmafianft.NftCrdMingReq, client web3.Client) (bmlmafianft.NftCrdMingReply, bool, string, string) {
	var (
		nftCrdMingReply bmlmafianft.NftCrdMingReply
	)

	// 유틸리티 카드 민팅 : Smart contract 언동 안하고 민팅
	if strings.Compare(pNftCrdMingReq.NftCrdDvCd, "NF00100004") == 0 {

		// DB 시간 조회
		srvrTime, _ := utility.GetSrvrTime(db)

		// 등록ID 생성
		nftCrdRegId := utility.MakeBizID("NC", 4)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NF00100004->nftCrdRegId=", nftCrdRegId)

		// NFT카드번호 생성
		var newNoInfo bmlmafiacommon.NewNoInfo
		if err := db.Select("cnft.fn_get_biz_no(99999) as new_no").Table("dummy").Find(&newNoInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NF00100004->NftCrdMing->bmlmafiacommon.NewNoInfo")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, err.Error())
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		// 스마트컨트랙트 정보 가져옴
		var smctrtInfo dbmlmafianft.SmctrtInfo
		dbSmctrtInfo := db.Table("smctrt_info").Where("smctrt_cd = ? AND smctrt_st_cd = 'BC00400001'", pNftCrdMingReq.SmctrtCd).Order("regdt DESC").Take(&smctrtInfo)
		if err := dbSmctrtInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NF00100004->NftCrdMing->dbSmctrtInfo.Take", "smartcontract_code", pNftCrdMingReq.SmctrtCd)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, err.Error())
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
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
			NftCrdRegId:    nftCrdRegId,                   // NFT카드등록ID
			NftCrdNo:       newNoInfo.NewNo,               // NFT카드번호
			NftCrdDvCd:     pNftCrdMingReq.NftCrdDvCd,     // NFT카드구분코드
			NftCrdGrdCd:    pNftCrdMingReq.NftCrdGrdCd,    // NFT카드등급코드
			NftCrdAfltCd:   pNftCrdMingReq.NftCrdAfltCd,   // NFT카드계열코드
			NftCrdNm:       pNftCrdMingReq.NftCrdNm,       // NFT카드명
			NftCrdDestn:    pNftCrdMingReq.NftCrdDestn,    // NFT카드설명
			NftCrdStCd:     pNftCrdMingReq.NftCrdStCd,     // NFT카드상태코드
			BlkchnDvCd:     pNftCrdMingReq.BlkchnDvCd,     // 블록체인구분코드
			SmctrtRegId:    smctrtInfo.SmctrtRegId,        // 스마트컨트랙트등록ID
			UtltyCrdMontYn: pNftCrdMingReq.UtltyCrdMontYn, // 유틸리티카드장착여부
			BizWltRegId:    "",                            // 업무지갑등록ID
			Regdt:          srvrTime,                      // 등록일
			Regr:           "",                            // 등록자
		}

		if err := tx.Create(&cart).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NF00100004->NftCrdMing->dbmlmafianft.NftCrd")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, err.Error())
			tx.Rollback()
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		// NFT카드 이미지 정보 생성
		cartImg := dbmlmafianft.NftCrdImg{
			NftCrdRegId:  nftCrdRegId,                 // 카르텔등록ID
			ImgResolCd:   "CM00300001",                // 이미지해상도코드
			ImgPhycPath:  "",                          // 이미지물리경로
			ImgLogicPath: pNftCrdMingReq.NftCrdImgUrl, // 이미지논리경로
			Regdt:        srvrTime,                    // 등록일
			Regr:         "",                          // 등록자
		}

		if err := tx.Create(&cartImg).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->ddbmlmafianft.NftCrdImg")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, err.Error())
			tx.Rollback()
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NF00100004->NftCrdMing->Commit Error")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, txErr.Error())
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		// 회신 정보 생성
		nftCrdMingReply.NftCrdNo = newNoInfo.NewNo
		nftCrdMingReply.NftTknId = cart.NftTknId
		nftCrdMingReply.TrsnId = cart.TrsnId

	} else {
		// redis에서 카드 트랜잭션 처리에 사용할 업무지갑번호를 찾음
		rClient := utility.RedisInit()
		defer rClient.Close()

		var idx int
		bizWltRedisKey := "BWTX" + pNftCrdMingReq.BlkchnDvCd + "BC00700003"
		getKeyErr := rClient.GetKey(bizWltRedisKey, &idx)
		if getKeyErr != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->GetKey", "redisKey", bizWltRedisKey)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, getKeyErr.Error())
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		// 플랫폼에서 사용하는 업무지갑을 모두 가져옴
		var bizWlts []dbmlmafiacommon.BizWlt
		dbBizWlts := db.Table("biz_wlt").Where("utlz_dv_cd = 'BC00700003'").Order("regdt").Scan(&bizWlts)
		if err := dbBizWlts.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->dbBizWlts.Scan")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, err.Error())
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		if dbBizWlts.RowsAffected == 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->dbBizWlts.Scan result")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, dbBizWlts.RowsAffected)
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		// redis에서 찾은 지갑번호(idx)가 실제 운영중인 업무지갑 갯수보다 큰 경우
		if idx >= len(bizWlts) {
			idx = 0
		}
		bizWltRegID := bizWlts[idx].BizWltRegId
		bizWltAddr := "0x" + bizWlts[idx].WltAddr

		// 스마트컨트랙트 정보 가져옴
		var smctrtInfo dbmlmafianft.SmctrtInfo
		dbSmctrtInfo := db.Table("smctrt_info").Where("smctrt_cd = ? AND smctrt_st_cd = 'BC00400001'", pNftCrdMingReq.SmctrtCd).Order("regdt DESC").Take(&smctrtInfo)
		if err := dbSmctrtInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->dbSmctrtInfo.Take", "smartcontract_code", pNftCrdMingReq.SmctrtCd)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, err.Error())
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		// 업무지갑으로 트랜잭션을 만들기 위한 준비
		var cardGrade uint8
		switch pNftCrdMingReq.NftCrdGrdCd {
		case "NF00200002":
			cardGrade = 1 // S등급 카드
		case "NF00200011":
			cardGrade = 2 // A등급 카드
		case "NF00200021":
			cardGrade = 3 // Music
		case "NF00200022":
			cardGrade = 4 // Art
		case "NF00200023":
			cardGrade = 5 // Fashion
		case "NF00200024":
			cardGrade = 6 // Influence
		case "NF00200031":
			cardGrade = 1 // 부스트 카드
		case "NF00200032":
			cardGrade = 2 // 업그레이드 카드
		case "NF00200033":
			cardGrade = 3 // 재조합 카드
		case "NF00200041":
			cardGrade = 1 // 콘실리에르 카드
		case "NF00200042":
			cardGrade = 2 // 회계사 카드
		case "NF00200043":
			cardGrade = 3 // 마담 카드
		case "NF00200044":
			cardGrade = 4 // 스파이 카드
		}

		keyPath := filepath.Join(pNftCrdMingReq.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")
		password, errMsg := klaytnsdkutility.GetPassword(bizWlts[idx].WltPsw, bcnmafiacommon.Wk)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->GetPassword")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, errMsg)
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      bizWltAddr,
			To:           smctrtInfo.SmctrtAddr,
			FuncName:     "mint",
			Path:         keyPath,
			ContractType: smctrtInfo.SmctrtCd,
			Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
			Password:     password,
		}

		// 업무지갑 계정으로 민팅
		txInfo, errMsg := klaytnsdkservice.ExecTx(execTxInfo, client, common.HexToAddress(bizWltAddr), big.NewInt(1), cardGrade)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->ExecTx", "execTxInfo", execTxInfo, "to", bizWltAddr, "grade", cardGrade)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, errMsg)
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		var (
			txStatus = bcnmafiacommon.TxStatusP
			receipt  *klaytnsdkbmlcommon.ReceiptNew
			err      error
		)

		for i := 0; i < 3; i++ {
			time.Sleep(1 * time.Second)

			isChecked, _ := klaytnsdkservice.CheckTxHash(txInfo, client)
			if isChecked {
				receipt, err = klaytnsdkservice.GetTransactionReceiptNew(txInfo.Hash)
				txStatus = klaytnsdkservice.CheckReceiptStatus(txInfo.Hash.String(), receipt, err)

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}
		}

		// DB 시간 조회
		srvrTime, _ := utility.GetSrvrTime(db)

		// 등록ID 생성
		nftCrdRegId := utility.MakeBizID("NC", 4)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "nftCrdRegId=", nftCrdRegId)

		// NFT카드번호 생성
		var newNoInfo bmlmafiacommon.NewNoInfo
		if err := db.Select("cnft.fn_get_biz_no(99999) as new_no").Table("dummy").Find(&newNoInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->bmlmafiacommon.NewNoInfo")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, err.Error())
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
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
			NftCrdRegId:    nftCrdRegId,                   // NFT카드등록ID
			NftCrdNo:       newNoInfo.NewNo,               // NFT카드번호
			NftCrdDvCd:     pNftCrdMingReq.NftCrdDvCd,     // NFT카드구분코드
			NftCrdGrdCd:    pNftCrdMingReq.NftCrdGrdCd,    // NFT카드등급코드
			NftCrdAfltCd:   pNftCrdMingReq.NftCrdAfltCd,   // NFT카드계열코드
			NftCrdNm:       pNftCrdMingReq.NftCrdNm,       // NFT카드명
			NftCrdDestn:    pNftCrdMingReq.NftCrdDestn,    // NFT카드설명
			NftCrdStCd:     pNftCrdMingReq.NftCrdStCd,     // NFT카드상태코드
			BlkchnDvCd:     pNftCrdMingReq.BlkchnDvCd,     // 블록체인구분코드
			SmctrtRegId:    smctrtInfo.SmctrtRegId,        // 스마트컨트랙트등록ID
			UtltyCrdMontYn: pNftCrdMingReq.UtltyCrdMontYn, // 유틸리티카드장착여부
			BizWltRegId:    bizWltRegID,                   // 업무지갑등록ID
			Regdt:          srvrTime,                      // 등록일
			Regr:           "",                            // 등록자
		}

		switch txStatus {
		case bcnmafiacommon.TxStatusP:
			// pending일 때 처리
			cart.TrsnId = txInfo.Hash.String()[2:]

			hashString := txInfo.Hash.Hex()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "KlytNftTrscReqJob-->pending job", hashString+" is pending")

			rClient := utility.RedisInit()
			defer rClient.Close()

			redisValue := klaytnsdkbmlcommon.ValuesForBatch{
				NftCrdRegId: nftCrdRegId,
				Function:    "mint",
			}
			if err := rClient.SetKey("K"+hashString, redisValue, 0); err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytNftTrscReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "KlytNftTrscReqJob-->SetKey", err.Error())
			}
		case bcnmafiacommon.TxStatusS:
			// 성공일 때 처리
			abiMap := klaytnsdkservice.GetAbiMap()
			ok, logs := klaytnsdkservice.GetEventLogs(*receipt, abiMap[smctrtInfo.SmctrtCd])

			if ok {
				var targetLog klaytnsdkbmlcommon.EventLogs
				for _, log := range logs {
					if strings.Compare(log.Name, "TransferSingle") == 0 {
						targetLog = log
						break
					}
				}

				for _, param := range targetLog.Params {
					if strings.Compare(param.Name, "id") == 0 {
						_tokenId, err := strconv.ParseInt(param.Value, 0, 64)
						if err != nil {
							utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->ParseInt(tokenId)", "param.Value", param.Value)
							utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, err.Error())
							return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
						}

						cart.NftTknId = _tokenId
						break
					}
				}
				cart.TrsnId = txInfo.Hash.String()[2:]
			}
		case bcnmafiacommon.TxStatusF:
			// 실패일 때 처리
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->CheckTxStatus", "tx Failed")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg)
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		if err := tx.Create(&cart).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->dbmlmafianft.NftCrd")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, err.Error())
			tx.Rollback()
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		// NFT카드 이미지 정보 생성
		cartImg := dbmlmafianft.NftCrdImg{
			NftCrdRegId:  nftCrdRegId,                 // 카르텔등록ID
			ImgResolCd:   "CM00300001",                // 이미지해상도코드
			ImgPhycPath:  "",                          // 이미지물리경로
			ImgLogicPath: pNftCrdMingReq.NftCrdImgUrl, // 이미지논리경로
			Regdt:        srvrTime,                    // 등록일
			Regr:         "",                          // 등록자
		}

		if err := tx.Create(&cartImg).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->ddbmlmafianft.NftCrdImg")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, err.Error())
			tx.Rollback()
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->Commit Error")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800015Msg, txErr.Error())
			return nftCrdMingReply, false, bcnmafiacommon.E000800015, bcnmafiacommon.E000800015Msg
		}

		// 회신 정보 생성
		nftCrdMingReply.NftCrdNo = newNoInfo.NewNo
		nftCrdMingReply.NftTknId = cart.NftTknId
		nftCrdMingReply.TrsnId = cart.TrsnId

		// 다음 업무지갑을 가져올 수 있도록 idx를 1만큼 증가
		idx += 1
		setKeyErr := rClient.SetKey(bizWltRedisKey, idx, 0)

		// 에러이지만 업무지갑 분배 실패를 서비스동작 실패로 볼 이유는 없으므로 로그만 생성
		if setKeyErr != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdMing->SetKey", setKeyErr.Error())
		}

	}

	return nftCrdMingReply, true, "", ""
}

// ProfNftCrdSaveReqInfo : 프로필 NFT 카드 저장
// @Summary : 요청한 NFT 카드를 회원의 프로필로 등록한다
// @Description :
func ProfNftCrdSaveReqInfo(db *gorm.DB, pProfNftCrdSaveReq *bmlmafianft.ProfNftCrdSaveReq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {

	var crdRegId string
	dbCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd != ?", pProfNftCrdSaveReq.NftCrdNo, pMmbInfo.MmbRegId, bcnmafiacommon.CardUt).Take(&crdRegId)
	if err := dbCrdInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfNftCrdSaveReqInfo->dbCrdInfo.Take", "card_number", pProfNftCrdSaveReq.NftCrdNo, "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfNftCrdSaveReqInfo-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, errMsg)
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg
	}

	dbUpdateMmbInfo := db.Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).UpdateColumns(map[string]interface{}{
		"prof_nft_crd_reg_id": crdRegId,
		"moddt":               srvrTime,
	})

	if err := dbUpdateMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfNftCrdSaveReqInfo-->dbUpdateMmbInfo.UpdateColumns", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800004, err.Error())
		return false, bcnmafiacommon.E000800004, bcnmafiacommon.E000800004Msg
	}

	if dbUpdateMmbInfo.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfNftCrdSaveReqInfo-->dbUpdateMmbInfo.UpdateColumns")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800004, dbUpdateMmbInfo.RowsAffected)
		return false, bcnmafiacommon.E000800004, bcnmafiacommon.E000800004Msg
	}

	return true, "", ""
}

// CartNftTrscReqJob : 카르텔 NFT 거래 요청
// @Summary : 다른 지갑으로 카르텔 NFT를 출금한다
// @Description :
func CartNftTrscReqJob(db *gorm.DB, pCartNftTrscReq *bmlmafianft.CartNftTrscReq, pMmbInfo bmlmafiamem.MmbInfo, pKlaytnClient web3.Client, pPolygonClient web3.Client) (bool, string, string, bmlmafianft.CartNftTrscReqReply) {
	var ret bmlmafianft.CartNftTrscReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartNftTrscReq.Pin_No)

	targetWltAddr := pCartNftTrscReq.WltAddr
	if !strings.HasPrefix(pCartNftTrscReq.WltAddr, "0x") {
		targetWltAddr = "0x" + pCartNftTrscReq.WltAddr
	}

	// 출금하려는 카드 정보 가져옴
	var nftCrdInfo dbmlmafiacart.CartNft
	dbCartNftInfo := db.Select("cn.cart_nft_reg_id, cn.nft_tkn_id, cn.biz_wlt_reg_id, cn.smctrt_reg_id, cn.sale_nft_crd_reg_id, cn.blkchn_dv_cd")
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft cn")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = cn.cur_ownr_mmb_reg_id")
	dbCartNftInfo = dbCartNftInfo.Where("cn.cart_nft_no = ? AND cn.cur_ownr_mmb_reg_id = ?", pCartNftTrscReq.CartNftNo, pMmbInfo.MmbRegId)
	dbCartNftInfo = dbCartNftInfo.Take(&nftCrdInfo)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->dbCartNftInfo.Take", "card_number", pCartNftTrscReq.CartNftNo, "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800012, err.Error())
		return false, bcnmafiacommon.E000800012, bcnmafiacommon.E000800012Msg, bmlmafianft.CartNftTrscReqReply{}
	}

	var targetRegId string
	dbMmbInfo := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd AND coin_tkn_cd = ?", targetWltAddr[2:], bcnmafiacommon.CoinTknKlay).Find(&targetRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Scan", "wallet_address", targetWltAddr[2:])
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
	}

	var cartSmctrtInfo dbmlmafiacart.CartSmctrtInfo
	dbCartSmctrtInfo := db.Select("smctrt_addr, smctrt_no, abi_file_path, cart_smctrt_cd")
	dbCartSmctrtInfo = dbCartSmctrtInfo.Table("cart_smctrt_info")
	dbCartSmctrtInfo = dbCartSmctrtInfo.Where("smctrt_reg_id = ? AND smctrt_st_cd = 'BC00400001'", nftCrdInfo.SmctrtRegId)
	dbCartSmctrtInfo = dbCartSmctrtInfo.Take(&cartSmctrtInfo)
	if err := dbCartSmctrtInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
	}

	var (
		trscCoinTknCd string
		client        web3.Client // 대상 카드의 체인에 따라 web3 클라이언트가 할당 됨
	)

	switch nftCrdInfo.BlkchnDvCd {
	case bcnmafiacommon.ChainKlaytn:
		trscCoinTknCd = bcnmafiacommon.CoinTknKlay // Klay
		client = pKlaytnClient
	case bcnmafiacommon.ChainPolygon:
		trscCoinTknCd = bcnmafiacommon.CoinTknMatic // Matic
		client = pPolygonClient
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "invalid card info", "nftCrdInfo.BlkchnDvCd ", nftCrdInfo.BlkchnDvCd)
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
	}

	var wltInfo dbmlmafiawlt.MmbWlt
	dbMmbWltInfo := db.Select(`
		mw.mmb_reg_id,
		mw.wlt_addr,
		mw.blkchn_dv_cd,
		mw.coin_tkn_cd,
		mw.wlt_nm,
		mw.wlt_st_cd,
		mw.prvkey_file_path,
		wlt_psw,
		mw.hold_coin_qnt,
		mw.biz_wlt_reg_id,
		mw.wlt_reg_seq
	`)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("mw.coin_tkn_cd = ? AND mi.pin_no = ? AND mi.mmb_no = ? AND mw.wlt_st_cd = 'WL00100001'", trscCoinTknCd, hashPinNo, pMmbInfo.MmbNo)
	dbMmbWltInfo = dbMmbWltInfo.Take(&wltInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
	}
	wltAddr := "0x" + wltInfo.WltAddr

	// otp체크
	valid := totp.Validate(pCartNftTrscReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Validate", "OTP Invalid passcode!")
		return false, bcnmafiacommon.E000800016, bcnmafiacommon.E000800016Msg, bmlmafianft.CartNftTrscReqReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011)
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
	}

	// 출금자 회원 지갑 이력 생성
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
		WltHistDvCd:    "WL00800004",
		Regdt:          srvrTime,
		Regr:           "",
	}

	if err := db.Create(&mmbWltHist).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->db.Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
	}

	bizID := utility.MakeBizID("CT", 4)
	crdTrscData := dbmlmafiacart.CartNftTrscInfo{
		CartNftTrscRegId: bizID,
		CartNftRegId:     nftCrdInfo.CartNftRegId,
		InoutDvCd:        "CM00600001",
		TrscDvCd:         "NF00800002",
		TnsfMmbRegId:     pMmbInfo.MmbRegId,
		UdtkMmbRegId:     targetRegId,
		UdtkWltAddr:      targetWltAddr[2:],
		Trddy:            srvrTime,
		TrscBlkchnDvCd:   wltInfo.BlkchnDvCd,
		TrscCoinTknCd:    trscCoinTknCd,
		TrscCoinQnt:      decimal.Zero, // 코인혹은 토큰
		TrscCommCoinQnt:  decimal.Zero, // 고정
		TrscAmt:          0,
		NftTknId:         nftCrdInfo.NftTknId,
		PchTrsnId:        "",
		NftPmtTypCd:      "NF00500001",
		PmtMetdRegId:     "",
		LegtPmtApvNo:     "",
		NftTrscNo:        utility.MakeBizNumber("T", 19),
		ItlmMmsCnt:       0,
		CartNftSaleRegId: nftCrdInfo.SaleNftCrdRegId,
		LegtTrsnNo:       "",
		PgTrscNo:         "",
		PgOrdrNo:         "",
	}

	// 트랜잭션 Start
	dbTx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			dbTx.Rollback()
		}
	}()

	// 회원->회원 거래 / 회원->외부 거래 2가지 케이스에서 공통으로 사용하는 거래내역을 먼저 생성
	if err := dbTx.Create(&crdTrscData).Error; err != nil {

		dbTx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Create")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011)
		return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
	}

	var nftCrdStCd string
	if strings.Compare(targetRegId, "") != 0 {

		// 수령주소가 회원이 가진 다른 메인넷의 지갑 주소인지 확인
		ok, errCd, errMsg := checkRcvWlt(db, pMmbInfo, targetWltAddr[2:], trscCoinTknCd)
		if !ok {
			return ok, errCd, errMsg, bmlmafianft.CartNftTrscReqReply{}
		}

		// 내부 -> 내부
		crdTrscData.NftTrscStCd = "NF00700008"                            // 보유중
		nftCrdStCd = "NF00300004"                                         // 보유중
		crdTrscData.TrscCpldt = sql.NullTime{Time: srvrTime, Valid: true} // 거래완료일
		crdTrscData.TnsfWltAddr = wltAddr[2:]
		crdTrscData.PlfrmTrmsComm = decimal.Zero

		if err := dbTx.Commit().Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Create commit")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		// nft_crd테이블에 카드 소유주 변경
		dbGiftReqTx := db.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ?", nftCrdInfo.CartNftRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": targetRegId, "cart_nft_st_cd": nftCrdStCd, "moddt": srvrTime})
		if err := dbGiftReqTx.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Updates", "cart_nft_reg_id", nftCrdInfo.CartNftRegId, "cur_owner_mmb_reg_id", targetRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		if dbGiftReqTx.RowsAffected == 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, dbGiftReqTx.RowsAffected)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		// 카르텔 nft 거래 정보 업데이트
		if err := db.Table("cart_nft_trsc_info").Where("cart_nft_trsc_reg_id = ?", bizID).Updates(crdTrscData).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Updates", "cart_nft_reg_id", nftCrdInfo.CartNftRegId, "cur_owner_mmb_reg_id", targetRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}
	} else {
		// 내부 -> 외부

		var fixedFee decimal.Decimal
		dbFixedFeeInfo := db.Select("refn_value_1").Table("com_cd_info").Where("com_cd = ?", trscCoinTknCd).Take(&fixedFee)
		if err := dbFixedFeeInfo.Error; err != nil {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->dbFixedFeeInfo.Take")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		// 고정수수료 미보유시 거절
		if fixedFee.Cmp(wltInfo.HoldCoinQnt) > 0 {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->coin balance cmp")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+wltInfo.HoldCoinQnt.String())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, bmlmafianft.CartNftTrscReqReply{}
		}
		crdTrscData.PlfrmTrmsComm = fixedFee

		// NFT카드에 지정된 업무지갑 가져옴
		var bizWlt dbmlmafiacommon.BizWlt
		dbBizWltInfo := db.Select("wlt_addr, wlt_psw, hold_coin_qnt, hold_tkn_qnt").Table("biz_wlt").Where("blkchn_dv_cd = ? AND biz_wlt_reg_id = ?", nftCrdInfo.BlkchnDvCd, nftCrdInfo.BizWltRegId).Scan(&bizWlt)
		if err := dbBizWltInfo.Error; err != nil {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->dbBizWltInfo.Scan", "biz_wlt_reg_id", nftCrdInfo.BizWltRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		// 업무지갑을 찾을 수 없는 경우도 오류로 간주
		if dbBizWltInfo.RowsAffected == 0 {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, dbBizWltInfo.RowsAffected)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		crdTrscData.TnsfWltAddr = bizWlt.WltAddr

		bizWltAddr := "0x" + bizWlt.WltAddr
		keyPath := filepath.Join(wltInfo.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")

		// password 복호화
		password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->GetPassword")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, errMsg)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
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

		abiMap := klaytnsdkservice.GetAbiMap()

		var input []byte
		switch cartSmctrtInfo.CartSmctrtCd {
		case "BC01000002":
			// ERC721
			input, errMsg = klaytnsdkutility.GetInputData(abiMap[cartSmctrtInfo.SmctrtNo], "safeTransferFrom", common.HexToAddress(bizWltAddr), common.HexToAddress(targetWltAddr), big.NewInt(int64(nftCrdInfo.NftTknId)))
		case "BC01000003":
			// ERC1155
			input, errMsg = klaytnsdkutility.GetInputData(abiMap[cartSmctrtInfo.SmctrtNo], "safeTransferFrom", common.HexToAddress(bizWltAddr), common.HexToAddress(targetWltAddr), big.NewInt(int64(nftCrdInfo.NftTknId)), big.NewInt(1), []byte{})
		}

		if strings.Compare(errMsg, "") != 0 {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscReqJob-->GetInputData", "from", bizWltAddr, "to", targetWltAddr, "id", nftCrdInfo.NftTknId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, errMsg)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		data = hexutil.Encode(input)

		// 컨트랙트의 함수를 호출해야하므로 to는 스마트 컨트랙트 주소로 설정
		to = common.HexToAddress(cartSmctrtInfo.SmctrtAddr)

		msg := map[string]interface{}{
			"From":  from,
			"To":    to,
			"Value": value,
			"Data":  data,
		}

		var out string
		var err error

		switch nftCrdInfo.BlkchnDvCd {
		case bcnmafiacommon.ChainKlaytn:
			out, _, _, err = klaytnsdkservice.GetEstimateGas(msg, client)
		case bcnmafiacommon.ChainPolygon:
			out, _, _, err = polygonsdkservice.GetEstimateGas(msg, client)
		default:
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "invalid card info", "nftCrdInfo.BlkchnDvCd ", nftCrdInfo.BlkchnDvCd)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}
		if err != nil {
			dbTx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->GetEstimateGas", "from", from.String(), "to", to.String(), "value", value, "data", data)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		// 위쪽 GetEstimateGas에서 업무지갑의 카드보유유무, 밸런스체크까지 완료된 후 카르텔 nft 거래 정보 테이블 생성
		if err := dbTx.Commit().Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Create commit")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011)
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		// 카드 거래 정보 테이블에 수수료 입력
		trscCommCoinQnt, err := decimal.NewFromString(out)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->NewFromString", "out", out)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}
		crdTrscData.TrscCommCoinQnt = trscCommCoinQnt

		// 트랜잭션 수수료
		transferFee := new(big.Float)
		transferFee.SetString(out)

		var tx *web3.Transaction
		switch cartSmctrtInfo.CartSmctrtCd {
		case "BC01000002":
			// ERC721
			execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
				Account:      bizWltAddr,
				To:           cartSmctrtInfo.SmctrtAddr,
				RegID:        pMmbInfo.MmbRegId,
				FuncName:     "safeTransferFrom",
				Path:         keyPath,
				ContractType: cartSmctrtInfo.SmctrtNo,
				Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
				Password:     password,
			}

			// NFT 전송
			tx, errMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(bizWltAddr), common.HexToAddress(targetWltAddr), big.NewInt(int64(nftCrdInfo.NftTknId)))

		case "BC01000003":
			// ERC1155
			execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
				Account:      bizWltAddr,
				To:           cartSmctrtInfo.SmctrtAddr,
				RegID:        pMmbInfo.MmbRegId,
				FuncName:     "safeTransferFrom",
				Path:         keyPath,
				ContractType: cartSmctrtInfo.SmctrtNo,
				Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
				Password:     password,
			}

			// NFT 전송
			tx, errMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(bizWltAddr), common.HexToAddress(targetWltAddr), big.NewInt(int64(nftCrdInfo.NftTknId)), big.NewInt(1), []byte{})
		}

		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->ExecNewTx", "from", bizWltAddr, "to", wltAddr, "id", nftCrdInfo.NftTknId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800014, errMsg)
			return false, bcnmafiacommon.E000800014, bcnmafiacommon.E000800014Msg, bmlmafianft.CartNftTrscReqReply{}
		}
		crdTrscData.PchTrsnId = tx.Hash.String()[2:]

		// 업데이트1 - 위에서 생성했던 카르텔 nft 거래 정보에 트랜잭션ID 업데이트
		if err := db.Table("cart_nft_trsc_info").Where("cart_nft_trsc_reg_id = ?", bizID).Updates(&crdTrscData).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		// 트랜잭션 상태 확인
		var (
			txStatus = bcnmafiacommon.TxStatusP
			receipt  *klaytnsdkbmlcommon.ReceiptNew
		)

		for i := 0; i < 3; i++ {
			time.Sleep(1 * time.Second)

			isChecked, _ := klaytnsdkservice.CheckTxHash(tx, client)
			if isChecked {
				switch nftCrdInfo.BlkchnDvCd {
				case bcnmafiacommon.ChainKlaytn:
					receipt, err = klaytnsdkservice.GetTransactionReceiptNew(tx.Hash)
				case bcnmafiacommon.ChainPolygon:
					receipt, err = polygonsdkservice.GetTransactionReceiptNew(tx.Hash)
				default:
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "invalid card info", "nftCrdInfo.BlkchnDvCd ", nftCrdInfo.BlkchnDvCd)
					return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
				}

				txStatus = klaytnsdkservice.CheckReceiptStatus(tx.Hash.String(), receipt, err)
			}

			// 성공 혹은 실패일 때는 루프 탈출
			if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
				break
			}
		}

		// 회원 지갑밸런스
		mmbCoinBalance := wltInfo.HoldCoinQnt.Sub(fixedFee)

		switch txStatus {
		case bcnmafiacommon.TxStatusP:
			// pending상태일 때 redis로 코인 혹은 토큰 거래에 대한 transaction hash를 남김
			crdTrscData.NftTrscStCd = "NF00700007" // 소유권이전중 : 양수자 결재 및 구매 처리
			nftCrdStCd = "NF00300011"              // 출금중
			hashString := tx.Hash.Hex()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftTrscReqJob-->pending job", hashString+" is pending")

			rClient := utility.RedisInit()
			defer rClient.Close()

			redisValue := klaytnsdkbmlcommon.ValuesForBatch{
				NftCrdRegId: nftCrdInfo.CartNftRegId,
				Function:    "safeTransferFrom",
			}

			var keyName string
			switch nftCrdInfo.BlkchnDvCd {
			case bcnmafiacommon.ChainKlaytn:
				keyName = "K" + hashString
			case bcnmafiacommon.ChainEthereum:
				keyName = "E" + hashString
			case bcnmafiacommon.ChainPolygon:
				keyName = "P" + hashString
			}

			if err := rClient.SetKey(keyName, redisValue, 0); err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->SetKey", err.Error())
			}

			// cart_nft테이블에 카드 상태 변경
			dbGiftReqTx := db.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ?", nftCrdInfo.CartNftRegId).Updates(map[string]interface{}{"cart_nft_st_cd": nftCrdStCd, "moddt": srvrTime})
			if err := dbGiftReqTx.Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Updates", "cart_nft_reg_id", nftCrdInfo.CartNftRegId)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
				return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
			}

		case bcnmafiacommon.TxStatusS:

			// 폴리곤 NFT 카드는 성공인 경우에도 배치에서 처리(reorg 고려)
			if strings.Compare(nftCrdInfo.BlkchnDvCd, bcnmafiacommon.ChainPolygon) == 0 {
				// pending상태일 때 redis로 코인 혹은 토큰 거래에 대한 transaction hash를 남김
				crdTrscData.NftTrscStCd = "NF00700007" // 소유권이전중 : 양수자 결재 및 구매 처리
				nftCrdStCd = "NF00300011"              // 출금중
				hashString := tx.Hash.Hex()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftTrscReqJob-->polygon job ", hashString+"  succeeded, but passed to batch")

				rClient := utility.RedisInit()
				defer rClient.Close()

				redisValue := klaytnsdkbmlcommon.ValuesForBatch{
					NftCrdRegId: nftCrdInfo.CartNftRegId,
					Function:    "safeTransferFrom",
				}

				keyName := "P" + hashString

				if err := rClient.SetKey(keyName, redisValue, 0); err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->SetKey", err.Error())
				}

				// cart_nft테이블에 카드 상태 변경
				dbGiftReqTx := db.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ?", nftCrdInfo.CartNftRegId).Updates(map[string]interface{}{"cart_nft_st_cd": nftCrdStCd, "moddt": srvrTime})
				if err := dbGiftReqTx.Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Updates", "cart_nft_reg_id", nftCrdInfo.CartNftRegId)
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
					return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
				}
			}

			// 카드 거래 정보 테이블에 실제사용된 수수료 입력
			realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
			trscCommCoinQnt, err := decimal.NewFromString(realTxFee)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
				return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
			}

			crdTrscData.TrscCommCoinQnt = trscCommCoinQnt
			crdTrscData.NftTrscStCd = "NF00700008"                            // 소유권이전완료 : 양수자 보유중시 완료
			nftCrdStCd = "NF00300012"                                         // 출금완료
			crdTrscData.TrscCpldt = sql.NullTime{Time: srvrTime, Valid: true} // 거래완료일

			// cart_nft테이블에 카드 소유주 변경
			dbGiftReqTx := db.Model(&dbmlmafiacart.CartNft{}).Where("cart_nft_reg_id = ?", nftCrdInfo.CartNftRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": targetRegId, "cart_nft_st_cd": nftCrdStCd, "moddt": srvrTime})
			if err := dbGiftReqTx.Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Updates", "cart_nft_reg_id", nftCrdInfo.CartNftRegId)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
				return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
			}

		case bcnmafiacommon.TxStatusF:
			// 카드 거래 정보 테이블에 실제사용된 수수료 입력
			realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
			trscCommCoinQnt, err := decimal.NewFromString(realTxFee)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
				return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
			}

			// 실패시 고정수수료 + 전송액 다시 반환
			mmbCoinBalance = wltInfo.HoldCoinQnt

			crdTrscData.TrscCommCoinQnt = trscCommCoinQnt
			crdTrscData.NftTrscStCd = "NF00700012" // 구매실패 : 블록체인 처리 실패
		}

		// 업데이트2 - 위에서 생성했던 카르텔 nft 거래 정보에 트랜잭션처리상태에 따라 "거래상태코드", "거래코인수수료" 등 업데이트
		if err := db.Table("cart_nft_trsc_info").Where("cart_nft_trsc_reg_id = ?", bizID).Updates(&crdTrscData).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		// 회원지갑 밸런스 업데이트
		if err := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, crdTrscData.TrscCoinTknCd).Updates(map[string]interface{}{"hold_coin_qnt": mmbCoinBalance}).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->Updates")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->GetBalance", "biz_wlt_addr", bizWltAddr)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}

		// 업무 지갑에 보유코인수량 변경 반영
		holdBalance := decimal.NewFromBigInt(balance, -18)
		dbBizWltUpdateTransfer := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", nftCrdInfo.BizWltRegId, nftCrdInfo.BlkchnDvCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": holdBalance,
			"moddt":         srvrTime,
		})

		if err := dbBizWltUpdateTransfer.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscReqJob-->dbBizWltUpdateTransfer UpdateColumns", "biz_wlt_reg_id", bizWlt.BizWltRegId, "hold_coin_qnt", holdBalance.String())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800011, err.Error())
			return false, bcnmafiacommon.E000800011, bcnmafiacommon.E000800011Msg, bmlmafianft.CartNftTrscReqReply{}
		}
	}

	ret.NftTknId = strconv.FormatInt(nftCrdInfo.NftTknId, 10)
	ret.CartNftNo = pCartNftTrscReq.CartNftNo
	ret.TrsnId = crdTrscData.PchTrsnId

	return true, "", "", ret
}

// CartGftReqJob : 카르텔 NFT 선물 요청
// @Summary : 다른 이용자에게 카르텔 NFT를 선물한다.
// @Description :
func CartNftGftReqJob(db *gorm.DB, pCartNftGftReq *bmlmafianft.CartNftGftReq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {
	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartNftGftReq.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob_v2-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800017)
		return false, bcnmafiacommon.E000800017, bcnmafiacommon.E000800017Msg
	}

	// otp 동작 확인용 코드
	code, err := totp.GenerateCode(pMmbInfo.GoglOtimpKy, time.Now().UTC())
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob-->GenerateCode", "otp GenerateCode error")
		return false, bcnmafiacommon.E000800016, bcnmafiacommon.E000800016Msg
	}

	// otp체크
	valid := totp.Validate(pCartNftGftReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob-->Validate", "OTP Invalid passcode!")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob-->OTP code compare", "Generated otp code: ", code, "request otp code: ", pCartNftGftReq.GoglOtimpCertNo)
		return false, bcnmafiacommon.E000800016, bcnmafiacommon.E000800016Msg
	}

	var blkchnDvCd string
	dbCartNftInfo := db.Select("blkchn_dv_cd")
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft")
	dbCartNftInfo = dbCartNftInfo.Where("cart_nft_no = ?", pCartNftGftReq.CartNftNo)
	dbCartNftInfo = dbCartNftInfo.Take(&blkchnDvCd)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob_v2-->dbCartNftInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// 회원 지갑이 '사용' 상태인지 확인
	var isOk bool
	dbMmbWltInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1 
			FROM mmb_wlt 
			WHERE wlt_st_cd = 'WL00100001' AND mmb_reg_id = ? AND blkchn_dv_cd = ?
		) as is_ok
	`, pMmbInfo.MmbRegId, blkchnDvCd)
	dbMmbWltInfo = dbMmbWltInfo.Take(&isOk)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob_v2-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	if !isOk {
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob_v2-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008)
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
	defer func() {
		if r := recover(); r != nil {
			dbGiftReqTx.Rollback()
		}
	}()

	nftCrdUpdateQuery := fmt.Sprintf(`
		UPDATE cart_nft cn
		JOIN mmb_info mi ON mi.mmb_reg_id = cn.cur_ownr_mmb_reg_id
		SET cn.cur_ownr_mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = '%s'), cn.moddt = '%s'
		WHERE cart_nft_no = '%s' AND mmb_no = '%s'
	`, pCartNftGftReq.GftMmbNo, nowTime.Format("2006-01-02 15:04:05.000"), pCartNftGftReq.CartNftNo, pCartNftGftReq.MmbNo)

	// 에러 여부 및 조건에 부합하는 데이터가 실제 업데이트 되었는지 확인
	if tx := dbGiftReqTx.Exec(nftCrdUpdateQuery); tx.Error != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob_v2-->Exec")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, tx.Error.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	} else if tx.RowsAffected == 0 {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftGftReqJob_v2-->Exec result", "업데이트 조건에 부합하는 데이터 없음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800009, tx.RowsAffected)
		return false, bcnmafiacommon.E000800009, bcnmafiacommon.E000800009Msg
	}

	// 위에서 해당 카드의 원래 소유주를 변경했으므로 선물받을 등록번호로 nft를 찾음
	mmbRegIdQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pCartNftGftReq.MmbNo)
	giftMmbRegIdQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pCartNftGftReq.GftMmbNo)
	giftChainingTx := dbGiftReqTx.Select("cart_nft_reg_id, nft_tkn_id, (?), (?)", mmbRegIdQuery, giftMmbRegIdQuery)
	giftChainingTx.Table("cart_nft")
	giftChainingTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = cart_nft.cur_ownr_mmb_reg_id")
	giftChainingTx.Where("cart_nft_no = ? AND mmb_no = ?", pCartNftGftReq.CartNftNo, pCartNftGftReq.GftMmbNo)

	row := giftChainingTx.Row()
	if err := row.Err(); err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftGftReqJob_v2-->Row", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	err = row.Scan(&nftCrdRegId, &nftTknId, &mmbRegId, &giftMmbRegId)
	if err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftGftReqJob_v2-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// cart_nft_gft_trsc_info테이블에 선물거래정보 데이터 삽입
	giftTrscData := dbmlmafiacart.CartNftGftTrscInfo{
		CartNftGftTrscRegId: utility.MakeBizID("TG", 4),
		CartNftRegId:        nftCrdRegId,
		TnsfMmbRegId:        mmbRegId,
		UdtkMmbRegId:        giftMmbRegId,
		GftTrddy:            nowTime,
		GftTrscStCd:         "NF00600002",
		NftTknId:            nftTknId,
		CartNftGftTrscNo:    utility.MakeBizNumber("TG", 18),
	}

	if tx := dbGiftReqTx.Create(&giftTrscData); tx.Error != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftGftReqJob_v2-->Create", tx.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800010, tx.Error.Error())
		return false, bcnmafiacommon.E000800010Msg, bcnmafiacommon.E000800010Msg
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := dbGiftReqTx.Commit().Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftGftReqJob_v2-->Commit", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	return true, "", ""
}

// CartNftGftReqJob_v2 : 카르텔 NFT 선물 요청 v110
// @Summary : 다른 이용자에게 카르텔 NFT를 선물한다.
// @Description :
func CartNftGftReqJob_v2(db *gorm.DB, pCartNftGftReq *bmlmafianft.CartNftGftReq_v2, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {
	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pCartNftGftReq.Pin_No)
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("pin_no = ? AND mmb_no = ?", hashPinNo, pMmbInfo.MmbNo).Take(new(string))
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob_v2-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800017)
		return false, bcnmafiacommon.E000800017, bcnmafiacommon.E000800017Msg
	}

	var blkchnDvCd string
	dbCartNftInfo := db.Select("blkchn_dv_cd")
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft")
	dbCartNftInfo = dbCartNftInfo.Where("cart_nft_no = ?", pCartNftGftReq.CartNftNo)
	dbCartNftInfo = dbCartNftInfo.Take(&blkchnDvCd)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob_v2-->dbCartNftInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// 회원 지갑이 '사용' 상태인지 확인
	var isOk bool
	dbMmbWltInfo := db.Raw(`
		SELECT EXISTS(
			SELECT 1 
			FROM mmb_wlt 
			WHERE wlt_st_cd = 'WL00100001' AND mmb_reg_id = ? AND blkchn_dv_cd = ?
		) as is_ok
	`, pMmbInfo.MmbRegId, blkchnDvCd)
	dbMmbWltInfo = dbMmbWltInfo.Take(&isOk)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob_v2-->dbMmbWltInfo.Take")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	if !isOk {
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob_v2-->GetSrvrTime")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008)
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
	defer func() {
		if r := recover(); r != nil {
			dbGiftReqTx.Rollback()
		}
	}()

	nftCrdUpdateQuery := fmt.Sprintf(`
		UPDATE cart_nft cn
		JOIN mmb_info mi ON mi.mmb_reg_id = cn.cur_ownr_mmb_reg_id
		SET cn.cur_ownr_mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = '%s'), cn.moddt = '%s'
		WHERE cart_nft_no = '%s' AND mmb_no = '%s'
	`, pCartNftGftReq.GftMmbNo, nowTime.Format("2006-01-02 15:04:05.000"), pCartNftGftReq.CartNftNo, pCartNftGftReq.MmbNo)

	// 에러 여부 및 조건에 부합하는 데이터가 실제 업데이트 되었는지 확인
	if tx := dbGiftReqTx.Exec(nftCrdUpdateQuery); tx.Error != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftGftReqJob_v2-->Exec")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, tx.Error.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	} else if tx.RowsAffected == 0 {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftGftReqJob_v2-->Exec result", "업데이트 조건에 부합하는 데이터 없음")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800009, tx.RowsAffected)
		return false, bcnmafiacommon.E000800009, bcnmafiacommon.E000800009Msg
	}

	// 위에서 해당 카드의 원래 소유주를 변경했으므로 선물받을 등록번호로 nft를 찾음
	mmbRegIdQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pCartNftGftReq.MmbNo)
	giftMmbRegIdQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pCartNftGftReq.GftMmbNo)
	giftChainingTx := dbGiftReqTx.Select("cart_nft_reg_id, nft_tkn_id, (?), (?)", mmbRegIdQuery, giftMmbRegIdQuery)
	giftChainingTx.Table("cart_nft")
	giftChainingTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = cart_nft.cur_ownr_mmb_reg_id")
	giftChainingTx.Where("cart_nft_no = ? AND mmb_no = ?", pCartNftGftReq.CartNftNo, pCartNftGftReq.GftMmbNo)

	row := giftChainingTx.Row()
	if err := row.Err(); err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftGftReqJob_v2-->Row", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	err := row.Scan(&nftCrdRegId, &nftTknId, &mmbRegId, &giftMmbRegId)
	if err != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftGftReqJob_v2-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	// cart_nft_gft_trsc_info테이블에 선물거래정보 데이터 삽입
	giftTrscData := dbmlmafiacart.CartNftGftTrscInfo{
		CartNftGftTrscRegId: utility.MakeBizID("TG", 4),
		CartNftRegId:        nftCrdRegId,
		TnsfMmbRegId:        mmbRegId,
		UdtkMmbRegId:        giftMmbRegId,
		GftTrddy:            nowTime,
		GftTrscStCd:         "NF00600002",
		NftTknId:            nftTknId,
		CartNftGftTrscNo:    utility.MakeBizNumber("TG", 18),
	}

	if tx := dbGiftReqTx.Create(&giftTrscData); tx.Error != nil {
		dbGiftReqTx.Rollback() // 에러시 rollback
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftGftReqJob_v2-->Create", tx.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800010, tx.Error.Error())
		return false, bcnmafiacommon.E000800010Msg, bcnmafiacommon.E000800010Msg
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := dbGiftReqTx.Commit().Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartNftGftReqJob_v2-->Commit", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800008, err.Error())
		return false, bcnmafiacommon.E000800008, bcnmafiacommon.E000800008Msg
	}

	return true, "", ""
}

// RpsNftSettp : NFT-11-001 대표 NFT 설정
// @Summary : 다른 이용자에게 카르텔 NFT를 선물한다.
// @Description :
func RpsNftSettp(db *gorm.DB, pRequest *bmlmafianft.RpsNftSettpReq, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {

	var nftCrdImgUrl string // NFT카드이미지URL

	// 구분코드 여부에 따른 카르텔NFT, 유니온인지 확인
	if len(pRequest.NftCrdDvCd) > 0 {
		d1 := db.Select(`nci.img_logic_path`).
			Table(`nft_crd nc`).
			Joins(`INNER JOIN nft_crd_img nci ON nci.nft_crd_reg_id = nc.nft_crd_reg_id AND nc.cur_ownr_mmb_reg_id = ? AND nc.nft_crd_st_cd IN('NF00300004', 'NF00300005')`, pMmbInfo.MmbRegId).
			Where(`nc.nft_crd_no = ? AND nc.nft_crd_dv_cd = ?`, pRequest.NftCrdNo, pRequest.NftCrdDvCd)
		err := d1.Find(&nftCrdImgUrl).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "RpsNftSettp-->nftCrdImgUrl(Union)-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800019, err.Error())
			return false, bcnmafiacommon.E000800019, bcnmafiacommon.E000800018Msg
		}
	} else {
		d2 := db.Select(`cni.file_logic_path`).
			Table(`cart_nft cn`).
			Joins(`INNER JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id AND cn.cur_ownr_mmb_reg_id = ? AND cn.cart_nft_st_cd IN('NF00300004', 'NF00300005')`, pMmbInfo.MmbRegId).
			Where(`cn.cart_nft_no = ?`, pRequest.NftCrdNo)
		err := d2.Find(&nftCrdImgUrl).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "RpsNftSettp-->nftCrdImgUrl(CartNft)-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800020, err.Error())
			return false, bcnmafiacommon.E000800020, bcnmafiacommon.E000800018Msg
		}
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 카르텔 커버 이미지 업데이트
	rpsNftImg := dbmlmafiamem.MmbRpsNftImg{
		MmbRegId:  pMmbInfo.MmbRegId,
		NftDvCd:   pRequest.NftCrdDvCd,
		NftNo:     pRequest.NftCrdNo,
		NftImgUrl: nftCrdImgUrl,
		Regdt:     srvrTime,
		Regr:      pMmbInfo.MmbRegId,
		Moddt:     sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:    sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
	}
	err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "mmb_reg_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"nft_dv_cd", "nft_no", "nft_img_url", "moddt", "modifr"}),
	}).Create(&rpsNftImg).Error

	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "RpsNftSettp-->rpsNftImg-->Upsert", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800018, err.Error())
		return false, bcnmafiacommon.E000800018, bcnmafiacommon.E000800018Msg
	}

	return true, "", ""
}

// NftTrscCommInq : NFT 거래 수수료 조회
// @Summary :
// @Description :
func NftTrscCommInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafianft.NftTrscCommInqReq) (bool, string, string, bmlmafianft.NftTrscCommInqReply) {

	var reply bmlmafianft.NftTrscCommInqReply

	// 회원 지갑에 맵핑된 업무지갑 가져옴
	var wltAddr string
	wltSubQuery := db.Select("biz_wlt_reg_id").Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.ChainKlaytn, bcnmafiacommon.CoinTknKlay)
	dbBizWltInfo := db.Select("wlt_addr").Table("biz_wlt").Where("blkchn_dv_cd = ? AND biz_wlt_reg_id = (?)", bcnmafiacommon.ChainKlaytn, wltSubQuery).Take(&wltAddr)
	if err := dbBizWltInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscCommInq->Take(&wltAddr)", err.Error())
		return false, bcnmafiacommon.E000800021, bcnmafiacommon.E000800021Msg, reply
	}

	// to
	prefixedAddr := pRequest.RcvWltAddr
	if !strings.HasPrefix(prefixedAddr, "0x") {
		prefixedAddr = "0x" + prefixedAddr
	}

	// 입금대상자 회원정보 찾음
	var targetMmbRegId string
	if err := db.Select("mmb_reg_id").Table("mmb_wlt").Where("wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", prefixedAddr[2:], bcnmafiacommon.ChainKlaytn, bcnmafiacommon.CoinTknKlay).Scan(&targetMmbRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscCommInq->Scan(&targetMmbRegId)", err.Error())
		return false, bcnmafiacommon.E000800021, bcnmafiacommon.E000800021Msg, reply
	}

	// 지갑주소를 가진 회원이 있는 경우 내부거래로 취급하여 수수료 "0" 반환하고 함수 종료
	if strings.Compare(targetMmbRegId, "") != 0 {
		reply.TrmsComm = "0"
		return true, "", "", reply
	}

	var fixedFee string
	if err := db.Select("refn_value_1").Table("com_cd_info").Where("com_cd = ?", bcnmafiacommon.CoinTknKlay).Take(&fixedFee).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscCommInq->Take(&fixedFee)", err.Error())
		return false, bcnmafiacommon.E000800021, bcnmafiacommon.E000800021Msg, reply
	}
	reply.TrmsComm = fixedFee

	return true, "", "", reply
}

// CartNftTrscCommInq : 카르텔 NFT 거래 수수료 조회
// @Summary :
// @Description :
func CartNftTrscCommInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafianft.CartNftTrscCommInqReq) (bool, string, string, bmlmafianft.CartNftTrscCommInqReply) {

	var reply bmlmafianft.CartNftTrscCommInqReply

	// 출금하려는 카드 정보 가져옴
	var trscBlkchnDvCd string
	if err := db.Select("blkchn_dv_cd").Table("cart_nft").Where("cart_nft_no = ?", pRequest.CartNftNo).Take(&trscBlkchnDvCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscCommInq->Take(&nftCrdInfo)", err.Error())
		return false, bcnmafiacommon.E000800021, bcnmafiacommon.E000800021Msg, reply
	}

	var trscCoinTknCd string
	switch trscBlkchnDvCd {
	case bcnmafiacommon.ChainKlaytn:
		trscCoinTknCd = bcnmafiacommon.CoinTknKlay // Klay
	case bcnmafiacommon.ChainPolygon:
		trscCoinTknCd = bcnmafiacommon.CoinTknMatic // Matic
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "invalid card info", fmt.Sprintf("blkchnDvCd: %s", trscBlkchnDvCd))
		return false, bcnmafiacommon.E000800021, bcnmafiacommon.E000800021Msg, reply
	}

	// to
	prefixedAddr := pRequest.RcvWltAddr
	if !strings.HasPrefix(prefixedAddr, "0x") {
		prefixedAddr = "0x" + prefixedAddr
	}

	// 입금대상자 회원정보 찾음
	var targetMmbRegId string
	if err := db.Select("mmb_reg_id").Table("mmb_wlt").Where("wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", prefixedAddr[2:], trscBlkchnDvCd, trscCoinTknCd).Scan(&targetMmbRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartNftTrscCommInq->Scan(&targetMmbRegId)", err.Error())
		return false, bcnmafiacommon.E000800021, bcnmafiacommon.E000800021Msg, reply
	}

	// 지갑주소를 가진 회원이 있는 경우 내부거래로 취급하여 수수료 "0" 반환하고 함수 종료
	if strings.Compare(targetMmbRegId, "") != 0 {
		reply.TrmsComm = "0"
		return true, "", "", reply
	}

	var fixedFee string
	if err := db.Select("refn_value_1").Table("com_cd_info").Where("com_cd = ? AND use_yn = 'Y'", trscCoinTknCd).Take(&fixedFee).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftTrscCommInq->Take(&fixedFee)", err.Error())
		return false, bcnmafiacommon.E000800021, bcnmafiacommon.E000800021Msg, reply
	}
	reply.TrmsComm = fixedFee

	return true, "", "", reply
}

// SwpPosbNftListInq : 스왑 가능 NFT 목록 조회
// @Summary : cart_nft_swp 테이블에 등록되어 스왑 대상이 존재하는(스왑이 가능한) 카드를 조회함
// @Description :
func SwpPosbNftListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafianft.SwpPosbNftListInqReq) (bool, string, string, bmlmafianft.SwpPosbNftListInqReply) {

	var reply bmlmafianft.SwpPosbNftListInqReply

	dbHoldCartNft := db.Select(`
		cn.cart_nft_no AS CartNftNo,
		cn.cart_nft_nm AS CartNftNm,
		cni.file_logic_path AS CartNftImgUrl,
		IFNULL(cnk.nft_kind_nm, "") AS CartNftKindNm,
		IFNULL(cnkif.file_logic_path, "") AS CartNftKindImgUrl
	`)
	dbHoldCartNft = dbHoldCartNft.Table("cart_nft cn")
	dbHoldCartNft = dbHoldCartNft.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbHoldCartNft = dbHoldCartNft.Joins("JOIN cart_nft_swp cns ON cns.cart_reg_id = cn.cart_reg_id AND cns.smctrt_reg_id = cn.smctrt_reg_id")
	dbHoldCartNft = dbHoldCartNft.Joins("LEFT OUTER JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbHoldCartNft = dbHoldCartNft.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbHoldCartNft = dbHoldCartNft.Where("cn.cur_ownr_mmb_reg_id = ? AND cn.cart_nft_st_cd = ? AND cn.nft_swp_yn = 'Y'", pMmbInfo.MmbRegId, bcnmafiamem.NftCrdStHolding)
	if err := dbHoldCartNft.Find(&reply.HoldCartNftList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SwpPosbNftCrdListInq->Find(&reply.HoldCartNftList)", err.Error())
		return false, bcnmafiacommon.E000800022, bcnmafiacommon.E000800022Msg, reply
	}

	if len(reply.HoldCartNftList) == 0 {
		reply.HoldCartNftList = make([]bmlmafianft.HoldCartNft, 0)
	}

	dbHoldExtnNft := db.Select(`
		en.extn_nft_no AS ExtnNftNo,
		en.img_url AS ExtnNftImgUrl
	`)
	dbHoldExtnNft = dbHoldExtnNft.Table("extn_nft en")
	dbHoldExtnNft = dbHoldExtnNft.Where("en.mmb_reg_id = ? AND extn_nft_st_cd = 'NF01800001'", pMmbInfo.MmbRegId)
	if err := dbHoldExtnNft.Find(&reply.HoldExtnNftList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SwpPosbNftCrdListInq->Find(&reply.HoldExtnNftList)", err.Error())
		return false, bcnmafiacommon.E000800022, bcnmafiacommon.E000800022Msg, reply
	}

	if len(reply.HoldExtnNftList) == 0 {
		reply.HoldExtnNftList = make([]bmlmafianft.HoldExtnNft, 0)
	}

	return true, "", "", reply
}

// NftSwpInfoInq : NFT 스왑 정보 조회
// @Summary :
// @Description :
func NftSwpInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafianft.NftSwpInfoInqReq) (bool, string, string, bmlmafianft.NftSwpInfoInqReply) {

	var reply bmlmafianft.NftSwpInfoInqReply

	dbNftSwpInfo := db.Select(`
		cn.cart_nft_nm AS CartNftNm, 
		cni.file_logic_path AS CartNftImgUrl, 
		IFNULL(cnk.nft_kind_nm, '') AS CartNftKindNm,
		IFNULL(cnkif.file_logic_path, '') AS CartNftKindImgUrl,
		csi.smctrt_nm AS SwpNftRpsNm
	`)
	dbNftSwpInfo = dbNftSwpInfo.Table("cart_nft cn")
	dbNftSwpInfo = dbNftSwpInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftSwpInfo = dbNftSwpInfo.Joins("LEFT OUTER JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbNftSwpInfo = dbNftSwpInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbNftSwpInfo = dbNftSwpInfo.Joins("JOIN cart_nft_swp cns ON cns.smctrt_reg_id = cn.smctrt_reg_id AND cns.cart_reg_id = cn.cart_reg_id")               // 스왑 정보 JOIN
	dbNftSwpInfo = dbNftSwpInfo.Joins("JOIN cart_smctrt_info csi ON csi.smctrt_reg_id = cns.swp_smctrt_reg_id AND csi.cart_reg_id = cns.swp_cart_reg_id") // 스왑 카드 컨트랙트 정보 JOIN
	dbNftSwpInfo = dbNftSwpInfo.Where("cn.cart_nft_no = ? AND cn.cur_ownr_mmb_reg_id = ? AND cn.cart_nft_st_cd = ?", pRequest.CartNftNo, pMmbInfo.MmbRegId, bcnmafiamem.NftCrdStHolding)
	if err := dbNftSwpInfo.Take(&reply).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwpInfoInq->Take(&reply)", err.Error())
		return false, bcnmafiacommon.E000800023, bcnmafiacommon.E000800023Msg, reply
	}

	return true, "", "", reply
}

// NftSwp : NFT 스왑
// @Summary :
// @Description :
func NftSwp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafianft.NftSwpReq) (bool, string, string, bmlmafianft.NftSwpReply) {

	var reply bmlmafianft.NftSwpReply

	// 핀번호 확인
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pRequest.Pin_No)
	if strings.Compare(pMmbInfo.PinNo, hashPinNo) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NftSwp", "incorrect pin number")
		return false, bcnmafiacommon.E000800024, bcnmafiacommon.E000800024Msg, reply
	}

	// 기존 NFT를 바탕으로 신규 NFT의 카르텔 등록 ID와 스마트컨트랙트 조회
	var newCartNftSwpInfo dbmlmafiacart.CartNftSwp
	dbCartSmctrt := db.Select(`
		cns.cart_reg_id,
		cns.smctrt_reg_id,
		cns.swp_cart_reg_id,
		cns.swp_smctrt_reg_id`)
	dbCartSmctrt = dbCartSmctrt.Table("cart_nft_swp cns")
	dbCartSmctrt = dbCartSmctrt.Joins("JOIN cart_nft cn ON cn.cart_reg_id = cns.cart_reg_id AND cn.smctrt_reg_id = cns.smctrt_reg_id")
	dbCartSmctrt = dbCartSmctrt.Where("cn.cart_nft_no = ? AND cn.cur_ownr_mmb_reg_id = ? AND cn.cart_nft_st_cd = ?", pRequest.CartNftNo, pMmbInfo.MmbRegId, bcnmafiamem.NftCrdStHolding)
	if err := dbCartSmctrt.Find(&newCartNftSwpInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Take(&cartNftSwp)", errors.Wrap(err, "신규 NFT 컨트랙트 조회 실패"))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	// 스왑하려는 기존 NFT 조회
	var orgCartNft dbmlmafiacart.CartNft
	dbCartNft := db.Select("cart_nft_reg_id, blkchn_dv_cd, nft_tkn_id")
	dbCartNft = dbCartNft.Table("cart_nft")
	dbCartNft = dbCartNft.Where("cart_nft_no = ? AND cur_ownr_mmb_reg_id = ? AND cart_nft_st_cd = ?", pRequest.CartNftNo, pMmbInfo.MmbRegId, bcnmafiamem.NftCrdStHolding)
	if err := dbCartNft.Take(&orgCartNft).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "NftSwp->Take(&orgCartNft)", errors.Wrap(err, "기존 NFT 등록 ID 조회 실패"))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	// 미리 민팅된 신규 NFT 중 랜덤 1개 조회
	var newCartNft dbmlmafiacart.CartNft
	dbNewCartNft := db.Select("cart_nft_no, cart_nft_reg_id, blkchn_dv_cd, nft_tkn_id")
	dbNewCartNft = dbNewCartNft.Table("cart_nft")
	dbNewCartNft = dbNewCartNft.Where("cur_ownr_mmb_reg_id = '' AND cart_nft_st_cd = ? AND cart_reg_id = ? AND smctrt_reg_id = ?", bcnmafiamem.NftCrdStSold, newCartNftSwpInfo.SwpCartRegId, newCartNftSwpInfo.SwpSmctrtRegId)
	dbNewCartNft = dbNewCartNft.Order("RAND()")
	if err := dbNewCartNft.Take(&newCartNft).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Take(&newCartNft)", errors.Wrap(err, "신규 NFT 카드 랜덤 조회 실패"))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	// 신규 NFT 수령할 지갑 주소 조회
	var coinTknCd string
	switch newCartNft.BlkchnDvCd {
	case bcnmafiamem.BlkchnKlaytn:
		coinTknCd = bcnmafiacommon.CoinTknKlay
	case bcnmafiamem.BlkchnPolygon:
		coinTknCd = bcnmafiacommon.CoinTknMatic
	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp", "신규 NFT의 블록체인 미지원: ", newCartNft.BlkchnDvCd)
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	var wltAddr string
	dbWltAddr := db.Select("wlt_addr").Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ? AND wlt_st_cd = ?", pMmbInfo.MmbRegId, newCartNft.BlkchnDvCd, coinTknCd, bcnmafiacommon.WltStatusUse)
	if err := dbWltAddr.Find(&wltAddr).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Find(&wltAddr)", errors.Wrap(err, "신규 NFT 수령 지갑 조회 실패"))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	if dbWltAddr.RowsAffected != 1 {
		errCtx := errors.Errorf("blkchn_dv_cd: %s, mmb_reg_id: %s", newCartNft.BlkchnDvCd, pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Find(&wltAddr)", errors.Wrap(errCtx, "신규 NFT를 수령할 지갑이 존재하지 않음"))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 기존 NFT 폐기 업데이트(NftCrdStAbrogation)
	dbOrgNftUpd := tx.Exec(`
			UPDATE
			    cart_nft cn
			SET
				cur_ownr_mmb_reg_id = '',
			    cart_nft_st_cd = ?,
				moddt = NOW(),
				modifr = ?
			WHERE
			    cart_nft_no = ? AND
			    cart_reg_id = ? AND
			    smctrt_reg_id = ? AND
			    cur_ownr_mmb_reg_id = ? AND
			    cart_nft_st_cd = ?`,
		bcnmafiamem.NftCrdStAbrogation, pMmbInfo.MmbRegId, // SET 절
		pRequest.CartNftNo, newCartNftSwpInfo.CartRegId, newCartNftSwpInfo.SmctrtRegId, pMmbInfo.MmbRegId, bcnmafiamem.NftCrdStHolding, // WHERE 절
	)
	if err := dbOrgNftUpd.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Exec", errors.Wrap(err, "기존 NFT 폐기 업데이트 실패"))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	} else if dbOrgNftUpd.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Exec", fmt.Sprintf("기존 NFT 폐기 업데이트 실패: %s", pRequest.CartNftNo))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	// 신규 NFT 보유상태 업데이트(NftCrdStHolding)
	dbNewNftUpd := tx.Exec(`
		UPDATE cart_nft cn
		SET 
    		cur_ownr_mmb_reg_id = ?,
    		cart_nft_st_cd = ?,
    		moddt = NOW(),
    		modifr = ?
		WHERE
    		cart_nft_no = ? AND
    		cur_ownr_mmb_reg_id = ''
		`, pMmbInfo.MmbRegId, bcnmafiamem.NftCrdStHolding, pMmbInfo.MmbRegId, // SET 절
		newCartNft.CartNftNo,
	)
	if err := dbNewNftUpd.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Exec", errors.Wrap(err, "신규 NFT 보유상태 업데이트 실패"))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	} else if dbNewNftUpd.RowsAffected != 1 {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Exec", fmt.Sprintf("신규 NFT 보유상태 업데이트 실패: %s", newCartNft.CartNftNo))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	var cartNftTrscInfos []dbmlmafiacart.CartNftTrscInfo

	// 스왑으로 획득한 카드에 대한 거래정보 생성
	cartNftTrscInfos = append(cartNftTrscInfos, dbmlmafiacart.CartNftTrscInfo{
		CartNftTrscRegId: utility.MakeBizID("CT", 4),
		NftTrscNo:        utility.MakeBizNumber("T", 19),
		CartNftRegId:     newCartNft.CartNftRegId, // 신규 NFT 등록 ID
		InoutDvCd:        "CM00600001",
		TrscDvCd:         bcnmafiamem.TxDvSwp, // 스왑
		TnsfMmbRegId:     "",
		TnsfWltAddr:      "",
		UdtkMmbRegId:     pMmbInfo.MmbRegId,
		UdtkWltAddr:      wltAddr,
		Trddy:            srvrTime,
		TrscCpldt:        sql.NullTime{Time: srvrTime, Valid: true},
		NftTrscStCd:      "NF00700006",
		TrscBlkchnDvCd:   newCartNft.BlkchnDvCd,
		TrscCoinTknCd:    "",
		TrscCoinQnt:      decimal.Zero,
		TrscCommCoinQnt:  decimal.Zero,
		NftTknId:         newCartNft.NftTknId,
	})

	// 스왑 회수된 카드에 대한 거래정보 생성
	cartNftTrscInfos = append(cartNftTrscInfos, dbmlmafiacart.CartNftTrscInfo{
		CartNftTrscRegId: utility.MakeBizID("CT", 4),
		NftTrscNo:        utility.MakeBizNumber("T", 19),
		CartNftRegId:     orgCartNft.CartNftRegId, // 기존 NFT 등록 ID
		InoutDvCd:        "CM00600001",
		TrscDvCd:         bcnmafiamem.TxDvSwpWthd, // 스왑회수
		TnsfMmbRegId:     pMmbInfo.MmbRegId,
		TnsfWltAddr:      wltAddr,
		UdtkMmbRegId:     "",
		UdtkWltAddr:      "",
		Trddy:            srvrTime,
		TrscCpldt:        sql.NullTime{Time: srvrTime, Valid: true},
		NftTrscStCd:      "NF00700013", // 폐기완료
		TrscBlkchnDvCd:   orgCartNft.BlkchnDvCd,
		TrscCoinTknCd:    "",
		TrscCoinQnt:      decimal.Zero,
		TrscCommCoinQnt:  decimal.Zero,
		NftTknId:         orgCartNft.NftTknId,
	})

	dbCartNftTrscUpd := tx.Create(&cartNftTrscInfos)
	if err := dbCartNftTrscUpd.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Create(&cartNftTrscInfos)", errors.Wrap(err, "스왑에 따른 거래정보 생성 실패"))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	} else if dbCartNftTrscUpd.RowsAffected != 2 {
		tx.Rollback()
		errCtx := errors.Errorf("RowsAffected: %v", dbCartNftTrscUpd.RowsAffected)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->dbCartNftTrscUpd.RowsAffected", errors.Wrap(errCtx, "스왑에 따른 거래정보 2건이 정상 생성되지 않음"))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	dbSwpNftInfo := tx.Select(`
		cn.cart_nft_no AS SwpNftNo,
		cn.cart_nft_nm AS SwpNftNm,
		IFNULL(cni.file_logic_path, '') AS SwpNftImgUrl, 
		cnk.nft_kind_nm AS SwpNftKindNm,
		IFNULL(cnkif.file_logic_path, '') AS SwpNftKindImgUrl`)
	dbSwpNftInfo = dbSwpNftInfo.Table("cart_nft cn")
	dbSwpNftInfo = dbSwpNftInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbSwpNftInfo = dbSwpNftInfo.Joins("LEFT OUTER JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbSwpNftInfo = dbSwpNftInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbSwpNftInfo = dbSwpNftInfo.Where("cn.cart_nft_no = ?", newCartNft.CartNftNo)
	if err := dbSwpNftInfo.Find(&reply).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Find(&reply)", errors.Wrap(err, "최종 스왑 성공 정보 조회 실패"))
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftSwp->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E000800025, bcnmafiacommon.E000800025Msg, reply
	}

	// 스왑에 성공 로깅
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "NftSwp", fmt.Sprintf("swap succeess [%s] -> [%s]", pRequest.CartNftNo, newCartNft.CartNftNo))

	return true, "", "", reply
}

// NftPmtPtclListInq : NFT 결제 내역 목록 조회
// @Summary :
// @Description :
func NftPmtPtclListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafianft.NftPmtPtclListInqReq) (bool, string, string, bmlmafianft.NftPmtPtclListInqReply) {

	var reply bmlmafianft.NftPmtPtclListInqReply

	dbNftPmtPtcl := db.Select(`
		cnpi.cart_nft_pmt_no AS NftPmtNo,
		cci.com_cd AS SaleTypCd,
		cci.com_cd_nm AS SaleTypNm,
		cnsi.sale_nm AS NftSaleNm,
		cnpi.tot_pmt_nft_qnt AS TotPmtNftQnt,
		cci3.com_cd AS PmtMetdCd,
		IF(cnpi.pmt_metd_cd IN ('PM01000001', 'PM01000002'), cci2.com_cd_nm, cci3.com_cd_nm) AS PmtMetdNm,
		IF(cnpi.pmt_metd_cd IN ('PM01000001', 'PM01000002'), 0, cnpi.lst_pmt_amt) AS PmtAmt,
		CASE
			WHEN cci3.com_cd = 'PM01000001' THEN mwti.trms_coin
			WHEN cci3.com_cd = 'PM01000002' THEN pu.use_pint
			ELSE 0
		END AS PmtQnt,
		cci4.com_cd AS PmtStCd,
		cci4.com_cd_nm AS PmtStNm,
		DATE_FORMAT(cnpi.pmt_cpldt, '%Y.%m.%d %T') AS Pmtdt,
		DATE_FORMAT(cnpi.pmt_cancldt, '%Y.%m.%d %T') AS PmtCancldt`)
	dbNftPmtPtcl = dbNftPmtPtcl.Table("cart_nft_pmt_info cnpi")
	dbNftPmtPtcl = dbNftPmtPtcl.Joins("JOIN cart_nft_sale_info cnsi ON cnpi.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbNftPmtPtcl = dbNftPmtPtcl.Joins("JOIN com_cd_info cci ON cci.com_cd = cnsi.sale_typ_cd AND cci.use_yn = 'Y'")    // 판매유형코드
	dbNftPmtPtcl = dbNftPmtPtcl.Joins("JOIN com_cd_info cci2 ON cci2.com_cd = cnpi.pmt_mny_cd AND cci2.use_yn = 'Y'")  // 결제화폐코드
	dbNftPmtPtcl = dbNftPmtPtcl.Joins("JOIN com_cd_info cci3 ON cci3.com_cd = cnpi.pmt_metd_cd AND cci3.use_yn = 'Y'") // 결제수단코드
	dbNftPmtPtcl = dbNftPmtPtcl.Joins("JOIN com_cd_info cci4 ON cci4.com_cd = cnpi.pmt_st_cd AND cci4.use_yn = 'Y'")   // 결제상태코드
	dbNftPmtPtcl = dbNftPmtPtcl.Joins("LEFT OUTER JOIN pint_use pu ON cnpi.pint_use_reg_id = pu.pint_use_reg_id")
	dbNftPmtPtcl = dbNftPmtPtcl.Joins("LEFT OUTER JOIN mmb_wlt_trsc_info mwti ON mwti.trsc_reg_id = cnpi.wlt_pmt_trsc_reg_id")
	dbNftPmtPtcl = dbNftPmtPtcl.Where("cnpi.pmt_mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbNftPmtPtcl = dbNftPmtPtcl.Where("YEAR(cnpi.pmt_cpldt) = IF(LENGTH(?) = 0, YEAR(CURRENT_DATE()), ?)", pRequest.SrchYr, pRequest.SrchYr) // 요청정보의 검색연도 없을 시 현재연도의 내역 조회

	if strings.Compare(pRequest.PmtStCd, "") != 0 {
		dbNftPmtPtcl = dbNftPmtPtcl.Where("cnpi.pmt_st_cd = ?", pRequest.PmtStCd)
	}

	dbNftPmtPtcl = dbNftPmtPtcl.Order("cnpi.pmt_cpldt DESC")
	if err := dbNftPmtPtcl.Find(&reply.NftPmtPtclList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftPmtPtclListInq->Find(&reply.NftPmtPtclList)", err.Error())
		return false, bcnmafiacommon.E000800026, bcnmafiacommon.E000800026Msg, reply
	}

	if reply.NftPmtPtclList == nil {
		reply.NftPmtPtclList = make([]bmlmafianft.NftPmtPtcl, 0)
	}

	return true, "", "", reply
}

// NftPmtDtlsPtclInq
// @Summary :
// @Description :
func NftPmtDtlsPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafianft.NftPmtDtlsPtclInqReq) (bool, string, string, bmlmafianft.NftPmtDtlsPtclInqReply) {

	var reply bmlmafianft.NftPmtDtlsPtclInqReply

	dbNftPmtComInfo1 := db.Select(`
		cnsi.sale_typ_cd AS SaleTypCd, 
		cci.com_cd_nm AS SaleTypNm, 
		cnsi.sale_nm AS NftSaleNm,
		cnpi.pmt_metd_cd AS PmtMetdCd,
		cnpi.tot_pmt_nft_qnt AS TotPmtNftQnt`)
	dbNftPmtComInfo1 = dbNftPmtComInfo1.Table("cart_nft_pmt_info cnpi")
	dbNftPmtComInfo1 = dbNftPmtComInfo1.Joins("JOIN cart_nft_sale_info cnsi ON cnpi.cart_nft_sale_reg_id = cnsi.cart_nft_sale_reg_id")
	dbNftPmtComInfo1 = dbNftPmtComInfo1.Joins("JOIN com_cd_info cci ON cci.com_cd = cnsi.sale_typ_cd AND cci.use_yn = 'Y'")
	dbNftPmtComInfo1 = dbNftPmtComInfo1.Where("cnpi.cart_nft_pmt_no = ?", pRequest.NftPmtNo)
	if err := dbNftPmtComInfo1.Find(&reply.ComInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftPmtDtlsPtclInq->Find(&reply.ComInfo)", err.Error())
		return false, bcnmafiacommon.E000800027, bcnmafiacommon.E000800027Msg, reply
	}

	dbNftPmtComInfo2 := db.Select(`
		cn.cart_nft_no AS CartNftNo,
		cn.cart_nft_nm AS CartNftNm`)
	dbNftPmtComInfo2 = dbNftPmtComInfo2.Table("cart_nft cn")
	dbNftPmtComInfo2 = dbNftPmtComInfo2.Joins("JOIN cart_nft_trsc_info cnti ON cnti.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbNftPmtComInfo2 = dbNftPmtComInfo2.Joins("JOIN cart_nft_pmt_nft cnpn ON cnpn.cart_nft_trsc_reg_id = cnti.cart_nft_trsc_reg_id")
	dbNftPmtComInfo2 = dbNftPmtComInfo2.Where("cnpn.cart_nft_pmt_reg_id = (SELECT cart_nft_pmt_reg_id FROM cart_nft_pmt_info WHERE cart_nft_pmt_no = ?)", pRequest.NftPmtNo)
	if err := dbNftPmtComInfo2.Find(&reply.ComInfo.PmtNftList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftPmtDtlsPtclInq->Find(&reply.ComInfo.PmtNftList)", err.Error())
		return false, bcnmafiacommon.E000800027, bcnmafiacommon.E000800027Msg, reply
	}

	if reply.ComInfo.PmtNftList == nil {
		reply.ComInfo.PmtNftList = make([]bmlmafianft.PmtNft, 0)
	}

	switch reply.ComInfo.PmtMetdCd {
	// 가상화폐
	case "PM01000001":
		dbNftPmtWithCoin := db.Select(`
			cnpi.cart_nft_pmt_no AS TrscNo,
			cnpi.pmt_metd_cd AS PmtMetdCd,
			cci.com_cd_nm AS PmtMetdNm,
			cnpi.tot_pmt_amt AS PmtQnt,
			cnpi.tot_pmt_dc_amt AS DcQnt,
			cnpi.lst_pmt_amt AS LstPmtQnt,
			cnpi.pmt_st_cd AS PmtStCd,
			DATE_FORMAT(cnpi.pmt_cpldt, '%Y.%m.%d %T') AS PmtDtm,
			DATE_FORMAT(cnpi.pmt_cancldt, '%Y.%m.%d %T') AS PmtCanDtm`)
		dbNftPmtWithCoin = dbNftPmtWithCoin.Table("cart_nft_pmt_info cnpi")
		dbNftPmtWithCoin = dbNftPmtWithCoin.Joins("JOIN com_cd_info cci ON cci.com_cd = cnpi.pmt_mny_cd AND cci.use_yn = 'Y'")
		dbNftPmtWithCoin = dbNftPmtWithCoin.Where("cnpi.cart_nft_pmt_no = ?", pRequest.NftPmtNo)
		if err := dbNftPmtWithCoin.Find(&reply.CoinPmtInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftPmtDtlsPtclInq->Find(&reply.CoinPmtInfo)", err.Error())
			return false, bcnmafiacommon.E000800027, bcnmafiacommon.E000800027Msg, reply
		}

	// 포인트
	case "PM01000002":
		dbNftPmtWithPint := db.Select(`
			cnpi.cart_nft_pmt_no AS TrscNo,
			cnpi.pmt_metd_cd AS PmtMetdCd,
			cci.com_cd_nm AS PmtMetdNm,
			cnpi.tot_pmt_amt AS PmtQnt,
			cnpi.tot_pmt_dc_amt AS DcQnt,
			cnpi.lst_pmt_amt AS LstPmtQnt,
			cnpi.pmt_st_cd AS PmtStCd,
			DATE_FORMAT(cnpi.pmt_cpldt, '%Y.%m.%d %T') AS PmtDtm,
			DATE_FORMAT(cnpi.pmt_cancldt, '%Y.%m.%d %T') AS PmtCanDtm`)
		dbNftPmtWithPint = dbNftPmtWithPint.Table("cart_nft_pmt_info cnpi")
		dbNftPmtWithPint = dbNftPmtWithPint.Joins("JOIN com_cd_info cci ON cci.com_cd = cnpi.pmt_mny_cd AND cci.use_yn = 'Y'")
		dbNftPmtWithPint = dbNftPmtWithPint.Where("cnpi.cart_nft_pmt_no = ?", pRequest.NftPmtNo)
		if err := dbNftPmtWithPint.Find(&reply.PintPmtInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftPmtDtlsPtclInq->Find(&reply.PintPmtInfo)", err.Error())
			return false, bcnmafiacommon.E000800027, bcnmafiacommon.E000800027Msg, reply
		}

	// 신용카드
	case "PM01000003":
		dbNftPmtWithLegt := db.Select(`
			cnpi.cart_nft_pmt_no AS TrscNo,
			cnpi.pmt_metd_cd AS PmtMetdCd,
			cci.com_cd_nm PmtMetdNm,
			CONCAT(mlpmi.pmt_metd_nm, '(', LEFT(mlpmi.pmt_metd_reg_no, 4), ')') AS CrdNm,
			cnpi.legt_pmt_apv_no AS ApvNo,
			cnpi.itlm_mms_cnt AS ItlmMmsCnt,
			cnpi.tot_pmt_amt AS PmtAmt,
			cnpi.tot_pmt_dc_amt AS DcAmt,
			cnpi.lst_pmt_amt AS LstPmtAmt,
			cnpi.pmt_st_cd AS PmtStCd,
			DATE_FORMAT(cnpi.pmt_cpldt, '%Y.%m.%d %T') AS PmtDtm,
			DATE_FORMAT(cnpi.pmt_cancldt, '%Y.%m.%d %T') AS PmtCanDtm`)
		dbNftPmtWithLegt = dbNftPmtWithLegt.Table("cart_nft_pmt_info cnpi")
		dbNftPmtWithLegt = dbNftPmtWithLegt.Joins("JOIN mmb_legt_pmt_metd_info mlpmi ON cnpi.pmt_metd_reg_id = mlpmi.pmt_metd_reg_id")
		dbNftPmtWithLegt = dbNftPmtWithLegt.Joins("JOIN com_cd_info cci ON cci.com_cd = cnpi.pmt_metd_cd AND cci.use_yn = 'Y'")
		dbNftPmtWithLegt = dbNftPmtWithLegt.Where("cnpi.cart_nft_pmt_no = ?", pRequest.NftPmtNo)
		if err := dbNftPmtWithLegt.Find(&reply.LegtPmtInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftPmtDtlsPtclInq->Find(&reply.LegtPmtInfo)", err.Error())
			return false, bcnmafiacommon.E000800027, bcnmafiacommon.E000800027Msg, reply
		}

	// case "PM01000004":
	// TODO 런치패드 IAP 개발 이후 추가 개발 예정

	default:
		errCtx := errors.Errorf("NftPmtNo: %s, PmtMetdCd: %s", pRequest.NftPmtNo, reply.ComInfo.PmtMetdCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftPmtDtlsPtclInq", errors.Wrap(errCtx, "올바르지 않은 결제수단코드"))
		return false, bcnmafiacommon.E000800027, bcnmafiacommon.E000800027Msg, reply
	}
	return true, "", "", reply
}

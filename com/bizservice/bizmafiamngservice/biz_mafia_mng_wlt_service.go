package bizmafiamngservice

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlcommon "bcapi/com/bizmodels/common"
	dbmlcommon "bcapi/database/dbmodels/common"
	"bcapi/lib/awssdk"
	"bcapi/lib/polygonsdk/polygonsdkservice"
	"bcapi/lib/utility/page"
	"bytes"
	"context"
	"crypto/sha512"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"math/rand"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"time"

	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	ethTypes "github.com/ethereum/go-ethereum/core/types"

	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	ethmodel "bcapi/lib/ethereumsdk/bizmodels/common"
	"bcapi/lib/ethereumsdk/ethsdkservice"
	"bcapi/lib/ethereumsdk/ethsdkutility"
	"bcapi/lib/ethereumsdk/smartcontract/metamafia"
	"bcapi/lib/ethereumsdk/smartcontract/reapchain"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"

	ethcommon "github.com/ethereum/go-ethereum/common"

	"strings"

	bmlmafiamngwlt "bcapi/com/bizmodels/mafiamng/mngwlt"

	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

// MmbWltListInqReqInfo : 회원 지갑 목록 조회
// @Summary : 회원 지갑 목록을 가져온다.
// @Description :
func MmbWltListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMmbWltListInq *bmlmafiamngwlt.MmbWltListInq) (bool, string, string, bmlmafiamngwlt.MmbWltListInqReply) {
	var (
		ret bmlmafiamngwlt.MmbWltListInqReply
	)

	// 회원이 보유중인 지갑을 모두 가져옴
	dbNftCrdInfo := db.Select(`
		cc1.com_cd_nm as blkchn_dv_nm,
		mw.coin_tkn_cd,
		mw.blkchn_dv_cd,
		mw.wlt_nm,
		mw.hold_coin_qnt as hold_coin_tkn_qnt,
		cc2.com_cd_nm as wlt_st_nm,
		mw.wlt_addr,
		DATE_FORMAT(mw.regdt, '%Y.%m.%d %T') as wlt_regdt,
		mw.extn_wdrw_tcnt,
		IFNULL(mi.mmb_no, "") as mmb_no,
		IFNULL(mi.nick, "미존재") as nick,
		cc4.com_cd_nm as mmb_st_nm
	`)
	dbNftCrdInfo = dbNftCrdInfo.Table("mmb_wlt mw")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc1 ON cc1.com_cd = mw.blkchn_dv_cd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL001' AND use_yn = 'Y') cc2 ON cc2.com_cd = mw.wlt_st_cd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc4 ON cc4.com_cd = mi.mmb_st_cd")

	// 회원번호 확인
	if strings.Compare(pMmbWltListInq.MmbNo, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mi.mmb_no LIKE ?", "%"+pMmbWltListInq.MmbNo+"%")
	}

	// 이메일 확인
	if strings.Compare(pMmbWltListInq.Eml, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mi.eml LIKE ?", "%"+pMmbWltListInq.Eml+"%")
	}

	// 휴대폰번호 확인
	if strings.Compare(pMmbWltListInq.CphoneNo, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mi.cphone_no LIKE ?", "%"+pMmbWltListInq.CphoneNo+"%")
	}

	// 회원 확인
	if strings.Compare(pMmbWltListInq.MmbNm, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mi.nick LIKE ?", "%"+pMmbWltListInq.MmbNm+"%")
	}

	// 지갑 상태 코드 확인
	if strings.Compare(pMmbWltListInq.WltStCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.wlt_st_cd = ?", pMmbWltListInq.WltStCd)
	}

	// 블록체인 구분 코드 확인
	if strings.Compare(pMmbWltListInq.BlkchnDvCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.blkchn_dv_cd = ?", pMmbWltListInq.BlkchnDvCd)
	}

	// 지갑 주소 확인
	if strings.Compare(pMmbWltListInq.WltAddr, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.wlt_addr LIKE ?", "%"+pMmbWltListInq.WltAddr+"%")
	}

	// 보유 코인 검색 시작 수량 확인
	if strings.Compare(pMmbWltListInq.HoldCoinSrchStrQnt, "") != 0 && strings.Compare(pMmbWltListInq.HoldCoinSrchEndQnt, "") != 0 {
		// 시작 & 종료 수량이 둘 다 있는 경우
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.hold_coin_qnt BETWEEN ? AND ?", pMmbWltListInq.HoldCoinSrchStrQnt, pMmbWltListInq.HoldCoinSrchEndQnt)
	} else if strings.Compare(pMmbWltListInq.HoldCoinSrchStrQnt, "") != 0 && strings.Compare(pMmbWltListInq.HoldCoinSrchEndQnt, "") == 0 {
		// 시작 수량만 있는 경우
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.hold_coin_qnt >= ?", pMmbWltListInq.HoldCoinSrchStrQnt)
	} else if strings.Compare(pMmbWltListInq.HoldCoinSrchStrQnt, "") == 0 && strings.Compare(pMmbWltListInq.HoldCoinSrchEndQnt, "") != 0 {
		// 종료 수량만 있는 경우
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.hold_coin_qnt <= ?", pMmbWltListInq.HoldCoinSrchEndQnt)
	}

	dbNftCrdInfo = dbNftCrdInfo.Where("mw.regdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMmbWltListInq.WltRegdtSrchStrdt, pMmbWltListInq.WltRegdtSrchEnddt)
	dbNftCrdInfo = dbNftCrdInfo.Order("mw.regdt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbNftCrdInfo, pMmbWltListInq.PageNo, pMmbWltListInq.Pagerecnum, &ret.MmbWltList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.MmbWltList == nil {
		ret.MmbWltList = make([]bmlmafiamngwlt.MmbWlt, 0)
	}

	return true, "", "", ret
}

// MmbWltListInqReqInfo : 회원 지갑 목록 조회
// @Summary : 회원 지갑 목록을 가져온다.
// @Description :
func MmbWltListInqReqInfo_v2(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMmbWltListInq *bmlmafiamngwlt.MmbWltListInq_v2) (bool, string, string, bmlmafiamngwlt.MmbWltListInqReply_v2) {
	var (
		ret bmlmafiamngwlt.MmbWltListInqReply_v2
	)

	// 회원이 보유중인 지갑을 모두 가져옴
	dbNftCrdInfo := db.Select(`
		cc1.com_cd_nm as blkchn_dv_nm,
		mw.coin_tkn_cd,
		mw.blkchn_dv_cd,
		mw.wlt_nm,
		mw.hold_coin_qnt as hold_coin_tkn_qnt,
		cc2.com_cd_nm as wlt_st_nm,
		mw.wlt_addr,
		DATE_FORMAT(mw.regdt, '%Y.%m.%d %T') as wlt_regdt,
		IFNULL(mi.mmb_no, "") as mmb_no,
		IFNULL(mi.nick, "미존재") as nick,
		cc4.com_cd_nm as mmb_st_nm
	`)
	dbNftCrdInfo = dbNftCrdInfo.Table("mmb_wlt mw")
	dbNftCrdInfo = dbNftCrdInfo.Joins("LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc1 ON cc1.com_cd = mw.blkchn_dv_cd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL001' AND use_yn = 'Y') cc2 ON cc2.com_cd = mw.wlt_st_cd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc4 ON cc4.com_cd = mi.mmb_st_cd")

	// 회원번호 확인
	if strings.Compare(pMmbWltListInq.MmbNo, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mi.mmb_no LIKE ?", "%"+pMmbWltListInq.MmbNo+"%")
	}

	// 이메일 확인
	if strings.Compare(pMmbWltListInq.Eml, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mi.eml LIKE ?", "%"+pMmbWltListInq.Eml+"%")
	}

	// 휴대폰번호 확인
	if strings.Compare(pMmbWltListInq.CphoneNo, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mi.cphone_no LIKE ?", "%"+pMmbWltListInq.CphoneNo+"%")
	}

	// 회원 확인
	if strings.Compare(pMmbWltListInq.MmbNm, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mi.nick LIKE ?", "%"+pMmbWltListInq.MmbNm+"%")
	}

	// 지갑 상태 코드 확인
	if strings.Compare(pMmbWltListInq.WltStCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.wlt_st_cd = ?", pMmbWltListInq.WltStCd)
	}

	// 블록체인 구분 코드 확인
	if strings.Compare(pMmbWltListInq.BlkchnDvCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.blkchn_dv_cd = ?", pMmbWltListInq.BlkchnDvCd)
	}

	// 지갑 주소 확인
	if strings.Compare(pMmbWltListInq.WltAddr, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.wlt_addr LIKE ?", "%"+pMmbWltListInq.WltAddr+"%")
	}

	// 보유 코인 검색 시작 수량 확인
	if strings.Compare(pMmbWltListInq.HoldCoinSrchStrQnt, "") != 0 && strings.Compare(pMmbWltListInq.HoldCoinSrchEndQnt, "") != 0 {
		// 시작 & 종료 수량이 둘 다 있는 경우
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.hold_coin_qnt BETWEEN ? AND ?", pMmbWltListInq.HoldCoinSrchStrQnt, pMmbWltListInq.HoldCoinSrchEndQnt)
	} else if strings.Compare(pMmbWltListInq.HoldCoinSrchStrQnt, "") != 0 && strings.Compare(pMmbWltListInq.HoldCoinSrchEndQnt, "") == 0 {
		// 시작 수량만 있는 경우
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.hold_coin_qnt >= ?", pMmbWltListInq.HoldCoinSrchStrQnt)
	} else if strings.Compare(pMmbWltListInq.HoldCoinSrchStrQnt, "") == 0 && strings.Compare(pMmbWltListInq.HoldCoinSrchEndQnt, "") != 0 {
		// 종료 수량만 있는 경우
		dbNftCrdInfo = dbNftCrdInfo.Where("mw.hold_coin_qnt <= ?", pMmbWltListInq.HoldCoinSrchEndQnt)
	}

	dbNftCrdInfo = dbNftCrdInfo.Where("mw.regdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMmbWltListInq.WltRegdtSrchStrdt, pMmbWltListInq.WltRegdtSrchEnddt)
	dbNftCrdInfo = dbNftCrdInfo.Order("mw.regdt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbNftCrdInfo, pMmbWltListInq.PageNo, pMmbWltListInq.Pagerecnum, &ret.MmbWltList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltListInqReply_v2{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.MmbWltList == nil {
		ret.MmbWltList = make([]bmlmafiamngwlt.MmbWlt_v2, 0)
	}

	return true, "", "", ret
}

// MmbWltDtlsInfoInqReqInfo : 회원 지갑 상세 정보 조회
// @Summary : 회원 지갑 상세 정보를 가져온다.
// @Description :
func MmbWltDtlsInfoInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMmbWltDtlsInfoInq *bmlmafiamngwlt.MmbWltDtlsInfoInq) (bool, string, string, bmlmafiamngwlt.MmbWltDtlsInfoInqReply) {
	var ret bmlmafiamngwlt.MmbWltDtlsInfoInqReply

	// 회원 지갑 조회
	dbMmbWltInfo := db.Select(`
		mi.nick,
		cc1.com_cd_nm as mmb_st_nm,
		DATE_FORMAT(mi.ntrydt, '%Y.%m.%d %T') as ntrydt,
		cc2.com_cd_nm as blkchn_dv_nm,
		mw.blkchn_dv_cd,
		mw.coin_tkn_cd,
		cc3.com_cd_nm as coin_tkn_nm,
		mw.wlt_nm,
		mw.wlt_st_cd,
		mw.wlt_addr,
		mw.hold_coin_qnt as hold_coin_tkn_qnt,
		mw.extn_wdrw_tcnt,
		mw.extn_wdrw_proc_st_cd,
		mw.extn_wdrw_proc_st_chgday as extn_wdrw_proc_st_chgdt,
		mw.biz_wlt_reg_id
	`)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN (SELECT * FROM mmb_info WHERE mmb_no = ?) as mi ON mi.mmb_reg_id = mw.mmb_reg_id", pMmbWltDtlsInfoInq.MmbNo)
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc2 ON cc2.com_cd = mw.blkchn_dv_cd")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc3 ON cc3.com_cd = mw.coin_tkn_cd")
	dbMmbWltInfo = dbMmbWltInfo.Where("mw.wlt_addr = ? AND mw.coin_tkn_cd = ? AND mw.blkchn_dv_cd = ?", pMmbWltDtlsInfoInq.WltAddr, pMmbWltDtlsInfoInq.CoinTknCd, pMmbWltDtlsInfoInq.BlkchnDvCd)
	row := dbMmbWltInfo.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo-->dbMmbWltInfo.Row", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
	}
	ret.MmbNo = pMmbWltDtlsInfoInq.MmbNo

	var (
		bizWltRegId string
		extrnChgdt  sql.NullTime
	)
	err := row.Scan(&ret.Nick, &ret.MmbStNm, &ret.Ntrydt, &ret.BlkchnDvNm, &ret.BlkchnDvCd, &ret.CoinTknCd, &ret.CoinTknDvNm, &ret.WltNm, &ret.WltStCd, &ret.WltAddr, &ret.HoldCoinTknQnt, &ret.ExtnWdrwTcnt, &ret.ExtnWdrwStCd, &extrnChgdt, &bizWltRegId)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo-->dbMmbWltInfo.Row.Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
	}

	// 외부 출금 처리 상태 변경일이 null인 경우 때문에 nullTime으로 분기처리함
	if extrnChgdt.Valid {
		ret.ExtnWdrwStChgdt = extrnChgdt.Time.Format("2006-01-02 15:04:05")
	}

	// 업무 지갑 조회
	var bizWlt dbmlmafiacommon.BizWlt
	dbBizWltInfo := db.Select("wlt_addr, hold_coin_qnt").Table("biz_wlt").Where("biz_wlt_reg_id = ?", bizWltRegId).Take(&bizWlt)
	if err := dbBizWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo-->dbBizWltInfo.Take", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
	}
	ret.BizWltAddr = bizWlt.WltAddr

	// 코인토큰코드에 따른 분기처리
	switch pMmbWltDtlsInfoInq.CoinTknCd {
	case bcnmafiacommon.CoinTknEth:
		// ETH
		ret.HoldCoinTknQnt = strings.Join([]string{ret.HoldCoinTknQnt, "ETH"}, " ")
		ret.BizWltHoldCoinTknQnt = strings.Join([]string{bizWlt.HoldCoinQnt.String(), "ETH"}, " ")

	case bcnmafiacommon.CoinTknKlay:
		// KLAY
		ret.HoldCoinTknQnt = strings.Join([]string{ret.HoldCoinTknQnt, "KLAY"}, " ")
		ret.BizWltHoldCoinTknQnt = strings.Join([]string{bizWlt.HoldCoinQnt.String(), "KLAY"}, " ")

	case bcnmafiacommon.CoinTknKlayMafi:
		// MAF
		dbBizTknWltInfo := db.Select("hold_tkn_qnt as biz_wlt_hold_coin_tkn_qnt")
		dbBizTknWltInfo = dbBizTknWltInfo.Table("biz_wlt_tkn")
		dbBizTknWltInfo = dbBizTknWltInfo.Where("use_yn = 'Y' AND biz_wlt_reg_id = ?", bizWltRegId)
		dbBizTknWltInfo = dbBizTknWltInfo.Take(&ret.BizWltHoldCoinTknQnt)
		if err := dbBizTknWltInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo-->dbBizTknWltInfo.Take", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
			return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
		}
		ret.HoldCoinTknQnt = strings.Join([]string{ret.HoldCoinTknQnt, "MAF"}, " ")
		ret.BizWltHoldCoinTknQnt = strings.Join([]string{ret.BizWltHoldCoinTknQnt, "MAF"}, " ")

	case bcnmafiacommon.CoinTknEthReap:
		// REAP
		dbBizTknWltInfo := db.Select("hold_tkn_qnt as biz_wlt_hold_coin_tkn_qnt")
		dbBizTknWltInfo = dbBizTknWltInfo.Table("biz_wlt_tkn")
		dbBizTknWltInfo = dbBizTknWltInfo.Where("use_yn = 'Y' AND biz_wlt_reg_id = ?", bizWltRegId)
		dbBizTknWltInfo = dbBizTknWltInfo.Take(&ret.BizWltHoldCoinTknQnt)
		if err := dbBizTknWltInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo-->dbBizTknWltInfo.Take", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
			return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
		}
		ret.HoldCoinTknQnt = strings.Join([]string{ret.HoldCoinTknQnt, "REAP"}, " ")
		ret.BizWltHoldCoinTknQnt = strings.Join([]string{ret.BizWltHoldCoinTknQnt, "REAP"}, " ")
	}

	return true, "", "", ret
}

// MmbWltDtlsInfoInqReqInfo_v2 : 회원 지갑 상세 정보 조회 v110
// @Summary : 회원 지갑 상세 정보를 가져온다.
// @Description :
func MmbWltDtlsInfoInqReqInfo_v2(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMmbWltDtlsInfoInq *bmlmafiamngwlt.MmbWltDtlsInfoInq_v2) (bool, string, string, bmlmafiamngwlt.MmbWltDtlsInfoInqReply_v2) {
	var ret bmlmafiamngwlt.MmbWltDtlsInfoInqReply_v2

	// 회원 지갑 조회
	dbMmbWltInfo := db.Select(`
		mi.nick,
		cc1.com_cd_nm as mmb_st_nm,
		DATE_FORMAT(mi.ntrydt, '%Y.%m.%d %T') as ntrydt,
		cc2.com_cd_nm as blkchn_dv_nm,
		mw.blkchn_dv_cd,
		mw.coin_tkn_cd,
		cc3.com_cd_nm as coin_tkn_nm,
		mw.wlt_nm,
		mw.wlt_st_cd,
		mw.wlt_addr,
		mw.hold_coin_qnt as hold_coin_tkn_qnt,
		mw.biz_wlt_reg_id
	`)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN (SELECT * FROM mmb_info WHERE mmb_no = ?) as mi ON mi.mmb_reg_id = mw.mmb_reg_id", pMmbWltDtlsInfoInq.MmbNo)
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc2 ON cc2.com_cd = mw.blkchn_dv_cd")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc3 ON cc3.com_cd = mw.coin_tkn_cd")
	dbMmbWltInfo = dbMmbWltInfo.Where("mw.wlt_addr = ? AND mw.coin_tkn_cd = ? AND mw.blkchn_dv_cd = ?", pMmbWltDtlsInfoInq.WltAddr, pMmbWltDtlsInfoInq.CoinTknCd, pMmbWltDtlsInfoInq.BlkchnDvCd)
	row := dbMmbWltInfo.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo_v2-->dbMmbWltInfo.Row", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply_v2{}
	}
	ret.MmbNo = pMmbWltDtlsInfoInq.MmbNo

	var bizWltRegId string
	err := row.Scan(&ret.Nick, &ret.MmbStNm, &ret.Ntrydt, &ret.BlkchnDvNm, &ret.BlkchnDvCd, &ret.CoinTknCd, &ret.CoinTknDvNm, &ret.WltNm, &ret.WltStCd, &ret.WltAddr, &ret.HoldCoinTknQnt, &bizWltRegId)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo_v2-->dbMmbWltInfo.Row.Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply_v2{}
	}

	// 업무 지갑 조회
	var bizWlt dbmlmafiacommon.BizWlt
	dbBizWltInfo := db.Select("wlt_addr, hold_coin_qnt").Table("biz_wlt").Where("biz_wlt_reg_id = ?", bizWltRegId).Take(&bizWlt)
	if err := dbBizWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo_v2-->dbBizWltInfo.Take", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply_v2{}
	}
	ret.BizWltAddr = bizWlt.WltAddr

	// 코인토큰코드에 따른 분기처리
	switch pMmbWltDtlsInfoInq.CoinTknCd {
	case bcnmafiacommon.CoinTknEth:
		// ETH
		ret.HoldCoinTknQnt = strings.Join([]string{ret.HoldCoinTknQnt, "ETH"}, " ")
		ret.BizWltHoldCoinTknQnt = strings.Join([]string{bizWlt.HoldCoinQnt.String(), "ETH"}, " ")

	case bcnmafiacommon.CoinTknKlay:
		// KLAY
		ret.HoldCoinTknQnt = strings.Join([]string{ret.HoldCoinTknQnt, "KLAY"}, " ")
		ret.BizWltHoldCoinTknQnt = strings.Join([]string{bizWlt.HoldCoinQnt.String(), "KLAY"}, " ")

	case bcnmafiacommon.CoinTknKlayMafi:
		// MAF
		dbBizTknWltInfo := db.Select("hold_tkn_qnt as biz_wlt_hold_coin_tkn_qnt")
		dbBizTknWltInfo = dbBizTknWltInfo.Table("biz_wlt_tkn")
		dbBizTknWltInfo = dbBizTknWltInfo.Where("use_yn = 'Y' AND biz_wlt_reg_id = ?", bizWltRegId)
		dbBizTknWltInfo = dbBizTknWltInfo.Take(&ret.BizWltHoldCoinTknQnt)
		if err := dbBizTknWltInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo_v2-->dbBizTknWltInfo.Take", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
			return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply_v2{}
		}
		ret.HoldCoinTknQnt = strings.Join([]string{ret.HoldCoinTknQnt, "MAF"}, " ")
		ret.BizWltHoldCoinTknQnt = strings.Join([]string{ret.BizWltHoldCoinTknQnt, "MAF"}, " ")

	case bcnmafiacommon.CoinTknEthReap:
		// REAP
		dbBizTknWltInfo := db.Select("hold_tkn_qnt as biz_wlt_hold_coin_tkn_qnt")
		dbBizTknWltInfo = dbBizTknWltInfo.Table("biz_wlt_tkn")
		dbBizTknWltInfo = dbBizTknWltInfo.Where("use_yn = 'Y' AND biz_wlt_reg_id = ?", bizWltRegId)
		dbBizTknWltInfo = dbBizTknWltInfo.Take(&ret.BizWltHoldCoinTknQnt)
		if err := dbBizTknWltInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo_v2-->dbBizTknWltInfo.Take", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
			return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply_v2{}
		}
		ret.HoldCoinTknQnt = strings.Join([]string{ret.HoldCoinTknQnt, "REAP"}, " ")
		ret.BizWltHoldCoinTknQnt = strings.Join([]string{ret.BizWltHoldCoinTknQnt, "REAP"}, " ")

	case bcnmafiacommon.CoinTknMatic:
		// MATIC
		ret.HoldCoinTknQnt = strings.Join([]string{ret.HoldCoinTknQnt, "MATIC"}, " ")
		ret.BizWltHoldCoinTknQnt = strings.Join([]string{bizWlt.HoldCoinQnt.String(), "MATIC"}, " ")
	}

	return true, "", "", ret
}

// MmbWltInfoSaveReqJob : 회원 지갑 정보 저장 작업
// @Summary : 회원 지갑 정보를 저장한다.
// @Description :
func MmbWltInfoSaveReqJob(db *gorm.DB, pMmbWltInfoSave *bmlmafiamngwlt.MmbWltInfoSave, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string) {

	// 회원정보 조회
	var mmbRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pMmbWltInfoSave.MmbNo).Take(&mmbRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltInfoSaveReqJob-->dbMmbInfo.Take", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 출금처리상태변경일을 제대로 기록하기 위해서 기존 출금처리상태코드 값을 가져온다
	var extnWdrwProcStCd string
	dbMmbWltInfo := db.Select("extn_wdrw_proc_st_cd").Table("mmb_wlt").Where("mmb_reg_id = ? AND wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", mmbRegId, pMmbWltInfoSave.WltAddr, pMmbWltInfoSave.BlkchnDvCd, pMmbWltInfoSave.CoinTknCd).Take(&extnWdrwProcStCd)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltInfoSaveReqJob-->dbMmbWltInfo.Take", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg
	}

	// 저장할 지갑 정보
	mmbWlt := dbmlmafiawlt.MmbWlt{
		WltStCd: pMmbWltInfoSave.WltStCd,
		Moddt:   sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:  sql.NullString{String: pAdmnInfo.AdmnNm, Valid: true},
	}

	// 기존 출금처리상태코드와 저장할 출금처리상태코드를 비교 후 다를 때 저장할 값 입력
	if strings.Compare(extnWdrwProcStCd, pMmbWltInfoSave.ExtnWdrwStCd) != 0 {
		mmbWlt.ExtnWdrwProcStCd = pMmbWltInfoSave.ExtnWdrwStCd
		mmbWlt.ExtnWdrwProcStChgday = sql.NullTime{Time: srvrTime, Valid: true}
	}

	// 회원 지갑 정보 저장
	dbMmbWltUpdates := db.Table("mmb_wlt")
	dbMmbWltUpdates = dbMmbWltUpdates.Where("mmb_reg_id = ? AND wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", mmbRegId, pMmbWltInfoSave.WltAddr, pMmbWltInfoSave.BlkchnDvCd, pMmbWltInfoSave.CoinTknCd)
	dbMmbWltUpdates = dbMmbWltUpdates.Updates(mmbWlt)
	if err := dbMmbWltUpdates.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltInfoSaveReqJob-->dbMmbWltUpdates.Updates", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500002)
		return false, bcnmafiamngcommon.ME000500002, bcnmafiamngcommon.ME000500002Msg
	}

	return true, "", ""
}

// MmbWltTrscListInqReqInfo : 회원 지갑 거래 목록 조회 요청 정보
// @Summary : 회원 지갑 거래 목록을 조회한다.
// @Description :
func MmbWltTrscListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMmbWltTrscListInq *bmlmafiamngwlt.MmbWltTrscListInq) (bool, string, string, bmlmafiamngwlt.MmbWltTrscListInqReply) {
	var ret bmlmafiamngwlt.MmbWltTrscListInqReply

	// FROM절 서브쿼리
	dbWltTrscInfoSubQuery := db.Select(`
		DATE_FORMAT(mwti.trmsdt, '%Y.%m.%d %T') as trmsdt,
		cc1.com_cd_nm as coin_tkn_dv_nm,
		cc2.com_cd_nm as trms_dv_nm,
		cc3.com_cd_nm as trsc_st_nm,
		mi2.nick as wdrw_nm,
		mi3.nick as rcv_nm,
		CONCAT(mwti.trms_coin, ' ', cc1.com_cd_nm) as trsc_coin_qnt,
		CONCAT(mwti.plfrm_trms_comm, ' ', cc1.com_cd_nm) as trsc_comm_coin_qnt,
		mwti.trsn_id,
		CASE 
			WHEN length(mwti.trsn_id) > 0 
			THEN CONCAT(cc1.refn_value_2, mwti.trsn_id) 
			ELSE '' 
		END as trsn_lnk_url
	`)
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Table("mmb_wlt_trsc_info mwti")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("LEFT OUTER JOIN (SELECT wlt_addr FROM mmb_wlt WHERE blkchn_dv_cd = ? AND coin_tkn_cd = ?) mw1 ON mw1.wlt_addr = mwti.wdrw_wlt_addr", pMmbWltTrscListInq.BlkchnDvCd, pMmbWltTrscListInq.CoinTknCd)
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("LEFT OUTER JOIN (SELECT wlt_addr FROM mmb_wlt WHERE blkchn_dv_cd = ? AND coin_tkn_cd = ?) mw2 ON mw2.wlt_addr = mwti.rcv_wlt_addr", pMmbWltTrscListInq.BlkchnDvCd, pMmbWltTrscListInq.CoinTknCd)
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("JOIN (SELECT com_cd, com_cd_nm, refn_value_2 FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc1 ON cc1.com_cd = mwti.coin_tkn_cd")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL002' AND use_yn = 'Y') cc2 ON cc2.com_cd = mwti.trms_dv_cd")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL003' AND use_yn = 'Y') cc3 ON cc3.com_cd = mwti.trms_st_cd")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("LEFT OUTER JOIN mmb_info mi2 ON mwti.wdrw_mmb_reg_id = mi2.mmb_reg_id")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("LEFT OUTER JOIN mmb_info mi3 ON mwti.rcv_mmb_reg_id = mi3.mmb_reg_id")

	// 지갑 거래 검색 검색어
	if strings.Compare(pMmbWltTrscListInq.Srchw, "") != 0 {
		// 지갑 거래 검색 구분 코드
		switch pMmbWltTrscListInq.WltTrscSrchDvCd {
		case "WL00400001":
			// 출금자명으로 검색
			dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mi2.nick LIKE ?", "%"+pMmbWltTrscListInq.Srchw+"%")
		case "WL00400002":
			// 입금자명으로 검색
			dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mi3.nick LIKE ?", "%"+pMmbWltTrscListInq.Srchw+"%")
		default:
			// 구분 코드가 없거나 유효하지 않은 코드일 때는 입금, 출금 모두로 검색
			dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mi2.nick LIKE ? OR mi3.nick LIKE ?", "%"+pMmbWltTrscListInq.Srchw+"%", "%"+pMmbWltTrscListInq.Srchw+"%")
		}
	}

	// 내외부 구분 코드 확인
	if strings.Compare(pMmbWltTrscListInq.TrmsDvSrchInoutDvCd, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("inout_dv_cd = ?", pMmbWltTrscListInq.TrmsDvSrchInoutDvCd)
	}

	// 전송 구분 코드
	if strings.Compare(pMmbWltTrscListInq.TrmsDvSrchTrmsDvCd, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("trms_dv_cd = ?", pMmbWltTrscListInq.TrmsDvSrchTrmsDvCd)
	}

	// 전송 상태 코드
	if strings.Compare(pMmbWltTrscListInq.TrmsStCd, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("trms_st_cd = ?", pMmbWltTrscListInq.TrmsStCd)
	}

	// 전송 시작일과 종료일
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("IFNULL(trmsdt, DATE(?)) BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMmbWltTrscListInq.TrmsStrdt, pMmbWltTrscListInq.TrmsStrdt, pMmbWltTrscListInq.TrmsEnddt)
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("trms_reqdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMmbWltTrscListInq.TrmsStrdt, pMmbWltTrscListInq.TrmsEnddt)
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("IFNULL(trms_cancldt, DATE(?)) BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMmbWltTrscListInq.TrmsStrdt, pMmbWltTrscListInq.TrmsStrdt, pMmbWltTrscListInq.TrmsEnddt)
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mw1.wlt_addr = ? OR mw2.wlt_addr = ?", pMmbWltTrscListInq.WltAddr, pMmbWltTrscListInq.WltAddr)
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbWltTrscListInq.BlkchnDvCd, pMmbWltTrscListInq.CoinTknCd)
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Order("trmsdt, trms_reqdt DESC")

	// 메인 쿼리
	dbWltTrscInfo := db.Select(`
		trmsdt,
		coin_tkn_dv_nm,
		trms_dv_nm,
		trsc_st_nm,
		wdrw_nm,
		rcv_nm,
		trsc_coin_qnt,
		trsc_comm_coin_qnt,
		trsn_id,
		trsn_lnk_url
	`)
	dbWltTrscInfo = dbWltTrscInfo.Table("(?) as s", dbWltTrscInfoSubQuery)
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbWltTrscInfo, pMmbWltTrscListInq.PageNo, pMmbWltTrscListInq.Pagerecnum, &ret.MmbWltTrscList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltTrscListInqReqInfo-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500003)
		return false, bcnmafiamngcommon.ME000500003, bcnmafiamngcommon.ME000500003Msg, bmlmafiamngwlt.MmbWltTrscListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.MmbWltTrscList == nil {
		ret.MmbWltTrscList = make([]bmlmafiamngwlt.MmbWltTrsc, 0)
	}

	return true, "", "", ret
}

// MmbWltExtnWdrwWltListInqReqInfo : 회원 지갑 외부 출금 지갑 목록 조회
// @Summary :
// @Description :
func MmbWltExtnWdrwWltListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, reqInfo *bmlmafiamngwlt.MmbWltExtnWdrwWltListInq) (bool, string, string, bmlmafiamngwlt.MmbWltExtnWdrwWltListInqReply) {
	var ret bmlmafiamngwlt.MmbWltExtnWdrwWltListInqReply

	dbExtnWdrwWltInfo := db.Select(`
		ewwa.wdrw_wlt_addr as extn_wdrw_wlt_addr,
		cc1.com_cd_nm as extn_wdrw_st_nm,
		ewwa.extn_wdrw_tcnt,
		DATE_FORMAT(ewwa.regdt, '%Y.%m.%d') as regdt,
		ewwa.regr,
		DATE_FORMAT(ewwa.moddt, '%Y.%m.%d') as moddt,
		ewwa.modifr
	`)
	dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Table("extn_wdrw_wlt_addr ewwa")
	dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Joins("JOIN mmb_wlt mw ON mw.mmb_reg_id = ewwa.mmb_reg_id")
	dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL005' AND use_yn = 'Y') cc1 ON cc1.com_cd = ewwa.extn_wdrw_proc_st_cd")
	dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Where("ewwa.wlt_reg_seq = mw.wlt_reg_seq AND mi.mmb_no = ? AND mw.blkchn_dv_cd = ? AND mw.coin_tkn_cd = ?", reqInfo.MmbNo, reqInfo.BlkchnDvCd, reqInfo.CoinTknCd)

	// 외부출금지갑주소로 검색
	if strings.Compare(reqInfo.ExtnWdrwWltAddr, "") != 0 {
		dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Where("ewwa.wdrw_wlt_addr LIKE ?", "%"+reqInfo.ExtnWdrwWltAddr+"%")
	}

	// 외부출금처리상태코드로 검색
	if strings.Compare(reqInfo.ExtnWdrwProcStCd, "") != 0 {
		dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Where("ewwa.extn_wdrw_proc_st_cd = ?", reqInfo.ExtnWdrwProcStCd)
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbExtnWdrwWltInfo, reqInfo.PageNo, reqInfo.Pagerecnum, &ret.ExtnWdrwWltList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltExtnWdrwWltListInqReqInfo-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltExtnWdrwWltListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.ExtnWdrwWltList == nil {
		ret.ExtnWdrwWltList = make([]bmlmafiamngwlt.ExtnWdrwWlt, 0)
	}

	return true, "", "", ret
}

// MmbWltDptwdlListInqReqInfo : 회원 지갑 입출금 목록 조회 요청 정보
// @Summary : 회원 지갑 입출금 목록을 조회한다.
// @Description :
func MmbWltDptwdlListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMmbWltDptwdlListInq *bmlmafiamngwlt.MmbWltDptwdlListInq) (bool, string, string, bmlmafiamngwlt.MmbWltDptwdlListInqReply) {
	var ret bmlmafiamngwlt.MmbWltDptwdlListInqReply

	// FROM절 서브쿼리
	dbWltTrscInfoSubQuery := db.Select(`
		DATE_FORMAT(mwti.trms_reqdt, '%Y.%m.%d %T') as trms_reqdt,
		DATE_FORMAT(mwti.trmsdt, '%Y.%m.%d %T') as trmsdt,
		mw1.extn_wdrw_tcnt,
		cc2.com_cd_nm as extn_wdrw_st_nm,
		cc3.com_cd_nm as blkchn_dv_nm,
		cc4.com_cd_nm as trms_dv_nm,
		cc5.com_cd_nm as trsc_st_nm,
		mi1.nick as wdrw_nm,
		mi2.nick as rcv_nm,
		CONCAT(mwti.trms_coin, ' ', cc1.com_cd_nm) as trsc_coin_qnt,
		CONCAT(mwti.plfrm_trms_comm, ' ', cc1.com_cd_nm) as trsc_comm_coin_qnt,
		mwti.trsn_id,
		mi1.mmb_no,
		mwti.wlt_trsc_no,
		mw1.wlt_addr
	`)
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Table("mmb_wlt_trsc_info mwti")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("LEFT OUTER JOIN mmb_wlt mw1 ON mw1.wlt_addr = mwti.wdrw_wlt_addr")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("LEFT OUTER JOIN mmb_wlt mw2 ON mw2.wlt_addr = mwti.rcv_wlt_addr")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("LEFT OUTER JOIN extn_wdrw_wlt_addr ewwa ON ewwa.wdrw_wlt_addr = mwti.rcv_wlt_addr AND ewwa.mmb_reg_id = mw1.mmb_reg_id AND ewwa.wlt_reg_seq = mw1.wlt_reg_seq")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL005' AND use_yn = 'Y') cc2 ON cc2.com_cd = ewwa.extn_wdrw_proc_st_cd")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("JOIN (SELECT com_cd, com_cd_nm, refn_value_2 FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc1 ON cc1.com_cd = mwti.coin_tkn_cd")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc3 ON cc3.com_cd = mwti.blkchn_dv_cd")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL002' AND use_yn = 'Y') cc4 ON cc4.com_cd = mwti.trms_dv_cd")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL003' AND use_yn = 'Y') cc5 ON cc5.com_cd = mwti.trms_st_cd")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("LEFT OUTER JOIN mmb_info mi1 ON mwti.wdrw_mmb_reg_id = mi1.mmb_reg_id")
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Joins("LEFT OUTER JOIN mmb_info mi2 ON mwti.rcv_mmb_reg_id = mi2.mmb_reg_id")

	// 지갑 주소 확인
	if strings.Compare(pMmbWltDptwdlListInq.WltAddr, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mw1.wlt_addr = ?", pMmbWltDptwdlListInq.WltAddr)
	}

	// 닉네임 확인
	if strings.Compare(pMmbWltDptwdlListInq.MmbNm, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mi1.nick LIKE ?", "%"+pMmbWltDptwdlListInq.MmbNm+"%")
	}

	// 회원번호 확인
	if strings.Compare(pMmbWltDptwdlListInq.MmbNo, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mi1.mmb_no LIKE ?", "%"+pMmbWltDptwdlListInq.MmbNo+"%")
	}

	// 이메일 확인
	if strings.Compare(pMmbWltDptwdlListInq.Eml, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mi1.eml LIKE ?", "%"+pMmbWltDptwdlListInq.Eml+"%")
	}

	// 휴대폰번호 확인
	if strings.Compare(pMmbWltDptwdlListInq.CphoneNo, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mi1.cphone_no LIKE ?", "%"+pMmbWltDptwdlListInq.CphoneNo+"%")
	}

	// 거래(전송) 상태 코드 확인
	if strings.Compare(pMmbWltDptwdlListInq.TrscStCd, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mwti.trms_st_cd = ?", pMmbWltDptwdlListInq.TrscStCd)
	}

	// 블록체인 구분 코드 확인
	if strings.Compare(pMmbWltDptwdlListInq.BlkchnDvCd, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mwti.blkchn_dv_cd = ?", pMmbWltDptwdlListInq.BlkchnDvCd)
	}

	// 입출금 일자 검색 구분 코드 확인
	switch pMmbWltDptwdlListInq.DptwdlDtSrchDvCd {
	case "WL00600001":
		// 전송 요청일
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mwti.trms_reqdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMmbWltDptwdlListInq.DptwdlDtSrchStrdt, pMmbWltDptwdlListInq.DptwdlDtSrchEnddt)
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Order("mwti.trms_reqdt DESC")
	case "WL00600002":
		// 전송일
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mwti.trmsdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMmbWltDptwdlListInq.DptwdlDtSrchStrdt, pMmbWltDptwdlListInq.DptwdlDtSrchEnddt)
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Order("mwti.trmsdt DESC")
	default:
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Order("mwti.trms_reqdt DESC")
	}

	// 외부 출금 횟수 확인
	if strings.Compare(pMmbWltDptwdlListInq.ExtnWdrwTcnt, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mw1.extn_wdrw_tcnt = ?", pMmbWltDptwdlListInq.ExtnWdrwTcnt)
	}

	// 외부 출금 상태 코드 확인
	if strings.Compare(pMmbWltDptwdlListInq.ExtnWdrwStCd, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mw1.extn_wdrw_proc_st_cd = ?", pMmbWltDptwdlListInq.ExtnWdrwStCd)
	}

	// 전송 구분 코드 확인
	if strings.Compare(pMmbWltDptwdlListInq.TrmsDvCd, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mwti.trms_dv_cd = ?", pMmbWltDptwdlListInq.TrmsDvCd)
	}

	// 거래 코인 검색 시작 수량
	if strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchStrQnt, "") != 0 && strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchEndQnt, "") != 0 {
		// 시작 & 종료 수량이 둘 다 있는 경우
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("trms_coin BETWEEN ? AND ?", pMmbWltDptwdlListInq.TrscCoinSrchStrQnt, pMmbWltDptwdlListInq.TrscCoinSrchEndQnt)
	} else if strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchStrQnt, "") != 0 && strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchEndQnt, "") == 0 {
		// 시작 수량만 있는 경우
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("trms_coin >= ?", pMmbWltDptwdlListInq.TrscCoinSrchStrQnt)
	} else if strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchStrQnt, "") == 0 && strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchEndQnt, "") != 0 {
		// 종료 수량만 있는 경우
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("trms_coin <= ?", pMmbWltDptwdlListInq.TrscCoinSrchEndQnt)
	}

	// 트랜잭션 ID 확인
	if strings.Compare(pMmbWltDptwdlListInq.TrsnId, "") != 0 {
		dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mwti.trsn_id = ?", pMmbWltDptwdlListInq.TrsnId)
	}
	dbWltTrscInfoSubQuery = dbWltTrscInfoSubQuery.Where("mw1.coin_tkn_cd = mwti.coin_tkn_cd")

	dbWltTrscInfo := db.Select(`
		trms_reqdt,
		trmsdt,
		extn_wdrw_tcnt,
		extn_wdrw_st_nm,
		blkchn_dv_nm,
		trms_dv_nm,
		trsc_st_nm,
		wdrw_nm,
		rcv_nm,
		trsc_coin_qnt,
		trsc_comm_coin_qnt,
		trsn_id,
		mmb_no,
		wlt_trsc_no,
		wlt_addr
	`)
	dbWltTrscInfo = dbWltTrscInfo.Table("(?) as s", dbWltTrscInfoSubQuery)
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbWltTrscInfo, pMmbWltDptwdlListInq.PageNo, pMmbWltDptwdlListInq.Pagerecnum, &ret.MmbWltDptwdlList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlListInqReqInfo-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500004)
		return false, bcnmafiamngcommon.ME000500004, bcnmafiamngcommon.ME000500004Msg, bmlmafiamngwlt.MmbWltDptwdlListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.MmbWltDptwdlList == nil {
		ret.MmbWltDptwdlList = make([]bmlmafiamngwlt.MmbWltDptwd, 0)
	}

	return true, "", "", ret
}

// MmbWltDptwdlDtlsInfoInqReqInfo : 회원 지갑 입출금 상세 정보 조회 요청 정보
// @Summary : 회원 지갑 입출금 상세 정보 목록을 조회한다.
// @Description :
func MmbWltDptwdlDtlsInfoInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMmbWltDptwdlDtlsInfoInq *bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInq) (bool, string, string, bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInqReply) {
	var ret bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInqReply

	dbWltTrscInfo := db.Select(`
		mw1.extn_wdrw_tcnt,
		cc2.com_cd_nm as extn_wdrw_st_nm,
		cc3.com_cd_nm as blkchn_dv_nm,
		cc4.com_cd_nm as trms_dv_nm,
		cc5.com_cd_nm as trsc_st_nm,
		CONCAT(mwti.trms_coin, ' ', cc1.com_cd_nm) as trsc_coin_qnt,
		CONCAT(mwti.plfrm_trms_comm, ' ', cc1.com_cd_nm) as trsc_comm_coin_qnt,
		CONCAT(mw1.hold_coin_qnt, ' ', cc1.com_cd_nm) as hold_coin_tkn_qnt,
		mwti.wdrw_wlt_addr,
		mw1.wlt_nm as wdrw_wlt_nm,
		CONCAT(mi1.nick, '(', mi1.mmb_no, ')') as wdrw_mmb_nm,
		mwti.rcv_wlt_addr,
		mw2.wlt_nm as rcv_wlt_nm,
		CONCAT(mi2.nick, '(', mi2.mmb_no, ')') as rcv_mmb_nm,
		trsn_id
	`)
	dbWltTrscInfo = dbWltTrscInfo.Table("mmb_wlt_trsc_info mwti")
	dbWltTrscInfo = dbWltTrscInfo.Joins("LEFT OUTER JOIN (SELECT * FROM mmb_wlt WHERE wlt_addr = ?) mw1 ON mw1.wlt_addr = mwti.wdrw_wlt_addr", pMmbWltDptwdlDtlsInfoInq.WltAddr)
	dbWltTrscInfo = dbWltTrscInfo.Joins("LEFT OUTER JOIN mmb_wlt mw2 ON mw2.wlt_addr = mwti.rcv_wlt_addr")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN (SELECT com_cd, com_cd_nm, refn_value_2 FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc1 ON cc1.com_cd = mwti.coin_tkn_cd")
	dbWltTrscInfo = dbWltTrscInfo.Joins("LEFT OUTER JOIN extn_wdrw_wlt_addr ewwa ON ewwa.wdrw_wlt_addr = mwti.rcv_wlt_addr AND ewwa.mmb_reg_id = mw1.mmb_reg_id AND ewwa.wlt_reg_seq = mw1.wlt_reg_seq")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL005' AND use_yn = 'Y') cc2 ON cc2.com_cd = ewwa.extn_wdrw_proc_st_cd")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc3 ON cc3.com_cd = mw1.blkchn_dv_cd")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL002' AND use_yn = 'Y') cc4 ON cc4.com_cd = mwti.trms_dv_cd")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL003' AND use_yn = 'Y') cc5 ON cc5.com_cd = mwti.trms_st_cd")
	dbWltTrscInfo = dbWltTrscInfo.Joins("LEFT OUTER JOIN (SELECT nick, mmb_no, mmb_reg_id FROM mmb_info WHERE mmb_no = ?) as mi1 ON mwti.wdrw_mmb_reg_id = mi1.mmb_reg_id", pMmbWltDptwdlDtlsInfoInq.MmbNo)
	dbWltTrscInfo = dbWltTrscInfo.Joins("LEFT OUTER JOIN mmb_info mi2 ON mwti.rcv_mmb_reg_id = mi2.mmb_reg_id")
	dbWltTrscInfo = dbWltTrscInfo.Where("mw1.coin_tkn_cd = mwti.coin_tkn_cd AND mwti.wlt_trsc_no = ?", pMmbWltDptwdlDtlsInfoInq.WltTrscNo)
	dbWltTrscInfo = dbWltTrscInfo.Find(&ret)
	if err := dbWltTrscInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlListInqReqInfo-->dbWltTrscInfo.Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500005)
		return false, bcnmafiamngcommon.ME000500005, bcnmafiamngcommon.ME000500005Msg, bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// MmbWltDptwdlWdrwProcReqJob : 회원 지갑 입출금 출금 처리 요청 작업
// @Summary : 회원 지갑 입출금 출금 처리를한다.
// @Description :
func MmbWltDptwdlWdrwProcReqJob(db *gorm.DB, pMmbWltDptwdlWdrwProc *bmlmafiamngwlt.MmbWltDptwdlWdrwProc, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pKlaytnClient web3.Client, pEthereumClient *ethclient.Client, pPolygonClient web3.Client) (bool, string, string) {

	// 회원 지갑 거래 정보에서 해당 거래건 조회
	var trscInfo dbmlmafiawlt.MmbWltTrscInfo
	dbWltTrscInfo := db.Table("mmb_wlt_trsc_info")
	dbWltTrscInfo = dbWltTrscInfo.Where("wlt_trsc_no = ? AND wdrw_wlt_addr = ? AND trms_st_cd = 'WL00300004'", pMmbWltDptwdlWdrwProc.WltTrscNo, pMmbWltDptwdlWdrwProc.WltAddr)
	dbWltTrscInfo = dbWltTrscInfo.Take(&trscInfo)
	if err := dbWltTrscInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbMmbInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500007, err.Error())
		return false, bcnmafiamngcommon.ME000500007, bcnmafiamngcommon.ME000500007Msg
	} else if dbWltTrscInfo.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbMmbInfo.Take result", dbWltTrscInfo.RowsAffected)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500007, err.Error())
		return false, bcnmafiamngcommon.ME000500007, bcnmafiamngcommon.ME000500007Msg
	}

	// 출금자 정보 조회
	var mmbWlt dbmlmafiawlt.MmbWlt
	dbMmbWltInfo := db.Select(`
		mw.mmb_reg_id,
		mw.wlt_addr,
		mw.blkchn_dv_cd,
		mw.wlt_nm,
		mw.wlt_st_cd,
		mw.prvkey_file_path,
		mw.wlt_psw,
		mw.hold_coin_qnt,
		mw.biz_wlt_reg_id,
		mw.wlt_reg_seq
	`)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("mi.mmb_no = ? AND mi.mmb_st_cd = 'MB00500005' AND mw.coin_tkn_cd = ?", pMmbWltDptwdlWdrwProc.MmbNo, trscInfo.CoinTknCd)
	dbMmbWltInfo = dbMmbWltInfo.Take(&mmbWlt)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbMmbInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500006, err.Error())
		return false, bcnmafiamngcommon.ME000500006, bcnmafiamngcommon.ME000500006Msg
	}

	// 외부 출금 지갑 주소 테이블 조회
	var extnWltInfo dbmlmafiawlt.ExtnWdrwWltAddr
	dbExtnWltInfo := db.Table("extn_wdrw_wlt_addr")
	dbExtnWltInfo = dbExtnWltInfo.Where("mmb_reg_id = ? AND wdrw_wlt_addr = ? AND wlt_reg_seq = ?", trscInfo.WdrwMmbRegId, trscInfo.RcvWltAddr, mmbWlt.WltRegSeq)
	dbExtnWltInfo = dbExtnWltInfo.Limit(1).Find(&extnWltInfo)
	if err := dbExtnWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbExtnWltInfo.Find", "wdrw_wlt_addr: ", trscInfo.RcvWltAddr)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
		return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
	}

	// 출금정지 대상인지 확인
	if strings.Compare(extnWltInfo.ExtnWdrwProcStCd, "WL00500003") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbMmbWltInfo.Take", "extn_wdrw_proc_st_cd", extnWltInfo.ExtnWdrwProcStCd)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500008)
		return false, bcnmafiamngcommon.ME000500008, bcnmafiamngcommon.ME000500008Msg
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 출금자 회원 지갑 이력 생성
	mmbWltHist := dbmlmafiawlt.MmbWltHist{
		LogCredt:       srvrTime,
		MmbRegId:       mmbWlt.MmbRegId,
		WltRegSeq:      mmbWlt.WltRegSeq,
		BlkchnDvCd:     mmbWlt.BlkchnDvCd,
		CoinTknCd:      trscInfo.CoinTknCd,
		WltNm:          mmbWlt.WltNm,
		WltStCd:        mmbWlt.WltStCd,
		PrvkeyFilePath: mmbWlt.PrvkeyFilePath,
		WltAddr:        mmbWlt.WltAddr,
		WltPsw:         mmbWlt.WltPsw,
		HoldCoinQnt:    mmbWlt.HoldCoinQnt,
		BizWltRegId:    mmbWlt.BizWltRegId,
		WltHistDvCd:    "WL00800001",
		Regdt:          srvrTime,
		Regr:           "",
	}

	if err := db.Create(&mmbWltHist).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->db.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
		return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
	}

	// 업무지갑 가져옴
	var bizWlt dbmlmafiacommon.BizWlt
	dbBizWltInfo := db.Select("bw.biz_wlt_reg_id, bw.wlt_addr, bw.wlt_psw, bw.hold_coin_qnt, bwt.hold_tkn_qnt, bw.blkchn_dv_cd")
	dbBizWltInfo = dbBizWltInfo.Table("biz_wlt bw")
	dbBizWltInfo = dbBizWltInfo.Joins("JOIN mmb_wlt mw ON mw.biz_wlt_reg_id = bw.biz_wlt_reg_id")
	dbBizWltInfo = dbBizWltInfo.Joins("JOIN biz_wlt_tkn bwt ON bw.biz_wlt_reg_id = bwt.biz_wlt_reg_id")
	dbBizWltInfo = dbBizWltInfo.Where("mw.blkchn_dv_cd = ? AND mmb_reg_id = ?", trscInfo.BlkchnDvCd, trscInfo.WdrwMmbRegId)
	dbBizWltInfo = dbBizWltInfo.Take(&bizWlt)
	if err := dbBizWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbBizWltInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
		return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
	}

	// 업무지갑을 찾을 수 없는 경우도 오류로 간주
	if dbBizWltInfo.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009)
		return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
	}

	bizWltAddr := "0x" + bizWlt.WltAddr
	keyPath := filepath.Join(trscInfo.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")

	// password 복호화
	password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->GetPassword", "bizWlt.WltPsw: ", bizWlt.WltPsw, "key: ", bcnmafiacommon.MWk)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, errMsg)
		return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
	}

	var tx interface{}
	var errCd, funcName string
	// 코인인지 토큰인지에 따라서 작업 분기
	switch trscInfo.CoinTknCd {
	case bcnmafiacommon.CoinTknEth:
		// Coin
		funcName = "coinTransfer"
		sendCoinInfo := ethmodel.SendCoinInfo{
			Account:  bizWltAddr,
			To:       trscInfo.RcvWltAddr,
			RegID:    trscInfo.WdrwMmbRegId,
			Path:     keyPath,
			Value:    trscInfo.TrmsCoin.String(),
			Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
			Password: password,
		}

		// 코인전송
		var transEthOk bool
		transEthOk, errCd, errMsg, tx, _ = transferEth(pAdmnInfo, trscInfo.TrmsCoin, trscInfo.TrmsCoinComm, bizWlt.HoldCoinQnt, sendCoinInfo, pEthereumClient)
		if !transEthOk {
			return false, errCd, errMsg
		}

	case bcnmafiacommon.CoinTknKlay:
		// Coin
		funcName = "coinTransfer"
		sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{
			Account:  bizWltAddr,
			To:       trscInfo.RcvWltAddr,
			RegID:    trscInfo.WdrwMmbRegId,
			Path:     keyPath,
			Value:    trscInfo.TrmsCoin.String(),
			Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
			Password: password,
		}

		// 코인전송
		var transKlayOk bool
		transKlayOk, errCd, errMsg, tx, _ = transferKlay(pAdmnInfo, trscInfo.TrmsCoin, trscInfo.TrmsCoinComm, bizWlt.HoldCoinQnt, sendCoinInfo, pKlaytnClient)
		if !transKlayOk {
			return false, errCd, errMsg
		}

	case bcnmafiacommon.CoinTknKlayMafi:

		// Mafi
		funcName = "transfer"
		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      bizWltAddr,
			To:           trscInfo.SmctrtAddr,
			RegID:        trscInfo.WdrwMmbRegId,
			FuncName:     "transfer",
			Path:         keyPath,
			ContractType: "BC00300006",
			Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
			Password:     password,
		}

		var transKlayMafiOk bool
		options := map[string]interface{}{
			"client":     pKlaytnClient,
			"coinTknCd":  trscInfo.CoinTknCd,
			"rcvWltAddr": trscInfo.RcvWltAddr,
		}
		transKlayMafiOk, errCd, errMsg, tx, _ = transferEachTkn(pAdmnInfo, trscInfo.TrmsCoin, trscInfo.TrmsCoinComm, bizWlt.HoldTknQnt, execTxInfo, options)
		if !transKlayMafiOk {
			return false, errCd, errMsg
		}

	case bcnmafiacommon.CoinTknEthReap:

		funcName = "transfer"
		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      bizWltAddr,
			To:           trscInfo.SmctrtAddr,
			RegID:        trscInfo.WdrwMmbRegId,
			FuncName:     "transfer",
			Path:         keyPath,
			ContractType: "BC00300007",
			Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
			Password:     password,
		}

		// 토큰전송
		var transEthReapOk bool
		options := map[string]interface{}{
			"client":     pEthereumClient,
			"coinTknCd":  trscInfo.CoinTknCd,
			"rcvWltAddr": trscInfo.RcvWltAddr,
		}
		transEthReapOk, errCd, errMsg, tx, _ = transferEachTkn(pAdmnInfo, trscInfo.TrmsCoin, trscInfo.TrmsCoinComm, bizWlt.HoldTknQnt, execTxInfo, options)
		if !transEthReapOk {
			return false, errCd, errMsg
		}

	case bcnmafiacommon.CoinTknMatic:
		// Coin
		funcName = "coinTransfer"
		sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{
			Account:  bizWltAddr,
			To:       trscInfo.RcvWltAddr,
			RegID:    trscInfo.WdrwMmbRegId,
			Path:     keyPath,
			Value:    trscInfo.TrmsCoin.String(),
			Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
			Password: password,
		}

		// 코인전송
		var transKlayOk bool
		transKlayOk, errCd, errMsg, tx, _ = transferKlay(pAdmnInfo, trscInfo.TrmsCoin, trscInfo.TrmsCoinComm, bizWlt.HoldCoinQnt, sendCoinInfo, pPolygonClient)
		if !transKlayOk {
			return false, errCd, errMsg
		}
	}

	// 트랜잭션 상태 확인
	var (
		txStatus = bcnmafiacommon.TxStatusP // 전송상태 실패로 초기화
		receipt  *klaytnsdkbmlcommon.ReceiptNew
		hashStr  string
	)

	for i := 0; i < 3; i++ {
		time.Sleep(1 * time.Second)

		switch trscInfo.BlkchnDvCd {
		case bcnmafiacommon.ChainEthereum:
			_, receipt, hashStr = ethsdkservice.CheckTxStatus(tx, pEthereumClient, &txStatus)

		case bcnmafiacommon.ChainKlaytn:
			_, receipt, hashStr = klaytnsdkservice.CheckTxStatus(tx, pKlaytnClient, &txStatus)

		case bcnmafiacommon.ChainPolygon:
			_, receipt, hashStr = polygonsdkservice.CheckTxStatus(tx, pPolygonClient, &txStatus)
		}

		// 성공 혹은 실패일 때는 루프 탈출
		if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
			break
		}
	}

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrmsStCd: txStatus,
		TrsnId:   hashStr[2:],
		// TrmsCoinComm: trmsCoinComm, // 코인전송 수수료는 고정
	}

	// 전송자의 지갑에 업데이트할 코인혹은 토큰 보유수량
	updateSenderCoin := mmbWlt.HoldCoinQnt

	switch txStatus {
	case bcnmafiacommon.TxStatusP:
		hashString := hashStr
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "MmbWltDptwdlWdrwProcReqJob-->pending job", hashString+" is pending")

		rClient := utility.RedisInit()
		defer rClient.Close()

		redisValue := klaytnsdkbmlcommon.ValuesForBatch{
			WltRegSeq: trscInfo.WltRegSeq,
			Function:  funcName,
		}

		var keyName string
		switch trscInfo.BlkchnDvCd {
		case bcnmafiacommon.ChainKlaytn:
			keyName = "K" + hashString
		case bcnmafiacommon.ChainEthereum:
			keyName = "E" + hashString
		case bcnmafiacommon.ChainPolygon:
			keyName = "P" + hashString
		}

		if err := rClient.SetKey(keyName, redisValue, 0); err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->SetKey", err.Error())
		}
	case bcnmafiacommon.TxStatusS:
		// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
		realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
		trmsCoinComm, err := decimal.NewFromString(realTxFee)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009)
			return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
		}

		wltTrscInfo.TrmsCoinComm = trmsCoinComm
		wltTrscInfo.Trmsdt = sql.NullTime{Time: srvrTime, Valid: true} // 전송일

		// 외부 출금 정책 테이블에 출금횟수 +1했을 때 외부 출금 처리 상태 코드결과로 업데이트
		subQuery := db.Select("ewp.extn_wdrw_proc_st_cd")
		subQuery = subQuery.Table("extn_wdrw_plcy ewp")
		subQuery = subQuery.Where("ewwa.extn_wdrw_tcnt+1 BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", trscInfo.BlkchnDvCd, trscInfo.CoinTknCd)
		subQuery = subQuery.Limit(1)
		dbExtnWltUpdates := db.Exec(`
			UPDATE extn_wdrw_wlt_addr ewwa
			SET extn_wdrw_tcnt = extn_wdrw_tcnt+1, extn_wdrw_proc_st_cd = (?), moddt = ?, modifr = ""
			WHERE mmb_reg_id = ? AND wdrw_wlt_addr = ? AND wlt_reg_seq = ?
		`, subQuery, srvrTime, mmbWlt.MmbRegId, trscInfo.RcvWltAddr, mmbWlt.WltRegSeq)
		if err := dbExtnWltUpdates.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbExtnWltUpdates.Updates")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
			return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
		}
	case bcnmafiacommon.TxStatusF:
		// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
		realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
		trmsCoinComm, err := decimal.NewFromString(realTxFee)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
			return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
		}

		wltTrscInfo.TrmsCoinComm = trmsCoinComm

		// 수수료만큼 밸런스를 차감하고 전송자의 코인 혹은 토큰 다시 돌려줌
		updateSenderCoin = mmbWlt.HoldCoinQnt.Add(trscInfo.TrmsCoin).Add(trscInfo.PlfrmTrmsComm)
	}

	// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
	dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", mmbWlt.MmbRegId, trscInfo.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": updateSenderCoin,
		"moddt":         srvrTime,
		"modifr":        pAdmnInfo.AdmnNm,
	})

	if err := dbWltInfoUpdateTransfer.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
		return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
	}

	bizCoinUpdateMap := map[string]interface{}{
		"moddt":  srvrTime,
		"modifr": pAdmnInfo.AdmnNm,
	}

	bizTknUpdateMap := map[string]interface{}{
		"moddt":  srvrTime,
		"modifr": pAdmnInfo.AdmnNm,
	}

	switch trscInfo.CoinTknCd {
	case bcnmafiacommon.CoinTknEth:
		// 체인상 코인 가져온 후 Decimal로 변환
		coinBalance, err := pEthereumClient.BalanceAt(context.TODO(), ethcommon.HexToAddress(bizWltAddr), nil)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->BalanceAt", "bizWltAddr: ", bizWltAddr)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
		}

		holdCoin := decimal.NewFromBigInt(coinBalance, -18)

		// 보유 코인
		bizCoinUpdateMap["hold_coin_qnt"] = holdCoin

	case bcnmafiacommon.CoinTknKlay:
		// 체인상 코인 가져온 후 Decimal로 변환
		coinBalance, err := pKlaytnClient.GetBalance(context.TODO(), bizWltAddr, nil)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->GetBalance", "bizWltAddr: ", bizWltAddr)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
			return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
		}

		holdCoin := decimal.NewFromBigInt(coinBalance, -18)

		// 보유 코인
		bizCoinUpdateMap["hold_coin_qnt"] = holdCoin

	case bcnmafiacommon.CoinTknKlayMafi:
		// ERC20
		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: bizWltAddr,
			To:      trscInfo.SmctrtAddr,
		}

		// 체인상 토큰 가져옴
		_, holdTknDec, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "BC00300006", 8, pKlaytnClient)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", "balanceOfForm: ", balanceOfForm)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, errMsg)
			return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
		}

		// 체인상 코인 가져온 후 Decimal로 변환
		coinBalance, err := pKlaytnClient.GetBalance(context.TODO(), bizWltAddr, nil)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->GetBalance", "bizWltAddr: ", bizWltAddr)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
			return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
		}

		holdCoin := decimal.NewFromBigInt(coinBalance, -18)

		// 보유 코인 토큰
		bizTknUpdateMap["hold_tkn_qnt"] = holdTknDec
		bizCoinUpdateMap["hold_coin_qnt"] = holdCoin

	case bcnmafiacommon.CoinTknEthReap:
		// 립체인 클라이언트 생성
		from := ethcommon.HexToAddress(bizWltAddr)
		reapChainClient, err := reapchain.NewReapchain(ethcommon.HexToAddress(trscInfo.SmctrtAddr), pEthereumClient)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewReapchain", "smctrtAddr: ", trscInfo.SmctrtAddr)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
		}

		// 체인상 토큰 가져온 후 Decimal로 변환
		tknBalance, err := reapChainClient.BalanceOf(nil, from)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlytWltWdrwReqJob-->BalanceOf", "from: ", from.String())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
		}

		holdTkn := decimal.NewFromBigInt(tknBalance, -18)

		// 체인상 코인 가져온 후 Decimal로 변환
		coinBalance, err := pEthereumClient.BalanceAt(context.TODO(), ethcommon.HexToAddress(bizWltAddr), nil)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlytWltWdrwReqJob-->BalanceAt", "bizWltAddr: ", bizWltAddr)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
		}

		holdCoin := decimal.NewFromBigInt(coinBalance, -18)

		// 보유 코인 토큰
		bizCoinUpdateMap["hold_coin_qnt"] = holdCoin
		bizTknUpdateMap["hold_tkn_qnt"] = holdTkn

	case bcnmafiacommon.CoinTknMatic:
		// 체인상 코인 가져온 후 Decimal로 변환
		coinBalance, err := pPolygonClient.GetBalance(context.TODO(), bizWltAddr, nil)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->GetBalance", "bizWltAddr: ", bizWltAddr)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
			return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
		}

		holdCoin := decimal.NewFromBigInt(coinBalance, -18)

		// 보유 코인
		bizCoinUpdateMap["hold_coin_qnt"] = holdCoin

	}

	switch trscInfo.CoinTknCd {
	case bcnmafiacommon.CoinTknKlayMafi:
		// 업무 지갑 토큰에 보유토큰수량 반영
		dbWltInfoUpdateReceiver := db.Table("biz_wlt_tkn").Where("biz_wlt_reg_id = ? AND coin_tkn_cd = ? AND use_yn = 'Y'", bizWlt.BizWltRegId, trscInfo.CoinTknCd).UpdateColumns(bizTknUpdateMap)
		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "bizTknUpdateMap: ", bizTknUpdateMap)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
			return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
		}

	case bcnmafiacommon.CoinTknEthReap:
		// 업무 지갑 토큰에 보유토큰수량 반영
		dbWltInfoUpdateReceiver := db.Table("biz_wlt_tkn").Where("biz_wlt_reg_id = ? AND coin_tkn_cd = ? AND use_yn = 'Y'", bizWlt.BizWltRegId, trscInfo.CoinTknCd).UpdateColumns(bizTknUpdateMap)
		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "bizTknUpdateMap: ", bizTknUpdateMap)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
		}
	}

	// 업무 지갑에 보유코인수량 변경 반영
	dbWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, trscInfo.BlkchnDvCd).UpdateColumns(bizCoinUpdateMap)
	if err := dbWltInfoUpdateReceiver.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "bizCoinUpdateMap: ", bizCoinUpdateMap)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
		return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
	}

	// 회원 지갑 거래 정보 업데이트
	dbWltTrscUpdates := db.Table("mmb_wlt_trsc_info")
	dbWltTrscUpdates = dbWltTrscUpdates.Where("wlt_trsc_no = ? AND wdrw_wlt_addr = ?", pMmbWltDptwdlWdrwProc.WltTrscNo, pMmbWltDptwdlWdrwProc.WltAddr)
	dbWltTrscUpdates = dbWltTrscUpdates.Updates(wltTrscInfo)
	if err := dbWltTrscUpdates.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwProcReqJob-->dbWltTrscUpdates Updates", "wltTrscInfo: ", wltTrscInfo)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500009, err.Error())
		return false, bcnmafiamngcommon.ME000500009, bcnmafiamngcommon.ME000500009Msg
	}

	return true, "", ""
}

// MmbWltDptwdlWdrwCanReqJob : 회원 지갑 입출금 출금 취소 요청 작업
// @Summary : 회원 지갑 입출금 출금 취소를 한다.
// @Description :
func MmbWltDptwdlWdrwCanReqJob(db *gorm.DB, pMmbWltDptwdlWdrwCan *bmlmafiamngwlt.MmbWltDptwdlWdrwCan, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string) {

	// 회원 지갑 거래 정보에서 해당 거래건 조회
	var trscInfo dbmlmafiawlt.MmbWltTrscInfo
	dbWltTrscInfo := db.Table("mmb_wlt_trsc_info")
	dbWltTrscInfo = dbWltTrscInfo.Where("wlt_trsc_no = ? AND wdrw_wlt_addr = ? AND trms_st_cd = 'WL00300004'", pMmbWltDptwdlWdrwCan.WltTrscNo, pMmbWltDptwdlWdrwCan.WltAddr)
	dbWltTrscInfo = dbWltTrscInfo.Take(&trscInfo)
	if err := dbWltTrscInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwCanReqJob-->dbMmbInfo.Take", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500007)
		return false, bcnmafiamngcommon.ME000500007, bcnmafiamngcommon.ME000500007Msg
	} else if dbWltTrscInfo.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwCanReqJob-->dbMmbInfo.Take result", dbWltTrscInfo.RowsAffected)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500007)
		return false, bcnmafiamngcommon.ME000500007, bcnmafiamngcommon.ME000500007Msg
	}

	// 이미 취소가 한 번 진행된 건
	if strings.Compare(trscInfo.TrmsStCd, "WL00300005") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwCanReqJob-->trscInfo.TrmsCancldt.Valid", trscInfo.TrmsCancldt.Valid)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500011)
		return false, bcnmafiamngcommon.ME000500011, bcnmafiamngcommon.ME000500011Msg
	}

	// 회원 지갑 정보 확인
	var mmbWlt dbmlmafiawlt.MmbWlt
	dbWltInfo := db.Select(`
		mw.mmb_reg_id,
		mw.wlt_addr,
		mw.blkchn_dv_cd,
		mw.wlt_nm,
		mw.wlt_st_cd,
		mw.prvkey_file_path,
		mw.wlt_psw,
		mw.hold_coin_qnt,
		mw.biz_wlt_reg_id,
		mw.wlt_reg_seq
	`)
	dbWltInfo = dbWltInfo.Table("mmb_wlt mw")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mi.mmb_no = ? AND mi.mmb_st_cd = 'MB00500005' AND coin_tkn_cd = ?", pMmbWltDptwdlWdrwCan.MmbNo, trscInfo.CoinTknCd)
	dbWltInfo = dbWltInfo.Take(&mmbWlt)
	if err := dbWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwCanReqJob-->dbWltInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500006, err.Error())
		return false, bcnmafiamngcommon.ME000500006, bcnmafiamngcommon.ME000500006Msg
	}

	// 트랜잭션 생성
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 출금자 회원 지갑 이력 생성
	mmbWltHist := dbmlmafiawlt.MmbWltHist{
		LogCredt:       srvrTime,
		MmbRegId:       mmbWlt.MmbRegId,
		WltRegSeq:      mmbWlt.WltRegSeq,
		BlkchnDvCd:     mmbWlt.BlkchnDvCd,
		CoinTknCd:      trscInfo.CoinTknCd,
		WltNm:          mmbWlt.WltNm,
		WltStCd:        mmbWlt.WltStCd,
		PrvkeyFilePath: mmbWlt.PrvkeyFilePath,
		WltAddr:        mmbWlt.WltAddr,
		WltPsw:         mmbWlt.WltPsw,
		HoldCoinQnt:    mmbWlt.HoldCoinQnt,
		BizWltRegId:    mmbWlt.BizWltRegId,
		WltHistDvCd:    "WL00800001",
		Regdt:          srvrTime,
		Regr:           "",
	}

	if err := db.Create(&mmbWltHist).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwCanReqJob-->db.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	// 전송자의 코인 혹은 토큰 다시 돌려줌
	transferQntReturn := mmbWlt.HoldCoinQnt.Add(trscInfo.TrmsCoin).Add(trscInfo.PlfrmTrmsComm)

	// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
	dbWltInfoUpdateTransfer := tx.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", mmbWlt.MmbRegId, trscInfo.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": transferQntReturn,
		"moddt":         srvrTime,
		"modifr":        pAdmnInfo.AdmnNm,
	})

	if err := dbWltInfoUpdateTransfer.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwCanReqJob-->dbWltInfoUpdateTransfer UpdateColumns", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500010)
		return false, bcnmafiamngcommon.ME000500010, bcnmafiamngcommon.ME000500010Msg
	}

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrmsStCd:    "WL00300005",
		TrmsCancldt: sql.NullTime{Time: srvrTime, Valid: true},
	}

	// 회원 지갑 거래 정보 업데이트
	dbWltTrscUpdates := tx.Table("mmb_wlt_trsc_info")
	dbWltTrscUpdates = dbWltTrscUpdates.Where("wlt_trsc_no = ? AND wdrw_wlt_addr = ?", pMmbWltDptwdlWdrwCan.WltTrscNo, pMmbWltDptwdlWdrwCan.WltAddr)
	dbWltTrscUpdates = dbWltTrscUpdates.Updates(wltTrscInfo)
	if err := dbWltTrscUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwCanReqJob-->dbWltTrscUpdates Updates", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500010)
		return false, bcnmafiamngcommon.ME000500010, bcnmafiamngcommon.ME000500010Msg
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltDptwdlWdrwCanReqJob-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500010, err.Error())
		return false, bcnmafiamngcommon.ME000500010, bcnmafiamngcommon.ME000500010Msg
	}

	return true, "", ""
}

// 실제 체인상에 보유중인 코인 확인
func IsEnoughRealCoins(pAdmnInfo bmlmafiamnglgn.AdmnInfo, account string, sendBalance *big.Float, client interface{}) bool {
	var (
		balance *big.Int
		err     error
	)

	switch client := client.(type) {
	case web3.Client:
		balance, err = client.GetBalance(context.TODO(), account, nil)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "IsEnoughRealBalance-->GetBalance", err.Error())
			return false
		}

	case *ethclient.Client:
		balance, err = client.BalanceAt(context.TODO(), ethcommon.HexToAddress(account), nil)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "IsEnoughRealBalance-->GetBalance", err.Error())
			return false
		}
	}

	// 보유 밸런스
	holdBalance := new(big.Float)
	holdBalance.SetInt(balance)

	// 전송자가 가진 금액보다 (전송하려는 금액 + 수수료)가 더 큰 경우
	if sendBalance.Cmp(holdBalance) > 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "IsEnoughRealBalance-->balance check", "가진 금액보다 전송하려는 금액이 더 많음")
		return false
	}

	return true
}

// 업무지갑에 충분한 코인 혹은 토큰이 있는지 확인
func IsEnoughCoinTkn(pAdmnInfo bmlmafiamnglgn.AdmnInfo, holdBalance *big.Float, sendBalance *big.Float) bool {

	if sendBalance.Cmp(holdBalance) > 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "IsEnoughCoins-->balance check", "가진 금액보다 전송하려는 금액이 더 많음")
		return false
	}

	return true
}

// 실제 체인상에 보유중인 코인 확인
func IsEnoughRealTokens(pAdmnInfo bmlmafiamnglgn.AdmnInfo, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, smctrtAddr string, sendBalance *big.Int, client interface{}) bool {
	var holdTkn *big.Int

	switch client := client.(type) {
	case web3.Client:
		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: execTxInfo.Account,
			To:      smctrtAddr,
		}

		holdTknKlay, _, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, execTxInfo.ContractType, 8, client)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", errMsg)
			return false
		}

		holdTkn = &holdTknKlay

	case *ethclient.Client:
		from := ethcommon.HexToAddress(execTxInfo.Account)
		metaMafiaClient, err := metamafia.NewMetamafia(ethcommon.HexToAddress(execTxInfo.To), client)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "IsEnoughRealTokens-->NewMetamafia", err.Error())
			return false
		}

		holdTkn, err = metaMafiaClient.BalanceOf(nil, from)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", err.Error())
			return false
		}
	}

	// 보유 밸런스
	// holdBalance := new(big.Int)
	// holdBalance.SetInt64(holdTkn)

	// 전송자가 가진 금액보다 (전송하려는 금액 + 수수료)가 더 큰 경우
	if sendBalance.Cmp(holdTkn) > 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "IsEnoughRealBalance-->balance check", "가진 금액보다 전송하려는 금액이 더 많음")
		return false
	}

	return true
}

func SendCoin2(pAdmnInfo bmlmafiamnglgn.AdmnInfo, sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, client web3.Client) (*web3.Transaction, decimal.Decimal, string) {

	sendBalance := utility.FloatStrToBigInt(sendCoinInfo.Value)

	var (
		sendCoinTx *web3.Transaction
		errMsg     string
	)

	s1 := rand.NewSource(time.Now().UnixNano())
	r1 := rand.New(s1)

	txType := r1.Intn(2)

	switch txType {
	case 0:
		// Legacy
		sendCoinTx, errMsg = klaytnsdkservice.SendCoin(sendCoinInfo, sendBalance, client)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "SendCoin2-->SendCoin")
	case 1:
		// EIP-1559
		sendCoinTx, errMsg = klaytnsdkservice.SendCoinNew(sendCoinInfo, sendBalance, client)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "SendCoin2-->SendCoinNew")
	}

	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SendCoin2-->result", errMsg)
		return &web3.Transaction{}, decimal.Zero, errMsg
	}
	coin := decimal.RequireFromString(sendCoinInfo.Value)

	return sendCoinTx, coin, ""
}

func SendToken2(pAdmnInfo bmlmafiamnglgn.AdmnInfo, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, to string, value string, client web3.Client) (*web3.Transaction, decimal.Decimal, string) {

	sendBalance, err := strconv.ParseInt(value, 0, 64)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SendToken2-->ParseInt", err.Error())
		return &web3.Transaction{}, decimal.Decimal{}, err.Error()
	}

	var (
		sendTknTx *web3.Transaction
		errMsg    string
	)

	s1 := rand.NewSource(time.Now().UnixNano())
	r1 := rand.New(s1)

	txType := r1.Intn(2)

	switch txType {
	case 0:
		// Legacy
		sendTknTx, errMsg = klaytnsdkservice.ExecTx(execTxInfo, client, common.HexToAddress(to), big.NewInt(sendBalance))
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "SendToken2-->ExecTx")
	case 1:
		// EIP-1559
		sendTknTx, errMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(to), big.NewInt(sendBalance))
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "SendToken2-->ExecTxNew")
	}

	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SendToken2-->result", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}

	coin := decimal.NewFromInt(sendBalance)
	coin = coin.Mul(decimal.NewFromFloat(0.00000001))

	return sendTknTx, coin, ""
}

// checkBalanceBeforeSendCoin : 코인전송 전에 업무지갑에 충분한 밸런스가 있는지 확인한다.
// @Summary :
// @Description :
func checkBalanceBeforeSendCoin(pAdmnInfo bmlmafiamnglgn.AdmnInfo, rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldCoinQnt decimal.Decimal, bizWltAddr string, client interface{}) (bool, string, string) {
	// 업무지갑에서 보유한 밸런스
	BizHoldCoinQntFloat := bizHoldCoinQnt.BigFloat()

	// 트랜잭션 수수료 + 전송 금액
	sendBalance := rcvCoinQnt.Add(transferFee)

	// 체인에 실제 밸런스 확인
	isOkReal := IsEnoughRealCoins(pAdmnInfo, bizWltAddr, sendBalance.BigFloat(), client)
	if !isOkReal {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", "bizWltAddr: ", bizWltAddr, "sendBalance: ", sendBalance.String())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	// 업무 지갑 테이블에 밸런스 확인
	isOkTable := IsEnoughCoinTkn(pAdmnInfo, BizHoldCoinQntFloat, sendBalance.BigFloat())
	if !isOkTable {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", "BizHoldCoinQntFloat: ", BizHoldCoinQntFloat.String(), "sendBalance: ", sendBalance.String())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	return true, "", ""
}

// transferEth : Eth를 전송한다.
// @Summary :
// @Description :
func transferEth(pAdmnInfo bmlmafiamnglgn.AdmnInfo, rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldCoinQnt decimal.Decimal, sendCoinInfo ethmodel.SendCoinInfo, ethsdk *ethclient.Client) (bool, string, string, *ethTypes.Transaction, decimal.Decimal) {
	// 밸런스 체크
	balanceOk, errCd, errMsg := checkBalanceBeforeSendCoin(pAdmnInfo, rcvCoinQnt, transferFee, bizHoldCoinQnt, sendCoinInfo.Account, ethsdk)
	if !balanceOk {
		return balanceOk, errCd, errMsg, nil, decimal.Decimal{}
	}

	// 코인전송
	tx, sendCoinTknErrMsg := ethsdkservice.SendCoinNew(sendCoinInfo, utility.FloatStrToBigInt(sendCoinInfo.Value), ethsdk)
	if strings.Compare(sendCoinTknErrMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SendCoinNew", sendCoinInfo)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, sendCoinTknErrMsg)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}

	// // 트랜잭션 포맷을 맞춰주기위해 변환
	// tx = klaytnsdkutility.ConvertTxEth(signedTx, common.HexToAddress(wltAddr))

	return true, "", "", tx, rcvCoinQnt
}

// transferKlay : Klay를 전송한다.
// @Summary :
// @Description :
func transferKlay(pAdmnInfo bmlmafiamnglgn.AdmnInfo, rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldCoinQnt decimal.Decimal, sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, client web3.Client) (bool, string, string, *web3.Transaction, decimal.Decimal) {
	// 밸런스 체크
	balanceOk, errCd, errMsg := checkBalanceBeforeSendCoin(pAdmnInfo, rcvCoinQnt, transferFee, bizHoldCoinQnt, sendCoinInfo.Account, client)
	if !balanceOk {
		return balanceOk, errCd, errMsg, nil, decimal.Decimal{}
	}

	// 코인전송
	tx, coin, sendCoinTknErrMsg := SendCoin2(pAdmnInfo, sendCoinInfo, client)
	if strings.Compare(sendCoinTknErrMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendCoin", sendCoinInfo)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	return true, "", "", tx, coin
}

// checkBalanceKlayMafi : Klaytn메인넷의 Mafi토큰의 밸런스를 확인한다.
// @Summary :
// @Description :
func checkBalanceKlayMafi(pAdmnInfo bmlmafiamnglgn.AdmnInfo, rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, client web3.Client) (bool, string, string) {
	// 체인에 트랜잭션 수수료로 지불할 실제 밸런스 보유 확인
	isOkRealBalance := IsEnoughRealCoins(pAdmnInfo, execTxInfo.Account, transferFee.BigFloat(), client)
	if !isOkRealBalance {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughRealCoins", "bizWltAddr: ", execTxInfo.Account, "transferFee: ", transferFee)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkRealBalance)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	rcvCoinQntInt := new(big.Int)
	rcvCoinQntInt.SetString(rcvCoinQnt.String(), 0)

	// 컨트랙트에 실제 밸런스 확인
	isOkReal := IsEnoughRealTokens(pAdmnInfo, execTxInfo, execTxInfo.To, rcvCoinQntInt, client)
	if !isOkReal {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughRealTokens", "execTxInfo: ", execTxInfo, "smctrtAddr: ", execTxInfo.To, "rcvCoinQntInt: ", rcvCoinQntInt.String())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	// 업무지갑에서 보유한 토큰 밸런스
	BizHoldTknQntFloat := bizHoldTknQnt.BigFloat()

	// 업무 지갑 테이블에 밸런스 확인
	isOkTable := IsEnoughCoinTkn(pAdmnInfo, BizHoldTknQntFloat, rcvCoinQnt.BigFloat())
	if !isOkTable {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughCoins", "BizHoldTknQntFloat: ", BizHoldTknQntFloat.String(), "rcvCoinQntFloat: ", rcvCoinQnt.BigFloat())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	return true, "", ""
}

// checkBalanceEthReap : Ethereum메인넷의 Reap토큰의 밸런스를 확인한다.
// @Summary :
// @Description :
func checkBalanceEthReap(pAdmnInfo bmlmafiamnglgn.AdmnInfo, rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, client *ethclient.Client) (bool, string, string) {
	// 체인에 트랜잭션 수수료로 지불할 실제 밸런스 보유 확인
	isOkRealBalance := IsEnoughRealCoins(pAdmnInfo, execTxInfo.Account, transferFee.BigFloat(), client)
	if !isOkRealBalance {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughRealCoins", "bizWltAddr: ", execTxInfo.Account, "transferFee: ", transferFee)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkRealBalance)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	rcvCoinQntInt := new(big.Int)
	rcvCoinQntInt.SetString(rcvCoinQnt.String(), 0)

	// 컨트랙트에 실제 밸런스 확인
	isOkReal := IsEnoughRealTokens(pAdmnInfo, execTxInfo, execTxInfo.To, rcvCoinQntInt, client)
	if !isOkReal {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughRealTokens", "execTxInfo: ", execTxInfo, "smctrtAddr: ", execTxInfo.To, "rcvCoinQntInt: ", rcvCoinQntInt.String())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	// 업무지갑에서 보유한 토큰 밸런스
	BizHoldTknQntFloat := bizHoldTknQnt.BigFloat()

	// 업무 지갑 테이블에 밸런스 확인
	isOkTable := IsEnoughCoinTkn(pAdmnInfo, BizHoldTknQntFloat, rcvCoinQnt.BigFloat())
	if !isOkTable {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughCoins", "BizHoldTknQntFloat: ", BizHoldTknQntFloat.String(), "rcvCoinQntFloat: ", rcvCoinQnt.BigFloat())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	return true, "", ""
}

// transferEachTkn : Klaytn메인넷의 토큰별 분기하여 전송관련 함수를 호출한다.
// @Summary : options["client"] - 메인넷별 client, options["coinTknCd"] - "코인토큰코드"
// @Description :
func transferEachTkn(pAdmnInfo bmlmafiamnglgn.AdmnInfo, rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, options map[string]interface{}) (bool, string, string, interface{}, decimal.Decimal) {
	// client확인
	c, ok := options["client"]
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "checkBalanceBeforeSendTkn-->get client from map")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, "no value")
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}

	// coinTknCd확인
	ctc, ok := options["coinTknCd"]
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "checkBalanceBeforeSendTkn-->get coinTknCd from map")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, "no value")
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}
	coinTknCd := ctc.(string)

	// 수령자정보 확인
	rwa, ok := options["rcvWltAddr"]
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "checkBalanceBeforeSendTkn-->get rcvWltAddr from map")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, "no value")
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}
	rcvWltAddr := rwa.(string)

	// client 유형(블록체인)에 따른 분기처리
	switch client := c.(type) {
	case web3.Client:
		return klaytnSideTknBranch(pAdmnInfo, rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, rcvWltAddr, coinTknCd, client)

	case *ethclient.Client:
		return ethereumSideTknBranch(pAdmnInfo, rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, rcvWltAddr, coinTknCd, client)
	default:
		// 에러
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}
}

// klaytnSideTknBranch : Klaytn메인넷의 토큰별 분기하여 전송관련 함수를 호출한다.
// @Summary :
// @Description :
func klaytnSideTknBranch(pAdmnInfo bmlmafiamnglgn.AdmnInfo, rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, rcvWltAddr string, coinTknCd string, client web3.Client) (bool, string, string, interface{}, decimal.Decimal) {
	// 코인토큰코드에 따라 클레이튼에 해당하는 토큰만 분기
	switch coinTknCd {
	case bcnmafiacommon.CoinTknKlayMafi:
		return transferKlayMafi(pAdmnInfo, rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, rcvWltAddr, client)

	default:
		// unexpcted token code
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "klaytnSideTknBranch-->coinTknCd switch", "coinTknCd: ", coinTknCd)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, "unexpcted token code")
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}
}

// ethereumSideTknBranch : Ethereum메인넷의 토큰별 분기하여 전송관련 함수를 호출한다.
// @Summary :
// @Description :
func ethereumSideTknBranch(pAdmnInfo bmlmafiamnglgn.AdmnInfo, rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, rcvWltAddr string, coinTknCd string, client *ethclient.Client) (bool, string, string, interface{}, decimal.Decimal) {
	// 코인토큰코드에 따라 클레이튼에 해당하는 토큰만 분기
	switch coinTknCd {
	case bcnmafiacommon.CoinTknEthReap:
		return transferEthReap(pAdmnInfo, rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, rcvWltAddr, client)

	default:
		// unexpcted token code
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ethereumSideTknBranch-->coinTknCd switch", "coinTknCd: ", coinTknCd)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, "unexpcted token code")
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}
}

// transferKlayMafi : Klaytn메인넷의 Mafi토큰을 전송한다.
// @Summary : options["client"] - 메인넷별 client, options["coinTknCd"] - "코인토큰코드"
// @Description :
func transferKlayMafi(pAdmnInfo bmlmafiamnglgn.AdmnInfo, rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, rcvWltAddr string, client web3.Client) (bool, string, string, interface{}, decimal.Decimal) {
	// 토큰 밸런스 확인
	ok, errCd, errMsg := checkBalanceKlayMafi(pAdmnInfo, rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, client)
	if !ok {
		return ok, errCd, errMsg, nil, decimal.Decimal{}
	}

	// 10 ** 8
	trmsTkn := rcvCoinQnt.Mul(decimal.NewFromInt(100000000)).String()

	// 토큰전송
	tx, coin, sendCoinTknErrMsg := SendToken2(pAdmnInfo, execTxInfo, rcvWltAddr, trmsTkn, client)
	if strings.Compare(sendCoinTknErrMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "transferKlayMafi-->SendToken", "execTxInfo: ", execTxInfo, "rcvWltAddr: ", execTxInfo.Account, "RcvCoinQnt: ", rcvCoinQnt.String())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	return true, "", "", tx, coin
}

func transferEthReap(pAdmnInfo bmlmafiamnglgn.AdmnInfo, rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, rcvWltAddr string, client *ethclient.Client) (bool, string, string, *ethTypes.Transaction, decimal.Decimal) {
	// 토큰 밸런스 확인
	ok, errCd, errMsg := checkBalanceEthReap(pAdmnInfo, rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, client)
	if !ok {
		return ok, errCd, errMsg, nil, decimal.Decimal{}
	}

	resultFlag, err, keyFilePath := ethsdkutility.GetKeyDownLoadURL(execTxInfo.Path, bcnmafiacommon.MafiaBucketBwKeyFile)
	if !resultFlag {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "transferEthReap-->GetKeyDownLoadURL")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	resp, err := http.Get(keyFilePath)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "transferEthReap-->Get")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}
	defer resp.Body.Close()

	// 결과 출력
	keyData, err := io.ReadAll(resp.Body)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "transferEthReap-->ReadAll KeyData", string(keyData))

	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "transferEthReap-->ReadAll")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	metaMafiaClient, err := metamafia.NewMetamafia(ethcommon.HexToAddress(execTxInfo.To), client)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "transferEthReap-->NewMetamafia")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	auth, err := bind.NewTransactor(strings.NewReader(string(keyData)), execTxInfo.Password)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "transferEthReap-->NewTransactor")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	gasFeeCap, err := client.SuggestGasPrice(context.TODO())
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "transferEthReap-->SuggestGasPrice")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}

	// https://geth.ethereum.org/docs/dapp/native-bindings의 Accessing an Ethereum contract쪽 내용대로 따라했으나
	// 아래처럼 gasPrice를 별도로 지정해주지 않으면 "transaction type not supported" 에러를 받음
	// 해결법 https://stackoverflow.com/questions/69934685/transaction-type-not-supported-when-trying-to-deploy-a-simple-contract-using-g
	auth.GasPrice = gasFeeCap

	// 10 ** 18
	trmsTkn := rcvCoinQnt.Mul(decimal.NewFromInt(1000000000000000000)).BigInt()

	tx, err := metaMafiaClient.Transfer(auth, ethcommon.HexToAddress(rcvWltAddr), trmsTkn)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "transferEthReap-->Transfer")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}

	return true, "", "", tx, rcvCoinQnt
}

// Reap지갑 전체회원 일괄 생성 임시 코드
func ReapWltBatchCreateReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string) {
	type tempWltInfo struct {
		MmbRegId    string
		WltRegSeq   int64
		BlkchnDvCd  string
		Ci          string
		WltAddr     string
		WltPsw      string
		BizWltRegId string
		CoinTknCd   string
		Cnt         int64
	}

	var mmbWltsInfo []tempWltInfo
	dbMmbWltInfo := db.Select("mw.mmb_reg_id, wlt_reg_seq, blkchn_dv_cd, mi.ci, wlt_addr, wlt_psw, biz_wlt_reg_id, coin_tkn_cd, COUNT(blkchn_dv_cd) as cnt")
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("blkchn_dv_cd = 'BC00100002'")
	dbMmbWltInfo = dbMmbWltInfo.Group("mw.mmb_reg_id").Having("cnt < 2 AND coin_tkn_cd NOT IN ('BC00200004', 'BC00200005')")
	dbMmbWltInfo = dbMmbWltInfo.Scan(&mmbWltsInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	// db에서 지갑SEQ 가져옴
	var wltRegSeq []int64
	for i := 0; i < len(mmbWltsInfo); i++ {
		var seq int64
		dbWltRegSeq := db.Clauses(dbresolver.Write).Raw("SELECT fn_get_mmb_wlt_reg_seq()").Take(&seq)
		if err := dbWltRegSeq.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->dbWltRegSeq.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		wltRegSeq = append(wltRegSeq, seq)
	}

	// 트랜잭션 생성
	dbTxInfo := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			dbTxInfo.Rollback()
		}
	}()

	var comCdInfo dbmlcommon.ComCdInfo
	dbComCdInfo := dbTxInfo.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("prts_com_cd = 'BC00100002' AND use_yn = 'y' AND com_cd = 'BC00200005'").Take(&comCdInfo)
	if err := dbComCdInfo.Error; err != nil {
		dbTxInfo.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->dbComCdInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	var mmbWltData []dbmlmafiawlt.MmbWlt
	for idx, wltInfo := range mmbWltsInfo {
		seqStr := strconv.FormatInt(wltInfo.WltRegSeq, 10)

		srvrTime, errMsg := utility.GetSrvrTime(db)
		if strings.Compare(errMsg, "") != 0 {
			dbTxInfo.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->GetSrvrTime")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		ingredients := filepath.Join(wltInfo.MmbRegId, seqStr, wltInfo.BlkchnDvCd)

		targetBuffer := bytes.NewBuffer(make([]byte, 0))
		_, err := targetBuffer.WriteString(ingredients)
		if err != nil {
			dbTxInfo.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->WriteString")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		fmt.Println(idx)

		hashedByte := sha512.Sum512(targetBuffer.Bytes())
		hashed := hex.EncodeToString(hashedByte[:])

		// 암호화된 비밀번호
		password := utility.Ase256cbcEnc(hashed, bcnmafiacommon.MWk)

		// 같은 비밀번호인지 확인
		passwordCoin, errMsg := klaytnsdkutility.GetPassword(wltInfo.WltPsw, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			dbTxInfo.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		passwordTkn, errMsg := klaytnsdkutility.GetPassword(password, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			dbTxInfo.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// 같은 비밀번호인지 확인
		if strings.Compare(passwordCoin, passwordTkn) != 0 {
			dbTxInfo.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->WriteString")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		} else {
			fmt.Println("통과")
		}

		// mmb_wlt 테이블에 생성될 데이터셋
		mmbWltData = append(mmbWltData, dbmlmafiawlt.MmbWlt{
			MmbRegId:         wltInfo.MmbRegId,
			WltRegSeq:        wltRegSeq[idx],
			BlkchnDvCd:       wltInfo.BlkchnDvCd,
			CoinTknCd:        comCdInfo.ComCd,
			WltNm:            comCdInfo.ComCdNm,
			WltStCd:          bcnmafiacommon.WltStatusUse,
			WltAddr:          wltInfo.WltAddr,
			WltPsw:           password,
			HoldCoinQnt:      decimal.Zero,
			BizWltRegId:      wltInfo.BizWltRegId,
			ExtnWdrwTcnt:     0,
			ExtnWdrwProcStCd: "WL00500001",
			Regdt:            srvrTime,
			Regr:             pAdmnInfo.AdmnNm,
		})
	}

	// 생성한 지갑을 mmb_wlt 테이블에 삽입
	if tx := dbTxInfo.Create(&mmbWltData); tx.Error != nil {
		dbTxInfo.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, tx.Error.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := dbTxInfo.Commit().Error; err != nil {
		dbTxInfo.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->dbTxInfo.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	return true, "", ""
}

// 클레이튼지갑 유효성 체크
func WltValidCheck(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string) {
	type tempWltInfo struct {
		MmbRegId    string
		WltRegSeq   int64
		BlkchnDvCd  string
		Ci          string
		WltAddr     string
		WltPsw      string
		BizWltRegId string
		CoinTknCd   string
		Cnt         int64
	}

	var mmbWltsInfo []tempWltInfo
	dbMmbWltInfo := db.Select("mw.mmb_reg_id, wlt_reg_seq, blkchn_dv_cd, mi.ci, wlt_addr, wlt_psw, biz_wlt_reg_id, coin_tkn_cd, COUNT(blkchn_dv_cd) as cnt")
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("blkchn_dv_cd = 'BC00100001'")
	dbMmbWltInfo = dbMmbWltInfo.Group("mw.mmb_reg_id").Having("coin_tkn_cd IN ('BC00200002')")
	dbMmbWltInfo = dbMmbWltInfo.Scan(&mmbWltsInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	var comCdInfo dbmlcommon.ComCdInfo
	dbComCdInfo := db.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("prts_com_cd = 'BC00100001' AND use_yn = 'y' AND com_cd = 'BC00200003'").Take(&comCdInfo)
	if err := dbComCdInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->dbComCdInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	for idx, wltInfo := range mmbWltsInfo {
		seqStr := strconv.FormatInt(wltInfo.WltRegSeq, 10)

		ingredients := filepath.Join(wltInfo.MmbRegId, seqStr, wltInfo.BlkchnDvCd)

		targetBuffer := bytes.NewBuffer(make([]byte, 0))
		_, err := targetBuffer.WriteString(ingredients)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->WriteString")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		fmt.Println(idx)

		hashedByte := sha512.Sum512(targetBuffer.Bytes())
		hashed := hex.EncodeToString(hashedByte[:])

		// 암호화된 비밀번호
		password := utility.Ase256cbcEnc(hashed, bcnmafiacommon.MWk)

		// 같은 비밀번호인지 확인
		passwordCoin, errMsg := klaytnsdkutility.GetPassword(wltInfo.WltPsw, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		passwordTkn, errMsg := klaytnsdkutility.GetPassword(password, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// 같은 비밀번호인지 확인
		if strings.Compare(passwordCoin, passwordTkn) != 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "tempWltCreate-->WriteString")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		} else {
			fmt.Println("통과")
		}
	}

	return true, "", ""
}

// Polygon지갑 전체회원 일괄 생성 임시 코드
func PolygonWltBatchCreateReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string) {
	type tempWltInfo struct {
		MmbRegId      string
		WltRegSeq     int64
		BlkchnDvCd    string
		Ci            string
		WltAddr       string
		WltPsw        string
		BizWltRegId   string
		CoinTknCd     string
		WltPswVrfcVer int64
		// Cnt         int64
	}

	var mmbWltsInfo []tempWltInfo
	dbMmbWltInfo := db.Select("mw.mmb_reg_id, wlt_reg_seq, blkchn_dv_cd, mi.ci, wlt_addr, wlt_psw, biz_wlt_reg_id, coin_tkn_cd, wlt_psw_vrfc_ver")
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ?", bcnmafiacommon.CoinTknKlay)
	dbMmbWltInfo = dbMmbWltInfo.Where("NOT EXISTS(SELECT 1 FROM mmb_wlt WHERE mmb_reg_id = mi.mmb_reg_id AND coin_tkn_cd = 'BC00200006')")
	dbMmbWltInfo = dbMmbWltInfo.Scan(&mmbWltsInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	// db에서 지갑SEQ 가져옴
	var wltRegSeq []int64
	for i := 0; i < len(mmbWltsInfo); i++ {
		var seq int64
		dbWltRegSeq := db.Clauses(dbresolver.Write).Raw("SELECT fn_get_mmb_wlt_reg_seq()").Take(&seq)
		if err := dbWltRegSeq.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbWltRegSeq.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		wltRegSeq = append(wltRegSeq, seq)
	}

	// 트랜잭션 생성
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var comCdInfo dbmlcommon.ComCdInfo
	// dbComCdInfo := tx.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("prts_com_cd = 'BC00100003' AND use_yn = 'y' AND com_cd = 'BC00200006'").Take(&comCdInfo)
	dbComCdInfo := tx.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("prts_com_cd = 'BC00100003' AND com_cd = 'BC00200006'").Take(&comCdInfo)
	if err := dbComCdInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbComCdInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	var mmbWltData []dbmlmafiawlt.MmbWlt
	for wltIdx, wltInfo := range mmbWltsInfo {
		fmt.Println(wltIdx)

		rClient := utility.RedisInit()
		defer rClient.Close()

		var idx int
		bizWltRedisKey := "BWMW" + "BC00100003" + "BC00700004"
		getKeyErr := rClient.GetKey(bizWltRedisKey, &idx) // 업무 지갑 회원 지갑 생성용 라우팅키
		if getKeyErr != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->rClient.GetKey")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, getKeyErr.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		var bizWlts []dbmlmafiacommon.BizWlt
		dbBizWlts := db.Table("biz_wlt").Where("utlz_dv_cd = 'BC00700004' AND blkchn_dv_cd = 'BC00100003'").Order("regdt").Scan(&bizWlts)
		if err := dbBizWlts.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbBizWlts.Scan")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		if dbBizWlts.RowsAffected == 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbBizWlts.Scan result")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, dbBizWlts.RowsAffected)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// redis에서 찾은 지갑번호(idx)가 실제 운영중인 업무지갑 갯수보다 큰 경우
		if idx >= len(bizWlts) {
			idx = 0
		}

		bizWltRegID := bizWlts[idx].BizWltRegId

		seqStr := strconv.FormatInt(wltInfo.WltRegSeq, 10)

		srvrTime, errMsg := utility.GetSrvrTime(db)
		if strings.Compare(errMsg, "") != 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetSrvrTime")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// 기존 지갑의 패스워드
		passwordCoin, errMsg := klaytnsdkutility.GetPassword(wltInfo.WltPsw, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// var wltPsw string
		// wltInfo.WltPswVrfcVer = 1
		// switch wltInfo.WltPswVrfcVer {
		// case 1:
		// 	ingredients := filepath.Join(wltInfo.MmbRegId, seqStr, wltInfo.BlkchnDvCd)

		// 	targetBuffer := bytes.NewBuffer(make([]byte, 0))
		// 	_, err := targetBuffer.WriteString(ingredients)
		// 	if err != nil {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->WriteString")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// 	hashedByte := sha512.Sum512(targetBuffer.Bytes())
		// 	hashed := hex.EncodeToString(hashedByte[:])

		// 	// 암호화된 비밀번호
		// 	password := utility.Ase256cbcEnc(hashed, bcnmafiacommon.MWk)

		// 	passwordTkn, errMsg := klaytnsdkutility.GetPassword(password, bcnmafiacommon.MWk)
		// 	if strings.Compare(errMsg, "") != 0 {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// 	// 같은 비밀번호인지 확인
		// 	if strings.Compare(passwordCoin, passwordTkn) != 0 {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->Compare old and new password")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	} else {
		// 		fmt.Println("통과")
		// 		fmt.Println(wltInfo.MmbRegId)
		// 		wltPsw = password
		// 	}

		// case 2:
		// 	ingredients := filepath.Join(seqStr, wltInfo.BlkchnDvCd)

		// 	targetBuffer := bytes.NewBuffer(make([]byte, 0))
		// 	targetBuffer.WriteString(ingredients)

		// 	hashedByte := sha512.Sum512(targetBuffer.Bytes())
		// 	hashed := hex.EncodeToString(hashedByte[:])

		// 	// 암호화된 비밀번호
		// 	password := utility.Ase256cbcEnc(hashed, bcnmafiacommon.MWk)

		// 	passwordTkn, errMsg := klaytnsdkutility.GetPassword(password, bcnmafiacommon.MWk)
		// 	if strings.Compare(errMsg, "") != 0 {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// 	// 같은 비밀번호인지 확인
		// 	if strings.Compare(passwordCoin, passwordTkn) != 0 {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->Compare old and new password")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	} else {
		// 		fmt.Println("통과")
		// 		fmt.Println(wltInfo.MmbRegId)
		// 		wltPsw = password
		// 	}
		// }

		// var wltPsw string
		// var versionInfo int64
		// switch wltInfo.WltPswVrfcVer {
		// case 0:
		// 	// ver_1
		// 	ingredients1 := filepath.Join(wltInfo.MmbRegId, seqStr, wltInfo.BlkchnDvCd)

		// 	targetBuffer1 := bytes.NewBuffer(make([]byte, 0))
		// 	_, err := targetBuffer1.WriteString(ingredients1)
		// 	if err != nil {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->WriteString")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// 	hashedByte1 := sha512.Sum512(targetBuffer1.Bytes())
		// 	hashed1 := hex.EncodeToString(hashedByte1[:])

		// 	// 암호화된 비밀번호
		// 	password1 := utility.Ase256cbcEnc(hashed1, bcnmafiacommon.MWk)

		// 	passwordTkn1, errMsg := klaytnsdkutility.GetPassword(password1, bcnmafiacommon.MWk)
		// 	if strings.Compare(errMsg, "") != 0 {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// 	// ver_2
		// 	ingredients2 := filepath.Join(seqStr, wltInfo.BlkchnDvCd)

		// 	targetBuffer2 := bytes.NewBuffer(make([]byte, 0))
		// 	targetBuffer2.WriteString(ingredients2)

		// 	hashedByte2 := sha512.Sum512(targetBuffer2.Bytes())
		// 	hashed2 := hex.EncodeToString(hashedByte2[:])

		// 	// 암호화된 비밀번호
		// 	password2 := utility.Ase256cbcEnc(hashed2, bcnmafiacommon.MWk)

		// 	passwordTkn2, errMsg := klaytnsdkutility.GetPassword(password2, bcnmafiacommon.MWk)
		// 	if strings.Compare(errMsg, "") != 0 {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// 	// 같은 비밀번호인지 확인
		// 	if strings.Compare(passwordCoin, passwordTkn1) == 0 {
		// 		fmt.Println("통과 ver_1")
		// 		fmt.Println(wltInfo.MmbRegId)
		// 		wltPsw = password1
		// 		versionInfo = 1
		// 	} else if strings.Compare(passwordCoin, passwordTkn2) == 0 {
		// 		fmt.Println("통과 ver_2")
		// 		fmt.Println(wltInfo.MmbRegId)
		// 		wltPsw = password2
		// 		versionInfo = 2
		// 	} else {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->Compare old and new password")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// 	// 지갑 버전정보가 없으므로 해당 회원의 지갑 버전정보 업데이트
		// 	dbWltUpdates := tx.Table("mmb_wlt")
		// 	dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ?", wltInfo.MmbRegId)
		// 	dbWltUpdates = dbWltUpdates.Updates(map[string]interface{}{
		// 		"wlt_psw_vrfc_ver": versionInfo,
		// 	})
		// 	if err := dbWltUpdates.Error; err != nil {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbWltUpdates.Updates")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// case 1:
		// 	ingredients := filepath.Join(wltInfo.MmbRegId, seqStr, wltInfo.BlkchnDvCd)

		// 	targetBuffer := bytes.NewBuffer(make([]byte, 0))
		// 	_, err := targetBuffer.WriteString(ingredients)
		// 	if err != nil {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->WriteString")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// 	hashedByte := sha512.Sum512(targetBuffer.Bytes())
		// 	hashed := hex.EncodeToString(hashedByte[:])

		// 	// 암호화된 비밀번호
		// 	password := utility.Ase256cbcEnc(hashed, bcnmafiacommon.MWk)

		// 	passwordTkn, errMsg := klaytnsdkutility.GetPassword(password, bcnmafiacommon.MWk)
		// 	if strings.Compare(errMsg, "") != 0 {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// 	// 같은 비밀번호인지 확인
		// 	if strings.Compare(passwordCoin, passwordTkn) != 0 {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->Compare old and new password")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	} else {
		// 		fmt.Println("통과")
		// 		fmt.Println(wltInfo.MmbRegId)
		// 		wltPsw = password
		// 	}

		// case 2:
		// 	ingredients := filepath.Join(seqStr, wltInfo.BlkchnDvCd)

		// 	targetBuffer := bytes.NewBuffer(make([]byte, 0))
		// 	targetBuffer.WriteString(ingredients)

		// 	hashedByte := sha512.Sum512(targetBuffer.Bytes())
		// 	hashed := hex.EncodeToString(hashedByte[:])

		// 	// 암호화된 비밀번호
		// 	password := utility.Ase256cbcEnc(hashed, bcnmafiacommon.MWk)

		// 	passwordTkn, errMsg := klaytnsdkutility.GetPassword(password, bcnmafiacommon.MWk)
		// 	if strings.Compare(errMsg, "") != 0 {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	}

		// 	// 같은 비밀번호인지 확인
		// 	if strings.Compare(passwordCoin, passwordTkn) != 0 {
		// 		tx.Rollback()
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->Compare old and new password")
		// 		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
		// 		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// 	} else {
		// 		fmt.Println("통과")
		// 		fmt.Println(wltInfo.MmbRegId)
		// 		wltPsw = password
		// 	}
		// }

		var wltPsw string
		var versionInfo int64

		// ver_1
		ingredients1 := filepath.Join(wltInfo.MmbRegId, seqStr, wltInfo.BlkchnDvCd)

		targetBuffer1 := bytes.NewBuffer(make([]byte, 0))
		_, err := targetBuffer1.WriteString(ingredients1)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->WriteString")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		hashedByte1 := sha512.Sum512(targetBuffer1.Bytes())
		hashed1 := hex.EncodeToString(hashedByte1[:])

		// 암호화된 비밀번호
		password1 := utility.Ase256cbcEnc(hashed1, bcnmafiacommon.MWk)

		passwordTkn1, errMsg := klaytnsdkutility.GetPassword(password1, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// ver_2
		ingredients2 := filepath.Join(seqStr, wltInfo.BlkchnDvCd)

		targetBuffer2 := bytes.NewBuffer(make([]byte, 0))
		targetBuffer2.WriteString(ingredients2)

		hashedByte2 := sha512.Sum512(targetBuffer2.Bytes())
		hashed2 := hex.EncodeToString(hashedByte2[:])

		// 암호화된 비밀번호
		password2 := utility.Ase256cbcEnc(hashed2, bcnmafiacommon.MWk)

		passwordTkn2, errMsg := klaytnsdkutility.GetPassword(password2, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// 같은 비밀번호인지 확인
		if strings.Compare(passwordCoin, passwordTkn1) == 0 {
			fmt.Println("통과 ver_1")
			fmt.Println(wltInfo.MmbRegId)
			wltPsw = password1
			versionInfo = 1
		} else if strings.Compare(passwordCoin, passwordTkn2) == 0 {
			fmt.Println("통과 ver_2")
			fmt.Println(wltInfo.MmbRegId)
			wltPsw = password2
			versionInfo = 2
		} else {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->Compare old and new password")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		if wltInfo.WltPswVrfcVer == 0 {
			// 지갑 버전정보가 없으므로 해당 회원의 지갑 버전정보 업데이트
			dbWltUpdates := tx.Table("mmb_wlt")
			dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ?", wltInfo.MmbRegId)
			dbWltUpdates = dbWltUpdates.Updates(map[string]interface{}{
				"wlt_psw_vrfc_ver": versionInfo,
			})
			if err := dbWltUpdates.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbWltUpdates.Updates")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
				return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
			}
		} else if wltInfo.WltPswVrfcVer != versionInfo {
			// 지갑 버전정보가 다르므로 회원의 특정 지갑 버전정보 변경
			dbWltUpdates := tx.Table("mmb_wlt")
			dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ?", wltInfo.MmbRegId, wltInfo.BlkchnDvCd)
			dbWltUpdates = dbWltUpdates.Updates(map[string]interface{}{
				"wlt_psw_vrfc_ver": versionInfo,
				"moddt":            srvrTime,
				"modifr":           "KD",
			})
			if err := dbWltUpdates.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbWltUpdates.Updates")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
				return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
			}
		}

		// 기존 클레이튼 지갑 주소 위치
		keyFilePath := filepath.Join(wltInfo.BlkchnDvCd, wltInfo.MmbRegId, "0x"+wltInfo.WltAddr+".json")

		// 복사될 위치
		copyKeyFilePath := filepath.Join("BC00100003", wltInfo.MmbRegId, "0x"+wltInfo.WltAddr+".json")

		// 버킷
		bucketName := bmlcommon.GetConfig().AwsBlockBucketInfoBucketName[bcnmafiacommon.MafiaBucketMmKeyFile]
		ok, _, _ := utility.AwsS3CopyFile(bucketName, keyFilePath, copyKeyFilePath)
		if !ok {
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// mmb_wlt 테이블에 생성될 데이터셋
		mmbWltData = append(mmbWltData, dbmlmafiawlt.MmbWlt{
			MmbRegId:      wltInfo.MmbRegId,
			WltRegSeq:     wltRegSeq[wltIdx],
			BlkchnDvCd:    "BC00100003",
			CoinTknCd:     comCdInfo.ComCd,
			WltNm:         comCdInfo.ComCdNm,
			WltStCd:       bcnmafiacommon.WltStatusUse,
			WltAddr:       wltInfo.WltAddr,
			WltPsw:        wltPsw,
			HoldCoinQnt:   decimal.Zero,
			BizWltRegId:   bizWltRegID,
			WltPswVrfcVer: versionInfo,
			Regdt:         srvrTime,
			Regr:          pAdmnInfo.AdmnNm,
		})

		// 다음 업무지갑을 가져올 수 있도록 idx를 1만큼 증가
		idx += 1
		setKeyErr := rClient.SetKey(bizWltRedisKey, idx, 0)
		if setKeyErr != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->rClient.SetKey")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900001, setKeyErr.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}
	}

	// 생성한 지갑을 mmb_wlt 테이블에 삽입
	if err := tx.Create(&mmbWltData).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbTxInfo.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	return true, "", ""
}

// Polygon지갑 전체회원 일괄 지갑암호검증버전을 Klaytn지갑의 버전과 동일하게 동기화
func PolygonWltPswVrfcVerReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string) {
	type tempWltInfo struct {
		MmbRegId      string
		WltRegSeq     int64
		BlkchnDvCd    string
		Ci            string
		WltAddr       string
		WltPsw        string
		BizWltRegId   string
		CoinTknCd     string
		WltPswVrfcVer int64
		// Cnt         int64
	}

	var mmbWltsInfo []tempWltInfo
	dbMmbWltInfo := db.Select("mw.mmb_reg_id, wlt_reg_seq, blkchn_dv_cd, mi.ci, wlt_addr, wlt_psw, biz_wlt_reg_id, coin_tkn_cd, wlt_psw_vrfc_ver")
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ?", bcnmafiacommon.CoinTknKlay)
	dbMmbWltInfo = dbMmbWltInfo.Where("EXISTS(SELECT 1 FROM mmb_wlt WHERE mmb_reg_id = mi.mmb_reg_id AND coin_tkn_cd = 'BC00200006' AND wlt_psw_vrfc_ver = 0)")
	dbMmbWltInfo = dbMmbWltInfo.Scan(&mmbWltsInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	// 트랜잭션 생성
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var comCdInfo dbmlcommon.ComCdInfo
	// dbComCdInfo := tx.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("prts_com_cd = 'BC00100003' AND use_yn = 'y' AND com_cd = 'BC00200006'").Take(&comCdInfo)
	dbComCdInfo := tx.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("prts_com_cd = 'BC00100003' AND com_cd = 'BC00200006'").Take(&comCdInfo)
	if err := dbComCdInfo.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbComCdInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	for wltIdx, wltInfo := range mmbWltsInfo {
		fmt.Println(wltIdx)

		seqStr := strconv.FormatInt(wltInfo.WltRegSeq, 10)

		srvrTime, errMsg := utility.GetSrvrTime(db)
		if strings.Compare(errMsg, "") != 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetSrvrTime")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// 기존 지갑의 패스워드
		passwordCoin, errMsg := klaytnsdkutility.GetPassword(wltInfo.WltPsw, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		var versionInfo int64

		// ver_1
		ingredients1 := filepath.Join(wltInfo.MmbRegId, seqStr, wltInfo.BlkchnDvCd)

		targetBuffer1 := bytes.NewBuffer(make([]byte, 0))
		_, err := targetBuffer1.WriteString(ingredients1)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->WriteString")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		hashedByte1 := sha512.Sum512(targetBuffer1.Bytes())
		hashed1 := hex.EncodeToString(hashedByte1[:])

		// 암호화된 비밀번호
		password1 := utility.Ase256cbcEnc(hashed1, bcnmafiacommon.MWk)

		passwordTkn1, errMsg := klaytnsdkutility.GetPassword(password1, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// ver_2
		ingredients2 := filepath.Join(seqStr, wltInfo.BlkchnDvCd)

		targetBuffer2 := bytes.NewBuffer(make([]byte, 0))
		targetBuffer2.WriteString(ingredients2)

		hashedByte2 := sha512.Sum512(targetBuffer2.Bytes())
		hashed2 := hex.EncodeToString(hashedByte2[:])

		// 암호화된 비밀번호
		password2 := utility.Ase256cbcEnc(hashed2, bcnmafiacommon.MWk)

		passwordTkn2, errMsg := klaytnsdkutility.GetPassword(password2, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, errMsg)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// 같은 비밀번호인지 확인
		if strings.Compare(passwordCoin, passwordTkn1) == 0 {
			fmt.Println("통과 ver_1")
			fmt.Println(wltInfo.MmbRegId)
			versionInfo = 1
		} else if strings.Compare(passwordCoin, passwordTkn2) == 0 {
			fmt.Println("통과 ver_2")
			fmt.Println(wltInfo.MmbRegId)
			versionInfo = 2
		} else {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->Compare old and new password")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		if wltInfo.WltPswVrfcVer == 0 {
			// 지갑 버전정보가 없으므로 해당 회원의 지갑 버전정보 업데이트
			dbWltUpdates := tx.Table("mmb_wlt")
			dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ?", wltInfo.MmbRegId)
			dbWltUpdates = dbWltUpdates.Updates(map[string]interface{}{
				"wlt_psw_vrfc_ver": versionInfo,
			})
			if err := dbWltUpdates.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbWltUpdates.Updates")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
				return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
			}
		} else if wltInfo.WltPswVrfcVer != versionInfo {
			// 지갑 버전정보가 다르므로 회원의 특정 지갑 버전정보 변경
			dbWltUpdates := tx.Table("mmb_wlt")
			dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ?", wltInfo.MmbRegId, wltInfo.BlkchnDvCd)
			dbWltUpdates = dbWltUpdates.Updates(map[string]interface{}{
				"wlt_psw_vrfc_ver": versionInfo,
				"moddt":            srvrTime,
				"modifr":           "KD",
			})
			if err := dbWltUpdates.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbWltUpdates.Updates")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
				return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
			}
		}

		polygonWltUpdates := tx.Table("mmb_wlt")
		polygonWltUpdates = polygonWltUpdates.Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", wltInfo.MmbRegId, comCdInfo.ComCd, bcnmafiacommon.ChainPolygon)
		polygonWltUpdates = polygonWltUpdates.Updates(map[string]interface{}{
			"wlt_psw_vrfc_ver": versionInfo,
			"moddt":            srvrTime,
			"modifr":           "KD",
		})
		if err := polygonWltUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->polygonWltUpdates.Updates")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonWltBatchCreateReqJob-->dbTxInfo.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	return true, "", ""
}

// 지갑 통합 임시 코드
func WltUnfyReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string) {
	type tempWltInfo struct {
		MmbRegId      string
		WltRegSeq     int64
		BlkchnDvCd    string
		Ci            string
		WltAddr       string
		WltPsw        string
		BizWltRegId   string
		CoinTknCd     string
		WltPswVrfcVer int64
		// Cnt         int64
	}

	var tempWltsInfo []tempWltInfo
	dbMmbWltInfo := db.Select("mw.mmb_reg_id, wlt_reg_seq, blkchn_dv_cd, mi.ci, wlt_addr, wlt_psw, biz_wlt_reg_id, coin_tkn_cd, wlt_psw_vrfc_ver")
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ?", bcnmafiacommon.CoinTknKlay)
	dbMmbWltInfo = dbMmbWltInfo.Scan(&tempWltsInfo)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob-->dbMmbWltInfo.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	bucket := bmlcommon.GetConfig().AwsBlockBucketInfoBucketName[bcnmafiacommon.MafiaBucketMmKeyFile]
	fileurl, err := url.JoinPath("https://", bucket+".s3.ap-northeast-2.amazonaws.com")
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob-->url.JoinPath")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 통합 지갑의 기준이 될 클레이튼 지갑이 생성되어있는 유저의 모든 지갑 정보를 쿼리함
	var mmbWltsInfo []dbmlmafiawlt.MmbWlt
	for _, tempWlt := range tempWltsInfo {
		var wltsInfo []dbmlmafiawlt.MmbWlt
		dbWltsInfo := db.Select(`
			mmb_reg_id,
			blkchn_dv_cd,
			wlt_reg_seq,
			? as wlt_addr,
			CONCAT(?, '/', blkchn_dv_cd, '/', mmb_reg_id, '/', CONCAT('0x', wlt_addr, '.json')) as prvkey_file_path
		`, tempWlt.WltAddr, fileurl)
		dbWltsInfo = dbWltsInfo.Table("mmb_wlt")
		dbWltsInfo = dbWltsInfo.Where("mmb_reg_id = ? AND LENGTH(prvkey_file_path) = 0", tempWlt.MmbRegId)
		dbWltsInfo = dbWltsInfo.Scan(&wltsInfo)
		if err := dbWltsInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob-->dbWltsInfo.Scan")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		mmbWltsInfo = append(mmbWltsInfo, wltsInfo...)
	}

	// 지갑의 prvkey_file_path 입력, 기존 wlt_addr을 클레이튼 wlt_addr로 변경
	for _, wltInfo := range mmbWltsInfo {
		// prvkeyFilePath 암호화
		smClient, err := awssdk.NewSecretsManagerClient()
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob->utility.GetPrivateKeyWithPem", err)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		wltPrvKey, err := smClient.GetSecretValue("secrets-mafia-wallet_path_rsa_key")
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob->GetSecretValue", err)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		_, publicKey, err := utility.GetPrivateKeyWithPem([]byte(wltPrvKey))
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob->utility.GetPrivateKeyWithPem", err)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// 키파일 위치 암호화
		prvkeyFilePath, err := utility.GetEncryptMsgWithPKCS1v15(publicKey, []byte(wltInfo.PrvkeyFilePath))
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob->rsa.GetEncryptMsgWithPKCS1v15", err)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// decryptedMessage, err := utility.GetDecryptMsgWithPKCS1v15(privateKey, prvkeyFilePath)
		// if err != nil {
		// 	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob->rsa.GetDecryptMsgWithPKCS1v15", err)
		// 	return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		// }
		// fmt.Println(decryptedMessage)

		dbWltUpdates := tx.Table("mmb_wlt")
		dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ?", wltInfo.MmbRegId, wltInfo.BlkchnDvCd)
		dbWltUpdates = dbWltUpdates.Updates(map[string]interface{}{
			"prvkey_file_path": prvkeyFilePath,
			"wlt_addr":         wltInfo.WltAddr,
			"moddt":            srvrTime,
			"modifr":           "KD",
		})
		if err := dbWltUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob-->dbWltUpdates.Updates")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}

		// 회원 지갑 중앙화 정보 테이블 업데이트
		dbWltCntzUpdate := tx.Table("mmb_wlt_cntz_info")
		dbWltCntzUpdate = dbWltCntzUpdate.Where("mmb_reg_id = ? AND wlt_reg_seq = ?", wltInfo.MmbRegId, wltInfo.WltRegSeq)
		dbWltCntzUpdate = dbWltCntzUpdate.Update("cntz_apv_yn", "N")
		if err := dbWltCntzUpdate.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob-->dbWltUpdates.Updates")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "WltUnfyReqJob-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	return true, "", ""
}

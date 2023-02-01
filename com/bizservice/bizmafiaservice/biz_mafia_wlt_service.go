package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	"bcapi/lib/blockchainsdk/blockchainsdkservice"
	ethmodel "bcapi/lib/ethereumsdk/bizmodels/common"
	"bcapi/lib/ethereumsdk/ethsdkservice"
	"bcapi/lib/ethereumsdk/ethsdkutility"
	"bcapi/lib/ethereumsdk/smartcontract/metamafia"
	"bcapi/lib/ethereumsdk/smartcontract/reapchain"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"context"
	"database/sql"
	"io/ioutil"
	"math/big"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	ethcommon "github.com/ethereum/go-ethereum/common"
	ethTypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"github.com/pquerna/otp/totp"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var (
	useConfig = utility.GetConfig()
)

func init() {
}

// function name :
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
func wltfunctionname(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}

// KlytWltCreReqInfo : Klaytn 지갑 생성
// @Summary : 회원에 해당하는 Klaytn 지갑을 생성한다
// @Description :
// @Param db *gorm.DB, mKlytWltCre *bmlmafiawlt.KlytWltCre
// @Return bool, string, string, string
func KlytWltCreReqInfo(db *gorm.DB, pKlytWltCre *bmlmafiawlt.KlytWltCre, pMmbInfo bmlmafiamem.MmbInfo) (bool, string, string) {

	// 회원에 블록체인구분코드에 해당하는 지갑이 이미 생성되어있는지 확인
	var mmbWlts []dbmlmafiawlt.MmbWlt
	dbExistsWlt := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ?", pMmbInfo.MmbRegId, pKlytWltCre.BlkchnDvCd).Scan(&mmbWlts)
	if err := dbExistsWlt.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbWltRegSeq.Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900003, err.Error())
		return false, bcnmafiacommon.E000900003, bcnmafiacommon.E000900003Msg
	}

	if dbExistsWlt.RowsAffected != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbWltRegSeq.Scan result")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900003, dbExistsWlt.RowsAffected)
		return false, bcnmafiacommon.E000900003, bcnmafiacommon.E000900003Msg
	}

	// db에서 지갑SEQ 가져옴
	var wltRegSeq []int64
	for i := 0; i < 2; i++ {
		var seq int64
		dbWltRegSeq := db.Raw("SELECT fn_get_mmb_wlt_reg_seq()").Take(&seq)
		if err := dbWltRegSeq.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbWltRegSeq.Take")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
			return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
		}

		wltRegSeq = append(wltRegSeq, seq)
	}

	seqStr := strconv.FormatInt(wltRegSeq[0], 10)
	// 회원등록ID로 지갑 생성(현재 ci없음)
	isOk, errMsg, account, hashed := klaytnsdkservice.CreateAccount(pMmbInfo.MmbRegId, seqStr, pKlytWltCre.BlkchnDvCd, pMmbInfo.Ci)
	if !isOk {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->CreateAccount")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, errMsg)
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}
	address := account.Address.Hex()

	// 프로젝트 디렉토리 경로
	basePath, err := os.Getwd()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->Getwd")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// 실제 생성된 로컬경로의 폴더 이하 삭제
	LocalRemoveTarget := filepath.Join(basePath, useConfig.KeyFileKlayKeyStore, pMmbInfo.MmbRegId)

	LocalkeyPath := account.URL.Path
	utility.PrintLog(bcncommon.SystemLogDebug, "CreateAccount->account.URL.Path", LocalkeyPath)

	// api 성공 실패여부와 관계없이 로컬에 생성된 키파일 삭제
	defer klaytnsdkutility.DeleteLocalKeyFile(LocalRemoveTarget)

	// Presigned업로드 URL가져옴
	keyPath := filepath.Join(pKlytWltCre.BlkchnDvCd, pMmbInfo.MmbRegId, address+".json")
	isOkURL, err, uploadURL := klaytnsdkutility.GetKeyUploadURL(keyPath, bcnmafiacommon.MafiaBucketMmKeyFile)
	if !isOkURL {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->GetKeyUploadURL", "keyPath", keyPath, "bucket", bcnmafiacommon.MafiaBucketMmKeyFile)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// 키파일 업로드
	ok, errMsg := klaytnsdkutility.UploadKeyFile(LocalkeyPath, uploadURL)
	if !ok {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->UploadKeyFile", "LocalkeyPath", LocalkeyPath)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, errMsg)
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	var idx int
	bizWltRedisKey := "BWMW" + pKlytWltCre.BlkchnDvCd + "BC00700004"
	getKeyErr := rClient.GetKey(bizWltRedisKey, &idx) // 업무 지갑 회원 지갑 생성용 라우팅키
	if getKeyErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->rClient.GetKey")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, getKeyErr.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	var bizWlts []dbmlmafiacommon.BizWlt
	dbBizWlts := db.Table("biz_wlt").Where("utlz_dv_cd = 'BC00700004' AND blkchn_dv_cd = ?", pKlytWltCre.BlkchnDvCd).Order("regdt").Scan(&bizWlts)
	if err := dbBizWlts.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbBizWlts.Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	if dbBizWlts.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbBizWlts.Scan result")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, dbBizWlts.RowsAffected)
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// redis에서 찾은 지갑번호(idx)가 실제 운영중인 업무지갑 갯수보다 큰 경우
	if idx >= len(bizWlts) {
		idx = 0
	}

	bizWltRegID := bizWlts[idx].BizWltRegId

	// 트랜잭션 생성
	dbTxInfo := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			dbTxInfo.Rollback()
		}
	}()

	var comCdInfo []dbmlcommon.ComCdInfo
	dbComCdInfo := dbTxInfo.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("prts_com_cd = ? AND use_yn = 'y'", pKlytWltCre.BlkchnDvCd).Scan(&comCdInfo)
	if err := dbComCdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbComCdInfo.Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// mmb_wlt 테이블에 쓸 데이터 작성
	var mmbWltData []dbmlmafiawlt.MmbWlt
	for i, comCd := range comCdInfo {

		// 코인토큰코드가 eth mafi일 때 작업 건너뜀
		if strings.Compare(comCd.ComCd, bcnmafiacommon.CoinTknEthMafi) == 0 {
			continue
		}

		srvrTime, errMsg := utility.GetSrvrTime(db)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->GetSrvrTime")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001)
			klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, pMmbInfo.MmbRegId, address, bcnmafiacommon.MafiaBucketMmKeyFile) // 버킷에 생성된 지갑키 삭제
			return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
		}

		// 암호화된 비밀번호
		password := utility.Ase256cbcEnc(hashed, bcnmafiacommon.MWk)

		// mmb_wlt 테이블에 생성될 데이터셋
		mmbWltData = append(mmbWltData, dbmlmafiawlt.MmbWlt{
			MmbRegId:         pMmbInfo.MmbRegId,
			WltRegSeq:        wltRegSeq[i],
			BlkchnDvCd:       pKlytWltCre.BlkchnDvCd,
			CoinTknCd:        comCd.ComCd,
			WltNm:            comCd.ComCdNm,
			WltStCd:          bcnmafiacommon.WltStatusUse,
			WltAddr:          address[2:],
			WltPsw:           password,
			HoldCoinQnt:      decimal.Decimal{},
			BizWltRegId:      bizWltRegID,
			ExtnWdrwTcnt:     0,
			ExtnWdrwProcStCd: "WL00500001",
			Regdt:            srvrTime,
			Regr:             "",
		})
	}

	// 생성한 지갑을 mmb_wlt 테이블에 삽입
	if tx := dbTxInfo.Create(&mmbWltData); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->Create")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, tx.Error.Error())
		dbTxInfo.Rollback()
		klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, pMmbInfo.MmbRegId, address, bcnmafiacommon.MafiaBucketMmKeyFile) // 버킷에 생성된 지갑키 삭제
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->Create result", "cannot insert into wlt information")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, tx.RowsAffected)
		dbTxInfo.Rollback()
		klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, pMmbInfo.MmbRegId, address, bcnmafiacommon.MafiaBucketMmKeyFile) // 버킷에 생성된 지갑키 삭제
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// 다음 업무지갑을 가져올 수 있도록 idx를 1만큼 증가
	idx += 1
	setKeyErr := rClient.SetKey(bizWltRedisKey, idx, 0)
	if setKeyErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->rClient.SetKey")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, setKeyErr.Error())
		dbTxInfo.Rollback()
		klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, pMmbInfo.MmbRegId, address, bcnmafiacommon.MafiaBucketMmKeyFile) // 버킷에 생성된 지갑키 삭제
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := dbTxInfo.Commit().Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbTxInfo.Commit")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		dbTxInfo.Rollback()
		klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, pMmbInfo.MmbRegId, address, bcnmafiacommon.MafiaBucketMmKeyFile) // 버킷에 생성된 지갑키 삭제
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	return true, "", ""
}

// MmbWltListInqReqInfo : 회원 지갑 목록 조회
// @Summary : 회원에 해당하는 지갑 목록을 가져온다.
// @Description :
// @Param db *gorm.DB, mMmbWltListInq *bmlmafiawlt.MmbWltListInq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.MmbWltListInqReply
func MmbWltListInqReqInfo(db *gorm.DB, pMmbWltListInq *bmlmafiawlt.MmbWltListInq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiawlt.MmbWltListInqReply) {
	var ret bmlmafiawlt.MmbWltListInqReply

	// 회원이 가진 지갑을 모두 가져옴
	dbWltInfo := db.Model(dbmlmafiawlt.MmbWlt{})
	dbWltInfo = dbWltInfo.Select(`
		blkchn_dv_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = blkchn_dv_cd) as blkchn_dv_nm,
		coin_tkn_cd,
		hold_coin_qnt
	`)
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mi.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	rows, err := dbWltInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Scan", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.MmbWltListInqReply{}
	}

	for rows.Next() {
		var wlt bmlmafiawlt.WltList

		scanErr := db.ScanRows(rows, &wlt)
		if scanErr != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->ScanRows")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.MmbWltListInqReply{}
		}

		dbComCdInfo := db.Select("com_cd_info.com_cd_nm as coin_tkn_nm, refn_value_1 as coin_tkn_img_url")
		dbComCdInfo = dbComCdInfo.Table("com_cd_info")
		dbComCdInfo = dbComCdInfo.Joins("JOIN com_cd_grp ON com_cd_grp.com_cd_grp_id = com_cd_info.com_cd_grp_id")
		dbComCdInfo = dbComCdInfo.Where("com_cd_info.use_yn = 'y' AND com_cd_grp.use_yn = 'y' AND com_cd_info.com_cd_grp_id = 'BC002' AND com_cd = ?", wlt.CoinTknCd)
		row := dbComCdInfo.Row()
		if err := row.Err(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Row")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.MmbWltListInqReply{}
		}

		err = row.Scan(&wlt.CoinTknNm, &wlt.CoinTknImgUrl)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Scan")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			// return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.MmbWltListInqReply{}
			// continue
		}

		ret.WltList = append(ret.WltList, wlt)
	}

	// null 방지 코드
	if ret.WltList == nil {
		ret.WltList = make([]bmlmafiawlt.WltList, 0)
	}

	return true, "", "", ret
}

// MmbWltDptwdlListInqReqInfo : 회원 지갑 입출금 목록 조회
// @Summary : 회원에 해당하는 지갑 입출금 목록을 가져온다
// @Description :
// @Param db *gorm.DB, mMmbWltDptwdlListInq *bmlmafiawlt.MmbWltDptwdlListInq
// @Return bool, string, string, string, bmlmafiawlt.MmbWltDptwdlListInqReply
func MmbWltDptwdlListInqReqInfo(db *gorm.DB, pMmbWltDptwdlListInq *bmlmafiawlt.MmbWltDptwdlListInq) (bool, string, string, bmlmafiawlt.MmbWltDptwdlListInqReply) {
	var ret bmlmafiawlt.MmbWltDptwdlListInqReply

	dbWltTrscInfo := db.Select("DATE_FORMAT(trmsdt, '%Y.%m.%d %T') as trmsdt, trsn_id, (SELECT com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL003' AND com_cd = trms_st_cd) as trms_st_nm")
	dbWltTrscInfo = dbWltTrscInfo.Table("mmb_wlt_trsc_info mwti")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN mmb_wlt mw ON mw.coin_tkn_cd = mwti.coin_tkn_cd and mw.wlt_addr = mwti.wdrw_wlt_addr or mw.wlt_addr = mwti.rcv_wlt_addr")
	dbWltTrscInfo = dbWltTrscInfo.Where("mwti.coin_tkn_cd = ? and mw.mmb_reg_id = (select mmb_reg_id from mmb_info where mmb_no = ?)", pMmbWltDptwdlListInq.CoinTknCd, pMmbWltDptwdlListInq.MmbNo)
	dbWltTrscInfo = dbWltTrscInfo.Scopes(utility.MblePaginate(int(pMmbWltDptwdlListInq.PageNo), int(pMmbWltDptwdlListInq.Pagerecnum), "trmsdt DESC"))

	if tx := dbWltTrscInfo.Scan(&ret.DptwdlList); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDptwdlListInqReqInfo-->Scan", "coin_token_code", pMmbWltDptwdlListInq.CoinTknCd, "member_number", pMmbWltDptwdlListInq.MmbNo)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900007, tx.Error.Error())
		return false, bcnmafiacommon.E000900007, bcnmafiacommon.E000900007Msg, bmlmafiawlt.MmbWltDptwdlListInqReply{}
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogInfo, "MmbWltDptwdlListInqReqInfo-->Scan result", "회원 지갑 입출금 목록 없음")
		return true, "", "", bmlmafiawlt.MmbWltDptwdlListInqReply{DptwdlList: make([]bmlmafiawlt.DptwdlList, 0)}
	}

	return true, "", "", ret
}

// KlayWdrw : 지갑 출금 요청 - Klay(코인)
// @Summary : 회원 지갑의 Klay(코인) 출금처리를 한다
// @Description :
// @Param db *gorm.DB, mWltWdrwReq *bmlmafiawlt.WltWdrwReq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.WltWdrwReqReply
func KlayWdrw(db *gorm.DB, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiawlt.WltWdrwReqReply) {
	var ret bmlmafiawlt.WltWdrwReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pWltWdrwReq.Pin_No)

	var (
		wltAddr, smctrtAddr, blkchnDvCd, targetRegId, bizWltRegId, extnStCd string
		targetCoinQnt                                                       decimal.Decimal
		holdCoinQnt                                                         decimal.Decimal
		wltRegSeq, extnTcnt                                                 int64
	)

	// 입금지갑 주소가 0x로 시작하는지 확인
	if !strings.HasPrefix(pWltWdrwReq.RcvWltAddr, "0x") {
		pWltWdrwReq.RcvWltAddr = "0x" + pWltWdrwReq.RcvWltAddr
	}

	// 수령주소가 회원이 가진 다른 메인넷의 지갑 주소인지 확인
	targetWltOk, errCd, errMsg := checkRcvWlt(db, pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	if !targetWltOk {
		return targetWltOk, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	smctrtSubquery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300006' AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd")
	targetSubQuery := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	targetSubQuery2 := db.Select("hold_coin_qnt").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	dbWltInfo := db.Select("wlt_addr, IFNULL((?), ''), mmb_wlt.blkchn_dv_cd, hold_coin_qnt, biz_wlt_reg_id, wlt_reg_seq, IFNULL((?), ''), IFNULL((?), 0), extn_wdrw_proc_st_cd, extn_wdrw_tcnt", smctrtSubquery, targetSubQuery, targetSubQuery2)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ? AND pin_no = ? AND coin_tkn_cd = ?", pWltWdrwReq.MmbNo, hashPinNo, pWltWdrwReq.CoinTknCd)
	row := dbWltInfo.Row()

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Row", "member_number", pWltWdrwReq.MmbNo, "coin_token_code", pWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송받을 대상의 정보
	err := row.Scan(&wltAddr, &smctrtAddr, &blkchnDvCd, &holdCoinQnt, &bizWltRegId, &wltRegSeq, &targetRegId, &targetCoinQnt, &extnStCd, &extnTcnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}
	wltAddr = "0x" + wltAddr

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, errMsg)
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하고자 하는 밸런스
	rcvCoinQnt, err := decimal.NewFromString(pWltWdrwReq.RcvCoinQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "receive_coin_quantity", pWltWdrwReq.RcvCoinQnt)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 예상 수수료
	trmsCommQnt, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송관련 작업전에 사전 통과되야할 조건들을 체크한다.
	isValid, errCd, errMsg, extnWdrwPlcy := checkValidBeforeTransfer(db, pWltWdrwReq.GoglOtimpCertNo, pMmbInfo.MmbRegId, pMmbInfo.GoglOtimpKy, rcvCoinQnt, trmsCommQnt, holdCoinQnt, extnStCd, extnTcnt, blkchnDvCd, pWltWdrwReq.CoinTknCd)
	if !isValid {
		return isValid, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하려는 금액이 정책상 최대 전송 가능 금액보다 큰 경우
	originExtnStCd := extnStCd
	if rcvCoinQnt.Cmp(extnWdrwPlcy.MaxWdrwPosbQnt) > 0 {
		extnStCd = "WL00500001" // 안전출금 대상으로 전환
	}

	var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo
	// 내부 회원간 전송
	if strings.Compare(targetRegId, "") != 0 {
		afterTransferQnt := holdCoinQnt.Sub(rcvCoinQnt)
		afterReceiveQnt := targetCoinQnt.Add(rcvCoinQnt)

		wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:    utility.MakeBizID("T", 5),
			BlkchnDvCd:   blkchnDvCd,
			CoinTknCd:    pWltWdrwReq.CoinTknCd,
			WltTrscDvCd:  "WL00700001",
			TrmsDvCd:     bcnmafiacommon.SendTypeCoin,
			TrmsStCd:     bcnmafiacommon.TxStatusS,
			WdrwMmbRegId: pMmbInfo.MmbRegId,
			WdrwWltAddr:  wltAddr[2:],
			RcvMmbRegId:  targetRegId,
			RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
			SmctrtAddr:   "",
			TrmsCoin:     rcvCoinQnt,
			TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
			TrsnId:       "",
			MmbRegId:     pMmbInfo.MmbRegId,
			WltTrscNo:    utility.MakeBizNumber("W", 19),
			WltRegSeq:    wltRegSeq,
			InoutDvCd:    "CM00600001",
			TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
		dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": afterTransferQnt,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateTransfer.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferQnt: ", afterTransferQnt, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 수령자)
		dbWltInfoUpdateReceiver := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", targetRegId, pWltWdrwReq.CoinTknCd, blkchnDvCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": afterReceiveQnt,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "afterReceiveQnt: ", afterReceiveQnt, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
		}
	} else {
		// 외부로 전송일 때
		// 회원의 외부 출금 처리 상태 코드 확인
		switch extnStCd {
		case "WL00500001":
			// 안전출금대상 - 관리자 승인시 출금

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pWltWdrwReq.CoinTknCd,
				WltTrscDvCd:  "WL00700001",
				TrmsDvCd:     bcnmafiacommon.SendTypeCoin,
				TrmsStCd:     "WL00300004", // 전송요청
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
				SmctrtAddr:   "",
				TrmsCoin:     rcvCoinQnt,
				TrmsCoinComm: trmsCommQnt, // 코인전송 수수료는 고정
				TrsnId:       "",
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			}

			// 회원 코인 지갑에 갱신될 밸런스 = 전송수량 + 수수료
			afterTransferCoin := holdCoinQnt.Sub(rcvCoinQnt).Sub(trmsCommQnt)

			// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": afterTransferCoin,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferCoin: ", afterTransferCoin, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

		case "WL00500002":

			// 업무지갑 가져옴 (현재는 임의로 첫 번째 업무지갑 가져옴)
			var bizWlt dbmlmafiacommon.BizWlt
			dbBizWltInfo := db.Select("bw.biz_wlt_reg_id, bw.wlt_addr, bw.wlt_psw, bw.hold_coin_qnt, bwt.hold_tkn_qnt")
			dbBizWltInfo = dbBizWltInfo.Table("biz_wlt bw")
			dbBizWltInfo = dbBizWltInfo.Joins("JOIN biz_wlt_tkn bwt ON bw.biz_wlt_reg_id = bwt.biz_wlt_reg_id")
			dbBizWltInfo = dbBizWltInfo.Where("use_yn = 'Y' AND bw.blkchn_dv_cd = ? AND bw.biz_wlt_reg_id = ?", blkchnDvCd, bizWltRegId)
			dbBizWltInfo = dbBizWltInfo.Scan(&bizWlt)
			if err := dbBizWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.Scan")
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 업무지갑을 찾을 수 없는 경우도 오류로 간주
			if dbBizWltInfo.RowsAffected == 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			bizWltAddr := "0x" + bizWlt.WltAddr
			keyPath := filepath.Join(blkchnDvCd, bizWltAddr, bizWltAddr+".json")

			// password 복호화
			password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->GetPassword", "bizWlt.WltPsw: ", bizWlt.WltPsw, "key: ", bcnmafiacommon.MWk)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 트랜잭션 수수료
			transferFee, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{
				Account:  bizWltAddr,
				To:       pWltWdrwReq.RcvWltAddr,
				RegID:    pMmbInfo.MmbRegId,
				Path:     keyPath,
				Value:    pWltWdrwReq.RcvCoinQnt,
				Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
				Password: password,
			}

			// 코인전송
			transKlayOk, errCd, errMsg, tx, coin := transferKlay(rcvCoinQnt, transferFee, bizWlt.HoldCoinQnt, sendCoinInfo, client)
			if !transKlayOk {
				return false, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 트랜잭션 상태 확인
			var (
				txStatus = bcnmafiacommon.TxStatusP
				receipt  *klaytnsdkbmlcommon.ReceiptNew
				hashStr  string
			)

			for i := 0; i < 3; i++ {
				time.Sleep(1 * time.Second)

				_, receipt, hashStr = blockchainsdkservice.CheckTxStatus(tx, client, &txStatus)

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pWltWdrwReq.CoinTknCd,
				WltTrscDvCd:  "WL00700001",
				TrmsDvCd:     bcnmafiacommon.SendTypeCoin,
				TrmsStCd:     txStatus,
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
				SmctrtAddr:   "",
				TrmsCoin:     coin,
				TrmsCoinComm: transferFee,
				TrsnId:       hashStr[2:],
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
				Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
			}

			// 전송자의 지갑에 업데이트할 코인혹은 토큰 보유수량
			updateSenderCoin := holdCoinQnt.Sub(rcvCoinQnt)

			switch txStatus {
			case bcnmafiacommon.TxStatusP:
				// 전송중일 때, 예측한 수수료만큼 임시 차감
				updateSenderCoin = updateSenderCoin.Sub(trmsCommQnt)

				hashString := hashStr
				utility.PrintLog(bcncommon.SystemLogInfo, "WltWdrwReqJob-->pending job", hashString+" is pending")

				rClient := utility.RedisInit()
				defer rClient.Close()

				redisValue := klaytnsdkbmlcommon.ValuesForBatch{
					WltRegSeq: wltRegSeq,
					Function:  "coinTransfer",
				}

				keyName := "K" + hashString

				if err := rClient.SetKey(keyName, redisValue, 0); err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", err.Error())
				}
			case bcnmafiacommon.TxStatusS:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				// 회원 지갑에서 실제 수수료 + 전송 수량만큼 차감
				updateSenderCoin = updateSenderCoin.Sub(trmsCoinComm)

				// 외부 출금 정책 테이블에 출금횟수 +1했을 때 외부 출금 처리 상태 코드결과 조회
				updateTcnt := extnTcnt + 1

				var updateExtnStCd string
				dbExtnPlcyInfo := db.Select("extn_wdrw_proc_st_cd")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", updateTcnt, blkchnDvCd, pWltWdrwReq.CoinTknCd)
				dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&updateExtnStCd)
				if err := dbExtnPlcyInfo.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbExtnPlcyInfo.Find")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				mmbWlt := dbmlmafiawlt.MmbWlt{
					ExtnWdrwTcnt: updateTcnt,
					Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
					Modifr:       sql.NullString{String: "", Valid: true},
				}

				// 기존 외부출금처리상태 코드는 변경될 코드가 다를 때만 업데이트
				if strings.Compare(originExtnStCd, updateExtnStCd) != 0 {
					mmbWlt.ExtnWdrwProcStCd = updateExtnStCd
					mmbWlt.ExtnWdrwProcStChgday = sql.NullTime{Time: srvrTime, Valid: true}
				}

				dbWltUpdates := db.Table("mmb_wlt")
				dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, blkchnDvCd, pWltWdrwReq.CoinTknCd)
				dbWltUpdates = dbWltUpdates.Updates(mmbWlt)
				if err := dbWltUpdates.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltUpdates.Updates", "mmbWlt: ", mmbWlt)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

			case bcnmafiacommon.TxStatusF:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				// 회원 지갑에서 실제 수수료 + 전송 수량만큼 차감
				updateSenderCoin = updateSenderCoin.Add(rcvCoinQnt).Sub(trmsCoinComm)
			}

			// 혹시라도 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
			if updateSenderCoin.Cmp(decimal.NewFromFloat(0)) == -1 {
				updateSenderCoin = decimal.Zero
			}

			// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": updateSenderCoin,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 체인상 코인 가져옴
			balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->GetBalance", "bizWltAddr: ", bizWltAddr)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			holdBalance := decimal.NewFromBigInt(balance, -18)

			// 업무 지갑에 보유코인수량 변경 반영
			dbWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, blkchnDvCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": holdBalance,
				"moddt":         srvrTime,
			})
			if err := dbWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "hold_coin_qnt: ", holdBalance)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}
		}
	}

	// 회원 지갑 거래 정보 생성
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Create", "wltTrscInfo: ", wltTrscInfo)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
		return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
	cdInfoRow := dbCdInfo.Row()

	if err := cdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRow")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	if err := cdInfoRow.Scan(&ret.TrmsStNm); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRowScan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}
	ret.TrmsStCd = wltTrscInfo.TrmsStCd

	return true, "", "", ret
}

// EthWdrw : 지갑 출금 요청 - Eth(코인)
// @Summary : 회원 지갑의 Eth(코인) 출금처리를 한다
// @Description :
// @Param db *gorm.DB, mWltWdrwReq *bmlmafiawlt.WltWdrwReq, client *ethclient.Client
// @Return bool, string, string, string, bmlmafiawlt.WltWdrwReqReply
func EthWdrw(db *gorm.DB, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client *ethclient.Client) (bool, string, string, bmlmafiawlt.WltWdrwReqReply) {
	var ret bmlmafiawlt.WltWdrwReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pWltWdrwReq.Pin_No)

	// 입금지갑 주소가 0x로 시작하는지 확인
	if !strings.HasPrefix(pWltWdrwReq.RcvWltAddr, "0x") {
		pWltWdrwReq.RcvWltAddr = "0x" + pWltWdrwReq.RcvWltAddr
	}

	// 수령주소가 회원이 가진 다른 메인넷의 지갑 주소인지 확인
	targetWltOk, errCd, errMsg := checkRcvWlt(db, pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	if !targetWltOk {
		return targetWltOk, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 입금대상자 정보 조회
	var targetInfo dbmlmafiawlt.MmbWlt
	dbRcvWltInfo := db.Select("mw.mmb_reg_id, mw.hold_coin_qnt")
	dbRcvWltInfo = dbRcvWltInfo.Table("mmb_wlt mw")
	dbRcvWltInfo = dbRcvWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbRcvWltInfo = dbRcvWltInfo.Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	dbRcvWltInfo = dbRcvWltInfo.Find(&targetInfo)
	if err := dbRcvWltInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbRcvWltInfo.Find", "rcv_wlt_addr", pWltWdrwReq.RcvWltAddr[2:], "coin_token_code", pWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 출금자 정보 조회
	var wdrwWltInfo dbmlmafiawlt.MmbWlt
	dbWltInfo := db.Select("wlt_addr, mmb_wlt.blkchn_dv_cd, hold_coin_qnt, biz_wlt_reg_id, wlt_reg_seq, extn_wdrw_proc_st_cd, extn_wdrw_tcnt")
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ? AND pin_no = ? AND coin_tkn_cd = ?", pWltWdrwReq.MmbNo, hashPinNo, pWltWdrwReq.CoinTknCd)
	dbWltInfo = dbWltInfo.Take(&wdrwWltInfo)
	if err := dbWltInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfo.Take", "member_number", pWltWdrwReq.MmbNo, "coin_token_code", pWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	wdrwWltInfo.WltAddr = "0x" + wdrwWltInfo.WltAddr

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, errMsg)
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하고자 하는 밸런스
	rcvCoinQnt, err := decimal.NewFromString(pWltWdrwReq.RcvCoinQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "receive_coin_quantity", pWltWdrwReq.RcvCoinQnt)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 예상 수수료
	trmsCommQnt, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송관련 작업전에 사전 통과되야할 조건들을 체크한다.
	isValid, errCd, errMsg, extnWdrwPlcy := checkValidBeforeTransfer(db, pWltWdrwReq.GoglOtimpCertNo, pMmbInfo.MmbRegId, pMmbInfo.GoglOtimpKy, rcvCoinQnt, trmsCommQnt, wdrwWltInfo.HoldCoinQnt, wdrwWltInfo.ExtnWdrwProcStCd, wdrwWltInfo.ExtnWdrwTcnt, wdrwWltInfo.BlkchnDvCd, pWltWdrwReq.CoinTknCd)
	if !isValid {
		return isValid, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하려는 금액이 정책상 최대 전송 가능 금액보다 큰 경우
	originExtnStCd := wdrwWltInfo.ExtnWdrwProcStCd
	if rcvCoinQnt.Cmp(extnWdrwPlcy.MaxWdrwPosbQnt) > 0 {
		wdrwWltInfo.ExtnWdrwProcStCd = "WL00500001" // 안전출금 대상으로 전환
	}

	var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo
	if strings.Compare(targetInfo.MmbRegId, "") != 0 {
		// 내부 회원간 전송
		ok, errCd, errMsg := transferToMember(db, srvrTime, pWltWdrwReq, &wltTrscInfo, wdrwWltInfo, pMmbInfo, targetInfo, rcvCoinQnt)
		if !ok {
			return ok, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
		}

	} else {
		// 외부로 전송일 때
		// 회원의 외부 출금 처리 상태 코드 확인
		switch wdrwWltInfo.ExtnWdrwProcStCd {
		case "WL00500001":
			//안전출금 - 관리자 승인시 출금
			ok, errCd, errMsg := safeTransferToMember(db, srvrTime, pWltWdrwReq, &wltTrscInfo, wdrwWltInfo, pMmbInfo, targetInfo, rcvCoinQnt, trmsCommQnt)
			if !ok {
				return ok, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
			}

		case "WL00500002":

			// 업무지갑 가져옴 (현재는 임의로 첫 번째 업무지갑 가져옴)
			var bizWlt dbmlmafiacommon.BizWlt
			dbBizWltInfo := db.Select("bw.biz_wlt_reg_id, bw.wlt_addr, bw.wlt_psw, bw.hold_coin_qnt, bwt.hold_tkn_qnt")
			dbBizWltInfo = dbBizWltInfo.Table("biz_wlt bw")
			dbBizWltInfo = dbBizWltInfo.Joins("JOIN biz_wlt_tkn bwt ON bw.biz_wlt_reg_id = bwt.biz_wlt_reg_id")
			dbBizWltInfo = dbBizWltInfo.Where("use_yn = 'Y' AND bw.blkchn_dv_cd = ? AND bw.biz_wlt_reg_id = ?", wdrwWltInfo.BlkchnDvCd, wdrwWltInfo.BizWltRegId)
			dbBizWltInfo = dbBizWltInfo.Scan(&bizWlt)
			if err := dbBizWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.Scan")
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 업무지갑을 찾을 수 없는 경우도 오류로 간주
			if dbBizWltInfo.RowsAffected == 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			bizWltAddr := "0x" + bizWlt.WltAddr
			keyPath := filepath.Join(wdrwWltInfo.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")

			// password 복호화
			password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->GetPassword", "bizWlt.WltPsw: ", bizWlt.WltPsw, "key: ", bcnmafiacommon.MWk)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 트랜잭션 수수료
			transferFee, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			sendCoinInfo := ethmodel.SendCoinInfo{
				Account:  bizWltAddr,
				To:       pWltWdrwReq.RcvWltAddr,
				RegID:    pMmbInfo.MmbRegId,
				Path:     keyPath,
				Value:    pWltWdrwReq.RcvCoinQnt,
				Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
				Password: password,
			}

			// 코인전송
			transEthOk, errCd, errMsg, tx, coin := transferEth(rcvCoinQnt, transferFee, bizWlt.HoldCoinQnt, sendCoinInfo, client)
			if !transEthOk {
				return false, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 트랜잭션 상태 확인
			var (
				txStatus = bcnmafiacommon.TxStatusP
				receipt  *klaytnsdkbmlcommon.ReceiptNew
				hashStr  string
			)

			for i := 0; i < 3; i++ {
				time.Sleep(1 * time.Second)

				_, receipt, hashStr = blockchainsdkservice.CheckTxStatus(tx, client, &txStatus)

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   wdrwWltInfo.BlkchnDvCd,
				CoinTknCd:    pWltWdrwReq.CoinTknCd,
				WltTrscDvCd:  "WL00700001",
				TrmsDvCd:     bcnmafiacommon.SendTypeCoin,
				TrmsStCd:     txStatus,
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wdrwWltInfo.WltAddr[2:],
				RcvMmbRegId:  targetInfo.MmbRegId,
				RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
				SmctrtAddr:   "",
				TrmsCoin:     coin,
				TrmsCoinComm: transferFee,
				TrsnId:       hashStr[2:],
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wdrwWltInfo.WltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
				Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
			}

			// 전송자의 지갑에 업데이트할 코인혹은 토큰 보유수량
			updateSenderCoin := wdrwWltInfo.HoldCoinQnt.Sub(rcvCoinQnt)

			switch txStatus {
			case bcnmafiacommon.TxStatusP:
				// 전송중일 때, 예측한 수수료만큼 임시 차감
				updateSenderCoin = updateSenderCoin.Sub(trmsCommQnt)

				hashString := hashStr
				utility.PrintLog(bcncommon.SystemLogInfo, "WltWdrwReqJob-->pending job", hashString+" is pending")

				rClient := utility.RedisInit()
				defer rClient.Close()

				redisValue := klaytnsdkbmlcommon.ValuesForBatch{
					WltRegSeq: wdrwWltInfo.WltRegSeq,
					Function:  "coinTransfer",
				}

				keyName := "E" + hashString

				if err := rClient.SetKey(keyName, redisValue, 0); err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", err.Error())
				}
			case bcnmafiacommon.TxStatusS:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				// 회원 지갑에서 실제 수수료 + 전송 수량만큼 차감
				updateSenderCoin = updateSenderCoin.Sub(trmsCoinComm)

				// 외부 출금 정책 테이블에 출금횟수 +1했을 때 외부 출금 처리 상태 코드결과 조회
				updateTcnt := wdrwWltInfo.ExtnWdrwTcnt + 1

				var updateExtnStCd string
				dbExtnPlcyInfo := db.Select("extn_wdrw_proc_st_cd")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", updateTcnt, wdrwWltInfo.BlkchnDvCd, pWltWdrwReq.CoinTknCd)
				dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&updateExtnStCd)
				if err := dbExtnPlcyInfo.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbExtnPlcyInfo.Find")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				mmbWlt := dbmlmafiawlt.MmbWlt{
					ExtnWdrwTcnt: updateTcnt,
					Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
					Modifr:       sql.NullString{String: "", Valid: true},
				}

				// 기존 외부출금처리상태 코드는 변경될 코드가 다를 때만 업데이트
				if strings.Compare(originExtnStCd, updateExtnStCd) != 0 {
					mmbWlt.ExtnWdrwProcStCd = updateExtnStCd
					mmbWlt.ExtnWdrwProcStChgday = sql.NullTime{Time: srvrTime, Valid: true}
				}

				dbWltUpdates := db.Table("mmb_wlt")
				dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, wdrwWltInfo.BlkchnDvCd, pWltWdrwReq.CoinTknCd)
				dbWltUpdates = dbWltUpdates.Updates(mmbWlt)
				if err := dbWltUpdates.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltUpdates.Updates", "mmbWlt: ", mmbWlt)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

			case bcnmafiacommon.TxStatusF:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				// 회원 지갑에서 실제 수수료 + 전송 수량만큼 차감
				updateSenderCoin = updateSenderCoin.Add(rcvCoinQnt).Sub(trmsCoinComm)
			}

			// 혹시라도 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
			if updateSenderCoin.Cmp(decimal.NewFromFloat(0)) == -1 {
				updateSenderCoin = decimal.Zero
			}

			// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": updateSenderCoin,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 체인상 코인 가져옴
			balance, err := client.BalanceAt(context.TODO(), ethcommon.HexToAddress(bizWltAddr), nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->BalanceAt", "bizWltAddr: ", bizWltAddr)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			holdBalance := decimal.NewFromBigInt(balance, -18)

			// 업무 지갑에 보유코인수량 변경 반영
			dbWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, wdrwWltInfo.BlkchnDvCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": holdBalance,
				"moddt":         srvrTime,
			})
			if err := dbWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "hold_coin_qnt: ", holdBalance)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}
		}
	}

	// 회원 지갑 거래 정보 생성
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Create", "wltTrscInfo: ", wltTrscInfo)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
		return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
	cdInfoRow := dbCdInfo.Row()

	if err := cdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRow")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	if err := cdInfoRow.Scan(&ret.TrmsStNm); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRowScan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}
	ret.TrmsStCd = wltTrscInfo.TrmsStCd

	return true, "", "", ret
}

// KlayMafiWdrw : 지갑 출금 요청 - Klay Mafi(토큰)
// @Summary : 회원 지갑의 Klay Mafi(토큰) 출금처리를 한다
// @Description :
// @Param db *gorm.DB, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.WltWdrwReqReply
func KlayMafiWdrw(db *gorm.DB, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiawlt.WltWdrwReqReply) {
	var ret bmlmafiawlt.WltWdrwReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pWltWdrwReq.Pin_No)

	var (
		wltAddr, smctrtAddr, blkchnDvCd, targetRegId, bizWltRegId, extnStCd string
		targetCoinQnt                                                       decimal.Decimal
		holdCoinQnt                                                         decimal.Decimal
		wltRegSeq, extnTcnt                                                 int64
	)

	// 입금지갑 주소가 0x로 시작하는지 확인
	if !strings.HasPrefix(pWltWdrwReq.RcvWltAddr, "0x") {
		pWltWdrwReq.RcvWltAddr = "0x" + pWltWdrwReq.RcvWltAddr
	}

	// 수령주소가 회원이 가진 다른 메인넷의 지갑 주소인지 확인
	targetWltOk, errCd, errMsg := checkRcvWlt(db, pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	if !targetWltOk {
		return targetWltOk, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	smctrtSubquery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300006' AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd")
	targetSubQuery := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	targetSubQuery2 := db.Select("hold_coin_qnt").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	dbWltInfo := db.Select("wlt_addr, IFNULL((?), ''), mmb_wlt.blkchn_dv_cd, hold_coin_qnt, biz_wlt_reg_id, wlt_reg_seq, IFNULL((?), ''), IFNULL((?), 0), extn_wdrw_proc_st_cd, extn_wdrw_tcnt", smctrtSubquery, targetSubQuery, targetSubQuery2)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ? AND pin_no = ? AND coin_tkn_cd = ?", pWltWdrwReq.MmbNo, hashPinNo, pWltWdrwReq.CoinTknCd)
	row := dbWltInfo.Row()

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Row", "member_number", pWltWdrwReq.MmbNo, "coin_token_code", pWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송받을 대상의 정보
	err := row.Scan(&wltAddr, &smctrtAddr, &blkchnDvCd, &holdCoinQnt, &bizWltRegId, &wltRegSeq, &targetRegId, &targetCoinQnt, &extnStCd, &extnTcnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}
	wltAddr = "0x" + wltAddr

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, errMsg)
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하고자 하는 밸런스
	rcvCoinQnt, err := decimal.NewFromString(pWltWdrwReq.RcvCoinQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "receive_coin_quantity", pWltWdrwReq.RcvCoinQnt)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 예상 수수료
	trmsCommQnt, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송관련 작업전에 사전 통과되야할 조건들을 체크한다.
	isValid, errCd, errMsg, extnWdrwPlcy := checkValidBeforeTransfer(db, pWltWdrwReq.GoglOtimpCertNo, pMmbInfo.MmbRegId, pMmbInfo.GoglOtimpKy, rcvCoinQnt, trmsCommQnt, holdCoinQnt, extnStCd, extnTcnt, blkchnDvCd, pWltWdrwReq.CoinTknCd)
	if !isValid {
		return isValid, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하려는 금액이 정책상 최대 전송 가능 금액보다 큰 경우
	originExtnStCd := extnStCd
	if rcvCoinQnt.Cmp(extnWdrwPlcy.MaxWdrwPosbQnt) > 0 {
		extnStCd = "WL00500001" // 안전출금 대상으로 전환
	}

	var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo
	// 내부 회원간 전송
	if strings.Compare(targetRegId, "") != 0 {
		afterTransferQnt := holdCoinQnt.Sub(rcvCoinQnt)
		afterReceiveQnt := targetCoinQnt.Add(rcvCoinQnt)

		wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:    utility.MakeBizID("T", 5),
			BlkchnDvCd:   blkchnDvCd,
			CoinTknCd:    pWltWdrwReq.CoinTknCd,
			WltTrscDvCd:  "WL00700001",
			TrmsDvCd:     bcnmafiacommon.SendTypeToken,
			TrmsStCd:     bcnmafiacommon.TxStatusS,
			WdrwMmbRegId: pMmbInfo.MmbRegId,
			WdrwWltAddr:  wltAddr[2:],
			RcvMmbRegId:  targetRegId,
			RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
			SmctrtAddr:   "",
			TrmsCoin:     rcvCoinQnt,
			TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
			TrsnId:       "",
			MmbRegId:     pMmbInfo.MmbRegId,
			WltTrscNo:    utility.MakeBizNumber("W", 19),
			WltRegSeq:    wltRegSeq,
			InoutDvCd:    "CM00600001",
			TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
		}

		// 회원 지갑에 보유토큰수량 변경 반영(토큰 전송자)
		dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": afterTransferQnt,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateTransfer.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferQnt: ", afterTransferQnt, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
		}

		// 회원 지갑에 보유토큰수량 변경 반영(토큰 수령자)
		dbWltInfoUpdateReceiver := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", targetRegId, pWltWdrwReq.CoinTknCd, blkchnDvCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": afterReceiveQnt,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "afterReceiveQnt: ", afterReceiveQnt, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
		}
	} else {
		// 외부로 전송일 때
		// 회원의 외부 출금 처리 상태 코드 확인
		switch extnStCd {
		case "WL00500001":
			// 안전출금대상 - 관리자 승인시 출금

			var afterTransferCoin decimal.Decimal
			dbCoinWltInfo := db.Select("hold_coin_qnt").Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknKlay).Take(&afterTransferCoin)
			if err := dbCoinWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbCoinWltInfo.Take", "mmb_reg_id: ", pMmbInfo.MmbRegId, "coin_tkn_cd: ", bcnmafiacommon.CoinTknKlay)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			afterTransferCoin = afterTransferCoin.Sub(trmsCommQnt) // 코인, 토큰 전송 시 수수료는 공통으로 선차감
			afterTransferTkn := holdCoinQnt.Sub(rcvCoinQnt)        // 토큰전송일 때 토큰 전송액만큼 차감

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pWltWdrwReq.CoinTknCd,
				WltTrscDvCd:  "WL00700001",
				TrmsDvCd:     bcnmafiacommon.SendTypeToken,
				TrmsStCd:     "WL00300004", // 전송요청
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
				SmctrtAddr:   smctrtAddr,
				TrmsCoin:     afterTransferTkn,
				TrmsCoinComm: trmsCommQnt, // 코인전송 수수료는 고정
				TrsnId:       "",
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			}

			// 코인지갑에 수수료 부족
			if afterTransferCoin.Cmp(decimal.NewFromFloat(0)) > 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->coin balance cmp", "afterTransferCoin: ", afterTransferCoin)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 회원 지갑에 보유토큰수량 변경 반영(전송자 토큰)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": afterTransferCoin,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferTkn: ", afterTransferTkn, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
			dbCoinWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknKlay).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": afterTransferCoin,
				"moddt":         srvrTime,
			})

			if err := dbCoinWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbCoinWltInfoUpdateTransfer UpdateColumns", "afterTransferCoin: ", afterTransferCoin, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

		case "WL00500002":
			// 바로출금가능

			// 업무지갑 가져옴 (현재는 임의로 첫 번째 업무지갑 가져옴)
			var bizWlt dbmlmafiacommon.BizWlt
			dbBizWltInfo := db.Select("bw.biz_wlt_reg_id, bw.wlt_addr, bw.wlt_psw, bw.hold_coin_qnt, bwt.hold_tkn_qnt")
			dbBizWltInfo = dbBizWltInfo.Table("biz_wlt bw")
			dbBizWltInfo = dbBizWltInfo.Joins("JOIN biz_wlt_tkn bwt ON bw.biz_wlt_reg_id = bwt.biz_wlt_reg_id")
			dbBizWltInfo = dbBizWltInfo.Where("use_yn = 'Y' AND bw.blkchn_dv_cd = ? AND bw.biz_wlt_reg_id = ?", blkchnDvCd, bizWltRegId)
			dbBizWltInfo = dbBizWltInfo.Scan(&bizWlt)
			if err := dbBizWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.Scan")
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 업무지갑을 찾을 수 없는 경우도 오류로 간주
			if dbBizWltInfo.RowsAffected == 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			bizWltAddr := "0x" + bizWlt.WltAddr
			keyPath := filepath.Join(blkchnDvCd, bizWltAddr, bizWltAddr+".json")

			// password 복호화
			password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->GetPassword", "bizWlt.WltPsw: ", bizWlt.WltPsw, "key: ", bcnmafiacommon.MWk)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 트랜잭션 수수료
			transferFee, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// Mafi
			execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
				Account:      bizWltAddr,
				To:           smctrtAddr,
				RegID:        pMmbInfo.MmbRegId,
				FuncName:     "transfer",
				Path:         keyPath,
				ContractType: "BC00300006",
				Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
				Password:     password,
			}

			// 토큰전송
			options := map[string]interface{}{
				"client":     client,
				"coinTknCd":  pWltWdrwReq.CoinTknCd,
				"rcvWltAddr": pWltWdrwReq.RcvWltAddr,
			}
			transKlayMafiOk, errCd, errMsg, tx, coin := transferEachTkn(rcvCoinQnt, transferFee, bizWlt.HoldTknQnt, execTxInfo, options)
			if !transKlayMafiOk {
				return false, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 트랜잭션 상태 확인
			var (
				txStatus = bcnmafiacommon.TxStatusP
				receipt  *klaytnsdkbmlcommon.ReceiptNew
				hashStr  string
			)

			for i := 0; i < 3; i++ {
				time.Sleep(1 * time.Second)

				_, receipt, hashStr = blockchainsdkservice.CheckTxStatus(tx, client, &txStatus)

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pWltWdrwReq.CoinTknCd,
				WltTrscDvCd:  "WL00700001",
				TrmsDvCd:     bcnmafiacommon.SendTypeToken,
				TrmsStCd:     txStatus,
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
				SmctrtAddr:   smctrtAddr,
				TrmsCoin:     coin,
				TrmsCoinComm: transferFee,
				TrsnId:       hashStr[2:],
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
				Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
			}

			var mmbCoinQnt decimal.Decimal
			dbCoinWltInfo := db.Select("hold_coin_qnt").Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknKlay).Take(&mmbCoinQnt)
			if err := dbCoinWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "mmb_reg_id: ", pMmbInfo.MmbRegId, "coin_tkn_cd: ", bcnmafiacommon.CoinTknKlay)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 전송자의 지갑에 업데이트할 토큰 보유수량
			updateSenderCoin := holdCoinQnt.Sub(rcvCoinQnt)

			switch txStatus {
			case bcnmafiacommon.TxStatusP:

				mmbCoinQnt = mmbCoinQnt.Sub(trmsCommQnt)

				hashString := hashStr
				utility.PrintLog(bcncommon.SystemLogInfo, "WltWdrwReqJob-->pending job", hashString+" is pending")

				rClient := utility.RedisInit()
				defer rClient.Close()

				redisValue := klaytnsdkbmlcommon.ValuesForBatch{
					WltRegSeq: wltRegSeq,
					Function:  "transfer",
				}

				keyName := "K" + hashString

				if err := rClient.SetKey(keyName, redisValue, 0); err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", err.Error())
				}
			case bcnmafiacommon.TxStatusS:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				mmbCoinQnt = mmbCoinQnt.Sub(trmsCoinComm)

				// 외부 출금 정책 테이블에 출금횟수 +1했을 때 외부 출금 처리 상태 코드결과 조회
				updateTcnt := extnTcnt + 1

				var updateExtnStCd string
				dbExtnPlcyInfo := db.Select("extn_wdrw_proc_st_cd")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", updateTcnt, blkchnDvCd, pWltWdrwReq.CoinTknCd)
				dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&updateExtnStCd)
				if err := dbExtnPlcyInfo.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbExtnPlcyInfo.Find")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				mmbWlt := dbmlmafiawlt.MmbWlt{
					ExtnWdrwTcnt: updateTcnt,
					Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
					Modifr:       sql.NullString{String: "", Valid: true},
				}

				// 기존 외부출금처리상태 코드는 변경될 코드가 다를 때만 업데이트
				if strings.Compare(originExtnStCd, updateExtnStCd) != 0 {
					mmbWlt.ExtnWdrwProcStCd = updateExtnStCd
					mmbWlt.ExtnWdrwProcStChgday = sql.NullTime{Time: srvrTime, Valid: true}
				}

				dbWltUpdates := db.Table("mmb_wlt")
				dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, blkchnDvCd, pWltWdrwReq.CoinTknCd)
				dbWltUpdates = dbWltUpdates.Updates(mmbWlt)
				if err := dbWltUpdates.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltUpdates.Updates", "mmbWlt: ", mmbWlt)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

			case bcnmafiacommon.TxStatusF:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				// 회원 코인 지갑에서 실제 전송수수료만큼 차감
				mmbCoinQnt = mmbCoinQnt.Sub(trmsCoinComm)
			}

			// 혹시라도 토큰 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
			if updateSenderCoin.Cmp(decimal.NewFromFloat(0)) == -1 {
				updateSenderCoin = decimal.Zero
			}

			// 회원 지갑에 보유토큰수량 변경 반영(토큰 전송자)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": updateSenderCoin,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 혹시라도 코인 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
			if mmbCoinQnt.Cmp(decimal.NewFromFloat(0)) == -1 {
				mmbCoinQnt = decimal.Zero
			}

			// 회원 지갑에 보유코인수량 변경 반영(토큰 전송자의 수수료)
			dbWltCoinUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknKlay).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": mmbCoinQnt,
				"moddt":         srvrTime,
			})

			if err := dbWltCoinUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltCoinUpdateTransfer UpdateColumns", "mmbCoinQnt: ", mmbCoinQnt, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			bizCoinUpdateMap := map[string]interface{}{
				"moddt": srvrTime,
			}

			bizTknUpdateMap := map[string]interface{}{
				"moddt": srvrTime,
			}

			balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
				Account: bizWltAddr,
				To:      smctrtAddr,
			}

			// 체인상 토큰 가져옴
			_, holdTknDec, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "BC00300006", 8, client)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", "balanceOfForm: ", balanceOfForm)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 체인상 코인 가져옴
			balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->GetBalance", "bizWltAddr: ", bizWltAddr)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 보유 코인 토큰
			holdBalance := decimal.NewFromBigInt(balance, -18)
			bizCoinUpdateMap["hold_coin_qnt"] = holdBalance
			bizTknUpdateMap["hold_tkn_qnt"] = holdTknDec

			// 업무 지갑 토큰에 보유토큰수량 반영
			dbWltInfoUpdateReceiver := db.Table("biz_wlt_tkn").Where("biz_wlt_reg_id = ? AND coin_tkn_cd = ? AND use_yn = 'Y'", bizWlt.BizWltRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(bizTknUpdateMap)
			if err := dbWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "bizTknUpdateMap: ", bizTknUpdateMap)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 업무 지갑에 보유코인수량 변경 반영
			dbCoinWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, blkchnDvCd).UpdateColumns(bizCoinUpdateMap)
			if err := dbCoinWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbCoinWltInfoUpdateReceiver UpdateColumns", "bizCoinUpdateMap: ", bizCoinUpdateMap)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}
		}
	}

	// 회원 지갑 거래 정보 생성
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Create", "wltTrscInfo: ", wltTrscInfo)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
		return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
	cdInfoRow := dbCdInfo.Row()

	if err := cdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRow")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	if err := cdInfoRow.Scan(&ret.TrmsStNm); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRowScan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}
	ret.TrmsStCd = wltTrscInfo.TrmsStCd

	return true, "", "", ret
}

// EthReapWdrw : 지갑 출금 요청 - Eth Reap(토큰)
// @Summary : 회원 지갑의 Eth Reap(토큰) 출금처리를 한다
// @Description :
// @Param db *gorm.DB, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client *ethclient.Client
// @Return bool, string, string, string, bmlmafiawlt.WltWdrwReqReply
func EthReapWdrw(db *gorm.DB, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client *ethclient.Client) (bool, string, string, bmlmafiawlt.WltWdrwReqReply) {
	var ret bmlmafiawlt.WltWdrwReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pWltWdrwReq.Pin_No)

	var (
		wltAddr, smctrtAddr, blkchnDvCd, targetRegId, bizWltRegId, extnStCd string
		targetCoinQnt                                                       decimal.Decimal
		holdCoinQnt                                                         decimal.Decimal
		wltRegSeq, extnTcnt                                                 int64
	)

	// 입금지갑 주소가 0x로 시작하는지 확인
	if !strings.HasPrefix(pWltWdrwReq.RcvWltAddr, "0x") {
		pWltWdrwReq.RcvWltAddr = "0x" + pWltWdrwReq.RcvWltAddr
	}

	// 수령주소가 회원이 가진 다른 메인넷의 지갑 주소인지 확인
	targetWltOk, errCd, errMsg := checkRcvWlt(db, pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	if !targetWltOk {
		return targetWltOk, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	smctrtSubquery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300007' AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd")
	targetSubQuery := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	targetSubQuery2 := db.Select("hold_coin_qnt").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	dbWltInfo := db.Select("wlt_addr, IFNULL((?), ''), mmb_wlt.blkchn_dv_cd, hold_coin_qnt, biz_wlt_reg_id, wlt_reg_seq, IFNULL((?), ''), IFNULL((?), 0), extn_wdrw_proc_st_cd, extn_wdrw_tcnt", smctrtSubquery, targetSubQuery, targetSubQuery2)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ? AND pin_no = ? AND coin_tkn_cd = ?", pWltWdrwReq.MmbNo, hashPinNo, pWltWdrwReq.CoinTknCd)
	row := dbWltInfo.Row()

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Row", "member_number", pWltWdrwReq.MmbNo, "coin_token_code", pWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송받을 대상의 정보
	err := row.Scan(&wltAddr, &smctrtAddr, &blkchnDvCd, &holdCoinQnt, &bizWltRegId, &wltRegSeq, &targetRegId, &targetCoinQnt, &extnStCd, &extnTcnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}
	wltAddr = "0x" + wltAddr

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, errMsg)
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하고자 하는 밸런스
	rcvCoinQnt, err := decimal.NewFromString(pWltWdrwReq.RcvCoinQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "receive_coin_quantity", pWltWdrwReq.RcvCoinQnt)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 예상 수수료
	trmsCommQnt, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송관련 작업전에 사전 통과되야할 조건들을 체크한다.
	isValid, errCd, errMsg, extnWdrwPlcy := checkValidBeforeTransfer(db, pWltWdrwReq.GoglOtimpCertNo, pMmbInfo.MmbRegId, pMmbInfo.GoglOtimpKy, rcvCoinQnt, trmsCommQnt, holdCoinQnt, extnStCd, extnTcnt, blkchnDvCd, pWltWdrwReq.CoinTknCd)
	if !isValid {
		return isValid, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하려는 금액이 정책상 최대 전송 가능 금액보다 큰 경우
	originExtnStCd := extnStCd
	if rcvCoinQnt.Cmp(extnWdrwPlcy.MaxWdrwPosbQnt) > 0 {
		extnStCd = "WL00500001" // 안전출금 대상으로 전환
	}

	var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo
	// 내부 회원간 전송
	if strings.Compare(targetRegId, "") != 0 {
		afterTransferQnt := holdCoinQnt.Sub(rcvCoinQnt)
		afterReceiveQnt := targetCoinQnt.Add(rcvCoinQnt)

		var trmsDvCd string
		if strings.Compare(pWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 || strings.Compare(pWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknEth) == 0 {
			trmsDvCd = bcnmafiacommon.SendTypeCoin // Coin
		} else if strings.Compare(pWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlayMafi) == 0 || strings.Compare(pWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknEthReap) == 0 {
			trmsDvCd = bcnmafiacommon.SendTypeToken // ERC20
		}

		wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:    utility.MakeBizID("T", 5),
			BlkchnDvCd:   blkchnDvCd,
			CoinTknCd:    pWltWdrwReq.CoinTknCd,
			WltTrscDvCd:  "WL00700001",
			TrmsDvCd:     trmsDvCd,
			TrmsStCd:     bcnmafiacommon.TxStatusS,
			WdrwMmbRegId: pMmbInfo.MmbRegId,
			WdrwWltAddr:  wltAddr[2:],
			RcvMmbRegId:  targetRegId,
			RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
			SmctrtAddr:   "",
			TrmsCoin:     rcvCoinQnt,
			TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
			TrsnId:       "",
			MmbRegId:     pMmbInfo.MmbRegId,
			WltTrscNo:    utility.MakeBizNumber("W", 19),
			WltRegSeq:    wltRegSeq,
			InoutDvCd:    "CM00600001",
			TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
		dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": afterTransferQnt,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateTransfer.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferQnt: ", afterTransferQnt, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 수령자)
		dbWltInfoUpdateReceiver := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", targetRegId, pWltWdrwReq.CoinTknCd, blkchnDvCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": afterReceiveQnt,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "afterReceiveQnt: ", afterReceiveQnt, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
		}
	} else {
		// 외부로 전송일 때
		// 회원의 외부 출금 처리 상태 코드 확인
		switch extnStCd {
		case "WL00500001":
			// 안전출금대상 - 관리자 승인시 출금

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pWltWdrwReq.CoinTknCd,
				WltTrscDvCd:  "WL00700001",
				TrmsStCd:     "WL00300004", // 전송요청
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
				TrmsCoinComm: trmsCommQnt, // 코인전송 수수료는 고정
				TrsnId:       "",
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			}

			var afterTransferCoin decimal.Decimal
			dbCoinWltInfo := db.Select("hold_coin_qnt").Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknKlay).Take(&afterTransferCoin)
			if err := dbCoinWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbCoinWltInfo.Take", "mmb_reg_id: ", pMmbInfo.MmbRegId, "coin_tkn_cd: ", bcnmafiacommon.CoinTknKlay)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			afterTransferCoin = afterTransferCoin.Sub(trmsCommQnt) // 코인, 토큰 전송 시 수수료는 공통으로 선차감
			afterTransferTkn := holdCoinQnt.Sub(rcvCoinQnt)        // 토큰전송일 때 토큰 전송액만큼 차감
			wltTrscInfo.TrmsDvCd = bcnmafiacommon.SendTypeToken    // ERC20
			wltTrscInfo.SmctrtAddr = smctrtAddr
			wltTrscInfo.TrmsCoin = afterTransferTkn

			// 코인지갑에 수수료 부족
			if afterTransferCoin.Cmp(decimal.NewFromFloat(0)) > 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->coin balance cmp", "afterTransferCoin: ", afterTransferCoin)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 회원 지갑에 보유토큰수량 변경 반영(전송자 토큰)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": afterTransferCoin,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferTkn: ", afterTransferTkn, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
			dbCoinWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknKlay).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": afterTransferCoin,
				"moddt":         srvrTime,
			})

			if err := dbCoinWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbCoinWltInfoUpdateTransfer UpdateColumns", "afterTransferCoin: ", afterTransferCoin, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

		case "WL00500002":
			// 바로출금가능

			// 업무지갑 가져옴 (현재는 임의로 첫 번째 업무지갑 가져옴)
			var bizWlt dbmlmafiacommon.BizWlt
			dbBizWltInfo := db.Select("bw.biz_wlt_reg_id, bw.wlt_addr, bw.wlt_psw, bw.hold_coin_qnt, bwt.hold_tkn_qnt")
			dbBizWltInfo = dbBizWltInfo.Table("biz_wlt bw")
			dbBizWltInfo = dbBizWltInfo.Joins("JOIN biz_wlt_tkn bwt ON bw.biz_wlt_reg_id = bwt.biz_wlt_reg_id")
			dbBizWltInfo = dbBizWltInfo.Where("use_yn = 'Y' AND bw.blkchn_dv_cd = ? AND bw.biz_wlt_reg_id = ?", blkchnDvCd, bizWltRegId)
			dbBizWltInfo = dbBizWltInfo.Scan(&bizWlt)
			if err := dbBizWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.Scan")
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 업무지갑을 찾을 수 없는 경우도 오류로 간주
			if dbBizWltInfo.RowsAffected == 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			bizWltAddr := "0x" + bizWlt.WltAddr
			keyPath := filepath.Join(blkchnDvCd, bizWltAddr, bizWltAddr+".json")

			// password 복호화
			password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->GetPassword", "bizWlt.WltPsw: ", bizWlt.WltPsw, "key: ", bcnmafiacommon.MWk)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 트랜잭션 수수료
			transferFee, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// Reap
			execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
				Account:      bizWltAddr,
				To:           smctrtAddr,
				RegID:        pMmbInfo.MmbRegId,
				FuncName:     "transfer",
				Path:         keyPath,
				ContractType: "BC00300007",
				Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
				Password:     password,
			}

			// 토큰전송
			options := map[string]interface{}{
				"client":     client,
				"coinTknCd":  pWltWdrwReq.CoinTknCd,
				"rcvWltAddr": pWltWdrwReq.RcvWltAddr,
			}
			transEthReapOk, errCd, errMsg, tx, coin := transferEachTkn(rcvCoinQnt, transferFee, bizWlt.HoldTknQnt, execTxInfo, options)
			if !transEthReapOk {
				return false, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 트랜잭션 상태 확인
			var (
				txStatus = bcnmafiacommon.TxStatusP
				receipt  *klaytnsdkbmlcommon.ReceiptNew
				hashStr  string
			)

			for i := 0; i < 3; i++ {
				time.Sleep(1 * time.Second)

				_, receipt, hashStr = blockchainsdkservice.CheckTxStatus(tx, client, &txStatus)

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pWltWdrwReq.CoinTknCd,
				WltTrscDvCd:  "WL00700001",
				TrmsDvCd:     bcnmafiacommon.SendTypeToken,
				TrmsStCd:     txStatus,
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
				SmctrtAddr:   smctrtAddr,
				TrmsCoin:     coin,
				TrmsCoinComm: transferFee,
				TrsnId:       hashStr[2:],
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
				Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
			}

			var mmbCoinQnt decimal.Decimal
			dbCoinWltInfo := db.Select("hold_coin_qnt").Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknEth).Take(&mmbCoinQnt)
			if err := dbCoinWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "mmb_reg_id: ", pMmbInfo.MmbRegId, "coin_tkn_cd: ", bcnmafiacommon.CoinTknEthReap)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 전송자의 지갑에 업데이트할 토큰 보유수량
			updateSenderCoin := holdCoinQnt.Sub(rcvCoinQnt)

			switch txStatus {
			case bcnmafiacommon.TxStatusP:

				mmbCoinQnt = mmbCoinQnt.Sub(trmsCommQnt)

				hashString := hashStr
				utility.PrintLog(bcncommon.SystemLogInfo, "WltWdrwReqJob-->pending job", hashString+" is pending")

				rClient := utility.RedisInit()
				defer rClient.Close()

				redisValue := klaytnsdkbmlcommon.ValuesForBatch{
					WltRegSeq: wltRegSeq,
					Function:  "transfer",
				}

				keyName := "E" + hashString

				if err := rClient.SetKey(keyName, redisValue, 0); err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", err.Error())
				}
			case bcnmafiacommon.TxStatusS:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				mmbCoinQnt = mmbCoinQnt.Sub(trmsCoinComm)

				// 외부 출금 정책 테이블에 출금횟수 +1했을 때 외부 출금 처리 상태 코드결과 조회
				updateTcnt := extnTcnt + 1

				var updateExtnStCd string
				dbExtnPlcyInfo := db.Select("extn_wdrw_proc_st_cd")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", updateTcnt, blkchnDvCd, pWltWdrwReq.CoinTknCd)
				dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&updateExtnStCd)
				if err := dbExtnPlcyInfo.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbExtnPlcyInfo.Find")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				mmbWlt := dbmlmafiawlt.MmbWlt{
					ExtnWdrwTcnt: updateTcnt,
					Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
					Modifr:       sql.NullString{String: "", Valid: true},
				}

				// 기존 외부출금처리상태 코드는 변경될 코드가 다를 때만 업데이트
				if strings.Compare(originExtnStCd, updateExtnStCd) != 0 {
					mmbWlt.ExtnWdrwProcStCd = updateExtnStCd
					mmbWlt.ExtnWdrwProcStChgday = sql.NullTime{Time: srvrTime, Valid: true}
				}

				dbWltUpdates := db.Table("mmb_wlt")
				dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, blkchnDvCd, pWltWdrwReq.CoinTknCd)
				dbWltUpdates = dbWltUpdates.Updates(mmbWlt)
				if err := dbWltUpdates.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltUpdates.Updates", "mmbWlt: ", mmbWlt)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

			case bcnmafiacommon.TxStatusF:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				// 회원 코인 지갑에서 실제 전송수수료만큼 차감
				mmbCoinQnt = mmbCoinQnt.Sub(trmsCoinComm)
			}

			// 혹시라도 토큰 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
			if updateSenderCoin.Cmp(decimal.NewFromFloat(0)) == -1 {
				updateSenderCoin = decimal.Zero
			}

			// 회원 지갑에 보유토큰수량 변경 반영(토큰 전송자)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": updateSenderCoin,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 혹시라도 코인 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
			if mmbCoinQnt.Cmp(decimal.NewFromFloat(0)) == -1 {
				mmbCoinQnt = decimal.Zero
			}

			// 회원 지갑에 보유코인수량 변경 반영(토큰 전송자의 수수료)
			dbWltCoinUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknEth).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": mmbCoinQnt,
				"moddt":         srvrTime,
			})

			if err := dbWltCoinUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltCoinUpdateTransfer UpdateColumns", "mmbCoinQnt: ", mmbCoinQnt, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			bizCoinUpdateMap := map[string]interface{}{
				"moddt": srvrTime,
			}

			bizTknUpdateMap := map[string]interface{}{
				"moddt": srvrTime,
			}

			// 립체인 클라이언트 생성
			from := ethcommon.HexToAddress(bizWltAddr)
			reapChainClient, err := reapchain.NewReapchain(ethcommon.HexToAddress(smctrtAddr), client)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewReapchain", "smctrtAddr: ", smctrtAddr)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 체인상 토큰 가져옴
			holdTkn, err := reapChainClient.BalanceOf(nil, from)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->BalanceOf", "from: ", from.String())
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			_holdTkn := decimal.NewFromBigInt(holdTkn, -18)

			// 체인상 코인 가져옴
			balance, err := client.BalanceAt(context.TODO(), ethcommon.HexToAddress(bizWltAddr), nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->BalanceAt", "bizWltAddr: ", bizWltAddr)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 보유 코인 토큰
			holdBalance := decimal.NewFromBigInt(balance, -18)
			bizCoinUpdateMap["hold_coin_qnt"] = holdBalance
			bizTknUpdateMap["hold_tkn_qnt"] = _holdTkn

			// 업무 지갑 토큰에 보유토큰수량 반영
			dbWltInfoUpdateReceiver := db.Table("biz_wlt_tkn").Where("biz_wlt_reg_id = ? AND coin_tkn_cd = ? AND use_yn = 'Y'", bizWlt.BizWltRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(bizTknUpdateMap)
			if err := dbWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "bizTknUpdateMap: ", bizTknUpdateMap)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 업무 지갑에 보유코인수량 변경 반영
			dbCoinWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, blkchnDvCd).UpdateColumns(bizCoinUpdateMap)
			if err := dbCoinWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbCoinWltInfoUpdateReceiver UpdateColumns", "bizCoinUpdateMap: ", bizCoinUpdateMap)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}
		}
	}

	// 회원 지갑 거래 정보 생성
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Create", "wltTrscInfo: ", wltTrscInfo)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
		return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
	cdInfoRow := dbCdInfo.Row()

	if err := cdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRow")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	if err := cdInfoRow.Scan(&ret.TrmsStNm); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRowScan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}
	ret.TrmsStCd = wltTrscInfo.TrmsStCd

	return true, "", "", ret
}

// WltWdrwReqJob : Klaytn 지갑 출금 요청
// @Summary : 회원 Klaytn 지갑의 출금처리를 한다
// @Description :
// @Param db *gorm.DB, mWltWdrwReq *bmlmafiawlt.WltWdrwReq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.WltWdrwReqReply
func WltWdrwReqJob(db *gorm.DB, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client, ethsdk *ethclient.Client) (bool, string, string, bmlmafiawlt.WltWdrwReqReply) {
	var ret bmlmafiawlt.WltWdrwReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pWltWdrwReq.Pin_No)

	var (
		wltAddr, smctrtAddr, blkchnDvCd, targetRegId, bizWltRegId, extnStCd string
		targetCoinQnt                                                       decimal.Decimal
		holdCoinQnt                                                         decimal.Decimal
		wltRegSeq, extnTcnt                                                 int64
	)

	// 입금지갑 주소가 0x로 시작하는지 확인
	if !strings.HasPrefix(pWltWdrwReq.RcvWltAddr, "0x") {
		pWltWdrwReq.RcvWltAddr = "0x" + pWltWdrwReq.RcvWltAddr
	}

	// 수령주소가 회원이 가진 다른 메인넷의 지갑 주소인지 확인
	targetWltOk, errCd, errMsg := checkRcvWlt(db, pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	if !targetWltOk {
		return targetWltOk, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	var smctrtSubquery *gorm.DB
	switch pWltWdrwReq.CoinTknCd {
	case bcnmafiacommon.CoinTknKlay, bcnmafiacommon.CoinTknKlayMafi:
		smctrtSubquery = db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300006' AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd")
	case bcnmafiacommon.CoinTknEth, bcnmafiacommon.CoinTknEthReap:
		smctrtSubquery = db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300007' AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd")
	}

	targetSubQuery := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	targetSubQuery2 := db.Select("hold_coin_qnt").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	dbWltInfo := db.Select("wlt_addr, IFNULL((?), ''), mmb_wlt.blkchn_dv_cd, hold_coin_qnt, biz_wlt_reg_id, wlt_reg_seq, IFNULL((?), ''), IFNULL((?), 0), extn_wdrw_proc_st_cd, extn_wdrw_tcnt", smctrtSubquery, targetSubQuery, targetSubQuery2)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ? AND pin_no = ? AND coin_tkn_cd = ?", pWltWdrwReq.MmbNo, hashPinNo, pWltWdrwReq.CoinTknCd)
	row := dbWltInfo.Row()

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Row", "member_number", pWltWdrwReq.MmbNo, "coin_token_code", pWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송받을 대상의 정보
	err := row.Scan(&wltAddr, &smctrtAddr, &blkchnDvCd, &holdCoinQnt, &bizWltRegId, &wltRegSeq, &targetRegId, &targetCoinQnt, &extnStCd, &extnTcnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}
	wltAddr = "0x" + wltAddr

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, errMsg)
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하고자 하는 밸런스
	rcvCoinQnt, err := decimal.NewFromString(pWltWdrwReq.RcvCoinQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "receive_coin_quantity", pWltWdrwReq.RcvCoinQnt)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 예상 수수료
	trmsCommQnt, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송관련 작업전에 사전 통과되야할 조건들을 체크한다.
	isValid, errCd, errMsg, extnWdrwPlcy := checkValidBeforeTransfer(db, pWltWdrwReq.GoglOtimpCertNo, pMmbInfo.MmbRegId, pMmbInfo.GoglOtimpKy, rcvCoinQnt, trmsCommQnt, holdCoinQnt, extnStCd, extnTcnt, blkchnDvCd, pWltWdrwReq.CoinTknCd)
	if !isValid {
		return isValid, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하려는 금액이 정책상 최대 전송 가능 금액보다 큰 경우
	originExtnStCd := extnStCd
	if rcvCoinQnt.Cmp(extnWdrwPlcy.MaxWdrwPosbQnt) > 0 {
		extnStCd = "WL00500001" // 안전출금 대상으로 전환
	}

	var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo
	// 내부 회원간 전송
	if strings.Compare(targetRegId, "") != 0 {
		afterTransferQnt := holdCoinQnt.Sub(rcvCoinQnt)
		afterReceiveQnt := targetCoinQnt.Add(rcvCoinQnt)

		var trmsDvCd string
		if strings.Compare(pWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 || strings.Compare(pWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknEth) == 0 {
			trmsDvCd = bcnmafiacommon.SendTypeCoin // Coin
		} else if strings.Compare(pWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlayMafi) == 0 || strings.Compare(pWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknEthReap) == 0 {
			trmsDvCd = bcnmafiacommon.SendTypeToken // ERC20
		}

		wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:    utility.MakeBizID("T", 5),
			BlkchnDvCd:   blkchnDvCd,
			CoinTknCd:    pWltWdrwReq.CoinTknCd,
			WltTrscDvCd:  "WL00700001",
			TrmsDvCd:     trmsDvCd,
			TrmsStCd:     bcnmafiacommon.TxStatusS,
			WdrwMmbRegId: pMmbInfo.MmbRegId,
			WdrwWltAddr:  wltAddr[2:],
			RcvMmbRegId:  targetRegId,
			RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
			SmctrtAddr:   "",
			TrmsCoin:     rcvCoinQnt,
			TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
			TrsnId:       "",
			MmbRegId:     pMmbInfo.MmbRegId,
			WltTrscNo:    utility.MakeBizNumber("W", 19),
			WltRegSeq:    wltRegSeq,
			InoutDvCd:    "CM00600001",
			TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
		dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": afterTransferQnt,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateTransfer.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferQnt: ", afterTransferQnt, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 수령자)
		dbWltInfoUpdateReceiver := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", targetRegId, pWltWdrwReq.CoinTknCd, blkchnDvCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": afterReceiveQnt,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "afterReceiveQnt: ", afterReceiveQnt, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
		}
	} else {
		// 외부로 전송일 때
		// 회원의 외부 출금 처리 상태 코드 확인
		switch extnStCd {
		case "WL00500001":
			// 안전출금대상 - 관리자 승인시 출금

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pWltWdrwReq.CoinTknCd,
				WltTrscDvCd:  "WL00700001",
				TrmsStCd:     "WL00300004", // 전송요청
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
				TrmsCoinComm: trmsCommQnt, // 코인전송 수수료는 고정
				TrsnId:       "",
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			}

			var (
				afterTransferCoin = holdCoinQnt.Sub(trmsCommQnt) // 코인, 토큰 전송 시 수수료는 공통으로 선차감
				afterTransferTkn  decimal.Decimal
			)
			switch pWltWdrwReq.CoinTknCd {
			case bcnmafiacommon.CoinTknKlay, bcnmafiacommon.CoinTknEth:
				afterTransferCoin = afterTransferCoin.Sub(rcvCoinQnt) // 코인전송일 때 코인 전송액만큼 차감
				wltTrscInfo.TrmsDvCd = bcnmafiacommon.SendTypeCoin    // Coin
				wltTrscInfo.SmctrtAddr = ""
				wltTrscInfo.TrmsCoin = afterTransferCoin

			case bcnmafiacommon.CoinTknKlayMafi, bcnmafiacommon.CoinTknEthReap:
				afterTransferTkn = afterTransferTkn.Sub(rcvCoinQnt) // 토큰전송일 때 토큰 전송액만큼 차감
				wltTrscInfo.TrmsDvCd = bcnmafiacommon.SendTypeToken // ERC20
				wltTrscInfo.SmctrtAddr = smctrtAddr
				wltTrscInfo.TrmsCoin = afterTransferTkn

				// 회원 지갑에 보유토큰수량 변경 반영(전송자 토큰)
				dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
					"hold_coin_qnt": afterTransferCoin,
					"moddt":         srvrTime,
				})

				if err := dbWltInfoUpdateTransfer.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferTkn: ", afterTransferTkn, "srvrTime: ", srvrTime)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}
			}

			var coinCd string
			switch blkchnDvCd {
			case bcnmafiacommon.ChainKlaytn:
				coinCd = bcnmafiacommon.CoinTknKlay
			case bcnmafiacommon.ChainEthereum:
				coinCd = bcnmafiacommon.CoinTknEth
			}

			// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, coinCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": afterTransferCoin,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferCoin: ", afterTransferCoin, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

		case "WL00500002":
			// 바로출금가능
			/*
				외부로 전송

				해당 api에서 실제 코인 혹은 토큰은 업무 지갑에서 나가야함

				1. 업무지갑 가져옴
				2. 토큰전송인지 코인전송인지 확인
				2-1. 코인전송일 때 다음과 같은 순서로 체크
					1) 체인에 실제 밸런스 확인(트랜잭션 수수료 + 전송 금액)
					2) 업무지갑 테이블에 밸런스 확인
					3) 코인전송
				2-2. 토큰전송일 때 다음과 같은 순서로 체크
					1) 체인에 트랜잭션 수수료로 지불할 실제 밸런스 보유 확인
					2) 컨트랙트에 실제 토큰 밸런스 확인
					3) 업무지갑 테이블에 토큰 밸런스 확인
					4) 토큰전송
			*/

			// 업무지갑 가져옴 (현재는 임의로 첫 번째 업무지갑 가져옴)
			var bizWlt dbmlmafiacommon.BizWlt
			dbBizWltInfo := db.Select("bw.biz_wlt_reg_id, bw.wlt_addr, bw.wlt_psw, bw.hold_coin_qnt, bwt.hold_tkn_qnt")
			dbBizWltInfo = dbBizWltInfo.Table("biz_wlt bw")
			dbBizWltInfo = dbBizWltInfo.Joins("JOIN biz_wlt_tkn bwt ON bw.biz_wlt_reg_id = bwt.biz_wlt_reg_id")
			dbBizWltInfo = dbBizWltInfo.Where("use_yn = 'Y' AND bw.blkchn_dv_cd = ? AND bw.biz_wlt_reg_id = ?", blkchnDvCd, bizWltRegId)
			dbBizWltInfo = dbBizWltInfo.Scan(&bizWlt)
			if err := dbBizWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.Scan")
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 업무지갑을 찾을 수 없는 경우도 오류로 간주
			if dbBizWltInfo.RowsAffected == 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			bizWltAddr := "0x" + bizWlt.WltAddr
			keyPath := filepath.Join(blkchnDvCd, bizWltAddr, bizWltAddr+".json")

			// password 복호화
			password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->GetPassword", "bizWlt.WltPsw: ", bizWlt.WltPsw, "key: ", bcnmafiacommon.MWk)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// // 업무지갑에서 보유한 밸런스
			// BizHoldCoinQntFloat := bizWlt.HoldCoinQnt.BigFloat()

			// 트랜잭션 수수료
			transferFee, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			var tx interface{}
			var coin decimal.Decimal
			var trmsDvCd, funcName string
			// 코인인지 토큰인지에 따라서 작업 분기
			switch pWltWdrwReq.CoinTknCd {
			case bcnmafiacommon.CoinTknEth:
				funcName = "coinTransfer"
				smctrtAddr = ""
				trmsDvCd = bcnmafiacommon.SendTypeCoin
				sendCoinInfo := ethmodel.SendCoinInfo{
					Account:  bizWltAddr,
					To:       pWltWdrwReq.RcvWltAddr,
					RegID:    pMmbInfo.MmbRegId,
					Path:     keyPath,
					Value:    pWltWdrwReq.RcvCoinQnt,
					Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
					Password: password,
				}

				// 코인전송
				var transEthOk bool
				transEthOk, errCd, errMsg, tx, coin = transferEth(rcvCoinQnt, transferFee, bizWlt.HoldCoinQnt, sendCoinInfo, ethsdk)
				if !transEthOk {
					return false, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
				}

			case bcnmafiacommon.CoinTknKlay:

				funcName = "coinTransfer"
				smctrtAddr = ""
				trmsDvCd = bcnmafiacommon.SendTypeCoin
				sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{
					Account:  bizWltAddr,
					To:       pWltWdrwReq.RcvWltAddr,
					RegID:    pMmbInfo.MmbRegId,
					Path:     keyPath,
					Value:    pWltWdrwReq.RcvCoinQnt,
					Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
					Password: password,
				}

				// 코인전송
				var transKlayOk bool
				transKlayOk, errCd, errMsg, tx, coin = transferKlay(rcvCoinQnt, transferFee, bizWlt.HoldCoinQnt, sendCoinInfo, client)
				if !transKlayOk {
					return false, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
				}

			case bcnmafiacommon.CoinTknKlayMafi:

				// Mafi
				funcName = "transfer"
				trmsDvCd = bcnmafiacommon.SendTypeToken
				execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
					Account:      bizWltAddr,
					To:           smctrtAddr,
					RegID:        pMmbInfo.MmbRegId,
					FuncName:     "transfer",
					Path:         keyPath,
					ContractType: "BC00300006",
					Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
					Password:     password,
				}

				// 토큰전송
				var transKlayMafiOk bool
				options := map[string]interface{}{
					"client":     client,
					"coinTknCd":  pWltWdrwReq.CoinTknCd,
					"rcvWltAddr": pWltWdrwReq.RcvWltAddr,
				}
				transKlayMafiOk, errCd, errMsg, tx, coin = transferEachTkn(rcvCoinQnt, transferFee, bizWlt.HoldTknQnt, execTxInfo, options)
				if !transKlayMafiOk {
					return false, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
				}

			case bcnmafiacommon.CoinTknEthReap:

				funcName = "transfer"
				trmsDvCd = bcnmafiacommon.SendTypeToken
				execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
					Account:      bizWltAddr,
					To:           smctrtAddr,
					RegID:        pMmbInfo.MmbRegId,
					FuncName:     "transfer",
					Path:         keyPath,
					ContractType: "BC00300007",
					Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
					Password:     password,
				}

				// 토큰전송
				var transEthReapOk bool
				options := map[string]interface{}{
					"client":     ethsdk,
					"coinTknCd":  pWltWdrwReq.CoinTknCd,
					"rcvWltAddr": pWltWdrwReq.RcvWltAddr,
				}
				transEthReapOk, errCd, errMsg, tx, coin = transferEachTkn(rcvCoinQnt, transferFee, bizWlt.HoldTknQnt, execTxInfo, options)
				if !transEthReapOk {
					return false, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
				}
			}

			// 트랜잭션 상태 확인
			var (
				txStatus = bcnmafiacommon.TxStatusP
				receipt  *klaytnsdkbmlcommon.ReceiptNew
				hashStr  string
			)

			for i := 0; i < 3; i++ {
				time.Sleep(1 * time.Second)

				switch blkchnDvCd {
				case bcnmafiacommon.ChainEthereum:
					_, receipt, hashStr = blockchainsdkservice.CheckTxStatus(tx, ethsdk, &txStatus)
				case bcnmafiacommon.ChainKlaytn:
					_, receipt, hashStr = blockchainsdkservice.CheckTxStatus(tx, client, &txStatus)
				}

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pWltWdrwReq.CoinTknCd,
				WltTrscDvCd:  "WL00700001",
				TrmsDvCd:     trmsDvCd,
				TrmsStCd:     txStatus,
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
				SmctrtAddr:   smctrtAddr,
				TrmsCoin:     coin,
				TrmsCoinComm: transferFee,
				TrsnId:       hashStr[2:],
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
				Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
			}

			switch pWltWdrwReq.CoinTknCd {
			case bcnmafiacommon.CoinTknEth, bcnmafiacommon.CoinTknKlay:
				// 전송자의 지갑에 업데이트할 코인혹은 토큰 보유수량
				updateSenderCoin := holdCoinQnt.Sub(rcvCoinQnt)

				switch txStatus {
				case bcnmafiacommon.TxStatusP:
					// 전송중일 때, 예측한 수수료만큼 임시 차감
					updateSenderCoin = updateSenderCoin.Sub(trmsCommQnt)

					hashString := hashStr
					utility.PrintLog(bcncommon.SystemLogInfo, "WltWdrwReqJob-->pending job", hashString+" is pending")

					rClient := utility.RedisInit()
					defer rClient.Close()

					redisValue := klaytnsdkbmlcommon.ValuesForBatch{
						WltRegSeq: wltRegSeq,
						Function:  funcName,
					}

					var keyName string
					switch blkchnDvCd {
					case bcnmafiacommon.ChainKlaytn:
						keyName = "K" + hashString
					case bcnmafiacommon.ChainEthereum:
						keyName = "E" + hashString
					}

					if err := rClient.SetKey(keyName, redisValue, 0); err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", err.Error())
					}
				case bcnmafiacommon.TxStatusS:
					// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
					realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
					trmsCoinComm, err := decimal.NewFromString(realTxFee)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
					}

					wltTrscInfo.TrmsCoinComm = trmsCoinComm

					// 회원 지갑에서 실제 수수료 + 전송 수량만큼 차감
					updateSenderCoin = updateSenderCoin.Sub(trmsCoinComm)

					// 외부 출금 정책 테이블에 출금횟수 +1했을 때 외부 출금 처리 상태 코드결과 조회
					updateTcnt := extnTcnt + 1

					var updateExtnStCd string
					dbExtnPlcyInfo := db.Select("extn_wdrw_proc_st_cd")
					dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
					dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", updateTcnt, blkchnDvCd, pWltWdrwReq.CoinTknCd)
					dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&updateExtnStCd)
					if err := dbExtnPlcyInfo.Error; err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbExtnPlcyInfo.Find")
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
					}

					mmbWlt := dbmlmafiawlt.MmbWlt{
						ExtnWdrwTcnt: updateTcnt,
						Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
						Modifr:       sql.NullString{String: "", Valid: true},
					}

					// 기존 외부출금처리상태 코드는 변경될 코드가 다를 때만 업데이트
					if strings.Compare(originExtnStCd, updateExtnStCd) != 0 {
						mmbWlt.ExtnWdrwProcStCd = updateExtnStCd
						mmbWlt.ExtnWdrwProcStChgday = sql.NullTime{Time: srvrTime, Valid: true}
					}

					dbWltUpdates := db.Table("mmb_wlt")
					dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, blkchnDvCd, pWltWdrwReq.CoinTknCd)
					dbWltUpdates = dbWltUpdates.Updates(mmbWlt)
					if err := dbWltUpdates.Error; err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltUpdates.Updates", "mmbWlt: ", mmbWlt)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
					}

				case bcnmafiacommon.TxStatusF:
					// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
					realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
					trmsCoinComm, err := decimal.NewFromString(realTxFee)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
					}

					wltTrscInfo.TrmsCoinComm = trmsCoinComm

					// 회원 지갑에서 실제 수수료 + 전송 수량만큼 차감
					updateSenderCoin = updateSenderCoin.Add(rcvCoinQnt).Sub(trmsCoinComm)
				}

				// 혹시라도 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
				if updateSenderCoin.Cmp(decimal.NewFromFloat(0)) == -1 {
					updateSenderCoin = decimal.Zero
				}

				// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
				dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
					"hold_coin_qnt": updateSenderCoin,
					"moddt":         srvrTime,
				})

				if err := dbWltInfoUpdateTransfer.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

			case bcnmafiacommon.CoinTknEthReap, bcnmafiacommon.CoinTknKlayMafi:

				var coinCd string
				switch blkchnDvCd {
				case bcnmafiacommon.ChainEthereum:
					coinCd = bcnmafiacommon.CoinTknEth
				case bcnmafiacommon.ChainKlaytn:
					coinCd = bcnmafiacommon.CoinTknKlay
				}

				var mmbCoinQnt decimal.Decimal
				dbCoinWltInfo := db.Select("hold_coin_qnt").Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, coinCd).Take(&mmbCoinQnt)
				if err := dbCoinWltInfo.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "mmb_reg_id: ", pMmbInfo.MmbRegId, "coinCd: ", coinCd)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				// 전송자의 지갑에 업데이트할 토큰 보유수량
				updateSenderCoin := holdCoinQnt.Sub(rcvCoinQnt)

				switch txStatus {
				case bcnmafiacommon.TxStatusP:

					mmbCoinQnt = mmbCoinQnt.Sub(trmsCommQnt)

					hashString := hashStr
					utility.PrintLog(bcncommon.SystemLogInfo, "WltWdrwReqJob-->pending job", hashString+" is pending")

					rClient := utility.RedisInit()
					defer rClient.Close()

					redisValue := klaytnsdkbmlcommon.ValuesForBatch{
						WltRegSeq: wltRegSeq,
						Function:  funcName,
					}

					var keyName string
					switch blkchnDvCd {
					case bcnmafiacommon.ChainKlaytn:
						keyName = "K" + hashString
					case bcnmafiacommon.ChainEthereum:
						keyName = "E" + hashString
					}

					if err := rClient.SetKey(keyName, redisValue, 0); err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", err.Error())
					}
				case bcnmafiacommon.TxStatusS:
					// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
					realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
					trmsCoinComm, err := decimal.NewFromString(realTxFee)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
					}

					wltTrscInfo.TrmsCoinComm = trmsCoinComm

					mmbCoinQnt = mmbCoinQnt.Sub(trmsCoinComm)

					// 외부 출금 정책 테이블에 출금횟수 +1했을 때 외부 출금 처리 상태 코드결과 조회
					updateTcnt := extnTcnt + 1

					var updateExtnStCd string
					dbExtnPlcyInfo := db.Select("extn_wdrw_proc_st_cd")
					dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
					dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", updateTcnt, blkchnDvCd, pWltWdrwReq.CoinTknCd)
					dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&updateExtnStCd)
					if err := dbExtnPlcyInfo.Error; err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbExtnPlcyInfo.Find")
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
					}

					mmbWlt := dbmlmafiawlt.MmbWlt{
						ExtnWdrwTcnt: updateTcnt,
						Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
						Modifr:       sql.NullString{String: "", Valid: true},
					}

					// 기존 외부출금처리상태 코드는 변경될 코드가 다를 때만 업데이트
					if strings.Compare(originExtnStCd, updateExtnStCd) != 0 {
						mmbWlt.ExtnWdrwProcStCd = updateExtnStCd
						mmbWlt.ExtnWdrwProcStChgday = sql.NullTime{Time: srvrTime, Valid: true}
					}

					dbWltUpdates := db.Table("mmb_wlt")
					dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, blkchnDvCd, pWltWdrwReq.CoinTknCd)
					dbWltUpdates = dbWltUpdates.Updates(mmbWlt)
					if err := dbWltUpdates.Error; err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltUpdates.Updates", "mmbWlt: ", mmbWlt)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
					}

				case bcnmafiacommon.TxStatusF:
					// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
					realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
					trmsCoinComm, err := decimal.NewFromString(realTxFee)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
					}

					wltTrscInfo.TrmsCoinComm = trmsCoinComm

					// 회원 코인 지갑에서 실제 전송수수료만큼 차감
					mmbCoinQnt = mmbCoinQnt.Sub(trmsCoinComm)
				}

				// 혹시라도 토큰 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
				if updateSenderCoin.Cmp(decimal.NewFromFloat(0)) == -1 {
					updateSenderCoin = decimal.Zero
				}

				// 회원 지갑에 보유토큰수량 변경 반영(토큰 전송자)
				dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
					"hold_coin_qnt": updateSenderCoin,
					"moddt":         srvrTime,
				})

				if err := dbWltInfoUpdateTransfer.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				// 혹시라도 코인 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
				if mmbCoinQnt.Cmp(decimal.NewFromFloat(0)) == -1 {
					mmbCoinQnt = decimal.Zero
				}

				// 회원 지갑에 보유코인수량 변경 반영(토큰 전송자의 수수료)
				dbWltCoinUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, coinCd).UpdateColumns(map[string]interface{}{
					"hold_coin_qnt": mmbCoinQnt,
					"moddt":         srvrTime,
				})

				if err := dbWltCoinUpdateTransfer.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltCoinUpdateTransfer UpdateColumns", "mmbCoinQnt: ", mmbCoinQnt, "srvrTime: ", srvrTime)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}
			}

			/*
				실제 체인상의 코인 혹은 토큰 밸런스 가져오는 프로세스
			*/
			bizCoinUpdateMap := map[string]interface{}{
				"moddt": srvrTime,
			}

			bizTknUpdateMap := map[string]interface{}{
				"moddt": srvrTime,
			}

			switch pWltWdrwReq.CoinTknCd {
			case bcnmafiacommon.CoinTknEth:
				// 체인상 코인 가져옴
				balance, err := ethsdk.BalanceAt(context.TODO(), ethcommon.HexToAddress(bizWltAddr), nil)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->BalanceAt", "bizWltAddr: ", bizWltAddr)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				holdBalance := decimal.NewFromBigInt(balance, -18)
				bizCoinUpdateMap["hold_coin_qnt"] = holdBalance

			case bcnmafiacommon.CoinTknKlay:
				// 체인상 코인 가져옴
				balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->GetBalance", "bizWltAddr: ", bizWltAddr)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				holdBalance := decimal.NewFromBigInt(balance, -18)
				bizCoinUpdateMap["hold_coin_qnt"] = holdBalance

			case bcnmafiacommon.CoinTknKlayMafi:
				balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
					Account: bizWltAddr,
					To:      smctrtAddr,
				}

				// 체인상 토큰 가져옴
				_, holdTknDec, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "BC00300006", 8, client)
				if strings.Compare(errMsg, "") != 0 {
					utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", "balanceOfForm: ", balanceOfForm)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				// 체인상 코인 가져옴
				balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->GetBalance", "bizWltAddr: ", bizWltAddr)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				// 보유 코인 토큰
				holdBalance := decimal.NewFromBigInt(balance, -18)
				bizCoinUpdateMap["hold_coin_qnt"] = holdBalance
				bizTknUpdateMap["hold_tkn_qnt"] = holdTknDec

			case bcnmafiacommon.CoinTknEthReap:
				// 립체인 클라이언트 생성
				from := ethcommon.HexToAddress(bizWltAddr)
				reapChainClient, err := reapchain.NewReapchain(ethcommon.HexToAddress(smctrtAddr), ethsdk)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewReapchain", "smctrtAddr: ", smctrtAddr)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				// 체인상 토큰 가져옴
				holdTkn, err := reapChainClient.BalanceOf(nil, from)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->BalanceOf", "from: ", from.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				_holdTkn := decimal.NewFromBigInt(holdTkn, -18)

				// 체인상 코인 가져옴
				balance, err := ethsdk.BalanceAt(context.TODO(), ethcommon.HexToAddress(bizWltAddr), nil)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->BalanceAt", "bizWltAddr: ", bizWltAddr)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				// 보유 코인 토큰
				holdBalance := decimal.NewFromBigInt(balance, -18)
				bizCoinUpdateMap["hold_coin_qnt"] = holdBalance
				bizTknUpdateMap["hold_tkn_qnt"] = _holdTkn
			}

			switch pWltWdrwReq.CoinTknCd {
			case bcnmafiacommon.CoinTknKlayMafi:
				// 업무 지갑 토큰에 보유토큰수량 반영
				dbWltInfoUpdateReceiver := db.Table("biz_wlt_tkn").Where("biz_wlt_reg_id = ? AND coin_tkn_cd = ? AND use_yn = 'Y'", bizWlt.BizWltRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(bizTknUpdateMap)
				if err := dbWltInfoUpdateReceiver.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "bizTknUpdateMap: ", bizTknUpdateMap)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

			case bcnmafiacommon.CoinTknEthReap:
				// 업무 지갑 토큰에 보유토큰수량 반영
				dbWltInfoUpdateReceiver := db.Table("biz_wlt_tkn").Where("biz_wlt_reg_id = ? AND coin_tkn_cd = ? AND use_yn = 'Y'", bizWlt.BizWltRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(bizTknUpdateMap)
				if err := dbWltInfoUpdateReceiver.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "bizTknUpdateMap: ", bizTknUpdateMap)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}
			}

			// 업무 지갑에 보유코인수량 변경 반영
			dbWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, blkchnDvCd).UpdateColumns(bizCoinUpdateMap)
			if err := dbWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "bizCoinUpdateMap: ", bizCoinUpdateMap)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}
		}
	}

	// 회원 지갑 거래 정보 생성
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Create", "wltTrscInfo: ", wltTrscInfo)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
		return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
	cdInfoRow := dbCdInfo.Row()

	if err := cdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRow")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	if err := cdInfoRow.Scan(&ret.TrmsStNm); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRowScan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}
	ret.TrmsStCd = wltTrscInfo.TrmsStCd

	return true, "", "", ret
}

// 실제 체인상에 보유중인 코인 확인
func IsEnoughRealCoins(account string, sendBalance *big.Float, client interface{}) bool {
	var (
		balance *big.Int
		err     error
	)

	switch client.(type) {
	case web3.Client:
		client := client.(web3.Client)
		balance, err = client.GetBalance(context.TODO(), account, nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealBalance-->GetBalance", err.Error())
			return false
		}

	case *ethclient.Client:
		client := client.(*ethclient.Client)
		balance, err = client.BalanceAt(context.TODO(), ethcommon.HexToAddress(account), nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealBalance-->GetBalance", err.Error())
			return false
		}
	}

	// 보유 밸런스
	holdBalance := new(big.Float)
	holdBalance.SetInt(balance)

	// 전송자가 가진 금액보다 (전송하려는 금액 + 수수료)가 더 큰 경우
	if sendBalance.Cmp(holdBalance) > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealBalance-->balance check", "가진 금액보다 전송하려는 금액이 더 많음")
		return false
	}

	return true
}

// 업무지갑에 충분한 코인 혹은 토큰이 있는지 확인
func IsEnoughCoinTkn(holdBalance *big.Float, sendBalance *big.Float) bool {

	if sendBalance.Cmp(holdBalance) > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "IsEnoughCoins-->balance check", "가진 금액보다 전송하려는 금액이 더 많음")
		return false
	}

	return true
}

func SendCoin2(sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, client web3.Client) (*web3.Transaction, decimal.Decimal, string) {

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
		utility.PrintLog(bcncommon.SystemLogInfo, "SendCoin2-->SendCoin")
	case 1:
		// EIP-1559
		sendCoinTx, errMsg = klaytnsdkservice.SendCoinNew(sendCoinInfo, sendBalance, client)
		utility.PrintLog(bcncommon.SystemLogInfo, "SendCoin2-->SendCoinNew")
	}

	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SendCoin2-->result", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}
	coin := decimal.RequireFromString(sendCoinInfo.Value)

	return sendCoinTx, coin, ""
}

// SendCoin 코인전송
func SendCoin(sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, client web3.Client) (*web3.Transaction, decimal.Decimal, string) {
	balance, err := client.GetBalance(context.Background(), sendCoinInfo.Account, nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SendCoin-->GetBalance", err.Error())
		return &web3.Transaction{}, decimal.Decimal{}, err.Error()
	}
	sendBalance := utility.FloatStrToBigInt(sendCoinInfo.Value)

	// 전송자가 가진 금액보다 전송하려는 금액이 더 큰 경우
	if sendBalance.Cmp(balance) > 0 {
		errMsg := "가진 금액보다 전송하려는 금액이 더 많음"
		utility.PrintLog(bcncommon.SystemLogError, "SendCoin-->balance check", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}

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
		utility.PrintLog(bcncommon.SystemLogInfo, "SendCoin-->SendCoin")
	case 1:
		// EIP-1559
		sendCoinTx, errMsg = klaytnsdkservice.SendCoinNew(sendCoinInfo, sendBalance, client)
		utility.PrintLog(bcncommon.SystemLogInfo, "SendCoin-->SendCoinNew")
	}

	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SendCoin-->result", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}
	coin := decimal.RequireFromString(sendCoinInfo.Value)

	return sendCoinTx, coin, ""
}

// 실제 체인상에 보유중인 코인 확인
func IsEnoughRealTokens(execTxInfo klaytnsdkbmlcommon.ExecTxInfo, smctrtAddr string, sendBalance *big.Int, client interface{}) bool {
	var holdTkn *big.Int

	switch client.(type) {
	case web3.Client:
		client := client.(web3.Client)
		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: execTxInfo.Account,
			To:      smctrtAddr,
		}

		holdTknKlay, _, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, execTxInfo.ContractType, 8, client)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", errMsg)
			return false
		}

		holdTkn = &holdTknKlay

	case *ethclient.Client:
		client := client.(*ethclient.Client)

		account := ethcommon.HexToAddress(execTxInfo.Account)
		reapChainClient, err := reapchain.NewReapchain(ethcommon.HexToAddress(execTxInfo.To), client)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->NewReapchain", err.Error())
			return false
		}

		holdTkn, err = reapChainClient.BalanceOf(nil, account)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", err.Error())
			return false
		}
	}

	// 보유 밸런스
	// holdBalance := new(big.Int)
	// holdBalance.SetInt64(holdTkn)

	// 전송자가 가진 금액보다 (전송하려는 금액 + 수수료)가 더 큰 경우
	if sendBalance.Cmp(holdTkn) > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealBalance-->balance check", "가진 금액보다 전송하려는 금액이 더 많음")
		return false
	}

	return true
}

func SendToken2(execTxInfo klaytnsdkbmlcommon.ExecTxInfo, to string, value string, client web3.Client) (*web3.Transaction, decimal.Decimal, string) {

	sendBalance, err := strconv.ParseInt(value, 0, 64)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SendToken2-->ParseInt", err.Error())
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
		utility.PrintLog(bcncommon.SystemLogInfo, "SendToken2-->ExecTx")
	case 1:
		// EIP-1559
		sendTknTx, errMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(to), big.NewInt(sendBalance))
		utility.PrintLog(bcncommon.SystemLogInfo, "SendToken2-->ExecTxNew")
	}

	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SendToken2-->result", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}

	coin := decimal.NewFromInt(sendBalance)
	coin = coin.Mul(decimal.NewFromFloat(0.00000001))

	return sendTknTx, coin, ""
}

// SendToken 토큰전송
func SendToken(execTxInfo klaytnsdkbmlcommon.ExecTxInfo, smctrtAddr string, value string, client web3.Client) (*web3.Transaction, decimal.Decimal, string) {
	balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
		Account: execTxInfo.Account,
		To:      smctrtAddr,
	}

	_, holdTknDec, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, execTxInfo.ContractType, 8, client)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SendToken-->BalanceOf", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}

	sendBalance, err := decimal.NewFromString(value)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SendToken-->NewFromString", err.Error())
		return &web3.Transaction{}, decimal.Decimal{}, err.Error()
	}

	// 전송자가 가진 금액보다 전송하려는 금액이 더 큰 경우
	if sendBalance.Cmp(holdTknDec) > 0 {
		errMsg := "가진 토큰보다 전송하려는 토큰이 더 많음"
		utility.PrintLog(bcncommon.SystemLogError, "SendToken-->balance check", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}

	var (
		sendTknTx *web3.Transaction
		txErrMsg  string
	)

	s1 := rand.NewSource(time.Now().UnixNano())
	r1 := rand.New(s1)

	txType := r1.Intn(2)

	switch txType {
	case 0:
		// Legacy
		sendTknTx, txErrMsg = klaytnsdkservice.ExecTx(execTxInfo, client, common.HexToAddress(execTxInfo.To), sendBalance.BigInt())
		utility.PrintLog(bcncommon.SystemLogInfo, "SendToken-->ExecTx")
	case 1:
		// EIP-1559
		sendTknTx, txErrMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(execTxInfo.To), sendBalance.BigInt())
		utility.PrintLog(bcncommon.SystemLogInfo, "SendToken-->ExecTxNew")
	}

	if strings.Compare(txErrMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SendToken-->result", txErrMsg)
		return &web3.Transaction{}, decimal.Decimal{}, txErrMsg
	}
	// coin := decimal.NewFromInt(sendBalance)

	return sendTknTx, sendBalance, ""
}

// // CheckTxHash : 트랜잭션의 hash로 블록생성여부를 확인하는 함수
// // @Summary :
// // @Description :
// // @Param tx interface{}, client interface{}
// // @Return bool
// func CheckTxHash(tx interface{}, client interface{}, ctx context.Context) bool {

// 	var ret bool
// 	switch tx.(type) {
// 	case *ethTypes.Transaction:
// 		clientEth, ok := client.(*ethclient.Client)
// 		if !ok {
// 			return false
// 		}

// 		transaction, ok := tx.(*ethTypes.Transaction)
// 		if !ok {
// 			return false
// 		}

// 		ret = ethsdkservice.CheckTxHash(transaction, clientEth, ctx)
// 	case *web3.Transaction:
// 		clientKlay, ok := client.(web3.Client)
// 		if !ok {
// 			return false
// 		}

// 		transaction, ok := tx.(*web3.Transaction)
// 		if !ok {
// 			return false
// 		}

// 		ret = klaytnsdkservice.CheckTxHash(transaction, clientKlay)
// 	default:
// 		//
// 		return false
// 	}

// 	return ret
// }

// checkRcvWlt : 수령자가 회원일 때, 해당 지갑 주소가 같은 메인넷에서 사용하는 주소인지 확인
// @Summary :
// @Description :
// @Param db *gorm.DB, rcvWltAddr string, coinTknCd string
// @Return bool, string, string
func checkRcvWlt(db *gorm.DB, rcvWltAddr string, coinTknCd string) (bool, string, string) {
	var targetWlt dbmlmafiawlt.MmbWlt
	dbWltCheck := db.Select("mmb_reg_id, coin_tkn_cd, blkchn_dv_cd").Table("mmb_wlt").Where("wlt_addr = ? AND coin_tkn_cd != ? AND blkchn_dv_cd != (SELECT prts_com_cd FROM com_cd_info WHERE com_cd = ?)", rcvWltAddr, coinTknCd, coinTknCd).Find(&targetWlt)
	if err := dbWltCheck.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "checkRcvWlt-->Find", "coin_token_code", coinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	// 전체 회원중에 다른 메인넷의 지갑주소가 들어온 경우
	if dbWltCheck.RowsAffected != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "checkRcvWlt-->Find result", dbWltCheck.RowsAffected)
		utility.PrintLog(bcncommon.SystemLogError, "checkRcvWlt-->target wlt info", "mmb_reg_id", targetWlt.MmbRegId, "coin_tkn_cd", targetWlt.CoinTknCd, "blkchn_dv_cd", targetWlt.BlkchnDvCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900008)
		return false, bcnmafiacommon.E000900008, bcnmafiacommon.E000900008Msg
	}

	return true, "", ""
}

// checkOtp : otp번호 확인
// @Summary :
// @Description :
// @Param db *gorm.DB, rcvWltAddr string, coinTknCd string
// @Return bool, string, string
func checkOtp(goglOtimpCertNo string, goglOtimpKy string) (bool, string, string) {
	// otp 동작 확인용 코드
	code, err := totp.GenerateCode(goglOtimpKy, time.Now().UTC())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "checkOtp-->GenerateCode", "otp GenerateCode error")
		return false, bcnmafiacommon.E000900004, bcnmafiacommon.E000900004Msg
	}

	// otp체크
	valid := totp.Validate(goglOtimpCertNo, goglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogError, "checkOtp-->Validate", "OTP Invalid passcode!")
		utility.PrintLog(bcncommon.SystemLogError, "checkOtp-->OTP code compare", "Generated otp code: ", code, "request otp code: ", goglOtimpCertNo)
		return false, bcnmafiacommon.E000900004, bcnmafiacommon.E000900004Msg
	}

	return true, "", ""
}

// checkValidBeforeTransfer : 전송관련 작업전에 사전 통과되야할 조건들을 체크한다.
// @Summary :
// @Description :
// @Param db *gorm.DB, goglOtimpCertNo string, goglOtimpKy string, rcvCoinQnt decimal.Decimal, holdCoinQnt decimal.Decimal, extnStCd string, extnTcnt int64, blkchnDvCd string, coinTknCd string
// @Return bool, string, string, dbmlmafiawlt.ExtnWdrwPlcy
func checkValidBeforeTransfer(db *gorm.DB, goglOtimpCertNo string, mmbRegId string, goglOtimpKy string, rcvCoinQnt decimal.Decimal, trmsCommQnt decimal.Decimal, holdCoinQnt decimal.Decimal, extnStCd string, extnTcnt int64, blkchnDvCd string, coinTknCd string) (bool, string, string, dbmlmafiawlt.ExtnWdrwPlcy) {
	// otp체크
	isOtpOk, errCd, errMsg := checkOtp(goglOtimpCertNo, goglOtimpKy)
	if !isOtpOk {
		return isOtpOk, errCd, errMsg, dbmlmafiawlt.ExtnWdrwPlcy{}
	}

	switch coinTknCd {
	case bcnmafiacommon.CoinTknKlay, bcnmafiacommon.CoinTknEth:
		totalCoinAmount := holdCoinQnt.Sub(rcvCoinQnt).Sub(trmsCommQnt) // 보유량 - 전송량 - 전송수수료
		// 전송자가 가진 금액보다 전송하려는 금액 + 수수료가 더 큰 경우
		if totalCoinAmount.Cmp(holdCoinQnt) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->coin balance cmp")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+holdCoinQnt.String()+", transfer: "+rcvCoinQnt.String())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, dbmlmafiawlt.ExtnWdrwPlcy{}
		}

	case bcnmafiacommon.CoinTknKlayMafi, bcnmafiacommon.CoinTknEthReap:
		var coinCd string
		switch blkchnDvCd {
		case bcnmafiacommon.ChainKlaytn:
			coinCd = bcnmafiacommon.CoinTknKlay
		case bcnmafiacommon.ChainEthereum:
			coinCd = bcnmafiacommon.CoinTknEth
		}

		var holdCoin decimal.Decimal
		dbWltInfo := db.Select("hold_coin_qnt").Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", mmbRegId, coinCd).Take(&holdCoin)
		if err := dbWltInfo.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfo.Take", "mmb_reg_id: ", mmbRegId, "coinCd: ", coinCd)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, err.Error())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, dbmlmafiawlt.ExtnWdrwPlcy{}
		}

		totalCoinAmount := holdCoin.Sub(trmsCommQnt)

		// 전송자가 가진 코인보다 수수료가 더 큰 경우
		if totalCoinAmount.Cmp(holdCoin) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->token balance cmp")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "totalCoinAmount: "+totalCoinAmount.String()+", holdCoin: "+holdCoin.String())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, dbmlmafiawlt.ExtnWdrwPlcy{}
		}

		// 전송자가 가진 토큰보다 전송하려는 양이 더 많은 경우
		if rcvCoinQnt.Cmp(holdCoinQnt) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->token balance cmp")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+holdCoin.String()+", fee: "+trmsCommQnt.String())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, dbmlmafiawlt.ExtnWdrwPlcy{}
		}
	}

	// 출금정지 회원인지 확인
	if strings.Compare(extnStCd, "WL00500003") == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->extn_wdrw_proc_st_cd", "extn_wdrw_proc_st_cd", extnStCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006)
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, dbmlmafiawlt.ExtnWdrwPlcy{}
	}

	// 외부 출금 정책 테이블에 출금 처리 상태 조회
	var extnWdrwPlcy dbmlmafiawlt.ExtnWdrwPlcy
	dbExtnPlcyInfo := db.Select("max_wdrw_posb_qnt, extn_wdrw_proc_st_cd")
	dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
	dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", extnTcnt, blkchnDvCd, coinTknCd)
	dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&extnWdrwPlcy)
	if err := dbExtnPlcyInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbExtnPlcyInfo.Find", "extn_wdrw_end_tcnt: ", extnTcnt, "blkchn_dv_cd: ", blkchnDvCd, "coin_tkn_cd: ", coinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, dbmlmafiawlt.ExtnWdrwPlcy{}
	}

	// 출금 정책 테이블 조회결과로 받은 출금 처리 상태와 회원 지갑 테이블에 있는 처리상태가 같은지 확인
	// 만약 다를 시 에러
	if strings.Compare(extnStCd, extnWdrwPlcy.ExtnWdrwProcStCd) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->extn_wdrw_proc_st_cd compare")
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->mmb_wlt extn_wdrw_proc_st_cd=", extnStCd)
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->extn_wdrw_plcy extn_wdrw_proc_st_cd=", extnWdrwPlcy.ExtnWdrwProcStCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, dbmlmafiawlt.ExtnWdrwPlcy{}
	}

	return true, "", "", extnWdrwPlcy
}

func safeTransferToMember(db *gorm.DB, srvrTime time.Time, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, wltTrscInfo *dbmlmafiawlt.MmbWltTrscInfo, wdrwWltInfo dbmlmafiawlt.MmbWlt, mmbInfo bmlmafiamem.MmbInfo, targetInfo dbmlmafiawlt.MmbWlt, rcvCoinQnt decimal.Decimal, trmsCommQnt decimal.Decimal) (bool, string, string) {
	*wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:    utility.MakeBizID("T", 5),
		BlkchnDvCd:   wdrwWltInfo.BlkchnDvCd,
		CoinTknCd:    pWltWdrwReq.CoinTknCd,
		WltTrscDvCd:  "WL00700001",
		TrmsDvCd:     bcnmafiacommon.SendTypeCoin,
		TrmsStCd:     "WL00300004", // 전송요청
		WdrwMmbRegId: mmbInfo.MmbRegId,
		WdrwWltAddr:  wdrwWltInfo.WltAddr[2:],
		RcvMmbRegId:  targetInfo.MmbRegId,
		RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
		SmctrtAddr:   "",
		TrmsCoin:     rcvCoinQnt,
		TrmsCoinComm: trmsCommQnt, // 코인전송 수수료는 고정
		TrsnId:       "",
		MmbRegId:     mmbInfo.MmbRegId,
		WltTrscNo:    utility.MakeBizNumber("W", 19),
		WltRegSeq:    wdrwWltInfo.WltRegSeq,
		InoutDvCd:    "CM00600001",
		TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
	}

	// 회원 코인 지갑에 갱신될 밸런스 = 전송수량 + 수수료
	afterTransferCoin := wdrwWltInfo.HoldCoinQnt.Sub(rcvCoinQnt).Sub(trmsCommQnt)

	// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
	dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", mmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterTransferCoin,
		"moddt":         srvrTime,
	})

	if err := dbWltInfoUpdateTransfer.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "safeTransferToMember-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferCoin: ", afterTransferCoin, "srvrTime: ", srvrTime)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	return true, "", ""
}

func safeTransfer(db *gorm.DB, srvrTime time.Time, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, wltTrscInfo *dbmlmafiawlt.MmbWltTrscInfo, wdrwWltInfo dbmlmafiawlt.MmbWlt, mmbInfo bmlmafiamem.MmbInfo, targetInfo dbmlmafiawlt.MmbWlt, rcvCoinQnt decimal.Decimal, trmsCommQnt decimal.Decimal, smctrtAddr string) (bool, string, string) {
	*wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:    utility.MakeBizID("T", 5),
		BlkchnDvCd:   wdrwWltInfo.BlkchnDvCd,
		CoinTknCd:    pWltWdrwReq.CoinTknCd,
		WltTrscDvCd:  "WL00700001",
		TrmsDvCd:     bcnmafiacommon.SendTypeCoin,
		TrmsStCd:     "WL00300004", // 전송요청
		WdrwMmbRegId: mmbInfo.MmbRegId,
		WdrwWltAddr:  wdrwWltInfo.WltAddr[2:],
		RcvMmbRegId:  targetInfo.MmbRegId,
		RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
		SmctrtAddr:   smctrtAddr,
		TrmsCoin:     rcvCoinQnt,
		TrmsCoinComm: trmsCommQnt, // 코인전송 수수료는 고정
		TrsnId:       "",
		MmbRegId:     mmbInfo.MmbRegId,
		WltTrscNo:    utility.MakeBizNumber("W", 19),
		WltRegSeq:    wdrwWltInfo.WltRegSeq,
		InoutDvCd:    "CM00600001",
		TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
	}

	// 회원 코인 지갑에 갱신될 밸런스 = 전송수량 + 수수료
	afterTransferCoin := wdrwWltInfo.HoldCoinQnt.Sub(rcvCoinQnt).Sub(trmsCommQnt)

	// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
	dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", mmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterTransferCoin,
		"moddt":         srvrTime,
	})

	if err := dbWltInfoUpdateTransfer.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "safeTransferToMember-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferCoin: ", afterTransferCoin, "srvrTime: ", srvrTime)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	return true, "", ""
}
func transferToMember(db *gorm.DB, srvrTime time.Time, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, wltTrscInfo *dbmlmafiawlt.MmbWltTrscInfo, wdrwWltInfo dbmlmafiawlt.MmbWlt, mmbInfo bmlmafiamem.MmbInfo, targetInfo dbmlmafiawlt.MmbWlt, rcvCoinQnt decimal.Decimal) (bool, string, string) {
	afterTransferQnt := wdrwWltInfo.HoldCoinQnt.Sub(rcvCoinQnt)
	afterReceiveQnt := targetInfo.HoldCoinQnt.Add(rcvCoinQnt)

	*wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:    utility.MakeBizID("T", 5),
		BlkchnDvCd:   wdrwWltInfo.BlkchnDvCd,
		CoinTknCd:    pWltWdrwReq.CoinTknCd,
		WltTrscDvCd:  "WL00700001",
		TrmsDvCd:     bcnmafiacommon.SendTypeCoin,
		TrmsStCd:     bcnmafiacommon.TxStatusS,
		WdrwMmbRegId: mmbInfo.MmbRegId,
		WdrwWltAddr:  wdrwWltInfo.WltAddr[2:],
		RcvMmbRegId:  targetInfo.MmbRegId,
		RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
		SmctrtAddr:   "",
		TrmsCoin:     rcvCoinQnt,
		TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
		TrsnId:       "",
		MmbRegId:     mmbInfo.MmbRegId,
		WltTrscNo:    utility.MakeBizNumber("W", 19),
		WltRegSeq:    wdrwWltInfo.WltRegSeq,
		InoutDvCd:    "CM00600001",
		TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
		Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
	}

	// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
	dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", mmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterTransferQnt,
		"moddt":         srvrTime,
	})

	if err := dbWltInfoUpdateTransfer.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "transferToMember-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferQnt: ", afterTransferQnt, "srvrTime: ", srvrTime)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	// 회원 지갑에 보유코인수량 변경 반영(코인 수령자)
	dbWltInfoUpdateReceiver := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", targetInfo.MmbRegId, pWltWdrwReq.CoinTknCd, wdrwWltInfo.BlkchnDvCd).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": afterReceiveQnt,
		"moddt":         srvrTime,
	})

	if err := dbWltInfoUpdateReceiver.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "transferToMember-->dbWltInfoUpdateReceiver UpdateColumns", "afterReceiveQnt: ", afterReceiveQnt, "srvrTime: ", srvrTime)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	return true, "", ""
}

// checkBalanceBeforeSendCoin : 코인전송 전에 업무지갑에 충분한 밸런스가 있는지 확인한다.
// @Summary :
// @Description :
// @Param rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldCoinQnt decimal.Decimal, bizWltAddr string, client interface{}
// @Return bool, string, string
func checkBalanceBeforeSendCoin(rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldCoinQnt decimal.Decimal, bizWltAddr string, client interface{}) (bool, string, string) {
	// 업무지갑에서 보유한 밸런스
	BizHoldCoinQntFloat := bizHoldCoinQnt.BigFloat()

	// 트랜잭션 수수료 + 전송 금액
	sendBalance := rcvCoinQnt.Add(transferFee)

	// 체인에 실제 밸런스 확인
	isOkReal := IsEnoughRealCoins(bizWltAddr, sendBalance.BigFloat(), client)
	if !isOkReal {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->IsEnoughRealCoins", "bizWltAddr: ", bizWltAddr, "sendBalance: ", sendBalance.String())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	// 업무 지갑 테이블에 밸런스 확인
	isOkTable := IsEnoughCoinTkn(BizHoldCoinQntFloat, sendBalance.BigFloat())
	if !isOkTable {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->IsEnoughCoins", "BizHoldCoinQntFloat: ", BizHoldCoinQntFloat.String(), "sendBalance: ", sendBalance.String())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	return true, "", ""
}

// transferEth : Eth를 전송한다.
// @Summary :
// @Description :
// @Param rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldCoinQnt decimal.Decimal, sendCoinInfo ethmodel.SendCoinInfo, ethsdk *ethclient.Client
// @Return bool, string, string, *ethTypes.Transaction, decimal.Decimal
func transferEth(rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldCoinQnt decimal.Decimal, sendCoinInfo ethmodel.SendCoinInfo, ethsdk *ethclient.Client) (bool, string, string, *ethTypes.Transaction, decimal.Decimal) {
	// 밸런스 체크
	balanceOk, errCd, errMsg := checkBalanceBeforeSendCoin(rcvCoinQnt, transferFee, bizHoldCoinQnt, sendCoinInfo.Account, ethsdk)
	if !balanceOk {
		return balanceOk, errCd, errMsg, nil, decimal.Decimal{}
	}

	// 코인전송
	tx, sendCoinTknErrMsg := ethsdkservice.SendCoinNew(sendCoinInfo, utility.FloatStrToBigInt(sendCoinInfo.Value), ethsdk)
	if strings.Compare(sendCoinTknErrMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SendCoinNew", sendCoinInfo)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, sendCoinTknErrMsg)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}

	// // 트랜잭션 포맷을 맞춰주기위해 변환
	// tx = klaytnsdkutility.ConvertTxEth(signedTx, common.HexToAddress(wltAddr))

	return true, "", "", tx, rcvCoinQnt
}

// transferKlay : Klay를 전송한다.
// @Summary :
// @Description :
// @Param rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldCoinQnt decimal.Decimal, sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, client web3.Client
// @Return bool, string, string, *web3.Transaction, decimal.Decimal
func transferKlay(rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldCoinQnt decimal.Decimal, sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, client web3.Client) (bool, string, string, *web3.Transaction, decimal.Decimal) {
	// 밸런스 체크
	balanceOk, errCd, errMsg := checkBalanceBeforeSendCoin(rcvCoinQnt, transferFee, bizHoldCoinQnt, sendCoinInfo.Account, client)
	if !balanceOk {
		return balanceOk, errCd, errMsg, nil, decimal.Decimal{}
	}

	// 코인전송
	tx, coin, sendCoinTknErrMsg := SendCoin2(sendCoinInfo, client)
	if strings.Compare(sendCoinTknErrMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendCoin", sendCoinInfo)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	return true, "", "", tx, coin
}

// checkBalanceKlayMafi : Klaytn메인넷의 Mafi토큰의 밸런스를 확인한다.
// @Summary :
// @Description :
// @Param rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, client web3.Client
// @Return bool, string, string
func checkBalanceKlayMafi(rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, client web3.Client) (bool, string, string) {
	// 체인에 트랜잭션 수수료로 지불할 실제 밸런스 보유 확인
	isOkRealBalance := IsEnoughRealCoins(execTxInfo.Account, transferFee.BigFloat(), client)
	if !isOkRealBalance {
		utility.PrintLog(bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughRealCoins", "bizWltAddr: ", execTxInfo.Account, "transferFee: ", transferFee)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkRealBalance)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	rcvCoinQntInt := new(big.Int)
	rcvCoinQntInt.SetString(rcvCoinQnt.String(), 0)

	// 컨트랙트에 실제 밸런스 확인
	isOkReal := IsEnoughRealTokens(execTxInfo, execTxInfo.To, rcvCoinQntInt, client)
	if !isOkReal {
		utility.PrintLog(bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughRealTokens", "execTxInfo: ", execTxInfo, "smctrtAddr: ", execTxInfo.To, "rcvCoinQntInt: ", rcvCoinQntInt.String())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	// 업무지갑에서 보유한 토큰 밸런스
	BizHoldTknQntFloat := bizHoldTknQnt.BigFloat()

	// 업무 지갑 테이블에 밸런스 확인
	isOkTable := IsEnoughCoinTkn(BizHoldTknQntFloat, rcvCoinQnt.BigFloat())
	if !isOkTable {
		utility.PrintLog(bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughCoins", "BizHoldTknQntFloat: ", BizHoldTknQntFloat.String(), "rcvCoinQntFloat: ", rcvCoinQnt.BigFloat())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	return true, "", ""
}

// checkBalanceEthReap : Ethereum메인넷의 Reap토큰의 밸런스를 확인한다.
// @Summary :
// @Description :
// @Param rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, client *ethclient.Client
// @Return bool, string, string
func checkBalanceEthReap(rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, client *ethclient.Client) (bool, string, string) {
	// 체인에 트랜잭션 수수료로 지불할 실제 밸런스 보유 확인
	isOkRealBalance := IsEnoughRealCoins(execTxInfo.Account, transferFee.BigFloat(), client)
	if !isOkRealBalance {
		utility.PrintLog(bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughRealCoins", "bizWltAddr: ", execTxInfo.Account, "transferFee: ", transferFee)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkRealBalance)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	rcvCoinQntInt := new(big.Int)
	rcvCoinQntInt.SetString(rcvCoinQnt.String(), 0)

	// 컨트랙트에 실제 밸런스 확인
	isOkReal := IsEnoughRealTokens(execTxInfo, execTxInfo.To, rcvCoinQntInt, client)
	if !isOkReal {
		utility.PrintLog(bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughRealTokens", "execTxInfo: ", execTxInfo, "smctrtAddr: ", execTxInfo.To, "rcvCoinQntInt: ", rcvCoinQntInt.String())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	// 업무지갑에서 보유한 토큰 밸런스
	BizHoldTknQntFloat := bizHoldTknQnt.BigFloat()

	// 업무 지갑 테이블에 밸런스 확인
	isOkTable := IsEnoughCoinTkn(BizHoldTknQntFloat, rcvCoinQnt.BigFloat())
	if !isOkTable {
		utility.PrintLog(bcncommon.SystemLogError, "checkBalanceKlayMafi-->IsEnoughCoins", "BizHoldTknQntFloat: ", BizHoldTknQntFloat.String(), "rcvCoinQntFloat: ", rcvCoinQnt.BigFloat())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	return true, "", ""
}

// klaytnSideTknBranch : Klaytn메인넷의 토큰별 분기하여 전송관련 함수를 호출한다.
// @Summary :
// @Description :
// @Param rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, client web3.Client
// @Return bool, string, string, interface{}, decimal.Decimal
func klaytnSideTknBranch(rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, rcvWltAddr string, coinTknCd string, client web3.Client) (bool, string, string, interface{}, decimal.Decimal) {
	// 코인토큰코드에 따라 클레이튼에 해당하는 토큰만 분기
	switch coinTknCd {
	case bcnmafiacommon.CoinTknKlayMafi:
		return transferKlayMafi(rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, rcvWltAddr, client)

	default:
		// unexpcted token code
		utility.PrintLog(bcncommon.SystemLogError, "klaytnSideTknBranch-->coinTknCd switch", "coinTknCd: ", coinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, "unexpcted token code")
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}
}

// ethereumSideTknBranch : Ethereum메인넷의 토큰별 분기하여 전송관련 함수를 호출한다.
// @Summary :
// @Description :
// @Param rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, client *ethclient.Client
// @Return bool, string, string, interface{}, decimal.Decimal
func ethereumSideTknBranch(rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, rcvWltAddr string, coinTknCd string, client *ethclient.Client) (bool, string, string, interface{}, decimal.Decimal) {
	// 코인토큰코드에 따라 클레이튼에 해당하는 토큰만 분기
	switch coinTknCd {
	case bcnmafiacommon.CoinTknEthReap:
		return transferEthReap(rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, rcvWltAddr, client)

	default:
		// unexpcted token code
		utility.PrintLog(bcncommon.SystemLogError, "ethereumSideTknBranch-->coinTknCd switch", "coinTknCd: ", coinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, "unexpcted token code")
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}
}

// transferEachTkn : Klaytn메인넷의 토큰별 분기하여 전송관련 함수를 호출한다.
// @Summary : options["client"] - 메인넷별 client, options["coinTknCd"] - "코인토큰코드"
// @Description :
// @Param rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, options map[string]interface{}
// @Return bool, string, string, interface{}, decimal.Decimal
func transferEachTkn(rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, options map[string]interface{}) (bool, string, string, interface{}, decimal.Decimal) {
	// client확인
	c, ok := options["client"]
	if !ok {
		utility.PrintLog(bcncommon.SystemLogError, "checkBalanceBeforeSendTkn-->get client from map")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, "no value")
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}

	// coinTknCd확인
	ctc, ok := options["coinTknCd"]
	if !ok {
		utility.PrintLog(bcncommon.SystemLogError, "checkBalanceBeforeSendTkn-->get coinTknCd from map")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, "no value")
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}
	coinTknCd := ctc.(string)

	// 수령자정보 확인
	rwa, ok := options["rcvWltAddr"]
	if !ok {
		utility.PrintLog(bcncommon.SystemLogError, "checkBalanceBeforeSendTkn-->get rcvWltAddr from map")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, "no value")
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}
	rcvWltAddr := rwa.(string)

	// client 유형(블록체인)에 따른 분기처리
	switch c.(type) {
	case web3.Client:
		client := c.(web3.Client)
		return klaytnSideTknBranch(rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, rcvWltAddr, coinTknCd, client)

	case *ethclient.Client:
		client := c.(*ethclient.Client)
		return ethereumSideTknBranch(rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, rcvWltAddr, coinTknCd, client)
	default:
		// 에러
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}
}

// transferKlayMafi : Klaytn메인넷의 Mafi토큰을 전송한다.
// @Summary :
// @Description :
// @Param rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, client web3.Client
// @Return bool, string, string, *web3.Transaction, decimal.Decimal
func transferKlayMafi(rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, rcvWltAddr string, client web3.Client) (bool, string, string, interface{}, decimal.Decimal) {
	// 토큰 밸런스 확인
	ok, errCd, errMsg := checkBalanceKlayMafi(rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, client)
	if !ok {
		return ok, errCd, errMsg, nil, decimal.Decimal{}
	}

	// 10 ** 8
	trmsTkn := rcvCoinQnt.Mul(decimal.NewFromInt(100000000)).String()

	// 토큰전송
	tx, coin, sendCoinTknErrMsg := SendToken2(execTxInfo, rcvWltAddr, trmsTkn, client)
	if strings.Compare(sendCoinTknErrMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "transferKlayMafi-->SendToken", "execTxInfo: ", execTxInfo, "rcvWltAddr: ", execTxInfo.Account, "RcvCoinQnt: ", rcvCoinQnt.String())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	return true, "", "", tx, coin
}

// transferEthReap : Ethereum메인넷의 Reap토큰을 전송한다.
// @Summary :
// @Description :
// @Param rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, client *ethclient.Client
// @Return bool, string, string, *ethTypes.Transaction, decimal.Decimal
func transferEthReap(rcvCoinQnt decimal.Decimal, transferFee decimal.Decimal, bizHoldTknQnt decimal.Decimal, execTxInfo klaytnsdkbmlcommon.ExecTxInfo, rcvWltAddr string, client *ethclient.Client) (bool, string, string, *ethTypes.Transaction, decimal.Decimal) {
	// 토큰 밸런스 확인
	ok, errCd, errMsg := checkBalanceEthReap(rcvCoinQnt, transferFee, bizHoldTknQnt, execTxInfo, client)
	if !ok {
		return ok, errCd, errMsg, nil, decimal.Decimal{}
	}

	resultFlag, err, keyFilePath := ethsdkutility.GetKeyDownLoadURL(execTxInfo.Path, bcnmafiacommon.MafiaBucketBwKeyFile)
	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "transferEthReap-->GetKeyDownLoadURL")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	resp, err := http.Get(keyFilePath)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "transferEthReap-->Get")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}
	defer resp.Body.Close()

	// 결과 출력
	keyData, err := ioutil.ReadAll(resp.Body)
	utility.PrintLog(bcncommon.SystemLogInfo, "transferEthReap-->ReadAll KeyData", string(keyData))

	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "transferEthReap-->ReadAll")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	metaMafiaClient, err := metamafia.NewMetamafia(ethcommon.HexToAddress(execTxInfo.To), client)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "transferEthReap-->NewMetamafia")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	auth, err := bind.NewTransactor(strings.NewReader(string(keyData)), execTxInfo.Password)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "transferEthReap-->NewTransactor")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
		return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, nil, decimal.Decimal{}
	}

	gasFeeCap, err := client.SuggestGasPrice(context.TODO())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "transferEthReap-->SuggestGasPrice")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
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
		utility.PrintLog(bcncommon.SystemLogError, "transferEthReap-->Transfer")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, nil, decimal.Decimal{}
	}

	return true, "", "", tx, rcvCoinQnt
}

// EthReapWdrw2 : 지갑 출금 요청 - Eth Reap(토큰)
// @Summary : 회원 지갑의 Eth Reap(토큰) 출금처리를 한다
// @Description :
// @Param db *gorm.DB, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client *ethclient.Client
// @Return bool, string, string, string, bmlmafiawlt.WltWdrwReqReply
func EthReapWdrw2(db *gorm.DB, pWltWdrwReq *bmlmafiawlt.WltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client *ethclient.Client) (bool, string, string, bmlmafiawlt.WltWdrwReqReply) {
	var ret bmlmafiawlt.WltWdrwReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pWltWdrwReq.Pin_No)

	// 입금지갑 주소가 0x로 시작하는지 확인
	if !strings.HasPrefix(pWltWdrwReq.RcvWltAddr, "0x") {
		pWltWdrwReq.RcvWltAddr = "0x" + pWltWdrwReq.RcvWltAddr
	}

	// 수령주소가 회원이 가진 다른 메인넷의 지갑 주소인지 확인
	targetWltOk, errCd, errMsg := checkRcvWlt(db, pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	if !targetWltOk {
		return targetWltOk, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 입금대상자 정보 조회
	var targetInfo dbmlmafiawlt.MmbWlt
	dbRcvWltInfo := db.Select("mw.mmb_reg_id, mw.hold_coin_qnt")
	dbRcvWltInfo = dbRcvWltInfo.Table("mmb_wlt mw")
	dbRcvWltInfo = dbRcvWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbRcvWltInfo = dbRcvWltInfo.Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltWdrwReq.RcvWltAddr[2:], pWltWdrwReq.CoinTknCd)
	dbRcvWltInfo = dbRcvWltInfo.Find(&targetInfo)
	if err := dbRcvWltInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbRcvWltInfo.Find", "rcv_wlt_addr", pWltWdrwReq.RcvWltAddr[2:], "coin_token_code", pWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 출금자 정보 조회 - 코인지갑, 토큰지갑 조회
	var wltsInfo [2]dbmlmafiawlt.MmbWlt
	dbWltInfo := db.Table("mmb_wlt mw")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ? AND mi.pin_no = ? AND coin_tkn_cd in ('BC00200001', 'BC00200005')", pWltWdrwReq.MmbNo, hashPinNo).Order(`coin_tkn_cd`)
	dbWltInfo = dbWltInfo.Scan(&wltsInfo)
	if err := dbRcvWltInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbRcvWltInfo.Find", "rcv_wlt_addr", pWltWdrwReq.RcvWltAddr[2:], "coin_token_code", pWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 코인지갑과 토큰지갑을 정상적으로 찾지 못했을 경우
	if dbWltInfo.RowsAffected != 2 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfo.Take", "member_number", pWltWdrwReq.MmbNo, "coin_token_code", pWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006)
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 조회된 2개의 지갑을 (코인지갑, 토큰지갑) 순서로 정렬
	isOk, wdrwCoinWlt, wdrwTknWlt := sortCoinTknWlt(wltsInfo, bcnmafiacommon.CoinTknEth, bcnmafiacommon.CoinTknEthReap)
	if !isOk {
		utility.PrintLog(bcncommon.SystemLogError, "EthReapWdrw2-->checkCoinTknWlt", "wlt1.CoinTknCd: ", wltsInfo[0].CoinTknCd, "wlt2.CoinTknCd: ", wltsInfo[1].CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006)
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	var smctrtAddr string
	dbSmctrtAddr := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300007' AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = ?", bcnmafiacommon.CoinTknEthReap).Take(&smctrtAddr)
	if err := dbSmctrtAddr.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "EthReapWdrw2-->dbSmctrtAddr.Take")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	wdrwTknWlt.WltAddr = "0x" + wdrwTknWlt.WltAddr

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, errMsg)
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송하고자 하는 밸런스
	rcvCoinQnt, err := decimal.NewFromString(pWltWdrwReq.RcvCoinQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "receive_coin_quantity", pWltWdrwReq.RcvCoinQnt)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 예상 수수료
	trmsCommQnt, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	// 전송관련 작업전에 사전 통과되야할 조건들을 체크한다.
	isValid, errCd, errMsg := checkValidBeforeTransfer2(db, pWltWdrwReq.GoglOtimpCertNo, pMmbInfo.MmbRegId, pMmbInfo.GoglOtimpKy, rcvCoinQnt, trmsCommQnt, wdrwTknWlt.HoldCoinQnt, wdrwTknWlt.BlkchnDvCd, pWltWdrwReq.CoinTknCd)
	if !isValid {
		return isValid, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	originExtnStCd := wdrwTknWlt.ExtnWdrwProcStCd

	isValid, errCd, errMsg = checkWdrwPolicy(db, &wdrwTknWlt.ExtnWdrwProcStCd, wdrwTknWlt.ExtnWdrwTcnt, wdrwTknWlt.BlkchnDvCd, pWltWdrwReq.CoinTknCd, rcvCoinQnt)
	if !isValid {
		return isValid, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
	}

	var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo
	if strings.Compare(targetInfo.MmbRegId, "") != 0 {
		// 내부 회원간 전송
		ok, errCd, errMsg := transferToMember(db, srvrTime, pWltWdrwReq, &wltTrscInfo, wdrwTknWlt, pMmbInfo, targetInfo, rcvCoinQnt)
		if !ok {
			return ok, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
		}
	} else {
		// 외부로 전송일 때
		// 회원의 외부 출금 처리 상태 코드 확인
		switch wdrwTknWlt.ExtnWdrwProcStCd {
		case "WL00500001":
			// 안전출금대상 - 관리자 승인시 출금

			ok, errCd, errMsg := safeTransfer(db, srvrTime, pWltWdrwReq, &wltTrscInfo, wdrwTknWlt, pMmbInfo, targetInfo, rcvCoinQnt, trmsCommQnt, smctrtAddr)
			if !ok {
				return ok, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
			}
		case "WL00500002":
			// 바로출금가능

			// 업무지갑 가져옴 (현재는 임의로 첫 번째 업무지갑 가져옴)
			var bizWlt dbmlmafiacommon.BizWlt
			dbBizWltInfo := db.Select("bw.biz_wlt_reg_id, bw.wlt_addr, bw.wlt_psw, bw.hold_coin_qnt, bwt.hold_tkn_qnt")
			dbBizWltInfo = dbBizWltInfo.Table("biz_wlt bw")
			dbBizWltInfo = dbBizWltInfo.Joins("JOIN biz_wlt_tkn bwt ON bw.biz_wlt_reg_id = bwt.biz_wlt_reg_id")
			dbBizWltInfo = dbBizWltInfo.Where("use_yn = 'Y' AND bw.blkchn_dv_cd = ? AND bw.biz_wlt_reg_id = ?", wdrwTknWlt.BlkchnDvCd, wdrwTknWlt.BizWltRegId)
			dbBizWltInfo = dbBizWltInfo.Scan(&bizWlt)
			if err := dbBizWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.Scan")
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 업무지갑을 찾을 수 없는 경우도 오류로 간주
			if dbBizWltInfo.RowsAffected == 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			bizWltAddr := "0x" + bizWlt.WltAddr
			keyPath := filepath.Join(wdrwTknWlt.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")

			// password 복호화
			password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->GetPassword", "bizWlt.WltPsw: ", bizWlt.WltPsw, "key: ", bcnmafiacommon.MWk)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 트랜잭션 수수료
			transferFee, err := decimal.NewFromString(pWltWdrwReq.TrmsComm)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "trms_comm", pWltWdrwReq.TrmsComm)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// Reap
			execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
				Account:      bizWltAddr,
				To:           smctrtAddr,
				RegID:        pMmbInfo.MmbRegId,
				FuncName:     "transfer",
				Path:         keyPath,
				ContractType: "BC00300007",
				Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
				Password:     password,
			}

			// 토큰전송
			options := map[string]interface{}{
				"client":     client,
				"coinTknCd":  pWltWdrwReq.CoinTknCd,
				"rcvWltAddr": pWltWdrwReq.RcvWltAddr,
			}
			transEthReapOk, errCd, errMsg, tx, coin := transferEachTkn(rcvCoinQnt, transferFee, bizWlt.HoldTknQnt, execTxInfo, options)
			if !transEthReapOk {
				return false, errCd, errMsg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 트랜잭션 상태 확인
			var (
				txStatus = bcnmafiacommon.TxStatusP
				receipt  *klaytnsdkbmlcommon.ReceiptNew
				hashStr  string
			)

			for i := 0; i < 3; i++ {
				time.Sleep(1 * time.Second)

				_, receipt, hashStr = blockchainsdkservice.CheckTxStatus(tx, client, &txStatus)

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   wdrwTknWlt.BlkchnDvCd,
				CoinTknCd:    pWltWdrwReq.CoinTknCd,
				WltTrscDvCd:  "WL00700001",
				TrmsDvCd:     bcnmafiacommon.SendTypeToken,
				TrmsStCd:     txStatus,
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wdrwTknWlt.WltAddr[2:],
				RcvMmbRegId:  targetInfo.MmbRegId,
				RcvWltAddr:   pWltWdrwReq.RcvWltAddr[2:],
				SmctrtAddr:   smctrtAddr,
				TrmsCoin:     coin,
				TrmsCoinComm: transferFee,
				TrsnId:       hashStr[2:],
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wdrwTknWlt.WltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
				Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
			}

			var mmbCoinQnt decimal.Decimal

			// 전송자의 지갑에 업데이트할 토큰 보유수량
			updateSenderCoin := wdrwTknWlt.HoldCoinQnt.Sub(rcvCoinQnt)

			switch txStatus {
			case bcnmafiacommon.TxStatusP:

				mmbCoinQnt = wdrwCoinWlt.HoldCoinQnt.Sub(trmsCommQnt)

				hashString := hashStr
				utility.PrintLog(bcncommon.SystemLogInfo, "WltWdrwReqJob-->pending job", hashString+" is pending")

				rClient := utility.RedisInit()
				defer rClient.Close()

				redisValue := klaytnsdkbmlcommon.ValuesForBatch{
					WltRegSeq: wdrwTknWlt.WltRegSeq,
					Function:  "transfer",
				}

				keyName := "E" + hashString

				if err := rClient.SetKey(keyName, redisValue, 0); err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->SetKey", err.Error())
				}
			case bcnmafiacommon.TxStatusS:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				mmbCoinQnt = wdrwCoinWlt.HoldCoinQnt.Sub(trmsCoinComm)

				// 외부 출금 정책 테이블에 출금횟수 +1했을 때 외부 출금 처리 상태 코드결과 조회
				updateTcnt := wdrwTknWlt.ExtnWdrwTcnt + 1

				var updateExtnStCd string
				dbExtnPlcyInfo := db.Select("extn_wdrw_proc_st_cd")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", updateTcnt, wdrwTknWlt.BlkchnDvCd, pWltWdrwReq.CoinTknCd)
				dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&updateExtnStCd)
				if err := dbExtnPlcyInfo.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbExtnPlcyInfo.Find")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				mmbWlt := dbmlmafiawlt.MmbWlt{
					ExtnWdrwTcnt: updateTcnt,
					Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
					Modifr:       sql.NullString{String: "", Valid: true},
				}

				// 기존 외부출금처리상태 코드는 변경될 코드가 다를 때만 업데이트
				if strings.Compare(originExtnStCd, updateExtnStCd) != 0 {
					mmbWlt.ExtnWdrwProcStCd = updateExtnStCd
					mmbWlt.ExtnWdrwProcStChgday = sql.NullTime{Time: srvrTime, Valid: true}
				}

				dbWltUpdates := db.Table("mmb_wlt")
				dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, wdrwTknWlt.BlkchnDvCd, pWltWdrwReq.CoinTknCd)
				dbWltUpdates = dbWltUpdates.Updates(mmbWlt)
				if err := dbWltUpdates.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltUpdates.Updates", "mmbWlt: ", mmbWlt)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

			case bcnmafiacommon.TxStatusF:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				// 회원 코인 지갑에서 실제 전송수수료만큼 차감
				mmbCoinQnt = mmbCoinQnt.Sub(trmsCoinComm)
			}

			// 혹시라도 토큰 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
			if updateSenderCoin.Cmp(decimal.NewFromFloat(0)) == -1 {
				updateSenderCoin = decimal.Zero
			}

			// 회원 지갑에 보유토큰수량 변경 반영(토큰 전송자)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": updateSenderCoin,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 혹시라도 코인 지갑 보유 밸런스가 마이너스가 되는 상황에는 0으로 변경
			if mmbCoinQnt.Cmp(decimal.NewFromFloat(0)) == -1 {
				mmbCoinQnt = decimal.Zero
			}

			// 회원 지갑에 보유코인수량 변경 반영(토큰 전송자의 수수료)
			dbWltCoinUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.CoinTknEth).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": mmbCoinQnt,
				"moddt":         srvrTime,
			})

			if err := dbWltCoinUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltCoinUpdateTransfer UpdateColumns", "mmbCoinQnt: ", mmbCoinQnt, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			bizCoinUpdateMap := map[string]interface{}{
				"moddt": srvrTime,
			}

			bizTknUpdateMap := map[string]interface{}{
				"moddt": srvrTime,
			}

			// 립체인 클라이언트 생성
			from := ethcommon.HexToAddress(bizWltAddr)
			reapChainClient, err := reapchain.NewReapchain(ethcommon.HexToAddress(smctrtAddr), client)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->NewReapchain", "smctrtAddr: ", smctrtAddr)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 체인상 토큰 가져옴
			holdTkn, err := reapChainClient.BalanceOf(nil, from)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->BalanceOf", "from: ", from.String())
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			_holdTkn := decimal.NewFromBigInt(holdTkn, -18)

			// 체인상 코인 가져옴
			balance, err := client.BalanceAt(context.TODO(), ethcommon.HexToAddress(bizWltAddr), nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->BalanceAt", "bizWltAddr: ", bizWltAddr)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			holdBalance := decimal.NewFromBigInt(balance, -18)

			// 보유 코인 토큰
			bizCoinUpdateMap["hold_coin_qnt"] = holdBalance
			bizTknUpdateMap["hold_tkn_qnt"] = _holdTkn

			// 업무 지갑 토큰에 보유토큰수량 반영
			dbWltInfoUpdateReceiver := db.Table("biz_wlt_tkn").Where("biz_wlt_reg_id = ? AND coin_tkn_cd = ? AND use_yn = 'Y'", bizWlt.BizWltRegId, pWltWdrwReq.CoinTknCd).UpdateColumns(bizTknUpdateMap)
			if err := dbWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "bizTknUpdateMap: ", bizTknUpdateMap)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}

			// 업무 지갑에 보유코인수량 변경 반영
			dbCoinWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, wdrwCoinWlt.BlkchnDvCd).UpdateColumns(bizCoinUpdateMap)
			if err := dbCoinWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbCoinWltInfoUpdateReceiver UpdateColumns", "bizCoinUpdateMap: ", bizCoinUpdateMap)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltWdrwReqReply{}
			}
		}
	}

	// 회원 지갑 거래 정보 생성
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->Create", "wltTrscInfo: ", wltTrscInfo)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
		return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
	cdInfoRow := dbCdInfo.Row()

	if err := cdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRow")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}

	if err := cdInfoRow.Scan(&ret.TrmsStNm); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->cdInfoRowScan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltWdrwReqReply{}
	}
	ret.TrmsStCd = wltTrscInfo.TrmsStCd

	return true, "", "", ret
}

// checkValidBeforeTransfer2 : 전송관련 작업전에 사전 통과되야할 조건들을 체크한다.
// @Summary :
// @Description :
// @Param db *gorm.DB, goglOtimpCertNo string, mmbRegId string, goglOtimpKy string, rcvCoinQnt decimal.Decimal, trmsCommQnt decimal.Decimal, holdCoinQnt decimal.Decimal, blkchnDvCd string, coinTknCd string
// @Return bool, string, string
func checkValidBeforeTransfer2(db *gorm.DB, goglOtimpCertNo string, mmbRegId string, goglOtimpKy string, rcvCoinQnt decimal.Decimal, trmsCommQnt decimal.Decimal, holdCoinQnt decimal.Decimal, blkchnDvCd string, coinTknCd string) (bool, string, string) {
	// otp체크
	isOtpOk, errCd, errMsg := checkOtp(goglOtimpCertNo, goglOtimpKy)
	if !isOtpOk {
		return isOtpOk, errCd, errMsg
	}

	switch coinTknCd {
	case bcnmafiacommon.CoinTknKlay, bcnmafiacommon.CoinTknEth:
		totalCoinAmount := holdCoinQnt.Sub(rcvCoinQnt).Sub(trmsCommQnt) // 보유량 - 전송량 - 전송수수료
		// 전송자가 가진 금액보다 전송하려는 금액 + 수수료가 더 큰 경우
		if totalCoinAmount.Cmp(holdCoinQnt) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->coin balance cmp")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+holdCoinQnt.String()+", transfer: "+rcvCoinQnt.String())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg
		}

	case bcnmafiacommon.CoinTknKlayMafi, bcnmafiacommon.CoinTknEthReap:
		var coinCd string
		switch blkchnDvCd {
		case bcnmafiacommon.ChainKlaytn:
			coinCd = bcnmafiacommon.CoinTknKlay
		case bcnmafiacommon.ChainEthereum:
			coinCd = bcnmafiacommon.CoinTknEth
		}

		var holdCoin decimal.Decimal
		dbWltInfo := db.Select("hold_coin_qnt").Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", mmbRegId, coinCd).Take(&holdCoin)
		if err := dbWltInfo.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbWltInfo.Take", "mmb_reg_id: ", mmbRegId, "coinCd: ", coinCd)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, err.Error())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg
		}

		totalCoinAmount := holdCoin.Sub(trmsCommQnt)

		// 전송자가 가진 코인보다 수수료가 더 큰 경우
		if totalCoinAmount.Cmp(holdCoin) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->token balance cmp")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "totalCoinAmount: "+totalCoinAmount.String()+", holdCoin: "+holdCoin.String())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg
		}

		// 전송자가 가진 토큰보다 전송하려는 양이 더 많은 경우
		if rcvCoinQnt.Cmp(holdCoinQnt) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->token balance cmp")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+holdCoin.String()+", fee: "+trmsCommQnt.String())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg
		}
	}

	return true, "", ""
}

// checkWdrwPolicy : 출금정책을 조회하고 어떤 출금정책을 적용할지 결정
// @Summary :
// @Description :
// @Param db *gorm.DB, goglOtimpCertNo string, goglOtimpKy string, rcvCoinQnt decimal.Decimal, holdCoinQnt decimal.Decimal, extnStCd string, extnTcnt int64, blkchnDvCd string, coinTknCd string
// @Return bool, string, string, dbmlmafiawlt.ExtnWdrwPlcy
func checkWdrwPolicy(db *gorm.DB, extnStCd *string, extnTcnt int64, blkchnDvCd string, coinTknCd string, rcvCoinQnt decimal.Decimal) (bool, string, string) {

	// 출금정지 회원인지 확인
	if strings.Compare(*extnStCd, "WL00500003") == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->extn_wdrw_proc_st_cd", "extn_wdrw_proc_st_cd", *extnStCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006)
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg
	}

	// 외부 출금 정책 테이블에 출금 처리 상태 조회
	var extnWdrwPlcy dbmlmafiawlt.ExtnWdrwPlcy
	dbExtnPlcyInfo := db.Select("max_wdrw_posb_qnt, extn_wdrw_proc_st_cd")
	dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
	dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", extnTcnt, blkchnDvCd, coinTknCd)
	dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&extnWdrwPlcy)
	if err := dbExtnPlcyInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->dbExtnPlcyInfo.Find", "extn_wdrw_end_tcnt: ", extnTcnt, "blkchn_dv_cd: ", blkchnDvCd, "coin_tkn_cd: ", coinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	// 출금 정책 테이블 조회결과로 받은 출금 처리 상태와 회원 지갑 테이블에 있는 처리상태가 같은지 확인
	// 만약 다를 시 에러
	if strings.Compare(*extnStCd, extnWdrwPlcy.ExtnWdrwProcStCd) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->extn_wdrw_proc_st_cd compare")
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->mmb_wlt extn_wdrw_proc_st_cd=", *extnStCd)
		utility.PrintLog(bcncommon.SystemLogError, "WltWdrwReqJob-->extn_wdrw_plcy extn_wdrw_proc_st_cd=", extnWdrwPlcy.ExtnWdrwProcStCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg
	}

	// 전송하려는 금액이 정책상 최대 전송 가능 금액보다 큰 경우
	if rcvCoinQnt.Cmp(extnWdrwPlcy.MaxWdrwPosbQnt) > 0 {
		*extnStCd = "WL00500001" // 안전출금 대상으로 전환
	}

	return true, "", ""
}

// sortCoinTknWlt : 인자로 받은 2개의 코인토큰 지갑을 (코인지갑, 토큰지갑) 순서로 반환한다.
// @Summary :
// @Description :
// @Param wlts [2]dbmlmafiawlt.MmbWlt, coinCd string, tknCd string
// @Return bool, dbmlmafiawlt.MmbWlt, dbmlmafiawlt.MmbWlt
func sortCoinTknWlt(wlts [2]dbmlmafiawlt.MmbWlt, coinCd string, tknCd string) (bool, dbmlmafiawlt.MmbWlt, dbmlmafiawlt.MmbWlt) {
	if wlts[0].CoinTknCd == coinCd && wlts[1].CoinTknCd == tknCd {
		return true, wlts[0], wlts[1]
	} else if wlts[0].CoinTknCd == tknCd && wlts[1].CoinTknCd == coinCd {
		return true, wlts[1], wlts[0]
	} else {
		return false, dbmlmafiawlt.MmbWlt{}, dbmlmafiawlt.MmbWlt{}
	}
}

package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	"bcapi/lib/ethereumsdk/ethsdkservice"
	"bcapi/lib/ethereumsdk/smartcontract/metamafia"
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

	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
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
	getKeyErr := rClient.GetKey("BWMWBC00100001BC00700004", &idx) // 업무 지갑 회원 지갑 생성용 라우팅키
	if getKeyErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->rClient.GetKey")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, getKeyErr.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	var bizWlts []dbmlmafiacommon.BizWlt
	dbBizWlts := db.Table("biz_wlt").Where("utlz_dv_cd = 'BC00700004'").Order("regdt").Scan(&bizWlts)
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
	dbComCdInfo := dbTxInfo.Select("com_cd, com_cd_nm").Table("com_cd_info").Where("prts_com_cd = ?", pKlytWltCre.BlkchnDvCd).Scan(&comCdInfo)
	if err := dbComCdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbComCdInfo.Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// mmb_wlt 테이블에 쓸 데이터 작성
	var mmbWltData []dbmlmafiawlt.MmbWlt
	for _, comCd := range comCdInfo {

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
			WltRegSeq:        wltRegSeq[idx],
			BlkchnDvCd:       bcnmafiacommon.ChainEthereum,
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

	// 회원 지갑 중앙화 정보 작성
	var smctrtInfos []dbmlmafianft.SmctrtInfo
	dbSmctrtInfo := db.Table("smctrt_info").Where("blkchn_dv_cd = ? AND smctrt_st_cd = 'BC00400001'", bcnmafiacommon.ChainEthereum).Scan(&smctrtInfos)
	if err := dbSmctrtInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbSmctrtInfo.Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	for _, smctrtInfo := range smctrtInfos {
		wltCntzInfo := dbmlmafiawlt.MmbWltCntzInfo{
			MmbRegId:    pMmbInfo.MmbRegId,
			WltRegSeq:   wltRegSeq[1],
			SmctrtRegId: smctrtInfo.SmctrtRegId,
			CntzApvYn:   "N",
		}
		dbWltCntzInfo := db.Table("mmb_wlt_cntz_info").Create(&wltCntzInfo)
		if err := dbWltCntzInfo.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbWltCntzInfo.Create")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
			return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
		}

	}

	// 다음 업무지갑을 가져올 수 있도록 idx를 1만큼 증가
	idx += 1
	setKeyErr := rClient.SetKey("BWMWBC00100001", idx, 0)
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

	// 통합 코인 토큰 정보 가져옴
	dbUnfyCoinTknCnntInfo := db.Select("uctci.coin_tkn_unfy_cd, SUM(hold_coin_qnt) as hold_coin_qnt")
	dbUnfyCoinTknCnntInfo = dbUnfyCoinTknCnntInfo.Table("unfy_coin_tkn_cnnt_info uctci")
	dbUnfyCoinTknCnntInfo = dbUnfyCoinTknCnntInfo.Joins("JOIN mmb_wlt mw ON mw.blkchn_dv_cd = uctci.blkchn_dv_cd AND mw.coin_tkn_cd = uctci.coin_tkn_cd")
	dbUnfyCoinTknCnntInfo = dbUnfyCoinTknCnntInfo.Where("use_yn = 'y' AND coin_tkn_unfy_cd = 'BC00900001' AND mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbUnfyCoinTknCnntInfo = dbUnfyCoinTknCnntInfo.Take(&ret.UnfyCoinTknInfo)
	if err := dbUnfyCoinTknCnntInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.MmbWltListInqReply{}
	}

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
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.MmbWltListInqReply{}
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

// KlytWltWdrwReqJob : Klaytn 지갑 출금 요청
// @Summary : 회원 Klaytn 지갑의 출금처리를 한다
// @Description :
// @Param db *gorm.DB, mKlytWltWdrwReq *bmlmafiawlt.KlytWltWdrwReq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.KlytWltWdrwReqReply
func KlytWltWdrwReqJob(db *gorm.DB, pKlytWltWdrwReq *bmlmafiawlt.KlytWltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client, ethsdk *ethclient.Client) (bool, string, string, bmlmafiawlt.KlytWltWdrwReqReply) {
	var ret bmlmafiawlt.KlytWltWdrwReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pKlytWltWdrwReq.Pin_No)

	var (
		wltAddr, smctrtAddr, blkchnDvCd, targetRegId, bizWltRegId, extnStCd string
		targetCoinQnt                                                       decimal.Decimal
		holdCoinQnt                                                         decimal.Decimal
		wltRegSeq, extnTcnt                                                 int64
	)

	// 입금지갑 주소가 0x로 시작하는지 확인
	if !strings.HasPrefix(pKlytWltWdrwReq.RcvWltAddr, "0x") {
		pKlytWltWdrwReq.RcvWltAddr = "0x" + pKlytWltWdrwReq.RcvWltAddr
	}

	targetSubQuery := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND coin_tkn_cd = ?", pKlytWltWdrwReq.RcvWltAddr[2:], pKlytWltWdrwReq.CoinTknCd)
	targetSubQuery2 := db.Select("hold_coin_qnt").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND coin_tkn_cd = ?", pKlytWltWdrwReq.RcvWltAddr[2:], pKlytWltWdrwReq.CoinTknCd)
	dbWltInfo := db.Select("wlt_addr, smctrt_addr, mmb_wlt.blkchn_dv_cd, hold_coin_qnt, biz_wlt_reg_id, wlt_reg_seq, IFNULL((?), ''), IFNULL((?), 0), extn_wdrw_proc_st_cd, extn_wdrw_tcnt", targetSubQuery, targetSubQuery2)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Joins("JOIN smctrt_info ON smctrt_info.blkchn_dv_cd = mmb_wlt.blkchn_dv_cd")
	dbWltInfo = dbWltInfo.Where("mmb_no = ? AND pin_no = ? AND smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001' AND coin_tkn_cd = ?", pKlytWltWdrwReq.MmbNo, hashPinNo, pKlytWltWdrwReq.CoinTknCd)
	row := dbWltInfo.Row()

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Row", "member_number", pKlytWltWdrwReq.MmbNo, "coin_token_code", pKlytWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	// 전송받을 대상의 정보
	err := row.Scan(&wltAddr, &smctrtAddr, &blkchnDvCd, &holdCoinQnt, &bizWltRegId, &wltRegSeq, &targetRegId, &targetCoinQnt, &extnStCd, &extnTcnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900010Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}
	wltAddr = "0x" + wltAddr

	// otp 동작 확인용 코드
	code, err := totp.GenerateCode(pMmbInfo.GoglOtimpKy, time.Now().UTC())
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GenerateCode", "otp GenerateCode error")
		return false, bcnmafiacommon.E000900004, bcnmafiacommon.E000900004Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	// otp체크
	valid := totp.Validate(pKlytWltWdrwReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Validate", "OTP Invalid passcode!")
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->OTP code compare", "Generated otp code: ", code, "request otp code: ", pKlytWltWdrwReq.GoglOtimpCertNo)
		return false, bcnmafiacommon.E000900004, bcnmafiacommon.E000900004Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, errMsg)
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	// 전송하고자 하는 밸런스
	rcvCoinQnt, err := decimal.NewFromString(pKlytWltWdrwReq.RcvCoinQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "receive_coin_quantity", pKlytWltWdrwReq.RcvCoinQnt)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	// 전송자가 가진 금액보다 전송하려는 금액이 더 큰 경우
	if rcvCoinQnt.Cmp(holdCoinQnt) > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->balance cmp")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+holdCoinQnt.String()+", transfer: "+rcvCoinQnt.String())
		return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	// 출금정지 회원인지 확인
	if strings.Compare(extnStCd, "WL00500003") == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->extn_wdrw_proc_st_cd", "member_number", pKlytWltWdrwReq.MmbNo, "extn_wdrw_proc_st_cd", extnStCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006)
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	// 외부 출금 정책 테이블에 출금 처리 상태 조회
	var extnWdrwPlcy dbmlmafiawlt.ExtnWdrwPlcy
	dbExtnPlcyInfo := db.Select("max_wdrw_posb_qnt, extn_wdrw_proc_st_cd")
	dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
	dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", extnTcnt, blkchnDvCd, pKlytWltWdrwReq.CoinTknCd)
	dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&extnWdrwPlcy)
	if err := dbExtnPlcyInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbExtnPlcyInfo.Find", "extn_wdrw_end_tcnt: ", extnTcnt, "blkchn_dv_cd: ", blkchnDvCd, "coin_tkn_cd: ", pKlytWltWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	// 출금 정책 테이블 조회결과로 받은 출금 처리 상태와 회원 지갑 테이블에 있는 처리상태가 같은지 확인
	// 만약 다를 시 에러
	if strings.Compare(extnStCd, extnWdrwPlcy.ExtnWdrwProcStCd) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->extn_wdrw_proc_st_cd compare")
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->mmb_wlt extn_wdrw_proc_st_cd=", extnStCd)
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->extn_wdrw_plcy extn_wdrw_proc_st_cd=", extnWdrwPlcy.ExtnWdrwProcStCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
		return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	// 정책에 잡혀있는 최대 전송 가능 수량
	//maxWdrwQnt := strconv.FormatInt(extnWdrwPlcy.MaxWdrwPosbQnt, 10)
	//maxWdrwQntFloat, err := decimal.NewFromString(maxWdrwQnt)
	//if err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "max_wdrw_qnt", maxWdrwQnt)
	//	utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
	//	return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	//}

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
		if strings.Compare(pKlytWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 || strings.Compare(pKlytWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknEth) == 0 {
			trmsDvCd = bcnmafiacommon.SendTypeCoin // Coin
		} else if strings.Compare(pKlytWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlayMafi) == 0 {
			trmsDvCd = bcnmafiacommon.SendTypeToken // ERC20
		}

		wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:    utility.MakeBizID("T", 5),
			BlkchnDvCd:   blkchnDvCd,
			CoinTknCd:    pKlytWltWdrwReq.CoinTknCd,
			TrmsDvCd:     trmsDvCd,
			TrmsStCd:     bcnmafiacommon.TxStatusS,
			WdrwMmbRegId: pMmbInfo.MmbRegId,
			WdrwWltAddr:  wltAddr[2:],
			RcvMmbRegId:  targetRegId,
			RcvWltAddr:   pKlytWltWdrwReq.RcvWltAddr[2:],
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
		dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pKlytWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": afterTransferQnt,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateTransfer.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferQnt: ", afterTransferQnt, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 수령자)
		dbWltInfoUpdateReceiver := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", targetRegId, pKlytWltWdrwReq.CoinTknCd, blkchnDvCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": afterReceiveQnt,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "afterReceiveQnt: ", afterReceiveQnt, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}
	} else {
		// 외부로 전송일 때
		// 회원의 외부 출금 처리 상태 코드 확인
		switch extnStCd {
		case "WL00500001":
			// 안전출금대상 - 관리자 승인시 출금

			// 전송자가 보유한 밸런스에서 전송수량만큼 차감
			afterTransferQnt := holdCoinQnt.Sub(rcvCoinQnt)

			trmsCoinComm, err := decimal.NewFromString(pKlytWltWdrwReq.TrmsComm)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "trms_comm", pKlytWltWdrwReq.TrmsComm)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pKlytWltWdrwReq.CoinTknCd,
				TrmsStCd:     "WL00300004", // 전송요청
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pKlytWltWdrwReq.RcvWltAddr[2:],
				TrmsCoin:     rcvCoinQnt,
				TrmsCoinComm: trmsCoinComm, // 코인전송 수수료는 고정
				TrsnId:       "",
				MmbRegId:     pMmbInfo.MmbRegId,
				WltTrscNo:    utility.MakeBizNumber("W", 19),
				WltRegSeq:    wltRegSeq,
				InoutDvCd:    "CM00600001",
				TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			}

			if strings.Compare(pKlytWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 || strings.Compare(pKlytWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknEth) == 0 {
				wltTrscInfo.TrmsDvCd = bcnmafiacommon.SendTypeCoin // Coin
				wltTrscInfo.SmctrtAddr = ""
			} else if strings.Compare(pKlytWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlayMafi) == 0 {
				wltTrscInfo.TrmsDvCd = bcnmafiacommon.SendTypeToken // ERC20
				wltTrscInfo.SmctrtAddr = smctrtAddr
			}

			// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pKlytWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": afterTransferQnt,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", afterTransferQnt, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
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
			dbBizWltInfo := db.Select("biz_wlt_reg_id, wlt_addr, wlt_psw, hold_coin_qnt, hold_tkn_qnt").Table("biz_wlt").Where("blkchn_dv_cd = ? AND biz_wlt_reg_id = ?", blkchnDvCd, bizWltRegId).Scan(&bizWlt)
			if err := dbBizWltInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbBizWltInfo.Scan")
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// 업무지갑을 찾을 수 없는 경우도 오류로 간주
			if dbBizWltInfo.RowsAffected == 0 {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			bizWltAddr := "0x" + bizWlt.WltAddr
			keyPath := filepath.Join(blkchnDvCd, bizWltAddr, bizWltAddr+".json")

			// password 복호화
			password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetPassword", "bizWlt.WltPsw: ", bizWlt.WltPsw, "key: ", bcnmafiacommon.MWk)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// 업무지갑에서 보유한 밸런스
			BizHoldCoinQntFloat := bizWlt.HoldCoinQnt.BigFloat()

			// 트랜잭션 수수료
			transferFee, err := decimal.NewFromString(pKlytWltWdrwReq.TrmsComm)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "trms_comm", pKlytWltWdrwReq.TrmsComm)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// var tx *web3.Transaction
			var tx interface{}
			var coin decimal.Decimal
			var trmsDvCd, sendCoinTknErrMsg, funcName string
			// 코인인지 토큰인지에 따라서 작업 분기
			switch pKlytWltWdrwReq.CoinTknCd {
			case bcnmafiacommon.CoinTknEth:
				funcName = "coinTransfer"
				smctrtAddr = ""
				trmsDvCd = bcnmafiacommon.SendTypeCoin

				// 트랜잭션 수수료 + 전송 금액
				sendBalance := rcvCoinQnt.Add(transferFee)

				// 체인에 실제 밸런스 확인
				isOkReal := IsEnoughRealCoins(bizWltAddr, sendBalance.BigFloat(), ethsdk)
				if !isOkReal {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", "bizWltAddr: ", bizWltAddr, "sendBalance: ", sendBalance.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				// 업무 지갑 테이블에 밸런스 확인
				isOkTable := IsEnoughCoinTkn(BizHoldCoinQntFloat, sendBalance.BigFloat())
				if !isOkTable {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", "BizHoldCoinQntFloat: ", BizHoldCoinQntFloat.String(), "sendBalance: ", sendBalance.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				chainID, err := ethsdk.ChainID(context.TODO())
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->chainID")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				nonce, err := ethsdk.PendingNonceAt(context.Background(), ethcommon.HexToAddress(bizWltAddr))
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->PendingNonceAt")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				gasFeeCap, err := ethsdk.SuggestGasPrice(context.TODO())
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SuggestGasPrice")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				gasTipCap, err := ethsdk.SuggestGasTipCap(context.TODO())
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SuggestGasTipCap")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				toAddress := ethcommon.HexToAddress(pKlytWltWdrwReq.RcvWltAddr)

				ethTx := ethTypes.NewTx(&ethTypes.DynamicFeeTx{
					ChainID:   chainID,
					Nonce:     nonce,
					GasTipCap: gasTipCap,
					GasFeeCap: gasFeeCap,
					Gas:       uint64(21000),
					To:        &toAddress,
					Value:     utility.FloatStrToBigInt(pKlytWltWdrwReq.RcvCoinQnt),
					Data:      nil,
				})

				keyStore, err := klaytnsdkutility.GetKey(keyPath, bcnmafiacommon.MafiaBucketBwKeyFile, password)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetKey")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				pk, err := klaytnsdkutility.GetPrivateKeyEth(keyStore)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetPrivateKeyEth")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				signedTx, _ := ethTypes.SignTx(ethTx, ethTypes.NewLondonSigner(chainID), pk)

				sendTxErr := ethsdk.SendTransaction(context.TODO(), signedTx)
				if sendTxErr != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SendTransaction")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, sendTxErr.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				tx = signedTx

				// // 트랜잭션 포맷을 맞춰주기위해 변환
				// tx = klaytnsdkutility.ConvertTxEth(signedTx, common.HexToAddress(wltAddr))

				coin, err = decimal.NewFromString(pKlytWltWdrwReq.RcvCoinQnt)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

			case bcnmafiacommon.CoinTknKlay:

				funcName = "coinTransfer"
				smctrtAddr = ""
				trmsDvCd = bcnmafiacommon.SendTypeCoin
				sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{
					Account:  bizWltAddr,
					To:       pKlytWltWdrwReq.RcvWltAddr,
					RegID:    pMmbInfo.MmbRegId,
					Path:     keyPath,
					Value:    pKlytWltWdrwReq.RcvCoinQnt,
					Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
					Password: password,
				}

				// 트랜잭션 수수료 + 전송 금액
				sendBalance := rcvCoinQnt.Add(transferFee)

				// 체인에 실제 밸런스 확인
				isOkReal := IsEnoughRealCoins(bizWltAddr, sendBalance.BigFloat(), client)
				if !isOkReal {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", "bizWltAddr: ", bizWltAddr, "sendBalance: ", sendBalance.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				// 업무 지갑 테이블에 밸런스 확인
				isOkTable := IsEnoughCoinTkn(BizHoldCoinQntFloat, sendBalance.BigFloat())
				if !isOkTable {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", "BizHoldCoinQntFloat: ", BizHoldCoinQntFloat.String(), "sendBalance: ", sendBalance.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				// 코인전송
				tx, coin, sendCoinTknErrMsg = SendCoin2(sendCoinInfo, client)
				if strings.Compare(sendCoinTknErrMsg, "") != 0 {
					utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendCoin", sendCoinInfo)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
					return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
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
					ContractType: "BC00300001",
					Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
					Password:     password,
				}

				// 업무지갑에서 보유한 토큰 밸런스
				BizHoldTknQntFloat := bizWlt.HoldTknQnt.BigFloat()

				// 체인에 트랜잭션 수수료로 지불할 실제 밸런스 보유 확인
				isOkRealBalance := IsEnoughRealCoins(bizWltAddr, transferFee.BigFloat(), client)
				if !isOkRealBalance {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", "bizWltAddr: ", bizWltAddr, "transferFee: ", transferFee)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkRealBalance)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				rcvCoinQntInt := new(big.Int)
				rcvCoinQntInt.SetString(pKlytWltWdrwReq.RcvCoinQnt, 0)

				// 컨트랙트에 실제 밸런스 확인
				isOkReal := IsEnoughRealTokens(execTxInfo, smctrtAddr, rcvCoinQntInt, client)
				if !isOkReal {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealTokens", "execTxInfo: ", execTxInfo, "smctrtAddr: ", smctrtAddr, "rcvCoinQntInt: ", rcvCoinQntInt.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				// 업무 지갑 테이블에 밸런스 확인
				isOkTable := IsEnoughCoinTkn(BizHoldTknQntFloat, rcvCoinQnt.BigFloat())
				if !isOkTable {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", "BizHoldTknQntFloat: ", BizHoldTknQntFloat.String(), "rcvCoinQntFloat: ", rcvCoinQnt.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				trmsTkn := rcvCoinQnt.Mul(decimal.NewFromInt(100000000)).String()

				// 토큰전송
				tx, coin, sendCoinTknErrMsg = SendToken2(execTxInfo, pKlytWltWdrwReq.RcvWltAddr, trmsTkn, client)
				if strings.Compare(sendCoinTknErrMsg, "") != 0 {
					utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendToken", "execTxInfo: ", execTxInfo, "rcvWltAddr: ", pKlytWltWdrwReq.RcvWltAddr, "RcvCoinQnt: ", pKlytWltWdrwReq.RcvCoinQnt)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
					return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}
			case bcnmafiacommon.CoinTknEthMafi:

				funcName = "transfer"
				trmsDvCd = bcnmafiacommon.SendTypeToken
				execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
					Account:      bizWltAddr,
					To:           smctrtAddr,
					RegID:        pMmbInfo.MmbRegId,
					FuncName:     "transfer",
					Path:         keyPath,
					ContractType: "BC00300001",
					Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
					Password:     password,
				}

				// 업무지갑에서 보유한 토큰 밸런스
				BizHoldTknQntFloat := bizWlt.HoldTknQnt.BigFloat()

				// 체인에 트랜잭션 수수료로 지불할 실제 밸런스 보유 확인
				isOkRealBalance := IsEnoughRealCoins(bizWltAddr, transferFee.BigFloat(), ethsdk)
				if !isOkRealBalance {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", "bizWltAddr: ", bizWltAddr, "transferFee: ", transferFee)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkRealBalance)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				rcvCoinQntInt := new(big.Int)
				rcvCoinQntInt.SetString(pKlytWltWdrwReq.RcvCoinQnt, 0)

				// 컨트랙트에 실제 밸런스 확인
				isOkReal := IsEnoughRealTokens(execTxInfo, smctrtAddr, rcvCoinQntInt, client)
				if !isOkReal {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealTokens", "execTxInfo: ", execTxInfo, "smctrtAddr: ", smctrtAddr, "rcvCoinQntInt: ", rcvCoinQntInt.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				// 업무 지갑 테이블에 밸런스 확인
				isOkTable := IsEnoughCoinTkn(BizHoldTknQntFloat, rcvCoinQnt.BigFloat())
				if !isOkTable {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", "BizHoldTknQntFloat: ", BizHoldTknQntFloat.String(), "rcvCoinQntFloat: ", rcvCoinQnt.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				resultFlag, err, keyFilePath := klaytnsdkutility.GetKeyDownLoadURL(keyPath, bcnmafiacommon.MafiaBucketBwKeyFile)
				if !resultFlag {
					utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetKeyDownLoadURL")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
					return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				resp, err := http.Get(keyFilePath)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Get")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
					return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}
				defer resp.Body.Close()

				// 결과 출력
				keyData, err := ioutil.ReadAll(resp.Body)
				utility.PrintLog(bcncommon.SystemLogInfo, "MmbWltListInqReqInfo-->ReadAll KeyData", string(keyData))

				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->ReadAll")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
					return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				metaMafiaClient, err := metamafia.NewMetamafia(ethcommon.HexToAddress(smctrtAddr), ethsdk)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->NewMetamafia")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
					return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				auth, err := bind.NewTransactor(strings.NewReader(string(keyData)), password)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->NewTransactor")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
					return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				gasFeeCap, err := ethsdk.SuggestGasPrice(context.TODO())
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SuggestGasPrice")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				// https://geth.ethereum.org/docs/dapp/native-bindings의 Accessing an Ethereum contract쪽 내용대로 따라했으나
				// 아래처럼 gasPrice를 별도로 지정해주지 않으면 "transaction type not supported" 에러를 받음
				// 해결법 https://stackoverflow.com/questions/69934685/transaction-type-not-supported-when-trying-to-deploy-a-simple-contract-using-g
				auth.GasPrice = gasFeeCap

				trmsTkn := rcvCoinQnt.Mul(decimal.NewFromInt(100000000)).BigInt()

				tx, err = metaMafiaClient.Transfer(auth, ethcommon.HexToAddress(pKlytWltWdrwReq.RcvWltAddr), trmsTkn)

				// 트랜잭션 포맷을 맞춰주기위해 변환
				// tx = klaytnsdkutility.ConvertTxEth(ethTx, common.HexToAddress(wltAddr))

			}

			// 트랜잭션 상태 확인
			var (
				txStatus = "WL00300003"
				receipt  *klaytnsdkbmlcommon.ReceiptNew
				hashStr  string
			)

			for i := 0; i < 3; i++ {
				time.Sleep(1 * time.Second)

				switch blkchnDvCd {
				case bcnmafiacommon.ChainEthereum:
					ethTx, ok := tx.(*ethTypes.Transaction)
					if !ok {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->convert tx interface{} to *ethTypes.Transaction")
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
					}

					hashStr = ethTx.Hash().Hex()

					isChecked, txByHash := ethsdkservice.CheckTxHash(ethTx, ethsdk, context.TODO())
					if isChecked {
						receipt, _ = ethsdkservice.GetTransactionReceiptNew(ethTx.Hash(), ethsdk, context.TODO())
						receipt.From = common.HexToAddress(pKlytWltWdrwReq.RcvWltAddr)
						receipt.To = (*common.Address)(txByHash.To())
						effectiveGasPrice, err := txByHash.EffectiveGasTip(nil)
						if err != nil {
							utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->EffectiveGasTip")
							utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
							return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
						}
						receipt.EffectiveGasPrice = effectiveGasPrice.Uint64()

						txStatus = klaytnsdkservice.CheckReceiptStatus(ethTx.Hash().String(), receipt, err)
					}

				case bcnmafiacommon.ChainKlaytn:
					klayTx, ok := tx.(*web3.Transaction)
					if !ok {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->convert tx interface{} to *ethTypes.Transaction")
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
					}

					hashStr = klayTx.Hash.Hex()

					if klaytnsdkservice.CheckTxHash(klayTx, client) {
						receipt, err = klaytnsdkservice.GetTransactionReceiptNew(klayTx.Hash)
						txStatus = klaytnsdkservice.CheckReceiptStatus(klayTx.Hash.String(), receipt, err)
					}

				}

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pKlytWltWdrwReq.CoinTknCd,
				TrmsDvCd:     trmsDvCd,
				TrmsStCd:     txStatus,
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pKlytWltWdrwReq.RcvWltAddr[2:],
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

			switch txStatus {
			case bcnmafiacommon.TxStatusP:
				hashString := hashStr
				utility.PrintLog(bcncommon.SystemLogInfo, "KlytWltWdrwReqJob-->pending job", hashString+" is pending")

				rClient := utility.RedisInit()
				defer rClient.Close()

				redisValue := klaytnsdkbmlcommon.ValuesForBatch{
					WltRegSeq: wltRegSeq,
					Function:  funcName,
				}
				if err := rClient.SetKey("K"+hashString, redisValue, 0); err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", err.Error())
				}
			case bcnmafiacommon.TxStatusS:
				// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
				realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
				trmsCoinComm, err := decimal.NewFromString(realTxFee)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				wltTrscInfo.TrmsCoinComm = trmsCoinComm

				// 외부 출금 정책 테이블에 출금횟수 +1했을 때 외부 출금 처리 상태 코드결과 조회
				updateTcnt := extnTcnt + 1

				var updateExtnStCd string
				dbExtnPlcyInfo := db.Select("extn_wdrw_proc_st_cd")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
				dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", updateTcnt, blkchnDvCd, pKlytWltWdrwReq.CoinTknCd)
				dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&updateExtnStCd)
				if err := dbExtnPlcyInfo.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbExtnPlcyInfo.Find")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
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
				dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, blkchnDvCd, pKlytWltWdrwReq.CoinTknCd)
				dbWltUpdates = dbWltUpdates.Updates(mmbWlt)
				if err := dbWltUpdates.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltUpdates.Updates", "mmbWlt: ", mmbWlt)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}
			}

			updateSenderCoin := holdCoinQnt.Sub(rcvCoinQnt)

			// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pKlytWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": updateSenderCoin,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			/*
				실제 체인상의 코인 혹은 토큰 밸런스 가져오는 프로세스
			*/
			updateMap := map[string]interface{}{
				"moddt": srvrTime,
			}

			switch pKlytWltWdrwReq.CoinTknCd {
			case bcnmafiacommon.CoinTknEth:
				// 체인상 코인 가져옴
				balance, err := ethsdk.BalanceAt(context.TODO(), ethcommon.HexToAddress(bizWltAddr), nil)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->BalanceAt", "bizWltAddr: ", bizWltAddr)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				var coinTknBalance string

				balanceStr := balance.String()
				if strings.Compare(balanceStr, "0") == 0 {
					coinTknBalance = "0.0"
				} else {
					base := balanceStr[:len(balanceStr)-18]
					back := balanceStr[len(base):]

					coinTknBalance = base + "." + back
				}

				holdBalance, err := decimal.NewFromString(coinTknBalance)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "coinTknBalance: ", coinTknBalance)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}
				updateMap["hold_coin_qnt"] = holdBalance

			case bcnmafiacommon.CoinTknKlay:
				// 체인상 코인 가져옴
				balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetBalance", "bizWltAddr: ", bizWltAddr)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				var coinTknBalance string

				balanceStr := balance.String()
				if strings.Compare(balanceStr, "0") == 0 {
					coinTknBalance = "0.0"
				} else {
					base := balanceStr[:len(balanceStr)-18]
					back := balanceStr[len(base):]

					coinTknBalance = base + "." + back
				}

				holdBalance, err := decimal.NewFromString(coinTknBalance)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "coinTknBalance: ", coinTknBalance)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}
				updateMap["hold_coin_qnt"] = holdBalance

			case bcnmafiacommon.CoinTknKlayMafi:
				// 체인상 토큰 가져옴
				balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
					Account: bizWltAddr,
					To:      smctrtAddr,
				}

				_, holdTknDec, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "BC00300001", 8, client)
				if strings.Compare(errMsg, "") != 0 {
					utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", "balanceOfForm: ", balanceOfForm)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				// 보유 토큰
				updateMap["hold_tkn_qnt"] = holdTknDec

			case bcnmafiacommon.CoinTknEthMafi:
				// 체인상 토큰 가져옴
				from := ethcommon.HexToAddress(bizWltAddr)
				metaMafiaClient, err := metamafia.NewMetamafia(from, ethsdk)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->NewMetamafia", "from: ", from.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				holdTkn, err := metaMafiaClient.BalanceOf(nil, from)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", "from: ", from.String())
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
				}

				// 보유 토큰
				updateMap["hold_tkn_qnt"] = decimal.NewFromBigInt(holdTkn, -8)
			}

			// 업무 지갑에 보유코인수량 변경 반영
			dbWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, blkchnDvCd).UpdateColumns(updateMap)
			if err := dbWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "updateMap: ", updateMap)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}
		}
	}

	// 회원 지갑 거래 정보 생성
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create", "wltTrscInfo: ", wltTrscInfo)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
		return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
	cdInfoRow := dbCdInfo.Row()

	if err := cdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->cdInfoRow")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	if err := cdInfoRow.Scan(&ret.TrmsStNm); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->cdInfoRowScan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}
	ret.TrmsStCd = wltTrscInfo.TrmsStCd

	return true, "", "", ret
}

// WltTknWdrwReqJob : 지갑 토큰 출금 요청 작업
// @Summary : 회원 지갑의 토큰 출금처리를 한다
// @Description :
// @Param db *gorm.DB, pWltTknWdrwReq *bmlmafiawlt.WltTknWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client, ethsdk *ethclient.Client
// @Return bool, string, string, string, bmlmafiawlt.WltTknWdrwReqReply
func WltTknWdrwReqJob(db *gorm.DB, pWltTknWdrwReq *bmlmafiawlt.WltTknWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client, ethsdk *ethclient.Client) (bool, string, string, bmlmafiawlt.WltTknWdrwReqReply) {
	var ret bmlmafiawlt.WltTknWdrwReqReply

	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pWltTknWdrwReq.Pin_No)

	// 입금지갑 주소가 0x로 시작하는지 확인
	if !strings.HasPrefix(pWltTknWdrwReq.RcvWltAddr, "0x") {
		pWltTknWdrwReq.RcvWltAddr = "0x" + pWltTknWdrwReq.RcvWltAddr
	}

	// 입금지갑 주소 찾음
	var (
		targetRegId   string
		targetCoinQnt decimal.Decimal
	)

	dbTargetInfo := db.Select("mmb_wlt.mmb_reg_id, hold_coin_qnt")
	dbTargetInfo = dbTargetInfo.Table("mmb_info")
	dbTargetInfo = dbTargetInfo.Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id")
	dbTargetInfo = dbTargetInfo.Where("wlt_addr = ? AND coin_tkn_cd = ?", pWltTknWdrwReq.RcvWltAddr[2:], pWltTknWdrwReq.CoinTknCd)
	row := dbTargetInfo.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Row", "member_number", pWltTknWdrwReq.MmbNo, "coin_token_code", pWltTknWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltTknWdrwReqReply{}
	}

	rowErr := row.Scan(&targetRegId, &targetCoinQnt)
	if rowErr != nil && rowErr != sql.ErrNoRows {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, rowErr.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltTknWdrwReqReply{}
	}

	dbWltInfo := db.Select("wlt_addr, smctrt_addr, mmb_wlt.blkchn_dv_cd, hold_coin_qnt, biz_wlt_reg_id, wlt_reg_seq, extn_wdrw_proc_st_cd, extn_wdrw_tcnt")
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Joins("JOIN smctrt_info ON smctrt_info.blkchn_dv_cd = mmb_wlt.blkchn_dv_cd")
	dbWltInfo = dbWltInfo.Where("mmb_no = ? AND pin_no = ? AND smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'", pWltTknWdrwReq.MmbNo, hashPinNo)
	switch len(pWltTknWdrwReq.WdrwWltQntList) {
	case 0:
		// 수량에 대한 정보가 없으므로 에러
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Rows", "member_number", pWltTknWdrwReq.MmbNo, "WdrwWltQntList length", pWltTknWdrwReq.WdrwWltQntList)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, "WdrwWltQntList is nil")
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltTknWdrwReqReply{}

	default:
		// n개의 체인을 처리해야할 때
		// inQueryCondition := `coin_tkn_cd IN ('` + pWltTknWdrwReq.WdrwWltQntList[0].CoinTknCd + "'"
		// for i := 1; i < len(pWltTknWdrwReq.WdrwWltQntList); i++ {
		// 	inQueryCondition += `, '` + pWltTknWdrwReq.WdrwWltQntList[i].CoinTknCd + "'"
		// }
		// inQueryCondition += ")"
		// dbWltInfo = dbWltInfo.Where(inQueryCondition)

		var inQueryConditions []string
		for _, WdrwWltQnt := range pWltTknWdrwReq.WdrwWltQntList {
			inQueryConditions = append(inQueryConditions, WdrwWltQnt.CoinTknCd)
		}

		dbWltInfo = dbWltInfo.Where("coin_tkn_cd IN ?", inQueryConditions)
	}
	rows, err := dbWltInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Rows", "member_number", pWltTknWdrwReq.MmbNo, "coin_token_code", pWltTknWdrwReq.CoinTknCd)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltTknWdrwReqReply{}
	}

	// 쿼리 결과가 없을 때 에러
	// if !rows.NextResultSet() {
	// 	utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Scan")
	// 	utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, rowErr.Error())
	// 	return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltTknWdrwReqReply{}
	// }

	// // otp 동작 확인용 코드
	// code, err := totp.GenerateCode(pMmbInfo.GoglOtimpKy, time.Now().UTC())
	// if err != nil {
	// 	utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GenerateCode", "otp GenerateCode error")
	// 	return false, bcnmafiacommon.E000900004, bcnmafiacommon.E000900004Msg, bmlmafiawlt.WltTknWdrwReqReply{}
	// }

	// // otp체크
	// valid := totp.Validate(pWltTknWdrwReq.GoglOtimpCertNo, pMmbInfo.GoglOtimpKy)
	// if !valid {
	// 	utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Validate", "OTP Invalid passcode!")
	// 	utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->OTP code compare", "Generated otp code: ", code, "request otp code: ", pWltTknWdrwReq.GoglOtimpCertNo)
	// 	return false, bcnmafiacommon.E000900004, bcnmafiacommon.E000900004Msg, bmlmafiawlt.WltTknWdrwReqReply{}
	// }

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, errMsg)
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltTknWdrwReqReply{}
	}

	for rows.Next() {
		var (
			wltAddr, smctrtAddr, blkchnDvCd, bizWltRegId, extnStCd string
			holdCoinQnt                                            decimal.Decimal
			wltRegSeq, extnTcnt                                    int64
		)

		// 전송받을 대상의 정보
		scanErr := rows.Scan(&wltAddr, &smctrtAddr, &blkchnDvCd, &holdCoinQnt, &bizWltRegId, &wltRegSeq, &extnStCd, &extnTcnt)
		if scanErr != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Scan")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, scanErr.Error())
			return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltTknWdrwReqReply{}
		}
		wltAddr = "0x" + wltAddr

		rcvCoinQnt, err := decimal.NewFromString(pWltTknWdrwReq.RcvCoinQnt)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "receive_coin_quantity", pWltTknWdrwReq.RcvCoinQnt)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
		}

		// 전송자가 가진 금액보다 전송하려는 금액이 더 큰 경우
		if rcvCoinQnt.Cmp(holdCoinQnt) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->balance cmp")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+holdCoinQnt.String()+", transfer: "+rcvCoinQnt.String())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, bmlmafiawlt.WltTknWdrwReqReply{}
		}

		// 출금정지 회원인지 확인
		if strings.Compare(extnStCd, "WL00500003") == 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->extn_wdrw_proc_st_cd", "member_number", pWltTknWdrwReq.MmbNo, "extn_wdrw_proc_st_cd", extnStCd)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006)
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.WltTknWdrwReqReply{}
		}

		var originExtnStCd string
		if strings.Compare(blkchnDvCd, pWltTknWdrwReq.RcvBlkchnDvCd) == 0 {
			// 외부 출금 정책 테이블에 출금 처리 상태 조회
			var extnWdrwPlcy dbmlmafiawlt.ExtnWdrwPlcy
			dbExtnPlcyInfo := db.Select("max_wdrw_posb_qnt, extn_wdrw_proc_st_cd")
			dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
			dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", extnTcnt, blkchnDvCd, pWltTknWdrwReq.CoinTknCd)
			dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&extnWdrwPlcy)
			if err := dbExtnPlcyInfo.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbExtnPlcyInfo.Find", "extn_wdrw_end_tcnt: ", extnTcnt, "blkchn_dv_cd: ", blkchnDvCd, "coin_tkn_cd: ", pWltTknWdrwReq.CoinTknCd)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
			}

			// 출금 정책 테이블 조회결과로 받은 출금 처리 상태와 회원 지갑 테이블에 있는 처리상태가 같은지 확인
			// 만약 다를 시 에러
			if strings.Compare(extnStCd, extnWdrwPlcy.ExtnWdrwProcStCd) != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->extn_wdrw_proc_st_cd compare")
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->mmb_wlt extn_wdrw_proc_st_cd=", extnStCd)
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->extn_wdrw_plcy extn_wdrw_proc_st_cd=", extnWdrwPlcy.ExtnWdrwProcStCd)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
			}

			// // 정책에 잡혀있는 최대 전송 가능 수량
			// maxWdrwQnt := strconv.FormatInt(extnWdrwPlcy.MaxWdrwPosbQnt, 10)
			// maxWdrwQntFloat, err := decimal.NewFromString(maxWdrwQnt)
			// if err != nil {
			// 	utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "max_wdrw_qnt", maxWdrwQnt)
			// 	utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			// 	return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
			// }

			// 전송하려는 금액이 정책상 최대 전송 가능 금액보다 큰 경우
			originExtnStCd = extnStCd
			if rcvCoinQnt.Cmp(extnWdrwPlcy.MaxWdrwPosbQnt) > 0 {
				extnStCd = "WL00500001" // 안전출금 대상으로 전환
			}
		}

		var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo
		// 내부 회원간 전송
		if strings.Compare(targetRegId, "") != 0 {
			afterTransferQnt := holdCoinQnt.Sub(rcvCoinQnt)
			afterReceiveQnt := targetCoinQnt.Add(rcvCoinQnt)

			var trmsDvCd string
			if strings.Compare(pWltTknWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 || strings.Compare(pWltTknWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknEth) == 0 {
				trmsDvCd = bcnmafiacommon.SendTypeCoin // Coin
			} else if strings.Compare(pWltTknWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlayMafi) == 0 {
				trmsDvCd = bcnmafiacommon.SendTypeToken // ERC20
			}

			wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
				TrscRegId:    utility.MakeBizID("T", 5),
				BlkchnDvCd:   blkchnDvCd,
				CoinTknCd:    pWltTknWdrwReq.CoinTknCd,
				TrmsDvCd:     trmsDvCd,
				TrmsStCd:     bcnmafiacommon.TxStatusS,
				WdrwMmbRegId: pMmbInfo.MmbRegId,
				WdrwWltAddr:  wltAddr[2:],
				RcvMmbRegId:  targetRegId,
				RcvWltAddr:   pWltTknWdrwReq.RcvWltAddr[2:],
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
			dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltTknWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": afterTransferQnt,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateTransfer.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "afterTransferQnt: ", afterTransferQnt, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
			}

			// 회원 지갑에 보유코인수량 변경 반영(코인 수령자)
			dbWltInfoUpdateReceiver := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", targetRegId, pWltTknWdrwReq.CoinTknCd, blkchnDvCd).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": afterReceiveQnt,
				"moddt":         srvrTime,
			})

			if err := dbWltInfoUpdateReceiver.Error; err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "afterReceiveQnt: ", afterReceiveQnt, "srvrTime: ", srvrTime)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
			}
		} else {
			// 외부로 전송일 때
			// 회원의 외부 출금 처리 상태 코드 확인
			switch extnStCd {
			case "WL00500001":
				// 안전출금대상 - 관리자 승인시 출금

				// 전송자가 보유한 밸런스에서 전송수량만큼 차감
				afterTransferQnt := holdCoinQnt.Sub(rcvCoinQnt)

				trmsCoinComm, err := decimal.NewFromString(pWltTknWdrwReq.TrmsComm)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "trms_comm", pWltTknWdrwReq.TrmsComm)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
				}

				wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
					TrscRegId:    utility.MakeBizID("T", 5),
					BlkchnDvCd:   blkchnDvCd,
					CoinTknCd:    pWltTknWdrwReq.CoinTknCd,
					TrmsStCd:     "WL00300004", // 전송요청
					WdrwMmbRegId: pMmbInfo.MmbRegId,
					WdrwWltAddr:  wltAddr[2:],
					RcvMmbRegId:  targetRegId,
					RcvWltAddr:   pWltTknWdrwReq.RcvWltAddr[2:],
					TrmsCoin:     rcvCoinQnt,
					TrmsCoinComm: trmsCoinComm, // 코인전송 수수료는 고정
					TrsnId:       "",
					MmbRegId:     pMmbInfo.MmbRegId,
					WltTrscNo:    utility.MakeBizNumber("W", 19),
					WltRegSeq:    wltRegSeq,
					InoutDvCd:    "CM00600001",
					TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
				}

				if strings.Compare(pWltTknWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 || strings.Compare(pWltTknWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknEth) == 0 {
					wltTrscInfo.TrmsDvCd = bcnmafiacommon.SendTypeCoin // Coin
					wltTrscInfo.SmctrtAddr = ""
				} else if strings.Compare(pWltTknWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlayMafi) == 0 {
					wltTrscInfo.TrmsDvCd = bcnmafiacommon.SendTypeToken // ERC20
					wltTrscInfo.SmctrtAddr = smctrtAddr
				}

				// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
				dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltTknWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
					"hold_coin_qnt": afterTransferQnt,
					"moddt":         srvrTime,
				})

				if err := dbWltInfoUpdateTransfer.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", afterTransferQnt, "srvrTime: ", srvrTime)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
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
				dbBizWltInfo := db.Select("biz_wlt_reg_id, wlt_addr, wlt_psw, hold_coin_qnt, hold_tkn_qnt").Table("biz_wlt").Where("blkchn_dv_cd = ? AND biz_wlt_reg_id = ?", blkchnDvCd, bizWltRegId).Scan(&bizWlt)
				if err := dbBizWltInfo.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbBizWltInfo.Scan")
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
				}

				// 업무지갑을 찾을 수 없는 경우도 오류로 간주
				if dbBizWltInfo.RowsAffected == 0 {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
				}

				bizWltAddr := "0x" + bizWlt.WltAddr
				keyPath := filepath.Join(blkchnDvCd, bizWltAddr, bizWltAddr+".json")

				// password 복호화
				password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
				if strings.Compare(errMsg, "") != 0 {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetPassword", "bizWlt.WltPsw: ", bizWlt.WltPsw, "key: ", bcnmafiacommon.MWk)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
				}

				// 업무지갑에서 보유한 밸런스
				// BizHoldCoinQntFloat := bizWlt.HoldCoinQnt.BigFloat()

				// 트랜잭션 수수료
				transferFee, err := decimal.NewFromString(pWltTknWdrwReq.TrmsComm)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "trms_comm", pWltTknWdrwReq.TrmsComm)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
				}

				// var tx *web3.Transaction
				var tx interface{}
				var coin decimal.Decimal
				var trmsDvCd, sendCoinTknErrMsg, funcName string
				// 코인인지 토큰인지에 따라서 작업 분기
				switch pWltTknWdrwReq.CoinTknCd {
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
						ContractType: "BC00300001",
						Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
						Password:     password,
					}

					// 업무지갑에서 보유한 토큰 밸런스
					BizHoldTknQntFloat := bizWlt.HoldTknQnt.BigFloat()

					// 체인에 트랜잭션 수수료로 지불할 실제 밸런스 보유 확인
					isOkRealBalance := IsEnoughRealCoins(bizWltAddr, transferFee.BigFloat(), client)
					if !isOkRealBalance {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", "bizWltAddr: ", bizWltAddr, "transferFee: ", transferFee)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkRealBalance)
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					rcvCoinQntInt := new(big.Int)
					rcvCoinQntInt.SetString(pWltTknWdrwReq.RcvCoinQnt, 0)

					// 컨트랙트에 실제 밸런스 확인
					isOkReal := IsEnoughRealTokens(execTxInfo, smctrtAddr, rcvCoinQntInt, client)
					if !isOkReal {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealTokens", "execTxInfo: ", execTxInfo, "smctrtAddr: ", smctrtAddr, "rcvCoinQntInt: ", rcvCoinQntInt.String())
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					// 업무 지갑 테이블에 밸런스 확인
					isOkTable := IsEnoughCoinTkn(BizHoldTknQntFloat, rcvCoinQnt.BigFloat())
					if !isOkTable {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", "BizHoldTknQntFloat: ", BizHoldTknQntFloat.String(), "rcvCoinQntFloat: ", rcvCoinQnt.String())
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					trmsTkn := rcvCoinQnt.Mul(decimal.NewFromInt(100000000)).String()

					// 토큰전송
					tx, coin, sendCoinTknErrMsg = SendToken2(execTxInfo, pWltTknWdrwReq.RcvWltAddr, trmsTkn, client)
					if strings.Compare(sendCoinTknErrMsg, "") != 0 {
						utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendToken", "execTxInfo: ", execTxInfo, "rcvWltAddr: ", pWltTknWdrwReq.RcvWltAddr, "RcvCoinQnt: ", pWltTknWdrwReq.RcvCoinQnt)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
						return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}
				case bcnmafiacommon.CoinTknEthMafi:

					funcName = "transfer"
					trmsDvCd = bcnmafiacommon.SendTypeToken
					execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
						Account:      bizWltAddr,
						To:           smctrtAddr,
						RegID:        pMmbInfo.MmbRegId,
						FuncName:     "transfer",
						Path:         keyPath,
						ContractType: "BC00300001",
						Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
						Password:     password,
					}

					// 업무지갑에서 보유한 토큰 밸런스
					BizHoldTknQntFloat := bizWlt.HoldTknQnt.BigFloat()

					// 체인에 트랜잭션 수수료로 지불할 실제 밸런스 보유 확인
					isOkRealBalance := IsEnoughRealCoins(bizWltAddr, transferFee.BigFloat(), ethsdk)
					if !isOkRealBalance {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", "bizWltAddr: ", bizWltAddr, "transferFee: ", transferFee)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkRealBalance)
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					rcvCoinQntInt := new(big.Int)
					rcvCoinQntInt.SetString(pWltTknWdrwReq.RcvCoinQnt, 0)

					// 컨트랙트에 실제 밸런스 확인
					isOkReal := IsEnoughRealTokens(execTxInfo, smctrtAddr, rcvCoinQntInt, ethsdk)
					if !isOkReal {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealTokens", "execTxInfo: ", execTxInfo, "smctrtAddr: ", smctrtAddr, "rcvCoinQntInt: ", rcvCoinQntInt.String())
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					// 업무 지갑 테이블에 밸런스 확인
					isOkTable := IsEnoughCoinTkn(BizHoldTknQntFloat, rcvCoinQnt.BigFloat())
					if !isOkTable {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", "BizHoldTknQntFloat: ", BizHoldTknQntFloat.String(), "rcvCoinQntFloat: ", rcvCoinQnt.String())
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					resultFlag, err, keyFilePath := klaytnsdkutility.GetKeyDownLoadURL(keyPath, bcnmafiacommon.MafiaBucketBwKeyFile)
					if !resultFlag {
						utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetKeyDownLoadURL")
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
						return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					resp, err := http.Get(keyFilePath)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Get")
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
						return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}
					defer resp.Body.Close()

					// 결과 출력
					keyData, err := ioutil.ReadAll(resp.Body)
					utility.PrintLog(bcncommon.SystemLogInfo, "MmbWltListInqReqInfo-->ReadAll KeyData", string(keyData))

					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->ReadAll")
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err)
						return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					metaMafiaClient, err := metamafia.NewMetamafia(ethcommon.HexToAddress(smctrtAddr), ethsdk)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->NewMetamafia")
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
						return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					auth, err := bind.NewTransactor(strings.NewReader(string(keyData)), password)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->NewTransactor")
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, err.Error())
						return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					gasFeeCap, err := ethsdk.SuggestGasPrice(context.TODO())
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SuggestGasPrice")
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					// https://geth.ethereum.org/docs/dapp/native-bindings의 Accessing an Ethereum contract쪽 내용대로 따라했으나
					// 아래처럼 gasPrice를 별도로 지정해주지 않으면 "transaction type not supported" 에러를 받음
					// 해결법 https://stackoverflow.com/questions/69934685/transaction-type-not-supported-when-trying-to-deploy-a-simple-contract-using-g
					auth.GasPrice = gasFeeCap

					trmsTkn := rcvCoinQnt.Mul(decimal.NewFromInt(100000000)).BigInt()

					tx, err = metaMafiaClient.Transfer(auth, ethcommon.HexToAddress(pWltTknWdrwReq.RcvWltAddr), trmsTkn)

					// 트랜잭션 포맷을 맞춰주기위해 변환
					// tx = klaytnsdkutility.ConvertTxEth(ethTx, common.HexToAddress(wltAddr))

				}

				// 트랜잭션 상태 확인
				var (
					txStatus = "WL00300003"
					receipt  *klaytnsdkbmlcommon.ReceiptNew
					hashStr  string
				)

				for i := 0; i < 3; i++ {
					time.Sleep(1 * time.Second)

					switch blkchnDvCd {
					case bcnmafiacommon.ChainEthereum:
						ethTx, ok := tx.(*ethTypes.Transaction)
						if !ok {
							utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->convert tx interface{} to *ethTypes.Transaction")
							utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
							return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
						}

						hashStr = ethTx.Hash().Hex()

						isChecked, txByHash := ethsdkservice.CheckTxHash(ethTx, ethsdk, context.TODO())
						if isChecked {
							receipt, _ = ethsdkservice.GetTransactionReceiptNew(ethTx.Hash(), ethsdk, context.TODO())
							receipt.From = common.HexToAddress(pWltTknWdrwReq.RcvWltAddr)
							receipt.To = (*common.Address)(txByHash.To())
							effectiveGasPrice, err := txByHash.EffectiveGasTip(nil)
							if err != nil {
								utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->EffectiveGasTip")
								utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
								return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
							}
							receipt.EffectiveGasPrice = effectiveGasPrice.Uint64()

							txStatus = klaytnsdkservice.CheckReceiptStatus(ethTx.Hash().String(), receipt, err)
						}

					case bcnmafiacommon.ChainKlaytn:
						klayTx, ok := tx.(*web3.Transaction)
						if !ok {
							utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->convert tx interface{} to *ethTypes.Transaction")
							utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013)
							return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
						}

						hashStr = klayTx.Hash.Hex()

						if klaytnsdkservice.CheckTxHash(klayTx, client) {
							receipt, err = klaytnsdkservice.GetTransactionReceiptNew(klayTx.Hash)
							txStatus = klaytnsdkservice.CheckReceiptStatus(klayTx.Hash.String(), receipt, err)
						}

					}

					// 성공 혹은 실패일 때는 루프 탈출
					if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
						break
					}
				}

				wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
					TrscRegId:    utility.MakeBizID("T", 5),
					BlkchnDvCd:   blkchnDvCd,
					CoinTknCd:    pWltTknWdrwReq.CoinTknCd,
					TrmsDvCd:     trmsDvCd,
					TrmsStCd:     txStatus,
					WdrwMmbRegId: pMmbInfo.MmbRegId,
					WdrwWltAddr:  wltAddr[2:],
					RcvMmbRegId:  targetRegId,
					RcvWltAddr:   pWltTknWdrwReq.RcvWltAddr[2:],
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

				switch txStatus {
				case bcnmafiacommon.TxStatusP:
					hashString := hashStr
					utility.PrintLog(bcncommon.SystemLogInfo, "KlytWltWdrwReqJob-->pending job", hashString+" is pending")

					rClient := utility.RedisInit()
					defer rClient.Close()

					redisValue := klaytnsdkbmlcommon.ValuesForBatch{
						WltRegSeq: wltRegSeq,
						Function:  funcName,
					}
					if err := rClient.SetKey("K"+hashString, redisValue, 0); err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", err.Error())
					}
				case bcnmafiacommon.TxStatusS:
					// 지갑 거래 정보 테이블에 실제사용된 수수료 입력
					realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
					trmsCoinComm, err := decimal.NewFromString(realTxFee)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					wltTrscInfo.TrmsCoinComm = trmsCoinComm

					if strings.Compare(blkchnDvCd, pWltTknWdrwReq.RcvBlkchnDvCd) == 0 {
						// 외부 출금 정책 테이블에 출금횟수 +1했을 때 외부 출금 처리 상태 코드결과 조회
						updateTcnt := extnTcnt + 1

						var updateExtnStCd string
						dbExtnPlcyInfo := db.Select("extn_wdrw_proc_st_cd")
						dbExtnPlcyInfo = dbExtnPlcyInfo.Table("extn_wdrw_plcy")
						dbExtnPlcyInfo = dbExtnPlcyInfo.Where("? BETWEEN extn_wdrw_str_tcnt AND extn_wdrw_end_tcnt AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", updateTcnt, blkchnDvCd, pWltTknWdrwReq.CoinTknCd)
						dbExtnPlcyInfo = dbExtnPlcyInfo.Limit(1).Find(&updateExtnStCd)
						if err := dbExtnPlcyInfo.Error; err != nil {
							utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbExtnPlcyInfo.Find")
							utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
							return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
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
						dbWltUpdates = dbWltUpdates.Where("mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, blkchnDvCd, pWltTknWdrwReq.CoinTknCd)
						dbWltUpdates = dbWltUpdates.Updates(mmbWlt)
						if err := dbWltUpdates.Error; err != nil {
							utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltUpdates.Updates", "mmbWlt: ", mmbWlt)
							utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
							return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
						}
					}
				}

				updateSenderCoin := holdCoinQnt.Sub(rcvCoinQnt)

				// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
				dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pWltTknWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
					"hold_coin_qnt": updateSenderCoin,
					"moddt":         srvrTime,
				})

				if err := dbWltInfoUpdateTransfer.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", "updateSenderCoin: ", updateSenderCoin, "srvrTime: ", srvrTime)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
				}

				/*
					실제 체인상의 코인 혹은 토큰 밸런스 가져오는 프로세스
				*/
				updateMap := map[string]interface{}{
					"moddt": srvrTime,
				}

				switch pWltTknWdrwReq.CoinTknCd {
				case bcnmafiacommon.CoinTknEth:
					// 체인상 코인 가져옴
					balance, err := ethsdk.BalanceAt(context.TODO(), ethcommon.HexToAddress(bizWltAddr), nil)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->BalanceAt", "bizWltAddr: ", bizWltAddr)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					var coinTknBalance string

					balanceStr := balance.String()
					if strings.Compare(balanceStr, "0") == 0 {
						coinTknBalance = "0.0"
					} else {
						base := balanceStr[:len(balanceStr)-18]
						back := balanceStr[len(base):]

						coinTknBalance = base + "." + back
					}

					holdBalance, err := decimal.NewFromString(coinTknBalance)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "coinTknBalance: ", coinTknBalance)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}
					updateMap["hold_coin_qnt"] = holdBalance

				case bcnmafiacommon.CoinTknKlay:
					// 체인상 코인 가져옴
					balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetBalance", "bizWltAddr: ", bizWltAddr)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					var coinTknBalance string

					balanceStr := balance.String()
					if strings.Compare(balanceStr, "0") == 0 {
						coinTknBalance = "0.0"
					} else {
						base := balanceStr[:len(balanceStr)-18]
						back := balanceStr[len(base):]

						coinTknBalance = base + "." + back
					}

					holdBalance, err := decimal.NewFromString(coinTknBalance)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "coinTknBalance: ", coinTknBalance)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}
					updateMap["hold_coin_qnt"] = holdBalance

				case bcnmafiacommon.CoinTknKlayMafi:
					// 체인상 토큰 가져옴
					balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
						Account: bizWltAddr,
						To:      smctrtAddr,
					}

					_, holdTknDec, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "BC00300001", 8, client)
					if strings.Compare(errMsg, "") != 0 {
						utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", "balanceOfForm: ", balanceOfForm)
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					// 보유 토큰
					updateMap["hold_tkn_qnt"] = holdTknDec

				case bcnmafiacommon.CoinTknEthMafi:
					// 체인상 토큰 가져옴
					from := ethcommon.HexToAddress(bizWltAddr)
					metaMafiaClient, err := metamafia.NewMetamafia(ethcommon.HexToAddress(smctrtAddr), ethsdk)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->NewMetamafia", "from: ", from.String())
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					holdTkn, err := metaMafiaClient.BalanceOf(nil, from)
					if err != nil {
						utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", "from: ", from.String())
						utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
						return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
					}

					// 보유 토큰
					updateMap["hold_tkn_qnt"] = decimal.NewFromBigInt(holdTkn, -8)
				}

				// 업무 지갑에 보유코인수량 변경 반영
				dbWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, blkchnDvCd).UpdateColumns(updateMap)
				if err := dbWltInfoUpdateReceiver.Error; err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "updateMap: ", updateMap)
					utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
					return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.WltTknWdrwReqReply{}
				}
			}
		}

		// 회원 지갑 거래 정보 생성
		if tx := db.Create(&wltTrscInfo); tx.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create", "wltTrscInfo: ", wltTrscInfo)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
			return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.WltTknWdrwReqReply{}
		}

		dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
		cdInfoRow := dbCdInfo.Row()

		if err := cdInfoRow.Err(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->cdInfoRow")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
			return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltTknWdrwReqReply{}
		}

		if err := cdInfoRow.Scan(&ret.TrmsStNm); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->cdInfoRowScan")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
			return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.WltTknWdrwReqReply{}
		}
		ret.TrmsStCd = wltTrscInfo.TrmsStCd
	}

	return true, "", "", ret
}

func IsEnoughEthMafi() {

}

func isEnoughKlayMafi() {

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

		from := ethcommon.HexToAddress(execTxInfo.Account)
		metaMafiaClient, err := metamafia.NewMetamafia(ethcommon.HexToAddress(execTxInfo.To), client)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->NewMetamafia", err.Error())
			return false
		}

		holdTkn, err = metaMafiaClient.BalanceOf(nil, from)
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

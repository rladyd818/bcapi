package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"context"
	"database/sql"
	"math/big"
	"math/rand"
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

	// 회원에 해당하는 지갑이 이미 생성되어있는지 확인
	var mmbWlts []dbmlmafiawlt.MmbWlt
	dbExistsWlt := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = ?", pMmbInfo.MmbRegId, bcnmafiacommon.ChainKlaytn).Scan(&mmbWlts)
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
	isOk, errMsg, account, hashed := klaytnsdkservice.CreateAccount(pMmbInfo.MmbRegId, seqStr, bcnmafiacommon.ChainKlaytn, pMmbInfo.Ci)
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
	keyPath := filepath.Join(bcnmafiacommon.ChainKlaytn, pMmbInfo.MmbRegId, address+".json")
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

	// mmb_wlt 테이블에 쓸 데이터 작성
	var mmbWltData []dbmlmafiawlt.MmbWlt
	for i := 0; i < 2; i++ {

		var wltNm, coinTknCd string
		switch i {
		case 0:
			wltNm = "Klaytn"
			coinTknCd = bcnmafiacommon.CoinTknKlay
		case 1:
			wltNm = "Mafi"
			coinTknCd = bcnmafiacommon.CoinTknMafi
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
			BlkchnDvCd:       bcnmafiacommon.ChainKlaytn,
			CoinTknCd:        coinTknCd,
			WltNm:            wltNm,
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
	dbSmctrtInfo := db.Table("smctrt_info").Where("blkchn_dv_cd = ? AND smctrt_st_cd = 'BC00400001'", bcnmafiacommon.ChainKlaytn).Scan(&smctrtInfos)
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

	// 회원이 가진 지갑을 모두 가져옴
	var mmbWltInfo []dbmlmafiawlt.MmbWlt
	dbWltInfo := db.Model(dbmlmafiawlt.MmbWlt{})
	dbWltInfo = dbWltInfo.Select("coin_tkn_cd, wlt_addr, prvkey_file_path, wlt_psw, hold_coin_qnt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mi.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	if tx := dbWltInfo.Scan(&mmbWltInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Scan", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, tx.Error.Error())
		return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.MmbWltListInqReply{}
	} else if tx.RowsAffected == 0 {
		// 지갑이 존재하지 않는게 에러는 아니므로 로그를 남기고 true반환
		utility.PrintLog(bcncommon.SystemLogInfo, "MmbWltListInqReqInfo-->Scan", "회원이 가진 지갑이 없음")
		return true, "", "", bmlmafiawlt.MmbWltListInqReply{WltList: make([]bmlmafiawlt.WltList, 0)}
	}

	var ret bmlmafiawlt.MmbWltListInqReply
	for _, mmbWlt := range mmbWltInfo {

		var (
			coinTknNm, imgUrl, prtsComCd string
			wlt                          bmlmafiawlt.WltList
		)

		dbComCdInfo := db.Select("com_cd_info.com_cd_nm as coin_tkn_nm, refn_value_1 as coin_tkn_img_url, prts_com_cd")
		dbComCdInfo = dbComCdInfo.Table("com_cd_info")
		dbComCdInfo = dbComCdInfo.Joins("JOIN com_cd_grp ON com_cd_grp.com_cd_grp_id = com_cd_info.com_cd_grp_id")
		dbComCdInfo = dbComCdInfo.Where("com_cd_info.use_yn = 'y' AND com_cd_grp.use_yn = 'y' AND com_cd_info.com_cd_grp_id = 'BC002' AND com_cd = ?", mmbWlt.CoinTknCd)
		row := dbComCdInfo.Row()
		if err := row.Err(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Row")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.MmbWltListInqReply{}
		}

		err := row.Scan(&coinTknNm, &imgUrl, &prtsComCd)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Scan")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.MmbWltListInqReply{}
		}

		wlt.CoinTknCd = mmbWlt.CoinTknCd
		wlt.CoinTknImgUrl = imgUrl
		wlt.CoinTknNm = coinTknNm
		wlt.HoldCoinQnt = mmbWlt.HoldCoinQnt.String()

		ret.WltList = append(ret.WltList, wlt)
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
	dbWltTrscInfo = dbWltTrscInfo.Table("mmb_wlt_trsc_info")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN mmb_wlt ON mmb_wlt.coin_tkn_cd = mmb_wlt_trsc_info.coin_tkn_cd and mmb_wlt.wlt_addr = mmb_wlt_trsc_info.wdrw_wlt_addr or mmb_wlt.wlt_addr = mmb_wlt_trsc_info.rcv_wlt_addr")
	dbWltTrscInfo = dbWltTrscInfo.Where("mmb_wlt_trsc_info.coin_tkn_cd = ? and mmb_reg_id = (select mmb_reg_id from mmb_info where mmb_no = ?)", pMmbWltDptwdlListInq.CoinTknCd, pMmbWltDptwdlListInq.MmbNo)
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
func KlytWltWdrwReqJob(db *gorm.DB, pKlytWltWdrwReq *bmlmafiawlt.KlytWltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiawlt.KlytWltWdrwReqReply) {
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

	targetSubQuery := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pKlytWltWdrwReq.RcvWltAddr[2:], bcnmafiacommon.ChainKlaytn, pKlytWltWdrwReq.CoinTknCd)
	targetSubQuery2 := db.Select("hold_coin_qnt").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pKlytWltWdrwReq.RcvWltAddr[2:], bcnmafiacommon.ChainKlaytn, pKlytWltWdrwReq.CoinTknCd)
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
	rcvCoinQntFloat := new(big.Float)
	rcvCoinQntFloat.SetString(pKlytWltWdrwReq.RcvCoinQnt)

	// 회원지갑에 보유한 밸런스
	holdCoinQntFloat := holdCoinQnt.BigFloat()

	// 전송자가 가진 금액보다 전송하려는 금액이 더 큰 경우
	if rcvCoinQntFloat.Cmp(holdCoinQntFloat) > 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->balance cmp")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "hold: "+holdCoinQnt.String()+", transfer: "+rcvCoinQntFloat.String())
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
	maxWdrwQnt := strconv.FormatInt(extnWdrwPlcy.MaxWdrwPosbQnt, 10)
	maxWdrwQntFloat := new(big.Float)
	maxWdrwQntFloat.SetString(maxWdrwQnt)

	// 전송하려는 금액이 정책상 최대 전송 가능 금액보다 큰 경우
	originExtnStCd := extnStCd
	if rcvCoinQntFloat.Cmp(maxWdrwQntFloat) > 0 {
		extnStCd = "WL00500001" // 안전출금 대상으로 전환
	}

	var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo
	// 내부 회원간 전송
	if strings.Compare(targetRegId, "") != 0 {
		afterTransferQnt := big.NewFloat(0).Sub(holdCoinQntFloat, rcvCoinQntFloat)
		afterReceiveQnt := big.NewFloat(0).Add(targetCoinQnt.BigFloat(), rcvCoinQntFloat)

		var trmsDvCd string
		if strings.Compare(pKlytWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 {
			trmsDvCd = bcnmafiacommon.SendTypeCoin // Coin
		} else if strings.Compare(pKlytWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknMafi) == 0 {
			trmsDvCd = bcnmafiacommon.SendTypeToken // ERC20
		}

		trmsCoin, err := decimal.NewFromString(pKlytWltWdrwReq.RcvCoinQnt)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "receive_coin_quantity", pKlytWltWdrwReq.RcvCoinQnt)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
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
			TrmsCoin:     trmsCoin,
			TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
			TrsnId:       "",
			MmbRegId:     pMmbInfo.MmbRegId,
			WltTrscNo:    utility.MakeBizNumber("W", 19),
			WltRegSeq:    wltRegSeq,
			InoutDvCd:    "CM00600001",
			TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
		}

		updateSenderCoin, err := decimal.NewFromString(afterTransferQnt.String())
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "afterTransferQnt", afterTransferQnt.String())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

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

		updateReceiverCoin, err := decimal.NewFromString(afterReceiveQnt.String())
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "afterReceiveQnt", afterReceiveQnt.String())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 수령자)
		dbWltInfoUpdateReceiver := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", targetRegId, pKlytWltWdrwReq.CoinTknCd, blkchnDvCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": updateReceiverCoin,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "updateReceiverCoin: ", updateReceiverCoin, "srvrTime: ", srvrTime)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}
	}

	// 외부로 전송일 때
	// 회원의 외부 출금 처리 상태 코드 확인
	switch extnStCd {
	case "WL00500001":
		// 안전출금대상 - 관리자 승인시 출금

		afterTransferQnt := big.NewFloat(0).Sub(holdCoinQntFloat, rcvCoinQntFloat)
		// afterReceiveQnt := big.NewFloat(0).Add(targetCoinQnt.BigFloat(), rcvCoinQntFloat)

		var trmsDvCd string
		if strings.Compare(pKlytWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknKlay) == 0 {
			trmsDvCd = bcnmafiacommon.SendTypeCoin // Coin
		} else if strings.Compare(pKlytWltWdrwReq.CoinTknCd, bcnmafiacommon.CoinTknMafi) == 0 {
			trmsDvCd = bcnmafiacommon.SendTypeToken // ERC20
		}

		trmsCoin, err := decimal.NewFromString(pKlytWltWdrwReq.RcvCoinQnt)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "receive_coin_quantity", pKlytWltWdrwReq.RcvCoinQnt)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

		wltTrscInfo = dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:    utility.MakeBizID("T", 5),
			BlkchnDvCd:   blkchnDvCd,
			CoinTknCd:    pKlytWltWdrwReq.CoinTknCd,
			TrmsDvCd:     trmsDvCd,
			TrmsStCd:     "WL00300004", // 전송요청
			WdrwMmbRegId: pMmbInfo.MmbRegId,
			WdrwWltAddr:  wltAddr[2:],
			RcvMmbRegId:  targetRegId,
			RcvWltAddr:   pKlytWltWdrwReq.RcvWltAddr[2:],
			SmctrtAddr:   "",
			TrmsCoin:     trmsCoin,
			TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
			TrsnId:       "",
			MmbRegId:     pMmbInfo.MmbRegId,
			WltTrscNo:    utility.MakeBizNumber("W", 19),
			WltRegSeq:    wltRegSeq,
			InoutDvCd:    "CM00600001",
			TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
		}

		updateSenderCoin, err := decimal.NewFromString(afterTransferQnt.String())
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "afterTransferQnt", afterTransferQnt.String())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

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

		// 회원 지갑 거래 정보 생성
		if tx := db.Create(&wltTrscInfo); tx.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
			return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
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
		dbBizWltInfo := db.Select("biz_wlt_reg_id, wlt_addr, wlt_psw, hold_coin_qnt, hold_tkn_qnt").Table("biz_wlt").Where("blkchn_dv_cd = ? AND biz_wlt_reg_id = ?", bcnmafiacommon.ChainKlaytn, bizWltRegId).Scan(&bizWlt)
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
		transferFee := new(big.Float)
		transferFee.SetString(pKlytWltWdrwReq.TrmsComm)

		var tx *web3.Transaction
		var coin decimal.Decimal
		var trmsDvCd, sendCoinTknErrMsg, funcName string
		// 코인인지 토큰인지에 따라서 작업 분기
		switch pKlytWltWdrwReq.CoinTknCd {
		case bcnmafiacommon.CoinTknKlay:

			funcName = "coinTransfer"
			smctrtAddr = ""
			trmsDvCd = bcnmafiacommon.SendTypeCoin
			sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{
				Account:  wltAddr,
				To:       pKlytWltWdrwReq.RcvWltAddr,
				RegID:    pMmbInfo.MmbRegId,
				Path:     keyPath,
				Value:    pKlytWltWdrwReq.RcvCoinQnt,
				Bucket:   bcnmafiacommon.MafiaBucketBwKeyFile,
				Password: password,
			}

			// 트랜잭션 수수료 + 전송 금액
			sendBalance := big.NewFloat(0).Add(rcvCoinQntFloat, transferFee)

			// 체인에 실제 밸런스 확인
			isOkReal := IsEnoughRealCoins(bizWltAddr, sendBalance, client)
			if !isOkReal {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", "bizWltAddr: ", bizWltAddr, "sendBalance: ", sendBalance.String())
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// 업무 지갑 테이블에 밸런스 확인
			isOkTable := IsEnoughCoinTkn(BizHoldCoinQntFloat, sendBalance, client)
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

		case bcnmafiacommon.CoinTknMafi:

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
			isOkRealBalance := IsEnoughRealCoins(bizWltAddr, transferFee, client)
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
			isOkTable := IsEnoughCoinTkn(BizHoldTknQntFloat, rcvCoinQntFloat, client)
			if !isOkTable {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", "BizHoldTknQntFloat: ", BizHoldTknQntFloat.String(), "rcvCoinQntFloat: ", rcvCoinQntFloat)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// 토큰전송
			tx, coin, sendCoinTknErrMsg = SendToken2(execTxInfo, pKlytWltWdrwReq.RcvWltAddr, pKlytWltWdrwReq.RcvCoinQnt, client)
			if strings.Compare(sendCoinTknErrMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendToken", "execTxInfo: ", execTxInfo, "rcvWltAddr: ", pKlytWltWdrwReq.RcvWltAddr, "RcvCoinQnt: ", pKlytWltWdrwReq.RcvCoinQnt)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
				return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}
		}

		// 트랜잭션 상태 확인
		var (
			txStatus = "WL00300003"
			receipt  *klaytnsdkbmlcommon.ReceiptNew
		)

		for i := 0; i < 3; i++ {
			time.Sleep(1 * time.Second)

			if klaytnsdkservice.CheckTxHash(tx, client) {
				receipt, err = klaytnsdkservice.GetTransactionReceiptNew(tx.Hash)
				txStatus = klaytnsdkservice.CheckReceiptStatus(tx.Hash.String(), receipt, err)

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}
		}

		trmsCoinComm, err := decimal.NewFromString(pKlytWltWdrwReq.TrmsComm)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", "trmsComm: ", pKlytWltWdrwReq.TrmsComm)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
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
			TrmsCoinComm: trmsCoinComm, // 코인전송 수수료는 고정
			TrsnId:       tx.Hash.Hex()[2:],
			MmbRegId:     pMmbInfo.MmbRegId,
			WltTrscNo:    utility.MakeBizNumber("W", 19),
			WltRegSeq:    wltRegSeq,
			InoutDvCd:    "CM00600001",
			TrmsReqdt:    sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:       sql.NullTime{Time: srvrTime, Valid: true},
		}

		switch txStatus {
		case bcnmafiacommon.TxStatusP:
			hashString := tx.Hash.Hex()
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

		afterTransferQnt := big.NewFloat(0).Sub(holdCoinQntFloat, rcvCoinQntFloat)
		updateSenderCoin, err := decimal.NewFromString(afterTransferQnt.String())
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", "holdCoinQntFloat: ", holdCoinQntFloat.String(), "rcvCoinQntFloat: ", rcvCoinQntFloat.String(), "afterTransferQnt: ", afterTransferQnt.String())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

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

		case bcnmafiacommon.CoinTknMafi:
			// 체인상 토큰 가져옴
			balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
				Account: bizWltAddr,
				To:      smctrtAddr,
			}

			holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "BC00300001", client)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", "balanceOfForm: ", balanceOfForm)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// 보유 토큰
			updateMap["hold_tkn_qnt"] = decimal.NewFromInt(holdTkn)
		}

		// 업무 지갑에 보유코인수량 변경 반영
		dbWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, blkchnDvCd).UpdateColumns(updateMap)
		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "updateMap: ", updateMap)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

		// 회원 지갑 거래 정보 생성
		if tx := db.Create(&wltTrscInfo); tx.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create", "wltTrscInfo: ", wltTrscInfo)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
			return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}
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

// 실제 체인상에 보유중인 코인 확인
func IsEnoughRealCoins(account string, sendBalance *big.Float, client web3.Client) bool {
	balance, err := client.GetBalance(context.Background(), account, nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealBalance-->GetBalance", err.Error())
		return false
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
func IsEnoughCoinTkn(holdBalance *big.Float, sendBalance *big.Float, client web3.Client) bool {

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
func IsEnoughRealTokens(execTxInfo klaytnsdkbmlcommon.ExecTxInfo, smctrtAddr string, sendBalance *big.Int, client web3.Client) bool {
	balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
		Account: execTxInfo.Account,
		To:      smctrtAddr,
	}

	holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, execTxInfo.ContractType, client)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", errMsg)
		return false
	}

	// 보유 밸런스
	holdBalance := new(big.Int)
	holdBalance.SetInt64(holdTkn)

	// 전송자가 가진 금액보다 (전송하려는 금액 + 수수료)가 더 큰 경우
	if sendBalance.Cmp(holdBalance) > 0 {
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

	return sendTknTx, coin, ""
}

// SendToken 토큰전송
func SendToken(execTxInfo klaytnsdkbmlcommon.ExecTxInfo, smctrtAddr string, value string, client web3.Client) (*web3.Transaction, decimal.Decimal, string) {
	balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
		Account: execTxInfo.Account,
		To:      smctrtAddr,
	}

	holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, execTxInfo.ContractType, client)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SendToken-->BalanceOf", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}

	sendBalance, err := strconv.ParseInt(value, 0, 64)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SendToken-->ParseInt", err.Error())
		return &web3.Transaction{}, decimal.Decimal{}, err.Error()
	}

	// 전송자가 가진 금액보다 전송하려는 금액이 더 큰 경우
	if sendBalance > holdTkn {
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
		sendTknTx, txErrMsg = klaytnsdkservice.ExecTx(execTxInfo, client, common.HexToAddress(execTxInfo.To), big.NewInt(sendBalance))
		utility.PrintLog(bcncommon.SystemLogInfo, "SendToken-->ExecTx")
	case 1:
		// EIP-1559
		sendTknTx, txErrMsg = klaytnsdkservice.ExecNewTx(execTxInfo, client, common.HexToAddress(execTxInfo.To), big.NewInt(sendBalance))
		utility.PrintLog(bcncommon.SystemLogInfo, "SendToken-->ExecTxNew")
	}

	if strings.Compare(txErrMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SendToken-->result", txErrMsg)
		return &web3.Transaction{}, decimal.Decimal{}, txErrMsg
	}
	coin := decimal.NewFromInt(sendBalance)

	return sendTknTx, coin, ""
}

package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"context"
	"fmt"
	"math/big"
	"math/rand"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"

	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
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
	dbExistsWlt := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND blkchn_dv_cd = 'BC00100001'", pMmbInfo.MmbRegId).Scan(&mmbWlts)
	if err := dbExistsWlt.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbWltRegSeq.Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900003, err.Error())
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
	isOk, errMsg, account, hashed := klaytnsdkservice.CreateAccount(pMmbInfo.MmbRegId, seqStr, "BC00100001", pMmbInfo.Ci)
	if !isOk {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->CreateAccount")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, errMsg)
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}
	address := account.Address.Hex()

	LocalkeyPath := account.URL.Path
	utility.PrintLog(bcncommon.SystemLogDebug, "CreateAccount->account.URL.Path", LocalkeyPath)

	// api 성공 실패여부와 관계없이 로컬에 생성된 키파일 삭제
	defer klaytnsdkutility.DeleteLocalKeyFile(LocalkeyPath)

	// Presigned업로드 URL가져옴
	keyPath := filepath.Join("BC00100001", pMmbInfo.MmbRegId, address+".json")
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
	getKeyErr := rClient.GetKey("BWMWBC00100001", &idx) // 업무 지갑 회원 지갑 생성용 라우팅키
	if getKeyErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->rClient.GetKey")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, getKeyErr.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	var bizWlts []dbmlmafiacommon.BizWlt
	dbBizWlts := db.Table("biz_wlt").Order("regdt").Scan(&bizWlts)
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
			coinTknCd = "BC00200002"
		case 1:
			wltNm = "Mafi"
			coinTknCd = "BC00200003"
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
			MmbRegId:    pMmbInfo.MmbRegId,
			WltRegSeq:   wltRegSeq[i], // 지금 WltRegSeq은 static임 나중에 seq매겨서 가도록 바꿔야됨
			BlkchnDvCd:  "BC00100001",
			CoinTknCd:   coinTknCd,
			WltNm:       wltNm,
			WltStCd:     "WL00100001",
			WltAddr:     address[2:],
			WltPsw:      password,
			HoldCoinQnt: decimal.Decimal{},
			BizWltRegId: bizWltRegID,
			Regdt:       srvrTime,
			Regr:        "",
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

	dbWltTrscInfo := db.Select("trmsdt, trsn_id, (SELECT com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL003' AND com_cd = trms_st_cd) as trms_st_nm")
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
		wltAddr, smctrtAddr, blkchnDvCd, targetRegId, bizWltRegId string
		targetCoinQnt                                             decimal.Decimal
		holdCoinQnt                                               decimal.Decimal
	)

	// 입금지갑 주소가 0x로 시작하는지 확인
	if !strings.HasPrefix(pKlytWltWdrwReq.RcvWltAddr, "0x") {
		pKlytWltWdrwReq.RcvWltAddr = "0x" + pKlytWltWdrwReq.RcvWltAddr
	}

	targetSubQuery := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND blkchn_dv_cd = 'BC00100001' AND coin_tkn_cd = ?", pKlytWltWdrwReq.RcvWltAddr[2:], pKlytWltWdrwReq.CoinTknCd)
	targetSubQuery2 := db.Select("hold_coin_qnt").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND blkchn_dv_cd = 'BC00100001' AND coin_tkn_cd = ?", pKlytWltWdrwReq.RcvWltAddr[2:], pKlytWltWdrwReq.CoinTknCd)
	dbWltInfo := db.Select("wlt_addr, smctrt_addr, mmb_wlt.blkchn_dv_cd, hold_coin_qnt, biz_wlt_reg_id, IFNULL((?), ''), IFNULL((?), 0)", targetSubQuery, targetSubQuery2)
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
	err := row.Scan(&wltAddr, &smctrtAddr, &blkchnDvCd, &holdCoinQnt, &bizWltRegId, &targetRegId, &targetCoinQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Scan")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900010Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}
	wltAddr = "0x" + wltAddr

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010)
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
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "보유: "+holdCoinQnt.String()+", 전송: "+rcvCoinQntFloat.String())
		return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo

	// 입금 지갑주소가 플랫폼 내의 회원인지 외부지갑인지 확인
	if strings.Compare(targetRegId, "") != 0 {
		// 내부거래

		afterTransferQnt := big.NewFloat(0).Sub(holdCoinQntFloat, rcvCoinQntFloat)
		afterReceiveQnt := big.NewFloat(0).Add(targetCoinQnt.BigFloat(), rcvCoinQntFloat)

		var trmsStCd string
		if strings.Compare(pKlytWltWdrwReq.CoinTknCd, "BC00200002") == 0 {
			trmsStCd = "WL00200001" // Coin
		} else if strings.Compare(pKlytWltWdrwReq.CoinTknCd, "BC00200003") == 0 {
			trmsStCd = "WL00200002" // ERC20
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
			TrmsDvCd:     trmsStCd,
			TrmsStCd:     "WL00300002",
			WdrwMmbRegId: pMmbInfo.MmbRegId,
			WdrwWltAddr:  wltAddr[2:],
			RcvMmbRegId:  targetRegId,
			RcvWltAddr:   pKlytWltWdrwReq.RcvWltAddr[2:],
			SmctrtAddr:   "",
			TrmsCoin:     trmsCoin,
			TrmsCoinComm: decimal.NewFromFloat(0), // 코인전송 수수료는 고정
			TrsnId:       "",
			InoutDvCd:    "CM00600001",
			Trmsdt:       srvrTime,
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
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns")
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
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", "mmb_reg_id", targetRegId, "coin_token_code", pKlytWltWdrwReq.CoinTknCd, "blockchain_div_code", blkchnDvCd)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}
	} else {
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
		dbBizWltInfo := db.Select("biz_wlt_reg_id, wlt_addr, wlt_psw, hold_coin_qnt, hold_tkn_qnt").Table("biz_wlt").Where("blkchn_dv_cd = 'BC00100001' AND biz_wlt_reg_id = ?", bizWltRegId).Scan(&bizWlt)
		if err := dbBizWltInfo.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbBizWltInfo.Scan")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

		// 업무지갑을 찾을 수 없는 경우도 오류로 간주
		if dbBizWltInfo.RowsAffected == 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbBizWltInfo.RowsAffected", dbBizWltInfo.RowsAffected)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, dbBizWltInfo.RowsAffected)
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

		bizWltAddr := "0x" + bizWlt.WltAddr
		keyPath := filepath.Join(blkchnDvCd, bizWltAddr, bizWltAddr+".json")

		// password 복호화
		password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetPassword", errMsg)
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
		var trmsDvCd, sendCoinTknErrMsg string
		// 코인인지 토큰인지에 따라서 작업 분기
		switch pKlytWltWdrwReq.CoinTknCd {
		case "BC00200002":

			smctrtAddr = ""
			trmsDvCd = "WL00200001"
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
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", isOkReal)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// 업무 지갑 테이블에 밸런스 확인
			isOkTable := IsEnoughCoinTkn(BizHoldCoinQntFloat, sendBalance, client)
			if !isOkTable {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", isOkTable)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// 코인전송
			tx, coin, sendCoinTknErrMsg = SendCoin2(sendCoinInfo, client)
			if strings.Compare(sendCoinTknErrMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendCoin", sendCoinTknErrMsg)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
				return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

		case "BC00200003":

			// Mafi
			trmsDvCd = "WL00200002"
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
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", isOkRealBalance)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkRealBalance)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			rcvCoinQntInt := new(big.Int)
			rcvCoinQntInt.SetString(pKlytWltWdrwReq.RcvCoinQnt, 0)

			// 컨트랙트에 실제 밸런스 확인
			isOkReal := IsEnoughRealTokens(execTxInfo, smctrtAddr, rcvCoinQntInt, client)
			if !isOkReal {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughRealCoins", isOkReal)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkReal)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// 업무 지갑 테이블에 밸런스 확인
			isOkTable := IsEnoughCoinTkn(BizHoldTknQntFloat, rcvCoinQntFloat, client)
			if !isOkTable {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", isOkTable)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, isOkTable)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// 토큰전송
			tx, coin, sendCoinTknErrMsg = SendToken2(execTxInfo, pKlytWltWdrwReq.RcvWltAddr, pKlytWltWdrwReq.RcvCoinQnt, client)
			if strings.Compare(sendCoinTknErrMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendToken", sendCoinTknErrMsg)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
				return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}
		}

		// 트랜잭션 상태 확인
		txStatus := CheckTxStatus(tx, client)

		trmsCoinComm, err := decimal.NewFromString(pKlytWltWdrwReq.TrmsComm)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->IsEnoughCoins", err.Error())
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
			InoutDvCd:    "CM00600001",
			Trmsdt:       srvrTime,
		}

		if txStatus == "WL003000001" {
			hashString := tx.Hash.Hex()
			utility.PrintLog(bcncommon.SystemLogInfo, "KlytWltWdrwReqJob-->pending job", hashString+" is pending")

			rClient := utility.RedisInit()
			defer rClient.Close()

			if err := rClient.SetKey("K"+hashString, srvrTime.String(), 0); err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", err.Error())
			}
		}

		afterTransferQnt := big.NewFloat(0).Sub(holdCoinQntFloat, rcvCoinQntFloat)
		updateSenderCoin, err := decimal.NewFromString(afterTransferQnt.String())
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
		dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pKlytWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": updateSenderCoin,
			"moddt":         srvrTime,
		})

		if err := dbWltInfoUpdateTransfer.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", err.Error())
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
		case "BC00200002":
			// 체인상 코인 가져옴
			balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->GetBalance", err.Error())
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
				utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", err.Error())
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}
			updateMap["hold_coin_qnt"] = holdBalance

		case "BC00200003":
			// 체인상 토큰 가져옴
			balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
				Account: bizWltAddr,
				To:      smctrtAddr,
			}

			holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "BC00300001", client)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "IsEnoughRealTokens-->BalanceOf", errMsg)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, errMsg)
				return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

			// 보유 토큰
			updateMap["hold_tkn_qnt"] = decimal.NewFromInt(holdTkn)
		}

		// 업무 지갑에 보유코인수량 변경 반영
		dbWltInfoUpdateReceiver := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, blkchnDvCd).UpdateColumns(updateMap)

		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}
	}

	// 회원 지갑 거래 정보 생성
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900011, err.Error())
		return false, bcnmafiacommon.E000900011, bcnmafiacommon.E000900011Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
	cdInfoRow := dbCdInfo.Row()

	if err := cdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->cdInfoRow", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	if err := cdInfoRow.Scan(&ret.TrmsStNm); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->cdInfoRowScan", err.Error())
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

// CheckTxStatus 3초동안 transaction의 pending상태여부와 receipt의 status상태를 확인하여 전송상태코드를 반환한다.
func CheckTxStatus(tx *web3.Transaction, client web3.Client) string {
	txStatus := "WL00300001" // 전송중
	for i := 0; i < 3; i++ {
		time.Sleep(1 * time.Second)

		/*
			** 트랜잭션 해쉬에 있는 input data decode **
			https://ethereum.stackexchange.com/questions/29809/how-to-decode-input-data-with-abi-using-golang
		*/

		txByHash, err := client.GetTransactionByHash(context.Background(), tx.Hash)
		switch err {
		case web3.NotFoundErr:
			utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", "block not created yet")
		case nil:
			if txByHash == nil {
				utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", "txByHash is nil")
			} else if txByHash.BlockNumber == nil {
				utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", "transaction '"+tx.Hash.String()+"' is nil")
			}
		default:
			utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", err.Error())
		}

		// notFoundErr는 아직 receipt가 생성되지 않은 상태
		// pending일지 fail일지 success일지 알 수 없으나 해당 api에서 처리할 수 없으므로 pending으로 간주함
		// receipt, err := client.GetTransactionReceipt(context.TODO(), tx.Hash)
		receipt, err := klaytnsdkservice.GetTransactionReceiptNew(tx.Hash)
		switch err {
		case web3.NotFoundErr:
			utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionReceipt", "receipt not created yet")
		case nil:
			if receipt == nil {
				utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionReceipt", "transaction "+tx.Hash.String()+"'s receipt is nil")
			}
			if receipt.Status == 0 {
				txStatus = "WL00300003" // 실패
			} else if receipt.Status == 1 {
				txStatus = "WL00300002" // 성공
			}
		default:
			utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionReceipt", err.Error())
		}

		// 성공 혹은 실패일 때는 루프 탈출
		if txStatus != "WL00300001" {
			break
		}
	}

	return txStatus
}

func CheckTxHash(tx *web3.Transaction, client web3.Client) bool {

	/*
		** 트랜잭션 해쉬에 있는 input data decode **
		https://ethereum.stackexchange.com/questions/29809/how-to-decode-input-data-with-abi-using-golang
	*/

	var ret bool
	txByHash, err := client.GetTransactionByHash(context.Background(), tx.Hash)
	switch err {
	case web3.NotFoundErr:
		utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", "block not created yet")

	case nil:
		if txByHash == nil {
			utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", "txByHash is nil")
		} else if txByHash.BlockNumber == nil {
			utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", "transaction '"+tx.Hash.String()+"' is nil")
		} else {
			// 성공
			ret = true
		}
	default:
		utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionByHash", err.Error())
	}

	return ret
}

func GetTxStatusAndEventLogs(tx *web3.Transaction, abi string, client web3.Client) (string, []klaytnsdkbmlcommon.EventLogs) {
	var logs []klaytnsdkbmlcommon.EventLogs
	txStatus := "WL00300001" // 전송중

	receipt, err := client.GetTransactionReceipt(context.Background(), tx.Hash)
	switch err {
	case web3.NotFoundErr:
		utility.PrintLog(bcncommon.SystemLogInfo, "GetTxStatusAndEventLogs-->GetTransactionReceipt", "receipt not created yet")
	case nil:
		if receipt == nil {
			utility.PrintLog(bcncommon.SystemLogInfo, "GetTxStatusAndEventLogs-->GetTransactionReceipt", "transaction "+tx.Hash.String()+"'s receipt is nil")
		}
		if receipt.Status == 0 {
			txStatus = "WL00300003" // 실패
		} else if receipt.Status == 1 {
			txStatus = "WL00300002" // 성공

			parsedAbi, _ := klaytnsdkutility.GetParsedAbi(abi)
			for _, logItem := range receipt.Logs {
				log := klaytnsdkbmlcommon.EventLogs{}
				log.Address = logItem.Address

				topicZero := ethcommon.BytesToHash(logItem.Topics[0].Bytes())
				event, err := parsedAbi.EventByID(topicZero)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->EventByID", err.Error())
					utility.PrintLog(bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->EventByID", "topicZero: "+topicZero.String())
					return txStatus, []klaytnsdkbmlcommon.EventLogs{}
				}
				log.Name = event.Name
				dataList, err := parsedAbi.Unpack(event.Name, logItem.Data)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->Unpack", err.Error())
					utility.PrintLog(bcncommon.SystemLogError, "GetTxStatusAndEventLogs-->Unpack", "event.Name: "+event.Name)
					return txStatus, []klaytnsdkbmlcommon.EventLogs{}
				}

				params := make([]klaytnsdkbmlcommon.Param, 0, len(event.Inputs))
				topicIndex := 1 //indexed value are put in topic
				dataIndex := 0  // no indexed value are put in data
				for _, input := range event.Inputs {
					param := klaytnsdkbmlcommon.Param{}

					param.Name = input.Name
					param.Type = input.Type.String()
					var value interface{}
					if input.Indexed {
						value = logItem.Topics[topicIndex]
						topicIndex++
					} else {
						value = dataList[dataIndex]
						dataIndex++
					}
					param.Value = fmt.Sprintf("%v", value)

					params = append(params, param)
				}
				log.Params = params

				logs = append(logs, log)
			}
		}
	default:
		utility.PrintLog(bcncommon.SystemLogInfo, "GetTxStatusAndEventLogs-->GetTransactionReceipt", err.Error())
	}

	if logs == nil {
		logs = make([]klaytnsdkbmlcommon.EventLogs, 0)
	}

	return txStatus, logs
}

package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"context"
	"fmt"
	"math/big"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"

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
	// 회원등록ID로 지갑 생성
	isOk, errMsg, account := klaytnsdkservice.CreateAccount(pMmbInfo.MmbRegId)
	if !isOk {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->CreateAccount", errMsg)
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
	isOkURL, err, uploadURL := klaytnsdkutility.GetKeyUploadURL(keyPath)
	if !isOkURL {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->GetKeyUploadURL", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// 키파일 업로드
	ok, errMsg := klaytnsdkutility.UploadKeyFile(LocalkeyPath, uploadURL)
	if !ok {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->UploadKeyFile", errMsg)
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, errMsg)
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// mmb_wlt 테이블에 쓸 데이터 작성
	dbTxInfo := db.Begin()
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
			klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, pMmbInfo.MmbRegId, address) // 버킷에 생성된 지갑키 삭제
			return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
		}

		// 회원등록ID로 지갑 암호 생성
		password, errMsg := klaytnsdkutility.GetPassword(pMmbInfo.MmbRegId)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->GetPassword", errMsg)
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, errMsg)
			return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
		}

		// db에서 지갑SEQ 가져옴
		var wltRegSeq int64
		dbWltRegSeq := dbTxInfo.Raw("SELECT fn_get_mmb_wlt_reg_seq()").Take(&wltRegSeq)
		if err := dbWltRegSeq.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbWltRegSeq.Scan", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
			dbTxInfo.Rollback()
			klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, pMmbInfo.MmbRegId, address) // 버킷에 생성된 지갑키 삭제
			return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
		}

		// mmb_wlt 테이블에 생성될 데이터셋
		mmbWltData = append(mmbWltData, dbmlmafiawlt.MmbWlt{
			MmbRegId:    pMmbInfo.MmbRegId,
			WltRegSeq:   wltRegSeq, // 지금 WltRegSeq은 static임 나중에 seq매겨서 가도록 바꿔야됨
			BlkchnDvCd:  "BC00100001",
			CoinTknCd:   coinTknCd,
			WltNm:       wltNm,
			WltStCd:     "WL00100001",
			WltAddr:     address[2:],
			WltPsw:      password,
			HoldCoinQnt: decimal.Decimal{},
			Regdt:       srvrTime,
			Regr:        "kd",
		})
	}

	// 생성한 지갑을 mmb_wlt 테이블에 삽입
	if tx := dbTxInfo.Create(&mmbWltData); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->Create", tx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, tx.Error.Error())
		dbTxInfo.Rollback()
		klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, pMmbInfo.MmbRegId, address) // 버킷에 생성된 지갑키 삭제
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->Create result", "cannot insert into wlt information")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, tx.RowsAffected)
		dbTxInfo.Rollback()
		klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, pMmbInfo.MmbRegId, address) // 버킷에 생성된 지갑키 삭제
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// 모든 과정에서 문제가 없으므로 커밋
	if err := dbTxInfo.Commit().Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->dbTxInfo.Commit", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, pMmbInfo.MmbRegId, address) // 버킷에 생성된 지갑키 삭제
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
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Scan", tx.Error.Error())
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
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Row", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900006, err.Error())
			return false, bcnmafiacommon.E000900006, bcnmafiacommon.E000900006Msg, bmlmafiawlt.MmbWltListInqReply{}
		}

		err := row.Scan(&coinTknNm, &imgUrl, &prtsComCd)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Scan", err.Error())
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

	offset := (pMmbWltDptwdlListInq.PageNo - 1) * pMmbWltDptwdlListInq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: pMmbWltDptwdlListInq.PageNo, PageSize: pMmbWltDptwdlListInq.Pagerecnum, Sort: "trmsdt ASC"}
	db.Table("mmb_wlt_trsc_info").Joins("JOIN mmb_wlt ON mmb_wlt.coin_tkn_cd = mmb_wlt_trsc_info.coin_tkn_cd and mmb_wlt.wlt_addr = mmb_wlt_trsc_info.wdrw_wlt_addr or mmb_wlt.wlt_addr = mmb_wlt_trsc_info.rcv_wlt_addr").Where("mmb_wlt_trsc_info.coin_tkn_cd = ? and mmb_reg_id = (select mmb_reg_id from mmb_info where mmb_no = ?)", pMmbWltDptwdlListInq.CoinTknCd, pMmbWltDptwdlListInq.MmbNo).Count(&pageInfo.TotalRows) // 조건에 부합하는 레코드 총 개수 카운팅

	dbWltTrscInfo := db.Select("trmsdt, trsn_id, (SELECT com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL003' AND com_cd = trms_st_cd) as trms_st_nm")
	dbWltTrscInfo = dbWltTrscInfo.Table("mmb_wlt_trsc_info")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN mmb_wlt ON mmb_wlt.coin_tkn_cd = mmb_wlt_trsc_info.coin_tkn_cd and mmb_wlt.wlt_addr = mmb_wlt_trsc_info.wdrw_wlt_addr or mmb_wlt.wlt_addr = mmb_wlt_trsc_info.rcv_wlt_addr")
	dbWltTrscInfo = dbWltTrscInfo.Where("mmb_wlt_trsc_info.coin_tkn_cd = ? and mmb_reg_id = (select mmb_reg_id from mmb_info where mmb_no = ?)", pMmbWltDptwdlListInq.CoinTknCd, pMmbWltDptwdlListInq.MmbNo)

	if tx := dbWltTrscInfo.Scan(&ret.DptwdlList); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDptwdlListInqReqInfo-->Scan", tx.Error.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900007, tx.Error.Error())
		return false, bcnmafiacommon.E000900007, bcnmafiacommon.E000900007Msg, bmlmafiawlt.MmbWltDptwdlListInqReply{}
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogInfo, "MmbWltDptwdlListInqReqInfo-->Scan result", "회원 지갑 입출금 목록 없음")
		return true, "", "", bmlmafiawlt.MmbWltDptwdlListInqReply{DptwdlList: make([]bmlmafiawlt.DptwdlList, 0)}
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDptwdlListInqReqInfo-->ReadyForReturn", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900007, err.Error())
		return false, bcnmafiacommon.E000900007, bcnmafiacommon.E000900007Msg, bmlmafiawlt.MmbWltDptwdlListInqReply{}
	}

	ret.PageInfo.PageInfoDtls.BefPage = pageInfo.PrevPage
	ret.PageInfo.PageInfoDtls.NextPage = pageInfo.NextPage
	ret.PageInfo.PageInfoDtls.Page = pageInfo.Page
	ret.PageInfo.PageInfoDtls.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.PageInfoDtls.TotRecCnt = pageInfo.TotalRows

	return true, "", "", ret
}

// KlytWltWdrwReqJob : Klaytn 지갑 출금 요청
// @Summary : 회원 Klaytn 지갑의 출금처리를 한다
// @Description :
// @Param db *gorm.DB, mKlytWltWdrwReq *bmlmafiawlt.KlytWltWdrwReq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.KlytWltWdrwReqReply
func KlytWltWdrwReqJob(db *gorm.DB, pKlytWltWdrwReq *bmlmafiawlt.KlytWltWdrwReq, pMmbInfo bmlmafiamem.MmbInfo, client web3.Client) (bool, string, string, bmlmafiawlt.KlytWltWdrwReqReply) {
	var ret bmlmafiawlt.KlytWltWdrwReqReply

	pinNo := strconv.FormatInt(pKlytWltWdrwReq.Pin_No, 10)
	hashPinNo := utility.MakeHashForSignup(pMmbInfo.MmbRegId, pinNo)

	var (
		wltAddr, smctrtAddr, blkchnDvCd, targetRegId string
		targetCoinQnt                                decimal.Decimal
		holdCoinQnt                                  decimal.Decimal
	)

	targetSubQuery := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd AND coin_tkn_cd = ?", pKlytWltWdrwReq.RcvWltAddr, pKlytWltWdrwReq.CoinTknCd)
	targetSubQuery2 := db.Select("hold_coin_qnt").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd AND coin_tkn_cd = ?", pKlytWltWdrwReq.RcvWltAddr, pKlytWltWdrwReq.CoinTknCd)
	dbWltInfo := db.Select("wlt_addr, smctrt_addr, mmb_wlt.blkchn_dv_cd, hold_coin_qnt, IFNULL((?), ''), IFNULL((?), 0)", targetSubQuery, targetSubQuery2)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Joins("JOIN smctrt_info ON smctrt_info.blkchn_dv_cd = mmb_wlt.blkchn_dv_cd")
	dbWltInfo = dbWltInfo.Where("mmb_no = ? AND pin_no = ? AND smctrt_cd = 'BC00300001'", pKlytWltWdrwReq.MmbNo, hashPinNo)
	row := dbWltInfo.Row()

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Row", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900008, err.Error())
		return false, bcnmafiacommon.E000900008, bcnmafiacommon.E000900008Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	// 전송받을 대상의 정보
	err := row.Scan(&wltAddr, &smctrtAddr, &blkchnDvCd, &holdCoinQnt, &targetRegId, &targetCoinQnt)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900010Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	// 입금지갑 주소가 0x로 시작하는지 확인
	if !strings.HasPrefix(pKlytWltWdrwReq.RcvWltAddr, "0x") {
		pKlytWltWdrwReq.RcvWltAddr = "0x" + pKlytWltWdrwReq.RcvWltAddr
	}
	wltAddr = "0x" + wltAddr

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetSrvrTime")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900010)
		return false, bcnmafiacommon.E000900010, bcnmafiacommon.E000900010Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	var wltTrscInfo dbmlmafiawlt.MmbWltTrscInfo

	// 입금 지갑주소가 플랫폼 내의 회원인지 외부지갑인지 확인
	if strings.Compare(targetRegId, "") != 0 {
		// 내부거래
		rcvCoinQntFloat := new(big.Float)
		rcvCoinQntFloat.SetString(pKlytWltWdrwReq.RcvCoinQnt)
		fmt.Println(rcvCoinQntFloat.String())

		holdCoinQntFloat := holdCoinQnt.BigFloat()
		fmt.Println(holdCoinQntFloat.String())

		// 전송자가 가진 금액보다 전송하려는 금액이 더 큰 경우
		if rcvCoinQntFloat.Cmp(holdCoinQntFloat) > 0 {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->balance cmp")
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900012, "보유: "+holdCoinQnt.String()+", 전송: "+rcvCoinQntFloat.String())
			return false, bcnmafiacommon.E000900012, bcnmafiacommon.E000900012Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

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
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", err.Error())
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
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 전송자)
		dbWltInfoUpdateTransfer := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", pMmbInfo.MmbRegId, pKlytWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": updateSenderCoin,
			"moddt":         srvrTime,
			"modifr":        "KD",
		})

		if err := dbWltInfoUpdateTransfer.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateTransfer UpdateColumns", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

		updateReceiverCoin, err := decimal.NewFromString(afterReceiveQnt.String())
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->NewFromString", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}

		// 회원 지갑에 보유코인수량 변경 반영(코인 수령자)
		dbWltInfoUpdateReceiver := db.Table("mmb_wlt").Where("mmb_reg_id = ? AND coin_tkn_cd = ?", targetRegId, pKlytWltWdrwReq.CoinTknCd).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": updateReceiverCoin,
			"moddt":         srvrTime,
			"modifr":        "KD",
		})

		if err := dbWltInfoUpdateReceiver.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->dbWltInfoUpdateReceiver UpdateColumns", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900013, err.Error())
			return false, bcnmafiacommon.E000900013, bcnmafiacommon.E000900013Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
		}
	} else {
		/*
			추후에 해당 api에서 실제 코인 혹은 토큰은 마스터 지갑에서 나가야함
			코인이나 토큰이 전송된 후에 mmb_wlt에 보유코인수량을 변경해줘야함
		*/
		keyPath := filepath.Join(blkchnDvCd, pMmbInfo.MmbRegId, wltAddr+".json")

		var tx *web3.Transaction
		var coin decimal.Decimal
		var trmsDvCd, sendCoinTknErrMsg string
		// 코인인지 토큰인지에 따라서 작업 분기
		switch pKlytWltWdrwReq.CoinTknCd {
		case "BC00200002":
			smctrtAddr = ""
			trmsDvCd = "WL00200001"
			sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{Account: wltAddr, To: pKlytWltWdrwReq.RcvWltAddr, RegID: pMmbInfo.MmbRegId, Path: keyPath, Value: pKlytWltWdrwReq.RcvCoinQnt}
			tx, coin, sendCoinTknErrMsg = SendCoin(sendCoinInfo, client)
			if strings.Compare(sendCoinTknErrMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendCoin", sendCoinTknErrMsg)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
				return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}

		case "BC00200003":
			// Mafi
			trmsDvCd = "WL00200002"
			execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
				Account:      wltAddr,
				To:           pKlytWltWdrwReq.RcvWltAddr,
				RegID:        pMmbInfo.MmbRegId,
				FuncName:     "transfer",
				Path:         keyPath,
				ContractType: "ERC20",
			}

			tx, coin, sendCoinTknErrMsg = SendToken(execTxInfo, smctrtAddr, pKlytWltWdrwReq.RcvCoinQnt, client)
			if strings.Compare(sendCoinTknErrMsg, "") != 0 {
				utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendToken", sendCoinTknErrMsg)
				utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E000900002, sendCoinTknErrMsg)
				return false, bcnmafiacommon.E000900002, bcnmafiacommon.E000900002Msg, bmlmafiawlt.KlytWltWdrwReqReply{}
			}
		}

		// 트랜잭션 상태 확인
		txStatus := CheckTxStatus(tx, client)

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
			TrmsCoinComm: decimal.NewFromFloat(0.00525), // 코인전송 수수료는 고정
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

// SendCoin 코인전송
func SendCoin(sendCoinInfo klaytnsdkbmlcommon.SendCoinInfo, client web3.Client) (*web3.Transaction, decimal.Decimal, string) {
	balance, err := client.GetBalance(context.Background(), sendCoinInfo.Account, nil)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SendKlaytnCoin-->GetBalance", err.Error())
		return &web3.Transaction{}, decimal.Decimal{}, err.Error()
	}
	sendBalance := utility.FloatStrToBigInt(sendCoinInfo.Value)

	// 전송자가 가진 금액보다 전송하려는 금액이 더 큰 경우
	if sendBalance.Cmp(balance) > 0 {
		errMsg := "가진 금액보다 전송하려는 금액이 더 많음"
		utility.PrintLog(bcncommon.SystemLogError, "KlaytnSendCoin-->balance check", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}

	sendCoinTx, errMsg := klaytnsdkservice.SendCoin(sendCoinInfo.Account, sendCoinInfo.To, sendCoinInfo.RegID, sendCoinInfo.Path, sendBalance, client)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlaytnSendCoin-->SendCoin", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}
	coin := decimal.RequireFromString(sendCoinInfo.Value)

	return sendCoinTx, coin, ""
}

// SendToken 토큰전송
func SendToken(execTxInfo klaytnsdkbmlcommon.ExecTxInfo, smctrtAddr, value string, client web3.Client) (*web3.Transaction, decimal.Decimal, string) {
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

	sendTknTx, errMsg := klaytnsdkservice.ExecTx(execTxInfo, client, common.HexToAddress(execTxInfo.To), big.NewInt(sendBalance))
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->ExecTx", errMsg)
		return &web3.Transaction{}, decimal.Decimal{}, errMsg
	}
	coin := decimal.NewFromInt(sendBalance)

	return sendTknTx, coin, ""
}

// CheckTxStatus 3초동안 transaction의 pending상태여부와 receipt의 status상태를 확인하여 전송상태코드를 반환한다.
func CheckTxStatus(tx *web3.Transaction, client web3.Client) string {
	txStatus := "WL00300001" // 전송중
	for i := 0; i < 3; i++ {
		time.Sleep(1 * time.Second)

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
		receipt, err := client.GetTransactionReceipt(context.Background(), tx.Hash)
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

package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"context"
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

// function name : KlytAddrInfoInqReqInfo
// @Summary : db에서 회원등록id에 해당하는 지갑주소를 가져온다.
// @Description :
// @Param db *gorm.DB, pKlytAddrInfoInq *bmlmafiawlt.KlytAddrInfoInq
// @Return bool, string, string, string, bmlmafiawlt.KlytAddrInfoInqReply
func KlytAddrInfoInqReqInfo(db *gorm.DB, pKlytAddrInfoInq *bmlmafiawlt.KlytAddrInfoInq) (bool, string, string, bmlmafiawlt.KlytAddrInfoInqReply) {

	var mmbInfoModel dbmlmafiamem.MmbInfo
	dbMmbInfo := db.Model(&dbmlmafiamem.MmbInfo{})
	dbMmbInfo = dbMmbInfo.Select("mmb_reg_id")
	dbMmbInfo = dbMmbInfo.Where("mmb_no = ?", pKlytAddrInfoInq.MmbNo)
	if tx := dbMmbInfo.Find(&mmbInfoModel); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytAddrInfoInqReqInfo-->Find", tx.Error.Error())
		return false, "", "", bmlmafiawlt.KlytAddrInfoInqReply{}
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytAddrInfoInqReqInfo-->Find result", "cannot found mmb_reg_id")
		return false, "", "", bmlmafiawlt.KlytAddrInfoInqReply{}
	}

	// 회원등록id로 비밀번호를 생성함
	regId := mmbInfoModel.MmbRegId
	password, errMsg := klaytnsdkutility.GetPassword(regId)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "KlytAddrInfoInqReqInfo-->GetPassword", errMsg)
		return false, "", "", bmlmafiawlt.KlytAddrInfoInqReply{}
	}

	var ret bmlmafiawlt.KlytAddrInfoInqReply
	dbWltAddrtx := db.Select("wlt_addr")
	dbWltAddrtx = dbWltAddrtx.Table("mmb_wlt")
	dbWltAddrtx = dbWltAddrtx.Where(`mmb_reg_id = ? AND blkchn_dv_cd = ? AND wlt_st_cd = ? AND wlt_psw = ?`, regId, pKlytAddrInfoInq.BlkchnDvCd, "WL00100001", password)
	if tx := dbWltAddrtx.Find(&ret); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytAddrInfoInqReqInfo-->Find", tx.Error.Error())
		return false, "", "", bmlmafiawlt.KlytAddrInfoInqReply{}
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytAddrInfoInqReqInfo-->Find result", "cannot found wlt_addr")
		return false, "", "", bmlmafiawlt.KlytAddrInfoInqReply{}
	}

	ret.WltAddr = "0x" + ret.WltAddr

	return true, "", "", ret
}

// function name : KlytWltCreReqInfo
// @Summary : 회원에 해당하는 Klaytn 지갑을 생성한다
// @Description :
// @Param db *gorm.DB, mKlytWltCre *bmlmafiawlt.KlytWltCre
// @Return bool, string, string, string
func KlytWltCreReqInfo(db *gorm.DB, mKlytWltCre *bmlmafiawlt.KlytWltCre) (bool, string, string) {

	var mmbInfoModel dbmlmafiamem.MmbInfo
	dbMmbInfo := db.Model(&dbmlmafiamem.MmbInfo{})
	dbMmbInfo = dbMmbInfo.Select("mmb_reg_id")
	dbMmbInfo = dbMmbInfo.Where("mmb_no = ?", mKlytWltCre.MmbNo)
	if tx := dbMmbInfo.Scan(&mmbInfoModel); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->Find", tx.Error.Error())
		return false, "", ""
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->Find result", "cannot found mmb_reg_id")
		return false, "", ""
	}

	regId := mmbInfoModel.MmbRegId

	// 회원등록ID로 지갑 암호 생성
	password, errMsg := klaytnsdkutility.GetPassword(regId)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->GetPassword", errMsg)
		return false, "", ""
	}

	var mmbWltData []dbmlmafiawlt.MmbWlt
	for i := 0; i < 2; i++ {
		// 회원등록ID로 지갑 생성
		wlt, ok := klaytnsdkservice.CreateAccount(regId)
		if !ok {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->CreateAccount", wlt)
			return false, "", ""
		}

		var wltNm, coinTknCd string
		switch i {
		case 0:
			wltNm = "Klaytn"
			coinTknCd = "BC00200002"
		case 1:
			wltNm = "Mafi"
			coinTknCd = "BC00200003"
		}

		// mmb_wlt 테이블에 생성될 데이터셋
		mmbWltData = append(mmbWltData, dbmlmafiawlt.MmbWlt{
			MmbRegId:       regId,
			WltRegSeq:      10 + int64(i), // 지금 WltRegSeq은 static임 나중에 seq매겨서 가도록 바꿔야됨
			BlkchnDvCd:     "BC00100001",
			CoinTknCd:      coinTknCd,
			WltNm:          wltNm,
			WltStCd:        "WL00100001",
			PrvkeyFilePath: filepath.Join(filepath.Base(useConfig.KeyFileKlayKeyStore), regId, wlt+".json"),
			WltAddr:        wlt[2:],
			WltPsw:         password,
			Regdt:          time.Now(),
			Regr:           "kd",
		})
	}

	// 생성한 지갑을 mmb_wlt 테이블에 삽입
	// time.Time을 사용하는 컬럼을 zero value로 두고 Create를 하면 Incorrect datetime value: '0000-00-00' for column에러가 뜸
	// 그래서 Omit으로 해당 컬럼은 제외해줌
	if tx := db.Omit("moddt").Create(&mmbWltData); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->Create", tx.Error.Error())
		return false, "", ""
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->Create result", "cannot insert into wlt information")
		return false, "", ""
	}

	return true, "", ""
}

// function name : MmbWltListInqReqInfo
// @Summary : 회원에 해당하는 지갑 목록을 가져온다.
// @Description :
// @Param db *gorm.DB, mMmbWltListInq *bmlmafiawlt.MmbWltListInq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.MmbWltListInqReply
func MmbWltListInqReqInfo(db *gorm.DB, mMmbWltListInq *bmlmafiawlt.MmbWltListInq, client web3.Client) (bool, string, string, bmlmafiawlt.MmbWltListInqReply) {

	// 회원이 가진 지갑을 모두 가져옴
	var mmbWltInfo []dbmlmafiawlt.MmbWlt
	dbWltInfo := db.Model(dbmlmafiawlt.MmbWlt{})
	dbWltInfo = dbWltInfo.Select("coin_tkn_cd, wlt_addr, prvkey_file_path, wlt_psw")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ?", mMmbWltListInq.MmbNo)
	if tx := dbWltInfo.Scan(&mmbWltInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Scan", tx.Error.Error())
		return false, "", "", bmlmafiawlt.MmbWltListInqReply{}
	} else if tx.RowsAffected == 0 {
		// 지갑이 존재하지 않는게 에러는 아니므로 로그를 남기고 true반환
		utility.PrintLog(bcncommon.SystemLogInfo, "MmbWltListInqReqInfo-->Scan", "회원이 가진 지갑이 없음")
		return true, "", "", bmlmafiawlt.MmbWltListInqReply{WltList: make([]bmlmafiawlt.WltList, 0)}
	}

	var ret bmlmafiawlt.MmbWltListInqReply
	for _, mmbWlt := range mmbWltInfo {

		var (
			coinTknNm, imgUrl, prtsComCd, smctrtAddr string
			wlt                                      bmlmafiawlt.WltList
		)

		dbComCdInfo := db.Select("com_cd_info.com_cd_nm as coin_tkn_nm, refn_value_1 as coin_tkn_img_url, prts_com_cd, smctrt_addr")
		dbComCdInfo = dbComCdInfo.Table("com_cd_info")
		dbComCdInfo = dbComCdInfo.Joins("JOIN com_cd_grp ON com_cd_grp.com_cd_grp_id = com_cd_info.com_cd_grp_id")
		dbComCdInfo = dbComCdInfo.Joins("JOIN smctrt_info ON smctrt_info.blkchn_dv_cd = com_cd_info.prts_com_cd")
		dbComCdInfo = dbComCdInfo.Where("com_cd_info.use_yn = 'y' AND com_cd_grp.use_yn = 'y' AND com_cd_info.com_cd_grp_id = 'BC002' AND com_cd = ? AND smctrt_st_cd = 'BC00400001'", mmbWlt.CoinTknCd)
		row := dbComCdInfo.Row()
		if err := row.Err(); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Row", err.Error())
			return false, "", "", bmlmafiawlt.MmbWltListInqReply{}
		}

		err := row.Scan(&coinTknNm, &imgUrl, &prtsComCd, &smctrtAddr)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->Scan", err.Error())
			return false, "", "", bmlmafiawlt.MmbWltListInqReply{}
		}

		wlt.CoinTknCd = mmbWlt.CoinTknCd
		wlt.CoinTknImgUrl = imgUrl
		wlt.CoinTknNm = coinTknNm

		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: "0x" + mmbWlt.WltAddr,
			To:      smctrtAddr,
		}

		// 블록체인 코드에 따라서 balance확인
		switch prtsComCd {
		case "BC00100001":
			// Mafi
			if strings.ToLower(coinTknNm) == "mafi" {
				holdCoinQnt, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "ERC20", client)
				if errMsg != "" {
					utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->BalanceOf", errMsg)
					return false, "", "", bmlmafiawlt.MmbWltListInqReply{}
				}
				wlt.HoldCoinQnt = holdCoinQnt
				break
			}

			// Klaytn
			if strings.ToLower(coinTknNm) == "klaytn" {
				balance, err := client.GetBalance(context.Background(), balanceOfForm.Account, nil)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->GetBalance", err.Error())
					return false, "", "", bmlmafiawlt.MmbWltListInqReply{}
				}
				wei := new(big.Int)
				wei.SetString(balance.String(), 10)
				ret := klaytnsdkutility.ToDecimal(wei, 18).String()

				holdCoinQntFloat, err := strconv.ParseFloat(ret, 64)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->ParseInt", err.Error())
					return false, "", "", bmlmafiawlt.MmbWltListInqReply{}
				}
				wlt.HoldCoinQnt = int64(holdCoinQntFloat)
				break
			}
		case "BC00100002":
			// ETH
			// do something...

		default:
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->prtsComCd", "해당하는 블록체인 코드가 없음")
			return false, "", "", bmlmafiawlt.MmbWltListInqReply{}
		}

		ret.WltList = append(ret.WltList, wlt)
	}

	return true, "", "", ret
}

// function name : MmbWltDptwdlListInqReqInfo
// @Summary : 회원에 해당하는 지갑 입출금 목록을 가져온다
// @Description :
// @Param db *gorm.DB, mMmbWltDptwdlListInq *bmlmafiawlt.MmbWltDptwdlListInq
// @Return bool, string, string, string, bmlmafiawlt.MmbWltDptwdlListInqReply
func MmbWltDptwdlListInqReqInfo(db *gorm.DB, mMmbWltDptwdlListInq *bmlmafiawlt.MmbWltDptwdlListInq) (bool, string, string, bmlmafiawlt.MmbWltDptwdlListInqReply) {
	var ret bmlmafiawlt.MmbWltDptwdlListInqReply

	offset := (mMmbWltDptwdlListInq.PageNo - 1) * mMmbWltDptwdlListInq.Pagerecnum

	pageInfo := utility.Pagination{Offset: offset, Page: mMmbWltDptwdlListInq.PageNo, PageSize: mMmbWltDptwdlListInq.Pagerecnum, Sort: "trmsdt ASC"}
	db.Table("mmb_wlt_trsc_info").Joins("JOIN mmb_wlt ON mmb_wlt.coin_tkn_cd = mmb_wlt_trsc_info.coin_tkn_cd and mmb_wlt.wlt_addr = mmb_wlt_trsc_info.wdrw_wlt_addr or mmb_wlt.wlt_addr = mmb_wlt_trsc_info.rcv_wlt_addr").Where("mmb_wlt_trsc_info.coin_tkn_cd = ? and mmb_reg_id = (select mmb_reg_id from mmb_info where mmb_no = ?)", mMmbWltDptwdlListInq.CoinTknCd, mMmbWltDptwdlListInq.MmbNo).Count(&pageInfo.TotalRows) // 조건에 부합하는 레코드 총 개수 카운팅

	dbWltTrscInfo := db.Select("trmsdt, trsn_id, (SELECT com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL003' AND com_cd = trms_st_cd) as trms_st_nm")
	dbWltTrscInfo = dbWltTrscInfo.Table("mmb_wlt_trsc_info")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN mmb_wlt ON mmb_wlt.coin_tkn_cd = mmb_wlt_trsc_info.coin_tkn_cd and mmb_wlt.wlt_addr = mmb_wlt_trsc_info.wdrw_wlt_addr or mmb_wlt.wlt_addr = mmb_wlt_trsc_info.rcv_wlt_addr")
	dbWltTrscInfo = dbWltTrscInfo.Where("mmb_wlt_trsc_info.coin_tkn_cd = ? and mmb_reg_id = (select mmb_reg_id from mmb_info where mmb_no = ?)", mMmbWltDptwdlListInq.CoinTknCd, mMmbWltDptwdlListInq.MmbNo)

	if tx := dbWltTrscInfo.Scan(&ret.DptwdlList); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDptwdlListInqReqInfo-->Scan", tx.Error.Error())
		return false, "", "", bmlmafiawlt.MmbWltDptwdlListInqReply{}
	} else if tx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogInfo, "MmbWltDptwdlListInqReqInfo-->Scan result", "회원 지갑 입출금 목록 없음")
		return false, "", "", bmlmafiawlt.MmbWltDptwdlListInqReply{DptwdlList: make([]bmlmafiawlt.DptwdlList, 0)}
	}

	if err := pageInfo.ReadyForReturn(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDptwdlListInqReqInfo-->ReadyForReturn", err.Error())
		return false, "", "", bmlmafiawlt.MmbWltDptwdlListInqReply{}
	}

	ret.PageInfo.BefPage = pageInfo.PrevPage
	ret.PageInfo.NextPage = pageInfo.NextPage
	ret.PageInfo.Page = pageInfo.Page
	ret.PageInfo.TotPageCnt = pageInfo.TotalPages
	ret.PageInfo.TotRecCnt = pageInfo.TotalRows

	return true, "", "", ret
}

// function name : EstimateGas
// @Summary : 가스수수료를 예측한다(미완)
// @Description :
// @Param db *gorm.DB, client web3.Client
// @Return bool, string, string, string
func EstimateGas(db *gorm.DB, client web3.Client) (bool, string, string, string) {

	out, err := klaytnsdkservice.GetEstimateGas("0x6982337985DA55034636e240B1baf42a4954CbFd", "0x86dFD513b5aB4D6D24BA95050C7A771139c02db4", client)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Row", err.Error())
		return false, "", "", ""
	}

	return true, "", "", out
}

// function name : KlytWltWdrwReqJob
// @Summary : 회원 Klaytn 지갑의 출금처리를 한다
// @Description :
// @Param db *gorm.DB, mKlytWltWdrwReq *bmlmafiawlt.KlytWltWdrwReq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.KlytWltWdrwReqReply
func KlytWltWdrwReqJob(db *gorm.DB, mKlytWltWdrwReq *bmlmafiawlt.KlytWltWdrwReq, client web3.Client) (bool, string, string, bmlmafiawlt.KlytWltWdrwReqReply) {
	var ret bmlmafiawlt.KlytWltWdrwReqReply

	var regId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", mKlytWltWdrwReq.MmbNo).Scan(&regId)
	if dbMmbInfo.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Scan", dbMmbInfo.Error.Error())
		return false, "", "", bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	pinNo := strconv.FormatInt(mKlytWltWdrwReq.Pin_No, 10)
	hashPinNo := utility.MakeHashForSignup(regId, pinNo)

	var wltAddr, smctrtAddr, targetRegId, blkchnDvCd string
	targetSubQuery := db.Select("mmb_wlt.mmb_reg_id").Table("mmb_info").Joins("JOIN mmb_wlt ON mmb_wlt.mmb_reg_id = mmb_info.mmb_reg_id").Where("wlt_addr = ? AND blkchn_dv_cd = mmb_wlt.blkchn_dv_cd AND coin_tkn_cd = ?", mKlytWltWdrwReq.RcvWltAddr, mKlytWltWdrwReq.CoinTknCd)
	dbWltInfo := db.Select("wlt_addr, smctrt_addr, mmb_wlt.blkchn_dv_cd, (?)", targetSubQuery)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Joins("JOIN smctrt_info ON smctrt_info.blkchn_dv_cd = mmb_wlt.blkchn_dv_cd")
	dbWltInfo = dbWltInfo.Where("mmb_no = ? AND pin_no = ? AND smctrt_cd = 'BC00300001'", mKlytWltWdrwReq.MmbNo, hashPinNo)
	row := dbWltInfo.Row()

	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Row", err.Error())
		return false, "", "", bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	err := row.Scan(&wltAddr, &smctrtAddr, &blkchnDvCd, &targetRegId)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Scan", err.Error())
		return false, "", "", bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	if !strings.HasPrefix(mKlytWltWdrwReq.RcvWltAddr, "0x") {
		mKlytWltWdrwReq.RcvWltAddr = "0x" + mKlytWltWdrwReq.RcvWltAddr
	}
	wltAddr = "0x" + wltAddr

	var tx *web3.Transaction
	var coin decimal.Decimal
	var trmsDvCd, sendCoinTknErrMsg string
	// 코인인지 토큰인지에 따라서 작업 분기
	switch mKlytWltWdrwReq.CoinTknCd {
	case "BC00200002":
		trmsDvCd = "WL00200001"
		smctrtAddr = ""
		sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{Account: wltAddr, To: mKlytWltWdrwReq.RcvWltAddr, RegID: regId, Value: mKlytWltWdrwReq.RcvCoinQnt}
		tx, coin, sendCoinTknErrMsg = SendCoin(sendCoinInfo, client)
		if sendCoinTknErrMsg != "" {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendCoin", sendCoinTknErrMsg)
			return false, "", "", bmlmafiawlt.KlytWltWdrwReqReply{}
		}

	case "BC00200003":
		// Mafi
		trmsDvCd = "WL00200002"
		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      wltAddr,
			To:           mKlytWltWdrwReq.RcvWltAddr,
			RegID:        regId,
			FuncName:     "transfer",
			ContractType: "ERC20",
		}

		tx, coin, sendCoinTknErrMsg = SendToken(execTxInfo, smctrtAddr, mKlytWltWdrwReq.RcvCoinQnt, client)
		if sendCoinTknErrMsg != "" {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltListInqReqInfo-->SendToken", sendCoinTknErrMsg)
			return false, "", "", bmlmafiawlt.KlytWltWdrwReqReply{}
		}
	}

	// 트랜잭션 상태 확인
	txStatus := CheckTxStatus(tx, client)

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:    utility.MakeBizID("T", 5),
		BlkchnDvCd:   blkchnDvCd,
		CoinTknCd:    mKlytWltWdrwReq.CoinTknCd,
		TrmsDvCd:     trmsDvCd,
		TrmsStCd:     txStatus,
		WdrwMmbRegId: regId,
		WdrwWltAddr:  wltAddr[2:],
		RcvMmbRegId:  targetRegId,
		RcvWltAddr:   mKlytWltWdrwReq.RcvWltAddr[2:],
		SmctrtAddr:   smctrtAddr,
		TrmsCoin:     coin,
		TrmsCoinComm: decimal.NewFromFloat(0.00525),
		TrsnId:       tx.Hash.Hex()[2:],
		InoutDvCd:    "CM00600001",
		Trmsdt:       time.Now(),
	}

	if txStatus == "WL003000001" {
		hashString := tx.Hash.Hex()
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytWltWdrwReqJob-->pending job", hashString+" is pending")

		rClient := utility.RedisInit()
		defer rClient.Close()

		if err := rClient.SetKey("K"+hashString, time.Now().String(), 0); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", err.Error())
		}
	}

	// var txFee float64
	// switch txStatus {
	// case "WL00300002":
	// 	// klaytn문서에 따르면 트랜잭션 수수료를 구하는 공식은 다음과 같다
	// 	// Transaction fee := (total gas used) x (unit price)
	// 	// https://docs.klaytn.foundation/klaytn/design/transaction-fees

	// 	txFeeBig := new(big.Float)
	// 	price := new(big.Float)
	// 	price.SetInt(tx.GasPrice)
	// 	used := new(big.Float)
	// 	used.SetInt64(int64(receipt.GasUsed))

	// 	txFeeBig.Mul(price, used)
	// 	txFeeBig.Mul(txFeeBig, big.NewFloat(0.000000000000000001))
	// 	txFee, _ = txFeeBig.Float64()

	// case "WL00300001":
	// 	hashString := tx.Hash.Hex()
	// 	utility.PrintLog(bcncommon.SystemLogInfo, "KlytWltWdrwReqJob-->GetTransactionByHash", hashString+" is pending")

	// 	rClient := utility.RedisInit()
	// 	defer rClient.Close()

	// 	if err := rClient.SetKey("K"+hashString, time.Now().String(), 0); err != nil {
	// 		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", err.Error())
	// 	}

	// case "WL00300003":
	// default:

	// }
	// wltTrscInfo.TrmsCoinComm = decimal.NewFromFloat(txFee)

	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create", err.Error())
		return false, "", "", bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	dbCdInfo := db.Select("com_cd_nm").Table("com_cd_info").Where("com_cd = ?", wltTrscInfo.TrmsStCd)
	cdInfoRow := dbCdInfo.Row()

	if err := cdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->cdInfoRow", err.Error())
		return false, "", "", bmlmafiawlt.KlytWltWdrwReqReply{}
	}

	if err := cdInfoRow.Scan(&ret.TrmsStNm); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->cdInfoRowScan", err.Error())
		return false, "", "", bmlmafiawlt.KlytWltWdrwReqReply{}
	}
	ret.TrmsStCd = wltTrscInfo.TrmsStCd

	return true, "", "", ret
}

// function name : MafNftCrdSaleInfoInqReqInfo
// @Summary : Drops에서 판매하는 마피아 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, mMafNftCrdSaleInfoInq *bmlmafiawlt.MafNftCrdSaleInfoInq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.MafNftCrdSaleInfoInqReply
func MafNftCrdSaleInfoInqReqInfo(db *gorm.DB, mMafNftCrdSaleInfoInq *bmlmafiawlt.MafNftCrdSaleInfoInq, client web3.Client) (bool, string, string, bmlmafiawlt.MafNftCrdSaleInfoInqReply) {
	var ret bmlmafiawlt.MafNftCrdSaleInfoInqReply

	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'")
	dbWltInfo := db.Select("mmb_wlt.mmb_reg_id, wlt_addr, coin_tkn_cd, (?)", smctrtSubQuery)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ?", mMafNftCrdSaleInfoInq.MmbNo)
	rows, err := dbWltInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Rows", err.Error())
		return false, "", "", bmlmafiawlt.MafNftCrdSaleInfoInqReply{}
	}
	defer rows.Close()

	for rows.Next() {
		var wltAddr, smctrtAddr, regId, coinTknCd string
		err := rows.Scan(&regId, &wltAddr, &coinTknCd, &smctrtAddr)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Scan", err.Error())
			return false, "", "", bmlmafiawlt.MafNftCrdSaleInfoInqReply{}
		}

		wltAddr = "0x" + wltAddr

		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: wltAddr,
			To:      smctrtAddr,
		}

		// var coinTknBalance *big.Float
		var coinTknBalance string

		switch coinTknCd {
		case "BC00200002":
			balance, err := client.GetBalance(context.Background(), wltAddr, nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->GetBalance", err.Error())
				return false, "", "", bmlmafiawlt.MafNftCrdSaleInfoInqReply{}
			}

			balanceStr := balance.String()
			base := balanceStr[:len(balanceStr)-18]
			back := balanceStr[len(base):]

			coinTknBalance = base + "." + back
			// combined, ok := new(big.Float).SetString(base + "." + back)
			// if !ok {
			// 	utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->SetString", "balance 변환 실패")
			// 	return false, "", "", bmlmafiawlt.MafNftCrdSaleInfoInqReply{}
			// }

			// coinTknBalance = combined

			// balance2 := new(big.Float)
			// balance2.SetString(balance.String())
			// balance2.Mul(balance2, big.NewFloat(0.000000000000000001))

			// coinTknBalance = balance2

		case "BC00200003":
			// Mafi
			holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "ERC20", client)
			if errMsg != "" {
				utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->BalanceOf", errMsg)
				return false, "", "", bmlmafiawlt.MafNftCrdSaleInfoInqReply{}
			}

			// balance := new(big.Float)
			// balance.SetInt64(holdTkn)

			coinTknBalance = strconv.FormatInt(holdTkn, 10)
		}

		// 추후 정책이 나오면 nft_crd테이블에 해당 컬럼들의 값을 가져와서 쓸 것인지 아니면 다른테이블(가격테이블)을 참고해서 가져와서 보여줄 것인지 보고 구현을 마무리해야함
		// dbNftCrdInfo := db.Select("sale_coin_qnt, sale_comm_coin_qnt")
		// dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
		// dbNftCrdInfo = dbNftCrdInfo.Where("")

		ret.TrscInfoList = append(ret.TrscInfoList, bmlmafiawlt.TrscInfoList{
			CoinTknCd:       coinTknCd,
			HoldCoinTknQnt:  coinTknBalance,
			TrscCoinQnt:     1, // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
			TrscCommCoinQnt: 1, // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
		})
	}

	return true, "", "", ret
}

// function name : MafNftCrdSaleInfoInqReqJob
// @Summary : Drops에서 판매하는 카드에 대한 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiawlt.KlytMafNftCrdPchReq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.MafNftCrdSaleInfoInqReply
func MafNftCrdSaleInfoInqReqJob(db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiawlt.KlytMafNftCrdPchReq, client web3.Client) (bool, string, string, bmlmafiawlt.KlytMafNftCrdPchReqReply) {
	var ret bmlmafiawlt.KlytMafNftCrdPchReqReply

	var regId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", mKlytMafNftCrdPchReq.MmbNo).Scan(&regId)
	if dbMmbInfo.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan", dbMmbInfo.Error.Error())
		return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
	}

	pinNo := strconv.FormatInt(mKlytMafNftCrdPchReq.Pin_No, 10)
	hashPinNo := utility.MakeHashForSignup(regId, pinNo)

	var wltAddr, smctrtAddr, blkchnDvCd string
	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'")
	dbMmbWltInfo := db.Select("wlt_addr, blkchn_dv_cd, (?)", smctrtSubQuery)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ? AND pin_no = ?", mKlytMafNftCrdPchReq.CoinTknCd, hashPinNo)
	row := dbMmbWltInfo.Row()

	// 여기서 에러 발생시 핀번호가 틀렸을 가능성이 매우 높음
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Row", err.Error())
		return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
	}

	err := row.Scan(&wltAddr, &blkchnDvCd, &smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan", err.Error())
		return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
	}
	wltAddr = "0x" + wltAddr

	// 아직 마스터계정이 없어서 임시로 사용
	masterAccount := "0x86dFD513b5aB4D6D24BA95050C7A771139c02db4"

	var nftCrdRegId string
	var nftTknId int64
	// NFT카드상태코드가 판매인 것을 찾음
	dbNftCrdInfo := db.Select("nft_crd.nft_crd_reg_id, nft_crd_no, nft_crd_nm, nft_crd_destn, img_phyc_path, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN nft_crd_img ON nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd = 'NF00300003' AND nft_crd_dv_cd = 'NF00100001'")
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(1)
	crdInfoRow := dbNftCrdInfo.Row()
	if err := crdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Rows", err.Error())
		return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
	}

	crdInfoRowErr := crdInfoRow.Scan(&nftCrdRegId, &ret.MafNftCrdNo, &ret.MafNftCrdNm, &ret.MafNftCrdDestn, &ret.MafNftCrdImgUrl, &ret.MafNftCrdDvCd, &ret.MafNftCrdGrdCd, &ret.MafNftCrdAfltCd, &nftTknId)
	if crdInfoRowErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->Scan", crdInfoRowErr.Error())
		return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
	}

	// 코인 혹은 토큰을 마스터 계정으로 송금
	// 코인인지 토큰인지에 따라서 작업 분기
	var tx *web3.Transaction
	var coin decimal.Decimal
	var trmsDvCd, sendCoinTknErrMsg string
	switch mKlytMafNftCrdPchReq.CoinTknCd {
	case "BC00200002":
		trmsDvCd = "WL00200001"
		smctrtAddr = ""
		sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{Account: wltAddr, To: masterAccount, RegID: regId, Value: mKlytMafNftCrdPchReq.TrscCoinQnt}
		tx, coin, sendCoinTknErrMsg = SendCoin(sendCoinInfo, client)
		if sendCoinTknErrMsg != "" {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->SendCoin", sendCoinTknErrMsg)
			return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
		}

	case "BC00200003":
		// Mafi
		trmsDvCd = "WL00200002"
		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      wltAddr,
			To:           masterAccount,
			RegID:        regId,
			FuncName:     "transfer",
			ContractType: "ERC20",
		}

		tx, coin, sendCoinTknErrMsg = SendToken(execTxInfo, smctrtAddr, mKlytMafNftCrdPchReq.TrscCoinQnt, client)
		if sendCoinTknErrMsg != "" {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqJob-->SendToken", sendCoinTknErrMsg)
			return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
		}
	}

	// 트랜잭션 상태 확인
	txStatus := CheckTxStatus(tx, client)

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:    utility.MakeBizID("T", 5),
		BlkchnDvCd:   blkchnDvCd,
		CoinTknCd:    mKlytMafNftCrdPchReq.CoinTknCd,
		TrmsDvCd:     trmsDvCd,
		TrmsStCd:     txStatus,
		WdrwMmbRegId: regId,
		WdrwWltAddr:  wltAddr[2:],
		RcvWltAddr:   masterAccount[2:],
		SmctrtAddr:   smctrtAddr,
		TrmsCoin:     coin,
		TrmsCoinComm: decimal.NewFromFloat(0.00525),
		TrsnId:       tx.Hash.Hex()[2:],
		InoutDvCd:    "CM00600001",
		Trmsdt:       time.Now(),
	}

	// 지갑거래정보 테이블에 거래남김
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create", err.Error())
		return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
	}

	// nft_crd테이블에 카드 소유주 변경
	dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": regId, "nft_crd_st_cd": "NF00300004", "moddt": time.Now()})
	if err := dbGiftReqTx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Updates", err.Error())
		return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
	}

	if dbGiftReqTx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
		return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
	}

	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    utility.MakeBizID("N", 5),
		NftCrdRegId:     nftCrdRegId,
		InoutDvCd:       "CM00600001",
		TnsfMmbRegId:    "",
		TnsfWltAddr:     masterAccount[2:],
		UdtkMmbRegId:    regId,
		UdtkWltAddr:     wltAddr[2:],
		Trddy:           time.Now(),
		TrscBlkchnDvCd:  blkchnDvCd,
		TrscCoinTknCd:   mKlytMafNftCrdPchReq.CoinTknCd,
		TrscCoinQnt:     coin,                          // 코인혹은 토큰
		TrscCommCoinQnt: decimal.NewFromFloat(0.00525), // 고정
		TrscAmt:         0,
		NftTknId:        int(nftTknId),
		PchTrsnId:       "",
	}

	switch txStatus {
	case "WL00300001":
		// pending상태일 때 redis로 코인 혹은 토큰 거래에 대한 transaction hash를 남김
		crdTrscData.NftTrscStCd = "NF00700004" // 구매처리중 : 블록체인 처리 중
		hashString := tx.Hash.Hex()
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytWltWdrwReqJob-->pending job", hashString+" is pending")

		rClient := utility.RedisInit()
		defer rClient.Close()

		if err := rClient.SetKey("K"+hashString, time.Now().String(), 0); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
			utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->SetKey", err.Error())
		}

	case "WL00300002":
		crdTrscData.NftTrscStCd = "NF00700006" // 보유중 : 블록체인까지 처리 완료
		crdTrscData.TrscCpldt = time.Now()     // 거래완료일

	case "WL00300003":
		crdTrscData.NftTrscStCd = "NF00700005" // 구매실패 : 블록체인 처리 실패
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if tx := db.Create(&crdTrscData); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltWdrwReqJob-->Create", err.Error())
		return false, "", "", bmlmafiawlt.KlytMafNftCrdPchReqReply{}
	}

	return true, "", "", ret
}

// function name : UtltyNftCrdSaleInfoInqReqInfo
// @Summary : Drops에서 판매하는 유틸리티 NFT 카드 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, mUtltyNftCrdSaleInfoInq *bmlmafiawlt.UtltyNftCrdSaleInfoInq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.UtltyNftCrdSaleInfoInqReply
func UtltyNftCrdSaleInfoInqReqInfo(db *gorm.DB, mUtltyNftCrdSaleInfoInq *bmlmafiawlt.UtltyNftCrdSaleInfoInq, client web3.Client) (bool, string, string, bmlmafiawlt.UtltyNftCrdSaleInfoInqReply) {
	var ret bmlmafiawlt.UtltyNftCrdSaleInfoInqReply

	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'")
	dbWltInfo := db.Select("mmb_wlt.mmb_reg_id, wlt_addr, coin_tkn_cd, (?)", smctrtSubQuery)
	dbWltInfo = dbWltInfo.Table("mmb_wlt")
	dbWltInfo = dbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbWltInfo = dbWltInfo.Where("mmb_no = ?", mUtltyNftCrdSaleInfoInq.MmbNo)
	rows, err := dbWltInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Rows", err.Error())
		return false, "", "", bmlmafiawlt.UtltyNftCrdSaleInfoInqReply{}
	}
	defer rows.Close()

	for rows.Next() {
		var wltAddr, smctrtAddr, regId, coinTknCd string
		err := rows.Scan(&regId, &wltAddr, &coinTknCd, &smctrtAddr)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->Scan", err.Error())
			return false, "", "", bmlmafiawlt.UtltyNftCrdSaleInfoInqReply{}
		}

		wltAddr = "0x" + wltAddr

		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: wltAddr,
			To:      smctrtAddr,
		}

		var coinTknBalance string

		switch coinTknCd {
		case "BC00200002":
			balance, err := client.GetBalance(context.Background(), wltAddr, nil)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->GetBalance", err.Error())
				return false, "", "", bmlmafiawlt.UtltyNftCrdSaleInfoInqReply{}
			}

			balanceStr := balance.String()
			base := balanceStr[:len(balanceStr)-18]
			back := balanceStr[len(base):]

			coinTknBalance = base + "." + back

		case "BC00200003":
			// Mafi
			holdTkn, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "ERC20", client)
			if errMsg != "" {
				utility.PrintLog(bcncommon.SystemLogError, "MafNftCrdSaleInfoInqReqInfo-->BalanceOf", errMsg)
				return false, "", "", bmlmafiawlt.UtltyNftCrdSaleInfoInqReply{}
			}

			coinTknBalance = strconv.FormatInt(holdTkn, 10)
		}

		// 추후 정책이 나오면 nft_crd테이블에 해당 컬럼들의 값을 가져와서 쓸 것인지 아니면 다른테이블(가격테이블)을 참고해서 가져와서 보여줄 것인지 보고 구현을 마무리해야함
		// dbNftCrdInfo := db.Select("sale_coin_qnt, sale_comm_coin_qnt")
		// dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
		// dbNftCrdInfo = dbNftCrdInfo.Where("")

		ret.TrscInfoList = append(ret.TrscInfoList, bmlmafiawlt.TrscInfoList{
			CoinTknCd:       coinTknCd,
			HoldCoinTknQnt:  coinTknBalance,
			TrscCoinQnt:     1, // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
			TrscCommCoinQnt: 1, // 아직 정책이 제대로 나온게 아니라서 추후 수정예정
		})
	}

	return true, "", "", ret
}

// function name : KlytUtltyNftCrdPchReqInfo
// @Summary : Drops에서 판매하는 유틸리티 카드에 대한 구매요청을 처리한다.
// @Description :
// @Param db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiawlt.KlytUtltyNftCrdPchReq, client web3.Client
// @Return bool, string, string, string, bmlmafiawlt.KlytUtltyNftCrdPchReqReply
func KlytUtltyNftCrdPchReqInfo(db *gorm.DB, mKlytMafNftCrdPchReq *bmlmafiawlt.KlytUtltyNftCrdPchReq, client web3.Client) (bool, string, string, bmlmafiawlt.KlytUtltyNftCrdPchReqReply) {
	var ret bmlmafiawlt.KlytUtltyNftCrdPchReqReply

	var regId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", mKlytMafNftCrdPchReq.MmbNo).Scan(&regId)
	if dbMmbInfo.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Scan", dbMmbInfo.Error.Error())
		return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
	}

	pinNo := strconv.FormatInt(mKlytMafNftCrdPchReq.Pin_No, 10)
	hashPinNo := utility.MakeHashForSignup(regId, pinNo)

	var wltAddr, smctrtAddr, blkchnDvCd string
	smctrtSubQuery := db.Select("smctrt_addr").Table("smctrt_info").Where("smctrt_cd = 'BC00300001' AND smctrt_st_cd = 'BC00400001'")
	dbMmbWltInfo := db.Select("wlt_addr, blkchn_dv_cd, (?)", smctrtSubQuery)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("coin_tkn_cd = ? AND pin_no = ?", mKlytMafNftCrdPchReq.CoinTknCd, hashPinNo)
	row := dbMmbWltInfo.Row()

	// 여기서 에러 발생시 핀번호가 틀렸을 가능성이 매우 높음
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Row", err.Error())
		return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
	}

	err := row.Scan(&wltAddr, &blkchnDvCd, &smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Scan", err.Error())
		return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
	}
	wltAddr = "0x" + wltAddr

	// 아직 마스터계정이 없어서 임시로 사용
	masterAccount := "0x86dFD513b5aB4D6D24BA95050C7A771139c02db4"

	var nftCrdRegId string
	var nftTknId int64
	// NFT카드상태코드가 판매인 것을 찾음
	dbNftCrdInfo := db.Select("nft_crd.nft_crd_reg_id, nft_crd_no, nft_crd_nm, nft_crd_destn, img_phyc_path, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, nft_tkn_id")
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")
	dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN nft_crd_img ON nft_crd_img.nft_crd_reg_id = nft_crd.nft_crd_reg_id")
	dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd = 'NF00300003' AND nft_crd_dv_cd = 'NF00100002'")
	dbNftCrdInfo = dbNftCrdInfo.Order("RAND()").Limit(1)
	crdInfoRow := dbNftCrdInfo.Row()
	if err := crdInfoRow.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Rows", err.Error())
		return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
	}

	crdInfoRowErr := crdInfoRow.Scan(&nftCrdRegId, &ret.UtltyNftCrdNo, &ret.UtltyNftCrdNm, &ret.UtltyNftCrdDestn, &ret.UtltyNftCrdImgUrl, &ret.UtltyNftCrdDvCd, &ret.UtltyNftCrdGrdCd, &ret.UtltyNftCrdAfltCd, &nftTknId)
	if crdInfoRowErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Scan", crdInfoRowErr.Error())
		return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
	}

	// 코인 혹은 토큰을 마스터 계정으로 송금
	// 코인인지 토큰인지에 따라서 작업 분기
	var tx *web3.Transaction
	var coin decimal.Decimal
	var trmsDvCd, sendCoinTknErrMsg string
	switch mKlytMafNftCrdPchReq.CoinTknCd {
	case "BC00200002":
		trmsDvCd = "WL00200001"
		smctrtAddr = ""
		sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{Account: wltAddr, To: masterAccount, RegID: regId, Value: mKlytMafNftCrdPchReq.TrscCoinQnt}
		tx, coin, sendCoinTknErrMsg = SendCoin(sendCoinInfo, client)
		if sendCoinTknErrMsg != "" {
			utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->SendCoin", sendCoinTknErrMsg)
			return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
		}

	case "BC00200003":
		// Mafi
		trmsDvCd = "WL00200002"
		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      wltAddr,
			To:           masterAccount,
			RegID:        regId,
			FuncName:     "transfer",
			ContractType: "ERC20",
		}

		tx, coin, sendCoinTknErrMsg = SendToken(execTxInfo, smctrtAddr, mKlytMafNftCrdPchReq.TrscCoinQnt, client)
		if sendCoinTknErrMsg != "" {
			utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->SendToken", sendCoinTknErrMsg)
			return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
		}
	}

	// 트랜잭션 상태 확인
	txStatus := CheckTxStatus(tx, client)

	wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:    utility.MakeBizID("T", 5),
		BlkchnDvCd:   blkchnDvCd,
		CoinTknCd:    mKlytMafNftCrdPchReq.CoinTknCd,
		TrmsDvCd:     trmsDvCd,
		TrmsStCd:     txStatus,
		WdrwMmbRegId: regId,
		WdrwWltAddr:  wltAddr[2:],
		RcvWltAddr:   masterAccount[2:],
		SmctrtAddr:   smctrtAddr,
		TrmsCoin:     coin,
		TrmsCoinComm: decimal.NewFromFloat(0.00525),
		TrsnId:       tx.Hash.Hex()[2:],
		InoutDvCd:    "CM00600001",
		Trmsdt:       time.Now(),
	}

	// 지갑거래정보 테이블에 거래남김
	if tx := db.Create(&wltTrscInfo); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Create", err.Error())
		return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
	}

	// nft_crd테이블에 카드 소유주 변경
	dbGiftReqTx := db.Model(&dbmlmafianft.NftCrd{}).Where("nft_crd_reg_id = ?", nftCrdRegId).Updates(map[string]interface{}{"cur_ownr_mmb_reg_id": regId, "nft_crd_st_cd": "NF00300004", "moddt": time.Now()})
	if err := dbGiftReqTx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Updates", err.Error())
		return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
	}

	if dbGiftReqTx.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Updates result", "card소우쥬 업데이트 타겟이 존재하지 않음")
		return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
	}

	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    utility.MakeBizID("N", 5),
		NftCrdRegId:     nftCrdRegId,
		InoutDvCd:       "CM00600001",
		TnsfMmbRegId:    "",
		TnsfWltAddr:     masterAccount[2:],
		UdtkMmbRegId:    regId,
		UdtkWltAddr:     wltAddr[2:],
		Trddy:           time.Now(),
		TrscBlkchnDvCd:  blkchnDvCd,
		TrscCoinTknCd:   mKlytMafNftCrdPchReq.CoinTknCd,
		TrscCoinQnt:     coin,                          // 코인혹은 토큰
		TrscCommCoinQnt: decimal.NewFromFloat(0.00525), // 고정
		TrscAmt:         0,
		NftTknId:        int(nftTknId),
		PchTrsnId:       "",
	}

	switch txStatus {
	case "WL00300001":
		// pending상태일 때 redis로 코인 혹은 토큰 거래에 대한 transaction hash를 남김
		crdTrscData.NftTrscStCd = "NF00700004" // 구매처리중 : 블록체인 처리 중
		hashString := tx.Hash.Hex()
		utility.PrintLog(bcncommon.SystemLogInfo, "KlytUtltyNftCrdPchReqInfo-->pending job", hashString+" is pending")

		rClient := utility.RedisInit()
		defer rClient.Close()

		if err := rClient.SetKey("K"+hashString, time.Now().String(), 0); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->SetKey", "transaction '"+hashString+"' setKey error")
			utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->SetKey", err.Error())
		}

	case "WL00300002":
		crdTrscData.NftTrscStCd = "NF00700006" // 보유중 : 블록체인까지 처리 완료
		crdTrscData.TrscCpldt = time.Now()     // 거래완료일

	case "WL00300003":
		crdTrscData.NftTrscStCd = "NF00700005" // 구매실패 : 블록체인 처리 실패
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if tx := db.Create(&crdTrscData); tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlytUtltyNftCrdPchReqInfo-->Create", err.Error())
		return false, "", "", bmlmafiawlt.KlytUtltyNftCrdPchReqReply{}
	}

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

	sendCoinTx, errMsg := klaytnsdkservice.SendCoin(sendCoinInfo.Account, sendCoinInfo.To, sendCoinInfo.RegID, sendBalance, client)
	if errMsg != "" {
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
	if errMsg != "" {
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
	if errMsg != "" {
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
			continue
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
			continue
		case nil:
			if receipt == nil {
				utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionReceipt", "transaction "+tx.Hash.String()+"'s receipt is nil")
				continue
			}
			if receipt.Status == 0 {
				txStatus = "WL00300003" // 실패
				break
			} else if receipt.Status == 1 {
				txStatus = "WL00300002" // 성공
				break
			}
		default:
			utility.PrintLog(bcncommon.SystemLogInfo, "CheckTxStatus-->GetTransactionReceipt", err.Error())
			continue
		}

		// 성공 혹은 실패일 때는 루프 탈출
		if txStatus != "WL00300001" {
			break
		}
	}

	return txStatus
}

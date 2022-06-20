package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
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

	"github.com/gochain/web3"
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
// @Param db *gorm.DB,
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
// @Param db *gorm.DB,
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

	// 회원등록ID로 지갑 암호 생성
	regId := mmbInfoModel.MmbRegId
	password, errMsg := klaytnsdkutility.GetPassword(regId)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->GetPassword", errMsg)
		return false, "", ""
	}

	// 회원등록ID로 지갑 생성
	wlt, ok := klaytnsdkservice.CreateAccount(regId)
	if !ok {
		utility.PrintLog(bcncommon.SystemLogError, "KlytWltCreReqInfo-->CreateAccount", wlt)
		return false, "", ""
	}

	// mmb_wlt 테이블에 생성될 데이터셋
	// 지금 WltRegSeq은 static임 나중에 seq매겨서 가도록 바꿔야됨
	mmbWltData := dbmlmafiawlt.MmbWlt{
		MmbRegId:       regId,
		WltRegSeq:      3,
		BlkchnDvCd:     "BC00100001",
		CoinTknCd:      "BC00200002",
		WltNm:          "Klaytn",
		WltStCd:        "WL00100001",
		PrvkeyFilePath: filepath.Join(filepath.Base(useConfig.KeyFileKlayKeyStore), regId, wlt+".json"),
		WltAddr:        wlt[2:],
		WltPsw:         password,
		Regdt:          time.Now(),
		Regr:           "kd",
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
// @Param db *gorm.DB,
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
				holdCoinQnt, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, client)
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
// @Param db *gorm.DB,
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

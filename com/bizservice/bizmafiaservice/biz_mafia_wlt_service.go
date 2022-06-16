package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"path/filepath"
	"time"

	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"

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

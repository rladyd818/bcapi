package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiawlt "bcapi/com/bizmodels/mafia/wlt"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/database/dbmodels/mafia/wlt"
	"path/filepath"
	"time"

	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"strings"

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

// function name : KlaytnaddressinfoinquiryInfo
// @Summary : db에서 회원등록id에 해당하는 지갑주소를 가져온다.
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string, string, string
func KlaytnaddressinfoinquiryInfo(db *gorm.DB, m bmlmafiawlt.Klaytnaddressinfoinquiry) (bool, string, string, string) {
	var mmbWlt wlt.MmbWlt

	// 회원등록id로 비밀번호를 생성함
	password, errMsg := klaytnsdkutility.GetPassword(m.MmbNo)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "WltAddr-->GetPassword", errMsg)
		return false, "", "", ""
	}

	tx := db.Select("wlt_addr").Table("mmb_wlt").Where(`mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ? AND wlt_st_cd = ? AND wlt_psw = ?`, m.MmbNo, m.BlkchnDvCd, m.CoinTknCd, "WL00100001", password)
	rows, err := tx.Scan(&mmbWlt).Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "WltAddr-->Select", err.Error())
		return false, "", "", ""
	}

	var wltID string
	for rows.Next() {
		rows.Scan(&wltID)
		if !strings.HasPrefix("0x", wltID) {
			wltID = "0x" + wltID
		}
	}

	// 쿼리결과가 없을 때
	if wltID == "" {
		return false, "", "", ""
	}

	return true, "", "", wltID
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

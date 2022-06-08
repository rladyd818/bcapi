package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bizmafia "bcapi/com/bizmodels/mafia/wlt"
	"bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"strings"

	"gorm.io/gorm"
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
func KlaytnaddressinfoinquiryInfo(db *gorm.DB, m bizmafia.Klaytnaddressinfoinquiry) (bool, string, string, string) {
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

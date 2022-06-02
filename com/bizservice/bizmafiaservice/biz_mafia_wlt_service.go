package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/database/dbmodels/mafia/wlt"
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

// function name : WltAddr
// @Summary : db에서 회원등록id에 해당하는 지갑주소를 가져온다.
// @Description : api명세서가 나오기 전 기본적인 틀만 만들어둔 상태
// @Param db *gorm.DB,
// @Return bool, string, string, string
func WltAddr(db *gorm.DB) (bool, string, string, string) {
	var mmbWlt wlt.MmbWlt

	tx := db.Select("wlt_addr").Table("mmb_wlt").Where(`mmb_reg_id = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ? AND wlt_st_cd = ? AND wlt_psw = ?`, "MB202205231111b1b2b1", "BC00100001", "BC00200002", "WL00100001", "82bb7aac7f32e78dbac56e4cea95cdf40e36f51f662642a4ad15fb9f3385ef8e185c90406cdf79bcb3c79c17c661f256d63faa8daf10dce196985b6c5659f5ba")
	rows, err := tx.Scan(&mmbWlt).Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "KlaytnWltAddr-->Select", err.Error())
		return false, "", "", ""
	}

	var wltID string
	for rows.Next() {
		rows.Scan(&wltID)
		if !strings.HasPrefix("0x", wltID) {
			wltID = "0x" + wltID
		}
	}

	return true, "", "", wltID
}

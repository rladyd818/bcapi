package wlt

import "time"

// 회원 지갑 테이블
type MmbWlt struct {
	MmbRegId       string    `json:"mmb_reg_id" gorm:"column:mmb_reg_id"`
	WltRegSeq      int       `json:"wlt_reg_seq" gorm:"column:wlt_reg_seq"`
	BlkchnDvCd     string    `json:"blkchn_dv_cd" gorm:"column:blkchn_dv_cd"`
	CoinTknCd      string    `json:"coin_tkn_cd" gorm:"column:coin_tkn_cd"`
	WltNm          string    `json:"wlt_nm" gorm:"column:wlt_nm"`
	WltStCd        string    `json:"wlt_st_cd" gorm:"column:wlt_st_cd"`
	PrvkeyFilePath string    `json:"prvkey_file_path" gorm:"column:prvkey_file_path"`
	WltAddr        string    `json:"wlt_addr" gorm:"column:wlt_addr"`
	WltPsw         string    `json:"wlt_psw" gorm:"column:wlt_psw"`
	Regdt          time.Time `json:"regdt" gorm:"column:regdt"`
	Regr           string    `json:"regr" gorm:"column:regr"`
	Moddt          time.Time `json:"moddt" gorm:"column:moddt"`
	Modifr         string    `json:"modifr" gorm:"column:modifr"`
}

package wlt

import "time"

// 회원 지갑 테이블
type MmbWlt struct {
	MmbRegId       string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`  //회원등록ID
	WltRegSeq      int       `json:"wallet_reg_seq" gorm:"column:wlt_reg_seq"`             //지갑등록SEQ
	BlkchnDvCd     string    `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`       //블록체인구분코드
	CoinTknCd      string    `json:"coin_token_code" gorm:"column:coin_tkn_cd"`            //코인토큰코드
	WltNm          string    `json:"wallet_name" gorm:"column:wlt_nm"`                     //지갑명
	WltStCd        string    `json:"wallet_state_code" gorm:"column:wlt_st_cd"`            //지갑상태코드
	PrvkeyFilePath string    `json:"private_key_file_path" gorm:"column:prvkey_file_path"` //개인키파일경로
	WltAddr        string    `json:"wallet_address" gorm:"column:wlt_addr"`                //지갑주소
	WltPsw         string    `json:"wallet_passwd" gorm:"column:wlt_psw"`                  //지갑암호
	Regdt          time.Time `json:"registdate" gorm:"column:regdt"`                       //등록일
	Regr           string    `json:"regusr" gorm:"column:regr"`                            //등록자
	Moddt          time.Time `json:"moddate" gorm:"column:moddt"`                          //수정일
	Modifr         string    `json:"modusr" gorm:"column:modifr"`                          //수정자
}

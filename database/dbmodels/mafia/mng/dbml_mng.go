package mng

import (
	"database/sql"
	"time"
)

// AdmnInfo : 관리자정보
type AdmnInfo struct {
	AdmnRegId string         `json:"admin_reg_id" gorm:"primary_key; column:admn_reg_id"` //관리자등록ID
	AdmnNo    string         `json:"admin_number" gorm:"column:admn_no"`                  //관리자번호
	AdmnNm    string         `json:"admin_name" gorm:"column:admn_nm"`                    //관리자성명
	LgnId     string         `json:"login_id" gorm:"column:lgn_id"`                       //로그인ID
	LgnPwd    string         `json:"login_paswd" gorm:"column:lgn_pwd"`                   //로그인비밀번호
	AdmnStCd  string         `json:"admin_state_code" gorm:"column:admn_st_cd"`           //관리자상태코드
	Eml       string         `json:"email" gorm:"column:eml"`                             //이메일
	CphoneNo  string         `json:"mphone_number" gorm:"column:cphone_no"`               //휴대폰번호
	NrstCondt string         `json:"nrt_conndate" gorm:"column:nrst_condt"`               //최근접속일
	Regdt     time.Time      `json:"registdate" gorm:"column:regdt"`                      //등록일
	Regr      string         `json:"regusr" gorm:"column:regr"`                           //등록자
	Moddt     sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         //수정일
	Modifr    sql.NullString `json:"modusr" gorm:"column:modifr"`                         //수정자
}

// TableName : admn_info
func (AdmnInfo) TableName() string {
	return "admn_info"
}

// AdmnCntnLog : 관리자접속로그
type AdmnCntnLog struct {
	AdmnRegId string    `json:"admin_reg_id" gorm:"primary_key; column:admn_reg_id"` //관리자등록ID
	CntnHr    time.Time `json:"conn_hour" gorm:"primary_key; column:cntn_hr"`        //접속시간
	AdmnLogCd string    `json:"admin_log_code" gorm:"column:admn_log_cd"`            //관리자로그코드
}

// TableName : admn_cntn_log
func (AdmnCntnLog) TableName() string {
	return "admn_cntn_log"
}

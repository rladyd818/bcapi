package mng

import (
	"database/sql"
	"time"
)

// AdmnInfo : 관리자정보
type AdmnInfo struct {
	AdmnRegId      string         `json:"admin_reg_id" gorm:"primary_key; column:admn_reg_id"` //관리자등록ID
	AdmnNo         string         `json:"admin_number" gorm:"column:admn_no"`                  //관리자번호
	AdmnNm         string         `json:"admin_name" gorm:"column:admn_nm"`                    //관리자성명
	LgnId          string         `json:"login_id" gorm:"column:lgn_id"`                       //로그인ID
	LgnPwd         string         `json:"login_paswd" gorm:"column:lgn_pwd"`                   //로그인비밀번호
	AdmnStCd       string         `json:"admin_state_code" gorm:"column:admn_st_cd"`           //관리자상태코드
	Eml            string         `json:"email" gorm:"column:eml"`                             //이메일
	CphoneNo       string         `json:"mphone_number" gorm:"column:cphone_no"`               //휴대폰번호
	NrstCondt      string         `json:"nrt_conndate" gorm:"column:nrst_condt"`               //최근접속일
	GoglOtimpRegYn string         `json:"gogle_otp_reg_fg" gorm:"column:gogl_otimp_reg_yn"`    //구글OTP등록여부
	GoglOtimpKy    string         `json:"gogle_otp_key" gorm:"column:gogl_otimp_ky"`           //구글OTP키
	ChgGoglOtimpKy string         `json:"chg_gogle_otp_key" gorm:"column:chg_gogl_otimp_ky"`   //변경구글OTP키
	Regdt          time.Time      `json:"registdate" gorm:"column:regdt"`                      //등록일
	Regr           string         `json:"regusr" gorm:"column:regr"`                           //등록자
	Moddt          sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         //수정일
	Modifr         sql.NullString `json:"modusr" gorm:"column:modifr"`                         //수정자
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

// AdmnAuthGrpMapp : 관리자권한그룹맵핑
type AdmnAuthGrpMapp struct {
	AdmnRegId    string    `json:"admin_reg_id" gorm:"primary_key; column:admn_reg_id"`               //관리자등록ID
	AuthGrpRegId string    `json:"authority_group_reg_id" gorm:"primary_key; column:auth_grp_reg_id"` //권한그룹등록ID
	Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                                    //등록일
	Regr         string    `json:"regusr" gorm:"column:regr"`                                         //등록자
}

// TableName : admn_auth_grp_mapp
func (AdmnAuthGrpMapp) TableName() string {
	return "admn_auth_grp_mapp"
}

// AdmnAuthGrp : 관리자권한그룹
type AdmnAuthGrp struct {
	AuthGrpRegId string         `json:"authority_group_reg_id" gorm:"primary_key; column:auth_grp_reg_id"` //권한그룹등록ID
	AuthGrpCd    string         `json:"authority_group_code" gorm:"column:auth_grp_cd"`                    //권한그룹코드
	UseYn        string         `json:"use_fg" gorm:"column:use_yn"`                                       //사용여부
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                                    //등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                                         //등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                       //수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                                       //수정자
}

// TableName : admn_auth_grp
func (AdmnAuthGrp) TableName() string {
	return "admn_auth_grp"
}

// AdmnAuthGrpMenuMapp : 관리자권한그룹메뉴맵핑
type AdmnAuthGrpMenuMapp struct {
	AuthGrpRegId string    `json:"authority_group_reg_id" gorm:"primary_key; column:auth_grp_reg_id"` //권한그룹등록ID
	MenuCd       string    `json:"menu_code" gorm:"primary_key; column:menu_cd"`                      //메뉴코드
	Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                                    //등록일
	Regr         string    `json:"regusr" gorm:"column:regr"`                                         //등록자
}

// TableName : admn_auth_grp_menu_mapp
func (AdmnAuthGrpMenuMapp) TableName() string {
	return "admn_auth_grp_menu_mapp"
}

// AdmnMenuInfo : 관리자메뉴정보
type AdmnMenuInfo struct {
	MenuCd     string         `json:"menu_code" gorm:"primary_key; column:menu_cd"` // 메뉴코드
	MenuNo     string         `json:"menu_number" gorm:"column:menu_no"`            // 메뉴번호
	MenuNm     string         `json:"menu_name" gorm:"column:menu_nm"`              // 메뉴명
	PrtsMenuCd sql.NullString `json:"parents_menu_code" gorm:"column:prts_menu_cd"` // 부모메뉴코드
	MenuLvl    int64          `json:"menu_level" gorm:"column:menu_lvl"`            // 메뉴레벨
	UseYn      string         `json:"use_fg" gorm:"column:use_yn"`                  // 사용여부
	LnkYn      string         `json:"lnk_fg" gorm:"column:lnk_yn"`                  // 링크여부
	MenuUrl    string         `json:"menu_url" gorm:"column:menu_url"`              // 메뉴URL
	SrtSeq     int64          `json:"sort_seqen" gorm:"column:srt_seq"`             // 정렬순서
	Regdt      time.Time      `json:"registdate" gorm:"column:regdt"`               // 등록일
	Regr       string         `json:"regusr" gorm:"column:regr"`                    // 등록자
	Moddt      sql.NullTime   `json:"moddate" gorm:"column:moddt"`                  // 수정일
	Modifr     sql.NullString `json:"modusr" gorm:"column:modifr"`                  // 수정자
}

// TableName : admn_menu_info
func (AdmnMenuInfo) TableName() string {
	return "admn_menu_info"
}

// AdmnMenuPgmMapp : 관리자메뉴프로그램맵핑
type AdmnMenuPgmMapp struct {
	MenuCd   string    `json:"menu_code" gorm:"primary_key; column:menu_cd"`         //메뉴코드
	PgmRegId string    `json:"program_reg_id" gorm:"primary_key; column:pgm_reg_id"` //프로그램등록ID
	Regdt    time.Time `json:"registdate" gorm:"column:regdt"`                       //등록일
	Regr     string    `json:"regusr" gorm:"column:regr"`                            //등록자

}

// TableName : admn_menu_pgm_mapp
func (AdmnMenuPgmMapp) TableName() string {
	return "admn_menu_pgm_mapp"
}

// AdmnPgmUrl : 관리자프로그램URL
type AdmnPgmUrl struct {
	PgmRegId   string         `json:"program_reg_id" gorm:"primary_key; column:pgm_reg_id"` //프로그램등록ID
	PgmDvCd    string         `json:"program_div_code" gorm:"column:pgm_dv_cd"`             //프로그램구분코드
	PgmId      string         `json:"program_id" gorm:"column:pgm_id"`                      //프로그램ID
	PgmNm      string         `json:"program_name" gorm:"column:pgm_nm"`                    //프로그램명
	PgmCallUrl string         `json:"program_call_url" gorm:"column:pgm_call_url"`          //프로그램호출URL
	Regdt      time.Time      `json:"registdate" gorm:"column:regdt"`                       //등록일
	Regr       string         `json:"regusr" gorm:"column:regr"`                            //등록자
	Moddt      sql.NullTime   `json:"moddate" gorm:"column:moddt"`                          //수정일
	Modifr     sql.NullString `json:"modusr" gorm:"column:modifr"`                          //수정자
}

// TableName : admn_pgm_url
func (AdmnPgmUrl) TableName() string {
	return "admn_pgm_url"
}

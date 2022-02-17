package common

import "time"

// SearchComCdGrp : 공통코드 그룹 정보
type SearchComCdGrp struct {
	ComCdGrpCd string `gorm:"column:com_cd_grp_id"`
	ComCdGrpNm string `gorm:"column:com_cd_grp_nm"`
}

// SearchComCdInfo : 공통코드 정보
type SearchComCdInfo struct {
	ComCd      string `json:"com_cd" gorm:"column:com_cd"`
	ComCdNm    string `json:"com_cd_nm" gorm:"column:com_cd_nm"`
	ComCdDestn string `json:"com_cd_desctn" gorm:"column:com_cd_destn"`
}

// SearchComGrpCdList : 공통코드 그룹별 코드 정보
type SearchComGrpCdList struct {
	ComCdGrpCd string            `json:"com_cd_grp_id"`
	ComCdGrpNm string            `json:"com_cd_grp_nm"`
	ComCdList  []SearchComCdInfo `json:"com_cd_list"`
}

// ComCdGrp : 공통코드 그룹 정보
type ComCdGrp struct {
	ComCdGrpCd string       `json:"com_cd_grp_id" gorm:"primary_key; column:com_cd_grp_id"`
	ComCdGrpNm string       `json:"com_cd_grp_nm" gorm:"column:com_cd_grp_nm"`
	ComCdList  []*ComCdInfo `json:"com_cd_list" gorm:"ForeignKey:ComCdGrpCd"`
}

// TableName : ComCdGrp
func (ComCdGrp) TableName() string {
	return "com_cd_grp"
}

// ComCdInfo : 공통코드 정보
type ComCdInfo struct {
	ComCd      string `json:"-" gorm:"primary_key; column:com_cd"`
	ComCdGrpCd string `json:"-" gorm:"primary_key; column:com_cd_grp_id"`
	PrtsComCd  string `json:"-" gorm:"column:prts_com_cd"`
	ComCdNm    string `json:"-" gorm:"column:com_cd_nm"`
	UseYn      string `json:"-" gorm:"column:use_yn"`
	SrtSeq     int    `json:"-" gorm:"column:srt_seq"`
	RefnValue1 string `json:"-" gorm:"column:refn_value_1"`
	RefnValue2 string `json:"-" gorm:"column:refn_value_2"`
	RefnValue3 string `json:"-" gorm:"column:refn_value_3"`
	RefnValue4 string `json:"-" gorm:"column:refn_value_4"`
	RefnValue5 string `json:"-" gorm:"column:refn_value_5"`
}

// TableName : ComCdInfo
func (ComCdInfo) TableName() string {
	return "com_cd_info"
}

// Dummy : Dummy 정보
type Dummy struct {
	SrvrTime time.Time `json:"srvr_time" gorm:"column:srvr_time"` // 서버시간
}

// TableName : faq_info
func (Dummy) TableName() string {
	return "dummy"
}

// TableName : Tests
type Test struct {
	ID       int `gorm:"primaryKey"`
	TestData string
}

// TestReq : DB LOG Test용
type TestReq struct {
	ID int `json:"id"`
}

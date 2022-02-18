package nft

import (
	"database/sql"
	"time"
)

// FaqInfo : FAQ 정보
type FaqInfo struct {
	FaqRegID string       `json:"-" gorm:"primary_key; column:faq_reg_id"`            // faq등록ID
	FaqNo    int          `json:"faq_number" gorm:"index; column:faq_no"`             // faq번호
	Title    string       `json:"title" gorm:"column:title"`                          // 제목
	Ctt      string       `json:"contents" gorm:"column:ctt"`                         // 내용
	FaqDvCd  string       `json:"faq_div_code" gorm:"column:faq_dv_cd"`               // faq구분코드
	Regdt    time.Time    `json:"registday" gorm:"autoCreateTime:nano; column:regdt"` // 등록일
	Regr     string       `json:"regusr" gorm:"column:regr"`                          // 등록자
	Moddt    sql.NullTime `json:"modday" gorm:"column:moddt"`                         // 수정일
	Modifr   string       `json:"modusr" gorm:"column:modifr"`                        // 수정자
}

// TableName : faq_info
func (FaqInfo) TableName() string {
	return "faq_info"
}

// MaxFaqNoInfo : MAX FAQ NO
type MaxFaqNoInfo struct {
	MaxNo int `json:"faq_no" gorm:"column:faq_no"`
}

// FaqInqInfo : FAQ 조회 정보
type FaqInqInfo struct {
	FaqRegID string       `json:"-" gorm:"primary_key; column:faq_reg_id"`            // faq등록ID
	FaqNo    int          `json:"faq_number" gorm:"index; column:faq_no"`             // faq번호
	Title    string       `json:"title" gorm:"column:title"`                          // 제목
	Ctt      string       `json:"contents" gorm:"column:ctt"`                         // 내용
	FaqDvCd  string       `json:"faq_div_code" gorm:"column:faq_dv_cd"`               // faq구분코드
	FaqDvNm  string       `json:"faq_div_name" gorm:"column:faq_dv_nm"`               // faq구분명
	Regdt    time.Time    `json:"registday" gorm:"autoCreateTime:nano; column:regdt"` // 등록일
	Regr     string       `json:"regusr" gorm:"column:regr"`                          // 등록자
	Moddt    sql.NullTime `json:"modday" gorm:"column:moddt"`                         // 수정일
	Modifr   string       `json:"modusr" gorm:"column:modifr"`                        // 수정자
}

// TableName : faq_info
func (FaqInqInfo) TableName() string {
	return "faq_info"
}

//// CtgrInfo : 카테고리 정보
//type CtgrInfo struct {
//	CtgrCd string // 카테고리코드
//	CtgrNm string // 카테고리명
//}
//
//// 	CtgrInfo      CtgrInfo       `json:"contents" gorm:"embedded;embeddedPrefix:ctgi_"`                         //

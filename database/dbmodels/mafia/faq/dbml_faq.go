package faq

import (
	"database/sql"
	"time"
)

// FaqInfo : FAQ정보
type FaqInfo struct {
	FaqRegId     string         `json:"faq_reg_id" gorm:"primary_key; column:faq_reg_id"` //FAQ등록ID
	PrtsFaqRegId string         `json:"parents_faq_reg_id" gorm:"column:prts_faq_reg_id"` //부모FAQ등록ID
	FaqDvCd      string         `json:"faq_div_code" gorm:"column:faq_dv_cd"`             //FAQ구분코드
	FaqNo        int64          `json:"faq_number" gorm:"column:faq_no"`                  //FAQ번호
	Title        string         `json:"title" gorm:"column:title"`                        //제목
	Ctt          string         `json:"contents" gorm:"column:ctt"`                       //내용
	SrtSeq       int64          `json:"sort_seqen" gorm:"column:srt_seq"`                 //정렬순서
	Regdt        time.Time      `json:"registdate" gorm:"column:regdt"`                   //등록일
	Regr         string         `json:"regusr" gorm:"column:regr"`                        //등록자
	Moddt        sql.NullTime   `json:"moddate" gorm:"column:moddt"`                      //수정일
	Modifr       sql.NullString `json:"modusr" gorm:"column:modifr"`                      //수정자

}

// TableName : faq_info
func (FaqInfo) TableName() string {
	return "faq_info"
}

package faq

import (
	"database/sql"
	"time"
)

type FaqInfo struct {
	FaqRegId     string         `json:"faq_reg_id"`         //FAQ등록ID
	PrtsFaqRegId string         `json:"parents_faq_reg_id"` //부모FAQ등록ID
	FaqDvCd      string         `json:"faq_div_code"`       //FAQ구분코드
	FaqNo        int64          `json:"faq_number"`         //FAQ번호
	PrtsFaqNo    int64          `json:"parents_faq_number"` //부모FAQ번호
	Title        string         `json:"title"`              //제목
	Ctt          string         `json:"contents"`           //내용
	SrtSeq       int64          `json:"sort_seqen"`         //정렬순서
	Regdt        time.Time      `json:"registdate"`         //등록일
	Regr         string         `json:"regusr"`             //등록자
	Moddt        sql.NullTime   `json:"moddate"`            //수정일
	Modifr       sql.NullString `json:"modusr"`             //수정자                                 //등록일
}

func (FaqInfo) TableName() string {
	return "faq_info"
}

// InitFaqInfo : FaqInfo{} 초기화
func (fi *FaqInfo) InitFaqInfo() {
	fi.FaqRegId = ""
	fi.PrtsFaqRegId = ""
	fi.FaqDvCd = ""
	fi.FaqNo = int64(0)
	fi.Title = ""
	fi.Ctt = ""
	fi.SrtSeq = int64(0)
	fi.Regdt = time.Time{}
	fi.Regr = ""
	fi.Moddt = sql.NullTime{}
	fi.Modifr = sql.NullString{}
}

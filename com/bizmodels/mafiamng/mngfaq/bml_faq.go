package mngfaq

// FaqListReq - FAQ목록요청
type FaqListReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	Srchw  string `json:"srchtext" binding:"omitempty"`    //검색어
}

// FaqListReply - FAQ목록회신
type FaqList struct {
	FaqNo     int64  `json:"faq_number" gorm:"column:faq_no"`              //FAQ번호
	PrtsFaqNo int64  `json:"parents_faq_number" gorm:"column:prts_faq_no"` //부모FAQ번호
	FaqDvCd   string `json:"faq_div_code" gorm:"column:faq_dv_cd"`         //FAQ구분코드
	FaqTitle  string `json:"faq_title" gorm:"column:title"`                //FAQ제목
	SrtSeq    int64  `json:"sort_seqen" gorm:"column:srt_seq"`             //정렬순서
	SrtLvl    int64  `json:"sort_level" gorm:"column:srt_lvl"`             //정렬레벨
	Regdt     string `json:"registdate" gorm:"column:regdt"`               //등록일
	Moddt     string `json:"moddate" gorm:"column:moddt"`                  //수정일
}

// FaqListReply - FAQ목록회신
type FaqListReply struct {
	FaqList []FaqList `json:"faq_list"` //FAQ목록
}

// FaqDtlsInfoReq - FAQ상세정보요청
type FaqDtlsInfoReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	FaqNo  int64  `json:"faq_number" binding:"required"`   //FAQ번호
}

// FaqDtlsInfoReply - FAQ상세정보회신
type FaqDtlsInfoReply struct {
	FaqNo    int64  `json:"faq_number" gorm:"column:faq_no"`           //FAQ번호
	FaqDvCd  string `json:"faq_div_code" gorm:"column:faq_dv_cd"`      //FAQ구분코드
	UprFaqNo int64  `json:"upper_faq_number" gorm:"column:upr_faq_no"` //상위FAQ번호
	FaqTitle string `json:"faq_title" gorm:"column:title"`             //FAQ제목
	FaqCtt   string `json:"faq_contents" gorm:"column:ctt"`            //FAQ내용
	Regdt    string `json:"registdate" gorm:"column:regdt"`            //등록일
	Moddt    string `json:"moddate" gorm:"column:moddt"`               //수정일
}

// FaqSeqChgReqInfo - FAQ순서변경요청정보
type FaqSeqChgReqInfo struct {
	AdmnNo   string `json:"admin_number" binding:"required"`   //관리자번호
	FaqNo    int64  `json:"faq_number" binding:"required"`     //FAQ번호
	FaqDvCd  string `json:"faq_div_code" binding:"required"`   //FAQ구분코드
	ChgFaqNo int64  `json:"chg_faq_number" binding:"required"` //변경FAQ번호
}

// FaqSaveRe보Info - FAQ저장요청정보
type FaqSaveReqInfo struct {
	AdmnNo   string `json:"admin_number" binding:"required"`      //관리자번호
	FaqNo    int64  `json:"faq_number" binding:"omitempty"`       //FAQ번호 0이면 신규FAQ등록
	FaqDvCd  string `json:"faq_div_code" binding:"required"`      //FAQ구분코드
	FaqTitle string `json:"faq_title" binding:"required"`         //FAQ제목
	FaqCtt   string `json:"faq_contents" binding:"omitempty"`     //FAQ내용
	UprFaqNo int64  `json:"upper_faq_number" binding:"omitempty"` //상위FAQ번호 0이면 상위번호 없음
}

// FaqDelReqInfo - FAQ삭제요청정보
type FaqDelReqInfo struct {
	AdmnNo  string `json:"admin_number" binding:"required"` //관리자번호
	FaqNo   int64  `json:"faq_number" binding:"required"`   //FAQ번호
	FaqDvCd string `json:"faq_div_code" binding:"required"` //FAQ구분코드
}

// UprFaqListReq - 상위FAQ목록요청
type UprFaqListReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
}

// 상위FAQ목록회신 - 상위FAQ목록
type UprFaqList struct {
	UprFaqNo    int64  `json:"upper_faq_number" gorm:"column:faq_no"` //상위FAQ번호
	UprFaqTitle string `json:"upper_faq_title" gorm:"column:title"`   //상위FAQ제목
}

// UprFaqListReply - 상위FAQ목록회신
type UprFaqListReply struct {
	UprFaqList []UprFaqList `json:"upper_faq_list"` //상위FAQ목록
}

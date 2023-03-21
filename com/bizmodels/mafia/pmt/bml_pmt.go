package pmt

// PmtMetdListInq: 결제수단 목록 조회 요청
type PmtMetdListInq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// PmtMetd: 결제수단
type PmtMetd struct {
	PmtMetdNo    string `json:"payment_mthd_number"`       //결제수단번호
	PmtMetdNm    string `json:"payment_mthd_name"`         //결제수단명
	PmtMetdRegNo string `json:"payment_mthd_reg_number"`   //결제수단등록번호
	RpsPmtYn     string `json:"representation_payment_fg"` //대표결제여부
	SrtSeq       string `json:"sort_seqen"`                //정렬순서
}

// PmtMetdListInq: 결제수단 목록 조회 회신
type PmtMetdListInqReply struct {
	PmtMetdList []PmtMetd `json:"payment_mthd_list"` //결제수단목록

}

// CrdTcrdReg: 신용카드 등록 요청
type CrdtcrdReg struct {
	MmbNo          string `json:"member_number" binding:"required"`            //회원번호
	PmtMetdDvCd    string `json:"payment_mthd_div_code" binding:"required"`    //결제수단구분코드
	CrdNo          string `json:"card_number" binding:"required"`              //카드번호
	ValdTrmYear    string `json:"valid_term_year" binding:"required"`          //유효기간년
	ValdTrmMm      string `json:"valid_term_mm" binding:"required"`            //유효기간월
	Pwd            string `json:"paswd" binding:"required"`                    //비밀번호
	PsnlBzCertInfo string `json:"personal_biz_certfc_info" binding:"required"` //개인사업자인증정보
}

// CrdtcrdDel: 신용카드 삭제 요청
type CrdtcrdDel struct {
	MmbNo     string `json:"member_number" binding:"required"`       //회원번호
	PmtMetdNo string `json:"payment_mthd_number" binding:"required"` //결제수단번호
}

// RpsPmtMetdSettp: 대표 결제 수단 설정 요청
type RpsPmtMetdSettp struct {
	MmbNo     string `json:"member_number" binding:"required"`       //회원번호
	PmtMetdNo string `json:"payment_mthd_number" binding:"required"` //결제수단번호
}

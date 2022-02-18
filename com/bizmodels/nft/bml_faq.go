package nft

// FaqInfo : FAQ 정보
type FaqInfo struct {
	FaqNo   string `json:"faq_number"`   // faq번호
	Title   string `json:"title"`        // 제목
	Ctt     string `json:"contents"`     // 내용
	FaqDvCd string `json:"faq_div_code"` // faq구분코드
	FaqDvNm string `json:"faq_div_name"` // faq구분명
	Regdt   string `json:"registday"`    // 등록일
	Regr    string `json:"regusr"`       // 등록자
	Moddt   string `json:"modday"`       // 수정일
	Modifr  string `json:"modusr"`       // 수정자
}

// FaqRegReq : FAQ 등록 요청
type FaqRegReq struct {
	Title   string `json:"title"`        // 제목
	Ctt     string `json:"contents"`     // 내용
	FaqDvCd string `json:"faq_div_code"` // faq구분코드
}

// FaqChgReq : FAQ 수정 요청
type FaqChgReq struct {
	FaqNo   int    `json:"faq_number"`   // faq번호
	Title   string `json:"title"`        // 제목
	Ctt     string `json:"contents"`     // 내용
	FaqDvCd string `json:"faq_div_code"` // faq구분코드
}

// FaqDelReq : FAQ 삭제 요청
type FaqDelReq struct {
	FaqNo int `json:"faq_number"` // faq번호
}

// FaqInqReq : FAQ 조회 요청
type FaqInqReq struct {
	FaqNo int `json:"faq_number"` // faq번호
}

// FaqListInqReq : FAQ 목록 조회 요청
type FaqListInqReq struct {
	Title string `json:"title"`    // 제목
	Ctt   string `json:"contents"` // 내용
}

package nft

// FaqInfo : FAQ 정보
type FaqInfo struct {
	FaqNo  string `json:"faq_number"` // faq번호
	Title  string `json:"title"`      // 제목
	Ctt    string `json:"contents"`   // 내용
	Regdt  string `json:"registday"`  // 등록일
	Regr   string `json:"regusr"`     // 등록자
	Moddt  string `json:"modday"`     // 수정일
	Modifr string `json:"modusr"`     // 수정자
}

// FaqRegReq : FAQ 등록 요청
type FaqRegReq struct {
	Title string `json:"title"`    // 제목
	Ctt   string `json:"contents"` // 내용
}

// FaqChgReq : FAQ 수정 요청
type FaqChgReq struct {
	FaqNo string `json:"faq_number"` // faq번호
	Title string `json:"title"`      // 제목
	Ctt   string `json:"contents"`   // 내용
}

// FaqDelReq : FAQ 삭제 요청
type FaqDelReq struct {
	FaqNo string `json:"faq_number"` // faq번호
	Title string `json:"title"`      // 제목
	Ctt   string `json:"contents"`   // 내용
}

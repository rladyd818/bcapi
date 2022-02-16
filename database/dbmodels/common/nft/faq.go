package nft

// FaqInfo : FAQ 정보
type FaqInfo struct {
	FaqRegId string `json:"-" gorm:"primary_key; column:faq_reg_id"` // faq번호
	FaqNo    string `json:"faq_number" gorm:"column:faq_no"`         // faq번호
	Title    string `json:"title" gorm:"column:title"`               // 제목
	Ctt      string `json:"contents" gorm:"column:ctt"`              // 내용
	Regdt    string `json:"registday" gorm:"column:regdt"`           // 등록일
	Regr     string `json:"regusr" gorm:"column:regr"`               // 등록자
	Moddt    string `json:"modday" gorm:"column:moddt"`              // 수정일
	Modifr   string `json:"modusr" gorm:"column:modifr"`             // 수정자
}

// TableName : faq_info
func (FaqInfo) TableName() string {
	return "faq_info"
}

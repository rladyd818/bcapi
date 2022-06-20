package cart

// CartRegReq : 카르텔등록요청
type CartRegReq struct {
	MmbNo        string `json:"member_number" binding:"required"`          //회원번호
	CartNm       string `json:"cartl_name" binding:"required"`             //카르텔명
	CartDestn    string `json:"cartl_desctn" binding:"required"`           //카르텔설명
	NtryApvYn    string `json:"entry_approval_fg" binding:"required"`      //가입승인여부
	CncrnSphrCd  string `json:"concern_sphere_code" binding:"required"`    //관심분야코드
	CartTmpRegId string `json:"cartl_temporary_reg_id" binding:"required"` //카르텔임시등록ID
}

// MaxCartNoInfo : MAX CART NO
type MaxCartNoInfo struct {
	MaxCartNo string `json:"max_cartl_number" gorm:"column:cart_no"` //카르텔번호
}

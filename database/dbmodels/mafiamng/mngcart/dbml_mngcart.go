package mngcart

// RcmdCart : 추천 카르텔
type RcmdCart struct {
	CartRegId string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"` //카르텔등록ID
	SrtSeq    int64  `json:"sort_seqen" gorm:"column:srt_seq"`                    //정렬순서
}

// TableName : rcmd_cart
func (RcmdCart) TableName() string {
	return "rcmd_cart"
}

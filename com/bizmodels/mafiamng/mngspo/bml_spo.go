package mngspo

// CartMmbHoldSposPintInfo : 카르텔회원보유후원포인트
type CartMmbHoldSposPintInfo struct {
	SposHoldPint int64  `json:"spnsh_holding_point" gorm:"column:spos_hold_pint"` // 후원보유포인트
	PintNm       string `json:"point_name" gorm:"column:pint_nm"`                 // 포인트명
}

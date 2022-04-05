package nft

// CoinInfo : 코인 정보
type CoinInfo struct {
	Datas  Data
	Status string `json:"status"`
}

type Data struct {
	CoinName         string `json:"coin_name" gorm:"column:coin_name"`
	OpeningPrice     string `json:"opening_price" gorm:"column:open_price"`
	ClosingPrice     string `json:"closing_price" gorm:"column:close_price"`
	MinPrice         string `json:"min_price" gorm:"column:min_price"`
	MaxPrice         string `json:"max_price" gorm:"column:max_price"`
	PrevClosingPrice string `json:"prev_closing_price" gorm:"column:ytd_close_price"`
	Date             string `json:"date" gorm:"column:date"`
}

// TableName : coin_info
func (Data) TableName() string {
	return "coin_price"
}

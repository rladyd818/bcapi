package nft

// BalanceInqReq : balance 조회 요청
type BalanceInqReq struct {
	Addr string `json:"address"`
}

// CoinTrmsReq : 코인 전송 요청
type CoinTrmsReq struct {
	KyDv     string `json:"key_div"`
	Prvkey   string `json:"private_key"`
	TrmsAddr string `json:"transmission_address"`
	RecvAddr string `json:"receive_address"`
	TrmsCoin int64  `json:"transmission_coin"`
	GasPrice int64  `json:"gas_price"`
	Gas      int64  `json:"gas"`
}

// SmctrtDeployReq : smart contract deploy 요청
type SmctrtDeployReq struct {
	Addr string `json:"address"`
}

// SmctrtLoadReq : smart contract load 요청
type SmctrtLoadReq struct {
	Addr string `json:"address"`
}

// SmctrtPriceInqReq : smart contract 가격 조회 요청
type SmctrtPriceInqReq struct {
	KyDv       string `json:"key_div"`
	Prvkey     string `json:"private_key"`
	SmctrtAddr string `json:"smartcontract_address"`
	Addr       string `json:"address"`
}

// SmctrtPriceSaveReq : smart contract 가격 저장 요청
type SmctrtPriceSaveReq struct {
	KyDv       string `json:"key_div"`
	Prvkey     string `json:"private_key"`
	SmctrtAddr string `json:"smartcontract_address"`
	Addr       string `json:"address"`
	Price      int64  `json:"price"`
}

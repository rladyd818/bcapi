package nft

// balance 조회 요청
type BalanceInqReq struct {
	Addr string `json:"address"`
}

// 코인 전송 요청
type CoinTrmsReq struct {
	KyDv     string `json:"key_div"`
	Prvkey   string `json:"private_key"`
	TrmsAddr string `json:"transmission_address"`
	RecvAddr string `json:"receive_address"`
	TrmsCoin int64  `json:"transmission_coin"`
	GasPrice int64  `json:"gas_price"`
	Gas      int64  `json:"gas"`
}

// smart contract deploy 요청
type SmctrtDeployReq struct {
	Addr string `json:"address"`
}

// smart contract load 요청
type SmctrtLoadReq struct {
	Addr string `json:"address"`
}

// smart contract 가격 조회 요청
type SmctrtPriceInqReq struct {
	KyDv   string `json:"key_div"`
	Prvkey string `json:"private_key"`
	Addr   string `json:"address"`
}

// smart contract 가격 저장 요청
type SmctrtPriceSaveReq struct {
	KyDv   string `json:"key_div"`
	Prvkey string `json:"private_key"`
	Addr   string `json:"address"`
	Price  int64  `json:"price"`
}

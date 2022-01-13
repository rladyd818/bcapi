package iot

// SensorLogListSearch : 센서 로그 목록 검색
type SensorLogListSearch struct {
	StartID string `json:"start_id"`
	EndID   string `json:"end_id"`
}

// SensorLogInfoSearch : 센서 로그 정보 검색
type SensorLogInfoSearch struct {
	ID string `json:"id"`
}

// SensorLogInfo : 센서 로그 정보
type SensorLogInfo struct {
	ID      string `json:"id"`
	LogHash string `json:"loghash"`
	LogVal  string `json:"logval"`
}

// QueryResult : HLF 쿼리 결과
type QueryResult struct {
	Key    string         `json:"Key"`
	Record *SensorLogInfo `json:"Record"`
}

// TxResult : HLF Insert/Change/Delete Result structure
type TxResult struct {
	ResultCD  string `json:"result_cd"`
	ResultMsg string `json:"result_msg"`
}

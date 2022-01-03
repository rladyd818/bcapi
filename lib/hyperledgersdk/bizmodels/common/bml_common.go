package common

// HLFSendInfo : HLF 요청 정보
type HLFSendInfo struct {
	ChannelNm  string   `json:"channel name"`
	CallFnctNm string   `json:"call_function_name"`
	TrmsInfo   [][]byte `json:"transmission_info"`
}

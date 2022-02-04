package common

import (
	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
	"github.com/hyperledger/fabric-sdk-go/pkg/client/event"
	"github.com/hyperledger/fabric-sdk-go/pkg/common/providers/context"
	"github.com/hyperledger/fabric-sdk-go/pkg/fabsdk"
)

// HLFSendInfo : HLF 요청 정보
type HLFSendInfo struct {
	ChannelNm  string   `json:"channel_name"`
	CallFnctNm string   `json:"call_function_name"`
	TrmsInfo   [][]byte `json:"transmission_info"`
}

// ComHlfNdInfo : HLF 노드 정보
type ComHlfNdInfo struct {
	ChannelNm string `yaml:"organization_id" json:"channel_name"`
	OrgID     string `yaml:"organization_id" json:"organization_id"`           // 조직id
	OrgUsrID  string `yaml:"organization_user_id" json:"organization_user_id"` // 조직사용자id
	GoalNdDmn string `yaml:"goal_node_domain" json:"goal_node_domain"`         // 목표노드도메인
}

// ComHlfNdLodbalInfo : HLF 노드 로드밸런싱 정보
type ComHlfNdLodbalInfo struct {
	LodbalSeq  int              `yaml:"loadbalc_seqen" json:"loadbalc_seqen"`               // 로드밸런싱순서
	CurNo      int              `yaml:"current_number" json:"current_number"`               // 현재번호
	TotNdCnt   int              `yaml:"tot_node_count" json:"tot_node_count"`               // 총노드수
	NdCntnStat []NdCntnStatInfo `yaml:"node_conn_status_info" json:"node_conn_status_info"` // 노드접속현황정보
}

// NdCntnStatInfo : HLF 노드접속현황 정보
type NdCntnStatInfo struct {
	LodbalSeq  int `yaml:"loadbalc_seqen" json:"loadbalc_seqen"`         // 로드밸런싱순서
	CurCntnCnt int `yaml:"current_conn_count" json:"current_conn_count"` // 현재접속수
}

//// ComHlfNdLodbalCurInfo : HLF 노드 로드밸런싱 정보
//type ComHlfNdLodbalCurInfo struct {
//	LodbalSeq int `yaml:"loadbalc_seqen"` // 로드밸런싱순서
//	CurNo     int `yaml:"current_number"` // 현재번호
//}

// ComHlfNdSDKInfo : HLF SDK 정보
type ComHlfNdSDKInfo struct {
	HlfSDK    *fabsdk.FabricSDK       // SDK
	HlfCtx    context.ClientProvider  // ctx
	HlfCcp    context.ChannelProvider // ccp
	HlfCc     *channel.Client         // Hyperledger Chaincode 채널 클라이언트
	HlfCe     *event.Client           // ce
	HlfReqOpt channel.RequestOption   // Hyperledger Chaincode 채널 요청옵션
}

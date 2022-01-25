package common

import (
	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
	"github.com/hyperledger/fabric-sdk-go/pkg/client/event"
	"github.com/hyperledger/fabric-sdk-go/pkg/common/providers/context"
	"github.com/hyperledger/fabric-sdk-go/pkg/fabsdk"
)

// HLFSendInfo : HLF 요청 정보
type HLFSendInfo struct {
	ChannelNm  string   `json:"channel name"`
	CallFnctNm string   `json:"call_function_name"`
	TrmsInfo   [][]byte `json:"transmission_info"`
}

// ComHlfNdInfo : HLF 노드 정보
type ComHlfNdInfo struct {
	OrgID     string `yaml:"organization_id"`      // 조직id
	OrgUsrID  string `yaml:"organization_user_id"` // 조직사용자id
	GoalNdDmn string `yaml:"goal_node_domain"`     // 목표노드도메인
}

// ComHlfNdLodbalInfo : HLF 노드 로드밸런싱 정보
type ComHlfNdLodbalInfo struct {
	LodbalSeq int `yaml:"loadbalc_seqen"` // 로드밸런싱순서
	CurNo     int `yaml:"current_number"` // 현재번호
}

//// ComHlfNdLodbalCurInfo : HLF 노드 로드밸런싱 정보
//type ComHlfNdLodbalCurInfo struct {
//	LodbalSeq int `yaml:"loadbalc_seqen"` // 로드밸런싱순서
//	CurNo     int `yaml:"current_number"` // 현재번호
//}

// ComHlfNdSDKInfo : HLF SDK 정보
type ComHlfNdSDKInfo struct {
	HlfSDK    *fabsdk.FabricSDK       `yaml:"hlf_sdk"`     // SDK
	HlfCtx    context.ClientProvider  `yaml:"hlf_ctx"`     // ctx
	HlfCcp    context.ChannelProvider `yaml:"hlf_ccp"`     // ccp
	HlfCc     *channel.Client         `yaml:"hlf_cc"`      // Hyperledger Chaincode 채널 클라이언트
	HlfCe     *event.Client           `yaml:"hlf_ce"`      // ce
	HlfReqOpt channel.RequestOption   `yaml:"hlf_req_opt"` // Hyperledger Chaincode 채널 요청옵션
}

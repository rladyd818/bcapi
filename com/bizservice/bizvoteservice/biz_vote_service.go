package bizvoteservice

import (
	bmlcommon "bcapi/com/bizmodels/common"
	//bmlhyperledgerproto "bcapi/lib/hyperledgersdk/proto/generated"
	//hyperledgersdkservice "bcapi/lib/hyperledgersdk/service"
	//hyperledgersdkutility "bcapi/lib/hyperledgersdk/utility"

	"bcapi/lib/utility"
)

// 환경설정
var useConfig bmlcommon.SysUseConfig

// 패키지 로드시 초기화
func init() {
	// 개발/운영모드 환경설정 가져오기
	useConfig = utility.GetConfig()
}

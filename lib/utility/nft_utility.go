package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"encoding/json"
)

// NftJsonCre : NFT JSON 파일 생성 및 S3 업로드
// @Summary :
// @Description :
// @Param
// @Return bool, string, string
func NftJsonCre(pNftCrdDvCd string, pBckNm string, pTgtUrl string, pJsonInfo ...interface{}) (rslt bool, errCd string, errMsg string) {

	// struct to byte
	bMarshVal, err := json.Marshal(&pJsonInfo[0])
	if err != nil {
		PrintLog_Legacy(bcncommon.SystemLogError, "NftJsonCre->Marshal", "json.Marshal error")
		return false, "json.Marshal error", "NftJsonCre->Marshal Error"
	}

	PrintLog_Legacy(bcncommon.SystemLogDebug, "NftJsonCre->bMarshVal", bMarshVal)

	// 카드별로 json struct 적용
	switch pNftCrdDvCd {
	case "NF00100001":

	case "NF00100002":

	case "NF00100003":

	case "NF00100005":

	default:
	}
	return true, "", ""
}

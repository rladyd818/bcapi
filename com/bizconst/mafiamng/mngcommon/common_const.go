package mngcommon

// 페이징
const (
	MaxPaginateListCnt = 9999 // 최대 목록 수
	DfltListCnt        = 10   // 기본 목록 수
)

//  오류코드
const (
	// klaytn 오류
	MngE000100001    = "ME000300001"
	MngE000100001Msg = ""

	// 회원관리 오류(코드 임시부여됨)
	MngE000200001     = "ME000200001"
	MngE000200001Caus = "회원 조회 오류"
	MngE000200001Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."

	// 마피아카드 오류(임시로 코드 부여함)
	MngE000300001    = "ME000300001"
	MngE000300001Msg = "카드 검색중에 오류가 발생했습니다."
)

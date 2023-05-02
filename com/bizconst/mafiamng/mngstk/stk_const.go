package mngstk

const (
	// 스마트컨트랙트상태코드
	SmctrtStReg       = "BC00400001" //	등록
	SmctrtStUnuse     = "BC00400002" //	미사용
	SmctrtStDel       = "BC00400003" //	삭제
	SmctrtStDplyReady = "BC00400004" //	배포준비중
	SmctrtStDplyIng   = "BC00400005" //	배포중
	SmctrtStDplyCompl = "BC00400006" //	배포완료
)

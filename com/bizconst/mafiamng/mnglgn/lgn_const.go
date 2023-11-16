package mnglgn

const (
	// 관리자 상태코드
	AdmnStReg      = "MG00100001" // 등록
	AdmnStPwdSettp = "MG00100002" // 비밀번호 설정
	AdmnStUse      = "MG00100003" // 사용
	AdmnStStop     = "MG00100004" // 정지
	AdmnStDel      = "MG00100005" // 삭제

	// 권한그룹코드
	AuthGrpAdmin = "MG00200001" //	관리자
	AuthGrpInner = "MG00200002" //	내부사용자
	AuthGrpOuter = "MG00200003" //	외부사용자
)

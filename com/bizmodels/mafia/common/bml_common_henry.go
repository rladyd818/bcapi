package common

// MmbNtryCartPostListInqReq COM-02-007	회원 가입 카르텔 게시물 목록 조회
type MmbNtryCartPostListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type MmbNtryCartPostListInqReply struct {
	PostList     []PostListForMmbNtryCartPostListInqReq     `json:"post_list"`      //게시물목록
	PostFileList []PostFileListForMmbNtryCartPostListInqReq `json:"post_file_list"` //게시물파일목록
}

type HasCode interface {
	Code() string
	Wrap()
	WrapCode()
	NewErrNCode() *ErrNCode
}

// ErrNCode : 에러를 에러 코드와 에러 메시지를 함께 처리하기 위한 구조체
type ErrNCode struct {
	err  error
	code string
}

func (e *ErrNCode) Error() string {
	return e.err.Error()
}

func (e *ErrNCode) Wrap(err error) {
	e.err = err
}

func (e *ErrNCode) Code() string {
	return e.code
}

func (e *ErrNCode) WrapCode(code string) {
	e.code = code
}

func (e *ErrNCode) NewErrNCode(code string, err error) *ErrNCode {
	return &ErrNCode{code: code, err: err}
}

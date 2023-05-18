package utility

import (
	bcncommon "bcapi/com/bizconst/common"
)

type HasCode interface {
	Error() string
	SetTxSucess(s bool)
	TxSucess() bool
	Err() error
	Code() string
	Msg() string
	Name() string
}

// ErrNCode : 에러를 에러 코드와 에러 메시지를 함께 처리하기 위한 구조체
type ErrNCode struct {
	success         bool // false 이면 tx.rollback()
	err             error
	msg, name, code string
	info            interface{}
}

func (e *ErrNCode) Error() string {
	if e.err == nil {
		return ""
	}
	return e.err.Error()
}

func (e *ErrNCode) SetTxSucess(s bool) {
	e.success = s
}

func (e *ErrNCode) TxSucess() bool {
	return e.success
}

func (e *ErrNCode) Err() error {
	return e.err
}

func (e *ErrNCode) Code() string {
	return e.code
}

func (e *ErrNCode) Msg() string {
	return e.msg
}

func (e *ErrNCode) Name() string {
	return e.name
}

func (e *ErrNCode) Info() interface{} {
	return e.info
}

func (e *ErrNCode) SetTxCommitYn(yn bool) *ErrNCode {
	e.SetTxSucess(yn)
	return e
}

// NewTxSuccess : 에러를 출력 후 ErrNCode 를 생성. 에러코드에 따른 트랜잭션 성공여부 결정됨
func (e *ErrNCode) NewTxSuccess(pInfo interface{}, tag, code, name, msg string, err error) *ErrNCode {
	var (
		errMsg  string
		errMode bcncommon.SystemLogMode
		txYn    = false
	)

	errMode = bcncommon.SystemLogDebug
	if err != nil {
		errMsg = err.Error()
		errMode = bcncommon.SystemLogError
	}

	PrintLog(pInfo, errMode, tag, code, name, msg, errMsg)

	// 에러코드가 없으면 트렌잭션 성공
	if len(code) < 1 {
		txYn = true
	}

	return &ErrNCode{info: pInfo, success: txYn, code: code, name: name, msg: msg, err: err}
}

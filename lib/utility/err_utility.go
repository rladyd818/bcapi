package utility

import (
	bcncommon "bcapi/com/bizconst/common"
)

type HasCode interface {
	Error() string
	Yn() bool
	Err() error
	Code() string
	Msg() string
	Name() string
	NewErrNCode() *ErrNCode
}

// ErrNCode : 에러를 에러 코드와 에러 메시지를 함께 처리하기 위한 구조체
type ErrNCode struct {
	yn   bool
	err  error
	msg  string
	name string
	code string
}

func (e *ErrNCode) Error() string {
	if e.err == nil {
		return ""
	}
	return e.err.Error()
}

func (e *ErrNCode) Yn() bool {
	return e.yn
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

func (e *ErrNCode) NewErrNCode(tag, code, name, msg string, err error) *ErrNCode {
	if err != nil {
		PrintLog(bcncommon.SystemLogError, tag, code, name, msg, err.Error())
	} else {
		PrintLog(bcncommon.SystemLogError, tag, code, name, msg)
	}

	var yn = false
	if len(code) > 0 {
		yn = true
	}

	return &ErrNCode{yn: yn, code: code, name: name, msg: msg, err: err}
}

package utility

import bcncommon "bcapi/com/bizconst/common"

type HasCode interface {
	Code() string
	Wrap()
	WrapCode()
	NewErrNCode() *ErrNCode
}

// ErrNCode : 에러를 에러 코드와 에러 메시지를 함께 처리하기 위한 구조체
type ErrNCode struct {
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

func (e *ErrNCode) Err() error {
	return e.err
}

func (e *ErrNCode) Wrap(err error) {
	e.err = err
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

func (e *ErrNCode) WrapCode(code string) {
	e.code = code
}

func (e *ErrNCode) NewErrNCode(tag string, code string, name string, msg string, err error) *ErrNCode {
	if len(code) > 0 || len(name) > 0 {
		if err != nil {
			PrintLog(bcncommon.SystemLogError, tag, code, name, msg, err.Error())
		} else {
			PrintLog(bcncommon.SystemLogError, tag, code, name, msg)
		}
	}
	return &ErrNCode{code: code, name: name, msg: msg, err: err}
}

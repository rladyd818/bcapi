package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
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
	yn                                   bool
	err                                  error
	msg, name, code, sessionToken, mmbNo string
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

func (e *ErrNCode) SessionToken() string {
	return e.sessionToken
}

func (e *ErrNCode) MmbNo() string {
	return e.mmbNo
}

func (e *ErrNCode) SetSessionToken(sessionToken string) {
	e.sessionToken = sessionToken
}

func (e *ErrNCode) SetMmbNo(mmbNo string) {
	e.mmbNo = mmbNo
}

func (e *ErrNCode) New() *ErrNCode {
	return &ErrNCode{}
}

func (e *ErrNCode) NewSession(sessionToken, mmbNo string) *ErrNCode {
	return &ErrNCode{sessionToken: sessionToken, mmbNo: mmbNo}
}

func (e *ErrNCode) ErrPrint(tag, code, name, msg string, err error) {
	var errMsg string

	var yn = false
	if len(code) < 1 {
		yn = true
	}

	e.yn = yn
	e.code = code
	e.name = name
	e.msg = msg
	e.err = err

	//pc, fn, line, _ := runtime.Caller(1)

	//Logger.Error().
	//	Str("sessionToken", e.SessionToken()).
	//	Str("mmbNo", e.MmbNo()).
	//	Str("tag", tag).
	//	Str("code", code).
	//	Str("name", name).
	//	//Str("callFunc", getTail(runtime.FuncForPC(pc).Name(), "/")+"()").
	//	//Str("callFile", "'"+getTail(fn, "/")+"'"+" Line : "+strconv.Itoa(line)).
	//	Err(err).
	//	Msg(msg)

	if err != nil {
		errMsg = err.Error()
	}

	PrintLog(bmlmafiamem.MmbInfo{}, bcncommon.SystemLogError, tag, code, name, msg, errMsg)
}

func (e *ErrNCode) NewErrNCode(tag, code, name, msg string, err error) *ErrNCode {
	var errMsg string

	if err != nil {
		errMsg = err.Error()
	}

	PrintLog(bmlmafiamem.MmbInfo{}, bcncommon.SystemLogError, tag, code, name, msg, errMsg)

	var yn = false
	if len(code) < 1 {
		yn = true
	}

	return &ErrNCode{yn: yn, code: code, name: name, msg: msg, err: err}
}

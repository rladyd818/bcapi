package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"fmt"
	"gorm.io/gorm"
)

// example
//enc = utility.NewEnc(bcncommon.SystemLogDebug).
//			PrintLog(pMmbInfo, "PostReg --> Create(&cartPost)", bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
//			SetTxCommitYn(false)
//return reply, false, enc.Code(), enc.Msg()

//enc = utility.NewEnc(bcncommon.SystemLogDebug)
//enc = enc.SetStack("111").SetStack(pMmbInfo)
//enc = enc.
//PrintLog(pMmbInfo, "CartMainUnfySrch --> Scan(&carts)", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg).
//SetTxCommitYn(true)
//
//fmt.Sprint(",,,,,", enc)

type HasCode interface {
	Error() string
	SetTxSucess(s bool)
	TxSucess() bool
	Err() error
	Code() string
	Msg() string
	Name() string
	Info() interface{}
}

// ErrNCode : 에러를 에러 코드와 에러 메시지를 함께 처리하기 위한 구조체
type ErrNCode struct {
	mode                  bcncommon.SystemLogMode
	txSuccess             bool // false 이면 tx.rollback()
	err                   error
	tag, msg, cause, code string
	stack                 []any
	info                  interface{}
}

func NewEnc(info interface{}, mode bcncommon.SystemLogMode) *ErrNCode {
	return &ErrNCode{
		info:  info,
		mode:  mode,
		stack: []any{},
	}
}

func (e *ErrNCode) Error() string {
	if e.err == nil {
		return ""
	}
	return e.err.Error()
}

func (e *ErrNCode) SetTxSucess(s bool) {
	e.txSuccess = s
}

func (e *ErrNCode) TxSucess() bool {
	return e.txSuccess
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
	return e.cause
}

//type IInfo interface {
//	*bmlmafiamem.MmbInfo | *dbmlmafiamem.MmbInfo | *bmlmafiamng.AdmnInfo | *dbmlmafiamngmem.AdmnInfo
//}

func (e *ErrNCode) Info() interface{} {
	return e.info
}

func (e *ErrNCode) InitErr() {
	e.err = nil
}

// SetStack stack 에 쌓아 두었다가 Print()시 tag 앞에 함께 출력
func (e *ErrNCode) SetStack(anything ...any) *ErrNCode {
	if len(e.stack) < 1 {
		e.stack = anything
	} else {
		e.stack = append(anything, e.stack)
	}
	return e
}

// SetTxCommitYn 트랜잭션 성공여부를 강제로 설정하기 위함. NewTxSuccess() 마지막 파라미터인 err 에 값이 있기 때문에 에러로 판단되어 defer에서 롤백을 막기 위해 여기서 true로 설정하는 것이 필요했음.
func (e *ErrNCode) SetTxCommitYn(yn bool) *ErrNCode {
	e.SetTxSucess(yn)
	return e
}

func (e *ErrNCode) SetMode(mode bcncommon.SystemLogMode) *ErrNCode {
	e.mode = mode
	return e
}

func (e *ErrNCode) SetInfo(info interface{}) *ErrNCode {
	e.info = info
	return e
}

func (e *ErrNCode) SetErr(err error) *ErrNCode {
	e.err = err
	return e
}

func (e *ErrNCode) SetTag(tag string) *ErrNCode {
	e.tag = fmt.Sprint(e.stack) + tag
	return e
}

func (e *ErrNCode) SetErrCode(code, cause, msg string) *ErrNCode {
	e.code = code
	e.cause = cause
	e.msg = msg
	return e
}

func (e *ErrNCode) Logs(args ...any) {
	PrintLog(e.info, e.mode, e.tag, e.code, e.cause, e.msg, fmt.Sprint(args))
}

func (e *ErrNCode) Log() *ErrNCode {
	PrintLog(e.info, e.mode, e.tag, e.code, e.cause, e.msg)
	return e
}

func (e *ErrNCode) ErrorLog(err error) *ErrNCode {
	PrintLog(e.info, bcncommon.SystemLogError, e.tag, e.code, e.cause, e.msg, err.Error())
	return e
}

// TxRollback defer 에서 호출되는 함수
func (e *ErrNCode) TxRollback(tx *gorm.DB) {
	PrintLog(e.info, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", e.TxSucess(), e.Name(), e.Error())
	if !e.txSuccess {
		tx.Rollback()
	}
}

// NewTxSuccess : 에러를 출력 후 ErrNCode 를 생성. 에러코드에 따른 트랜잭션 성공여부 결정됨
func (e *ErrNCode) NewTxSuccess(info interface{}, tag, code, cause, msg string, err error) *ErrNCode {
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

	PrintLog(info, errMode, tag, code, cause, msg, errMsg)

	// 에러코드가 없으면 트렌잭션 성공
	if len(code) < 1 {
		txYn = true
	}

	return &ErrNCode{info: info, txSuccess: txYn, code: code, cause: cause, msg: msg, err: err}
}

package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"strings"
)

// example
//encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)
//encNew.SetTag("SscrpBrdReg --> Scan(&cartBaseBrdAuths)").SetErrCode(bcnmafiacommon.E001701004, bcnmafiacommon.E001701004Caus, bcnmafiacommon.E001701004Msg).Logs(cartBaseBrdAuths).ErrorModeLogs(err)
//return reply, false, encNew.Code(), encNew.Msg()

//enc = utility.NewEnc(bcncommon.SystemLogDebug)
//enc = enc.SetStack("111").SetStack(pMmbInfo)
//enc = enc.
//PrintLog(pMmbInfo, "CartMainUnfySrch --> Scan(&carts)", bcnmafiacommon.E001201027, bcnmafiacommon.E001201027Caus, bcnmafiacommon.E001201027Msg).
//SetTxCommitYn(true)
//
//fmt.Sprint(",,,,,", enc)

// ErrNCode : 에러를 에러 코드와 에러 메시지를 함께 처리하기 위한 구조체
type ErrNCode struct {
	mode                  bcncommon.SystemLogMode // enc 전체에 설정되는 로그모드
	loggingMode           bcncommon.SystemLogMode // Logging() 함수에서만 로그모드 적용되어 출력
	txSuccess             bool                    // false 이면 tx.rollback()
	err                   error                   // 에러
	tag, msg, cause, code string                  // code 가 있으면 txSuccess 참이되어 오류롤백처리됨
	stack                 []any                   // 서브 함수가 있는 경우 stack에 쌓아서 출력
	info                  interface{}             // 로깅 주체자 회원 정보
}

func NewEnc(info interface{}, mode bcncommon.SystemLogMode) *ErrNCode {
	return &ErrNCode{
		info:        info,
		mode:        mode,
		loggingMode: bcncommon.SystemLogDebug,
		stack:       []any{},
		txSuccess:   true, // 오류(e.code)가 있을 때, false 로 전환되므로 기본갑은 true
	}
}

// EncConverter : enc -> encNew 로 stack을 유지하고 컨버팅
func EncConverter(enc *ErrNCode, encNew *ErrNCode) {

	if encNew == nil {
		encNew = NewEnc(nil, bcncommon.SystemLogDebug)
	}

	if enc != nil {
		encNew.SetInfo(enc.Info())
		encNew.SetErr(enc.Err())
		encNew.SetMode(enc.mode)
		encNew.txSuccess = enc.TxSucess()
		encNew.SetTag(enc.tag)
		encNew.msg = enc.Msg()
		encNew.cause = enc.cause
	}
}

func (e *ErrNCode) Error() string {
	if e.err == nil {
		return ""
	}
	return e.err.Error()
}

func (e *ErrNCode) TxSucess() bool {
	return e.txSuccess
}

func (e *ErrNCode) Err() error {
	if e.err == nil {
		return nil
	}
	return e.err
}

func (e *ErrNCode) ErrCode() error {
	if len(e.code) < 1 {
		return nil
	}
	return errors.New(e.code)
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
	e.txSuccess = yn
	return e
}

// SetMode enc 로그모드 설정
func (e *ErrNCode) SetMode(mode bcncommon.SystemLogMode) *ErrNCode {
	e.mode = mode
	return e
}

// SetLoggingMode 단발성 로깅시 로그모드를 설정 - enc 설정에 영향 없음
func (e *ErrNCode) SetLoggingMode(loggingMode bcncommon.SystemLogMode) *ErrNCode {
	e.loggingMode = loggingMode
	return e
}

// SetInfo 로깅 주체회원정보 설정
func (e *ErrNCode) SetInfo(info interface{}) *ErrNCode {
	e.info = info
	return e
}

// SetErr 에러 설정
func (e *ErrNCode) SetErr(err error) *ErrNCode {
	e.err = err
	return e
}

func (e *ErrNCode) AddCauseMessages(msg ...string) *ErrNCode {
	e.cause = e.cause + ", " + strings.Join(msg, ", ")
	return e
}

// SetTag 테그 설정
func (e *ErrNCode) SetTag(tag string) *ErrNCode {
	e.tag = fmt.Sprint(e.stack) + tag
	return e
}

// SetErrCode 에러코드를 설정하며, 에러코드가 있는 경우 트랜잭션에 영향이 있음을 설정
func (e *ErrNCode) SetErrCode(code, cause, msg string) *ErrNCode {
	e.code = code
	e.cause = cause
	e.msg = msg
	// 에러코드가 있다는 것은 트랜잭션 실패
	e.txSuccess = false
	return e
}

// Logging enc 설정에 영향을 주지않고 단발성 로깅
func (e *ErrNCode) Logging(tag string, args ...any) {
	if e == nil {
		e = NewEnc(nil, bcncommon.SystemLogDebug)
	}

	PrintLog(e.info, e.loggingMode, tag, args...)

	// 로그 출력 후 디버그 모드로 변경
	e.SetMode(bcncommon.SystemLogDebug)
}

// Loggingf enc 설정에 영향을 주지않고 단발성 로깅
func (e *ErrNCode) Loggingf(tag string, args ...any) {
	if e == nil {
		e = NewEnc(nil, bcncommon.SystemLogDebug)
	}

	PrintLog(e.info, e.loggingMode, tag, printKeyValuePairs(args...))

	// 로그 출력 후 디버그 모드로 변경
	e.SetMode(bcncommon.SystemLogDebug)
}

// Loggingf enc 설정에 영향을 주지않고 단발성 로깅
func (e *ErrNCode) Loggingf(tag string, args ...any) {
	if e == nil {
		e = NewEnc(nil, bcncommon.SystemLogDebug)
	}
	PrintLog(e.info, e.loggingMode, tag, printKeyValuePairs(args...))
}

// Logs 파라미터 들을 로깅
func (e *ErrNCode) Logs(args ...any) *ErrNCode {
	if e.Err() != nil {
		PrintLog(e.info, e.mode, e.tag, e.code, e.cause, e.msg, e.Err().Error(), fmt.Sprint(args...))
	} else {
		PrintLog(e.info, e.mode, e.tag, e.code, e.cause, e.msg, fmt.Sprint(args...))
	}

	// 로그 출력 후 디버그 모드로 변경
	e.SetMode(bcncommon.SystemLogDebug)

	return e
}

func printKeyValuePairs(args ...any) string {
	if len(args)%2 != 0 {
		return "Error: Odd number of arguments"
	}

	result := ""
	for i := 0; i < len(args); i += 2 {
		key := args[i]
		value := args[i+1]

		// 각 쌍을 문자열로 변환하고 결합
		pairString := fmt.Sprintf("%v: %v\n", key, value)
		result += pairString
	}

	return result
}

// Logfs 파라미터 들을 키/값으로 로깅
func (e *ErrNCode) Logfs(args ...any) *ErrNCode {
	if e.Err() != nil {
		PrintLog(e.info, e.mode, e.tag, e.code, e.cause, e.msg, e.Err().Error(), printKeyValuePairs(args...))
	} else {
		PrintLog(e.info, e.mode, e.tag, e.code, e.cause, e.msg, printKeyValuePairs(args...))
	}

	// 로그 출력 후 디버그 모드로 변경
	e.SetMode(bcncommon.SystemLogDebug)

	return e
}

func printKeyValuePairs(args ...any) string {
	if len(args)%2 != 0 {
		return "Error: Odd number of arguments"
	}

	result := ""
	for i := 0; i < len(args); i += 2 {
		key := args[i]
		value := args[i+1]

		// 각 쌍을 문자열로 변환하고 결합
		pairString := fmt.Sprintf("%v: %v\n", key, value)
		result += pairString
	}

	return result
}

// Logfs 파라미터 들을 키/값으로 로깅
func (e *ErrNCode) Logfs(args ...any) *ErrNCode {
	if e.Err() != nil {
		PrintLog(e.info, e.mode, e.tag, e.code, e.cause, e.msg, e.Err().Error(), printKeyValuePairs(args...))
	} else {
		PrintLog(e.info, e.mode, e.tag, e.code, e.cause, e.msg, printKeyValuePairs(args...))
	}
	return e
}

// Log 단순 오류코드만 로깅
func (e *ErrNCode) Log() *ErrNCode {
	if e.Err() != nil {
		PrintLog(e.info, e.mode, e.tag, e.code, e.cause, e.msg, e.Err().Error())
	} else {
		PrintLog(e.info, e.mode, e.tag, e.code, e.cause, e.msg)
	}

	// 로그 출력 후 디버그 모드로 변경
	e.SetMode(bcncommon.SystemLogDebug)

	return e
}

// ErrorModeLogs 단순 에러와 함께 로깅
func (e *ErrNCode) ErrorModeLogs(err error, args ...any) *ErrNCode {
	var errMsg string
	if err != nil {
		e.SetErr(err)
		errMsg = e.Err().Error()
	} else {
		if e.Err() != nil {
			errMsg = e.Err().Error()
		}
	}
	PrintLog(e.info, bcncommon.SystemLogError, e.tag, e.code, e.cause, e.msg, errMsg, fmt.Sprint(args...))

	// 로그 출력 후 디버그 모드로 변경
	e.SetMode(bcncommon.SystemLogDebug)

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

	// 에러코드가 없으면 트렌잭션 성공
	if len(code) < 1 {
		txYn = true
	}

	if e == nil {
		e = NewEnc(info, bcncommon.SystemLogDebug)
	}

	e.SetTag(tag)
	e.SetInfo(info)
	e.txSuccess = txYn
	e.code = code
	e.cause = cause
	e.msg = msg
	e.err = err

	// 로그 모드가 없다면 디버그 모드로
	if len(e.mode) < 1 {
		errMode = bcncommon.SystemLogDebug
	}

	//// 에러가 있으면 에러로그로
	//if err != nil {
	//	errMsg = err.Error()
	//	errMode = bcncommon.SystemLogError
	//}

	PrintLog(info, errMode, e.tag, e.code, e.cause, e.msg, errMsg)

	// 로그 출력 후 디버그 모드로 변경
	e.SetMode(bcncommon.SystemLogDebug)

	return e
}

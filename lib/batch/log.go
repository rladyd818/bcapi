package batch

import (
	bcncommon "bcapi/com/bizconst/common"
	"fmt"
)

type LogFuncType func(mode string, key string, args ...interface{})

var logFunc LogFuncType = defaultLogFunc

func defaultLogFunc(mode string, key string, args ...interface{}) {
	fmt.Println(mode, key, args)
}

var logKey string = "BATCH"

func SetLogFunc(logger LogFuncType) {
	logFunc = logger
}

func SetKeyString(key string) {
	logKey = key
}

func loge(args ...interface{}) {
	logFunc(bcncommon.SystemLogError, logKey, args)
}
func logw(args ...interface{}) {
	logFunc(bcncommon.SystemLogWarn, logKey, args)
}
func logt(args ...interface{}) {
	logFunc(bcncommon.SystemLogTrace, logKey, args)
}
func logd(args ...interface{}) {
	logFunc(bcncommon.SystemLogDebug, logKey, args)
}
func logi(args ...interface{}) {
	logFunc(bcncommon.SystemLogInfo, logKey, args)
}

func logef(form string, args ...interface{}) {
	logFunc(bcncommon.SystemLogError, logKey, fmt.Sprintf(form, args...))
}
func logwf(form string, args ...interface{}) {
	logFunc(bcncommon.SystemLogWarn, logKey, fmt.Sprintf(form, args...))
}
func logtf(form string, args ...interface{}) {
	logFunc(bcncommon.SystemLogTrace, logKey, fmt.Sprintf(form, args...))
}
func logdf(form string, args ...interface{}) {
	logFunc(bcncommon.SystemLogDebug, logKey, fmt.Sprintf(form, args...))
}
func logif(form string, args ...interface{}) {
	logFunc(bcncommon.SystemLogInfo, logKey, fmt.Sprintf(form, args...))
}

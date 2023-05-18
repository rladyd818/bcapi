package batch

import (
	bcncommon "bcapi/com/bizconst/common"
	"fmt"
)

type LogFuncType func(info interface{}, mode bcncommon.SystemLogMode, key string, args ...interface{})

var logFunc LogFuncType = defaultLogFunc

func defaultLogFunc(_ interface{}, mode bcncommon.SystemLogMode, key string, args ...interface{}) {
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
	logFunc(nil, bcncommon.SystemLogError, logKey, args)
}
func logw(args ...interface{}) {
	logFunc(nil, bcncommon.SystemLogWarn, logKey, args)
}
func logt(args ...interface{}) {
	logFunc(nil, bcncommon.SystemLogTrace, logKey, args)
}
func logd(args ...interface{}) {
	logFunc(nil, bcncommon.SystemLogDebug, logKey, args)
}
func logi(args ...interface{}) {
	logFunc(nil, bcncommon.SystemLogInfo, logKey, args)
}

func logef(form string, args ...interface{}) {
	logFunc(nil, bcncommon.SystemLogError, logKey, fmt.Sprintf(form, args...))
}
func logwf(form string, args ...interface{}) {
	logFunc(nil, bcncommon.SystemLogWarn, logKey, fmt.Sprintf(form, args...))
}
func logtf(form string, args ...interface{}) {
	logFunc(nil, bcncommon.SystemLogTrace, logKey, fmt.Sprintf(form, args...))
}
func logdf(form string, args ...interface{}) {
	logFunc(nil, bcncommon.SystemLogDebug, logKey, fmt.Sprintf(form, args...))
}
func logif(form string, args ...interface{}) {
	logFunc(nil, bcncommon.SystemLogInfo, logKey, fmt.Sprintf(form, args...))
}

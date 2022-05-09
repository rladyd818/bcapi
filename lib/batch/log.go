package batch

import (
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
	logFunc("E", logKey, args)
}
func logw(args ...interface{}) {
	logFunc("W", logKey, args)
}
func logt(args ...interface{}) {
	logFunc("T", logKey, args)
}
func logd(args ...interface{}) {
	logFunc("D", logKey, args)
}
func logi(args ...interface{}) {
	logFunc("I", logKey, args)
}

func logef(form string, args ...interface{}) {
	logFunc("E", logKey, fmt.Sprintf(form, args...))
}
func logwf(form string, args ...interface{}) {
	logFunc("W", logKey, fmt.Sprintf(form, args...))
}
func logtf(form string, args ...interface{}) {
	logFunc("T", logKey, fmt.Sprintf(form, args...))
}
func logdf(form string, args ...interface{}) {
	logFunc("D", logKey, fmt.Sprintf(form, args...))
}
func logif(form string, args ...interface{}) {
	logFunc("I", logKey, fmt.Sprintf(form, args...))
}

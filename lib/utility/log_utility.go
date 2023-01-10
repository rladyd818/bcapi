package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"bytes"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"io/ioutil"
	"strings"
)

// gin 응답 본문 로그 객체
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w bodyLogWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

func PrettyString(str string) (string, error) {
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, []byte(str), "", "    "); err != nil {
		return "", err
	}
	return prettyJSON.String(), nil
}

// GinRequestLogMiddleware gin 요청 로깅 미들웨어
func GinRequestLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			byteBody []byte
			reqBody  string
			err      error
		)

		// 디버그 모드일 때만 동작
		if !strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) {
			return
		}

		// 요청 토큰
		PrintLog(bcncommon.SystemLogDebug, "SESSION_TOKEN", c.Request.Header.Get(bcncommon.HeaderA))

		// c.Request.Body 복사
		byteBody, _ = ioutil.ReadAll(c.Request.Body)
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(byteBody))

		if len(byteBody) > 0 {
			reqBody, err = PrettyString(string(byteBody))
			if err != nil {
				PrintLog(bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", string(byteBody))
				PrintLog(bcncommon.SystemLogDebug, "PrettyString err", err.Error())
			}
		}
		PrintLog(bcncommon.SystemLogDebug, "\n:::::::::::::: API Request", "\n", useConfig.AuthConfig.SvcURL+c.FullPath(), "\n", reqBody)
	}
}

// GinResponseBodyLogMiddleware gin 응답 본문 로깅 미들웨어
func GinResponseBodyLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			res string
			blw *bodyLogWriter
			err error
		)

		// 디버그 모드일 때만 동작
		if !strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) {
			return
		}
		blw = &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw
		c.Next()

		if blw.body.Len() > 0 {
			res, err = PrettyString(blw.body.String())
			if err != nil {
				PrintLog(bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", blw.body.String())
				PrintLog(bcncommon.SystemLogDebug, "PrettyString err", err.Error())
			}
		}
		PrintLog(bcncommon.SystemLogDebug, "\nAPI Response ::::::::::::::", "\n", useConfig.AuthConfig.SvcURL+c.FullPath(), "\n", res, "\n")
	}
}

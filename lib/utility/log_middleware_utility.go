package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gin-contrib/requestid"
	"io"
	"net/http"
	"regexp"
	//"github.com/UnnoTed/horizontal"
	"github.com/gin-gonic/gin"
)

// ApiRequestLogBaseLvl API request 로그 기준레벨
var ApiRequestLogBaseLvl bcncommon.SystemLogMode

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

type RequestInfo struct {
	ReqId        string `json:"request_id"`                                          // gin request id
	SessionToken string `json:"session_token"`                                       // session token
	MmbRegId     string `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	MmbNo        string `json:"member_number" gorm:"column:mmb_no"`                  //회원번호
	AdmnRegId    string `json:"admin_reg_id" gorm:"primary_key; column:admn_reg_id"` //관리자등록ID
	AdmnNo       string `json:"admin_number" gorm:"column:admn_no"`                  //관리자번호
}

// GinGetRequestLogMiddleware gin GET 요청 로깅 미들웨어
func (r *RequestInfo) GinGetRequestLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		r.ReqId = requestid.Get(c)
		r.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		// Check if there are multipart files in the request
		if isFileDataByKey(c.Request, "appendix_file_name") {
			// Log other request information excluding the body
			PrintLog(r, ApiRequestLogBaseLvl, ":::::::::::::: API Request (multipart file present)", c.Request.Header.Get(bcncommon.HeaderV), bmlcommon.GetConfig().AuthConfig.SvcURL+c.FullPath(), "Multipart file present: skipping body logging")
			return
		}

		// 요청 토큰
		PrintLog(r, bcncommon.SystemLogDebug, "SESSION_TOKEN", c.Request.Header.Get(bcncommon.HeaderA))

		// 쿼리 파라미터를 키와 값으로 예쁘게 출력
		queryParams := c.Request.URL.Query()
		queryString := ""
		for key, values := range queryParams {
			for _, value := range values {
				queryString += fmt.Sprintf(" %s=%s ", key, value)
			}
		}

		PrintLog(r, ApiRequestLogBaseLvl, ":::::::::::::: API Request (GET)", c.Request.Header.Get(bcncommon.HeaderV), bmlcommon.GetConfig().AuthConfig.SvcURL+c.FullPath(), "Query Parameters:", queryString)
	}
}

// GinPostRequestLogMiddleware gin 요청 로깅 미들웨어
func (r *RequestInfo) GinPostRequestLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			byteBody []byte
			reqBody  string
			err      error
			isFile   bool
		)

		r.ReqId = requestid.Get(c)
		r.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		// 요청 토큰
		PrintLog(r, bcncommon.SystemLogDebug, "SESSION_TOKEN", c.Request.Header.Get(bcncommon.HeaderA))

		// c.Request.Body 복사
		byteBody, _ = io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(byteBody))

		// Check if there are multipart files in the request
		if isFileDataByKey(c.Request, "appendix_file_name") {
			isFile = true
		}

		reqBody = string(byteBody)
		// 특정 로그레벨에서는 개행문자를 제거
		switch bcncommon.SystemLogMode(bmlcommon.GetConfig().SystemLogMode) {
		case bcncommon.SystemLogPanic, bcncommon.SystemLogFatal, bcncommon.SystemLogError, bcncommon.SystemLogWarn:
			reqBody = regexp.MustCompile(`\n`).ReplaceAllString(reqBody, "")
			reqBody = regexp.MustCompile(`\r`).ReplaceAllString(reqBody, "")
			reqBody = regexp.MustCompile(`\"`).ReplaceAllString(reqBody, "'")
			reqBody = regexp.MustCompile(`  `).ReplaceAllString(reqBody, "")
		default:
			if isFile {
				PrintLog(r, ApiRequestLogBaseLvl, ":::::::::::::: API Request", c.Request.Header.Get(bcncommon.HeaderV), bmlcommon.GetConfig().AuthConfig.SvcURL+c.FullPath(), "Multipart Form Data Ignored!")
				return
			}
			if len(byteBody) > 0 {
				reqBody, err = PrettyString(string(byteBody))
				if err != nil {
					PrintLog(r, bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", string(byteBody))
					PrintLog(r, bcncommon.SystemLogDebug, "PrettyString err", err.Error())
				}
			}
		}

		PrintLog(r, ApiRequestLogBaseLvl, ":::::::::::::: API Request", c.Request.Header.Get(bcncommon.HeaderV), bmlcommon.GetConfig().AuthConfig.SvcURL+c.FullPath(), reqBody)
	}
}

// GinPostResponseBodyLogMiddleware gin 응답 본문 로깅 미들웨어
func (r *RequestInfo) GinPostResponseBodyLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			res string
			blw *bodyLogWriter
			err error
		)

		r.ReqId = requestid.Get(c)
		r.SessionToken = c.Request.Header.Get(bcncommon.HeaderA)

		blw = &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw
		c.Next()

		res = blw.body.String()
		// 특정 로그레벨에서는 개행문자를 제거
		switch bcncommon.SystemLogMode(bmlcommon.GetConfig().SystemLogMode) {
		case bcncommon.SystemLogPanic, bcncommon.SystemLogFatal, bcncommon.SystemLogError, bcncommon.SystemLogWarn:
			res = regexp.MustCompile(`\n`).ReplaceAllString(blw.body.String(), "")
			res = regexp.MustCompile(`\r`).ReplaceAllString(blw.body.String(), "")
			res = regexp.MustCompile(`\"`).ReplaceAllString(blw.body.String(), "'")
			res = regexp.MustCompile(`  `).ReplaceAllString(blw.body.String(), "")
		default:
			if blw.body.Len() > 0 {
				res, err = PrettyString(blw.body.String())
				if err != nil {
					PrintLog(r, bcncommon.SystemLogDebug, "PrettyString string(ByteBody)", blw.body.String())
					PrintLog(r, bcncommon.SystemLogDebug, "PrettyString err", err.Error())
				}
			}
		}

		PrintLog(r, bcncommon.SystemLogDebug, "API Response ::::::::::::::", bmlcommon.GetConfig().AuthConfig.SvcURL+c.FullPath(), res)
	}
}

// isFileDataByKey 함수: 주어진 키가 파일 데이터를 가리키는지 확인
func isFileDataByKey(req *http.Request, key string) bool {
	// 멀티파트 폼 데이터 파싱
	err := req.ParseMultipartForm(32 << 20) // 32MB를 넘는 파일 처리 가능
	if err != nil {
		// 에러 처리
		return false
	}

	// 파일 데이터를 나타내는 키에 해당하는 값을 확인
	files := req.MultipartForm.File[key]
	return len(files) > 0 // 파일 데이터가 있는지 여부 반환
}

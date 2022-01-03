package common

type PushTestRequest struct {
	PushID           string `json:"pushid" binding:"required"`
	Title            string `json:"title" binding:"required"`
	BodyMessage      string `json:"body_message" binding:"required"`
	MessageDivCode   string `json:"message_div_code" binding:"required"`
	MessageExecuCode string `json:"message_execu_code" binding:"required"`
	ScreenCode       string `json:"screen_code" binding:"required"`
	MessageParm      string `json:"message_parm" binding:"required"`
}

// JSON alias type
type JSON = map[string]interface{}

// DbTimeTerm : 날짜와 날짜사이 차이 계산
type DbTimeTerm struct {
	TermSecond  int
	TermMinute  int
	TermHour    int
	TermDay     int
	TermWeek    int
	TermMonth   int
	TermQuarter int
	TermYear    int
}

// ComResultInfo : 회신 정보
type ComResultInfo struct {
	ResultDetailInfo ComResultDetailInfo `json:"result_info"`
}

// ComResultDetailInfo : 상세 회신 정보
type ComResultDetailInfo struct {
	ResultDivCD   string `json:"result_div_cd"`
	ResultMessage string `json:"result_msg"`
	ResultCD      string `json:"result_cd"`
}

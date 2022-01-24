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

// ComHlfNdInfo : HLF 노드 정보
type ComHlfNdInfo struct {
	OrgID     string `yaml:"organization_id"`      // 조직id
	OrgUsrID  string `yaml:"organization_user_id"` // 조직사용자id
	GoalNdDmn string `yaml:"goal_node_domain"`     // 목표노드도메인
}

// ComHlfNdLodbalInfo : HLF 노드 로드밸런싱 정보
type ComHlfNdLodbalInfo struct {
	LodbalSeq int `yaml:"loadbalc_seqen"` // 로드밸런싱순서
	CurNo     int `yaml:"current_number"` // 현재번호
}

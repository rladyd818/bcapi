package common

// JSON alias type
type JSON = map[string]interface{}

// WrapRequestD : JsonBind를 위하여 요청의 구조체를 "d"로 랩핑. JsonBind시 binding validation 체크를 위함. map인 경우 체크가 안되기 때문에 구조체로 바인딩해야 함.
type WrapRequestD struct {
	D interface{} `json:"d" binding:"required"`
}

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

// ComResultInfo : 회신 정보정
type ComResultInfo struct {
	ResultDetailInfo ComResultDetailInfo `json:"result_info"`
}

// ComResultDetailInfo : 상세 회신 정보
type ComResultDetailInfo struct {
	ResultDivCD   string `json:"result_div_cd"`
	ResultMessage string `json:"result_msg"`
	ResultCD      string `json:"result_cd"`
}

// PageInfo : 페이징 정보
type PageInfo struct {
	PageInfoDtls PageDtlsInfo `json:"page_info"` //페이지상세정보
}

// PageDtlsInfo : 페이징 상세 정보
type PageDtlsInfo struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

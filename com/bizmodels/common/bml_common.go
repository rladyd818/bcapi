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
	PageInfoDtls PageDtlsInfo `json:"page_info"` // 페이지상세정보
}

// PageInfoReq pagination 관련 요청
type PageInfoReq struct {
	PageNo     int64 `json:"page_number" binding:"required"` // 페이지번호
	Pagerecnum int64 `json:"pagerecnum" binding:"required"`  // 페이지당출력레코드수
}

// PageDtlsInfo : 페이징 상세 정보
type PageDtlsInfo struct {
	TotRecCnt  int64 `json:"tot_record_count"` // 총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   // 총페이지수
	Page       int64 `json:"page"`             // 페이지
	BefPage    int64 `json:"before_page"`      // 전페이지
	NextPage   int64 `json:"next_page"`        // 다음페이지
}

// ComCdInqReq : 공통코드 조회 요청
type ComCdInqReq struct {
	ComCdGrpId string `json:"common_code_group_id" binding:"required"` // 공통코드그룹ID
}

// ComCdInqReply : 공통코드 조회 회신
type ComCdInqReply struct {
	ComCdList []ComCdInfo `json:"common_code_list"` // 공통코드목록
}

// ComCdGrp : 공통코드 그룹 정보
type ComCdGrp struct {
	ComCdGrpCd string `gorm:"column:common_code_group_id"`
	ComCdGrpNm string `gorm:"column:common_code_group_name"`
}

// ComCdInfo : 공통코드 정보
type ComCdInfo struct {
	ComCd   string `json:"common_code" gorm:"column:com_cd"`         // 공통코드
	ComCdNm string `json:"common_code_name" gorm:"column:com_cd_nm"` // 공통코드명
}

// ComCdList : 공통코드 목록
type ComCdList struct {
	ComCdGrpCd string      `json:"com_cd_grp_id"`
	ComCdGrpNm string      `json:"com_cd_grp_nm"`
	ComCdList  []ComCdInfo `json:"com_cd_list"`
}

// ComGrpCdList : 공통코드 그룹별 코드 목록
type ComGrpCdList struct {
	ComCdGrpCd string      `json:"com_cd_grp_id"`
	ComCdGrpNm string      `json:"com_cd_grp_nm"`
	ComCdList  []ComCdInfo `json:"com_cd_list"`
}

// SefCertReqNoIssuReq : 본인인증요청번호 발급 요청
type SefCertReqNoIssuReq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

// SefCertReqNoIssuReply : 본인인증요청번호 발급 회신
type SefCertReqNoIssuReply struct {
	SefCertReqNo string `json:"self_certfc_request_number"` // 본인인증요청번호
	CrypData     string `json:"crypto_data"`                // 암호화데이터
}

// SefCertReqNoIssuInfo : 본인인증요청번호 발급 정보 ----------- #변수명: 마피아 용어사전 기반, #JSON태그: 립페이 측의 json 응답 바인딩용
type SefCertReqNoIssuInfo struct {
	ScssYn       bool   `json:"success" binding:"required"`      // 성공여부
	RspsCd       string `json:"resp_code" binding:"required"`    // 응답코드
	RspsMsg      string `json:"resp_message" binding:"required"` // 응답메시지
	SefCertReqNo string `json:"order_no" binding:"required"`     // 본인인증요청번호
	CrypData     string `json:"enc_data" binding:"required"`     // 암호화데이터
}

// SefCertInfoRegReq : 본인인증 정보등록 요청
type SefCertInfoRegReq struct {
	MmbNo        string `json:"member_number" binding:"required"`              // 회원번호
	SefCertReqNo string `json:"self_certfc_request_number" binding:"required"` // 본인인증요청번호
	SefCertInfo  string `json:"self_certfc_info" binding:"required"`           // 본인인증정보
}

// SefCertInfo : 본인인증 정보
type SefCertInfo struct {
	ScssYn       bool   `json:"success" binding:"required"`       // 성공여부
	RspsNo       string `json:"response_no" binding:"required"`   // 응답번호
	RspsCd       string `json:"resp_code" binding:"required"`     // 응답코드
	RspsMsg      string `json:"resp_message" binding:"required"`  // 응답메시지
	SefCertReqNo string `json:"order_no" binding:"required"`      // 본인인증요청번호
	CertMetdDvCd string `json:"auth_type" binding:"required"`     // 인증수단구분코드
	Nm           string `json:"name" binding:"required"`          // 성명
	CphoneNo     string `json:"mobile_no" binding:"required"`     // 휴대폰번호
	Ci           string `json:"ci" binding:"required"`            // CI
	GndrCd       string `json:"gender" binding:"required"`        // 성별코드
	Birthdt      string `json:"birth_date" binding:"required"`    // 생년월일
	DomfgrDvCd   string `json:"national_info" binding:"required"` // 내외국인구분코드
}

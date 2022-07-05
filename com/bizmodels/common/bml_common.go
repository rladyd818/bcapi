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

// PageInfoReq pagination 관련 요청
type PageInfoReq struct {
	PageNo     int64 `json:"page_number" binding:"required"` //페이지번호
	Pagerecnum int64 `json:"pagerecnum" binding:"required"`  //페이지당출력레코드수
}

// PageDtlsInfo : 페이징 상세 정보
type PageDtlsInfo struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// ComCdInqReq : 공통코드 조회 요청
type ComCdInqReq struct {
	ComCdGrpId string `json:"common_code_group_id" binding:"required"` //공통코드그룹ID
}

// ComCdInqReply : 공통코드 조회 회신
type ComCdInqReply struct {
	ComCdList []ComCdInfo `json:"common_code_list"` //공통코드목록
}

// ComCdGrp : 공통코드 그룹 정보
type ComCdGrp struct {
	ComCdGrpCd string `gorm:"column:common_code_group_id"`
	ComCdGrpNm string `gorm:"column:common_code_group_name"`
}

// ComCdInfo : 공통코드 정보
type ComCdInfo struct {
	ComCd   string `json:"common_code" gorm:"column:com_cd"`         //공통코드
	ComCdNm string `json:"common_code_name" gorm:"column:com_cd_nm"` //공통코드명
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

// 회원정보, 회원가입카르텔 테이블의 회원등급코드
type MmbGrdCd struct {
	MmbGrdCd     string `json:"member_grade_code" gorm:"column:mmb_grd_cd"`            //회원등급코드
	CartMmbGrdCd string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` //카르텔회원등급코드
}

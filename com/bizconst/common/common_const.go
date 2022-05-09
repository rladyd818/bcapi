package common

// 공통
const (
	SystemRunModeWeb        = "WEB"
	SystemRunModeIOTAPI     = "IOTAPI"
	SystemRunModeNFTWebAPI  = "NFTWEBAPI"
	SystemRunModeMafiaBatch = "MAFIABATCH"
	SystemModeReal          = "REL"
	SystemModeDev           = "DEV"
	SystemModeLocal         = "LOC"
	SystemPageLimit         = 10

	CommonResultR       = "r"
	CommonResultD       = "d"
	CommonResultSuccess = "OK"
	CommonResultError   = "ERR"
	CommonResulInfo     = "resultinfo"

	AesKey            = "58319350306934260623980855345172" // 서버용
	AesPmtKey         = "75164813795084524910630855348519" // 서버용 결제
	AesCoopKey        = "78417350306934260623980855345156" // 제휴사용
	AesClientShaerKey = "28564821973954268423982495534578" // 클라이언트 공유용

	SystemLogInfo  = "I"
	SystemLogDebug = "D"
	SystemLogTrace = "T"
	SystemLogWarn  = "W"
	SystemLogError = "E"

	PageLimit = 10

	SystemEthKeyStorePwd = "5uper53cr3t"
)

// 장치 관련 공통 코드
const (
	CnstDvicStCDDV00100001 = "DV00100001"
	CnstDvicStCDDV00100002 = "DV00100002"
)

// API 버전
const (
	V100 = "1.0.0"
	V101 = "1.0.1"
)

// 관리자 API 버전
const (
	MAPIV100 = "1.0.0"
)

// API Header
const (
	HeaderA = "a"
	HeaderV = "v"
	HeaderC = "c"

	CorsHeader       = "Access-Control-Allow-Origin"
	CorsDomain       = "*" //www.bcapi.ly
	CorsMethodHeader = "Access-Control-Allow-Methods"
	CorsMethodSet    = "GET,POST"
)

//  time format
const (
	TimeFormatDay        = "2006-01-02"
	TimeFormatHHMM       = "2006-01-02 15:04"
	TimeFormatHHMMSEC    = "2006-01-02 15:04:05"
	TimeFormatHHMMSECNOH = "20060102150405"
	TimeFormatMili       = "2006-01-02 15:04:05.000000000"
)

//  회원관련
const (
	TokenTypeM = "M"
	TokenTypeG = "G"
)

//  오류코드
const (
	E000100001    = "E000100001"
	E000100001Msg = "시스템 오류"

	E000200001    = "E000200001"
	E000200001Msg = "코인전송 오류"

	E000200002    = "E000200002"
	E000200002Msg = "Keystore 키 복호화 오류"

	E000200003    = "E000200003"
	E000200003Msg = "키 오류"

	E000200004    = "E000200004"
	E000200004Msg = "정보조회 오류"

	E000200005    = "E000200005"
	E000200005Msg = "잔액부족"
)

//  엑셀업로드 관련
const (
	EXCELTABDATA = "EXCEL_TAB_DATA"
)

// 나이스페이 관련
const (
	MID        = "nicepay00m"
	MERCHANKEY = "EYzu8jGGMfqaDEp76gSckuvnaHHu+bC4opsSN6lHv3b2lurNYkVXrZ7Z1AoqQnXI3eLuaUFyoRNC6FkrzVjceg=="
)

// 아임포트 관련
const (
	IMPORT_AFLT_STOR_RCGON_CD = "imp16952560"
	IMPORT_REST_API_URL       = "https://api.iamport.kr"
	IMPORT_REST_API_KEY       = "4863375396257881"
	IMPORT_REST_API_SECRET    = "GCVfMCxfsbDPVd9QPorAfjIsYG2fhEiXhed3QLjjWW8S9iJZGbzWuhosYrIg60enesq5dKpaGx2QQMPw"

	IMPORT_REST_API_GET_INFO_URL  = "https://api.iamport.kr/payments/find/"
	IMPORT_REST_API_GET_TOKEN_URL = "https://api.iamport.kr/users/getToken"
)

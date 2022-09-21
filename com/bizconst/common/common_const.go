package common

// 공통
const (
	SystemRunModeWeb            = "WEB"
	SystemRunModeMafiaWebAPI    = "MAFIAAPPAPI"
	SystemRunModeMafiaMngWebAPI = "MAFIAMNGAPI"
	SystemRunModeMafiaBatch     = "MAFIABATCH"
	SystemModeReal              = "REL"
	SystemModeDev               = "DEV"
	SystemModeLocal             = "LOC"
	SystemPageLimit             = 10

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
	CorsDomain       = "*"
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

//  오류코드
const (
	E000100001    = "E000100001"
	E000100001Msg = "시스템 오류"
	E000100004    = "E000100004"
	E000100004Msg = "정보 조회 중 오류가 발생하였습니다"
	E000100005    = "E000100005"
	E000100005Msg = "정보 저장 중 오류가 발생하였습니다"
	E000100006    = "E000100006"
	E000100006Msg = "정보 삭제 중 오류가 발생하였습니다"
)

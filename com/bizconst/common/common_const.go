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

	SystemLogTrace       SystemLogMode = "T"
	SystemLogDebug       SystemLogMode = "D"
	SystemLogInfo        SystemLogMode = "I"
	SystemLogWarn        SystemLogMode = "W"
	SystemLogError       SystemLogMode = "E"
	SystemLogFatal       SystemLogMode = "F"
	SystemLogPanic       SystemLogMode = "P"
	SystemLogHookMSTeams SystemLogMode = "HMST" // 팀즈 웹후킹용

	PageLimit = 10

	SystemEthKeyStorePwd = "5uper53cr3t"

	SystemUsr = "SYS00000001"
)

type SystemLogMode string

// API 버전
const (
	V100 = "1.0.0"
	V101 = "1.0.1"
	V110 = "1.1.0"
	V120 = "1.2.0"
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

// time format
const (
	TimeFormatDay        = "2006-01-02"
	TimeFormatHHMM       = "2006-01-02 15:04"
	TimeFormatHHMMSEC    = "2006-01-02 15:04:05"
	TimeFormatHHMMSECNOH = "20060102150405"
	TimeFormatMili       = "2006-01-02 15:04:05.000000000"
)

// 오류코드
const (
	E000100001     = "E000100001"
	E000100001Msg  = "시스템 오류"
	E000100002     = "E000100002"
	E000100002Msg  = "토큰 만료"
	E000100004     = "E000100004"
	E000100004Msg  = "정보 조회 중 오류가 발생하였습니다"
	E000100005     = "E000100005"
	E000100005Msg  = "정보 저장 중 오류가 발생하였습니다"
	E000100006     = "E000100006"
	E000100006Msg  = "정보 삭제 중 오류가 발생하였습니다"
	E000100007     = "E000100007"
	E000100007Caus = "S3 환경설정 오류"
	E000100007Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100008     = "E000100008"
	E000100008Caus = "로컬파일 가져오기(os.Open) 오류"
	E000100008Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100009     = "E000100009"
	E000100009Caus = "S3 저장소에 로컬 파일 업로드 오류"
	E000100009Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100010     = "E000100010"
	E000100010Caus = "로컬파일을 버킷에 업로드 오류"
	E000100010Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100011     = "E000100011"
	E000100011Caus = "S3 저장소에 파일 업로드 성공 이후 로컬파일 삭제시 오류"
	E000100011Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
)

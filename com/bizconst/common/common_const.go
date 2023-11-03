package common

// 공통
const (
	SystemRunModeWeb            = "WEB"
	SystemRunModeMafiaWebAPI    = "MAFIAAPPAPI"
	SystemRunModeMafiaMngWebAPI = "MAFIAMNGAPI"
	SystemRunModeMafiaBatch     = "MAFIABATCH"
	SystemModeReal              = "REL"
	SystemModeStage             = "STG"
	SystemModeDev               = "DEV"
	SystemModeLocal             = "LOC"
	SystemPageLimit             = 10

	LogSystemModeReal  LogSystemMode = SystemModeReal
	LogSystemModeStage LogSystemMode = SystemModeStage
	LogSystemModeDev   LogSystemMode = SystemModeDev
	LogSystemModeLocal LogSystemMode = SystemModeLocal

	CommonResultR                                  = "r"
	CommonResultD                                  = "d"
	CommonResultSuccess                            = "OK"
	CommonResultError                              = "ERR"
	CommonResulInfo                                = "resultinfo"
	CommonResultValidationSuccess                  = "OK"
	CommonResultValidationError                    = "VALIDATION ERR"
	CommonResultTypeSuccess       CommonResultType = "OK"
	CommonResultTypeError         CommonResultType = "ERR"

	AesKey            = "58319350306934260623980855345172" // 서버용
	AesPmtKey         = "75164813795084524910630855348519" // 서버용 결제
	AesCoopKey        = "78417350306934260623980855345156" // 제휴사용
	AesClientShaerKey = "28564821973954268423982495534578" // 클라이언트 공유용

	SystemLogTrace SystemLogMode = "T"
	SystemLogDebug SystemLogMode = "D"
	SystemLogInfo  SystemLogMode = "I"
	SystemLogWarn  SystemLogMode = "W"
	SystemLogError SystemLogMode = "E"
	SystemLogFatal SystemLogMode = "F"
	SystemLogPanic SystemLogMode = "P"
	// PrintLog() 에서 동일 파라미터로 사용하려다 보니 복합적으로 쓰임새가 생김
	// 로그 모드 추가 후 config 에 해당 모드의 채널 url 등록시 팀즈 발송됨 - 단, 문자열 수가 1개인 경우 위의 로그모드로 동작하므로 발송오류 발생함에 유의
	SystemLogHookMSTeams SystemLogMode = "TEAMS"
	SystemLogHookTest    SystemLogMode = "test"
	SystemLogHookJoin    SystemLogMode = "join"

	SessionExpireHoursPerDay int64 = 24 // 세션 만료시간
	SessionInfoDvStr               = "||"

	PageLimit = 10

	SystemEthKeyStorePwd = "5uper53cr3t"

	SystemUsr = "SYS00000001"
)

type (
	SystemLogMode    string
	LogSystemMode    string
	CommonResultType string
)

// API 버전
const (
	V100 = "1.0.0"
	V101 = "1.0.1"
	V110 = "1.1.0"
	V120 = "1.2.0"
	V121 = "1.2.1"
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

// 본인 인증
const (
	SmsSefCertRedisKeyPrefix = "SMS"
	GndrCdMale               = "MB00600001" // 남성
	GndrCdFeMale             = "MB00600002" // 여성

	DomfgrDvCdDmst = "MB01000001" // 내국인
	DomfgrDvCdFrnr = "MB01000002" // 외국인
)

// 오류코드
const (
	E000100001     = "E000100001"
	E000100001Msg  = "시스템 오류가 발생하였습니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100002     = "E000100002"
	E000100002Msg  = "토큰 인증이 만료되었습니다. 로그인 후 이용하시기 바랍니다."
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
	E000100012     = "E000100012"
	E000100012Msg  = "" // "보안토큰 정보 없음"
	E000100013     = "E000100013"
	E000100013Msg  = "" // "변조 또는 잘못된 토큰(토큰 복호화 실패)"
	E000100014     = "E000100014"
	E000100014Msg  = "" // "요청헤더의 토큰의 타임스탬프 포맷 오류"
	E000100015     = "E000100015"
	E000100015Msg  = "" // "요청헤더의 토큰 누락"
	E000100016     = "E000100016"
	E000100016Msg  = "" // "보안토큰의 만료시간 없음"
	E000100017     = "E000100017"
	E000100017Msg  = "" // "토큰의 만료시간 연장시 오류"
	E000100018     = "E000100018"
	E000100018Msg  = "" // "b토큰 만료"
	E000100019     = "E000100019"
	E000100019Msg  = "" // "보안토큰의 만료시간 오류"
	E000100020     = "E000100020"
	E000100020Msg  = "본인 인증에 실패했습니다." // "요청정보의 본인인증 번호와 레디스의 본인인증 번호가 불일치"
	E000100021     = "E000100021"
	E000100021Msg  = "본인 인증 요청 번호 발급 실패"
	E000100022     = "E000100022"
	E000100022Msg  = "본인 인증 요청 번호 불일치"
	E000100023     = "E000100023"
	E000100023Msg  = "최초 1회 본인인증이 필요합니다."
	E000100024     = "E000100024"
	E000100024Caus = "회원번호로 회원조회시 오류"
	E000100024Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100025     = "E000100025"
	E000100025Caus = "회원번호로 회원조회 실패. 세션 만료로 안내하였지만, 회원번호가 조회되지 않았음."
	E000100025Msg  = "세션이 만료되었습니다. 소셜 로그인 후 이용하실 수 있습니다."
	E000100026     = "E000100026"
	E000100026Caus = "회원번호, 회원등록아이디 없이 핀토큰 생성 요청된 오류"
	E000100026Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100027     = "E000100027"
	E000100027Msg  = "핀번호 인증 시도의 제한한도를 초과하여 더 이상 계정을 사용할 수 없습니다. 소셜 로그인 인증으로 계정잠금을 해제 후 이용하시기 바랍니다. 만약, 본인이 시도하지 않았고 증상이 반복된다면 고객센터에 문의 바랍니다."
	E000100028     = "E000100028"
	E000100028Caus = "핀토큰 디코딩 오류"
	E000100028Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100029     = "E000100029"
	E000100029Caus = "핀인증세션토큰 디코딩 오류"
	E000100029Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100030     = "E000100030"
	E000100030Caus = "핀토큰 레디스 저장 오류"
	E000100030Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100031     = "E000100031"
	E000100031Caus = "핀인증세션토큰 레디스 저장 오류"
	E000100031Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100032     = "E000100032"
	E000100032Caus = "MEM-05-004 로그인 핀번호 핀토큰 확인 요청 <5회> 핀번호 오류"
	E000100032Msg  = "계정이 잠겨 더 이상 시도할 수 없습니다. 다시 소셜 로그인하시거나, 핀번호 찾기로 핀번호를 재설정하시기 바랍니다."
	E000100033     = "E000100033"
	E000100033Caus = "핀인증세션토큰정보의 핀토큰이 요청정보의 핀토큰과 일치하지 않음"
	E000100033Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100034     = "E000100034"
	E000100034Caus = "MEM-05-004 로그인 핀번호 핀토큰 확인 요청 <5회> 핀번호 오류"
	E000100034Msg  = "일시적인 서버 오류입니다. 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100035     = "E000100035"
	E000100035Caus = "API 버전이 이전버전임. 사용하지 말아야 하는 버전(obsoleted) 이므로 접근 불가함."
	E000100035Msg  = "더 이상 사용하지 않는 기능에 접근하였습니다. 앱을 업데이트 하시거나, 문제가 지속될 경우 고객센터에 문의 바랍니다."
	E000100036     = "E000100036"
	E000100036Caus = "앱 버전 정보가 조회되지 않음"
	E000100036Msg  = "확인되지 않은 앱을 사용중이시입니다. 스토어에서 설치 후 사용해주시기 바라며, 오류가 반복될 경우 고객센터에 문의 바랍니다."
)

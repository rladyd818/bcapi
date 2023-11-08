package mngsys

import (
	"bcapi/lib/utility/page"
)

// AdmnListReq - 관리자목록요청
type AdmnListReq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                // 관리자번호
	AdmnNm          string `json:"admin_name" binding:"omitempty"`                 // 관리자명
	LgnId           string `json:"login_id" binding:"omitempty"`                   // 로그인ID
	AdmnTrmSrchDvCd string `json:"admin_term_search_div_code" binding:"omitempty"` // 관리자기간검색구분코드
	Strdt           string `json:"startdt" binding:"omitempty"`                    // 시작일
	Enddt           string `json:"enddate" binding:"omitempty"`                    // 종료일
	Eml             string `json:"email" binding:"omitempty"`                      // 이메일
	CphoneNo        string `json:"mphone_number" binding:"omitempty"`              // 휴대폰번호
	AdmnStCd        string `json:"admin_state_code" binding:"omitempty"`           // 관리자상태코드
	PageNo          int64  `json:"page_number" binding:"required"`                 // 페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                  // 페이지당출력레코드수
}

// 관리자목록회신 - 관리자목록
type AdmnList struct {
	AdmnNo     string `json:"admin_number"`          // 관리자번호
	AdmnNm     string `json:"admin_name"`            // 관리자성명
	LgnId      string `json:"login_id"`              // 로그인ID
	AdmnStCdNm string `json:"admin_state_code_name"` // 관리자상태코드명
	Eml        string `json:"email"`                 // 이메일
	CphoneNo   string `json:"mphone_number"`         // 휴대폰번호
	NrstCondt  string `json:"nrt_conndate"`          // 최근접속일
}

// AdmnListReply - 관리자목록회신
type AdmnListReply struct {
	AdmnList []AdmnList           `json:"admin_list"` // 관리자목록
	PageInfo *page.SimplyPageInfo `json:"page_info"`  // 페이지정보
}

// AdmnDtlsInfoReq - 관리자상세정보요청
type AdmnDtlsInfoReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`         // 관리자번호
	InqAdmnNo string `json:"inquiry_admin_number" binding:"required"` // 조회관리자번호
}

// AdmnDtlsInfoReply - 관리자상세정보회신
type AdmnDtlsInfoReply struct {
	AdmnNo     string `json:"admin_number"`          // 관리자번호
	AdmnNm     string `json:"admin_name"`            // 관리자명
	LgnId      string `json:"login_id"`              // 로그인ID
	AdmnStCdNm string `json:"admin_state_code_name"` // 관리자상태코드명
	Eml        string `json:"email"`                 // 이메일
	CphoneNo   string `json:"mphone_number"`         // 휴대폰번호
	NrstCondt  string `json:"nrt_conndate"`          // 최근접속일
}

// AdmnPwdInitReq - 관리자비밀번호초기화요청
type AdmnPwdInitReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`        // 관리자번호
	TgtAdmnNo string `json:"target_admin_number" binding:"required"` // 대상관리자번호
	CphoneNo  string `json:"mphone_number" binding:"required"`       // 휴대폰번호
}

// AdmnPwdInitReply - 관리자비밀번호초기화회신
type AdmnPwdInitReply struct {
	NewPwd string `json:"new_paswd"` // 신규비밀번호
}

// SmsReq sms api - request form
type SmsReq struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Message string `json:"message"`
}

// SmsRes sms api - response
type SmsRes struct {
	Success bool   `json:"success"`
	Code    string `json:"code"`
}
type SmsErrMsgs struct {
	Messages []string `json:"messages"`
}

// AdmnNewRegReq - 관리자신규등록요청
type AdmnNewRegReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`       // 관리자번호
	NewAdmnNm    string `json:"new_admin_name" binding:"required"`     // 신규관리자명
	NewAdmnLgnId string `json:"new_admin_login_id" binding:"required"` // 신규관리자로그인ID
	AdmnStCd     string `json:"admin_state_code" binding:"required"`   // 관리자상태코드
	Eml          string `json:"email" binding:"required"`              // 이메일
	CphoneNo     string `json:"mphone_number" binding:"required"`      // 휴대폰번호
}

// AdmnSaveReqInfo - 관리자저장요청정보
type AdmnSaveReqInfo struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        // 관리자번호
	SaveAdmnNo    string `json:"save_admin_number" binding:"required"`   // 저장관리자번호
	SaveAdmnNm    string `json:"save_admin_name" binding:"required"`     // 저장관리자명
	SaveAdmnLgnId string `json:"save_admin_login_id" binding:"required"` // 저장관리자로그인ID
	AdmnStCd      string `json:"admin_state_code" binding:"required"`    // 관리자상태코드
	Eml           string `json:"email" binding:"required"`               // 이메일
	CphoneNo      string `json:"mphone_number" binding:"required"`       // 휴대폰번호
}

// AdmnDelReqInfo - 관리자삭제요청정보
type AdmnDelReqInfo struct {
	AdmnNo    string `json:"admin_number" binding:"required"`        // 관리자번호
	DelAdmnNo string `json:"delete_admin_number" binding:"required"` // 삭제관리자번호
}

// LgnPtclListReq - 로그인내역목록요청
type LgnPtclListReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        // 관리자번호
	TgtAdmnNo  string `json:"target_admin_number" binding:"required"` // 대상관리자번호
	AdmnLogCd  string `json:"admin_log_code" binding:"omitempty"`     // 관리자로그코드
	PageNo     int64  `json:"page_number" binding:"required"`         // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`          // 페이지당출력레코드수
}

// 로그인내역목록회신 - 로그인내역목록
type LgnPtclList struct {
	Condt       string `json:"conndate"`            // 접속일
	AdmnLogCdNm string `json:"admin_log_code_name"` // 관리자로그코드명
	CntnScrnNm  string `json:"conn_screen_name"`    // 접속화면명
}

// LgnPtclListReply - 로그인내역목록회신
type LgnPtclListReply struct {
	LgnPtclList []LgnPtclList        `json:"login_particulars_list"` // 로그인내역목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`              // 페이지정보
}

// AdmnAuthGrpListReq - 관리자권한그룹목록요청
type AdmnAuthGrpListReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`          // 관리자번호
	TgtAdmnNo string `json:"target_admin_number" binding:"required"`   // 대상관리자번호
	AuthGrpCd string `json:"authority_group_code" binding:"omitempty"` // 권한그룹코드
}

// 관리자권한그룹목록회신 - 권한그룹목록
type AuthGrpList struct {
	AuthGrpNm string `json:"authority_group_name"` // 권한그룹명
}

// AdmnAuthGrpListReply - 관리자권한그룹목록회신
type AdmnAuthGrpListReply struct {
	AuthGrpList []AuthGrpList `json:"authority_group_list"` // 권한그룹목록
}

// AdmnApclAuthListReq - 관리자적용권한목록요청
type AdmnApclAuthListReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`          // 관리자번호
	TgtAdmnNo string `json:"target_admin_number" binding:"required"`   // 대상관리자번호
	AuthGrpNm string `json:"authority_group_name" binding:"omitempty"` // 권한그룹명
}

// 관리자적용권한목록회신 - 관리자적용권한목록
type AdmnApclAuthList struct {
	AuthGrpNm string `json:"authority_group_name"` // 권한그룹명
}

// AdmnApclAuthListReply - 관리자적용권한목록회신
type AdmnApclAuthListReply struct {
	AdmnApclAuthList []AdmnApclAuthList `json:"admin_apply_authority_list"` // 관리자적용권한목록
}

// 관리자적용권한목록요청정보 - 관리자번호정보
type AdmnNoInfo struct {
	AdmnNo    string `json:"admin_number" binding:"required"`        // 관리자번호
	TgtAdmnNo string `json:"target_admin_number" binding:"required"` // 대상관리자번호
}

// 등록권한목록 - 권한그룹코드
type RegAuthList struct {
	AuthGrpCd string `json:"authority_group_code" binding:"required"` // 권한그룹코드
}

// AdmnAuthRegReqInfo - 관리자권한등록요청정보
type AdmnAuthRegReqInfo struct {
	AdmnNoInfo                // 관리자 번호
	RegAuthList []RegAuthList `json:"reg_authority_list" binding:"required"` // 등록권한목록
}

// 삭제권한목록 - 권한그룹코드
type DelAuthList struct {
	AuthGrpCd string `json:"authority_group_code" binding:"required"` // 권한그룹코드
}

// AdmnAuthDelReqInfo - 관리자권한삭제요청정보
type AdmnAuthDelReqInfo struct {
	AdmnNoInfo                // 관리자 번호
	DelAuthList []DelAuthList `json:"delete_authority_list" binding:"omitempty"` // 삭제권한목록
}

// ExtnWdrwPlcyListReq - 외부출금정책목록요청
type ExtnWdrwPlcyListReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"` // 관리자번호
	PageNo     int64  `json:"page_number" binding:"required"`  // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`   // 페이지당출력레코드수
}

// 외부출금정책목록회신 - 외부출금정책목록
type ExtnWdrwPlcyList struct {
	ExtnWdrwPlcyNo     string `json:"external_withdrawal_policy_number"`           // 외부출금정책번호
	BlkchnDvCd         string `json:"blockchain_div_code"`                         // 블록체인구분코드
	BlkchnNm           string `json:"blockchain_name"`                             // 블록체인명
	CoinTknCd          string `json:"coin_token_code"`                             // 코인토큰코드
	CoinTknNm          string `json:"coin_token_name"`                             // 코인토큰명
	ExtnWdrwTcnt       string `json:"external_withdrawal_times_count"`             // 외부출금횟수
	MaxWdrwPosbQnt     string `json:"maximum_withdrawal_possible_quantity"`        // 최대출금가능수량
	ExtnWdrwProcStCd   string `json:"external_withdrawal_process_state_code"`      // 외부출금처리상태코드
	ExtnWdrwProcStCdNm string `json:"external_withdrawal_process_state_code_name"` // 외부출금처리상태코드명
}

// ExtnWdrwPlcyListReply - 외부출금정책목록회신
type ExtnWdrwPlcyListReply struct {
	ExtnWdrwPlcyList []ExtnWdrwPlcyList   `json:"external_withdrawal_policy_list"` // 외부출금정책목록
	PageInfo         *page.SimplyPageInfo `json:"page_info"`                       // 페이지정보
}

// ExtnWdrwPlcyDtlsReq - 외부출금정책상세요청
type ExtnWdrwPlcyDtlsReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                      // 관리자번호
	ExtnWdrwPlcyNo string `json:"external_withdrawal_policy_number" binding:"required"` // 외부출금정책번호
}

// ExtnWdrwPlcyDtlsReply - 외부출금정책상세회신
type ExtnWdrwPlcyDtlsReply struct {
	ExtnWdrwPlcyNo   string `json:"external_withdrawal_policy_number"`      // 외부출금정책번호
	BlkchnDvCd       string `json:"blockchain_div_code"`                    // 블록체인구분코드
	CoinTknCd        string `json:"coin_token_code"`                        // 코인토큰코드
	ExtnWdrwStrTcnt  int64  `json:"external_withdrawal_start_times_count"`  // 외부출금시작횟수
	ExtnWdrwEndTcnt  int64  `json:"external_withdrawal_end_times_count"`    // 외부출금종료횟수
	MaxWdrwPosbQnt   string `json:"maximum_withdrawal_possible_quantity"`   // 최대출금가능수량
	ExtnWdrwProcStCd string `json:"external_withdrawal_process_state_code"` // 외부출금처리상태코드
}

// ExtnWdrwPlcyRegReqInfo - 외부출금정책등록요청정보
type ExtnWdrwPlcyRegReqInfo struct {
	AdmnNo           string `json:"admin_number" binding:"required"`                           // 관리자번호
	BlkchnDvCd       string `json:"blockchain_div_code" binding:"required"`                    // 블록체인구분코드
	CoinTknCd        string `json:"coin_token_code" binding:"required"`                        // 코인토큰코드
	ExtnWdrwStrTcnt  int64  `json:"external_withdrawal_start_times_count" binding:"required"`  // 외부출금시작횟수
	ExtnWdrwEndTcnt  int64  `json:"external_withdrawal_end_times_count" binding:"required"`    // 외부출금종료횟수
	MaxWdrwPosbQnt   string `json:"maximum_withdrawal_possible_quantity" binding:"required"`   // 최대출금가능수량
	ExtnWdrwProcStCd string `json:"external_withdrawal_process_state_code" binding:"required"` // 외부출금처리상태코드
}

// ExtnWdrwPlcySaveReqInfo - 외부출금정책저장요청정보
type ExtnWdrwPlcySaveReqInfo struct {
	AdmnNo           string `json:"admin_number" binding:"required"`                           // 관리자번호
	ExtnWdrwPlcyNo   string `json:"external_withdrawal_policy_number" binding:"required"`      // 외부출금정책번호
	BlkchnDvCd       string `json:"blockchain_div_code" binding:"required"`                    // 블록체인구분코드
	CoinTknCd        string `json:"coin_token_code" binding:"required"`                        // 코인토큰코드
	ExtnWdrwStrTcnt  int64  `json:"external_withdrawal_start_times_count" binding:"required"`  // 외부출금시작횟수
	ExtnWdrwEndTcnt  int64  `json:"external_withdrawal_end_times_count" binding:"required"`    // 외부출금종료횟수
	MaxWdrwPosbQnt   string `json:"maximum_withdrawal_possible_quantity" binding:"required"`   // 최대출금가능수량
	ExtnWdrwProcStCd string `json:"external_withdrawal_process_state_code" binding:"required"` // 외부출금처리상태코드
}

// ExtnWdrwPlcyDelReqInfo - 외부출금정책삭제요청정보
type ExtnWdrwPlcyDelReqInfo struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                      // 관리자번호
	ExtnWdrwPlcyNo string `json:"external_withdrawal_policy_number" binding:"required"` // 외부출금정책번호
}

// CoinMrkpListReqInfo - 코인시세목록요청정보
type CoinMrkpListReqInfo struct {
	AdmnNo     string `json:"admin_number" binding:"required"` // 관리자번호
	PageNo     int64  `json:"page_number" binding:"required"`  // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`   // 페이지당출력레코드수
}

// 코인시세목록회신 - 코인시세목록정보
type CoinMrkpInfoList struct {
	BlkchnNm   string `json:"blockchain_name"`     // 블록체인명
	CoinTknNm  string `json:"coin_token_name"`     // 코인토큰명
	LegtNm     string `json:"leglter_name"`        // 법정화폐명
	CoinTknQnt string `json:"coin_token_quantity"` // 코인토큰수량
	LegtPrice  string `json:"leglter_price"`       // 법정화폐가격
	Moddt      string `json:"moddate"`             // 수정일
}

// CoinMrkpListReply - 코인시세목록회신
type CoinMrkpListReply struct {
	CoinMrkpInfoList []CoinMrkpInfoList   `json:"coin_markp_info_list"` // 코인시세정보목록
	PageInfo         *page.SimplyPageInfo `json:"page_info"`            // 페이지정보
}

// AppVerListInqReq - 앱버전목록조회 요청
type AppVerListInqReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`                                    // 관리자번호
	MbleOsCd    string `json:"mobile_opsys_code" binding:"omitempty,startswith=AP001,len=10"`      // 모바일OS코드
	AppVerSrchw string `json:"app_version_srchtext" binding:"omitempty"`                           // 앱버전검색어
	AppVerStCd  string `json:"app_version_state_code" binding:"omitempty,startswith=AP002,len=10"` // 앱버전상태코드
	PageNo      int64  `json:"page_number" binding:"required"`                                     // 페이지번호
	Pagerecnum  int64  `json:"pagerecnum" binding:"required"`                                      // 페이지당출력레코드수
}

// AppVerListInqReply - 앱버전목록조회 응답
type AppVerListInqReply struct {
	AppVerList []AppVerInfo         `json:"app_version_list"` // 앱버전목록
	PageInfo   *page.SimplyPageInfo `json:"page_info"`        // 페이지정보
}

type AppVerInfo struct {
	MbleOsCd   string `json:"mobile_opsys_code"`      // 모바일OS코드
	MbleOsNm   string `json:"mobile_opsys_name"`      // 모바일OS명
	AppVer     string `json:"app_version"`            // 앱버전
	AppVerStCd string `json:"app_version_state_code"` // 앱버전상태코드
	AppVerStNm string `json:"app_version_state_name"` // 앱버전상태명
	AppExecCd  string `json:"app_execu_code"`         // 앱실행코드
	AppExecNm  string `json:"app_execu_name"`         // 앱실행명
	UpdateCd   string `json:"update_code"`            // 업데이트코드
	UpdateNm   string `json:"update_name"`            // 업데이트명
	LnkCd      string `json:"lnk_code"`               // 링크코드
	LnkNm      string `json:"lnk_name"`               // 링크명
	LnkScrnCd  string `json:"lnk_screen_code"`        // 링크화면코드
	LnkScrnNm  string `json:"lnk_screen_name"`        // 링크화면명
	LnkUrl     string `json:"lnk_url"`                // 링크URL
	Regdt      string `json:"registdate"`             // 등록일
	Moddt      string `json:"moddate"`                // 수정일
}

// AppVerDtlsInfoInqReq - 앱버전상세정보조회 요청
type AppVerDtlsInfoInqReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`                              // 관리자번호
	MbleOsCd string `json:"mobile_opsys_code" binding:"required,startswith=AP001,len=10"` // 모바일OS코드
	AppVer   string `json:"app_version" binding:"required"`                               // 앱버전
}

// AppVerDtlsInfoInqReply - 앱버전상세정보조회 응답
type AppVerDtlsInfoInqReply struct {
	MbleOsCd         string `json:"mobile_opsys_code" `      // 모바일OS코드
	MbleOsNm         string `json:"mobile_opsys_name"`       // 모바일OS명
	AppVer           string `json:"app_version" `            // 앱버전
	AppVerStCd       string `json:"app_version_state_code" ` // 앱버전상태코드
	AppExecCd        string `json:"app_execu_code" `         // 앱실행코드
	UpdateCd         string `json:"update_code" `            // 업데이트코드
	LnkCd            string `json:"lnk_code" `               // 링크코드
	LnkNo            string `json:"lnk_screen_code" `        // 링크화면코드
	LnkScrnRelayInfo string `json:"lnk_screen_relay_info"`   // 링크화면전달정보
	LnkUrl           string `json:"lnk_url" `                // 링크URL
	NotcCtt          string `json:"note_contents" `          // 알림내용
}

// AppVerCreReq - 앱버전생성 요청
type AppVerCreReq struct {
	AdmnNo           string `json:"admin_number" binding:"required"`                                                                                                      // 관리자번호
	MbleOsCd         string `json:"mobile_opsys_code" binding:"required,startswith=AP001,len=10"`                                                                         // 모바일OS코드
	AppVer           string `json:"app_version" binding:"required"`                                                                                                       // 앱버전
	AppVerStCd       string `json:"app_version_state_code" binding:"required,startswith=AP002,len=10"`                                                                    // 앱버전상태코드
	AppExecCd        string `json:"app_execu_code" binding:"required,startswith=AP005,len=10"`                                                                            // 앱실행코드
	UpdateCd         string `json:"update_code" binding:"required,startswith=AP003,len=10"`                                                                               // 업데이트코드
	LnkCd            string `json:"lnk_code" binding:"required,startswith=CM001,len=10"`                                                                                  // 링크코드
	LnkScrnCd        string `json:"lnk_screen_code" inding:"omitempty,startswith=CM002,len=10,required_if=lnk_code CM00100002"`                                           // 링크화면코드
	LnkScrnRelayInfo string `json:"lnk_screen_relay_info" binding:"omitempty,required_if=lnk_code CM00100002"`                                                            // 링크화면전달정보
	LnkUrl           string `json:"lnk_url" binding:"omitempty,required_if=lnk_code CM00100003"`                                                                          // 링크URL
	NotcCtt          string `json:"note_contents" binding:"omitempty,max=1000,required_if=app_execu_code AP00500002 app_execu_code AP00500003 app_execu_code AP00500004"` // 알림내용
}

// AppVerChgReq - 앱버전수정 요청
type AppVerChgReq struct {
	AdmnNo           string `json:"admin_number" binding:"required"`                                   // 관리자번호
	MbleOsCd         string `json:"mobile_opsys_code" binding:"required,startswith=AP001,len=10"`      // 모바일OS코드
	AppVer           string `json:"app_version" binding:"required"`                                    // 앱버전
	AppVerStCd       string `json:"app_version_state_code" binding:"required,startswith=AP002,len=10"` // 앱버전상태코드
	AppExecCd        string `json:"app_execu_code" binding:"required,startswith=AP005,len=10"`         // 앱실행코드
	UpdateCd         string `json:"update_code" binding:"required,startswith=AP003,len=10"`            // 업데이트코드
	LnkCd            string `json:"lnk_code" binding:"required,startswith=CM001,len=10"`               // 링크코드
	LnkScrnCd        string `json:"lnk_screen_code" inding:"required,startswith=CM002,len=10"`         // 링크화면코드
	LnkScrnRelayInfo string `json:"lnk_screen_relay_info" binding:"omitempty"`                         // 링크화면전달정보
	LnkUrl           string `json:"lnk_url" binding:"omitempty"`                                       // 링크URL
	NotcCtt          string `json:"note_contents" binding:"omitempty,max=1000"`                        // 알림내용
}

// AppVerDelReq - 앱버전삭제 요청
type AppVerDelReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`                              // 관리자번호
	MbleOsCd string `json:"mobile_opsys_code" binding:"required,startswith=AP001,len=10"` // 모바일OS코드
	AppVer   string `json:"app_version" binding:"required"`                               // 앱버전
}

// PgmListInqReq - 프로그램목록조회 요청
type PgmListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`                              // 관리자번호
	PgmDvCd    string `json:"program_div_code" binding:"omitempty,startswith=CM014,len=10"` // 프로그램구분코드
	PgmNm      string `json:"program_name" binding:"omitempty"`                             // 프로그램명
	PgmCallUrl string `json:"program_call_url" binding:"omitempty,uri"`                     // 프로그램호출URL
	PageNo     int64  `json:"page_number" binding:"required"`                               // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`                                // 페이지당출력레코드수
}

// PgmListInqReply - 프로그램목록조회 응답
type PgmListInqReply struct {
	PgmList  []PgmInfo            `json:"program_list"` // 프로그램목록
	PageInfo *page.SimplyPageInfo `json:"page_info"`    // 페이지정보
}

type PgmInfo struct {
	PgmDvCd    string `json:"program_div_code"` // 프로그램구분코드
	PgmDvNm    string `json:"program_div_name"` // 프로그램구분명
	PgmId      string `json:"program_id"`       // 프로그램ID
	PgmNm      string `json:"program_name"`     // 프로그램명
	PgmCallUrl string `json:"program_call_url"` // 프로그램호출URL
	Regdt      string `json:"registdate"`       // 등록일
	Moddt      string `json:"moddate"`          // 수정일
}

// PgmDtlsInfoInqReq - 프로그램상세정보조회 요청
type PgmDtlsInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` // 관리자번호
	PgmId  string `json:"program_id" binding:"required"`   // 프로그램ID
}

// PgmDtlsInfoInqReply - 프로그램상세정보조회 응답
type PgmDtlsInfoInqReply struct {
	PgmDvCd    string `json:"program_div_code"` // 프로그램구분코드
	PgmDvNm    string `json:"program_div_name"` // 프로그램구분명
	PgmId      string `json:"program_id"`       // 프로그램ID
	PgmNm      string `json:"program_name"`     // 프로그램명
	PgmCallUrl string `json:"program_call_url"` // 프로그램호출URL
	Regdt      string `json:"registdate"`       // 등록일
	Moddt      string `json:"moddate"`          // 수정일
}

// PgmCreReq - 프로그램생성 요청
type PgmCreReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`                             // 관리자번호
	PgmDvCd    string `json:"program_div_code" binding:"required,startswith=CM014,len=10"` // 프로그램구분코드
	PgmId      string `json:"program_id" binding:"required"`                               // 프로그램ID
	PgmNm      string `json:"program_name" binding:"required"`                             // 프로그램명
	PgmCallUrl string `json:"program_call_url" binding:"required,uri"`                     // 프로그램호출URL
}

// PgmChgReq - 프로그램수정 요청
type PgmChgReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`                             // 관리자번호
	PgmDvCd    string `json:"program_div_code" binding:"required,startswith=CM014,len=10"` // 프로그램구분코드
	PgmId      string `json:"program_id" binding:"required"`                               // 프로그램ID
	PgmNm      string `json:"program_name" binding:"required"`                             // 프로그램명
	PgmCallUrl string `json:"program_call_url" binding:"required,uri"`                     // 프로그램호출URL
}

// PgmDelReq - 프로그램삭제 요청
type PgmDelReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`     // 관리자번호
	PgmId      string `json:"program_id" binding:"required"`       // 프로그램ID
	PgmCallUrl string `json:"program_call_url" binding:"required"` // 프로그램호출URL
}

// MenuListInqReq - 메뉴목록조회 요청
type MenuListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`      // 관리자번호
	SrchMenuNm string `json:"search_menu_name" binding:"omitempty"` // 검색메뉴명
}

// MenuListInqReply - 메뉴목록조회 응답
type MenuListInqReply struct {
	MenuList []MenuInfo `json:"menu_list"` // 메뉴목록
}

type MenuInfo struct {
	MenuNo     string `json:"menu_number"`         // 메뉴번호
	PrtsMenuYn string `json:"parents_menu_fg"`     // 부모메뉴여부
	PrtsMenuNo string `json:"parents_menu_number"` // 부모메뉴번호
	MenuNm     string `json:"menu_name"`           // 메뉴명
	MenuLvl    int64  `json:"menu_level"`          // 메뉴레벨
	UseYn      string `json:"use_fg"`              // 사용여부
	LnkYn      string `json:"lnk_fg"`              // 링크여부
	MenuUrl    string `json:"menu_url"`            // 메뉴URL
	SrtSeq     int64  `json:"sort_seqen"`          // 정렬순서
}

// MenuDtlsInfoInqReq - 메뉴상세정보조회 요청
type MenuDtlsInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` // 관리자번호
	MenuNo string `json:"menu_number" binding:"required"`  // 메뉴번호
}

// MenuDtlsInfoInqReply - 메뉴상세정보조회 응답
type MenuDtlsInfoInqReply struct {
	MenuNo     string `json:"menu_number"`         // 메뉴번호
	MenuCd     string `json:"menu_code"`           // 메뉴코드
	MenuNm     string `json:"menu_name"`           // 메뉴명
	PrtsMenuNo string `json:"parents_menu_number"` // 부모메뉴번호
	PrtsMenuCd string `json:"parents_menu_code"`   // 부모메뉴코드
	PrtsMenuNm string `json:"parents_menu_name"`   // 부모메뉴명
	MenuLvl    int64  `json:"menu_level"`          // 메뉴레벨
	UseYn      string `json:"use_fg"`              // 사용여부
	LnkYn      string `json:"lnk_fg"`              // 링크여부
	MenuUrl    string `json:"menu_url"`            // 메뉴URL
	Regdt      string `json:"registdate"`          // 등록일
	ModdtNo    string `json:"moddate"`             // 수정일
}

// MenuSrtSeqChgReq - 메뉴정렬순서변경 요청
type MenuSrtSeqChgReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`   // 관리자번호
	MenuNo    string `json:"menu_number" binding:"required"`    // 메뉴번호
	TopChgYn  string `json:"top_chg_fg" binding:"omitempty"`    // 상단변경여부
	BottChgYn string `json:"bottom_chg_fg" binding:"omitempty"` // 하단변경여부
}

// PrtsMenuListInqReq - 부모메뉴목록조회 요청
type PrtsMenuListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`      // 관리자번호
	SrchMenuNm string `json:"search_menu_name" binding:"omitempty"` // 검색메뉴명
	PageNo     int64  `json:"page_number" binding:"required"`       // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`        // 페이지당출력레코드수
}

// PrtsMenuListInqReply - 부모메뉴목록조회 응답
type PrtsMenuListInqReply struct {
	PrtsMenuList []PrtsMenuInfo       `json:"parents_menu_list"` // 부모메뉴목록
	PageInfo     *page.SimplyPageInfo `json:"page_info"`         // 페이지정보
}

type PrtsMenuInfo struct {
	MenuNo  string `json:"menu_number"` // 메뉴번호
	MenuNm  string `json:"menu_name"`   // 메뉴명
	MenuLvl int64  `json:"menu_level"`  // 메뉴레벨
	UseYn   string `json:"use_fg"`      // 사용여부
	LnkYn   string `json:"lnk_fg"`      // 링크여부
}

// MenuCreReq - 메뉴생성 요청
type MenuCreReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`         // 관리자번호
	MenuCd     string `json:"menu_code" binding:"required"`            // 메뉴코드
	MenuNm     string `json:"menu_name" binding:"required"`            // 메뉴명
	PrtsMenuNo string `json:"parents_menu_number" binding:"omitempty"` // 부모메뉴번호
	MenuLvl    int64  `json:"menu_level" binding:"required"`           // 메뉴레벨
	UseYn      string `json:"use_fg" binding:"required"`               // 사용여부
	LnkYn      string `json:"lnk_fg" binding:"required"`               // 링크여부
	MenuUrl    string `json:"menu_url" binding:"omitempty"`            // 메뉴URL
}

// MenuChgReq - 메뉴수정 요청
type MenuChgReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`         // 관리자번호
	MenuNo     string `json:"menu_number" binding:"required"`          // 메뉴번호
	PrtsMenuNo string `json:"parents_menu_number" binding:"omitempty"` // 부모메뉴번호
	MenuLvl    int64  `json:"menu_level" binding:"required"`           // 메뉴레벨
	UseYn      string `json:"use_fg" binding:"required"`               // 사용여부
	LnkYn      string `json:"lnk_fg" binding:"required"`               // 링크여부
	MenuUrl    string `json:"menu_url" binding:"required"`             // 메뉴URL
}

// MenuDelReq - 메뉴삭제 요청
type MenuDelReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` // 관리자번호
	MenuNo string `json:"menu_number" binding:"required"`  // 메뉴번호
}

// MenuPgmListInqReq - 메뉴프로그램목록조회 요청
type MenuPgmListInqReq struct {
	AdmnNo  string `json:"admin_number" binding:"required"`      // 관리자번호
	PgmDvCd string `json:"program_div_code" binding:"omitempty"` // 프로그램구분코드
	PgmNm   string `json:"program_name" binding:"omitempty"`     // 프로그램명
}

// MenuPgmListInqReply - 메뉴프로그램목록조회 응답
type MenuPgmListInqReply struct {
	PgmList []PgmInfo `json:"program_list"` // 프로그램목록
}

// MenuPgmAddReq - 메뉴프로그램추가 요청
type MenuPgmAddReq struct {
	AdmnNo       string   `json:"admin_number" binding:"required"`        // 관리자번호
	MenuNo       string   `json:"menu_number" binding:"required"`         // 메뉴번호
	AddPgmIdList []string `json:"add_program_id_list" binding:"required"` // 추가프로그램ID목록
}

// MenuRelnPgmListInqReq - 메뉴관련프로그램목록조회 요청
type MenuRelnPgmListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` // 관리자번호
	MenuNo string `json:"menu_number" binding:"required"`  // 메뉴번호
}

// MenuRelnPgmListInqReply - 메뉴관련프로그램목록조회 응답
type MenuRelnPgmListInqReply struct {
	MenuRelnPgmList []MenuRelnPgmInfo `json:"menu_relation_program_list"` // 메뉴관련프로그램목록
}

type MenuRelnPgmInfo struct {
	PgmDvCd string `json:"program_div_code"` // 프로그램구분코드
	PgmDvNm string `json:"program_div_name"` // 프로그램구분명
	PgmId   string `json:"program_id"`       // 프로그램ID
	PgmNm   string `json:"program_name"`     // 프로그램명
}

// MenuPgmDelReq - 메뉴프로그램삭제 요청
type MenuPgmDelReq struct {
	AdmnNo       string   `json:"admin_number" binding:"required"`           // 관리자번호
	MenuNo       string   `json:"menu_number" binding:"required"`            // 메뉴번호
	DelPgmIdList []string `json:"delete_program_id_list" binding:"required"` // 삭제프로그램ID목록
}

// AuthGrpListInqReq - 권한 그룹 목록 조회 요청
type AuthGrpListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` // 관리자번호
}

// AuthGrpListInqReply - 권한 그룹 목록 조회 응답
type AuthGrpListInqReply struct {
	AuthGrpList []AuthGrp `json:"authority_group_list"` // 권한그룹목록
}

type AuthGrp struct {
	AuthGrpCd string `json:"authority_group_code"` // 권한그룹코드
	AuthGrpNm string `json:"authority_group_name"` // 권한그룹명
	UseYn     string `json:"use_fg"`               // 사용여부
	Regdt     string `json:"registdate"`           // 등록일
	Moddt     string `json:"moddate"`              // 수정일
}

// AuthGrpDtlsInfoInqReq - 권한 그룹 상세 정보 조회 요청
type AuthGrpDtlsInfoInqReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`         // 관리자번호
	AuthGrpCd string `json:"authority_group_code" binding:"required"` // 권한그룹코드
}

// AuthGrpDtlsInfoInqReply - 권한 그룹 상세 정보 조회 응답
type AuthGrpDtlsInfoInqReply struct {
	AuthGrpCd string `json:"authority_group_code"` // 권한그룹코드
	AuthGrpNm string `json:"authority_group_name"` // 권한그룹명
	UseYn     string `json:"use_fg"`               // 사용여부
	Regdt     string `json:"registdate"`           // 등록일
	Moddt     string `json:"moddate"`              // 수정일
}

// AuthGrpCreReq - 권한 그룹 생성 요청
type AuthGrpCreReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`         // 관리자번호
	AuthGrpCd string `json:"authority_group_code" binding:"required"` // 권한그룹코드
	UseYn     string `json:"use_fg" binding:"required"`               // 사용여부
}

// AuthGrpChgReq - 권한 그룹 수정 요청
type AuthGrpChgReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`         // 관리자번호
	AuthGrpCd string `json:"authority_group_code" binding:"required"` // 권한그룹코드
	UseYn     string `json:"use_fg" binding:"required"`               // 사용여부
}

// AuthGrpDelReq - 권한 그룹 삭제 요청
type AuthGrpDelReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`         // 관리자번호
	AuthGrpCd string `json:"authority_group_code" binding:"required"` // 권한그룹코드
}

// AuthGrpMenuListInqReq - 권한 그룹 메뉴 목록 조회 요청
type AuthGrpMenuListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`      // 관리자번호
	SrchMenuNm string `json:"search_menu_name" binding:"omitempty"` // 검색메뉴명
}

// AuthGrpMenuListInqReply - 권한 그룹 메뉴 목록 조회 응답
type AuthGrpMenuListInqReply struct {
	MenuList []AuthGrpMenuInfo `json:"menu_list"` // 메뉴목록
}

type AuthGrpMenuInfo struct {
	MenuNo string `json:"menu_number"` // 메뉴번호
	MenuNm string `json:"menu_name"`   // 메뉴명
}

// AuthGrpMenuAddReq - 권한 그룹 메뉴 추가 요청
type AuthGrpMenuAddReq struct {
	AdmnNo        string   `json:"admin_number" binding:"required"`         // 관리자번호
	AuthGrpCd     string   `json:"authority_group_code" binding:"required"` // 권한그룹코드
	AddMenuNoList []string `json:"add_menu_number_list" binding:"required"` // 추가메뉴번호목록
}

// AuthGrpRelnMenuListInqReq - 권한 그룹 관련 메뉴 목록 조회 요청
type AuthGrpRelnMenuListInqReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`         // 관리자번호
	AuthGrpCd string `json:"authority_group_code" binding:"required"` // 권한그룹코드
}

type AuthGrpRelnMenuListInqReply struct {
	AuthGrpRelnMenuList []AuthGrpMenuInfo `json:"authority_group_relation_menu_list"` // 권한그룹관련메뉴목록
}

// AuthGrpMenuDelReq - 권한 그룹 메뉴 삭제 요청
type AuthGrpMenuDelReq struct {
	AdmnNo        string   `json:"admin_number" binding:"required"`             // 관리자번호
	AuthGrpCd     string   `json:"authority_group_code" binding:"required"`     // 권한그룹코드
	DelMenuNoList []string `json:"delete_menu_number_list" binding:"omitempty"` // 삭제메뉴번호목록
}

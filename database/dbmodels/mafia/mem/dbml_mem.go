package mem

import (
	"database/sql"
	"time"
)

// MmbDvic : 회원디바이스
type MmbDvic struct {
	MmbRegId string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID
	Udid     string       `json:"uniq_device_id" gorm:"primary_key; column:udid"`      // UDID
	MbleOsCd string       `json:"mobile_opsys_code" gorm:"column:mble_os_cd"`          // 모바일OS코드
	OsVer    string       `json:"opsys_version" gorm:"column:os_ver"`                  // OS버전
	DvicStCd string       `json:"device_state_code" gorm:"column:dvic_st_cd"`          // 디바이스상태코드
	PushId   string       `json:"push_id" gorm:"column:push_id"`                       // PUSHID
	AppVer   string       `json:"app_version" gorm:"column:app_ver"`                   // 앱버전
	Regdt    time.Time    `json:"registdate" gorm:"autoCreateTime:nano; column:regdt"` // 등록일
	Moddt    sql.NullTime `json:"moddate" gorm:"column:moddt"`                         // 수정일
}

// TableName : mmb_dvic
func (MmbDvic) TableName() string {
	return "mmb_dvic"
}

// MmbSocGearInfo : 회원 소셜 연동 정보
type MmbSocGearInfo struct {
	MmbRegId     string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`     // 회원등록ID
	MmbSocCertCd string       `json:"member_social_certfc_code" gorm:"column:mmb_soc_cert_cd"` // 회원소셜인증코드
	SocGearKy    string       `json:"social_prtl_key" gorm:"column:soc_gear_ky"`               // 소셜연동키
	Regdt        time.Time    `json:"registdate" gorm:"column:regdt"`                          // 등록일
	Moddt        sql.NullTime `json:"moddate" gorm:"column:moddt"`                             // 수정일
}

// TableName : mmb_soc_gear_info
func (MmbSocGearInfo) TableName() string {
	return "mmb_soc_gear_info"
}

func (msgi *MmbSocGearInfo) InitMmbSocGearInfo() {
	msgi.MmbRegId = ""
	msgi.MmbSocCertCd = ""
	msgi.SocGearKy = ""
	msgi.Regdt = time.Time{}
	msgi.Moddt = sql.NullTime{}
}

// MmbInfo : 회원정보
type MmbInfo struct {
	MmbRegId         string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`               // 회원등록ID
	MmbNtryTypCd     string         `json:"member_entry_type_code" gorm:"column:mmb_ntry_typ_cd"`              // 회원가입유형코드
	MmbStCd          string         `json:"member_state_code" gorm:"column:mmb_st_cd"`                         // 회원상태코드
	MmbNo            string         `json:"member_number" gorm:"column:mmb_no"`                                // 회원번호
	Nick             string         `json:"nickname" gorm:"column:nick"`                                       // 닉네임
	StMsg            string         `json:"state_message" gorm:"column:st_msg"`                                // 상태메시지
	KornNm           string         `json:"korean_name" gorm:"column:korn_nm"`                                 // 한글성명
	EngNm            string         `json:"eng_name" gorm:"column:eng_nm"`                                     // 영문성명
	DomfgrDvCd       string         `json:"domtfrgr_div_code" gorm:"column:domfgr_dv_cd"`                      // 내외국인구분코드
	Birthdt          string         `json:"birthday" gorm:"column:birthdt"`                                    // 생년월일
	GndrCd           string         `json:"gendr_code" gorm:"column:gndr_cd"`                                  // 성별코드
	Eml              string         `json:"email" gorm:"column:eml"`                                           // 이메일
	LgnPwd           string         `json:"login_paswd" gorm:"column:lgn_pwd"`                                 // 로그인비밀번호
	CphoneCntyNo     string         `json:"mphone_country_number" gorm:"column:cphone_cnty_no"`                // 휴대폰국가번호
	CphoneNo         string         `json:"mphone_number" gorm:"column:cphone_no"`                             // 휴대폰번호
	Ci               string         `json:"ci" gorm:"column:ci"`                                               // ci
	PinNo            string         `json:"pin_number" gorm:"column:pin_no"`                                   // 핀번호
	MmbGrdCd         string         `json:"member_grade_code" gorm:"column:mmb_grd_cd"`                        // 회원등급코드
	ProfNftCrdRegId  string         `json:"profle_nft_card_reg_id" gorm:"column:prof_nft_crd_reg_id"`          // 프로필NFT카드등록ID
	ActInfoRlseYn    string         `json:"activity_info_release_fg" gorm:"column:act_info_rlse_yn"`           // 활동정보공개여부
	SysNotiNotcYn    string         `json:"system_notice_note_fg" gorm:"column:sys_noti_notc_yn"`              // 시스템공지알림여부
	StkNotcYn        string         `json:"stakg_note_fg" gorm:"column:stk_notc_yn"`                           // 스테이킹알림여부
	SmsCphoneCertDay time.Time      `json:"sms_mphone_certfc_day" gorm:"column:sms_cphone_cert_day"`           // SMS휴대폰인증일
	SmsCphoneNo      string         `json:"sms_mphone_number" gorm:"column:sms_cphone_no"`                     // SMS휴대폰번호
	Ntrydt           time.Time      `json:"entrydate" gorm:"column:ntrydt"`                                    // 가입일
	Wtddt            sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                       // 탈퇴일
	Inactdt          sql.NullTime   `json:"inatvtdt" gorm:"column:inactdt"`                                    // 휴면일
	GoglOtimpRegYn   string         `json:"gogle_otp_reg_fg" gorm:"column:gogl_otimp_reg_yn"`                  // 구글OTP등록여부
	GoglOtimpKy      string         `json:"gogle_otp_key" gorm:"column:gogl_otimp_ky"`                         // 구글OTP키
	ChgGoglOtimpKy   string         `json:"chg_gogle_otp_key" gorm:"column:chg_gogl_otimp_ky"`                 // 변경구글OTP키
	CphoneSefCertYn  string         `json:"mphone_self_certfc_fg" gorm:"column:cphone_sef_cert_yn; default:N"` // 휴대폰본인인증여부
	CphoneSefCertdt  sql.NullTime   `json:"mphone_self_certfdate" gorm:"column:cphone_sef_certdt"`             // 휴대폰본인인증일
	LgnErrTcnt       sql.NullInt64  `json:"login_error_times_count" gorm:"column:lgn_err_tcnt"`                //로그인오류횟수
	RcmdrCd          string         `json:"recommander_code" gorm:"column:rcmdr_cd"`                           //추천인코드
	Moddt            sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                       // 수정일
	Modifr           sql.NullString `json:"modusr" gorm:"column:modifr"`                                       // 수정자
}

// TableName : mmb_info
func (MmbInfo) TableName() string {
	return "mmb_info"
}

func (mi *MmbInfo) InitMmbInfo() {
	mi.MmbRegId = ""
	mi.MmbNtryTypCd = ""
	mi.MmbStCd = ""
	mi.MmbNo = ""
	mi.Nick = ""
	mi.StMsg = ""
	mi.KornNm = ""
	mi.EngNm = ""
	mi.Birthdt = ""
	mi.GndrCd = ""
	mi.Eml = ""
	mi.CphoneCntyNo = ""
	mi.CphoneNo = ""
	mi.Ci = ""
	mi.PinNo = ""
	mi.MmbGrdCd = ""
	mi.ProfNftCrdRegId = ""
	mi.ActInfoRlseYn = ""
	mi.SysNotiNotcYn = ""
	mi.StkNotcYn = ""
	mi.Ntrydt = time.Time{}
	mi.Wtddt = sql.NullTime{}
	mi.Inactdt = sql.NullTime{}
	mi.GoglOtimpRegYn = ""
	mi.GoglOtimpKy = ""
	mi.ChgGoglOtimpKy = ""
	mi.LgnErrTcnt = sql.NullInt64{}
	mi.Moddt = sql.NullTime{}
	mi.Modifr = sql.NullString{}
}

// MmbProfImg 회원 프로필 이미지
type MmbProfImg struct {
	ImgResolCd    string         `json:"img_resolu_code" gorm:"primary_key; column:img_resol_cd"` // 이미지해상도코드
	MmbRegId      string         `json:"member_reg_id" gorm:"column:mmb_reg_id"`                  // 회원등록ID
	FilePhycPath  string         `json:"file_physl_path" gorm:"column:file_phyc_path"`            // 파일물리경로
	FileLogicPath string         `json:"file_logic_path" gorm:"column:file_logic_path"`           // 파일논리경로
	Regdt         time.Time      `json:"registdate" gorm:"column:regdt"`                          // 등록일
	Regr          string         `json:"regusr" gorm:"column:regr"`                               // 등록자
	Moddt         sql.NullTime   `json:"moddate" gorm:"column:moddt"`                             // 수정일
	Modifr        sql.NullString `json:"modusr" gorm:"column:modifr"`                             // 수정자
}

// TableName : mmb_prof_img
func (MmbProfImg) TableName() string {
	return "mmb_prof_img"
}

// InitMmbProfImg :
func (m *MmbProfImg) InitMmbProfImg() {
	m.ImgResolCd = ""
	m.MmbRegId = ""
	m.FilePhycPath = ""
	m.FileLogicPath = ""
	m.Regdt = time.Time{}
	m.Regr = ""
	m.Moddt = sql.NullTime{}
	m.Modifr = sql.NullString{}
}

// MmbStplAgrm 회원 약관 동의
type MmbStplAgrm struct {
	MmbRegId  string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID
	StplRegId string       `json:"stip_reg_id" gorm:"column:stpl_reg_id"`               // 약관등록ID
	AgrmYn    string       `json:"agree_fg" gorm:"column:agrm_yn"`                      // 동의여부
	AgrmDtm   time.Time    `json:"agree_daytime" gorm:"column:agrm_dtm"`                // 동의일시
	DagrmDtm  sql.NullTime `json:"disagreement_daytime" gorm:"column:dagrm_dtm"`        // 철회일시
}

// TableName : mmb_cncrn_sphr
func (MmbStplAgrm) TableName() string {
	return "mmb_stpl_agrm"
}

func (msa *MmbStplAgrm) InitMmbStplAgrm() {
	msa.MmbRegId = ""
	msa.StplRegId = ""
	msa.AgrmYn = ""
	msa.AgrmDtm = time.Time{}
	msa.DagrmDtm = sql.NullTime{}
}

// MmbUiSettp 회원	UI	설정
type MmbUiSettp struct {
	MmbRegId  string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID
	UiDvCd    string    `json:"ui_div_code" gorm:"primary_key; column:ui_dv_cd"`     // UI구분코드
	UiSettpCd string    `json:"ui_settup_code" gorm:"column:ui_settp_cd"`            // UI설정코드
	Regdt     time.Time `json:"registdate" gorm:"column:regdt"`                      // 등록일
	Regr      string    `json:"regusr" gorm:"column:regr"`                           // 등록자
	Moddt     time.Time `json:"moddate" gorm:"column:moddt"`                         // 수정일
	Modifr    string    `json:"modusr" gorm:"column:modifr"`                         // 수정자
}

// TableName : mmb_ui_settp
func (MmbUiSettp) TableName() string {
	return "mmb_ui_settp"
}

// MmbHoldCrd : 회원보유카드
type MmbHoldCrd struct {
	MmbRegId       string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                   // 회원등록ID
	UninCrdHoldCnt string    `json:"union_card_holding_count" gorm:"primary_key; column:unin_crd_hold_cnt"` // 유니온카드보유수
	ACrdHoldCnt    time.Time `json:"a_card_holding_count" gorm:"column:a_crd_hold_cnt"`                     // A카드보유수
	GenCrdHoldCnt  time.Time `json:"general_card_holding_count" gorm:"column:gen_crd_hold_cnt"`             // 일반카드보유수
	Regdt          string    `json:"registdate" gorm:"column:regdt"`                                        // 등록일
	Moddt          string    `json:"moddate" gorm:"column:moddt"`                                           // 수정일
}

// TableName : mmb_hold_crd
func (MmbHoldCrd) TableName() string {
	return "mmb_hold_crd"
}

// MmbLgnHist : 회원 로그인 이력
type MmbLgnHist struct {
	MmbRegId     string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`     // 회원등록ID
	LgnDtm       time.Time `json:"login_daytime" gorm:"primary_key; column:lgn_dtm"`        // 로그인일시
	MmbSocCertCd string    `json:"member_social_certfc_code" gorm:"column:mmb_soc_cert_cd"` // 회원소셜인증코드
	LgnIp        string    `json:"login_ip" gorm:"column:lgn_ip"`                           // 로그인IP
	LgnStCd      string    `json:"login_state_code" gorm:"column:lgn_st_cd"`                // 로그인상태코드
	LgnDvCd      string    `json:"login_div_code" gorm:"column:lgn_dv_cd"`                  // 로그인구분코드
	LgnInfo      string    `json:"login_info" gorm:"column:lgn_info"`                       //로그인정보
}

// TableName : mmb_lgn_hist
func (MmbLgnHist) TableName() string {
	return "mmb_lgn_hist"
}

// MmbFrnd : 회원 친구
type MmbFrnd struct {
	MmbRegId     string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID - 친구를 요청한 회원
	MmbFrndRegId string       `json:"member_friend_reg_id" gorm:"column:mmb_frnd_reg_id"`  // 회원친구등록ID - 친구 등록된 회원
	NotcYn       string       `json:"note_fg" gorm:"column:notc_yn"`                       // 알림여부
	Regdt        time.Time    `json:"registdate" gorm:"column:regdt"`                      // 등록일
	Moddt        sql.NullTime `json:"moddate" gorm:"column:moddt"`                         // 수정일
}

// TableName : mmb_frnd
func (MmbFrnd) TableName() string {
	return "mmb_frnd"
}

// MmbBlk : 회원 차단
type MmbBlk struct {
	MmbRegId    string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID - 차단을 요청한 회원
	BlkMmbRegId string    `json:"blok_member_reg_id" gorm:"column:blk_mmb_reg_id"`     // 차단회원등록ID - 차단된 회원
	Blkfrddt    time.Time `json:"blokfrenddate" gorm:"column:blkfrddt"`                // 차단일
}

// TableName : mmb_frnd
func (MmbBlk) TableName() string {
	return "mmb_blk"
}

// MmbCncrnSphr : 회원 관심 분야
type MmbCncrnSphr struct {
	MmbRegId    string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID
	CncrnSphrCd string    `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`     // 관심분야코드
	Regdt       time.Time `json:"registdate" gorm:"column:regdt"`                      // 등록일
}

// TableName : mmb_cncrn_sphr
func (MmbCncrnSphr) TableName() string {
	return "mmb_cncrn_sphr"
}

func (s *MmbCncrnSphr) InitMmbCncrnSphr() {
	s.MmbRegId = ""
	s.CncrnSphrCd = ""
	s.Regdt = time.Time{}
}

// StplInfo : 회원 약관 정보
type StplInfo struct {
	StplRegId         string         `json:"stip_reg_id" gorm:"primary_key; column:stpl_reg_id"`      // 약관등록ID
	StplNo            string         `json:"stip_number" gorm:"column:stpl_no"`                       // 약관번호
	StplCd            string         `json:"stip_code" gorm:"column:stpl_cd"`                         // 약관코드
	StplVer           string         `json:"stip_version" gorm:"column:stpl_ver"`                     // 약관버전
	MdtyYn            string         `json:"mdtry_fg" gorm:"column:mdty_yn"`                          // 필수여부
	StplOffrCd        string         `json:"stip_offer_code" gorm:"column:stpl_offr_cd"`              // 약관제공코드
	SrtSeq            string         `json:"sort_seqen" gorm:"column:srt_seq"`                        // 정렬순서
	StplStCd          string         `json:"stip_state_code" gorm:"column:stpl_st_cd"`                // 약관상태코드
	StplCtt           string         `json:"stip_contents" gorm:"column:stpl_ctt"`                    // 약관내용
	StplFileLogicPath string         `json:"stip_file_logic_path" gorm:"column:stpl_file_logic_path"` // 약관파일논리경로
	StplFilePhycPath  string         `json:"stip_file_physl_path" gorm:"column:stpl_file_phyc_path"`  // 약관파일물리경로
	Regdt             time.Time      `json:"registdate" gorm:"column:regdt"`                          // 등록일
	Regr              string         `json:"regusr" gorm:"column:regr"`                               // 등록자
	Moddt             sql.NullTime   `json:"moddate" gorm:"column:moddt"`                             // 수정일
	Modifr            sql.NullString `json:"modusr" gorm:"column:modifr"`                             // 수정자
}

// TableName : mmb_cncrn_sphr
func (StplInfo) TableName() string {
	return "stpl_info"
}

// MmbGrdInfo : 회원등급정보
type MmbGrdInfo struct {
	MmbGrdCd          string         `json:"member_grade_code" gorm:"primary_key; column:mmb_grd_cd"`             // 회원등급코드
	GrdNm             string         `json:"grade_name" gorm:"column:grd_nm"`                                     // 등급명
	UseYn             string         `json:"use_fg" gorm:"column:use_yn"`                                         // 사용여부
	SrtSeq            int64          `json:"sort_seqen" gorm:"column:srt_seq"`                                    // 정렬순서
	UninCrdHoldStrCnt int64          `json:"union_card_holding_start_count" gorm:"column:unin_crd_hold_str_cnt"`  // 유니온카드보유시작수
	UninCrdHoldEndCnt int64          `json:"union_card_holding_end_count" gorm:"column:unin_crd_hold_end_cnt"`    // 유니온카드보유종료수
	ACrdHoldStrCnt    int64          `json:"a_card_holding_start_count" gorm:"column:a_crd_hold_str_cnt"`         // A카드보유시작수
	ACrdHoldEndCnt    int64          `json:"a_card_holding_end_count" gorm:"column:a_crd_hold_end_cnt"`           // A카드보유종료수
	GenCrdHoldStrCnt  int64          `json:"general_card_holding_start_count" gorm:"column:gen_crd_hold_str_cnt"` // 일반카드보유시작수
	GenCrdHoldEndCnt  int64          `json:"general_card_holding_end_count" gorm:"column:gen_crd_hold_end_cnt"`   // 일반카드보유종료수
	Regdt             string         `json:"registdate" gorm:"column:regdt"`                                      // 등록일
	Regr              string         `json:"regusr" gorm:"column:regr"`                                           // 등록자
	Moddt             sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                         // 수정일
	Modifr            sql.NullString `json:"modusr" gorm:"column:modifr"`                                         // 수정자
}

// TableName : mmb_grd_info
func (MmbGrdInfo) TableName() string {
	return "mmb_grd_info"
}

// MmbRpsNftImg : 회원대표NFT이미지
type MmbRpsNftImg struct {
	MmbRegId  string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` // 회원등록ID
	NftDvCd   string         `json:"nft_div_code" gorm:"column:nft_dv_cd"`                // NFT구분코드
	NftNo     string         `json:"nft_number" gorm:"column:nft_no"`                     // NFT번호
	NftImgUrl string         `json:"nft_img_url" gorm:"column:nft_img_url"`               // NFT이미지URL
	Regdt     time.Time      `json:"registdate" gorm:"column:regdt"`                      // 등록일
	Regr      string         `json:"regusr" gorm:"column:regr"`                           // 등록자
	Moddt     sql.NullTime   `json:"moddate" gorm:"column:moddt"`                         // 수정일
	Modifr    sql.NullString `json:"modusr" gorm:"column:modifr"`                         // 수정자
}

// TableName : mmb_rps_nft_img
func (MmbRpsNftImg) TableName() string {
	return "mmb_rps_nft_img"
}

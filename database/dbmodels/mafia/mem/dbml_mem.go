package mem

import "time"

// 회원 정보
type MmbInfo struct {
	MmbInfo         string    `json:"member_info" gorm:"primary_key; column:mmb_info"`          //회원정보
	MmbRegId        string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`      //회원등록ID
	MmbStCd         string    `json:"member_state_code" gorm:"column:mmb_st_cd"`                //회원상태코드
	MmbNo           string    `json:"member_number" gorm:"column:mmb_no"`                       //회원번호
	Nick            string    `json:"nickname" gorm:"column:nick"`                              //닉네임
	StMsg           string    `json:"state_message" gorm:"column:st_msg"`                       //상태메시지
	KornNm          string    `json:"korean_name" gorm:"column:korn_nm"`                        //한글성명
	EngNm           string    `json:"eng_name" gorm:"column:eng_nm"`                            //영문성명
	Birthdt         string    `json:"birthday" gorm:"column:birthdt"`                           //생년월일
	GndrCd          string    `json:"gendr_code" gorm:"column:gndr_cd"`                         //성별코드
	Eml             string    `json:"email" gorm:"column:eml"`                                  //이메일
	CphoneCntyNo    string    `json:"mphone_country_number" gorm:"column:cphone_cnty_no"`       //휴대폰국가번호
	CphoneNo        string    `json:"mphone_number" gorm:"column:cphone_no"`                    //휴대폰번호
	PinNo           string    `json:"pin_number" gorm:"column:pin_no"`                          //핀번호
	MmbGrdCd        string    `json:"member_grade_code" gorm:"column:mmb_grd_cd"`               //회원등급코드
	ProfNftCrdRegId string    `json:"profle_nft_card_reg_id" gorm:"column:prof_nft_crd_reg_id"` //프로필NFT카드등록ID
	ActInfoRlseYn   string    `json:"activity_info_release_fg" gorm:"column:act_info_rlse_yn"`  //활동정보공개여부
	SysNotiNotcYn   string    `json:"system_notice_note_fg" gorm:"column:sys_noti_notc_yn"`     //시스템공지알림여부
	StkNotcYn       string    `json:"stakg_note_fg" gorm:"column:stk_notc_yn"`                  //스테이킹알림여부
	AllComentNotcYn string    `json:"all_comment_note_fg" gorm:"column:all_coment_notc_yn"`     //전체댓글알림여부
	Ntrydt          time.Time `json:"entrydate" gorm:"column:ntrydt"`                           //가입일
	Wtddt           time.Time `json:"withddt" gorm:"column:wtddt"`                              //탈퇴일
	Inactdt         time.Time `json:"inatvtdt" gorm:"column:inactdt"`                           //휴면일
	Moddt           time.Time `json:"moddate" gorm:"column:moddt"`                              //수정일
	Modifr          string    `json:"modusr" gorm:"column:modifr"`                              //수정자
}

// 회원 디바이스
type MmbDvic struct {
	MmbDvic  string    `json:"member_device" gorm:"primary_key; column:mmb_dvic"`   //회원디바이스
	MmbRegId string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	Udid     string    `json:"uniq_device_id" gorm:"column:udid"`                   //UDID
	MbleOsCd string    `json:"mobile_opsys_code" gorm:"column:mble_os_cd"`          //모바일OS코드
	OsVer    string    `json:"opsys_version" gorm:"column:os_ver"`                  //OS버전
	DvicStCd string    `json:"device_state_code" gorm:"column:dvic_st_cd"`          //디바이스상태코드
	PushId   string    `json:"push_id" gorm:"column:push_id"`                       //PUSHID
	Regdt    time.Time `json:"registdate" gorm:"column:regdt"`                      //등록일
	Moddt    time.Time `json:"moddate" gorm:"column:moddt"`                         //수정일
}

// 회원 로그인 이력
type MmbLgnHist struct {
	MmbLgnHist string    `json:"member_login_history" gorm:"primary_key; column:mmb_lgn_hist"` //회원로그인이력
	MmbRegId   string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`          //회원등록ID
	LgnDtm     time.Time `json:"login_daytime" gorm:"column:lgn_dtm"`                          //로그인일시
	LgnDvCd    string    `json:"login_div_code" gorm:"column:lgn_dv_cd"`                       //로그인구분코드
	LgnIp      string    `json:"login_ip" gorm:"column:lgn_ip"`                                //로그인IP
	LgnStCd    string    `json:"login_state_code" gorm:"column:lgn_st_cd"`                     //로그인상태코드
}

// 회원 친구
type MmbFrnd struct {
	MmbFrnd      string    `json:"member_friend" gorm:"primary_key; column:mmb_frnd"`   //회원친구
	MmbRegId     string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	MmbFrndRegId string    `json:"member_friend_reg_id" gorm:"column:mmb_frnd_reg_id"`  //회원친구등록ID
	NotcYn       string    `json:"note_fg" gorm:"column:notc_yn"`                       //알림여부
	Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                      //등록일
	Moddt        time.Time `json:"moddate" gorm:"column:moddt"`                         //수정일
}

// 회원 차단
type MmbBlk struct {
	MmbBlk      string    `json:"member_blok" gorm:"primary_key; column:mmb_blk"`      //회원차단
	MmbRegId    string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	BlkMmbRegId string    `json:"blok_member_reg_id" gorm:"column:blk_mmb_reg_id"`     //차단회원등록ID
	Blkfrddt    time.Time `json:"blokfrenddate" gorm:"column:blkfrddt"`                //차단일
}

// 회원 관심 분야
type MmbCncrnSphr struct {
	MmbCncrnSphr string    `json:"member_concern_sphere" gorm:"primary_key; column:mmb_cncrn_sphr"` //회원관심분야
	MmbRegId     string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`             //회원등록ID
	CncrnSphrCd  string    `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`                 //관심분야코드
	Regdt        time.Time `json:"registdate" gorm:"column:regdt"`                                  //등록일
}

// 회원 약관 동의
type MmbStplAgrm struct {
	MmbStplAgrm string    `json:"member_stip_agree" gorm:"primary_key; column:mmb_stpl_agrm"` //회원약관동의
	MmbRegId    string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`        //회원등록ID
	StplRegId   string    `json:"stip_reg_id" gorm:"column:stpl_reg_id"`                      //약관등록ID
	AgrmYn      string    `json:"agree_fg" gorm:"column:agrm_yn"`                             //동의여부
	AgrmDtm     time.Time `json:"agree_daytime" gorm:"column:agrm_dtm"`                       //동의일시
	DagrmDtm    time.Time `json:"disagreement_daytime" gorm:"column:dagrm_dtm"`               //철회일시
}

// 약관 정보
type StplInfo struct {
	StplInfo          string    `json:"stip_info" gorm:"primary_key; column:stpl_info"`          //약관정보
	StplRegId         string    `json:"stip_reg_id" gorm:"primary_key; column:stpl_reg_id"`      //약관등록ID
	StplNo            string    `json:"stip_number" gorm:"column:stpl_no"`                       //약관번호
	StplCd            string    `json:"stip_code" gorm:"column:stpl_cd"`                         //약관코드
	StplVer           int       `json:"stip_version" gorm:"column:stpl_ver"`                     //약관버전
	MdtyYn            string    `json:"mdtry_fg" gorm:"column:mdty_yn"`                          //필수여부
	StplOffrCd        string    `json:"stip_offer_code" gorm:"column:stpl_offr_cd"`              //약관제공코드
	SrtSeq            int       `json:"sort_seqen" gorm:"column:srt_seq"`                        //정렬순서
	StplStCd          string    `json:"stip_state_code" gorm:"column:stpl_st_cd"`                //약관상태코드
	StplCtt           string    `json:"stip_contents" gorm:"column:stpl_ctt"`                    //약관내용
	StplFileLogicPath string    `json:"stip_file_logic_path" gorm:"column:stpl_file_logic_path"` //약관파일논리경로
	StplFilePhycPath  string    `json:"stip_file_physl_path" gorm:"column:stpl_file_phyc_path"`  //약관파일물리경로
	Regdt             time.Time `json:"registdate" gorm:"column:regdt"`                          //등록일
	Regr              string    `json:"regusr" gorm:"column:regr"`                               //등록자
	Moddt             time.Time `json:"moddate" gorm:"column:moddt"`                             //수정일
	Modifr            string    `json:"modusr" gorm:"column:modifr"`                             //수정자
}

// 회원 소셜 연동 정보
type MmbSocGearInfo struct {
	MmbSocGearInfo string    `json:"member_social_prtl_info" gorm:"primary_key; column:mmb_soc_gear_info"` //회원소셜연동정보
	MmbRegId       string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                  //회원등록ID
	MmbSocCertCd   string    `json:"member_social_certfc_code" gorm:"column:mmb_soc_cert_cd"`              //회원소셜인증코드
	SocGearKy      string    `json:"social_prtl_key" gorm:"column:soc_gear_ky"`                            //소셜연동키
	Regdt          time.Time `json:"registdate" gorm:"column:regdt"`                                       //등록일
	Moddt          time.Time `json:"moddate" gorm:"column:moddt"`                                          //수정일
}

// 회원 SMS 본인 인증 요청 정보
type MmbSmsSefCertReqInfo struct {
	MmbSmsSefCertReqInfo string    `json:"member_sms_self_certfc_request_info" gorm:"primary_key; column:mmb_sms_sef_cert_req_info"` //회원SMS본인인증요청정보
	MmbRegId             string    `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`                                      //회원등록ID
	CertReqKy            string    `json:"certfc_request_key" gorm:"column:cert_req_ky"`                                             //인증요청키
	Regdt                time.Time `json:"registdate" gorm:"column:regdt"`                                                           //등록일
	Certdt               time.Time `json:"certfdate" gorm:"column:certdt"`                                                           //인증일
}

// 앱 버전 정보
type AppVerInfo struct {
	AppVerInfo       string    `json:"app_version_info" gorm:"primary_key; column:app_ver_info"` //앱버전정보
	MbleOsCd         string    `json:"mobile_opsys_code" gorm:"primary_key; column:mble_os_cd"`  //모바일OS코드
	Ver              string    `json:"version" gorm:"column:ver"`                                //버전
	AppVerStCd       string    `json:"app_version_state_code" gorm:"column:app_ver_st_cd"`       //앱버전상태코드
	UpdateCd         string    `json:"update_code" gorm:"column:update_cd"`                      //업데이트코드
	LnkCd            string    `json:"lnk_code" gorm:"column:lnk_cd"`                            //링크코드
	LnkScrnCd        string    `json:"lnk_screen_code" gorm:"column:lnk_scrn_cd"`                //링크화면코드
	LnkScrnRelayInfo string    `json:"lnk_screen_relay_info" gorm:"column:lnk_scrn_relay_info"`  //링크화면전달정보
	LnkUrl           string    `json:"lnk_url" gorm:"column:lnk_url"`                            //링크url
	NotcCtt          string    `json:"note_contents" gorm:"column:notc_ctt"`                     //알림내용
	Regdt            time.Time `json:"registdate" gorm:"column:regdt"`                           //등록일
	Regr             string    `json:"regusr" gorm:"column:regr"`                                //등록자
	Moddt            time.Time `json:"moddate" gorm:"column:moddt"`                              //수정일
	Modifr           string    `json:"modusr" gorm:"column:modifr"`                              //수정자
}

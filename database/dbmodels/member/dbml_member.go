package member

import (
	"github.com/go-sql-driver/mysql"
	"time"
)

// MmbInfo : 회원정보
// MB001	회원구분코드(mmb_dv_cd)-> MB00100001 비회원 MB00100002 정회원
// MB002	로그인구분코드(login_div_code) MB00200001 ID/PWD MB00200002 SMS본인인증
// MB003	가입경로코드(ntry_path_cd) MB00300001	토글가입  MB00300002 제휴사가입
// MB004	회원약관구분코드
// MB005	회원약관상태코드
type MmbInfo struct {
	MmbRegID          string         `json:"member_reg_if" gorm:"primary_key; column:mmb_reg_id"`                        //회원등록ID
	MmbNo             string         `json:"member_number" gorm:"column:mmb_no"`                                         //회원번호
	MmbDvCd           string         `json:"member_div_code" gorm:"column:mmb_dv_cd"`                                    //회원구분코드
	MmbNm             string         `json:"member_name" gorm:"column:mmb_nm"`                                           //회원성명
	EngNm             string         `json:"eng_name" gorm:"column:eng_nm"`                                              //영문성명
	MmbStCd           string         `json:"member_state_code" gorm:"column:mmb_st_cd"`                                  //회원상태코드
	Eml               string         `json:"email" gorm:"column:eml"`                                                    //이메일
	LgnDvCd           string         `json:"login_div_code" gorm:"column:lgn_dv_cd"`                                     //로그인구분코드
	LgnPwd            string         `json:"login_paswd" gorm:"column:lgn_pwd"`                                          //로그인비밀번호
	LgnPinNo          string         `json:"login_pin_number" gorm:"column:lgn_pin_no"`                                  //로그인핀번호
	PmtPinNo          string         `json:"payment_pin_number" gorm:"column:pmt_pin_no"`                                //결제핀번호
	GndrCd            string         `json:"gendr_code" gorm:"column:gndr_cd"`                                           //성별코드
	FrnrYn            string         `json:"foreigner_fg" gorm:"column:frnr_yn"`                                         //외국인여부
	CphoneNo          string         `json:"mphone_number" gorm:"column:cphone_no"`                                      //휴대폰번호
	Dtbirth           string         `json:"birthday" gorm:"column:dtbirth"`                                             //생년월일
	NtryPathCd        string         `json:"entry_path_code" gorm:"column:ntry_path_cd"`                                 //가입경로코드
	CoopcoRegID       string         `json:"copncom_reg_if" gorm:"column:coopco_reg_id"`                                 //제휴사등록ID
	Memday            time.Time      `json:"memdate" gorm:"column:memday"`                                               //회원가입일
	NotcAgrmYn        string         `json:"note_agree_fg" gorm:"column:notc_agrm_yn"`                                   //알림동의여부
	NotcAgrday        time.Time      `json:"note_agreedate" gorm:"column:notc_agrday"`                                   //알림동의일
	NotcRejday        mysql.NullTime `json:"note_rjjectday" gorm:"column:notc_rejday"`                                   //알림거부일
	MktgAgrmYn        string         `json:"marktg_agree_fg" gorm:"column:mktg_agrm_yn"`                                 //마케팅동의여부
	MktgAgrday        time.Time      `json:"marktg_agreedate" gorm:"column:mktg_agrday"`                                 //마케팅동의일
	MktgRejday        mysql.NullTime `json:"marktg_rjjectday" gorm:"column:mktg_rejday"`                                 //마케팅거부일
	NrstConday        time.Time      `json:"nrt_connday" gorm:"column:nrst_conday"`                                      //최근접속일
	SvcNotcYn         string         `json:"service_note_fg" gorm:"column:svc_notc_yn"`                                  //서비스알림여부
	MmbCi             string         `json:"member_ci" gorm:"column:mmb_ci"`                                             //회원CI
	MktgEmlNotcYn     string         `json:"marktg_email_note_fg" gorm:"column:mktg_eml_notc_yn"`                        //마케팅이메일알림여부
	MktgSmsNotcYn     string         `json:"marktg_sms_note_fg" gorm:"column:mktg_sms_notc_yn"`                          //마케팅SMS알림여부
	MktgPushNotcYn    string         `json:"marktg_push_note_fg" gorm:"column:mktg_push_notc_yn"`                        //마케팅푸시알림여부
	HoldPint          int            `json:"holding_point" gorm:"column:hold_pint"`                                      //보유포인트
	AvablePint        int            `json:"avil_point" gorm:"column:avable_pint"`                                       //가용포인트
	BioCertCd         string         `json:"biomt_certfc_code" gorm:"column:bio_cert_cd"`                                //생체인증코드
	IDLgnFlrTcnt      int            `json:"if_login_failure_times_count" gorm:"column:id_lgn_flr_tcnt"`                 //ID로그인실패횟수
	PinLgnFlrTcnt     int            `json:"pin_login_failure_times_count" gorm:"column:pin_lgn_flr_tcnt"`               //핀로그인실패횟수
	PmtPinCertFlrTcnt int            `json:"payment_pin_certfc_failure_times_count" gorm:"column:pmt_pin_cert_flr_tcnt"` //결제핀인증실패횟수
}

// TableName : MmbInfo
func (MmbInfo) TableName() string {
	return "mmb_info"
}

// MmbMbleMchryInfo : 회원 모바일 기기 정보
type MmbMbleMchryInfo struct {
	Udid          string    `json:"uniq_device_if" gorm:"primary_key; column:udid"`             //UDID
	MmbRegID      string    `json:"member_reg_if" gorm:"column:mmb_reg_id"`                     //회원등록ID
	MbleMchryStCd string    `json:"mobile_machinery_state_code" gorm:"column:mble_mchry_st_cd"` //모바일기기상태코드
	OsDvCd        string    `json:"opsys_div_code" gorm:"column:os_dv_cd"`                      //OS구분코드
	OsInfo        string    `json:"opsys_info" gorm:"column:os_info"`                           //OS정보
	PushID        string    `json:"push_if" gorm:"column:push_id"`                              //푸시ID
	CntnIP        string    `json:"conn_ip" gorm:"column:cntn_ip"`                              //접속IP
	Instdd        time.Time `json:"install_day" gorm:"column:instdd"`                           //설치일
	Modd          time.Time `json:"moddate" gorm:"column:modd"`                                 //수정일
}

// TableName : MmbMbleMchryInfo
func (MmbMbleMchryInfo) TableName() string {
	return "mmb_mble_mchry_info"
}

// MmbStplInfo : 회원약관정보
type MmbStplInfo struct {
	MmbStplRegID string    `json:"member_stip_reg_if" gorm:"primary_key; column:mmb_stpl_reg_id"`
	MmbStplDvCd  string    `json:"member_stip_div_code" gorm:"column:mmb_stpl_dv_cd"`
	MmbStplVer   string    `json:"member_stip_version" gorm:"column:enmmb_stpl_verg_nm"`
	MmbStplCtt   string    `json:"member_stip_contents" gorm:"column:mmb_stpl_ctt"`
	MmbStplStCd  string    `json:"member_stip_state_code" gorm:"column:mmb_stpl_st_cd"`
	MdtyYn       string    `json:"mdtry_fg" gorm:"column:mdty_yn"`
	Regday       time.Time `json:"-" gorm:"column:regday"`
	Regr         string    `json:"-" gorm:"column:regr"`
	Modd         time.Time `json:"-" gorm:"column:modd"`
	Modifr       string    `json:"-" gorm:"column:modifr"`
}

// TableName : MmbStplInfo
func (MmbStplInfo) TableName() string {
	return "mmb_stpl_info"
}

// MmbStplAgrmInfo : 회원약관동의정보
type MmbStplAgrmInfo struct {
	MmbRegID     string    `json:"member_reg_if" gorm:"primary_key; column:mmb_reg_id"`
	MmbStplRegID string    `json:"member_stip_reg_if" gorm:"column:mmb_stpl_reg_id"`
	StplAgrday   time.Time `json:"stip_agreedate" gorm:"column:stpl_agrday"`
}

// TableName : MmbStplAgrmInfo
func (MmbStplAgrmInfo) TableName() string {
	return "mmb_stpl_agrm_info"
}

// MmbSmsCertInfo : 회원 SMS 인증정보
type MmbSmsCertInfo struct {
	MmbRegId string         `json:"member_reg_if" gorm:"primary_key; column:mmb_reg_id"`
	CertTkn  string         `json:"certfc_token" gorm:"column:cert_tkn"`
	CertNo   int            `json:"certfc_number" gorm:"column:cert_no"`
	Regday   time.Time      `json:"regday" gorm:"column:regday"`
	Certday  mysql.NullTime `json:"certfday" gorm:"column:certday"`
}

// TableName : MmbSmsCertInfo
func (MmbSmsCertInfo) TableName() string {
	return "mmb_sms_cert_info"
}

// MmbSaleIsprd : 회원 판매 보험상품
type MmbSaleInsuprd struct {
	MmbSaleInsuprdRegID string         `json:"-" gorm:"primary_key; column:mmb_sale_insuprd_reg_id"`
	MmbRegID            string         `json:"-" gorm:"column:mmb_reg_id"`
	SelsDvCd            string         `json:"-" gorm:"column:sels_dv_cd"`
	CoopcoRegID         string         `json:"-" gorm:"column:coopco_reg_id"`
	ContNo              string         `json:"-" gorm:"column:cont_no"`
	SaleInsuprdRegID    string         `json:"-" gorm:"column:sale_insuprd_reg_id"`
	Obj                 string         `json:"-" gorm:"column:obj"`
	MmbSaleInsuprdStCd  string         `json:"-" gorm:"column:mmb_sale_insuprd_st_cd"`
	Ntryday             time.Time      `json:"-" gorm:"column:ntryday"`
	NtryCanclday        mysql.NullTime `json:"-" gorm:"column:ntry_canclday"`
	InsuStrday          time.Time      `json:"-" gorm:"column:insu_strday"`
	InsuEndday          time.Time      `json:"-" gorm:"column:insu_endday"`
	PremCost            int            `json:"-" gorm:"column:prem_cost"` //보험료원금
	Prem                int            `json:"-" gorm:"column:prem"`      //보험료
	NtryCustNm          string         `json:"-" gorm:"column:ntry_cust_nm"`
	NtryCustEngNm       string         `json:"-" gorm:"column:ntry_cust_eng_nm"`
	NtryCustEml         string         `json:"-" gorm:"column:ntry_cust_eml"`
	NtryCustContct      string         `json:"-" gorm:"column:ntry_cust_contct"`
	NtryCustGndrCd      string         `json:"-" gorm:"column:ntry_cust_gndr_cd"`
	Res_Reg_No          string         `json:"-" gorm:"column:res_reg_no"`
	NtryPple            int            `json:"-" gorm:"column:ntry_pple"`     //가입인원
	TotPremCost         int            `json:"-" gorm:"column:tot_prem_cost"` //총보험료원금
	TotPrem             int            `json:"-" gorm:"column:tot_prem"`
	TotPintDcAmt        int            `json:"-" gorm:"column:tot_pint_dc_amt"` //총포인트할인금액
	TotCpnDcAmt         int            `json:"-" gorm:"column:tot_cpn_dc_amt"`  //총포인트할인금액
	TotDcAmt            int            `json:"-" gorm:"column:tot_dc_amt"`      //총할인금액
	PmtAmt              int            `json:"-" gorm:"column:pmt_amt"`         //결제금액
	LstPmtday           mysql.NullTime `json:"-" gorm:"column:lst_pmtday"`      //최종결제일
	LstPmtStCd          string         `json:"-" gorm:"column:lst_pmt_st_cd"`
	LstPmtagncyCd       string         `json:"-" gorm:"column:lst_pmtagncy_cd"`
	LstPmtMeanCd        string         `json:"-" gorm:"column:lst_pmt_mean_cd"`
	PetGndrCd           string         `json:"-" gorm:"column:pet_gndr_cd"`      //펫성별코드
	PetDtbirth          string         `json:"-" gorm:"column:pet_dtbirth"`      //펫생년월일
	PetHaircolorCd      string         `json:"-" gorm:"column:pet_haircolor_cd"` //펫털색코드
	DogtyCd             string         `json:"-" gorm:"column:dogty_cd"`         //품종
	HousBldKindCd       string         `json:"-" gorm:"column:hous_bld_kind_cd"` //주택건물종류코드
	HousBldCvrgAmt      int            `json:"-" gorm:"column:hous_bld_cvrg_amt"`
	HousRdgoodsCvrgAmt  int            `json:"-" gorm:"column:hous_rdgoods_cvrg_amt"`
	ZipNo               string         `json:"-" gorm:"column:zip_no"`      //우편번호
	LotnoAddr           string         `json:"-" gorm:"column:lotno_addr"`  //지번주소
	RoadnmAddr          string         `json:"-" gorm:"column:roadnm_addr"` //도로명주소
	HousArea            string         `json:"-" gorm:"column:hous_area"`   //면적
	Regday              time.Time      `json:"-" gorm:"column:regday"`
	Modd                mysql.NullTime `json:"-" gorm:"column:modd"`
	PetRegNo            string         `json:"-" gorm:"column:pet_reg_no"`
	XpsYn               string         `json:"-" gorm:"column:xps_yn"`
	Nminsu              []NminsuInfo
}

// TableName : MmbSaleIsprd
func (MmbSaleInsuprd) TableName() string {
	return "mmb_sale_insuprd"
}

// MmbSaleInsuprdDcInfo : 회원 판매 보험상품 할인 정보
type MmbSaleInsuprdDcInfo struct {
	MmbSaleInsuprdRegId string         `json:"member_sl_iprd_reg_if" gorm:"primary_key; column:mmb_sale_insuprd_reg_id"`
	RegSeq              int            `json:"reg_seq" gorm:"column:reg_seq"`
	DcKindCd            string         `json:"dc_kind_code" gorm:"column:dc_kind_cd"`
	DcNo                string         `json:"dc_number" gorm:"column:dc_no"`
	DcDvCd              string         `json:"dc_div_code" gorm:"column:dc_dv_cd"`
	DcBascVlu           int            `json:"dc_basic_value" gorm:"column:dc_basc_vlu"`
	DcAmt               int            `json:"dc_amount" gorm:"column:dc_amt"`
	DcStCd              string         `json:"dc_state_code" gorm:"column:dc_st_cd"`
	Useday              time.Time      `json:"useday" gorm:"column:useday"`
	UseCanclday         mysql.NullTime `json:"use_cancelday" gorm:"column:use_canclday"`
	Regday              time.Time      `json:"-" gorm:"column:regday"`
	Modd                mysql.NullTime `json:"-" gorm:"column:modd"`
}

// TableName : MmbSaleInsuprdDcInfo
func (MmbSaleInsuprdDcInfo) TableName() string {
	return "mmb_sale_insuprd_dc_info"
}

// NminsuInfo : 피보험자 정보
type NminsuInfo struct {
	MmbSaleInsuprdRegId string         `json:"member_sl_iprd_reg_if" gorm:"primary_key; column:mmb_sale_insuprd_reg_id"`
	RegSeq              int            `json:"reg_seq" gorm:"column:reg_seq"`
	NminsuNm            string         `json:"noinsd_name" gorm:"column:nminsu_nm"`
	NminsuEngNm         string         `json:"noinsd_eng_name" gorm:"column:nminsu_eng_nm"`
	NminsuIage          string         `json:"noinsd_inttage" gorm:"column:nminsu_iage"`
	NminsuIsage         string         `json:"noinsd_insurage" gorm:"column:nminsu_isage"`
	NminsuAge           string         `json:"noinsd_age" gorm:"column:nminsu_age"`
	NminsuRes_Reg_No    string         `json:"noinsd_rrn" gorm:"column:noinsd_rrn"`
	NminsuEml           string         `json:"noinsd_email" gorm:"column:nminsu_eml"`               //피보험자이메일
	NminsuCphoneNo      string         `json:"noinsd_mphone_number" gorm:"column:nminsu_cphone_no"` //피보험자 휴대폰번호
	IndvPrem            int            `json:"individ_prmim" gorm:"column:indv_prem"`
	Regday              time.Time      `json:"-" gorm:"column:regday"`
	Modd                mysql.NullTime `json:"-" gorm:"column:modd"`
}

// TableName : NminsuInfo
func (NminsuInfo) TableName() string {
	return "nminsu_info"
}

// MmbPmtInfo : 회원 결제 정보
type MmbPmtInfo struct {
	MmbSaleInsuprdRegId string         `json:"member_sl_iprd_reg_if" gorm:"primary_key; column:mmb_sale_insuprd_reg_id"`
	RegSeq              int            `json:"reg_seq" gorm:"primary_key; column:reg_seq"`
	PmtNo               string         `json:"pmt_number" gorm:"column:pmt_no"`
	Pmtday              mysql.NullTime `json:"pmtday" gorm:"column:pmtday"`
	PmtagncyCd          string         `json:"pmtagency_code" gorm:"column:pmtagncy_cd"`
	PmtStCd             string         `json:"payment_state_code" gorm:"column:pmt_st_cd"`
	PmtMeanCd           string         `json:"payment_means_code" gorm:"column:pmt_mean_cd"`
	PmtInfo             string         `json:"payment_info" gorm:"column:pmt_info"`
	PmtAmt              int            `json:"payment_amount" gorm:"column:pmt_amt"`
	PmtCnclrDvCd        string         `json:"payment_cclr_div_code" gorm:"column:pmt_cnclr_dv_cd"`
	Regday              time.Time      `json:"regday" gorm:"column:regday"`
}

// TableName : MmbPmtInfo
func (MmbPmtInfo) TableName() string {
	return "mmb_pmt_info"
}

// MmbSaleInsuprdSttl : 회원 판매 보험상품 정산
type MmbSaleInsuprdSttl struct {
	MmbSaleInsuprdRegId string    `json:"member_sl_iprd_reg_if" gorm:"primary_key; column:mmb_sale_insuprd_reg_id"`
	SttlSqn             string    `json:"settle_seq" gorm:"column:sttl_sqn"`
	SttlcomDvCd         string    `json:"settlecom_div_code" gorm:"column:sttlcom_dv_cd"`
	CoopcoCommRt        string    `json:"copncom_commis_rate" gorm:"column:coopco_comm_rt"`
	CoopcoVatIclsYn     string    `json:"copncom_vat_incl_fg" gorm:"column:coopco_vat_icls_yn"`
	CoopcoPmtTotComm    string    `json:"copncom_payment_tot_commis" gorm:"column:coopco_pmt_tot_comm"`
	SttlStCd            string    `json:"settle_state_code" gorm:"column:sttl_st_cd"`
	Sttlday             string    `json:"settleday" gorm:"column:sttlday"`
	Payday              string    `json:"payaday" gorm:"column:payday"`
	Regday              time.Time `json:"-" gorm:"column:regday"`
	Regr                string    `json:"-" gorm:"column:regr"`
	Modd                time.Time `json:"-" gorm:"column:modd"`
	Modifr              string    `json:"-" gorm:"column:modifr"`
}

// TableName : MmbSaleInsuprdSttl
func (MmbSaleInsuprdSttl) TableName() string {
	return "mmb_sale_insuprd_sttl"
}

// MmbInsubenfClm : 회원 보험금 청구
type MmbInsubenfClm struct {
	MmbSaleInsuprdRegId string    `json:"member_sl_iprd_reg_if" gorm:"primary_key; column:mmb_sale_insuprd_reg_id"`
	ClmNo               string    `json:"claim_number" gorm:"column:clm_no"`
	ClmStCd             string    `json:"claim_state_code" gorm:"column:clm_st_cd"`
	Clmday              string    `json:"insurclmday" gorm:"column:clmday"`
	ClmCplday           string    `json:"claim_compday" gorm:"column:clm_cplday"`
	ClmCanclday         string    `json:"claim_cancelday" gorm:"column:clm_canclday"`
	Regday              time.Time `json:"-" gorm:"column:regday"`
	Regr                string    `json:"-" gorm:"column:regr"`
	Modd                time.Time `json:"-" gorm:"column:modd"`
	Modifr              string    `json:"-" gorm:"column:modifr"`
}

// TableName : MmbInsubenfClm
func (MmbInsubenfClm) TableName() string {
	return "mmb_insubenf_clm"
}

// MmbImgInfo : 회원이미지정보
type MmbImgInfo struct {
	MmbRegId         string         `json:"member_reg_if" gorm:"primary_key; column:mmb_reg_id"`
	ImgCd            string         `json:"img_code" gorm:"column:img_cd"`
	ImgResolCd       string         `json:"img_resolu_code" gorm:"column:img_resol_cd"`
	LogicImgSavePath string         `json:"logic_img_save_path" gorm:"column:logic_img_save_path"`
	LogicImgFileNm   string         `json:"logic_img_file_name" gorm:"column:logic_img_file_nm"`
	PhycImgSavePath  string         `json:"physl_img_save_path" gorm:"column:phyc_img_save_path"`
	PhycImgFileNm    string         `json:"physl_img_file_name" gorm:"column:phyc_img_file_nm"`
	Regday           time.Time      `json:"regdate" gorm:"column:regday"`
	Regr             string         `json:"regr" gorm:"column:regr"`
	Modd             mysql.NullTime `json:"moddate" gorm:"column:modd"`
	Modifr           string         `json:"modifr" gorm:"column:modifr"`
}

// TableName : MmbImgInfo
func (MmbImgInfo) TableName() string {
	return "mmb_img_info"
}

// MmbPintAcmlUsePtcl : 회원 포인트 적립 사용 내역
type MmbPintAcmlUsePtcl struct {
	MmbRegID             string         `json:"" gorm:"primary_key; column:mmb_reg_id"`
	PintHistID           string         `json:"" gorm:"column:img_cd"`
	PintDtlsPlcyRegID    string         `json:"" gorm:"column:img_resol_cd"`
	TrscOrgnDtm          time.Time      `json:"" gorm:"column:trsc_orgn_dtm"`
	PintTrscNo           string         `json:"" gorm:"column:pint_trsc_no"`
	Pint_trsc_dv_cd      string         `json:"" gorm:"column:pint_trsc_dv_cd"`
	Pint_trsc_orgn_cd    string         `json:"" gorm:"column:pint_trsc_orgn_cd"`
	ApclPint             int            `json:"" gorm:"column:apcl_pint"`
	TrscBefHold_pint     int            `json:"" gorm:"column:trsc_bef_hold_pint"`
	TrscAfHold_pint      int            `json:"" gorm:"column:trsc_af_hold_pint"`
	TrscBefAvable_pint   int            `json:"" gorm:"column:trsc_bef_avable_pint"`
	TrscAfAvable_pint    int            `json:"" gorm:"column:trsc_af_avable_pint"`
	DctdBefAmt           int            `json:"" gorm:"column:dctd_bef_amt"`
	DctdAfAmt            int            `json:"" gorm:"column:dctd_af_amt"`
	TrscCnntKey1         string         `json:"" gorm:"column:trsc_cnnt_key1"`
	TrscCnntKey2         int            `json:"" gorm:"column:trsc_cnnt_key2"`
	AvablePintSwtScheDtm mysql.NullTime `json:"" gorm:"column:avable_pint_swt_sche_dtm"`
	PintXtnctDtm         mysql.NullTime `json:"" gorm:"column:pint_xtnct_dtm"`
}

// TableName : MmbPintAcmlUsePtcl
func (MmbPintAcmlUsePtcl) TableName() string {
	return "mmb_pint_acml_use_ptcl"
}

// sms 본인인증
type SmsCertInfo struct {
	CertTkn string         `json:"certfc_token" gorm:"column:cert_tkn"`
	Regday  time.Time      `json:"regday" gorm:"column:regday"`
	CertDay mysql.NullTime `json:"certday" gorm:"column:certday"`
}

// sms 본인인증
func (SmsCertInfo) TableName() string {
	return "sms_cert_info"
}

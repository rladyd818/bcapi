package ssc

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
)

// SscrpPlanBascInfo : 구독플랜기준정보
type SscrpPlanBascInfo struct {
	SscrpPlanNm    string       `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`          //구독플랜명
	SscrpPlanDestn string       `json:"subscrp_plan_desctn" gorm:"column:sscrp_plan_destn"`     //구독플랜설명
	SscrpPlanLvl   int64        `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`        //구독플랜레벨
	SscrpPlanStCd  string       `json:"subscrp_plan_state_code" gorm:"column:sscrp_plan_st_cd"` //구독플랜상태코드
	SscrpMmsCnt    int64        `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`       //구독개월수
	SscrpAmt       int64        `json:"subscrp_amount" gorm:"column:sscrp_amt"`                 //구독금액
	Regdt          time.Time    `json:"registdate" gorm:"column:regdt"`                         // 등록일
	Regr           string       `json:"regusr" gorm:"column:regr"`                              // 등록자
	Moddt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                            // 수정일
	Modifr         string       `json:"modusr" gorm:"column:modifr"`                            // 수정자
}

// TableName : sscrp_plan_basc_info
func (SscrpPlanBascInfo) TableName() string {
	return "sscrp_plan_basc_info"
}

// SscrpPlan : 구독플랜
type SscrpPlan struct {
	SscrpPlanRegId string       `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	CartRegId      string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                           //카르텔등록ID
	SscrpPlanNo    string       `json:"subscrp_plan_number" gorm:"column:sscrp_plan_no"`                  //구독플랜번호
	SscrpPlanNm    string       `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`                    //구독플랜명
	SscrpPlanDestn string       `json:"subscrp_plan_desctn" gorm:"column:sscrp_plan_destn"`               //구독플랜설명
	SscrpPlanLvl   int64        `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`                  //구독플랜레벨
	SscrpPlanStCd  string       `json:"subscrp_plan_state_code" gorm:"column:sscrp_plan_st_cd"`           //구독플랜상태코드
	SscrpMmsCnt    int64        `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`                 //구독개월수
	SscrpAmt       int64        `json:"subscrp_amount" gorm:"column:sscrp_amt"`                           //구독금액
	Regdt          time.Time    `json:"registdate" gorm:"column:regdt"`                                   // 등록일
	Regr           string       `json:"regusr" gorm:"column:regr"`                                        // 등록자
	Moddt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                                      // 수정일
	Modifr         string       `json:"modusr" gorm:"column:modifr"`                                      // 수정자
}

// TableName : sscrp_plan
func (SscrpPlan) TableName() string {
	return "sscrp_plan"
}

// SscrpPlanImg : 구독플랜이미지
type SscrpPlanImg struct {
	SscrpPlanRegId string       `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	ImgResolCd     string       `json:"img_resolu_code" gorm:"primary_key; column:img_resol_cd"`          //이미지해상도코드
	ImgPhycPath    string       `json:"img_physl_path" gorm:"column:img_phyc_path"`                       //이미지물리경로
	ImgLogicPath   string       `json:"img_logic_path" gorm:"column:img_logic_path"`                      //이미지논리경로
	Regdt          time.Time    `json:"registdate" gorm:"column:regdt"`                                   // 등록일
	Regr           string       `json:"regusr" gorm:"column:regr"`                                        // 등록자
	Moddt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                                      // 수정일
	Modifr         string       `json:"modusr" gorm:"column:modifr"`                                      // 수정자
}

// TableName : sscrp_plan_img
func (SscrpPlanImg) TableName() string {
	return "sscrp_plan_img"
}

// SscrpPlanChgPtcl : 구독플랜변경내역
type SscrpPlanChgPtcl struct {
	Chgdt          time.Time    `json:"chgdate" gorm:"primary_key; column:chgdt"`                         //변경일
	SscrpPlanRegId string       `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	CartRegId      string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                           //카르텔등록ID
	SscrpPlanNo    string       `json:"subscrp_plan_number" gorm:"column:sscrp_plan_no"`                  //구독플랜번호
	SscrpPlanNm    string       `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`                    //구독플랜명
	SscrpPlanDestn string       `json:"subscrp_plan_desctn" gorm:"column:sscrp_plan_destn"`               //구독플랜설명
	SscrpPlanLvl   int64        `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`                  //구독플랜레벨
	SscrpPlanStCd  string       `json:"subscrp_plan_state_code" gorm:"column:sscrp_plan_st_cd"`           //구독플랜상태코드
	SscrpMmsCnt    int64        `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`                 //구독개월수
	SscrpAmt       int64        `json:"subscrp_amount" gorm:"column:sscrp_amt"`                           //구독금액
	SscrpAmtVat    int64        `json:"subscrp_amount_vat" gorm:"column:sscrp_amt_vat"`                   //구독금액VAT
	Regdt          time.Time    `json:"registdate" gorm:"column:regdt"`                                   // 등록일
	Regr           string       `json:"regusr" gorm:"column:regr"`                                        // 등록자
	Moddt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                                      // 수정일
	Modifr         string       `json:"modusr" gorm:"column:modifr"`                                      // 수정자
}

// TableName : sscrp_plan_chg_ptcl
func (SscrpPlanChgPtcl) TableName() string {
	return "sscrp_plan_chg_ptcl"
}

// PostSscrpPlan : 게시물구독플랜
type PostSscrpPlan struct {
	CartPostRegId  string    `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"`    //카르텔게시물등록ID
	SscrpPlanRegId string    `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	Regdt          time.Time `json:"registdate" gorm:"column:regdt"`                                   //등록일
	Regr           string    `json:"regusr" gorm:"column:regr"`                                        //등록자
}

// TableName : post_sscrp_plan
func (PostSscrpPlan) TableName() string {
	return "post_sscrp_plan"
}

// MmbSscrpPlan : 회원구독플랜
type MmbSscrpPlan struct {
	MmbRegId       string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`              //회원등록ID
	SscrpPlanRegId string       `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	MmbSscrpStCd   string       `json:"member_subscrp_state_code" gorm:"column:mmb_sscrp_st_cd"`          //회원구독상태코드
	Strdt          time.Time    `json:"startdt" gorm:"column:strdt"`                                      //시작일
	Enddt          time.Time    `json:"enddate" gorm:"column:enddt"`                                      //종료일
	SscrpPlanChgCd string       `json:"subscrp_plan_chg_code" gorm:"column:sscrp_plan_chg_cd"`            //구독플랜변경코드
	Regdt          time.Time    `json:"registdate" gorm:"column:regdt"`                                   //등록일
	Regr           string       `json:"regusr" gorm:"column:regr"`                                        //등록자
	Moddt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                                      // 수정일
	Modifr         string       `json:"modusr" gorm:"column:modifr"`                                      // 수정자
}

// TableName : mmb_sscrp_plan
func (MmbSscrpPlan) TableName() string {
	return "mmb_sscrp_plan"
}

// MmbSscrpPlanChgHist : 회원구독플랜변경이력
type MmbSscrpPlanChgHist struct {
	Chgdt          time.Time    `json:"chgdate" gorm:"primary_key; column:chgdt"`                         //변경일
	MmbRegId       string       `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`              //회원등록ID
	SscrpPlanRegId string       `json:"subscrp_plan_reg_id" gorm:"primary_key; column:sscrp_plan_reg_id"` //구독플랜등록ID
	MmbSscrpStCd   string       `json:"member_subscrp_state_code" gorm:"column:mmb_sscrp_st_cd"`          //회원구독상태코드
	Strdt          time.Time    `json:"startdt" gorm:"column:strdt"`                                      //시작일
	Enddt          time.Time    `json:"enddate" gorm:"column:enddt"`                                      //종료일
	SscrpPlanChgCd string       `json:"subscrp_plan_chg_code" gorm:"column:sscrp_plan_chg_cd"`            //구독플랜변경코드
	SscrpPlanNo    string       `json:"subscrp_plan_number" gorm:"column:sscrp_plan_no"`                  //구독플랜번호
	SscrpPlanNm    string       `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`                    //구독플랜명
	SscrpPlanLvl   int64        `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`                  //구독플랜레벨
	SscrpMmsCnt    int64        `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`                 //구독개월수
	SscrpAmt       int64        `json:"subscrp_amount" gorm:"column:sscrp_amt"`                           //구독금액
	Regdt          time.Time    `json:"registdate" gorm:"column:regdt"`                                   //등록일
	Regr           string       `json:"regusr" gorm:"column:regr"`                                        //등록자
	Moddt          sql.NullTime `json:"moddate" gorm:"column:moddt"`                                      // 수정일
	Modifr         string       `json:"modusr" gorm:"column:modifr"`                                      // 수정자
}

// TableName : mmb_sscrp_plan_chg_hist
func (MmbSscrpPlanChgHist) TableName() string {
	return "mmb_sscrp_plan_chg_hist"
}

// SscrpPlanPmtCalc : 구독플랜결제계산
type SscrpPlanPmtCalc struct {
	SscrpPmtRegId   string    `json:"subscrp_payment_reg_id" gorm:"primary_key; column:sscrp_pmt_reg_id"` //구독결제등록ID
	RegSeq          int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                         //등록SEQ
	SscrpPlanRegId  string    `json:"subscrp_plan_reg_id" gorm:"column:sscrp_plan_reg_id"`                //구독플랜등록ID
	SscrpAmt        int64     `json:"subscrp_amount" gorm:"column:sscrp_amt"`                             //구독금액
	SscrpdtCnt      int64     `json:"subscrpdate_count" gorm:"column:sscrpdt_cnt"`                        //구독일수
	OpdycAmt        int64     `json:"opdaycalc_amount" gorm:"column:opdyc_amt"`                           //일할금액
	RematSscrpdtCnt int64     `json:"remant_subscrpdate_count" gorm:"column:remat_sscrpdt_cnt"`           //남은구독일수
	RematSscrpAmt   int64     `json:"remant_subscrp_amount" gorm:"column:remat_sscrp_amt"`                //남은구독금액
	SscrpPmtAmt     int64     `json:"subscrp_payment_amount" gorm:"column:sscrp_pmt_amt"`                 //구독결제금액
	Regdt           time.Time `json:"registdate" gorm:"column:regdt"`                                     //등록일
	Regr            string    `json:"regusr" gorm:"column:regr"`                                          //등록자
}

// TableName : sscrp_plan_pmt_calc
func (SscrpPlanPmtCalc) TableName() string {
	return "sscrp_plan_pmt_calc"
}

// SscrpPmtDc : 구독결제할인
type SscrpPmtDc struct {
	SscrpPmtRegId string    `json:"subscrp_payment_reg_id" gorm:"primary_key; column:sscrp_pmt_reg_id"` //구독결제등록ID
	RegSeq        int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                         //등록SEQ
	DcDvCd        string    `json:"dc_div_code" gorm:"column:dc_dv_cd"`                                 //할인구분코드
	DcMthdCd      string    `json:"dc_method_code" gorm:"column:dc_mthd_cd"`                            //할인방식코드
	DcTgtAmt      string    `json:"dc_target_amount" gorm:"column:dc_tgt_amt"`                          //할인대상금액
	CotrtDcrt     string    `json:"conttrate_dicntrate" gorm:"column:cotrt_dcrt"`                       //정율할인율
	FltrtDcAmt    string    `json:"flatrate_dc_amount" gorm:"column:fltrt_dc_amt"`                      //정액할인금액
	DcAmt         string    `json:"dc_amount" gorm:"column:dc_amt"`                                     //할인금액
	Regdt         time.Time `json:"registdate" gorm:"column:regdt"`                                     //등록일
	Regr          string    `json:"regusr" gorm:"column:regr"`                                          //등록자
}

// TableName : sscrp_pmt_dc
func (SscrpPmtDc) TableName() string {
	return "sscrp_pmt_dc"
}

// SscrpPmtInfo : 구독결제정보
type SscrpPmtInfo struct {
	SscrpPmtRegId         string          `json:"subscrp_payment_reg_id" gorm:"primary_key; column:sscrp_pmt_reg_id"`        //구독결제등록ID
	MmbRegId              string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                    //회원등록ID
	SscrpPlanChgCd        string          `json:"subscrp_plan_chg_code" gorm:"column:sscrp_plan_chg_cd"`                     //구독플랜변경코드
	SscrpPlanRegId        string          `json:"subscrp_plan_reg_id" gorm:"column:sscrp_plan_reg_id"`                       //구독플랜등록ID
	SscrpPlanNm           string          `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`                             //구독플랜명
	SscrpPlanLvl          int64           `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`                           //구독플랜레벨
	SscrpMmsCnt           int64           `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`                          //구독개월수
	SscrpAmt              int64           `json:"subscrp_amount" gorm:"column:sscrp_amt"`                                    //구독금액
	SscrpStrdt            time.Time       `json:"subscrp_startdt" gorm:"column:sscrp_strdt"`                                 //구독시작일
	SscrpEnddt            time.Time       `json:"subscrp_enddate" gorm:"column:sscrp_enddt"`                                 //구독종료일
	PmtTypCd              string          `json:"payment_type_code" gorm:"column:pmt_typ_cd"`                                //결제유형코드
	PmtNo                 string          `json:"payment_number" gorm:"column:pmt_no"`                                       //결제번호
	Pmtdt                 time.Time       `json:"pmtdate" gorm:"column:pmtdt"`                                               //결제일
	PmtStCd               string          `json:"payment_state_code" gorm:"column:pmt_st_cd"`                                //결제상태코드
	SscrpPlanPmtMetdRegId string          `json:"subscrp_plan_payment_mthd_reg_id" gorm:"column:sscrp_plan_pmt_metd_reg_id"` //구독플랜결제수단등록ID
	BlkchnDvCd            string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                            //블록체인구분코드
	CoinTknCd             string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                                 //코인토큰코드
	CoinQnt               decimal.Decimal `json:"coin_quantity" gorm:"column:coin_qnt"`                                      //코인수량
	PmtMetdRegId          string          `json:"payment_mthd_reg_id" gorm:"column:pmt_metd_reg_id"`                         //결제수단등록ID
	LegtPmtApvNo          string          `json:"leglter_payment_approval_number" gorm:"column:legt_pmt_apv_no"`             //법정화폐결제승인번호
	ItlmMmsCnt            int64           `json:"installment_months_count" gorm:"column:itlm_mms_cnt"`                       //할부개월수
	LegtTrsnNo            string          `json:"leglter_transaction_number" gorm:"column:legt_trsn_no"`                     //법정화폐트랜잭션번호
	PgTrscNo              string          `json:"pg_transaction_number" gorm:"column:pg_trsc_no"`                            //PG거래번호
	PgOrdrNo              string          `json:"pg_order_number" gorm:"column:pg_ordr_no"`                                  //PG주문번호
	PmtCancldt            time.Time       `json:"payment_canceldate" gorm:"column:pmt_cancldt"`                              //결제취소일
	LegtCanTrsnNo         string          `json:"leglter_ccl_transaction_number" gorm:"column:legt_can_trsn_no"`             //법정화폐취소트랜잭션번호
	SllCoinMrkpAmt        decimal.Decimal `json:"sell_coin_markp_amount" gorm:"column:sll_coin_mrkp_amt"`                    //매도코인시세금액
	SllPmtAmt             decimal.Decimal `json:"sell_payment_amount" gorm:"column:sll_pmt_amt"`                             //매도결제금액
	SllKy                 string          `json:"sell_key" gorm:"column:sll_ky"`                                             //매도키
	SllStCd               string          `json:"sell_state_code" gorm:"column:sll_st_cd"`                                   //매도상태코드
	PintUseId             string          `json:"point_use_id" gorm:"column:pint_use_id"`                                    //포인트사용ID
	PmtPint               int64           `json:"payment_point" gorm:"column:pmt_pint"`                                      //결제포인트
	PmtAmt                int64           `json:"payment_amount" gorm:"column:pmt_amt"`                                      //결제금액
	TotDcAmt              int64           `json:"tot_dc_amount" gorm:"column:tot_dc_amt"`                                    //총할인금액
	DcApclPmtAmt          int64           `json:"dc_apply_payment_amount" gorm:"column:dc_apcl_pmt_amt"`                     //할인적용결제금액
	DcApclPmtAmtAdtx      int64           `json:"dc_apply_payment_amount_additional tax" gorm:"column:dc_apcl_pmt_amt_adtx"` //할인적용결제금액부가세
	LstPmtAmt             int64           `json:"last_payment_amount" gorm:"column:lst_pmt_amt"`                             //최종결제금액
	SttlPmtAmt            decimal.Decimal `json:"settle_payment_amount" gorm:"column:sttl_pmt_amt"`                          //정산결제금액
	SscrpPlanCommRt       decimal.Decimal `json:"subscrp_plan_commis_rate" gorm:"column:sscrp_plan_comm_rt"`                 //구독플랜수수료율
	SysSttlAmt            decimal.Decimal `json:"system_settle_amount" gorm:"column:sys_sttl_amt"`                           //시스템정산금액
	CartSttlAmt           decimal.Decimal `json:"cartl_settle_amount" gorm:"column:cart_sttl_amt"`                           //카르텔정산금액
}

// TableName : sscrp_pmt_info
func (SscrpPmtInfo) TableName() string {
	return "sscrp_pmt_info"
}

// SttlSscrpPmtInfo : 정산구독결제정보
type SttlSscrpPmtInfo struct {
	SscrpPmtRegId         string          `json:"subscrp_payment_reg_id" gorm:"primary_key; column:sscrp_pmt_reg_id"`        //구독결제등록ID
	MmbRegId              string          `json:"member_reg_id" gorm:"column:mmb_reg_id"`                                    //회원등록ID
	SscrpPlanRegId        string          `json:"subscrp_plan_reg_id" gorm:"column:sscrp_plan_reg_id"`                       //구독플랜등록ID
	SscrpPlanNm           string          `json:"subscrp_plan_name" gorm:"column:sscrp_plan_nm"`                             //구독플랜명
	SscrpPlanLvl          int64           `json:"subscrp_plan_level" gorm:"column:sscrp_plan_lvl"`                           //구독플랜레벨
	SscrpMmsCnt           int64           `json:"subscrp_months_count" gorm:"column:sscrp_mms_cnt"`                          //구독개월수
	SscrpAmt              int64           `json:"subscrp_amount" gorm:"column:sscrp_amt"`                                    //구독금액
	SscrpStrdt            time.Time       `json:"subscrp_startdt" gorm:"column:sscrp_strdt"`                                 //구독시작일
	SscrpEnddt            time.Time       `json:"subscrp_enddate" gorm:"column:sscrp_enddt"`                                 //구독종료일
	PmtTypCd              string          `json:"payment_type_code" gorm:"column:pmt_typ_cd"`                                //결제유형코드
	PmtNo                 string          `json:"payment_number" gorm:"column:pmt_no"`                                       //결제번호
	Pmtdt                 time.Time       `json:"pmtdate" gorm:"column:pmtdt"`                                               //결제일
	PmtStCd               string          `json:"payment_state_code" gorm:"column:pmt_st_cd"`                                //결제상태코드
	SscrpPlanPmtMetdRegId string          `json:"subscrp_plan_payment_mthd_reg_id" gorm:"column:sscrp_plan_pmt_metd_reg_id"` //구독플랜결제수단등록ID
	BlkchnDvCd            string          `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                            //블록체인구분코드
	CoinTknCd             string          `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                                 //코인토큰코드
	CoinQnt               decimal.Decimal `json:"coin_quantity" gorm:"column:coin_qnt"`                                      //코인수량
	PmtMetdRegId          string          `json:"payment_mthd_reg_id" gorm:"column:pmt_metd_reg_id"`                         //결제수단등록ID
	LegtPmtApvNo          string          `json:"leglter_payment_approval_number" gorm:"column:legt_pmt_apv_no"`             //법정화폐결제승인번호
	ItlmMmsCnt            int64           `json:"installment_months_count" gorm:"column:itlm_mms_cnt"`                       //할부개월수
	LegtTrsnNo            string          `json:"leglter_transaction_number" gorm:"column:legt_trsn_no"`                     //법정화폐트랜잭션번호
	PgTrscNo              string          `json:"pg_transaction_number" gorm:"column:pg_trsc_no"`                            //PG거래번호
	PgOrdrNo              string          `json:"pg_order_number" gorm:"column:pg_ordr_no"`                                  //PG주문번호
	PmtCancldt            time.Time       `json:"payment_canceldate" gorm:"column:pmt_cancldt"`                              //결제취소일
	LegtCanTrsnNo         string          `json:"leglter_ccl_transaction_number" gorm:"column:legt_can_trsn_no"`             //법정화폐취소트랜잭션번호
	SllCoinMrkpAmt        decimal.Decimal `json:"sell_coin_markp_amount" gorm:"column:sll_coin_mrkp_amt"`                    //매도코인시세금액
	SllPmtAmt             decimal.Decimal `json:"sell_payment_amount" gorm:"column:sll_pmt_amt"`                             //매도결제금액
	SllKy                 string          `json:"sell_key" gorm:"column:sll_ky"`                                             //매도키
	SllStCd               string          `json:"sell_state_code" gorm:"column:sll_st_cd"`                                   //매도상태코드
	PintUseId             string          `json:"point_use_id" gorm:"column:pint_use_id"`                                    //포인트사용ID
	PmtPint               int64           `json:"payment_point" gorm:"column:pmt_pint"`                                      //결제포인트
	PmtAmt                int64           `json:"payment_amount" gorm:"column:pmt_amt"`                                      //결제금액
	TotDcAmt              int64           `json:"tot_dc_amount" gorm:"column:tot_dc_amt"`                                    //총할인금액
	DcApclPmtAmt          int64           `json:"dc_apply_payment_amount" gorm:"column:dc_apcl_pmt_amt"`                     //할인적용결제금액
	DcApclPmtAmtAdtx      int64           `json:"dc_apply_payment_amount_additional tax" gorm:"column:dc_apcl_pmt_amt_adtx"` //할인적용결제금액부가세
	LstPmtAmt             int64           `json:"last_payment_amount" gorm:"column:lst_pmt_amt"`                             //최종결제금액
	SttlPmtAmt            decimal.Decimal `json:"settle_payment_amount" gorm:"column:sttl_pmt_amt"`                          //정산결제금액
	SscrpPlanCommRt       decimal.Decimal `json:"subscrp_plan_commis_rate" gorm:"column:sscrp_plan_comm_rt"`                 //구독플랜수수료율
	SysSttlAmt            decimal.Decimal `json:"system_settle_amount" gorm:"column:sys_sttl_amt"`                           //시스템정산금액
	CartSttlAmt           decimal.Decimal `json:"cartl_settle_amount" gorm:"column:cart_sttl_amt"`                           //카르텔정산금액
}

// TableName : sttl_sscrp_pmt_info
func (SttlSscrpPmtInfo) TableName() string {
	return "sttl_sscrp_pmt_info"
}

// SttlChgHist : 정산변경이력
type SttlChgHist struct {
	SscrpPmtRegId string       `json:"subscrp_payment_reg_id" gorm:"primary_key; column:sscrp_pmt_reg_id"` //구독결제등록ID
	HistCreDtm    time.Time    `json:"history_creation_daytime" gorm:"primary_key; column:hist_cre_dtm"`   //이력생성일시
	SttlRflcStCd  string       `json:"settle_reflection_state_code" gorm:"column:sttl_rflc_st_cd"`         //정산반영상태코드
	ChgCtt        string       `json:"chg_contents" gorm:"column:chg_ctt"`                                 //변경내용
	Regdt         time.Time    `json:"registdate" gorm:"column:regdt"`                                     // 등록일
	Regr          string       `json:"regusr" gorm:"column:regr"`                                          // 등록자
	Moddt         sql.NullTime `json:"moddate" gorm:"column:moddt"`                                        // 수정일
	Modifr        string       `json:"modusr" gorm:"column:modifr"`                                        // 수정자
}

// TableName : sttl_chg_hist
func (SttlChgHist) TableName() string {
	return "sttl_chg_hist"
}

// SscrpPlanPmtMetdBascInfo : 구독플랜결제수단기준정보
type SscrpPlanPmtMetdBascInfo struct {
	SscrpPlanPmtMetdBascRegId string       `json:"subscrp_plan_payment_mthd_basic_reg_id" gorm:"primary_key; column:sscrp_plan_pmt_metd_basc_reg_id"` //구독플랜결제수단기준등록ID
	PmtMetdNm                 string       `json:"payment_mthd_name" gorm:"column:pmt_metd_nm"`                                                       //결제수단명
	UseYn                     string       `json:"use_fg" gorm:"column:use_yn"`                                                                       //사용여부
	SscrpPlanPmtMetdNo        string       `json:"subscrp_plan_payment_mthd_number" gorm:"column:sscrp_plan_pmt_metd_no"`                             //구독플랜결제수단번호
	PmtTypCd                  string       `json:"payment_type_code" gorm:"column:pmt_typ_cd"`                                                        //결제유형코드
	BlkchnDvCd                string       `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                                                    //블록체인구분코드
	CoinTknCd                 string       `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                                                         //코인토큰코드
	SscrpPlanPmtMetdStCd      string       `json:"subscrp_plan_payment_mthd_state_code" gorm:"column:sscrp_plan_pmt_metd_st_cd"`                      //구독플랜결제수단상태코드
	Regdt                     time.Time    `json:"registdate" gorm:"column:regdt"`                                                                    // 등록일
	Regr                      string       `json:"regusr" gorm:"column:regr"`                                                                         // 등록자
	Moddt                     sql.NullTime `json:"moddate" gorm:"column:moddt"`                                                                       // 수정일
	Modifr                    string       `json:"modusr" gorm:"column:modifr"`                                                                       // 수정자
}

// TableName : sscrp_plan_pmt_metd_basc_info
func (SscrpPlanPmtMetdBascInfo) TableName() string {
	return "sscrp_plan_pmt_metd_basc_info"
}

// SscrpPlanPmtMetdSettpInfo : 구독플랜결제수단설정정보
type SscrpPlanPmtMetdSettpInfo struct {
	SscrpPlanPmtMetdRegId     string    `json:"subscrp_plan_payment_mthd_reg_id" gorm:"primary_key; column:sscrp_plan_pmt_metd_reg_id"` //구독플랜결제수단등록ID
	SscrpPlanPmtMetdBascRegId string    `json:"subscrp_plan_payment_mthd_basic_reg_id" gorm:"column:sscrp_plan_pmt_metd_basc_reg_id"`   //구독플랜결제수단기준등록ID
	CartRegId                 string    `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                                                 //카르텔등록ID
	SscrpPlanRegId            string    `json:"subscrp_plan_reg_id" gorm:"column:sscrp_plan_reg_id"`                                    //구독플랜등록ID
	Regdt                     time.Time `json:"registdate" gorm:"column:regdt"`                                                         // 등록일
	Regr                      string    `json:"regusr" gorm:"column:regr"`                                                              // 등록자
}

// TableName : sscrp_plan_pmt_metd_settp_info
func (SscrpPlanPmtMetdSettpInfo) TableName() string {
	return "sscrp_plan_pmt_metd_settp_info"
}

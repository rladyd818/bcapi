package mngssc

import "bcapi/lib/utility/page"

// SscrpPmtListReqInfo - 구독결제목록요청정보
type SscrpPmtListReqInfo struct {
	AdmnNo      string `json:"admin_number" binding:"required"`          //관리자번호
	Nick        string `json:"nickname" binding:"omitempty"`             //닉네임
	MmbNo       string `json:"member_number" binding:"omitempty"`        //회원번호
	Eml         string `json:"email" binding:"omitempty"`                //이메일
	CphoneNo    string `json:"mphone_number" binding:"omitempty"`        //휴대폰번호
	CartNm      string `json:"cartl_name" binding:"omitempty"`           //카르텔명
	PmtTypCd    string `json:"payment_type_code" binding:"omitempty"`    //결제유형코드
	PmtStCd     string `json:"payment_state_code" binding:"omitempty"`   //결제상태코드
	SscrpPlanNm string `json:"subscrp_plan_name" binding:"omitempty"`    //구독플랜명
	StrPmtAmt   int64  `json:"start_payment_amount" binding:"omitempty"` //시작결제금액
	EndPmtAmt   int64  `json:"end_payment_amount" binding:"omitempty"`   //종료결제금액
	SrchTrmDvCd string `json:"search_term_div_code" binding:"omitempty"` //검색기간구분코드
	Strdt       string `json:"startdt" binding:"omitempty"`              //시작일
	Enddt       string `json:"enddate" binding:"omitempty"`              //종료일
	PageNo      int64  `json:"page_number" binding:"required"`           //페이지번호
	Pagerecnum  int64  `json:"pagerecnum" binding:"required"`            //페이지당출력레코드수
}

// 구독결제목록회신 - 구독결제목록
type SscrpPmtList struct {
	MmbNo       string `json:"member_number"`        //회원번호
	CartNo      string `json:"cartl_number"`         //카르텔번호
	CartNm      string `json:"cartl_name"`           //카르텔명
	PlanNm      string `json:"plan_name"`            //플랜명
	Nick        string `json:"nickname"`             //닉네임
	Pmtdt       string `json:"pmtdate"`              //결제일
	PmtNo       string `json:"payment_number"`       //결제번호
	SscrpTrm    string `json:"subscrp_term"`         //구독기간
	SscrpMmsCnt int64  `json:"subscrp_months_count"` //구독개월수
	SscrpAmt    int64  `json:"subscrp_amount"`       //구독금액
	PmtAmt      int64  `json:"payment_amount"`       //결제금액
	PmtTyp      string `json:"payment_type"`         //결제유형
	PmtSt       string `json:"payment_state"`        //결제상태
}

// SscrpPmtListReply - 구독결제목록회신
type SscrpPmtListReply struct {
	SscrpPmtList []SscrpPmtList       `json:"subscrp_payment_list"` //구독결제목록
	PageInfo     *page.SimplyPageInfo `json:"page_info"`            // 페이지정보
}

// SscrpPmtInfoReq - 구독결제정보요청
type SscrpPmtInfoReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`   //관리자번호
	MmbNo  string `json:"member_number" binding:"required"`  //회원번호
	PmtNo  string `json:"payment_number" binding:"required"` //결제번호
}

// 구독결제정보회신 - 결제상세정보
type PmtDtlsInfo struct {
	CartNo         string `json:"cartl_number"`            //카르텔번호
	CartNm         string `json:"cartl_name"`              //카르텔명
	Nick           string `json:"nickname"`                //닉네임
	MmbNo          string `json:"member_number"`           //회원번호
	MmbSt          string `json:"member_state"`            //회원상태
	Pmtdt          string `json:"pmtdate"`                 //결제일
	PmtNo          string `json:"payment_number"`          //결제번호
	SscrpTrm       string `json:"subscrp_term"`            //구독기간
	SscrpPlanNm    string `json:"subscrp_plan_name"`       //구독플랜명
	SscrpMmsCnt    int64  `json:"subscrp_months_count"`    //구독개월수
	PmtTyp         string `json:"payment_type"`            //결제유형
	SscrpPlanChgDv string `json:"subscrp_plan_chg_div"`    //구독플랜변경구분
	PmtSt          string `json:"payment_state"`           //결제상태
	PmtAmt         int64  `json:"payment_amount"`          //결제금액
	TotDcAmt       int64  `json:"tot_dc_amount"`           //총할인금액
	DcAfPmtAmt     int64  `json:"dc_after_payment_amount"` //할인후결제금액
	Vat            int64  `json:"vat"`                     //vat
	LstPmtAmt      int64  `json:"last_payment_amount"`     //최종결제금액
	SttlPmtAmt     string `json:"settle_payment_amount"`   //정산결제금액
	PmtCancldt     string `json:"payment_canceldate"`      //결제취소일
	PmtCanRsn      string `json:"payment_ccl_reason"`      //결제취소사유
}

// 구독결제정보회신 - 결제할인정보
type PmtDcInfo struct {
	DcDv       string `json:"dc_div"`              //할인구분
	DcMthd     string `json:"dc_method"`           //할인방식
	DcTgtAmt   int64  `json:"dc_target_amount"`    //할인대상금액
	CotrtDcrt  string `json:"conttrate_dicntrate"` //정율할인율
	CotrtDcAmt int64  `json:"conttrate_dc_amount"` //정율할인금액
	FltrtDcAmt int64  `json:"flatrate_dc_amount"`  //정액할인금액
	Regdt      string `json:"registdate"`          //등록일
	TotDcAmt   int64  `json:"tot_dc_amount"`       //총할인금액
}

// 구독결제정보회신 - 결제계산정보
type PmtCalcInfo struct {
	SscrpPlanNm     string `json:"subscrp_plan_name"`        //구독플랜명
	SscrpAmt        int64  `json:"subscrp_amount"`           //구독금액
	SscrpdtCnt      int64  `json:"subscrpdate_count"`        //구독일수
	OpdycAmt        string `json:"opdaycalc_amount"`         //일할금액
	RematSscrpdtCnt int64  `json:"remant_subscrpdate_count"` //남은구독일수
	RematSscrpAmt   int64  `json:"remant_subscrp_amount"`    //남은구독금액
	SscrpPmtAmt     int64  `json:"subscrp_payment_amount"`   //구독결제금액
	Regdt           string `json:"registdate"`               //등록일
}

// 구독결제정보회신 - 코인결제정보
type CoinPmtInfo struct {
	BlkchnDvCd  string `json:"blockchain_div_code"` //블록체인구분코드
	CoinTknCd   string `json:"coin_token_code"`     //코인토큰코드
	CoinQnt     string `json:"coin_quantity"`       //코인수량
	SllCoinMrkp string `json:"sell_coin_markp"`     //매도코인시세
	SllPmtAmt   string `json:"sell_payment_amount"` //매도결제금액
	SllKy       string `json:"sell_key"`            //매도키
	SllSt       string `json:"sell_state"`          //매도상태
}

// 구독결제정보회신 - 코인결제지갑거래정보
type CoinPmtWltTrscInfo struct {
	WltTrscNo string `json:"wallet_transaction_number"` //지갑거래번호
	BlkchnDv  string `json:"blockchain_div"`            //블록체인구분
	CoinTknNm string `json:"coin_token_name"`           //코인토큰명
	Trmsdt    string `json:"tranmsndt"`                 //전송일
	WltNm     string `json:"wallet_name"`               //지갑명
	WltSt     string `json:"wallet_state"`              //지갑상태
	WltAddr   string `json:"wallet_address"`            //지갑주소
	WltTrscDv string `json:"wallet_transaction_div"`    //지갑거래구분
	TrscSt    string `json:"transaction_state"`         //거래상태
	CoinQnt   string `json:"coin_quantity"`             //코인수량
}

// 구독결제정보회신 - 법정화폐결제정보
type LegtPmtInfo struct {
	PmtMetdNo    string `json:"payment_mthd_number"`      //결제수단번호
	PmtMetdDv    string `json:"payment_mthd_div"`         //결제수단구분
	PmtMetdNm    string `json:"payment_mthd_name"`        //결제수단명
	PmtMetdRegNo string `json:"payment_mthd_reg_number"`  //결제수단등록번호
	PmtApvNo     string `json:"payment_approval_number"`  //결제승인번호
	ItlmMmsCnt   int64  `json:"installment_months_count"` //할부개월수
	TxNo         string `json:"trx_number"`               //Tx번호
	PgTrscNo     string `json:"pg_transaction_number"`    //PG거래번호
	PgOrdrNo     string `json:"pg_order_number"`          //PG주문번호
	PmtCancldt   string `json:"payment_canceldate"`       //결제취소일
	PmtCanTxNo   string `json:"payment_ccl_trx_number"`   //결제취소Tx번호
}

// 구독결제정보회신 - 포인트결제정보
type PintPmtInfo struct {
	PintNm     string `json:"point_name"`                // 포인트명
	PmtPint    int64  `json:"payment_point"`             // 결제포인트
	LegtCvsAmt int64  `json:"leglter_conversion_amount"` // 법정화폐환산금액
}

// 구독결제정보회신 - 코인결제취소지갑거래정보
type CoinPmtCanWltTrscInfo struct {
	WltTrscNo  int64  `json:"wallet_transaction_number"` //지갑거래번호
	BlkchnDvCd string `json:"blockchain_div_code"`       //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code"`           //코인토큰코드
	Trmsdt     string `json:"tranmsndt"`                 //전송일
	WltNmSt    string `json:"wallet_name_state"`         //지갑명상태
	WltAddr    string `json:"wallet_address"`            //지갑주소
	WltTrscDv  string `json:"wallet_transaction_div"`    //지갑거래구분
	TrscSt     string `json:"transaction_state"`         //거래상태
	CoinQnt    string `json:"coin_quantity"`             //코인수량
}

// 구독결제정보회신 - 포인트결제취소적립정보
type PintPmtCanAcmlInfo struct {
	AcmlNo   string `json:"accumulate_number"` //적립번호
	AcmlTyp  string `json:"accumulate_type"`   //적립유형
	Acmldt   string `json:"accumulatedate"`    //적립일
	AcmlPint int64  `json:"accumulate_point"`  //적립포인트
	AcmlSt   string `json:"accumulate_state"`  //적립상태
	RelnKy   string `json:"relation_key"`      //관련키
}

// SscrpPmtInfoReply - 구독결제정보회신
type SscrpPmtInfoReply struct {
	PmtDtlsInfo           PmtDtlsInfo           `json:"payment_detil_info"`                       //결제상세정보
	PmtDcInfo             PmtDcInfo             `json:"payment_dc_info"`                          //결제할인정보
	PmtCalcInfo           []PmtCalcInfo         `json:"payment_calculation_info"`                 //결제계산정보
	CoinPmtInfo           CoinPmtInfo           `json:"coin_payment_info"`                        //코인결제정보
	CoinPmtWltTrscInfo    CoinPmtWltTrscInfo    `json:"coin_payment_wallet_transaction_info"`     //코인결제지갑거래정보
	LegtPmtInfo           LegtPmtInfo           `json:"leglter_payment_info"`                     //법정화폐결제정보
	PintPmtInfo           PintPmtInfo           `json:"point_payment_info"`                       //포인트결제정보
	CoinPmtCanWltTrscInfo CoinPmtCanWltTrscInfo `json:"coin_payment_ccl_wallet_transaction_info"` //코인결제취소지갑거래정보
	PintPmtCanAcmlInfo    PintPmtCanAcmlInfo    `json:"point_payment_ccl_accumulate_info"`        //포인트결제취소적립정보
}

// SscrpPmtCanReqInfo - 구독결제취소요청정보
type SscrpPmtCanReqInfo struct {
	AdmnNo    string `json:"admin_number" binding:"required"`       //관리자번호
	MmbNo     string `json:"member_number" binding:"required"`      //회원번호
	CartNo    string `json:"cartl_number" binding:"required"`       //카르텔번호
	PmtNo     string `json:"payment_number" binding:"required"`     //결제번호
	PmtCanRsn string `json:"payment_ccl_reason" binding:"required"` //결제취소사유
}

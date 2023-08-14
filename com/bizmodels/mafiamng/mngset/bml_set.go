package mngset

import "bcapi/lib/utility/page"

// SscrpRcvApcListReq 구독입금신청목록요청
type SscrpRcvApcListReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                 //관리자번호
	Nick           string `json:"nickname" binding:"omitempty"`                    //닉네임
	MmbNo          string `json:"member_number" binding:"omitempty"`               //회원번호
	Eml            string `json:"email" binding:"omitempty"`                       //이메일
	CphoneNo       string `json:"mphone_number" binding:"omitempty"`               //휴대폰번호
	CartNm         string `json:"cartl_name" binding:"omitempty"`                  //카르텔명
	StrRcvApcAmt   int64  `json:"start_receive_applct_amount" binding:"omitempty"` //시작입금신청금액
	EndRcvApcAmt   int64  `json:"end_receive_applct_amount" binding:"omitempty"`   //종료입금신청금액
	StrRcvAmt      int64  `json:"start_receive_amount" binding:"omitempty"`        //시작입금금액
	EndRcvAmt      int64  `json:"end_receive_amount" binding:"omitempty"`          //종료입금금액
	RcvStCd        string `json:"receive_state_code" binding:"omitempty"`          //입금상태코드
	RcvDaySrchDvCd string `json:"receive_day_search_div_code" binding:"omitempty"` //입금일검색구분코드
	Strdt          string `json:"startdt" binding:"omitempty"`                     //시작일
	Enddt          string `json:"enddate" binding:"omitempty"`                     //종료일
	PageNo         int64  `json:"page_number" binding:"required"`                  //페이지번호
	Pagerecnum     int64  `json:"pagerecnum" binding:"required"`                   //페이지당출력레코드수                 //페이지당출력레코드수페이지당출력레코드수
}

// 구독입금신청목록회신 - 구독입금신청목록
type SscrpRcvApcList struct {
	RcvApcNo      string `json:"receive_applct_number"`           //입금신청번호
	CartNm        string `json:"cartl_name"`                      //카르텔명
	RcvApcdt      string `json:"receive_applctdate"`              //입금신청일
	Nick          string `json:"nickname"`                        //닉네임
	RcvSt         string `json:"receive_state"`                   //입금상태
	UsttlPmtAmt   int64  `json:"unsettle_payment_amount"`         //미정산결제금액
	SttlApcPmtAmt int64  `json:"settle_applct_payment_amount"`    //정산신청결제금액
	RcvSchePmtAmt int64  `json:"receive_schedule_payment_amount"` //입금예정금액
	RcvCpldt      string `json:"receive_compdt"`                  //입금완료일
	RcvAmt        int64  `json:"receive_amount"`                  //입금금액
}

// SscrpRcvApcListReply 구독입금신청목록회신
type SscrpRcvApcListReply struct {
	SscrpRcvApcList []SscrpRcvApcList    `json:"subscrp_receive_applct_list"` //구독입금신청목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                   // 페이지정보
}

// SscrpRcvApcDtlsReq 구독입금신청상세요청
type SscrpRcvApcDtlsReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`          //관리자번호
	RcvApcNo string `json:"receive_applct_number" binding:"required"` //입금신청번호
}

// SscrpRcvApcDtlsRepl 구독입금신청상세회신
type SscrpRcvApcDtlsReply struct {
	RcvApcNo             string `json:"receive_applct_number"`                    //입금신청번호
	CartNm               string `json:"cartl_name"`                               //카르텔명
	RcvStCd              string `json:"receive_state_code"`                       //입금상태코드
	RcvApcdt             string `json:"receive_applctdate"`                       //입금신청일
	Nick                 string `json:"nickname"`                                 //닉네임
	MmbNo                string `json:"member_number"`                            //회원번호
	Eml                  string `json:"email"`                                    //이메일
	CphoneNo             string `json:"mphone_number"`                            //휴대폰번호
	TotPmtAmt            int64  `json:"tot_payment_amount"`                       //총결제금액
	TotSttlPmtAmt        int64  `json:"tot_settle_payment_amount"`                //총정산결제금액
	SttlSchePmtAmt       int64  `json:"settle_schedule_payment_amount"`           //정산예정결제금액
	UsttlPmtAmt          int64  `json:"unsettle_payment_amount"`                  //미정산결제금액
	ApcdtBascUsttlPmtAmt int64  `json:"applctdate_basic_unsettle_payment_amount"` //신청일기준미정산결제금액
	SttlApcPmtAmt        int64  `json:"settle_applct_payment_amount"`             //정산신청결제금액
	PlanCommRt           string `json:"plan_commis_rate"`                         //플랜수수료율
	PlanComm             int64  `json:"plan_commis"`                              //플랜수수료
	VatRt                string `json:"vat_rate"`                                 //부가가치세율
	Vat                  int64  `json:"vat"`                                      //부가가치세
	RcvComm              int64  `json:"receive_commis"`                           //입금수수료
	RcvScheAmt           int64  `json:"receive_schedule_amount"`                  //입금예정금액
	RcvCpldt             string `json:"receive_compdt"`                           //입금완료일
	RcvAmt               int64  `json:"receive_amount"`                           //입금금액
	Finco                string `json:"finaccom"`                                 //금융사
	RcvAcctNo            string `json:"receive_accnt_number"`                     //입금계좌번호
	RcptrNm              string `json:"receipter_name"`                           //입금인명
	RcvRejdt             string `json:"receive_rjjectdate"`                       //입금거부일
	RcvRejRsn            string `json:"receive_rjt_reason"`                       //입금거부사유
}

// SscrpRcvApcSaveReqInfo 구독입금신청저장요청정보
type SscrpRcvApcSaveReqInfo struct {
	AdmnNo   string `json:"admin_number" binding:"required"`          //관리자번호
	RcvApcNo string `json:"receive_applct_number" binding:"required"` //입금신청번호
	RcvStCd  string `json:"receive_state_code" binding:"required"`    //입금상태코드
}

// SscrpRcvCpltProcReqInfo 구독입금완료처리요청정보
type SscrpRcvCpltProcReqInfo struct {
	AdmnNo   string `json:"admin_number" binding:"required"`          //관리자번호
	RcvApcNo string `json:"receive_applct_number" binding:"required"` //입금신청번호
}

// SscrpRcvRejProcReqInfo 구독입금거부처리요청정보
type SscrpRcvRejProcReqInfo struct {
	AdmnNo    string `json:"admin_number" binding:"required"`          //관리자번호
	RcvApcNo  string `json:"receive_applct_number" binding:"required"` //입금신청번호
	RcvRejRsn string `json:"receive_rjt_reason" binding:"omitempty"`   //입금거부사유
}

// SscrpRcvApcDBInfo - 구독임급완료DB정보
type SscrpRcvApcDBInfo struct {
	CartRegId     string //카르텔등록ID
	RcvStCd       string //입금상태코드
	SttlApcPmtAmt int64  //정산신청결제금액
	RcvScheAmt    int64  //입금예정금액
}

// SposRcvApcListReq 후원입금신청목록요청
type SposRcvApcListReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                   //관리자번호
	Nick           string `json:"nickname" binding:"omitempty"`                      //닉네임
	MmbNo          string `json:"member_number" binding:"omitempty"`                 //회원번호
	Eml            string `json:"email" binding:"omitempty"`                         //이메일
	CphoneNo       string `json:"mphone_number" binding:"omitempty"`                 //휴대폰번호
	CartNm         string `json:"cartl_name" binding:"omitempty"`                    //카르텔명
	RcvStCd        string `json:"receive_state_code" binding:"omitempty"`            //입금상태코드
	RcvDaySrchDvCd string `json:"receive_day_search_div_code" binding:"omitempty"`   //입금일검색구분코드
	Strdt          string `json:"startdt" binding:"omitempty"`                       //시작일
	Enddt          string `json:"enddate" binding:"omitempty"`                       //종료일
	StrRcvApcPint  int64  `json:"start_receive_applct_point" binding:"omitempty"`    //시작입금신청포인트
	EndRcvApcPint  int64  `json:"end_receive_applct_point" binding:"omitempty"`      //종료입금신청포인트
	StrPintCvsAmt  int64  `json:"start_point_conversion_amount" binding:"omitempty"` //시작포인트환산금액
	EndPintCvsAmt  int64  `json:"end_point_conversion_amount" binding:"omitempty"`   //종료포인트환산금액
	StrRcvAmt      int64  `json:"start_receive_amount" binding:"omitempty"`          //시작입금금액
	EndRcvAmt      int64  `json:"end_receive_amount" binding:"omitempty"`            //종료입금금액
	PageNo         int64  `json:"page_number" binding:"required"`                    //페이지번호
	Pagerecnum     int64  `json:"pagerecnum" binding:"required"`                     //페이지당출력레코드수
}

// 후원입금신청목록회신 - 후원입금신청목록
type SposRcvApcList struct {
	RcvApcNo      string `json:"receive_applct_number"`           //입금신청번호
	CartNm        string `json:"cartl_name"`                      //카르텔명
	RcvApcdt      string `json:"receive_applctdate"`              //입금신청일
	Nick          string `json:"nickname"`                        //닉네임
	RcvSt         string `json:"receive_state"`                   //입금상태
	UsttlPmtAmt   int64  `json:"unsettle_payment_amount"`         //미정산결제금액
	SttlApcPmtAmt int64  `json:"settle_applct_payment_amount"`    //정산신청결제금액
	RcvSchePmtAmt int64  `json:"receive_schedule_payment_amount"` //입금예정결제금액
	RcvCpldt      string `json:"receive_compdt"`                  //입금완료일
	RcvAmt        int64  `json:"receive_amount"`                  //입금금액
}

// SposRcvApcListReply 후원입금신청목록회신
type SposRcvApcListReply struct {
	SscrpRcvApcList []SscrpRcvApcList    `json:"subscrp_receive_applct_list"` //구독입금신청목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                   // 페이지정보
}

// SposRcvApcDtlsReq 후원입금신청상세요청
type SposRcvApcDtlsReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`          //관리자번호
	RcvApcNo string `json:"receive_applct_number" binding:"required"` //입금신청번호
}

// SposRcvApcDtlsRepl 후원입금신청상세회신
type SposRcvApcDtlsRepl struct {
	RcvApcNo        string `json:"receive_applct_number"`         //입금신청번호
	CartNm          string `json:"cartl_name"`                    //카르텔명
	RcvStCd         string `json:"receive_state_code"`            //입금상태코드
	RcvApcdt        string `json:"receive_applctdate"`            //입금신청일
	Nick            string `json:"nickname"`                      //닉네임
	MmbNo           string `json:"member_number"`                 //회원번호
	Eml             string `json:"email"`                         //이메일
	CphoneNo        string `json:"mphone_number"`                 //휴대폰번호
	RcvApcPint      int64  `json:"receive_applct_point"`          //입금신청포인트
	PintCvsAmt      int64  `json:"point_conversion_amount"`       //포인트환산금액
	SposCommRt      int64  `json:"spnsh_commis_rate"`             //후원수수료율
	SposComm        int64  `json:"spnsh_commis"`                  //후원수수료
	SposCommExclAmt int64  `json:"spnsh_commis_exclusion_amount"` //후원수수료제외금액
	VatRt           int64  `json:"vat_rate"`                      //부가가치세율
	Vat             string `json:"vat"`                           //부가가치세
	RcvComm         int64  `json:"receive_commis"`                //입금수수료
	RcvScheAmt      string `json:"receive_schedule_amount"`       //입금예정금액
	RcvCpldt        int64  `json:"receive_compdt"`                //입금완료일
	RcvAmt          int64  `json:"receive_amount"`                //입금금액
	Finco           int64  `json:"finaccom"`                      //금융사
	RcvAcctNo       string `json:"receive_accnt_number"`          //입금계좌번호
	RcptrNm         int64  `json:"receipter_name"`                //입금인명
	RcvRejdt        string `json:"receive_rjjectdate"`            //입금거부일
	RcvRejRsn       string `json:"receive_rjt_reason"`            //입금거부사유                       //입금거부사유
}

// SposRcvApcSaveReqInfo 후원입금신청저장요청정보
type SposRcvApcSaveReqInfo struct {
	AdmnNo   string `json:"admin_number" binding:"required"`          //관리자번호
	RcvApcNo string `json:"receive_applct_number" binding:"required"` //입금신청번호
	RcvStCd  string `json:"receive_state_code" binding:"required"`    //입금상태코드
}

// SposRcvCpltProcReqInfo 후원입금완료처리요청정보
type SposRcvCpltProcReqInfo struct {
	AdmnNo    string `json:"admin_number" binding:"required"`          //관리자번호
	RcvApcNo  string `json:"receive_applct_number" binding:"required"` //입금신청번호
	RcvRejRsn string `json:"receive_rjt_reason" binding:"omitempty"`   //입금거부사유
}

// SposRcvRejProcReqInfo 후원입금거부처리요청정보
type SposRcvRejProcReqInfo struct {
	AdmnNo    string `json:"admin_number" binding:"required"`          //관리자번호
	RcvApcNo  string `json:"receive_applct_number" binding:"required"` //입금신청번호
	RcvRejRsn string `json:"receive_rjt_reason" binding:"omitempty"`   //입금거부사유
}

// SposRcvApcDBInfo - 후원입금신청DB정보
type SposRcvApcDBInfo struct {
	CartSposRcvApcRegId string //카르텔후원입금신청등록ID
	CartRegId           string //카르텔등록ID
	MmbRegId            string //회원등록ID
	RcvStCd             string //입금상태코드
	RcvApcPint          int64  //입금신청포인트
	RcvScheAmt          int64  //입금예정금액
}

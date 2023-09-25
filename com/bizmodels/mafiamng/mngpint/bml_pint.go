package mngpint

import (
	"bcapi/lib/utility/page"
)

// PintChagPmtListReq - 포인트충전결제목록요청
type PintChagPmtListReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`          //관리자번호
	Nick        string `json:"nickname" binding:"omitempty"`             //닉네임
	MmbNo       string `json:"member_number" binding:"omitempty"`        //회원번호
	Eml         string `json:"email" binding:"omitempty"`                //이메일
	CphoneNo    string `json:"mphone_number" binding:"omitempty"`        //휴대폰번호
	PmtStCd     string `json:"payment_state_code" binding:"omitempty"`   //결제상태코드
	SrchTrmDvCd string `json:"search_term_div_code" binding:"omitempty"` //검색기간구분코드
	StrSrcdy    string `json:"start_searchday" binding:"omitempty"`      //시작검색일
	EndSrcdy    string `json:"end_searchday" binding:"omitempty"`        //종료검색일
	StrChagPint int64  `json:"start_charg_point" binding:"omitempty"`    //시작충전포인트
	EndChagPint int64  `json:"end_charg_point" binding:"omitempty"`      //종료충전포인트
	StrPmtAmt   int64  `json:"start_payment_amount" binding:"omitempty"` //시작결제금액
	EndPmtAmt   int64  `json:"end_payment_amount" binding:"omitempty"`   //종료결제금액
	PageNo      int64  `json:"page_number" binding:"required"`           //페이지번호
	Pagerecnum  int64  `json:"pagerecnum" binding:"required"`            //페이지당출력레코드수
}

// 포인트충전결제목록회신 - 포인트충전결제목록
type PintChagPmtList struct {
	MmbNo      string `json:"member_number"`        //회원번호
	Nick       string `json:"nickname"`             //닉네임
	ChagPmtNo  string `json:"charg_payment_number"` //충전결제번호
	PmtTyp     string `json:"payment_type"`         //결제유형
	PmtMetdNm  string `json:"payment_mthd_name"`    //결제수단명
	MbleOs     string `json:"mobile_opsys"`         //모바일OS
	ChagPint   int64  `json:"charg_point"`          //충전포인트
	PmtSt      string `json:"payment_state"`        //결제상태
	PmtAmt     int64  `json:"payment_amount"`       //결제금액
	PmtCpldt   string `json:"payment_compdt"`       //결제완료일
	PmtCancldt string `json:"payment_canceldate"`   //결제취소일
}

// PintChagPmtListReply - 포인트충전결제목록회신
type PintChagPmtListReply struct {
	PintChagPmtList []PintChagPmtList    `json:"charg_payment_particulars_list"` // 충전결제내역목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                      // 페이지정보
}

// PintChagPmtDtlsReq - 포인트충전결제상세요청
type PintChagPmtDtlsReq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`         //관리자번호
	ChagPmtNo string `json:"charg_payment_number" binding:"required"` //충전결제번호
	MmbNo     string `json:"member_number" binding:"required"`        //회원번호
}

// PintChagPmtDtlsReply - 포인트충전결제상세회신
type PintChagPmtDtlsReply struct {
	ChagPmtNo  string `json:"charg_payment_number"`     //충전결제번호
	Nick       string `json:"nickname"`                 //닉네임
	MmbNo      string `json:"member_number"`            //회원번호
	MmbSt      string `json:"member_state"`             //회원상태
	MbleOs     string `json:"mobile_opsys"`             //모바일os
	ChagPintNm string `json:"charg_point_name"`         //충전포인트명
	PmtTyp     string `json:"payment_type"`             //결제유형
	ItlmMmsCnt int64  `json:"installment_months_count"` //할부개월수
	ChagPint   int64  `json:"charg_point"`              //충전포인트
	PmtMetdNm  string `json:"payment_mthd_name"`        //결제수단명
	PmtSt      string `json:"payment_state"`            //결제상태
	IsdPmtSt   string `json:"inside_payment_state"`     //내부결제상태
	PmtReqdt   string `json:"payment_requestdate"`      //결제요청일
	PmtCpldt   string `json:"payment_compdt"`           //결제완료일
	PmtAmt     int64  `json:"payment_amount"`           //결제금액
	TxNo       string `json:"trx_number"`               //Tx번호
	PmtApvNo   string `json:"payment_approval_number"`  //결제승인번호
	PgTrscNo   string `json:"pg_transaction_number"`    //PG거래번호
	PgOrdrNo   string `json:"pg_order_number"`          //PG주문번호
	PmtCancldt string `json:"payment_canceldate"`       //결제취소일
	PmtCanTxNo string `json:"payment_ccl_trx_number"`   //결제취소Tx번호
	PmtCanRsn  string `json:"payment_ccl_reason"`       //결제취소사유
}

// PintChagPmtCanReqInfo - 포인트충전결제취소요청정보
type PintChagPmtCanReqInfo struct {
	AdmnNo    string `json:"admin_number" binding:"required"`         //관리자번호
	ChagPmtNo string `json:"charg_payment_number" binding:"required"` //충전결제번호
	MmbNo     string `json:"member_number" binding:"required"`        //회원번호
	PmtCanRsn string `json:"payment_ccl_reason" binding:"required"`   //결제취소사유
}

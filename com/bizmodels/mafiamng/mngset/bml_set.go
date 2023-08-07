package mngset

import "bcapi/lib/utility/page"

// SscrpRcvApcListReq 구독입금신청목록요청
type SscrpRcvApcListReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                 //관리자번호
	Nick           string `json:"nickname" binding:"omitempty"`                    //닉네임
	MmbNo          string `json:"member_number" binding:"omitempty"`               //회원번호
	Eml            string `json:"email" binding:"omitempty"`                       //이메일
	CphoneNo       string `json:"mphone_number" binding:"omitempty"`               //휴대폰번호
	StrRcvApcAmt   string `json:"start_receive_applct_amount" binding:"omitempty"` //시작입금신청금액
	EndRcvApcAmt   string `json:"end_receive_applct_amount" binding:"omitempty"`   //종료입금신청금액
	StrRcvAmt      string `json:"start_receive_amount" binding:"omitempty"`        //시작입금금액
	EndRcvAmt      string `json:"end_receive_amount" binding:"omitempty"`          //종료입금금액
	RcvStCd        string `json:"receive_state_code" binding:"omitempty"`          //입금상태코드
	RcvDaySrchDvCd string `json:"receive_day_search_div_code" binding:"omitempty"` //입금일검색구분코드
	Strdt          string `json:"startdt" binding:"omitempty"`                     //시작일
	Enddt          string `json:"enddate" binding:"omitempty"`                     //종료일
	PageNo         int64  `json:"page_number" binding:"required"`                  //페이지번호
	Pagerecnum     int64  `json:"pagerecnum" binding:"required"`                   //페이지당출력레코드수페이지당출력레코드수
}

// 구독입금신청목록회신 - 구독입금신청목록
type SscrpRcvApcList struct {
	RcvApcNo    string `json:"receive_applct_number"`   //입금신청번호
	RcvApcdt    string `json:"receive_applctdate"`      //입금신청일
	Nick        string `json:"nickname"`                //닉네임
	RcvSt       string `json:"receive_state"`           //입금상태
	SttlPosbAmt string `json:"settle_possible_amount"`  //정산가능금액
	SttlApcAmt  string `json:"settle_applct_amount"`    //정산신청금액
	RcvScheAmt  string `json:"receive_schedule_amount"` //입금예정금액
	RcvCpldt    string `json:"receive_compdt"`          //입금완료일
	RcvAmt      string `json:"receive_amount"`          //입금금액
}

// SscrpRcvApcListReply 구독입금신청목록회신
type SscrpRcvApcListReply struct {
	SscrpRcvApcList []SscrpRcvApcList    `json:"subscrp_receive_applct_list"` //구독입금신청목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                   // 페이지정보
}

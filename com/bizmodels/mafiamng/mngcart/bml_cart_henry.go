package mngcart

import "bcapi/lib/utility/page"

//// Req : W-MNG-CART-03-001	카르텔 조회
//type Req struct {
//}
//type Reply struct {
//}

// CartInqReq : W-MNG-CART-06-001	카르텔 조회
type CartInqReq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                 //관리자번호
	CartNm          string `json:"cartl_name" binding:"omitempty"`                  //카르텔명
	CartNo          string `json:"cartl_number" binding:"omitempty"`                //카르텔번호
	CartStCd        string `json:"cartl_state_code" binding:"omitempty"`            //카르텔상태코드
	MmbCntSrchStr   int64  `json:"member_count_search_start" binding:"omitempty"`   //회원수검색시작
	MmbCntSrchEnd   int64  `json:"member_count_search_end" binding:"omitempty"`     //회원수검색종료
	CartInqTrmDvCd  string `json:"cartl_inquiry_term_div_code" binding:"omitempty"` //카르텔조회기간구분코드
	InqTrmStrdt     string `json:"inquiry_term_startdt" binding:"omitempty"`        //조회기간시작일
	InqTrmEnddt     string `json:"inquiry_term_enddate" binding:"omitempty"`        //조회기간종료일
	Nick            string `json:"nickname" binding:"omitempty"`                    //닉네임
	MmbNo           string `json:"member_number" binding:"omitempty"`               //회원번호
	Eml             string `json:"email" binding:"omitempty"`                       //이메일
	CphoneNo        string `json:"mphone_number" binding:"omitempty"`               //휴대폰번호
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code" binding:"omitempty"`   //카르텔관심분야코드
	CartLvlSrchStr  int64  `json:"cartl_level_search_start" binding:"omitempty"`    //카르텔레벨검색시작
	CartLvlSrchEnd  int64  `json:"cartl_level_search_end" binding:"omitempty"`      //카르텔레벨검색종료
	NtryApvYn       string `json:"entry_approval_fg" binding:"omitempty"`           //가입승인여부
	PageNo          int64  `json:"page_number" binding:"required"`                  //페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                   //페이지당출력레코드수
}
type CartInqReply struct {
	CartList []CartListForCartInqReq `json:"cartl_list"` //카르텔목록
	PageInfo *page.SimplyPageInfo    `json:"page_info"`  //페이지정보
}
type CartListForCartInqReq struct {
	CartNm          string `json:"cartl_name"`                //카르텔명
	CartOpenMmbNm   string `json:"cartl_open_member_name"`    //카르텔개설회원명
	CartStCd        string `json:"cartl_state_code"`          //카르텔상태코드
	MmbCnt          string `json:"member_count"`              //회원수
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code"` //카르텔관심분야코드
	CartLvl         string `json:"cartl_level"`               //카르텔레벨
	NtryApvYn       string `json:"entry_approval_fg"`         //가입승인여부
	Regdt           string `json:"registdate"`                //등록일
}

// CartDtlsInfoInqReq : W-MNG-CART-06-002	카르텔 상세 정보 조회
type CartDtlsInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
}
type CartDtlsInfoInqReply struct {
	CartNo          string `json:"cartl_number"`              //카르텔번호
	CartNm          string `json:"cartl_name"`                //카르텔명
	CartOpenMmbNm   string `json:"cartl_open_member_name"`    //카르텔개설회원명
	CartStCd        string `json:"cartl_state_code"`          //카르텔상태코드
	MmbCnt          string `json:"member_count"`              //회원수
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code"` //카르텔관심분야코드
	CartLvl         string `json:"cartl_level"`               //카르텔레벨
	NtryApvYn       string `json:"entry_approval_fg"`         //가입승인여부
	CartImgUrl      string `json:"cartl_img_url"`             //카르텔이미지URL
	Moddt           string `json:"moddate"`                   //수정일
	Regdt           string `json:"registdate"`                //등록일
}

// CartDtlsInfoSaveReq : W-MNG-CART-06-003	카르텔 상세 정보 저장
type CartDtlsInfoSaveReq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`               //관리자번호
	CartNo          string `json:"cartl_number" binding:"required"`               //카르텔번호
	CartNm          string `json:"cartl_name" binding:"omitempty"`                //카르텔명
	CartStCd        string `json:"cartl_state_code" binding:"omitempty"`          //카르텔상태코드
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code" binding:"omitempty"` //카르텔관심분야코드
	NtryApvYn       string `json:"entry_approval_fg" binding:"omitempty"`         //가입승인여부
	CartImgUrl      string `json:"cartl_img_url" binding:"omitempty"`             //카르텔이미지URL
}
type CartDtlsInfoSaveReply struct {
}

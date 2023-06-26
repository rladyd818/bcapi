package mngcart

import "bcapi/lib/utility/page"

//// Req : W-MNG-CART-03-001	카르텔 조회
//type Req struct {
//}
//type Reply struct {
//}

// CartListInqReq : W-MNG-CART-06-001	카르텔 조회
type CartListInqReq struct {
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
type CartListInqReply struct {
	CartList []CartListForCartListInqReq `json:"cartl_list"` //카르텔목록
	PageInfo *page.SimplyPageInfo        `json:"page_info"`  //페이지정보
}
type CartListForCartListInqReq struct {
	CartNo          string `json:"cartl_number"`              //카르텔번호
	CartNm          string `json:"cartl_name"`                //카르텔명
	CartOpenMmbNm   string `json:"cartl_open_member_name"`    //카르텔개설회원명
	CartStNm        string `json:"cartl_state_name"`          //카르텔상태명
	MmbCnt          string `json:"member_count"`              //회원수
	CartCncrnSphrNm string `json:"cartl_concern_sphere_name"` //카르텔관심분야명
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
	CartDtlsInfo    CartDtlsInfoForCartDtlsInfoInqReq    `json:"cartl_detil_info"`        //카르텔상세정보
	CartOpenReqInfo CartOpenReqInfoForCartDtlsInfoInqReq `json:"cartl_open_request_info"` //카르텔개설요청정보
}
type CartDtlsInfoForCartDtlsInfoInqReq struct {
	CartNo          string `json:"cartl_number"`              //카르텔번호
	CartNm          string `json:"cartl_name"`                //카르텔명
	CartOpenMmbNm   string `json:"cartl_open_member_name"`    //카르텔개설회원명
	CartStCd        string `json:"cartl_state_code"`          //카르텔상태코드
	MmbCnt          int64  `json:"member_count"`              //회원수
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code"` //카르텔관심분야코드
	CartLvl         int64  `json:"cartl_level"`               //카르텔레벨
	NtryApvYn       string `json:"entry_approval_fg"`         //가입승인여부
	CartImgUrl      string `json:"cartl_img_url"`             //카르텔이미지URL
	CartWebImgUrl   string `json:"cartl_web_img_url"`         // 카르텔웹이미지URL
	CartMbleImgUrl  string `json:"cartl_mobile_img_url"`      // 카르텔모바일이미지URL
	CartProfImgUrl  string `json:"cartl_profle_img_url"`      // 카르텔프로필이미지URL
	Moddt           string `json:"moddate"`                   //수정일
	Regdt           string `json:"registdate"`                //등록일
}
type CartOpenReqInfoForCartDtlsInfoInqReq struct {
	ReqNo       string `json:"request_number"`      //요청번호
	Reqdt       string `json:"requestdate"`         //요청일
	RqsrNm      string `json:"requester_name"`      //요청자명
	CartNm      string `json:"cartl_name"`          //카르텔명
	ReqStNm     string `json:"request_state_name"`  //요청상태명
	CncrnSphrNm string `json:"concern_sphere_name"` //관심분야명
	NtryApvYn   string `json:"entry_approval_fg"`   //가입승인여부
	Regdt       string `json:"registdate"`          //등록일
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

// CartMmbGrdPlcyListInqReq W-MNG-CART-06-004	카르텔 회원 등급 정책 목록 조회
type CartMmbGrdPlcyListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"` //관리자번호
	CartNo     string `json:"cartl_number" binding:"required"` //카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`  //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`   //페이지당출력레코드수
}
type CartMmbGrdPlcyListInqReply struct {
	CartMmbGrdPlcyList []CartMmbGrdPlcyListForCartMmbGrdPlcyListInqReq `json:"cartl_member_grade_policy_list"` //카르텔회원등급정책목록
	PageInfo           *page.SimplyPageInfo                            `json:"page_info"`                      //페이지정보
}
type CartMmbGrdPlcyListForCartMmbGrdPlcyListInqReq struct {
	CartMmbGrdNo string `json:"cartl_member_grade_number"` //카르텔회원등급번호
	CartMmbDvNm  string `json:"cartl_member_div_name"`     //카르텔회원구분명
	GrdNm        string `json:"grade_name"`                //등급명
	UseYn        string `json:"use_fg"`                    //사용여부
	BaseAuthYn   string `json:"base_authority_fg"`         //기본권한여부
	AuthSeq      string `json:"authority_seqen"`           //권한순서
	NftHoldQnt   string `json:"nft_holding_quantity"`      //NFT보유수량
	Scor         string `json:"score"`                     //점수
	Regdt        string `json:"registdate"`                //등록일
	Regr         string `json:"regusr"`                    //등록자
	Moddt        string `json:"moddate"`                   //수정일
	Modifr       string `json:"modusr"`                    //수정자
}

// CartMmbGrdPlcyDtlsInfoInqReq W-MNG-CART-06-005	카르텔 회원 등급 정책 상세 정보 조회
type CartMmbGrdPlcyDtlsInfoInqReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`              //관리자번호
	CartNo       string `json:"cartl_number" binding:"required"`              //카르텔번호
	CartMmbGrdNo string `json:"cartl_member_grade_number" binding:"required"` //카르텔회원등급번호
}
type CartMmbGrdPlcyDtlsInfoInqReply struct {
	CartMmbGrdNo string `json:"cartl_member_grade_number"` //카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name"`   //카르텔회원등급명
	CartMmbDvCd  string `json:"cartl_member_div_code"`     //카르텔회원구분코드
	CartMmbDvNm  string `json:"cartl_member_div_name"`     //카르텔회원구분명
	UseYn        string `json:"use_fg"`                    //사용여부
	BaseAuthYn   string `json:"base_authority_fg"`         //기본권한여부
	AuthSeq      int64  `json:"authority_seqen"`           //권한순서
	NftHoldQnt   int64  `json:"nft_holding_quantity"`      //NFT보유수량
	Scor         int64  `json:"score"`                     //점수
	Regdt        string `json:"registdate"`                //등록일
	Moddt        string `json:"moddate"`                   //수정일
}

// CartMmbGrdDtlsInfoSaveReq W-MNG-CART-06-006	카르텔 회원 등급 정책 상세 정보 저장
type CartMmbGrdDtlsInfoSaveReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`              //관리자번호
	CartNo       string `json:"cartl_number" binding:"required"`              //카르텔번호
	CartMmbDvCd  string `json:"cartl_member_div_code" binding:"required"`     //카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number" binding:"required"` //카르텔회원등급번호
	UseYn        string `json:"use_fg" binding:"required"`                    //사용여부
	BaseAuthYn   string `json:"base_authority_fg" binding:"required"`         //기본권한여부
	AuthSeq      int64  `json:"authority_seqen" binding:"required"`           //권한순서
	NftHoldQnt   int64  `json:"nft_holding_quantity" binding:"required"`      //NFT보유수량
	Scor         int64  `json:"score" binding:"required"`                     //점수
}
type CartMmbGrdDtlsInfoSaveReply struct {
}

// CartBrdAuthInfoListInqReq W-MNG-CART-06-007	카르텔 게시판 권한 정보 목록 조회
type CartBrdAuthInfoListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"` //관리자번호
	CartNo     string `json:"cartl_number" binding:"required"` //카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`  //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`   //페이지당출력레코드수
}
type CartBrdAuthInfoListInqReply struct {
	CartBrdAuthInfoList []CartBrdAuthInfoListForCartBrdAuthInfoListInqReq `json:"cartl_board_authority_info_list"` //카르텔게시판권한정보목록
	PageInfo            *page.SimplyPageInfo                              `json:"page_info"`                       //페이지정보
}
type CartBrdAuthInfoListForCartBrdAuthInfoListInqReq struct {
	MmbGrdNo   string `json:"member_grade_number"`  //회원등급번호
	MmbGrdNm   string `json:"member_grade_name"`    //회원등급명
	BrdNo      string `json:"board_number"`         //게시판번호
	BrdNm      string `json:"board_name"`           //게시판명
	RegAuthYn  string `json:"reg_authority_fg"`     //등록권한여부
	InqAuthYn  string `json:"inquiry_authority_fg"` //조회권한여부
	ChgAuthYn  string `json:"change_authority_fg"`  //수정권한여부
	DelAuthYn  string `json:"delete_authority_fg"`  //삭제권한여부
	MvgAuthYn  string `json:"moving_authority_fg"`  //이동권한여부
	AdmnAuthYn string `json:"admin_authority_fg"`   //관리자권한여부
	Regdt      string `json:"registdate"`           //등록일
	RegrNm     string `json:"regusr_name"`          //등록자명
	Moddt      string `json:"moddate"`              //수정일
	ModifrNm   string `json:"modusr_name"`          //수정자명
}

// CartBrdAuthDtlsInfoInqReq W-MNG-CART-06-008	카르텔 게시판 권한 상세 정보 조회
type CartBrdAuthDtlsInfoInqReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`        //관리자번호
	CartNo   string `json:"cartl_number" binding:"required"`        //카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`        //게시판번호
	MmbGrdNo string `json:"member_grade_number" binding:"required"` //회원등급번호
}
type CartBrdAuthDtlsInfoInqReply struct {
	MmbGrdNm   string `json:"member_grade_name"`    //회원등급명
	BrdNm      string `json:"board_name"`           //게시판명
	RegAuthYn  string `json:"reg_authority_fg"`     //등록권한여부
	InqAuthYn  string `json:"inquiry_authority_fg"` //조회권한여부
	ChgAuthYn  string `json:"change_authority_fg"`  //수정권한여부
	DelAuthYn  string `json:"delete_authority_fg"`  //삭제권한여부
	MvgAuthYn  string `json:"moving_authority_fg"`  //이동권한여부
	AdmnAuthYn string `json:"admin_authority_fg"`   //관리자권한여부
	Regdt      string `json:"registdate"`           //등록일
	Moddt      string `json:"moddate"`              //수정일
}

// CartBrdAuthInfoSaveReq W-MNG-CART-06-009	카르텔 게시판 권한 정보 저장
type CartBrdAuthInfoSaveReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`         //관리자번호
	CartNo     string `json:"cartl_number" binding:"required"`         //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`         //게시판번호
	MmbGrdNo   string `json:"member_grade_number" binding:"required"`  //회원등급번호
	RegAuthYn  string `json:"reg_authority_fg" binding:"required"`     //등록권한여부
	InqAuthYn  string `json:"inquiry_authority_fg" binding:"required"` //조회권한여부
	ChgAuthYn  string `json:"change_authority_fg" binding:"required"`  //수정권한여부
	DelAuthYn  string `json:"delete_authority_fg" binding:"required"`  //삭제권한여부
	MvgAuthYn  string `json:"moving_authority_fg" binding:"required"`  //이동권한여부
	AdmnAuthYn string `json:"admin_authority_fg" binding:"required"`   //관리자권한여부
}
type CartBrdAuthInfoSaveReply struct {
}

// CartAdminListInqReq W-MNG-CART-06-010	카르텔 운영자 목록 조회
type CartAdminListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"` //관리자번호
	CartNo     string `json:"cartl_number" binding:"required"` //카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`  //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`   //페이지당출력레코드수
}
type CartAdminListInqReply struct {
	CartAdminList []CartAdminListForCartAdminListInqReq `json:"cartl_admin_list"` //카르텔운영자목록
	PageInfo      *page.SimplyPageInfo                  `json:"page_info"`        //페이지정보
}
type CartAdminListForCartAdminListInqReq struct {
	MmbNo    string `json:"member_number"`     //회원번호
	Nick     string `json:"nickname"`          //닉네임
	CphoneNo string `json:"mphone_number"`     //휴대폰번호
	Eml      string `json:"email"`             //이메일
	MmbGrdNm string `json:"member_grade_name"` //회원등급명
	NtryStNm string `json:"entry_state_name"`  //가입상태명
	Moddt    string `json:"moddate"`           //수정일
	Modifr   string `json:"modusr"`            //수정자

}

// CartAdminDtlsNAuthInfoInqReq W-MNG-CART-06-011	카르텔 운영자 상세 및 권한 정보 조회
type CartAdminDtlsNAuthInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
}
type CartAdminDtlsNAuthInfoInqReply struct {
	CartAdminDtlsInfo CartAdminDtlsInfoForCartAdminDtlsNAuthInfoInqReq `json:"cartl_admin_detil_info"`     //카르텔운영자상세정보
	CartAdminAuthInfo CartAdminAuthInfoForCartAdminDtlsNAuthInfoInqReq `json:"cartl_admin_authority_info"` //카르텔운영자권한정보
}
type CartAdminDtlsInfoForCartAdminDtlsNAuthInfoInqReq struct {
	MmbNo          string `json:"member_number"`                     //회원번호
	Nick           string `json:"nickname"`                          //닉네임
	CphoneNo       string `json:"mphone_number"`                     //휴대폰번호
	Eml            string `json:"email"`                             //이메일
	CartMmbGrdNo   string `json:"cartl_member_grade_number"`         //카르텔회원등급번호
	CartMmbGrdNm   string `json:"cartl_member_grade_name"`           //카르텔회원등급명
	CartNtryStCd   string `json:"cartl_entry_state_code"`            //카르텔가입상태코드
	NtryReqdt      string `json:"entry_requestdate"`                 //가입요청일
	NtryAprdt      string `json:"entry_aprvdate"`                    //가입승인일
	Wtddt          string `json:"withddt"`                           //탈퇴일
	StopStrdt      string `json:"stop_startdt"`                      //정지시작일
	StopEnddt      string `json:"stop_enddate"`                      //정지종료일
	StopReledt     string `json:"stop_relesdate"`                    //정지해제일
	NotiNotcYn     string `json:"notice_note_fg"`                    //공지글알림여부
	ComentNotcYn   string `json:"comment_note_fg"`                   //댓글알림여부
	CartAcqsScor   string `json:"cartl_acquisition_score"`           //카르텔취득점수
	VistTcnt       int64  `json:"visit_times_count"`                 //방문횟수
	NrstVistdt     string `json:"nrt_visitdate"`                     //최근방문일
	MmbGrdAgCalcYn string `json:"member_grade_again_calculation_fg"` //회원등급재계산여부
}
type CartAdminAuthInfoForCartAdminDtlsNAuthInfoInqReq struct {
	AdminAppottStCd   string `json:"admin_appoitm_state_code"`                                            //운영자임명상태코드
	CartAuthRegdt     string `json:"cartl_authority_registdate"`                                          //카르텔권한등록일
	CartAllAuthYn     string `json:"cartl_all_authority_fg"`                                              //카르텔전체권한여부
	CartAdminMgntYn   string `json:"cartl_admin_mangement_fg"`                                            //카르텔운영자관리여부
	CartMmbMgntYn     string `json:"cartl_member_mangement_fg"`                                           //카르텔회원관리여부
	CartNotiMttrRegYn string `json:"cartl_notice_mttrs_reg_fg"`                                           //카르텔공지사항등록여부
	CartBrdCreYn      string `json:"cartl_board_creation_fg"`                                             //카르텔게시판생성여부
	CartMmbGrdMgntYn  string `json:"cartl_member_grade_mangement_fg"`                                     //카르텔회원등급관리여부
	CartSscrpBrdCreYn string `json:"cartl_subscrp_board_creation_fg" gorm:"column:cart_sscrp_brd_cre_yn"` // 카르텔구독게시판생성여부
	Regdt             string `json:"registdate"`                                                          //등록일
	Moddt             string `json:"moddate"`                                                             //수정일
}

// CartAdminDtlsInfoSaveReq W-MNG-CART-06-012	카르텔 운영자 상세 정보 저장
type CartAdminDtlsInfoSaveReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                      //관리자번호
	CartNo         string `json:"cartl_number" binding:"required"`                      //카르텔번호
	MmbNo          string `json:"member_number" binding:"required"`                     //회원번호
	CartMmbGrdNo   string `json:"cartl_member_grade_number" binding:"required"`         //카르텔회원등급번호
	CartNtryStCd   string `json:"cartl_entry_state_code" binding:"required"`            //카르텔가입상태코드
	MmbGrdAgCalcYn string `json:"member_grade_again_calculation_fg" binding:"required"` //회원등급재계산여부
}
type CartAdminDtlsInfoSaveReply struct {
}

// CartAdminAuthInfoSaveReq W-MNG-CART-06-013	카르텔 운영자 권한 정보 저장
type CartAdminAuthInfoSaveReq struct {
	AdmnNo            string `json:"admin_number" binding:"required"`                                     //관리자번호
	CartNo            string `json:"cartl_number" binding:"required"`                                     //카르텔번호
	MmbNo             string `json:"member_number" binding:"required"`                                    //회원번호
	AdminAppottStCd   string `json:"admin_appoitm_state_code" binding:"required"`                         //운영자임명상태코드
	CartAllAuthYn     string `json:"cartl_all_authority_fg" binding:"required"`                           //카르텔전체권한여부
	CartAdminMgntYn   string `json:"cartl_admin_mangement_fg" binding:"required"`                         //카르텔운영자관리여부
	CartMmbMgntYn     string `json:"cartl_member_mangement_fg" binding:"required"`                        //카르텔회원관리여부
	CartNotiMttrRegYn string `json:"cartl_notice_mttrs_reg_fg" binding:"required"`                        //카르텔공지사항등록여부
	CartBrdCreYn      string `json:"cartl_board_creation_fg" binding:"required"`                          //카르텔게시판생성여부
	CartMmbGrdMgntYn  string `json:"cartl_member_grade_mangement_fg" binding:"required"`                  //카르텔회원등급관리여부
	CartSscrpBrdCreYn string `json:"cartl_subscrp_board_creation_fg" gorm:"column:cart_sscrp_brd_cre_yn"` // 카르텔구독게시판생성여부
}
type CartAdminAuthInfoSaveReply struct {
}

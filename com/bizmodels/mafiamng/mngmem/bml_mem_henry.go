package mngmem

import (
	"bcapi/lib/utility/page"
)

// MmbMgntListInqReq : W-MNG-MEM-01-001	회원 관리 목록 조회
type MmbMgntListInqReq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`                 //관리자번호
	Nick          string `json:"nickname" binding:"omitempty"`                    //닉네임
	MmbNo         string `json:"member_number" binding:"omitempty"`               //회원번호
	MmbStCd       string `json:"member_state_code" binding:"omitempty"`           //회원상태코드
	MmbDtSrchDvCd string `json:"member_date_search_div_code" binding:"omitempty"` //회원일자검색구분코드
	MmbNtryStrdt  string `json:"member_entry_startdt" binding:"omitempty"`        //회원가입시작일
	MmbNtryEnddt  string `json:"member_entry_enddate" binding:"omitempty"`        //회원가입종료일
	Eml           string `json:"email" binding:"omitempty"`                       //이메일
	CphoneNo      string `json:"mphone_number" binding:"omitempty"`               //휴대폰번호
	WltAddr       string `json:"wallet_address" binding:"omitempty"`              //지갑주소
	PageNo        int64  `json:"page_number" binding:"required"`                  //페이지번호
	Pagerecnum    int64  `json:"pagerecnum" binding:"required"`                   //페이지당출력레코드수
}
type MmbMgntListInqReply struct {
	MmbList  []MmbListForMmbMgntListInq `json:"member_list"` //회원목록
	PageInfo *page.SimplyPageInfo       `json:"page_info"`   //페이지정보
}
type MmbListForMmbMgntListInq struct {
	MmbNo    string `json:"member_number"`     //회원번호
	MmbNick  string `json:"member_nickname"`   //회원닉네임
	MmbStNm  string `json:"member_state_name"` //회원상태명
	MmbGrdNm string `json:"member_grade_name"` //회원등급명
	Ntrydt   string `json:"entrydate"`         //가입일
	Wtddt    string `json:"withddt"`           //탈퇴일
	Inactdt  string `json:"inatvtdt"`          //휴면일
}

// MmbMgntListExlDnldReq : W-MNG-MEM-01-002	회원 관리 목록 엑셀 다운로드
type MmbMgntListExlDnldReq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`                 //관리자번호
	Nick          string `json:"nickname" binding:"omitempty"`                    //닉네임
	MmbNo         string `json:"member_number" binding:"omitempty"`               //회원번호
	MmbStCd       string `json:"member_state_code" binding:"omitempty"`           //회원상태코드
	MmbDtSrchDvCd string `json:"member_date_search_div_code" binding:"omitempty"` //회원일자검색구분코드
	MmbNtryStrdt  string `json:"member_entry_startdt" binding:"omitempty"`        //회원가입시작일
	MmbNtryEnddt  string `json:"member_entry_enddate" binding:"omitempty"`        //회원가입종료일
	Eml           string `json:"email" binding:"omitempty"`                       //이메일
	CphoneNo      string `json:"mphone_number" binding:"omitempty"`               //휴대폰번호
	WltAddr       string `json:"wallet_address" binding:"omitempty"`              //지갑주소
}
type MmbMgntListExlDnldReply struct {
	DnldUrl string `json:"download_url"` //다운로드URL
}

// MmbMgntMmbDtlsInfoInqReq : W-MNG-MEM-01-003	회원 관리 회원 상세 정보 조회
type MmbMgntMmbDtlsInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
}
type MmbMgntMmbDtlsInfoInqReply struct {
	MmbNo       string `json:"member_number"`        //회원번호
	MmbNick     string `json:"member_nickname"`      //회원닉네임
	MmbStCd     string `json:"member_state_code"`    //회원상태코드
	MmbStNm     string `json:"member_state_name"`    //회원상태명
	MmbGrdCd    string `json:"member_grade_code"`    //회원등급코드
	MmbGrdNm    string `json:"member_grade_name"`    //회원등급명
	MmbEml      string `json:"member_email"`         //회원이메일
	MmbCphoneNo string `json:"member_mphone_number"` //회원휴대폰번호
	Ntrydt      string `json:"entrydate"`            //가입일
	Wtddt       string `json:"withddt"`              //탈퇴일
	Inactdt     string `json:"inatvtdt"`             //휴면일

	MmbCncrnSphrList []MmbCncrnSphrListForMmbMgntMmbDtlsInfoInq `json:"member_concern_sphere_list"` //회원관심분야목록
	MmbSocCertList   []MmbSocCertListForMmbMgntMmbDtlsInfoInq   `json:"member_social_certfc_list"`  //회원소셜인증목록
	MmbUninCrdList   []MmbUninCrdListForMmbMgntMmbDtlsInfoInq   `json:"member_union_card_list"`     //회원유니온카드목록
}
type MmbCncrnSphrListForMmbMgntMmbDtlsInfoInq struct {
	MmbCncrnSphrNm string `json:"member_concern_sphere_name"` //회원관심분야명
}
type MmbSocCertListForMmbMgntMmbDtlsInfoInq struct {
	MmbSocCertNm string `json:"member_social_certfc_name"` //회원소셜인증명
}
type MmbUninCrdListForMmbMgntMmbDtlsInfoInq struct {
	UninCrdNo        string `json:"union_card_number"`         //유니온카드번호
	UninCrdDvNm      string `json:"union_card_div_name"`       //유니온카드구분명
	UninCrdGrdNm     string `json:"union_card_grade_name"`     //유니온카드등급명
	UninCrdAfltNm    string `json:"union_card_affiliate_name"` //유니온카드계열명
	UninCrdNm        string `json:"union_card_name"`           //유니온카드명
	UninCrdStNm      string `json:"union_card_state_name"`     //유니온카드상태명
	UtltyCrdMontYnNm string `json:"utilty_card_mount_fg_name"` //유틸리티카드장착여부명
	BlkchnNm         string `json:"blockchain_name"`           //블록체인명
	BlkchnInfoLnkUrl string `json:"blockchain_info_lnk_url"`   //블록체인정보링크URL
}
type MmbInfoNCncrnNSocForMmbMgntMmbDtlsInfoInq struct {
	MmbRegId       string //회원등록ID
	MmbNo          string `json:"member_number"`              //회원번호
	MmbNick        string `json:"member_nickname"`            //회원닉네임
	MmbStCd        string `json:"member_state_code"`          //회원상태코드
	MmbStNm        string `json:"member_state_name"`          //회원상태명
	MmbGrdCd       string `json:"member_grade_code"`          //회원등급코드
	MmbGrdNm       string `json:"member_grade_name"`          //회원등급명
	MmbEml         string `json:"member_email"`               //회원이메일
	MmbCphoneNo    string `json:"member_mphone_number"`       //회원휴대폰번호
	Ntrydt         string `json:"entrydate"`                  //가입일
	Wtddt          string `json:"withddt"`                    //탈퇴일
	Inactdt        string `json:"inatvtdt"`                   //휴면일
	MmbCncrnSphrNm string `json:"member_concern_sphere_name"` //회원관심분야명
	MmbSocCertNm   string `json:"member_social_certfc_name"`  //회원소셜인증명
	CnCrnTotal     int64  // 관심분야총개수
	CnCrnSeq       int64  // 관심분야순번
}

// MmbMgntMmbInfoSaveReq : W-MNG-MEM-01-004	회원 관리 회원 정보 저장
type MmbMgntMmbInfoSaveReq struct {
	AdmnNo  string `json:"admin_number" binding:"required"`      //관리자번호
	MmbNo   string `json:"member_number" binding:"required"`     //회원번호
	MmbStCd string `json:"member_state_code" binding:"required"` //회원상태코드
}
type MmbMgntMmbInfoSaveReply struct {
}

// MmbMgntUninCrdListInqReq : W-MNG-MEM-02-001	회원 관리 유니온  카드 목록 조회
type MmbMgntUninCrdListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
}
type MmbMgntUninMafCrdListInqReply struct {
	MmbUninCrdList []MmbUninCrdListForMmbMgntUninMafCrdListInq `json:"member_union_card_list"` //회원유니온카드목록
}
type MmbUninCrdListForMmbMgntUninMafCrdListInq struct {
	UninCrdNo        string `json:"union_card_number"`         //유니온카드번호
	UninCrdDvNm      string `json:"union_card_div_name"`       //유니온카드구분명
	UninCrdGrdNm     string `json:"union_card_grade_name"`     //유니온카드등급명
	UninCrdAfltNm    string `json:"union_card_affiliate_name"` //유니온카드계열명
	UninCrdNm        string `json:"union_card_name"`           //유니온카드명
	UninCrdStNm      string `json:"union_card_state_name"`     //유니온카드상태명
	UtltyCrdMontYnNm string `json:"utilty_card_mount_fg_name"` //유틸리티카드장착여부명
	BlkchnNm         string `json:"blockchain_name"`           //블록체인명
	BlkchnInfoLnkUrl string `json:"blockchain_info_lnk_url"`   //블록체인정보링크URL
}

// MmbMgntUninCrdTrscListInqReq : W-MNG-MEM-02-002	회원 관리 유니온 카드 거래 목록 조회
type MmbMgntUninCrdTrscListInqReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`              //관리자번호
	MmbNo        string `json:"member_number" binding:"required"`             //회원번호
	NftCrdNo     string `json:"nft_card_number" binding:"required"`           //NFT카드번호
	CrdTrscStrdt string `json:"card_transaction_startdt" binding:"omitempty"` //카드거래시작일
	CrdTrscEnddt string `json:"card_transaction_enddate" binding:"omitempty"` //카드거래종료일
	PageNo       int64  `json:"page_number" binding:"required"`               //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`                //페이지당출력레코드수
}
type MmbMgntUninMafCrdTrscListInqReply struct {
	MmbUninCrdTrscList []MmbMafCrdTrscListForMmbMgntUninMafCrdTrscListInq `json:"member_union_card_transaction_list"` //회원유니온카드거래목록
	PageInfo           *page.SimplyPageInfo                               `json:"page_info"`                          //페이지정보
}
type MmbMafCrdTrscListForMmbMgntUninMafCrdTrscListInq struct {
	Trddy           string `json:"trdigday"`                         //거래일
	TrscStNm        string `json:"transaction_state_name"`           //거래상태명
	TnsfMmbNick     string `json:"transfer_member_nickname"`         //양도회원닉네임
	UdtkMmbNick     string `json:"undertake_member_nickname"`        //양수회원닉네임
	TrscCoinQnt     string `json:"transaction_coin_quantity"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity"` //거래수수료코인수량
	NftTknId        string `json:"nft_token_id"`                     //NFT토큰ID
	NftTknIdLnkUrl  string `json:"nft_token_id_lnk_url"`             //NFT토큰ID링크URL
	PchTrsnId       string `json:"purchase_transaction_id"`          //구매트랜잭션ID
	PchTrsnLnkUrl   string `json:"purchase_transaction_lnk_url"`     //구매트랜잭션링크URL
}

// MmbUninCrdGftTrscListInqReq : W-MNG-MEM-02-003	회원 관리 유니온 카드 선물 거래 목록 조회
type MmbUninCrdGftTrscListInqReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`              //관리자번호
	MmbNo        string `json:"member_number" binding:"required"`             //회원번호
	NftCrdNo     string `json:"nft_card_number" binding:"required"`           //NFT카드번호
	GftTrscStrdt string `json:"gift_transaction_startdt" binding:"omitempty"` //선물거래시작일
	GftTrscEnddt string `json:"gift_transaction_enddate" binding:"omitempty"` //선물거래종료일
	PageNo       int64  `json:"page_number" binding:"required"`               //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`                //페이지당출력레코드수
}
type MmbUninCrdGftTrscListInqReply struct {
	MmbUninCrdGftTrscList []MmbMafCrdGftTrscListForMmbUninCrdGftTrscListInq `json:"member_union_card_gift_transaction_list"` //회원유니온카드선물거래목록
	PageInfo              *page.SimplyPageInfo                              `json:"page_info"`                               //페이지정보
}
type MmbMafCrdGftTrscListForMmbUninCrdGftTrscListInq struct {
	GftTrddy    string `json:"gift_trdigday"`               //선물거래일
	GftTrscNo   string `json:"gift_transaction_number"`     //선물거래번호
	GftTrscStNm string `json:"gift_transaction_state_name"` //선물거래상태명
	TnsfMmbNick string `json:"transfer_member_nickname"`    //양도회원닉네임
	UdtkMmbNick string `json:"undertake_member_nickname"`   //양수회원닉네임
}

// MmbUninCrdStkHistListInqReq : W-MNG-MEM-02-004	회원 관리 유니온 카드 스테이킹 이력 목록 조회
type MmbUninCrdStkHistListInqReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                //관리자번호
	MmbNo          string `json:"member_number" binding:"required"`               //회원번호
	NftCrdNo       string `json:"nft_card_number" binding:"required"`             //NFT카드번호
	NftCrdStkStCd  string `json:"nft_card_stakg_state_code" binding:"omitempty"`  //NFT카드스테이킹상태코드
	StkTrmSrchDvCd string `json:"stakg_term_search_div_code" binding:"omitempty"` //스테이킹기간검색구분코드
	StkTrmStrdt    string `json:"stakg_term_startdt" binding:"omitempty"`         //스테이킹기간시작일
	StkTrmEnddt    string `json:"stakg_term_enddate" binding:"omitempty"`         //스테이킹기간종료일
	PageNo         int64  `json:"page_number" binding:"required"`                 //페이지번호
	Pagerecnum     int64  `json:"pagerecnum" binding:"required"`                  //페이지당출력레코드수
}
type MmbUninCrdStkHistListInqReply struct {
	MmbUninCrdStkPtclList []MmbMafCrdStkHistListForMmbUninCrdStkHistListInq `json:"member_union_card_stakg_particulars_list"` //회원유니온카드스테이킹내역목록
	PageInfo              *page.SimplyPageInfo                              `json:"page_info"`                                //페이지정보
}
type MmbMafCrdStkHistListForMmbUninCrdStkHistListInq struct {
	StkRegdt  string `json:"stakg_registdate"` //스테이킹등록일
	StkReledt string `json:"stakg_relesdate"`  //스테이킹해제일
	StkStNm   string `json:"stakg_state_name"` //스테이킹상태명
}

// MmbUninCrdStkRwrdListInqReq : W-MNG-MEM-02-005	회원 관리 유니온 카드 스테이킹 보상 목록 조회
type MmbUninCrdStkRwrdListInqReq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`               //관리자번호
	MmbNo           string `json:"member_number" binding:"required"`              //회원번호
	NftCrdNo        string `json:"nft_card_number" binding:"required"`            //NFT카드번호
	StkRwrdTrmStrdt string `json:"stakg_reward_term_startdt" binding:"omitempty"` //스테이킹보상기간시작일
	StkRwrdTrmEnddt string `json:"stakg_reward_term_enddate" binding:"omitempty"` //스테이킹보상기간종료일
	PageNo          int64  `json:"page_number" binding:"required"`                //페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                 //페이지당출력레코드수
}
type MmbUninCrdStkRwrdListInqReply struct {
	StkRwrdPtclList []StkRwrdHistListForMmbUninCrdStkRwrdListInq `json:"stakg_reward_particulars_list"` //스테이킹보상내역목록
	PageInfo        *page.SimplyPageInfo                         `json:"page_info"`                     //페이지정보
}
type StkRwrdHistListForMmbUninCrdStkRwrdListInq struct {
	StkRwrddt string `json:"stakg_rewarddate"` //스테이킹보상일
	RwrdQnt   string `json:"reward_quantity"`  //보상수량
}

// MmbMgntCartListInqReq : W-MNG-MEM-03-001 회원 관리 카르텔 목록 조회
type MmbMgntCartListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
}
type MmbMgntCartListInqReply struct {
	CartList []CartForMmbMgntCartListInq `json:"cartl_list"` //카르텔목록
}

// CartForMmbMgntCartListInq 카르텔목록
type CartForMmbMgntCartListInq struct {
	CartNo       string `json:"cartl_number"`            //카르텔번호
	CartNm       string `json:"cartl_name"`              //카르텔명
	NtryStNm     string `json:"entry_state_name"`        //가입상태명
	CartMmbGrdNm string `json:"cartl_member_grade_name"` //카르텔회원등급명
	AcqsScor     int64  `json:"acquisition_score"`       //취득점수
	NtryAprdt    string `json:"entry_aprvdate"`          //가입승인일
	Wtddt        string `json:"withddt"`                 //탈퇴일
	NrstVistdt   string `json:"nrt_visitdate"`           //최근방문일
	VistTcnt     int64  `json:"visit_times_count"`       //방문횟수
}

// MmbMgntCartDtlsInfoInqReq : W-MNG-MEM-03-002 회원 관리 카르텔 상세 정보 조회
type MmbMgntCartDtlsInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}
type MmbMgntCartDtlsInfoInqReply struct {
	CartNm       string `json:"cartl_name"`              //카르텔명
	NtryStNm     string `json:"entry_state_name"`        //가입상태명
	CartMmbGrdNm string `json:"cartl_member_grade_name"` //카르텔회원등급명
	AcqsScor     int64  `json:"acquisition_score"`       //취득점수
	NtryReqdt    string `json:"entry_requestdate"`       //가입요청일
	NtryAprdt    string `json:"entry_aprvdate"`          //가입승인일
	Wtddt        string `json:"withddt"`                 //탈퇴일
	NrstVistdt   string `json:"nrt_visitdate"`           //최근방문일
	StopStrdt    string `json:"stop_startdt"`            //정지시작일
	StopEnddt    string `json:"stop_enddate"`            //정지종료일
	StopReledt   string `json:"stop_relesdate"`          //정지해제일
	VistTcnt     int64  `json:"visit_times_count"`       //방문횟수
	NotiNotcYn   string `json:"notice_note_fg"`          //공지글알림여부
	ComentNotcYn string `json:"comment_note_fg"`         //댓글알림여부
	Moddt        string `json:"moddate"`                 //수정일
}

// BosUndbosAuthInfoForMmbMgntCartDtlsInfoInq 보스언더보스권한정보
type BosUndbosAuthInfoForMmbMgntCartDtlsInfoInq struct {
	UndbosMgntYn  string `json:"undrbos_mangement_fg"` //언더보스관리여부
	MmbMgntYn     string `json:"member_mangement_fg"`  //회원관리여부
	NotiMttrRegYn string `json:"notice_mttrs_reg_fg"`  //공지사항등록여부
	BrdCreYn      string `json:"board_creation_fg"`    //게시판생성여부
}
type CartNUndbosAuthInfoForMmbMgntCartDtlsInfoInq struct {
	CartNm           string `json:"cartl_name"`                 //카르텔명
	NtryStNm         string `json:"entry_state_name"`           //가입상태명
	CartMmbGrdNm     string `json:"cartl_member_grade_name"`    //카르텔회원등급명
	AcqsScor         int64  `json:"acquisition_score"`          //취득점수
	NtryReqdt        string `json:"entry_requestdate"`          //가입요청일
	NtryAprdt        string `json:"entry_aprvdate"`             //가입승인일
	Wtddt            string `json:"withddt"`                    //탈퇴일
	NrstVistdt       string `json:"nrt_visitdate"`              //최근방문일
	StopStrdt        string `json:"stop_startdt"`               //정지시작일
	StopEnddt        string `json:"stop_enddate"`               //정지종료일
	StopReledt       string `json:"stop_relesdate"`             //정지해제일
	VistTcnt         int64  `json:"visit_times_count"`          //방문횟수
	UndbosAppottStNm string `json:"undrbos_appoitm_state_name"` //언더보스임명상태명
	UndbosAppottdt   string `json:"undrbos_appoitmdate"`        //언더보스임명일
	UndbosDtdissl    string `json:"undrbos_datedismsal"`        //언더보스해임일
	AppottMafCrd     string `json:"appoitm_mafi_card"`          //임명마피아카드
	NotiNotcYn       string `json:"notice_note_fg"`             //공지글알림여부
	ComentNotcYn     string `json:"comment_note_fg"`            //댓글알림여부
	UndbosMgntYn     string `json:"undrbos_mangement_fg"`       //언더보스관리여부
	MmbMgntYn        string `json:"member_mangement_fg"`        //회원관리여부
	NotiMttrRegYn    string `json:"notice_mttrs_reg_fg"`        //공지사항등록여부
	BrdCreYn         string `json:"board_creation_fg"`          //게시판생성여부
	Moddt            string `json:"moddate"`                    //수정일
}

// MmbMgntBltnatclListInqReq : W-MNG-MEM-04-001 회원 관리 게시글 목록 조회
type MmbMgntBltnatclListInqReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`          //관리자번호
	MmbNo        string `json:"member_number" binding:"required"`         //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`          //카르텔번호
	BrdNo        string `json:"board_number" binding:"omitempty"`         //게시판번호
	BltnNo       string `json:"bulletin_number" binding:"omitempty"`      //게시번호
	Srchw        string `json:"srchtext" binding:"omitempty"`             //검색어
	TrmSrchDvCd  string `json:"term_search_div_code" binding:"omitempty"` //기간검색구분코드
	TrmSrchStrdt string `json:"term_search_startdt" binding:"omitempty"`  //기간검색시작일
	TrmSrchEnddt string `json:"term_search_enddate" binding:"omitempty"`  //기간검색종료일
	PageNo       int64  `json:"page_number" binding:"required"`           //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`            //페이지당출력레코드수
}
type MmbMgntBltnatclListInqReply struct {
	BltnList []BltnForMmbMgntBltnatclListInq `json:"bulletin_list"` //게시목록
	PageInfo *page.SimplyPageInfo            `json:"page_info"`     //페이지정보
}

// BltnForMmbMgntBltnatclListInq 게시목록
type BltnForMmbMgntBltnatclListInq struct {
	BrdNo  string `json:"board_number"`    //게시판번호
	BrdNm  string `json:"board_name"`      //게시판명
	BltnNo string `json:"bulletin_number"` //게시번호
	Title  string `json:"title"`           //제목
	Ctt    string `json:"contents"`        //내용
	StNm   string `json:"state_name"`      //상태명
	RegrNm string `json:"regusr_name"`     //등록자명
	Regdt  string `json:"registdate"`      //등록일
	Moddt  string `json:"moddate"`         //수정일
}

// MmbMgntBltnatclDtlsInfoInqReq : W-MNG-MEM-04-002 회원 관리 게시글 상세 정보 조회
type MmbMgntBltnatclDtlsInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`    //관리자번호
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type MmbMgntBltnatclDtlsInfoInqReply struct {
	BrdNo            string `json:"board_number"`                                                 //게시판번호
	BltnNo           string `json:"bulletin_number"`                                              //게시번호
	RegrNm           string `json:"regusr_name"`                                                  //등록자명
	ModifrNm         string `json:"modusr_name"`                                                  //수정자명
	Title            string `json:"title"`                                                        //제목
	Ctt              string `json:"contents"`                                                     //내용
	PostStCd         string `json:"post_state_code"`                                              //게시물상태코드
	FileApndYn       string `json:"file_appendix_fg"`                                             //파일첨부여부
	VotYn            string `json:"vote_fg"`                                                      //투표여부
	ComentWrtgYn     string `json:"comment_writing_fg"`                                           //댓글작성여부
	SscrpPostInqYn   string `json:"subscrp_post_inquiry_fg" gorm:"column:sscrp_post_inq_yn"`      //구독게시물조회여부
	SscrpComentInqYn string `json:"subscrp_comment_inquiry_fg" gorm:"column:sscrp_coment_inq_yn"` //구독댓글조회여부
	FileTotCnt       string `json:"file_tot_count"`                                               //파일총수
	ComentTotCnt     string `json:"comment_tot_count"`                                            //댓글총수
	Regdt            string `json:"registdate"`                                                   //등록일
	Moddt            string `json:"moddate"`                                                      //수정일
}

// MmbMgntBltnatclInfoSaveReq : W-MNG-MEM-04-003 회원 관리 게시글 정보 저장
type MmbMgntBltnatclInfoSaveReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`    //관리자번호
	MmbNo    string `json:"member_number" binding:"required"`   //회원번호
	CartNo   string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo   string `json:"bulletin_number" binding:"required"` //게시번호
	Title    string `json:"title" binding:"omitempty"`          //제목
	Ctt      string `json:"contents" binding:"required"`        //내용
	PostStCd string `json:"post_state_code" binding:"required"` //게시물상태코드
}
type MmbMgntBltnatclInfoSaveReply struct {
}

// MmbMgntBltnatclMvgReq : W-MNG-MEM-04-004 회원 관리 게시글 이동
type MmbMgntBltnatclMvgReq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo    string `json:"member_number" binding:"required"`       //회원번호
	CartNo   string `json:"cartl_number" binding:"required"`        //카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`        //게시판번호
	MvgBrdNo string `json:"moving_board_number" binding:"required"` //이동게시판번호
	BltnNo   string `json:"bulletin_number" binding:"required"`     //게시번호
}
type MmbMgntBltnatclMvgReply struct {
}
type BrdTypForMmbMgntBltnatclMvg struct {
	CartBrdRegId    string // 게시판등록아이디
	BrdTypCd        string // 게시판유형코드
	MvgCartBrdRegId string // 이동 대상 게시판등록아이디
	MvgBrdTypCd     string // 이동 대상 게시판유형코드
}

// MmbMgntBltnatclApndFileInqReq : W-MNG-MEM-04-005 회원 관리 게시글 첨부 파일 조회
type MmbMgntBltnatclApndFileInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`    //관리자번호
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type MmbMgntBltnatclApndFileInqReply struct {
	FileList []FileForMmbMgntBltnatclApndFileInq `json:"file_list"` //파일목록
}

// FileForMmbMgntBltnatclApndFileInq 파일목록
type FileForMmbMgntBltnatclApndFileInq struct {
	FileDvNm   string `json:"file_div_name"` //파일구분명
	FileNm     string `json:"file_name"`     //파일명
	FileSz     int64  `json:"file_size"`     //파일크기
	FileImgUrl string `json:"file_img_url"`  //파일이미지URL
	Regdt      string `json:"registdate"`    //등록일
}

// MmbMgntBltnatclComentListInqReq : W-MNG-MEM-04-006 회원 관리 게시글 댓글 목록 조회
type MmbMgntBltnatclComentListInqReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`          //관리자번호
	MmbNo        string `json:"member_number" binding:"required"`         //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`          //카르텔번호
	BrdNo        string `json:"board_number" binding:"required"`          //게시판번호
	BltnNo       string `json:"bulletin_number" binding:"required"`       //게시번호
	Srchw        string `json:"srchtext" binding:"omitempty"`             //검색어
	TrmSrchDvCd  string `json:"term_search_div_code" binding:"omitempty"` //기간검색구분코드
	TrmSrchStrdt string `json:"term_search_startdt" binding:"omitempty"`  //기간검색시작일
	TrmSrchEnddt string `json:"term_search_enddate" binding:"omitempty"`  //기간검색종료일
	PageNo       int64  `json:"page_number" binding:"required"`           //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`            //페이지당출력레코드수
}
type MmbMgntBltnatclComentListInqReply struct {
	ComentList []ComentForMmbMgntBltnatclComentListInq `json:"comment_list"` //댓글목록
	PageInfo   *page.SimplyPageInfo                    `json:"page_info"`    //페이지정보
}

// ComentForMmbMgntBltnatclComentListInq 댓글목록
type ComentForMmbMgntBltnatclComentListInq struct {
	ComentNo     string `json:"comment_number"`   //댓글번호
	WrtrNm       string `json:"writer_name"`      //작성자명
	ComentCtt    string `json:"comment_contents"` //댓글내용
	ComentImgUrl string `json:"comment_img_url"`  //댓글이미지URL
	DelYn        string `json:"delete_fg"`        //삭제여부
	Regdt        string `json:"registdate"`       //등록일
	Moddt        string `json:"moddate"`          //수정일
}

// MmbMgntBltnatclVotInfoInqReq : W-MNG-MEM-04-007 회원 관리 게시글 투표 정보 조회
type MmbMgntBltnatclVotInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`    //관리자번호
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type MmbMgntBltnatclVotInfoInqReply struct {
	VotTitle    string                                `json:"vote_title"`      //투표제목
	VotStrdt    string                                `json:"vote_startdt"`    //투표시작일
	VotEnddt    string                                `json:"vote_enddate"`    //투표종료일
	VotStNm     string                                `json:"vote_state_name"` //투표상태명
	VotTypNm    string                                `json:"vote_type_name"`  //투표유형명
	VotNo       string                                `json:"vote_number"`     //투표번호
	Regdt       string                                `json:"registdate"`      //등록일
	Moddt       string                                `json:"moddate"`         //수정일
	VotItemList []VotItemForMmbMgntBltnatclVotInfoInq `json:"vote_item_list"`  //투표항목목록
}

// VotItemForMmbMgntBltnatclVotInfoInq 투표항목목록
type VotItemForMmbMgntBltnatclVotInfoInq struct {
	VotItemNm string `json:"vote_item_name"` //투표항목명
	VotImgUrl string `json:"vote_img_url"`   //투표이미지URL
	VotCnt    int64  `json:"vote_count"`     //투표수
}

// VotInfoNFilesForMmbMgntBltnatclVotInfoInq  투표정보 및 투표항목
type VotInfoNFilesForMmbMgntBltnatclVotInfoInq struct {
	VotTitle  string `json:"vote_title"`      //투표제목
	VotStrdt  string `json:"vote_startdt"`    //투표시작일
	VotEnddt  string `json:"vote_enddate"`    //투표종료일
	VotStNm   string `json:"vote_state_name"` //투표상태명
	VotTypNm  string `json:"vote_type_name"`  //투표유형명
	VotNo     string `json:"vote_number"`     //투표번호
	Regdt     string `json:"registdate"`      //등록일
	Moddt     string `json:"moddate"`         //수정일
	VotItemNm string `json:"vote_item_name"`  //투표항목명
	VotImgUrl string `json:"vote_img_url"`    //투표이미지URL
	VotCnt    int64  `json:"vote_count"`      //투표수
	VotTotal  int    // 파일의 총 개수
	VotSeq    int    // 파일 순번
}

// MmbMgntCartBltnatclScorHistReq : W-MNG-MEM-05-001 회원 관리 카르텔 게시글 점수 취득 이력 목록 조회
type MmbMgntCartBltnatclScorHistReq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`              //관리자번호
	MmbNo           string `json:"member_number" binding:"required"`             //회원번호
	CartNo          string `json:"cartl_number" binding:"required"`              //카르텔번호
	AcqtdtSrchStrdt string `json:"acqstdate_search_startdt" binding:"omitempty"` //취득일검색시작일
	AcqtdtSrchEnddt string `json:"acqstdate_search_enddate" binding:"omitempty"` //취득일검색종료일
	PageNo          int64  `json:"page_number" binding:"required"`               //페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                //페이지당출력레코드수
}
type MmbMgntCartBltnatclScorHistReply struct {
	TotAcqsScor      string                                       `json:"tot_acquisition_score"`              //총취득점수
	ScorAcqsPtclList []ScorAcqsHistForMmbMgntCartBltnatclScorHist `json:"score_acquisition_particulars_list"` //점수취득내역목록
	PageInfo         *page.SimplyPageInfo                         `json:"page_info"`                          //페이지정보
}

// ScorAcqsHistForMmbMgntCartBltnatclScorHist 점수취득이력목록
type ScorAcqsHistForMmbMgntCartBltnatclScorHist struct {
	Acqtdt string `json:"acqstdate"` //취득일
	DvNm   string `json:"div_name"`  //구분명
	Scor   int64  `json:"score"`     //점수
}

// CartMmbAuthInqReq : W-MNG-MEM-05-002	카르텔 회원 권한 조회
type CartMmbAuthInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
}

type CartMmbAuthInqReply struct {
	CartMmbGrdPlcyList []CartMmbGrdPlcyListForCartMmbAuthInqReq `json:"cartl_member_grade_policy_list"` //카르텔회원등급정책목록
	CartAdmnAuthInfoForCartMmbAuthInqReq
	CartBrdAuthList []CartBrdAuthListForCartMmbAuthInqReq `json:"cartl_board_authority_list"` //카르텔게시판권한목록
}

type CartMmbGrdPlcyListForCartMmbAuthInqReq struct {
	CrpdYn       string `json:"correspond_fg"`           //해당여부
	CartMmbDvCd  string `json:"cartl_member_div_code"`   //카르텔회원구분코드
	CartMmbDvNm  string `json:"cartl_member_div_name"`   //카르텔회원구분명
	CartMmbGrdNm string `json:"cartl_member_grade_name"` //카르텔회원등급명
	UseYn        string `json:"use_fg"`                  //사용여부
	BaseAuthYn   string `json:"base_authority_fg"`       //기본권한여부
	AuthSeq      string `json:"authority_seqen"`         //권한순서
	NftHoldQnt   string `json:"nft_holding_quantity"`    //NFT보유수량
	Scor         string `json:"score"`                   //점수
	Regdt        string `json:"registdate"`              //등록일
	RegrNm       string `json:"regusr_name"`             //등록자명
	Moddt        string `json:"moddate"`                 //수정일
	ModifrNm     string `json:"modusr_name"`             //수정자명
}

type CartAdmnAuthInfoForCartMmbAuthInqReq struct {
	AdminAppottStNm   string `json:"admin_appoitm_state_name"`                                            //운영자임명상태명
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

type CartBrdAuthListForCartMmbAuthInqReq struct {
	CrpdYn     string `json:"correspond_fg"`      //해당여부
	MmbGrdNm   string `json:"member_grade_name"`  //회원등급명
	BrdNm      string `json:"board_name"`         //게시판명
	Reg        string `json:"reg"`                //등록
	Inq        string `json:"inquiry"`            //조회
	Chg        string `json:"change"`             //수정
	Del        string `json:"delete"`             //삭제
	Mvg        string `json:"moving"`             //이동
	AdmnAuthYn string `json:"admin_authority_fg"` //관리자권한여부
	Regdt      string `json:"registdate"`         //등록일
	RegrNm     string `json:"regusr_name"`        //등록자명
	Moddt      string `json:"moddate"`            //수정일
	ModifrNm   string `json:"modusr_name"`        //수정자명
}

// MmbMgntWltListInqReq : W-MNG-MEM-06-001 회원 관리 지갑 목록 조회
type MmbMgntWltListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
}
type MmbMgntWltListInqReply struct {
	WltList []WltForMmbMgntWltListInq `json:"wallet_list"` //지갑목록
}

// WltForMmbMgntWltListInq 지갑목록
type WltForMmbMgntWltListInq struct {
	BlkchnDvCd  string `json:"blockchain_div_code"`   //블록체인구분코드
	BlkchnDvNm  string `json:"blockchain_div_name"`   //블록체인구분명
	CoinTknCd   string `json:"coin_token_code"`       //코인토큰코드
	CoinTknNm   string `json:"coin_token_name"`       //코인토큰명
	WltNm       string `json:"wallet_name"`           //지갑명
	StNm        string `json:"state_name"`            //상태명
	WltAddr     string `json:"wallet_address"`        //지갑주소
	HoldCoinQnt string `json:"holding_coin_quantity"` //보유코인수량
	Regdt       string `json:"registdate"`            //등록일
	Moddt       string `json:"moddate"`               //수정일
}

// MmbMgntWltDtlsInfoInqReq : W-MNG-MEM-06-002 회원 관리 지갑 상세 정보 조회
type MmbMgntWltDtlsInfoInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	WltAddr    string `json:"wallet_address" binding:"required"`      //지갑주소
}
type MmbMgntWltDtlsInfoInqReply struct {
	BlkchnDvNm           string `json:"blockchain_div_name"`                    //블록체인구분명
	CoinTknDvNm          string `json:"coin_token_div_name"`                    //코인토큰구분명
	WltNm                string `json:"wallet_name"`                            //지갑명
	StNm                 string `json:"state_name"`                             //상태명
	WltAddr              string `json:"wallet_address"`                         //지갑주소
	HoldCoinTknQnt       string `json:"holding_coin_token_quantity"`            //보유코인토큰수량
	BizWltAddr           string `json:"biz_wallet_address"`                     //업무지갑주소
	BizWltHoldCoinTknQnt string `json:"biz_wallet_holding_coin_token_quantity"` //업무지갑보유코인토큰수량
	ExtnWdrwTcnt         string `json:"external_withdrawal_times_count"`        //외부출금횟수
	ExtnWdrwStNm         string `json:"external_withdrawal_state_name"`         //외부출금상태명
	ExtnWdrwStChgdt      string `json:"external_withdrawal_state_chgdate"`      //외부출금상태변경일
	Regdt                string `json:"registdate"`                             //등록일
	Moddt                string `json:"moddate"`                                //수정일
}

// MmbMgntWltDtlsInfoInqReqV110 : W-MNG-MEM-06-002 회원 관리 지갑 상세 정보 조회 v110
type MmbMgntWltDtlsInfoInqReqV110 struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	MmbNo      string `json:"member_number" binding:"required"`       //회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	WltAddr    string `json:"wallet_address" binding:"required"`      //지갑주소
}
type MmbMgntWltDtlsInfoInqReplyV110 struct {
	BlkchnDvNm           string `json:"blockchain_div_name"`                    //블록체인구분명
	CoinTknDvNm          string `json:"coin_token_div_name"`                    //코인토큰구분명
	WltNm                string `json:"wallet_name"`                            //지갑명
	StNm                 string `json:"state_name"`                             //상태명
	WltAddr              string `json:"wallet_address"`                         //지갑주소
	HoldCoinTknQnt       string `json:"holding_coin_token_quantity"`            //보유코인토큰수량
	BizWltAddr           string `json:"biz_wallet_address"`                     //업무지갑주소
	BizWltHoldCoinTknQnt string `json:"biz_wallet_holding_coin_token_quantity"` //업무지갑보유코인토큰수량
	Regdt                string `json:"registdate"`                             //등록일
	Moddt                string `json:"moddate"`                                //수정일
}

// MmbMgntWltTrscListInqReq : W-MNG-MEM-06-003 회원 관리 지갑 거래 목록 조회
type MmbMgntWltTrscListInqReq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                        //관리자번호
	MmbNo           string `json:"member_number" binding:"required"`                       //회원번호
	BlkchnDvCd      string `json:"blockchain_div_code" binding:"required"`                 //블록체인구분코드
	CoinTknDvCd     string `json:"coin_token_div_code" binding:"required"`                 //코인토큰구분코드
	WltAddr         string `json:"wallet_address" binding:"required"`                      //지갑주소
	InoutDvCd       string `json:"insouts_div_code" binding:"omitempty"`                   //내외부구분코드
	TrmsDvCd        string `json:"tranmsn_div_code" binding:"omitempty"`                   //전송구분코드
	TrmsStCd        string `json:"tranmsn_state_code" binding:"omitempty"`                 //전송상태코드
	WltTrscSrchDvCd string `json:"wallet_transaction_search_div_code" binding:"omitempty"` //지갑거래검색구분코드
	Srchw           string `json:"srchtext" binding:"omitempty"`                           //검색어
	TrmsdtSrchStrdt string `json:"tranmsndt_search_startdt" binding:"omitempty"`           //전송일검색시작일
	TrmsdtSrchEnddt string `json:"tranmsndt_search_enddate" binding:"omitempty"`           //전송일검색종료일
	PageNo          int64  `json:"page_number" binding:"required"`                         //페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                          //페이지당출력레코드수
}
type MmbMgntWltTrscListInqReply struct {
	WltTrscList []WltTrscForMmbMgntWltTrscListInq `json:"wallet_transaction_list"` //지갑거래목록
	PageInfo    *page.SimplyPageInfo              `json:"page_info"`               //페이지정보
}

// WltTrscForMmbMgntWltTrscListInq 지갑거래목록
type WltTrscForMmbMgntWltTrscListInq struct {
	Trmsdt          string `json:"tranmsndt"`                        //전송일
	CoinTknDvNm     string `json:"coin_token_div_name"`              //코인토큰구분명
	TrmsDvNm        string `json:"tranmsn_div_name"`                 //전송구분명
	TrscStNm        string `json:"transaction_state_name"`           //거래상태명
	WdrwNm          string `json:"withdrawal_name"`                  //출금명
	RcvNm           string `json:"receive_name"`                     //입금명
	TrscCoinQnt     string `json:"transaction_coin_quantity"`        //거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity"` //거래수수료코인수량
	TrsnId          string `json:"transaction_id"`                   //트랜잭션ID
	TrsnLnkUrl      string `json:"transaction_lnk_url"`              //트랜잭션링크URL
}

// MmbMgntExtnWdrwWltListInq 회원관리외부출금지갑목록조회 요청
type MmbMgntExtnWdrwWltListInq struct {
	AdmnNo           string `json:"admin_number" binding:"required"`                            //관리자번호
	MmbNo            string `json:"member_number" binding:"required"`                           //회원번호
	BlkchnDvCd       string `json:"blockchain_div_code" binding:"required"`                     //블록체인구분코드
	CoinTknCd        string `json:"coin_token_code" binding:"required"`                         //코인토큰코드
	ExtnWdrwWltAddr  string `json:"external_withdrawal_wallet_address" binding:"omitempty"`     //외부출금지갑주소
	ExtnWdrwProcStCd string `json:"external_withdrawal_process_state_code" binding:"omitempty"` //외부출금처리상태코드
	PageNo           int64  `json:"page_number" binding:"required"`                             //페이지번호
	Pagerecnum       int64  `json:"pagerecnum" binding:"required"`                              //페이지당출력레코드수
}

type ExtnWdrwWlt struct {
	ExtnWdrwWltAddr string `json:"external_withdrawal_wallet_address"` //외부출금지갑주소
	ExtnWdrwStNm    string `json:"external_withdrawal_state_name"`     //외부출금상태명
	ExtnWdrwTcnt    string `json:"external_withdrawal_times_count"`    //외부출금횟수
	Regdt           string `json:"registdate"`                         //등록일
	Regr            string `json:"regusr"`                             //등록자
	Moddt           string `json:"moddate"`                            //수정일
	Modifr          string `json:"modusr"`                             //수정자
}

// MmbMgntExtnWdrwWltListInqReply 회원관리외부출금지갑목록조회 회신
type MmbMgntExtnWdrwWltListInqReply struct {
	ExtnWdrwWltList []ExtnWdrwWlt        `json:"external_withdrawal_wallet_list"` //외부출금지갑목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                       //페이지정보
}

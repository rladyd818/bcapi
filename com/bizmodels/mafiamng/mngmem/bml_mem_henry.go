package mngmem

// MmbMgntListInqReq : W-MNG-MEM-01-001	회원 관리 목록 조회
type MmbMgntListInqReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`          //관리자번호
	MmbNm        string `json:"member_name" binding:"omitempty"`          //회원명
	MmbStCd      string `json:"member_state_code" binding:"omitempty"`    //회원상태코드
	MmbNtryStrdt string `json:"member_entry_startdt" binding:"omitempty"` //회원가입시작일
	MmbNtryEnddt string `json:"member_entry_enddate" binding:"omitempty"` //회원가입종료일
	PageNo       int64  `json:"page_number" binding:"required"`           //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`            //페이지당출력레코드수
}
type MmbMgntListInqReply struct {
	MmbList MmbListForMmbMgntListInq `json:"member_list"` //회원목록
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
	AdmnNo       string `json:"admin_number" binding:"required"`          //관리자번호
	MmbNm        string `json:"member_name" binding:"omitempty"`          //회원명
	MmbStCd      string `json:"member_state_code" binding:"omitempty"`    //회원상태코드
	MmbNtryStrdt string `json:"member_entry_startdt" binding:"omitempty"` //회원가입시작일
	MmbNtryEnddt string `json:"member_entry_enddate" binding:"omitempty"` //회원가입종료일
}
type MmbMgntListExlDnldReply struct {
	MmbList MmbListForMmbMgntListExlDnld `json:"member_list"` //회원목록
}
type MmbListForMmbMgntListExlDnld struct {
	MmbNo            string                                `json:"member_number"`              //회원번호
	MmbNick          string                                `json:"member_nickname"`            //회원닉네임
	MmbStNm          string                                `json:"member_state_name"`          //회원상태명
	MmbGrdNm         string                                `json:"member_grade_name"`          //회원등급명
	Ntrydt           string                                `json:"entrydate"`                  //가입일
	Wtddt            string                                `json:"withddt"`                    //탈퇴일
	Inactdt          string                                `json:"inatvtdt"`                   //휴면일
	MmbCncrnSphrList MmbCncrnSphrListForMmbMgntListExlDnld `json:"member_concern_sphere_list"` //회원관심분야목록
	MmbSocCertList   MmbSocCertListForMmbMgntListExlDnld   `json:"member_social_certfc_list"`  //회원소셜인증목록
}
type MmbCncrnSphrListForMmbMgntListExlDnld struct {
	MmbCncrnSphrNm string `json:"member_concern_sphere_name"` //회원관심분야명
}
type MmbSocCertListForMmbMgntListExlDnld struct {
	MmbSocCertNm string `json:"member_social_certfc_name"` //회원소셜인증명
}

// MmbMgntMmbDtlsInfoInqReq : W-MNG-MEM-01-003	회원 관리 회원 상세 정보 조회
type MmbMgntMmbDtlsInfoInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"`  //관리자번호
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
}
type MmbMgntMmbDtlsInfoInqReply struct {
	MmbNo            string                                   `json:"member_number"`              //회원번호
	MmbNick          string                                   `json:"member_nickname"`            //회원닉네임
	MmbStCd          string                                   `json:"member_state_code"`          //회원상태코드
	MmbStNm          string                                   `json:"member_state_name"`          //회원상태명
	MmbGrdCd         string                                   `json:"member_grade_code"`          //회원등급코드
	MmbGrdNm         string                                   `json:"member_grade_name"`          //회원등급명
	Ntrydt           string                                   `json:"entrydate"`                  //가입일
	Wtddt            string                                   `json:"withddt"`                    //탈퇴일
	Inactdt          string                                   `json:"inatvtdt"`                   //휴면일
	MmbCncrnSphrList MmbCncrnSphrListForMmbMgntMmbDtlsInfoInq `json:"member_concern_sphere_list"` //회원관심분야목록
	MmbSocCertList   MmbSocCertListForMmbMgntMmbDtlsInfoInq   `json:"member_social_certfc_list"`  //회원소셜인증목록
	MmbMafCrdList    MmbMafCrdListForMmbMgntMmbDtlsInfoInq    `json:"member_mafi_card_list"`      //회원마피아카드목록
}
type MmbCncrnSphrListForMmbMgntMmbDtlsInfoInq struct {
	MmbCncrnSphrNm string `json:"member_concern_sphere_name"` //회원관심분야명
}
type MmbSocCertListForMmbMgntMmbDtlsInfoInq struct {
	MmbSocCertNm string `json:"member_social_certfc_name"` //회원소셜인증명
}
type MmbMafCrdListForMmbMgntMmbDtlsInfoInq struct {
	NftCrdNo         string `json:"nft_card_number"`           //NFT카드번호
	NftCrdDvNm       string `json:"nft_card_div_name"`         //NFT카드구분명
	NftCrdGrdNm      string `json:"nft_card_grade_name"`       //NFT카드등급명
	NftCrdAfltNm     string `json:"nft_card_affiliate_name"`   //NFT카드계열명
	NftCrdNm         string `json:"nft_card_name"`             //NFT카드명
	NftCrdStNm       string `json:"nft_card_state_name"`       //NFT카드상태명
	UtltyCrdMontYnNm string `json:"utilty_card_mount_fg_name"` //유틸리티카드장착여부명
	BlkchnNm         string `json:"blockchain_name"`           //블록체인명
	BlkchnInfoLnkUrl string `json:"blockchain_info_lnk_url"`   //블록체인정보링크URL
}

// MmbMgntMmbInfoSaveReq : W-MNG-MEM-01-004	회원 관리 회원 정보 저장
type MmbMgntMmbInfoSaveReq struct {
}
type MmbMgntMmbInfoSaveReply struct {
}

// MmbMgntMafCrdListInqReq : W-MNG-MEM-02-001	회원 관리 마피아 카드 목록 조회
type MmbMgntMafCrdListInqReq struct {
}
type MmbMgntMafCrdListInqReply struct {
}

// MmbMgntMafCrdTrscListInqReq : W-MNG-MEM-02-002	회원 관리 마피아 카드 거래 목록 조회
type MmbMgntMafCrdTrscListInqReq struct {
}
type MmbMgntMafCrdTrscListInqReply struct {
}

// MmbMgntCrdGftTrscListInqReq : W-MNG-MEM-02-003	회원 관리 마피아 카드 선물 거래 목록 조회
type MmbMgntCrdGftTrscListInqReq struct {
}
type MmbMgntCrdGftTrscListInqReply struct {
}

// MmbMgntCrdStkHistListInqReq : W-MNG-MEM-02-004	회원 관리 마피아 카드 스테이킹 이력 목록 조회
type MmbMgntCrdStkHistListInqReq struct {
}
type MmbMgntCrdStkHistListInqReply struct {
}

// MmbMgntCrdStkRwrdListInqReq : W-MNG-MEM-02-005	회원 관리 마피아 카드 스테이킹 보상 목록 조회
type MmbMgntCrdStkRwrdListInqReq struct {
}
type MmbMgntCrdStkRwrdListInqReply struct {
}

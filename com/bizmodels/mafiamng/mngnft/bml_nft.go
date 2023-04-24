package mngnft

import (
	"bcapi/lib/utility/page"
)

// 마피아카드목록조회 요청
type MafCrdListInq struct {
	// AdmnNo          string `json:"admin_number" binding:"required"`                 //관리자번호
	NftCrdNm        string `json:"nft_card_name" binding:"omitempty"`               // NFT카드명
	NftCrdStCd      string `json:"nft_card_state_code" binding:"omitempty"`         // NFT카드상태코드
	OwnrNm          string `json:"owner_name" binding:"omitempty"`                  // 소유자명
	NftCrdSrcdyDvCd string `json:"nft_card_searchday_div_code" binding:"omitempty"` // NFT카드검색일구분코드
	NftCrdSrchStrdt string `json:"nft_card_search_startdt" binding:"omitempty"`     // NFT카드검색시작일
	NftCrdSrchEnddt string `json:"nft_card_search_enddate" binding:"omitempty"`     // NFT카드검색종료일
	NftCrdDvCd      string `json:"nft_card_div_code" binding:"omitempty"`           // NFT카드구분코드
	NftCrdGrdCd     string `json:"nft_card_grade_code" binding:"omitempty"`         // NFT카드등급코드
	NftCrdAfltCd    string `json:"nft_card_affiliate_code" binding:"omitempty"`     // NFT카드계열코드
	NftCrdHoldDvCd  string `json:"nft_card_holding_div_code" binding:"omitempty"`   // NFT카드보유구분코드
	UtltyMontYn     string `json:"utilty_mount_fg" binding:"omitempty"`             // 유틸리티장착여부
	PageNo          int64  `json:"page_number" binding:"required"`                  // 페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                   // 페이지당출력레코드수
}

// 마피아카드
type MafCrd struct {
	NftCrdNo       string `json:"nft_card_number"`           // NFT카드번호
	NftCrdDvCd     string `json:"nft_card_div_code"`         // NFT카드구분코드
	NftCrdDvNm     string `json:"nft_card_div_name"`         // NFT카드구분명
	NftCrdGrdCd    string `json:"nft_card_grade_code"`       // NFT카드등급코드
	NftCrdGrdNm    string `json:"nft_card_grade_name"`       // NFT카드등급명
	NftCrdAfltCd   string `json:"nft_card_affiliate_code"`   // NFT카드계열코드
	NftCrdAfltNm   string `json:"nft_card_affiliate_name"`   // NFT카드계열명
	NftCrdNm       string `json:"nft_card_name"`             // NFT카드명
	NftCrdStNm     string `json:"nft_card_state_name"`       // NFT카드상태명
	OwnrNm         string `json:"owner_name"`                // 소유자명
	NftCrdHoldDvNm string `json:"nft_card_holding_div_name"` // NFT카드보유구분명
	UtltyMontYn    string `json:"utilty_mount_fg"`           // 유틸리티장착여부
	BlkchnNm       string `json:"blockchain_name"`           // 블록체인명                //페이지당출력레코드수
}

// 마피아카드목록조회 응답
type MafCrdListInqReply struct {
	MafCrdList []MafCrd             `json:"mafi_card_list"` // 마피아카드목록
	PageInfo   *page.SimplyPageInfo `json:"page_info"`      // 페이지정보
}

// 마피아카드상세정보조회 요청
type MafCrdDtlsInfoInq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`    // 관리자번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` // NFT카드번호
}

// 마피아카드상세정보조회 응답
type MafCrdDtlsInfoInqReply struct {
	NftCrdNo           string `json:"nft_card_number"`              // NFT카드번호
	NftCrdDvCd         string `json:"nft_card_div_code"`            // NFT카드구분코드
	NftCrdGrdCd        string `json:"nft_card_grade_code"`          // NFT카드등급코드
	NftCrdAfltCd       string `json:"nft_card_affiliate_code"`      // NFT카드계열코드
	NftCrdNm           string `json:"nft_card_name"`                // NFT카드명
	NftCrdStCd         string `json:"nft_card_state_code"`          // NFT카드상태코드
	OwnrNm             string `json:"owner_name"`                   // 소유자명
	NftCrdHoldDvCd     string `json:"nft_card_holding_div_code"`    // NFT카드보유구분코드
	NftCrdDestn        string `json:"nft_card_desctn"`              // NFT카드설명
	NftCrdImgUrl       string `json:"nft_card_img_url"`             // NFT카드이미지URL
	UtltyCrdMontYn     string `json:"utilty_card_mount_fg"`         // 유틸리티카드장착여부
	UtltyCrdIstdt      string `json:"utilty_card_installationdate"` // 유틸리티카드장착일
	UtltyCrdMontReledt string `json:"utilty_card_mount_relesdate"`  // 유틸리티카드장착해제일
	BlkchnDvCd         string `json:"blockchain_div_code"`          // 블록체인구분코드
	SmctrtAddr         string `json:"smartcontract_address"`        // 스마트컨트랙트주소
	BizWltAddr         string `json:"biz_wallet_address"`           // 업무지갑주소
	TrsnId             string `json:"transaction_id"`               // 트랜잭션ID
	NftTknId           int64  `json:"nft_token_id"`                 // NFT토큰ID
}

// 마피아카드이미지삭제 요청
type MafCrdImgDel struct {
	AdmnNo       string `json:"admin_number" binding:"required"`     // 관리자번호
	NftCrdNo     string `json:"nft_card_number" binding:"required"`  // NFT카드번호
	NftCrdImgUrl string `json:"nft_card_img_url" binding:"required"` // NFT카드이미지URL
}

// 마피아카드민팅 요청
type MafCrdMing struct {
	AdmnNo          string `json:"admin_number" binding:"required"`            // 관리자번호
	NftCrdNo        string `json:"nft_card_number" binding:"omitempty"`        // NFT카드번호
	NftCrdDvCd      string `json:"nft_card_div_code" binding:"required"`       // NFT카드구분코드
	NftCrdGrdCd     string `json:"nft_card_grade_code" binding:"required"`     // NFT카드등급코드
	NftCrdAfltCd    string `json:"nft_card_affiliate_code" binding:"required"` // NFT카드계열코드
	NftCrdNm        string `json:"nft_card_name" binding:"required"`           // NFT카드명
	NftCrdDestn     string `json:"nft_card_desctn" binding:"omitempty"`        // NFT카드설명
	NftCrdImgUrl    string `json:"nft_card_img_url" binding:"omitempty"`       // NFT카드이미지URL
	CertKy          string `json:"certfc_key" binding:"omitempty"`             // 인증키
	UtltyCrdMontYn  string `json:"utilty_card_mount_fg" binding:"required"`    // 유틸리티카드장착여부
	BlkchnDvCd      string `json:"blockchain_div_code" binding:"required"`     // 블록체인구분코드
	SmctrtAddr      string `json:"smartcontract_address" binding:"required"`   // 스마트컨트랙트주소
	SaleNftCrdRegId string `json:"sl_nft_card_reg_id" binding:"omitempty"`     // 판매NFT카드등록ID
}

// 마피아카드민팅 회신
type MafCrdMingReply struct {
	NftCrdNo string `json:"nft_card_number"` // NFT카드번호
}

// 마피아카드등록 요청
type MafCrdReg struct {
	AdmnNo         string `json:"admin_number" binding:"required"`            // 관리자번호
	NftCrdDvCd     string `json:"nft_card_div_code" binding:"required"`       // NFT카드구분코드
	NftCrdGrdCd    string `json:"nft_card_grade_code" binding:"required"`     // NFT카드등급코드
	NftCrdAfltCd   string `json:"nft_card_affiliate_code" binding:"required"` // NFT카드계열코드
	NftCrdNm       string `json:"nft_card_name" binding:"required"`           // NFT카드명
	NftCrdDestn    string `json:"nft_card_desctn" binding:"omitempty"`        // NFT카드설명
	NftCrdImgUrl   string `json:"nft_card_img_url" binding:"omitempty"`       // NFT카드이미지URL
	UtltyCrdMontYn string `json:"utilty_card_mount_fg" binding:"required"`    // 유틸리티카드장착여부
	BlkchnDvCd     string `json:"blockchain_div_code" binding:"required"`     // 블록체인구분코드
	SmctrtAddr     string `json:"smartcontract_address" binding:"required"`   // 스마트컨트랙트주소
	CertKy         string `json:"certfc_key" binding:"omitempty"`             // 인증키
}

// 마피아카드등록 회신
type MafCrdRegReply struct {
	NftCrdNo string `json:"nft_card_number"` // NFT카드번호
}

// 마피아카드판매 요청
type MafCrdSale struct {
	AdmnNo   string `json:"admin_number" binding:"required"`    // 관리자번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` // NFT카드번호
}

// 마피아카드정보저장 요청
type MafCrdInfoSave struct {
	AdmnNo         string `json:"admin_number" binding:"required"`            // 관리자번호
	NftCrdNo       string `json:"nft_card_number" binding:"required"`         // NFT카드번호
	NftCrdDvCd     string `json:"nft_card_div_code" binding:"required"`       // NFT카드구분코드
	NftCrdGrdCd    string `json:"nft_card_grade_code" binding:"required"`     // NFT카드등급코드
	NftCrdAfltCd   string `json:"nft_card_affiliate_code" binding:"required"` // NFT카드계열코드
	NftCrdNm       string `json:"nft_card_name" binding:"required"`           // NFT카드명
	NftCrdDestn    string `json:"nft_card_desctn" binding:"omitempty"`        // NFT카드설명
	NftCrdImgUrl   string `json:"nft_card_img_url" binding:"omitempty"`       // NFT카드이미지URL
	UtltyCrdMontYn string `json:"utilty_card_mount_fg" binding:"required"`    // 유틸리티카드장착여부
}

// 마피아카드삭제 요청
type MafCrdDel struct {
	AdmnNo   string `json:"admin_number" binding:"required"`    // 관리자번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` // NFT카드번호
}

// 마피아카드거래목록조회 요청
type MafCrdTrscListInq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`             // 관리자번호
	NftCrdNo     string `json:"nft_card_number" binding:"required"`          // NFT카드번호
	TrscTrmStrdt string `json:"transaction_term_startdt" binding:"required"` // 거래기간시작일
	TrscTrmEnddt string `json:"transaction_term_enddate" binding:"required"` // 거래기간종료일
	PageNo       int64  `json:"page_number" binding:"required"`              // 페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`               // 페이지당출력레코드수
}

type MafCrdTrsc struct {
	Trddy           string `json:"trdigday"`                         // 거래일
	TrscStNm        string `json:"transaction_state_name"`           // 거래상태명
	TnsfMmbNick     string `json:"transfer_member_nickname"`         // 양도회원닉네임
	UdtkMmbNick     string `json:"undertake_member_nickname"`        // 양수회원닉네임
	TrscCoinQnt     string `json:"transaction_coin_quantity"`        // 거래코인수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity"` // 거래수수료코인수량
	NftTknId        string `json:"nft_token_id"`                     // NFT토큰ID
	TrsnId          string `json:"transaction_id"`
}

// 마피아카드거래목록조회 회신
type MafCrdTrscListInqReply struct {
	MafCrdTrscList []MafCrdTrsc         `json:"mafi_card_transaction_list"` // 마피아카드거래목록
	PageInfo       *page.SimplyPageInfo `json:"page_info"`                  // 페이지정보
}

// 마피아카드선물목록조회 요청
type MafCrdGftListInq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                   // 관리자번호
	NftCrdNo        string `json:"nft_card_number" binding:"required"`                // NFT카드번호
	GftTrscTrmStrdt string `json:"gift_transaction_term_startdt" binding:"omitempty"` // 선물거래기간시작일
	GftTrscTrmEnddt string `json:"gift_transaction_term_enddate" binding:"omitempty"` // 선물거래기간종료일
	PageNo          int64  `json:"page_number" binding:"required"`                    // 페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                     // 페이지당출력레코드수
}

type MafCrdGft struct {
	Trddy    string `json:"trdigday"`               // 거래일
	TrscNo   string `json:"transaction_number"`     // 거래번호
	TrscStNm string `json:"transaction_state_name"` // 거래상태명
	TnsfNm   string `json:"transfer_name"`          // 양도명
	UdtkNm   string `json:"undertake_name"`         // 양수명
}

// 마피아카드선물목록조회 회신
type MafCrdGftListInqReply struct {
	MafCrdGftList []MafCrdGft          `json:"mafi_card_gift_list"` // 마피아카드선물목록
	PageInfo      *page.SimplyPageInfo `json:"page_info"`           // 페이지정보
}

// 마피아카드스테이킹목록조회 요청
type MafCrdStkListInq struct {
	AdmnNo              string `json:"admin_number" binding:"required"`                        // 관리자번호
	NftCrdNo            string `json:"nft_card_number" binding:"required"`                     // NFT카드번호
	StkHistTrmSrchDvCd  string `json:"stakg_history_term_search_div_code" binding:"omitempty"` // 스테이킹이력기간검색구분코드
	StkHistSrchTrmStrdt string `json:"stakg_history_search_term_startdt" binding:"omitempty"`  // 스테이킹이력검색기간시작일
	StkHistSrchTrmEnddt string `json:"stakg_history_search_term_enddate" binding:"omitempty"`  // 스테이킹이력검색기간종료일
	PageNo              int64  `json:"page_number" binding:"required"`                         // 페이지번호
	Pagerecnum          int64  `json:"pagerecnum" binding:"required"`                          // 페이지당출력레코드수                 //페이지당출력레코드수
}

type Stk struct {
	StkRegdt  string `json:"stakg_registdate"`  // 스테이킹등록일
	StkReledt string `json:"stakg_relesdate"`   // 스테이킹해제일
	StkStNm   string `json:"stakg_state_name"`  // 스테이킹상태명
	MmbNo     string `json:"member_number"`     // 회원번호
	Nick      string `json:"nickname"`          // 닉네임
	MmbStNm   string `json:"member_state_name"` // 회원상태명
}

// 마피아카드스테이킹목록조회 회신
type MafCrdStkListInqReply struct {
	StkList  []Stk                `json:"stakg_list"` // 스테이킹목록
	PageInfo *page.SimplyPageInfo `json:"page_info"`  // 페이지정보
}

// 마피아카드스테이킹보상목록조회 요청
type MafCrdStkRwrdListInq struct {
	AdmnNo           string `json:"admin_number" binding:"required"`                 // 관리자번호
	NftCrdNo         string `json:"nft_card_number" binding:"required"`              // NFT카드번호
	StkRwrdSrchStrdt string `json:"stakg_reward_search_startdt" binding:"omitempty"` // 스테이킹보상검색시작일
	StkRwrdSrchEnddt string `json:"stakg_reward_search_enddate" binding:"omitempty"` // 스테이킹보상검색종료일
	PageNo           int64  `json:"page_number" binding:"required"`                  // 페이지번호
	Pagerecnum       int64  `json:"pagerecnum" binding:"required"`                   // 페이지당출력레코드수                        //페이지당출력레코드수                 //페이지당출력레코드수
}

type StkRwrd struct {
	StkRwrddt string `json:"stakg_rewarddate"`  // 스테이킹보상일
	MmbNo     string `json:"member_number"`     // 회원번호
	Nick      string `json:"nickname"`          // 닉네임
	MmbStNm   string `json:"member_state_name"` // 회원상태명
	RwrdQnt   string `json:"reward_quantity"`   // 보상수량
}

// 마피아카드스테이킹보상목록조회 회신
type MafCrdStkRwrdListInqReply struct {
	StkRwrdList []StkRwrd            `json:"stakg_reward_list"` // 스테이킹보상목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`         // 페이지정보
}

// NFT 1155 Type Json
type Nft1155Json struct {
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Image       string                `json:"image"`
	Properties  []Nft1155JsonProperty `json:"properties"`
}

type Nft1155JsonProperty struct {
	Property string `json:"property"`
}

// 카르텔NFT목록조회 요청
type CartNftListInq struct {
	AdmnNo           string `json:"admin_number" binding:"required"`                  // 관리자번호
	CartNftNm        string `json:"cartl_nft_name" binding:"omitempty"`               // 카르텔NFT명
	CartNftStCd      string `json:"cartl_nft_state_code" binding:"omitempty"`         // 카르텔NFT상태코드
	CartNftNo        string `json:"cartl_nft_number" binding:"omitempty"`             // 카르텔NFT번호
	CartNftSrcdyDvCd string `json:"cartl_nft_searchday_div_code" binding:"omitempty"` // 카르텔NFT검색일구분코드
	CartNftSrchStrdt string `json:"cartl_nft_search_startdt" binding:"omitempty"`     // 카르텔NFT검색시작일
	CartNftSrchEnddt string `json:"cartl_nft_search_enddate" binding:"omitempty"`     // 카르텔NFT검색종료일
	CartNm           string `json:"cartl_name" binding:"omitempty"`                   // 카르텔명
	NftKindNo        string `json:"nft_kind_number" binding:"omitempty"`              // NFT종류번호
	NftCtgrNo        string `json:"nft_catgy_number" binding:"omitempty"`             // NFT카테고리번호
	Nick             string `json:"nickname" binding:"omitempty"`                     // 닉네임
	MmbNo            string `json:"member_number" binding:"omitempty"`                // 회원번호
	Eml              string `json:"email" binding:"omitempty"`                        // 이메일
	CphoneNo         string `json:"mphone_number" binding:"omitempty"`                // 휴대폰번호
	PageNo           int64  `json:"page_number" binding:"required"`                   // 페이지번호
	Pagerecnum       int64  `json:"pagerecnum" binding:"required"`                    // 페이지당출력레코드수
}

type CartNftList struct {
	CartNm        string `json:"cartl_name"`           // 카르텔명
	BlkchnDvCd    string `json:"blockchain_div_code"`  // 블록체인구분코드
	BlkchnDvNm    string `json:"blockchain_div_name"`  // 블록체인구분명
	CartNftNo     string `json:"cartl_nft_number"`     // 카르텔NFT번호
	CartNftNm     string `json:"cartl_nft_name"`       // 카르텔NFT명
	CartNftKindNm string `json:"cartl_nft_kind_name"`  // 카르텔NFT종류명
	CartNftCtgrNm string `json:"cartl_nft_catgy_name"` // 카르텔NFT카테고리명
	OwnrNm        string `json:"owner_name"`           // 소유자명
	CartNftStNm   string `json:"cartl_nft_state_name"` // 카르텔NFT상태명
}

// 카르텔NFT목록조회 회신
type CartNftListInqReply struct {
	CartNftList []CartNftList        `json:"cartl_nft_list"` // 카르텔NFT목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`      // 페이지정보
}

// 카르텔NFT상세정보조회 요청
type CartNftDtlsInfoInq struct {
	AdmnNo    string `json:"admin_number" binding:"required"`     // 관리자번호
	CartNftNo string `json:"cartl_nft_number" binding:"required"` // 카르텔NFT번호
}

type CartNftCtgr struct {
	NftCtgrNo string `json:"nft_catgy_number"` // NFT카테고리번호
	NftCtgrNm string `json:"nft_catgy_name"`   // NFT카테고리명
}

type CartNftKind struct {
	NftKindNo string `json:"nft_kind_number"` // NFT종류번호
	NftKindNm string `json:"nft_kind_name"`   // NFT종류명
}

type CartNftSt struct {
	CartNftStCd string `json:"cartl_nft_state_code"` // 카르텔NFT상태코드
	CartNftStNm string `json:"cartl_nft_state_name"` // 카르텔NFT상태명
}

// 카르텔NFT상세정보조회 회신
type CartNftDtlsInfoInqReply struct {
	CartNftNo       string        `json:"cartl_nft_number"`              // 카르텔NFT번호
	CartNm          string        `json:"cartl_name"`                    // 카르텔명
	CartNftNm       string        `json:"cartl_nft_name"`                // 카르텔NFT명
	OwnrNm          string        `json:"owner_name"`                    // 소유자명
	CartNftDestn    string        `json:"cartl_nft_desctn"`              // 카르텔NFT설명
	CartNftImgUrl   string        `json:"cartl_nft_img_url"`             // 카르텔NFT이미지URL
	NftKindNo       string        `json:"nft_kind_number"`               // NFT종류번호
	NftCtgrNo       string        `json:"nft_catgy_number"`              // NFT카테고리번호
	CartNftStCd     string        `json:"cartl_nft_state_code"`          // 카르텔NFT상태코드
	BlkchnDvCd      string        `json:"blockchain_div_code"`           // 블록체인구분코드
	BlkchnDvNm      string        `json:"blockchain_div_name"`           // 블록체인구분명
	SmctrtAddr      string        `json:"smartcontract_address"`         // 스마트컨트랙트주소
	BizWltAddr      string        `json:"biz_wallet_address"`            // 업무지갑주소
	TrsnId          string        `json:"transaction_id"`                // 트랜잭션ID
	NftTknId        string        `json:"nft_token_id"`                  // NFT토큰ID
	Regdt           string        `json:"registdate"`                    // 등록일
	Moddt           string        `json:"moddate"`                       // 수정일
	CartNftCtgrList []CartNftCtgr `json:"cartl_nft_catgy_list" gorm:"-"` // 카르텔NFT카테고리목록
	CartNftKindList []CartNftKind `json:"cartl_nft_kind_list" gorm:"-"`  // 카르텔NFT종류목록
	CartNftStList   []CartNftSt   `json:"cartl_nft_state_list" gorm:"-"` // 카르텔NFT상태목록
}

// 카르텔NFT정보저장 요청
type CartNftInfoSave struct {
	AdmnNo       string `json:"admin_number" binding:"required"`          // 관리자번호
	CartNftNo    string `json:"cartl_nft_number" binding:"required"`      // 카르텔NFT번호
	NftKindNo    string `json:"nft_kind_number" binding:"omitempty"`      // NFT종류번호
	NftCtgrNo    string `json:"nft_catgy_number" binding:"omitempty"`     // NFT카테고리번호
	CartNftStCd  string `json:"cartl_nft_state_code" binding:"omitempty"` // 카르텔NFT상태코드
	CartNftDestn string `json:"cartl_nft_desctn" binding:"omitempty"`     // 카르텔NFT설명
}

// 카르텔NFT거래목록조회 요청
type CartNftTrscListInq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                 // 관리자번호
	CartNftNo       string `json:"cartl_nft_number" binding:"required"`             // 카르텔NFT번호
	TrscDvCd        string `json:"transaction_div_code" binding:"omitempty"`        // 거래구분코드
	NftTrscStCd     string `json:"nft_transaction_state_code" binding:"omitempty"`  // NFT거래상태코드
	NftTrscNo       string `json:"nft_transaction_number" binding:"omitempty"`      // NFT거래번호
	NftTrscTrmStrdt string `json:"nft_transaction_term_startdt" binding:"required"` // NFT거래기간시작일
	NftTrscTrmEnddt string `json:"nft_transaction_term_enddate" binding:"required"` // NFT거래기간종료일
	MmbNm           string `json:"member_name" binding:"omitempty"`                 // 회원명
	WltAddr         string `json:"wallet_address" binding:"omitempty"`              // 지갑주소
	PageNo          int64  `json:"page_number" binding:"required"`                  // 페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                   // 페이지당출력레코드수
}

type CartNftTrsc struct {
	Trddy       string `json:"trdigday"`                   // 거래일
	TrscDvNm    string `json:"transaction_div_name"`       // 거래구분명
	NftTrscStCd string `json:"nft_transaction_state_code"` // NFT거래상태코드
	NftTrscStNm string `json:"nft_transaction_state_name"` // NFT거래상태명
	NftTrscNo   string `json:"nft_transaction_number"`     // NFT거래번호
	TnsfMmbNick string `json:"transfer_member_nickname"`   // 양도회원닉네임
	UdtkMmbNick string `json:"undertake_member_nickname"`  // 양수회원닉네임
	TrscCoinQnt string `json:"transaction_coin_quantity"`  // 거래코인수량
	LegtTrscAmt string `json:"leglter_transaction_amount"` // 법정화폐거래금액
}

// 카르텔NFT거래목록조회 회신
type CartNftTrscListInqReply struct {
	CartNftTrscList []CartNftTrsc        `json:"cartl_nft_transaction_list"` // 카르텔NFT거래목록
	PageInfo        *page.SimplyPageInfo `json:"page_info"`                  // 페이지정보
}

// 카르텔NFT상세정보조회 요청
type CartNftTrscDtlsInfoInq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`               // 관리자번호
	NftTrscNo   string `json:"nft_transaction_number" binding:"required"`     // NFT거래번호
	NftTrscStCd string `json:"nft_transaction_state_code" binding:"required"` // NFT거래상태코드
}

// 카르텔NFT상세정보조회 회신
type CartNftTrscDtlsInfoInqReply struct {
	Trddy           string `json:"trdigday"`                         // 거래일
	TrscDvNm        string `json:"transaction_div_name"`             // 거래구분명
	NftTrscNo       string `json:"nft_transaction_number"`           // NFT거래번호
	TnsfMmbNick     string `json:"transfer_member_nickname"`         // 양도회원닉네임
	UdtkMmbNick     string `json:"undertake_member_nickname"`        // 양수회원닉네임
	NftPmtTypNm     string `json:"nft_payment_type_name"`            // NFT결제유형명
	TrscBlkchnDvNm  string `json:"transaction_blockchain_div_name"`  // 거래블록체인구분명
	TrscCoinTknQnt  string `json:"transaction_coin_token_quantity"`  // 거래코인토큰수량
	TrscCommCoinQnt string `json:"transaction_commis_coin_quantity"` // 거래수수료코인수량
	PchTrsnId       string `json:"purchase_transaction_id"`          // 구매트랜잭션ID
	LegtPmtMetdDvNm string `json:"leglter_payment_mthd_div_name"`    // 법정화폐결제수단구분명
	LegtPmtMetdNm   string `json:"leglter_payment_mthd_name"`        // 법정화폐결제수단명
	LegtTrscAmt     string `json:"leglter_transaction_amount"`       // 법정화폐거래금액
	LegtPmtApvNo    string `json:"leglter_payment_approval_number"`  // 법정화폐결제승인번호
	PgTrscNo        string `json:"pg_transaction_number"`            // PG거래번호
	TrscCpldt       string `json:"transaction_compdt"`               // 거래완료일
	NftTrscStNm     string `json:"nft_transaction_state_name"`       // NFT거래상태명
	InoutDvNm       string `json:"insouts_div_name"`                 // 내외부구분명
	TnsfWltAddr     string `json:"transfer_wallet_address"`          // 양도지갑주소
	UdtkWltAddr     string `json:"undertake_wallet_address"`         // 양수지갑주소
	TrscCoinTknNm   string `json:"transaction_coin_token_name"`      // 거래코인토큰명
	PlfrmTrmsComm   string `json:"platform_tranmsn_commis"`          // 플랫폼전송수수료
	PmtMetdRegNo    string `json:"payment_mthd_reg_number"`          // 결제수단등록번호
	LegtItlmMmsCnt  string `json:"leglter_installment_months_count"` // 법정화폐할부개월수
	LegtTrsnNo      string `json:"leglter_transaction_number"`       // 법정화폐트랜잭션번호
	PgOrdrNo        string `json:"pg_order_number"`                  // PG주문번호
}

// 카르텔NFT선물목록조회 요청
type CartNftGftListInq struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                  // 관리자번호
	CartNftNo       string `json:"cartl_nft_number" binding:"required"`              // 카르텔NFT번호
	GftTrscTrmStrdt string `json:"gift_transaction_term_startdt" binding:"required"` // 선물거래기간시작일
	GftTrscTrmEnddt string `json:"gift_transaction_term_enddate" binding:"required"` // 선물거래기간종료일
	PageNo          int64  `json:"page_number" binding:"required"`                   // 페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                    // 페이지당출력레코드수
}

type CartNftGft struct {
	Trddy  string `json:"trdigday"`           // 거래일
	TrscNo string `json:"transaction_number"` // 거래번호
	StNm   string `json:"state_name"`         // 상태명
	TnsfNm string `json:"transfer_name"`      // 양도명
	UdtkNm string `json:"undertake_name"`     // 양수명
}

// 카르텔NFT선물목록조회 회신
type CartNftGftListInqReply struct {
	CartNftGftList []CartNftGft         `json:"cartl_nft_gift_list"` // 카르텔NFT선물목록
	PageInfo       *page.SimplyPageInfo `json:"page_info"`           // 페이지정보
}

// 카르텔판매상품목록조회 요청
type CartSalePrdListInq struct {
	AdmnNo     string `json:"admin_number" binding:"required"` // 관리자번호
	CartNm     string `json:"cartl_name" binding:"omitempty"`  // 카르텔명
	PageNo     int64  `json:"page_number" binding:"required"`  // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`   // 페이지당출력레코드수
}

type CartSalePrd struct {
	NftSaleNo      string `json:"nft_sl_number"`                // NFT판매번호
	CartNm         string `json:"cartl_name"`                   // 카르텔명
	SaleNm         string `json:"sl_name"`                      // 판매명
	SaleStrdt      string `json:"sl_startdt"`                   // 판매시작일
	SaleEnddt      string `json:"sl_enddate"`                   // 판매종료일
	SaleRsvYn      string `json:"sl_reserve_fg"`                // 판매예약여부
	SaleQnt        int64  `json:"sl_quantity"`                  // 판매수량
	SaleCpltQnt    int64  `json:"sl_compl_quantity"`            // 판매완료수량
	CaovQnt        int64  `json:"carovr_quantity"`              // 이월수량
	BefCaovQnt     int64  `json:"before_carovr_quantity"`       // 전이월수량
	BefCaovCpltQnt int64  `json:"before_carovr_compl_quantity"` // 전이월완료수량
	TotSaleQnt     int64  `json:"tot_sl_quantity"`              // 총판매수량
}

// 카르텔판매상품목록조회 회신
type CartSalePrdListInqReply struct {
	CartSalePrdList []CartSalePrd        `json:"cartl_sl_prod_list"` // 카르텔판매상품목록             //총판매수량
	PageInfo        *page.SimplyPageInfo `json:"page_info"`          // 페이지정보
}

// 판매예약회원엑셀등록 요청
type SaleRsvMmbExlReg struct {
	AdmnNo         string `json:"admin_number" binding:"required"`        // 관리자번호
	NftSaleNo      string `json:"nft_sl_number" binding:"required"`       // NFT판매번호
	ExlFileUrlPath string `json:"excel_file_url_path" binding:"required"` // 엑셀파일URL경로
}

// 판매예약업로드회원목록조회 요청
type SaleRsvUpldMmbListInq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`   // 관리자번호
	NftSaleNo  string `json:"nft_sl_number" binding:"required"`  // NFT판매번호
	MmbNo      string `json:"member_number" binding:"omitempty"` // 회원번호
	Nick       string `json:"nickname" binding:"omitempty"`      // 닉네임
	CphoneNo   string `json:"mphone_number" binding:"omitempty"` // 휴대폰번호
	Eml        string `json:"email" binding:"omitempty"`         // 이메일
	PageNo     int64  `json:"page_number" binding:"required"`    // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`     // 페이지당출력레코드수
}

type SaleRsvMmb struct {
	MmbNo    string `json:"member_number"`  // 회원번호
	RegStNm  string `json:"reg_state_name"` //등록상태명
	MmbNm    string `json:"member_name"`    // 회원명
	CphoneNo string `json:"mphone_number"`  // 휴대폰번호
	Eml      string `json:"email"`          // 이메일
	RegSeq   int64  `json:"reg_seq"`        // 등록SEQ
}

// 판매예약업로드회원목록조회 회신
type SaleRsvUpldMmbListInqReply struct {
	SaleRsvMmbList []SaleRsvMmb         `json:"sl_reserve_member_list"` // 판매예약회원목록
	PageInfo       *page.SimplyPageInfo `json:"page_info"`              // 페이지정보
}

// 판매예약회원목록조회 요청
type SaleRsvMmbListInq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`   // 관리자번호
	NftSaleNo  string `json:"nft_sl_number" binding:"required"`  // NFT판매번호
	MmbNo      string `json:"member_number" binding:"omitempty"` // 회원번호
	Nick       string `json:"nickname" binding:"omitempty"`      // 닉네임
	CphoneNo   string `json:"mphone_number" binding:"omitempty"` // 휴대폰번호
	Eml        string `json:"email" binding:"omitempty"`         // 이메일
	PageNo     int64  `json:"page_number" binding:"required"`    // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`     // 페이지당출력레코드수
}

// 판매예약회원목록조회 회신
type SaleRsvMmbListInqReply struct {
	SaleRsvMmbList []SaleRsvMmb         `json:"sl_reserve_member_list"` // 판매예약회원목록
	PageInfo       *page.SimplyPageInfo `json:"page_info"`              // 페이지정보
}

// 판매예약회원목록등록 요청
type SaleRsvMmbListReg struct {
	AdmnNo         string       `json:"admin_number" binding:"required"`            // 관리자번호
	NftSaleNo      string       `json:"nft_sl_number" binding:"required"`           // NFT판매번호
	SaleRsvMmbList []SaleRsvMmb `json:"sl_reserve_member_list" binding:"omitempty"` // 판매예약회원목록
}

// 판매예약등록회원목록조회 요청
type SaleRsvRegMmbListInq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`   // 관리자번호
	NftSaleNo  string `json:"nft_sl_number" binding:"required"`  // NFT판매번호
	MmbNo      string `json:"member_number" binding:"omitempty"` // 회원번호
	Nick       string `json:"nickname" binding:"omitempty"`      // 닉네임
	CphoneNo   string `json:"mphone_number" binding:"omitempty"` // 휴대폰번호
	Eml        string `json:"email" binding:"omitempty"`         // 이메일
	PageNo     int64  `json:"page_number" binding:"required"`    // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`     // 페이지당출력레코드수
}

// 판매예약등록회원목록조회 회신
type SaleRsvRegMmbListInqReply struct {
	SaleRsvMmbList []SaleRsvMmb         `json:"sl_reserve_member_list"` // 판매예약회원목록
	PageInfo       *page.SimplyPageInfo `json:"page_info"`              // 페이지정보
}

// 판매예약등록회원목록삭제 요청
type SaleRsvRegMmbListDel struct {
	AdmnNo            string       `json:"admin_number" binding:"required"`                // 관리자번호
	NftSaleNo         string       `json:"nft_sl_number" binding:"required"`               // NFT판매번호
	SaleRsvRegMmbList []SaleRsvMmb `json:"sl_reserve_reg_member_list" binding:"omitempty"` // 판매예약등록회원목록
}

type SaleRsvUpldRegMmb struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	RegSeq int64  `json:"reg_seq" binding:"omitempty"`      //등록SEQ
}

// 판매예약업로드등록회원목록삭제 요청
type SaleRsvUpldRegMmbListDel struct {
	AdmnNo                string              `json:"admin_number" binding:"required"`                       //관리자번호
	NftSaleNo             string              `json:"nft_sl_number" binding:"required"`                      //NFT판매번호
	SaleRsvUpldRegMmbList []SaleRsvUpldRegMmb `json:"sl_reserve_upload_reg_member_list" binding:"omitempty"` //판매예약업로드등록회원목록
}

// 판매예약업로드회원목록등록 요청
type SaleRsvUpldMmbListReg struct {
	AdmnNo    string `json:"admin_number" binding:"required"`  //관리자번호
	NftSaleNo string `json:"nft_sl_number" binding:"required"` //NFT판매번호
}

// 카르텔스마트컨트랙트목록조회 요청
type CartSmctrtListInqReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`             // 관리자번호
	CartNm       string `json:"cartl_name" binding:"omitempty"`              // 카르텔명
	SmctrtStCd   string `json:"smartcontract_state_code" binding:"required"` // 스마트컨트랙트상태코드
	BlkchnDvCd   string `json:"blockchain_div_code" binding:"required"`      // 블록체인구분코드
	CartSmctrtCd string `json:"cartl_smartcontract_code" binding:"required"` // 카르텔스마트컨트랙트코드
	SmctrtNm     string `json:"smartcontract_name" binding:"omitempty"`      // 스마트컨트랙트명
	SmctrtAddr   string `json:"smartcontract_address" binding:"omitempty"`   // 스마트컨트랙트주소
	PageNo       int64  `json:"page_number" binding:"required"`              // 페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`               // 페이지당출력레코드수
}

// 카르텔스마트컨트랙트목록조회 회신
type CartSmctrtListInqReply struct {
	CartSmctrtList []CartSmctrt         `json:"cartl_smartcontract_list"` // 카르텔스마트컨트랙트목록
	PageInfo       *page.SimplyPageInfo `json:"page_info"`                // 페이지정보
}

type CartSmctrt struct {
	CartNm       string `json:"cartl_name"`               // 카르텔명
	CartNo       string `json:"cartl_number"`             // 카르텔번호
	SmctrtNo     string `json:"smartcontract_number"`     // 스마트컨트랙트번호
	SmctrtStNm   string `json:"smartcontract_state_name"` // 스마트컨트랙트상태명
	BlkchnDvNm   string `json:"blockchain_div_name"`      // 블록체인구분명
	CartSmctrtNm string `json:"cartl_smartcontract_name"` // 카르텔스마트컨트랙트명
	SmctrtNm     string `json:"smartcontract_name"`       // 스마트컨트랙트명
	SmctrtAddr   string `json:"smartcontract_address"`    // 스마트컨트랙트주소
}

// 카르텔스마트컨트랙트상세정보조회 요청
type CartSmctrtDtlsInfoInq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`         // 관리자번호
	CartNo   string `json:"cartl_number" binding:"required"`         // 카르텔번호
	SmctrtNo string `json:"smartcontract_number" binding:"required"` // 스마트컨트랙트번호
}

// 카르텔스마트컨트랙트상세정보조회 회신
type CartSmctrtDtlsInfoInqReply struct {
	CartNo       string `json:"cartl_number"`             // 카르텔번호
	SmctrtNo     string `json:"smartcontract_number"`     // 스마트컨트랙트번호
	SmctrtStCd   string `json:"smartcontract_state_code"` // 스마트컨트랙트상태코드
	BlkchnDvCd   string `json:"blockchain_div_code"`      // 블록체인구분코드
	CartSmctrtCd string `json:"cartl_smartcontract_code"` // 카르텔스마트컨트랙트코드
	SmctrtNm     string `json:"smartcontract_name"`       // 스마트컨트랙트명
	SmctrtAddr   string `json:"smartcontract_address"`    // 스마트컨트랙트주소
	AbiFilePath  string `json:"abi_file_path"`            // ABI파일경로
}

// 카르텔스마트컨트랙트신규등록 요청
type CartSmctrtNewReg struct {
	AdmnNo       string `json:"admin_number" binding:"required"`             // 관리자번호
	CartNo       string `json:"cartl_number" binding:"required"`             // 카르텔번호
	SmctrtStCd   string `json:"smartcontract_state_code" binding:"required"` // 스마트컨트랙트상태코드
	BlkchnDvCd   string `json:"blockchain_div_code" binding:"required"`      // 블록체인구분코드
	CartSmctrtCd string `json:"cartl_smartcontract_code" binding:"required"` // 카르텔스마트컨트랙트코드
	SmctrtNm     string `json:"smartcontract_name" binding:"required"`       // 스마트컨트랙트명
	SmctrtAddr   string `json:"smartcontract_address" binding:"required"`    // 스마트컨트랙트주소
	AbiFilePath  string `json:"abi_file_path" binding:"required"`            // ABI파일경로
	TrsnId       string `json:"transaction_id" binding:"required"`           // 트랜잭션ID
}

// 카르텔스마트컨트랙트저장 요청
type CartSmctrtSave struct {
	AdmnNo       string `json:"admin_number" binding:"required"`             // 관리자번호
	CartNo       string `json:"cartl_number" binding:"required"`             // 카르텔번호
	SmctrtNo     string `json:"smartcontract_number" binding:"required"`     // 스마트컨트랙트번호
	SmctrtStCd   string `json:"smartcontract_state_code" binding:"required"` // 스마트컨트랙트상태코드
	BlkchnDvCd   string `json:"blockchain_div_code" binding:"required"`      // 블록체인구분코드
	CartSmctrtCd string `json:"cartl_smartcontract_code" binding:"required"` // 카르텔스마트컨트랙트코드
	SmctrtNm     string `json:"smartcontract_name" binding:"required"`       // 스마트컨트랙트명
	SmctrtAddr   string `json:"smartcontract_address" binding:"required"`    // 스마트컨트랙트주소
	AbiFilePath  string `json:"abi_file_path" binding:"required"`            // ABI파일경로
	TrsnId       string `json:"transaction_id" binding:"required"`           // 트랜잭션ID
}

// 카르텔스마트컨트랙트삭제 요청
type CartSmctrtDel struct {
	AdmnNo   string `json:"admin_number" binding:"required"`         // 관리자번호
	CartNo   string `json:"cartl_number" binding:"required"`         // 카르텔번호
	SmctrtNo string `json:"smartcontract_number" binding:"required"` // 스마트컨트랙트번호
}

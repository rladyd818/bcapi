package nft

// pagination관련 요청
type PageInfoReq struct {
	PageNo     int64 `json:"page_number" binding:"required"` // 페이지번호
	Pagerecnum int64 `json:"pagerecnum" binding:"required"`  // 페이지당출력레코드수
}

// NewNftTknIdInfo : 신규 NFT 토큰 ID
type NewNftTknIdInfo struct {
	NftTknId int64 `json:"nft_token_id" gorm:"column:nft_tkn_id"` // 신규 NFT 토큰 ID
}

// 클레이튼주소정보조회 요청
type KlytAddrInfoInq struct {
	MmbNo      string `json:"member_number" binding:"required"`       // 회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` // 블록체인구분코드
}

// 클레이튼주소정보조회 응답
type KlytAddrInfoInqReply struct {
	WltAddr string `json:"wallet_address"` // 지갑주소
}

// 클레이튼주소정보조회 요청
type AddrInfoInq struct {
	MmbNo      string `json:"member_number" binding:"required"`       // 회원번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` // 블록체인구분코드
}

// 클레이튼주소정보조회 응답
type AddrInfoInqReply struct {
	WltAddr string `json:"wallet_address"` // 지갑주소
}

// 선물목록조회 겹치는 부분
type NftCrdGftTrscList struct {
	GftDtm   string `json:"gift_daytime" gorm:"column:gft_trddy"`    // 선물일시
	FromNick string `json:"from_nickname" gorm:"column:nick"`        // FROM닉네임
	ToNick   string `json:"to_nickname" gorm:"column:nick"`          // TO닉네임
	StNm     string `json:"state_name" gorm:"column:gft_trsc_st_cd"` // 상태명
}

// 선물목록조회 요청
type GftListInq struct {
	MmbNo    string `json:"member_number" binding:"required"`   // 회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` // NFT카드번호
	PageInfoReq
}

// 선물목록조회 응답
type GftListInqReqInfoReply struct {
	NftCrdGftTrscList []NftCrdGftTrscList `json:"nft_card_gift_transaction_list"` // NFT카드선물거래목록
	// bmlcommon.PageInfo                     //페이지정보
}

// NFT거래목록조회 겹치는 부분
type NftCrdTrscList struct {
	DptwdlDtm string `json:"deptwidal_daytime" gorm:"column:trddy"`    // 입출금일시
	TrscId    string `json:"transaction_id" gorm:"column:pch_trsn_id"` // 거래ID
	ToNick    string `json:"to_nickname" gorm:"column:nick"`           // TO닉네임
	StNm      string `json:"state_name" gorm:"column:nft_trsc_st_cd"`  // 상태명
}

// NFT거래목록조회 요청
type NftTrscListInq struct {
	MmbNo    string `json:"member_number" binding:"required"`   // 회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` // NFT카드번호
	PageInfoReq
}

// NFT거래목록조회 응답
type NftTrscListInqReply struct {
	NftCrdTrscList []NftCrdTrscList `json:"nft_card_transaction_list"` // NFT카드거래목록
	// bmlcommon.PageInfo                  //페이지정보
}

// 클레이튼마피아NFT상세정보조회 요청
type KlytMafNftDtlsInfo struct {
	MmbNo    string `json:"member_number" binding:"required"`    // 회원번호
	NftCrdNo string `json:"nft_card_number" binding:"omitempty"` // NFT카드번호
}

// 클레이튼마피아NFT상세정보조회의 카드정보부분
type KlytMafNftCrdInfo struct {
	NftCrdIssNo  string `json:"nft_card_issue_number"`   // NFT카드발행번호
	NftCrdNm     string `json:"nft_card_name"`           // NFT카드명
	NftCrdDestn  string `json:"nft_card_desctn"`         // NFT카드설명
	NftCrdImgUrl string `json:"nft_card_img_url"`        // NFT카드이미지URL
	NftCrdDvCd   string `json:"nft_card_div_code"`       // NFT카드구분코드
	NftCrdGrdCd  string `json:"nft_card_grade_code"`     // NFT카드등급코드
	NftCrdAfltCd string `json:"nft_card_affiliate_code"` // NFT카드계열코드
	MainCrdYn    string `json:"main_card_fg"`            // 메인카드여부
	OwnrNick     string `json:"owner_nickname"`          // 소유자닉네임
	SmctrtAddr   string `json:"smartcontract_address"`   // 스마트컨트랙트주소
	NftTknId     string `json:"nft_token_id"`            // NFT토큰ID
	StkYn        string `json:"stakg_fg"`                // 스테이킹여부
	CertKy       string `json:"certfc_key"`              // 인증키
}

// 클레이튼마피아NFT상세정보조회 응답
type KlytMafNftDtlsInfoInqReply struct {
	KlytMafNftCrdInfo
	NftCrdGftTrscList []NftCrdGftTrscList `json:"nft_card_gift_transaction_list"` // NFT카드선물거래목록
	NftCrdTrscList    []NftCrdTrscList    `json:"nft_card_transaction_list"`      // NFT카드거래목록
}

// 카르텔NFT상세정보조회 요청
type CartNftDtlsInfoInq struct {
	MmbNo     string `json:"member_number" binding:"required"`    // 회원번호
	CartNftNo string `json:"cartl_nft_number" binding:"required"` // 카르텔NFT번호
}

type CartNftInfo struct {
	CartNftNo         string `json:"cartl_nft_number"`        // 카르텔NFT번호
	CartNftImgUrl     string `json:"cartl_nft_img_url"`       // 카르텔NFT이미지URL
	CartNftNm         string `json:"cartl_nft_name"`          // 카르텔NFT명
	CartNftDestn      string `json:"cartl_nft_desctn"`        // 카르텔NFT설명
	CartNftKindNm     string `json:"cartl_nft_kind_name"`     // 카르텔NFT종류명
	CartNftKindImgUrl string `json:"cartl_nft_kind_img_url"`  // 카르텔NFT종류이미지URL
	CartNftCtgrNm     string `json:"cartl_nft_catgy_name"`    // 카르텔NFT카테고리명
	CartNftCtgrImgUrl string `json:"cartl_nft_catgy_img_url"` // 카르텔NFT카테고리이미지URL
	OwnrNick          string `json:"owner_nickname"`          // 소유자닉네임
	SmctrtAddr        string `json:"smartcontract_address"`   // 스마트컨트랙트주소
	NftTknId          string `json:"nft_token_id"`            // NFT토큰ID
	NftSwpYn          string `json:"nft_swap_fg"`             // NFT스왑여부
	BlkchnDvCd        string `json:"blockchain_div_code"`     // 블록체인구분코드
	CoinTknCd         string `json:"coin_token_code"`         // 코인토큰코드
	CoinTknNm         string `json:"coin_token_name"`         // 코인토큰명
}

// 카르텔NFT상세정보조회의 거래목록
type CartNftTrscList struct {
	DptwdlDtm string `json:"deptwidal_daytime"` // 입출금일시
	TrscId    string `json:"transaction_id"`    // 거래ID
	ToNick    string `json:"to_nickname"`       // TO닉네임
	StNm      string `json:"state_name"`        // 상태명
}

// 카르텔NFT상세정보조회의 선물거래목록
type CartNftGftTrscList struct {
	GftDtm   string `json:"gift_daytime"`  // 선물일시
	FromNick string `json:"from_nickname"` // FROM닉네임
	ToNick   string `json:"to_nickname"`   // TO닉네임
	StNm     string `json:"state_name"`    // 상태명
}

// 카르텔NFT상세정보조회 회신
type CartNftDtlsInfoInqReply struct {
	CartNftInfo
	CartNftTrscList    []CartNftTrscList    `json:"cartl_nft_transaction_list"`      // 카르텔NFT거래목록
	CartNftGftTrscList []CartNftGftTrscList `json:"cartl_nft_gift_transaction_list"` // 카르텔NFT선물거래목록
}

// 마피아NFT상세정보조회 요청
type MafNftDtlsInfo struct {
	MmbNo    string `json:"member_number" binding:"required"`    // 회원번호
	NftCrdNo string `json:"nft_card_number" binding:"omitempty"` // NFT카드번호
}

// 마피아NFT상세정보조회의 카드정보부분
type MafNftCrdInfo struct {
	NftCrdIssNo  string `json:"nft_card_issue_number"`   // NFT카드발행번호
	NftCrdNm     string `json:"nft_card_name"`           // NFT카드명
	NftCrdDestn  string `json:"nft_card_desctn"`         // NFT카드설명
	NftCrdImgUrl string `json:"nft_card_img_url"`        // NFT카드이미지URL
	NftCrdDvCd   string `json:"nft_card_div_code"`       // NFT카드구분코드
	NftCrdGrdCd  string `json:"nft_card_grade_code"`     // NFT카드등급코드
	NftCrdAfltCd string `json:"nft_card_affiliate_code"` // NFT카드계열코드
	MainCrdYn    string `json:"main_card_fg"`            // 메인카드여부
	OwnrNick     string `json:"owner_nickname"`          // 소유자닉네임
	SmctrtAddr   string `json:"smartcontract_address"`   // 스마트컨트랙트주소
	NftTknId     string `json:"nft_token_id"`            // NFT토큰ID
	StkYn        string `json:"stakg_fg"`                // 스테이킹여부
	CertKy       string `json:"certfc_key"`              // 인증키
}

// 마피아NFT상세정보조회 응답
type MafNftDtlsInfoInqReply struct {
	MafNftCrdInfo
	NftCrdGftTrscList []NftCrdGftTrscList `json:"nft_card_gift_transaction_list"` // NFT카드선물거래목록
	NftCrdTrscList    []NftCrdTrscList    `json:"nft_card_transaction_list"`      // NFT카드거래목록
}

type CartNftGftListInq struct {
	MmbNo      string `json:"member_number" binding:"required"`    // 회원번호
	CartNftNo  string `json:"cartl_nft_number" binding:"required"` // 카르텔NFT번호
	PageNo     int64  `json:"page_number" binding:"required"`      // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`       // 페이지당출력레코드수
}

type CartNftGftListInqReply struct {
	CartNftGftTrscList []CartNftGftTrscList `json:"cartl_nft_gift_transaction_list"` // 카르텔NFT선물거래목록
}

type CartNftTrscListInq struct {
	MmbNo      string `json:"member_number" binding:"required"`    // 회원번호
	CartNftNo  string `json:"cartl_nft_number" binding:"required"` // 카르텔NFT번호
	PageNo     int64  `json:"page_number" binding:"required"`      // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`       // 페이지당출력레코드수
}

type CartNftTrscListInqReply struct {
	CartNftTrscList []CartNftTrscList `json:"cartl_nft_transaction_list"` // 카르텔NFT거래목록
}

// Klaytn유틸리티NFT정보조회 요청
type KlytUtltyNftDtlsInfoInq struct {
	MmbNo    string `json:"member_number" binding:"required"`   // 회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` // NFT카드번호
}

// Klaytn유틸리티NFT정보조회 응답
type KlytUtltyNftDtlsInfoInqReply struct {
	NftCrdNm       string `json:"nft_card_name"`         // NFT카드명
	NftCrdDestn    string `json:"nft_card_desctn"`       // NFT카드설명
	NftCrdImgUrl   string `json:"nft_card_img_url"`      // NFT카드이미지URL
	UtltyCrdMontYn string `json:"utilty_card_mount_fg"`  // 유틸리티카드장착여부
	OwnrNick       string `json:"owner_nickname"`        // 소유자닉네임
	SmctrtAddr     string `json:"smartcontract_address"` // 스마트컨트랙트주소
	NftTknId       string `json:"nft_token_id"`          // NFT토큰ID
}

// NFT메인정보조회 - 마피아카드정보
type MafCrdInfo struct {
	MafNftCrdNo     string `json:"mafi_nft_card_number" gorm:"column:nft_crd_no"`              // 마피아NFT카드번호
	MafNftCrdNm     string `json:"mafi_nft_card_name" gorm:"column:nft_crd_nm"`                // 마피아NFT카드명
	MafNftCrdImgUrl string `json:"mafi_nft_card_img_url" gorm:"column:img_logic_path"`         // 마피아NFT카드이미지URL
	MafNftCrdDvCd   string `json:"mafi_nft_card_div_code" gorm:"column:nft_crd_dv_cd"`         // 마피아NFT카드구분코드
	MafNftCrdGrdCd  string `json:"mafi_nft_card_grade_code" gorm:"column:nft_crd_grd_cd"`      // 마피아NFT카드등급코드
	MafNftCrdAfltCd string `json:"mafi_nft_card_affiliate_code" gorm:"column:nft_crd_aflt_cd"` // 마피아NFT카드계열코드
}

// NFT메인정보조회 - 유틸리티카드목록
type UtltyCrdList struct {
	UtltyNftCrdNo     string `json:"utilty_nft_card_number" gorm:"column:nft_crd_no"`      // 유틸리티NFT카드번호
	UtltyNftCrdImgUrl string `json:"utilty_nft_card_img_url" gorm:"column:img_logic_path"` // 유틸리티NFT카드이미지URL
}

// NFT메인정보조회 - 보유마피아카드목록
type HoldMafCrdList struct {
	NftCrdNo     string `json:"nft_card_number" gorm:"column:nft_crd_no"`              // NFT카드번호
	NftCrdNm     string `json:"nft_card_name" gorm:"column:nft_crd_nm"`                // NFT카드명
	NftCrdImgUrl string `json:"nft_card_img_url" gorm:"column:img_logic_path"`         // NFT카드이미지URL
	NftCrdDvCd   string `json:"nft_card_div_code" gorm:"column:nft_crd_dv_cd"`         // NFT카드구분코드
	NftCrdGrdCd  string `json:"nft_card_grade_code" gorm:"column:nft_crd_grd_cd"`      // NFT카드등급코드
	NftCrdAfltCd string `json:"nft_card_affiliate_code" gorm:"column:nft_crd_aflt_cd"` // NFT카드계열코드
	ProfSettpYn  string `json:"profle_settup_fg"`
	StkYn        string `json:"stakg_fg" gorm:"column:stk_yn"` // 스테이킹여부
}

// NFT메인정보조회 - 보유카르텔NFT목록
type HoldCartNftList struct {
	CartNftNo         string `json:"cartl_nft_number"`        // 카르텔NFT번호
	CartNftImgUrl     string `json:"cartl_nft_img_url"`       // 카르텔NFT이미지URL
	CartNftNm         string `json:"cartl_nft_name"`          // 카르텔NFT명
	CartNftKindNm     string `json:"cartl_nft_kind_name"`     // 카르텔NFT종류명
	CartNftKindImgUrl string `json:"cartl_nft_kind_img_url"`  // 카르텔NFT종류이미지URL
	CartNftCtgrNm     string `json:"cartl_nft_catgy_name"`    // 카르텔NFT카테고리명
	CartNftCtgrImgUrl string `json:"cartl_nft_catgy_img_url"` // 카르텔NFT카테고리이미지URL
}

// NFT메인정보조회 요청
type NftMainInfoInq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

// NFT메인정보조회 응답
type NftMainInfoInqReply struct {
	MafCrdInfo      `json:"mafi_card_info"` // 마피아카드정보
	UtltyCrdList    []UtltyCrdList          `json:"utilty_card_list"`       // 유틸리티카드목록
	HoldMafCrdList  []HoldMafCrdList        `json:"holding_mafi_card_list"` // 보유마피아카드목록
	HoldCartNftList []HoldCartNftList       `json:"holding_cartl_nft_list"` // 보유카르텔NFT목록
}

// 회원유틸리티NFT카드목록
type UtltyNftCrdList struct {
	UtltyNftCrdNo     string `json:"utilty_nft_card_number" gorm:"column:nft_crd_no"`       // 유틸리티NFT카드번호
	UtltyNftCrdNm     string `json:"utilty_nft_card_name" gorm:"column:nft_crd_nm"`         // 유틸리티NFT카드명
	UtltyNftCrdImgUrl string `json:"utilty_nft_card_img_url" gorm:"column:img_logic_path"`  // 유틸리티NFT카드이미지URL
	NftCrdDvCd        string `json:"nft_card_div_code" gorm:"column:nft_crd_dv_cd"`         // NFT카드구분코드
	NftCrdGrdCd       string `json:"nft_card_grade_code" gorm:"column:nft_crd_grd_cd"`      // NFT카드등급코드
	NftCrdAfltCd      string `json:"nft_card_affiliate_code" gorm:"column:nft_crd_aflt_cd"` // NFT카드계열코드
	UtltyCrdMontYn    string `json:"utilty_card_mount_fg" gorm:"utlty_crd_mont_yn"`         // 유틸리티카드장착여부
	// StkYn             string `json:"stakg_fg" gorm:"column:stk_yn"`                         //스테이킹여부
}

// 회원유틸리티NFT카드목록조회 요청
type MmbUtltyNftCrdListInq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
	PageInfoReq
}

// 회원유틸리티NFT카드목록조회 응답
type MmbUtltyNftCrdListInqReply struct {
	UtltyNftCrdList []UtltyNftCrdList `json:"utilty_nft_card_list"` // 유틸리티NFT카드목록
	// bmlcommon.PageInfo                   //페이지정보
}

// 회원유틸리티NFT카드등록
type MmbUtltyNftCrdRegInq struct {
	MmbNo         string `json:"member_number" binding:"required"`          // 회원번호
	UtltyNftCrdNo string `json:"utilty_nft_card_number" binding:"required"` // 유틸리티NFT카드번호
	RegRlsYn      string `json:"reg_release_fg" binding:"required"`         // 등록해제여부
}

// 선물요청
type GftReq struct {
	MmbNo           string `json:"member_number" binding:"required"`           // 회원번호
	GftMmbNo        string `json:"gift_member_number" binding:"required"`      // 선물회원번호
	NftCrdNo        string `json:"nft_card_number" binding:"required"`         // NFT카드번호
	Pin_No          string `json:"pinnumber" binding:"required"`               // 핀번호
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` // 구글OTP인증번호
}

// 선물요청
type GftReq_v2 struct {
	MmbNo    string `json:"member_number" binding:"required"`      // 회원번호
	GftMmbNo string `json:"gift_member_number" binding:"required"` // 선물회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"`    // NFT카드번호
	Pin_No   string `json:"pinnumber" binding:"required"`          // 핀번호
}

// 카르텔NFT선물요청
type CartNftGftReq struct {
	MmbNo           string `json:"member_number" binding:"required"`           // 회원번호
	GftMmbNo        string `json:"gift_member_number" binding:"required"`      // 선물회원번호
	CartNftNo       string `json:"cartl_nft_number" binding:"required"`        // 카르텔NFT번호
	Pin_No          string `json:"pinnumber" binding:"required"`               // 핀번호
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` // 구글OTP인증번호
}

// 카르텔NFT선물요청
type CartNftGftReq_v2 struct {
	MmbNo     string `json:"member_number" binding:"required"`      // 회원번호
	GftMmbNo  string `json:"gift_member_number" binding:"required"` // 선물회원번호
	CartNftNo string `json:"cartl_nft_number" binding:"required"`   // 카르텔NFT번호
	Pin_No    string `json:"pinnumber" binding:"required"`          // 핀번호
}

// NFT거래요청 요청
type NftTrscReq struct {
	MmbNo           string `json:"member_number" binding:"required"`           // 회원번호
	NftCrdNo        string `json:"nft_card_number" binding:"required"`         // NFT카드번호
	Pin_No          string `json:"pinnumber" binding:"required"`               // 핀번호
	WltAddr         string `json:"wallet_address" binding:"required"`          // 지갑주소
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` // 구글OTP인증번호
}

// NFT거래요청 응답
type NftTrscReqReply struct {
	NftCrdNo string `json:"nft_card_number"` // NFT카드번호
	TrsnId   string `json:"transaction_id"`  // 트랜잭션ID
	NftTknId string `json:"nft_token_id"`    // NFT토큰ID
}

// NftCrdMingReq : NFT카드민팅 요청
type NftCrdMingReq struct {
	MmbNo          string `json:"member_number" binding:"required"`           // 회원번호
	NftCrdDvCd     string `json:"nft_card_div_code" binding:"required"`       // NFT카드구분코드
	NftCrdGrdCd    string `json:"nft_card_grade_code" binding:"required"`     // NFT카드등급코드
	NftCrdAfltCd   string `json:"nft_card_affiliate_code" binding:"required"` // NFT카드계열코드
	NftCrdNm       string `json:"nft_card_name" binding:"required"`           // NFT카드명
	NftCrdDestn    string `json:"nft_card_desctn" binding:"required"`         // NFT카드설명
	NftCrdStCd     string `json:"nft_card_state_code" binding:"required"`     // NFT카드상태코드
	BlkchnDvCd     string `json:"blockchain_div_code" binding:"required"`     // 블록체인구분코드
	TrsnId         string `json:"transaction_id" binding:"omitempty"`         // 트랜잭션ID
	UtltyCrdMontYn string `json:"utilty_card_mount_fg" binding:"required"`    // 유틸리티카드장착여부
	NftCrdImgUrl   string `json:"nft_card_img_url" binding:"required"`        // NFT카드이미지URL
	SmctrtCd       string `json:"smartcontract_code" binding:"required"`      // 스마트컨트랙트코드
}

// NftCrdMingReply : NFT카드민팅 회신
type NftCrdMingReply struct {
	NftCrdNo string `json:"nft_card_number"` // NFT카드번호
	TrsnId   string `json:"transaction_id"`  // 트랜잭션ID
	NftTknId int64  `json:"nft_token_id"`    // NFT토큰ID
}

// 프로필NFT카드저장요청 요청
type ProfNftCrdSaveReq struct {
	MmbNo    string `json:"member_number" binding:"required"`   // 회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` // NFT카드번호
}

// 카르텔NFT거래요청 요청
type CartNftTrscReq struct {
	MmbNo           string `json:"member_number" binding:"required"`           // 회원번호
	CartNftNo       string `json:"cartl_nft_number" binding:"required"`        // 카르텔NFT번호         //NFT카드번호
	Pin_No          string `json:"pinnumber" binding:"required"`               // 핀번호
	WltAddr         string `json:"wallet_address" binding:"required"`          // 지갑주소
	GoglOtimpCertNo string `json:"gogle_otp_certfc_number" binding:"required"` // 구글OTP인증번호
}

// 카르텔NFT거래요청 응답
type CartNftTrscReqReply struct {
	CartNftNo string `json:"cartl_nft_number"` // 카르텔NFT번호
	TrsnId    string `json:"transaction_id"`   // 트랜잭션ID
	NftTknId  string `json:"nft_token_id"`     // NFT토큰ID
}

// RpsNftSettpReq - 대표NFT설정요청
type RpsNftSettpReq struct {
	MmbNo      string `json:"member_number" binding:"required"`      // 회원번호
	NftCrdNo   string `json:"nft_card_number" binding:"required"`    // NFT카드번호
	NftCrdDvCd string `json:"nft_card_div_code" binding:"omitempty"` // NFT카드구분코드
}

// NftTrscCommInqReq - NFT거래수수료조회 요청
type NftTrscCommInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`          // 회원번호
	RcvWltAddr string `json:"receive_wallet_address" binding:"required"` // 입금지갑주소
}

// NftTrscCommInqReply - NFT거래수수료조회 응답
type NftTrscCommInqReply struct {
	TrmsComm string `json:"tranmsn_commis"` // 전송수수료
}

// CartNftTrscCommInqReq - 카르텔NFT거래수수료조회 요청
type CartNftTrscCommInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`          // 회원번호
	RcvWltAddr string `json:"receive_wallet_address" binding:"required"` // 입금지갑주소
	CartNftNo  string `json:"cartl_nft_number" binding:"required"`       // 카르텔NFT번호
}

// CartNftTrscCommInqReply - 카르텔NFT거래수수료조회 응답
type CartNftTrscCommInqReply struct {
	TrmsComm string `json:"tranmsn_commis"` // 전송수수료
}

// SwpPosbNftListInqReq - 스왑가능NFT목록조회 요청
type SwpPosbNftListInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

// SwpPosbNftListInqReply - 스왑가능NFT목록조회 응답
type SwpPosbNftListInqReply struct {
	HoldCartNftList []HoldCartNft `json:"holding_cartl_nft_list"`    // 보유카르텔NFT목록
	HoldExtnNftList []HoldExtnNft `json:"holding_external_nft_list"` // 보유외부NFT목록
}

// HoldCartNft - 보유카르텔NFT
type HoldCartNft struct {
	CartNftNo         string `json:"cartl_nft_number"`       // 카르텔NFT번호
	CartNftImgUrl     string `json:"cartl_nft_img_url"`      // 카르텔NFT이미지URL
	CartNftNm         string `json:"cartl_nft_name"`         // 카르텔NFT명
	CartNftKindNm     string `json:"cartl_nft_kind_name"`    // 카르텔NFT종류명
	CartNftKindImgUrl string `json:"cartl_nft_kind_img_url"` // 카르텔NFT종류이미지URL
}

// HoldExtnNft - 보유외부NFT
type HoldExtnNft struct {
	ExtnNftNo     string `json:"external_nft_number"`  // 외부NFT번호
	ExtnNftImgUrl string `json:"external_nft_img_url"` // 외부NFT이미지URL
}

// NftSwpInfoInqReq - NFT스왑정보조회 요청
type NftSwpInfoInqReq struct {
	MmbNo     string `json:"member_number" binding:"required"`    // 회원번호
	CartNftNo string `json:"cartl_nft_number" binding:"required"` // 카르텔NFT번호
}

// NftSwpInfoInqReply - NFT스왑정보조회 응답
type NftSwpInfoInqReply struct {
	CartNftNm         string `json:"cartl_nft_name"`               // 카르텔NFT명
	CartNftImgUrl     string `json:"cartl_nft_img_url"`            // 카르텔NFT이미지URL
	CartNftKindNm     string `json:"cartl_nft_kind_name"`          // 카르텔NFT종류명
	CartNftKindImgUrl string `json:"cartl_nft_kind_img_url"`       // 카르텔NFT종류이미지URL
	SwpNftRpsNm       string `json:"swap_nft_representation_name"` // 스왑NFT대표명
}

// NftSwpReq - NFT스왑 요청
type NftSwpReq struct {
	MmbNo     string `json:"member_number" binding:"required"`    // 회원번호
	Pin_No    string `json:"pinnumber" binding:"required"`        // 핀번호
	CartNftNo string `json:"cartl_nft_number" binding:"required"` // 카르텔NFT번호
}

// NftSwpReply - NFT스왑 응답
type NftSwpReply struct {
	SwpNftNo         string `json:"swap_nft_number"`       // 스왑NFT번호
	SwpNftNm         string `json:"swap_nft_name"`         // 스왑NFT명
	SwpNftImgUrl     string `json:"swap_nft_img_url"`      // 스왑NFT이미지URL
	SwpNftKindNm     string `json:"swap_nft_kind_name"`    // 스왑NFT종류명
	SwpNftKindImgUrl string `json:"swap_nft_kind_img_url"` // 스왑NFT종류이미지URL
}

// NftPmtPtclListInqReq - NFT결제내역목록조회 요청
type NftPmtPtclListInqReq struct {
	MmbNo   string `json:"member_number" binding:"required"`       // 회원번호
	PmtStCd string `json:"payment_state_code" binding:"omitempty"` // 결제상태코드
	SrchYr  string `json:"search_year" binding:"omitempty"`        // 검색연도
}

// NftPmtPtclListInqReply - NFT결제내역목록조회 응답
type NftPmtPtclListInqReply struct {
	NftPmtPtclList []NftPmtPtcl `json:"nft_payment_particulars_list"` // NFT결제내역목록
}

type NftPmtPtcl struct {
	NftPmtNo     string `json:"nft_payment_number"`       // NFT결제번호
	SaleTypCd    string `json:"sl_type_code"`             // 판매유형코드
	SaleTypNm    string `json:"sl_type_name"`             // 판매유형명
	NftSaleNm    string `json:"nft_sl_name"`              // NFT판매명
	TotPmtNftQnt string `json:"tot_payment_nft_quantity"` // 총결제NFT수량
	PmtMetdCd    string `json:"payment_mthd_code"`        // 결제수단코드
	PmtMetdNm    string `json:"payment_mthd_name"`        // 결제수단명
	PmtAmt       string `json:"payment_amount"`           // 결제금액
	PmtQnt       string `json:"payment_quantity"`         // 결제수량
	PmtStCd      string `json:"payment_state_code"`       // 결제상태코드
	PmtStNm      string `json:"payment_state_name"`       // 결제상태명
	Pmtdt        string `json:"pmtdate"`                  // 결제일
	PmtCancldt   string `json:"payment_canceldate"`       // 결제취소일
}

// NftPmtDtlsPtclInqReq - NFT결제상세내역조회 요청
type NftPmtDtlsPtclInqReq struct {
	MmbNo    string `json:"member_number" binding:"required"`      // 회원번호
	NftPmtNo string `json:"nft_payment_number" binding:"required"` // NFT결제번호
}

// NftPmtDtlsPtclInqReply - NFT결제상세내역조회 응답
type NftPmtDtlsPtclInqReply struct {
	ComInfo     ComInfo     `json:"common_info" binding:"required"`           // 공통정보
	CoinPmtInfo CoinPmtInfo `json:"coin_payment_info" binding:"omitempty"`    // 코인결제정보
	PintPmtInfo PintPmtInfo `json:"point_payment_info" binding:"omitempty"`   // 포인트결제정보
	LegtPmtInfo LegtPmtInfo `json:"leglter_payment_info" binding:"omitempty"` // 법정화폐결제정보
}

// NftPmtDtlsPtclInqReply - NFT결제상세내역조회 응답
type ComInfo struct {
	SaleTypCd    string   `json:"sl_type_code"`              // 판매유형코드
	SaleTypNm    string   `json:"sl_type_name"`              // 판매유형명
	NftSaleNm    string   `json:"nft_sl_name"`               // NFT판매명
	PmtMetdCd    string   `json:"payment_mthd_code"`         // 결제수단코드
	TotPmtNftQnt string   `json:"tot_payment_nft_quantity"`  // 총결제NFT수량
	PmtNftList   []PmtNft `json:"payment_nft_list" gorm:"-"` // 결제NFT목록
}

type CoinPmtInfo struct {
	TrscNo    string `json:"transaction_number"`    // 거래번호
	PmtMetdCd string `json:"payment_mthd_code"`     // 결제수단코드
	PmtMetdNm string `json:"payment_mthd_name"`     // 결제수단명
	PmtQnt    string `json:"payment_quantity"`      // 결제수량
	DcQnt     string `json:"dc_quantity"`           // 할인수량
	LstPmtQnt string `json:"last_payment_quantity"` // 최종결제수량
	PmtStCd   string `json:"payment_state_code"`    // 결제상태코드
	PmtDtm    string `json:"payment_daytime"`       // 결제일시
	PmtCanDtm string `json:"payment_ccl_daytime"`   // 결제취소일시
}

type PintPmtInfo struct {
	TrscNo    string `json:"transaction_number"`    // 거래번호
	PmtMetdCd string `json:"payment_mthd_code"`     // 결제수단코드
	PmtMetdNm string `json:"payment_mthd_name"`     // 결제수단명
	PmtQnt    string `json:"payment_quantity"`      // 결제수량
	DcQnt     string `json:"dc_quantity"`           // 할인수량
	LstPmtQnt string `json:"last_payment_quantity"` // 최종결제수량
	PmtStCd   string `json:"payment_state_code"`    // 결제상태코드
	PmtDtm    string `json:"payment_daytime"`       // 결제일시
	PmtCanDtm string `json:"payment_ccl_daytime"`   // 결제취소일시
}

type LegtPmtInfo struct {
	TrscNo     string `json:"transaction_number"`       // 거래번호
	PmtMetdCd  string `json:"payment_mthd_code"`        // 결제수단코드
	PmtMetdNm  string `json:"payment_mthd_name"`        // 결제수단명
	CrdNm      string `json:"card_name"`                // 카드명
	ApvNo      string `json:"approval_number"`          // 승인번호
	ItlmMmsCnt string `json:"installment_months_count"` // 할부개월수
	PmtAmt     string `json:"payment_amount"`           // 결제금액
	DcAmt      string `json:"dc_amount"`                // 할인금액
	LstPmtAmt  string `json:"last_payment_amount"`      // 최종결제금액
	PmtStCd    string `json:"payment_state_code"`       // 결제상태코드
	PmtDtm     string `json:"payment_daytime"`          // 결제일시
	PmtCanDtm  string `json:"payment_ccl_daytime"`      // 결제취소일시
}

type PmtNft struct {
	CartNftNo string `json:"cartl_nft_number"` // 카르텔NFT번호
	CartNftNm string `json:"cartl_nft_name"`   // 카르텔NFT명
}

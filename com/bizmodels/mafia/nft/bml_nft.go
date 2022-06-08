package nft

// 선물목록조회 겹치는 부분
type Intogiftquiry struct {
	GftDtm   string `json:"gift_daytime" gorm:"gft_trddy"`        //선물일시
	FromNick string `json:"from_nickname" gorm:"udtk_mmb_reg_id"` //FROM닉네임
	ToNick   string `json:"to_nickname" gorm:"tnsf_mmb_reg_id"`   //TO닉네임
	StNm     string `json:"state_name" gorm:"gft_trsc_st_cd"`     //상태명
}

// 선물목록조회 요청
type Giftlistinquiry struct {
	MmbNo      string `json:"member_number" binding:"required"`   //회원번호
	NftCrdNo   string `json:"nft_card_number" binding:"required"` //NFT카드번호
	PageNo     string `json:"page_number" binding:"required"`     //페이지번호
	Pagerecnum string `json:"pagerecnum" binding:"required"`      //페이지당출력레코드수
}

// 선물목록조회 응답
type Giftlistinquiryres struct {
	NftCrdGftTrscList []Intogiftquiry `json:"nft_card_gift_transaction_list"` //NFT카드선물거래목록
	TotRecCnt         string          `json:"tot_record_count"`               //총레코드수
	TotPageCnt        string          `json:"tot_page_count"`                 //총페이지수
	Page              string          `json:"page"`                           //페이지
	BefPage           string          `json:"before_page"`                    //전페이지
	NextPage          string          `json:"next_page"`                      //다음페이지
}

// NFT거래목록조회 겹치는 부분
type IntoNftquiry struct {
	DptwdlDtm string `json:"deptwidal_daytime"` //입출금일시
	TrscId    string `json:"transaction_id"`    //거래ID
	ToNick    string `json:"to_nickname"`       //TO닉네임
	StNm      string `json:"state_name"`        //상태명
}

// NFT거래목록조회 요청
type Nfttransactionlistinquiry struct {
	MmbNo      string `json:"member_number" binding:"required"`   //회원번호
	NftCrdNo   string `json:"nft_card_number" binding:"required"` //NFT카드번호
	PageNo     string `json:"page_number" binding:"required"`     //페이지번호
	Pagerecnum string `json:"pagerecnum" binding:"required"`      //페이지당출력레코드수
}

// NFT거래목록조회 응답
type Nfttransactionlistinquiryres struct {
	NftCrdTrscList []IntoNftquiry `json:"nft_card_transaction_list"` //NFT카드거래목록
	TotRecCnt      string         `json:"tot_record_count"`          //총레코드수
	TotPageCnt     string         `json:"tot_page_count"`            //총페이지수
	Page           string         `json:"page"`                      //페이지
	BefPage        string         `json:"before_page"`               //전페이지
	NextPage       string         `json:"next_page"`                 //다음페이지
}

// 클레이튼마피아NFT상세정보조회 요청
type Klaytnmafinftdetilinfoinquiry struct {
	MmbNo    string `json:"member_number" binding:"required"`    //회원번호
	NftCrdNo string `json:"nft_card_number" binding:"omitempty"` //NFT카드번호
}

// 클레이튼마피아NFT상세정보조회 응답
type Klaytnmafinftdetilinfoinquiryres struct {
	NftCrdNm          string          `json:"nft_card_name"`                  //NFT카드명
	NftCrdDestn       string          `json:"nft_card_desctn"`                //NFT카드설명
	OwnrNick          string          `json:"owner_nickname"`                 //소유자닉네임
	SmctrtAddr        string          `json:"smartcontract_address"`          //스마트컨트랙트주소
	NftTknId          string          `json:"nft_token_id"`                   //NFT토큰ID
	NftCrdGftTrscList []Intogiftquiry `json:"nft_card_gift_transaction_list"` //NFT카드선물거래목록
	NftCrdTrscList    []IntoNftquiry  `json:"nft_card_transaction_list"`      //NFT카드거래목록
}

// Klaytn유틸리티NFT정보조회 요청
type Klaytnutiltynftinfoinquiry struct {
	MmbNo    string `json:"member_number" binding:"required"`   //회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` //NFT카드번호
}

// Klaytn유틸리티NFT정보조회 응답
type Klaytnutiltynftinfoinquiryres struct {
	NftCrdNm    string `json:"nft_card_name"`         //NFT카드명
	NftCrdDestn string `json:"nft_card_desctn"`       //NFT카드설명
	OwnrNick    string `json:"owner_nickname"`        //소유자닉네임
	SmctrtAddr  string `json:"smartcontract_address"` //스마트컨트랙트주소
	NftTknId    string `json:"nft_token_id"`          //NFT토큰ID
}

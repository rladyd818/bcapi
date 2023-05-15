package stk

import (
	"time"

	"github.com/shopspring/decimal"
)

// Klaytn스테이킹요청 요청
type KlytStkReq struct {
	MmbNo    string `json:"member_number" binding:"required"`   //회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` //NFT카드번호
}

// Klaytn스테이킹해제 요청
type KlytStkRls struct {
	MmbNo    string `json:"member_number" binding:"required"`   //회원번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` //NFT카드번호
	Pin_No   string `json:"pinnumber" binding:"required"`       //핀번호
}

// 스테이킹메인정보조회 요청
type StkMainInfoInq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 스테이킹메인정보조회 응답
type StkMainInfoInqReply struct {
	TotRwrdTknQnt  string `json:"tot_reward_token_quantity"`   //총보상토큰수량
	TodyRwrdTknQnt string `json:"today_reward_token_quantity"` //오늘보상토큰수량
	StkCoinCnt     string `json:"stakg_coin_count"`            //스테이킹코인수
}

// 스테이킹메인정보조회_v2 요청
type StkMainInfoInq_v2 struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 스테이킹메인정보조회_v2 응답
type StkMainInfoInqReply_v2 struct {
	TotRwrdTknQnt  string          `json:"tot_reward_token_quantity"`   //총보상토큰수량
	TodyRwrdTknQnt string          `json:"today_reward_token_quantity"` //오늘보상토큰수량
	StkCoinCnt     string          `json:"stakg_coin_count"`            //스테이킹코인수
	StkNftCrdList  []StkNftCrdList `json:"stakg_nft_card_list"`         //스테이킹NFT카드목록
	StkCartNftList []StkCartNft    `json:"stakg_cartl_nft_list"`        //스테이킹카르텔NFT목록
}

// 스테이킹NFT목록조회 - 스테이킹NFT카드목록
type StkNftCrdList struct {
	NftCrdNo     string `json:"nft_card_number" gorm:"column:nft_crd_no"`      //NFT카드번호
	NftCrdImgUrl string `json:"nft_card_img_url" gorm:"column:img_logic_path"` //NFT카드이미지URL
}

// 스테이킹NFT목록조회 요청
type StkNftListInq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 스테이킹NFT목록조회 응답
type StkNftListInqReply struct {
	StkNftCrdList []StkNftCrdList `json:"stakg_nft_card_list"` //스테이킹NFT카드목록
	// bmlcommon.PageInfo                 //페이지정보
}

// 스테이킹이력목록조회 - 스테이킹NFT카드보상목록
type StkNftCrdRwrdList struct {
	RwrdDtm    string `json:"reward_daytime" gorm:"column:regdt"`                //보상일시
	RwrdTknQnt string `json:"reward_token_quantity" gorm:"column:rwrd_coin_qnt"` //보상토큰수량
}

// 스테이킹이력목록조회 요청
type StkHistListInq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 스테이킹이력목록조회 응답
type StkHistListInqReply struct {
	StkNftCrdRwrdList []StkNftCrdRwrdList `json:"stakg_nft_card_reward_list"` //스테이킹NFT카드보상목록
	// bmlcommon.PageInfo                     //페이지정보
}

// 스테이킹보상인출정보요청
type StkRwrdWitdrInfoReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 스테이킹보상인출정보회신
type StkRwrdWitdrInfoReply struct {
	WitdrPosbCoinTknQnt decimal.Decimal `json:"wthdwl_possible_coin_token_quantity"` //인출가능코인토큰수량
}

// 스테이킹보상인출요청정보
type StkRwrdWitdrReqInfo struct {
	MmbNo              string `json:"member_number" binding:"required"`                      //회원번호
	Pin_No             string `json:"pinnumber" binding:"required"`                          //핀번호
	WitdrReqCoinTknQnt string `json:"wthdwl_request_coin_token_quantity" binding:"required"` //인출요청코인토큰수량
}

// 스테이킹보상인출내역요청
type StkRwrdWitdrPtclReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 스테이킹보상인출내역회신 - 보상인출내역목록
type RwrdWitdrPtclList struct {
	WitdrReqdt      time.Time `json:"wthdwl_requestdate"`         //인출요청일
	WitdrCpldt      time.Time `json:"wthdwl_compdt"`              //인출완료일
	WitdrCoinTknQnt string    `json:"wthdwl_coin_token_quantity"` //인출코인토큰수량
}

// 스테이킹보상인출내역회신
type StkRwrdWitdrPtclReply struct {
	RwrdWitdrPtclList []RwrdWitdrPtclList `json:"reward_wthdwl_particulars_list"` //보상인출내역목록
}

// 스테이킹이력목록조회 요청
type StkHistListInq_v2 struct {
	MmbNo      string `json:"member_number" binding:"required"`         //회원번호
	NftCrdNo   string `json:"nft_card_number" gorm:"column:nft_crd_no"` //NFT카드번호
	PageNo     int64  `json:"page_number" binding:"required"`           //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`            //페이지당출력레코드수
}

// 스테이킹이력목록조회 응답
type StkHistListInqReply_v2 struct {
	NftCrdNm          string              `json:"nft_card_name"`                       //NFT카드명
	NftCrdDestn       string              `json:"nft_card_desctn"`                     //NFT카드설명
	NftCrdImgUrl      string              `json:"nft_card_img_url"`                    //NFT카드이미지URL
	NftCrdDvCd        string              `json:"nft_card_div_code"`                   //NFT카드구분코드
	NftCrdGrdCd       string              `json:"nft_card_grade_code"`                 //NFT카드등급코드
	NftCrdAfltCd      string              `json:"nft_card_affiliate_code"`             //NFT카드계열코드
	StkNftCrdRwrdList []StkNftCrdRwrdList `json:"stakg_nft_card_reward_list" gorm:"-"` //스테이킹NFT카드보상목록
}

// 카르텔NFT스테이킹요청 요청
type CartNftStkReq struct {
	MmbNo     string `json:"member_number" binding:"required"`    //회원번호
	CartNftNo string `json:"cartl_nft_number" binding:"required"` //카르텔NFT번호
}

// 카르텔NFT스테이킹해제 요청
type CartNftStkRls struct {
	MmbNo     string `json:"member_number" binding:"required"`    //회원번호
	CartNftNo string `json:"cartl_nft_number" binding:"required"` //카르텔NFT번호
	Pin_No    string `json:"pinnumber" binding:"required"`        //핀번호
}

// // 카르텔NFT스테이킹메인정보조회 요청
// type CartNftStkMainInfoInq struct {
// 	MmbNo      string `json:"member_number" binding:"required"` //회원번호
// 	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
// 	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
// }

type StkCartNft struct {
	CartNftNo         string `json:"cartl_nft_number"`        //카르텔NFT번호
	CartNftImgUrl     string `json:"cartl_nft_img_url"`       //카르텔NFT이미지URL
	CartNftNm         string `json:"cartl_nft_name"`          //카르텔NFT명
	CartNftKindNm     string `json:"cartl_nft_kind_name"`     //카르텔NFT종류명
	CartNftKindImgUrl string `json:"cartl_nft_kind_img_url"`  //카르텔NFT종류이미지URL
	CartNftCtgrNm     string `json:"cartl_nft_catgy_name"`    //카르텔NFT카테고리명
	CartNftCtgrImgUrl string `json:"cartl_nft_catgy_img_url"` //카르텔NFT카테고리이미지URL
}

// // 카르텔NFT스테이킹메인정보조회 응답
// type CartNftStkMainInfoInqReply struct {
// 	TotRwrdTknQnt  string       `json:"tot_reward_token_quantity"`   //총보상토큰수량
// 	TodyRwrdTknQnt string       `json:"today_reward_token_quantity"` //오늘보상토큰수량
// 	StkCoinCnt     string       `json:"stakg_coin_count"`            //스테이킹코인수
// 	StkCartNftList []StkCartNft `json:"stakg_cartl_nft_list"`        //스테이킹카르텔NFT목록
// }

// 카르텔NFT스테이킹내역목록조회 요청
type CartNftStkPtclListInq struct {
	MmbNo      string `json:"member_number" binding:"required"`    //회원번호
	CartNftNo  string `json:"cartl_nft_number" binding:"required"` //카르텔NFT번호
	PageNo     int64  `json:"page_number" binding:"required"`      //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`       //페이지당출력레코드수
}

type StkCartNftRwrd struct {
	RwrdDtm    string `json:"reward_daytime"`        //보상일시
	RwrdTknQnt string `json:"reward_token_quantity"` //보상토큰수량
}

// 카르텔NFT스테이킹내역목록조회 회신
type CartNftStkPtclListInqReply struct {
	CartNftNo          string           `json:"cartl_nft_number"`                     //카르텔NFT번호
	CartNftImgUrl      string           `json:"cartl_nft_img_url"`                    //카르텔NFT이미지URL
	CartNftNm          string           `json:"cartl_nft_name"`                       //카르텔NFT명
	CartNftDestn       string           `json:"cartl_nft_desctn"`                     //카르텔NFT설명
	CartNftKindNm      string           `json:"cartl_nft_kind_name"`                  //카르텔NFT종류명
	CartNftKindImgUrl  string           `json:"cartl_nft_kind_img_url"`               //카르텔NFT종류이미지URL
	CartNftCtgrNm      string           `json:"cartl_nft_catgy_name"`                 //카르텔NFT카테고리명
	CartNftCtgrImgUrl  string           `json:"cartl_nft_catgy_img_url"`              //카르텔NFT카테고리이미지URL
	StkCartNftRwrdList []StkCartNftRwrd `json:"stakg_cartl_nft_reward_list" gorm:"-"` //스테이킹카르텔NFT보상목록
}

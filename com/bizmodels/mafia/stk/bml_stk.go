package stk

import (
	bmlcommon "bcapi/com/bizmodels/common"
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

// 스테이킹NFT목록조회 - 스테이킹NFT카드목록
type StkNftCrdList struct {
	NftCrdNo     string `json:"nft_card_number" gorm:"column:nft_crd_no"`     //NFT카드번호
	NftCrdImgUrl string `json:"nft_card_img_url" gorm:"column:img_phyc_path"` //NFT카드이미지URL
}

// 스테이킹NFT목록조회 요청
type StkNftListInq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 스테이킹NFT목록조회 응답
type StkNftListInqReply struct {
	StkNftCrdList []StkNftCrdList        `json:"stakg_nft_card_list"` //스테이킹NFT카드목록
	PageInfo      bmlcommon.PageDtlsInfo `json:"page_info"`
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
	StkNftCrdRwrdList []StkNftCrdRwrdList    `json:"stakg_nft_card_reward_list"` //스테이킹NFT카드보상목록
	PageInfo          bmlcommon.PageDtlsInfo `json:"page_info"`
}

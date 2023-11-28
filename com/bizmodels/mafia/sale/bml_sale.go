package sale

// NonPrgrNftSaleInqReq 미진행NFT판매조회 요청
type NonPrgrNftSaleInqReq struct {
	MmbNo         string `json:"member_number" binding:"required"`       // 회원번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
}

// NonPrgrNftSaleInqReply 미진행NFT판매조회 응답
type NonPrgrNftSaleInqReply struct {
	NftSaleNm          string           `json:"nft_sl_name" `                   // NFT판매명
	SaleStCd           string           `json:"sl_state_code" `                 // 판매상태코드
	SaleStNm           string           `json:"sl_state_name"`                  // 판매상태명
	SaleStrdt          string           `json:"sl_startdt"`                     // 판매시작일
	SaleEnddt          string           `json:"sl_enddate"`                     // 판매종료일
	CartNo             string           `json:"cartl_number"`                   // 카르텔번호
	CartNm             string           `json:"cartl_name"`                     // 카르텔명
	SaleQnt            string           `json:"sl_quantity"`                    // 판매수량
	SaleCpltQnt        string           `json:"sl_compl_quantity"`              // 판매완료수량
	SaleGud            string           `json:"sl_guide"`                       // 판매안내
	CartNftSaleImgList []CartNftSaleImg `json:"cartl_nft_sl_img_list" gorm:"-"` // 카르텔NFT판매이미지목록
}

// CartNftSaleComInfo 카르텔NFT판매공통정보
type CartNftSaleComInfo struct {
	SaleStCd           string           `json:"sl_state_code" `                 // 판매상태코드
	SaleStNm           string           `json:"sl_state_name"`                  // 판매상태명
	NftSaleNm          string           `json:"nft_sl_name" `                   // NFT판매명
	SaleStrdt          string           `json:"sl_startdt"`                     // 판매시작일
	SaleEnddt          string           `json:"sl_enddate"`                     // 판매종료일
	CartNo             string           `json:"cartl_number"`                   // 카르텔번호
	CartNm             string           `json:"cartl_name"`                     // 카르텔명
	SaleQnt            string           `json:"sl_quantity"`                    // 판매수량
	SaleCpltQnt        string           `json:"sl_compl_quantity"`              // 판매완료수량
	SaleGud            string           `json:"sl_guide"`                       // 판매안내
	CartNftSaleImgList []CartNftSaleImg `json:"cartl_nft_sl_img_list" gorm:"-"` // 카르텔NFT판매이미지목록
}

// 판매이미지분할목록
type SaleImgPatList struct {
	ImgIdx      int64  `json:"img_indexnumber"` //이미지순번
	ImgFilePath string `json:"img_file_path"`   // 이미지파일경로
}

// CartNftSaleImg 카르텔NFT판매이미지
type CartNftSaleImg struct {
	XpsPsnCd       string           `json:"exposure_position_code"`       // 노출위치코드
	ImgResolCd     string           `json:"img_resolu_code"`              // 이미지해상도코드
	SaleImgPatList []SaleImgPatList `json:"sl_img_partial_list" gorm:"-"` //판매이미지분할목록
}

// CartNftSaleListImg 카르텔NFT판매목록이미지
type CartNftSaleListImg struct {
	XpsPsnCd        string `json:"exposure_position_code"` // 노출위치코드
	ImgResolCd      string `json:"img_resolu_code"`        // 이미지해상도코드
	SaleImgFilePath string `json:"sl_img_file_path"`       // 판매이미지파일경로
}

// 카르텔NFT판매목록조회 요청
type CartNftSaleListInq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

type CartNftSale struct {
	CartNo             string `json:"cartl_number"`        // 카르텔번호
	CartNftSaleNo      string `json:"cartl_nft_sl_number"` // 카르텔NFT판매번호
	CartNm             string `json:"cartl_name"`          // 카르텔명
	SaleNm             string `json:"sl_name"`             // 판매명
	SalePrice          string `json:"sl_price"`            // 판매가격
	SaleStrdt          string `json:"sl_startdt"`          // 판매시작일
	SaleEnddt          string `json:"sl_enddate"`          // 판매종료일
	CartNftSaleListImg        // 카르텔NFT판매이미지목록
	SaleStCd           string `json:"sl_state_code"` // 판매상태코드
	SaleStNm           string `json:"sl_state_name"` // 판매상태명

}

// 카르텔NFT판매목록조회 회신
type CartNftSaleListInqReply struct {
	CartNftSaleList []CartNftSale `json:"cartl_nft_sl_list"` // 카르텔NFT판매목록
}

// 카르텔NFT구매상세정보조회 요청
type CartNftPchDtlsInfoInq struct {
	MmbNo         string `json:"member_number" binding:"required"`       // 회원번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
}

type Crdtcrd struct {
	PmtMetdNo    string `json:"payment_mthd_number"`            // 결제수단번호
	PmtMetdNm    string `json:"payment_mthd_name"`              // 결제수단명
	RpsPmtMetdYn string `json:"representation_payment_mthd_fg"` // 대표결제수단여부
}

type PmtMetd struct {
	PmtMnyCd        string `json:"payment_money_code"`           // 결제화폐코드
	PmtMnyNm        string `json:"payment_money_name"`           // 결제화폐명
	SalePriceQnt    string `json:"sl_price_quantity"`            // 판매가격수량
	LstPmtAmtQnt    string `json:"last_payment_amount_quantity"` // 최종결제금액수량
	PmtAmtQnt       string `json:"payment_amount_quantity"`      // 결제금액수량
	DcMthdCd        string `json:"dc_method_code"`               // 할인방식코드
	DcMthdNm        string `json:"dc_method_name"`               // 할인방식명
	DcAmtQnt        string `json:"dc_amount_quantity"`           // 할인금액수량
	Vat             int64  `json:"vat"`                          // 부가가치세
	IosIapPriceId   string `json:"ios_inapp_price_id"`           // IOS인앱가격ID
	AndidIapPriceId string `json:"android_inapp_price_id"`       // 안드로이드인앱가격ID
}

// 카르텔NFT구매상세정보조회 회신
type CartNftPchDtlsInfoInqReply struct {
	CartNftSaleNo string `json:"cartl_nft_sl_number"` // 카르텔NFT판매번호
	CartNftSaleComInfo
	SaleBascPrice int64     `json:"sl_basic_price"`    // 판매기준가격
	CrdtcrdList   []Crdtcrd `json:"creditcard_list"`   // 신용카드목록
	PmtMetdList   []PmtMetd `json:"payment_mthd_list"` // 결제수단목록
}

// 카르텔NFT구매 요청
type CartNftPch struct {
	MmbNo         string `json:"member_number" binding:"required"`                // 회원번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"`          // 카르텔NFT판매번호
	Pin_No        string `json:"pinnumber" binding:"required"`                    // 핀번호
	PchQnt        int64  `json:"purchase_quantity" binding:"required"`            // 구매수량
	SalePriceQnt  string `json:"sl_price_quantity" binding:"required"`            // 판매가격수량
	PmtMnyCd      string `json:"payment_money_code" binding:"required"`           // 결제화폐코드
	PmtMetdNo     string `json:"payment_mthd_number" binding:"omitempty"`         // 결제수단번호
	LstPmtAmtQnt  string `json:"last_payment_amount_quantity" binding:"required"` // 최종결제금액수량
	PmtAmtQnt     string `json:"payment_amount_quantity" binding:"required"`      // 결제금액수량
	DcAmtQnt      string `json:"dc_amount_quantity" binding:"omitempty"`          // 할인금액수량
	Vat           int64  `json:"vat" binding:"omitempty"`                         // 부가가치세
}

type CartNftPchInfo struct {
	CartNftNo         string `json:"cartl_nft_number"`        // 카르텔NFT번호
	CartNftImgUrl     string `json:"cartl_nft_img_url"`       // 카르텔NFT이미지URL
	CartNftKindNm     string `json:"cartl_nft_kind_name"`     // 카르텔NFT종류명
	CartNftKindImgUrl string `json:"cartl_nft_kind_img_url"`  // 카르텔NFT종류이미지URL
	CartNftCtgrNm     string `json:"cartl_nft_catgy_name"`    // 카르텔NFT카테고리명
	CartNftCtgrImgUrl string `json:"cartl_nft_catgy_img_url"` // 카르텔NFT카테고리이미지URL
	PmtAmtQnt         string `json:"payment_amount_quantity"` // 결제금액수량
}

// 카르텔NFT구매 회신
type CartNftPchReply struct {
	CartNftPchList []CartNftPchInfo `json:"cartl_nft_purchase_list"`      // 카르텔NFT구매목록
	PmtMnyNm       string           `json:"payment_money_name"`           // 결제화폐명
	LstPmtAmtQnt   string           `json:"last_payment_amount_quantity"` // 최종결제금액수량
}

// 카르텔NFT인앱구매검증 요청
type CartNftIapPchVrfc struct {
	MmbNo         string `json:"member_number" binding:"required"`       // 회원번호
	PchTkn        string `json:"purchase_token" binding:"required"`      // 구매토큰
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
}

// 카르텔NFT인앱구매검증 회신
type CartNftIapPchVrfcReply struct {
	CartNftPchList []CartNftPchInfo `json:"cartl_nft_purchase_list"`      // 카르텔NFT구매목록
	PmtMnyNm       string           `json:"payment_money_name"`           // 결제화폐명
	LstPmtAmtQnt   string           `json:"last_payment_amount_quantity"` // 최종결제금액수량
}

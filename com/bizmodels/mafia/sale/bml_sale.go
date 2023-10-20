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

// CartNftSaleImg 카르텔NFT판매이미지
type CartNftSaleImg struct {
	CartNftSaleImgNo string `json:"cartl_nft_sl_img_number"` // 카르텔NFT판매이미지번호
	XpsPsnCd         string `json:"exposure_position_code"`  // 노출위치코드
	SaleImgFilePath  string `json:"sl_img_file_path"`        // 판매이미지파일경로
}

// 카르텔NFT판매목록조회 요청
type CartNftSaleListInq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

type CartNftSale struct {
	CartNo        string `json:"cartl_number"`        //카르텔번호
	CartNftSaleNo string `json:"cartl_nft_sl_number"` //카르텔NFT판매번호
	CartNm        string `json:"cartl_name"`          //카르텔명
	SaleNm        string `json:"sl_name"`             //판매명
	SalePrice     string `json:"sl_price"`            //판매가격
	SaleStrdt     string `json:"sl_startdt"`          //판매시작일
	SaleEnddt     string `json:"sl_enddate"`          //판매종료일
	SaleStCd      string `json:"sl_state_code"`       //판매상태코드
	SaleStNm      string `json:"sl_state_name"`       //판매상태명
}

// 카르텔NFT판매목록조회 회신
type CartNftSaleListInqReplay struct {
	CartNftSaleList []CartNftSale `json:"cartl_nft_sl_list"` //카르텔NFT판매목록
}

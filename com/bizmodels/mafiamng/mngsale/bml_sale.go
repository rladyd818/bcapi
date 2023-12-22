package mngsale

import (
	"bcapi/lib/utility/page"
)

// 판매관리목록조회 요청
type SaleMgntListInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`                    // 관리자번호
	CartNm             string `json:"cartl_name" binding:"omitempty"`                     // 카르텔명
	SaleNm             string `json:"sl_name" binding:"omitempty"`                        // 판매명
	SaleTypCd          string `json:"sl_type_code" binding:"omitempty"`                   // 판매유형코드
	SaleStCd           string `json:"sl_state_code" binding:"omitempty"`                  // 판매상태코드
	DcSaleYn           string `json:"dc_sl_fg" binding:"omitempty"`                       // 할인판매여부
	SaleStrdt          string `json:"sl_startdt" binding:"required"`                      // 판매시작일
	SaleEnddt          string `json:"sl_enddate" binding:"required"`                      // 판매종료일
	SaleSrchStrQnt     int64  `json:"sl_search_start_quantity" binding:"omitempty"`       // 판매검색시작수량
	SaleSrchEndQnt     int64  `json:"sl_search_end_quantity" binding:"omitempty"`         // 판매검색종료수량
	SaleCpltSrchStrQnt int64  `json:"sl_compl_search_start_quantity" binding:"omitempty"` // 판매완료검색시작수량
	SaleCpltSrchEndQnt int64  `json:"sl_compl_search_end_quantity" binding:"omitempty"`   // 판매완료검색종료수량
	PageNo             int64  `json:"page_number" binding:"required"`                     // 페이지번호
	Pagerecnum         int64  `json:"pagerecnum" binding:"required"`                      // 페이지당출력레코드수
}

type Sale struct {
	CartNftSaleNo string `json:"cartl_nft_sl_number"` // 카르텔NFT판매번호
	CartNo        string `json:"cartl_number"`        // 카르텔번호
	CartNm        string `json:"cartl_name"`          // 카르텔명
	SaleNm        string `json:"sl_name"`             // 판매명
	SaleTypCd     string `json:"sl_type_code"`        // 판매유형코드
	SaleTypNm     string `json:"sl_type_name"`        // 판매유형명
	SaleStCd      string `json:"sl_state_code"`       // 판매상태코드
	SaleStNm      string `json:"sl_state_name"`       // 판매상태명
	SaleStrdt     string `json:"sl_startdt"`          // 판매시작일
	SaleEnddt     string `json:"sl_enddate"`          // 판매종료일
	SaleQnt       int64  `json:"sl_quantity"`         // 판매수량
	SaleCpltQnt   int64  `json:"sl_compl_quantity"`   // 판매완료수량
	Regdt         string `json:"registdate"`          // 등록일
	Moddt         string `json:"moddate"`             // 수정일
}

// 판매관리목록조회 회신
type SaleMgntListInqReply struct {
	SaleList []Sale               `json:"sl_list"`   // 판매목록
	PageInfo *page.SimplyPageInfo `json:"page_info"` // 페이지정보
}

// 판매상세정보조회 요청
type SaleDtlsInfoInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        // 관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
	CartNo        string `json:"cartl_number" binding:"required"`        // 카르텔번호
}

// 판매상세정보조회 회신
type SaleDtlsInfoInqReply struct {
	CartNo        string `json:"cartl_number"`          // 카르텔번호
	CartNm        string `json:"cartl_name"`            // 카르텔명
	SaleNm        string `json:"sl_name"`               // 판매명
	SaleTypCd     string `json:"sl_type_code"`          // 판매유형코드
	SaleTypNm     string `json:"sl_type_name"`          // 판매유형명
	SaleStCd      string `json:"sl_state_code"`         // 판매상태코드
	SaleStNm      string `json:"sl_state_name"`         // 판매상태명
	SaleStrdt     string `json:"sl_startdt"`            // 판매시작일
	SaleEnddt     string `json:"sl_enddate"`            // 판매종료일
	SaleGud       string `json:"sl_guide"`              // 판매안내
	DcSaleYn      string `json:"dc_sl_fg"`              // 할인판매여부
	SaleQnt       int64  `json:"sl_quantity"`           // 판매수량
	SaleCpltQnt   int64  `json:"sl_compl_quantity"`     // 판매완료수량
	RoytPaymRto   string `json:"royaty_pmt_ratio"`      // 로열티지급비율
	RoytPaymMnyCd string `json:"royaty_pmt_money_code"` // 로열티지급화폐코드
	RoytPaymMnyNm string `json:"royaty_pmt_money_name"` // 로열티지급화폐명
}

// 판매정보등록 요청
type SaleInfoReg struct {
	AdmnNo        string `json:"admin_number" binding:"required"`          // 관리자번호
	CartNo        string `json:"cartl_number" binding:"required"`          // 카르텔번호
	SaleNm        string `json:"sl_name" binding:"required"`               // 판매명
	SaleTypCd     string `json:"sl_type_code" binding:"required"`          // 판매유형코드
	SaleStCd      string `json:"sl_state_code" binding:"required"`         // 판매상태코드
	SaleStrdt     string `json:"sl_startdt" binding:"required"`            // 판매시작일
	SaleEnddt     string `json:"sl_enddate" binding:"required"`            // 판매종료일
	SaleGud       string `json:"sl_guide" binding:"omitempty"`             // 판매안내
	DcSaleYn      string `json:"dc_sl_fg" binding:"omitempty"`             // 할인판매여부
	SaleQnt       int64  `json:"sl_quantity" binding:"required"`           // 판매수량
	RoytPaymRto   int64  `json:"royaty_pmt_ratio" binding:"omitempty"`     // 로열티지급비율
	RoytPaymMnyCd string `json:"royaty_pmt_money_code" binding:"required"` // 로열티지급화폐코드
}

// 판매정보수정 요청
type SaleInfoChg struct {
	AdmnNo        string `json:"admin_number" binding:"required"`          // 관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"`   // 카르텔NFT판매번호
	CartNo        string `json:"cartl_number" binding:"required"`          // 카르텔번호
	SaleNm        string `json:"sl_name" binding:"required"`               // 판매명
	SaleTypCd     string `json:"sl_type_code" binding:"required"`          // 판매유형코드
	SaleStCd      string `json:"sl_state_code" binding:"required"`         // 판매상태코드
	SaleStrdt     string `json:"sl_startdt" binding:"required"`            // 판매시작일
	SaleEnddt     string `json:"sl_enddate" binding:"required"`            // 판매종료일
	SaleGud       string `json:"sl_guide" binding:"omitempty"`             // 판매안내
	DcSaleYn      string `json:"dc_sl_fg" binding:"omitempty"`             // 할인판매여부
	SaleQnt       int64  `json:"sl_quantity" binding:"required"`           // 판매수량
	RoytPaymRto   int64  `json:"royaty_pmt_ratio" binding:"omitempty"`     // 로열티지급비율
	RoytPaymMnyCd string `json:"royaty_pmt_money_code" binding:"required"` // 로열티지급화폐코드
}

// 판매정보수정 요청
type SaleInfoDel struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        // 관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
	CartNo        string `json:"cartl_number" binding:"required"`        // 카르텔번호
}

// 판매이미지목록조회 요청
type SaleImgListInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        // 관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
}

//// 판매이미지분할목록
//type SaleImgPatList struct {
//	ImgIdx      int64  `json:"img_indexnumber"` //이미지순번
//	ImgFilePath string `json:"img_file_path"`   // 이미지파일경로
//}
//
//type CartNftSaleImg struct {
//	CartNftXpsPsnCd string           `json:"cartl_nft_exposure_position_code"` // 카르텔NFT노출위치코드
//	ImgResolCd      string           `json:"img_resolu_code"`                  // 이미지해상도코드
//	ImgPatCnt       int64            `json:"img_partial_count"`                //이미지분할수
//	SaleImgPatList  []SaleImgPatList `json:"sl_img_partial_list" gorm:"-"`     //판매이미지분할목록
//}

type CartNftSaleImg struct {
	CartNftXpsPsnCd string `json:"cartl_nft_exposure_position_code"` // 카르텔NFT노출위치코드
	ImgResolCd      string `json:"img_resolu_code"`                  // 이미지해상도코드
	ImgFilePath     string `json:"img_file_path"`                    // 이미지파일경로
}

// 판매이미지목록조회 회신
type SaleImgListInqReply struct {
	CartNftSaleImgList []CartNftSaleImg `json:"cartl_nft_sl_img_list"` // 카르텔NFT판매이미지목록
}

// 판매이미지저장 요청
type SaleImgSave struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                     //관리자번호
	CartNftSaleNo   string `json:"cartl_nft_sl_number" binding:"required"`              // 카르텔NFT판매번호
	CartNftXpsPsnCd string `json:"cartl_nft_exposure_position_code" binding:"required"` // 카르텔NFT노출위치코드
	ImgFilePath     string `json:"img_file_path" binding:"required"`                    // 이미지파일경로
}

// 판매이미지삭제 요청
type SaleImgDel struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                     // 관리자번호
	CartNftSaleNo   string `json:"cartl_nft_sl_number" binding:"required"`              // 카르텔NFT판매번호
	CartNftXpsPsnCd string `json:"cartl_nft_exposure_position_code" binding:"required"` // 카르텔NFT노출위치코드
}

// 판매가격목록조회 요청
type SalePriceListInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        // 관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
	PageNo        int64  `json:"page_number" binding:"required"`         // 페이지번호
	Pagerecnum    int64  `json:"pagerecnum" binding:"required"`          // 페이지당출력레코드수
}

type SalePrice struct {
	CartNftSaleNo      string `json:"cartl_nft_sl_number"`       // 카르텔NFT판매번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number"` // 카르텔NFT판매가격번호
	PmtMetdCd          string `json:"payment_mthd_code"`         // 결제수단코드
	PmtMetdNm          string `json:"payment_mthd_name"`         // 결제수단명
	SalePriceCalc      string `json:"sl_price_calculation"`      // 판매가격계산
	BascPmtMnyPrice    int64  `json:"basic_payment_money_price"` // 기준결제화폐가격
	BascPmtMnyNm       string `json:"basic_payment_money_name"`  // 기준결제화폐명
	PmtMnyCd           string `json:"payment_money_code"`        // 결제화폐코드
	PmtMnyNm           string `json:"payment_money_name"`        // 결제화폐명
	PriceApclStCd      string `json:"price_apply_state_code"`    // 가격적용상태코드
	PriceApclStNm      string `json:"price_apply_state_name"`    // 가격적용상태명
	ApclStrdt          string `json:"apply_startdt"`             // 적용시작일
	ApclEnddt          string `json:"apply_enddate"`             // 적용종료일
	SalePriceQnt       string `json:"sl_price_quantity"`         // 판매가격수량
	SrtSeq             int64  `json:"sort_seqen"`                // 정렬순서
	Regdt              string `json:"registdate"`                // 등록일
	Moddt              string `json:"moddate"`                   // 수정일
}

// 판매가격목록조회 회신
type SalePriceListInqReply struct {
	SalePriceList []SalePrice          `json:"sl_price_list"` // 판매가격목록
	PageInfo      *page.SimplyPageInfo `json:"page_info"`     // 페이지정보
}

// 판매가격정렬순서변경 요청
type SalePriceSrtSeqChg struct {
	AdmnNo                string `json:"admin_number" binding:"required"`                     // 관리자번호
	CartNftSalePriceNo    string `json:"cartl_nft_sl_price_number" binding:"required"`        // 카르텔NFT판매가격번호
	TgtCartNftSalePriceNo string `json:"target_cartl_nft_sl_price_number" binding:"required"` // 대상카르텔NFT판매가격번호
}

// 판매가격상세정보조회 요청
type SalePriceDtlsInfoInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              // 관리자번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` // 카르텔NFT판매가격번호
}

type PriceXpsDv struct {
	PriceXpsDvCd string `json:"price_exposure_div_code"` // 가격노출구분코드
	PriceXpsDvNm string `json:"price_exposure_div_name"` // 가격노출구분명
}

// 판매가격상세정보조회 회신
type SalePriceDtlsInfoInqReply struct {
	PmtMetdCd       string       `json:"payment_mthd_code"`                // 결제수단코드
	PmtMetdNm       string       `json:"payment_mthd_name"`                // 결제수단명
	PmtMnyCd        string       `json:"payment_money_code"`               // 결제화폐코드
	PmtMnyNm        string       `json:"payment_money_name"`               // 결제화폐명
	SalePriceCalc   string       `json:"sl_price_calculation"`             // 판매가격계산
	BascPmtMnyPrice int64        `json:"basic_payment_money_price"`        // 기준결제화폐가격
	PriceApclStCd   string       `json:"price_apply_state_code"`           // 가격적용상태코드
	PriceApclStNm   string       `json:"price_apply_state_name"`           // 가격적용상태명
	ApclStrdt       string       `json:"apply_startdt"`                    // 적용시작일
	ApclEnddt       string       `json:"apply_enddate"`                    // 적용종료일
	SalePriceQnt    string       `json:"sl_price_quantity"`                // 판매가격수량
	RpsSalePriceYn  string       `json:"representation_sl_price_fg"`       // 대표판매가격여부
	SalePriceCalcCd string       `json:"sl_price_calculation_code"`        // 판매가격계산코드
	SalePriceCalcNm string       `json:"sl_price_calculation_name"`        // 판매가격계산명
	BascPmtMnyCd    string       `json:"basic_payment_money_code"`         // 기준결제화폐코드
	BascPmtMnyNm    string       `json:"basic_payment_money_name"`         // 기준결제화폐명
	PriceXpsDvList  []PriceXpsDv `json:"price_exposure_div_list" gorm:"-"` // 가격노출구분목록
	AndidIapPriceId string       `json:"android_inapp_price_id"`           // 안드로이드인앱가격ID
	IosIapPriceId   string       `json:"ios_inapp_price_id"`               // IOS인앱가격ID
	Regdt           string       `json:"registdate"`                       // 등록일
	Moddt           string       `json:"moddate"`                          // 수정일
}

type PriceXpsDvReq struct {
	PriceXpsDvCd string `json:"price_exposure_div_code" binding:"omitempty"` // 가격노출구분코드
}

// 판매가격정보등록 요청
type SalePriceInfoReg struct {
	AdmnNo            string          `json:"admin_number" binding:"required"`                   // 관리자번호
	CartNftSaleNo     string          `json:"cartl_nft_sl_number" binding:"required"`            // 카르텔NFT판매번호
	PmtMetdCd         string          `json:"payment_mthd_code" binding:"required"`              // 결제수단코드
	PmtMnyCd          string          `json:"payment_money_code" binding:"required"`             // 결제화폐코드
	PriceApclStCd     string          `json:"price_apply_state_code" binding:"required"`         // 가격적용상태코드
	ApclStrdt         string          `json:"apply_startdt" binding:"required"`                  // 적용시작일
	ApclEnddt         string          `json:"apply_enddate" binding:"required"`                  // 적용종료일
	SalePriceQnt      int64           `json:"sl_price_quantity" binding:"omitempty"`             // 판매가격수량
	RpsSalePriceYn    string          `json:"representation_sl_price_fg" binding:"required"`     // 대표판매가격여부
	SalePriceCalcDvCd string          `json:"sl_price_calculation_div_code" binding:"omitempty"` // 판매가격계산구분코드
	BascPmtMnyCd      string          `json:"basic_payment_money_code" binding:"omitempty"`      // 기준결제화폐코드
	BascPmtMnyPrice   int64           `json:"basic_payment_money_price" binding:"omitempty"`     // 기준결제화폐가격
	PriceXpsDvList    []PriceXpsDvReq `json:"price_exposure_div_list" binding:"omitempty"`       // 가격노출구분목록
	AndidIapPriceId   string          `json:"android_inapp_price_id" binding:"omitempty"`        // 안드로이드인앱가격ID
	IosIapPriceId     string          `json:"ios_inapp_price_id" binding:"omitempty"`            // IOS인앱가격ID
}

// 판매가격정보수정 요청
type SalePriceInfoChg struct {
	AdmnNo             string          `json:"admin_number" binding:"required"`                   // 관리자번호
	CartNftSalePriceNo string          `json:"cartl_nft_sl_price_number" binding:"required"`      // 카르텔NFT판매가격번호
	PmtMetdCd          string          `json:"payment_mthd_code" binding:"required"`              // 결제수단코드
	PmtMnyCd           string          `json:"payment_money_code" binding:"required"`             // 결제화폐코드
	PriceApclStCd      string          `json:"price_apply_state_code" binding:"required"`         // 가격적용상태코드
	ApclStrdt          string          `json:"apply_startdt" binding:"required"`                  // 적용시작일
	ApclEnddt          string          `json:"apply_enddate" binding:"required"`                  // 적용종료일
	SalePriceQnt       int64           `json:"sl_price_quantity" binding:"omitempty"`             // 판매가격수량
	RpsSalePriceYn     string          `json:"representation_sl_price_fg" binding:"required"`     // 대표판매가격여부
	SalePriceCalcDvCd  string          `json:"sl_price_calculation_div_code" binding:"omitempty"` // 판매가격계산구분코드
	BascPmtMnyCd       string          `json:"basic_payment_money_code" binding:"omitempty"`      // 기준결제화폐코드
	BascPmtMnyPrice    int64           `json:"basic_payment_money_price" binding:"omitempty"`     // 기준결제화폐가격
	PriceXpsDvList     []PriceXpsDvReq `json:"price_exposure_div_list" binding:"omitempty"`       // 가격노출구분목록
	AndidIapPriceId    string          `json:"android_inapp_price_id" binding:"omitempty"`        // 안드로이드인앱가격ID
	IosIapPriceId      string          `json:"ios_inapp_price_id" binding:"omitempty"`            // IOS인앱가격ID
}

// 판매가격정보삭제 요청
type SalePriceInfoDel struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              // 관리자번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` // 카르텔NFT판매가격번호
}

// 판매할인목록조회 요청
type SaleDcListInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              // 관리자번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` // 카르텔NFT판매가격번호
	PageNo             int64  `json:"page_number" binding:"required"`               // 페이지번호
	Pagerecnum         int64  `json:"pagerecnum" binding:"required"`                // 페이지당출력레코드수
}

type SaleDc struct {
	SaleDcNo           string `json:"sl_dc_number"`              // 판매할인번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number"` // 카르텔NFT판매가격번호
	RegSeq             int64  `json:"reg_seq"`                   // 등록SEQ
	DcNm               string `json:"dc_name"`                   // 할인명
	DcTypCd            string `json:"dc_type_code"`              // 할인유형코드
	DcTypNm            string `json:"dc_type_name"`              // 할인유형명
	DcStCd             string `json:"dc_state_code"`             // 할인상태코드
	DcStNm             string `json:"dc_state_name"`             // 할인상태명
	DcStrdt            string `json:"dc_startdt"`                // 할인시작일
	DcEnddt            string `json:"dc_enddate"`                // 할인종료일
	DcMthdCd           string `json:"dc_method_code"`            // 할인방식코드
	DcMthdNm           string `json:"dc_method_name"`            // 할인방식명
	DcAmt              string `json:"dc_amount"`                 // 할인액
	Dcrt               string `json:"dc_rate"`                   // 할인율
	Regdt              string `json:"registdate"`                // 등록일
	Moddt              string `json:"moddate"`                   // 수정일
}

// 판매할인목록조회 회신
type SaleDcListInqReply struct {
	SaleDcList []SaleDc             `json:"sl_dc_list"` // 판매할인목록
	PageInfo   *page.SimplyPageInfo `json:"page_info"`  // 페이지정보
}

// 판매할인상세정보조회 요청
type SaleDcDtlsInfoInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              // 관리자번호
	SaleDcNo           string `json:"sl_dc_number" binding:"required"`              // 판매할인번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` // 카르텔NFT판매가격번호
	RegSeq             int64  `json:"reg_seq" binding:"required"`                   // 등록SEQ
}

// 판매활인상세정보조회 회신
type SaleDcDtlsInfoInqReply struct {
	DcNm     string `json:"dc_name"`        // 할인명
	DcTypCd  string `json:"dc_type_code"`   // 할인유형코드
	DcTypNm  string `json:"dc_type_name"`   // 할인유형명
	DcStCd   string `json:"dc_state_code"`  // 할인상태코드
	DcStNm   string `json:"dc_state_name"`  // 할인상태명
	DcStrdt  string `json:"dc_startdt"`     // 할인시작일
	DcEnddt  string `json:"dc_enddate"`     // 할인종료일
	DcMthdCd string `json:"dc_method_code"` // 할인방식코드
	DcMthdNm string `json:"dc_method_name"` // 할인방식명
	DcAmt    string `json:"dc_amount"`      // 할인액
	DcRt     string `json:"dc_rate"`        // 할인율
	Regdt    string `json:"registdate"`     // 등록일
	Moddt    string `json:"moddate"`        // 수정일
}

// 판매할인등록 요청
type SaleDcReg struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              // 관리자번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` // 카르텔NFT판매가격번호
	DcNm               string `json:"dc_name" binding:"required"`                   // 할인명
	DcTypCd            string `json:"dc_type_code" binding:"required"`              // 할인유형코드
	DcStCd             string `json:"dc_state_code" binding:"required"`             // 할인상태코드
	DcStrdt            string `json:"dc_startdt" binding:"required"`                // 할인시작일
	DcEnddt            string `json:"dc_enddate" binding:"required"`                // 할인종료일
	DcMthdCd           string `json:"dc_method_code" binding:"required"`            // 할인방식코드
	DcAmt              int64  `json:"dc_amount" binding:"omitempty"`                // 할인액
	DcRt               int64  `json:"dc_rate" binding:"omitempty"`                  // 할인율
}

// 판매할인수정 요청
type SaleDcChg struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              // 관리자번호
	SaleDcNo           string `json:"sl_dc_number" binding:"required"`              // 판매할인번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` // 카르텔NFT판매가격번호
	RegSeq             int64  `json:"reg_seq" binding:"required"`                   // 등록SEQ
	DcNm               string `json:"dc_name" binding:"required"`                   // 할인명
	DcTypCd            string `json:"dc_type_code" binding:"required"`              // 할인유형코드
	DcStCd             string `json:"dc_state_code" binding:"required"`             // 할인상태코드
	DcStrdt            string `json:"dc_startdt" binding:"required"`                // 할인시작일
	DcEnddt            string `json:"dc_enddate" binding:"required"`                // 할인종료일
	DcMthdCd           string `json:"dc_method_code" binding:"required"`            // 할인방식코드
	DcAmt              int64  `json:"dc_amount" binding:"omitempty"`                // 할인액
	DcRt               int64  `json:"dc_rate" binding:"omitempty"`                  // 할인율
}

// 판매할인삭제 요청
type SaleDcDel struct {
	AdmnNo   string `json:"admin_number" binding:"required"` // 관리자번호
	SaleDcNo string `json:"sl_dc_number" binding:"required"` // 판매할인번호
	RegSeq   int64  `json:"reg_seq" binding:"required"`      // 등록SEQ
}

// 판매NFT목록조회 요청
type SaleNftListInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        // 관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
	CartNftNm     string `json:"cartl_nft_name" binding:"omitempty"`     // 카르텔NFT명
	NftKindNo     string `json:"nft_kind_number" binding:"omitempty"`    // NFT종류번호
	NftCtgrNo     string `json:"nft_catgy_number" binding:"omitempty"`   // NFT카테고리번호
	PageNo        int64  `json:"page_number" binding:"required"`         // 페이지번호
	Pagerecnum    int64  `json:"pagerecnum" binding:"required"`          // 페이지당출력레코드수
}

type CartNft struct {
	CartNftNo   string `json:"cartl_nft_number"`     // 카르텔NFT번호
	CartNftNm   string `json:"cartl_nft_name"`       // 카르텔NFT명
	CartNftStCd string `json:"cartl_nft_state_code"` // 카르텔NFT상태코드
	CartNftStNm string `json:"cartl_nft_state_name"` // 카르텔NFT상태명
}

// 판매NFT목록조회 회신
type SaleNftListInqReply struct {
	CartNftList []CartNft            `json:"cartl_nft_list"` // 카르텔NFT목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`      // 페이지정보
}

type CartNftRegList struct {
	CartNftNo string `json:"cartl_nft_number" binding:"required"` // 카르텔NFT번호
}

// 판매NFT등록 요청
type SaleNftReg struct {
	AdmnNo         string           `json:"admin_number" binding:"required"`        // 관리자번호
	CartNftSaleNo  string           `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
	CartNftRegList []CartNftRegList `json:"cartl_nft_reg_list" binding:"required"`  // 카르텔NFT등록목록
}

// 판매등록NFT목록조회 요청
type SaleRegNftListInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        // 관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
	PageNo        int64  `json:"page_number" binding:"required"`         // 페이지번호
	Pagerecnum    int64  `json:"pagerecnum" binding:"required"`          // 페이지당출력레코드수
}

type CartNftList struct {
	CartNftNo   string `json:"cartl_nft_number"`     // 카르텔NFT번호
	CartNftNm   string `json:"cartl_nft_name"`       // 카르텔NFT명
	CartNftStCd string `json:"cartl_nft_state_code"` // 카르텔NFT상태코드
	CartNftStNm string `json:"cartl_nft_state_name"` // 카르텔NFT상태명
}

// 판매등록NFT목록조회 회신
type SaleRegNftListInqReply struct {
	CartNftList []CartNftList        `json:"cartl_nft_list"` // 카르텔NFT목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`      // 페이지정보
}

type CartNftDel struct {
	CartNftNo string `json:"cartl_nft_number" binding:"required"` // 카르텔NFT번호
}

// 판매등록NFT삭제 요청
type SaleRegNftDel struct {
	AdmnNo         string       `json:"admin_number" binding:"required"`          // 관리자번호
	CartNftSaleNo  string       `json:"cartl_nft_sl_number" binding:"required"`   // 카르텔NFT판매번호
	CartNftDelList []CartNftDel `json:"cartl_nft_delete_list" binding:"required"` // 카르텔NFT삭제목록
}

// 판매NFT검색조건목록조회 요청
type SaleNftSrchTrcnListInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        // 관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` // 카르텔NFT판매번호
}

type CartNftKind struct {
	NftKindNo string `json:"nft_kind_number"` // NFT종류번호
	NftKindNm string `json:"nft_kind_name"`   // NFT종류명
}

type CartNftCtgr struct {
	NftCtgrNo string `json:"nft_catgy_number"` // NFT카테고리번호
	NftCtgrNm string `json:"nft_catgy_name"`   // NFT카테고리명
}

// 판매NFT검색조건목록조회 회신
type SaleNftSrchTrcnListInqReply struct {
	CartNftKindList []CartNftKind `json:"cartl_nft_kind_list"`  // 카르텔NFT종류목록
	CartNftCtgrList []CartNftCtgr `json:"cartl_nft_catgy_list"` // 카르텔NFT카테고리목록
}

// SalePmtPtclListInqReq 판매결제내역목록조회 요청
type SalePmtPtclListInqReq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`                 // 관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"`          // 카르텔NFT판매번호
	Nick          string `json:"nickname" binding:"omitempty"`                    // 닉네임
	MmbNo         string `json:"member_number" binding:"omitempty"`               // 회원번호
	Eml           string `json:"email" binding:"omitempty"`                       // 이메일
	CphoneNo      string `json:"mphone_number" binding:"omitempty"`               // 휴대폰번호
	PmtMetdCd     string `json:"payment_mthd_code" binding:"omitempty"`           // 결제수단코드
	PmtMnyCd      string `json:"payment_money_code" binding:"omitempty"`          // 결제화폐코드
	PmtStCd       string `json:"payment_state_code" binding:"omitempty"`          // 결제상태코드
	SalePmtNo     string `json:"sl_payment_number" binding:"omitempty"`           // 판매결제번호
	MinTotPmtAmt  string `json:"minim_tot_payment_amount" binding:"omitempty"`    // 최소총결제금액
	MaxTotPmtAmt  string `json:"maximum_tot_payment_amount" binding:"omitempty"`  // 최대총결제금액
	MinLstPmtAmt  string `json:"minim_last_payment_amount" binding:"omitempty"`   // 최소최종결제금액
	MaxLstPmtAmt  string `json:"maximum_last_payment_amount" binding:"omitempty"` // 최대최종결제금액
	SrchTrmDvCd   string `json:"search_term_div_code" binding:"omitempty"`        // 검색기간구분코드
	SrchStrDt     string `json:"search_start_date" binding:"omitempty"`           // 검색시작일자
	SrchEndDt     string `json:"search_end_date" binding:"omitempty"`             // 검색종료일자
	PageNo        int64  `json:"page_number" binding:"required"`                  // 페이지번호
	Pagerecnum    int64  `json:"pagerecnum" binding:"required"`                   // 페이지당출력레코드수
}

// SalePmtPtclListInqReply 판매결제내역목록조회 응답
type SalePmtPtclListInqReply struct {
	SalePmtList []SalePmtInfo        `json:"sl_payment_list"` // 판매결제목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`       // 페이지정보
}

type SalePmtInfo struct {
	Nick         string `json:"nickname"`                 // 닉네임
	PmtReqdt     string `json:"payment_requestdate"`      // 결제요청일
	PmtNo        string `json:"payment_number"`           // 결제번호
	PmtStCd      string `json:"payment_state_code"`       // 결제상태코드
	PmtStNm      string `json:"payment_state_name"`       // 결제상태명
	PmtMetdCd    string `json:"payment_mthd_code"`        // 결제수단코드
	PmtMetdNm    string `json:"payment_mthd_name"`        // 결제수단명
	PmtMnyCd     string `json:"payment_money_code"`       // 결제화폐코드
	PmtMnyNm     string `json:"payment_money_name"`       // 결제화폐명
	TotPmtNftQnt string `json:"tot_payment_nft_quantity"` // 총결제NFT수량
	TotPmtAmt    string `json:"tot_payment_amount"`       // 총결제금액
	TotDcAmt     string `json:"tot_dc_amount"`            // 총할인금액
	LstPmtAmt    string `json:"last_payment_amount"`      // 최종결제금액
}

// SalePmtDtlsInfoInqReq 판매결제상세정보조회 요청
type SalePmtDtlsInfoInqReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`             // 관리자번호
	CartNftPmtNo string `json:"cartl_nft_payment_number" binding:"required"` // 카르텔NFT결제번호
	PageNo       int64  `json:"page_number" binding:"required"`              // 페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`               // 페이지당출력레코드수
}

// SalePmtDtlsInfoInqReply 판매결제상세정보조회 응답
type SalePmtDtlsInfoInqReply struct {
	SalePmtDtlsInfo       SalePmtDtlsInfo       `json:"sl_payment_detil_info"`                    // 판매결제상세정보
	PmtDcInfo             []PmtDcInfo           `json:"payment_dc_info"`                          // 결제할인정보
	CartNftTrscInfo       []CartNftTrscInfo     `json:"cartl_nft_transaction_info"`               // 카르텔NFT거래정보
	CoinPmtInfo           CoinPmtInfo           `json:"coin_payment_info"`                        // 코인결제정보
	CoinPmtCanWltTrscInfo CoinPmtCanWltTrscInfo `json:"coin_payment_ccl_wallet_transaction_info"` // 코인결제취소지갑거래정보
	LegtPmtInfo           LegtPmtInfo           `json:"leglter_payment_info"`                     // 법정화폐결제정보
	PintPmtInfo           PintPmtInfo           `json:"point_payment_info"`                       // 포인트결제정보
	PintPmtCanAcmlInfo    PintPmtCanAcmlInfo    `json:"point_payment_ccl_accumulate_info"`        // 포인트결제취소적립정보
	PageInfo              *page.SimplyPageInfo  `json:"page_info"`                                // 페이지정보
}

type SalePmtDtlsInfo struct {
	Nick         string `json:"nickname"`                 // 닉네임
	MmbNo        string `json:"member_number"`            // 회원번호
	MmbStCd      string `json:"member_state_code"`        // 회원상태코드
	MmbStNm      string `json:"member_state_name"`        // 회원상태명
	Eml          string `json:"email"`                    // 이메일
	CphoneNo     string `json:"mphone_number"`            // 휴대폰번호
	PmtReqdt     string `json:"payment_requestdate"`      // 결제요청일
	PmtCpldt     string `json:"payment_compdt"`           // 결제완료일
	SalePmtNo    string `json:"sl_payment_number"`        // 판매결제번호
	PmtMetdCd    string `json:"payment_mthd_code"`        // 결제수단코드
	PmtMetdNm    string `json:"payment_mthd_name"`        // 결제수단명
	PmtMnyCd     string `json:"payment_money_code"`       // 결제화폐코드
	PmtMnyNm     string `json:"payment_money_name"`       // 결제화폐명
	PmtStCd      string `json:"payment_state_code"`       // 결제상태코드
	PmtStNm      string `json:"payment_state_name"`       // 결제상태명
	TotPmtNftQnt string `json:"tot_payment_nft_quantity"` // 총결제NFT수량
	TotPmtAmt    string `json:"tot_payment_amount"`       // 총결제금액
	TotDcAmt     string `json:"tot_dc_amount"`            // 총할인금액
	DcAfPmtAmt   string `json:"dc_after_payment_amount"`  // 할인후결제금액
	AdtnTax      string `json:"addition_tax"`             // 부가세
	LstPmtAmt    string `json:"last_payment_amount"`      // 최종결제금액
	PmtCancldt   string `json:"payment_canceldate"`       // 결제취소일
	PmtCanRsn    string `json:"payment_ccl_reason"`       // 결제취소사유
}

type PmtDcInfo struct {
	DcDvCd   string `json:"dc_div_code"`      // 할인구분코드
	DcDvNm   string `json:"dc_div_name"`      // 할인구분명
	DcMthdCd string `json:"dc_method_code"`   // 할인방식코드
	DcMthdNm string `json:"dc_method_name"`   // 할인방식명
	DcTgtAmt string `json:"dc_target_amount"` // 할인대상금액
	Dcrt     string `json:"dicntrate"`        // 할인율
	DcAmt    string `json:"dc_amount"`        // 할인금액
	Regdt    string `json:"registdate"`       // 등록일
}
type CartNftTrscInfo struct {
	CartNo      string `json:"cartl_number"`              // 카르텔번호
	CartNm      string `json:"cartl_name"`                // 카르텔명
	NftTrscNo   string `json:"nft_transaction_number"`    // NFT거래번호
	Trddy       string `json:"trdigday"`                  // 거래일
	TrscCpldt   string `json:"transaction_compdt"`        // 거래완료일
	TrscStCd    string `json:"transaction_state_code"`    // 거래상태코드
	TrscStNm    string `json:"transaction_state_name"`    // 거래상태명
	TnsfMmbNick string `json:"transfer_member_nickname"`  // 양도회원닉네임
	UdtkMmbNick string `json:"undertake_member_nickname"` // 양수회원닉네임
	PmtMnyCd    string `json:"payment_money_code"`        // 결제화폐코드
	PmtMnyNm    string `json:"payment_money_name"`        // 결제화폐명
	NftTknId    string `json:"nft_token_id"`              // NFT토큰ID
	PmtAmt      string `json:"payment_amount"`            // 결제금액
}
type CoinPmtInfo struct {
	WltTrscNo   string `json:"wallet_transaction_number"`   // 지갑거래번호
	BlkchnDvCd  string `json:"blockchain_div_code"`         // 블록체인구분코드
	BlkchnNm    string `json:"blockchain_name"`             // 블록체인명
	CoinTknCd   string `json:"coin_token_code"`             // 코인토큰코드
	CoinTknNm   string `json:"coin_token_name"`             // 코인토큰명
	Trmsdt      string `json:"tranmsndt"`                   // 전송일
	WltNm       string `json:"wallet_name"`                 // 지갑명
	WltStCd     string `json:"wallet_state_code"`           // 지갑상태코드
	WltStNm     string `json:"wallet_state_name"`           // 지갑상태명
	WltAddr     string `json:"wallet_address"`              // 지갑주소
	WltTrscDvCd string `json:"wallet_transaction_div_code"` // 지갑거래구분코드
	WltTrscDvNm string `json:"wallet_transaction_div_name"` // 지갑거래구분명
	TrscStCd    string `json:"transaction_state_code"`      // 거래상태코드
	TrscStNm    string `json:"transaction_state_name"`      // 거래상태명
	CoinQnt     string `json:"coin_quantity"`               // 코인수량
}
type LegtPmtInfo struct {
	PmtMetdNo    string `json:"payment_mthd_number"`            // 결제수단번호
	PmtMetdDvCd  string `json:"payment_mthd_div_code"`          // 결제수단구분코드
	PmtMetdDvNm  string `json:"payment_mthd_div_name"`          // 결제수단구분명
	PmtMetdNm    string `json:"payment_mthd_name"`              // 결제수단명
	PmtMetdRegNo string `json:"payment_mthd_reg_number"`        // 결제수단등록번호
	PmtApvNo     string `json:"payment_approval_number"`        // 결제승인번호
	ItlmMmsCnt   string `json:"installment_months_count"`       // 할부개월수
	PmtTrsnId    string `json:"payment_transaction_id"`         // 결제트랜잭션ID
	PgTrscNo     string `json:"pg_transaction_number"`          // PG거래번호
	PgOrdrNo     string `json:"pg_order_number"`                // PG주문번호
	PmtCancldt   string `json:"payment_canceldate"`             // 결제취소일
	PmtCanTrsnNo string `json:"payment_ccl_transaction_number"` // 결제취소트랜잭션번호
}

type PintPmtInfo struct {
	PintNm      string `json:"point_name"`                // 포인트명
	UsePint     string `json:"use_point"`                 // 사용포인트
	LegtCvsAmt  string `json:"leglter_conversion_amount"` // 법정화폐환산금액
	PintUseNo   string `json:"point_use_number"`          // 포인트사용번호
	PintUseDvCd string `json:"point_use_div_code"`        // 포인트사용구분코드
	PintUseDvNm string `json:"point_use_div_name"`        // 포인트사용구분명
	PintUsedy   string `json:"point_useday"`              // 포인트사용일
	PintUseStCd string `json:"point_use_state_code"`      // 포인트사용상태코드
	PintUseStNm string `json:"point_use_state_name"`      // 포인트사용상태명
	RelnKy      string `json:"relation_key"`              // 관련키
}

type CoinPmtCanWltTrscInfo struct {
	WltTrscNo   string `json:"wallet_transaction_number"`   // 지갑거래번호
	BlkchnDvCd  string `json:"blockchain_div_code"`         // 블록체인구분코드
	BlkchnNm    string `json:"blockchain_name"`             // 블록체인명
	CoinTknCd   string `json:"coin_token_code"`             // 코인토큰코드
	CoinTknNm   string `json:"coin_token_name"`             // 코인토큰명
	Trmsdt      string `json:"tranmsndt"`                   // 전송일
	WltNm       string `json:"wallet_name"`                 // 지갑명
	WltStCd     string `json:"wallet_state_code"`           // 지갑상태코드
	WltStNm     string `json:"wallet_state_name"`           // 지갑상태명
	WltAddr     string `json:"wallet_address"`              // 지갑주소
	WltTrscDvCd string `json:"wallet_transaction_div_code"` // 지갑거래구분코드
	WltTrscDvNm string `json:"wallet_transaction_div_name"` // 지갑거래구분명
	TrscStCd    string `json:"transaction_state_code"`      // 거래상태코드
	TrscStNm    string `json:"transaction_state_name"`      // 거래상태명
	CoinQnt     string `json:"coin_quantity"`               // 코인수량
}

type PintPmtCanAcmlInfo struct {
	PintAcmlNo   string `json:"point_accumulate_number"`     // 포인트적립번호
	PintAcmlCd   string `json:"point_accumulate_code"`       // 포인트적립코드
	PintAcmlNm   string `json:"point_accumulate_name"`       // 포인트적립명
	PintAcmldt   string `json:"point_accumulatedate"`        // 포인트적립일
	AcmlPint     string `json:"accumulate_point"`            // 적립포인트
	PintAcmlStCd string `json:"point_accumulate_state_code"` // 포인트적립상태코드
	PintAcmlStNm string `json:"point_accumulate_state_name"` // 포인트적립상태명
	RelnKy       string `json:"relation_key"`                // 관련키
}

// SalePmtCanReq 판매결제취소 요청
type SalePmtCanReq struct {
	AdmnNo       string `json:"admin_number" binding:"required"`             // 관리자번호
	CartNftPmtNo string `json:"cartl_nft_payment_number" binding:"required"` // 카르텔NFT결제번호
	PmtCanRsn    string `json:"payment_ccl_reason" binding:"required"`       // 결제취소사유
}

type HoldCartNftInfo struct {
	CartNftRegId    string `json:"cartl_nft_reg_id"`            // 카르텔NFT등록ID
	CartNftStCd     string `json:"cartl_nft_state_code"`        // 카르텔NFT상태코드
	CurOwnrMmbRegId string `json:"current_owner_member_reg_id"` // 현재소유자회원등록ID
}

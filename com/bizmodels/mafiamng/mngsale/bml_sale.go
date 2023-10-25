package mngsale

import (
	"bcapi/lib/utility/page"
)

// 판매관리목록조회 요청
type SaleMgntListInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`                    //관리자번호
	CartNm             string `json:"cartl_name" binding:"omitempty"`                     //카르텔명
	SaleNm             string `json:"sl_name" binding:"omitempty"`                        //판매명
	SaleTypCd          string `json:"sl_type_code" binding:"omitempty"`                   //판매유형코드
	SaleStCd           string `json:"sl_state_code" binding:"omitempty"`                  //판매상태코드
	DcSaleYn           string `json:"dc_sl_fg" binding:"omitempty"`                       //할인판매여부
	SaleStrdt          string `json:"sl_startdt" binding:"required"`                      //판매시작일
	SaleEnddt          string `json:"sl_enddate" binding:"required"`                      //판매종료일
	SaleSrchStrQnt     int64  `json:"sl_search_start_quantity" binding:"omitempty"`       //판매검색시작수량
	SaleSrchEndQnt     int64  `json:"sl_search_end_quantity" binding:"omitempty"`         //판매검색종료수량
	SaleCpltSrchStrQnt int64  `json:"sl_compl_search_start_quantity" binding:"omitempty"` //판매완료검색시작수량
	SaleCpltSrchEndQnt int64  `json:"sl_compl_search_end_quantity" binding:"omitempty"`   //판매완료검색종료수량
	PageNo             int64  `json:"page_number" binding:"required"`                     //페이지번호
	Pagerecnum         int64  `json:"pagerecnum" binding:"required"`                      //페이지당출력레코드수
}

type Sale struct {
	CartNftSaleNo string `json:"cartl_nft_sl_number"` //카르텔NFT판매번호
	CartNo        string `json:"cartl_number"`        //카르텔번호
	CartNm        string `json:"cartl_name"`          //카르텔명
	SaleNm        string `json:"sl_name"`             //판매명
	SaleTypCd     string `json:"sl_type_code"`        //판매유형코드
	SaleTypNm     string `json:"sl_type_name"`        //판매유형명
	SaleStCd      string `json:"sl_state_code"`       //판매상태코드
	SaleStNm      string `json:"sl_state_name"`       //판매상태명
	SaleStrdt     string `json:"sl_startdt"`          //판매시작일
	SaleEnddt     string `json:"sl_enddate"`          //판매종료일
	SaleQnt       int64  `json:"sl_quantity"`         //판매수량
	SaleCpltQnt   int64  `json:"sl_compl_quantity"`   //판매완료수량
	Regdt         string `json:"registdate"`          //등록일
	Moddt         string `json:"moddate"`             //수정일
}

// 판매관리목록조회 회신
type SaleMgntListInqReply struct {
	SaleList []Sale               `json:"sl_list"`   //판매목록
	PageInfo *page.SimplyPageInfo `json:"page_info"` //페이지정보
}

// 판매상세정보조회 요청
type SaleDtlsInfoInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        //관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` //카르텔NFT판매번호
	CartNo        string `json:"cartl_number" binding:"required"`        //카르텔번호
}

// 판매상세정보조회 회신
type SaleDtlsInfoInqReply struct {
	CartNo        string `json:"cartl_number"`          //카르텔번호
	CartNm        string `json:"cartl_name"`            //카르텔명
	SaleNm        string `json:"sl_name"`               //판매명
	SaleTypCd     string `json:"sl_type_code"`          //판매유형코드
	SaleTypNm     string `json:"sl_type_name"`          //판매유형명
	SaleStCd      string `json:"sl_state_code"`         //판매상태코드
	SaleStNm      string `json:"sl_state_name"`         //판매상태명
	SaleStrdt     string `json:"sl_startdt"`            //판매시작일
	SaleEnddt     string `json:"sl_enddate"`            //판매종료일
	SaleGud       string `json:"sl_guide"`              //판매안내
	DcSaleYn      string `json:"dc_sl_fg"`              //할인판매여부
	SaleQnt       int64  `json:"sl_quantity"`           //판매수량
	SaleCpltQnt   int64  `json:"sl_compl_quantity"`     //판매완료수량
	RoytPaymRto   string `json:"royaty_pmt_ratio"`      //로열티지급비율
	RoytPaymMnyCd string `json:"royaty_pmt_money_code"` //로열티지급화폐코드
	RoytPaymMnyNm string `json:"royaty_pmt_money_name"` //로열티지급화폐명
}

// 판매정보등록 요청
type SaleInfoReg struct {
	AdmnNo        string `json:"admin_number" binding:"required"`          //관리자번호
	CartNo        string `json:"cartl_number" binding:"required"`          //카르텔번호
	SaleNm        string `json:"sl_name" binding:"required"`               //판매명
	SaleTypCd     string `json:"sl_type_code" binding:"required"`          //판매유형코드
	SaleStCd      string `json:"sl_state_code" binding:"required"`         //판매상태코드
	SaleStrdt     string `json:"sl_startdt" binding:"required"`            //판매시작일
	SaleEnddt     string `json:"sl_enddate" binding:"required"`            //판매종료일
	SaleGud       string `json:"sl_guide" binding:"omitempty"`             //판매안내
	DcSaleYn      string `json:"dc_sl_fg" binding:"omitempty"`             //할인판매여부
	SaleQnt       int64  `json:"sl_quantity" binding:"required"`           //판매수량
	RoytPaymRto   int64  `json:"royaty_pmt_ratio" binding:"omitempty"`     //로열티지급비율
	RoytPaymMnyCd string `json:"royaty_pmt_money_code" binding:"required"` //로열티지급화폐코드
}

// 판매정보수정 요청
type SaleInfoChg struct {
	AdmnNo        string `json:"admin_number" binding:"required"`          //관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"`   //카르텔NFT판매번호
	CartNo        string `json:"cartl_number" binding:"required"`          //카르텔번호
	SaleNm        string `json:"sl_name" binding:"required"`               //판매명
	SaleTypCd     string `json:"sl_type_code" binding:"required"`          //판매유형코드
	SaleStCd      string `json:"sl_state_code" binding:"required"`         //판매상태코드
	SaleStrdt     string `json:"sl_startdt" binding:"required"`            //판매시작일
	SaleEnddt     string `json:"sl_enddate" binding:"required"`            //판매종료일
	SaleGud       string `json:"sl_guide" binding:"omitempty"`             //판매안내
	DcSaleYn      string `json:"dc_sl_fg" binding:"omitempty"`             //할인판매여부
	SaleQnt       int64  `json:"sl_quantity" binding:"required"`           //판매수량
	RoytPaymRto   int64  `json:"royaty_pmt_ratio" binding:"omitempty"`     //로열티지급비율
	RoytPaymMnyCd string `json:"royaty_pmt_money_code" binding:"required"` //로열티지급화폐코드
}

// 판매정보수정 요청
type SaleInfoDel struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        //관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` //카르텔NFT판매번호
	CartNo        string `json:"cartl_number" binding:"required"`        //카르텔번호
}

// 판매이미지목록조회 요청
type SaleImgListInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        //관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` //카르텔NFT판매번호
}

type CartNftSaleImg struct {
	CartNftSaleNo    string `json:"cartl_nft_sl_number"`              //카르텔NFT판매번호
	CartNftSaleImgNo string `json:"cartl_nft_sl_img_number"`          //카르텔NFT판매이미지번호
	CartNftXpsPsnCd  string `json:"cartl_nft_exposure_position_code"` //카르텔NFT노출위치코드
	ImgResolCd       string `json:"img_resolu_code"`                  //이미지해상도코드
	ImgFilePath      string `json:"img_file_path"`                    //이미지파일경로
}

// 판매이미지목록조회 회신
type SaleImgListInqReply struct {
	CartNftSaleImgList []CartNftSaleImg `json:"cartl_nft_sl_img_list"` //카르텔NFT판매이미지목록
}

// 판매이미지저장 요청
type SaleImgSave struct {
	AdmnNo           string `json:"admin_number" binding:"required"`
	CartNftSaleNo    string `json:"cartl_nft_sl_number" binding:"required"`              //카르텔NFT판매번호        //관리자번호
	CartNftSaleImgNo string `json:"cartl_nft_sl_img_number" binding:"omitempty"`         //카르텔NFT판매이미지번호
	CartNftXpsPsnCd  string `json:"cartl_nft_exposure_position_code" binding:"required"` //카르텔NFT노출위치코드
	ImgFilePath      string `json:"img_file_path" binding:"required"`                    //이미지파일경로
}

// 판매이미지삭제 요청
type SaleImgDel struct {
	AdmnNo           string `json:"admin_number" binding:"required"`            //관리자번호
	CartNftSaleImgNo string `json:"cartl_nft_sl_img_number" binding:"required"` //카르텔NFT판매이미지번호
}

// 판매가격목록조회 요청
type SalePriceListInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        //관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` //카르텔NFT판매번호
	PageNo        int64  `json:"page_number" binding:"required"`         //페이지번호
	Pagerecnum    int64  `json:"pagerecnum" binding:"required"`          //페이지당출력레코드수
}

type SalePrice struct {
	CartNftSaleNo      string `json:"cartl_nft_sl_number"`       //카르텔NFT판매번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number"` //카르텔NFT판매가격번호
	PmtMetdCd          string `json:"payment_mthd_code"`         //결제수단코드
	PmtMetdNm          string `json:"payment_mthd_name"`         //결제수단명
	SalePriceCalc      string `json:"sl_price_calculation"`      //판매가격계산
	BascPmtMnyPrice    int64  `json:"basic_payment_money_price"` //기준결제화폐가격
	BascPmtMnyNm       string `json:"basic_payment_money_name"`  //기준결제화폐명
	PmtMnyCd           string `json:"payment_money_code"`        //결제화폐코드
	PmtMnyNm           string `json:"payment_money_name"`        //결제화폐명
	PriceApclStCd      string `json:"price_apply_state_code"`    //가격적용상태코드
	PriceApclStNm      string `json:"price_apply_state_name"`    //가격적용상태명
	ApclStrdt          string `json:"apply_startdt"`             //적용시작일
	ApclEnddt          string `json:"apply_enddate"`             //적용종료일
	SalePriceQnt       string `json:"sl_price_quantity"`         //판매가격수량
	SrtSeq             int64  `json:"sort_seqen"`                //정렬순서
	Regdt              string `json:"registdate"`                //등록일
	Moddt              string `json:"moddate"`                   //수정일
}

// 판매가격목록조회 회신
type SalePriceListInqReply struct {
	SalePriceList []SalePrice          `json:"sl_price_list"` //판매가격목록
	PageInfo      *page.SimplyPageInfo `json:"page_info"`     //페이지정보
}

// 판매가격정렬순서변경 요청
type SalePriceSrtSeqChg struct {
	AdmnNo                string `json:"admin_number" binding:"required"`                     //관리자번호
	CartNftSalePriceNo    string `json:"cartl_nft_sl_price_number" binding:"required"`        //카르텔NFT판매가격번호
	TgtCartNftSalePriceNo string `json:"target_cartl_nft_sl_price_number" binding:"required"` //대상카르텔NFT판매가격번호
}

// 판매가격상세정보조회 요청
type SalePriceDtlsInfoInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              //관리자번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` //카르텔NFT판매가격번호
}

type PriceXpsDv struct {
	PriceXpsDvCd string `json:"price_exposure_div_code"` //가격노출구분코드
	PriceXpsDvNm string `json:"price_exposure_div_name"` //가격노출구분명
}

// 판매가격상세정보조회 회신
type SalePriceDtlsInfoInqReply struct {
	PmtMetdCd       string       `json:"payment_mthd_code"`                //결제수단코드
	PmtMetdNm       string       `json:"payment_mthd_name"`                //결제수단명
	PmtMnyCd        string       `json:"payment_money_code"`               //결제화폐코드
	PmtMnyNm        string       `json:"payment_money_name"`               //결제화폐명
	SalePriceCalc   string       `json:"sl_price_calculation"`             //판매가격계산
	BascPmtMnyPrice int64        `json:"basic_payment_money_price"`        //기준결제화폐가격
	PriceApclStCd   string       `json:"price_apply_state_code"`           //가격적용상태코드
	PriceApclStNm   string       `json:"price_apply_state_name"`           //가격적용상태명
	ApclStrdt       string       `json:"apply_startdt"`                    //적용시작일
	ApclEnddt       string       `json:"apply_enddate"`                    //적용종료일
	SalePriceQnt    string       `json:"sl_price_quantity"`                //판매가격수량
	RpsSalePriceYn  string       `json:"representation_sl_price_fg"`       //대표판매가격여부
	SalePriceCalcCd string       `json:"sl_price_calculation_code"`        //판매가격계산코드
	SalePriceCalcNm string       `json:"sl_price_calculation_name"`        //판매가격계산명
	BascPmtMnyCd    string       `json:"basic_payment_money_code"`         //기준결제화폐코드
	BascPmtMnyNm    string       `json:"basic_payment_money_name"`         //기준결제화폐명
	PriceXpsDvList  []PriceXpsDv `json:"price_exposure_div_list" gorm:"-"` //가격노출구분목록
	AndidIapPriceId string       `json:"android_inapp_price_id"`           //안드로이드인앱가격ID
	IosIapPriceId   string       `json:"ios_inapp_price_id"`               //IOS인앱가격ID
	Regdt           string       `json:"registdate"`                       //등록일
	Moddt           string       `json:"moddate"`                          //수정일
}

type PriceXpsDvReq struct {
	PriceXpsDvCd string `json:"price_exposure_div_code" binding:"omitempty"` //가격노출구분코드
}

// 판매가격정보등록 요청
type SalePriceInfoReg struct {
	AdmnNo            string          `json:"admin_number" binding:"required"`                   //관리자번호
	CartNftSaleNo     string          `json:"cartl_nft_sl_number" binding:"required"`            //카르텔NFT판매번호
	PmtMetdCd         string          `json:"payment_mthd_code" binding:"required"`              //결제수단코드
	PmtMnyCd          string          `json:"payment_money_code" binding:"required"`             //결제화폐코드
	PriceApclStCd     string          `json:"price_apply_state_code" binding:"required"`         //가격적용상태코드
	ApclStrdt         string          `json:"apply_startdt" binding:"required"`                  //적용시작일
	ApclEnddt         string          `json:"apply_enddate" binding:"required"`                  //적용종료일
	SalePriceQnt      int64           `json:"sl_price_quantity" binding:"omitempty"`             //판매가격수량
	RpsSalePriceYn    string          `json:"representation_sl_price_fg" binding:"required"`     //대표판매가격여부
	SalePriceCalcDvCd string          `json:"sl_price_calculation_div_code" binding:"omitempty"` //판매가격계산구분코드
	BascPmtMnyCd      string          `json:"basic_payment_money_code" binding:"omitempty"`      //기준결제화폐코드
	BascPmtMnyPrice   int64           `json:"basic_payment_money_price" binding:"omitempty"`     //기준결제화폐가격
	PriceXpsDvList    []PriceXpsDvReq `json:"price_exposure_div_list" binding:"omitempty"`       //가격노출구분목록
	AndidIapPriceId   string          `json:"android_inapp_price_id" binding:"omitempty"`        //안드로이드인앱가격ID
	IosIapPriceId     string          `json:"ios_inapp_price_id" binding:"omitempty"`            //IOS인앱가격ID
}

// 판매가격정보수정 요청
type SalePriceInfoChg struct {
	AdmnNo             string          `json:"admin_number" binding:"required"`                  //관리자번호
	CartNftSalePriceNo string          `json:"cartl_nft_sl_price_number" binding:"required"`     //카르텔NFT판매가격번호
	PmtMetdCd          string          `json:"payment_mthd_code" binding:"required"`             //결제수단코드
	PmtMnyCd           string          `json:"payment_money_code" binding:"required"`            //결제화폐코드
	PriceApclStCd      string          `json:"price_apply_state_code" binding:"required"`        //가격적용상태코드
	ApclStrdt          string          `json:"apply_startdt" binding:"required"`                 //적용시작일
	ApclEnddt          string          `json:"apply_enddate" binding:"required"`                 //적용종료일
	SalePriceQnt       int64           `json:"sl_price_quantity" binding:"required"`             //판매가격수량
	RpsSalePriceYn     string          `json:"representation_sl_price_fg" binding:"required"`    //대표판매가격여부
	SalePriceCalcDvCd  string          `json:"sl_price_calculation_div_code" binding:"required"` //판매가격계산구분코드
	BascPmtMnyCd       string          `json:"basic_payment_money_code" binding:"required"`      //기준결제화폐코드
	BascPmtMnyPrice    int64           `json:"basic_payment_money_price" binding:"omitempty"`    //기준결제화폐가격
	PriceXpsDvList     []PriceXpsDvReq `json:"price_exposure_div_list" binding:"omitempty"`      //가격노출구분목록
	AndidIapPriceId    string          `json:"android_inapp_price_id" binding:"omitempty"`       //안드로이드인앱가격ID
	IosIapPriceId      string          `json:"ios_inapp_price_id" binding:"omitempty"`           //IOS인앱가격ID
}

// 판매가격정보삭제 요청
type SalePriceInfoDel struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              //관리자번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` //카르텔NFT판매가격번호
}

// 판매할인목록조회 요청
type SaleDcListInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              //관리자번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` //카르텔NFT판매가격번호
	PageNo             int64  `json:"page_number" binding:"required"`               //페이지번호
	Pagerecnum         int64  `json:"pagerecnum" binding:"required"`                //페이지당출력레코드수
}

type SaleDc struct {
	SaleDcNo           string `json:"sl_dc_number"`              //판매할인번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number"` //카르텔NFT판매가격번호
	RegSeq             int64  `json:"reg_seq"`                   //등록SEQ
	DcNm               string `json:"dc_name"`                   //할인명
	DcTypCd            string `json:"dc_type_code"`              //할인유형코드
	DcTypNm            string `json:"dc_type_name"`              //할인유형명
	DcStCd             string `json:"dc_state_code"`             //할인상태코드
	DcStNm             string `json:"dc_state_name"`             //할인상태명
	DcStrdt            string `json:"dc_startdt"`                //할인시작일
	DcEnddt            string `json:"dc_enddate"`                //할인종료일
	DcMthdCd           string `json:"dc_method_code"`            //할인방식코드
	DcMthdNm           string `json:"dc_method_name"`            //할인방식명
	DcAmt              string `json:"dc_amount"`                 //할인액
	Dcrt               string `json:"dc_rate"`                   //할인율
	Regdt              string `json:"registdate"`                //등록일
	Moddt              string `json:"moddate"`                   //수정일
}

// 판매할인목록조회 회신
type SaleDcListInqReply struct {
	SaleDcList []SaleDc             `json:"sl_dc_list"` //판매할인목록
	PageInfo   *page.SimplyPageInfo `json:"page_info"`  //페이지정보
}

// 판매할인상세정보조회 요청
type SaleDcDtlsInfoInq struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              //관리자번호
	SaleDcNo           string `json:"sl_dc_number" binding:"required"`              //판매할인번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` //카르텔NFT판매가격번호
	RegSeq             int64  `json:"reg_seq" binding:"required"`                   //등록SEQ
}

// 판매활인상세정보조회 회신
type SaleDcDtlsInfoInqReply struct {
	DcNm     string `json:"dc_name"`        //할인명
	DcTypCd  string `json:"dc_type_code"`   //할인유형코드
	DcTypNm  string `json:"dc_type_name"`   //할인유형명
	DcStCd   string `json:"dc_state_code"`  //할인상태코드
	DcStNm   string `json:"dc_state_name"`  //할인상태명
	DcStrdt  string `json:"dc_startdt"`     //할인시작일
	DcEnddt  string `json:"dc_enddate"`     //할인종료일
	DcMthdCd string `json:"dc_method_code"` //할인방식코드
	DcMthdNm string `json:"dc_method_name"` //할인방식명
	DcAmt    string `json:"dc_amount"`      //할인액
	DcRt     string `json:"dc_rate"`        //할인율
	Regdt    string `json:"registdate"`     //등록일
	Moddt    string `json:"moddate"`        //수정일
}

// 판매할인등록 요청
type SaleDcReg struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              //관리자번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` //카르텔NFT판매가격번호
	DcNm               string `json:"dc_name" binding:"required"`                   //할인명
	DcTypCd            string `json:"dc_type_code" binding:"required"`              //할인유형코드
	DcStCd             string `json:"dc_state_code" binding:"required"`             //할인상태코드
	DcStrdt            string `json:"dc_startdt" binding:"required"`                //할인시작일
	DcEnddt            string `json:"dc_enddate" binding:"required"`                //할인종료일
	DcMthdCd           string `json:"dc_method_code" binding:"required"`            //할인방식코드
	DcAmt              int64  `json:"dc_amount" binding:"omitempty"`                //할인액
	DcRt               int64  `json:"dc_rate" binding:"omitempty"`                  //할인율
}

// 판매할인수정 요청
type SaleDcChg struct {
	AdmnNo             string `json:"admin_number" binding:"required"`              //관리자번호
	SaleDcNo           string `json:"sl_dc_number" binding:"required"`              //판매할인번호
	CartNftSalePriceNo string `json:"cartl_nft_sl_price_number" binding:"required"` //카르텔NFT판매가격번호
	RegSeq             int64  `json:"reg_seq" binding:"required"`                   //등록SEQ
	DcNm               string `json:"dc_name" binding:"required"`                   //할인명
	DcTypCd            string `json:"dc_type_code" binding:"required"`              //할인유형코드
	DcStCd             string `json:"dc_state_code" binding:"required"`             //할인상태코드
	DcStrdt            string `json:"dc_startdt" binding:"required"`                //할인시작일
	DcEnddt            string `json:"dc_enddate" binding:"required"`                //할인종료일
	DcMthdCd           string `json:"dc_method_code" binding:"required"`            //할인방식코드
	DcAmt              int64  `json:"dc_amount" binding:"omitempty"`                //할인액
	DcRt               int64  `json:"dc_rate" binding:"omitempty"`                  //할인율
}

// 판매할인삭제 요청
type SaleDcDel struct {
	AdmnNo   string `json:"admin_number" binding:"required"` //관리자번호
	SaleDcNo string `json:"sl_dc_number" binding:"required"` //판매할인번호
	RegSeq   int64  `json:"reg_seq" binding:"required"`      //등록SEQ
}

// 판매NFT목록조회 요청
type SaleNftListInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        //관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` //카르텔NFT판매번호
	CartNftNm     string `json:"cartl_nft_name" binding:"omitempty"`     //카르텔NFT명
	NftKindNo     string `json:"nft_kind_number" binding:"omitempty"`    //NFT종류번호
	NftCtgrNo     string `json:"nft_catgy_number" binding:"omitempty"`   //NFT카테고리번호
	PageNo        int64  `json:"page_number" binding:"required"`         //페이지번호
	Pagerecnum    int64  `json:"pagerecnum" binding:"required"`          //페이지당출력레코드수
}

type CartNft struct {
	CartNftNo   string `json:"cartl_nft_number"`     //카르텔NFT번호
	CartNftNm   string `json:"cartl_nft_name"`       //카르텔NFT명
	CartNftStCd string `json:"cartl_nft_state_code"` //카르텔NFT상태코드
	CartNftStNm string `json:"cartl_nft_state_name"` //카르텔NFT상태명
}

// 판매NFT목록조회 회신
type SaleNftListInqReply struct {
	CartNftList []CartNft            `json:"cartl_nft_list"` //카르텔NFT목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`      //페이지정보
}

type CartNftRegList struct {
	CartNftNo string `json:"cartl_nft_number" binding:"required"` //카르텔NFT번호
}

// 판매NFT등록 요청
type SaleNftReg struct {
	AdmnNo         string           `json:"admin_number" binding:"required"`        //관리자번호
	CartNftSaleNo  string           `json:"cartl_nft_sl_number" binding:"required"` //카르텔NFT판매번호
	CartNftRegList []CartNftRegList `json:"cartl_nft_reg_list" binding:"required"`  //카르텔NFT등록목록
}

// 판매등록NFT목록조회 요청
type SaleRegNftListInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        //관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` //카르텔NFT판매번호
	PageNo        int64  `json:"page_number" binding:"required"`         //페이지번호
	Pagerecnum    int64  `json:"pagerecnum" binding:"required"`          //페이지당출력레코드수
}

type CartNftList struct {
	CartNftNo   string `json:"cartl_nft_number"`     //카르텔NFT번호
	CartNftNm   string `json:"cartl_nft_name"`       //카르텔NFT명
	CartNftStCd string `json:"cartl_nft_state_code"` //카르텔NFT상태코드
	CartNftStNm string `json:"cartl_nft_state_name"` //카르텔NFT상태명
}

// 판매등록NFT목록조회 회신
type SaleRegNftListInqReply struct {
	CartNftList []CartNftList        `json:"cartl_nft_list"` //카르텔NFT목록
	PageInfo    *page.SimplyPageInfo `json:"page_info"`      //페이지정보
}

type CartNftDel struct {
	CartNftNo string `json:"cartl_nft_number" binding:"required"` //카르텔NFT번호
}

// 판매등록NFT삭제 요청
type SaleRegNftDel struct {
	AdmnNo         string       `json:"admin_number" binding:"required"`          //관리자번호
	CartNftSaleNo  string       `json:"cartl_nft_sl_number" binding:"required"`   //카르텔NFT판매번호
	CartNftDelList []CartNftDel `json:"cartl_nft_delete_list" binding:"required"` //카르텔NFT삭제목록
}

// 판매NFT검색조건목록조회 요청
type SaleNftSrchTrcnListInq struct {
	AdmnNo        string `json:"admin_number" binding:"required"`        //관리자번호
	CartNftSaleNo string `json:"cartl_nft_sl_number" binding:"required"` //카르텔NFT판매번호
}

type CartNftKind struct {
	NftKindNo string `json:"nft_kind_number"` //NFT종류번호
	NftKindNm string `json:"nft_kind_name"`   //NFT종류명
}

type CartNftCtgr struct {
	NftCtgrNo string `json:"nft_catgy_number"` //NFT카테고리번호
	NftCtgrNm string `json:"nft_catgy_name"`   //NFT카테고리명
}

// 판매NFT검색조건목록조회 회신
type SaleNftSrchTrcnListInqReply struct {
	CartNftKindList []CartNftKind `json:"cartl_nft_kind_list"`  //카르텔NFT종류목록
	CartNftCtgrList []CartNftCtgr `json:"cartl_nft_catgy_list"` //카르텔NFT카테고리목록
}

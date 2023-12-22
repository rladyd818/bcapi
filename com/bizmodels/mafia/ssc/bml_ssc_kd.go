package ssc

// 카르텔구독플랜목록조회 요청
type CartSscrpPlanListInq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}

type SscrpPlan struct {
	SscrpPlanNo   string `json:"subscrp_plan_number"`     //구독플랜번호
	SscrpPlanNm   string `json:"subscrp_plan_name"`       //구독플랜명
	SscrpPlanStCd string `json:"subscrp_plan_state_code"` //구독플랜상태코드
	SscrpPlanStNm string `json:"subscrp_plan_state_name"` //구독플랜상태명
	SscrpPlanLvl  int64  `json:"subscrp_plan_level"`      //구독플랜레벨
	ImgPhycPath   string `json:"img_physl_path"`          //이미지물리경로
	SscrpAmt      int64  `json:"subscrp_amount"`          //구독금액
}

// 카르텔구독플랜목록조회 회신
type CartSscrpPlanListInqReply struct {
	CartNo        string      `json:"cartl_number"`      //카르텔번호
	SscrpPlanList []SscrpPlan `json:"subscrp_plan_list"` //구독플랜목록
}

// 카르텔구독플랜상세정보조회 요청
type CartSscrpPlanDtlsInfoInq struct {
	MmbNo       string `json:"member_number" binding:"required"`       //회원번호
	CartNo      string `json:"cartl_number" binding:"required"`        //카르텔번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` //구독플랜번호
}

type CartSscrpPlanDtlsInfoInqPmtMetd struct {
	SscrpPlanPmtMetdNo string `json:"subscrp_plan_payment_mthd_number"` //구독플랜결제수단번호
	PmtMetdNm          string `json:"payment_mthd_name"`                //결제수단명
	BlkchnDvCd         string `json:"blockchain_div_code"`              //블록체인구분코드
	CoinTknCd          string `json:"coin_token_code"`                  //코인토큰코드
	UseYn              string `json:"use_fg"`                           //사용여부
}

// 카르텔구독플랜상세정보조회 회신
type CartSscrpPlanDtlsInfoInqReply struct {
	CartNo         string                            `json:"cartl_number"`               //카르텔번호
	SscrpPlanNo    string                            `json:"subscrp_plan_number"`        //구독플랜번호
	SscrpPlanNm    string                            `json:"subscrp_plan_name"`          //구독플랜명
	SscrpPlanDestn string                            `json:"subscrp_plan_desctn"`        //구독플랜설명
	SscrpPlanStCd  string                            `json:"subscrp_plan_state_code"`    //구독플랜상태코드
	SscrpPlanStNm  string                            `json:"subscrp_plan_state_name"`    //구독플랜상태명
	ImgResolCd     string                            `json:"img_resolu_code"`            //이미지해상도코드
	ImgPhycPath    string                            `json:"img_physl_path"`             //이미지물리경로
	SscrpMmsCnt    int64                             `json:"subscrp_months_count"`       //구독개월수
	SscrpAmt       int64                             `json:"subscrp_amount"`             //구독금액
	PmtMetdList    []CartSscrpPlanDtlsInfoInqPmtMetd `json:"payment_mthd_list" gorm:"-"` //결제수단목록
}

// 카르텔구독플랜생성기준정보조회 요청
type CartSscrpPlanCreBascInfoInq struct {
	MmbNo       string `json:"member_number" binding:"required"`       //회원번호
	CartNo      string `json:"cartl_number" binding:"required"`        //카르텔번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` //구독플랜번호
}

type CartSscrpPlanCreBascInfoInqPmtMetd struct {
	SscrpPlanPmtMetdNo   string `json:"subscrp_plan_payment_mthd_number"`     //구독플랜결제수단번호
	PmtTypCd             string `json:"payment_type_code"`                    //결제유형코드
	SscrpPlanPmtMetdStCd string `json:"subscrp_plan_payment_mthd_state_code"` //구독플랜결제수단상태코드
	BlkchnDvCd           string `json:"blockchain_div_code"`                  //블록체인구분코드
	CoinTknCd            string `json:"coin_token_code"`                      //코인토큰코드
	UseYn                string `json:"use_yn"`                               //사용여부
}

// 카르텔구독플랜상세정보조회 회신
type CartSscrpPlanCreBascInfoInqReply struct {
	SscrpPlanCommRt string                               `json:"subscrp_plan_commis_rate"`   //구독플랜수수료율
	PmtMetdList     []CartSscrpPlanCreBascInfoInqPmtMetd `json:"payment_mthd_list" gorm:"-"` //결제수단목록
}

// type CartSscrpPlanCrePmtMetd struct {
// 	SscrpPlanPmtMetdBascNo string `json:"subscrp_plan_payment_mthd_basic_number" binding:"required"` //구독플랜결제수단기준번호
// 	PmtTypCd               string `json:"payment_type_code" binding:"required"`                      //결제유형코드
// 	BlkchnDvCd             string `json:"blockchain_div_code" binding:"required"`                    //블록체인구분코드
// 	CoinTknCd              string `json:"coin_token_code" binding:"required"`                        //코인토큰코드
// }

// // 카르텔구독플랜생성 요청
// type CartSscrpPlanCre struct {
// 	MmbNo          string    `json:"member_number" binding:"required"`       //회원번호
// 	CartNo         string    `json:"cartl_number" binding:"required"`        //카르텔번호
// 	ImgFilePath    string    `json:"img_file_path" binding:"required"`       //이미지파일경로
// 	SscrpPlanNm    string    `json:"subscrp_plan_name" binding:"required"`   //구독플랜명
// 	SscrpPlanDestn string    `json:"subscrp_plan_desctn" binding:"required"` //구독플랜설명
// 	SscrpPlanPrice string    `json:"subscrp_plan_price" binding:"required"`  //구독플랜가격
// 	PmtMetdList    []PmtMetd `json:"payment_mthd_list" binding:"required"`   //결제수단목록
// }

// // 카르텔구독플랜생성 회신
// type CartSscrpPlanCreReply struct {
// 	CartNo         string `json:"cartl_number"`            //카르텔번호
// 	SscrpPlanNo    string `json:"subscrp_plan_number"`     //구독플랜번호
// 	SscrpPlanNm    string `json:"subscrp_plan_name"`       //구독플랜명
// 	SscrpPlanDestn string `json:"subscrp_plan_desctn"`     //구독플랜설명
// 	SscrpPlanStCd  string `json:"subscrp_plan_state_code"` //구독플랜상태코드
// 	ImgResolCd     string `json:"img_resolu_code"`         //이미지해상도코드
// 	ImgPhycPath    string `json:"img_physl_path"`          //이미지물리경로
// 	SscrpMmsCnt    int64  `json:"subscrp_months_count"`    //구독개월수
// 	SscrpAmt       int64  `json:"subscrp_amount"`          //구독금액
// 	PmtTypCd       string `json:"payment_type_code"`       //결제유형코드
// 	PmtTypNm       string `json:"payment_type_name"`       //결제유형명
// 	BlkchnDvDv     string `json:"blockchain_div_div"`      //블록체인구분구분
// 	CoinTknCd      string `json:"coin_token_code"`         //코인토큰코드
// }

// 카르텔구독플랜삭제 요청
type CartSscrpPlanDel struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	Pin_No string `json:"pinnumber" binding:"required"`     //핀번호
}

type CartSscrpPlanSavePmtMetd struct {
	SscrpPlanPmtMetdNo   string `json:"subscrp_plan_payment_mthd_number"`                        //구독플랜결제수단번호
	PmtTypCd             string `json:"payment_type_code" binding:"required"`                    //결제유형코드
	SscrpPlanPmtMetdStCd string `json:"subscrp_plan_payment_mthd_state_code" binding:"required"` //구독플랜결제수단상태코드
	BlkchnDvCd           string `json:"blockchain_div_code" binding:"required"`                  //블록체인구분코드
	CoinTknCd            string `json:"coin_token_code" binding:"required"`                      //코인토큰코드
	UseYn                string `json:"use_fg" binding:"required"`                               //사용여부
}

// 카르텔구독플랜저장 요청
type CartSscrpPlanSave struct {
	MmbNo          string                     `json:"member_number" binding:"required"`           //회원번호
	CartNo         string                     `json:"cartl_number" binding:"required"`            //카르텔번호
	Pin_No         string                     `json:"pinnumber" binding:"required"`               //핀번호
	SscrpPlanNo    string                     `json:"subscrp_plan_number" binding:"required"`     //구독플랜번호
	SscrpPlanStCd  string                     `json:"subscrp_plan_state_code" binding:"required"` //구독플랜상태코드
	ImgFilePath    string                     `json:"img_file_path" binding:"omitempty"`          //이미지파일경로
	SscrpPlanNm    string                     `json:"subscrp_plan_name" binding:"required"`       //구독플랜명
	SscrpPlanDestn string                     `json:"subscrp_plan_desctn" binding:"required"`     //구독플랜설명
	SscrpPlanPrice int64                      `json:"subscrp_plan_price" binding:"required"`      //구독플랜가격
	PmtMetdList    []CartSscrpPlanSavePmtMetd `json:"payment_mthd_list" binding:"required"`       //결제수단목록
}

// 카르텔구독가능플랜목록조회 요청
type CartSscrpPosbPlanListInq struct {
	MmbNo       string `json:"member_number" binding:"required"`        //회원번호
	CartNo      string `json:"cartl_number" binding:"required"`         //카르텔번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"omitempty"` //구독플랜번호
}

type CartSscrpPosbPlan struct {
	SscrpPlanNo    string `json:"subscrp_plan_number"`     //구독플랜번호
	SscrpPlanNm    string `json:"subscrp_plan_name"`       //구독플랜명
	SscrpPlanStCd  string `json:"subscrp_plan_state_code"` //구독플랜상태코드
	SscrpPlanStNm  string `json:"subscrp_plan_state_name"` //구독플랜상태명
	SscrpPlanLvl   int64  `json:"subscrp_plan_level"`      //구독플랜레벨
	ImgPhycPath    string `json:"img_physl_path"`          //이미지물리경로
	SscrpPlanDestn string `json:"subscrp_plan_desctn"`     //구독플랜설명
	SscrpAmt       int64  `json:"subscrp_amount"`          //구독금액
}

// 카르텔구독가능플랜목록조회 회신
type CartSscrpPosbPlanListInqReply struct {
	CartNo             string              `json:"cartl_number"`                 //카르텔번호
	CurSscrpPlanNo     string              `json:"current_subscrp_plan_number"`  //현재구독플랜번호
	CurSscrpPlanNm     string              `json:"current_subscrp_plan_name"`    //현재구독플랜명
	CurSscrpPlanPrice  int64               `json:"current_subscrp_plan_price"`   //현재구독플랜가격
	CurSscrpPlanLvl    int64               `json:"current_subscrp_plan_level"`   //현재구독플랜레벨
	CurSscrpEnddt      string              `json:"current_subscrp_enddate"`      //현재구독종료일
	CurSscrpPlanImgUrl string              `json:"current_subscrp_plan_img_url"` //현재구독플랜이미지URL
	SscrpPlanList      []CartSscrpPosbPlan `json:"subscrp_plan_list" gorm:"-"`   //구독플랜목록
}

// 카르텔구독플랜구매정보조회 요청
type CartSscrpPlanPchInfoInq struct {
	MmbNo       string `json:"member_number" binding:"required"`       //회원번호
	CartNo      string `json:"cartl_number" binding:"required"`        //카르텔번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` //구독플랜번호
}

// 카르텔구독플랜구매정보조회 회신
type CartSscrpPlanPchInfoInqReply struct {
	CartNo          string `json:"cartl_number"`                //카르텔번호
	CurSscrpPlanNo  string `json:"current_subscrp_plan_number"` //현재구독플랜번호
	CurSscrpPlanNm  string `json:"current_subscrp_plan_name"`   //현재구독플랜명
	CurSscrpEnddt   string `json:"current_subscrp_enddate"`     //현재구독종료일
	SscrpPlanNo     string `json:"subscrp_plan_number"`         //구독플랜번호
	SscrpPlanNm     string `json:"subscrp_plan_name"`           //구독플랜명
	SscrpPlanDestn  string `json:"subscrp_plan_desctn"`         //구독플랜설명
	SscrpPlanPrice  int64  `json:"subscrp_plan_price"`          //구독플랜가격
	SscrpPlanLvl    int64  `json:"subscrp_plan_level"`          //구독플랜레벨
	SscrpEnddt      string `json:"subscrp_enddate"`             //구독종료일
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"`        //구독플랜이미지URL
}

// 카르텔구독플랜결제수단목록조회 요청
type CartSscrpPlanPmtMetdListInq struct {
	MmbNo       string `json:"member_number" binding:"required"`       //회원번호
	CartNo      string `json:"cartl_number" binding:"required"`        //카르텔번호
	SscrpPlanNo string `json:"subscrp_plan_number" binding:"required"` //구독플랜번호
}

type CartSscrpPlanPmtMetdPmtMetd struct {
	SscrpPlanPmtMetdNo string `json:"subscrp_plan_payment_mthd_number"` //구독플랜결제수단번호
	PmtTypCd           string `json:"payment_type_code"`                //결제유형코드
	PmtMetdNm          string `json:"payment_mthd_name"`                //결제수단명
	BlkchnDvCd         string `json:"blockchain_div_code"`              //블록체인구분코드
	CoinTknCd          string `json:"coin_token_code"`                  //코인토큰코드
	UseYn              string `json:"use_fg"`                           //사용여부
}

// 카르텔구독플랜결제수단목록조회 회신
type CartSscrpPlanPmtMetdListInqReply struct {
	PmtMetdList []CartSscrpPlanPmtMetdPmtMetd `json:"payment_mthd_list"` //결제수단목록
}

// 구독플랜코인토큰가격정보조회 요청
type SscrpPlanCoinTknPriceInfoInq struct {
	MmbNo              string `json:"member_number" binding:"required"`                    //회원번호
	CartNo             string `json:"cartl_number" binding:"required"`                     //카르텔번호
	SscrpPlanNo        string `json:"subscrp_plan_number" binding:"required"`              //구독플랜번호
	SscrpPlanPmtMetdNo string `json:"subscrp_plan_payment_mthd_number" binding:"required"` //구독플랜결제수단번호
	SscrpPlanPrice     int64  `json:"subscrp_plan_price" binding:"required"`               //구독플랜가격
	BlkchnDvCd         string `json:"blockchain_div_code" binding:"required"`              //블록체인구분코드
	CoinTknCd          string `json:"coin_token_code" binding:"required"`                  //코인토큰코드
}

// 구독플랜코인토큰가격정보조회 회신
type SscrpPlanCoinTknPriceInfoInqReply struct {
	CoinTknQnt        string `json:"coin_token_quantity"`          //코인토큰수량
	VatIclsCoinTknQnt string `json:"vat_incl_coin_token_quantity"` //VAT포함코인토큰수량
	BlkchnDvCd        string `json:"blockchain_div_code"`          //블록체인구분코드
	CoinTknCd         string `json:"coin_token_code"`              //코인토큰코드
	CoinTknNm         string `json:"coin_token_name"`              //코인토큰명
}

// 구독플랜포인트가격정보조회 요청
type SscrpPlanPintPriceInfoInq struct {
	MmbNo              string `json:"member_number" binding:"required"`                    //회원번호
	CartNo             string `json:"cartl_number" binding:"required"`                     //카르텔번호
	SscrpPlanPmtMetdNo string `json:"subscrp_plan_payment_mthd_number" binding:"required"` //구독플랜결제수단번호
	SscrpPlanNo        string `json:"subscrp_plan_number" binding:"required"`              //구독플랜번호
	SscrpPlanPrice     int64  `json:"subscrp_plan_price" binding:"required"`               //구독플랜가격
}

// 구독플랜포인트가격정보조회 회신
type SscrpPlanPintPriceInfoInqReply struct {
	Pint        int64  `json:"point"`            //포인트
	VatIclsPint int64  `json:"vat_incl_point"`   //VAT포함포인트
	PintRegNo   string `json:"point_reg_number"` //포인트등록번호
	PintNm      string `json:"point_name"`       //포인트명
}

// 카르텔구독플랜법정화폐구매 요청
type CartSscrpPlanSttrMnyPch struct {
	MmbNo              string `json:"member_number" binding:"required"`                    //회원번호
	CartNo             string `json:"cartl_number" binding:"required"`                     //카르텔번호
	Pin_No             string `json:"pinnumber" binding:"required"`                        //핀번호
	PmtMetdNo          string `json:"payment_mthd_number" binding:"required"`              //결제수단번호
	SscrpPlanPmtMetdNo string `json:"subscrp_plan_payment_mthd_number" binding:"required"` //구독플랜결제수단번호
	SscrpPlanNo        string `json:"subscrp_plan_number" binding:"required"`              //구독플랜번호
	SscrpPlanPrice     int64  `json:"subscrp_plan_price" binding:"required"`               //구독플랜가격
	TotVatPrice        int64  `json:"tot_vat_price" binding:"required"`                    //총vat가격
}

// 카르텔구독플랜법정화폐구매 회신
type CartSscrpPlanSttrMnyPchReply struct {
	CartNo          string `json:"cartl_number"`                //카르텔번호
	CurSscrpPlanNo  string `json:"current_subscrp_plan_number"` //현재구독플랜번호
	SscrpPlanNm     string `json:"subscrp_plan_name"`           //구독플랜명
	SscrpPlanDestn  string `json:"subscrp_plan_desctn"`         //구독플랜설명
	TotVatIclsPrice int64  `json:"tot_vat_incl_price"`          //총vat포함가격
	PmtMetdNm       string `json:"payment_mthd_name"`           //결제수단명
	SscrpStrdt      string `json:"subscrp_startdt"`             //구독시작일
	SscrpEnddt      string `json:"subscrp_enddate"`             //구독종료일
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"`        //구독플랜이미지URL
}

// 카르텔구독플랜코인토큰구매 요청
type CartSscrpPlanCoinTknPch struct {
	MmbNo              string `json:"member_number" binding:"required"`                    //회원번호
	CartNo             string `json:"cartl_number" binding:"required"`                     //카르텔번호
	Pin_No             string `json:"pinnumber" binding:"required"`                        //핀번호
	SscrpPlanPmtMetdNo string `json:"subscrp_plan_payment_mthd_number" binding:"required"` //구독플랜결제수단번호
	SscrpPlanNo        string `json:"subscrp_plan_number" binding:"required"`              //구독플랜번호
	BlkchnDvCd         string `json:"blockchain_div_code" binding:"required"`              //블록체인구분코드
	CoinTknCd          string `json:"coin_token_code" binding:"required"`                  //코인토큰코드
	CoinTknQnt         string `json:"coin_token_quantity" binding:"required"`              //코인토큰수량
	SscrpPlanPrice     int64  `json:"subscrp_plan_price" binding:"required"`               //구독플랜가격
	TotVatPrice        int64  `json:"tot_vat_price" binding:"required"`                    //총vat가격
}

// 카르텔구독플랜코인토큰구매 회신
type CartSscrpPlanCoinTknPchReply struct {
	CartNo          string `json:"cartl_number"`                //카르텔번호
	CurSscrpPlanNo  string `json:"current_subscrp_plan_number"` //현재구독플랜번호
	SscrpPlanNm     string `json:"subscrp_plan_name"`           //구독플랜명
	SscrpPlanDestn  string `json:"subscrp_plan_desctn"`         //구독플랜설명
	CoinTknQnt      string `json:"coin_token_quantity"`         //코인토큰수량
	PmtMetdNm       string `json:"payment_mthd_name"`           //결제수단명
	SscrpStrdt      string `json:"subscrp_startdt"`             //구독시작일
	SscrpEnddt      string `json:"subscrp_enddate"`             //구독종료일
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"`        //구독플랜이미지URL
}

// 카르텔구독플랜포인트구매 요청
type CartSscrpPlanPintPch struct {
	MmbNo              string `json:"member_number" binding:"required"`                    //회원번호
	CartNo             string `json:"cartl_number" binding:"required"`                     //카르텔번호
	Pin_No             string `json:"pinnumber" binding:"required"`                        //핀번호
	SscrpPlanPmtMetdNo string `json:"subscrp_plan_payment_mthd_number" binding:"required"` //구독플랜결제수단번호
	SscrpPlanNo        string `json:"subscrp_plan_number" binding:"required"`              //구독플랜번호
	PintRegNo          string `json:"point_reg_number" binding:"required"`                 //포인트등록번호
	Pint               int64  `json:"point" binding:"required"`                            //포인트
	SscrpPlanPrice     int64  `json:"subscrp_plan_price" binding:"required"`               //구독플랜가격
	TotVatPrice        int64  `json:"tot_vat_price" binding:"required"`                    //총vat가격
}

// 카르텔구독플랜포인트구매 회신
type CartSscrpPlanPintPchReply struct {
	CartNo          string `json:"cartl_number"`                //카르텔번호
	CurSscrpPlanNo  string `json:"current_subscrp_plan_number"` //현재구독플랜번호
	SscrpPlanNm     string `json:"subscrp_plan_name"`           //구독플랜명
	SscrpPlanDestn  string `json:"subscrp_plan_desctn"`         //구독플랜설명
	Pint            int64  `json:"point"`                       //포인트
	PmtMetdNm       string `json:"payment_mthd_name"`           //결제수단명
	SscrpStrdt      string `json:"subscrp_startdt"`             //구독시작일
	SscrpEnddt      string `json:"subscrp_enddate"`             //구독종료일
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"`        //구독플랜이미지URL
}

// 카르텔구독플랜업그레이드정보조회 요청
type CartSscrpPlanUpgrdInfoInq struct {
	MmbNo            string `json:"member_number" binding:"required"`               //회원번호
	CartNo           string `json:"cartl_number" binding:"required"`                //카르텔번호
	CurSscrpPlanNo   string `json:"current_subscrp_plan_number" binding:"required"` //현재구독플랜번호
	UpgrdSscrpPlanNo string `json:"upgrade_subscrp_plan_number" binding:"required"` //업그레이드구독플랜번호
}

// 카르텔구독플랜업그레이드정보조회 회신
type CartSscrpPlanUpgrdInfoInqReply struct {
	CartNo              string `json:"cartl_number"`                //카르텔번호
	CurSscrpPlanNo      string `json:"current_subscrp_plan_number"` //현재구독플랜번호
	CurSscrpPlanNm      string `json:"current_subscrp_plan_name"`   //현재구독플랜명
	CurSscrpEnddt       string `json:"current_subscrp_enddate"`     //현재구독종료일
	SscrpPlanNo         string `json:"subscrp_plan_number"`         //구독플랜번호
	SscrpPlanNm         string `json:"subscrp_plan_name"`           //구독플랜명
	SscrpPlanDestn      string `json:"subscrp_plan_desctn"`         //구독플랜설명
	SscrpPlanPrice      int64  `json:"subscrp_plan_price"`          //구독플랜가격
	UpgrdSscrpPlanPrice int64  `json:"upgrade_subscrp_plan_price"`  //업그레이드구독플랜가격
	SscrpPlanLvl        int64  `json:"subscrp_plan_level"`          //구독플랜레벨
	SscrpEnddt          string `json:"subscrp_enddate"`             //구독종료일
	SscrpPlanImgUrl     string `json:"subscrp_plan_img_url"`        //구독플랜이미지URL
}

// 카르텔구독플랜법정화폐업그레이드 요청
type CartSscrpPlanSttrMnyUpgrd struct {
	MmbNo               string `json:"member_number" binding:"required"`                    //회원번호
	CartNo              string `json:"cartl_number" binding:"required"`                     //카르텔번호
	Pin_No              string `json:"pinnumber" binding:"required"`                        //핀번호
	PmtMetdNo           string `json:"payment_mthd_number" binding:"required"`              //결제수단번호
	SscrpPlanPmtMetdNo  string `json:"subscrp_plan_payment_mthd_number" binding:"required"` //구독플랜결제수단번호
	CurSscrpPlanNo      string `json:"current_subscrp_plan_number" binding:"required"`      //현재구독플랜번호
	UpgrdSscrpPlanNo    string `json:"upgrade_subscrp_plan_number" binding:"required"`      //업그레이드구독플랜번호
	UpgrdSscrpPlanPrice int64  `json:"upgrade_subscrp_plan_price" binding:"required"`       //업그레이드구독플랜가격
	SscrpPlanPrice      int64  `json:"subscrp_plan_price" binding:"required"`               //구독플랜가격
	TotVatPrice         int64  `json:"tot_vat_price" binding:"required"`                    //총vat가격
}

// 카르텔구독플랜법정화폐업그레이드 회신
type CartSscrpPlanSttrMnyUpgrdReply struct {
	CartNo          string `json:"cartl_number"`                //카르텔번호
	CurSscrpPlanNo  string `json:"current_subscrp_plan_number"` //현재구독플랜번호
	SscrpPlanNm     string `json:"subscrp_plan_name"`           //구독플랜명
	SscrpPlanDestn  string `json:"subscrp_plan_desctn"`         //구독플랜설명
	TotVatPrice     int64  `json:"tot_vat_price"`               //총vat가격
	PmtMetdNm       string `json:"payment_mthd_name"`           //결제수단명
	SscrpStrdt      string `json:"subscrp_startdt"`             //구독시작일
	SscrpEnddt      string `json:"subscrp_enddate"`             //구독종료일
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"`        //구독플랜이미지URL
}

// 카르텔구독플랜코인토큰업그레이드 요청
type CartSscrpPlanCoinTknUpgrd struct {
	MmbNo               string `json:"member_number" binding:"required"`                    //회원번호
	CartNo              string `json:"cartl_number" binding:"required"`                     //카르텔번호
	Pin_No              string `json:"pinnumber" binding:"required"`                        //핀번호
	SscrpPlanPmtMetdNo  string `json:"subscrp_plan_payment_mthd_number" binding:"required"` //구독플랜결제수단번호
	CurSscrpPlanNo      string `json:"current_subscrp_plan_number" binding:"required"`      //현재구독플랜번호
	UpgrdSscrpPlanNo    string `json:"upgrade_subscrp_plan_number" binding:"required"`      //업그레이드구독플랜번호
	BlkchnDvCd          string `json:"blockchain_div_code" binding:"required"`              //블록체인구분코드
	CoinTknCd           string `json:"coin_token_code" binding:"required"`                  //코인토큰코드
	CoinTknQnt          string `json:"coin_token_quantity" binding:"required"`              //코인토큰수량
	UpgrdSscrpPlanPrice int64  `json:"upgrade_subscrp_plan_price" binding:"required"`       //업그레이드구독플랜가격
	SscrpPlanPrice      int64  `json:"subscrp_plan_price" binding:"required"`               //구독플랜가격
	TotVatPrice         int64  `json:"tot_vat_price" binding:"required"`                    //총vat가격
}

// 카르텔구독플랜코인토큰업그레이드 회신
type CartSscrpPlanCoinTknUpgrdReply struct {
	CartNo          string `json:"cartl_number"`                //카르텔번호
	CurSscrpPlanNo  string `json:"current_subscrp_plan_number"` //현재구독플랜번호
	SscrpPlanNm     string `json:"subscrp_plan_name"`           //구독플랜명
	SscrpPlanDestn  string `json:"subscrp_plan_desctn"`         //구독플랜설명
	CoinTknQnt      string `json:"coin_token_quantity"`         //코인토큰수량
	PmtMetdNm       string `json:"payment_mthd_name"`           //결제수단명
	SscrpStrdt      string `json:"subscrp_startdt"`             //구독시작일
	SscrpEnddt      string `json:"subscrp_enddate"`             //구독종료일
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"`        //구독플랜이미지URL
}

// 카르텔구독플랜포인트업그레이드 요청
type CartSscrpPlanPintUpgrd struct {
	MmbNo               string `json:"member_number" binding:"required"`                    //회원번호
	CartNo              string `json:"cartl_number" binding:"required"`                     //카르텔번호
	Pin_No              string `json:"pinnumber" binding:"required"`                        //핀번호
	SscrpPlanPmtMetdNo  string `json:"subscrp_plan_payment_mthd_number" binding:"required"` //구독플랜결제수단번호
	CurSscrpPlanNo      string `json:"current_subscrp_plan_number" binding:"required"`      //현재구독플랜번호
	UpgrdSscrpPlanNo    string `json:"upgrade_subscrp_plan_number" binding:"required"`      //업그레이드구독플랜번호
	PintRegNo           string `json:"point_reg_number" binding:"required"`                 //포인트등록번호
	Pint                int64  `json:"point" binding:"required"`                            //포인트
	UpgrdSscrpPlanPrice int64  `json:"upgrade_subscrp_plan_price" binding:"required"`       //업그레이드구독플랜가격
	SscrpPlanPrice      int64  `json:"subscrp_plan_price" binding:"required"`               //구독플랜가격
	TotVatPrice         int64  `json:"tot_vat_price" binding:"required"`                    //총vat가격
}

// 카르텔구독플랜포인트업그레이드 회신
type CartSscrpPlanPintUpgrdReply struct {
	CartNo          string `json:"cartl_number"`                //카르텔번호
	CurSscrpPlanNo  string `json:"current_subscrp_plan_number"` //현재구독플랜번호
	SscrpPlanNm     string `json:"subscrp_plan_name"`           //구독플랜명
	SscrpPlanDestn  string `json:"subscrp_plan_desctn"`         //구독플랜설명
	Pint            int64  `json:"point"`                       //포인트
	PmtMetdNm       string `json:"payment_mthd_name"`           //결제수단명
	SscrpStrdt      string `json:"subscrp_startdt"`             //구독시작일
	SscrpEnddt      string `json:"subscrp_enddate"`             //구독종료일
	SscrpPlanImgUrl string `json:"subscrp_plan_img_url"`        //구독플랜이미지URL
}

package mngstk

import (
	"bcapi/lib/utility/page"
	"database/sql"
	"github.com/shopspring/decimal"
	"time"
)

// StkPlcyListInqReq W-MNG-STK-02-001	스테이킹 정책 목록 조회
type StkPlcyListInqReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`          //관리자번호
	BlkchnDvCd  string `json:"blockchain_div_code" binding:"omitempty"`  //블록체인구분코드
	CoinTknCd   string `json:"coin_token_code" binding:"omitempty"`      //코인토큰코드
	TrmSrchDvCd string `json:"term_search_div_code" binding:"omitempty"` //기간검색구분코드
	SrchStrdt   string `json:"search_startdt" binding:"omitempty"`       //검색시작일
	SrchEnddt   string `json:"search_enddate" binding:"omitempty"`       //검색종료일
	PageNo      int64  `json:"page_number" binding:"required"`           //페이지번호
	Pagerecnum  int64  `json:"pagerecnum" binding:"required"`            //페이지당출력레코드수
}
type StkPlcyListInqReply struct {
	StkPlcyList []StkPlcyListForStkPlcyListInqReq `json:"stakg_policy_list"` //스테이킹정책목록
	PageInfo    *page.SimplyPageInfo              `json:"page_info"`         //페이지정보
}
type StkPlcyListForStkPlcyListInqReq struct {
	BlkchnDvCd     string `json:"blockchain_div_code"`          //블록체인구분코드
	BlkchnNm       string `json:"blockchain_name"`              //블록체인명
	CoinTknCd      string `json:"coin_token_code"`              //코인토큰코드
	CoinTknNm      string `json:"coin_token_name"`              //코인토큰명
	SmctrtCd       string `json:"smartcontract_code"`           //스마트컨트랙트코드
	SmctrtNm       string `json:"smartcontract_name"`           //스마트컨트랙트명
	RwrdLimtYn     string `json:"reward_limit_fg"`              //보상제한여부
	MaxRwrdCoinQnt string `json:"maximum_reward_coin_quantity"` //최대보상코인수량
	CurRwrdCoinQnt string `json:"current_reward_coin_quantity"` //현재보상코인수량
	Regdt          string `json:"registdate"`                   //등록일
	Moddt          string `json:"moddate"`                      //수정일
}

// StkPlcyDtlsInfoInqReq W-MNG-STK-02-002	스테이킹 정책 상세 정보 조회
type StkPlcyDtlsInfoInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	SmctrtCd   string `json:"smartcontract_code" binding:"required"`  //스마트컨트랙트코드
}
type StkPlcyDtlsInfoInqReply struct {
	BlkchnNm       string `json:"blockchain_name"`              //블록체인명
	CoinTknNm      string `json:"coin_token_name"`              //코인토큰명
	SmctrtNm       string `json:"smartcontract_name"`           //스마트컨트랙트명
	RwrdLimtYn     string `json:"reward_limit_fg"`              //보상제한여부
	MaxRwrdCoinQnt string `json:"maximum_reward_coin_quantity"` //최대보상코인수량
	CurRwrdCoinQnt string `json:"current_reward_coin_quantity"` //현재보상코인수량
	Regdt          string `json:"registdate"`                   //등록일
	Moddt          string `json:"moddate"`                      //수정일
}

// StkPlcyRegReq W-MNG-STK-02-003	스테이킹 정책 등록
type StkPlcyRegReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                 //관리자번호
	BlkchnDvCd     string `json:"blockchain_div_code" binding:"required"`          //블록체인구분코드
	CoinTknCd      string `json:"coin_token_code" binding:"required"`              //코인토큰코드
	SmctrtCd       string `json:"smartcontract_code" binding:"required"`           //스마트컨트랙트코드
	RwrdLimtYn     string `json:"reward_limit_fg" binding:"required"`              //보상제한여부
	MaxRwrdCoinQnt string `json:"maximum_reward_coin_quantity" binding:"required"` //최대보상코인수량
	CurRwrdCoinQnt string `json:"current_reward_coin_quantity" binding:"required"` //현재보상코인수량
}
type StkPlcyRegReply struct {
}

// StkPlcyInfoSaveReq W-MNG-STK-02-004	스테이킹 정책 정보 저장
type StkPlcyInfoSaveReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                 //관리자번호
	BlkchnDvCd     string `json:"blockchain_div_code" binding:"required"`          //블록체인구분코드
	CoinTknCd      string `json:"coin_token_code" binding:"required"`              //코인토큰코드
	SmctrtCd       string `json:"smartcontract_code" binding:"required"`           //스마트컨트랙트코드
	RwrdLimtYn     string `json:"reward_limit_fg" binding:"required"`              //보상제한여부
	MaxRwrdCoinQnt string `json:"maximum_reward_coin_quantity" binding:"required"` //최대보상코인수량
	CurRwrdCoinQnt string `json:"current_reward_coin_quantity" binding:"required"` //현재보상코인수량
}
type StkPlcyInfoSaveReply struct {
}
type StkPlcyNSmctrtInfo4StkPlcyInfoSaveReq struct {
	BlkchnDvCd string `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`      //코인토큰코드
	//SmctrtRegId    string          `json:"smartcontract_reg_id" gorm:"column:smctrt_reg_id"`             //스마트컨트랙트등록ID
	RwrdLimtYn     string          `json:"reward_limit_fg" gorm:"column:rwrd_limt_yn"`                    //보상제한여부
	MaxRwrdCoinQnt decimal.Decimal `json:"maximum_reward_coin_quantity" gorm:"column:max_rwrd_coin_qnt"`  //최대보상코인수량
	CurRwrdCoinQnt decimal.Decimal `json:"current_reward_coin_quantity" gorm:"column:cur_rwrd_coin_qnt"`  //현재보상코인수량
	Regdt          time.Time       `json:"registdate" gorm:"column:regdt"`                                //등록일
	Regr           string          `json:"regusr" gorm:"column:regr"`                                     //등록자
	Moddt          sql.NullTime    `json:"moddate" gorm:"column:moddt"`                                   //수정일
	Modifr         sql.NullString  `json:"modusr" gorm:"column:modifr"`                                   //수정자
	SmctrtRegId    string          `json:"smartcontract_reg_id" gorm:"primary_key; column:smctrt_reg_id"` //스마트컨트랙트등록ID
	//BlkchnDvCd  string         `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`                //블록체인구분코드
	SmctrtCd   string `json:"smartcontract_code" gorm:"column:smctrt_cd"`          //스마트컨트랙트코드
	SmctrtNm   string `json:"smartcontract_name" gorm:"column:smctrt_nm"`          //스마트컨트랙트명
	SmctrtStCd string `json:"smartcontract_state_code" gorm:"column:smctrt_st_cd"` //스마트컨트랙트상태코드
	TrsnId     string `json:"transaction_id" gorm:"column:trsn_id"`                //트랜잭션ID
	SmctrtAddr string `json:"smartcontract_address" gorm:"column:smctrt_addr"`     //스마트컨트랙트주소
	//Regdt       time.Time      `json:"registdate" gorm:"column:regdt"`                                //등록일
	//Regr        string         `json:"regusr" gorm:"column:regr"`                                     //등록자
	//Moddt       sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                   //수정일
	//Modifr      sql.NullString `json:"modusr" gorm:"column:modifr"`                                   //수정자
}

// StkPlcyInfoDelReq W-MNG-STK-02-005	스테이킹 정책 삭제
type StkPlcyInfoDelReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	SmctrtCd   string `json:"smartcontract_code" binding:"required"`  //스마트컨트랙트코드
}
type StkPlcyInfoDelReply struct {
}

// StkRwrdPlcyListInqReq W-MNG-STK-02-006	스테이킹 보상 정책 목록 조회
type StkRwrdPlcyListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`         //관리자번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"omitempty"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"omitempty"`     //코인토큰코드
	SmctrtCd   string `json:"smartcontract_code" binding:"omitempty"`  //스마트컨트랙트코드
	PageNo     int64  `json:"page_number" binding:"required"`          //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`           //페이지당출력레코드수
}
type StkRwrdPlcyListInqReply struct {
	StkRwrdPlcyList []StkRwrdPlcyListForStkRwrdPlcyListInqReq `json:"stakg_reward_policy_list"` //스테이킹보상정책목록
	PageInfo        *page.SimplyPageInfo                      `json:"page_info"`                //페이지정보
}
type StkRwrdPlcyListForStkRwrdPlcyListInqReq struct {
	BlkchnDvCd  string `json:"blockchain_div_code"`  //블록체인구분코드
	BlkchnNm    string `json:"blockchain_name"`      //블록체인명
	CoinTknCd   string `json:"coin_token_code"`      //코인토큰코드
	CoinTknNm   string `json:"coin_token_name"`      //코인토큰명
	SmctrtCd    string `json:"smartcontract_code"`   //스마트컨트랙트코드
	NftCrdGrdCd string `json:"nft_card_grade_code"`  //NFT카드등급코드
	NftCrdGrdNm string `json:"nft_card_grade_name"`  //NFT카드등급명
	Hall기Strdt  string `json:"halflf_startdt"`       //반감기시작일
	HallEnddt   string `json:"halflf_enddate"`       //반감기종료일
	RwrdCoinQnt string `json:"reward_coin_quantity"` //보상코인수량
	Regdt       string `json:"registdate"`           //등록일
	Moddt       string `json:"moddate"`              //수정일
}

// StkRwrdPlcyDtlsInfoInqReq W-MNG-STK-02-007	스테이킹 보상 정책 상세 정보 조회
type StkRwrdPlcyDtlsInfoInqReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`        //관리자번호
	BlkchnDvCd  string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd   string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	SmctrtCd    string `json:"smartcontract_code" binding:"omitempty"` //스마트컨트랙트코드
	NftCrdGrdCd string `json:"nft_card_grade_code" binding:"required"` //NFT카드등급코드
}
type StkRwrdPlcyDtlsInfoInqReply struct {
	BlkchnDvCd  string `json:"blockchain_div_code"`  //블록체인구분코드
	BlkchnNm    string `json:"blockchain_name"`      //블록체인명
	CoinTknCd   string `json:"coin_token_code"`      //코인토큰코드
	CoinTknNm   string `json:"coin_token_name"`      //코인토큰명
	NftCrdGrdCd string `json:"nft_card_grade_code"`  //NFT카드등급코드
	NftCrdGrdNm string `json:"nft_card_grade_name"`  //NFT카드등급명
	HallStrdt   string `json:"halflf_startdt"`       //반감기시작일
	HallEnddt   string `json:"halflf_enddate"`       //반감기종료일
	RwrdCoinQnt string `json:"reward_coin_quantity"` //보상코인수량
	Regdt       string `json:"registdate"`           //등록일
	Moddt       string `json:"moddate"`              //수정일
}

// StkRwrdPlcyRegReq W-MNG-STK-02-008	스테이킹 보상 정책 등록
type StkRwrdPlcyRegReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`         //관리자번호
	BlkchnDvCd  string `json:"blockchain_div_code" binding:"required"`  //블록체인구분코드
	CoinTknCd   string `json:"coin_token_code" binding:"required"`      //코인토큰코드
	NftCrdGrdCd string `json:"nft_card_grade_code" binding:"required"`  //NFT카드등급코드
	HallStrdt   string `json:"halflf_startdt" binding:"required"`       //반감기시작일
	HallEnddt   string `json:"halflf_enddate" binding:"required"`       //반감기종료일
	RwrdCoinQnt string `json:"reward_coin_quantity" binding:"required"` //보상코인수량
}
type StkRwrdPlcyRegReply struct {
}

// StkRwrdPlcySaveReq W-MNG-STK-02-009	스테이킹 보상 정책 저장
type StkRwrdPlcySaveReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`         //관리자번호
	BlkchnDvCd  string `json:"blockchain_div_code" binding:"required"`  //블록체인구분코드
	CoinTknCd   string `json:"coin_token_code" binding:"required"`      //코인토큰코드
	NftCrdGrdCd string `json:"nft_card_grade_code" binding:"required"`  //NFT카드등급코드
	HallStrdt   string `json:"halflf_startdt" binding:"required"`       //반감기시작일
	HallEnddt   string `json:"halflf_enddate" binding:"required"`       //반감기종료일
	RwrdCoinQnt string `json:"reward_coin_quantity" binding:"required"` //보상코인수량
}
type StkRwrdPlcySaveReply struct {
}

// StkRwrdPlcyDelReq W-MNG-STK-02-010	스테이킹 보상 정책 삭제
type StkRwrdPlcyDelReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`        //관리자번호
	BlkchnDvCd  string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd   string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	NftCrdGrdCd string `json:"nft_card_grade_code" binding:"required"` //NFT카드등급코드
}
type StkRwrdPlcyDelReply struct {
}

// SmctrtListInqReq W-MNG-STK-02-011	스마트컨트랙트 목록 조회
type SmctrtListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`              //관리자번호
	SmctrtStCd string `json:"smartcontract_state_code" binding:"omitempty"` //스마트컨트랙트상태코드
	BlkchnDvCd string `json:"blockchain_div_code" binding:"omitempty"`      //블록체인구분코드
}
type SmctrtListInqReply struct {
	SmctrtList []SmctrtList4SmctrtListInqReq `json:"smartcontract_list"` //스마트컨트랙트목록
}
type SmctrtList4SmctrtListInqReq struct {
	SmctrtCd   string `json:"smartcontract_code"`    //스마트컨트랙트코드
	SmctrtAddr string `json:"smartcontract_address"` //스마트컨트랙트주소
	SmctrtNm   string `json:"smartcontract_name"`    //스마트컨트랙트명
}

// CartStkPlcyListInqReq W-MNG-STK-03-001	카르텔 스테이킹 정책 목록 조회
type CartStkPlcyListInqReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                //관리자번호
	CartNo         string `json:"cartl_number" binding:"required"`                //카르텔번호
	BlkchnDvCd     string `json:"blockchain_div_code" binding:"omitempty"`        //블록체인구분코드
	CoinTknCd      string `json:"coin_token_code" binding:"omitempty"`            //코인토큰코드
	StkTrmSrchDvCd string `json:"stakg_term_search_div_code" binding:"omitempty"` //스테이킹기간검색구분코드
	SrchStrdt      string `json:"search_startdt" binding:"omitempty"`             //검색시작일
	SrchEnddt      string `json:"search_enddate" binding:"omitempty"`             //검색종료일
	PageNo         int64  `json:"page_number" binding:"required"`                 //페이지번호
	Pagerecnum     int64  `json:"pagerecnum" binding:"required"`                  //페이지당출력레코드수
}
type CartStkPlcyListInqReply struct {
	CartStkPlcyList []StkPlcyListForCartStkPlcyListInqReq `json:"cartl_stakg_policy_list"` //카르텔스테이킹정책목록
	PageInfo        *page.SimplyPageInfo                  `json:"page_info"`               //페이지정보
}
type StkPlcyListForCartStkPlcyListInqReq struct {
	CartNm         string `json:"cartl_name"`                   //카르텔명
	BlkchnDvCd     string `json:"blockchain_div_code"`          //블록체인구분코드
	BlkchnNm       string `json:"blockchain_name"`              //블록체인명
	CoinTknCd      string `json:"coin_token_code"`              //코인토큰코드
	CoinTknNm      string `json:"coin_token_name"`              //코인토큰명
	SmctrtCd       string `json:"smartcontract_code"`           //스마트컨트랙트코드
	SmctrtNm       string `json:"smartcontract_name"`           //스마트컨트랙트명
	RwrdLimtYn     string `json:"reward_limit_fg"`              //보상제한여부
	MaxRwrdCoinQnt string `json:"maximum_reward_coin_quantity"` //최대보상코인수량
	CurRwrdCoinQnt string `json:"current_reward_coin_quantity"` //현재보상코인수량
	Regdt          string `json:"registdate"`                   //등록일
	Moddt          string `json:"moddate"`                      //수정일
}

// CartStkPlcyDtlsInfoInqReq W-MNG-STK-03-002	카르텔 스테이킹 정책 상세 정보 조회
type CartStkPlcyDtlsInfoInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	SmctrtCd   string `json:"smartcontract_code" binding:"required"`  //스마트컨트랙트코드
}
type CartStkPlcyDtlsInfoInqReply struct {
	CartNm         string `json:"cartl_name"`                   //카르텔명
	BlkchnNm       string `json:"blockchain_name"`              //블록체인명
	CoinTknNm      string `json:"coin_token_name"`              //코인토큰명
	SmctrtNm       string `json:"smartcontract_name"`           //스마트컨트랙트명
	RwrdLimtYn     string `json:"reward_limit_fg"`              //보상제한여부
	MaxRwrdCoinQnt string `json:"maximum_reward_coin_quantity"` //최대보상코인수량
	CurRwrdCoinQnt string `json:"current_reward_coin_quantity"` //현재보상코인수량
	Regdt          string `json:"registdate"`                   //등록일
	Moddt          string `json:"moddate"`                      //수정일
}

// CartStkPlcyRegReq W-MNG-STK-03-003	카르텔 스테이킹 정책 등록
type CartStkPlcyRegReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                 //관리자번호
	CartNo         string `json:"cartl_number" binding:"required"`                 //카르텔번호
	BlkchnDvCd     string `json:"blockchain_div_code" binding:"required"`          //블록체인구분코드
	CoinTknCd      string `json:"coin_token_code" binding:"required"`              //코인토큰코드
	SmctrtCd       string `json:"smartcontract_code" binding:"required"`           //스마트컨트랙트코드
	RwrdLimtYn     string `json:"reward_limit_fg" binding:"required"`              //보상제한여부
	MaxRwrdCoinQnt string `json:"maximum_reward_coin_quantity" binding:"required"` //최대보상코인수량
	CurRwrdCoinQnt string `json:"current_reward_coin_quantity" binding:"required"` //현재보상코인수량
}
type CartStkPlcyRegReply struct {
}

// CartStkPlcyInfoSaveReq W-MNG-STK-03-004	카르텔 스테이킹 정책 정보 저장
type CartStkPlcyInfoSaveReq struct {
	AdmnNo         string `json:"admin_number" binding:"required"`                 //관리자번호
	CartNo         string `json:"cartl_number" binding:"required"`                 //카르텔번호
	BlkchnDvCd     string `json:"blockchain_div_code" binding:"required"`          //블록체인구분코드
	CoinTknCd      string `json:"coin_token_code" binding:"required"`              //코인토큰코드
	SmctrtCd       string `json:"smartcontract_code" binding:"required"`           //스마트컨트랙트코드
	RwrdLimtYn     string `json:"reward_limit_fg" binding:"required"`              //보상제한여부
	MaxRwrdCoinQnt string `json:"maximum_reward_coin_quantity" binding:"required"` //최대보상코인수량
	CurRwrdCoinQnt string `json:"current_reward_coin_quantity" binding:"required"` //현재보상코인수량
}
type CartStkPlcyInfoSaveReply struct {
}

// CartStkPlcyInfoDelReq W-MNG-STK-03-005	카르텔 스테이킹 정책 삭제
type CartStkPlcyInfoDelReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	SmctrtCd   string `json:"smartcontract_code" binding:"required"`  //스마트컨트랙트코드
}
type CartStkPlcyInfoDelReply struct {
}

// CartStkRwrdPlcyListInqReq W-MNG-STK-03-006	카르텔 스테이킹 보상 정책 목록 조회
type CartStkRwrdPlcyListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	SmctrtCd   string `json:"smartcontract_code" binding:"required"`  //스마트컨트랙트코드
	PageNo     int64  `json:"page_number" binding:"required"`         //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`          //페이지당출력레코드수
}
type CartStkRwrdPlcyListInqReply struct {
	StkRwrdPlcyList []StkRwrdPlcyListCartStkRwrdPlcyListInqReq `json:"stakg_reward_policy_list"` //스테이킹보상정책목록
	PageInfo        *page.SimplyPageInfo                       `json:"page_info"`                //페이지정보
}
type StkRwrdPlcyListCartStkRwrdPlcyListInqReq struct {
	BlkchnDvCd  string `json:"blockchain_div_code"`  //블록체인구분코드
	BlkchnNm    string `json:"blockchain_name"`      //블록체인명
	CoinTknCd   string `json:"coin_token_code"`      //코인토큰코드
	CoinTknNm   string `json:"coin_token_name"`      //코인토큰명
	SmctrtCd    string `json:"smartcontract_code"`   //스마트컨트랙트코드
	NftKindNo   string `json:"nft_kind_number"`      //NFT종류번호
	NftKindNm   string `json:"nft_kind_name"`        //NFT종류명
	HallStrdt   string `json:"halflf_startdt"`       //반감기시작일
	HallEnddt   string `json:"halflf_enddate"`       //반감기종료일
	RwrdCoinQnt string `json:"reward_coin_quantity"` //보상코인수량
	Regdt       string `json:"registdate"`           //등록일
	Moddt       string `json:"moddate"`              //수정일
}

// CartStkRwrdPlcyDtlsInfoInqReq W-MNG-STK-03-007	카르텔 스테이킹 보상 정책 상세 정보 조회
type CartStkRwrdPlcyDtlsInfoInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	SmctrtCd   string `json:"smartcontract_code" binding:"required"`  //스마트컨트랙트코드
	NftKindNo  string `json:"nft_kind_number" binding:"required"`     //NFT종류번호
}
type CartStkRwrdPlcyDtlsInfoInqReply struct {
	BlkchnDvCd  string `json:"blockchain_div_code"`  //블록체인구분코드
	BlkchnNm    string `json:"blockchain_name"`      //블록체인명
	CoinTknCd   string `json:"coin_token_code"`      //코인토큰코드
	CoinTknNm   string `json:"coin_token_name"`      //코인토큰명
	NftKindNo   string `json:"nft_kind_number"`      //NFT종류번호
	NftKindNm   string `json:"nft_kind_name"`        //NFT종류명
	HallStrdt   string `json:"halflf_startdt"`       //반감기시작일
	HallEnddt   string `json:"halflf_enddate"`       //반감기종료일
	RwrdCoinQnt string `json:"reward_coin_quantity"` //보상코인수량
	Regdt       string `json:"registdate"`           //등록일
	Moddt       string `json:"moddate"`              //수정일
}

// CartStkRwrdPlcyRegReq W-MNG-STK-03-008	카르텔 스테이킹 보상 정책 등록
type CartStkRwrdPlcyRegReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`         //관리자번호
	CartNo      string `json:"cartl_number" binding:"required"`         //카르텔번호
	BlkchnDvCd  string `json:"blockchain_div_code" binding:"required"`  //블록체인구분코드
	CoinTknCd   string `json:"coin_token_code" binding:"required"`      //코인토큰코드
	SmctrtCd    string `json:"smartcontract_code" binding:"required"`   //스마트컨트랙트코드
	NftKindNo   string `json:"nft_kind_number" binding:"required"`      //NFT종류번호
	HallStrdt   string `json:"halflf_startdt" binding:"required"`       //반감기시작일
	HallEnddt   string `json:"halflf_enddate" binding:"required"`       //반감기종료일
	RwrdCoinQnt string `json:"reward_coin_quantity" binding:"required"` //보상코인수량
}
type CartStkRwrdPlcyRegReply struct {
}
type CartNNftKind4CartStkRwrdPlcyRegReq struct {
	CartRegId        string `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`
	CartNo           string `json:"cartl_number" gorm:"column:cart_no"`
	CartNftKindRegId string `json:"cartl_nft_kind_reg_id" gorm:"column:cart_nft_kind_reg_id"` // 카르텔nft종류등록ID
	//CartRegId        string       `json:"cartl_reg_id" gorm:"column:cart_reg_id"`                   // 카르텔등록ID
	NftKindNm string `json:"nft_kind_name" gorm:"column:nft_kind_nm"`   // nft종류명
	UseYn     string `json:"use_fg" gorm:"column:use_yn"`               // 사용여부
	NftKindNo string `json:"nft_kind_number" gorm:"column:nft_kind_no"` // nft종류번호
}

// CartStkRwrdPlcySaveReq W-MNG-STK-03-009	카르텔 스테이킹 보상 정책 저장
type CartStkRwrdPlcySaveReq struct {
	AdmnNo      string `json:"admin_number" binding:"required"`         //관리자번호
	CartNo      string `json:"cartl_number" binding:"required"`         //카르텔번호
	BlkchnDvCd  string `json:"blockchain_div_code" binding:"required"`  //블록체인구분코드
	CoinTknCd   string `json:"coin_token_code" binding:"required"`      //코인토큰코드
	SmctrtCd    string `json:"smartcontract_code" binding:"required"`   //스마트컨트랙트코드
	NftKindNo   string `json:"nft_kind_number" binding:"required"`      //NFT종류번호
	HallStrdt   string `json:"halflf_startdt" binding:"required"`       //반감기시작일
	HallEnddt   string `json:"halflf_enddate" binding:"required"`       //반감기종료일
	RwrdCoinQnt string `json:"reward_coin_quantity" binding:"required"` //보상코인수량
}
type CartStkRwrdPlcySaveReply struct {
}

// CartStkRwrdPlcyDelReq W-MNG-STK-03-010	카르텔 스테이킹 보상 정책 삭제
type CartStkRwrdPlcyDelReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`        //관리자번호
	CartNo     string `json:"cartl_number" binding:"required"`        //카르텔번호
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` //블록체인구분코드
	CoinTknCd  string `json:"coin_token_code" binding:"required"`     //코인토큰코드
	SmctrtCd   string `json:"smartcontract_code" binding:"required"`  //스마트컨트랙트코드
	NftKindNo  string `json:"nft_kind_number" binding:"required"`     //NFT종류번호
}
type CartStkRwrdPlcyDelReply struct {
}

// CartSmctrtListInqReq W-MNG-STK-03-011	카르텔 스마트컨트랙트 코드 목록 조회
type CartSmctrtListInqReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`              //관리자번호
	CartNo     string `json:"cartl_number" binding:"required"`              //카르텔번호
	SmctrtStCd string `json:"smartcontract_state_code" binding:"omitempty"` //스마트컨트랙트상태코드
	BlkchnDvCd string `json:"blockchain_div_code" binding:"omitempty"`      //블록체인구분코드
}
type CartSmctrtListInqReply struct {
	CartSmctrtList []CartSmctrtList4CartSmctrtListInqReq `json:"cartl_smartcontract_list"` //카르텔스마트컨트랙트목록
}
type CartSmctrtList4CartSmctrtListInqReq struct {
	CartSmctrtCd   string `json:"cartl_smartcontract_code"`    //카르텔스마트컨트랙트코드
	CartSmctrtAddr string `json:"cartl_smartcontract_address"` //카르텔스마트컨트랙트주소
	CartSmctrtNm   string `json:"cartl_smartcontract_name"`    //카르텔스마트컨트랙트명
}

// CartNftKindListInqReq W-MNG-STK-03-012	카르텔 NFT 종류 목록 조회
type CartNftKindListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` //관리자번호
	CartNo string `json:"cartl_number" binding:"required"` //카르텔번호
}
type CartNftKindListInqReply struct {
	CartNftKindList []CartNftKindList4CartNftKindListInqReq `json:"cartl_nft_kind_list"` //카르텔NFT종류목록
}
type CartNftKindList4CartNftKindListInqReq struct {
	NftKindNo string `json:"nft_kind_number"` //NFT종류번호
	NftKindNm string `json:"nft_kind_name"`   //NFT종류명
}

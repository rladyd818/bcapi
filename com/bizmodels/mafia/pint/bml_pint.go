package pint

import (
	"time"
)

// MmbHoldPintInqReq 회원보유포인트조회 요청
type MmbHoldPintInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

// MmbHoldPintInqReply 회원보유포인트조회 응답
type MmbHoldPintInqReply struct {
	PintNm       string `json:"point_name"`          // 포인트명
	HoldPint     string `json:"holding_point"`       // 보유포인트
	HoldSposPint string `json:"holding_spnsh_point"` // 보유후원포인트
}

// MmbHoldPintInfo : 회원보유포인트
type MmbHoldPintInfo struct {
	HoldPint        int64  `json:"holding_point" gorm:"column:hold_pint"`                             // 보유포인트
	MmbHoldPintStCd string `json:"member_holding_point_state_code" gorm:"column:mmb_hold_pint_st_cd"` // 회원보유포인트상태코드
	PintNm          string `json:"point_name" gorm:"column:pint_nm"`                                  // 포인트명
}

// CartMmbHoldSposPintInfo : 카르텔회원보유후원포인트
type CartMmbHoldSposPintInfo struct {
	SposHoldPint int64  `json:"spnsh_holding_point" gorm:"column:spos_hold_pint"` // 후원보유포인트
	PintNm       string `json:"point_name" gorm:"column:pint_nm"`                 // 포인트명
}

// PintUtlzRcrd : 포인트이용기록
type PintUtlzRcrd struct {
	TotPintAmt          int64
	ComCdAndPintAmtList []ComCdAndPintAmt
}

// ComCdAndPintAmt : 포인트 적립, 포인트 사용 로깅용 구조체
type ComCdAndPintAmt struct {
	ComCd   string
	ComCdNm string
	PintAmt int64
}

// PintUnfyUtlzPtclInqReq 포인트통합이용내역조회 요청
type PintUnfyUtlzPtclInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	SrchYr string `json:"search_year" binding:"omitempty"`  // 검색연도
}

// PintUnfyUtlzPtclInqReply 포인트통합이용내역조회 응답
type PintUnfyUtlzPtclInqReply struct {
	PintAcmlPtclList []PintAcmlPtcl `json:"point_accumulate_particulars_list"` // 포인트적립내역목록
	PintUsePtclList  []PintUsePtcl  `json:"point_use_particulars_list"`        // 포인트사용내역목록
}

type PintAcmlPtcl struct {
	PintAcmlNo    string `json:"point_accumulate_number"`           // 포인트적립번호
	PintAcmlCd    string `json:"point_accumulate_code"`             // 포인트적립코드
	PintAcmlCdNm  string `json:"point_accumulate_code_name"`        // 포인트적립코드명
	PintAcmlDestn string `json:"point_accumulate_desctn,omitempty"` // 포인트적립설명
	AcmlPint      int64  `json:"accumulate_point"`                  // 적립포인트
	PintAcmldt    string `json:"point_accumulatedate"`              // 포인트적립일
}

type PintUsePtcl struct {
	PintUseNo    string `json:"point_use_number"`    // 포인트사용번호
	PintUseCd    string `json:"point_use_code"`      // 포인트사용코드
	PintUseCdNm  string `json:"point_use_code_name"` // 포인트사용코드명
	PintUseDestn string `json:"point_use_desctn"`    // 포인트사용설명
	UsePint      int64  `json:"use_point"`           // 사용포인트
	PintUsedy    string `json:"point_useday"`        // 포인트사용일
}

// PintPmtPtclListInqReq 포인트결제내역목록조회 요청
type PintPmtPtclListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	SrchYr string `json:"search_year" binding:"omitempty"`  // 검색연도
}

// PintPmtPtclListInqReply 포인트결제내역목록조회 응답
type PintPmtPtclListInqReply struct {
	PintPmtPtclList []PintPmtPtcl `json:"point_payment_particulars_list"` // 포인트결제내역목록
}

type PintPmtPtcl struct {
	ChagPmtNo  string    `json:"charg_payment_number"`    // 충전결제번호
	PmtTypCd   string    `json:"payment_type_code"`       // 결제유형코드
	PmtTypCdNm string    `json:"payment_type_code_name"`  // 결제유형코드명
	PmtAmt     string    `json:"payment_amount"`          // 결제금액
	Pmtdt      time.Time `json:"pmtdate"`                 // 결제일
	PmtStCd    string    `json:"payment_state_code"`      // 결제상태코드
	PmtStCdNm  string    `json:"payment_state_code_name"` // 결제상태코드명
}

// PintPmtDtlsPtclInqReq 포인트결제상세내역조회 요청
type PintPmtDtlsPtclInqReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        // 회원번호
	ChagPmtNo string `json:"charg_payment_number" binding:"required"` // 충전결제번호
}

// PintPmtDtlsPtclInqReply 포인트결제상세내역조회 응답
type PintPmtDtlsPtclInqReply struct {
	PintNm       string    `json:"point_name"`                      // 포인트명
	ChagPint     string    `json:"charg_point"`                     // 충전포인트
	PmtAmt       string    `json:"payment_amount"`                  // 결제금액
	PmtMetdNm    string    `json:"payment_mthd_name"`               // 결제수단명
	PmtMetdRegNo string    `json:"payment_mthd_reg_number"`         // 결제수단등록번호
	PmtStCd      string    `json:"payment_state_code"`              // 결제상태코드
	PmtStCdNm    string    `json:"payment_state_code_name"`         // 결제상태코드명
	LegtPmtApvNo string    `json:"leglter_payment_approval_number"` // 법정화폐결제승인번호
	ItlmMmsCnt   string    `json:"installment_months_count" `       // 할부개월수
	Pmtdt        time.Time `json:"pmtdate"`                         // 결제일
	PmtCancldt   time.Time `json:"payment_canceldate"`              // 결제취소일
}

// PintChagInfoListInqReq 포인트충전정보목록조회 요청
type PintChagInfoListInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

// PintChagInfoListInqReply 포인트충전정보목록조회 응답
type PintChagInfoListInqReply struct {
	PintChagInfoList []PintChagInfo `json:"point_charg_info_list"` // 포인트충전정보목록
}

type PintChagInfo struct {
	PintChagNo string `json:"point_charg_number"`       // 포인트충전번호
	ChagPint   string `json:"charg_point"`              // 충전포인트
	ChagPmtAmt string `json:"charg_payment_amount"`     // 충전결제금액
	IapPriceId string `json:"inapp_price_id,omitempty"` // 인앱가격ID
}

// PintLegtPchReq 포인트법정화폐구매 요청
type PintLegtPchReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        // 회원번호
	PintChagNo string `json:"point_charg_number" binding:"required"`   // 포인트충전번호
	Pin_No     string `json:"pinnumber" binding:"required"`            // 핀번호
	PmtMetdNo  string `json:"payment_mthd_number" binding:"required"`  // 결제수단번호
	ChagPint   int64  `json:"charg_point" binding:"required"`          // 충전포인트
	ChagPmtAmt int64  `json:"charg_payment_amount" binding:"required"` // 충전결제금액
}

// PintLegtPchReply 포인트법정화폐구매 응답
type PintLegtPchReply struct {
	ChagPint   string `json:"charg_point"`          // 충전포인트
	ChagPmtAmt string `json:"charg_payment_amount"` // 충전결제금액
}

// CrdtcrdPmtCanReq : 신용카드 결제 취소 요청(개발용)
type CrdtcrdPmtCanReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        // 회원번호
	ChagPmtNo string `json:"charg_payment_number" binding:"required"` // 충전결제번호
}

// PintIosIapPchStrReq 포인트IOS인앱구매시작 요청
type PintIosIapPchStrReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        // 회원번호
	PintChagNo string `json:"point_charg_number" binding:"required"`   // 포인트충전번호
	ChagPint   int64  `json:"charg_point" binding:"required"`          // 충전포인트
	ChagPmtAmt int64  `json:"charg_payment_amount" binding:"required"` // 충전결제금액
}

// PintIosIapPchStrReply 포인트IOS인앱구매시작 응답
type PintIosIapPchStrReply struct {
	IapPriceId string `json:"inapp_price_id"`                          // 인앱가격ID
	ChagPmtAmt string `json:"charg_payment_amount" binding:"required"` // 충전결제금액
}

// PintIosIapPchVrfcReq 포인트IOS인앱구매검증 요청
type PintIosIapPchVrfcReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        // 회원번호
	PintChagNo string `json:"point_charg_number" binding:"required"`   // 포인트충전번호
	PchId      string `json:"purchase_id" binding:"required"`          // 구매ID
	ChagPint   int64  `json:"charg_point" binding:"required"`          // 충전포인트
	ChagPmtAmt int64  `json:"charg_payment_amount" binding:"required"` // 충전결제금액
}

// PintIosIapPchVrfcReply 포인트IOS인앱구매검증 응답
type PintIosIapPchVrfcReply struct {
	ChagPmtNo string `json:"charg_payment_number"` // 충전결제번호
}

// PintIosIapPchVrfcReqV110 포인트IOS인앱구매검증V110 요청
type PintIosIapPchVrfcReqV110 struct {
	MmbNo      string `json:"member_number" binding:"required"`        // 회원번호
	PintChagNo string `json:"point_charg_number" binding:"required"`   // 포인트충전번호
	PchTkn     string `json:"purchase_token" binding:"required"`       // 구매토큰
	ChagPint   int64  `json:"charg_point" binding:"required"`          // 충전포인트
	ChagPmtAmt int64  `json:"charg_payment_amount" binding:"required"` // 충전결제금액
}

// PintIosIapPchVrfcReqV110 포인트IOS인앱구매검증V110 응답
type PintIosIapPchVrfcReplyV110 struct {
	ChagPmtNo string `json:"charg_payment_number"` // 충전결제번호
}

// PintIosIapPchCpltReq 포인트IOS인앱구매완료 요청
type PintIosIapPchCpltReq struct {
	MmbNo      string `json:"member_number" binding:"required"`        // 회원번호
	PintChagNo string `json:"point_charg_number" binding:"required"`   // 포인트충전번호
	ChagPmtNo  string `json:"charg_payment_number" binding:"required"` // 충전결제번호
}

// PintIosIapPchCpltReply 포인트IOS인앱구매완료 응답
type PintIosIapPchCpltReply struct {
	ChagPint   string `json:"charg_point"`                             // 충전포인트
	ChagPmtAmt string `json:"charg_payment_amount" binding:"required"` // 충전결제금액
}

type InAppPurchaseKeyInfo struct {
	IapPrivateKey string `json:"iap_private_key"`
	KeyId         string `json:"key_id"`
	BundleId      string `json:"bundle_id"`
	Issuer        string `json:"issuer"`
}

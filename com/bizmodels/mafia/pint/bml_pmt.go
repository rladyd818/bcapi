package pint

// MmbHoldPintInqReq 회원보유포인트조회 요청
type MmbHoldPintInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

// MmbHoldPintInqReply 회원보유포인트조회 응답
type MmbHoldPintInqReply struct {
	PintNo   string `json:"point_number"`  // 포인트번호
	PintNm   string `json:"point_name"`    // 포인트명
	HoldPint string `json:"holding_point"` // 보유포인트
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
	PintNo string `json:"point_number" binding:"required"`  // 포인트번호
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
	PmtTypCd      string `json:"payment_type_code"`                 // 결제유형코드
	PmtTypCdNm    string `json:"payment_type_code_name"`            // 결제유형코드명
	PintAcmlDestn string `json:"point_accumulate_desctn,omitempty"` // 포인트적립설명
	AcmlPint      int64  `json:"accumulate_point"`                  // 적립포인트
	PintAcmldt    string `json:"point_accumulatedate"`              // 포인트적립일
}

type PintUsePtcl struct {
	PintUseNo    string `json:"point_use_number"`           // 포인트사용번호
	PintUseCd    string `json:"point_use_code"`             // 포인트사용코드
	PintUseCdNm  string `json:"point_use_code_name"`        // 포인트사용코드명
	PintUseDestn string `json:"point_use_desctn,omitempty"` // 포인트사용설명
	UsePint      int64  `json:"use_point"`                  // 사용포인트
	PintUsedy    string `json:"point_useday"`               // 포인트사용일
}

// PintPmtPtclListInqReq 포인트결제내역목록조회 요청
type PintPmtPtclListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	PintNo string `json:"point_number" binding:"required"`  // 포인트번호
	SrchYr string `json:"search_year" binding:"omitempty"`  // 검색연도
}

// PintPmtPtclListInqReply 포인트결제내역목록조회 응답
type PintPmtPtclListInqReply struct {
	PintPmtPtclList []PintPmtPtcl `json:"point_payment_particulars_list"` // 포인트결제내역목록
}

type PintPmtPtcl struct {
	ChagPmtNo  string `json:"charg_payment_number"`    // 충전결제번호
	PmtTypCd   string `json:"payment_type_code"`       // 결제유형코드
	PmtTypCdNm string `json:"payment_type_code_name"`  // 결제유형코드명
	PmtAmt     string `json:"payment_amount"`          // 결제금액
	Pmtdt      string `json:"pmtdate"`                 // 결제일
	PmtStCd    string `json:"payment_state_code"`      // 결제상태코드
	PmtStCdNm  string `json:"payment_state_code_name"` // 결제상태코드명
}

// PintPmtDtlsPtclInqReq 포인트결제상세내역조회 요청
type PintPmtDtlsPtclInqReq struct {
	MmbNo     string `json:"member_number" binding:"required"`        // 회원번호
	PintNo    string `json:"point_number" binding:"required"`         // 포인트번호
	ChagPmtNo string `json:"charg_payment_number" binding:"required"` // 충전결제번호
	PmtTypCd  string `json:"payment_type_code" binding:"required"`    // 결제유형코드
}

// PintPmtDtlsPtclInqReply 포인트결제상세내역조회 응답
type PintPmtDtlsPtclInqReply struct {
	PintNm       string `json:"point_name"`                      // 포인트명
	ChagPint     string `json:"charg_point"`                     // 충전포인트
	PmtMetdNm    string `json:"payment_mthd_name"`               // 결제수단명
	PmtMetdRegNo string `json:"payment_mthd_reg_number"`         // 결제수단등록번호
	PmtStCd      string `json:"payment_state_code"`              // 결제상태코드
	PmtStCdNm    string `json:"payment_state_code_name"`         // 결제상태코드명
	LegtPmtApvNo string `json:"leglter_payment_approval_number"` // 법정화폐결제승인번호
	ItlmMmsCnt   string `json:"installment_months_count" `       // 할부개월수
	Pmtdt        string `json:"pmtdate"`                         // 결제일
	PmtCancldt   string `json:"payment_canceldate,omitempty"`    // 결제취소일
}

// PintChagInfoListInqReq 포인트충전정보목록조회 요청
type PintChagInfoListInqReq struct {
	MmbNo    string `json:"member_number" binding:"required"`      // 회원번호
	MbleOsCd string `json:"mobile_opsys_code" binding:"omitempty"` // 모바일OS코드
	PmtTypCd string `json:"payment_type_code" binding:"required"`  // 결제유형코드
}

// PintChagInfoListInqReply 포인트충전정보목록조회 응답
type PintChagInfoListInqReply struct {
	PintNo           string         `json:"point_number" binding:"required"` // 포인트번호
	PintChagInfoList []PintChagInfo `json:"point_charg_info_list"`           // 포인트충전정보목록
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
	PintNo     string `json:"point_number" binding:"required"`         // 포인트번호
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
	PmtMetdNo string `json:"payment_mthd_number"`                     // 결제수단번호
	ChagPmtNo string `json:"charg_payment_number" binding:"required"` // 충전결제번호
}

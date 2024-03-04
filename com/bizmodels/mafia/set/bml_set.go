package set

// 구독정산내역목록조회 요청
type SscrpSttlPtclListInq struct {
	MmbNo      string `json:"member_number" binding:"required"`       // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`        // 카르텔번호
	RcvApcYear string `json:"receive_applct_year" binding:"required"` // 입금신청년
	RcvStCd    string `json:"receive_state_code" binding:"omitempty"` // 입금상태코드
}

type SscrpSttlPtc struct {
	SttlRcvApcNo string `json:"settle_receive_applct_number"` // 정산입금신청번호
	RcvScheAmt   int64  `json:"receive_schedule_amount"`      // 입금예정금액
	RcvApcdt     string `json:"receive_applctdate"`           // 입금신청일
	RcvCpldt     string `json:"receive_compdt"`               // 입금완료일
	FincoCd      string `json:"finaccom_code"`                // 금융사코드
	FincoNm      string `json:"finaccom_name"`                // 금융사명
	FinInfo      string `json:"finac_info"`                   // 금융정보
	FinOwnrNm    string `json:"finac_owner_name"`             // 금융소유자명
	RcvStCd      string `json:"receive_state_code"`           // 입금상태코드
	RcvStNm      string `json:"receive_state_name"`           // 입금상태명
}

// 구독정산내역목록조회 회신
type SscrpSttlPtclListInqReply struct {
	CartNo            string         `json:"cartl_number"`                    // 카르텔번호
	SscrpSttlPtclList []SscrpSttlPtc `json:"subscrp_settle_particulars_list"` // 구독정산내역목록
}

// 구독정산상세정보조회 요청
type SscrpSttlDtlsInfoInq struct {
	MmbNo        string `json:"member_number" binding:"required"`                // 회원번호
	SttlRcvApcNo string `json:"settle_receive_applct_number" binding:"required"` // 정산입금신청번호
}

// 구독정산상세정보조회 회신
type SscrpSttlDtlsInfoInqReply struct {
	CartNm          string `json:"cartl_name"`               // 카르텔명
	RcvApcdt        string `json:"receive_applctdate"`       // 입금신청일
	RcvCpldt        string `json:"receive_compdt"`           // 입금완료일
	FincoCd         string `json:"finaccom_code"`            // 금융사코드
	FincoNm         string `json:"finaccom_name"`            // 금융사명
	FinInfo         string `json:"finac_info"`               // 금융정보
	FinOwnrNm       string `json:"finac_owner_name"`         // 금융소유자명
	RcvStCd         string `json:"receive_state_code"`       // 입금상태코드
	RcvStNm         string `json:"receive_state_name"`       // 입금상태명
	SttlApcAmt      int64  `json:"settle_applct_amount"`     // 정산신청금액
	SscrpPlanCommRt string `json:"subscrp_plan_commis_rate"` // 구독플랜수수료율
	SscrpPlanComm   int64  `json:"subscrp_plan_commis"`      // 구독플랜수수료
	AdtxRt          string `json:"additional_tax_rate"`      // 부가세율
	Adtx            int64  `json:"additional_tax"`           // 부가세
	WdrwComm        int64  `json:"withdrawal_commis"`        // 출금수수료
	RcvScheAmt      int64  `json:"receive_schedule_amount"`  // 입금예정금액
}

// 구독정산신청 요청
type SscrpSttlApc struct {
	MmbNo         string `json:"member_number" binding:"required"`           // 회원번호
	CartNo        string `json:"cartl_number" binding:"required"`            // 카르텔번호
	SttlApcAmt    int64  `json:"settle_applct_amount" binding:"required"`    // 정산신청금액
	SscrpPlanComm int64  `json:"subscrp_plan_commis" binding:"required"`     // 구독플랜수수료
	Vat           int64  `json:"vat" binding:"required"`                     // 부가가치세
	WdrwComm      int64  `json:"withdrawal_commis" binding:"required"`       // 출금수수료
	RcvScheAmt    int64  `json:"receive_schedule_amount" binding:"required"` // 입금예정금액
	FincoCd       string `json:"finaccom_code" binding:"required"`           // 금융사코드
	FinInfo       string `json:"finac_info" binding:"required"`              // 금융정보
	FinOwnrNm     string `json:"finac_owner_name" binding:"required"`        // 금융소유자명
	Pin_No        string `json:"pinnumber" binding:"required"`               // 핀번호
}

// 구독정산신청 회신
type SscrpSttlApcReply struct {
	CartNm        string `json:"cartl_name"`              // 카르텔명
	SttlApcAmt    int64  `json:"settle_applct_amount"`    // 정산신청금액
	SscrpPlanComm int64  `json:"subscrp_plan_commis"`     // 구독플랜수수료
	Vat           int64  `json:"vat"`                     // 부가가치세
	WdrwComm      int64  `json:"withdrawal_commis"`       // 출금수수료
	RcvScheAmt    int64  `json:"receive_schedule_amount"` // 입금예정금액
}

// 구독정산신청취소 요청
type SscrpSttlApcCan struct {
	MmbNo        string `json:"member_number" binding:"required"`                // 회원번호
	CartNo       string `json:"cartl_number" binding:"required"`                 // 카르텔번호
	SttlRcvApcNo string `json:"settle_receive_applct_number" binding:"required"` // 정산입금신청번호
}

// 정산금융정보조회 요청
type SttlFinInfoInq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

// 정산금융정보조회 회신
type SttlFinInfoInqReply struct {
	FincoCd   string `json:"finaccom_code"`    // 금융사코드
	FincoNm   string `json:"finaccom_name"`    // 금융사명
	FinInfo   string `json:"finac_info"`       // 금융정보
	FinOwnrNm string `json:"finac_owner_name"` // 금융소유자명
}

// 정산금융사목록조회 요청
type SttlFincoListInq struct {
	MmbNo string `json:"member_number" binding:"required"` // 회원번호
}

type Finco struct {
	FincoCd string `json:"finaccom_code"` // 금융사코드
	FincoNm string `json:"finaccom_name"` // 금융사명
}

// 정산금융사목록조회 회신
type SttlFincoListInqReply struct {
	FincoList []Finco `json:"finaccom_list"` // 금융사목록
}

// 정산금융정보등록 요청
type SttlFinInfoReg struct {
	MmbNo     string `json:"member_number" binding:"required"`    // 회원번호
	FincoCd   string `json:"finaccom_code" binding:"required"`    // 금융사코드
	FinInfo   string `json:"finac_info" binding:"required"`       // 금융정보
	FinOwnrNm string `json:"finac_owner_name" binding:"required"` // 금융소유자명
}

// 정산금융정보수정 요청
type SttlFinInfoChg struct {
	MmbNo     string `json:"member_number" binding:"required"`    // 회원번호
	FincoCd   string `json:"finaccom_code" binding:"required"`    // 금융사코드
	FinInfo   string `json:"finac_info" binding:"required"`       // 금융정보
	FinOwnrNm string `json:"finac_owner_name" binding:"required"` // 금융소유자명
}

// 정산예상수익정보조회 요청
type SttlEpctRvnInfoInq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}

// 정산예상수익정보조회 회신
type SttlEpctRvnInfoInqReply struct {
	TotEpctRvn   string `json:"tot_expectation_revenues"`     // 총예상수익
	SscrpEpctRvn string `json:"subscrp_expectation_revenues"` // 구독예상수익
	SposEpctRvn  string `json:"spnsh_expectation_revenues"`   // 후원예상수익
	CalcDtm      string `json:"calculation_daytime"`          // 계산일시
}

// 정산수수료기준정보조회 요청
type SttlCommBascInfoInq struct {
	MmbNo  string `json:"member_number" binding:"required"` // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`  // 카르텔번호
}

// 정산수수료기준정보조회 회신
type SttlCommBascInfoInqReply struct {
	SscrpPlanCommRt string `json:"subscrp_plan_commis_rate"`     // 구독플랜수수료율
	PintWdrwCommRt  string `json:"point_withdrawal_commis_rate"` // 포인트출금수수료율
	VatRt           string `json:"vat_rate"`                     // 부가가치세율
	WdrwComm        int64  `json:"withdrawal_commis"`            // 출금수수료
	PintCvsAmt      string `json:"point_conversion_amount"`      // 포인트환산금액
}

// SttlTgtCartListReq : 정산대상카르텔목록요청
type SttlTgtCartListReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 정산대상카르텔목록회신 : 정산대상카르텔목록
type SttlTgtCartList struct {
	CartNo string `json:"cartl_number"` //카르텔번호
	CartNm string `json:"cartl_name"`   //카르텔명
}

// SttlTgtCartListReply : 정산대상카르텔목록회신
type SttlTgtCartListReply struct {
	SttlTgtCartList []SttlTgtCartList `json:"settle_target_cartl_list"` //정산대상카르텔목록
}

// SposSttlPtclListInqReq SET-03-001 후원 정산 내역 목록 조회 요청
type SposSttlPtclListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"`       // 회원번호
	CartNo     string `json:"cartl_number" binding:"required"`        // 카르텔번호
	RcvApcYear string `json:"receive_applct_year" binding:"required"` // 입금신청년
	RcvStCd    string `json:"receive_state_code" binding:"omitempty"` // 입금상태코드
}

// SposSttlPtclListInqReply SET-03-001 후원 정산 내역 목록 조회 회신
type SposSttlPtclListInqReply struct {
	SposSttlPtclList []SposSttlPtcl `json:"spnsh_settle_particulars_list"` // 후원정산내역목록
}

type SposSttlPtcl struct {
	PintRcvApcNo string `json:"point_receive_applct_number"` // 포인트입금신청번호
	RcvScheAmt   int64  `json:"receive_schedule_amount"`     // 입금예정금액
	RcvApcPint   int64  `json:"receive_applct_point"`        // 입금신청포인트
	RcvApcdt     string `json:"receive_applctdate"`          // 입금신청일
	RcvCpldt     string `json:"receive_compdt"`              // 입금완료일
	FincoCd      string `json:"finaccom_code"`               // 금융사코드
	FincoNm      string `json:"finaccom_name"`               // 금융사명
	FinInfo      string `json:"finac_info"`                  // 금융정보
	FinOwnrNm    string `json:"finac_owner_name"`            // 금융소유자명
	RcvStCd      string `json:"receive_state_code"`          // 입금상태코드
	RcvStNm      string `json:"receive_state_name"`          // 입금상태명
}

// SposSttlDtlsInfoInqReq SET-03-002 후원 정산 상세 정보 조회 요청
type SposSttlDtlsInfoInqReq struct {
	MmbNo        string `json:"member_number" binding:"required"`               // 회원번호
	CartNo       string `json:"cartl_number" binding:"required"`                // 카르텔번호
	PintRcvApcNo string `json:"point_receive_applct_number" binding:"required"` // 포인트입금신청번호
}

// SposSttlDtlsInfoInqReply SET-03-002 후원 정산 상세 정보 조회 회신
type SposSttlDtlsInfoInqReply struct {
	CartNm     string `json:"cartl_name"`              // 카르텔명
	RcvApcdt   string `json:"receive_applctdate"`      // 입금신청일
	RcvCpldt   string `json:"receive_compdt"`          // 입금완료일
	FincoCd    string `json:"finaccom_code"`           // 금융사코드
	FincoNm    string `json:"finaccom_name"`           // 금융사명
	FinInfo    string `json:"finac_info"`              // 금융정보
	FinOwnrNm  string `json:"finac_owner_name"`        // 금융소유자명
	RcvStCd    string `json:"receive_state_code"`      // 입금상태코드
	RcvStNm    string `json:"receive_state_name"`      // 입금상태명
	RcvApcPint int64  `json:"receive_applct_point"`    // 입금신청포인트
	PintCvsAmt int64  `json:"point_conversion_amount"` // 포인트환산금액
	SposCommRt string `json:"spnsh_commis_rate"`       // 후원수수료율
	SposComm   int64  `json:"spnsh_commis"`            // 후원수수료
	AdtxRt     string `json:"additional_tax_rate"`     // 부가세율
	Adtx       int64  `json:"additional_tax"`          // 부가세
	WdrwComm   int64  `json:"withdrawal_commis"`       // 출금수수료
	RcvScheAmt int64  `json:"receive_schedule_amount"` // 입금예정금액
}

// SposSttlApcReq SET-02-003 후원 정산 신청 요청
type SposSttlApcReq struct {
	MmbNo         string `json:"member_number" binding:"required"`                   // 회원번호
	CartNo        string `json:"cartl_number" binding:"required"`                    // 카르텔번호
	SttlApcQnt    int64  `json:"settle_applct_quantity" binding:"required"`          // 정산신청수량
	SttlApcCvsAmt int64  `json:"settle_applct_conversion_amount" binding:"required"` // 정산신청환산금액
	SposComm      int64  `json:"spnsh_commis" binding:"required"`                    // 후원수수료
	Vat           int64  `json:"vat" binding:"required"`                             // 부가가치세
	WdrwComm      int64  `json:"withdrawal_commis" binding:"required"`               // 출금수수료
	LstSttlAmt    int64  `json:"last_settle_amount" binding:"required"`              // 최종정산금액
	FincoCd       string `json:"finaccom_code" binding:"required"`                   // 금융사코드
	FinInfo       string `json:"finac_info" binding:"required"`                      // 금융정보
	FinOwnrNm     string `json:"finac_owner_name" binding:"required"`                // 금융소유자명
	Pin_No        string `json:"pinnumber" binding:"required"`                       // 핀번호
}

// SposSttlApcReply SET-02-003 후원 정산 신청 회신
type SposSttlApcReply struct {
	CartNm        string `json:"cartl_name"`                      // 카르텔명
	SttlApcQnt    int64  `json:"settle_applct_quantity"`          // 정산신청수량
	SttlApcCvsAmt int64  `json:"settle_applct_conversion_amount"` // 정산신청환산금액
	SposComm      int64  `json:"spnsh_commis" binding:"required"` // 후원수수료
	Vat           int64  `json:"vat"`                             // 부가가치세
	WdrwComm      int64  `json:"withdrawal_commis"`               // 출금수수료
	LstSttlAmt    int64  `json:"last_settle_amount"`              // 최종정산금액
}

// SposSttlApcCanReq SET-02-004 후원 정산 신청 취소 요청
type SposSttlApcCanReq struct {
	MmbNo        string `json:"member_number" binding:"required"`               // 회원번호
	CartNo       string `json:"cartl_number" binding:"required"`                // 카르텔번호
	PintRcvApcNo string `json:"point_receive_applct_number" binding:"required"` // 포인트입금신청번호
}

type SposSttlAmtVrfcInfo struct {
	SttlApcQnt    int64 `json:"settle_applct_quantity"`          // 정산신청수량
	SttlApcCvsAmt int64 `json:"settle_applct_conversion_amount"` // 정산신청환산금액
	SposComm      int64 `json:"spnsh_commis"`                    // 후원수수료
	Vat           int64 `json:"vat"`                             // 부가가치세
	WdrwComm      int64 `json:"withdrawal_commis"`               // 출금수수료
	LstSttlAmt    int64 `json:"last_settle_amount"`              // 최종정산금액
}

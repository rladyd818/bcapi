package set

const (
	VatRt    = 3.3  // 부가가치세율
	WdrwComm = 1000 // 출금수수료

	// 입금상태코드
	RcvStCdDepositRequesting = "SE00600001" // 입금 신청 중
	RcvStCdDepositProcessing = "SE00600002" // 입금 처리 중
	RcvStCdDeposited         = "SE00600003" // 입금 완료
	RcvStCdDepositRejected   = "SE00600004" // 입금 거부
	RcvStCdDepositCanceled   = "SE00600005" // 신청 취소

	// 금융구분코드
	FinDvCdBank       = "FI00200001" // 은행
	FinDvCdCreditCard = "FI00200002" // 신용카드
)

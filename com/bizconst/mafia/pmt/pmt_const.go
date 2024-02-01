package pmt

const (
	// 결제수단상태코드
	PmtMetdStCdRegistered = "PM00200001" // 등록
	PmtMetdStCdUse        = "PM00200002" // 사용
	PmtMetdStCdStopped    = "PM00200003" // 중지
	PmtMetdStCdDeleted    = "PM00200004" // 삭제

	// 결제화폐코드
	PmtMnyCdReap     = "PM01100001" // Reap
	PmtMnyCdEth      = "PM01100002" // ETH
	PmtMnyCdKlay     = "PM01100003" // Klay
	PmtMnyCdMaf      = "PM01100004" // MAF
	PmtMnyCdMatic    = "PM01100005" // MATIC
	PmtMnyCdBullet   = "PM01100100" // Bullet
	PmtMnyCdKrw      = "PM01100200" // 원화
	PmtMnyCdInAppKrw = "PM01100300" // 인앱 원화
)

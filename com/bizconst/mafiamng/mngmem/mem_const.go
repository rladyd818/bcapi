package mngmem

const (
	// YN flag
	FlagY = "Y"
	FlagN = "N"

	// date format
	DateFormatForView   = "2006-01-02 15:04:05"
	DateSpecifiersForDb = "%Y-%m-%d %h:%i:%s"

	// blockchain domain names
	KltnMainNetDomain = "https://scope.klaytn.com/"
	KltnTestNetDomain = "https://baobab.scope.klaytn.com/"

	// prefix transaction id
	TrnsIdPrefix = "0x"

	// blockchain explorer path
	BlkchnExplrKltnTnPathPrefix = "tx/"
	BlkchnExplrKltnMnPathSuffix = ""

	// 블록체인 구분 코드
	BlkchnKlaytn   = "BC00100001"
	BlkchnEthereum = "BC00100002"
)

var (
	// blockchain division code to name
	BlkchnCdToNm = map[string]string{
		"BC00100001": "Klaytn",
		"BC00100002": "Ethereum",
	}
)

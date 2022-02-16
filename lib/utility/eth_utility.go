package utility

import (
	"math"
	"math/big"
	"strings"
	//"github.com/ethereum/go-ethereum/common"
	//"github.com/ethereum/go-ethereum/ethclient"
	//"github.com/ethereum/go-ethereum/core/types"
	//"github.com/ethereum/go-ethereum/crypto"
)

// ChgEthValue : wei(10^18)->eth
func ChgEthValue(pBalance big.Int) big.Float {
	fbalance := new(big.Float)
	fbalance.SetString(pBalance.String())
	ethValue := new(big.Float).Quo(fbalance, big.NewFloat(math.Pow10(18)))
	return *ethValue
}

// ReSetAddress :
func ReSetAddress(pAddress string) string {
	return strings.ToLower(pAddress)
}

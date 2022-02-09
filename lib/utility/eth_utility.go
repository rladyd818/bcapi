package utility

import (
	"math"
	"math/big"
	//"github.com/ethereum/go-ethereum/common"
	//"github.com/ethereum/go-ethereum/ethclient"
	//"github.com/ethereum/go-ethereum/core/types"
	//"github.com/ethereum/go-ethereum/crypto"
)

// GetBalance : ruturn big.Float
func GetBalance(pBalance string) big.Float {
	var balance big.Float
	balance.SetString(pBalance)
	ethValue := new(big.Float).Quo(&balance, big.NewFloat(math.Pow10(18)))
	return *ethValue
}

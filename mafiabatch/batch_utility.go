package mafiabatch

import (
	"bcapi/lib/batch"
	klaytnmodel "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"context"
	"encoding/hex"
	"errors"
	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/sha3"
	"math/big"
	"time"
)

const blkchnAddrLen = 20

type blkchnAddr [blkchnAddrLen]byte
type smctrtInfo struct {
	smctrtRegId string
	smctrtCd    string
}

type trsnInfo struct {
	blkchnDvCd string
	method     uint32
	from       *blkchnAddr
	to         *blkchnAddr
	smctrt     *blkchnAddr
	amount     *big.Int
	fee        *big.Int
	nftTknId   *big.Int
	timestamp  time.Time
	trsnKindCd string
	trmsStCd   string
}

// String function returns an EIP55-compliant hex string representation of the address without '0x'.
func (a blkchnAddr) String() string {
	unchecked := hex.EncodeToString(a[:])
	sha := sha3.NewLegacyKeccak256()
	sha.Write([]byte(unchecked))
	hash := sha.Sum(nil)

	result := []byte(unchecked)
	for i := 0; i < len(result); i++ {
		hashByte := hash[i/2]
		if i%2 == 0 {
			hashByte = hashByte >> 4
		} else {
			hashByte &= 0xf
		}
		if result[i] > '9' && hashByte > 7 {
			result[i] -= 32
		}
	}

	return string(result)
}

func (a blkchnAddr) String0x() string {
	return "0x" + a.String()
}

func bachCoinBalance(w *batch.Work, ctx context.Context, blkchnDvCd, account string, blockNumber *big.Int) (*big.Int, error) {
	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		client := w.MustGet("klaytn").(web3.Client)
		return client.GetBalance(ctx, "0x"+account, blockNumber)

	case blkchnDvCdEth:
		client := w.MustGet("eth").(*ethclient.Client)
		address := ethcommon.HexToAddress(account)
		return client.BalanceAt(ctx, address, blockNumber)

	default:
		return nil, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachTokenBalance(w *batch.Work, ctx context.Context, blkchnDvCd, account, smctrt string, decimals int32) (big.Int, decimal.Decimal, string) {
	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		client := w.MustGet("klaytn").(web3.Client)

		balanceOfForm := klaytnmodel.BalanceOfForm{
			Account: account,
			To:      smctrt,
		}

		return klaytnsdkservice.BalanceOf(balanceOfForm, smctrtCdERC20, decimals, client)

	//case blkchnDvCdEth:
	//	client := w.MustGet("eth").(*ethclient.Client)

	default:
		return big.Int{}, decimal.Zero, "unsupported blkchnDvCd:" + blkchnDvCd
	}
}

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
	"strings"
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

// String0x function returns an EIP55-compliant hex string representation of the address with '0x'.
func (a blkchnAddr) String0x() string {
	return "0x" + a.String()
}

// SetBytes sets the address to the value of b.
// If b is larger than len(a) it will panic.
func (a blkchnAddr) SetBytes(b []byte) {
	if len(b) > len(a) {
		b = b[len(b)-blkchnAddrLen:]
	}

	copy(a[blkchnAddrLen-len(b):], b)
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

func parseSmctrtInput(smctrtCd string, input []byte, from *blkchnAddr) (parsed int, method uint32, parsedFrom *blkchnAddr, parsedTo *blkchnAddr, parsedId *big.Int, parsedAmount *big.Int, trsnKindCd string, err error) {
	if len(input) < 4 {
		return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data")
	}

	method = uint32(input[0])<<24 | uint32(input[1])<<16 | uint32(input[2])<<8 | uint32(input[3])

	switch method {
	case 0xa9059cbb: // function: transfer(0xa9059cbb) - 4bytes [0:4]
		// arg1: to address - 32bytes [4:36]
		// arg2: amount - 32bytes [36:68]
		// erc20 only

		if len(input) != 68 { // 4 + 32 + 32
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (eth) 'erc20:transfer' function")
		}

		var to blkchnAddr
		parsedTo = &to

		parsedFrom = from
		parsedTo.SetBytes(input[4:36])
		parsedAmount = new(big.Int).SetBytes(input[36:68])
		trsnKindCd = trsnKindCdERC20
		parsed = parsingSuc

	case 0x23b872dd: // function: transferFrom(0x23b872dd) - 4bytes [0:4]
		// arg1: from address - 32bytes [4:36]
		// arg2: to address - 32bytes [36:68]
		// arg3: amount(when erc20)/id(when erc721) - 32bytes [68:100]
		// erc20, erc721

		if len(input) < 100 { // 4 + 32 + 32 + 32
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (eth) 'erc20/721:transferFrom' function")
		}

		var newFrom, to blkchnAddr
		parsedFrom = &newFrom
		parsedTo = &to

		parsedFrom.SetBytes(input[4:36])
		parsedTo.SetBytes(input[36:68])
		if strings.Compare(smctrtCd, smctrtCdERC20) == 0 {
			parsedAmount = new(big.Int).SetBytes(input[68:100])
			trsnKindCd = trsnKindCdERC20
		} else { // smctrtCdERC721
			parsedId = new(big.Int).SetBytes(input[68:100])
			parsedAmount = big.NewInt(1)
			trsnKindCd = trsnKindCdNft
		}
		parsed = parsingSuc

	case 0xf242432a: // function: safeTransferFrom(0xf242432a) - 4bytes [0:4]
		// arg1: from address - 32bytes [4:36]
		// arg2: to address - 32bytes [36:68]
		// arg3: id - 32bytes [68:100]
		// arg4: amount - 32bytes [100:132] - erc1155 only
		// arg5: data - # bytes [132:] - optional
		// erc721(no amount arg), erc1155

		if strings.Compare(smctrtCd, smctrtCdERC721) == 0 && len(input) < 100 { // 4 + 32 + 32 + 32 + #
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (eth) 'erc721:safeTransferFrom' function")
		} else if len(input) < 132 { // 4 + 32 + 32 + 32 + 32 + #
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (eth) 'erc1155:safeTransferFrom' function")
		}

		var newFrom, to blkchnAddr
		parsedFrom = &newFrom
		parsedTo = &to

		parsedFrom.SetBytes(input[4:36])
		parsedTo.SetBytes(input[36:68])
		parsedId = new(big.Int).SetBytes(input[68:100])
		if strings.Compare(smctrtCd, smctrtCdERC721) == 0 {
			parsedAmount = big.NewInt(1)
		} else {
			parsedAmount = new(big.Int).SetBytes(input[100:132])
		}
		trsnKindCd = trsnKindCdNft
		parsed = parsingSuc

	case 0x6112e8ac: // function: mint(0x6112e8ac) - 4bytes [0:4]
		// since input data don't have token ID, needs to parse event logs from receipt
		parsed = parsingReceipt
		trsnKindCd = trsnKindCdNft

	case 0xf5298aca: // function: burn(0xf5298aca) - 4bytes [0:4]
		// arg1: from address - 32bytes [4:36]
		// arg2: id - 32bytes [36:68]
		// arg3: amount - 32bytes [68:100]
		// erc1155

		var newFrom blkchnAddr
		parsedFrom = &newFrom
		parsedFrom.SetBytes(input[4:36])

		parsedId = new(big.Int).SetBytes(input[36:68])
		parsedAmount = new(big.Int).SetBytes(input[68:100])

		trsnKindCd = trsnKindCdNft
		parsed = parsingSuc

	default:
		// unknown (or not need to parse) functions
		// do nothing, so it returns all default values including nil for error
		parsed = parsingFail
	}

	return
}

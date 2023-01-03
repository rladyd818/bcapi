package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	"bcapi/lib/batch"
	ethsdkbmlcommon "bcapi/lib/ethereumsdk/bizmodels/common"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"context"
	"encoding/hex"
	"errors"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/sha3"
	"gorm.io/gorm"
	"math/big"
	"path/filepath"
	"strings"
	"time"

	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"

	klaytncommon "github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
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

var blkchnCoinCd = map[string]string{
	blkchnDvCdKlaytn: coinTknCdKlaytn,
	blkchnDvCdEth:    coinTknCdEth,
}

var blkchnTknCd = map[string]string{
	blkchnDvCdKlaytn: coinTknCdMafiKlaytn,
	blkchnDvCdEth:    coinTknCdMafiEth,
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
func (a *blkchnAddr) SetBytes(b []byte) {
	if len(b) > len(a) {
		b = b[len(b)-blkchnAddrLen:]
	}

	copy(a[blkchnAddrLen-len(b):], b)
}

//func getCoinTknCd(blkchnDvCd string, bCoin bool, smctrt string) (coinTknCd string) {
//	_ = smctrt // for future use... currently, we have mafi token only
//
//	switch blkchnDvCd {
//	case blkchnDvCdKlaytn:
//		if bCoin {
//			return coinTknCdKlaytn
//		}
//
//		return coinTknCdMafiKlaytn
//
//	case blkchnDvCdEth:
//		if bCoin {
//			return coinTknCdEth
//		}
//
//		return coinTknCdMafiEth
//
//	default:
//		return ""
//	}
//}

func getBachRedisKeyPrefix(blkchnDvCd string) string {
	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		return klaytnBachRedisKeyPrefix

	case blkchnDvCdEth:
		return ethBachRedisKeyPrefix

	default:
		return ""
	}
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
	_ = ctx

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		client := w.MustGet("klaytn").(web3.Client)

		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: account,
			To:      smctrt,
		}

		return klaytnsdkservice.BalanceOf(balanceOfForm, smctrtCdKIP7, decimals, client)

	//case blkchnDvCdEth:
	//	client := w.MustGet("eth").(*ethclient.Client)

	default:
		return big.Int{}, decimal.Zero, "unsupported blkchnDvCd:" + blkchnDvCd
	}
}

func bachCalcTrsnFee2SendCoin(w *batch.Work, ctx context.Context, blkchnDvCd, fromAddr, toAddr string, value *big.Int) (decimal.Decimal, *big.Int, int64, int64, error) {
	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		msg := map[string]interface{}{
			"From":  klaytncommon.HexToAddress(toAddr),   // switching 'from' and 'to' address to avoid insufficient balance
			"To":    klaytncommon.HexToAddress(fromAddr), // switching 'from' and 'to' address to avoid insufficient balance
			"Value": hexutil.EncodeBig(value),
			"Data":  "",
		}

		feeString, gasPrice, gasUsed, err := klaytnsdkservice.GetEstimateGas(msg, w.MustGet("klaytn").(web3.Client))
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "bachCalcTrsnFee2SendCoin->GetEstimateGas", err)
			return decimal.Zero, nil, 0, 0, err
		}

		var feeDec decimal.Decimal
		feeDec, err = decimal.NewFromString(feeString)
		if err != nil {
			return decimal.Zero, nil, 0, 0, err
		}

		feeBig := feeDec.Mul(decimal.New(1, 18)).BigInt()
		return feeDec, feeBig, gasPrice, gasUsed, nil

	case blkchnDvCdEth:
		// switching 'from' and 'to' address to avoid insufficient balance
		return ethEstimateGas(w, ctx, toAddr, fromAddr, value)

	default:
		return decimal.Zero, nil, 0, 0, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachCalcTrsnFee2Approve(w *batch.Work, ctx context.Context, blkchnDvCd, bizWltAddr, mmbWltAddr, smctrtAddr string, trsnKindCd string) (decimal.Decimal, *big.Int, int64, int64, error) {
	_ = ctx

	input := make([]byte, 68, 68)

	if strings.Compare(trsnKindCd, trsnKindCdERC20) == 0 {
		// set approve function signature
		input[0] = 0x09
		input[1] = 0x5e
		input[2] = 0xa7
		input[3] = 0xb3

		// set amount - 32bytes-0xFF (max uint256)
		for idx := 36; idx < 68; idx++ {
			input[idx] = 0xFF
		}
	} else { // trsnKindCdNft
		// set setApprovalForAll function signature
		input[0] = 0xa2
		input[1] = 0x2c
		input[2] = 0xb4
		input[3] = 0x65

		// set approved - true (bool)
		input[67] = 0x01
	}

	var feeString string
	var gasPrice, gasUsed int64
	var err error

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		// set address - 12bytes 0x00 + 20bytes address
		operatorWlt := klaytncommon.HexToAddress("0x" + mmbWltAddr) // switching 'biz' and 'mmb' address to avoid insufficient balance
		for i := 0; i < 20; i++ {
			input[16+i] = operatorWlt[i]
		}

		msg := map[string]interface{}{
			"From":  klaytncommon.HexToAddress(bizWltAddr), // switching 'biz' and 'mmb' address to avoid insufficient balance
			"To":    klaytncommon.HexToAddress(smctrtAddr),
			"Value": hexutil.EncodeUint64(0),
			"Data":  hexutil.Encode(input),
		}

		feeString, gasPrice, gasUsed, err = klaytnsdkservice.GetEstimateGas(msg, w.MustGet("klaytn").(web3.Client))

	//case blkchnDvCdEth:
	//	// set address - 12bytes 0x00 + 20bytes address
	//	operatorWlt := ethcommon.HexToAddress("0x" + mmbWltAddr) // switching 'biz' and 'mmb' address to avoid insufficient balance
	//	for i := 0; i < 20; i++ {
	//		input[16+i] = operatorWlt[i]
	//	}
	//
	//	msg := map[string]interface{}{
	//		"From":  ethcommon.HexToAddress(bizWltAddr), // switching 'biz' and 'mmb' address to avoid insufficient balance
	//		"To":    ethcommon.HexToAddress(smctrtAddr),
	//		"Value": ethhexutil.EncodeUint64(0),
	//		"Data":  ethhexutil.Encode(input),
	//	}
	//
	//	feeString, gasPrice, gasUsed, err = ethsdkservice.GetEstimateGas(msg, w.MustGet("eth").(*ethclient.Client))

	default:
		return decimal.Zero, nil, 0, 0, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}

	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "bachCalcTrsnFee2Approve-->GetEstimateGas", err)
		return decimal.Zero, nil, 0, 0, err
	}

	feeDec, err := decimal.NewFromString(feeString)
	if err != nil {
		return decimal.Zero, nil, 0, 0, err
	}

	feeBig := feeDec.Mul(decimal.New(1, 18)).BigInt()
	return feeDec, feeBig, gasPrice, gasUsed, nil
}

func bachSendCoin(w *batch.Work, blkchnDvCd, fromAddr, toAddr string, value *big.Int, passwd, key, path string, bucket int, gasPrice, gasLimit int64) (trsnId string, err error) {
	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		password, errMsg := klaytnsdkutility.GetPassword(passwd, key)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "bachSendCoin->klaytn.GetPassword", errMsg)
			return "", errors.New(errMsg)
		}

		sendCoinInfo := klaytnsdkbmlcommon.SendCoinInfo{
			Account:  fromAddr,
			To:       toAddr,
			Path:     path,
			Bucket:   bucket,
			Password: password,
		}

		return klaytnBachSendCoin(w, &sendCoinInfo, value, gasPrice, gasLimit)

	case blkchnDvCdEth:
		password, errMsg := klaytnsdkutility.GetPassword(passwd, key)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "bachSendCoin->eth.GetPassword", errMsg)
			return "", errors.New(errMsg)
		}

		sendCoinInfo := ethsdkbmlcommon.SendCoinInfo{
			Account:  fromAddr,
			To:       toAddr,
			Path:     path,
			Bucket:   bucket,
			Password: password,
		}

		return ethBachSendCoin(w, &sendCoinInfo, value, gasPrice, gasLimit)

	default:
		return "", errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachSendApproveReq(w *batch.Work, blkchnDvCd, mmbWltAddr, bizWltAddr, smctrtAddr string, gasPrice, gasLimit int64) (trsnId string, strdt time.Time, err error) {
	db := w.MustGet("db").(*gorm.DB)

	var wltInfo struct {
		MmbRegId string
		WltPsw   string
		SmctrtCd string
		SrvrTime time.Time
	}

	dbMmbWlt := db.Table("mmb_wlt wlt").Select("mmb_reg_id, wlt_psw, smctrt_cd, now() AS srvr_time")
	dbMmbWlt = dbMmbWlt.Joins("LEFT OUTER JOIN smctrt_info smctrt ON smctrt_addr = ? AND smctrt.blkchn_dv_cd = ? AND smctrt_st_cd = 'BC00400001'", "0x"+smctrtAddr, blkchnDvCd)
	dbMmbWlt = dbMmbWlt.Where("wlt_addr = ? AND coin_tkn_cd = ? AND wlt_st_cd = 'WL00100001'", mmbWltAddr, blkchnTknCd[blkchnDvCd])
	dbMmbWlt = dbMmbWlt.Limit(1).Find(&wltInfo)
	if dbMmbWlt.Error != nil {
		return "", strdt, dbMmbWlt.Error
	} else if strings.Compare(wltInfo.WltPsw, "") == 0 {
		return "", strdt, errors.New("failed to find member wallet passwd")
	} else if strings.Compare(wltInfo.SmctrtCd, "") == 0 {
		return "", strdt, errors.New("failed to find smart contract info")
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		password, errMsg := klaytnsdkutility.GetPassword(wltInfo.WltPsw, bcnmafiacommon.MWk)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "bachSendApproveReq->GetPassword", errMsg)
			return "", strdt, errors.New(errMsg)
		}

		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      mmbWltAddr,
			To:           smctrtAddr,
			Path:         filepath.Join(blkchnDvCd, wltInfo.MmbRegId, "0x"+mmbWltAddr+".json"),
			ContractType: wltInfo.SmctrtCd,
			Bucket:       bcnmafiacommon.MafiaBucketMmKeyFile,
			Password:     password,
			//RegID:,
		}

		trsnId, err = klaytnSendApproveReq(w, &execTxInfo, bizWltAddr, wltInfo.SmctrtCd, gasPrice, gasLimit)
		if err == nil {
			return trsnId, wltInfo.SrvrTime, err
		} else {
			return "", strdt, err
		}

	//case blkchnDvCdEth:
	//	return

	default:
		return "", strdt, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachTransferFrom(w *batch.Work, blkchnDvCd, mmbWltAddr, bizWltAddr, smctrtAddr string, coinTknQnt *big.Int, nftTknId int64) (trsnId string, strdt time.Time, err error) {
	db := w.MustGet("db").(*gorm.DB)

	var bizWlt struct {
		WltPsw   string
		SmctrtCd string
		SrvrTime time.Time
	}

	dbBizWlt := db.Table("biz_wlt biz").Select("wlt_psw, smctrt_cd, now() AS srvr_time")
	dbBizWlt = dbBizWlt.Joins("LEFT OUTER JOIN smctrt_info smctrt ON smctrt_addr = ? AND smctrt.blkchn_dv_cd = ? AND smctrt_st_cd = 'BC00400001'", "0x"+smctrtAddr, blkchnDvCd)
	dbBizWlt = dbBizWlt.Where("wlt_addr = ? AND biz.blkchn_dv_cd = ? AND wlt_st_cd = 'WL00100001'", bizWltAddr, blkchnDvCd)
	dbBizWlt = dbBizWlt.Limit(1).Find(&bizWlt)
	if dbBizWlt.Error != nil {
		return "", strdt, dbBizWlt.Error
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.Wk)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(bcncommon.SystemLogError, "bachTransferFrom->GetPassword", errMsg)
			return "", strdt, errors.New(errMsg)
		}

		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      bizWltAddr,
			To:           smctrtAddr,
			Path:         filepath.Join(blkchnDvCd, "0x"+bizWltAddr, "0x"+bizWltAddr+".json"),
			ContractType: bizWlt.SmctrtCd,
			Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
			Password:     password,
		}

		trsnId, err = klaytnBachTransferFrom(w, &execTxInfo, mmbWltAddr, bizWltAddr, bizWlt.SmctrtCd, coinTknQnt, nftTknId)
		if err == nil {
			return trsnId, bizWlt.SrvrTime, err
		} else {
			return "", strdt, err
		}

	//case blkchnDvCdEth:
	//	return

	default:
		return "", strdt, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachTrackTrsnStatus(w *batch.Work, ctx context.Context, blkchnDvCd, trsnId string, need2Parse bool) (int, *trsnInfo, error) {
	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		return klaytnTrackTrsnStatus(ctx, w.MustGet("klaytn").(web3.Client), trsnId, need2Parse)

	case blkchnDvCdEth:
		return ethTrackTrsnStatus(ctx, w.MustGet("eth").(*ethclient.Client), w.MustGet("eth_signer").(types.Signer), trsnId, need2Parse)

	default:
		return statusError, nil, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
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
		if strings.Compare(smctrtCd, smctrtCdERC20) == 0 || strings.Compare(smctrtCd, smctrtCdKIP7) == 0 {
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

func renameRedisKey(key, newKey string) error {
	rClient := utility.RedisInit()
	if rClient == nil {
		return errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	return rClient.Rename(key, newKey)
}

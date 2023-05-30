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

	"github.com/ethereum/go-ethereum"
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
	smctrtNo    string
	smctrtCd    string
	coinTknCd   string
	cartRegId   string
	bCartSmctrt bool
}

type trsnInfo struct {
	blkchnDvCd string
	method     uint32
	from       *blkchnAddr
	to         *blkchnAddr
	smctrt     *blkchnAddr
	smctrtCd   string
	amount     *big.Int
	fee        *big.Int
	nftTknId   *big.Int
	timestamp  time.Time
	coinTknCd  string
	trsnKindCd string
	trmsStCd   string
}

var blkchnCoinCd = map[string]string{
	blkchnDvCdKlaytn:  coinTknCdKlaytn,
	blkchnDvCdEth:     coinTknCdEth,
	blkchnDvCdPolygon: coinTknCdPolygon,
}

var tknBlkchnDvCd = map[string]string{
	coinTknCdEth:     blkchnDvCdEth,
	coinTknCdKlaytn:  blkchnDvCdKlaytn,
	coinTknCdMafi:    blkchnDvCdKlaytn,
	coinTknCdReap:    blkchnDvCdEth,
	coinTknCdPolygon: blkchnDvCdPolygon,
}

var coinTknDecimals = map[string]int32{
	coinTknCdEth:     18,
	coinTknCdKlaytn:  18,
	coinTknCdMafi:    8,
	coinTknCdReap:    18,
	coinTknCdPolygon: 18,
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

func getSmctrtCoinTknCd(smctrtCd string) (coinTknCd string) {
	switch smctrtCd {
	case smctrtCdMafiKIP7:
		return coinTknCdMafi

	case smctrtCdReapERC20:
		return coinTknCdReap

	default:
		return ""
	}
}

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

func bachTokenBalance(w *batch.Work, ctx context.Context, blkchnDvCd, account, smctrt string, decimals int32) (*big.Int, decimal.Decimal, error) {
	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		client := w.MustGet("klaytn").(web3.Client)

		balanceOfForm := klaytnsdkbmlcommon.BalanceOfForm{
			Account: account,
			To:      smctrt,
		}

		balanceBig, balanceDec, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, smctrtCdMafiKIP7, decimals, client)
		if strings.Compare(errMsg, "") != 0 {
			return nil, decimal.Zero, errors.New(errMsg)
		}

		return &balanceBig, balanceDec, nil

	case blkchnDvCdEth:
		abiMap := klaytnsdkservice.GetAbiMap()
		// temp: need to replace "smctrtCdMafiKIP7" with "smctrtCdReapERC20" when reap smctrt abi is uploaded
		input, errMsg := klaytnsdkutility.GetInputData(abiMap[smctrtCdMafiKIP7], "balanceOf", klaytncommon.HexToAddress(account))
		if strings.Compare(errMsg, "") != 0 {
			return nil, decimal.Zero, errors.New(errMsg)
		}

		ret, err := ethSendCallMsg(w.MustGet("eth").(*ethclient.Client), ctx, smctrt, input)
		if err != nil {
			return nil, decimal.Zero, err
		}

		balanceBig := new(big.Int).SetBytes(ret)
		balanceDec := decimal.NewFromBigInt(balanceBig, -decimals)

		return balanceBig, balanceDec, nil

	default:
		return nil, decimal.Zero, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachIsApproved(w *batch.Work, ctx context.Context, blkchnDvCd, ownerAddr, operatorAddr, smctrtAddr, smctrtNo, smctrtCd string) (bool, error) {
	var smctrtTp string
	if strings.Compare(smctrtNo, "") == 0 {
		smctrtTp = smctrtCd
	} else {
		smctrtTp = smctrtNo
	}

	owner := klaytncommon.HexToAddress(ownerAddr)
	operator := klaytncommon.HexToAddress(operatorAddr)
	smctrt := klaytncommon.HexToAddress(smctrtAddr)

	abiMap := klaytnsdkservice.GetAbiMap()
	input, errMsg := klaytnsdkutility.GetInputData(abiMap[smctrtTp], "isApprovedForAll", owner, operator)
	if strings.Compare(errMsg, "") != 0 {
		return false, errors.New(errMsg)
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		msg := web3.CallMsg{
			From:  &owner,
			To:    &smctrt,
			Value: big.NewInt(0),
			Data:  input,
		}

		client := w.MustGet("klaytn").(web3.Client)
		ret, err := client.Call(ctx, msg)
		if err != nil {
			return false, err
		}

		if ret[32-1] > 0 {
			return true, nil
		} else {
			return false, nil
		}

	case blkchnDvCdEth:
		msg := ethereum.CallMsg{
			From:  ethcommon.Address(owner),
			To:    (*ethcommon.Address)(&smctrt),
			Value: big.NewInt(0),
			Data:  input,
		}

		client := w.MustGet("eth").(*ethclient.Client)
		ret, err := client.CallContract(ctx, msg, nil)
		if err != nil {
			return false, err
		}

		if ret[32-1] > 0 {
			return true, nil
		} else {
			return false, nil
		}

	default:
		return false, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachCalcTrsnFee2SendCoin(w *batch.Work, ctx context.Context, blkchnDvCd, fromAddr, toAddr string, value *big.Int) (*big.Int, decimal.Decimal, int64, int64, error) {
	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		coinDecimals := coinTknDecimals[blkchnCoinCd[blkchnDvCd]]

		msg := map[string]interface{}{
			"From":  klaytncommon.HexToAddress(fromAddr),
			"To":    klaytncommon.HexToAddress(toAddr),
			"Value": hexutil.EncodeBig(value),
			"Data":  "",
		}

		feeString, gasPrice, gasUsed, err := klaytnsdkservice.GetEstimateGas(msg, w.MustGet("klaytn").(web3.Client))
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "bachCalcTrsnFee2SendCoin->GetEstimateGas", err)
			return nil, decimal.Zero, 0, 0, err
		}

		var feeDec decimal.Decimal
		feeDec, err = decimal.NewFromString(feeString)
		if err != nil {
			return nil, decimal.Zero, 0, 0, err
		}

		feeBig := feeDec.Shift(coinDecimals).BigInt()
		return feeBig, feeDec, gasPrice, gasUsed, nil

	case blkchnDvCdEth:
		coinDecimals := coinTknDecimals[blkchnCoinCd[blkchnDvCd]]

		gasPriceBig, gasUsedTemp, err := ethEstimateGas(w, ctx, fromAddr, toAddr, value, nil)
		if err != nil {
			return nil, decimal.Zero, 0, 0, err
		}

		gasPrice := gasPriceBig.Int64()
		gasUsed := int64(gasUsedTemp)

		feeBig := new(big.Int).Mul(gasPriceBig, big.NewInt(gasUsed))
		feeDec := decimal.NewFromBigInt(feeBig, -coinDecimals)

		return feeBig, feeDec, gasPrice, gasUsed, nil

	default:
		return nil, decimal.Zero, 0, 0, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachSendCoin(w *batch.Work, blkchnDvCd, fromAddr, toAddr string, value *big.Int, passwd, key, path string, bucket int, gasPrice, gasLimit int64) (trsnId string, err error) {
	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		password, errMsg := klaytnsdkutility.GetPassword(passwd, key)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "bachSendCoin->klaytn.GetPassword", errMsg)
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
			utility.PrintLog(nil, bcncommon.SystemLogError, "bachSendCoin->eth.GetPassword", errMsg)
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

func bachCalcTrsnFee2Approve(w *batch.Work, ctx context.Context, blkchnDvCd, mmbWltAddr, bizWltAddr, smctrtAddr string, trsnKindCd string) (*big.Int, decimal.Decimal, int64, int64, error) {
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

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		var feeString string
		var gasPrice, gasUsed int64
		var feeDec decimal.Decimal
		var err error
		coinDecimals := coinTknDecimals[blkchnCoinCd[blkchnDvCd]]

		// set address - 12bytes 0x00 + 20bytes address
		spenderWlt := klaytncommon.HexToAddress("0x" + mmbWltAddr) // switching 'mmb' and 'spender' addresses to avoid insufficient balance
		for i := 0; i < 20; i++ {
			input[16+i] = spenderWlt[i]
		}

		msg := map[string]interface{}{
			"From":  klaytncommon.HexToAddress(bizWltAddr), // switching 'from' and 'spender' addresses to avoid insufficient balance
			"To":    klaytncommon.HexToAddress(smctrtAddr),
			"Value": hexutil.EncodeUint64(0),
			"Data":  hexutil.Encode(input),
		}

		feeString, gasPrice, gasUsed, err = klaytnsdkservice.GetEstimateGas(msg, w.MustGet("klaytn").(web3.Client))
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "bachCalcTrsnFee2Approve-->GetEstimateGas", err)
			return nil, decimal.Zero, 0, 0, err
		}

		feeDec, err = decimal.NewFromString(feeString)
		if err != nil {
			return nil, decimal.Zero, 0, 0, err
		}

		feeBig := feeDec.Shift(coinDecimals).BigInt()
		return feeBig, feeDec, gasPrice, gasUsed, nil

	case blkchnDvCdEth:
		coinDecimals := coinTknDecimals[blkchnCoinCd[blkchnDvCd]]

		// set address - 12bytes 0x00 + 20bytes address
		operatorWlt := ethcommon.HexToAddress("0x" + bizWltAddr)
		for i := 0; i < 20; i++ {
			input[16+i] = operatorWlt[i]
		}

		gasPriceBig, gasUsedTemp, err := ethEstimateGas(w, ctx, mmbWltAddr, smctrtAddr, big.NewInt(0), input)
		if err != nil {
			return nil, decimal.Zero, 0, 0, err
		}

		gasPrice := gasPriceBig.Int64()
		gasUsed := int64(gasUsedTemp)

		feeBig := new(big.Int).Mul(gasPriceBig, big.NewInt(gasUsed))
		feeDec := decimal.NewFromBigInt(feeBig, -coinDecimals)

		return feeBig, feeDec, gasPrice, gasUsed, nil

	default:
		return nil, decimal.Zero, 0, 0, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachSendApproveReq(w *batch.Work, blkchnDvCd, mmbWltAddr, bizWltAddr, smctrtAddr, smctrtNo, smctrtCd, coinTknCd string, gasPrice, gasLimit int64) (trsnId string, strdt time.Time, err error) {
	var smctrtTp string
	if strings.Compare(smctrtNo, "") == 0 {
		smctrtTp = smctrtCd
	} else {
		smctrtTp = smctrtNo
	}

	db := w.MustGet("db").(*gorm.DB)

	var wltInfo struct {
		MmbRegId string
		WltPsw   string
		SrvrTime time.Time
	}

	dbMmbWlt := db.Table("mmb_wlt wlt").Select("mmb_reg_id, wlt_psw, now() AS srvr_time")
	dbMmbWlt = dbMmbWlt.Where("wlt_addr = ? AND coin_tkn_cd = ? AND wlt_st_cd = 'WL00100001'", mmbWltAddr, coinTknCd)
	dbMmbWlt = dbMmbWlt.Limit(1).Find(&wltInfo)
	if dbMmbWlt.Error != nil {
		return "", strdt, dbMmbWlt.Error
	} else if strings.Compare(wltInfo.WltPsw, "") == 0 {
		return "", strdt, errors.New("failed to find member wallet passwd")
	}

	password, errMsg := klaytnsdkutility.GetPassword(wltInfo.WltPsw, bcnmafiacommon.MWk)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "bachSendApproveReq->GetPassword", errMsg)
		return "", strdt, errors.New(errMsg)
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      mmbWltAddr,
			To:           smctrtAddr,
			Path:         filepath.Join(blkchnDvCd, wltInfo.MmbRegId, "0x"+mmbWltAddr+".json"),
			ContractType: smctrtTp,
			Bucket:       bcnmafiacommon.MafiaBucketMmKeyFile,
			Password:     password,
			//RegID:,
		}

		trsnId, err = klaytnSendApproveReq(w, &execTxInfo, bizWltAddr, smctrtCd, gasPrice, gasLimit)
		if err == nil {
			return trsnId, wltInfo.SrvrTime, err
		} else {
			return "", strdt, err
		}

	case blkchnDvCdEth:
		path := filepath.Join(blkchnDvCd, wltInfo.MmbRegId, "0x"+mmbWltAddr+".json")
		bucket := bcnmafiacommon.MafiaBucketMmKeyFile

		var input []byte
		abiMap := klaytnsdkservice.GetAbiMap()
		if strings.Compare(smctrtTp, smctrtCdReapERC20) == 0 {
			// temp: need to replace "smctrtCdMafiKIP7" with "wltInfo.SmctrtCd" when reap smctrt abi is uploaded
			input, errMsg = klaytnsdkutility.GetInputData(abiMap[smctrtCdMafiKIP7], "approve", klaytncommon.HexToAddress(bizWltAddr), new(big.Int).SetBytes(maxUint256Buf))
		} else { // erc721, erc1155(nft, staking, union, ...)
			input, errMsg = klaytnsdkutility.GetInputData(abiMap[smctrtTp], "setApprovalForAll", klaytncommon.HexToAddress(bizWltAddr), true)
		}
		if strings.Compare(errMsg, "") != 0 {
			return "", strdt, errors.New(errMsg)
		}

		trsnId, err = ethSendTxReq(w, mmbWltAddr, smctrtAddr, input, path, bucket, password, gasPrice, gasLimit)
		if err != nil {
			return "", strdt, err
		}

		return trsnId, wltInfo.SrvrTime, nil

	default:
		return "", strdt, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachTransferFrom(w *batch.Work, blkchnDvCd, mmbWltAddr, bizWltAddr, smctrtAddr, smctrtNo, smctrtCd string, coinTknQnt *big.Int, nftTknId int64) (trsnId string, strdt time.Time, err error) {
	var smctrtTp string
	if strings.Compare(smctrtNo, "") == 0 {
		smctrtTp = smctrtCd
	} else {
		smctrtTp = smctrtNo
	}

	db := w.MustGet("db").(*gorm.DB)

	var bizWlt struct {
		WltPsw   string
		SrvrTime time.Time
	}

	dbBizWlt := db.Table("biz_wlt biz").Select("wlt_psw, now() AS srvr_time")
	dbBizWlt = dbBizWlt.Where("wlt_addr = ? AND biz.blkchn_dv_cd = ? AND wlt_st_cd = 'WL00100001'", bizWltAddr, blkchnDvCd)
	dbBizWlt = dbBizWlt.Limit(1).Find(&bizWlt)
	if dbBizWlt.Error != nil {
		return "", strdt, dbBizWlt.Error
	}

	password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.Wk)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "bachTransferFrom->GetPassword", errMsg)
		return "", strdt, errors.New(errMsg)
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      bizWltAddr,
			To:           smctrtAddr,
			Path:         filepath.Join(blkchnDvCd, "0x"+bizWltAddr, "0x"+bizWltAddr+".json"),
			ContractType: smctrtTp,
			Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
			Password:     password,
		}

		trsnId, err = klaytnBachTransferFrom(w, &execTxInfo, mmbWltAddr, bizWltAddr, smctrtCd, coinTknQnt, nftTknId)
		if err != nil {
			return "", strdt, err
		}

		return trsnId, bizWlt.SrvrTime, err

	case blkchnDvCdEth:
		path := filepath.Join(blkchnDvCd, "0x"+bizWltAddr, "0x"+bizWltAddr+".json")
		bucket := bcnmafiacommon.MafiaBucketBwKeyFile

		var input []byte
		abiMap := klaytnsdkservice.GetAbiMap()
		if strings.Compare(smctrtTp, smctrtCdReapERC20) == 0 {
			// temp: need to replace "smctrtCdMafiKIP7" with "bizWlt.SmctrtCd" when reap smctrt abi is uploaded
			input, errMsg = klaytnsdkutility.GetInputData(abiMap[smctrtCdMafiKIP7], "transferFrom", klaytncommon.HexToAddress(mmbWltAddr), klaytncommon.HexToAddress(bizWltAddr), coinTknQnt)
		} else { // erc721, erc1155(nft, staking, union, ...)
			input, errMsg = klaytnsdkutility.GetInputData(abiMap[smctrtTp], "safeTransferFrom", klaytncommon.HexToAddress(mmbWltAddr), klaytncommon.HexToAddress(bizWltAddr), big.NewInt(nftTknId), big.NewInt(1), []byte{})
		}
		if strings.Compare(errMsg, "") != 0 {
			return "", strdt, errors.New(errMsg)
		}

		trsnId, err = ethSendTxReq(w, bizWltAddr, smctrtAddr, input, path, bucket, password, 0, 0)
		if err != nil {
			return "", strdt, err
		}

		return trsnId, bizWlt.SrvrTime, nil

	default:
		return "", strdt, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

func bachTrackTrsnStatus(w *batch.Work, ctx context.Context, blkchnDvCd, trsnId string, need2Parse bool, account *blkchnAccountInfo) (int, *trsnInfo, error) {
	if need2Parse && account == nil {
		return statusError, nil, errors.New("'account' should not be nil when 'need2Parse' is true")
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		return klaytnTrackTrsnStatus(ctx, w.MustGet("klaytn").(web3.Client), trsnId, need2Parse, account)

	case blkchnDvCdEth:
		return ethTrackTrsnStatus(ctx, w.MustGet("eth").(*ethclient.Client), w.MustGet("eth_signer").(types.Signer), trsnId, need2Parse, account)

	default:
		return statusError, nil, errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}
}

// this function should be used with known(meaning "mafia system's") smart contract only
func parseSmctrtInput(smctrtCd string, input []byte, from *blkchnAddr) (parsed int, method uint32, parsedFrom *blkchnAddr, parsedTo *blkchnAddr, parsedId *big.Int, parsedAmount *big.Int, trsnKindCd string, err error) {
	if len(input) < 4 {
		return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data")
	}

	method = uint32(input[0])<<24 | uint32(input[1])<<16 | uint32(input[2])<<8 | uint32(input[3])

	switch method {
	case 0xa9059cbb:
		// function: transfer(address,uint256) - 0xa9059cbb - 4bytes [0:4]
		// arg1: to address - 32bytes [4:36]
		// arg2: amount - 32bytes [36:68]
		// erc20, kip7

		if len(input) != 68 { // 4 + 32 + 32
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse 'erc20/kip7:transfer' function")
		}

		var to blkchnAddr
		parsedTo = &to

		parsedFrom = from
		parsedTo.SetBytes(input[4:36])
		parsedAmount = new(big.Int).SetBytes(input[36:68])
		trsnKindCd = trsnKindCdERC20
		parsed = parsingSuc

	case 0x23b872dd:
		// function: transferFrom(address,address,uint256) - 0x23b872dd - 4bytes [0:4]
		// arg1: from address - 32bytes [4:36]
		// arg2: to address - 32bytes [36:68]
		// arg3: amount(when erc20/kip7)/id(when erc721) - 32bytes [68:100]
		// erc20, kip7
		// erc721

		if len(input) != 100 { // 4 + 32 + 32 + 32
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse 'erc20/erc721/kip7:transferFrom' function")
		}

		var newFrom, to blkchnAddr
		parsedFrom = &newFrom
		parsedTo = &to

		parsedFrom.SetBytes(input[4:36])
		parsedTo.SetBytes(input[36:68])
		switch smctrtCd {
		case smctrtCdReapERC20, smctrtCdMafiKIP7, cartSmctrtCdERC20, cartSmctrtCdKIP7:
			parsedAmount = new(big.Int).SetBytes(input[68:100])
			trsnKindCd = trsnKindCdERC20
		default: // erc721
			parsedId = new(big.Int).SetBytes(input[68:100])
			parsedAmount = big.NewInt(1)
			trsnKindCd = trsnKindCdNft
		}
		parsed = parsingSuc

	case 0x423f6cef, 0xeb795549:
		// function: safeTransfer(address,uint256) - 0x423f6cef - 4bytes [0:4]
		// function: safeTransfer(address,uint256,bytes) - 0xeb795549 - 4bytes [0:4]
		// arg1: to address - 32bytes [4:36]
		// arg2: amount - 32bytes [36:68]
		// arg3: data - # bytes [68:100] - optional
		// kip7 only

		if len(input) < 68 { // 4 + 32 + 32 + #
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse 'kip7:safeTransfer' function")
		}

		var to blkchnAddr
		parsedTo = &to

		parsedFrom = from
		parsedTo.SetBytes(input[4:36])
		parsedAmount = new(big.Int).SetBytes(input[36:68])
		trsnKindCd = trsnKindCdERC20 // kip7
		parsed = parsingSuc

	case 0x42842e0e, 0xb88d4fde:
		// function: safeTransferFrom(address,address,uint256) - 0x42842e0e - 4bytes [0:4]
		// function: safeTransferFrom(address,address,uint256,bytes) - 0xb88d4fde - 4bytes [0:4]
		// arg1: from address - 32bytes [4:36]
		// arg2: to address - 32bytes [36:68]
		// arg3: amount(when kip7)/id(when erc721) - 32bytes [68:100]
		// arg4: data - # bytes [100:] - optional
		// kip7
		// erc721

		if len(input) < 100 { // 4 + 32 + 32 + 32 + #
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse 'erc721/kip7:safeTransferFrom' function")
		}

		var newFrom, to blkchnAddr
		parsedFrom = &newFrom
		parsedTo = &to

		parsedFrom.SetBytes(input[4:36])
		parsedTo.SetBytes(input[36:68])
		switch smctrtCd {
		case smctrtCdMafiKIP7, cartSmctrtCdKIP7:
			parsedAmount = new(big.Int).SetBytes(input[68:100])
			trsnKindCd = trsnKindCdERC20 // kip7
		default: // erc721
			parsedId = new(big.Int).SetBytes(input[68:100])
			parsedAmount = big.NewInt(1)
			trsnKindCd = trsnKindCdNft
		}
		parsed = parsingSuc

	case 0xf242432a:
		// function: safeTransferFrom(address,address,uint256,uint256,bytes) - 0xf242432a - 4bytes [0:4]
		// arg1: from address - 32bytes [4:36]
		// arg2: to address - 32bytes [36:68]
		// arg3: id - 32bytes [68:100]
		// arg4: amount - 32bytes [100:132]
		// arg5: data - # bytes [132:] - optional
		// erc1155 only

		if len(input) < 132 { // erc1155: 4 + 32 + 32 + 32 + 32 + #
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse 'erc1155:safeTransferFrom' function")
		}

		var newFrom, to blkchnAddr
		parsedFrom = &newFrom
		parsedTo = &to

		parsedFrom.SetBytes(input[4:36])
		parsedTo.SetBytes(input[36:68])
		parsedId = new(big.Int).SetBytes(input[68:100])
		parsedAmount = new(big.Int).SetBytes(input[100:132])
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

package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlmafiablk "bcapi/database/dbmodels/mafia/blk"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/batch"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/utility"
	"context"
	"encoding/hex"
	"errors"
	"github.com/go-redis/redis"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"math/big"
	"strings"
	"time"
)

const klaytnSyncPeriod = 5 * time.Second
const klaytnSyncPeriodFast = 20 * time.Millisecond
const klaytnSyncPeriodError = 3 * time.Second

const klaytnMaxBlockNum2Process = 100
const klaytnBufferBlockNum = 10
const klaytnMaxNodeQueryNum = 8
const klaytnMaxRetryNum = uint8(3)

const klaytnRedisKey string = "BAT_KlaytnNodeSyncInfo"

type klaytnNodeSyncCtx struct {
	blockNum        uint64
	bcNodeCumErrNum uint8
	redisErrFlag    bool
}

type klaytnBlockInfo struct {
	BlockNum  uint64    `json:"block_num"`
	Time      time.Time `json:"time"`
	CumErrNum uint8     `json:"cum_err_num"`
}

type klaytnQueryResult struct {
	tx  *web3.Transaction
	err error
}

func setWork4KlaytnNodeSync(b *batch.Batch, tag string, bachExecCd string) (*batch.Work, error) {
	rClient := utility.RedisInit()
	if rClient == nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnNodeSync->RedisInit", "failed to initialize REDIS")
		return nil, errors.New("failed to initialize REDIS")
	}
	defer rClient.Close()

	var block klaytnBlockInfo
	err := rClient.GetKey(klaytnRedisKey, &block)
	if err == redis.Nil {
		client := b.MustGet("klaytn").(web3.Client)

		block.BlockNum, err = klaytnsdkservice.GetLatestBlockNumber(client, nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnNodeSync->GetLatestBlockNumber", err)
			return nil, err
		}

		// make some buffer to prevent a timing issue between batch server and api server (which runs smart contract)
		block.BlockNum -= klaytnBufferBlockNum

		block.Time = time.Now()
		block.CumErrNum = 0

		err = rClient.SetKey(klaytnRedisKey, &block, 0)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnNodeSync->SetKey", err)
			return nil, err
		}
	} else if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnNodeSync->GetKey", err)
		return nil, err
	}

	arg := klaytnNodeSyncCtx{block.BlockNum, 0, false}

	w, err := b.NewTimerWork(klaytnSyncPeriodFast, klaytnTimerFunc, tag) // use short period at the beginning
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SetWork4KlaytnNodeSync->NewTimerWork", err)
		return nil, err
	}
	w.SetArg(&arg)

	return w, nil
}

func klaytnTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	workCtx := w.GetArg().(*klaytnNodeSyncCtx)

	if workCtx.redisErrFlag {
		block := klaytnBlockInfo{workCtx.blockNum, time.Now(), workCtx.bcNodeCumErrNum}
		redisErr := updateRedis(klaytnRedisKey, &block)
		if redisErr == nil {
			workCtx.redisErrFlag = false
		} else {
			return klaytnSyncPeriodError, redisErr
		}
	}

	if workCtx.bcNodeCumErrNum > klaytnMaxRetryNum {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc", "Recovering...")

		url := w.MustGet("klaytn_url").(string)
		newClient, err := web3.Dial(url)
		if err == nil {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc", "Connection RECOVERED!")

			workCtx.bcNodeCumErrNum = 0
			w.Use("klaytn", newClient)
		} else {
			utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc->Dial", err)
			return 5 * klaytnSyncPeriodError, err
		}
	}

	client := w.MustGet("klaytn").(web3.Client)

	latestBlockNum, err := klaytnsdkservice.GetLatestBlockNumber(client, ctx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc->GetLatestBlockNumber", err)
		workCtx.bcNodeCumErrNum++
		return klaytnSyncPeriodError, err
	}

	// make some buffer to prevent a timing issue between batch server and api server (which runs smart contract)
	latestBlockNum -= klaytnBufferBlockNum

	if latestBlockNum < workCtx.blockNum {
		utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< lastBlockNum:", workCtx.blockNum)
		return klaytnSyncPeriodError, errors.New("[FATAL] latest block number is smaller than last block number")
	} else if latestBlockNum == workCtx.blockNum {
		utility.PrintLog(bcncommon.SystemLogTrace, "klaytnTimerFunc", "No new block to process")
		return klaytnSyncPeriod, nil
	}

	var delay = klaytnSyncPeriod
	if latestBlockNum > (workCtx.blockNum + klaytnMaxBlockNum2Process) {
		if latestBlockNum > (workCtx.blockNum + (10 * klaytnMaxBlockNum2Process)) {
			utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-workCtx.blockNum)
		}
		latestBlockNum = workCtx.blockNum + klaytnMaxBlockNum2Process
		delay = klaytnSyncPeriodFast
	}

	for workCtx.blockNum < latestBlockNum {
		pBlock, err := klaytnsdkservice.GetBlockByNumber(client, workCtx.blockNum+1, true, ctx)
		if err == nil {
			utility.PrintLog(bcncommon.SystemLogTrace, "klaytnTimerFunc", "BlockNum:", workCtx.blockNum+1, "TxNum:", pBlock.TxCount())

			err = klaytnProcessTransactions(w, ctx, client, pBlock.TxDetails, pBlock.Timestamp)
			if err == nil {
				workCtx.blockNum++
				workCtx.bcNodeCumErrNum = 0
			} else {
				utility.PrintLog(bcncommon.SystemLogError, "klaytnTimerFunc->klaytnProcessTransactions", "Failed on BlockNum:", workCtx.blockNum+1, "ERR:", err)

				workCtx.bcNodeCumErrNum++
				delay = klaytnSyncPeriodError
				break
			}
		} else {
			utility.PrintLog(bcncommon.SystemLogWarn, "klaytnTimerFunc->GetBlockByNumber", err)
			workCtx.bcNodeCumErrNum++
			delay = klaytnSyncPeriodError
			break
		}
	}

	block := klaytnBlockInfo{workCtx.blockNum, time.Now(), workCtx.bcNodeCumErrNum}
	redisErr := updateRedis(klaytnRedisKey, &block)
	if redisErr != nil {
		workCtx.redisErrFlag = true
		if err == nil {
			delay = klaytnSyncPeriodError
			err = redisErr
		}
	}

	return delay, nil
}

func klaytnProcessTransactions(w *batch.Work, ctx context.Context, client web3.Client, txList []*web3.Transaction, timestamp time.Time) error {
	txLen := len(txList)
	if txLen < 1 {
		//utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTransactions", "No transaction to process")
		return nil
	}

	//*
	var idx, doneNum int
	var errNum uint8
	chDone := make(chan klaytnQueryResult, klaytnMaxNodeQueryNum)

	if txLen >= klaytnMaxNodeQueryNum {
		for ; idx < klaytnMaxNodeQueryNum; idx++ {
			go klaytnProcessTx(w, ctx, chDone, client, txList[idx], timestamp)
		}
	} else {
		for ; idx < txLen; idx++ {
			go klaytnProcessTx(w, ctx, chDone, client, txList[idx], timestamp)
		}
	}

	for {
		select {
		case doneMsg := <-chDone:
			if doneMsg.err == nil {
				doneNum++
				if doneNum >= txLen {
					return nil
				} else if idx < txLen {
					go klaytnProcessTx(w, ctx, chDone, client, txList[idx], timestamp)
					idx++
				}
			} else {
				if errNum > klaytnMaxRetryNum {
					return errors.New("klaytnMaxRetryNum exceeded")
				} else {
					errNum++
					go klaytnProcessTx(w, ctx, chDone, client, doneMsg.tx, timestamp)
				}
			}

		case <-ctx.Done():
			// receive cancel
			return errors.New("canceled")
		}
	}
	/*/ // for test purpose (no goroutine)
	chDone := make(chan klaytnQueryResult, 256)

	for idx := 0; idx < txLen; idx++ {
		klaytnProcessTx(w, ctx, chDone, client, txList[idx], timestamp)
	}

	return nil
	//*/
}

func klaytnProcessTx(w *batch.Work, ctx context.Context, chDone chan klaytnQueryResult, client web3.Client, tx *web3.Transaction, timestamp time.Time) {
	hash := tx.Hash
	to := tx.To
	from := tx.From

	var bSuc bool
	var err, errIgnr error
	if to == nil {
		//utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "TX:"+hash.Hex(), "- Contract Creation", "From:"+from.Hex())
	} else {
		if len(tx.Input) > 0 { // smart contract
			// we only concern known smart contracts!
			if isKnownSmctrt, smctrtRegId, smctrtCd := haveKlaytnSmctrt((*blkchnAddr)(to)); isKnownSmctrt {
				if parsed, _, newFrom, newTo, tknId, amount, trsnKindCd, parseErr := klaytnParseInput4NodeSync(smctrtCd, tx.Input, &from); parsed == parsingSuc {
					if isKnownFrom, _, _ := haveKlaytnAccount((*blkchnAddr)(&from)); !isKnownFrom { // when "from" is unknown
						if isKnownTo, toMemRegId, isBizWlt := haveKlaytnAccount((*blkchnAddr)(newTo)); isKnownTo && !isBizWlt { // when "to" is known
							bSuc, _, err = klaytnCheckReceipt(ctx, client, hash)
							if err == nil && bSuc { // process succeeded transaction only
								utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "Tx:"+hash.Hex(), "Unknown-From:"+newFrom.Hex(), "-> To:"+newTo.Hex(), "Val:"+amount.String(), "Smctrt:"+to.Hex())

								if strings.Compare(trsnKindCd, trsnKindCdERC20) == 0 {
									errIgnr = insertCoinTknTrscInfo(w, blkchnDvCdKlaytn, coinTknCdMafi, trmsDvCdERC20, toMemRegId, newFrom.Hex()[2:], newTo.Hex()[2:], to.Hex()[2:], amount, hash, timestamp)
								} else if strings.Compare(trsnKindCd, trsnKindCdNft) == 0 {
									errIgnr = insertNftTrscInfo(w, blkchnDvCdKlaytn, newFrom.Hex()[2:], toMemRegId, newTo.Hex()[2:], smctrtRegId, to.Hex()[2:], tknId, amount, hash, timestamp)
								} else {
									// should be failed on parsing... no chance to hit here
								}
							}
						}
					}
				} else {
					if parseErr != nil {
						utility.PrintLog(bcncommon.SystemLogError, "klaytnProcessTx", "Failed to parse klaytn smctrt contract input: ", parseErr)
					} else {
						utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "Unknown klaytn smctrt contract function detected")
					}
				}
			} else {
				// need to handle unknown (out of mafia system) contract case
			}
		} else { // coin transfer
			// we only concern "unknown 'from' and known 'to'" case
			if isKnownTo, toMmbRegId, isBizWlt := haveKlaytnAccount((*blkchnAddr)(to)); isKnownTo && !isBizWlt {
				if isKnownFrom, _, _ := haveKlaytnAccount((*blkchnAddr)(&from)); !isKnownFrom {
					bSuc, _, err = klaytnCheckReceipt(ctx, client, hash)
					if err == nil && bSuc { // process succeeded transaction only
						utility.PrintLog(bcncommon.SystemLogTrace, "klaytnProcessTx", "Tx:"+hash.Hex(), "Unknown-From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+tx.Value.String())
						errIgnr = insertCoinTknTrscInfo(w, blkchnDvCdKlaytn, coinTknCdKlaytn, trmsDvCdCoin, toMmbRegId, from.Hex()[2:], to.Hex()[2:], "", tx.Value, hash, timestamp)
					}
				}
			}
		}
	}

	_ = errIgnr // for future use

	chDone <- klaytnQueryResult{tx, err}
}

func klaytnCheckReceipt(ctx context.Context, client web3.Client, txHash common.Hash) (bool, uint64, error) { // (bSuc bool, gasUsed uint64, err error)
	newCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	receipt, err := klaytnsdkservice.GetTransactionReceipt(client, txHash.Hex(), newCtx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "checkReceipt->TransactionReceipt", "TX:"+txHash.Hex(), "- Failed to get receipt. ERR:"+err.Error())
		return false, 0, err
	}

	if receipt.Status > 0 {
		return true, receipt.GasUsed, nil
	} else {
		return false, receipt.GasUsed, nil
	}
}

func insertCoinTknTrscInfo(w *batch.Work, blkchnDvCd, coinTknCd, trmsDvCd, rcvMmbRegId, wdrwWltAddr, rcvMmbWltAddr, smctrtAddr string, amount *big.Int, txHash common.Hash, timestamp time.Time) (err error) {
	trsnId := make([]byte, len(txHash)*2)
	hex.Encode(trsnId, txHash[:])

	var trmsVal decimal.Decimal
	var trsnKindCd string

	if strings.Compare(trmsDvCd, trmsDvCdCoin) == 0 {
		trmsVal = decimal.NewFromBigInt(amount, -18)
		trsnKindCd = trsnKindCdCoin
	} else {
		trmsVal = decimal.NewFromBigInt(amount, 0)
		trsnKindCd = trsnKindCdERC20
	}

	wltTrsc := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:  utility.MakeBizID("T", 5),
		InoutDvCd:  "CM00600002", // 외부
		BlkchnDvCd: blkchnDvCd,
		CoinTknCd:  coinTknCd,
		TrmsDvCd:   trmsDvCd,
		TrmsStCd:   trmsStCdPen,
		//WdrwMmbRegId: null,
		WdrwWltAddr: wdrwWltAddr,
		RcvMmbRegId: rcvMmbRegId,
		RcvWltAddr:  rcvMmbWltAddr,
		SmctrtAddr:  smctrtAddr,
		TrmsCoin:    trmsVal,
		//TrmsCoinComm: null (or 0),
		TrsnId: string(trsnId),
		Trmsdt: timestamp,
	}

	gathday := time.Now()
	blkTrsn := dbmlmafiablk.BlkGathTrsn{
		Gathday:    gathday,
		MmbWltAddr: rcvMmbWltAddr,
		TrsnId:     string(trsnId),
		BlkchnDvCd: blkchnDvCd,
		TrsnKindCd: trsnKindCd,
		CoinTknQnt: trmsVal,
		//NftTknId: null,
		//CommCoinQnt: null (or 0),
		SmctrtAddr: smctrtAddr,
	}

	db := w.MustGet("db").(*gorm.DB)

	tx := db.Begin()
	defer func(err *error) {
		if r := recover(); r != nil {
			tx.Rollback()
			*err = errors.New("panic recovered")
		}
	}(&err)

	dbMmbWltTrscInfo := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "trsn_id"}}}).Model(&wltTrsc).Omit("wdrw_mmb_reg_id, trms_coin_comm").Create(&wltTrsc)
	if dbMmbWltTrscInfo.Error != nil {
		tx.Rollback()
		return dbMmbWltTrscInfo.Error
	}

	dbBlkGathTrsn := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "trsn_id"}}}).Model(&blkTrsn).Omit("nft_tkn_id, comm_coin_qnt").Create(&blkTrsn)
	if dbBlkGathTrsn.Error != nil {
		tx.Rollback()
		return dbBlkGathTrsn.Error
	} else if dbBlkGathTrsn.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogWarn, "insertCoinTknTrscInfo->dbBlkGathTrsn", "DUPLICATE!... ignoring - trsnID:"+string(trsnId)+" mmbWltAddr:"+rcvMmbWltAddr)
		return nil // nothing to do since it's duplicate
	}

	rClient := utility.RedisInit()
	if rClient == nil {
		tx.Rollback()
		return errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	jobCtx := jobItemCtx{
		BachJobNm:  jobBachBlkGathTrsn,
		Gathday:    gathday,
		MmbWltAddr: rcvMmbWltAddr,
		SmctrtAddr: smctrtAddr,
		TrsnKindCd: trsnKindCd,
		CoinTknQnt: trmsVal,
	}
	err = rClient.SetKey(klaytnJobBachRedisKeyPrefix+string(trsnId), &jobCtx, 0)
	if err != nil {
		tx.Rollback()
		return err
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		return tx.Error
	}

	return nil
}

func insertNftTrscInfo(w *batch.Work, blkchnDvCd, tnsfWltAddr, udtkMmbRegId, udtkWltAddr, smctrtRegId, smctrtAddr string, tknId, amount *big.Int, txHash common.Hash, trscCpldt time.Time) (err error) {
	trsnId := make([]byte, len(txHash)*2)
	hex.Encode(trsnId, txHash[:])

	nftTknId := tknId.Int64()

	db := w.MustGet("db").(*gorm.DB)

	var srchRslt struct {
		NftCrdRegId     string
		CurOwnrMmbRegId string
		SrvrTime        time.Time
	}

	dbNftSrch := db.Table("nft_crd").Select("nft_crd_reg_id, cur_ownr_mmb_reg_id, now() AS srvr_time")
	dbNftSrch = dbNftSrch.Where("smctrt_reg_id = ? AND nft_tkn_id = ?", smctrtRegId, nftTknId)
	dbNftSrch = dbNftSrch.Limit(1).Find(&srchRslt)
	if dbNftSrch.Error != nil {
		return dbNftSrch.Error
	}
	if strings.Compare(srchRslt.NftCrdRegId, "") == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "insertNftTrscInfo->dbNftSrch", "failed to find NFT card - trsnID:"+string(trsnId))
		return errors.New("failed to find NFT info")
	} else if strings.Compare(srchRslt.CurOwnrMmbRegId, "") != 0 {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "insertNftTrscInfo->dbNftSrch", "received NFT card is already in use... - trsnID:"+string(trsnId))
		return errors.New("received NFT card is already in use")
	}

	nftTrsc := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId: utility.MakeBizID("N", 5),
		NftCrdRegId:  srchRslt.NftCrdRegId,
		InoutDvCd:    "CM00600002", // 외부
		TrscDvCd:     "NF00800002", // 소유권 이전
		//TnsfMmbRegId:   "",
		TnsfWltAddr:    tnsfWltAddr,
		UdtkMmbRegId:   udtkMmbRegId,
		UdtkWltAddr:    udtkWltAddr,
		Trddy:          trscCpldt,
		TrscCpldt:      trscCpldt,
		NftTrscStCd:    "NF00700007", // 소유권 이전 중
		TrscBlkchnDvCd: blkchnDvCd,
		//TrscCoinTknCd: ,
		//TrscCoinQnt: ,
		//TrscCommCoinQnt: ,
		//TrscAmt: ,
		NftTknId:  nftTknId,
		PchTrsnId: string(trsnId),
	}

	blkTrsn := dbmlmafiablk.BlkGathTrsn{
		Gathday:    srchRslt.SrvrTime,
		MmbWltAddr: udtkWltAddr,
		TrsnId:     string(trsnId),
		BlkchnDvCd: blkchnDvCd,
		TrsnKindCd: trsnKindCdNft,
		CoinTknQnt: decimal.NewFromBigInt(amount, 0),
		NftTknId:   nftTknId,
		//CommCoinQnt: null (or 0),
		SmctrtAddr: smctrtAddr,
	}

	tx := db.Begin()
	defer func(err *error) {
		if r := recover(); r != nil {
			tx.Rollback()
			*err = errors.New("panic recovered")
		}
	}(&err)

	dbNftTrscInfo := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "pch_trsn_id"}}}).Model(&nftTrsc)
	dbNftTrscInfo = dbNftTrscInfo.Omit("tnsf_mmb_reg_id, trsc_coin_tkn_cd, trsc_coin_qnt, trsc_comm_coin_qnt, trsc_amt")
	dbNftTrscInfo = dbNftTrscInfo.Create(&nftTrsc)
	if dbNftTrscInfo.Error != nil {
		tx.Rollback()
		return dbNftTrscInfo.Error
	}

	dbBlkGathTrsn := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "trsn_id"}}}).Model(&blkTrsn).Omit("comm_coin_qnt").Create(&blkTrsn)
	if dbBlkGathTrsn.Error != nil {
		tx.Rollback()
		return dbBlkGathTrsn.Error
	} else if dbBlkGathTrsn.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogWarn, "insertNftTrscInfo->dbBlkGathTrsn", "DUPLICATE!... ignoring - trsnID:"+string(trsnId)+" mmbWltAddr:"+udtkWltAddr)
		return nil // nothing to do since it's duplicate
	}

	rClient := utility.RedisInit()
	if rClient == nil {
		tx.Rollback()
		return errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	jobCtx := jobItemCtx{
		BachJobNm:  jobBachBlkGathTrsn,
		Gathday:    srchRslt.SrvrTime,
		MmbWltAddr: udtkWltAddr,
		SmctrtAddr: smctrtAddr,
		TrsnKindCd: trsnKindCdNft,
		CoinTknQnt: decimal.NewFromBigInt(amount, 0),
		NftTknId:   nftTknId,
	}
	err = rClient.SetKey(klaytnJobBachRedisKeyPrefix+string(trsnId), &jobCtx, 0)
	if err != nil {
		tx.Rollback()
		return err
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		return tx.Error
	}

	return nil
}

func klaytnParseInput4NodeSync(smctrtCd string, input []byte, from *common.Address) (parsed int, method uint32, parsedFrom *common.Address, parsedTo *common.Address, parsedId *big.Int, parsedAmount *big.Int, trsnKindCd string, err error) {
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
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (klaytn) 'erc20:transfer' function")
		}

		var to common.Address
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
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (klaytn) 'erc20/721:transferFrom' function")
		}

		var newFrom, to common.Address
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
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (klaytn) 'erc721:safeTransferFrom' function")
		} else if len(input) < 132 { // 4 + 32 + 32 + 32 + 32 + #
			return parsingFail, 0, parsedFrom, parsedTo, parsedId, parsedAmount, trsnKindCd, errors.New("wrong input data to parse (klaytn) 'erc1155:safeTransferFrom' function")
		}

		var newFrom, to common.Address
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

	default:
		// unknown (or not need to parse) functions
		// do nothing, so it returns all default values including nil for error
		parsed = parsingFail
	}

	return
}

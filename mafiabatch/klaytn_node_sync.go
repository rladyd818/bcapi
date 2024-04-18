package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlmafiablk "bcapi/database/dbmodels/mafia/blk"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/batch"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/utility"
	"context"
	"database/sql"
	"errors"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const klaytnSyncPeriod = 5 * time.Second
const klaytnSyncPeriodFast = time.Second
const klaytnSyncPeriodError = 3 * time.Second
const klaytnSyncPeriodRecon = time.Minute

const klaytnBlockNum2Process = 25
const klaytnBlockNum2ProcessFast = 50
const klaytnBufferBlockNum = 60 // 1 min
const klaytnNodeSyncRtnNum = 16
const klaytnRetryThr = 3
const klaytnReconThr = uint8(30)

type klaytnNodeSyncCtx struct {
	bachExecCd      string
	blockNum        uint64
	sameBlockCnt    uint64
	account         *blkchnAccountInfo
	bcNodeCumErrNum uint8
	errs            *nodeSyncError
}

type klaytnProcResult struct {
	tx  *web3.Transaction
	err error
}

func setWork4KlaytnNodeSync(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	blkNumStr := workArg.(string)
	var blkNum uint64
	if strings.Compare(blkNumStr, "") == 0 {
		client := b.MustGet("klaytn").(web3.Client)

		blkNum, err = klaytnsdkservice.GetLatestBlockNumber(client, nil)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4KlaytnNodeSync->GetLatestBlockNumber", err)
			return nil, err
		}

		// make some buffer to prevent a timing issue between batch server and api server
		blkNum -= klaytnBufferBlockNum
	} else {
		blkNum, err = strconv.ParseUint(blkNumStr, 10, 64)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4KlaytnNodeSync->ParseUint", err)
			return nil, err
		}
	}

	account := getBlkchnAccountInfo(blkchnDvCdKlaytn)
	if account == nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4KlaytnNodeSync->getBlkchnAccountInfo", "failed to get account info handler")
		return nil, errors.New("failed to get account info handler")
	}

	w, err = b.NewTimerWork(klaytnSyncPeriodFast, klaytnNodeSyncTimerFunc, workName) // use short period at the beginning
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4KlaytnNodeSync->NewTimerWork", err)
		return nil, err
	}

	arg := klaytnNodeSyncCtx{bachExecCd, blkNum, 0, account, 0, &nodeSyncError{}}
	w.SetArg(&arg)

	return w, err
}

func klaytnNodeSyncTimerFunc(w *batch.Work, ctx context.Context) (time.Duration, error) {
	arg := w.GetArg()
	if arg == nil {
		return time.Second, errors.New("arg is not set yet")
	}
	workCtx := arg.(*klaytnNodeSyncCtx)

	if workCtx.errs.getDb() {
		dbErr := updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.blockNum, 10))
		if dbErr != nil {
			return klaytnSyncPeriodError, dbErr
		}
		workCtx.errs.setDb(false)
	}

	if workCtx.bcNodeCumErrNum >= klaytnReconThr {
		if workCtx.bcNodeCumErrNum == klaytnReconThr {
			workCtx.bcNodeCumErrNum++
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "klaytnNodeSyncTimerFunc", "[FATAL][KLAYTN] NO RESPONSE from node server. Recovering...")
		}

		url := w.MustGet("klaytn_url").(string)
		newClient, err := web3.Dial(url)
		if err == nil {
			var num uint64
			num, err = klaytnsdkservice.GetLatestBlockNumber(newClient, nil)
			if err == nil && num > workCtx.blockNum {
				utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "klaytnNodeSyncTimerFunc", "[KLAYTN] Connection RECOVERED!")

				workCtx.bcNodeCumErrNum = 0
				w.Use("klaytn", newClient)
			} else {
				return klaytnSyncPeriodRecon, err
			}
		} else {
			return klaytnSyncPeriodRecon, err
		}
	}

	client := w.MustGet("klaytn").(web3.Client)

	latestBlockNum, err := klaytnsdkservice.GetLatestBlockNumber(client, ctx)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "klaytnNodeSyncTimerFunc->GetLatestBlockNumber", err)
		workCtx.bcNodeCumErrNum++
		return klaytnSyncPeriodError, err
	}

	// make some buffer to prevent a timing issue between batch server and api server
	latestBlockNum -= klaytnBufferBlockNum

	if latestBlockNum < workCtx.blockNum {
		// 간격이 버퍼의 두배수보다도 더 크면 에러 메일발송
		if workCtx.blockNum-latestBlockNum > klaytnBufferBlockNum*2 {
			utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnNodeSyncTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< workCtx.blockNum:", workCtx.blockNum)
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "klaytnNodeSyncTimerFunc", "[FATAL] latestBlockNum:", latestBlockNum, "< workCtx.blockNum:", workCtx.blockNum)
		}
		return klaytnSyncPeriodError, errors.New("[FATAL] latest block number is smaller than last block number")
	} else if latestBlockNum == workCtx.blockNum {
		if !workCtx.errs.getSameBlock() {
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "klaytnNodeSyncTimerFunc", "No new block to process", "latestBlockNum", latestBlockNum)
		}
		workCtx.errs.setSameBlock(true)
		utility.PrintLog(nil, bcncommon.SystemLogTrace, "klaytnNodeSyncTimerFunc", "No new block to process")
		workCtx.sameBlockCnt++
		// 블럭이 버퍼블럭 수보다 크게 정체되어 있을 경우 에러 메일발송
		if workCtx.sameBlockCnt > klaytnBufferBlockNum {
			utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnNodeSyncTimerFunc", "No new block to process", "latestBlockNum", latestBlockNum)
		}
		return klaytnSyncPeriod, nil
	}
	workCtx.errs.setSameBlock(false)
	workCtx.sameBlockCnt = 0

	var delay = klaytnSyncPeriod
	if latestBlockNum > (workCtx.blockNum + klaytnBlockNum2Process) {
		if latestBlockNum > (workCtx.blockNum + (20 * klaytnBlockNum2Process)) {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "klaytnNodeSyncTimerFunc", "latestBlockNum is too big. System or Network is SLOW? - difference:", latestBlockNum-workCtx.blockNum)
			latestBlockNum = workCtx.blockNum + klaytnBlockNum2ProcessFast
		} else {
			latestBlockNum = workCtx.blockNum + klaytnBlockNum2Process
		}
		delay = klaytnSyncPeriodFast
	}

	utility.PrintLog(nil, bcncommon.SystemLogTrace, "klaytnNodeSyncTimerFunc", "Processing Blocks", workCtx.blockNum+1, "~", latestBlockNum)

	for workCtx.blockNum < latestBlockNum {
		var pBlock *web3.Block
		pBlock, err = klaytnsdkservice.GetBlockByNumber(client, workCtx.blockNum+1, true, ctx)
		if err == nil {
			//utility.PrintLog(nil, bcncommon.SystemLogTrace, "klaytnNodeSyncTimerFunc", "BlockNum:", workCtx.blockNum+1, "TxNum:", pBlock.TxCount())

			err = klaytnProcessTransactions(w, ctx, client, workCtx.account, pBlock.TxDetails, pBlock.Timestamp)
			if err == nil {
				workCtx.blockNum++
				workCtx.bcNodeCumErrNum = 0
			} else {
				utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnNodeSyncTimerFunc->klaytnProcessTransactions", "Failed on BlockNum:", workCtx.blockNum+1, "ERR:", err)

				workCtx.bcNodeCumErrNum++
				delay = klaytnSyncPeriodError
				break
			}
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "klaytnNodeSyncTimerFunc->GetBlockByNumber", err)
			workCtx.bcNodeCumErrNum++
			delay = klaytnSyncPeriodError
			break
		}
	}

	err = updateBachValue(w.MustGet("db").(*gorm.DB), workCtx.bachExecCd, strconv.FormatUint(workCtx.blockNum, 10))
	if err != nil {
		workCtx.errs.setDb(true)
		delay = klaytnSyncPeriodError
	}

	return delay, err
}

func klaytnProcessTransactions(w *batch.Work, ctx context.Context, client web3.Client, account *blkchnAccountInfo, txList []*web3.Transaction, timestamp time.Time) error {
	txLen := len(txList)
	if txLen < 1 {
		//utility.PrintLog(nil, bcncommon.SystemLogTrace, "klaytnProcessTransactions", "No transaction to process")
		return nil
	}

	//*
	var idx, doneNum, errNum int
	chDone := make(chan klaytnProcResult, klaytnNodeSyncRtnNum)

	if txLen >= klaytnNodeSyncRtnNum {
		for ; idx < klaytnNodeSyncRtnNum; idx++ {
			go klaytnProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp)
		}
	} else {
		for ; idx < txLen; idx++ {
			go klaytnProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp)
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
					go klaytnProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp)
					idx++
				}
			} else {
				if errNum > klaytnRetryThr {
					return errors.New("klaytnRetryNum exceeded")
				} else {
					errNum++
					time.Sleep(10 * time.Millisecond)
					go klaytnProcessTx(w, ctx, chDone, client, account, doneMsg.tx, timestamp)
				}
			}

		case <-ctx.Done():
			// receive cancel
			return errors.New("canceled")
		}
	}
	/*/ // for test purpose (no goroutine)
	chDone := make(chan klaytnProcResult, 256)

	for idx := 0; idx < txLen; idx++ {
		klaytnProcessTx(w, ctx, chDone, client, account, txList[idx], timestamp)
	}

	return nil
	//*/
}

func klaytnProcessTx(w *batch.Work, ctx context.Context, chDone chan klaytnProcResult, client web3.Client, account *blkchnAccountInfo, tx *web3.Transaction, timestamp time.Time) {
	hash := tx.Hash
	to := tx.To
	from := tx.From

	var bSuc bool
	var err, errIgnr error
	if to == nil {
		//utility.PrintLog(nil, bcncommon.SystemLogTrace, "klaytnProcessTx", "TX:"+hash.Hex(), "- Contract Creation", "From:"+from.Hex())
	} else {
		if len(tx.Input) > 0 { // smart contract
			// we only concern known smart contracts!
			if isKnownSmctrt, smctrtRegId, smctrtNo, smctrtCd, coinTknCd, bCart, _ := account.isKnownSmctrt((*blkchnAddr)(to)); isKnownSmctrt {
				if parsed, _, newFrom, newTo, tknId, amount, trsnKindCd, parseErr := parseSmctrtInput(smctrtCd, tx.Input, (*blkchnAddr)(&from)); parsed == parsingSuc {
					if isKnownFrom, _, isBizWlt := account.isKnownWlt(newFrom); !isKnownFrom { // when "from" is unknown
						if isKnownTo, toMmbRegId := account.isKnownMmbWlt(newTo); isKnownTo { // when "to" is known member
							bSuc, err = klaytnCheckReceipt(ctx, client, hash)
							if err == nil && bSuc { // process succeeded transaction only
								utility.PrintLog(nil, bcncommon.SystemLogTrace, "klaytnProcessTx", "Tx:"+hash.Hex(), "Unknown-From:0x"+newFrom.String(), "-> To:0x"+newTo.String(), "Val:"+amount.String(), "Smctrt:"+to.Hex())

								if strings.Compare(trsnKindCd, trsnKindCdERC20) == 0 {
									errIgnr = insertCoinTknTrscInfo(w, blkchnDvCdKlaytn, coinTknCd, trmsDvCdERC20, toMmbRegId, newFrom.String(), newTo.String(), to.Hex()[2:], smctrtNo, smctrtCd, hash.Hex()[2:], amount, timestamp)
								} else if strings.Compare(trsnKindCd, trsnKindCdNft) == 0 {
									if bCart {
										errIgnr = insertCartNftTrscInfo(w, blkchnDvCdKlaytn, newFrom.String(), toMmbRegId, newTo.String(), smctrtRegId, to.Hex()[2:], smctrtNo, smctrtCd, hash.Hex()[2:], tknId, amount, timestamp)
									} else {
										errIgnr = insertUnionNftTrscInfo(w, blkchnDvCdKlaytn, newFrom.String(), toMmbRegId, newTo.String(), smctrtRegId, to.Hex()[2:], smctrtNo, smctrtCd, hash.Hex()[2:], tknId, amount, timestamp)
									}
								} else {
									// should be failed on parsing... no chance to hit here
								}
							}
						}
					} else if isBizWlt { // when "from" is biz wallet
						//if isKnownTo, _, _ := account.isKnownWlt(newTo); !isKnownTo { // when "to" is unknown member
						//	errIgnr = checkInternalTranInfo(w, blkchnDvCdKlaytn, trsnKindCd, smctrtCd, hash.Hex()[2:], newFrom.String())
						//}
					}
				} else {
					if parseErr != nil {
						utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnProcessTx", "Failed to parse klaytn smctrt contract input: ", parseErr)
					} else {
						utility.PrintLog(nil, bcncommon.SystemLogTrace, "klaytnProcessTx", "Unknown klaytn smctrt contract function detected")
					}
				}
			} else {
				// need to handle unknown (out of mafia system) contract case
			}
		} else { // coin transfer
			// we only concern "unknown 'from' and known 'to'" case
			if isKnownTo, toMmbRegId := account.isKnownMmbWlt((*blkchnAddr)(to)); isKnownTo { // when "to" is known member
				if isKnownFrom, _, _ := account.isKnownWlt((*blkchnAddr)(&from)); !isKnownFrom { // when "from" is unknown
					bSuc, err = klaytnCheckReceipt(ctx, client, hash)
					if err == nil && bSuc { // process succeeded transaction only
						utility.PrintLog(nil, bcncommon.SystemLogTrace, "klaytnProcessTx", "Tx:"+hash.Hex(), "Unknown-From:"+from.Hex(), "-> To:"+to.Hex(), "Val:"+tx.Value.String())
						errIgnr = insertCoinTknTrscInfo(w, blkchnDvCdKlaytn, coinTknCdKlaytn, trmsDvCdCoin, toMmbRegId, from.Hex()[2:], to.Hex()[2:], "", "", "", hash.Hex()[2:], tx.Value, timestamp)
					}
				}
			} else {
				//if isKnownFrom, _, isBizWlt := account.isKnownWlt((*blkchnAddr)(&from)); isKnownFrom && isBizWlt { // when "from" is known and bizWlt
				//	errIgnr = checkInternalTranInfo(w, blkchnDvCdKlaytn, trsnKindCdCoin, "", hash.Hex()[2:], from.Hex()[2:])
				//}
			}
		}
	}

	_ = errIgnr // for future use

	chDone <- klaytnProcResult{tx, err}
}

func klaytnCheckReceipt(ctx context.Context, client web3.Client, txHash common.Hash) (bool, error) { // (bSuc bool, err error)
	newCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	receipt, err := klaytnsdkservice.GetTransactionReceipt(client, txHash.Hex(), newCtx)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "klaytnCheckReceipt->TransactionReceipt", "TX:"+txHash.Hex(), "- Failed to get receipt. ERR:"+err.Error())
		return false, err
	}

	if receipt.Status > 0 {
		return true, nil
	} else {
		return false, nil
	}
}

func insertCoinTknTrscInfo(w *batch.Work, blkchnDvCd, coinTknCd, trmsDvCd, rcvMmbRegId, wdrwWltAddr, rcvMmbWltAddr, smctrtAddr, smctrtNo, smctrtCd, trsnId string, amount *big.Int, timestamp time.Time) (err error) {
	var trsnKindCd, smctrtAddr4Db string

	redisPrefix := getBachRedisKeyPrefix(blkchnDvCd)
	if strings.Compare(redisPrefix, "") == 0 {
		return errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}

	decimals, exist := coinTknDecimals[coinTknCd]
	if !exist {
		return errors.New("unsupported coinTknCd:" + coinTknCd)
	}
	trmsVal := decimal.NewFromBigInt(amount, -decimals)

	switch trmsDvCd {
	case trmsDvCdCoin:
		trsnKindCd = trsnKindCdCoin

	case trmsDvCdERC20:
		trsnKindCd = trsnKindCdERC20
		smctrtAddr4Db = "0x" + smctrtAddr

	default:
		return errors.New("unsupported trmsDvCd:" + trmsDvCd)
	}

	wltTrsc := dbmlmafiawlt.MmbWltTrscInfo{
		TrscRegId:   utility.MakeBizID("T", 5),
		InoutDvCd:   "CM00600002", // 외부
		BlkchnDvCd:  blkchnDvCd,
		CoinTknCd:   coinTknCd,
		WltTrscDvCd: "WL00700001", // 지갑 전송
		TrmsDvCd:    trmsDvCd,
		TrmsStCd:    trmsStCdTransmitting,
		//WdrwMmbRegId: null,
		WdrwWltAddr:  wdrwWltAddr,
		RcvMmbRegId:  rcvMmbRegId,
		RcvWltAddr:   rcvMmbWltAddr,
		SmctrtAddr:   smctrtAddr4Db,
		TrmsCoin:     trmsVal,
		TrmsCoinComm: decimal.Zero,
		TrsnId:       trsnId,
		TrmsReqdt:    sql.NullTime{Time: timestamp, Valid: true},
		Trmsdt:       sql.NullTime{Time: timestamp, Valid: true},
		WltTrscNo:    utility.MakeBizNumber("W", 19),
		//MmbRegId: null,
		//WltRegSeq: null,
	}

	db := w.MustGet("db").(*gorm.DB)

	var srchRslt struct {
		BizWltAddr string    `gorm:"column:wlt_addr"`
		SrvrTime   time.Time `gorm:"column:srvr_time"`
	}

	dbSrch := db.Table("biz_wlt biz")
	dbSrch = dbSrch.Select("biz.wlt_addr, now() AS srvr_time")
	dbSrch = dbSrch.Joins("INNER JOIN mmb_wlt wlt ON wlt.wlt_addr = ? AND wlt.coin_tkn_cd = ?", rcvMmbWltAddr, coinTknCd)
	dbSrch = dbSrch.Where("biz.biz_wlt_reg_id = wlt.biz_wlt_reg_id")
	dbSrch = dbSrch.Limit(1).Find(&srchRslt)
	if dbSrch.Error != nil {
		return dbSrch.Error
	} else if strings.Compare(srchRslt.BizWltAddr, "") == 0 {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertCoinTknTrscInfo->dbSrch", "[FATAL] Failed to find biz wallet... ignoring trsnId:"+trsnId+" mmbWltAddr:"+rcvMmbWltAddr)
		return errors.New("failed to find biz wallet")
	}

	blkTrsn := dbmlmafiablk.BlkGathTrsn{
		Gathday:    srchRslt.SrvrTime,
		MmbWltAddr: rcvMmbWltAddr,
		TrsnId:     trsnId,
		BlkchnDvCd: blkchnDvCd,
		TrsnKindCd: trsnKindCd,
		CoinTknQnt: trmsVal,
		//NftTknId: null,
		//CommCoinQnt: null (or 0),
		SmctrtAddr: smctrtAddr4Db,
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			err = errors.New("panic recovered")
		}
	}()

	if testMode == testModeFull {
		txWltHist := tx.Exec(`
					INSERT INTO mmb_wlt_hist (log_credt, mmb_reg_id, wlt_reg_seq, wlt_hist_dv_cd, blkchn_dv_cd, coin_tkn_cd, wlt_nm, wlt_st_cd, prvkey_file_path, wlt_addr, wlt_psw, hold_coin_qnt, biz_wlt_reg_id, regdt, regr)
					SELECT now(6), wlt.mmb_reg_id, wlt.wlt_reg_seq, 'WL00800002', wlt.blkchn_dv_cd, wlt.coin_tkn_cd, wlt.wlt_nm, wlt.wlt_st_cd, wlt.prvkey_file_path, wlt.wlt_addr, wlt.wlt_psw, wlt.hold_coin_qnt, wlt.biz_wlt_reg_id, now(), ''
					FROM mmb_wlt wlt
					WHERE wlt.mmb_reg_id = ? AND wlt.coin_tkn_cd = ?
				`, rcvMmbRegId, coinTknCd)
		if txWltHist.Error != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "insertCoinTknTrscInfo", "failed to insert into mmb_wlt_hist. err:"+txWltHist.Error.Error())
			return txWltHist.Error
		} else if txWltHist.RowsAffected != 1 {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "insertCoinTknTrscInfo", "failed to insert into mmb_wlt_hist (duplicate?)")
			return errors.New("failed to insert into mmb_wlt_hist")
		}

		dbMmbWltTrscInfo := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "trsn_id"}}}).Model(&wltTrsc).Omit("wdrw_mmb_reg_id, mmb_reg_id, wlt_reg_seq").Create(&wltTrsc)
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
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "insertCoinTknTrscInfo->dbBlkGathTrsn", "DUPLICATE!... ignoring - trsnID:"+trsnId+" mmbWltAddr:"+rcvMmbWltAddr)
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
			MmbWltAddr: rcvMmbWltAddr,
			BizWltAddr: srchRslt.BizWltAddr,
			SmctrtAddr: smctrtAddr,
			SmctrtNo:   smctrtNo,
			SmctrtCd:   smctrtCd,
			CoinTknCd:  coinTknCd,
			TrsnKindCd: trsnKindCd,
			CoinTknQnt: trmsVal,
		}

		err = rClient.SetKey(redisPrefix+trsnId, &jobCtx, 0)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		return tx.Error
	}

	return nil
}

func insertUnionNftTrscInfo(w *batch.Work, blkchnDvCd, tnsfWltAddr, udtkMmbRegId, udtkWltAddr, smctrtRegId, smctrtAddr, smctrtNo, smctrtCd, trsnId string, tknId, amount *big.Int, trscCpldt time.Time) (err error) {
	redisPrefix := getBachRedisKeyPrefix(blkchnDvCd)
	if strings.Compare(redisPrefix, "") == 0 {
		return errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}

	nftTknId := tknId.Int64()

	var srchRslt struct {
		NftCrdRegId     string    `gorm:"column:nft_crd_reg_id"`
		CurOwnrMmbRegId string    `gorm:"column:cur_ownr_mmb_reg_id"`
		BizWltAddr      string    `gorm:"column:wlt_addr"`
		SrvrTime        time.Time `gorm:"column:srvr_time"`
	}

	db := w.MustGet("db").(*gorm.DB)

	dbNftSrch := db.Table("nft_crd nft").Select("nft.nft_crd_reg_id, nft.cur_ownr_mmb_reg_id, biz.wlt_addr, now() AS srvr_time")
	dbNftSrch = dbNftSrch.Joins("INNER JOIN biz_wlt biz ON biz.biz_wlt_reg_id = nft.biz_wlt_reg_id")
	dbNftSrch = dbNftSrch.Where("smctrt_reg_id = ? AND nft_tkn_id = ?", smctrtRegId, nftTknId)
	dbNftSrch = dbNftSrch.Limit(1).Find(&srchRslt)
	if dbNftSrch.Error != nil {
		return dbNftSrch.Error
	} else if dbNftSrch.RowsAffected < 1 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertUnionNftTrscInfo->dbNftSrch", "failed to find NFT card - trsnID:"+trsnId)
		return errors.New("failed to find NFT info")
	} else if strings.Compare(srchRslt.CurOwnrMmbRegId, "") != 0 {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertUnionNftTrscInfo->dbNftSrch", "received NFT card which is already in use... - trsnID:"+trsnId)
		return errors.New("received NFT card which is already in use")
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
		TrscCpldt:      sql.NullTime{Time: trscCpldt, Valid: true},
		NftTrscStCd:    "NF00700007", // 소유권이전중
		TrscBlkchnDvCd: blkchnDvCd,
		//TrscCoinTknCd: ,
		//TrscCoinQnt: ,
		//TrscCommCoinQnt: ,
		//TrscAmt: ,
		NftTknId:  nftTknId,
		PchTrsnId: trsnId,
	}

	blkTrsn := dbmlmafiablk.BlkGathTrsn{
		Gathday:    srchRslt.SrvrTime,
		MmbWltAddr: udtkWltAddr,
		TrsnId:     trsnId,
		BlkchnDvCd: blkchnDvCd,
		TrsnKindCd: trsnKindCdNft,
		CoinTknQnt: decimal.NewFromBigInt(amount, 0),
		NftTknId:   nftTknId,
		//CommCoinQnt: null (or 0),
		SmctrtAddr: "0x" + smctrtAddr,
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			err = errors.New("panic recovered")
		}
	}()

	if testMode == testModeFull {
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
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "insertUnionNftTrscInfo->dbBlkGathTrsn", "DUPLICATE!... ignoring - trsnID:"+trsnId+" mmbWltAddr:"+udtkWltAddr)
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
			BizWltAddr: srchRslt.BizWltAddr,
			SmctrtAddr: smctrtAddr,
			SmctrtNo:   smctrtNo,
			SmctrtCd:   smctrtCd,
			CoinTknCd:  blkchnCoinCd[blkchnDvCd], // wallet's coinTknCd
			TrsnKindCd: trsnKindCdNft,
			CoinTknQnt: decimal.NewFromBigInt(amount, 0),
			NftTknId:   nftTknId,
		}

		err = rClient.SetKey(redisPrefix+trsnId, &jobCtx, 0)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		return tx.Error
	}

	return nil
}

func insertCartNftTrscInfo(w *batch.Work, blkchnDvCd, tnsfWltAddr, udtkMmbRegId, udtkWltAddr, smctrtRegId, smctrtAddr, smctrtNo, smctrtCd, trsnId string, tknId, amount *big.Int, trscCpldt time.Time) (err error) {
	_ = smctrtCd // for future use

	redisPrefix := getBachRedisKeyPrefix(blkchnDvCd)
	if strings.Compare(redisPrefix, "") == 0 {
		return errors.New("unsupported blkchnDvCd:" + blkchnDvCd)
	}

	nftTknId := tknId.Int64()

	var srchRslt struct {
		CartNftRegId    string    `gorm:"column:cart_nft_reg_id"`
		CurOwnrMmbRegId string    `gorm:"column:cur_ownr_mmb_reg_id"`
		BizWltAddr      string    `gorm:"column:wlt_addr"`
		SrvrTime        time.Time `gorm:"column:srvr_time"`
	}

	db := w.MustGet("db").(*gorm.DB)

	dbCartNftSrch := db.Table("cart_nft nft").Select("nft.cart_nft_reg_id, nft.cur_ownr_mmb_reg_id, biz.wlt_addr, now() AS srvr_time")
	dbCartNftSrch = dbCartNftSrch.Joins("INNER JOIN biz_wlt biz ON biz.biz_wlt_reg_id = nft.biz_wlt_reg_id")
	dbCartNftSrch = dbCartNftSrch.Where("smctrt_reg_id = ? AND nft_tkn_id = ?", smctrtRegId, nftTknId)
	dbCartNftSrch = dbCartNftSrch.Limit(1).Find(&srchRslt)
	if dbCartNftSrch.Error != nil {
		return dbCartNftSrch.Error
	} else if dbCartNftSrch.RowsAffected < 1 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertCartNftTrscInfo->dbCartNftSrch", "failed to find NFT card - trsnID:"+trsnId)
		return errors.New("failed to find NFT info")
	} else if strings.Compare(srchRslt.CurOwnrMmbRegId, "") != 0 {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertCartNftTrscInfo->dbCartNftSrch", "received NFT card which is already in use... - trsnID:"+trsnId)
		return errors.New("received NFT card which is already in use")
	}

	cartNftTrsc := dbmlmafiacart.CartNftTrscInfo{
		CartNftTrscRegId: utility.MakeBizID("CT", 4),
		CartNftRegId:     srchRslt.CartNftRegId,
		InoutDvCd:        "CM00600002", // 외부
		TrscDvCd:         "NF00800002", // 소유권 이전
		//TnsfMmbRegId:   "",
		TnsfWltAddr:    tnsfWltAddr,
		UdtkMmbRegId:   udtkMmbRegId,
		UdtkWltAddr:    udtkWltAddr,
		Trddy:          trscCpldt,
		TrscCpldt:      sql.NullTime{Time: trscCpldt, Valid: true},
		NftTrscStCd:    "NF00700007", // 소유권이전중
		TrscBlkchnDvCd: blkchnDvCd,
		//TrscCoinTknCd: ,
		//TrscCoinQnt: ,
		//TrscCommCoinQnt: ,
		//TrscAmt: ,
		NftTknId:  nftTknId,
		PchTrsnId: trsnId,
	}

	blkTrsn := dbmlmafiablk.BlkGathTrsn{
		Gathday:    srchRslt.SrvrTime,
		MmbWltAddr: udtkWltAddr,
		TrsnId:     trsnId,
		BlkchnDvCd: blkchnDvCd,
		TrsnKindCd: trsnKindCdNft,
		CoinTknQnt: decimal.NewFromBigInt(amount, 0),
		NftTknId:   nftTknId,
		//CommCoinQnt: null (or 0),
		SmctrtAddr: "0x" + smctrtAddr,
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			err = errors.New("panic recovered")
		}
	}()

	if testMode == testModeFull {
		dbNftTrscInfo := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "pch_trsn_id"}}}).Model(&cartNftTrsc)
		dbNftTrscInfo = dbNftTrscInfo.Omit("tnsf_mmb_reg_id, trsc_coin_tkn_cd, trsc_coin_qnt, trsc_comm_coin_qnt, trsc_amt")
		dbNftTrscInfo = dbNftTrscInfo.Create(&cartNftTrsc)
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
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "insertCartNftTrscInfo->dbBlkGathTrsn", "DUPLICATE!... ignoring - trsnID:"+trsnId+" mmbWltAddr:"+udtkWltAddr)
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
			BizWltAddr: srchRslt.BizWltAddr,
			SmctrtAddr: smctrtAddr,
			SmctrtNo:   smctrtNo,
			SmctrtCd:   smctrtCd,
			CoinTknCd:  blkchnCoinCd[blkchnDvCd], // wallet's coinTknCd
			TrsnKindCd: trsnKindCdNft,
			CoinTknQnt: decimal.NewFromBigInt(amount, 0),
			NftTknId:   nftTknId,
		}

		err = rClient.SetKey(redisPrefix+trsnId, &jobCtx, 0)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		return tx.Error
	}

	return nil
}

//func checkInternalTranInfo(w *batch.Work, blkchnDvCd, trsnKindCd, smctrtCd, trsnId, from string) error {
//	db := w.MustGet("db").(*gorm.DB)
//
//	var trscInfo struct {
//		TrscRegId string `gorm:"column:trsc_reg_id"`
//		TrmsStCd  string `gorm:"column:trms_st_cd"`
//	}
//
//	switch trsnKindCd {
//	case trsnKindCdCoin, trsnKindCdERC20:
//		dbSrch := db.Table("mmb_wlt_trsc_info")
//		dbSrch = dbSrch.Select("trsc_reg_id, trms_st_cd")
//		dbSrch = dbSrch.Where("trsn_id = ? AND blkchn_dv_cd = ?", trsnId, blkchnDvCd)
//		dbSrch = dbSrch.Limit(1).Find(&trscInfo)
//		if dbSrch.Error != nil {
//			return dbSrch.Error
//		}
//
//		if strings.Compare(trscInfo.TrscRegId, "") == 0 { // not found
//			// 일단은 알림만 발생
//			// 추후 복구할 수 있는 방식추가 (내부전송배치 활용)
//			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "checkInternalTranInfo", "NO trscInfo with TxID:", trsnId)
//		}
//
//		return nil
//
//	case trsnKindCdNft:
//		var tableNm string
//		var regIdNm string
//
//		if strings.Compare(smctrtCd, smctrtCdUnionERC1155) == 0 {
//			tableNm = "nft_crd_trsc_info"
//			regIdNm = "nft_trsc_reg_id"
//		} else {
//			tableNm = "cart_nft_trsc_info"
//			regIdNm = "cart_nft_trsc_reg_id"
//		}
//
//		dbSrch := db.Table(tableNm)
//		dbSrch = dbSrch.Select("? AS trsc_reg_id, nft_trsc_st_cd AS trms_st_cd", regIdNm)
//		dbSrch = dbSrch.Where("pch_trsn_id = ? AND trsc_blkchn_dv_cd = ?", trsnId, blkchnDvCd)
//		dbSrch = dbSrch.Limit(1).Find(&trscInfo)
//		if dbSrch.Error != nil {
//			return dbSrch.Error
//		}
//
//		if strings.Compare(trscInfo.TrscRegId, "") == 0 { // not found
//			// 일단은 알림만 발생
//			// 추후 복구할 수 있는 방식추가 (내부전송배치 활용)
//			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "checkInternalTranInfo", "NO trscInfo with TxID:", trsnId)
//		}
//
//		return nil
//
//	default:
//		return errors.New("unknown trsnKindCd")
//	}
//}

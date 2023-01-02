package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	ethsdkbmlcommon "bcapi/lib/ethereumsdk/bizmodels/common"
	"bcapi/lib/ethereumsdk/ethsdkutility"
	"bcapi/lib/utility"
	"context"
	"errors"
	"math/big"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum"
	ethcommon "github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"

	"github.com/ethereum/go-ethereum/ethclient"
	//"github.com/ethereum/go-ethereum/common"
	//"github.com/ethereum/go-ethereum/core/types"
)

const ethJobLauncherPeriod = 1 * time.Second
const ethJobLauncherCyc4Redis = 12
const ethJobLauncherMaxRoutineNum = 128
const ethJobLauncherMaxTxErrNum = 3

const ethBachRedisKeyPrefix = "Bach_E0x"
const ethBachRedisKeyPrefixLen = len(ethBachRedisKeyPrefix)

type ethJobLauncherCtx struct {
	jobList   []interface{}
	mu        sync.Mutex
	cycCnt    uint
	cumErrNum uint
}

func setWork4EthJobLauncher(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	_ = bachExecCd
	_ = workArg

	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "setWork4EthJobLauncher", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	workCtx := ethJobLauncherCtx{jobList: make([]interface{}, 0, 2*ethJobLauncherMaxRoutineNum)}

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	// recovery from unexpected stop/crash (if happened) - load tracking status keys
	trackingKeys, err := rClient.Keys(bachTrackingRedisKeyPrefix + ethBachRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		if len(trackingKeys) > 0 {
			utility.PrintLog(bcncommon.SystemLogInfo, "setWork4EthJobLauncher", "Found", len(trackingKeys), "redis key(s) to recover")

			firstTm := time.Now().Add(ethRetryTime1)
			var jobCtx jobItemCtx
			for _, trackingKey := range trackingKeys {
				err = rClient.GetKey(trackingKey, &jobCtx)
				if err == nil {
					newJob := jobItem{
						key:        trackingKey[bachTrackingRedisKeyPrefixLen:],
						trsnId:     trackingKey[bachTrackingRedisKeyPrefixLen+ethBachRedisKeyPrefixLen:],
						blkchnDvCd: blkchnDvCdEth,
						bachJobNm:  jobCtx.BachJobNm,
						gathday:    jobCtx.Gathday,
						mmbWltAddr: jobCtx.MmbWltAddr,
						bizWltAddr: jobCtx.BizWltAddr,
						smctrtAddr: jobCtx.SmctrtAddr,
						trsnKindCd: jobCtx.TrsnKindCd,
						coinTknQnt: jobCtx.CoinTknQnt,
						nftTknId:   jobCtx.NftTknId,
						execJobCd:  jobCtx.ExecJobCd,
						procTrsnId: jobCtx.ProcTrsnId,
						gasPrice:   jobCtx.GasPrice,
						gasUsed:    jobCtx.GasUsed,
						state:      jobCtx.State,
						nextTm:     firstTm,
						dumpKey:    contextDumpPrefix + trackingKey[bachTrackingRedisKeyPrefixLen:],
					}

					workCtx.jobList = append(workCtx.jobList, &newJob)
					utility.PrintLog(bcncommon.SystemLogTrace, "setWork4EthJobLauncher", "recovering... loaded previous tracking job key: "+newJob.key)

					fErr := loadJobItemDump(&newJob, newJob.dumpKey)
					if fErr == nil {
						newJob.saved = true
						utility.PrintLog(bcncommon.SystemLogError, "setWork4EthJobLauncher", "recovering... found context dump with tracking job key: "+newJob.key)
					} else if errors.Is(fErr, os.ErrNotExist) {
						// normal case : no dumped file... nothing to do
					} else {
						// abnormal case
						return nil, fErr
					}
				} else {
					return nil, err
				}
			}
		}
	} else {
		return nil, err
	}

	w, err = b.NewPeriodicWork(ethJobLauncherPeriod, ethJobLauncherPeriodicFunc, ethJobLauncherListFunc, ethJobLauncherMaxRoutineNum, workName, true)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4EthJobLauncher->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func ethJobLauncherListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	workCtx := w.GetArg().(*ethJobLauncherCtx)

	defer func() {
		if r := recover(); r != nil {
			if len(argList) > 0 {
				workCtx.mu.Lock()
				workCtx.jobList = append(workCtx.jobList, argList...)
				workCtx.mu.Unlock()
				argList = nil
			}

			utility.PrintLog(bcncommon.SystemLogError, "ethJobLauncherListFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	if availNum <= 0 {
		utility.PrintLog(bcncommon.SystemLogWarn, "ethJobLauncherListFunc", "availNum is zero... BC-Node or DB is abnormal? Or, network is slow?")
		return nil, nil
	}

	argList = make([]interface{}, 0, availNum) // max arguments num should be equal or less than with availNum
	now := time.Now()

	workCtx.mu.Lock()
	for idx := 0; idx < len(workCtx.jobList) && len(argList) < availNum; idx++ {
		item := workCtx.jobList[idx].(*jobItem)
		if item.nextTm.Before(now) {
			// move this jobItem from workCtx.trsnList to argList... NOT COPYING!
			argList = append(argList, workCtx.jobList[idx])
			workCtx.jobList = append(workCtx.jobList[0:idx], workCtx.jobList[idx+1:]...)
		}
	}
	workCtx.mu.Unlock()

	workCtx.cycCnt++
	if workCtx.cycCnt == ethJobLauncherCyc4Redis {
		workCtx.cycCnt = 0

		if len(argList) < availNum { // if there is room to add new jobItem from redis
			rClient := utility.RedisInit()
			if rClient == nil {
				if len(argList) > 0 {
					return argList, nil // ignore redis error because it has to pass argList to batch/work
				} else {
					return nil, errors.New("failed to initialize redis")
				}
			}
			defer rClient.Close()

			keys, rErr := rClient.Keys(ethBachRedisKeyPrefix + "*") // adding * as wildcard
			if rErr == nil {
				if len(keys) > 2*ethJobLauncherMaxRoutineNum {
					utility.PrintLog(bcncommon.SystemLogWarn, "ethJobLauncherListFunc", "System is slow or too many transaction occurred. redis key num:", len(keys))
				}

				var jobCtx jobItemCtx
				for _, key := range keys {
					if rErr = rClient.GetKey(key, &jobCtx); rErr == nil {
						if rErr = rClient.Rename(key, bachTrackingRedisKeyPrefix+key); rErr == nil {
							newTrsn := jobItem{
								key:        key,
								trsnId:     key[ethBachRedisKeyPrefixLen:],
								blkchnDvCd: blkchnDvCdEth,
								bachJobNm:  jobCtx.BachJobNm,
								gathday:    jobCtx.Gathday,
								mmbWltAddr: jobCtx.MmbWltAddr,
								bizWltAddr: jobCtx.BizWltAddr,
								smctrtAddr: jobCtx.SmctrtAddr,
								trsnKindCd: jobCtx.TrsnKindCd,
								coinTknQnt: jobCtx.CoinTknQnt,
								nftTknId:   jobCtx.NftTknId,
								execJobCd:  jobCtx.ExecJobCd,
								procTrsnId: jobCtx.ProcTrsnId,
								gasPrice:   jobCtx.GasPrice,
								gasUsed:    jobCtx.GasUsed,
								state:      jobCtx.State,
								nextTm:     now,
								dumpKey:    contextDumpPrefix + key,
							}

							if newTrsn.state != jobStateTrack {
								newTrsn.state = jobStateRun
							}

							argList = append(argList, &newTrsn)
							if len(argList) >= availNum {
								break
							}
						}
					}
				}
			}
		}
	}

	return argList, err
}

func ethJobLauncherPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) (err error) {
	workCtx := w.GetArg().(*ethJobLauncherCtx)
	done := false

	defer func() {
		if !done {
			workCtx.mu.Lock()
			workCtx.jobList = append(workCtx.jobList, arg)
			workCtx.mu.Unlock()
		}

		if r := recover(); r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ethJobLauncherPeriodicFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	job := arg.(*jobItem)

	if job.trialCnt < ethTrialMax {
		job.trialCnt++
	}

	if job.state != jobStateClear {
		switch job.bachJobNm {
		case jobBachBlkGathTrsn:
			err = handleBachGathTrsnJob(w, ctx, job)

		default:
			// need admin alarm
			utility.PrintLog(bcncommon.SystemLogError, "ethJobLauncherPeriodicFunc", "[FATAL] Unknown batch job name:"+job.bachJobNm+"... deleting redis key")

			job.execJobCd = bachExecJobCdClearOnError
			job.state = jobStateClear
		}
	}

	if job.state == jobStateTrack && job.trialCnt >= ethTrialMax4NotFound {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "ethJobLauncherPeriodicFunc", "Have failed to find this trsnId for about an hour. Deleting redis key:"+job.key)
		job.execJobCd = bachExecJobCdClearOnError
		job.state = jobStateClear
	} else if job.trialCnt >= ethTrialMax {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "ethJobLauncherPeriodicFunc", "This transaction have been in pending status for about a day. Deleting redis key:"+job.key)
		job.execJobCd = bachExecJobCdClearOnError
		job.state = jobStateClear
	} else if job.txErrCnt >= ethJobLauncherMaxTxErrNum {
		// need admin alarm
		utility.PrintLog(bcncommon.SystemLogError, "ethJobLauncherPeriodicFunc", "Failed to handle this transaction. (multiple failures on BC node). Deleting redis key:"+job.key)
		job.execJobCd = bachExecJobCdClearOnError
		job.state = jobStateClear
	}

	if err != nil && (job.state == jobStateUpdate || job.state == jobStateUpdateRedis) {
		if !job.saved {
			if writeJobItemDump(job, job.dumpKey) == nil {
				job.saved = true
			}
		}
	}

	if job.state == jobStateClear {
		if strings.Compare(job.execJobCd, bachExecJobCdClear) == 0 {
			if job.saved {
				removeJobItemDump(job.dumpKey)
			}

			err = delRedisKey(bachTrackingRedisKeyPrefix + job.key)
			if err == nil {
				done = true
				return nil
			}
		} else { // bachExecJobCdClearOnError
			err = renameRedisKey(bachTrackingRedisKeyPrefix+job.key, bachFailedRedisKeyPrefix+job.key)
			if err == nil {
				done = true
				return nil
			}
		}
	}

	if job.trialCnt < ethTrialMax1 {
		job.nextTm = job.nextTm.Add(ethRetryTime1)
	} else if job.trialCnt < ethTrialMax2 {
		job.nextTm = job.nextTm.Add(ethRetryTime2)
	} else if job.trialCnt < ethTrialMax3 {
		job.nextTm = job.nextTm.Add(ethRetryTime3)
	} else {
		job.nextTm = job.nextTm.Add(ethRetryTime4)
	}

	return err
}

func ethEstimateGas(w *batch.Work, ctx context.Context, fromAddr, toAddr string, value *big.Int) (feeDec decimal.Decimal, feeBig *big.Int, gasPrice int64, gasUsed int64, err error) {
	var gasPriceBig, gasTipCap *big.Int
	client := w.MustGet("eth").(*ethclient.Client)

	gasPriceBig, err = client.SuggestGasPrice(ctx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethEstimateGas->SuggestGasPrice", err)
		return decimal.Zero, nil, 0, 0, err
	}

	gasTipCap, err = client.SuggestGasTipCap(ctx)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethEstimateGas->SuggestGasTipCap", err)
		return decimal.Zero, nil, 0, 0, err
	}

	to := ethcommon.HexToAddress(toAddr)
	msg := ethereum.CallMsg{
		From:      ethcommon.HexToAddress(fromAddr),
		To:        &to,
		Gas:       uint64(8500000),
		GasPrice:  gasPriceBig,
		GasFeeCap: gasPriceBig,
		GasTipCap: gasTipCap,
		Value:     value,
	}

	var gasUsedTemp uint64
	gasUsedTemp, err = client.EstimateGas(ctx, msg)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethEstimateGas->EstimateGas", err)
		return decimal.Zero, nil, 0, 0, err
	}

	gasPrice = gasPriceBig.Int64()
	gasUsed = int64(gasUsedTemp)

	feeBig = new(big.Int).Mul(gasPriceBig, big.NewInt(gasUsed))
	feeDec = decimal.NewFromBigInt(feeBig, -18)

	return feeDec, feeBig, gasPrice, gasUsed, nil
}

func ethBachSendCoin(w *batch.Work, sendCoinInfo *ethsdkbmlcommon.SendCoinInfo, value *big.Int, gasPrice, gasLimit int64) (trsnId string, err error) {
	client := w.MustGet("eth").(*ethclient.Client)

	commonTxData, errMsg := ethsdkutility.GetCommonTxData(sendCoinInfo.Path, sendCoinInfo.Bucket, sendCoinInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return "", errors.New(errMsg)
	}

	txData := ethsdkbmlcommon.TxData{
		CommonTxData: commonTxData,
		Client:       client,
		ToAddr:       sendCoinInfo.To,
		FromAddr:     sendCoinInfo.Account,
		Input:        make([]byte, 0),
		Value:        value,
	}

	var trsn *ethtypes.Transaction
	trsn, errMsg = ethsdkutility.SendNewTx(txData, gasPrice, gasLimit)
	if strings.Compare(errMsg, "") == 0 {
		return trsn.Hash().Hex()[2:], err
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "ethBachSendCoin->SendNewTx", errMsg)
		return "", errors.New(errMsg)
	}
}

/*
func ethSendApproveReq(w *batch.Work, execTxInfo *ethsdkbmlcommon.ExecTxInfo, bizWltAddr, smctrtCd string, gasPrice, gasLimit int64) (trsnId string, err error) {
	client := w.MustGet("eth").(*ethclient.Client)

	var errMsg string
	var trsn *types.Transaction
	if strings.Compare(smctrtCd, smctrtCdERC20) == 0 {
		execTxInfo.FuncName = "approve"
		trsn, errMsg = ethsdkservice.ExecNewTxWithFixedFee(*execTxInfo, client, gasPrice, gasLimit, common.HexToAddress(bizWltAddr), new(big.Int).SetBytes(maxUint256Buf))
	} else { // erc721, erc1155(nft, staking, union, ...)
		execTxInfo.FuncName = "setApprovalForAll"
		trsn, errMsg = ethsdkservice.ExecNewTxWithFixedFee(*execTxInfo, client, gasPrice, gasLimit, common.HexToAddress(bizWltAddr), true)
	}

	if strings.Compare(errMsg, "") == 0 {
		return trsn.Hash().Hex()[2:], nil
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "ethSendApproveReq->ExecNewTx", errMsg)
		return "", errors.New(errMsg)
	}
}

func ethBachTransferFrom(w *batch.Work, execTxInfo *ethsdkbmlcommon.ExecTxInfo, mmbWltAddr, bizWltAddr, smctrtCd string, coinTknQnt *big.Int, nftTknId int64) (trsnId string, err error) {
	client := w.MustGet("eth").(*ethclient.Client)

	var trsn *types.Transaction
	var errMsg string
	if strings.Compare(smctrtCd, smctrtCdERC20) == 0 {
		execTxInfo.FuncName = "transferFrom"
		tknQnt := coinTknQnt
		trsn, errMsg = ethsdkservice.ExecNewTx(*execTxInfo, client, common.HexToAddress(mmbWltAddr), common.HexToAddress(bizWltAddr), tknQnt)
	} else { // erc721, erc1155(nft, staking, union, ...)
		execTxInfo.FuncName = "safeTransferFrom"
		trsn, errMsg = ethsdkservice.ExecNewTx(*execTxInfo, client, common.HexToAddress(mmbWltAddr), common.HexToAddress(bizWltAddr), big.NewInt(nftTknId), big.NewInt(1), []byte{})
	}

	if strings.Compare(errMsg, "") == 0 {
		return trsn.Hash().Hex()[2:], nil
	} else {
		utility.PrintLog(bcncommon.SystemLogError, "ethBachTransferFrom->ExecNewTx", errMsg)
		return "", errors.New(errMsg)
	}
}
*/

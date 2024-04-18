package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	ethsdkbmlcommon "bcapi/lib/ethereumsdk/bizmodels/common"
	"bcapi/lib/ethereumsdk/ethsdkutility"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/gochain/web3"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum"
	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

const ethJobLauncherPeriod = 2 * time.Second
const ethJobLauncherCyc4Redis = 12
const ethJobLauncherMaxRoutineNum = 8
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
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthJobLauncher", "PANIC...", r)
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
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "setWork4EthJobLauncher", "Found", len(trackingKeys), "redis key(s) to recover")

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
						smctrtNo:   jobCtx.SmctrtNo,
						smctrtCd:   jobCtx.SmctrtCd,
						coinTknCd:  jobCtx.CoinTknCd,
						trsnKindCd: jobCtx.TrsnKindCd,
						coinTknQnt: jobCtx.CoinTknQnt,
						nftTknId:   jobCtx.NftTknId,
						execJobCd:  jobCtx.ExecJobCd,
						procTrsnId: jobCtx.ProcTrsnId,
						gasPrice:   jobCtx.GasPrice,
						gasUsed:    jobCtx.GasUsed,
						state:      jobCtx.State,
						nextTm:     firstTm,
						isWorking:  false,
					}

					workCtx.jobList = append(workCtx.jobList, &newJob)
					utility.PrintLog(nil, bcncommon.SystemLogTrace, "setWork4EthJobLauncher", "recovering... loaded previous tracking job key: "+newJob.key)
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
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4EthJobLauncher->NewPeriodicWork", err)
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
				for idx := 0; idx < len(argList); idx++ {
					argList[idx].(*jobItem).isWorking = false
				}
				argList = nil
			}

			utility.PrintLog(nil, bcncommon.SystemLogError, "ethJobLauncherListFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	if availNum <= 0 {
		utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethJobLauncherListFunc", "availNum is zero... BC-Node or DB is abnormal? Or, network is slow?")
		return nil, nil
	}

	argList = make([]interface{}, 0, availNum) // max arguments num should be equal or less than with availNum
	now := time.Now()

	workCtx.mu.Lock()
	for idx := 0; idx < len(workCtx.jobList) && len(argList) < availNum; idx++ {
		item := workCtx.jobList[idx].(*jobItem)
		if item.isWorking == false && item.nextTm.Before(now) {
			item.isWorking = true
			argList = append(argList, workCtx.jobList[idx])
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
					utility.PrintLog(nil, bcncommon.SystemLogWarn, "ethJobLauncherListFunc", "System is slow or too many transaction occurred. redis key num:", len(keys))
				}

				var jobCtx jobItemCtx
				for _, key := range keys {
					if rErr = rClient.GetKey(key, &jobCtx); rErr == nil {

						workCtx.mu.Lock()
						exist, _ := findMmbWltAddr(jobCtx.MmbWltAddr, workCtx.jobList)
						workCtx.mu.Unlock()
						if exist {
							continue
						}

						if testMode == testModeFull {
							if rErr = rClient.Rename(key, bachTrackingRedisKeyPrefix+key); rErr == nil {
								newJob := jobItem{
									key:        key,
									trsnId:     key[ethBachRedisKeyPrefixLen:],
									blkchnDvCd: blkchnDvCdEth,
									bachJobNm:  jobCtx.BachJobNm,
									gathday:    jobCtx.Gathday,
									mmbWltAddr: jobCtx.MmbWltAddr,
									bizWltAddr: jobCtx.BizWltAddr,
									smctrtAddr: jobCtx.SmctrtAddr,
									smctrtNo:   jobCtx.SmctrtNo,
									smctrtCd:   jobCtx.SmctrtCd,
									coinTknCd:  jobCtx.CoinTknCd,
									trsnKindCd: jobCtx.TrsnKindCd,
									coinTknQnt: jobCtx.CoinTknQnt,
									nftTknId:   jobCtx.NftTknId,
									execJobCd:  jobCtx.ExecJobCd,
									procTrsnId: jobCtx.ProcTrsnId,
									gasPrice:   jobCtx.GasPrice,
									gasUsed:    jobCtx.GasUsed,
									state:      jobCtx.State,
									nextTm:     now,
									isWorking:  true,
								}

								if newJob.state != jobStateTrack {
									newJob.state = jobStateRun
								}

								workCtx.mu.Lock()
								workCtx.jobList = append(workCtx.jobList, &newJob)
								workCtx.mu.Unlock()

								argList = append(argList, &newJob)
								if len(argList) >= availNum {
									break
								}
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
		workCtx.mu.Lock()
		if done {
			exist, idx := findMmbWltAddr(arg.(*jobItem).mmbWltAddr, workCtx.jobList)
			if exist {
				workCtx.jobList = append(workCtx.jobList[0:idx], workCtx.jobList[idx+1:]...)
			} else {
				arg.(*jobItem).isWorking = false
				utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "ethJobLauncherPeriodicFunc", "FAILED to find jobItem from the jobList")
				utility.PrintLog(nil, bcncommon.SystemLogFatal, "ethJobLauncherPeriodicFunc", "FAILED to find jobItem from the jobList")
			}
		} else {
			arg.(*jobItem).isWorking = false
		}
		workCtx.mu.Unlock()

		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "ethJobLauncherPeriodicFunc", "PANIC...", r)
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
			utility.PrintLog(nil, bcncommon.SystemLogError, "ethJobLauncherPeriodicFunc", "[FATAL] Unknown batch job name:"+job.bachJobNm+"... deleting redis key")

			job.execJobCd = bachExecJobCdClearOnError
			job.state = jobStateClear
		}
	}

	if job.state == jobStateTrack && job.trialCnt >= ethTrialMax4NotFound {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethTrialMax4NotFound", "Have failed to find this trsnId for about an hour. Deleting redis key:"+job.key, "err", err.Error())
		if err == web3.NotFoundErr || err == ethereum.NotFound {
			job.state = jobStateRun
			job.trialCnt = 0
		} else {
			job.execJobCd = bachExecJobCdClearOnError
			job.state = jobStateClear
		}
	} else if job.trialCnt >= ethTrialMax {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethJobLauncherPeriodicFunc", "This transaction have been in pending status for about a day. Deleting redis key:"+job.key)
		job.execJobCd = bachExecJobCdClearOnError
		job.state = jobStateClear
	} else if job.txErrCnt >= ethJobLauncherMaxTxErrNum {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethJobLauncherPeriodicFunc", "Failed to handle this transaction. (multiple failures on BC node). Deleting redis key:"+job.key)
		job.execJobCd = bachExecJobCdClearOnError
		job.state = jobStateClear
	}

	if job.state == jobStateClear {
		if strings.Compare(job.execJobCd, bachExecJobCdClear) == 0 {
			err = delRedisKey(bachTrackingRedisKeyPrefix + job.key)
		} else { // bachExecJobCdClearOnError
			err = renameRedisKey(bachTrackingRedisKeyPrefix+job.key, bachFailedRedisKeyPrefix+job.key)
		}

		if err == nil {
			done = true
			return nil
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

func ethEstimateGas(w *batch.Work, ctx context.Context, fromAddr, toAddr string, value *big.Int, data []byte) (gasPrice *big.Int, gasUsed uint64, err error) {
	client := w.MustGet("eth").(*ethclient.Client)

	gasPrice, err = client.SuggestGasPrice(ctx)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethEstimateGas->SuggestGasPrice", err)
		return nil, 0, err
	}

	to := ethcommon.HexToAddress(toAddr)
	msg := ethereum.CallMsg{
		From:  ethcommon.HexToAddress(fromAddr),
		To:    &to,
		Value: value,
		Data:  data,
	}

	gasUsed, err = client.EstimateGas(ctx, msg)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethEstimateGas->EstimateGas", err)
		return nil, 0, err
	}

	return gasPrice, gasUsed, nil
}

func ethSendCallMsg(client *ethclient.Client, ctx context.Context, smctrtAddrStr string, input []byte) (ret []byte, err error) {
	if client == nil {
		return nil, errors.New("client is nil")
	}

	if ctx == nil {
		ctx = context.TODO()
	}

	toAddr := ethcommon.HexToAddress(smctrtAddrStr)
	callMsg := ethereum.CallMsg{
		From:  ethcommon.Address{},
		To:    &toAddr,
		Value: big.NewInt(0),
		Data:  input,
	}

	return client.CallContract(ctx, callMsg, nil)
}

func ethBachSendCoin(w *batch.Work, sendCoinInfo *ethsdkbmlcommon.SendCoinInfo, value *big.Int, gasPrice, gasLimit int64) (trsnId string, err error) {

	if testMode != testModeFull {
		return "", nil
	}

	client := w.MustGet("eth").(*ethclient.Client)

	commonTxData, errMsg := ethsdkutility.GetCommonTxData(sendCoinInfo.Path, sendCoinInfo.Bucket, sendCoinInfo.Password, client)
	if strings.Compare(errMsg, "") != 0 {
		return "", errors.New(errMsg)
	}

	txData := ethsdkbmlcommon.TxData{
		CommonTxData: commonTxData,
		Client:       client,
		FromAddr:     sendCoinInfo.Account,
		ToAddr:       sendCoinInfo.To,
		Value:        value,
		Input:        make([]byte, 0),
	}

	var trsn *types.Transaction
	trsn, errMsg = ethsdkutility.SendNewTx(txData, gasPrice, gasLimit)
	if strings.Compare(errMsg, "") == 0 {
		return trsn.Hash().Hex()[2:], err
	} else {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethBachSendCoin->SendNewTx", errMsg)
		return "", errors.New(errMsg)
	}
}

func ethSendTxReq(w *batch.Work, fromAddr, smctrtAddr string, input []byte, path string, bucket int, password string, gasPrice, gasLimit int64) (trsnId string, err error) {

	if testMode != testModeFull {
		return "", nil
	}

	client := w.MustGet("eth").(*ethclient.Client)

	commonTxData, errMsg := ethsdkutility.GetCommonTxData(path, bucket, password, client)
	if strings.Compare(errMsg, "") != 0 {
		return "", errors.New(errMsg)
	}

	txData := ethsdkbmlcommon.TxData{
		CommonTxData: commonTxData,
		Client:       client,
		FromAddr:     fromAddr,
		ToAddr:       smctrtAddr,
		Value:        big.NewInt(0),
		Input:        input,
	}

	var trsn *types.Transaction
	trsn, errMsg = ethsdkutility.SendNewTx(txData, gasPrice, gasLimit)
	if strings.Compare(errMsg, "") == 0 {
		return trsn.Hash().Hex()[2:], err
	} else {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ethSendTxReq->SendNewTx", errMsg)
		return "", errors.New(errMsg)
	}
}

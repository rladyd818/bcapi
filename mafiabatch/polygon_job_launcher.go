package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/gochain/v3/common/hexutil"
	"github.com/gochain/web3"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gochain/gochain/v3/rpc"
)

const polygonJobLauncherPeriod = 3 * time.Second
const polygonJobLauncherCyc4Redis = 3
const polygonJobLauncherMaxQueueNum = 128
const polygonJobLauncherMaxRoutineNum = 4
const polygonJobLauncherMaxTxErrNum = 3

const polygonBachRedisKeyPrefix = "Bach_P0x"
const polygonBachRedisKeyPrefixLen = len(polygonBachRedisKeyPrefix)

type polygonJobLauncherCtx struct {
	jobList   []interface{}
	mu        sync.Mutex
	cycCnt    uint
	cumErrNum uint
}

func setWork4PolygonJobLauncher(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	_ = bachExecCd
	_ = workArg

	defer func() {
		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4PolygonJobLauncher", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	workCtx := polygonJobLauncherCtx{jobList: make([]interface{}, 0, polygonJobLauncherMaxQueueNum)}

	rClient := utility.RedisInit()
	if rClient == nil {
		return nil, errors.New("failed to initialize redis")
	}
	defer rClient.Close()

	// recovery from unexpected stop/crash (if happened) - load tracking status keys
	trackingKeys, err := rClient.Keys(bachTrackingRedisKeyPrefix + polygonBachRedisKeyPrefix + "*") // adding * as wildcard
	if err == nil {
		if len(trackingKeys) > 0 {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "setWork4PolygonJobLauncher", "Found", len(trackingKeys), "redis key(s) to recover")

			firstTm := time.Now().Add(polygonRetryTime1)
			var jobCtx jobItemCtx
			for _, trackingKey := range trackingKeys {
				err = rClient.GetKey(trackingKey, &jobCtx)
				if err == nil {
					newJob := jobItem{
						key:        trackingKey[bachTrackingRedisKeyPrefixLen:],
						trsnId:     trackingKey[bachTrackingRedisKeyPrefixLen+polygonBachRedisKeyPrefixLen:],
						blkchnDvCd: blkchnDvCdPolygon,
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
					utility.PrintLog(nil, bcncommon.SystemLogTrace, "setWork4PolygonJobLauncher", "recovering... loaded previous tracking job key: "+newJob.key)
				} else {
					return nil, err
				}
			}
		}
	} else {
		return nil, err
	}

	w, err = b.NewPeriodicWork(polygonJobLauncherPeriod, polygonJobLauncherPeriodicFunc, polygonJobLauncherListFunc, polygonJobLauncherMaxRoutineNum, workName, true)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4PolygonJobLauncher->NewPeriodicWork", err)
		return nil, err
	}

	w.SetArg(&workCtx)

	return w, nil
}

func polygonJobLauncherListFunc(w *batch.Work, availNum int) (argList []interface{}, err error) {
	workCtx := w.GetArg().(*polygonJobLauncherCtx)

	defer func() {
		if r := recover(); r != nil {
			if len(argList) > 0 {
				for idx := 0; idx < len(argList); idx++ {
					argList[idx].(*jobItem).isWorking = false
				}
				argList = nil
			}

			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonJobLauncherListFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	now := time.Now()

	if workCtx.cycCnt <= 0 {
		workCtx.cycCnt = polygonJobLauncherCyc4Redis - 1

		if len(workCtx.jobList) < polygonJobLauncherMaxQueueNum { // if there is some room for new jobItems from redis
			rClient := utility.RedisInit()
			if rClient != nil {
				defer rClient.Close()

				keys, rErr := rClient.Keys(polygonBachRedisKeyPrefix + "*") // adding * as wildcard
				if rErr == nil {
					var jobCtx jobItemCtx
					for _, key := range keys {
						if rErr = rClient.GetKey(key, &jobCtx); rErr == nil {
							workCtx.mu.Lock()
							exist, _ := findMmbWltAddr(jobCtx.MmbWltAddr, workCtx.jobList)
							workCtx.mu.Unlock()
							if exist {
								continue
							}

							if rErr = rClient.Rename(key, bachTrackingRedisKeyPrefix+key); rErr == nil {
								newJob := jobItem{
									key:        key,
									trsnId:     key[polygonBachRedisKeyPrefixLen:],
									blkchnDvCd: blkchnDvCdPolygon,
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
									isWorking:  false,
								}

								if newJob.state != jobStateTrack {
									newJob.state = jobStateRun
								}

								workCtx.mu.Lock()
								workCtx.jobList = append(workCtx.jobList, &newJob)
								workCtx.mu.Unlock()

								if len(workCtx.jobList) >= polygonJobLauncherMaxQueueNum {
									break
								}
							} else {
								utility.PrintLog(nil, bcncommon.SystemLogError, "polygonJobLauncherListFunc", "failed to call rename function", rErr)
							}
						} else {
							utility.PrintLog(nil, bcncommon.SystemLogError, "polygonJobLauncherListFunc", "failed to call getKey function", rErr)
						}
					}
				} else {
					utility.PrintLog(nil, bcncommon.SystemLogError, "polygonJobLauncherListFunc", "failed to call keys function", rErr)
				}
			} else {
				utility.PrintLog(nil, bcncommon.SystemLogError, "polygonJobLauncherListFunc", "failed to init redis")
			}
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "polygonJobLauncherListFunc", "job queue is full... BC-Node or DB is abnormal? Or, network is slow?")
		}
	} else {
		workCtx.cycCnt--
	}

	if availNum <= 0 {
		return nil, nil
	}

	argList = make([]interface{}, 0, availNum) // max arguments num should be equal or less than with availNum

	workCtx.mu.Lock()
	for idx := 0; idx < len(workCtx.jobList) && len(argList) < availNum; idx++ {
		item := workCtx.jobList[idx].(*jobItem)
		if item.isWorking == false && !item.nextTm.After(now) {
			item.isWorking = true
			argList = append(argList, workCtx.jobList[idx])
		}
	}
	workCtx.mu.Unlock()

	return argList, err
}

func polygonJobLauncherPeriodicFunc(w *batch.Work, ctx context.Context, arg interface{}) (err error) {
	workCtx := w.GetArg().(*polygonJobLauncherCtx)
	done := false

	defer func() {
		workCtx.mu.Lock()
		if done {
			exist, idx := findMmbWltAddr(arg.(*jobItem).mmbWltAddr, workCtx.jobList)
			if exist {
				workCtx.jobList = append(workCtx.jobList[0:idx], workCtx.jobList[idx+1:]...)
			} else {
				arg.(*jobItem).isWorking = false
				utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "polygonJobLauncherPeriodicFunc", "FAILED to find jobItem from the jobList")
				utility.PrintLog(nil, bcncommon.SystemLogFatal, "polygonJobLauncherPeriodicFunc", "FAILED to find jobItem from the jobList")
			}
		} else {
			arg.(*jobItem).isWorking = false
		}
		workCtx.mu.Unlock()

		if r := recover(); r != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonJobLauncherPeriodicFunc", "PANIC...", r)
			err = errors.New("panic recovered")
		}
	}()

	job := arg.(*jobItem)

	if job.trialCnt < polygonTrialMax {
		job.trialCnt++
	}

	if job.state != jobStateClear {
		switch job.bachJobNm {
		case jobBachBlkGathTrsn:
			err = handleBachGathTrsnJob(w, ctx, job)

		default:
			// need admin alarm
			utility.PrintLog(nil, bcncommon.SystemLogError, "polygonJobLauncherPeriodicFunc", "[FATAL] Unknown batch job name:"+job.bachJobNm+"... deleting redis key")

			job.execJobCd = bachExecJobCdClearOnError
			job.state = jobStateClear
		}
	}

	if job.state == jobStateTrack && job.trialCnt >= polygonTrialMax4NotFound {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "polygonJobLauncherPeriodicFunc", "Have failed to find this trsnId for about an hour. Deleting redis key:"+job.key)
		job.execJobCd = bachExecJobCdClearOnError
		job.state = jobStateClear
	} else if job.trialCnt >= polygonTrialMax {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "polygonJobLauncherPeriodicFunc", "This transaction have been in pending status for about a day. Deleting redis key:"+job.key)
		job.execJobCd = bachExecJobCdClearOnError
		job.state = jobStateClear
	} else if job.txErrCnt >= polygonJobLauncherMaxTxErrNum {
		// need admin alarm
		utility.PrintLog(nil, bcncommon.SystemLogError, "polygonJobLauncherPeriodicFunc", "Failed to handle this transaction. (multiple failures on BC node). Deleting redis key:"+job.key)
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

	if job.trialCnt < polygonTrialMax1 {
		job.nextTm = job.nextTm.Add(polygonRetryTime1)
	} else if job.trialCnt < polygonTrialMax2 {
		job.nextTm = job.nextTm.Add(polygonRetryTime2)
	} else if job.trialCnt < polygonTrialMax3 {
		job.nextTm = job.nextTm.Add(polygonRetryTime3)
	} else {
		job.nextTm = job.nextTm.Add(polygonRetryTime4)
	}

	return err
}

func polygonEstimateGas(client *rpc.Client, url string, ctx context.Context, fromAddr, toAddr string, value *big.Int, data []byte) (gasPrice *big.Int, gasUsed uint64, err error) {
	if client == nil {
		if url == "" {
			return nil, 0, errors.New("wrong args in polygonEstimateGas")
		}

		if client, err = rpc.Dial(url); err != nil {
			return nil, 0, err
		}
	}

	gasPrice, err = web3.NewClient(client).GetGasPrice(ctx)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "polygonEstimateGas->GetGasPrice", err)
		return nil, 0, err
	}

	msg := map[string]interface{}{
		"From":  common.HexToAddress(fromAddr),
		"To":    common.HexToAddress(toAddr),
		"Value": hexutil.EncodeBig(value),
		"Data":  hexutil.Encode(data),
	}

	var ret string
	err = client.CallContext(ctx, &ret, "eth_estimateGas", msg)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "polygonEstimateGas->CallContext", err)
		return nil, 0, err
	}

	gasUsed, err = strconv.ParseUint(ret, 0, 64)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "polygonEstimateGas->ParseUint", err)
		return nil, 0, err
	}

	return gasPrice, gasUsed, nil
}

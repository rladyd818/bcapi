package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"encoding/hex"
	"errors"
	"gorm.io/gorm"
	"strings"
	"sync"
	"time"
)

const accountSyncPeriod = 10 * time.Second
const contractSyncPeriod = 10 * time.Minute

const blkchnAddrLen = 20
const zeroString = "0000000000000000000000000000000000000000" // len = blkchnAddrLen*2

type blkchnAddr [20]byte
type smctrtInfo struct {
	smctrtRegId string
	smctrtCd    string
}

var ethAccountList map[blkchnAddr]string
var ethMutex sync.RWMutex

var klaytnAccountList map[blkchnAddr]string
var klaytnMutex sync.RWMutex

var klaytnSmctrtList map[blkchnAddr]smctrtInfo
var klaytnSmctrtMutex sync.RWMutex

type accountWorkCtx struct {
	lastSyncTime       time.Time
	lastSmctrtSyncTime time.Time
}

func setWork4AccountSync(b *batch.Batch, tag string) (*batch.Work, error) {
	db := b.MustGet("db").(*gorm.DB)

	arg := accountWorkCtx{}

	ethAccountList = make(map[blkchnAddr]string)

	klaytnAccountList = make(map[blkchnAddr]string)
	klaytnSmctrtList = make(map[blkchnAddr]smctrtInfo)

	// get current time
	curdt, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync->GetSrvrTime", errMsg)
		return nil, errors.New(errMsg)
	}

	// get wallet address (member account) list
	limit := 100
	for offset := 0; true; offset += limit {
		var wltList []dbmlmafiawlt.MmbWlt
		d := db.Model(&dbmlmafiawlt.MmbWlt{})
		d = d.Select("mmb_reg_id, wlt_addr, blkchn_dv_cd, wlt_st_cd, moddt")
		d = d.Where("(blkchn_dv_cd = ? AND coin_tkn_cd = ?) OR (blkchn_dv_cd = ? AND coin_tkn_cd = ?)", blkchnDvCdEth, coinTknCdEth, blkchnDvCdKlaytn, coinTknCdKlaytn)
		d = d.Where("regdt < ?", curdt)
		d = d.Order("regdt ASC").Offset(offset).Limit(limit)
		tx := d.Find(&wltList)
		if tx.Error != nil {
			utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync->Find", "Failed to find wltAddr", tx.Error)
			return nil, tx.Error
		}

		for idx := 0; idx < len(wltList); idx++ {
			if strings.Compare(wltList[idx].WltStCd, "WL00100001") == 0 {
				if wltList[idx].Moddt.Valid == false || wltList[idx].Moddt.Time.Before(curdt) {
					insertAccount(wltList[idx].WltAddr, wltList[idx].BlkchnDvCd, wltList[idx].MmbRegId)
				}
			}
		}

		if len(wltList) < limit {
			break
		}
	}

	// get smart contract list
	var smctrtList []dbmlmafianft.SmctrtInfo
	d := db.Model(&dbmlmafianft.SmctrtInfo{})
	d = d.Select("smctrt_reg_id, smctrt_addr, blkchn_dv_cd, smctrt_cd")
	d = d.Where("smctrt_st_cd = \"BC00400001\"")
	d = d.Where("regdt < ? OR moddt < ?", curdt, curdt)
	tx := d.Find(&smctrtList)
	if tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync->Find", "Failed to find smart contract", tx.Error)
		return nil, tx.Error
	}

	for idx := 0; idx < len(smctrtList); idx++ {
		insertSmctrt(smctrtList[idx].SmctrtRegId, smctrtList[idx].SmctrtAddr, smctrtList[idx].BlkchnDvCd, smctrtList[idx].SmctrtCd)
	}

	w, err := b.NewPeriodicWork(accountSyncPeriod, accountSyncFunc, nil, 1, tag, true)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync->NewPeriodicWork", err)
		return nil, err
	}

	arg.lastSyncTime = curdt
	arg.lastSmctrtSyncTime = curdt
	w.SetArg(&arg)

	return w, nil
}

func accountSyncFunc(w *batch.Work, ctx context.Context, arg interface{}) error {
	if arg != nil || ctx == nil {
		utility.PrintLog(bcncommon.SystemLogError, "accountSyncFunc", "Something went WRONG! arg parameter should be nil since this batch.work doesn't have listFunc.")
	}

	workCtx := w.GetArg().(*accountWorkCtx)
	db := w.MustGet("db").(*gorm.DB)

	// query current time
	curdt, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync->GetSrvrTime", errMsg)
		return errors.New(errMsg)
	}

	// get member account list
	d := db.Select("mmb_reg_id, wlt_addr, blkchn_dv_cd, wlt_st_cd")
	d = d.Table("mmb_wlt")
	d = d.Where("(blkchn_dv_cd = ? AND coin_tkn_cd = ?) OR (blkchn_dv_cd = ? AND coin_tkn_cd = ?)", blkchnDvCdEth, coinTknCdEth, blkchnDvCdKlaytn, coinTknCdKlaytn)
	//d = d.Where("blkchn_dv_cd = ? AND coin_tkn_cd = ?", blkchn_Klaytn, coinTkn_Klaytn)
	d = d.Where("(? <= regdt AND regdt < ?) OR (? <= moddt AND moddt < ?)", workCtx.lastSyncTime, curdt, workCtx.lastSyncTime, curdt)
	rows, err := d.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "accountSyncFunc", "db.Rows", err)
		return err
	}

	var wltAddr, blkchnDvCd, mmbRegId, wltStCd string
	for rows.Next() {
		err = rows.Scan(&mmbRegId, &wltAddr, &blkchnDvCd, &wltStCd)
		updateAccount(wltAddr, blkchnDvCd, mmbRegId, wltStCd)
	}

	// get smart contract list
	if curdt.After(workCtx.lastSmctrtSyncTime.Add(contractSyncPeriod)) {
		d = db.Select("smctrt_reg_id, smctrt_addr, blkchn_dv_cd, smctrt_cd, smctrt_st_cd")
		d = d.Table("smctrt_info")
		d = d.Where("(? <= regdt AND regdt < ?) OR (? <= moddt AND moddt < ?)", workCtx.lastSmctrtSyncTime, curdt, workCtx.lastSmctrtSyncTime, curdt)
		rows, err = d.Rows()
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync", "db.Rows", err)
			return err
		}

		var smctrtRegId, smctrtAddr, smctrtCd, smctrtStCd string
		for rows.Next() {
			err = rows.Scan(&smctrtRegId, &smctrtAddr, &blkchnDvCd, &smctrtCd, &smctrtStCd)
			updateSmctrt(smctrtRegId, smctrtAddr, blkchnDvCd, smctrtCd, smctrtStCd)
		}

		workCtx.lastSmctrtSyncTime = curdt
	}

	workCtx.lastSyncTime = curdt

	return nil
}

func stringToAddress(hexAddr *blkchnAddr, s string) error {
	s = strings.ToLower(s)
	if len(s) > 2 && s[0:2] == "0x" {
		s = s[2:]
	}

	if len(s) > blkchnAddrLen*2 {
		return errors.New("too long address")
	}

	if len(s) < blkchnAddrLen*2 {
		s = zeroString[:blkchnAddrLen*2-len(s)] + s
	}

	//size := len(addr)
	//p := uintptr(unsafe.Pointer(&addr))
	//
	//var sliceAddr []byte
	//sh := (*reflect.SliceHeader)(unsafe.Pointer(&sliceAddr))
	//sh.Data = p
	//sh.Len = size
	//sh.Cap = size

	sliceAddr := make([]byte, blkchnAddrLen)
	decLen, err := hex.Decode(sliceAddr, []byte(s))
	if err != nil {
		return err
	}

	if decLen != blkchnAddrLen {
		return errors.New("wrong decoded length (unknown symbol?)")
	}

	for idx := 0; idx < blkchnAddrLen; idx++ {
		hexAddr[idx] = sliceAddr[idx]
	}

	return nil
}

func insertAccount(wltAddr, blkchnDvCd, mmbRegId string) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, wltAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "insertAccount", "Wrong \"wltAddr\":"+wltAddr)
		return
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		klaytnMutex.Lock()
		if val, exist := klaytnAccountList[hexAddr]; exist {
			if val == mmbRegId {
				// same value... ignore it
			} else {
				utility.PrintLog(bcncommon.SystemLogWarn, "insertAccount", "duplicate klaytn account info:0x"+wltAddr)
			}
		}
		klaytnAccountList[hexAddr] = mmbRegId
		klaytnMutex.Unlock()

		utility.PrintLog(bcncommon.SystemLogInfo, "insertAccount", "added new klaytn account:0x"+wltAddr)

	case blkchnDvCdEth:
		ethMutex.Lock()
		if val, exist := ethAccountList[hexAddr]; exist {
			if val == mmbRegId {
				// same value... ignore it
			} else {
				utility.PrintLog(bcncommon.SystemLogWarn, "insertAccount", "duplicate eth account info:0x"+wltAddr)
			}
		}
		ethAccountList[hexAddr] = mmbRegId
		ethMutex.Unlock()

		utility.PrintLog(bcncommon.SystemLogInfo, "insertAccount", "added new eth account:0x"+wltAddr)

	default:
		utility.PrintLog(bcncommon.SystemLogError, "insertAccount", "Unknown blockchain code:", blkchnDvCd)
	}
}

func updateAccount(wltAddr, blkchnDvCd, mmbRegId, wltStCd string) {
	if wltStCd != "WL00100001" { // if it's not "using" status
		removeAccount(wltAddr, blkchnDvCd)
		return
	}

	// currently, no policy to update any specific info... just insert modified account info and ignore duplicate warning
	insertAccount(wltAddr, blkchnDvCd, mmbRegId)
}

func removeAccount(wltAddr, blkchnDvCd string) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, wltAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "removeAccount", "Wrong \"wltAddr\":"+wltAddr)
		return
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		klaytnMutex.Lock()
		delete(klaytnAccountList, hexAddr)
		klaytnMutex.Unlock()

		utility.PrintLog(bcncommon.SystemLogError, "removeAccount", "Removed klaytn account:"+wltAddr)

	case blkchnDvCdEth:
		ethMutex.Lock()
		delete(ethAccountList, hexAddr)
		ethMutex.Unlock()

		utility.PrintLog(bcncommon.SystemLogError, "removeAccount", "Removed eth account:"+wltAddr)

	default:
		utility.PrintLog(bcncommon.SystemLogError, "removeAccount", "Unknown blockchain code:", blkchnDvCd)
	}
}

func haveEthAccount(account *blkchnAddr) (result bool, mmbRegId string) {
	ethMutex.RLock()
	defer ethMutex.RUnlock()

	if val, exist := ethAccountList[*account]; exist {
		return true, val
	} else {
		return false, ""
	}
}

func haveKlaytnAccount(account *blkchnAddr) (result bool, mmbRegId string) {
	klaytnMutex.RLock()
	defer klaytnMutex.RUnlock()

	if val, exist := klaytnAccountList[*account]; exist {
		return true, val
	} else {
		return false, ""
	}
}

func insertSmctrt(smctrtRegId, smctrtAddr, blkchnDvCd, smctrtCd string) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "insertSmctrt", "Wrong \"smctrtAddr\":"+smctrtAddr)
		return
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		klaytnSmctrtMutex.Lock()
		if val, exist := klaytnSmctrtList[hexAddr]; exist {
			if val.smctrtCd == smctrtCd {
				// same value... ignore it
			} else {
				utility.PrintLog(bcncommon.SystemLogWarn, "insertSmctrt", "duplicate klaytn smart contract info:0x"+smctrtAddr)
			}
		}
		klaytnSmctrtList[hexAddr] = smctrtInfo{smctrtRegId, smctrtCd}
		klaytnSmctrtMutex.Unlock()

		utility.PrintLog(bcncommon.SystemLogInfo, "insertSmctrt", "added new klaytn smart contract:0x"+smctrtAddr)

	default:
		utility.PrintLog(bcncommon.SystemLogError, "insertSmctrt", "Unknown blockchain code:", blkchnDvCd)
	}
}

func updateSmctrt(smctrtRegId, smctrtAddr, blkchnDvCd, smctrtCd, smctrtStCd string) {
	if smctrtStCd != "BC00400001" { // if it's not "using" status
		removeSmctrt(smctrtAddr, blkchnDvCd)
		return
	}

	// currently, no policy to update any specific info... just insert modified smart contract info and ignore duplicate warning
	insertSmctrt(smctrtRegId, smctrtAddr, blkchnDvCd, smctrtCd)
}

func removeSmctrt(smctrtAddr, blkchnDvCd string) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "removeSmctrt", "Wrong \"smctrtAddr\":"+smctrtAddr)
		return
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		klaytnSmctrtMutex.Lock()
		delete(klaytnSmctrtList, hexAddr)
		klaytnSmctrtMutex.Unlock()

		utility.PrintLog(bcncommon.SystemLogError, "removeSmctrt", "Removed klaytn smart contract:"+smctrtAddr)

	default:
		utility.PrintLog(bcncommon.SystemLogError, "removeSmctrt", "Unknown blockchain code:", blkchnDvCd)
	}
}

func haveKlaytnSmctrt(account *blkchnAddr) (result bool, smctrtRegId, smctrtCd string) {
	klaytnSmctrtMutex.RLock()
	defer klaytnSmctrtMutex.RUnlock()

	if val, exist := klaytnSmctrtList[*account]; exist {
		return true, val.smctrtRegId, val.smctrtCd
	} else {
		return false, "", ""
	}
}

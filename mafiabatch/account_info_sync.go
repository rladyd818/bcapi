package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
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

const mmbWltSyncPeriod = 1 * time.Minute
const bizAddrSyncPeriod = 1 * time.Hour
const safeGuardTime = 1 * time.Second

const zeroString = "0000000000000000000000000000000000000000" // len = blkchnAddrLen*2

var ethAccountList = make(map[blkchnAddr]string)
var ethBizAccountList = make(map[blkchnAddr]string)
var ethMutex sync.RWMutex

var klaytnAccountList = make(map[blkchnAddr]string)
var klaytnBizAccountList = make(map[blkchnAddr]string)
var klaytnMutex sync.RWMutex

var ethSmctrtList = make(map[blkchnAddr]smctrtInfo)
var ethSmctrtMutex sync.RWMutex

var klaytnSmctrtList = make(map[blkchnAddr]smctrtInfo)
var klaytnSmctrtMutex sync.RWMutex

type accountWorkCtx struct {
	lastMmbWltSyncTime  time.Time
	lastBizAddrSyncTime time.Time
	blkchnDvCdStr1      string
	blkchnDvCdStr2      string
}

func setWork4AccountSync(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (*batch.Work, error) {
	_ = bachExecCd
	_ = workArg

	var blkchnDvCds []string
	switch utility.GetConfig().SystemRunMode {
	case bcncommon.SystemRunModeMafiaBatch:
		blkchnDvCds = []string{blkchnDvCdKlaytn, blkchnDvCdEth}

	//case bcncommon.SystemRunModeMafiaBatchKlaytn:
	//	blkchnDvCds = []string{blkchnDvCdKlaytn}
	//
	//case bcncommon.SystemRunModeMafiaBatchEth:
	//	blkchnDvCds = []string{blkchnDvCdEth}

	default:
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync", "Unknown 'SystemRunMode'")
		return nil, errors.New("unknown 'SystemRunMode'")
	}

	blkchnDvCdStr1 := ""
	blkchnDvCdStr2 := ""

	for idx, cd := range blkchnDvCds {
		if idx != 0 {
			blkchnDvCdStr1 += " OR "
			blkchnDvCdStr2 += " OR "
		}

		switch cd {
		case blkchnDvCdKlaytn:
			blkchnDvCdStr1 += "(blkchn_dv_cd = '" + blkchnDvCdKlaytn + "' AND coin_tkn_cd = '" + coinTknCdKlaytn + "')"
			blkchnDvCdStr2 += "blkchn_dv_cd = '" + blkchnDvCdKlaytn + "'"

		case blkchnDvCdEth:
			blkchnDvCdStr1 += "(blkchn_dv_cd = '" + blkchnDvCdEth + "' AND coin_tkn_cd = '" + coinTknCdEth + "')"
			blkchnDvCdStr2 += "blkchn_dv_cd = '" + blkchnDvCdEth + "'"

		default:
			utility.PrintLog(nil, bcncommon.SystemLogWarn, "setWork4AccountSync", "unknown blkchnDvCd:", cd)
		}
	}

	db := b.MustGet("db").(*gorm.DB)

	// get current time
	curdt, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync->GetSrvrTime", errMsg)
		return nil, errors.New(errMsg)
	}

	// get member wallet/account list
	limit := 100
	for offset := 0; true; offset += limit {
		var mmbWltList []dbmlmafiawlt.MmbWlt
		dbMmbWlt := db.Model(&dbmlmafiawlt.MmbWlt{})
		dbMmbWlt = dbMmbWlt.Select("mmb_reg_id, wlt_addr, blkchn_dv_cd, wlt_st_cd, moddt")
		dbMmbWlt = dbMmbWlt.Where(blkchnDvCdStr1)
		dbMmbWlt = dbMmbWlt.Where("regdt < ?", curdt)
		dbMmbWlt = dbMmbWlt.Order("regdt ASC").Offset(offset).Limit(limit)
		dbMmbWlt = dbMmbWlt.Find(&mmbWltList)
		if dbMmbWlt.Error != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync->dbMmbWlt", "Failed to find mmbWltAddr", dbMmbWlt.Error)
			return nil, dbMmbWlt.Error
		}

		for idx := 0; idx < len(mmbWltList); idx++ {
			if strings.Compare(mmbWltList[idx].WltStCd, "WL00100001") == 0 {
				if mmbWltList[idx].Moddt.Valid == false || mmbWltList[idx].Moddt.Time.Before(curdt) {
					insertAccount(mmbWltList[idx].WltAddr, mmbWltList[idx].BlkchnDvCd, mmbWltList[idx].MmbRegId, false, false)
				}
			}
		}

		if len(mmbWltList) < limit {
			break
		}
	}

	// get biz wallet/account list
	var bizWltList []dbmlmafiacommon.BizWlt
	dbBizWlt := db.Model(&dbmlmafiacommon.BizWlt{})
	dbBizWlt = dbBizWlt.Select("biz_wlt_reg_id, wlt_addr, blkchn_dv_cd")
	dbBizWlt = dbBizWlt.Where(blkchnDvCdStr2)
	dbBizWlt = dbBizWlt.Where("wlt_st_cd = 'WL00100001' AND (regdt < ? OR moddt < ?)", curdt, curdt)
	dbBizWlt = dbBizWlt.Find(&bizWltList)
	if dbBizWlt.Error != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync->dbBizWlt", "Failed to find bizWltAddr", dbBizWlt.Error)
		return nil, dbBizWlt.Error
	}

	for idx := 0; idx < len(bizWltList); idx++ {
		insertAccount(bizWltList[idx].WltAddr, bizWltList[idx].BlkchnDvCd, bizWltList[idx].BizWltRegId, true, false)
	}

	// get smart contract list
	var smctrtList []dbmlmafianft.SmctrtInfo
	dbSmctrt := db.Model(&dbmlmafianft.SmctrtInfo{})
	dbSmctrt = dbSmctrt.Select("smctrt_reg_id, smctrt_addr, blkchn_dv_cd, smctrt_cd")
	dbSmctrt = dbSmctrt.Where(blkchnDvCdStr2)
	dbSmctrt = dbSmctrt.Where("smctrt_st_cd = 'BC00400001' AND (regdt < ? OR moddt < ?)", curdt, curdt)
	dbSmctrt = dbSmctrt.Find(&smctrtList)
	if dbSmctrt.Error != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync->dbSmctrt", "Failed to find smart contract", dbSmctrt.Error)
		return nil, dbSmctrt.Error
	}

	for idx := 0; idx < len(smctrtList); idx++ {
		insertSmctrt(smctrtList[idx].SmctrtRegId, "", smctrtList[idx].SmctrtAddr, smctrtList[idx].BlkchnDvCd, smctrtList[idx].SmctrtCd, "", false)
	}

	// get cartel smart contract list
	var cartSmctrtList []dbmlmafiacart.CartSmctrtInfo
	dbCartSmctrt := db.Model(&dbmlmafiacart.CartSmctrtInfo{})
	dbCartSmctrt = dbCartSmctrt.Select("cart_reg_id, smctrt_reg_id, smctrt_no, smctrt_addr, blkchn_dv_cd, cart_smctrt_cd")
	dbCartSmctrt = dbCartSmctrt.Where(blkchnDvCdStr2)
	dbCartSmctrt = dbCartSmctrt.Where("smctrt_st_cd = 'BC00400001' AND (regdt < ? OR moddt < ?)", curdt, curdt)
	dbCartSmctrt = dbCartSmctrt.Find(&cartSmctrtList)
	if dbCartSmctrt.Error != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync->dbCartSmctrt", "Failed to find cartel smart contract", dbCartSmctrt.Error)
		return nil, dbCartSmctrt.Error
	}

	for idx := 0; idx < len(cartSmctrtList); idx++ {
		insertSmctrt(cartSmctrtList[idx].SmctrtRegId, cartSmctrtList[idx].SmctrtNo, cartSmctrtList[idx].SmctrtAddr, cartSmctrtList[idx].BlkchnDvCd, cartSmctrtList[idx].CartSmctrtCd, cartSmctrtList[idx].CartRegId, true)
	}

	w, err := b.NewPeriodicWork(mmbWltSyncPeriod, accountSyncFunc, nil, 1, workName, true)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync->NewPeriodicWork", err)
		return nil, err
	}

	arg := accountWorkCtx{curdt, curdt, blkchnDvCdStr1, blkchnDvCdStr2}
	w.SetArg(&arg)

	return w, nil
}

func accountSyncFunc(w *batch.Work, ctx context.Context, arg interface{}) error {
	_ = ctx // don't need ctx here
	_ = arg // don't need arg here

	workCtx := w.GetArg().(*accountWorkCtx)
	db := w.MustGet("db").(*gorm.DB)

	// query current time
	curdt, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(nil, bcncommon.SystemLogError, "accountSyncFunc->GetSrvrTime", errMsg)
		return errors.New(errMsg)
	}

	lastdt := workCtx.lastMmbWltSyncTime.Add(-safeGuardTime)

	// get member wallet/account list
	var mmbWltList []dbmlmafiawlt.MmbWlt
	dbMmbWlt := db.Model(&dbmlmafiawlt.MmbWlt{})
	dbMmbWlt = dbMmbWlt.Select("mmb_reg_id, wlt_addr, blkchn_dv_cd, wlt_st_cd")
	dbMmbWlt = dbMmbWlt.Where("(? <= regdt AND regdt < ?) OR (? <= moddt AND moddt < ? AND wlt_st_cd != 'WL00100001')", lastdt, curdt, lastdt, curdt)
	dbMmbWlt = dbMmbWlt.Where(workCtx.blkchnDvCdStr1)
	dbMmbWlt = dbMmbWlt.Find(&mmbWltList)
	if dbMmbWlt.Error != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "accountSyncFunc->dbMmbWlt", "Failed to find mmbWltAddr", dbMmbWlt.Error)
		return dbMmbWlt.Error
	}

	for idx := 0; idx < len(mmbWltList); idx++ {
		updateAccount(mmbWltList[idx].WltAddr, mmbWltList[idx].BlkchnDvCd, mmbWltList[idx].MmbRegId, mmbWltList[idx].WltStCd, false)
	}

	if curdt.After(workCtx.lastBizAddrSyncTime.Add(bizAddrSyncPeriod)) {
		lastdt = workCtx.lastBizAddrSyncTime.Add(-safeGuardTime)

		// get biz wallet/account list
		var bizWltList []dbmlmafiacommon.BizWlt
		dbBizWlt := db.Model(&dbmlmafiacommon.BizWlt{})
		dbBizWlt = dbBizWlt.Select("biz_wlt_reg_id, wlt_addr, blkchn_dv_cd, wlt_st_cd")
		dbBizWlt = dbBizWlt.Where("(? <= regdt AND regdt < ?) OR (? <= moddt AND moddt < ? AND wlt_st_cd != 'WL00100001')", lastdt, curdt, lastdt, curdt)
		dbBizWlt = dbBizWlt.Where(workCtx.blkchnDvCdStr2)
		dbBizWlt = dbBizWlt.Find(&bizWltList)
		if dbBizWlt.Error != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "accountSyncFunc->dbBizWlt", "Failed to find bizWltAddr", dbBizWlt.Error)
			return dbBizWlt.Error
		}

		for idx := 0; idx < len(bizWltList); idx++ {
			updateAccount(bizWltList[idx].WltAddr, bizWltList[idx].BlkchnDvCd, bizWltList[idx].BizWltRegId, bizWltList[idx].WltStCd, true)
		}

		// get smart contract list
		var smctrtList []dbmlmafianft.SmctrtInfo
		dbSmctrt := db.Model(&dbmlmafianft.SmctrtInfo{})
		dbSmctrt = dbSmctrt.Select("smctrt_reg_id, smctrt_addr, blkchn_dv_cd, smctrt_cd, smctrt_st_cd")
		dbSmctrt = dbSmctrt.Where("(? <= regdt AND regdt < ?) OR (? <= moddt AND moddt < ? AND smctrt_st_cd != 'BC00400001')", lastdt, curdt, lastdt, curdt)
		dbSmctrt = dbSmctrt.Where(workCtx.blkchnDvCdStr2)
		dbSmctrt = dbSmctrt.Find(&smctrtList)
		if dbSmctrt.Error != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "accountSyncFunc->dbSmctrt", "Failed to find smart contract info", dbSmctrt.Error)
			return dbSmctrt.Error
		}

		for idx := 0; idx < len(smctrtList); idx++ {
			updateSmctrt(smctrtList[idx].SmctrtRegId, "", smctrtList[idx].SmctrtAddr, smctrtList[idx].BlkchnDvCd, smctrtList[idx].SmctrtCd, smctrtList[idx].SmctrtStCd, "", false)
		}

		// get smart contract list
		var cartSmctrtList []dbmlmafiacart.CartSmctrtInfo
		dbCartSmctrt := db.Model(&dbmlmafiacart.CartSmctrtInfo{})
		dbCartSmctrt = dbCartSmctrt.Select("cart_reg_id, smctrt_reg_id, smctrt_no, smctrt_addr, blkchn_dv_cd, cart_smctrt_cd, smctrt_st_cd")
		dbCartSmctrt = dbCartSmctrt.Where("(? <= regdt AND regdt < ?) OR (? <= moddt AND moddt < ? AND smctrt_st_cd != 'BC00400001')", lastdt, curdt, lastdt, curdt)
		dbCartSmctrt = dbCartSmctrt.Where(workCtx.blkchnDvCdStr2)
		dbCartSmctrt = dbCartSmctrt.Find(&cartSmctrtList)
		if dbCartSmctrt.Error != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "accountSyncFunc->dbSmctrt", "Failed to find smart contract info", dbCartSmctrt.Error)
			return dbCartSmctrt.Error
		}

		for idx := 0; idx < len(cartSmctrtList); idx++ {
			updateSmctrt(cartSmctrtList[idx].SmctrtRegId, cartSmctrtList[idx].SmctrtNo, cartSmctrtList[idx].SmctrtAddr, cartSmctrtList[idx].BlkchnDvCd, cartSmctrtList[idx].CartSmctrtCd, cartSmctrtList[idx].SmctrtStCd, cartSmctrtList[idx].CartRegId, true)
		}

		workCtx.lastBizAddrSyncTime = curdt
	}

	workCtx.lastMmbWltSyncTime = curdt

	return nil
}

func stringToAddress(hexAddr *blkchnAddr, s string) error {
	if len(s) < 1 {
		return errors.New("no input to convert")
	}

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

func insertAccount(wltAddr, blkchnDvCd, regId string, isBizWlt bool, bLog bool) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, wltAddr)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertAccount", "Wrong wltAddr:"+wltAddr)
		return
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		klaytnMutex.Lock()
		if isBizWlt {
			klaytnBizAccountList[hexAddr] = regId
		} else {
			klaytnAccountList[hexAddr] = regId
		}
		klaytnMutex.Unlock()

		if bLog {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "insertAccount", "added new klaytn account:0x"+wltAddr)
		}

	case blkchnDvCdEth:
		ethMutex.Lock()
		if isBizWlt {
			ethBizAccountList[hexAddr] = regId
		} else {
			ethAccountList[hexAddr] = regId
		}
		ethMutex.Unlock()

		if bLog {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "insertAccount", "added new eth account:0x"+wltAddr)
		}

	default:
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertAccount", "Unknown blockchain code:", blkchnDvCd)
	}
}

func updateAccount(wltAddr, blkchnDvCd, mmbRegId, wltStCd string, isBizWlt bool) {
	if wltStCd != "WL00100001" { // if it's not "using" status
		removeAccount(wltAddr, blkchnDvCd, isBizWlt, true)
		return
	}

	// currently, no policy to update any specific info... just insert modified account info and ignore duplicate warning
	insertAccount(wltAddr, blkchnDvCd, mmbRegId, isBizWlt, true)
}

func removeAccount(wltAddr, blkchnDvCd string, isBizWlt bool, bLog bool) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, wltAddr)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "removeAccount", "Wrong wltAddr:"+wltAddr)
		return
	}

	switch blkchnDvCd {
	case blkchnDvCdKlaytn:
		klaytnMutex.Lock()
		if isBizWlt {
			delete(klaytnBizAccountList, hexAddr)
		} else {
			delete(klaytnAccountList, hexAddr)
		}
		klaytnMutex.Unlock()

		if bLog {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "removeAccount", "Removed klaytn account:"+wltAddr)
		}

	case blkchnDvCdEth:
		ethMutex.Lock()
		if isBizWlt {
			delete(ethBizAccountList, hexAddr)
		} else {
			delete(ethAccountList, hexAddr)
		}
		ethMutex.Unlock()

		if bLog {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "removeAccount", "Removed eth account:"+wltAddr)
		}

	default:
		utility.PrintLog(nil, bcncommon.SystemLogError, "removeAccount", "Unknown blockchain code:", blkchnDvCd)
	}
}

func haveEthAccount(account *blkchnAddr) (result bool, mmbRegId string, isBizWlt bool) { // mmbRegId would be bizWltRegId when isBizWlt is true
	ethMutex.RLock()
	defer ethMutex.RUnlock()

	if val, exist := ethAccountList[*account]; exist {
		return true, val, false
	} else {
		if val, exist = ethBizAccountList[*account]; exist {
			return true, val, true
		} else {
			return false, "", false
		}
	}
}

func haveKlaytnAccount(account *blkchnAddr) (result bool, mmbRegId string, isBizWlt bool) { // mmbRegId would be bizWltRegId when isBizWlt is true
	klaytnMutex.RLock()
	defer klaytnMutex.RUnlock()

	if val, exist := klaytnAccountList[*account]; exist {
		return true, val, false
	} else {
		if val, exist = klaytnBizAccountList[*account]; exist {
			return true, val, true
		} else {
			return false, "", false
		}
	}
}

func haveEthMmbAccount(account *blkchnAddr) (result bool, mmbRegId string) {
	ethMutex.RLock()
	defer ethMutex.RUnlock()

	if val, exist := ethAccountList[*account]; exist {
		return true, val
	} else {
		return false, ""
	}
}

func haveKlaytnMmbAccount(account *blkchnAddr) (result bool, mmbRegId string) {
	klaytnMutex.RLock()
	defer klaytnMutex.RUnlock()

	if val, exist := klaytnAccountList[*account]; exist {
		return true, val
	} else {
		return false, ""
	}
}

func insertSmctrt(smctrtRegId, smctrtNo, smctrtAddr, blkchnDvCd, smctrtCd, cartRegId string, bCart bool) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, smctrtAddr)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertSmctrt", "Wrong smctrtAddr:"+smctrtAddr)
		return
	}

	switch blkchnDvCd {
	case blkchnDvCdEth:
		ethSmctrtMutex.Lock()
		ethSmctrtList[hexAddr] = smctrtInfo{smctrtRegId, smctrtNo, smctrtCd, getSmctrtCoinTknCd(smctrtCd), cartRegId, bCart}
		ethSmctrtMutex.Unlock()

		utility.PrintLog(nil, bcncommon.SystemLogInfo, "insertSmctrt", "added new eth smart contract:0x"+smctrtAddr)

	case blkchnDvCdKlaytn:
		klaytnSmctrtMutex.Lock()
		klaytnSmctrtList[hexAddr] = smctrtInfo{smctrtRegId, smctrtNo, smctrtCd, getSmctrtCoinTknCd(smctrtCd), cartRegId, bCart}
		klaytnSmctrtMutex.Unlock()

		utility.PrintLog(nil, bcncommon.SystemLogInfo, "insertSmctrt", "added new klaytn smart contract:0x"+smctrtAddr)

	default:
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertSmctrt", "Unknown blockchain code:", blkchnDvCd)
	}
}

func updateSmctrt(smctrtRegId, smctrtNo, smctrtAddr, blkchnDvCd, smctrtCd, smctrtStCd, cartRegId string, bCart bool) {
	if smctrtStCd != "BC00400001" { // if it's not "using" status
		removeSmctrt(smctrtAddr, blkchnDvCd)
		return
	}

	// currently, no policy to update any specific info... just insert modified smart contract info and ignore duplicate warning
	insertSmctrt(smctrtRegId, smctrtNo, smctrtAddr, blkchnDvCd, smctrtCd, cartRegId, bCart)
}

func removeSmctrt(smctrtAddr, blkchnDvCd string) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, smctrtAddr)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "removeSmctrt", "Wrong smctrtAddr:"+smctrtAddr)
		return
	}

	switch blkchnDvCd {
	case blkchnDvCdEth:
		ethSmctrtMutex.Lock()
		delete(ethSmctrtList, hexAddr)
		ethSmctrtMutex.Unlock()

		utility.PrintLog(nil, bcncommon.SystemLogInfo, "removeSmctrt", "Removed eth smart contract:"+smctrtAddr)

	case blkchnDvCdKlaytn:
		klaytnSmctrtMutex.Lock()
		delete(klaytnSmctrtList, hexAddr)
		klaytnSmctrtMutex.Unlock()

		utility.PrintLog(nil, bcncommon.SystemLogInfo, "removeSmctrt", "Removed klaytn smart contract:"+smctrtAddr)

	default:
		utility.PrintLog(nil, bcncommon.SystemLogError, "removeSmctrt", "Unknown blockchain code:", blkchnDvCd)
	}
}

func haveKlaytnSmctrt(account *blkchnAddr) (result bool, smctrtRegId, smctrtNo, smctrtCd, coinTknCd string, bCartSmctrt bool, cartRegId string) {
	klaytnSmctrtMutex.RLock()
	defer klaytnSmctrtMutex.RUnlock()

	if val, exist := klaytnSmctrtList[*account]; exist {
		return true, val.smctrtRegId, val.smctrtNo, val.smctrtCd, val.coinTknCd, val.bCartSmctrt, val.cartRegId
	} else {
		return false, "", "", "", "", false, ""
	}
}

func haveEthSmctrt(account *blkchnAddr) (result bool, smctrtRegId, smctrtNo, smctrtCd, coinTknCd string, bCartSmctrt bool, cartRegId string) {
	ethSmctrtMutex.RLock()
	defer ethSmctrtMutex.RUnlock()

	if val, exist := ethSmctrtList[*account]; exist {
		return true, val.smctrtRegId, val.smctrtNo, val.smctrtCd, val.coinTknCd, val.bCartSmctrt, val.cartRegId
	} else {
		return false, "", "", "", "", false, ""
	}
}

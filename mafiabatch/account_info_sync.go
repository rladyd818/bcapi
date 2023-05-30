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
const bizAddrSyncPeriod = 15 * time.Minute

const zeroString = "0000000000000000000000000000000000000000" // len = blkchnAddrLen*2

type blkchnAccountInfo struct {
	blkchnDvCd  string
	mmbWlt      map[blkchnAddr]string
	bizWlt      map[blkchnAddr]string
	smctrt      map[blkchnAddr]smctrtInfo
	wltMutex    sync.RWMutex
	smctrtMutex sync.RWMutex
}

var accountInfoList = make(map[string]*blkchnAccountInfo)

type accountWorkCtx struct {
	lastMmbWltSyncTime time.Time
	lastBizWltSyncTime time.Time
	coinTknCdStr       string
	blkchnDvCdStr      string
}

func setWork4AccountSync(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (*batch.Work, error) {
	_ = bachExecCd
	_ = workArg

	var blkchnDvCds []string
	switch utility.GetConfig().SystemRunMode {
	case bcncommon.SystemRunModeMafiaBatch:
		blkchnDvCds = []string{blkchnDvCdKlaytn, blkchnDvCdEth, blkchnDvCdPolygon}

	//case bcncommon.SystemRunModeMafiaBatchKlaytn:
	//	blkchnDvCds = []string{blkchnDvCdKlaytn}
	//
	//case bcncommon.SystemRunModeMafiaBatchEth:
	//	blkchnDvCds = []string{blkchnDvCdEth}
	//
	//case bcncommon.SystemRunModeMafiaBatchPolygon:
	//	blkchnDvCds = []string{blkchnDvCdPolygon}

	default:
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync", "Unknown 'SystemRunMode'")
		return nil, errors.New("unknown 'SystemRunMode'")
	}

	coinTknCdStr := ""
	blkchnDvCdStr := ""

	for idx, blkchnDvCd := range blkchnDvCds {
		if coinCd, exist := blkchnCoinCd[blkchnDvCd]; exist {
			accountInfoList[blkchnDvCd] = &blkchnAccountInfo{
				blkchnDvCd: blkchnDvCd,
				mmbWlt:     make(map[blkchnAddr]string),
				bizWlt:     make(map[blkchnAddr]string),
				smctrt:     make(map[blkchnAddr]smctrtInfo),
			}

			if idx != 0 {
				coinTknCdStr += " OR "
				blkchnDvCdStr += " OR "
			}

			coinTknCdStr += "coin_tkn_cd = '" + coinCd + "'"
			blkchnDvCdStr += "blkchn_dv_cd = '" + blkchnDvCd + "'"
		} else {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync", "unknown blkchnDvCd:", blkchnDvCd)
		}
	}

	db := b.MustGet("db").(*gorm.DB)

	// get current time
	curdt, errMsg := utility.GetSrvrTime(db)
	if errMsg != "" {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync->GetSrvrTime", errMsg)
		return nil, errors.New(errMsg)
	}

	// get member wallet(account) list
	num2Read := 200
	lastWltRegSeq := int64(0)
	for {
		var mmbWltList []dbmlmafiawlt.MmbWlt
		dbMmbWlt := db.Model(&dbmlmafiawlt.MmbWlt{})
		dbMmbWlt = dbMmbWlt.Select("mmb_reg_id, wlt_reg_seq, wlt_addr, blkchn_dv_cd")
		dbMmbWlt = dbMmbWlt.Where(coinTknCdStr)
		dbMmbWlt = dbMmbWlt.Where("wlt_reg_seq > ? AND regdt < ? AND wlt_st_cd = 'WL00100001'", lastWltRegSeq, curdt)
		dbMmbWlt = dbMmbWlt.Order("wlt_reg_seq ASC").Limit(num2Read)
		dbMmbWlt = dbMmbWlt.Find(&mmbWltList)
		if dbMmbWlt.Error != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync->dbMmbWlt", "Failed to find mmbWlt", dbMmbWlt.Error)
			return nil, dbMmbWlt.Error
		}

		for idx := 0; idx < len(mmbWltList); idx++ {
			insertAccount(mmbWltList[idx].WltAddr, mmbWltList[idx].BlkchnDvCd, mmbWltList[idx].MmbRegId, false)
		}

		if len(mmbWltList) < num2Read {
			break
		} else {
			lastWltRegSeq = mmbWltList[len(mmbWltList)-1].WltRegSeq
		}
	}

	// get biz wallet(account) list
	var bizWltList []dbmlmafiacommon.BizWlt
	dbBizWlt := db.Model(&dbmlmafiacommon.BizWlt{})
	dbBizWlt = dbBizWlt.Select("biz_wlt_reg_id, wlt_addr, blkchn_dv_cd")
	dbBizWlt = dbBizWlt.Where(blkchnDvCdStr)
	dbBizWlt = dbBizWlt.Where("wlt_st_cd = 'WL00100001' AND (regdt < ? OR moddt < ?)", curdt, curdt)
	dbBizWlt = dbBizWlt.Find(&bizWltList)
	if dbBizWlt.Error != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "setWork4AccountSync->dbBizWlt", "Failed to find bizWlt", dbBizWlt.Error)
		return nil, dbBizWlt.Error
	}

	for idx := 0; idx < len(bizWltList); idx++ {
		insertAccount(bizWltList[idx].WltAddr, bizWltList[idx].BlkchnDvCd, bizWltList[idx].BizWltRegId, true)
	}

	// get smart contract list
	var smctrtList []dbmlmafianft.SmctrtInfo
	dbSmctrt := db.Model(&dbmlmafianft.SmctrtInfo{})
	dbSmctrt = dbSmctrt.Select("smctrt_reg_id, smctrt_addr, blkchn_dv_cd, smctrt_cd")
	dbSmctrt = dbSmctrt.Where(blkchnDvCdStr)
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
	dbCartSmctrt = dbCartSmctrt.Where(blkchnDvCdStr)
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

	arg := accountWorkCtx{curdt, curdt, coinTknCdStr, blkchnDvCdStr}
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

	lastdt := workCtx.lastMmbWltSyncTime

	// get member wallet/account list
	var mmbWltList []dbmlmafiawlt.MmbWlt
	dbMmbWlt := db.Model(&dbmlmafiawlt.MmbWlt{})
	dbMmbWlt = dbMmbWlt.Select("mmb_reg_id, wlt_addr, blkchn_dv_cd, wlt_st_cd")
	dbMmbWlt = dbMmbWlt.Where("(? <= regdt AND regdt < ?) OR (? <= moddt AND moddt < ? AND wlt_st_cd != 'WL00100001')", lastdt, curdt, lastdt, curdt)
	dbMmbWlt = dbMmbWlt.Where(workCtx.coinTknCdStr)
	dbMmbWlt = dbMmbWlt.Find(&mmbWltList)
	if dbMmbWlt.Error != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "accountSyncFunc->dbMmbWlt", "Failed to find mmbWltAddr", dbMmbWlt.Error)
		return dbMmbWlt.Error
	}

	for idx := 0; idx < len(mmbWltList); idx++ {
		updateAccount(mmbWltList[idx].WltAddr, mmbWltList[idx].BlkchnDvCd, mmbWltList[idx].MmbRegId, mmbWltList[idx].WltStCd, false)
	}

	if curdt.After(workCtx.lastBizWltSyncTime.Add(bizAddrSyncPeriod)) {
		lastdt = workCtx.lastBizWltSyncTime

		// get biz wallet/account list
		var bizWltList []dbmlmafiacommon.BizWlt
		dbBizWlt := db.Model(&dbmlmafiacommon.BizWlt{})
		dbBizWlt = dbBizWlt.Select("biz_wlt_reg_id, wlt_addr, blkchn_dv_cd, wlt_st_cd")
		dbBizWlt = dbBizWlt.Where("(? <= regdt AND regdt < ?) OR (? <= moddt AND moddt < ? AND wlt_st_cd != 'WL00100001')", lastdt, curdt, lastdt, curdt)
		dbBizWlt = dbBizWlt.Where(workCtx.blkchnDvCdStr)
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
		dbSmctrt = dbSmctrt.Where(workCtx.blkchnDvCdStr)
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
		dbCartSmctrt = dbCartSmctrt.Where(workCtx.blkchnDvCdStr)
		dbCartSmctrt = dbCartSmctrt.Find(&cartSmctrtList)
		if dbCartSmctrt.Error != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "accountSyncFunc->dbSmctrt", "Failed to find smart contract info", dbCartSmctrt.Error)
			return dbCartSmctrt.Error
		}

		for idx := 0; idx < len(cartSmctrtList); idx++ {
			updateSmctrt(cartSmctrtList[idx].SmctrtRegId, cartSmctrtList[idx].SmctrtNo, cartSmctrtList[idx].SmctrtAddr, cartSmctrtList[idx].BlkchnDvCd, cartSmctrtList[idx].CartSmctrtCd, cartSmctrtList[idx].SmctrtStCd, cartSmctrtList[idx].CartRegId, true)
		}

		workCtx.lastBizWltSyncTime = curdt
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

func insertAccount(wltAddr, blkchnDvCd, regId string, isBizWlt bool) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, wltAddr)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertAccount", "Wrong wltAddr:"+wltAddr)
		return
	}

	if info, exist := accountInfoList[blkchnDvCd]; exist {
		info.wltMutex.Lock()
		if isBizWlt {
			info.bizWlt[hexAddr] = regId
		} else {
			info.mmbWlt[hexAddr] = regId
		}
		info.wltMutex.Unlock()
	} else {
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertAccount", "Unknown blockchain code:", blkchnDvCd)
	}
}

func updateAccount(wltAddr, blkchnDvCd, regId, wltStCd string, isBizWlt bool) {
	if wltStCd != "WL00100001" { // if it's not "using" status
		removeAccount(wltAddr, blkchnDvCd, isBizWlt)
		return
	}

	// currently, no policy to update any specific info... just insert modified account info and ignore duplicate warning
	insertAccount(wltAddr, blkchnDvCd, regId, isBizWlt)
}

func removeAccount(wltAddr, blkchnDvCd string, isBizWlt bool) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, wltAddr)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "removeAccount", "Wrong wltAddr:"+wltAddr)
		return
	}

	if info, exist := accountInfoList[blkchnDvCd]; exist {
		info.wltMutex.Lock()
		if isBizWlt {
			delete(info.bizWlt, hexAddr)
		} else {
			delete(info.mmbWlt, hexAddr)
		}
		info.wltMutex.Unlock()
	} else {
		utility.PrintLog(nil, bcncommon.SystemLogError, "removeAccount", "Unknown blockchain code:", blkchnDvCd)
	}
}

func insertSmctrt(smctrtRegId, smctrtNo, smctrtAddr, blkchnDvCd, smctrtCd, cartRegId string, bCart bool) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, smctrtAddr)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "insertSmctrt", "Wrong smctrtAddr:"+smctrtAddr)
		return
	}

	if info, exist := accountInfoList[blkchnDvCd]; exist {
		info.smctrtMutex.Lock()
		info.smctrt[hexAddr] = smctrtInfo{smctrtRegId, smctrtNo, smctrtCd, getSmctrtCoinTknCd(smctrtCd), cartRegId, bCart}
		info.smctrtMutex.Unlock()
	} else {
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

	if info, exist := accountInfoList[blkchnDvCd]; exist {
		info.smctrtMutex.Lock()
		delete(info.smctrt, hexAddr)
		info.smctrtMutex.Unlock()
	} else {
		utility.PrintLog(nil, bcncommon.SystemLogError, "removeSmctrt", "Unknown blockchain code:", blkchnDvCd)
	}
}

func (p *blkchnAccountInfo) isKnownWlt(account *blkchnAddr) (result bool, mmbRegId string, isBizWlt bool) { // mmbRegId would be bizWltRegId when isBizWlt is true
	p.wltMutex.RLock()
	defer p.wltMutex.RUnlock()

	if val, exist := p.mmbWlt[*account]; exist {
		return true, val, false
	} else {
		if val, exist = p.bizWlt[*account]; exist {
			return true, val, true
		} else {
			return false, "", false
		}
	}
}

func (p *blkchnAccountInfo) isKnownMmbWlt(account *blkchnAddr) (result bool, mmbRegId string) {
	p.wltMutex.RLock()
	defer p.wltMutex.RUnlock()

	if val, exist := p.mmbWlt[*account]; exist {
		return true, val
	} else {
		return false, ""
	}
}

func (p *blkchnAccountInfo) isKnownSmctrt(account *blkchnAddr) (result bool, smctrtRegId, smctrtNo, smctrtCd, coinTknCd string, bCartSmctrt bool, cartRegId string) {
	p.smctrtMutex.RLock()
	defer p.smctrtMutex.RUnlock()

	if val, exist := p.smctrt[*account]; exist {
		return true, val.smctrtRegId, val.smctrtNo, val.smctrtCd, val.coinTknCd, val.bCartSmctrt, val.cartRegId
	} else {
		return false, "", "", "", "", false, ""
	}
}

func getBlkchnAccountInfo(blkchnDvCd string) *blkchnAccountInfo {
	if info, exist := accountInfoList[blkchnDvCd]; exist {
		return info
	} else {
		return nil
	}
}

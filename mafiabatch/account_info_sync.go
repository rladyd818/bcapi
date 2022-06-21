package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"strings"
	"sync"
	"time"
)

const accountSyncPeriod = 10 * time.Second
const (
	blkchn_Klaytn = "BC00100001"
	blkchn_Eth    = "BC00100002"

	coinTkn_Eth    = "BC00200001"
	coinTkn_Klaytn = "BC00200002"
	coinTkn_Mafi   = "BC00200003"
	//coinTkn_NFT    = "BC00200004"

	smctrt_ERC20   = "BC00300001"
	smctrt_ERC721  = "BC00300002"
	smctrt_ERC1155 = "BC00300003"

	trmsDv_Coin  = "WL00200001"
	trmsDv_ERC20 = "WL00200002"

	//trmsSt_Pen  = "WL00300001"
	trmsSt_Done = "WL00300002"
	trmsSt_Fail = "WL00300003"
)

const blkchnAddrLen = 20

type blkchnAddr [20]byte

var ethAccountList map[blkchnAddr]string
var ethMutex sync.RWMutex

var klaytnAccountList map[blkchnAddr]string
var klaytnMutex sync.RWMutex

var klaytnSmctrtList map[blkchnAddr]string
var klaytnSmctrtMutex sync.RWMutex

type accountWorkCtx struct {
	lastSyncTime time.Time
}

// temp
var mainWltAddr blkchnAddr

func setWork4AccountSync(b *batch.Batch) (*batch.Work, error) {
	// temp
	if stringToAddress(&mainWltAddr, "6982337985DA55034636e240B1baf42a4954CbFd") != nil {
		return nil, errors.New("failed set main wallet address")
	}

	db := b.MustGet("db").(*gorm.DB)

	arg := accountWorkCtx{}

	ethAccountList = make(map[blkchnAddr]string)

	klaytnAccountList = make(map[blkchnAddr]string)
	klaytnSmctrtList = make(map[blkchnAddr]string)

	// get current time
	var curdt time.Time
	tx := db.Raw("select now(3)").Scan(&curdt)
	if tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync", "db.Raw", tx.Error)
		return nil, tx.Error
	}

	// get member account list
	d := db.Select("mmb_reg_id, wlt_addr, blkchn_dv_cd")
	d = d.Table("mmb_wlt")
	d = d.Where("wlt_st_cd = \"WL00100001\" AND ((blkchn_dv_cd = ? AND coin_tkn_cd = ?) OR (blkchn_dv_cd = ? AND coin_tkn_cd = ?))", blkchn_Eth, coinTkn_Eth, blkchn_Klaytn, coinTkn_Klaytn)
	//d = d.Where("wlt_st_cd = \"WL00100001\" AND (blkchn_dv_cd = ? AND coin_tkn_cd = ?)", blkchn_Klaytn, coinTkn_Klaytn)
	d = d.Where("regdt < ? OR moddt < ?", curdt, curdt)
	rows, err := d.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync", "db.Rows", err)
		return nil, err
	}

	var wltAddr, blkchnDvCd, mmbRegId string
	for rows.Next() {
		err = rows.Scan(&mmbRegId, &wltAddr, &blkchnDvCd)
		insertAccount(wltAddr, blkchnDvCd, mmbRegId)
	}

	// get smart contract list
	d = db.Select("smctrt_reg_id, smctrt_addr, blkchn_dv_cd, smctrt_cd")
	d = d.Table("smctrt_info")
	d = d.Where("smctrt_st_cd = \"BC00400001\"")
	d = d.Where("regdt < ? OR moddt < ?", curdt, curdt)
	rows, err = d.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync", "db.Rows", err)
		return nil, err
	}

	var smctrtRegId, smctrtAddr, smctrtCd string
	for rows.Next() {
		err = rows.Scan(&smctrtRegId, &smctrtAddr, &blkchnDvCd, &smctrtCd)
		insertSmctrt(smctrtAddr, blkchnDvCd, smctrtCd)
	}

	w, err := b.NewPeriodicWork(accountSyncPeriod, accountSyncFunc, nil, 1, "AccountSync")
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync->NewPeriodicWork", err)
		return nil, err
	}

	arg.lastSyncTime = curdt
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
	var curdt time.Time
	tx := db.Raw("select now(3)").Scan(&curdt)
	if tx.Error != nil {
		utility.PrintLog(bcncommon.SystemLogError, "accountSyncFunc", "db.Raw", tx.Error)
		return tx.Error
	}

	// get member account list
	d := db.Select("mmb_reg_id, wlt_addr, blkchn_dv_cd, wlt_st_cd")
	d = d.Table("mmb_wlt")
	d = d.Where("(blkchn_dv_cd = ? AND coin_tkn_cd = ?) OR (blkchn_dv_cd = ? AND coin_tkn_cd = ?)", blkchn_Eth, coinTkn_Eth, blkchn_Klaytn, coinTkn_Klaytn)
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
	d = db.Select("smctrt_reg_id, smctrt_addr, blkchn_dv_cd, smctrt_cd, smctrt_st_cd")
	d = d.Table("smctrt_info")
	d = d.Where("(? <= regdt AND regdt < ?) OR (? <= moddt AND moddt < ?)", workCtx.lastSyncTime, curdt, workCtx.lastSyncTime, curdt)
	rows, err = d.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync", "db.Rows", err)
		return err
	}

	var smctrtRegId, smctrtAddr, smctrtCd, smctrtStCd string
	for rows.Next() {
		err = rows.Scan(&smctrtRegId, &smctrtAddr, &blkchnDvCd, &smctrtCd, &smctrtStCd)
		updateSmctrt(smctrtAddr, blkchnDvCd, smctrtCd, smctrtStCd)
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
		s = fmt.Sprintf("%040s", s) // blkchnAddrLen*2 = 40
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
	case blkchn_Klaytn:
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

	case blkchn_Eth:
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
	case blkchn_Klaytn:
		klaytnMutex.Lock()
		delete(klaytnAccountList, hexAddr)
		klaytnMutex.Unlock()

		utility.PrintLog(bcncommon.SystemLogError, "removeAccount", "Removed klaytn account:"+wltAddr)

	case blkchn_Eth:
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

func insertSmctrt(smctrtAddr, blkchnDvCd, smctrtCd string) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "insertSmctrt", "Wrong \"smctrtAddr\":"+smctrtAddr)
		return
	}

	switch blkchnDvCd {
	case blkchn_Klaytn:
		klaytnSmctrtMutex.Lock()
		if val, exist := klaytnSmctrtList[hexAddr]; exist {
			if val == smctrtCd {
				// same value... ignore it
			} else {
				utility.PrintLog(bcncommon.SystemLogWarn, "insertSmctrt", "duplicate klaytn smart contract info:0x"+smctrtAddr)
			}
		}
		klaytnSmctrtList[hexAddr] = smctrtCd
		klaytnSmctrtMutex.Unlock()

		utility.PrintLog(bcncommon.SystemLogInfo, "insertSmctrt", "added new klaytn smart contract:0x"+smctrtAddr)

	default:
		utility.PrintLog(bcncommon.SystemLogError, "insertSmctrt", "Unknown blockchain code:", blkchnDvCd)
	}
}

func updateSmctrt(smctrtAddr, blkchnDvCd, smctrtCd, smctrtStCd string) {
	if smctrtStCd != "BC00400001" { // if it's not "using" status
		removeSmctrt(smctrtAddr, blkchnDvCd)
		return
	}

	// currently, no policy to update any specific info... just insert modified smart contract info and ignore duplicate warning
	insertSmctrt(smctrtAddr, blkchnDvCd, smctrtCd)
}

func removeSmctrt(smctrtAddr, blkchnDvCd string) {
	var hexAddr blkchnAddr
	err := stringToAddress(&hexAddr, smctrtAddr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "removeSmctrt", "Wrong \"smctrtAddr\":"+smctrtAddr)
		return
	}

	switch blkchnDvCd {
	case blkchn_Klaytn:
		klaytnSmctrtMutex.Lock()
		delete(klaytnSmctrtList, hexAddr)
		klaytnSmctrtMutex.Unlock()

		utility.PrintLog(bcncommon.SystemLogError, "removeSmctrt", "Removed klaytn smart contract:"+smctrtAddr)

	default:
		utility.PrintLog(bcncommon.SystemLogError, "removeSmctrt", "Unknown blockchain code:", blkchnDvCd)
	}
}

func haveKlaytnSmctrt(account *blkchnAddr) (result bool, smctrtCd string) {
	klaytnSmctrtMutex.RLock()
	defer klaytnSmctrtMutex.RUnlock()

	if val, exist := klaytnSmctrtList[*account]; exist {
		return true, val
	} else {
		return false, ""
	}
}

func isMainWltAddr(account *blkchnAddr) bool {
	if len(mainWltAddr) != len(account) {
		return false
	}

	for idx := 0; idx < blkchnAddrLen; idx++ {
		if mainWltAddr[idx] != account[idx] {
			return false
		}
	}

	return true
}

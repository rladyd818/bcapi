package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
	"unsafe"
)

type blkchnAddr [20]byte

const blkchnAddrLen = 20

const accountSyncPeriod = 10 * time.Second

var ethAccountList map[blkchnAddr]byte
var ethMutex sync.RWMutex

var klaytnAccountList map[blkchnAddr]byte
var klaytnMutex sync.RWMutex

type accountWorkCtx struct {
	lastSyncTime time.Time
}

var mainCtx accountWorkCtx

func setWork4AccountSync(b *batch.Batch, args ...string) error {
	w, err := b.NewPeriodicWork(accountSyncPeriod, accountSyncFunc, nil, 1)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync->NewPeriodicWork", err)
		return err
	}

	ethAccountList = make(map[blkchnAddr]byte)
	klaytnAccountList = make(map[blkchnAddr]byte)

	mainCtx.lastSyncTime = time.Now()

	/*
		// must do the first sync here using mainCtx.lastSyncTime
	/*/
	list := make([]string, 2)
	list[0] = "0x061644dc67374bbf8f1cb0ffe5cfdf1c1c452ee3"
	list[1] = "0x4113ccd05d440f9580d55b2b34c92d6cc82eab3c"

	addNewKlaytnAccounts(list)
	//*/

	w.SetTag("AccountSyncWork")
	w.SetArg(&mainCtx)

	return nil
}

func accountSyncFunc(w *batch.Work, ctx context.Context, arg interface{}) error {
	if arg != nil {
		utility.PrintLog(bcncommon.SystemLogError, "accountSyncFunc", "Something went WRONG! arg parameter should be nil since this batch.work doesn't have listFunc.")
	}

	workCtx := w.GetArg().(*accountWorkCtx)
	if workCtx != &mainCtx {
		return errors.New("[FATAL] Wrong context. (probably old work")
	}

	mainCtx.lastSyncTime = time.Now()

	// get DB: w.MustGet("DB").()
	// query with mainCtx.lastSyncTime
	// put addr list to mainCtx list with mutex.Lock()

	return nil
}

func stringToAddress(s string) (blkchnAddr, error) {
	s = strings.ToLower(s)
	if s[0:2] == "0x" {
		s = s[2:]
	}

	var addr blkchnAddr

	if len(s) > blkchnAddrLen*2 {
		return addr, errors.New("too long address")
	}

	if len(s) < blkchnAddrLen*2 {
		s = fmt.Sprintf("%040s", s) // blkchnAddrLen*2 = 40
	}

	size := len(addr)
	p := uintptr(unsafe.Pointer(&addr))

	var sliceAddr []byte
	sh := (*reflect.SliceHeader)(unsafe.Pointer(&sliceAddr))
	sh.Data = p
	sh.Len = size
	sh.Cap = size

	decLen, err := hex.Decode(sliceAddr, []byte(s))
	if err != nil {
		return addr, err
	}

	if decLen != blkchnAddrLen {
		return addr, errors.New("wrong decoded length (unknown symbol?)")
	}

	return addr, nil
}

// Ethereum
func addNewEthAccounts(accounts []string) {
	for _, account := range accounts {
		hexAddr, err := stringToAddress(account)
		if err == nil {
			if _, exist := ethAccountList[hexAddr]; exist {
				utility.PrintLog(bcncommon.SystemLogWarn, "addNewEthAccounts", "duplicate account info:0x"+account)
			} else {
				ethMutex.Lock()
				ethAccountList[hexAddr] = 1
				ethMutex.Unlock()

				utility.PrintLog(bcncommon.SystemLogInfo, "addNewEthAccounts", "added new account:0x"+account)
			}
		}
	}
}

func haveEthAccount(account *blkchnAddr) (result bool, isSmctrt bool) {
	ethMutex.RLock()
	defer ethMutex.RUnlock()

	if _, exist := ethAccountList[*account]; exist {
		return true, false
	} else {
		// if smctrt list has it, return true, true
		return false, false
	}
}

// Klaytn
func addNewKlaytnAccounts(accounts []string) {
	for _, account := range accounts {
		hexAddr, err := stringToAddress(account)
		if err == nil {
			if _, exist := klaytnAccountList[hexAddr]; exist {
				utility.PrintLog(bcncommon.SystemLogWarn, "addNewKlaytnAccounts", "duplicate account info:0x"+account)
			} else {
				klaytnMutex.Lock()
				klaytnAccountList[hexAddr] = 1
				klaytnMutex.Unlock()

				utility.PrintLog(bcncommon.SystemLogInfo, "addNewKlaytnAccounts", "added new account:0x"+account)
			}
		}
	}
}

func haveKlaytnAccount(account *blkchnAddr) (result bool, isSmctrt bool) {
	klaytnMutex.RLock()
	defer klaytnMutex.RUnlock()

	if _, exist := klaytnAccountList[*account]; exist {
		return true, false
	} else {
		// if smctrt list has it, return true, true
		return false, false
	}
}

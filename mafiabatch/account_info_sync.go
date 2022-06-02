package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	ethType "github.com/ethereum/go-ethereum/common"
	"reflect"
	"strings"
	"sync"
	"time"
	"unsafe"
)

const accountSyncPeriod = 10 * time.Second

type ethAccountWorkCtx struct {
	accountList  map[ethType.Address]byte
	lastSyncTime time.Time
	mutex        sync.RWMutex
}

var ethCtx ethAccountWorkCtx

func setWork4AccountSync(b *batch.Batch) error {
	_, err := b.NewPeriodicWork(accountSyncPeriod, ethSyncFunc, nil, 1)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "setWork4AccountSync->NewPeriodicWork", err)
		return err
	}

	ethCtx.accountList = make(map[ethType.Address]byte)
	ethCtx.lastSyncTime = time.Time{} // zero time

	/*
		// must do the first sync here
	/*/
	list := make([]string, 2)
	list[0] = "0x061644dc67374bbf8f1cb0ffe5cfdf1c1c452ee3"
	list[1] = "0x4113ccd05d440f9580d55b2b34c92d6cc82eab3c"

	addNewEthAccounts(list)
	//*/

	return nil
}

func ethSyncFunc(w *batch.Work, ctx context.Context, arg interface{}) error {
	if arg != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ethSyncFunc", "Something went WRONG! arg parameter should be nil since this batch.work doesn't have listFunc.")
	}

	workCtx := w.GetArg().(*ethAccountWorkCtx)
	if workCtx != &ethCtx {
		return errors.New("[FATAL] Wrong context")
	}

	// get DB: w.MustGet("DB").()
	// query with workCtx.lastSyncTime... use "workCtx.lastSyncTime.IsZero()" if needed
	// put addr list to mainctx list with mutex.Lock()

	return nil
}

func addNewEthAccounts(accounts []string) {
	for _, account := range accounts {
		hexAddr, err := stringToEthAddress(account)
		if err == nil {
			if _, exist := ethCtx.accountList[hexAddr]; exist {
				utility.PrintLog(bcncommon.SystemLogWarn, "addNewEthAccounts", "duplicate account info:"+hexAddr.Hex())
			} else {
				ethCtx.mutex.Lock()
				ethCtx.accountList[hexAddr] = 1
				ethCtx.mutex.Unlock()

				utility.PrintLog(bcncommon.SystemLogInfo, "addNewEthAccounts", "added new (eth)account:"+hexAddr.Hex())
			}
		}
	}
}

func stringToEthAddress(s string) (ethType.Address, error) {
	s = strings.ToLower(s)
	if s[0:2] == "0x" {
		s = s[2:]
	}

	var addr ethType.Address

	if len(s) > ethType.AddressLength*2 {
		return addr, errors.New("too long address")
	}

	if len(s) < ethType.AddressLength*2 {
		s = fmt.Sprintf("%040s", s) // ethType.AddressLength*2 = 40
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

	if decLen != ethType.AddressLength {
		return addr, errors.New("wrong decoded length (unknown symbol?)")
	}

	return addr, nil
}

func hasEthAddress(addr ethType.Address) bool {
	ethCtx.mutex.RLock()
	defer ethCtx.mutex.RUnlock()

	if _, exist := ethCtx.accountList[addr]; exist {
		return true
	} else {
		return false
	}
}

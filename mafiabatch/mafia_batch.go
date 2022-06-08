package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"errors"
)

func SetWorks(b *batch.Batch) error {
	var err error

	// sync member/account list, then run node sync function!!

	err = setWork4AccountSync(b)
	if err != nil {
		return err
	}

	//err = ethNodeSyncSetWorks(b)
	err = SetWork4klaytnNodeSync(b)
	if err != nil {
		return err
	}

	return nil
}

func updateRedis(key string, value interface{}) error { // pass pointer of data for value
	rClient := utility.RedisInit()
	if rClient == nil {
		utility.PrintLog(bcncommon.SystemLogError, "updateRedis->RedisInit", "failed to initialize REDIS")
		return errors.New("failed to initialize REDIS")
	}

	err := rClient.SetKey(key, value, 0)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "updateRedis->SetKey", err)
		return err
	}

	rClient.Close()
	return nil
}

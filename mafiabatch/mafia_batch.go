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

	//err = SetWork4EthNodeSync(b)
	err = SetWork4KlaytnNodeSync(b)
	if err != nil {
		return err
	}

	return nil
}

func updateRedis(key string, value interface{}) (err error) { // pass pointer of data for value
	err = nil
	defer func(err *error) {
		r := recover()
		if r != nil {
			utility.PrintLog(bcncommon.SystemLogError, "updateRedis->RedisInit", r)
			*err = errors.New("panic recovered while initializing redis")
		}
	}(&err)

	rClient := utility.RedisInit()
	if rClient == nil {
		utility.PrintLog(bcncommon.SystemLogError, "updateRedis->RedisInit", "failed to initialize REDIS")
		return errors.New("failed to initialize REDIS")
	}

	err = rClient.SetKey(key, value, 0)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "updateRedis->SetKey", err)
		return err
	}

	rClient.Close()
	return err
}

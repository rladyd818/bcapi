package mafiabatch

import (
	"bcapi/lib/batch"
)

func SetWorks(b *batch.Batch) error {
	var err error

	// sync member/account list, then run node sync function!!

	err = setWork4AccountSync(b)
	if err != nil {
		return err
	}

	//err = ethNodeSyncSetWorks(b)
	err = klaytnNodeSyncSetWorks(b)
	if err != nil {
		return err
	}

	return nil
}

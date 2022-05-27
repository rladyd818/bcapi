package mafiabatch

import (
	"bcapi/lib/batch"
)

func SetWorks(b *batch.Batch) error {
	//err := ethNodeSyncSetWorks(b)
	err := klaytnNodeSyncSetWorks(b)
	if err != nil {
		return err
	}

	return nil
}

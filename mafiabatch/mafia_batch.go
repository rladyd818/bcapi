package mafiabatch

import (
	"bcapi/lib/batch"
)

func SetWorks(b *batch.Batch) error {
	err := ethNodeSyncSetWorks(b)
	if err != nil {
		return err
	}

	return nil
}

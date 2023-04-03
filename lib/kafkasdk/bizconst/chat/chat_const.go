package chat

import "time"

const (
	ReplicationFactor = 2
	NumPartitions     = 1

	WritePeriod = 50 * time.Millisecond
	ReadPeriod  = 50 * time.Millisecond
)

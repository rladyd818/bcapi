package common

import "github.com/segmentio/kafka-go"

type KafkaReadWriter struct {
	KafkaWriter *KafkaWriter
	KafkaReader *KafkaReader
}

type KafkaWriter struct {
	Writer *kafka.Writer
	Send   chan kafka.Message
}

type KafkaReader struct {
	Reader *kafka.Reader
}

package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"context"
	"github.com/segmentio/kafka-go"
)

type KafkaClient struct {
	c    *kafka.Client
	addr []string
}

func KafkaInit() *KafkaClient {

	kc := &KafkaClient{
		c:    &kafka.Client{},
		addr: useConfig.KafkaNodes,
	}

	return kc
}

func (kc *KafkaClient) CreateTopic(newTopic string) error {

	topicConfig := kafka.TopicConfig{
		Topic:             newTopic,
		NumPartitions:     3,
		ReplicationFactor: 3,
	}

	createTopicRequest := &kafka.CreateTopicsRequest{
		Addr:   kafka.TCP(kc.addr...),
		Topics: []kafka.TopicConfig{topicConfig},
	}

	createTopicResponse, err := kc.c.CreateTopics(context.Background(), createTopicRequest)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "CreateTopic -> CreateTopics error :", err)
		return err
	}

	if createTopicResponse.Errors[newTopic] != nil {
		PrintLog(nil, bcncommon.SystemLogError, "CreateTopic -> createTopicResponse.Errors :", newTopic, err)
		return err
	}

	PrintLog(nil, bcncommon.SystemLogInfo, "CreateTopic -> topic :", newTopic, " created.")
	return nil
}

func (kc *KafkaClient) DeleteTopic(targetTopic string) error {

	deleteTopicsRequest := &kafka.DeleteTopicsRequest{
		Addr:   kafka.TCP(kc.addr...),
		Topics: []string{targetTopic},
	}

	deleteTopicResponse, err := kc.c.DeleteTopics(context.Background(), deleteTopicsRequest)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "DeleteTopic -> DeleteTopics error :", err)
		return err
	}

	if deleteTopicResponse.Errors[targetTopic] != nil {
		PrintLog(nil, bcncommon.SystemLogError, "DeleteTopic -> deleteTopicResponse.Errors :", targetTopic, err)
		return err
	}

	PrintLog(nil, bcncommon.SystemLogInfo, "DeleteTopic -> topic :", targetTopic, " created.")
	return nil
}

func (kc *KafkaClient) Produce(topic string, byteMsg []byte) error {

	kafkaMsg := kafka.Message{Value: byteMsg}

	w := &kafka.Writer{
		Addr:  kafka.TCP(kc.addr...),
		Topic: topic,
	}

	if err := w.WriteMessages(context.Background(), kafkaMsg); err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "Produce -> WriteMessages --> topic : ", topic)
		PrintLog(nil, bcncommon.SystemLogError, "Produce -> WriteMessages --> err : ", err.Error())
		return err
	}

	return nil

}

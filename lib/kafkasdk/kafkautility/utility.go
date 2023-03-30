package kafkautility

import (
	bmlcommon "bcapi/com/bizmodels/common"
	"bcapi/lib/utility"
	"context"
	"github.com/segmentio/kafka-go"
	"log"
)

var useConfig bmlcommon.SysUseConfig

func init() {
	useConfig = utility.GetConfig()
}

type KafkaClient struct {
	c                *kafka.Conn
	activeBrokersNum int
}

func KafkaInit() *KafkaClient {
	conn, activeBrokersNum := getConnection()
	if conn != nil {
		log.Println("KafkaInit -> getConnection failed. --> activeBrokersNum : ", activeBrokersNum)
		return nil
	}

	return &KafkaClient{
		c:                conn,
		activeBrokersNum: activeBrokersNum,
	}
}

func (kc *KafkaClient) CreateTopic(newTopic string) error {
	topicConfig := kafka.TopicConfig{
		Topic:             newTopic,
		NumPartitions:     1,
		ReplicationFactor: kc.activeBrokersNum,
	}

	if err := kc.c.CreateTopics(topicConfig); err != nil {
		log.Println("CreateTopic -> CreateTopics error : ", err)
		return err
	}

	return nil
}

func (kc *KafkaClient) DeleteTopic(targetTopic string) error {
	if err := kc.c.DeleteTopics(targetTopic); err != nil {
		log.Println("DeleteTopic -> DeleteTopics error : ", err, ", targetTopic : ", targetTopic)
		return err
	}

	return nil
}

func (kc *KafkaClient) Produce(topic string, msg []byte) error {
	kMsg := kafka.Message{
		Topic: topic,
		Value: msg,
	}
	if _, err := kc.c.WriteMessages(kMsg); err != nil {
		log.Println("Produce -> WriteMessages error : ", err)
		return err
	}
	return nil
}

func getConnection() (*kafka.Conn, int) {
	var (
		conn             *kafka.Conn
		activeBrokersNum int
	)

	for i, node := range useConfig.KafkaNodes {
		c, err := kafka.DialContext(context.Background(), "tcp", node)
		if err != nil {
			log.Printf("DialKafkaCluster -> DialContext -> can not connect to broker[%d]: %s\n", i+1, node)
			continue
		}
		conn = c
		activeBrokersNum += 1
	}

	if conn == nil {
		log.Println("getConnection -> All brokers are down.")
		return nil, 0
	}

	return conn, activeBrokersNum
}

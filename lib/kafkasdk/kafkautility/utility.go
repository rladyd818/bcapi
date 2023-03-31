package kafkautility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"bcapi/lib/utility"
	"errors"
	"github.com/segmentio/kafka-go"
	"log"
	"net"
	"strconv"
	"time"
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
	controllerConn, err := getControllerConn()
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "KafkaInit() -> getControllerConn()", "err:", err)
		panic("Unable to connect to kafka " + err.Error())
		return nil
	}

	activeBrokersNum := getActiveBrokersNum()
	if activeBrokersNum != len(useConfig.KafkaNodes) {
		utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "KafkaInit()", "some brokers are not working")
	}

	controllerConn.SetDeadline(time.Now().Add(5 * time.Second))

	return &KafkaClient{
		c:                controllerConn,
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
		utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "CreateTopic() -> CreateTopics()", "err:", err)
		utility.PrintLog(nil, bcncommon.SystemLogError, "CreateTopic() -> CreateTopics()", "newTopic:", newTopic)
		return err
	}

	return nil
}

func (kc *KafkaClient) DeleteTopic(targetTopic string) error {
	if err := kc.c.DeleteTopics(targetTopic); err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "DeleteTopic() -> DeleteTopics()", "err:", err)
		utility.PrintLog(nil, bcncommon.SystemLogError, "DeleteTopic() -> DeleteTopics()", "targetTopic:", targetTopic)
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
		utility.PrintLog(nil, bcncommon.SystemLogError, "Produce() -> WriteMessages()", "topic:", topic)
		log.Println("Produce -> WriteMessages error : ", err)
		return err
	}
	return nil
}

func (kc *KafkaClient) Close() {
	kc.c.Close()
}

func getControllerConn() (*kafka.Conn, error) {
	var conn *kafka.Conn

	for _, node := range useConfig.KafkaNodes {
		c, err := kafka.Dial("tcp", node)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "getControllerConn() -> Dial()", "kafka address:", node)
			continue
		}
		conn = c
		break
	}

	if conn == nil {
		return nil, errors.New("all brokers are down")
	}

	controller, err := conn.Controller()
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "getControllerConn() -> Controller()", "error:", err)
		return nil, err
	}

	controllerAddress := net.JoinHostPort(controller.Host, strconv.Itoa(controller.Port))
	controllerConn, err := kafka.Dial("tcp", controllerAddress)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "getControllerConn() -> Dial()", "controllerAddress:", controllerAddress)
		return nil, err
	}

	return controllerConn, nil
}

func getActiveBrokersNum() int {
	var cnt int

	for _, node := range useConfig.KafkaNodes {
		_, err := kafka.Dial("tcp", node)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "getControllerConn() -> Dial()", "kafka address:", node)
			continue
		}
		cnt += 1
	}

	return cnt
}

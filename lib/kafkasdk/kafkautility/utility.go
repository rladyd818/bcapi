package kafkautility

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	kfkbcnchat "bcapi/lib/kafkasdk/bizconst/chat"
	"bcapi/lib/utility"
	"errors"
	"github.com/segmentio/kafka-go"
)

var useConfig bmlcommon.SysUseConfig
var nodeMap map[int]string

func init() {
	useConfig = utility.GetConfig()

	nodeMap = map[int]string{}
	for i, node := range useConfig.KafkaNodes {
		nodeMap[9093+(i*10)] = node
	}
}

type KafkaClient struct {
	c       *kafka.Conn
	address string
	nodeCnt int
}

func KafkaInit() *KafkaClient {
	controllerAddress, nodeCnt, err := getClusterInfo()
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "KafkaInit() -> getClusterInfo()", "Unable to connect to kafka, err: ", err)
		return nil
	}

	if nodeCnt < kfkbcnchat.ReplicationFactor {
		utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "KafkaInit()", "only [", nodeCnt, "] kafka brokers are available")
	}

	controllerConn, _ := kafka.Dial("tcp", controllerAddress)

	return &KafkaClient{
		c:       controllerConn,
		address: controllerAddress,
		nodeCnt: nodeCnt,
	}
}

func (kc *KafkaClient) CreateTopic(newTopic string) error {

	var rf int

	if kc.nodeCnt > kfkbcnchat.ReplicationFactor {
		rf = kfkbcnchat.ReplicationFactor
	} else {
		rf = kc.nodeCnt
	}

	topicConfig := kafka.TopicConfig{
		Topic:             newTopic,
		NumPartitions:     kfkbcnchat.NumPartitions,
		ReplicationFactor: rf,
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

func (kc *KafkaClient) Close() {
	kc.c.Close()
}

func getClusterInfo() (string, int, error) {
	var (
		address string
		nodeCnt int
	)

	for _, node := range useConfig.KafkaNodes {
		c, err := kafka.Dial("tcp", node)
		if err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogHookMSTeams, "getControllerConn() -> Dial()", "kafka address:", node)
			continue
		}
		if address == "" {
			broker, _ := c.Controller()
			address = nodeMap[broker.Port]
		}
		nodeCnt += 1
		c.Close()
	}

	if address == "" {
		return "", 0, errors.New("all brokers are down")
	}

	return address, nodeCnt, nil
}

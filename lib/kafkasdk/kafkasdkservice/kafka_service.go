package kafkasdkservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	kfkbcnchat "bcapi/lib/kafkasdk/bizconst/chat"
	kfkbmlcommon "bcapi/lib/kafkasdk/bizmodels/common"
	"bcapi/lib/utility"
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
)

var useConfig bmlcommon.SysUseConfig

func init() {
	useConfig = utility.GetConfig()
}

// NewKafkaReadWriter : pub/sub용 클라이언트 생성 / 클라이언트 생성 이후 발행된 메시지부터 소비
func NewKafkaReadWriter(topic string) (*kfkbmlcommon.KafkaReadWriter, error) {
	var krw = &kfkbmlcommon.KafkaReadWriter{}

	kw := &kfkbmlcommon.KafkaWriter{
		Writer: &kafka.Writer{
			Addr:                   kafka.TCP(useConfig.KafkaNodes...),
			AllowAutoTopicCreation: false,
			Topic:                  topic,
			BatchTimeout:           kfkbcnchat.WritePeriod,
		},
		Send: make(chan kafka.Message),
	}

	kr := &kfkbmlcommon.KafkaReader{
		Reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:  useConfig.KafkaNodes,
			Topic:    topic,
			MinBytes: 10e3, // 10KB
			MaxBytes: 10e6, // 10MB
			MaxWait:  kfkbcnchat.ReadPeriod,
		}),
	}

	// 입장 이후의 메시지를 소비할 수 있도록 offset 최신화
	if err := SetOffsetAtLast(kr); err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "NewKafkaReadWriter() -> SetOffsetAtLast()", "err:", err)
		return nil, err
	}

	krw.KafkaWriter = kw
	krw.KafkaReader = kr

	return krw, nil
}

func Consume(kr *kfkbmlcommon.KafkaReader) kafka.Message {
	kMsg, _ := kr.Reader.ReadMessage(context.Background())
	return kMsg
}

func Produce(kw *kfkbmlcommon.KafkaWriter, kMsg kafka.Message) {
	kw.Writer.WriteMessages(context.Background(), kMsg)
}

// Close : NewKafkaReadWriter 종료
func Close(krw *kfkbmlcommon.KafkaReadWriter) {
	if err := krw.KafkaReader.Reader.Close(); err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "Close()", "err:", err)
	}

	if err := krw.KafkaWriter.Writer.Close(); err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "Close()", "err:", err)
	}
}

func ProduceOnce(topic string, msgs ...interface{}) error {
	w := &kafka.Writer{
		Addr:  kafka.TCP(useConfig.KafkaNodes...),
		Topic: topic,
	}

	var kMsgs []kafka.Message

	for _, msg := range msgs {
		byteMsg, _ := json.Marshal(msg)
		kMsgs = append(kMsgs, kafka.Message{
			Value: byteMsg,
		})
	}

	err := w.WriteMessages(context.Background(), kMsgs...)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "ProduceOnce()", "err:", err)
		return err
	}
	_ = w.Close()

	return nil
}

// SetOffsetAtFirst : 토픽의 첫번째 레코드 부터 소비하도록 offset 설정
func SetOffsetAtFirst(kr *kfkbmlcommon.KafkaReader) error {
	if err := kr.Reader.SetOffset(kafka.FirstOffset); err != nil {
		return err
	}
	return nil
}

// SetOffsetAtLast : 토픽의 마지막 레코드 이후부터 소비하도록 offset 설정
func SetOffsetAtLast(kr *kfkbmlcommon.KafkaReader) error {
	if err := kr.Reader.SetOffset(kafka.LastOffset); err != nil {
		return err
	}
	return nil
}

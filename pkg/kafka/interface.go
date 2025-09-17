package kafka

type KafkaSender interface {
	SendMsg(data []byte, topic string) error
	SendBatchMsg(data [][]byte, topic string) error
	Close()
}

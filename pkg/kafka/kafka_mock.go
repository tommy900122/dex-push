package kafka

var _ KafkaSender = (*kafkaMock)(nil)

type kafkaMock struct{}

func NewKafkaMock() *kafkaMock {
	return &kafkaMock{}
}
func (k *kafkaMock) SendMsg(_ []byte, _ string) error {
	return nil
}

func (k *kafkaMock) SendBatchMsg(_ [][]byte, _ string) error {
	return nil
}

func (k *kafkaMock) Close() {}

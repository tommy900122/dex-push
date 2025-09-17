package kafka

import (
	"fmt"
	"github.com/IBM/sarama"
	"github.com/tommy/dex-push/pkg/log"
	"go.uber.org/zap"
)

var _ KafkaSender = (*kafkaConn2)(nil)

type kafkaConn2 struct {
	client sarama.SyncProducer
}

func NewKafkaConn(cfg *KafkaConfig) *kafkaConn2 {
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Partitioner = sarama.NewRandomPartitioner
	config.Producer.Return.Successes = true
	config.Producer.MaxMessageBytes = cfg.MaxBytesSize
	config.Producer.Retry.Max = cfg.MaxRetryTime
	//config.Producer.Timeout = cfg.TimeOut
	if cfg.CompressionType != "" {
		switch cfg.CompressionType {
		case "gzip":
			config.Producer.Compression = sarama.CompressionGZIP
		case "snappy":
			config.Producer.Compression = sarama.CompressionSnappy
		case "lz4":
			config.Producer.Compression = sarama.CompressionLZ4
		case "zstd":
			config.Producer.Compression = sarama.CompressionZSTD
		}
	}

	client, err := sarama.NewSyncProducer(cfg.Brokers, config)
	if err != nil {
		panic(fmt.Sprintf("Failed to create sync producer(kafka): %s", err))
	}

	return &kafkaConn2{
		client: client,
	}
}

func (k *kafkaConn2) SendMsg(data []byte, topic string) (err error) {
	var (
		pid    int32
		offset int64
	)
	pid, offset, err = k.client.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(data),
	})

	log.Info("push message", zap.String("topic", topic), zap.Int32("partition", pid), zap.Int64("offset", offset), zap.Int("data size(KB)", len(data)/1024))

	return err
}

func (k *kafkaConn2) SendBatchMsg(data [][]byte, topic string) (err error) {
	var dataSize int
	var msgs = make([]*sarama.ProducerMessage, len(data))
	for i, info := range data {
		dataSize += len(info)
		msgs[i] = &sarama.ProducerMessage{
			Topic: topic,
			Value: sarama.ByteEncoder(info),
		}
	}
	err = k.client.SendMessages(msgs)

	log.Info("push message", zap.String("topic", topic), zap.Int("num", len(data)), zap.Int("data size(KB)", dataSize/1024))

	return err
}

func (k *kafkaConn2) Close() {
	_ = k.client.Close()
}

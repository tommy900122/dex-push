package kafka

import "time"

type KafkaConfig struct {
	Brokers         []string
	CompressionType string
	MaxRetryTime    int
	MaxBytesSize    int
	TimeOut         time.Duration
}

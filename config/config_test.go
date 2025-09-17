package config

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func Test_GetConfig(t *testing.T) {
	conf := GetConfig("./test.config.yaml")

	require.Len(t, conf.Kafka.Brokers, 1)
	require.Equal(t, conf.Kafka.CompressionType, "zstd")
	require.Equal(t, conf.Kafka.MaxRetryTime, 3)
	require.Equal(t, conf.Kafka.Topic, "test_v1")

	require.True(t, conf.PushNumber == 100)
}

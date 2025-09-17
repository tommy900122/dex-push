package syncing

import (
	"github.com/spf13/cobra"
	"github.com/tommy/dex-push/app/service"
	"github.com/tommy/dex-push/config"
	"github.com/tommy/dex-push/pkg/kafka"
	"time"
)

var cfgFile string

var syncCommand = &cobra.Command{
	Use:  "syncing",
	Args: cobra.ExactArgs(0),
	RunE: func(cmd *cobra.Command, args []string) error {
		conf := config.GetConfig(cfgFile)

		pusher := kafka.NewKafkaConn(&kafka.KafkaConfig{
			Brokers:         conf.Kafka.Brokers,
			CompressionType: conf.Kafka.CompressionType,
			MaxRetryTime:    conf.Kafka.MaxRetryTime,
			MaxBytesSize:    conf.Kafka.MaxBytesSize,
			TimeOut:         time.Duration(conf.Kafka.TimeOut),
		})

		syncing := service.NewSyncing(pusher, conf.Kafka.Topic)
		syncing.Synicng(conf.PushNumber)

		return nil
	},
}

func NewSyncingCommand() *cobra.Command {
	syncCommand.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file (default is ./config/config.yaml)")
	return syncCommand
}

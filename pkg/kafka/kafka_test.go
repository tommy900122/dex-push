package kafka

//func TestKafka_send(t *testing.T) {
//	var topic = "test"
//	sender := NewKafkaConn(&KafkaConfig{
//		Brokers:         []string{"127.0.0.1:9092"},
//		CompressionType: "zstd",
//		MaxRetryTime:    3,
//		MaxBytesSize:    20971520,
//	}, topic)
//	data := make([]byte, 1<<20)
//	start := time.Now()
//	err := sender.SendMsg(data, topic)
//	require.NoError(t, err)
//
//	t.Log(time.Now().Format(time.DateTime), time.Since(start))
//}
//
//func TestKafka_send2(t *testing.T) {
//	var (
//		topic = "test2"
//		data  = make([]byte, 1<<20)
//	)
//	config := sarama.NewConfig()
//	config.Producer.RequiredAcks = sarama.WaitForAll
//	config.Producer.Partitioner = sarama.NewRandomPartitioner
//	config.Producer.Return.Successes = true
//	config.Producer.MaxMessageBytes = 20971520
//	config.Producer.Retry.Max = 3
//	config.Producer.Compression = sarama.CompressionZSTD
//	//生产者
//	client, err := sarama.NewSyncProducer([]string{"127.0.0.1:9092"}, config)
//	if err != nil {
//		fmt.Println("producer close,err:", err)
//		return
//	}
//	defer client.Close()
//
//	msg := &sarama.ProducerMessage{}
//	msg.Topic = topic
//	msg.Value = sarama.ByteEncoder(data)
//	//发送消息
//
//	for i := 0; i < 60; i++ {
//		start := time.Now()
//		pid, offset, err := client.SendMessage(msg)
//		require.NoError(t, err)
//		t.Log("i", i, ", pid", pid, ", offset", offset)
//		t.Log(time.Now().Format(time.StampMilli), time.Since(start))
//	}
//}

package service

import (
	"github.com/tommy/dex-push/pkg/kafka"
	"time"
)

type Syncing interface {
	Synicng(number uint64)
}

type syncingImpl struct {
	pusher kafka.KafkaSender
	topic  string
}

func NewSyncing(pusher kafka.KafkaSender, topic string) *syncingImpl {
	return &syncingImpl{pusher: pusher, topic: topic}
}

var batchNumber uint64 = 50

func (s *syncingImpl) Synicng(number uint64) {
	i := batchNumber
	for ; i < number; i += batchNumber {
		data := s.getMessages(batchNumber)
		s.pusher.SendBatchMsg(data, s.topic)
	}
	if number-(i-batchNumber) > 0 {
		data := s.getMessages(number - (i - batchNumber))
		s.pusher.SendBatchMsg(data, s.topic)
	}
}

var dexNumber uint64 = 4

func (s *syncingImpl) getMessages(number uint64) [][]byte {
	if number == 0 {
		return [][]byte{}
	}

	bn := uint64(time.Now().UnixMilli())
	data := make([][]byte, 0, int(number))
	for i := uint64(0); i < number; i++ {
		if i%dexNumber == 0 {
			data = append(data, s.getUniswapV2(bn))
		} else if i%dexNumber == 1 {
			data = append(data, s.getUniswapV3(bn))
		} else if i%dexNumber == 2 {
			data = append(data, s.getRadiumAmm(bn))
		} else if i%dexNumber == 3 {
			data = append(data, s.getPumpfun(bn))
		}
	}
	return data
}

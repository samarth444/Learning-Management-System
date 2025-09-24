package kafka

import (
	"context"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

var writer *kafka.Writer

// InitKafka initializes a Kafka writer for a given broker
func InitKafka(broker string) {
	writer = &kafka.Writer{
		Addr:     kafka.TCP(broker),
		Balancer: &kafka.LeastBytes{},
	}
	log.Println("✅ Connected to Kafka at", broker)
}

// Publish sends a message to a Kafka topic
func Publish(topic string, key string, value []byte) {
	msg := kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: value,
		Time:  time.Now(),
	}

	err := writer.WriteMessages(context.Background(), msg)
	if err != nil {
		log.Printf("❌ Failed to publish message: %v\n", err)
	} else {
		log.Printf("📩 Published event to topic [%s]\n", topic)
	}
}

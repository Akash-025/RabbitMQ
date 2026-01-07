package main

import (
	"log"

	"github.com/rabbitmq/rabbitmq-stream-go-client/pkg/amqp"
	"github.com/rabbitmq/rabbitmq-stream-go-client/pkg/stream"
)
const(
	EVENSTREAM = "events"
)

func main() {
	env, err := stream.NewEnvironment(
		stream.NewEnvironmentOptions().
		SetHost("localhost:").
		SetPort(5553).
		SetUser("guest").
		SetPassword("guest"),
	)
	
	if err != nil {
		log.Fatalln("Error to create environment")
	}
	defer env.Close()
	consumerOptions := stream.NewConsumerOptions().
	SetConsumerName("event_consumer").
	SetOffset(stream.OffsetSpecification{}.First())

	// messageHandler := func(consumerContext stream.ConsumerContext, message *amqp.Message)  {
	// 	log.Println("Event:", message.Properties.CorrelationID)
	// 	log.Println("Data:", string(message.GetData()))
	// }

	consumer, err := env.NewConsumer(EVENSTREAM, messageHandler, consumerOptions)
	if err != nil {
		log.Fatalln("Error to create consumer")
	}
	defer consumer.Close()
	
}

func messageHandler(consumerContext stream.ConsumerContext, message *amqp.Message){
	log.Println("Event:", message.Properties.CorrelationID)
	log.Println("Data:", string(message.GetData()))
}

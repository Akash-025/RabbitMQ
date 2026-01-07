package main

import (
	"encoding/json"
	"log"

	"github.com/google/uuid"
	"github.com/rabbitmq/rabbitmq-stream-go-client/pkg/amqp"
	"github.com/rabbitmq/rabbitmq-stream-go-client/pkg/stream"
)

type Event struct {
	Name string
}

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
	err = env.DeclareStream(
		EVENSTREAM, 
		stream.NewStreamOptions().
		SetMaxSegmentSizeBytes(stream.ByteCapacity{}.MB(100)).
		SetMaxLengthBytes(stream.ByteCapacity{}.MB(2)),
	)

	produucerOptions := stream.NewProducerOptions().SetProducerName("producer")
	producer, err := env.NewProducer(EVENSTREAM, produucerOptions)
	if err != nil {
		log.Fatalln("Error to create producer")
	}

	for i := 0; i < 6000; i++ {

		event := Event{
			Name: "event_" + string(i),
		}

		data, err := json.Marshal(event)
		if err != nil {
			log.Fatalln("Error to marshal event")
		}

		message := amqp.NewMessage(data)
		message.Properties.CorrelationID = uuid.New().String()
		err = producer.Send(message)
		if err != nil {
			log.Fatalln("Error to send message")
		}

	}

	
}

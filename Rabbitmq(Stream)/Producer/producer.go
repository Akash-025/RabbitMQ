package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/rabbitmq/amqp091-go"
)

type Event struct {
	Name string
}

func main() {
	conn, err := amqp091.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalln("Error to connect rabbitmq")
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalln("Error to create channel")
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("events", true, false, false, false, amqp091.Table{
		"x-queue-type": "stream",
		"x-stream-max-length-bytes": 30000,
		"x-max-length-bytes": 150000,
	})
	if err != nil {
		log.Fatalln("Error to declare queue")
	}
	ctx := context.Background()
	for i := 0; i < 1000; i++ {

		event := Event{
			Name: "event_" + string(i),
		}

		data, err := json.Marshal(event)
		if err != nil {
			log.Fatalln("Error to marshal event")
		}

		ch.PublishWithContext(ctx, "", "events", false, false, amqp091.Publishing{
			Body: data,
			CorrelationId: uuid.NewString(),
		})
	}

	fmt.Println(q.Name)
	
}

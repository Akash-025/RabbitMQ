package main

import (
	"log"

	"github.com/rabbitmq/amqp091-go"
)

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

	q, err := ch.QueueDeclare("hello", false, false, false, false, nil)
	if err != nil {
		log.Fatalln("Error to connect queue")
	}

	msg, err := ch.Consume(q.Name, "", true, false, false, true, nil)
	if err != nil {
		log.Fatalln("Error to consume message from queue")
	}

	for msg := range msg {
		log.Printf("Message received from producer: %s", msg.Body)
	}

}

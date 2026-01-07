package main

import (
	"fmt"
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

	err = ch.Qos(50, 0, false)
	if err != nil {
		log.Fatalln("Error to set qos")
	}

	stream, err := ch.Consume("events", "event_consumer", false, false, false, false, amqp091.Table{
		"x-stream-offset": "last",
	})
	if err != nil {
		log.Fatalln("Error to consume message from queue")
	}

	fmt.Println("Waiting for messages...")
	for event := range stream {
		log.Println("Event:", event.CorrelationId)
		log.Println("Headers:", event.Headers)
		log.Println("Data:", string(event.Body))
	}
	
}

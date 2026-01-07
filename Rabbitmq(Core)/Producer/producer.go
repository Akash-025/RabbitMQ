package main

import (
	"bufio"
	"log"
	"os"
	"strings"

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

	err = ch.ExchangeDeclare("x.logging", "direct", true, false, false, false, nil)
	if err != nil {
		log.Fatalln("Error to create Exchange:", err)
	}

	q, err := ch.QueueDeclare("hello", false, false, false, false, nil)
	if err != nil {
		log.Fatalln("Error to connect queue")
	}

	err = ch.QueueBind(q.Name, "test", "x.logging", false, nil)
	if err != nil {
		log.Fatalln("Error to Bind queue with exchange")
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		log.Print("Enter message to send RabbitMq: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalln("Error to take input from console")
		}
		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "exit" {
			break
		}

		ch.Publish("x.logging", "test", false, false, amqp091.Publishing{
			ContentType: "text",
			Body:        []byte(input),
		})

		

	}
}

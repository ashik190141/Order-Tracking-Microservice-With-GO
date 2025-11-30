package rabbitmq

import (
	"log"
	"github.com/streadway/amqp"
)

func failOnError(err error, msg string) {
    if err != nil {
        log.Fatalf("%s: %v", msg, err)
    }
}

type ChannelWrapper struct {
	Ch *amqp.Channel
}

var (
    Conn *amqp.Connection
    Channel *amqp.Channel
)

func InitializeRabbitMQ(amqpURI string) (*amqp.Connection, *amqp.Channel){
    var err error

    log.Println("Connecting to RabbitMQ...")
    Conn, err = amqp.Dial(amqpURI)
    failOnError(err, "Failed to connect to RabbitMQ")
    
	log.Println("Opening a channel...")
    Channel, err = Conn.Channel()
    failOnError(err, "Failed to open a channel")
    
	_, err = Channel.QueueDeclare(
		"order_queue",
		true, 
		false,     
		false,  
		false,        
		nil,           
	)
	failOnError(err, "Failed to declare order queue")
	_, err = Channel.QueueDeclare(
		"analytics_queue", 
		true,          		
		false,         		
		false,         		
		false,         		
		nil,           		
	)
	failOnError(err, "Failed to declare analytics queue")

	log.Println("RabbitMQ connection and channel initialized successfully.")
	return Conn, Channel
}
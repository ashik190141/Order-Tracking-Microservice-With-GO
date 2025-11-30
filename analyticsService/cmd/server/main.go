package main

import (
	"analyticsService/internal/elasticsearch"
	"analyticsService/internal/handlers"
	"analyticsService/internal/rabbitmq"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/streadway/amqp"
)

func main() {
	godotenv.Load()
	port := os.Getenv("PORT")
	es := elasticsearch.NewClient()

	conn, _ := amqp.Dial(os.Getenv("RABBIT_URL"))
	ch, _ := conn.Channel()

	rabbitmq.ConsumeOrderEvents(ch, es)

	http.HandleFunc("/search", handlers.SearchOrders(es))
	log.Println("🔍 Analytics API running on port 8083")
	http.ListenAndServe(":"+port, nil)
}

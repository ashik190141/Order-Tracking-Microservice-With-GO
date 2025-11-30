package rabbitmq

import (
	models "analyticsService/internal/model"
	"context"
	"encoding/json"
	"log"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/streadway/amqp"
)

func ConsumeOrderEvents(ch *amqp.Channel, es *elasticsearch.Client) {
	msgs, _ := ch.Consume("analytics_queue", "", true, false, false, false, nil)

	go func() {
		for d := range msgs {
			var order models.OrderDocument
			_ = json.Unmarshal(d.Body, &order)

			body, _ := json.Marshal(order)
			log.Printf("Indexing order: %+v\n", order)
			req := esapi.IndexRequest{
				Index: 		 "orders",
				DocumentID:  order.OrderId,
				Body:        strings.NewReader(string(body)),
				Refresh:     "true",
			}

			res, err := req.Do(context.Background(), es)
			if err != nil {
				log.Println("Indexing Failed:", err)
				continue
			}
			log.Println("Order indexed:", order.OrderId, res.Status())
		}
	}()

	log.Println("Analytics Consumer Running...")
}

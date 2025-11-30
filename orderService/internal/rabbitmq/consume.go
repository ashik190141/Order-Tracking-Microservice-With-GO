package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	grpc_client "orderService/internal/grpc/client"
	"orderService/internal/repository"
	pb "orderService/proto/proto"
	"github.com/streadway/amqp"
)

func StartOrderWorker(repo *repository.OrderRepository, stockClient *grpc_client.StockClient, ch *amqp.Channel) {
	msgs, _ := ch.Consume(
		"order_queue",
		"",
		true,
		false,
		false,
		false,
		nil,
	)

	for d := range msgs {
		var req pb.CreateOrderRequest
		if err := json.Unmarshal(d.Body, &req); err != nil {
			fmt.Println("Failed to unmarshal order:", err)
			continue
		}

		total := 0.0
		for _, item := range req.Items {
			stockAvailable, err := stockClient.GetStock(context.Background(), item.Sku)
			if err != nil {
				fmt.Println("Stock check failed:", err)
				continue
			}
			if stockAvailable.Quantity < item.Quantity {
				fmt.Printf("Not enough stock for SKU %s\n", item.Sku)
				continue
			}
			total += float64(item.Quantity) * 100.0
		}

		orderID, err := repo.CreateOrder(req.CustomerId, total)
		if err != nil {
			fmt.Println("CreateOrder failed:", err)
			continue
		}

		for _, item := range req.Items {
			err = repo.InsertOrderItem(orderID, item.Sku, item.Quantity, 100.0)
			if err != nil {
				fmt.Println("InsertOrderItem failed:", err)
			}

			resp, err := stockClient.ReleaseStock(context.Background(), strconv.FormatInt(orderID, 10), item.Sku, item.Quantity)
			if err != nil || !resp.Success {
				fmt.Println("ReleaseStock failed:", err)
			}
		}

		analyticsData := map[string]interface{}{
			"order_id":    strconv.FormatInt(orderID, 10),
			"customer_id": strconv.FormatInt(req.CustomerId, 10),
			"status":      "1",
		}

		body, _ := json.Marshal(analyticsData)
		fmt.Println("Publishing to analytics_queue:", string(body))

		err = ch.Publish(
			"",             
			"analytics_queue", 
			false,    
			false,  
			amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			})

		if err != nil {
			fmt.Printf("failed to publish to RabbitMQ: %v", err)
			continue
		}

		fmt.Println("Order processed successfully:", orderID)
	}
}

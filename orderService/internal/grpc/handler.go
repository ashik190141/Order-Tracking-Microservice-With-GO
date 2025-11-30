package grpc

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	grpc_client "orderService/internal/grpc/client"
	"orderService/internal/repository"
	pb "orderService/proto/proto"

	"github.com/streadway/amqp"
)

type OrderServiceServer struct {
	repo *repository.OrderRepository
	stockClient *grpc_client.StockClient
	rabbitCh    *amqp.Channel
	pb.UnimplementedOrderServiceServer
}

func (s *OrderServiceServer) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderResponse, error) {
	order := s.repo.GetOrder(req.OrderId)
	return  &pb.GetOrderResponse{
		Order: order,
	}, nil
}

func (s *OrderServiceServer) GetOrdersByCustomer(ctx context.Context, req *pb.GetOrdersByCustomerRequest) (*pb.GetOrdersByCustomerResponse, error) {
	order := s.repo.GetOrderByCustomer(req.CustomerId)
	return  &pb.GetOrdersByCustomerResponse{
		Orders: []*pb.Order{order},
	}, nil
}

func (s *OrderServiceServer) UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.UpdateOrderStatusResponse, error) {
	success, message := s.repo.UpdateOrderStatus(req.OrderId, &req.Status)
	return  &pb.UpdateOrderStatusResponse{
		Success: success,
		Message: message,
	}, nil
}


func NewOrderServiceServer(repo *repository.OrderRepository, stockClient *grpc_client.StockClient, rabbitCh *amqp.Channel) *OrderServiceServer {
	return &OrderServiceServer{repo: repo, stockClient: stockClient, rabbitCh: rabbitCh}
}

func (s *OrderServiceServer) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal order request: %v", err)
	}

	err = s.rabbitCh.Publish(
		"",             
		"order_queue", 
		false,    
		false,  
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	if err != nil {
		return nil, fmt.Errorf("failed to publish to RabbitMQ: %v", err)
	}

	return &pb.CreateOrderResponse{
		OrderId: int64(rand.Int()),
		Message: "Order created successfully",
	}, nil
}
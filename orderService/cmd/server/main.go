package main

import (
	"log"
	"net"
	"orderService/internal/db"
	ordergrpc "orderService/internal/grpc"
	grpc_client "orderService/internal/grpc/client"
	"orderService/internal/rabbitmq"
	"orderService/internal/repository"
	pb "orderService/proto/proto"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	port := os.Getenv("GRPC_PORT")
	stockServiceUrl := os.Getenv("STCOK_GRPC_URL")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	database := db.ConnectPostgres(dbHost, dbPort, dbUser, dbPassword, dbName)
	repo := repository.NewOrderRepository(database)
	stockClient := grpc_client.NewStockClient(stockServiceUrl)
	
	conn, ch := rabbitmq.InitializeRabbitMQ("amqp://guest:guest@localhost:5672/")

	defer func() {
        log.Println("Closing channel...")
        ch.Close()
        log.Println("Closing connection...")
        conn.Close()
    }()
	
	go rabbitmq.StartOrderWorker(repo, stockClient, ch)

	grpcServer := grpc.NewServer()
	orderService := ordergrpc.NewOrderServiceServer(repo, stockClient, ch)
	pb.RegisterOrderServiceServer(grpcServer, orderService)

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", port, err)
	}

	log.Printf("🚀 gRPC Order Service running on port %s", port)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}

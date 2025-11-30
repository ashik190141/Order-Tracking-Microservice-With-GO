package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"stockService/internal/db"
	stockgrpc "stockService/internal/grpc"
	"stockService/internal/repository"
	pb "stockService/proto/proto"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	port := os.Getenv("GRPC_PORT")

	dbHost := os.Getenv("DB_HOST")
    dbPort := os.Getenv("DB_PORT")
    dbUser := os.Getenv("DB_USER")
    dbPassword := os.Getenv("DB_PASSWORD")
    dbName := os.Getenv("DB_NAME")

	fmt.Println(dbHost)

	database := db.ConnectPostgres(dbHost, dbPort, dbUser, dbPassword, dbName)
	repo := repository.NewStockRepository(database)

	grpcServer := grpc.NewServer()
	stockService := stockgrpc.NewStockServiceServer(repo)
	pb.RegisterStockServiceServer(grpcServer, stockService)
	
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", port, err)
	}

	log.Printf("🚀 gRPC Stock Service running on port %s", port)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}
package grpc_client

import (
	"context"
	"log"

	stockpb "orderService/proto/stock/proto"
	"google.golang.org/grpc"
)

type StockClient struct {
	client stockpb.StockServiceClient
}

func NewStockClient(stockServiceURL string) *StockClient {
	conn, err := grpc.Dial(stockServiceURL, grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Failed to connect to StockService: %v", err)
	}

	return &StockClient{
		client: stockpb.NewStockServiceClient(conn),
	}
}

func (s *StockClient) GetStock(ctx context.Context, sku string) (*stockpb.GetStockResponse, error) {
	return s.client.GetStock(ctx, &stockpb.GetStockRequest{Sku: sku})
}

func (s *StockClient) ReleaseStock(ctx context.Context, orderId string, sku string, quantity int32) (*stockpb.ReleaseStockResponse, error){
	return s.client.ReleaseStock(ctx, &stockpb.ReleaseStockRequest{OrderId: orderId, Sku: sku, Quantity: quantity})
}
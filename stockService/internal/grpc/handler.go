package grpc

import (
	"context"
	"stockService/internal/repository"
	pb "stockService/proto/proto"
)

type StockServiceServer struct {
	repo *repository.StockRepository
	pb.UnimplementedStockServiceServer
}

func NewStockServiceServer(repo *repository.StockRepository) *StockServiceServer {
	return &StockServiceServer{repo: repo}
}

func (s *StockServiceServer) GetStock(ctx context.Context, req *pb.GetStockRequest) (*pb.GetStockResponse, error) {
	sku, quantity := s.repo.GetStock(req.Sku)
	return &pb.GetStockResponse{
		Sku: sku,
		Quantity: int32(quantity),
	},nil
}

func (s *StockServiceServer) ReleaseStock(ctx context.Context, req *pb.ReleaseStockRequest) (*pb.ReleaseStockResponse, error){
	success, message := s.repo.ReleaseStock(req.OrderId, req.Sku, req.Quantity)
	return  &pb.ReleaseStockResponse{
		Success: success,
		Message: message,
	}, nil
}
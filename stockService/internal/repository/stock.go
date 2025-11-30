package repository

import "database/sql"

type StockRepository struct {
	DB *sql.DB
}

func NewStockRepository(db *sql.DB) *StockRepository {
	return &StockRepository{DB: db}
}

func (s *StockRepository) GetStock(stockSku string) (sku string, quantity int64){
	var totalQuantity int64
	query := `SELECT total_quantity FROM stocks WHERE sku=$1`
	err := s.DB.QueryRow(query, stockSku).Scan(&totalQuantity)
	if err != nil{
		panic(err)
	}
	return stockSku,totalQuantity
}

func (s *StockRepository) ReleaseStock(orderId string, sku string, quantity int32) (success bool, message string) {
	query := `UPDATE stocks SET total_quantity = total_quantity - $1 WHERE sku = $2`
	_,err := s.DB.Exec(query, quantity, sku)
	success = true
    message = "Update stock status successfully"
    if err != nil{
        success = false
        message = "Do not update stock status successfully"
    }

    return success, message
}
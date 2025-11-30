package repository

import (
	"database/sql"
	"fmt"
	pb "orderService/proto/proto"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{DB: db}
}

func (r *OrderRepository) CreateOrder(customerID int64, total float64) (int64, error) {
	query := `INSERT INTO orders (customer_id, total_amount, status)
              VALUES ($1, $2, '1') RETURNING id`

	var id int64
	err := r.DB.QueryRow(query, customerID, total).Scan(&id)
	return id, err
}

func (r *OrderRepository) InsertOrderItem(orderID int64, sku string, qty int32, price float64) error {
	query := `INSERT INTO order_items (order_id, sku, quantity, unit_price)
              VALUES ($1, $2, $3, $4)`
	_, err := r.DB.Exec(query, orderID, sku, qty, price)
	return err
}

func (r *OrderRepository) GetOrder(orderID int64) *pb.Order {
    row := r.DB.QueryRow(`
        SELECT id, customer_id, total_amount, status, created_at
        FROM orders
        WHERE id = $1
    `, orderID)

    order, err := r.scanOrder(row)
    if err != nil {
        fmt.Println("Order not found:", err)
        return nil
    }

    return order
}


func (r *OrderRepository) UpdateOrderStatus (orderId int64, status *pb.OrderStatus) (success bool, message string){
    query := `UPDATE orders SET status = $1 WHERE id = $2`
    _,err := r.DB.Exec(query, status, orderId)
    success = true
    message = "Update status successfully"
    if err != nil{
        success = false
        message = "Do not update status successfully"
    }

    return success, message
}

func (r *OrderRepository) GetOrderByCustomer(customerID int64) *pb.Order {
    row := r.DB.QueryRow(`
        SELECT id, customer_id, total_amount, status, created_at
        FROM orders
        WHERE customer_id = $1
    `, customerID)

    order, err := r.scanOrder(row)
    if err != nil {
        fmt.Println("No order for customer:", err)
        return nil
    }

    return order
}


func (r *OrderRepository) scanOrder(row *sql.Row) (*pb.Order, error) {
    order := &pb.Order{}

    var status int32
    var createdAt time.Time

    err := row.Scan(
        &order.Id,
        &order.CustomerId,
        &order.TotalAmount,
        &status,
        &createdAt,
    )
    if err != nil {
        return nil, err
    }

    order.Status = pb.OrderStatus(status)
    order.CreatedAt = timestamppb.New(createdAt)

    rows, err := r.DB.Query(`
        SELECT id, order_id, sku, quantity, unit_price
        FROM order_items
        WHERE order_id = $1
    `, order.Id)
    if err != nil {
        return order, nil
    }
    defer rows.Close()

    for rows.Next() {
        item := &pb.OrderItem{}
        err := rows.Scan(&item.Id, &item.OrderId, &item.Sku, &item.Quantity, &item.UnitPrice)
        if err != nil {
            continue
        }
        order.Items = append(order.Items, item)
    }

    return order, nil
}

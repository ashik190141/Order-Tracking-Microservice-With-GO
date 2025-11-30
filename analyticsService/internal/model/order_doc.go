package models

type OrderDocument struct {
	OrderId         string   `json:"order_id"`
	CustomerId      string   `json:"customer_id"`
	Status        	string   `json:"status"`
}

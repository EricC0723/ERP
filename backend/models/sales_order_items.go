package models

import "gorm.io/gorm"

type SalesOrderItems struct {
	gorm.Model
	OrderID   uint `json:"order_id" gorm:"not null;comment :'Foreign key to SalesOrders'"`
	ProductID uint `json:"product_id" gorm:"not null;comment :'Foreign key to Product'"`

	Product Product `json:"product" gorm:"foreignKey:ProductID"`

	Quantity  int     `json:"quantity" gorm:"type:int;not null;default:1"`
	UnitPrice float64 `json:"unit_price" gorm:"type:decimal(10,2);not null;comment:'Price at the time of purchase'"`
	Subtotal  float64 `json:"subtotal" gorm:"type:decimal(12,2);not null;comment:'Quantity * UnitPrice'"`
}

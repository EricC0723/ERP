package models

import "gorm.io/gorm"

type SalesOrder struct {
	gorm.Model
	OrderNumber  string  `json:"order_number" gorm:"type:varchar(50);uniqueIndex;not null;comment:'Unique order ID'"`
	CustomerName string  `json:"customer_name" gorm:"type:varchar(100);not null;comment:'Customer or Client Name'"`
	TotalAmount  float64 `json:"total_amount" gorm:"type:decimal(12,2);not null;default:0;comment:'Total order amount'"`
	Status       string  `json:"status" gorm:"type:varchar(20);not null;default:'pending';comment:'pending, completed, cancelled'"`

	UserID uint `json:"user_id" gorm:"comment:'Foreign key linking to User who created the order'"`
	User   User `json:"user" gorm:"foreignKey:UserID"`

	Items []SalesOrderItems `json:"items" gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
